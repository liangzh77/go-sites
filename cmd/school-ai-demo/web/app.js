/* School AI Demo — one page, no framework.
 *
 * The form itself is not markup this app knows: the server sends back the
 * template HTML with data-field-id on every fillable slot, and this file only
 * binds those slots to a values map. So a new template needs no front-end work.
 */
(() => {
  'use strict';

  const BASE = new URL('.', location.href).pathname.replace(/\/$/, '');
  const $ = (id) => document.getElementById(id);

  // Before the first paint: a hash means a form is (or is about to be) open, so
  // the header keeps its nav links; anything else is the demo list. This runs
  // from the script at the end of <body>, i.e. before the first paint, so a
  // direct load of #enrollment never flashes the slim header.
  if (!location.hash) setNav('home');

  // The paper keeps its 794px (A4 at 96dpi) logical width: print and PDF need
  // it. Anything narrower is handled by scaling the wrapper, not the sheet.
  const PAPER_W = 794;

  // Card definitions live in this JS bundle. Only non-sensitive template
  // summaries and the selected category survive page navigation in this tab.
  const CATALOG_KEY = 'ai-demo:catalog:v1:' + BASE;
  const isCategory = key => ['fde', 'school', 'college', 'trade', 'accounting', 'production', 'websites', 'tools'].includes(key);
  function templateSummaries(value) {
    if (!Array.isArray(value) || value.length > 100 || !value.every(t =>
      t && typeof t.slug === 'string' && /^[a-z0-9-]{1,80}$/.test(t.slug) &&
      typeof t.name === 'string' && t.name.length <= 160 &&
      Number.isInteger(t.fieldCount) && t.fieldCount >= 0)) return null;
    return value.map(({ slug, name, fieldCount }) => ({ slug, name, fieldCount }));
  }
  function readCatalog() {
    try {
      const saved = JSON.parse(sessionStorage.getItem(CATALOG_KEY));
      const templates = templateSummaries(saved?.templates);
      if (templates && isCategory(saved.filter)) return { templates, filter: saved.filter };
    } catch (_) { /* Storage may be disabled or contain an older/broken value. */ }
    return { templates: [], filter: 'fde' };
  }
  const cachedCatalog = readCatalog();
  const state = {
    templates: cachedCatalog.templates,
    ai: { configured: false, provider: '', model: '', window: '' },
    current: null,        // { slug, name, fields, html }
    sessionId: '',
    values: {},           // fieldId -> string
    dirty: false,
    draft: { file: null, text: '' },  // material to keep across a template switch
    doc: null,            // the iframe's document
    quota: null,          // today's AI budget, as the server reports it
    aiOff: false,         // no API key configured on the server
    demo: false,          // the sheet currently holds the generated sample data
    filter: isCategory(location.hash.slice(1)) ? location.hash.slice(1) : cachedCatalog.filter,
  };

  function saveCatalog() {
    try {
      sessionStorage.setItem(CATALOG_KEY, JSON.stringify({
        templates: templateSummaries(state.templates) || [], filter: state.filter,
      }));
    } catch (_) { /* Static cards still work without browser storage. */ }
  }

  // --- tiny helpers ---------------------------------------------------------
  const escapeHTML = (s) => String(s).replace(/[&<>"']/g, (c) =>
    ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c]));

  let toastTimer = 0;
  function toast(msg) {
    const el = $('toast');
    el.textContent = msg;
    el.classList.add('show');
    clearTimeout(toastTimer);
    toastTimer = setTimeout(() => el.classList.remove('show'), 2600);
  }

  function setStatus(kind, html) {
    const el = $('status');
    if (!kind) { el.hidden = true; el.className = 'status'; el.innerHTML = ''; return; }
    el.hidden = false;
    el.className = 'status ' + kind;
    el.innerHTML = html;
  }

  async function api(path, opts = {}) {
    const res = await fetch(BASE + path, {
      headers: opts.body instanceof FormData ? {} : { 'Content-Type': 'application/json' },
      ...opts,
    });
    let data = {};
    try { data = await res.json(); } catch (_) { /* non-JSON error page */ }
    if (!res.ok) {
      const err = new Error(data.error || ('请求失败（' + res.status + '）'));
      err.code = data.code || '';
      if (data.quota) err.quota = data.quota;
      throw err;
    }
    return data;
  }

  const statusLabel = {
    filled: '已填写', pending: '处理中', failed: '失败', no_key: '缺 Key',
  };

  // --- demo list ------------------------------------------------------------
  // Browsing/returning to the catalog never needs /api/state. Fetch current
  // templates, readiness and quota only when entering a form; don't cache the
  // response's recent sessions, field data, AI configuration or quota.
  let stateRequest = null;
  function loadState() {
    if (stateRequest) return stateRequest;
    stateRequest = (async () => {
      try {
        const data = await api('/api/state');
        const templates = templateSummaries(data.templates);
        if (!templates) throw new Error('表格列表格式异常，请稍后重试。');
        state.templates = templates;
        state.ai = data.ai || state.ai;
        state.quota = data.quota || state.quota;
        renderAIDisabled();
        renderDemos();
        return true;
      } catch (e) {
        toast('暂时无法读取填表状态：' + e.message);
        return false;
      } finally { stateRequest = null; }
    })();
    return stateRequest;
  }

  function renderAIDisabled() {
    // 没配 key 时按钮保持可点：点下去要给一句明确的说明，
    // 而不是留一个灰按钮让人猜原因。额度用完才是真的不能再点。
    // The button's own label is owned by renderQuota(), which knows both states.
    const off = !state.ai.configured;
    $('aiNotice').hidden = !off;
    if (off) {
      // The hour decides which account answers, so name it: an empty window
      // is a configuration gap, not a broken page.
      $('aiNoticeText').textContent =
        `当前时段（${state.ai.window || '按北京时间分时'}）的模型还没配好密钥，提交会返回提示。` +
        '表格本身仍可以手动填写、打印和导出。';
    }
    state.aiOff = off;
    renderQuota();
  }

  // renderQuota draws today's budget. The limit is a server-side counter, not
  // a browser one, so entering a form re-reads it from /api/state.
  // Nothing here prints a count: the only visible state is "gone", and the
  // button says what happened the one time it matters.
  function renderQuota() {
    const q = state.quota;
    const spent = !!q && !q.unlimited && q.remaining <= 0;

    // The card lives in the studio, where the fill happens: it is the one place
    // where a spent budget is worth saying out loud.
    $('quotaSpent').hidden = !spent;
    if (spent) {
      $('quotaSpentText').textContent =
        '今天的次数用完了，明天 00:00 自动恢复。表格照常可以手动填写、打印和导出，已填的内容不会丢。';
    }

    const fill = $('fillBtn');
    if (spent) {
      fill.disabled = true;
      fill.textContent = '今日次数已用完 · 明天再来';
    } else {
      // No key is not the same as no budget: the button stays clickable so the
      // click can explain itself.
      fill.disabled = false;
      fill.textContent = state.aiOff ? 'AI 填写（未开通）' : '开始 AI 填写';
    }
  }

  // afterFill re-reads the budget so the count drops as soon as a fill lands.
  async function refreshQuota() {
    try {
      const res = await api('/api/state');
      state.quota = res.quota || state.quota;
      state.ai = res.ai || state.ai;
      renderQuota();
    } catch (e) { /* a stale count is not worth an error banner */ }
  }

  // Every card on the home page comes from this array. Adding a second demo is
  // one more entry here: nothing in renderDemos() names a specific tool.
  // `cat` drives the filter pills, `cover` picks the decorative cover art.
  const DEMO_CATS = [
    { key: 'fde', label: 'FDE' },
    { key: 'school', label: '学校' },
    { key: 'college', label: '高校' },
    { key: 'trade', label: '外贸' },
    { key: 'accounting', label: '会计' },
    { key: 'production', label: '制作' },
    { key: 'websites', label: '网站' },
    { key: 'tools', label: '工具' },
  ];
  const demoCats = (d) => Array.isArray(d.cats) && d.cats.length ? d.cats : (d.cat ? [d.cat] : []);

  // Full-site links shown next to the section title for their own category.
  const CATEGORY_LINKS = {
    school: { href: 'https://liangz77.cn/teacher-studio/', label: '教师工作台 ↗' },
    college: { href: 'https://liangz77.cn/college/', label: '科研中心 ↗' },
  };

  const FDE_EXTRA_CATS = {
    'fde-influencer-pipeline': ['trade'],
    'fde-logistics-loading': ['trade'],
    'fde-ecommerce-inventory-ads': ['trade'],
    'fde-trade-local-agent': ['trade'],
  };

  const FDE_CASES = [
    [
      'fde-auto-video-editing',
      '智能自动视频剪辑与自建云渲染',
      '剪辑',
      '自动识别素材高光点与钩子点，一次批量生成数百条带配乐、贴纸、动画与字幕的投放视频，并用按需云渲染将单条成本压至 2 分钱以内。',
      '高光识别 → 批量剪辑<br>自建渲染 → 2 分钱/条',
      ['批量生成数百条', { text: '按需云渲染', outline: true }],
      '单条成本 1 毛 3 → 2 分钱以内',
    ],
    [
      'fde-ai-team-transformation',
      'AI 时代研发团队流程与协作改造',
      '协作',
      '打破按模块等接口、等人工测试的协作瓶颈：赋予开发者跨模块「无限开火权」、建成自动化测试闭环，并系统培训业务理解与 AI 开发技巧。',
      '打破壁垒 → 无限开火权<br>自动测试 → 全员提效',
      ['无限开火权', { text: '自动化测试闭环', outline: true }],
      '消除跨模块等待 · 效率与质量双升',
    ],
    [
      'fde-manufacturing-training',
      '制造业新人培训与经验沉淀',
      '培训',
      '把老师傅脑子里的隐性经验，变成嵌在原有培训流程里的知识地图与高频问题自动解答系统。',
      '跟班观察 → 知识地图<br>经验沉淀 → 嵌回培训',
      ['跟班观察 4 个点', { text: '嵌回原流程', outline: true }],
      '制造企业 · 知识传承',
    ],
    [
      'fde-procurement-quote-compare',
      '制造业采购智能比价与到厂成本核算',
      '比价',
      '供应商报价散落在微信、PDF 与表格中，含税、运费、账期口径各异。不改老 ERP，先自动折算真实到厂价、标出缺项异常并生成比价表。',
      '杂乱报价 → 统一口径<br>到厂成本 → 异常预警',
      ['不接老 ERP', { text: '真实到厂成本', outline: true }],
      '采购端 · 帮你少花钱',
    ],
    [
      'fde-order-po-reconciliation',
      '制造业客户订单识别与料号自动核对',
      '录单',
      '客户采购单格式各异、常有改单，料号与计量单位与厂内不一致。自动提取订单明细、映射厂内料号并标红异常行，导出标准录单草稿。',
      '识单提行 → 映射料号<br>拦截异常 → 标准录单',
      ['改单与错料拦截', { text: '零侵入导出', outline: true }],
      '销售内勤 · 少出错省人力',
    ],
    [
      'fde-manufacturing-smart-quoting',
      '制造业快速报价与历史报价检索助手',
      '报价',
      '把散落在复杂表格里的选型定价公式和老师傅历史非标报价沉淀成辅助工具：自动提取询价参数、匹配相似旧单与差异，快速出报价草稿。',
      '参数提取 → 公式核价<br>相似旧单 → 差异比对',
      ['公式核价 + 相似件', { text: '经验防断层', outline: true }],
      '销售端 · 更快接订单',
    ],
    [
      'fde-contract-collection-radar',
      '制造业合同分期回款与质保金雷达',
      '回款',
      '设备与项目制工厂动辄几百份分期合同，预付、发货、验收与质保金常漏催。上传合同、验收单与收款台账，每日自动预警到期与缺证款项。',
      '拆解条款 → 对齐凭证<br>逾期预警 → 催款草稿',
      ['盯住验收款与质保金', { text: '直接关联现金流', outline: true }],
      '回款端 · 更早把钱收回来',
    ],
    [
      'fde-dmv-automation',
      '车管所网办材料自动化审核',
      '网办',
      '面对难以二次开发的老旧业务系统，用 OCR + 大模型 + RPA 自动完成看、读、判、填、搬，代替人工审图与录单。',
      'OCR 识图 → 判核<br>RPA 填表 → 流转',
      ['看·读·判·填·搬', { text: 'OCR + RPA', outline: true }],
      '单件 15 分钟 → 3–5 分钟',
    ],
    [
      'fde-litigation-workflow',
      '诉讼办案工作流与长期案件记忆',
      '诉讼',
      '放弃一次性聊天框，改用案件工作台分析大规模非结构化材料、提炼要件事实，并持续维护长周期案件上下文。',
      '先建案 → 案件图谱<br>持续记忆 → 全程协作',
      ['先建案再交互', { text: '长期项目记忆', outline: true }],
      '百万字材料 1 天梳理 · 效率 +70%',
    ],
    [
      'fde-influencer-pipeline',
      '跨境电商达人营销链路管理',
      '达人',
      '面对「怎么用 AI 赋能」的模糊需求，用调研四问与链路五问重新划分人机边界，把「大海捞针」变成可追踪的链路管理。',
      '调研四问 → 拆链路<br>找配写催 → 谈留给人',
      ['调研四问 · 链路五问', { text: '人机分工红线', outline: true }],
      '履约周期 1 个月 → 18 天',
    ],
    [
      'fde-logistics-loading',
      '跨境物流智能装车与指导图',
      '装车',
      '算得出最优解不代表现场能执行。放弃复杂三维界面，用大模型调度专业算法，输出一张工人站车门口就能照做的装车指导图。',
      '三维装箱 → 截面法<br>算法降维 → 指导图',
      ['截面法 · 指导图', { text: '大模型 + 算法', outline: true }],
      '稳定 ~99 方 · 硬件约 8500 元',
    ],
    [
      'fde-spec-coding',
      '基金公司研发团队 Spec Coding 协作转型',
      '研发',
      '企业里「人人都会用 AI」不等于「团队能用 AI」。通过 Spec 文档共创与角色分工重构，将散落的个人工具升级为团队共用的研发协作方式。',
      '个人工具 → 团队协作<br>文档共创 → 由轻到重',
      ['Spec Coding · 协作重构', { text: '三期共创', outline: true }],
      '可迁移参考：写码 -1/3 · 文档省半',
    ],
    [
      'fde-ecommerce-inventory-ads',
      '跨境电商库存—补货—广告联动',
      '库存',
      '客户起初只问「能不能把 SaaS 和飞书打通」。通过录屏还原整条链路，用中转库 + Agent 串起库存、物流、补货与广告投放。',
      '录屏摸链 → 数据中转<br>识图补货 → 联动广告',
      ['录屏调研 · 中转库', { text: '人机协同', outline: true }],
      '物流识图 4–5 小时 → 1 小时内',
    ],
    [
      'fde-trade-local-agent',
      '外贸企业本地资产整理与能力交付',
      '资产',
      '不搬走企业核心资料，而是把规范和任务包部署到客户本地 Agent。先修内网、当场破冰，再把散落文件变成可检索资产。',
      '修内网 → 建文件关系<br>数据留存 → 能力送入',
      ['数据不出门', { text: '本地 Agent 交付', outline: true }],
      '10 分钟破冰 · 催生十几个新需求',
    ],
    [
      'fde-industrial-procurement',
      '工业企业采购浪费治理与语义检索',
      '采购',
      '从「ERP 不好用」一路追到采购浪费与财务损失，用数据清洗 + 语义检索治理重复录入，并按两周快赢与持续验证推进落地。',
      '追因建链 → 场景打分<br>两周见效 → 持续衡量',
      ['根因追问 · 场景打分', { text: '两周快赢', outline: true }],
      '15 个团队 · 业务确认省钱才算验收',
    ],
  ].map(([key, title, glyph, desc, coverText, cardTags, cardNote]) => ({
    key, title, glyph, desc, cat: 'fde',
    cats: ['fde', ...(FDE_EXTRA_CATS[key] || [])],
    cover: 'fde', coverText,
    typeLabel: 'FDE 实战案例',
    tags: () => cardTags,
    note: () => cardNote, cta: '查看案例',
    open: () => { window.location.href = BASE + '/cases/' + key.replace(/^fde-/, '') + '/'; },
  }));

  const TRADE_CASES = [
    ['customer-email', '客户邮件与跟进', '邮件', '同一客户改了数量、包装和交期要求。接班同事如何读懂来龙去脉，准备一封不乱承诺的回复？'],
    ['quotation', '报价准备与审批', '报价', '工厂报得便宜就能选吗？把不同口径的成本算清，区分内部测算与对客报价。'],
    ['order-validation', '订单核对与录入', '订单', '客户采购单金额没算错，却多了 200 个、改了贸易和付款条款。先拦住，再核对。'],
  ].map(([key, title, glyph, desc]) => ({
    key, title, glyph, desc, cat: 'trade', cover: 'trade',
    typeLabel: '业务模拟 · 预置演示',
    tags: () => ['原始单据', {text: '人工审批', outline: true}],
    note: () => '未连接真实业务系统', cta: '查看案例',
    open: () => { window.location.href = BASE + '/cases/' + key + '/'; },
  }));

  // One public accounting case, kept in the same card shape as the trade ones.
  // Numbers on its page are teaching values, not client data.
  const ACCOUNTING_CASES = [
    ['vat-reconciliation', 'AI 辅助增值税（VAT）对账', '对账', '销售和进货的税算完，还要和发票、账簿、申报表一张张对上。差 20 镑就该停下来查。'],
  ].map(([key, title, glyph, desc]) => ({
    key, title, glyph, desc, cat: 'accounting', cover: 'trade',
    typeLabel: '公开案例 · 四天试点',
    tags: () => ['46 人所 / 4 天', {text: '会计签字', outline: true}],
    note: () => 'Liam Ottley 公开视频', cta: '查看案例',
    open: () => { window.location.href = BASE + '/cases/' + key + '/'; },
  }));

  const TEACHER_TOOLS = [
    {
      key: 'teacher-report', url: CATEGORY_LINKS.school.href + '#report',
      title: '学情单', glyph: '学情',
      desc: '导入成绩，逐个写下老师寄语。批量导出学情单，或分享给家长单独查看。',
      tags: () => ['成绩整理', { text: '家校沟通', outline: true }],
      coverText: '<b>老师寄语</b><br>这次解题步骤更清楚了。<br>下次试试画图验算。',
      cta: '制作学情单',
    },
    {
      key: 'teacher-work', url: CATEGORY_LINKS.school.href + '#work',
      title: '作业讲评', glyph: '讲评',
      desc: '逐条核对英语和语文作文的批注，采纳或修改建议，再预览全班讲评 PPT。',
      tags: () => ['写作练习', { text: '讲评 PPT', outline: true }],
      coverText: '<b>主谓一致</b><br>She <del>like</del> <ins>likes</ins> reading.<br>第三人称单数',
      cta: '查看讲评示例',
    },
    {
      key: 'teacher-exam', url: CATEGORY_LINKS.school.href + '#exam',
      title: '双向细目表', glyph: '试卷',
      desc: '对照数学试卷，为每道题标注知识点和认知层级。查看分值分布，再回填学生的逐题得分。',
      tags: () => ['试卷分析', { text: '逐题评分', outline: true }],
      coverText: '<table><tr><th>知识点</th><th>理解</th><th>应用</th></tr><tr><td>一次函数</td><td>4 分</td><td>6 分</td></tr><tr><td>勾股定理</td><td>3 分</td><td>8 分</td></tr></table>',
      cta: '查看细目表示例',
    },
  ].map((tool) => ({
    ...tool, cat: 'school', cover: 'teacher', typeLabel: '教师工作台',
    note: () => '需登录主站',
  }));

  const DEMOS = [
    ...TEACHER_TOOLS,
    {
      key: 'biba-campus', cat: 'school', url: 'https://liangz77.cn/biba-campus/',
      title: '海嘉学校校园漫游', glyph: '校园', cover: 'campus', typeLabel: '3D 校园漫游',
      desc: '从校门出发，逛逛操场、教室和图书馆。切换到傍晚，看看夕阳下的校园。',
      tags: () => ['自由行走', { text: '场馆导览', outline: true }],
      note: () => 'BIBA · 北京市海嘉学校',
      cta: '进入校园',
    },
    {
      key: 'ai-fill',
      cat: 'school',
      title: 'AI 填表',
      glyph: '填表',
      typeLabel: 'AI 语义匹配',
      cover: 'form',
      desc: '上传 Excel 或粘贴文字，自动填进学生表格。对不上的格子留空，绝不编造。',
      // Use cached template summaries if known; otherwise show generic copy.
      // Never invent a count, or hide this static card while waiting for data.
      tags: (tpls) => [
        tpls.length ? `共 ${tpls.length} 种表格` : '校对后导出',
        { text: 'Excel / CSV / 文字', outline: true },
      ],
      note: (tpls) => tpls.length ? tpls.map((t) => t.name).join(' · ') : '打开后选择表格',
      cta: '开始填写',
      open: () => openFill(),
    },
    {
      // A static page next to this one: no templates, no model call.
      key: 'lesson-plan',
      cat: 'school',
      title: '生成教案',
      glyph: '教案',
      typeLabel: '提示词示例',
      cover: 'slide',
      desc: '一段提示词，生成可以直接上课的 45 分钟教案和 18 页课件。提示词原文可一键复制。',
      tags: () => [
        '45 分钟 · 18 页课件',
        { text: '静态展示', outline: true },
      ],
      note: () => '人教版七上《从百草园到三味书屋》',
      cta: '查看教案',
      open: () => { window.location.href = BASE + '/cases/lesson-plan/'; },
    },
    {
      key: 'essay-review',
      cat: 'school',
      title: '批改作文',
      glyph: '作文',
      typeLabel: '示例 + 实时点评',
      cover: 'essay',
      desc: '看两组作文点评示例，也可粘贴图片或文字。用百字以内，点评一个优点，给出一个建议。',
      tags: () => ['图片 / 文字', { text: '第二人称 · 100 字以内', outline: true }],
      note: () => 'DeepSeek-V4.1 Flash',
      cta: '试试批改作文',
      open: () => { window.location.href = BASE + '/cases/essay-review/'; },
    },
    {
      key: 'math-review',
      cat: 'school',
      title: '数学判卷',
      glyph: '判卷',
      typeLabel: '示例 + 实时判卷',
      cover: 'math',
      desc: '上传或粘贴数学试卷照片，让 AI 逐题核算、判定和批注。也可先看两组预置示例。',
      tags: () => ['上传 / 粘贴图片', { text: '逐题分析', outline: true }],
      note: () => '初一数学 · 需教师复核',
      cta: '查看数学判卷',
      open: () => { window.location.href = BASE + '/cases/math-review/'; },
    },
    {
      key: 'citation-check',
      cat: 'college',
      title: '论文引用假文献核查',
      glyph: '引文',
      typeLabel: 'AI 拆解 + 权威库查证',
      cover: 'citation',
      desc: 'AI 拆引文 + 权威学术库逐条比对，给证据不给定论。查出无中生有条目、张冠李戴 DOI 与年份期刊错位。',
      tags: () => ['Crossref / OpenAlex / DOI', { text: '给证据不给定论', outline: true }],
      note: () => '预置 6 条样本 + 实时核查',
      cta: '介绍与体验',
      open: () => { window.location.href = BASE + '/cases/citation-check/'; },
    },
    {
      key: 'nsfc-radar',
      cat: 'college',
      title: '国自然选题风口与情报雷达',
      glyph: '基金',
      typeLabel: '四源情报 · 自动增量',
      cover: 'nsfc',
      desc: '聚合当年高校公开立项真题、OpenAlex 最新论文 8 位基金号透视、基金委官网滚动专项指南与历年结题底盘，看清哪些选题中了、多少钱、该报哪个口子。',
      tags: () => ['8 位批准号破译', { text: '四层情报 · 定时更新', outline: true }],
      note: () => '内置 5.9 万+ 条真实可溯源记录',
      cta: '介绍与体验',
      open: () => { window.location.href = BASE + '/cases/nsfc-radar/'; },
    },
  ];

  DEMOS.unshift(...FDE_CASES);
  DEMOS.push(...TRADE_CASES, ...ACCOUNTING_CASES, {
    key: 'figure-studio', cat: 'production', cats: ['production', 'college'], cover: 'figure', title: 'Figure Studio · 科研插画',
    glyph: '插画', typeLabel: '在线工作台',
    desc: '内置 5 大专业生物医学绘图 Skill（解剖剖面、3D 剖切对照、跨尺度机制图、BioRender 原生可编辑 SVG、顶刊 3D 封面与分层 PPTX），附准确性自检报告。',
    tags: () => ['5 大专业 Skill', { text: '原生 SVG / 分层 PPTX', outline: true }],
    note: () => '邮箱注册立赠 50 积分（10 分/张）', cta: '介绍与体验',
    open: () => { window.location.href = BASE + '/cases/figure-studio/'; },
  }, {
    key: 'poster-studio', cat: 'production', cats: ['production', 'college'], cover: 'poster', title: 'Poster Studio · 学术海报',
    glyph: '海报', typeLabel: '在线工作台',
    desc: '输入 arXiv 论文链接或上传 PDF / LaTeX 源码，选定版式、画幅、配色与中英文，自动提取论文原图并编译印刷级单页 PDF 与可编辑 LaTeX 源码包，支持多版本微调。',
    tags: () => ['arXiv / PDF 直出', { text: '印刷级 PDF + LaTeX 源码', outline: true }],
    note: () => '新机赠 20 分 · 注册再赠 20 分（10 分/张）', cta: '介绍与体验',
    open: () => { window.location.href = BASE + '/cases/poster-studio/'; },
  }, {
    key: 'motion-studio', cat: 'production', cover: 'motion', title: 'Motion Studio · 动态视频',
    glyph: '动效', typeLabel: '在线工作台',
    desc: '从 24 款参考动效里挑一种风格，定好主题、时长与横竖画幅，在线渲染 1080p 动态视频；还能对着成品按版本继续改细节，直接下载 MP4。',
    tags: () => ['24 款参考风格', { text: '多版本迭代 MP4', outline: true }],
    note: () => '支持 9:16 竖屏 / 16:9 横屏', cta: '介绍与体验',
    open: () => { window.location.href = BASE + '/cases/motion-studio/'; },
  }, {
    key: 'pop-sticker-studio', cat: 'production', cover: 'stickers', title: '波普贴纸工作室',
    glyph: '贴纸', typeLabel: 'Agent Skill', keepTypeEnglish: true, desc: '先画贴纸，再用代码编排动作。同一套素材可以做成滚动互动网页，也可以导出 MP4。',
    tags: () => ['互动网页', { text: '视频', outline: true }],
    note: () => '复制网址即可让 Agent 安装', cta: '介绍与安装',
    open: () => { window.location.href = BASE + '/cases/pop-sticker-studio/'; },
  }, {
    key: 'ink-story-film', cat: 'production', cats: ['production', 'school'], cover: 'ink', title: '水墨视频',
    glyph: '水墨', typeLabel: 'Agent Skill', keepTypeEnglish: true,
    desc: '用几幅静止的插画讲一个故事。先确认分镜，再试听旁白，最后用推拉和横移引导视线。',
    tags: () => ['分镜插画', { text: '视频', outline: true }],
    note: () => '示例：《雪夜访戴》', cta: '介绍与安装',
    open: () => { window.location.href = BASE + '/cases/ink-story-film/'; },
  }, {
    key: 'guizang-ppt-skill', cat: 'production', cats: ['production', 'school'], cover: 'ppt', title: '网页 PPT',
    glyph: '演示', typeLabel: 'Agent Skill', keepTypeEnglish: true,
    desc: '把一篇内容做成能在浏览器里翻页的演示稿。单 HTML 文件，杂志风或瑞士风，自带演讲者模式和备注。',
    tags: () => ['单 HTML 文件', { text: '带演讲模式', outline: true }],
    note: () => '示例：《江雪》十页', cta: '流程与安装',
    open: () => { window.location.href = BASE + '/cases/guizang-ppt-skill/'; },
  }, {
    key: 'chujiao', cat: 'websites', cover: 'chujiao', title: '触角科技官网',
    glyph: '官网', typeLabel: '企业官网 · 双语多风格',
    desc: '面向 XR 与虚拟仿真科技企业的完整官网：访问秒开、产品与方案体系清晰，涵盖 19 个业务专题与 71 篇案例动态，支持中英双语与 5 套主题切换。',
    tags: () => ['打开快 · 体系全', { text: '中英双语 · 5 套主题', outline: true }],
    note: () => 'liangz77.cn/chujiao', cta: '查看介绍',
    open: () => { window.location.href = BASE + '/cases/chujiao/'; },
  });

  DEMOS.push(
    { key: 'wogg', cat: 'tools', title: 'WOGG', url: 'https://www.wogg.cool', price: '每月 19 元' },
    { key: 'ikuuu', cat: 'tools', title: 'iKuuu', url: 'https://ikuuu.top', price: '每月 12 元' },
    { key: 'antigravity', cat: 'tools', title: 'Antigravity', url: 'https://antigravity.google/', kind: '编程助手', desc: 'Google 推出的智能体开发环境与编程助手。' },
    { key: 'codex-app', cat: 'tools', title: 'Codex', url: 'https://developers.openai.com/codex/app/', kind: '编程助手', desc: '在桌面上使用 OpenAI 的编程助手。' },
    { key: 'deepseek-harness', cat: 'tools', title: 'DeepSeek Harness', url: 'https://www.deepseek.com/harness/', kind: 'Agent 框架', desc: '用插件搭建和扩展自己的 DeepSeek 智能体。' },
    { key: 'pi-agent', cat: 'tools', title: 'Pi Agent', url: 'https://pi.dev/', kind: '终端编程助手', desc: '在终端里读写代码，按需添加扩展。' },
    { key: 'paseo', cat: 'tools', title: 'Paseo', url: 'https://paseo.sh/', kind: 'Agent 管理', desc: '从电脑或手机查看和管理多个编程助手。' },
  );

  // The cover art is decoration, not data: the form sketch mirrors the sample
  // the studio itself can load, and the slide is a real exported thumbnail.
  const COVER_FORM = `
    <div class="shot mform"><table>
      <tr><td class="l">姓名</td><td class="f">陈知远</td><td class="l">性别</td><td class="f">男</td></tr>
      <tr><td class="l">民族</td><td class="f">汉族</td><td class="l">学号</td><td class="f">20260312</td></tr>
      <tr><td class="l">住址</td><td class="f" colspan="3">苏州市吴中区宝带西路…</td></tr>
    </table></div>`;

  const COVER_CITATION = `
    <div class="shot refshot" aria-hidden="true">
      <div class="refshot-paper">
        <div class="refshot-bar"></div>
        <div class="refline"><i class="rl-sym ok">✓</i><i class="rl-bar w70"></i></div>
        <div class="refline lit"><i class="rl-sym risk">✕</i><i class="rl-bar w55"></i><i class="rl-tag">DOI 不符</i></div>
        <div class="refline"><i class="rl-sym warn">△</i><i class="rl-bar w62"></i></div>
        <div class="refline"><i class="rl-sym rev">?</i><i class="rl-bar w48"></i></div>
      </div>
    </div>`;

  const COVER_NSFC_RADAR = `
    <div class="shot radarshot" aria-hidden="true">
      <div class="rs-paper">
        <div class="rs-head"><i class="rs-dot"></i><span class="rs-grant"><b class="g1">6</b><b class="g2">26</b><b class="g3">0</b><b class="g4">1001</b></span></div>
        <div class="rs-line w80"></div>
        <div class="rs-line w55 teal"></div>
        <div class="rs-row"><span class="rs-stamp">50万 / 30万</span><i class="rs-line w40 plain"></i></div>
        <div class="rs-bars"><i style="--h:46%"></i><i style="--h:72%"></i><i class="hot" style="--h:100%"></i><i style="--h:40%"></i><i style="--h:58%"></i></div>
      </div>
    </div>`;

  function demoCard(d, tpls) {
    const cats = demoCats(d);
    if (d.cat === 'tools') return `
      <a class="demo" data-demo="${escapeHTML(d.key)}" data-cat="tools" data-cats="${escapeHTML(cats.join(','))}" href="${escapeHTML(d.url)}" target="_blank" rel="noopener noreferrer">
        <div class="body"><div class="tags"><span class="tg">${escapeHTML(d.price || d.kind)}</span></div>
          <h3 class="tool-title"><img src="tool-icons/${escapeHTML(d.key)}.png" width="36" height="36" alt="">${escapeHTML(d.title)}</h3><p>${escapeHTML(d.desc || d.url)}</p>
          <div class="foot"><span>${escapeHTML(d.price ? '价格以官网为准' : new URL(d.url).hostname)}</span><span class="btn btn-b btn-sm">访问网站 ↗</span></div>
        </div>
      </a>`;
    const tags = (d.tags ? d.tags(tpls) : []).map((raw) => {
      const t = typeof raw === 'string' ? { text: raw } : raw;
      return `<span class="tg${t.outline ? ' o' : ''}">${escapeHTML(t.text)}</span>`;
    }).join('');
    const cover = d.cover === 'campus'
      ? '<img class="shot" src="biba-campus.jpg" alt="" width="190" height="117" loading="lazy">'
      : d.cover === 'teacher'
      ? `<div class="shot teacher-shot" aria-hidden="true">${d.coverText}</div>`
      : d.cover === 'chujiao'
      ? '<img class="shot" src="cases/chujiao/poster.jpg" alt="" width="190" height="107" loading="lazy">'
      : d.cover === 'figure'
      ? '<img class="shot" src="cases/figure-studio/poster.jpg" alt="" width="190" height="107" loading="lazy">'
      : d.cover === 'poster'
      ? '<img class="shot" src="cases/poster-studio/poster.jpg" alt="" width="190" height="107" loading="lazy">'
      : d.cover === 'motion'
      ? '<img class="shot" src="cases/motion-studio/poster.jpg" alt="" width="190" height="107" loading="lazy">'
      : d.cover === 'ink'
      ? '<img class="shot" src="cases/ink-story-film/snow-night-visit/poster.jpg" alt="" width="190" height="107" loading="lazy">'
      : d.cover === 'stickers'
      ? '<img class="shot" src="cases/pop-sticker-studio/style-board.jpg" alt="" width="190" height="107" loading="lazy">'
      : d.cover === 'ppt'
      ? '<img class="shot" src="cases/guizang-ppt-skill/jiangxue/poster.jpg" alt="" width="190" height="107" loading="lazy">'
      : d.cover === 'fde'
      ? `<div class="shot" style="padding:22px;background:#fff;border-radius:12px;font-size:14px;line-height:2;white-space:nowrap">${d.coverText || ''}</div>`
      : d.cover === 'trade'
      ? '<div class="shot" style="padding:22px;background:#fff;border-radius:12px;font-size:14px;line-height:2">原始材料 → 整理校验<br>人工确认 → 再往下走</div>'
      : d.cover === 'slide'
      ? '<img class="shot" src="cases/lesson-plan/lesson/thumbs/slide-01.webp?v=553fc7142a8c" alt="" width="190" height="107">'
      : d.cover === 'essay'
        ? '<img class="shot" src="cases/essay-review/essay/example-aunt.png" alt="" width="190" height="107">'
        : d.cover === 'math'
          ? '<img class="shot" src="cases/math-review/math/example-01.png" alt="" width="190" height="107">'
          : d.cover === 'nsfc'
            ? COVER_NSFC_RADAR
            : d.cover === 'citation'
              ? COVER_CITATION
              : COVER_FORM;
    const note = d.note ? d.note(tpls) : '';
    const tag = d.url ? 'a' : 'article';
    const link = d.url ? ` href="${escapeHTML(d.url)}" target="_blank" rel="noopener noreferrer"` : '';
    const action = d.url
      ? `<span class="btn btn-b btn-sm">${escapeHTML(d.cta)} ↗</span>`
      : `<button class="btn btn-b btn-sm" type="button">${escapeHTML(d.cta || '打开')}</button>`;
    return `
      <${tag}${link} class="demo" data-demo="${escapeHTML(d.key)}" data-cat="${escapeHTML(d.cat || '')}" data-cats="${escapeHTML(cats.join(','))}">
        <div class="cover">
          <span class="glyph" aria-hidden="true">${escapeHTML(d.glyph || '')}</span>
          ${cover}
          <span class="type${d.keepTypeEnglish ? ' notranslate' : ''}"${d.keepTypeEnglish ? ' lang="en" translate="no"' : ''}><i></i>${escapeHTML(d.typeLabel || '')}</span>
        </div>
        <div class="body">
          <div class="tags">${tags}</div>
          <h3>${escapeHTML(d.title)}</h3>
          <p>${escapeHTML(d.desc)}</p>
          <div class="foot">
            <span>${escapeHTML(note)}</span>
            ${action}
          </div>
        </div>
      </${tag}>`;
  }

  function renderDemos() {
    const box = $('demoCards');
    const tpls = state.templates || [];
    const items = DEMOS.filter((d) => !d.available || d.available(tpls));
    box.querySelectorAll('[data-demo], .notice').forEach((n) => n.remove());
    $('demoFilters').innerHTML = '';
    if (!items.length) {
      applyFilter();
      return;
    }
    $('demoSoon').insertAdjacentHTML('beforebegin', items.map((d) => demoCard(d, tpls)).join(''));
    // The button has no handler of its own: its click bubbles to the card, so
    // mouse and keyboard land on the same code path exactly once.
    box.querySelectorAll('[data-demo]').forEach((card) => {
      const d = DEMOS.find((x) => x.key === card.dataset.demo);
      if (!d || !d.open) return;
      card.addEventListener('click', () => { saveCatalog(); d.open(tpls); });
    });
    renderFilters(items);
  }

  // Pills exist only for categories that have a card, and the count is the
  // number of cards that actually rendered — never a number typed by hand.
  function renderFilters(items) {
    const box = $('demoFilters');
    const counts = {};
    items.forEach((d) => { demoCats(d).forEach((c) => { counts[c] = (counts[c] || 0) + 1; }); });
    const cats = DEMO_CATS.filter((c) => c.key === 'all' || counts[c.key]);
    if (!cats.some((c) => c.key === state.filter)) state.filter = cats[0]?.key || 'school';
    box.innerHTML = cats.map((c) => {
      const on = c.key === state.filter;
      const label = c.key === 'all' ? `${c.label} · ${items.length}` : c.label;
      return `<button type="button" class="${on ? 'on' : ''}" data-cat="${c.key}" aria-pressed="${on}">${escapeHTML(label)}</button>`;
    }).join('');
    box.querySelectorAll('button[data-cat]').forEach((b) => {
      b.addEventListener('click', () => { state.filter = b.dataset.cat; history.replaceState(null, '', '#' + state.filter); applyFilter(); });
    });
    applyFilter();
  }

  const FDE_EXP_CATS = ['全部', '客户沟通与对齐', '现场调研与拆解', '边界与场景筛选', '产品形态与交付', '商务与长期复购'];
  const FDE_EXPERIENCES = [
    {
      cat: '客户沟通与对齐',
      title: '接到「怎么用 AI 赋能」，先抛标准四问再谈技术',
      action: '反问四句：业务现在怎么跑（流程）？哪个环节最慢（瓶颈）？谁每天最累（负荷）？哪里最容易出错（质量风险）？',
      why: '把宽泛的「AI 赋能」翻译成可诊断的业务痛点，避免一上来陷入技术自嗨。',
    },
    {
      cat: '客户沟通与对齐',
      title: '上中下全访谈；大会定共识，会前一对一解分歧',
      action: '从老板、部门负责人到一线小组逐层聊；涉及跨部门流程调整，提前找各利益相关方单独沟通再开大会。',
      why: '老板给战略目标，一线才知道「每天到底卡在哪里」；很多部门冲突不会在大会上说出口。',
    },
    {
      cat: '客户沟通与对齐',
      title: '先消一线抵触，遇到规则灰区只呈数据不代裁决',
      action: '进场就讲清「系统是来帮忙的，不是来换人的」；遇到过去人工尺度的灰区，客观列出不同尺度下的异常量与业务量，交业务负责人拍板。',
      why: '既避免一线把 AI 当成裁员威胁而抵制，也避免 FDE 越权替业务背管理责任。',
    },
    {
      cat: '客户沟通与对齐',
      title: '没有标准答案时，坦诚暴露不确定性、小步共创',
      action: '面对尚无统一标准的新场景，先做出 70–80 分分块抛出、逐块确认，按真实反馈快速校准。',
      why: '假装手握 100 分方案闭门憋大招，上线往往与真实预期脱节；小步共创反而更快建立信任。',
    },
    {
      cat: '现场调研与拆解',
      title: '不盲信访谈与汇报：用「跟班四点」和「录屏演示」看现场',
      action: '跟员工走完一天只记四点：停下来的点、去问别人的点、重复出现的点、老师傅才做得对的点；系统操作类让客户录屏演示，并随时按现场真实水平升降级方案。',
      why: '员工在会议室里说不全日常细节，企业自述水平也常与现场有落差，亲眼看到的动作才可靠。',
    },
    {
      cat: '现场调研与拆解',
      title: '追问三连啃透旧流程，把抱怨一路连到财务损失',
      action: '听到「系统不好用 / 效率低」，连追「为什么 → 然后呢 → 最终影响了什么」，画出从操作摩擦到真实成本/损失的因果链。',
      why: '不做底层流程拆解的「脏活累活」，后面的 AI 往往只是在错误的问题上做得更漂亮。',
    },
    {
      cat: '现场调研与拆解',
      title: '沿业务链路做「五问」，把人工动作拆到动词层',
      action: '沿完整链路每步追问：谁做？输入？输出？什么判断？哪些必须人做？再把重复工作拆成动词（如看、读、判、填、搬）。',
      why: '拆到动作与动词层，该用 OCR、规则、大模型还是 RPA 会自然浮现，不用硬凑技术。',
    },
    {
      cat: '现场调研与拆解',
      title: '把「现场可执行性」当第一约束',
      action: '任何优化方案先过四问：从哪开始放？顺序合理吗？要不要钻进设备或车厢？符合安全与现场习惯吗？',
      why: '算法算得出最优解不代表一线能照着做；脱离现场环境的「完美方案」最终会被退回人工。',
    },
    {
      cat: '边界与场景筛选',
      title: 'AI 与人重新分工：三条红线 + 一句信任边界',
      action: '高频重复 → AI；明确规则/可判定状态 → 系统自动化；依赖信任、关系与微妙商务判断 → 人。直接问骨干：「哪些地方即使省了时间，你们也不放心？」',
      why: '高价值客户/关键决策上「一句话说错的损失」远超省下的人力，不放心的环节必须留给人终审。',
    },
    {
      cat: '边界与场景筛选',
      title: '正式构建前先多维打分，排掉四类「能做但落地会死」的坑',
      action: '开工前逐项核查：数据是否存在？老系统是否允许写回？业务是否愿系统被碰？一线是否信任 AI 输出？再请业务代表投票排优先级。',
      why: '技术能跑通不等于业务能上线，提前排雷比写完代码返工便宜十倍。',
    },
    {
      cat: '边界与场景筛选',
      title: '坚持「由轻到重」，数据合规第一周前置查清',
      action: '除非有明确合规硬要求，拒绝一上来就买一体机、微调模型或推翻旧系统；跨境/敏感数据项目第一周查清出境、留存、账号权限与部署要求。',
      why: '先用最小改动验证业务价值，避免重资产投入后才发现数据拿不到或 ROI 算不过来。',
    },
    {
      cat: '产品形态与交付',
      title: '长期项目别做成聊天框，要给承载上下文的「容器」',
      action: '先分清是一次性问答还是长期项目；后者必须提供专属工作台（先建档/建案、再交互），持续跟踪历史事件并维护知识库。',
      why: '复杂长周期项目每次提问都重述背景反而增加负担，容器化才能让 AI 持续陪伴全过程。',
    },
    {
      cat: '产品形态与交付',
      title: '嵌回既有流程与系统，首次使用即见价值',
      action: '尽量复用企业原有平台，不另起独立新入口；老旧系统改不动时用 OCR + RPA 外围串联。用户首次上手不靠长篇培训，直接上传一份真实材料当场出结果。',
      why: '独立新工具极易闲置；让员工在熟悉环境里第一眼见到真实产出，胜过任何说教。',
    },
    {
      cat: '商务与长期复购',
      title: '先摘两周见效的低垂果实，找「利他」切口拉高接受度',
      action: '从历史数据建基线，优先挑几周甚至两周就能让业务见到初步结果的切口；尽量包含能让对方生态伙伴也受益的功能（如帮合作方生成脚本）。',
      why: '拖几个月没结果会迅速耗尽客户耐心；早见效 + 利他切口能把阻力变成推动力。',
    },
    {
      cat: '商务与长期复购',
      title: '调研清单直通验收题，允许中途反复校准',
      action: '把前期调研统计出的高频问题直接留作测试集和验收题，小范围跑出基线后双方共定验收线；中途发现问题定义偏差或范围铺大立刻缩回重校。',
      why: '让验收标准成为业务沟通的一部分，避免「技术达标但客户不认账」，为二期复购打好底子。',
    },
  ];
  let fdeSubtab = 'cases';
  let fdeExpFilter = '全部';
  let searchQuery = '';

  function searchTerms() {
    return searchQuery.trim().toLowerCase().split(/\s+/).filter(Boolean);
  }
  function matchesTerms(haystack, terms) {
    const h = haystack.toLowerCase();
    return terms.every((t) => h.includes(t));
  }
  function demoSearchText(d, tpls) {
    const tags = (d.tags ? d.tags(tpls) : []).map((t) => typeof t === 'string' ? t : t.text).join(' ');
    const note = d.note ? d.note(tpls) : '';
    const catLabel = demoCats(d).map((k) => (DEMO_CATS.find((c) => c.key === k) || {}).label || '').filter(Boolean).join(' ');
    return [d.title, d.desc, d.glyph, d.typeLabel, d.kind, d.price, tags, note, catLabel].filter(Boolean).join(' ');
  }

  function renderFdeExp(overrideRows) {
    const tabs = $('fdeExpTabs');
    const list = $('fdeExpList');
    if (!tabs || !list) return;
    const searching = Array.isArray(overrideRows);
    tabs.hidden = searching;
    if (!searching) {
      tabs.innerHTML = FDE_EXP_CATS.map((cat) => {
        const on = cat === fdeExpFilter;
        return `<button type="button" class="${on ? 'on' : ''}" data-exp-cat="${escapeHTML(cat)}" aria-pressed="${on}">${escapeHTML(cat)}</button>`;
      }).join('');
      tabs.querySelectorAll('button[data-exp-cat]').forEach((b) => {
        b.addEventListener('click', () => { fdeExpFilter = b.dataset.expCat; renderFdeExp(); });
      });
    }
    const rows = searching
      ? overrideRows
      : (fdeExpFilter === '全部' ? FDE_EXPERIENCES : FDE_EXPERIENCES.filter((x) => x.cat === fdeExpFilter));
    list.innerHTML = rows.map((item, idx) => `
      <li class="fde-exp-item">
        <span class="fde-exp-no">${String(idx + 1).padStart(2, '0')}</span>
        <div class="fde-exp-main">
          <div class="fde-exp-head">
            <h4>${escapeHTML(item.title)}</h4>
            <span class="tg exp-tg" data-exp-tag="${escapeHTML(item.cat)}">${escapeHTML(item.cat)}</span>
          </div>
          <p class="fde-exp-action"><strong>怎么做：</strong>${escapeHTML(item.action)}</p>
          <p class="fde-exp-why"><strong>为什么：</strong>${escapeHTML(item.why)}</p>
        </div>
      </li>`).join('');
  }

  function initFdeSubtabs() {
    const bar = $('fdeSubtabs');
    if (!bar) return;
    bar.querySelectorAll('button[data-fde-tab]').forEach((btn) => {
      btn.addEventListener('click', () => {
        fdeSubtab = btn.dataset.fdeTab;
        applyFilter();
      });
    });
  }

  function renderCategoryLink(searching) {
    const link = $('categoryLink');
    if (!link) return;
    const target = searching ? null : CATEGORY_LINKS[state.filter];
    if (!target) { link.hidden = true; return; }
    link.href = target.href;
    link.textContent = target.label;
    link.hidden = false;
  }

  function applyFilter() {
    saveCatalog();
    const terms = searchTerms();
    renderCategoryLink(terms.length > 0);
    const subtabs = $('fdeSubtabs');
    const cardsBox = $('demoCards');
    const engage = $('fdeEngage');
    const exp = $('fdeExp');
    const emptyEl = $('searchEmpty');
    if (terms.length) {
      const tpls = state.templates || [];
      let caseHits = 0;
      if (subtabs) subtabs.hidden = true;
      if (cardsBox) cardsBox.hidden = false;
      cardsBox.querySelectorAll('[data-demo]').forEach((card) => {
        const d = DEMOS.find((x) => x.key === card.dataset.demo);
        const ok = !!d && matchesTerms(demoSearchText(d, tpls), terms);
        card.hidden = !ok;
        card.style.order = '';
        if (ok) caseHits++;
      });
      $('demoSoon').hidden = true;
      if (engage) engage.hidden = true;
      const expHits = FDE_EXPERIENCES.filter((x) => matchesTerms(x.cat + ' ' + x.title + ' ' + x.action + ' ' + x.why, terms));
      if (exp) {
        exp.classList.remove('fde-subview');
        exp.hidden = expHits.length === 0;
        if (!exp.hidden) renderFdeExp(expHits);
      }
      $('categoryTitle').textContent = `搜索「${searchQuery.trim()}」· ${caseHits} 个案例，${expHits.length} 条经验`;
      if (emptyEl) {
        emptyEl.hidden = caseHits > 0 || expHits.length > 0;
        if (!emptyEl.hidden) emptyEl.textContent = `没有找到与「${searchQuery.trim()}」相关的案例或经验。`;
      }
      $('demoFilters').querySelectorAll('button[data-cat]').forEach((b) => {
        b.classList.remove('on');
        b.setAttribute('aria-pressed', 'false');
      });
      return;
    }
    if (emptyEl) emptyEl.hidden = true;
    const isFde = state.filter === 'fde';
    $('categoryTitle').textContent = ({ fde: 'FDE · 深入业务现场的 AI 落地', school: '学校 · 备课、批改与校园导览', college: '高校 · 科研选题、论文核查与绘图', trade: '外贸 · 把一笔生意往前推进', accounting: '会计 · 把每月的税对平', production: '制作 · 从素材到作品', websites: '网站 · 企业官网与品牌站点案例', tools: '工具 · 常用网址' })[state.filter];
    if (subtabs) {
      subtabs.hidden = !isFde;
      subtabs.querySelectorAll('button[data-fde-tab]').forEach((b) => {
        const on = b.dataset.fdeTab === fdeSubtab;
        b.classList.toggle('on', on);
        b.setAttribute('aria-selected', on ? 'true' : 'false');
      });
    }
    if (cardsBox) cardsBox.hidden = isFde && fdeSubtab !== 'cases';
    cardsBox.querySelectorAll('[data-demo]').forEach((card) => {
      const cats = (card.dataset.cats || card.dataset.cat || '').split(',').filter(Boolean);
      const visible = state.filter === 'all' || cats.includes(state.filter);
      card.hidden = !visible;
      card.style.order = (visible && state.filter !== 'all' && card.dataset.cat !== state.filter) ? '1' : '';
    });
    // The "next up" slot is a placeholder, not a demo: it is never counted and
    // only shows while everything is on screen.
    $('demoSoon').hidden = state.filter !== 'all';
    if (engage) {
      engage.classList.toggle('fde-subview', isFde);
      engage.hidden = !(isFde && fdeSubtab === 'pricing');
    }
    if (exp) {
      exp.classList.toggle('fde-subview', isFde);
      exp.hidden = !(isFde && fdeSubtab === 'experience');
      if (!exp.hidden) renderFdeExp();
    }
    $('demoFilters').querySelectorAll('button[data-cat]').forEach((b) => {
      const on = b.dataset.cat === state.filter;
      b.classList.toggle('on', on);
      b.setAttribute('aria-pressed', on ? 'true' : 'false');
    });
  }

  function initSearch() {
    const box = $('searchBox');
    const toggle = $('searchToggle');
    const input = $('searchInput');
    const mirror = $('searchMirror');
    const clear = $('searchClear');
    if (!box || !toggle || !input || !mirror || !clear) return;

    function resizeInput() {
      if (!box.classList.contains('open')) { input.style.width = ''; return; }
      mirror.textContent = input.value || input.placeholder;
      const maxW = Math.min(340, Math.max(120, Math.floor(window.innerWidth * 0.46)));
      const w = Math.max(112, Math.min(maxW, Math.ceil(mirror.offsetWidth) + 14));
      input.style.width = w + 'px';
    }
    function openBox() {
      box.classList.add('open');
      toggle.setAttribute('aria-expanded', 'true');
      resizeInput();
      input.focus();
    }
    function closeBox() {
      box.classList.remove('open');
      toggle.setAttribute('aria-expanded', 'false');
      input.style.width = '';
    }
    function setQuery(val) {
      searchQuery = val;
      clear.hidden = !val;
      resizeInput();
      applyFilter();
    }

    toggle.addEventListener('click', () => {
      if (box.classList.contains('open') && !input.value.trim()) closeBox();
      else openBox();
    });
    input.addEventListener('input', () => setQuery(input.value));
    clear.addEventListener('click', () => {
      input.value = '';
      setQuery('');
      closeBox();
    });
    input.addEventListener('keydown', (e) => {
      if (e.key === 'Escape') {
        input.value = '';
        setQuery('');
        input.blur();
        closeBox();
      }
    });
    input.addEventListener('blur', () => {
      if (!input.value.trim()) closeBox();
    });
    window.addEventListener('resize', resizeInput);
    $('demoFilters')?.addEventListener('click', (e) => {
      if (e.target.closest('button[data-cat]') && searchQuery) {
        input.value = '';
        searchQuery = '';
        clear.hidden = true;
        closeBox();
      }
    });
  }

  // One entry point for every "fill a form" affordance on the page: the nav
  // link, 开始填表 and the AI 填表 card all land here.
  let openingFill = false;
  async function openFill() {
    // Already filling? Don't throw away the current sheet.
    if (!$('studio').hidden) {
      window.scrollTo({ top: 0, behavior: 'smooth' });
      return;
    }
    if (openingFill) return;
    openingFill = true;
    try {
      if (!await loadState()) return;
      if (!state.templates.length) { toast('暂时没有可用的表格。'); return; }
      await openStudio(pickTemplate(state.templates).slug, { autoDemo: true, stateReady: true });
    } finally { openingFill = false; }
  }

  // A bookmarked hash wins; otherwise the first template in the folder opens.
  function pickTemplate(tpls) {
    const wanted = slugFromHash();
    const list = tpls || state.templates;
    if (wanted && list.some((t) => t.slug === wanted)) return list.find((t) => t.slug === wanted);
    return list[0];
  }

  // --- sample data ----------------------------------------------------------
  const demoDate = () => {
    const d = new Date();
    const pad = (n) => String(n).padStart(2, '0');
    return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`;
  };

  // The sample is a whitelist, not a rule engine: only the fields named here
  // get a value and every other cell stays empty, so the sheet reads like a
  // form a parent filled halfway instead of a fabricated student record.
  const DEMO_ADDRESS = '江苏省苏州市吴中区长桥街道宝带西路 218 号 6 幢 502 室';
  const DEMO_STUDENT = '陈知远';
  const DEMO_FATHER = '陈立国';
  const DEMO_MOTHER = '周雅琴';
  // Placeholder numbers: a real-looking prefix with an all-zero subscriber
  // part, which no carrier hands out, so nothing here reaches a person.
  const DEMO_FATHER_PHONE = '138-0000-0000';
  const DEMO_MOTHER_PHONE = '139-0000-0000';

  // Labels are shared between the two templates, so one table fills both. A
  // value whose label is absent from a template is simply never looked up.
  const DEMO_VALUES = {
    // 学生入学登记表 / 信息采集表 共有的身份项
    '姓名': DEMO_STUDENT,
    '性别': '男',
    '出生年月': '2013年4月',
    '民族': '汉族',
    '学号': '20260312',
    '班主任': '刘敏',

    // 入学登记表专属
    '登记姓名': DEMO_STUDENT,
    '毕业学校': '苏州市吴中区城南小学',
    '身高': '152cm',
    '详细家庭住址': DEMO_ADDRESS,
    '小学担任职务': '学习委员',
    '特长': '围棋、书法',
    '家庭主要经济来源': '父母工资收入',
    '家庭成员1关系': '父亲',
    '家庭成员2关系': '母亲',
    '家庭成员1手机号码1': DEMO_FATHER_PHONE,
    '家庭成员2手机号码1': DEMO_MOTHER_PHONE,

    // 信息采集表专属
    '登记日期': demoDate,
    '年龄': '13',
    '籍贯': '江苏苏州',
    '是否独子': '是',
    '户口所在地': '江苏省苏州市吴中区',
    '现居地址': DEMO_ADDRESS,
    '曾就读学校1起止年月': '2019年9月—2026年6月',
    '曾就读学校1名称': '苏州市吴中区城南小学',
    '现就读班级': '初一（3）班',
    '入学年月': '2026年9月',
    '健康状况': '良好',
    '是否有不适于运动的疾病': '否',
    '兴趣爱好第一行': '阅读、天文',
    '个人特长第一行': '围棋、书法',

    // 家庭成员 1 / 2（两张表编号对应的称谓不同）
    '家庭成员1姓名': DEMO_FATHER,
    '家庭成员1称谓': '父亲',
    '家庭成员1年龄': '43',
    '家庭成员1工作单位': '苏州华远精密机械有限公司',
    '家庭成员1职业': '工程师',
    '家庭成员1联系电话': DEMO_FATHER_PHONE,
    '家庭成员2姓名': DEMO_MOTHER,
    '家庭成员2称谓': '母亲',
    '家庭成员2年龄': '41',
    '家庭成员2工作单位': '苏州市吴中区实验小学',
    '家庭成员2职业': '教师',
    '家庭成员2联系电话': DEMO_MOTHER_PHONE,
  };

  function demoValueFor(f) {
    const label = (f.label || '').trim();
    const raw = DEMO_VALUES[label];
    if (raw === undefined) return '';
    const v = typeof raw === 'function' ? raw() : raw;
    // A radio group only accepts its own labels; anything else would leave the
    // group unusable, so an unknown answer drops the cell back to empty.
    if (f.kind === 'choice') {
      const opts = f.options || [];
      return opts.includes(v) ? v : '';
    }
    return v || '';
  }

  function demoValues(fields) {
    const out = {};
    (fields || []).forEach((f) => {
      const v = demoValueFor(f);
      if (v) out[f.id] = v;
    });
    return out;
  }

  // A sample has to read like the material a parent actually sends: a few
  // sentences in their own words, never the form's own labels. Mirroring the
  // labels would hide the one thing the demo exists to show, which is the
  // model reading prose and finding the right cells by itself.
  function demoSourceText() {
    return [
      '示例资料（虚构，仅用于演示）',
      '',
      `孩子叫${DEMO_STUDENT}，男孩，2013 年 4 月出生，汉族，今年 13 岁，` +
        '独生子，在苏州出生长大，籍贯苏州。今年 9 月刚上初一（3）班，' +
        '学号 20260312，班主任是刘敏老师。',
      '',
      '小学念的是苏州市吴中区城南小学，2019 年 9 月入学，2026 年 6 月毕业，' +
        '毕业那会儿身高 152 厘米，在班上当过学习委员。',
      '',
      `我们家住${DEMO_ADDRESS}，户口也在吴中区。` +
        `爸爸${DEMO_FATHER}，43 岁，在苏州华远精密机械有限公司做工程师，手机 ${DEMO_FATHER_PHONE}。` +
        `妈妈${DEMO_MOTHER}，41 岁，在苏州市吴中区实验小学当老师，手机 ${DEMO_MOTHER_PHONE}。`,
      '',
      '孩子平时喜欢看书、看星星，围棋和书法练了几年。' +
        '家里收入就靠我们俩的工资。身体一直挺好，没有什么不能上体育课的毛病。',
      '',
      `今天是 ${demoDate()}，表是班主任发的，晚上填好交回去。`,
    ].join('\n');
  }

  // Every filled cell has to be sayable from the text above: a value the
  // sample never mentions would be the model inventing, which is the one
  // thing this demo promises it does not do.

  // The sample goes into the material pane only. The sheet stays empty until
  // the model fills it, because the thing worth watching is the model reading
  // prose and choosing the cells itself; a pre-painted sheet would show the
  // result and hide the work.
  function fillDemo() {
    if (!state.current) return;
    $('pasteBox').value = demoSourceText();
    state.draft.text = $('pasteBox').value;
    state.demo = false;
    setStatus('', '');
    toast('示例资料已放进左边，点「开始 AI 填写」看看它怎么填表');
  }

  // An AI fill that reproduces the sample is still a sample: the export keeps
  // its marker even though none of those cells was typed by hand.
  function isSampleFill(sess) {
    if (!state.current) return false;
    const values = (sess && sess.values) || {};
    const sample = demoValues(state.current.fields);
    const ids = Object.keys(values).filter((id) => String(values[id] || '').trim());
    if (!ids.length) return false;
    return ids.every((id) => String(values[id]).trim() === String(sample[id] || '').trim());
  }

  // Any real input drops the sample state: once a cell no longer holds the
  // generated value the sheet is the user's own work and the export is theirs.
  function clearDemo() {
    if (!state.demo) return;
    state.demo = false;
  }

  // --- studio ---------------------------------------------------------------
  // The header is shared between the list and the studio, so it has to say
  // where the reader is: the home list shows only the logo and the site link,
  // while a case has one explicit return control in the top-right corner.
  function setNav(which) {
    const home = which === 'home';
    document.body.classList.toggle('is-home', home);
    $('backBtn').hidden = home;
    $('homeSiteLink').hidden = !home;
    const navRight = $('homeNavRight');
    if (navRight) navRight.hidden = !home;
  }

  // A template is openable from the URL, so a teacher can bookmark one form
  // instead of walking through the list every time.
  function slugFromHash() {
    return decodeURIComponent((location.hash || '').replace(/^#\/?/, ''));
  }

  async function openStudio(slug, opts = {}) {
    const { sessionId = '', draft = null, autoDemo = false, stateReady = false } = opts;
    if (!stateReady && !await loadState()) return;
    if (!state.templates.some(t => t.slug === slug)) { toast('这张表格已不可用，请重新选择。'); return; }
    let data;
    try {
      data = await api('/api/templates/' + encodeURIComponent(slug));
    } catch (e) { toast(e.message); return; }

    state.current = data;
    state.sessionId = '';
    state.values = {};
    state.dirty = false;
    state.demo = false;
    if (slugFromHash() !== slug) history.replaceState(null, '', '#' + encodeURIComponent(slug));
    $('studio').hidden = false;
    $('app').hidden = true;
    setNav('fill');
    window.scrollTo({ top: 0 });

    resetPanel();
    if (draft) restoreDraft(draft);
    renderTplSwitch();
    mountPaper(data.html);
    // Both export and save work on a hand-filled form too: they create a
    // session on first use instead of waiting for an AI fill.
    $('exportBtn').disabled = false;
    $('saveBtn').disabled = true;
    $('fillPill').hidden = true;
    $('warnBox').hidden = true;

    if (sessionId) {
      try {
        const res = await api('/api/sessions/' + encodeURIComponent(sessionId));
        applySession(res.session);
      } catch (e) { toast(e.message); }
    } else if (autoDemo) {
      // Only a direct entry gets the sample: switching forms must leave the
      // sheet empty, or a stale sample is one click away from being exported.
      fillDemo();
    }
    fitPaper();
  }

  function closeStudio() {
    state.filter = 'school';
    $('studio').hidden = true;
    $('app').hidden = false;
    setNav('home');
    history.replaceState(null, '', '#' + state.filter);
    state.current = null;
    state.doc = null;
    state.demo = false;
    // The cards and their cached metadata are already here; no return fetch.
    applyFilter();
    window.scrollTo({ top: 0 });
    document.querySelector('#demoFilters [data-cat="school"]')?.focus({ preventScroll: true });
  }

  // The tab list is built from /api/state, so a file added to templates/
  // appears here without any front-end change.
  function renderTplSwitch() {
    const box = $('tplSwitch');
    const many = state.templates.length > 1;
    box.hidden = !many;
    $('tplSwitchNote').hidden = !many;
    if (!many) {
      box.innerHTML = '';
      // With one form the tab list is gone, so the bar still has to say which
      // form is open; with several the tabs say it and the bar stays generic.
      $('studioTitle').textContent = (state.current && state.current.name) || 'AI 填表';
      return;
    }
    $('studioTitle').textContent = 'AI 填表';
    box.innerHTML = state.templates.map((t) => {
      const on = !!state.current && state.current.slug === t.slug;
      return `<button type="button" role="tab" class="tpl-tab${on ? ' on' : ''}" data-slug="${escapeHTML(t.slug)}" aria-selected="${on ? 'true' : 'false'}">${escapeHTML(t.name)}<small>· ${escapeHTML(String(t.fieldCount))} 字段</small></button>`;
    }).join('');
    box.querySelectorAll('button[data-slug]').forEach((b) => {
      b.addEventListener('click', () => {
        if (state.current && b.dataset.slug === state.current.slug) return;
        switchTemplate(b.dataset.slug);
      });
    });
  }

  async function switchTemplate(slug) {
    if (!state.current || slug === state.current.slug) return;
    if (state.dirty && !confirm('当前表格有未保存的修改，切换会丢失，继续吗？')) return;
    // Two forms ask about the same student from different angles; making the
    // teacher re-upload the file after every switch would be the wrong kind of
    // clean slate. Answers are dropped, the material is not. Passing the draft
    // also keeps the sample data out of the switched-to form.
    const draft = captureDraft();
    await openStudio(slug, { draft });
  }

  function resetPanel() {
    $('pasteBox').value = '';
    $('fileInput').value = '';
    $('dzSub').textContent = '支持 .xlsx / .csv / .txt，最大 8MB';
    $('dropzone').classList.remove('has-file');
    state.draft = { file: null, text: '' };
    setStatus('', '');
  }

  // What the user gave us lives in the panel, so a switch has to copy it out
  // before resetPanel runs and put it back into the fresh panel afterwards.
  function captureDraft() {
    return {
      file: ($('fileInput').files && $('fileInput').files[0]) || null,
      text: $('pasteBox').value || '',
    };
  }

  function restoreDraft(draft) {
    state.draft = draft || { file: null, text: '' };
    $('pasteBox').value = state.draft.text;
    if (state.draft.file) {
      // input.files is read-only; a DataTransfer is the script-side way in.
      const dt = new DataTransfer();
      dt.items.add(state.draft.file);
      $('fileInput').files = dt.files;
    } else {
      $('fileInput').value = '';
    }
    // Reuse the change handler so #dzSub and the dropzone highlight follow.
    $('fileInput').dispatchEvent(new Event('change'));
  }

  function mountPaper(html) {
    const frame = $('paper');
    const doc = frame.contentDocument || frame.contentWindow.document;
    doc.open();
    doc.write(html);
    doc.close();
    state.doc = doc;
    decorateFrame();
    // The frame is a document we control: every slot becomes editable and
    // reports back, so the parent never has to know the form's layout.
    bindSlots();
    fitPaper();
    setTimeout(fitPaper, 60);
  }

  function decorateFrame() {
    const doc = state.doc;
    if (!doc || !doc.head) return;
    const style = doc.createElement('style');
    style.textContent = `
      [data-field-id] { position: relative; transition: background .15s ease; }
      [data-field-id]:hover { background: #eef2fb !important; }
      [data-field-id]:focus { outline: 2px solid #24408e !important; outline-offset: -2px; background: #f2f5fd !important; }
      [data-field-id].ai-filled { background: #f1f5fc; }
      .choices[data-field-id] { background: transparent; }
      .choices[data-field-id].ai-filled { background: #f1f5fc; }
      @media print {
        [data-field-id].ai-filled { background: transparent !important; }
        [data-field-id]:hover { background: transparent !important; }
      }`;
    doc.head.appendChild(style);
  }

  function bindSlots() {
    const doc = state.doc;
    if (!doc) return;
    const slots = doc.querySelectorAll('[data-field-id]');
    slots.forEach((el) => {
      const id = el.getAttribute('data-field-id');
      if (el.getAttribute('data-field-kind') === 'choice') {
        el.querySelectorAll('input[type="radio"]').forEach((r) => {
          r.addEventListener('change', () => {
            if (!r.checked) return;
            setValue(id, r.value, { fromFrame: true });
            el.classList.add('ai-filled');
          });
        });
        return;
      }
      el.setAttribute('contenteditable', 'true');
      el.addEventListener('focus', () => {
        const ph = el.getAttribute('data-placeholder') || '';
        if (ph && (el.innerText || '').trim() === ph) el.textContent = '';
      });
      const read = () => {
        const text = (el.innerText || '').replace(/\u00a0/g, ' ').replace(/\n+$/, '').trim();
        return text === (el.getAttribute('data-placeholder') || '') ? '' : text;
      };
      el.addEventListener('input', () => setValue(id, read(), { fromFrame: true }));
      el.addEventListener('blur', () => {
        const text = read();
        if (text !== (state.values[id] || '')) setValue(id, text, { fromFrame: true });
      });
    });
  }

  function setValue(id, text, opts = {}) {
    // A keystroke in the sheet means the generated sample is being replaced,
    // even when the text happens to match what was already there.
    if (opts.fromFrame) clearDemo();
    const clean = String(text || '');
    if ((state.values[id] || '') === clean) return;
    state.values[id] = clean;
    state.dirty = true;
    $('saveBtn').disabled = !state.sessionId;
    if (!opts.fromFrame) paintField(id);
  }

  function paintField(id) {
    const doc = state.doc;
    if (!doc) return;
    const el = doc.querySelector(`[data-field-id="${id}"]`);
    if (!el) return;
    const val = state.values[id] || '';
    const placeholder = el.getAttribute('data-placeholder') || '';
    if (el.getAttribute('data-field-kind') === 'choice') {
      el.querySelectorAll('input[type="radio"]').forEach((r) => { r.checked = (r.value === val); });
    } else {
      const shown = (el.innerText || '').trim();
      if (val === '' && placeholder !== '') {
        // An empty answer restores the template's own caption (照片), not a
        // blank cell: the form is printed, and that caption belongs on it.
        if (shown !== placeholder) el.textContent = placeholder;
      } else if (shown !== val.trim()) {
        el.textContent = val;
      }
    }
    el.classList.toggle('ai-filled', val !== '');
  }

  function applyValues(values) {
    state.values = Object.assign({}, values);
    Object.keys(state.values).forEach((id) => paintField(id));
  }

  function applySession(sess) {
    if (!sess) return;
    state.sessionId = sess.id;
    applyValues(sess.values || {});
    state.dirty = false;
    $('saveBtn').disabled = true;
    $('exportBtn').disabled = false;
    const pill = $('fillPill');
    pill.hidden = false;
    if (sess.status === 'filled') {
      const n = Object.keys(sess.values || {}).length;
      const total = state.current ? state.current.fields.length : 0;
      pill.className = 'fpill';
      pill.textContent = `AI 填了 ${n}/${total} 项`;
      setStatus('ok', `AI 已填写 <b>${n}</b> 项（共 ${total} 项），其余留空。请核对后导出。`);
    } else if (sess.status === 'manual') {
      // A hand-filled form is a normal outcome, not a failure: say so plainly
      // and leave the status line alone so it does not wipe a real message.
      const n = Object.keys(sess.values || {}).length;
      const total = state.current ? state.current.fields.length : 0;
      pill.className = 'fpill manual';
      pill.textContent = `手动填写 ${n}/${total} 项`;
    } else {
      pill.className = 'fpill fail';
      pill.textContent = statusLabel[sess.status] || sess.status;
      if (sess.error) setStatus('err', escapeHTML(sess.error));
    }
    if (sess.warnings && sess.warnings.length) {
      $('warnBox').hidden = false;
      $('warnBox').innerHTML = '<ul>' + sess.warnings.map((w) => `<li>${escapeHTML(w)}</li>`).join('') + '</ul>';
    } else {
      $('warnBox').hidden = true;
    }
  }

  function collectValues() {
    // Trust the frame's live text over the cached map, in case a slot was
    // edited without an input event (autofill, paste via context menu).
    const doc = state.doc;
    if (doc) {
      doc.querySelectorAll('[data-field-id]').forEach((el) => {
        const id = el.getAttribute('data-field-id');
        if (el.getAttribute('data-field-kind') === 'choice') {
          const checked = el.querySelector('input[type="radio"]:checked');
          state.values[id] = checked ? checked.value : '';
          return;
        }
        const text = (el.innerText || '').replace(/\u00a0/g, ' ').replace(/\n+$/, '').trim();
        // Untouched placeholder text is not an answer.
        state.values[id] = text === (el.getAttribute('data-placeholder') || '') ? '' : text;
      });
    }
    const out = {};
    Object.keys(state.values).forEach((k) => {
      const v = (state.values[k] || '').trim();
      if (v) out[k] = v;
    });
    return out;
  }

  // The sheet is 794px wide no matter what; the browser window is not. Scaling
  // the wrapper keeps the paper's own layout (and therefore print/PDF) intact
  // while the column on screen stays free of a horizontal scrollbar.
  function fitPaper() {
    const frame = $('paper');
    const doc = state.doc;
    if (!doc || !doc.documentElement) return;
    const contentH = Math.max(
      doc.documentElement.scrollHeight || 0,
      doc.body ? doc.body.scrollHeight : 0,
      1120,
    ) + 8;
    frame.style.height = contentH + 'px';
    $('paperFit').style.height = contentH + 'px';

    const scroll = $('paperScroll');
    const cs = getComputedStyle(scroll);
    const avail = scroll.clientWidth
      - (parseFloat(cs.paddingLeft) || 0)
      - (parseFloat(cs.paddingRight) || 0);
    const k = avail > 0 ? Math.min(1, avail / PAPER_W) : 1;

    $('paperFit').style.transform = k < 1 ? `scale(${k})` : 'none';
    // The holder is what takes up room in the scroll area: without its own
    // size the document would keep the untransformed 794 x contentH box and
    // leave either a dead gutter or a scrollbar behind.
    $('paperHolder').style.width = Math.floor(PAPER_W * k) + 'px';
    $('paperHolder').style.height = Math.ceil(contentH * k) + 'px';
  }

  function resetPaperScale() {
    $('paperFit').style.transform = 'none';
    $('paperHolder').style.width = PAPER_W + 'px';
  }

  // --- filling --------------------------------------------------------------
  async function doFill() {
    if (!state.current) return;
    const slug = state.current.slug;
    if (!state.ai.configured) {
      // 没配 key 也把资料读一遍再提示，这样用户能确认文件本身没问题，
      // 也保证「上传 → 报错」这条链路在没 key 时依然走通。
      const picked = $('fileInput').files[0];
      const typed = $('pasteBox').value.trim();
      if (!picked && !typed) {
        setStatus('err', '请先选一个文件，或粘贴一些文字。');
        return;
      }
      setStatus(
        'err',
        'AI 填写还没开通：当前时段的模型密钥没有配置。' +
        '请把密钥交给管理员配置后重试；你现在也可以直接在右侧表格里手动填写。'
      );
      return;
    }
    const file = $('fileInput').files[0];
    const text = $('pasteBox').value.trim();
    if (!file && !text) {
      setStatus('err', '请先选一个文件，或粘贴一些文字。');
      return;
    }

    $('fillBtn').disabled = true;
    // A reasoning model can take a while on the first call (cold connection),
    // so say so rather than letting the button look stuck.
    setStatus('info', '<span class="spin"></span>正在读取资料并让 AI 对齐字段，可能要十几秒，请不要关掉页面…');
    $('warnBox').hidden = true;

    try {
      let res;
      if (file) {
        const fd = new FormData();
        fd.append('template', slug);
        fd.append('file', file);
        res = await api('/api/fill', { method: 'POST', body: fd });
      } else {
        res = await api('/api/fill', {
          method: 'POST',
          body: JSON.stringify({ template: slug, text }),
        });
      }
      // The user may have switched forms while the request was in flight; the
      // answer belongs to the form they left, not the one now on screen.
      if (!state.current || state.current.slug !== slug) return;
      // The sheet now holds real answers, so the sample marker must go: the
      // exported file is no longer a demo.
      clearDemo();
      applySession(res.session);
      if (isSampleFill(res.session)) {
        state.demo = true;
          }
      refreshQuota();
      const n = Object.keys((res.session && res.session.values) || {}).length;
      const filled = Object.keys(collectValues()).length;
      if (n === 0 && filled === 0) {
        setStatus('err', 'AI 没有从这段资料里找到能填的内容。可能是资料太短，或与表格要求的项目无关。');
      } else {
        toast(`已填 ${n} 项`);
      }
      fitPaper();
    } catch (e) {
      if (e.code === 'QUOTA_EXCEEDED') {
        // The server is the authority on the budget; take its count so the
        // page agrees with what the next request would see.
        if (e.quota) { state.quota = e.quota; }
        else if (state.quota) { state.quota = Object.assign({}, state.quota, { remaining: 0, used: state.quota.limit }); }
        renderQuota();
      }
      if (!state.current || state.current.slug !== slug) return;
      setStatus('err', escapeHTML(e.message));
    } finally {
      if (!state.quota || state.quota.unlimited || state.quota.remaining > 0) {
        $('fillBtn').disabled = false;
      }
    }
  }

  async function saveEdits() {
    if (!state.current) return;
    const values = collectValues();
    if (!state.sessionId) {
      $('saveBtn').disabled = true;
      try {
        const res = await api('/api/sessions', {
          method: 'POST',
          body: JSON.stringify({ template: state.current.slug, values }),
        });
        applySession(res.session);
        setStatus('ok', `已保存 <b>${Object.keys(values).length}</b> 项。`);
        $('saveBtn').disabled = true;
      } catch (e) {
        setStatus('err', escapeHTML(e.message));
        $('saveBtn').disabled = false;
      }
      return;
    }
    $('saveBtn').disabled = true;
    try {
      const res = await api('/api/sessions/' + encodeURIComponent(state.sessionId), {
        method: 'PATCH',
        body: JSON.stringify({ values }),
      });
      state.dirty = false;
      toast('已保存 ' + Object.keys(values).length + ' 项');
      if (res.session) applySession(res.session);
      state.dirty = false;
      $('saveBtn').disabled = true;
    } catch (e) {
      toast(e.message);
      $('saveBtn').disabled = false;
    }
  }

  async function exportXLSX() {
    // Export reads the values back from a stored session, so a form the user
    // filled by hand (or is filling while AI is not configured) needs one
    // created first; otherwise the button would do nothing.
    // The demo flag is read before the session round-trips: saving must not be
    // what decides whether the file is marked as a sample.
    const demo = state.demo;
    const values = collectValues();
    if (!state.sessionId) {
      if (!state.current) return;
      try {
        const res = await api('/api/sessions', {
          method: 'POST',
          body: JSON.stringify({ template: state.current.slug, values }),
        });
        applySession(res.session);
      } catch (e) {
        setStatus('err', escapeHTML(e.message));
        return;
      }
    } else if (state.dirty) {
      try {
        const res = await api('/api/sessions/' + encodeURIComponent(state.sessionId), {
          method: 'PATCH',
          body: JSON.stringify({ values }),
        });
        if (res.session) applySession(res.session);
      } catch (e) {
        setStatus('err', escapeHTML(e.message));
        return;
      }
    }
    let url = BASE + '/api/sessions/' + encodeURIComponent(state.sessionId) + '/xlsx';
    // The server stamps the file name and the first row, so a sample that gets
    // shared by mistake still says what it is.
    if (demo) url += '?demo=1';
    window.location.href = url;
  }

  function printForm() {
    const frame = $('paper');
    if (!frame.contentWindow) return;
    fitPaper();
    // A transformed frame is printed by some Chrome builds at the preview
    // scale, so drop the zoom for the duration of the print and put it back
    // afterwards.
    resetPaperScale();
    frame.contentWindow.focus();
    frame.contentWindow.print();
    setTimeout(fitPaper, 0);
  }

  // --- wiring ---------------------------------------------------------------
  $('backBtn').addEventListener('click', closeStudio);
  $('fillBtn').addEventListener('click', doFill);
  $('saveBtn').addEventListener('click', saveEdits);
  $('exportBtn').addEventListener('click', exportXLSX);
  $('printBtn').addEventListener('click', printForm);
  $('demoBtn').addEventListener('click', fillDemo);
  // Clearing the panel leaves the sample rows on the sheet, so the demo mark
  // has to stay: without it the exported file loses its "do not use" label.
  $('clearBtn').addEventListener('click', () => { resetPanel(); });

  document.querySelectorAll('[data-open-fill]').forEach((el) => {
    el.addEventListener('click', (e) => { e.preventDefault(); openFill(); });
  });

  // 全部 demo and the logo mean the same thing as the studio's back link: leave
  // the form and go back to the list. On the list itself they keep behaving
  // like ordinary links (scroll to the grid / reload the page).
  document.querySelectorAll('[data-home-link]').forEach((el) => {
    el.addEventListener('click', (e) => {
      if ($('studio').hidden) return;
      e.preventDefault();
      closeStudio();
      window.scrollTo({ top: 0 });
    });
  });

  // "手动填写这张表" on the spent-budget card: the form is still there and still
  // editable, so take the reader to it instead of leaving them at the notice.
  $('manualBtn').addEventListener('click', () => {
    const area = $('paperScroll');
    if (!area) return;
    area.scrollIntoView({ behavior: 'smooth', block: 'start' });
    const doc = state.doc;
    const first = doc && doc.querySelector('[data-field-id]');
    if (first && first.focus) first.focus({ preventScroll: true });
  });

  $('fileInput').addEventListener('change', () => {
    const f = $('fileInput').files[0];
    const dz = $('dropzone');
    if (!f) { dz.classList.remove('has-file'); $('dzSub').textContent = '支持 .xlsx / .csv / .txt，最大 8MB'; return; }
    clearDemo();
    dz.classList.add('has-file');
    $('dzSub').textContent = `${f.name} · ${(f.size / 1024).toFixed(0)} KB`;
  });

  ['dragenter', 'dragover'].forEach((ev) => $('dropzone').addEventListener(ev, (e) => {
    e.preventDefault(); $('dropzone').classList.add('drag');
  }));
  ['dragleave', 'drop'].forEach((ev) => $('dropzone').addEventListener(ev, (e) => {
    e.preventDefault(); $('dropzone').classList.remove('drag');
  }));
  $('dropzone').addEventListener('drop', (e) => {
    const f = e.dataTransfer && e.dataTransfer.files && e.dataTransfer.files[0];
    if (!f) return;
    const dt = new DataTransfer();
    dt.items.add(f);
    $('fileInput').files = dt.files;
    $('fileInput').dispatchEvent(new Event('change'));
  });

  window.addEventListener('beforeunload', (e) => {
    if (state.dirty) { e.preventDefault(); e.returnValue = ''; }
  });

  // The paper column changes width with the window, the side panel and the
  // grid, so re-fit on whichever of those moves first. rAF-coalescing keeps a
  // resize drag from recomputing the sheet on every pixel.
  let fitPending = false;
  function scheduleFit() {
    if (fitPending) return;
    fitPending = true;
    requestAnimationFrame(() => { fitPending = false; fitPaper(); });
  }
  window.addEventListener('resize', scheduleFit);
  window.addEventListener('orientationchange', scheduleFit);
  if (window.ResizeObserver) {
    // Observe the column, not the scroll box: the scroll box's own size depends
    // on the fit, which would make the observer chase its own output.
    new ResizeObserver(scheduleFit).observe(document.querySelector('.paper-area'));
  }

  // replaceState does not fire hashchange, so this only runs for back/forward
  // or a hand-edited URL. Form slugs are checked against fresh server metadata.
  window.addEventListener('hashchange', () => {
    const slug = slugFromHash();
    if (!slug || slug === 'demos' || isCategory(slug)) {
      if (isCategory(slug)) state.filter = slug;
      if (!$('studio').hidden) closeStudio();
      else { applyFilter(); setNav('home'); }
      return;
    }
    if (slug === 'fill') { openFill(); return; }
    if (state.current && state.current.slug === slug) return;
    if ($('studio').hidden) openStudio(slug, { autoDemo: true });
    else switchTemplate(slug);
  });

  // A reload starts from a clean sheet: the template opens, but nothing is
  // painted into it and the material pane is empty. Only an in-page arrival
  // (the card, the sample button, back/forward) brings the sample in, because
  // someone who refreshed is about to type their own data and does not want a
  // half-filled form they have to clear first.
  // Synchronous first render: static cases don't wait for any backend response.
  initFdeSubtabs();
  renderDemos();
  initSearch();
  if (typeof navigator.sendBeacon === 'function' && /^https?:/.test(location.protocol)) {
    try { navigator.sendBeacon(BASE + '/api/visit', location.pathname + (location.hash || '')); } catch (_) {}
  }
  const initialSlug = slugFromHash();
  if (initialSlug === 'fill') openFill();
  else if (initialSlug && initialSlug !== 'demos' && !isCategory(initialSlug)) openStudio(initialSlug);
  else setNav('home');
})();
