(function () {
  'use strict';

  var DEPTS = {
    '1': ['数理科学部 (A)', '--dept-A'],
    '2': ['化学科学部 (B)', '--dept-B'],
    '3': ['生命科学部 (C)', '--dept-C'],
    '4': ['地球科学部 (D)', '--dept-D'],
    '5': ['工程与材料科学部 (E)', '--dept-E'],
    '6': ['信息科学部 (F)', '--dept-F'],
    '7': ['管理科学部 (G)', '--dept-G'],
    '8': ['医学科学部 (H)', '--dept-H'],
    '9': ['重大研究计划 (跨学部)', '--dept-T'],
    'U': ['联合基金 (区域/企业联合)', '--dept-T'],
    'T': ['交叉科学部 (T)', '--dept-T'],
    'W': ['国际合作/外国学者基金', '--dept-T']
  };

  var PRESET_NOTES = {
    '62601001': '<strong>真实溯源线索：</strong>上海交通大学校内网未公开全校立项表，但学者 Zicheng Zhang / Haoning Wu 于 2026-09-24 在顶刊 <i>IEEE TPAMI</i> 发表论文《Q-SiT: Teaching LMMs for Image Quality Scoring and Interpreting》，致谢标注 <code>NSFC 62601001</code>，由此实锤捕获该 2026 信息部青年C项目。',
    '82660089': '<strong>真实溯源线索：</strong>取自南昌医学院官网 2026 立项公示表：第一附属医院王炜主持《心肌型脂肪酸结合蛋白参与与心肌细胞兴奋收缩偶联调节机制的研究》，官方精确披露直接费用 <code>32.00万元</code>。',
    '72673058': '<strong>真实溯源线索：</strong>取自华中科技大学经济学院 2026 获批喜报：王班班主持《基于共同富裕的中国气候政策居民分配效应研究》（申请代码 G0314 资源与环境经济），管理科学部面上标准约 <code>40~43万元</code>。',
    '52675605': '<strong>真实溯源线索：</strong>西安交通大学 Lei Guo 等学者于 2026-09-02 在 <i>J. Manuf. Syst.</i> 发表光学玻璃多尺度磨削建模论文，致谢披露 2026 新获批工材部面上批准号 <code>52675605</code>（工材面上标准约 <code>50万元</code>）。'
  };

  function decodeLocal(raw) {
    var clean = String(raw || '').trim().toUpperCase();
    var m = clean.match(/^([1-9UTW])(\d{2})([0-9A-Z])([0-9A-Z]{4,5})$/);
    if (!m) return null;
    var p1 = m[1], yrStr = m[2], p4 = m[3], seq = m[4];
    var yr = (parseInt(yrStr, 10) >= 86 ? 1900 : 2000) + parseInt(yrStr, 10);
    var dInfo = DEPTS[p1] || ['交叉/专项学部', '--dept-T'];

    var catText = '常规或专项项目 · 约 50 万元';
    if (p1 === 'U') {
      catText = p4 === 'A' ? 'A → 联合基金重点支持项目 · 约 260 万元' : (p4 === 'B' ? 'B → 联合基金集成项目 · 约 1000 万元' : p4 + ' → 联合基金培育项目 · 约 60~80 万元');
    } else if (p4 === '0') {
      catText = '0 → 青年科学基金项目（C类）· 30 万元包干制';
    } else if (p4 === '7') {
      catText = p1 === '7' ? '7 → 面上项目 · 约 40~43 万元（管理科学部标准）' : '7 → 面上项目 · 约 50 万元（理工农医标准）';
    } else if (p4 === '6') {
      catText = p1 === '7' ? '6 → 地区科学基金项目 · 27 万元（管理口标准）' : '6 → 地区科学基金项目 · 32 万元（理工医标准）';
    } else if (p4 === '3') {
      catText = '3 → 重点项目 · 约 230~300 万元';
    } else if (p4 === '2') {
      catText = '2 → 青年科学基金（A/B类，原杰青/优青）或学部专项 · 200~400 万元';
    } else if (p4 === '8') {
      catText = '8 → 原创探索计划 / 专项项目 · 约 100~300 万元';
    } else if (p4 === '9') {
      catText = '9 → 重大项目 · 约 1000~1500 万元';
    }

    return {
      id: clean,
      segs: [p1, yrStr, p4, seq],
      deptVar: dInfo[1],
      deptLine: p1 + ' → ' + dInfo[0],
      yearLine: yrStr + ' → ' + yr + ' 年度正式获批立项',
      catLine: catText,
      seqLine: seq + ' → 科学处代码 ' + seq.slice(0, 1) + ' · 立项流水号 ' + seq.slice(1),
      note: PRESET_NOTES[clean] || ('<strong>实时规则破译：</strong>已按国家自然科学基金 8 位批准号编码标准拆解 <code>' + clean + '</code>。点击下方进入完整在线雷达可进一步联查该批准号是否已出现在最新发表 SCI 论文或高校喜报中。')
    };
  }

  function renderDecode(raw) {
    var d = decodeLocal(raw);
    var paperBox = document.getElementById('dcPaper');
    if (!d) {
      paperBox.innerHTML = '<strong style="color:#b04a1f">格式提示：</strong>请输入标准 8 位国自然项目批准号（例如 <code>62601001</code>、<code>82660089</code>、<code>U26A2031</code>）。';
      return;
    }
    var big = document.getElementById('dcBig');
    var items = big.querySelectorAll('i');
    for (var k = 0; k < 4; k++) {
      items[k].textContent = d.segs[k];
    }
    items[0].style.setProperty('--seg-c', 'var(' + d.deptVar + ')');
    document.getElementById('dcDept').textContent = d.deptLine;
    document.getElementById('dcYear').textContent = d.yearLine;
    document.getElementById('dcCat').textContent = d.catLine;
    document.getElementById('dcSeq').textContent = d.seqLine;
    paperBox.innerHTML = d.note;
  }

  var DIRECTIONS = {
    ai: {
      q: '大模型',
      label: '大模型',
      summary: '实测库内「大模型 / 智能体」关联情报：主报 F 信息科学部，交叉备选 G 管理科学部与 T 交叉科学部',
      rows: [
        {
          cls: 'sb-l1', bcls: 'b1', badge: 'L1 · 2026 高校公开中标真题',
          title: '<em class="s-obj">面向可组合边缘异构集群</em>的<em class="s-mtd">资源感知型大模型智能体协同优化</em><em class="s-end">机制研究</em>',
          meta: '南开大学计算机学院 · 宫晓利 ｜ 面上项目 · 约 50 万（信息部标准）｜ 同批还获批《过程感知的长程任务智能体安全测试技术研究》'
        },
        {
          cls: 'sb-l2', bcls: 'b2', badge: 'L2 · 名校论文 8 位基金号透视',
          title: '<code class="mono">62601001</code> · Q-SiT: Teaching LMMs for Image Quality Scoring and Interpreting',
          meta: '上海交通大学 ｜ 2026 信息部青年C（30 万包干制）｜ 2026-09-24 发表 <i>IEEE TPAMI</i> 披露'
        },
        {
          cls: 'sb-l3', bcls: 'b3', badge: 'L3 · 基金委官方滚动专项指南',
          title: '2026年度专项项目——“脑机接口大模型解码算法研发及其在线应用”申请指南 <span class="sb-stamp">约150~300万/项</span>',
          meta: 'nsfc.gov.cn · 2026-10-08 正式发布 ｜ 同步征集 2027“人工智能的数理基础”重点专项指南建议'
        },
        {
          cls: 'sb-l4', bcls: 'b4', badge: 'L4 · 跨学部报口与资助水位建议',
          title: '主报 <strong>F06 人工智能 / F02 计算机</strong>（面上 50 万）· 交叉备选 <strong>G01/G04 数智管理</strong>（面上 40~43 万）',
          meta: '句式规律：信息口偏爱「面向[受限架构/长程场景]的[协同/可信推理]关键技术研究」；管理口偏爱「生成式AI对[市场/创新]的影响机制」'
        }
      ]
    },
    bio: {
      q: '肿瘤',
      label: '肿瘤与脑机接口',
      summary: '实测库内「生命医学 / 脑机接口」关联情报：医学口靶点保密性极强，结合专项指南与论文基金号最有效',
      rows: [
        {
          cls: 'sb-l1', bcls: 'b1', badge: 'L1 · 2026 高校公开中标真题',
          title: '淫羊藿素<em class="s-mtd">通过SPHK1介导的类凋亡</em>克服肝癌索拉非尼耐药的<em class="s-end">机制研究</em>',
          meta: '南昌医学院药学院 · 魏文成（批准号 82660913 · 精确经费 32.00 万）｜ 另见湖南大学 12 项生物医学真题（核心靶点原文打 *** 脱敏）'
        },
        {
          cls: 'sb-l2', bcls: 'b2', badge: 'L2 · 名校论文 8 位基金号透视',
          title: '<code class="mono">52672109</code> · Hydrogen Selenide Gas Therapy Integrated With NIR-II Multimodal Imaging for Precision Theranostics of Cervical Cancer',
          meta: '重庆大学 / 新疆医科大学 ｜ 2026 工材生物医用材料面上（约 50 万）｜ 2026-09-21 发表 <i>Adv. Funct. Mater.</i>'
        },
        {
          cls: 'sb-l3', bcls: 'b3', badge: 'L3 · 基金委官方滚动专项指南',
          title: '医学科学部 2026 专项项目指南（第三批）&amp; 2027“脑科学与类脑研究”重大专项第一批指南 <span class="sb-stamp">百万至千万级</span>',
          meta: 'nsfc.gov.cn · 2026-10-12 / 10-15 密集发布 ｜ 重点点名微生态 AI 因果解析、介入式脑机接口跨尺度调控'
        },
        {
          cls: 'sb-l4', bcls: 'b4', badge: 'L4 · 跨学部报口与资助水位建议',
          title: '主报 <strong>H18 肿瘤学 / H09 神经系统</strong>（面上 50 万）· 医工交叉强烈建议关注 <strong>E03 生物材料 / T03 健康交叉</strong>',
          meta: '实测提醒：纯临床 H 口竞争最烈，带纳米探针/材料递送/AI多模态影像的课题分流至 E 口、F 口或 T 口命中率更优'
        }
      ]
    },
    mater: {
      q: '电池',
      label: '电池与储能材料',
      summary: '实测库内「新能源电池 / 催化储能」关联情报：集中分布于 E 工程与材料科学部与 B 化学科学部',
      rows: [
        {
          cls: 'sb-l1', bcls: 'b1', badge: 'L1 · 2026 高校公开中标真题',
          title: '宽温钠离子电池低共熔复合电解液<em class="s-mtd">溶剂化结构调控</em><em class="s-end">机制研究</em>',
          meta: '上海第二工业大学 · 陈小卉（面上项目 · 官方精确披露 50 万）｜ 中南民族大学《锡单原子/纳米团簇与硬碳梯度耦合…储钠机理》（50 万）'
        },
        {
          cls: 'sb-l2', bcls: 'b2', badge: 'L2 · 名校论文 8 位基金号透视',
          title: '<code class="mono">22608464</code> · CO and CO2 Hydrogenation over CeO2-Based Composite Catalysts: Defect Chemistry &amp; Interfacial Sites',
          meta: '鄂尔多斯实验室 / 新疆大学 ｜ 2026 化学部化工口青年C（30 万包干制）｜ 2026-09-21 发表'
        },
        {
          cls: 'sb-l3', bcls: 'b3', badge: 'L3 · 基金委官方滚动专项指南',
          title: '2026“能源科学与人工智能深度融合前沿创新”青年专项 &amp; 2027“促进重大产业变革的催化科学”指南征集 <span class="sb-stamp">青年专项 / 重点专项</span>',
          meta: 'nsfc.gov.cn · 2026-09 至 11 月连续发布 ｜ 传统电池/催化结合 AI 材料高通量筛选成为明确加分项'
        },
        {
          cls: 'sb-l4', bcls: 'b4', badge: 'L4 · 跨学部报口与资助水位建议',
          title: '主报 <strong>E02/E06 无机非金属与工程热物理</strong>（面上 50 万）与 <strong>B02/B08 催化表界面与化工</strong>（面上 50 万）',
          meta: '句式规律：高命中标题普遍锁定「极端工况（宽温域/高倍率）+ 界面溶剂化/缺陷位点精准调控机理」'
        }
      ]
    },
    mgmt: {
      q: '供应链',
      label: '供应链与数字经济',
      summary: '实测库内「供应链 / 数字经济 / 气候政策」关联情报：G 管理科学部高校公开率全网最高，真题样本最丰富',
      rows: [
        {
          cls: 'sb-l1', bcls: 'b1', badge: 'L1 · 2026 高校公开中标真题',
          title: '绿电直连数据中心能源容量规划与计算任务调度<em class="s-mtd">协同优化</em><em class="s-end">研究</em>',
          meta: '东北大学工商管理学院 · 周清（批准号 72671064 · G0102 · 官方精确披露 40 万）｜ 北大国发院《以供应链为媒介的银行系统性风险传染机制研究》（青年C 30 万）'
        },
        {
          cls: 'sb-l2', bcls: 'b2', badge: 'L2 · 名校论文 8 位基金号透视',
          title: '<code class="mono">72673104</code> · Robust estimation and inference for high-dimensional panel data models',
          meta: '上海财经大学 ｜ 2026 管理科学部经济科学处面上项目（40~43 万）｜ 2026-09-24 发表计量经济学顶刊 <i>J. Econometrics</i>'
        },
        {
          cls: 'sb-l3', bcls: 'b3', badge: 'L3 · 基金委官方滚动专项指南',
          title: '2026年度管理科学部专项项目“面向未来产业的政策体系与治理机制”申请指南 <span class="sb-stamp">专项直接费用支持</span>',
          meta: 'nsfc.gov.cn · 2026-10-13 发布 ｜ 聚焦人工智能开源生态、低空经济、算力电力协同与绿色供应链治理'
        },
        {
          cls: 'sb-l4', bcls: 'b4', badge: 'L4 · 跨学部报口与资助水位建议',
          title: '主报 <strong>G01 管理科学与工程 / G02 工商管理 / G03 经济科学</strong>（注意：管理部面上标准为 <strong>40~43 万</strong>，青年C 仍为 <strong>30 万</strong>）',
          meta: '句式规律：典型三段式「[新制度/地缘/AI冲击] 下 [微观主体行为]：理论机制、量化评估与政策优化」'
        }
      ]
    }
  };

  function renderDirection(key) {
    var d = DIRECTIONS[key] || DIRECTIONS.ai;
    var board = document.getElementById('sbBoard');
    board.innerHTML = d.rows.map(function (r) {
      return '<div class="sb-row ' + r.cls + '">' +
        '<span class="sb-badge ' + r.bcls + '">' + r.badge + '</span>' +
        '<p class="sb-title">' + r.title + '</p>' +
        '<p class="sb-meta">' + r.meta + '</p>' +
      '</div>';
    }).join('');
    document.getElementById('sbSummary').textContent = d.summary;
    var cta = document.getElementById('sbCta');
    cta.href = 'https://liangz77.cn/nsfc-radar/?q=' + encodeURIComponent(d.q);
    cta.textContent = '带着「' + d.label + '」进入完整在线雷达检索 ↗';
  }

  // Bind Decoder events
  var presets = document.getElementById('dcPresets');
  var dcInput = document.getElementById('dcInput');
  var dcStage = document.getElementById('dcStage');

  presets.addEventListener('click', function (e) {
    var btn = e.target.closest('button[data-grant]');
    if (!btn) return;
    presets.querySelectorAll('button').forEach(function (b) {
      b.setAttribute('aria-checked', b === btn ? 'true' : 'false');
    });
    dcInput.value = btn.dataset.grant;
    renderDecode(btn.dataset.grant);
  });

  dcInput.addEventListener('input', function () {
    var val = dcInput.value.trim().toUpperCase();
    presets.querySelectorAll('button').forEach(function (b) {
      b.setAttribute('aria-checked', b.dataset.grant === val ? 'true' : 'false');
    });
    if (val.length >= 8) renderDecode(val);
  });

  document.getElementById('dcRows').addEventListener('mouseover', function (e) {
    var li = e.target.closest('li[data-seg]');
    if (li) dcStage.setAttribute('data-focus', li.dataset.seg);
  });
  document.getElementById('dcRows').addEventListener('mouseout', function () {
    dcStage.removeAttribute('data-focus');
  });

  // Bind Sandbox events
  var dirs = document.getElementById('sbDirs');
  dirs.addEventListener('click', function (e) {
    var btn = e.target.closest('button[data-dir]');
    if (!btn) return;
    dirs.querySelectorAll('button').forEach(function (b) {
      b.setAttribute('aria-checked', b === btn ? 'true' : 'false');
    });
    renderDirection(btn.dataset.dir);
  });

  renderDecode('62601001');
  renderDirection('ai');
})();
