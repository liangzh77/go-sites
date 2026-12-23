"""Six-tab FDE case definitions, imported by build_cases.py."""

SIX_TABS = [
    ('profile', '客户简介'),
    ('needs', '客户诉求'),
    ('deliverables', '交付物'),
    ('results', '产出成果'),
    ('workflow', '工作流程'),
    ('lessons', '经验教训'),
]


def build_remaining_fde_cases(fde_page, table):
    # ------------------------------------------------------------------
    # Own Case 01: Smart auto video editing APP & on-demand cloud rendering
    # ------------------------------------------------------------------
    own1_p1 = '''<section class="step-body" id="profile" role="tabpanel" aria-labelledby="step-profile" tabindex="0"><h2>高频消耗短视频素材的广告投放团队</h2>
<div class="fde-kv">
  <div class="fde-kv-item"><div class="fde-kv-k">适用行业</div><div class="fde-kv-v">短剧、游戏、APP、电商等效果广告投放领域</div></div>
  <div class="fde-kv-item"><div class="fde-kv-k">素材产能需求</div><div class="fde-kv-v">需要高频、大批量产出不同开头钩子与高光组合的投放视频，单次需生成<strong>数百条</strong>。</div></div>
  <div class="fde-kv-item"><div class="fde-kv-k">成片包装要素</div><div class="fde-kv-v">除画面剪辑外，每条成片均需搭配音乐素材、文字贴纸、动画效果与字幕。</div></div>
  <div class="fde-kv-item"><div class="fde-kv-k">传统做法瓶颈</div><div class="fde-kv-v">人工逐条筛选高光、剪辑并包装极度耗时；直接调用市面第三方智能剪辑 API，单条成本高达约 <strong>1 毛 3</strong>。</div></div>
</div>
<div class="step-controls"><span></span><button type="button" class="btn btn-b" data-step="needs">下一项：客户诉求 →</button></div></section>'''

    own1_p2 = '''<section class="step-body" id="needs" role="tabpanel" aria-labelledby="step-needs" tabindex="0" hidden><h2>解放人工剪辑，同时打穿单条生成成本</h2>
<div class="fde-quote">
  <p>「让机器自动识别素材里的高光点和钩子点，一次批量剪出几百条可直接投放的广告视频，同时把单条成本压到最低。」</p>
</div>
<div class="fde-cards3">
  <article class="fde-card"><h3>人工剪辑耗时重复</h3><p>从大量素材中反复挑高光、切钩子、配乐、贴贴纸与字幕，人力成本高且产能有限。</p></article>
  <article class="fde-card"><h3>第三方 API 成本过高</h3><p>实测市面剪辑 API 单条成本约 1 毛 3，按一次数百条的投放量算账难以承受。</p></article>
  <article class="fde-card"><h3>固定算力闲置浪费</h3><p>视频渲染波峰波谷明显，常驻高配渲染服务器空转费钱，必须按需弹性伸缩。</p></article>
</div>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="profile">← 客户简介</button><button type="button" class="btn btn-b" data-step="deliverables">下一项：交付物 →</button></div></section>'''

    own1_p3 = '''<section class="step-body" id="deliverables" role="tabpanel" aria-labelledby="step-deliverables" tabindex="0" hidden><h2>智能剪辑 APP + 自建按需云渲染集群</h2>
<div class="fde-deliv">
  <article class="fde-deliv-item"><h3>高光点与钩子点自动识别</h3><p>快速批量扫描原始视频素材，定位最吸睛的高光片段与黄金前几秒钩子点。</p></article>
  <article class="fde-deliv-item"><h3>批量自动剪辑 APP</h3><p>一键混剪生成数百条广告视频，自动叠加音乐、文字贴纸、动画效果与字幕，直接可投放。</p></article>
  <article class="fde-deliv-item"><h3>自建按需云渲染服务器</h3><p>自研视频云渲染服务替代高价第三方 API，支撑大规模并发出片。</p></article>
  <article class="fde-deliv-item"><h3>用完即释放的弹性调度</h3><p>任务到来时按需租用服务器集群，批量出片完成后自动释放，零空转浪费。</p></article>
</div>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="needs">← 客户诉求</button><button type="button" class="btn btn-b" data-step="results">下一项：产出成果 →</button></div></section>'''

    own1_p4 = '''<section class="step-body" id="results" role="tabpanel" aria-labelledby="step-results" tabindex="0" hidden><h2>单条成本压至 2 分钱以内，一次批量产出数百条</h2>
<div class="fde-metrics">
  <div class="fde-metric"><div class="fde-metric-val">&lt; 2 分钱</div><div class="fde-metric-label">单条视频成本（由第三方 API 约 1 毛 3 降本超 84%）</div></div>
  <div class="fde-metric"><div class="fde-metric-val">数百条 / 次</div><div class="fde-metric-label">单次批量生成带配乐、贴纸与字幕的成片</div></div>
  <div class="fde-metric"><div class="fde-metric-val">按需释放</div><div class="fde-metric-label">按需租用、跑完释放，无常驻闲置算力开销</div></div>
</div>
<div class="fde-cards3">
  <article class="fde-card"><h3>释放大量人工时间</h3><p>投放与剪辑人员脱离重复操作，专注创意策略与投放数据分析。</p></article>
  <article class="fde-card"><h3>跑通批量投放经济账</h3><p>单条不到 2 分钱让大规模素材 A/B 测试成为常态，不再被 API 账单卡脖子。</p></article>
  <article class="fde-card"><h3>多行业直接复用</h3><p>同一套高光识别、批量包装与按需渲染能力可直接服务短剧、游戏、APP 与电商广告主。</p></article>
</div>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="deliverables">← 交付物</button><button type="button" class="btn btn-b" data-step="workflow">下一项：工作流程 →</button></div></section>'''

    own1_p5 = '''<section class="step-body" id="workflow" role="tabpanel" aria-labelledby="step-workflow" tabindex="0" hidden><h2>跑通剪辑 → 算清成本 → 自建弹性云渲染</h2>
<div class="fde-flow">
  <article class="fde-stage">
    <span class="fde-stage-badge">阶段 1<br>剪辑闭环</span>
    <div class="fde-stage-body">
      <h3>打通高光/钩子识别与批量包装出片</h3>
      <p>先实现素材高光点与钩子点批量识别，自动组合配乐、文字贴纸、动画与字幕，跑通一次生成数百条广告视频的产品原型。</p>
    </div>
  </article>
  <article class="fde-stage">
    <span class="fde-stage-badge">阶段 2<br>成本发现</span>
    <div class="fde-stage-body">
      <h3>按真实批量规模核算，暴露第三方 API 瓶颈</h3>
      <p>深入业务测算单位成本，发现调用第三方剪辑 API 单条约 1 毛 3，放量到每天成百上千条时经济账难以成立，由此锁定自建渲染降本方向。</p>
    </div>
  </article>
  <article class="fde-stage">
    <span class="fde-stage-badge">阶段 3<br>自研渲染</span>
    <div class="fde-stage-body">
      <h3>落地按需租用、用完释放的自建云渲染集群</h3>
      <p>调研视频渲染架构并完成工程实现，支持并发批量渲染与任务结束自动释放，彻底替代昂贵的外部剪辑 API。</p>
    </div>
  </article>
  <article class="fde-stage">
    <span class="fde-stage-badge">阶段 4<br>规模交付</span>
    <div class="fde-stage-body">
      <h3>全链路打通，单条成本稳控 2 分钱以内</h3>
      <p>前端批量剪辑 APP 与弹性云渲染集群无缝衔接，形成兼具高产能与极低单位成本的生产级产品。</p>
    </div>
  </article>
</div>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="results">← 产出成果</button><button type="button" class="btn btn-b" data-step="lessons">下一项：经验教训 →</button></div></section>'''

    own1_p6 = '''<section class="step-body" id="lessons" role="tabpanel" aria-labelledby="step-lessons" tabindex="0" hidden><h2>真正的降本突破口在深入业务后浮现</h2>
<div class="fde-deliv">
  <article class="fde-deliv-item"><h3>自建云渲染是深入业务算出来的</h3><p>最初客户只提了做智能剪辑，但按真实批量投放量一算账就暴露出 1 毛 3/条的成本黑洞；主动多走一步做工程替代，直接把成本压进 2 分钱以内。</p></article>
  <article class="fde-deliv-item"><h3>AI 产品竞争力 = 智能效果 × 单位经济账</h3><p>演示时不觉得贵的 API 账单，放进真实批量生产就是卡点；用「按需租用、用完释放」的工程架构托底，产品才能真正用起来。</p></article>
</div>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="workflow">← 工作流程</button><span></span></div></section>'''

    fde_page(
        'fde-auto-video-editing',
        '广告视频自动剪辑',
        '广告视频自动剪辑',
        '自动识别素材高光点与钩子点，一次批量生成数百条带配乐、贴纸、动画与字幕的投放视频，并用按需租用、用完释放的自建云渲染将单条成本从 1 毛 3 压至 2 分钱以内。',
        '智能自动视频剪辑 APP 批量识别高光点与钩子点生成数百条广告视频，并通过自建按需云渲染将单条成本从 1 毛 3 降至 2 分钱以内。',
        SIX_TABS,
        [own1_p1, own1_p2, own1_p3, own1_p4, own1_p5, own1_p6],
    )

    # ------------------------------------------------------------------
    # Own Case 02: AI-native R&D team workflow & collaboration transformation
    # ------------------------------------------------------------------
    own2_p1 = '''<section class="step-body" id="profile" role="tabpanel" aria-labelledby="step-profile" tabindex="0"><h2>已用上 AI 写代码、却仍被旧协作拖慢的研发团队</h2>
<div class="fde-kv">
  <div class="fde-kv-item"><div class="fde-kv-k">团队现状</div><div class="fde-kv-v">成员普遍使用 AI 编程工具，但 AI 开发思维与实战技巧参差不齐。</div></div>
  <div class="fde-kv-item"><div class="fde-kv-k">原有分工</div><div class="fde-kv-v">系统按模块切分，跨模块改动依赖写 API 文档沟通、等他人改完再联调。</div></div>
  <div class="fde-kv-item"><div class="fde-kv-k">原有测试</div><div class="fde-kv-v">大小改动全部压给测试团队人工闭环验证，测试长期超负荷运转。</div></div>
  <div class="fde-kv-item"><div class="fde-kv-k">效率卡点</div><div class="fde-kv-v">大量时间耗在等接口、等联调、等测试排期上，动辄数小时甚至一两天。</div></div>
</div>
<div class="step-controls"><span></span><button type="button" class="btn btn-b" data-step="needs">下一项：客户诉求 →</button></div></section>'''

    own2_p2 = '''<section class="step-body" id="needs" role="tabpanel" aria-labelledby="step-needs" tabindex="0" hidden><h2>用 AI 原生方式重构协作与测试闭环</h2>
<div class="fde-quote">
  <p>「真正拖慢团队的不是个人写代码慢，而是模块之间等接口、开发完等人工测试的人际等待。」</p>
</div>
<div class="fde-cards3">
  <article class="fde-card"><h3>跨模块等待耗时久</h3><p>需求拆到各模块、维护 API 文档、等各方改完联调，等待动辄数小时到一两天。</p></article>
  <article class="fde-card"><h3>测试积压成瓶颈</h3><p>所有功能都压给测试团队人工闭环，开发完的功能排长队等待验证。</p></article>
  <article class="fde-card"><h3>业务理解与 AI 技巧不均</h3><p>不懂真实业务就无法把需求准确传给大模型，成员间 AI 实战能力差距大。</p></article>
</div>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="profile">← 客户简介</button><button type="button" class="btn btn-b" data-step="deliverables">下一项：交付物 →</button></div></section>'''

    own2_p3 = '''<section class="step-body" id="deliverables" role="tabpanel" aria-labelledby="step-deliverables" tabindex="0" hidden><h2>「无限开火权 + 自动化测试 + 业务与 AI 培训」</h2>
<div class="fde-deliv">
  <article class="fde-deliv-item"><h3>全系统「无限开火权」</h3><p>保留业务模块归属，但允许开发者在实现功能时<strong>跨模块修改全系统</strong>——由大模型通盘查看并联动修改。</p></article>
  <article class="fde-deliv-item"><h3>用户故事驱动的自动化测试</h3><p>把功能拆解为用户故事并推导完整测试用例，由大模型全部写成自动化测试脚本，改完即可自助验证。</p></article>
  <article class="fde-deliv-item"><h3>深入业务与用户的认知训练</h3><p>推动开发者走出代码、与真实用户交流，学会把真实业务需求转化为最佳修改方案交给大模型。</p></article>
  <article class="fde-deliv-item"><h3>AI 开发技巧全员拉齐培训</h3><p>系统拉齐每位成员使用 AI 开发软件的思维方式与工程技巧，缩小团队产出差距。</p></article>
</div>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="needs">← 客户诉求</button><button type="button" class="btn btn-b" data-step="results">下一项：产出成果 →</button></div></section>'''

    own2_p4 = '''<section class="step-body" id="results" role="tabpanel" aria-labelledby="step-results" tabindex="0" hidden><h2>消除跨模块与测试等待，效率与质量同步提升</h2>
<div class="fde-metrics">
  <div class="fde-metric"><div class="fde-metric-val">无限开火权</div><div class="fde-metric-label">跨模块沟通等待消除，大模型通盘修改质量更稳</div></div>
  <div class="fde-metric"><div class="fde-metric-val">自动化测试</div><div class="fde-metric-label">常规问题自动闭环，测试团队聚焦核心端到端</div></div>
  <div class="fde-metric"><div class="fde-metric-val">全员提档</div><div class="fde-metric-label">业务理解与 AI 开发技巧同步提升</div></div>
</div>
<h3>新旧协作对比</h3>''' + table(['环节', '改造前（分段协作）', '改造后（AI 原生协作）'], [
        ['跨模块开发', '拆需求 → 写 API 文档 → 等他人改完 → 联调，等待数小时至一两天', '开发者拥有全系统「无限开火权」，大模型通盘读取与修改，即时完成'],
        ['测试验证', '大小改动全压给测试团队闭环，测试超负荷积压', '用户故事 → 测试用例 → 自动化脚本全回归，测试只盯关键端到端'],
        ['开发者角色', '按文档只盯自己模块写代码，AI 技巧参差不齐', '深入业务与用户，熟练用 AI 开发技巧指引大模型高质落地'],
    ]) + '''
<div class="step-controls"><button type="button" class="btn btn-o" data-step="deliverables">← 交付物</button><button type="button" class="btn btn-b" data-step="workflow">下一项：工作流程 →</button></div></section>'''

    own2_p5 = '''<section class="step-body" id="workflow" role="tabpanel" aria-labelledby="step-workflow" tabindex="0" hidden><h2>四步落地 AI 原生研发协作</h2>
<div class="fde-flow">
  <article class="fde-stage">
    <span class="fde-stage-badge">阶段 1<br>卡点诊断</span>
    <div class="fde-stage-body">
      <h3>锁定「人际等待」黑洞</h3>
      <p>梳理需求从提出到上线的完整流转，确认两大效率杀手是跨模块 API 等待与测试团队验证积压。</p>
    </div>
  </article>
  <article class="fde-stage">
    <span class="fde-stage-badge">阶段 2<br>打破壁垒</span>
    <div class="fde-stage-body">
      <h3>推行全系统「无限开火权」</h3>
      <p>明确模块负责人归属的同时放开跨模块修改权限，让大模型通盘阅读全部代码、统一设计与联动修改。</p>
    </div>
  </article>
  <article class="fde-stage">
    <span class="fde-stage-badge">阶段 3<br>自动测试</span>
    <div class="fde-stage-body">
      <h3>从用户故事推导自动化测试脚本</h3>
      <p>把功能拆为用户故事与测试用例，交大模型全部脚本化；开发者改完即刻自测，测试团队专注核心端到端把关。</p>
    </div>
  </article>
  <article class="fde-stage">
    <span class="fde-stage-badge">阶段 4<br>全员赋能</span>
    <div class="fde-stage-body">
      <h3>同步培训业务理解与 AI 开发技巧</h3>
      <p>让全体开发者贴近真实用户转化需求，同时系统拉齐 AI 实战开发技巧，整体抬高团队交付上限。</p>
    </div>
  </article>
</div>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="results">← 产出成果</button><button type="button" class="btn btn-b" data-step="lessons">下一项：经验教训 →</button></div></section>'''

    own2_p6 = '''<section class="step-body" id="lessons" role="tabpanel" aria-labelledby="step-lessons" tabindex="0" hidden><h2>提效必须同步改流程、建测试、育人才</h2>
<div class="fde-deliv">
  <article class="fde-deliv-item"><h3>大模型通盘修改比分段联调更快更稳</h3><p>实际运行验证，大模型读取全系统并统一修改，不仅省去数小时至一两天的沟通等待，跨模块一致性也高于分段开发。</p></article>
  <article class="fde-deliv-item"><h3>「无限开火权」必须配自动化测试与业务理解</h3><p>自动化测试是跨模块修改的质量安全网，而开发者站在用户视角精准传达需求，决定最终产出质量。</p></article>
</div>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="workflow">← 工作流程</button><span></span></div></section>'''

    fde_page(
        'fde-ai-team-transformation',
        'AI 研发协作改造',
        'AI 研发协作改造',
        '打破按模块等接口、等人工测试的旧协作瓶颈，通过赋予全系统「无限开火权」、搭建用户故事驱动的自动化测试闭环，并系统培训业务理解与 AI 开发技巧，实现研发效率与质量双升。',
        '软件开发团队如何推行全系统无限开火权、用大模型建立自动化测试闭环并培训业务理解与 AI 开发技巧，提升研发效率与质量。',
        SIX_TABS,
        [own2_p1, own2_p2, own2_p3, own2_p4, own2_p5, own2_p6],
    )

    # ------------------------------------------------------------------
    # Case 02: DMV online service document review automation
    # ------------------------------------------------------------------
    c2_p1 = '''<section class="step-body" id="profile" role="tabpanel" aria-labelledby="step-profile" tabindex="0"><h2>前台已线上化、后台仍靠肉眼审图的车管所网办</h2>
<div class="fde-kv">
  <div class="fde-kv-item"><div class="fde-kv-k">所属场景</div><div class="fde-kv-v">车管所网办业务（交管政务服务）</div></div>
  <div class="fde-kv-item"><div class="fde-kv-k">办件量级</div><div class="fde-kv-v">改造前日均约 <strong>700–800 件</strong>，单件全流程审核约 <strong>15 分钟</strong>。</div></div>
  <div class="fde-kv-item"><div class="fde-kv-k">材料形态</div><div class="fde-kv-v">群众上传身份证、营业执照、合同、发票等约 9 类图片，存在复印件再拍、字体极小、残缺拍摄等脏数据。</div></div>
  <div class="fde-kv-item"><div class="fde-kv-k">老旧系统现状</div><div class="fde-kv-v">原承建商已停摆、源码与文档缺失，横跨多套老系统，难以二次开发；工作人员每天逐张肉眼审图并手工跨系统录单。</div></div>
</div>
<div class="step-controls"><span></span><button type="button" class="btn btn-b" data-step="needs">下一项：客户诉求 →</button></div></section>'''

    c2_p2 = '''<section class="step-body" id="needs" role="tabpanel" aria-labelledby="step-needs" tabindex="0" hidden><h2>不动老旧系统，释放卡在人工审图的产能</h2>
<div class="fde-quote">
  <p>「老系统改不动，又不能一直加人；能不能让机器替人干重复审图与录单，把办件量提上去？」</p>
</div>
<div class="fde-cards3">
  <article class="fde-card"><h3>老系统不敢也不好改</h3><p>源码残缺、文档缺失，推倒重做风险和预算极高，必须在不动原系统前提下提效。</p></article>
  <article class="fde-card"><h3>真实图片质量极不稳定</h3><p>群众随手拍的图片与格式各异的合同，通用识图方案很难直接扛住真实政务场景。</p></article>
  <article class="fde-card"><h3>重复劳动卡住产能</h3><p>人眼审图加跨系统手工填表又慢又累，业务量上涨时完全跟不上。</p></article>
</div>
<div class="vat-diff">
  <h3>把人工动作拆成五个动词，技术路径一目了然</h3>
  <ul class="fde-bullets">
    <li><strong>看 / 读：</strong>机器视觉 + OCR + 大模型识别 9 类图片材料并抽取复杂合同字段；</li>
    <li><strong>判：</strong>规则校验完整性与合规性，异常件精准转人工；</li>
    <li><strong>填 / 搬：</strong>RPA 自动填表并在多套既有业务系统间搬运数据。</li>
  </ul>
</div>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="profile">← 客户简介</button><button type="button" class="btn btn-b" data-step="deliverables">下一项：交付物 →</button></div></section>'''

    c2_div = table(['自动化链路做', '工作人员做'], [
        ['机器视觉 + OCR 识别 9 类图片材料并提取关键字段', '仅在材料异常或规则边界模糊时人工复核'],
        ['大模型提取格式多样的抵押合同等复杂文本信息', '查看审核结果与运行报表，不再逐张肉眼审图'],
        ['RPA 自动填表并在多套既有系统间流转数据', '把控业务合规尺度与管理规则的最终决策'],
    ])
    c2_p3 = f'''<section class="step-body" id="deliverables" role="tabpanel" aria-labelledby="step-deliverables" tabindex="0" hidden><h2>零改造接入老系统的自动化办件链路</h2>
<div class="fde-deliv">
  <article class="fde-deliv-item"><h3>9 类材料样本库与高准识别</h3><p>覆盖合同、发票、营业执照、身份证复印件等 9 类材料，沉淀现场异常样本与负样本。</p></article>
  <article class="fde-deliv-item"><h3>复杂合同大模型信息抽取</h3><p>针对不同机构格式迥异的合同文本，用大模型抽取关键条款与主体信息。</p></article>
  <article class="fde-deliv-item"><h3>RPA 跨系统填表与搬运</h3><p>不修改老旧核心系统，自动完成表单填写与多系统数据流转。</p></article>
  <article class="fde-deliv-item"><h3>「正常自动 + 异常人工」作业模式</h3><p>常规办件自动走完，异常件推送人工复核，并提供办件运行报表。</p></article>
</div>
<h3>人机分工</h3>
{c2_div}
<div class="step-controls"><button type="button" class="btn btn-o" data-step="needs">← 客户诉求</button><button type="button" class="btn btn-b" data-step="results">下一项：产出成果 →</button></div></section>'''

    c2_p4 = '''<section class="step-body" id="results" role="tabpanel" aria-labelledby="step-results" tabindex="0" hidden><h2>办件效率与日均产能大幅提升</h2>
<div class="fde-metrics">
  <div class="fde-metric"><div class="fde-metric-val">3–5 分钟</div><div class="fde-metric-label">单件全流程耗时（由人工约 15 分钟压缩）</div></div>
  <div class="fde-metric"><div class="fde-metric-val">~1100 件</div><div class="fde-metric-label">日均办件量（由约 700–800 件提升）</div></div>
  <div class="fde-metric"><div class="fde-metric-val">~98%</div><div class="fde-metric-label">9 类材料识别率（由初期 70% 多持续迭代）</div></div>
</div>
<div class="fde-cards3">
  <article class="fde-card"><h3>产能自然释放</h3><p>把原本卡在人工审图和录单环节的办件产能直接释放了出来。</p></article>
  <article class="fde-card"><h3>岗位体验改善</h3><p>工作人员从每天盯屏幕逐张审图，转向看报表与处理少数异常件。</p></article>
  <article class="fde-card"><h3>延伸为长期共研</h3><p>验收通过后持续获得新业务延伸，并与甲方共建 AI 创新实验室。</p></article>
</div>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="deliverables">← 交付物</button><button type="button" class="btn btn-b" data-step="workflow">下一项：工作流程 →</button></div></section>'''

    c2_p5 = '''<section class="step-body" id="workflow" role="tabpanel" aria-labelledby="step-workflow" tabindex="0" hidden><h2>驻场运维切入 → 磨识别 → 串链路 → 建信任</h2>
<div class="fde-flow">
  <article class="fde-stage">
    <span class="fde-stage-badge">阶段 1<br>驻场切入</span>
    <div class="fde-stage-body">
      <h3>从老旧系统运维切入，拆解「看、读、判、填、搬」</h3>
      <p>不硬推 AI 方案，而是先接手运维、长期驻场观察高频重复的审图录单动作，拆解出看、读、判、填、搬五个动词。</p>
    </div>
  </article>
  <article class="fde-stage">
    <span class="fde-stage-badge">阶段 2<br>样本打磨</span>
    <div class="fde-stage-body">
      <h3>用真实脏图持续迭代 9 类材料识别</h3>
      <p>针对只拍国徽面、复印件再拍、字体极小等现场素材不断回收异常样本并调参，将识别率从 70% 多磨到约 98%。</p>
    </div>
  </article>
  <article class="fde-stage">
    <span class="fde-stage-badge">阶段 3<br>串联流程</span>
    <div class="fde-stage-body">
      <h3>OCR + 大模型 + RPA 串成端到端流水线</h3>
      <p>拒绝只做孤立识图 Demo，用 RPA 打通识别、判核、填单与跨系统流转，不动老系统照样自动往下跑。</p>
    </div>
  </article>
  <article class="fde-stage">
    <span class="fde-stage-badge">阶段 4<br>先效立项</span>
    <div class="fde-stage-body">
      <h3>小场景跑出效果，规则灰区交由业务拍板</h3>
      <p>先在部分场景跑出真实效果积累信任；面对过去人工审核的「放宽」灰区，只呈现不同尺度下的异常量与办件量，由业务负责人定平衡点。</p>
    </div>
  </article>
</div>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="results">← 产出成果</button><button type="button" class="btn btn-b" data-step="lessons">下一项：经验教训 →</button></div></section>'''

    c2_pits = table(['踩过的坑', '原因', '现场改法'], [
        ['首次提案被拒（「现在不也能干吗」）', '流程虽慢但还能转，客户对 AI 回报没把握', '先选最小场景跑出效果、靠运维建口碑，等效率压力上来顺势立项'],
        ['自动审核暴露人工「放宽」灰区', '机器严格按规则判定导致异常率升高，出现合规与效率两难', '只列不同尺度下的异常与办件量数据，把规则拍板权交给业务负责人'],
        ['老旧系统无接口、文档缺失', '强行二次开发成本高且风险不可控', '外围用 OCR + 大模型 + RPA 串联「看、读、判、填、搬」'],
    ])
    c2_p6 = f'''<section class="step-body" id="lessons" role="tabpanel" aria-labelledby="step-lessons" tabindex="0" hidden><h2>小切口进场、动词拆解与灰区不越权</h2>
{c2_pits}
<div class="fde-deliv">
  <article class="fde-deliv-item"><h3>立项四问</h3><p>高频吗？影响效率、收入、成本或服务质量吗？业务有解决意愿吗？有预算吗？四条都成立再正式立项。</p></article>
  <article class="fde-deliv-item"><h3>FDE 的职责边界</h3><p>把技术做出来、把问题暴露出来、把不同选择的结果说明白；涉及业务利益与管理规则的决策始终交给业务负责人。</p></article>
</div>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="workflow">← 工作流程</button><span></span></div></section>'''

    fde_page(
        'fde-dmv-automation',
        '车管所材料审核',
        '车管所材料审核',
        '不推翻难以二次开发的老旧系统，用 OCR、大模型与 RPA 自动完成看、读、判、填、搬，将单件审核耗时从 15 分钟压至 3–5 分钟，日均办件量提升至约 1100 件。',
        '车管所网办业务在不改造老旧系统的前提下，通过 OCR、大模型与 RPA 自动完成看、读、判、填、搬，将单件审核从 15 分钟压缩至 3–5 分钟。',
        SIX_TABS,
        [c2_p1, c2_p2, c2_p3, c2_p4, c2_p5, c2_p6],
    )

    # ------------------------------------------------------------------
    # Case 03: Litigation workflow & long-running case memory
    # ------------------------------------------------------------------
    c3_p1 = '''<section class="step-body" id="profile" role="tabpanel" aria-labelledby="step-profile" tabindex="0"><h2>被海量卷宗与长周期案情困住的商事诉讼团队</h2>
<div class="fde-kv">
  <div class="fde-kv-item"><div class="fde-kv-k">所属行业</div><div class="fde-kv-v">法律服务 · 商事合同纠纷与公司股权争议诉讼团队</div></div>
  <div class="fde-kv-item"><div class="fde-kv-k">材料量级</div><div class="fde-kv-v">单个案件含合同、聊天记录、财务凭证与证据等数十种材料，动辄<strong>上千页</strong>、涉及<strong>十几个当事人</strong>。</div></div>
  <div class="fde-kv-item"><div class="fde-kv-k">既有工具割裂</div><div class="fde-kv-v">律师需在五六个系统间来回切换，上下文割裂，AI 工具沦为单纯查法条。</div></div>
  <div class="fde-kv-item"><div class="fde-kv-k">时间瓶颈</div><div class="fde-kv-v">仅材料整理就常耗 <strong>3–5 个工作日</strong>，十几个当事人关系梳理要 <strong>2–3 天</strong>。</div></div>
</div>
<div class="step-controls"><span></span><button type="button" class="btn btn-b" data-step="needs">下一项：客户诉求 →</button></div></section>'''

    c3_p2 = '''<section class="step-body" id="needs" role="tabpanel" aria-labelledby="step-needs" tabindex="0" hidden><h2>输出律师能直接交付的专业结果</h2>
<div class="fde-quote">
  <p>「AI 生成的必须是律师能直接使用、能交付给客户、法院或其他专业人员的结果，不用我们去学复杂提示词。」</p>
</div>
<div class="fde-cards3">
  <article class="fde-card"><h3>大规模非结构化材料</h3><p>合同、聊天记录、凭证混杂上千页，人工通读梳理证据链与人物关系动辄数天。</p></article>
  <article class="fde-card"><h3>口语转化为法律要件事实</h3><p>将当事人日常口语提炼为有法律意义的要件事实并匹配请求权基础，新人与资深律师效率差 3–5 倍。</p></article>
  <article class="fde-card"><h3>长期案件信息持续维护</h3><p>诉讼跨度长达数月甚至一年以上，新证据不断涌入，每次重新进入案件都要费力恢复记忆。</p></article>
</div>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="profile">← 客户简介</button><button type="button" class="btn btn-b" data-step="deliverables">下一项：交付物 →</button></div></section>'''

    c3_div = table(['AI 与案件系统负责', '律师负责'], [
        ['通读非结构化材料，整理案件概要、证据清单与人物关系图谱', '把握核心法律判断与最终诉讼策略选择'],
        ['将日常用语提炼为要件事实，结构化检索法条与判例并附依据', '复核关键事实认定与对外法律文书定稿'],
        ['在统一案件空间持续维护历史事件、新证据与过程记录', '面对客户与法庭沟通，承担专业决策责任'],
    ])
    c3_p3 = f'''<section class="step-body" id="deliverables" role="tabpanel" aria-labelledby="step-deliverables" tabindex="0" hidden><h2>「先建案、再交互」的一体化案件工作台</h2>
<div class="fde-deliv">
  <article class="fde-deliv-item"><h3>统一案件工作空间</h3><p>先上传材料自动建案，所有分析、策略、文书草稿与新证据持续沉淀在同一长期记忆容器内。</p></article>
  <article class="fde-deliv-item"><h3>案件知识图谱与精确检索</h3><p>自动生成人物、证据与法律关系图谱，结合法条结构化检索与判例精确匹配，确保引用可溯源。</p></article>
  <article class="fde-deliv-item"><h3>7 个标准办案模块</h3><p>沿「接案 → 读材料 → 梳事实 → 找依据 → 定策略 → 写文书」拆出 7 个模块，沉淀专家思维节点。</p></article>
  <article class="fde-deliv-item"><h3>专业自然语言调用</h3><p>无需学提示词，直接说「分析诉讼策略」「整理证据清单」「形成客户报告」即可基于完整案情输出。</p></article>
</div>
<h3>人机分工</h3>
{c3_div}
<div class="step-controls"><button type="button" class="btn btn-o" data-step="needs">← 客户诉求</button><button type="button" class="btn btn-b" data-step="results">下一项：产出成果 →</button></div></section>'''

    c3_p4 = '''<section class="step-body" id="results" role="tabpanel" aria-labelledby="step-results" tabindex="0" hidden><h2>真实高压案件中的效率跃升</h2>
<div class="fde-metrics">
  <div class="fde-metric"><div class="fde-metric-val">1 个晚上</div><div class="fde-metric-label">完成 14 名被告复杂案件分析（原需 2–3 天）</div></div>
  <div class="fde-metric"><div class="fde-metric-val">1 天内</div><div class="fde-metric-label">完成 100 万字临期材料梳理与开庭策略</div></div>
  <div class="fde-metric"><div class="fde-metric-val">约 +70%</div><div class="fde-metric-label">百万字案件材料整体整理效率提升</div></div>
</div>
<div class="fde-cards3">
  <article class="fde-card"><h3>从执行者回到决策者</h3><p>把海量阅读、事实整理与记忆恢复交给系统，律师专注策略判断与客户沟通。</p></article>
  <article class="fde-card"><h3>资深办案方法可复制</h3><p>请求权基础分析与证据链逻辑工程化沉淀，拉高团队整体交付稳定性。</p></article>
  <article class="fde-card"><h3>快速跨团队推广</h3><p>上线两个月即在多地律师团队中推广使用，验证了工作台形态的可复用性。</p></article>
</div>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="deliverables">← 交付物</button><button type="button" class="btn btn-b" data-step="workflow">下一项：工作流程 →</button></div></section>'''

    c3_p5 = '''<section class="step-body" id="workflow" role="tabpanel" aria-labelledby="step-workflow" tabindex="0" hidden><h2>贴身跟班 → 拆模块 → 推翻聊天框重做工作台</h2>
<div class="fde-flow">
  <article class="fde-stage">
    <span class="fde-stage-badge">阶段 1<br>贴身观察</span>
    <div class="fde-stage-body">
      <h3>从早上九点跟班并旁听案件讨论会</h3>
      <p>观察律师翻卷宗、跨系统查信息的完整动作，并用四连问锁死交付物：几步？每步交什么？给谁看？什么才算能用？</p>
    </div>
  </article>
  <article class="fde-stage">
    <span class="fde-stage-badge">阶段 2<br>划定边界</span>
    <div class="fde-stage-body">
      <h3>一问划清人机边界，拆出 7 个标准模块</h3>
      <p>向合伙人追问「哪些地方即使省了时间，你们也不放心？」，不放心的留给人，其余结构化整理拆为 7 个标准节点。</p>
    </div>
  </article>
  <article class="fde-stage">
    <span class="fde-stage-badge">阶段 3<br>形态重构</span>
    <div class="fde-stage-body">
      <h3>现场推翻聊天框，改做「先建案、再交互」工作台</h3>
      <p>发现聊天框要求律师每次重述庞大案情反而加重负担，果断推翻改为先上传材料建知识图谱、再带着完整上下文交互。</p>
    </div>
  </article>
  <article class="fde-stage">
    <span class="fde-stage-badge">阶段 4<br>当场见效</span>
    <div class="fde-stage-body">
      <h3>用首次上传的当场产出替代说教培训</h3>
      <p>首次使用直接引导律师上传第一份真实材料，当场生成案件概要和人物关系图，亲眼见到价值后自然切入日常办案。</p>
    </div>
  </article>
</div>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="results">← 产出成果</button><button type="button" class="btn btn-b" data-step="lessons">下一项：经验教训 →</button></div></section>'''

    c3_pits = table(['踩过的坑', '原因', '现场改法'], [
        ['最初默认做成智能聊天框', '复杂案件信息量巨大，每次提问重述案情反而更累', '推翻改为「先建案、再交互」工作台，先建上下文与知识图谱'],
        ['用户进系统习惯找输入框', '不理解为什么要先传材料建案', '不做长篇培训，首次使用直接引导传材料，当场出概要与关系图'],
        ['通用问答存在法条幻觉风险', '专业法律场景容不得编造法条与判例', '大模型负责理解提炼，专业系统负责知识图谱、法条检索与判例匹配'],
    ])
    c3_p6 = f'''<section class="step-body" id="lessons" role="tabpanel" aria-labelledby="step-lessons" tabindex="0" hidden><h2>长期项目需要「记忆容器」而非一次性对话框</h2>
{c3_pits}
<div class="fde-deliv">
  <article class="fde-deliv-item"><h3>可泛化到任意长周期项目</h3><p>「历史事件持续跟踪 + 专属知识库持续维护」同样适用于大客户跟进、工程项目与咨询交付。</p></article>
  <article class="fde-deliv-item"><h3>一问划清人机分工</h3><p>「哪些地方即使省了时间，你们也不放心？」——把策略与签字留给人，其余结构化整理交给系统。</p></article>
</div>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="workflow">← 工作流程</button><span></span></div></section>'''

    fde_page(
        'fde-litigation-workflow',
        '诉讼案件工作台',
        '诉讼案件工作台',
        '放弃一次性聊天框，用「先建案、再交互」的案件工作台处理上千页非结构化材料、提炼要件事实并持续维护长周期案件记忆，将百万字材料整理效率提升约 70%。',
        '商事诉讼团队用案件工作台替代聊天框，分析大规模非结构化材料、提炼要件事实并持续维护长期案件记忆，材料整理效率提升约 70%。',
        SIX_TABS,
        [c3_p1, c3_p2, c3_p3, c3_p4, c3_p5, c3_p6],
    )

    # ------------------------------------------------------------------
    # Case 04 (from Case 05): Cross-border influencer marketing pipeline
    # ------------------------------------------------------------------
    c4_p1 = '''<section class="step-body" id="profile" role="tabpanel" aria-labelledby="step-profile" tabindex="0"><h2>海外短视频生态的达人营销合作平台（TAP）</h2>
<div class="fde-kv">
  <div class="fde-kv-item"><div class="fde-kv-k">业务模式</div><div class="fde-kv-v">承接商家新品与营销节点，全流程负责筛达人、推接品、寄样、创作与挂车。</div></div>
  <div class="fde-kv-item"><div class="fde-kv-k">业务量级</div><div class="fde-kv-v">选品池达<strong>上万个商品</strong>，合作覆盖海量中小达人及数百万粉丝的头部达人。</div></div>
  <div class="fde-kv-item"><div class="fde-kv-k">协作角色</div><div class="fde-kv-v">达人 BD、履约运营、财务等多小组协同。</div></div>
  <div class="fde-kv-item"><div class="fde-kv-k">原有方式</div><div class="fde-kv-v">平台数据、Excel、飞书与财务系统各自维护，起量后靠人脑记进度与翻表彻底失控。</div></div>
</div>
<div class="step-controls"><span></span><button type="button" class="btn btn-b" data-step="needs">下一项：客户诉求 →</button></div></section>'''

    c4_p2 = '''<section class="step-body" id="needs" role="tabpanel" aria-labelledby="step-needs" tabindex="0" hidden><h2>把模糊的「怎么用 AI 赋能」拆成四大真实瓶颈</h2>
<div class="fde-quote">
  <p>「我们团队怎么用 AI 赋能？」——不急着答技术，先用标准四问反问：业务怎么跑？哪个环节最慢？谁每天最累？哪里最容易出错？</p>
</div>
<div class="fde-deliv">
  <article class="fde-deliv-item"><h3>达人建联「大海捞针」</h3><p>运营在平台上人工找人、看属性、判断适不适合再发消息，效率极低。</p></article>
  <article class="fde-deliv-item"><h3>上万商品与达人匹配难</h3><p>上万个 SKU 面对不同内容标签的达人，靠人工记卖点很难精准匹配。</p></article>
  <article class="fde-deliv-item"><h3>履约周期长达 1 个月</h3><p>寄样、收样、沟通拍摄、交片全靠运营每天翻表人工「催」，大量精力耗在追进度。</p></article>
  <article class="fde-deliv-item"><h3>数据分散、漏斗看不清</h3><p>建联、履约、样品成本与 GMV 散落多处，管理者无法追溯单达人投入产出。</p></article>
</div>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="profile">← 客户简介</button><button type="button" class="btn btn-b" data-step="deliverables">下一项：交付物 →</button></div></section>'''

    c4_div = table(['系统与 AI 做（找、配、写、催、统）', '运营与管理者做（谈、判断、决策）'], [
        ['初筛高匹配度达人名单、提取商品卖点做选品匹配', '复核建联名单，亲自负责头部达人的商务谈判与关系维护'],
        ['结合达人风格、商品卖点与爆款参考自动生成拍摄脚本', '根据达人反馈灵活调整合作条件与创意方向'],
        ['按履约状态机自动提醒收样与截止节点，汇总全链路 GMV', '处理超时未履约升级事项，依据漏斗数据做经营复盘'],
    ])
    c4_p3 = f'''<section class="step-body" id="deliverables" role="tabpanel" aria-labelledby="step-deliverables" tabindex="0" hidden><h2>只把「找、配、写、催、统」交给系统，把「谈」留给人</h2>
<div class="fde-deliv">
  <article class="fde-deliv-item"><h3>达人初筛与商品匹配（找 / 配）</h3><p>提炼商品卖点与达人内容属性标签，AI 先筛出精准名单与选品建议，运营确认后再推进。</p></article>
  <article class="fde-deliv-item"><h3>达人拍摄脚本生成（写 · 利他切口）</h3><p>结合达人风格、商品卖点与爆款参考生成多个可选脚本，帮达人解决拿到样品不知怎么拍的卡点。</p></article>
  <article class="fde-deliv-item"><h3>履约状态机与自动提醒（催）</h3><p>自动判断谁已收样、谁未拍、谁临近截止并主动提醒，仍不履约再升级转交人工。</p></article>
  <article class="fde-deliv-item"><h3>全链路数据视图（统）</h3><p>贯通新增达人、建联、履约、样品成本与 GMV 漏斗，让管理者一眼看清整条业务链。</p></article>
</div>
<h3>人机分工</h3>
{c4_div}
<div class="step-controls"><button type="button" class="btn btn-o" data-step="needs">← 客户诉求</button><button type="button" class="btn btn-b" data-step="results">下一项：产出成果 →</button></div></section>'''

    c4_p4 = '''<section class="step-body" id="results" role="tabpanel" aria-labelledby="step-results" tabindex="0" hidden><h2>从管理零散表格升级为管理完整业务链路</h2>
<div class="fde-metrics">
  <div class="fde-metric"><div class="fde-metric-val">约 18 天</div><div class="fde-metric-label">配合达人平均履约周期（原约 1 个月）</div></div>
  <div class="fde-metric"><div class="fde-metric-val">5 段闭环</div><div class="fde-metric-label">找、配、写、催、统落地，保留人工谈判红线</div></div>
  <div class="fde-metric"><div class="fde-metric-val">自然二期</div><div class="fde-metric-label">一期跑出成效后客户主动提出二期扩展</div></div>
</div>
<div class="fde-cards3">
  <article class="fde-card"><h3>运营回归关系维护</h3><p>从机械找人、翻表找任务中解放，聚焦高价值达人的深度沟通。</p></article>
  <article class="fde-card"><h3>达人配合度提升</h3><p>通过帮达人写拍摄脚本这一「利他」功能降低创作门槛，加快履约。</p></article>
  <article class="fde-card"><h3>全链路清晰可查</h3><p>首次围绕「达人—履约—样品成本—GMV」形成统一经营漏斗。</p></article>
</div>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="deliverables">← 交付物</button><button type="button" class="btn btn-b" data-step="workflow">下一项：工作流程 →</button></div></section>'''

    c4_p5 = '''<section class="step-body" id="workflow" role="tabpanel" aria-labelledby="step-workflow" tabindex="0" hidden><h2>逐层访谈 → 链路五问 → 合规前置 → 模块试跑</h2>
<div class="fde-flow">
  <article class="fde-stage">
    <span class="fde-stage-badge">阶段 1<br>逐层调研</span>
    <div class="fde-stage-body">
      <h3>对上对下全访谈，用「标准四问」破题</h3>
      <p>从老板到部门负责人再到各小组负责人逐层访谈（老板给目标、一线给卡点），用标准四问锁定四大真实瓶颈。</p>
    </div>
  </article>
  <article class="fde-stage">
    <span class="fde-stage-badge">阶段 2<br>链路拆解</span>
    <div class="fde-stage-body">
      <h3>沿全链路做「链路五问」，确立分工红线</h3>
      <p>每步追问谁在做、输入、输出、需要什么判断、哪些必须人做，确立分工红线：高频重复交 AI，明确规则交系统，信任与商务谈判留给人。</p>
    </div>
  </article>
  <article class="fde-stage">
    <span class="fde-stage-badge">阶段 3<br>合规前置</span>
    <div class="fde-stage-body">
      <h3>先打通跨境数据合规与账号权限</h3>
      <p>花近一个月先理顺海外数据出境、留存与部署合规要求，避免系统做完后卡在拿不到数据。</p>
    </div>
  </article>
  <article class="fde-stage">
    <span class="fde-stage-badge">阶段 4<br>落地试跑</span>
    <div class="fde-stage-body">
      <h3>五模块分步上线，讲清「帮忙不换人」</h3>
      <p>向团队明确系统是来帮忙提效而非替代人，主动放弃头部达人全自动建联，试运行即将履约周期压到约 18 天。</p>
    </div>
  </article>
</div>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="results">← 产出成果</button><button type="button" class="btn btn-b" data-step="lessons">下一项：经验教训 →</button></div></section>'''

    c4_playbook = table(['可复用方法 / 话术', '核心要点'], [
        ['标准四问', '业务怎么跑？哪个环节最慢？谁每天最累？哪里最容易出错？问完再谈技术。'],
        ['链路五问', '每步追问：谁在做？输入？输出？需要什么判断？哪些必须人做？'],
        ['分工红线', '高频重复有规则交 AI 与系统；依赖信任、关系与商务判断留给人。'],
        ['找「利他」切口', '让生态伙伴也受益（如帮达人写脚本），落地接受度大幅提高。'],
        ['数据合规前置', '跨境项目第一周就查数据出境、留存与账号权限，别等做完再卡壳。'],
        ['反替代话术', '对上对下全访谈，向一线明确「系统是来帮忙的，不是来换人的」。'],
    ])
    c4_p6 = f'''<section class="step-body" id="lessons" role="tabpanel" aria-labelledby="step-lessons" tabindex="0" hidden><h2>可直接复用的六条实战方法</h2>
{c4_playbook}
<div class="step-controls"><button type="button" class="btn btn-o" data-step="workflow">← 工作流程</button><span></span></div></section>'''

    fde_page(
        'fde-influencer-pipeline',
        '跨境达人营销',
        '跨境达人营销',
        '用标准四问与链路五问把「怎么用 AI 赋能」的模糊需求拆成五段闭环：把找、配、写、催、统交给系统，把商务谈判留给人，将平均履约周期从 1 个月缩短至约 18 天。',
        '跨境电商达人营销平台通过调研四问、链路五问与人机分工红线，将达人平均履约周期从约 1 个月缩短至约 18 天。',
        SIX_TABS,
        [c4_p1, c4_p2, c4_p3, c4_p4, c4_p5, c4_p6],
    )

    # ------------------------------------------------------------------
    # Case 05 (from Case 06): Cross-border logistics loading & visual guide
    # ------------------------------------------------------------------
    c5_p1 = '''<section class="step-body" id="profile" role="tabpanel" aria-labelledby="step-profile" tabindex="0"><h2>按「方」算利润的跨境公路物流装车</h2>
<div class="fde-kv">
  <div class="fde-kv-item"><div class="fde-kv-k">所属场景</div><div class="fde-kv-v">跨境公路物流 · 机电产品出口装车</div></div>
  <div class="fde-kv-item"><div class="fde-kv-k">核心经济账</div><div class="fde-kv-v">一辆约 <strong>110 方</strong>货车，<strong>98 方是保本线</strong>；每超保本线 1 立方米多增收 <strong>100 美元</strong>运费。</div></div>
  <div class="fde-kv-item"><div class="fde-kv-k">人工现状</div><div class="fde-kv-v">老师傅人工装车需 <strong>5–6 小时</strong>，通常装 95–98 方；缺少标准规划时空间利用率仅 <strong>60%–65%</strong>。</div></div>
  <div class="fde-kv-item"><div class="fde-kv-k">三方利益结构</div><div class="fde-kv-v">装车工人看车次收入，物流公司看周转效率，货主看每车是否越过 98 方保本线。</div></div>
</div>
<div class="step-controls"><span></span><button type="button" class="btn btn-b" data-step="needs">下一项：客户诉求 →</button></div></section>'''

    c5_p2 = '''<section class="step-body" id="needs" role="tabpanel" aria-labelledby="step-needs" tabindex="0" hidden><h2>不仅要算得满，更要让工人站车门口照着装出来</h2>
<div class="fde-quote">
  <p>「算得出最优解，不代表现场能够执行——过去的三维方案工人看不懂也没法钻进车厢挪货，最后还是退回人工装。」</p>
</div>
<div class="fde-cards3">
  <article class="fde-card"><h3>车厢内净空间不准</h3><p>车辆通常只有外部尺寸，实际可用内净空间受壁厚和保温层影响，比理论值少 5%–8%。</p></article>
  <article class="fde-card"><h3>多规格组合人工算不出</h3><p>多车型、多规格货物同时装车要兼顾空间、重量与顺序，超出人工经验极限且难复制。</p></article>
  <article class="fde-card"><h3>理论最优无法现场执行</h3><p>要求工人踩踏货物钻进车厢内部反复调整位置，在真实装车现场既不安全也不现实。</p></article>
</div>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="profile">← 客户简介</button><button type="button" class="btn btn-b" data-step="deliverables">下一项：交付物 →</button></div></section>'''

    c5_p3 = '''<section class="step-body" id="deliverables" role="tabpanel" aria-labelledby="step-deliverables" tabindex="0" hidden><h2>大模型调度算法 + 降维成一张纸的装车指导图</h2>
<div class="fde-deliv">
  <article class="fde-deliv-item"><h3>大模型调度 + Python 三维装箱算法</h3><p>大模型理解需求与调工具，Python 算法（3D 高度图、贪心、多策略排序、遗传算法）负责精确空间求解。</p></article>
  <article class="fde-deliv-item"><h3>可打印「装车指导图」</h3><p>清晰标出货物编号、摆放方向、截面示意与装载顺序，工人现场无需频繁看手机或电脑。</p></article>
  <article class="fde-deliv-item"><h3>「截面法」现场作业规则</h3><p>按车厢截面从里向外规划装载顺序，工人只站车门口即可依次装完，无需钻进车厢。</p></article>
  <article class="fde-deliv-item"><h3>低成本尺寸采集方案</h3><p>用 iPad Pro LiDAR + 激光测距替代昂贵三维扫描仪，硬件总成本控制在约 8500 元。</p></article>
</div>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="needs">← 客户诉求</button><button type="button" class="btn btn-b" data-step="results">下一项：产出成果 →</button></div></section>'''

    c5_win = table(['参与方', '增量收益'], [
        ['装车工人', '按车次计收入，单车耗时压缩后同工时可装更多车次'],
        ['物流公司', '单车装车更快，车辆周转效率大幅提高'],
        ['货主', '每车稳定越过 98 方保本线，每超 1 方多增收 100 美元运费'],
    ])
    c5_p4 = f'''<section class="step-body" id="results" role="tabpanel" aria-labelledby="step-results" tabindex="0" hidden><h2>原型实测越过保本线，三方共享增量</h2>
<div class="fde-metrics">
  <div class="fde-metric"><div class="fde-metric-val">~99 方</div><div class="fde-metric-label">实测稳定装载量（越过 98 方保本线）</div></div>
  <div class="fde-metric"><div class="fde-metric-val">预计 ~2 小时</div><div class="fde-metric-label">单车预计装车耗时（原人工约 5 小时）</div></div>
  <div class="fde-metric"><div class="fde-metric-val">约 8500 元</div><div class="fde-metric-label">iPad Pro LiDAR + 激光测距硬件总成本</div></div>
</div>
<h3>三方共赢账</h3>
{c5_win}
<div class="step-controls"><button type="button" class="btn btn-o" data-step="deliverables">← 交付物</button><button type="button" class="btn btn-b" data-step="workflow">下一项：工作流程 →</button></div></section>'''

    c5_p5 = '''<section class="step-body" id="workflow" role="tabpanel" aria-labelledby="step-workflow" tabindex="0" hidden><h2>进现场看装车 → 重设目标 → 降维输出指导图</h2>
<div class="fde-flow">
  <article class="fde-stage">
    <span class="fde-stage-badge">阶段 1<br>现场拆解</span>
    <div class="fde-stage-body">
      <h3>拆出七段装车流程，按工人反馈改写目标</h3>
      <p>发现理论最优方案需要工人钻进车厢后，立刻把优化目标从单纯追求空间利用率改为效率、安全与操作便利的平衡。</p>
    </div>
  </article>
  <article class="fde-stage">
    <span class="fde-stage-badge">阶段 2<br>硬件算法</span>
    <div class="fde-stage-body">
      <h3>低成本测准内净尺寸，大模型与 Python 分工</h3>
      <p>用约 8500 元消费级硬件测准内净空间；大模型解析需求并调用工具，硬核三维装箱交给 Python 算法。</p>
    </div>
  </article>
  <article class="fde-stage">
    <span class="fde-stage-badge">阶段 3<br>截面降维</span>
    <div class="fde-stage-body">
      <h3>发明「截面法」，压成一张打印装车指导图</h3>
      <p>按车厢截面从里向外排序，把三维算法结果压成一张带编号、方向、截面示意与顺序的纸质指导图。</p>
    </div>
  </article>
  <article class="fde-stage">
    <span class="fde-stage-badge">阶段 4<br>模拟验证</span>
    <div class="fde-stage-body">
      <h3>真实车辆尺寸 + 11 种规格验证越过保本线</h3>
      <p>在内净约 108 方车辆与 11 种产品目录的原型模拟装载中，不依赖老师傅稳定达到约 99 方，越过 98 方保本线。</p>
    </div>
  </article>
</div>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="results">← 产出成果</button><button type="button" class="btn btn-b" data-step="lessons">下一项：经验教训 →</button></div></section>'''

    c5_pits = table(['踩过的坑', '原因', '现场改法'], [
        ['算法理论最优，但工人装不进去', '忽略车厢内操作空间与安全限制', '把「现场可执行性」当第一约束，用从里向外的「截面法」让工人站车门口作业'],
        ['做三维大屏，一线根本不看', '现场双手忙着搬货，无法频繁滑手机或看电脑', '输出降维为一张打印纸（编号、方向、截面、顺序）'],
        ['专业三维扫描设备太贵', '高硬件门槛直接卡死项目预算', '改用 iPad Pro LiDAR + 激光测距，约 8500 元满足精度'],
    ])
    c5_p6 = f'''<section class="step-body" id="lessons" role="tabpanel" aria-labelledby="step-lessons" tabindex="0" hidden><h2>先算经济账，再把可执行性当第一约束</h2>
{c5_pits}
<div class="fde-deliv">
  <article class="fde-deliv-item"><h3>现场可执行四问</h3><p>从哪开始放？顺序合理吗？要不要钻进设备或车厢？符合安全要求吗？</p></article>
  <article class="fde-deliv-item"><h3>三方分账降抵触</h3><p>不讲「省了多少人」，讲「多出来的车次和方数，工人、物流公司、货主三方一起分」。</p></article>
</div>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="workflow">← 工作流程</button><span></span></div></section>'''

    fde_page(
        'fde-logistics-loading',
        '跨境物流装车',
        '跨境物流装车',
        '用大模型调度专业三维装箱算法，发明「截面法」把复杂计算降维成一张工人站车门口就能照做的纸质装车指导图，约 8500 元硬件成本下实现单车稳定装载约 99 方。',
        '跨境公路物流用大模型调度三维装箱算法、发明截面法并输出打印装车指导图，在约 8500 元硬件成本下实现单车稳定装载约 99 方。',
        SIX_TABS,
        [c5_p1, c5_p2, c5_p3, c5_p4, c5_p5, c5_p6],
    )

    # ------------------------------------------------------------------
    # Case 06 (from Case 07): Fund company R&D team Spec Coding transformation
    # ------------------------------------------------------------------
    c6_p1 = '''<section class="step-body" id="profile" role="tabpanel" aria-labelledby="step-profile" tabindex="0"><h2>高频零碎需求下的基金公司内部研发团队</h2>
<div class="fde-kv">
  <div class="fde-kv-item"><div class="fde-kv-k">所属行业</div><div class="fde-kv-v">金融基金行业（投研类内部研发团队）</div></div>
  <div class="fde-kv-item"><div class="fde-kv-k">需求节奏</div><div class="fde-kv-v">每天涌入大量零碎需求，核心诉求是提升<strong>日颗粒度功能吞吐量</strong>（如日交付由 3 个提到 10 个）。</div></div>
  <div class="fde-kv-item"><div class="fde-kv-k">AI 使用现状</div><div class="fde-kv-v">研发各自使用不同 AI 编程工具，个人习惯越成熟，团队统一协作的阻力越大。</div></div>
  <div class="fde-kv-item"><div class="fde-kv-k">四层诉求</div><div class="fde-kv-v">老板看组织转型、研发看工具真提效、产品经理看流程变化、HR 看五天半每天的落地交付。</div></div>
</div>
<div class="step-controls"><span></span><button type="button" class="btn btn-b" data-step="needs">下一项：客户诉求 →</button></div></section>'''

    c6_p2 = '''<section class="step-body" id="needs" role="tabpanel" aria-labelledby="step-needs" tabindex="0" hidden><h2>从「人人各自用 AI」升级为「团队统一协作」</h2>
<div class="fde-quote">
  <p>「我自己用顺手的工具效率很高，你让我换一套团队流程，我反而不会干活。」</p>
</div>
<div class="fde-cards3">
  <article class="fde-card"><h3>认知缺乏标尺</h3><p>人人都在用 AI 编程，但对团队能做到什么程度、自身水平在哪缺乏共同认知。</p></article>
  <article class="fde-card"><h3>文档协作冲突频发</h3><p>工作介质从单份 PRD 变成十几份 Markdown 规范文件，谁写哪份、多人并行改极易冲突。</p></article>
  <article class="fde-card"><h3>角色边界待重构</h3><p>产品、前后端、测试与运维的原分工在新研发模式下失效，且行业尚无现成标准答案。</p></article>
</div>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="profile">← 客户简介</button><button type="button" class="btn btn-b" data-step="deliverables">下一项：交付物 →</button></div></section>'''

    c6_p3 = '''<section class="step-body" id="deliverables" role="tabpanel" aria-labelledby="step-deliverables" tabindex="0" hidden><h2>从 0 到 1 共创的 Spec Coding 协作体系</h2>
<div class="fde-deliv">
  <article class="fde-deliv-item"><h3>团队 Spec 规范文档</h3><p>与客户现场共创，明确多份 Markdown 规范如何拆分、各角色归属及版本冲突处理规则。</p></article>
  <article class="fde-deliv-item"><h3>研发角色分工与节奏</h3><p>重新划定产品、前后端、测试与运维在 AI Coding 流程里的职责边界与交接动作。</p></article>
  <article class="fde-deliv-item"><h3>五天半三期共创工作坊</h3><p>沿「为何转型 → 工具进原流程 → 角色重构 → 方法沉淀」递进推进的线下实战体系。</p></article>
  <article class="fde-deliv-item"><h3>组织自我复用能力</h3><p>工具、协作方式与 Spec 模板沉淀在企业内部，不依赖外部专家驻场即可持续运转。</p></article>
</div>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="needs">← 客户诉求</button><button type="button" class="btn btn-b" data-step="results">下一项：产出成果 →</button></div></section>'''

    c6_p4 = '''<section class="step-body" id="results" role="tabpanel" aria-labelledby="step-results" tabindex="0" hidden><h2>团队协作统一与同套方法量化参考</h2>
<div class="fde-metrics">
  <div class="fde-metric"><div class="fde-metric-val">三期共创</div><div class="fde-metric-label">从纯研发培训扩展到产品与业务协同转型</div></div>
  <div class="fde-metric"><div class="fde-metric-val">写码 −1/3</div><div class="fde-metric-label">同套 Spec 方法在制造业客户团队短期实测</div></div>
  <div class="fde-metric"><div class="fde-metric-val">文档省半+</div><div class="fde-metric-label">同套方法写文档省时过半，测试时间持平</div></div>
</div>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="deliverables">← 交付物</button><button type="button" class="btn btn-b" data-step="workflow">下一项：工作流程 →</button></div></section>'''

    c6_p5 = '''<section class="step-body" id="workflow" role="tabpanel" aria-labelledby="step-workflow" tabindex="0" hidden><h2>拆解四层诉求 → 现场校准 → 小步共创 → 扩围沉淀</h2>
<div class="fde-flow">
  <article class="fde-stage">
    <span class="fde-stage-badge">阶段 1<br>拆解诉求</span>
    <div class="fde-stage-body">
      <h3>把老板、研发、产品、HR 诉求拆开对齐</h3>
      <p>进场先问清目标是个人提效、团队提效还是流程重构，备足不同深度的实战素材以备现场随时升降级。</p>
    </div>
  </article>
  <article class="fde-stage">
    <span class="fde-stage-badge">阶段 2<br>现场校准</span>
    <div class="fde-stage-body">
      <h3>用真机实操与快速原型校准真实水平</h3>
      <p>不轻信问卷或自述，第一期直接上真机操作摸底：基础没通立刻降级从头带，团队熟练则直接切高阶实战。</p>
    </div>
  </article>
  <article class="fde-stage">
    <span class="fde-stage-badge">阶段 3<br>小步共创</span>
    <div class="fde-stage-body">
      <h3>暴露不确定性，分块抛出 Spec 文档共创</h3>
      <p>无行业现成标准时不装 100 分方案，先出 70–80 分草稿逐块确认、当场迭代，最终产出高度贴合团队习惯的规范。</p>
    </div>
  </article>
  <article class="fde-stage">
    <span class="fde-stage-badge">阶段 4<br>扩围沉淀</span>
    <div class="fde-stage-body">
      <h3>第二、三期引入产品与业务完成组织落地</h3>
      <p>按每期反馈滚动调整，把规范从研发组扩到产品与业务协同，留下一套可自运转的团队研发流。</p>
    </div>
  </article>
</div>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="results">← 产出成果</button><button type="button" class="btn btn-b" data-step="lessons">下一项：经验教训 →</button></div></section>'''

    c6_pits = table(['踩过的坑', '原因', '现场改法'], [
        ['调研失真（高估或低估团队）', '企业自述能力往往不等于现场真实操作水平', '用真实操作与快速原型当场校准，保持课程与方案灵活升降级'],
        ['无行业标准答案时硬憋完美方案', '闭门造出的标准拿到现场立刻被否', '坦诚暴露不确定性，先抛七八十分方案分块共创迭代'],
        ['一上来就盲目大投入', '买一体机、微调模型、推翻旧流程风险极高', '坚持由轻到重，先用轻量方案验证价值，除非有硬合规要求'],
    ])
    c6_p6 = f'''<section class="step-body" id="lessons" role="tabpanel" aria-labelledby="step-lessons" tabindex="0" hidden><h2>调研会失真、无标准就共创、坚持由轻到重</h2>
{c6_pits}
<div class="step-controls"><button type="button" class="btn btn-o" data-step="workflow">← 工作流程</button><span></span></div></section>'''

    fde_page(
        'fde-spec-coding',
        '研发 Spec 协作转型',
        '研发 Spec 协作转型',
        '通过五天半三期共创，把研发团队散落的个人 AI 编程工具升级为统一的 Spec Coding 协作规范与角色分工，并沉淀调研升降级、暴露不确定性、由轻到重三条实战原则。',
        '基金公司研发团队从个人零散使用 AI 升级为团队 Spec Coding 协作，沉淀调研失真升降级、暴露不确定性小步共创、由轻到重三条经验。',
        SIX_TABS,
        [c6_p1, c6_p2, c6_p3, c6_p4, c6_p5, c6_p6],
    )

    # ------------------------------------------------------------------
    # Case 07 (from Case 22): Cross-border e-commerce inventory -> restock -> ads
    # ------------------------------------------------------------------
    c7_p1 = '''<section class="step-body" id="profile" role="tabpanel" aria-labelledby="step-profile" tabindex="0"><h2>数千 SKU 高频上新的服装跨境电商小团队</h2>
<div class="fde-kv">
  <div class="fde-kv-item"><div class="fde-kv-k">团队与 SKU</div><div class="fde-kv-v"><strong>10–15 人</strong>服装跨境团队，每季新增 500–800 个 SKU、全年约 <strong>2500–3000 个</strong>。</div></div>
  <div class="fde-kv-item"><div class="fde-kv-k">原有工具</div><div class="fde-kv-v">多平台聚合 SaaS（存库存）、飞书（业务信息）与 Excel（补货公式）三边割裂。</div></div>
  <div class="fde-kv-item"><div class="fde-kv-k">补货逻辑</div><div class="fde-kv-v">结合近三个月销量叠加预测，业务逻辑本身成熟，但全靠人工来回扒数、抄表。</div></div>
  <div class="fde-kv-item"><div class="fde-kv-k">核心瓶颈</div><div class="fde-kv-v">商品数涨到数千后，靠单人在多系统间手工搬运数据与核对发货照片彻底跑不动。</div></div>
</div>
<div class="step-controls"><span></span><button type="button" class="btn btn-b" data-step="needs">下一项：客户诉求 →</button></div></section>'''

    c7_p2 = '''<section class="step-body" id="needs" role="tabpanel" aria-labelledby="step-needs" tabindex="0" hidden><h2>从「打通两个系统」录屏挖出三条真痛点</h2>
<div class="fde-quote">
  <p>「能不能把这个 SaaS 和飞书打通？」——让客户录屏演示一周真实操作后，才看见真正值钱的三大耗时黑洞。</p>
</div>
<div class="fde-cards3">
  <article class="fde-card"><h3>物流靠肉眼看图录单</h3><p>工厂发货靠拍照回传，运营人工看图填单号与进度，1 人每天耗 4–5 小时。</p></article>
  <article class="fde-card"><h3>补货靠跨表手工搬运</h3><p>从 SaaS 扒数填 Excel 套公式再转 PDF 发供应商，每次耗时 2–3 小时。</p></article>
  <article class="fde-card"><h3>低库存仍在空烧广告</h3><p>某 SKU 库存见底时广告仍在持续投放，烧掉预算却发不出货。</p></article>
</div>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="profile">← 客户简介</button><button type="button" class="btn btn-b" data-step="deliverables">下一项：交付物 →</button></div></section>'''

    c7_p3 = '''<section class="step-body" id="deliverables" role="tabpanel" aria-labelledby="step-deliverables" tabindex="0" hidden><h2>不新增客户端，中转库 + Agent 串起全链路</h2>
<div class="fde-deliv">
  <article class="fde-deliv-item"><h3>云端数据库（Supabase）中转层</h3><p>绕过聚合 SaaS 接口开放度低与 Key 失效限制，实现实时库存同步进飞书多维表。</p></article>
  <article class="fde-deliv-item"><h3>物流照片识图回填 Agent</h3><p>自动识别工厂发货照片中的单号与进度并回填，保留运营最终核对确认。</p></article>
  <article class="fde-deliv-item"><h3>固化私有公式的补货 Agent</h3><p>沿用客户既有公式自动筛出需补货 SKU 与数量，人工确认后一键出 PDF 订单发供应商。</p></article>
  <article class="fde-deliv-item"><h3>库存—广告联动规则</h3><p>库存跌破阈值时自动判断并提示调低预算或暂停投放，止住无货空烧广告费。</p></article>
</div>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="needs">← 客户诉求</button><button type="button" class="btn btn-b" data-step="results">下一项：产出成果 →</button></div></section>'''

    c7_p4 = '''<section class="step-body" id="results" role="tabpanel" aria-labelledby="step-results" tabindex="0" hidden><h2>从人工搬数据跃迁到库存反推广告决策</h2>
<div class="fde-metrics">
  <div class="fde-metric"><div class="fde-metric-val">1 小时以内</div><div class="fde-metric-label">物流照片与数据录入（原 1 人每天 4–5 小时）</div></div>
  <div class="fde-metric"><div class="fde-metric-val">自动出单</div><div class="fde-metric-label">替代原 2–3 小时跨表补货计算与 PDF 下单</div></div>
  <div class="fde-metric"><div class="fde-metric-val">三链打通</div><div class="fde-metric-label">实时库存直接反向约束广告预算与暂停动作</div></div>
</div>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="deliverables">← 交付物</button><button type="button" class="btn btn-b" data-step="workflow">下一项：工作流程 →</button></div></section>'''

    c7_p5 = '''<section class="step-body" id="workflow" role="tabpanel" aria-labelledby="step-workflow" tabindex="0" hidden><h2>录屏摸链 → 中转打通 → 渐进长出四段闭环</h2>
<div class="fde-flow">
  <article class="fde-stage">
    <span class="fde-stage-badge">阶段 1<br>录屏调研</span>
    <div class="fde-stage-body">
      <h3>花一周让客户录屏还原全链路操作</h3>
      <p>还原「库存 → 物流 → 补货 → 下单 → 广告」完整链条，并明确分工：规则死的写脚本，识图与跨系统判断才上 Agent。</p>
    </div>
  </article>
  <article class="fde-stage">
    <span class="fde-stage-badge">阶段 2<br>数据打通</span>
    <div class="fde-stage-body">
      <h3>加一层 Supabase 中转，把库存送进飞书</h3>
      <p>用云端数据库中转解决接口限制与权限冲突，让业务方在熟悉的飞书多维表里直接看到实时库存。</p>
    </div>
  </article>
  <article class="fde-stage">
    <span class="fde-stage-badge">阶段 3<br>识图补货</span>
    <div class="fde-stage-body">
      <h3>按瓶颈顺序落地物流识图与自动补货出单</h3>
      <p>先后由 Agent 接手发货照片识图回填与私有补货公式自动出单，全程保留人工最终确认。</p>
    </div>
  </article>
  <article class="fde-stage">
    <span class="fde-stage-badge">阶段 4<br>广告联动</span>
    <div class="fde-stage-body">
      <h3>客户主动提出「库存控制广告」，自然延伸二期</h3>
      <p>看到实时库存后，客户自己提出联动广告投放阈值，低库存自动提醒降额或暂停，跑通全链协同。</p>
    </div>
  </article>
</div>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="results">← 产出成果</button><button type="button" class="btn btn-b" data-step="lessons">下一项：经验教训 →</button></div></section>'''

    c7_pits = table(['踩过的坑', '原因', '现场改法'], [
        ['照字面做「打通 API」', '客户用技术词表达痛点，只接接口解决不了真正耗时环节', '让客户连续录屏演示真实工作，看清完整业务链'],
        ['以为「有 API」就能直接连', '第三方接口开放度低、Key 失效且不支持多团队并发', '加一层开源云端数据库（Supabase）做数据中转'],
        ['交付后权限收回，难以归因 ROI', '上线前未把耗时与财务指标约定成持续追踪机制', '开工前先建「效果基线」，记录改造前各环节人工耗时'],
    ])
    c7_p6 = f'''<section class="step-body" id="lessons" role="tabpanel" aria-labelledby="step-lessons" tabindex="0" hidden><h2>录屏看真相、能写脚本不上 Agent、上线前定基线</h2>
{c7_pits}
<div class="step-controls"><button type="button" class="btn btn-o" data-step="workflow">← 工作流程</button><span></span></div></section>'''

    fde_page(
        'fde-ecommerce-inventory-ads',
        '跨境库存补货联动',
        '跨境库存补货联动',
        '通过一周客户录屏还原全链路，用云端数据库（Supabase）中转绕过接口限制，串起物流识图、自动补货出单与库存—广告联动，将物流照片录入从 4–5 小时压至 1 小时以内。',
        '服装跨境电商通过录屏调研、云端数据库中转与人机协同 Agent，将物流照片录入从 4–5 小时压至 1 小时以内并实现库存—广告联动。',
        SIX_TABS,
        [c7_p1, c7_p2, c7_p3, c7_p4, c7_p5, c7_p6],
    )

    # ------------------------------------------------------------------
    # Case 08 (from Case 11): Foreign trade local asset organization & local agent delivery
    # ------------------------------------------------------------------
    c8_p1 = '''<section class="step-body" id="profile" role="tabpanel" aria-labelledby="step-profile" tabindex="0"><h2>人少体量大的外贸礼品企业，核心资料散落各电脑</h2>
<div class="fde-kv">
  <div class="fde-kv-item"><div class="fde-kv-k">所属行业与规模</div><div class="fde-kv-v">外贸礼品定制出口企业，团队仅<strong>十几人</strong>，年销售额达<strong>数亿元</strong>。</div></div>
  <div class="fde-kv-item"><div class="fde-kv-k">数字资产现状</div><div class="fde-kv-v">合同、样图、美工图、客户交付图与产品模板散落在各员工电脑里，文件间无关联且高度涉密。</div></div>
  <div class="fde-kv-item"><div class="fde-kv-k">基础设施现状</div><div class="fde-kv-v">内网自行串联 4 台路由器、2 台光猫、1 台交换机与软路由，环境极不稳定。</div></div>
  <div class="fde-kv-item"><div class="fde-kv-k">过往数字化经历</div><div class="fde-kv-v">曾花约 <strong>5 万元</strong>买过标准化外贸工具，但遇到几十个个性化碎需求后无人继续陪跑。</div></div>
</div>
<div class="step-controls"><span></span><button type="button" class="btn btn-b" data-step="needs">下一项：客户诉求 →</button></div></section>'''

    c8_p2 = '''<section class="step-body" id="needs" role="tabpanel" aria-labelledby="step-needs" tabindex="0" hidden><h2>数据不出门，把散落文件变成一句话可查的资产</h2>
<div class="fde-quote">
  <p>「能不能以后我直接跟 AI 说一句话，就能把某个客户之前用过的模板、样图找出来？同时帮我盯平台换词、发文章和套海报。」</p>
</div>
<div class="fde-cards3">
  <article class="fde-card"><h3>文件没有关系网</h3><p>资料都在电脑里，但归属哪个客户、产品和项目彼此割裂，人难找、AI 也找不到。</p></article>
  <article class="fde-card"><h3>底层环境跑不起来</h3><p>内网混乱、机器权限各异，光买一个大模型账号根本没法直接进企业干活。</p></article>
  <article class="fde-card"><h3>核心资料绝不外流</h3><p>客户资料与合同属核心机密，绝不能打包带走开发，且碎需求写不成厚文档。</p></article>
</div>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="profile">← 客户简介</button><button type="button" class="btn btn-b" data-step="deliverables">下一项：交付物 →</button></div></section>'''

    c8_p3 = '''<section class="step-body" id="deliverables" role="tabpanel" aria-labelledby="step-deliverables" tabindex="0" hidden><h2>数据留企业，把开发能力送进客户本地电脑</h2>
<div class="fde-deliv">
  <article class="fde-deliv-item"><h3>统一本地网络与运行环境</h3><p>理顺多级混乱内网并统一各台电脑权限与环境，彻底消除环境不一致导致的反复报错。</p></article>
  <article class="fde-deliv-item"><h3>文件关系图谱与规范</h3><p>重新组织各电脑散落文件，建立「客户—产品—项目」清晰归属并文档化沉淀。</p></article>
  <article class="fde-deliv-item"><h3>Harness 任务包与业务 Skill</h3><p>将框架、规范与示例部署到客户本地 Agent（搭框架数小时即可驱动本地跑约 40 小时），沉淀找图、换词、发文、套海报工作流。</p></article>
  <article class="fde-deliv-item"><h3>远程通道与夜间长任务</h3><p>后台连接客户侧 AI，问题日志自动整理回传，长任务放夜间自动运行，不打扰员工白天办公。</p></article>
</div>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="needs">← 客户诉求</button><button type="button" class="btn btn-b" data-step="results">下一项：产出成果 →</button></div></section>'''

    c8_p4 = '''<section class="step-body" id="results" role="tabpanel" aria-labelledby="step-results" tabindex="0" hidden><h2>10 分钟现场破冰，自然催生十几个新需求</h2>
<div class="fde-metrics">
  <div class="fde-metric"><div class="fde-metric-val">10 分钟</div><div class="fde-metric-label">现场解出三角尺刻度难题并出矢量图（原估 1–2 天）</div></div>
  <div class="fde-metric"><div class="fde-metric-val">10–20 个</div><div class="fde-metric-label">从一个小切口自然延伸出的新业务需求</div></div>
  <div class="fde-metric"><div class="fde-metric-val">约 40 小时</div><div class="fde-metric-label">数据不出门，客户本地 Agent 自主持续运行</div></div>
</div>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="deliverables">← 交付物</button><button type="button" class="btn btn-b" data-step="workflow">下一项：工作流程 →</button></div></section>'''

    c8_p5 = '''<section class="step-body" id="workflow" role="tabpanel" aria-labelledby="step-workflow" tabindex="0" hidden><h2>修内网 → 10 分钟破冰 → 理关系 → 本地交付</h2>
<div class="fde-flow">
  <article class="fde-stage">
    <span class="fde-stage-badge">阶段 1<br>先修内网</span>
    <div class="fde-stage-body">
      <h3>进场先理顺基础设施与机器环境</h3>
      <p>先解决多级路由串联的混乱内网与权限差异，扫清 AI 工具进入企业现场的物理障碍。</p>
    </div>
  </article>
  <article class="fde-stage">
    <span class="fde-stage-badge">阶段 2<br>现场破冰</span>
    <div class="fde-stage-body">
      <h3>不写代码，10 分钟解出卡了很久的三角尺样件</h3>
      <p>把不规则刻度三角尺照片丢给 AI 查来源、判含义，约 10 分钟确认刻度实为角度并当场产出矢量图，迅速赢得老板深度信任。</p>
    </div>
  </article>
  <article class="fde-stage">
    <span class="fde-stage-badge">阶段 3<br>资产整理</span>
    <div class="fde-stage-body">
      <h3>把散落文件理出「客户—产品—项目」关系</h3>
      <p>建立跨电脑文件的清晰归属与目录规范，让自然语言检索真正找得准。</p>
    </div>
  </article>
  <article class="fde-stage">
    <span class="fde-stage-badge">阶段 4<br>本地交付</span>
    <div class="fde-stage-body">
      <h3>部署 Harness 任务包 + 夜间长任务迭代</h3>
      <p>前期搭好框架规范交给客户本地 Agent 跑约 40 小时，客户侧 AI 自动整理日志回传，借助远程通道在夜间持续迭代。</p>
    </div>
  </article>
</div>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="results">← 产出成果</button><button type="button" class="btn btn-b" data-step="lessons">下一项：经验教训 →</button></div></section>'''

    c8_pits = table(['踩过的坑', '原因', '现场改法'], [
        ['现场机器环境不一致', '本地跑通，发到客户各台 Windows 机器反复报错', '进场先把网络、权限与运行环境摸清统一'],
        ['核心资料涉密无法带走', '合同与客户图是核心资产，不能打包外发开发', '数据留企业、能力送进去：Harness 任务包部署客户本地 Agent'],
        ['员工白天办公不便打断', '白天现场调试既打断业务又难推进', '建立远程通道连接客户侧 AI，夜间长任务自动跑、日志自动回传'],
    ])
    c8_p6 = f'''<section class="step-body" id="lessons" role="tabpanel" aria-labelledby="step-lessons" tabindex="0" hidden><h2>破冰不写代码、数据不出门、肯干非 AI 脏活</h2>
{c8_pits}
<div class="step-controls"><button type="button" class="btn btn-o" data-step="workflow">← 工作流程</button><span></span></div></section>'''

    fde_page(
        'fde-trade-local-agent',
        '外贸本地资料整理',
        '外贸本地资料整理',
        '数据不出企业，把开发规范与 Harness 任务包部署到客户本地 Agent。进场先修内网、10 分钟现场解出三角尺难题破冰，再把散落各电脑的资料理成可检索的企业资产。',
        '外贸企业通过先修基础设施、10 分钟现场破冰与数据不出门的本地 Agent 交付，把散落文件整理成可检索资产。',
        SIX_TABS,
        [c8_p1, c8_p2, c8_p3, c8_p4, c8_p5, c8_p6],
    )

    # ------------------------------------------------------------------
    # Case 09 (from Case 08): Industrial procurement waste reduction & semantic search
    # ------------------------------------------------------------------
    c9_p1 = '''<section class="step-body" id="profile" role="tabpanel" aria-labelledby="step-profile" tabindex="0"><h2>约 15 个团队共用一套老 ERP 的工业企业</h2>
<div class="fde-kv">
  <div class="fde-kv-item"><div class="fde-kv-k">协作规模</div><div class="fde-kv-v">工业制造企业，围绕同一套运行多年的 ERP 涉及录入、采购、合同、仓储等约 <strong>15 个团队</strong>。</div></div>
  <div class="fde-kv-item"><div class="fde-kv-k">物料复杂度</div><div class="fde-kv-v">小到螺丝、手套，大到卡车、机械臂全在同一库里；同一物料存在多种叫法、描述与单位。</div></div>
  <div class="fde-kv-item"><div class="fde-kv-k">工业采购特点</div><div class="fde-kv-v">工业品买错往往退不回去，只能再买对的，错买件留在仓库多年后报废。</div></div>
  <div class="fde-kv-item"><div class="fde-kv-k">隐性损失</div><div class="fde-kv-v">传统关键词检索顶不住海量脏数据，持续引发重复建档与错误采购。</div></div>
</div>
<div class="step-controls"><span></span><button type="button" class="btn btn-b" data-step="needs">下一项：客户诉求 →</button></div></section>'''

    c9_p2 = '''<section class="step-body" id="needs" role="tabpanel" aria-labelledby="step-needs" tabindex="0" hidden><h2>从一句「ERP 不好用」一路追到真实财务损失</h2>
<div class="fde-quote">
  <p>「我明明知道这个部件数据库里有，我上次还用过，但现在就是找不到。」</p>
</div>
<div class="vat-diff">
  <h3>追根究底画出的财务因果链</h3>
  <p><strong>搜索困难 → 重复录入 → 数据污染 → 错误/重复采购 → 库存积压 → 最终报废 → 真实财务损失</strong></p>
</div>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="profile">← 客户简介</button><button type="button" class="btn btn-b" data-step="deliverables">下一项：交付物 →</button></div></section>'''

    c9_p3 = '''<section class="step-body" id="deliverables" role="tabpanel" aria-labelledby="step-deliverables" tabindex="0" hidden><h2>数据清洗 + 语义检索 + 可验证的 ROI 基线</h2>
<div class="fde-deliv">
  <article class="fde-deliv-item"><h3>历史物料数据清洗</h3><p>先清理历史库里的重复条目与命名不一致，给语义检索打干净底子，不把采购拍板权交给大模型。</p></article>
  <article class="fde-deliv-item"><h3>工业物料语义检索</h3><p>理解业务人员口语描述背后的真实物料语义，把同一部件的不同叫法与单位精准对上号。</p></article>
  <article class="fde-deliv-item"><h3>15 个功能点打分与投票清单</h3><p>跨 15 个团队梳理问题、七八维打分排雷，并由各业务部门共同投票锁定落地优先级。</p></article>
  <article class="fde-deliv-item"><h3>历史基线与分阶段 ROI 验证</h3><p>建立从操作摩擦到采购浪费的基线指标，上线后持续跟踪重复数据与错误采购变化。</p></article>
</div>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="needs">← 客户诉求</button><button type="button" class="btn btn-b" data-step="results">下一项：产出成果 →</button></div></section>'''

    c9_val = table(['验收层次', '执行标准'], [
        ['过程指标（仅参考）', '模型准确率、员工主观觉得搜索变快——只作参考，不当最终交付标准'],
        ['业务指标（真验收）', '对比历史基线验证：重复数据是否减少、库清洁度是否提升、错误采购与浪费是否下降'],
        ['价值确认', '由客户业务人员依据严格数据核算亲口确认「这笔钱确实省下来了」才算成立'],
    ])
    c9_p4 = f'''<section class="step-body" id="results" role="tabpanel" aria-labelledby="step-results" tabindex="0" hidden><h2>把模糊抱怨变成可衡量、由业务签认的省钱动作</h2>
<div class="fde-metrics">
  <div class="fde-metric"><div class="fde-metric-val">15 个团队</div><div class="fde-metric-label">跨部门对齐并投票锁定高胜率优先级</div></div>
  <div class="fde-metric"><div class="fde-metric-val">两周快赢</div><div class="fde-metric-label">先摘低垂果实，两周内让业务见到初步结果</div></div>
  <div class="fde-metric"><div class="fde-metric-val">业务签认</div><div class="fde-metric-label">以采购行为改变和历史基线对比作为验收依据</div></div>
</div>
{c9_val}
<div class="step-controls"><button type="button" class="btn btn-o" data-step="deliverables">← 交付物</button><button type="button" class="btn btn-b" data-step="workflow">下一项：工作流程 →</button></div></section>'''

    c9_p5 = '''<section class="step-body" id="workflow" role="tabpanel" aria-labelledby="step-workflow" tabindex="0" hidden><h2>空杯调研 → 两层排雷 → 两周快赢 → 移交追踪</h2>
<div class="fde-flow">
  <article class="fde-stage">
    <span class="fde-stage-badge">阶段 1<br>空杯调研</span>
    <div class="fde-stage-body">
      <h3>坐到业务旁边看真实操作，追出财务因果链</h3>
      <p>不带现成产品进场，围绕 ERP 上下游 15 个团队访谈并旁观，用「为什么 → 然后呢 → 影响了什么」把抱怨追到财务损失。</p>
    </div>
  </article>
  <article class="fde-stage">
    <span class="fde-stage-badge">阶段 2<br>两层筛选</span>
    <div class="fde-stage-body">
      <h3>七八维打分排雷 + 业务代表投票定先后</h3>
      <p>提前排除无数据、老系统不让写回、业务不愿配合等「能做但落地会死」的坑，再召集各部门投票排优先级。</p>
    </div>
  </article>
  <article class="fde-stage">
    <span class="fde-stage-badge">阶段 3<br>快赢反复</span>
    <div class="fde-stage-body">
      <h3>两周见效，允许中途反复与缩回重校</h3>
      <p>先用历史数据建基线并两周出初步结果；发现定义偏差就立刻缩回重校，每一步建立在前一步验证之上。</p>
    </div>
  </article>
  <article class="fde-stage">
    <span class="fde-stage-badge">阶段 4<br>持续追踪</span>
    <div class="fde-stage-body">
      <h3>移交后持续盯效果，绝不收钱撤走</h3>
      <p>上线后持续跟踪采纳度与效果是否衰减，直到业务方亲口确认采购浪费确实下降。</p>
    </div>
  </article>
</div>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="results">← 产出成果</button><button type="button" class="btn btn-b" data-step="lessons">下一项：经验教训 →</button></div></section>'''

    c9_pits = table(['踩过的坑', '原因', '现场改法'], [
        ['不愿花时间啃旧 ERP 流程', '只拿表层需求写代码，AI 只是在错误问题上做得更漂亮', '肯啃脏活累活，先追出直指财务损失的根因链'],
        ['跨部门隐性冲突在大会上不说', '十几个团队利益不同，抵触情绪藏在台面下', '不只开大会，提前一对一沟通各利益相关方化解分歧'],
        ['技术能做、落地却死', '做完才发现老系统不让写回或一线不信输出', '开工前七八维打分排雷，再由业务代表投票定优先级'],
    ])
    c9_p6 = f'''<section class="step-body" id="lessons" role="tabpanel" aria-labelledby="step-lessons" tabindex="0" hidden><h2>ROI 定义前置，上线后持续衡量</h2>
{c9_pits}
<div class="fde-deliv">
  <article class="fde-deliv-item"><h3>ROI 前置四问</h3><p>解决了企业一年少损失多少？数字怎么算？数据从哪来？最后谁来签字确认？</p></article>
  <article class="fde-deliv-item"><h3>上线只是开始</h3><p>绝不做完、收钱、撤走；持续盯住一线采购行为是否真的改变，才是真落地。</p></article>
</div>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="workflow">← 工作流程</button><span></span></div></section>'''

    fde_page(
        'fde-industrial-procurement',
        '工业采购浪费治理',
        '工业采购浪费治理',
        '坐到业务旁边把「ERP 不好用」一路追到错误采购与库存报废，用数据清洗和语义检索治理重复录入，以两周快赢和业务签认 ROI 保障真实采纳。',
        '工业企业通过根因追问、多维打分、两周快赢与业务方签认 ROI，用数据清洗与语义检索减少重复录入和采购浪费。',
        SIX_TABS,
        [c9_p1, c9_p2, c9_p3, c9_p4, c9_p5, c9_p6],
    )

    # ------------------------------------------------------------------
    # Mfg Case 01: Raw-material procurement quote comparison & landed cost
    # ------------------------------------------------------------------
    m1_p1 = '''<section class="step-body" id="profile" role="tabpanel" aria-labelledby="step-profile" tabindex="0"><h2>多批次采购原材料与外购件的制造工厂</h2>
<div class="fde-kv">
  <div class="fde-kv-item"><div class="fde-kv-k">适用行业</div><div class="fde-kv-v">五金铸造、机加工、机电装配、化工包材等制造企业</div></div>
  <div class="fde-kv-item"><div class="fde-kv-k">报价输入</div><div class="fde-kv-v">同一批物料同时收到 5–10 家供应商的微信文字、手机拍图、PDF 与 Excel 报价。</div></div>
  <div class="fde-kv-item"><div class="fde-kv-k">口径差异</div><div class="fde-kv-v">含税与未税混杂、包运与自提不同、账期涵盖现款与月结 30/60 天、材料牌号与单位写法各异。</div></div>
  <div class="fde-kv-item"><div class="fde-kv-k">系统环境</div><div class="fde-kv-v">询比价长期发生在微信、邮箱与个人表格里，<strong>不接老 ERP 即可独立切入</strong>。</div></div>
</div>
<div class="step-controls"><span></span><button type="button" class="btn btn-b" data-step="needs">下一项：客户诉求 →</button></div></section>'''

    m1_p2 = '''<section class="step-body" id="needs" role="tabpanel" aria-labelledby="step-needs" tabindex="0" hidden><h2>把口径各异的报价单快速算清真实到厂成本</h2>
<div class="fde-quote">
  <p>「每次询完 8 家供应商，光是整理微信、PDF 和表格、换算含税运费和账期就要耗掉大半天，漏看一个条件就会买贵。」</p>
</div>
<div class="fde-cards3">
  <article class="fde-card"><h3>格式杂乱难汇总</h3><p>微信文字、图片、PDF 与多版 Excel 混杂，人工逐条抄录进统一表耗时且易出错。</p></article>
  <article class="fde-card"><h3>裸价误导决策</h3><p>加上税率、运费、包装费与账期资金成本后，真实到厂成本排名常常反转。</p></article>
  <article class="fde-card"><h3>缺项异常难发现</h3><p>某家漏报运费、悄悄改了材料等级或交期拉长，混在几十行数字里极易被忽略。</p></article>
</div>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="profile">← 客户简介</button><button type="button" class="btn btn-b" data-step="deliverables">下一项：交付物 →</button></div></section>'''

    m1_div = table(['AI 与程序负责', '采购员与老板负责'], [
        ['AI 解析微信截图、PDF、邮件与表格，抽取材质、规格、单价、税率、运费与账期并附原文溯源', '核对材质等级或规格存疑条目，确认是否属同一可比物料'],
        ['确定性代码按采购确认的公式，统一折算含税到厂成本与总价排名', '结合交期、质量稳定性与合作历史做最终定标决策'],
        ['自动标红缺运费、缺税率、起订量不符或偏离历史价过大的异常项，生成谈判清单', '拿着差异点与供应商议价，不让系统自动下采购单'],
    ])
    m1_p3 = f'''<section class="step-body" id="deliverables" role="tabpanel" aria-labelledby="step-deliverables" tabindex="0" hidden><h2>不接老 ERP 的采购智能比价助手</h2>
<div class="fde-deliv">
  <article class="fde-deliv-item"><h3>多格式报价提取</h3><p>支持直接上传或粘贴 PDF、Excel、邮件与微信报价图，每条提取结果保留原文依据。</p></article>
  <article class="fde-deliv-item"><h3>确定性到厂成本换算</h3><p>按企业自定的税率、运费、包装、汇率及账期规则，由确定性代码统一算账，不让大模型做算术。</p></article>
  <article class="fde-deliv-item"><h3>缺项预警与历史价对比</h3><p>缺运费、含税口径不明、规格不符或明显高于历史成交价的报价自动标红单列。</p></article>
  <article class="fde-deliv-item"><h3>比价表与谈判要点导出</h3><p>一键导出可直接呈报老板审批的统一比价表，并按供应商列出待追问与议价项。</p></article>
</div>
<h3>人机分工</h3>
{m1_div}
<div class="step-controls"><button type="button" class="btn btn-o" data-step="needs">← 客户诉求</button><button type="button" class="btn btn-b" data-step="results">下一项：产出成果 →</button></div></section>'''

    m1_p4 = '''<section class="step-body" id="results" role="tabpanel" aria-labelledby="step-results" tabindex="0" hidden><h2>用已定标旧单直接检验提效与防错</h2>
<div class="fde-metrics">
  <div class="fde-metric"><div class="fde-metric-val">不接老 ERP</div><div class="fde-metric-label">直接处理现有报价文件，1–2 周可出首版试跑</div></div>
  <div class="fde-metric"><div class="fde-metric-val">分钟级</div><div class="fde-metric-label">把半天手工抄录换算压缩至人工复核时间</div></div>
  <div class="fde-metric"><div class="fde-metric-val">全溯源</div><div class="fde-metric-label">每个数字可回查原文，缺项异常全部显性标红</div></div>
</div>
<div class="fde-cards3">
  <article class="fde-card"><h3>堵住口径隐性多花</h3><p>不再被未税裸价误导，把税率、运费、账期拉齐到同一工厂门口再拍板。</p></article>
  <article class="fde-card"><h3>用历史旧单直接验收</h3><p>抽 10–20 批已定标历史单重算，核对到厂单价、排名一致率、缺项拦截率与总耗时。</p></article>
  <article class="fde-card"><h3>自动沉淀报价档案</h3><p>告别报价单散落个人微信，后续复盘涨价与人员交接都有完整底稿。</p></article>
</div>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="deliverables">← 交付物</button><button type="button" class="btn btn-b" data-step="workflow">下一项：工作流程 →</button></div></section>'''

    m1_p5 = '''<section class="step-body" id="workflow" role="tabpanel" aria-labelledby="step-workflow" tabindex="0" hidden><h2>拿上次定标原始报价单，四步小步跑通</h2>
<div class="fde-flow">
  <article class="fde-stage">
    <span class="fde-stage-badge">阶段 1<br>看实物单</span>
    <div class="fde-stage-body">
      <h3>看上次定标的原始报价和最终比价表</h3>
      <p>现场确认同一批材料里，究竟是哪项运费、税费、账期或包装条件改变了最终排名。</p>
    </div>
  </article>
  <article class="fde-stage">
    <span class="fde-stage-badge">阶段 2<br>定规则库</span>
    <div class="fde-stage-body">
      <h3>固化单位、税率与到厂成本公式</h3>
      <p>与采购及财务共同确认换算口径，明确缺项必须标红停下，绝不默认填零。</p>
    </div>
  </article>
  <article class="fde-stage">
    <span class="fde-stage-badge">阶段 3<br>旧单盲测</span>
    <div class="fde-stage-body">
      <h3>用未参与配置的已定标旧单回测</h3>
      <p>刻意纳入缺运费、改规格、不同单位和手拍图片，对比排名准确度与含复核总耗时。</p>
    </div>
  </article>
  <article class="fde-stage">
    <span class="fde-stage-badge">阶段 4<br>扩类迭代</span>
    <div class="fde-stage-body">
      <h3>单品类跑稳后再扩品类与历史涨价复盘</h3>
      <p>在真实采购周里跟着采购员打磨导出格式，确认省时省钱后再逐步扩展到外购件与年度涨价排查。</p>
    </div>
  </article>
</div>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="results">← 产出成果</button><button type="button" class="btn btn-b" data-step="lessons">下一项：经验教训 →</button></div></section>'''

    m1_pits = table(['容易踩的坑', '原因', '正确做法'], [
        ['让大模型直接做算术换算', '多位小数与单位换算易出幻觉，算错一次就会失去业务信任', 'AI 只做文档字段提取，税率、运费与到厂成本全交确定性代码计算'],
        ['材质等级不同却强行合并比价', '牌号或公差差一点单价就差 20%，混排会严重误导决策', '规格或等级不一致条目单独高亮，须采购确认可替代再合并'],
        ['首版就要求双向打通老 ERP', '老系统接口改造周期长、风险高，易拖垮项目', '首版只做文件输入与比价表导出，跑出价值后再谈下游对接'],
    ])
    m1_p6 = f'''<section class="step-body" id="lessons" role="tabpanel" aria-labelledby="step-lessons" tabindex="0" hidden><h2>确定性公式托底，透明溯源赢信任</h2>
{m1_pits}
<div class="fde-deliv">
  <article class="fde-deliv-item"><h3>采购端只讲一句话：帮你少花钱</h3><p>围绕避免买贵、抓出漏项、拿数据议价算账，老板和采购都能立刻看懂价值。</p></article>
  <article class="fde-deliv-item"><h3>自然延伸到历史涨价复盘</h3><p>报价数据沉淀后，可顺手拉出历年涨价曲线，找出原材料已跌价但未回调的供应商重新议价。</p></article>
</div>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="workflow">← 工作流程</button><span></span></div></section>'''

    fde_page(
        'fde-procurement-quote-compare',
        '制造业采购比价',
        '制造业采购比价',
        '不改老 ERP，把散落在微信、PDF 与表格中的多家供应商报价自动提取，用确定性代码统一折算含税、运费与账期后的真实到厂成本，并标红缺项异常辅助议价。',
        '制造业不改老 ERP，用 AI 提取多格式供应商报价并由确定性代码统一折算含税、运费与账期到厂成本，拦截缺项异常并辅助谈判。',
        SIX_TABS,
        [m1_p1, m1_p2, m1_p3, m1_p4, m1_p5, m1_p6],
    )

    # ------------------------------------------------------------------
    # Mfg Case 02: Customer PO extraction & SKU reconciliation
    # ------------------------------------------------------------------
    m2_p1 = '''<section class="step-body" id="profile" role="tabpanel" aria-labelledby="step-profile" tabindex="0"><h2>高频接收多格式客户采购单的制造与配套企业</h2>
<div class="fde-kv">
  <div class="fde-kv-item"><div class="fde-kv-k">适用行业</div><div class="fde-kv-v">工业耗材、汽配、电子配套、五金批发及出口制造企业</div></div>
  <div class="fde-kv-item"><div class="fde-kv-k">订单复杂度</div><div class="fde-kv-v">单张客户采购单常含十几到几十行明细，模板各异，且常在发货前发修订改单。</div></div>
  <div class="fde-kv-item"><div class="fde-kv-k">人工录入痛点</div><div class="fde-kv-v">客户编码、品名和包装单位（箱/件/公斤）常与厂内不一致，逐行查表录单耗时易错。</div></div>
  <div class="fde-kv-item"><div class="fde-kv-k">错误代价高</div><div class="fde-kv-v">录错料号、看漏箱支换算或把旧单放进车间，直接导致发错货与返工赔款。</div></div>
</div>
<div class="step-controls"><span></span><button type="button" class="btn btn-b" data-step="needs">下一项：客户诉求 →</button></div></section>'''

    m2_p2 = '''<section class="step-body" id="needs" role="tabpanel" aria-labelledby="step-needs" tabindex="0" hidden><h2>解放枯燥录单，把错料错量拦在车间之前</h2>
<div class="fde-quote">
  <p>「旺季一天几十份客户采购单，一份四五十行，光对料号、算箱数和查改单就眼睛发花，漏看一行赔一单够付半年软件费。」</p>
</div>
<div class="fde-cards3">
  <article class="fde-card"><h3>客户与厂内料号不一</h3><p>同一产品在不同客户单据里叫法与编码完全不同，新人极易选错相似型号。</p></article>
  <article class="fde-card"><h3>箱规与计量单位混用</h3><p>客户写箱或套、厂内按件或公斤入库，金额看着没错，实际数量却差了一倍。</p></article>
  <article class="fde-card"><h3>多轮改单与条款暗改</h3><p>修订版采购单悄悄改了数量、账期、交期或收货地址，人工比对极易漏看。</p></article>
</div>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="profile">← 客户简介</button><button type="button" class="btn btn-b" data-step="deliverables">下一项：交付物 →</button></div></section>'''

    m2_div = table(['AI 与程序负责', '销售内勤与跟单负责'], [
        ['AI 解析客户 PDF、图片与表格采购单，提取逐行明细、交期与条款', '逐条复核系统标红的异常行，确认最终可执行内容'],
        ['按对照表完成料号映射与箱支换算，比对原报价或前版找出改单差异', '遇一对多料号、新品或条款冲突时，与客户或业务澄清'],
        ['导出标准 Excel/CSV 录单草稿并关联原始单据位置', '审核通过后按权限导入或转交排产，系统不自动放行生产'],
    ])
    m2_p3 = f'''<section class="step-body" id="deliverables" role="tabpanel" aria-labelledby="step-deliverables" tabindex="0" hidden><h2>不改老 ERP 的订单提取与核对工作台</h2>
<div class="fde-deliv">
  <article class="fde-deliv-item"><h3>多模板采购单提取</h3><p>无需为每个客户写死固定模板，自动识别不同版式 PDF、扫描件与表格的逐行明细。</p></article>
  <article class="fde-deliv-item"><h3>料号映射与单位换算</h3><p>结合历史对照表自动匹配内部料号并换算箱支单位；映射不唯一或遇新品强制留空标红。</p></article>
  <article class="fde-deliv-item"><h3>改单差异与条款拦截</h3><p>对照原报价单与前版订单，逐行标红数量增减、单价偏差、重复下单与账期地址改动。</p></article>
  <article class="fde-deliv-item"><h3>标准录单草稿导出</h3><p>复核后一键导出厂内标准导入表格，保留原始附件位置方便随时抽查。</p></article>
</div>
<h3>人机分工</h3>
{m2_div}
<div class="step-controls"><button type="button" class="btn btn-o" data-step="needs">← 客户诉求</button><button type="button" class="btn btn-b" data-step="results">下一项：产出成果 →</button></div></section>'''

    m2_p4 = '''<section class="step-body" id="results" role="tabpanel" aria-labelledby="step-results" tabindex="0" hidden><h2>提效与防错双线验收</h2>
<div class="fde-metrics">
  <div class="fde-metric"><div class="fde-metric-val">分钟级</div><div class="fde-metric-label">将几十行订单的逐行核对与录表压缩为快速复核</div></div>
  <div class="fde-metric"><div class="fde-metric-val">逐行标红</div><div class="fde-metric-label">错料、错量与改单前置拦截，漏报即判严重错误</div></div>
  <div class="fde-metric"><div class="fde-metric-val">标准导出</div><div class="fde-metric-label">首版不改老系统，导出标准表跑稳再谈写回</div></div>
</div>
<div class="fde-cards3">
  <article class="fde-card"><h3>释放跟单人力</h3><p>旺季集中下单无需连夜手工抄单，同样人手可承接更高订单量。</p></article>
  <article class="fde-card"><h3>把低级错误挡在门外</h3><p>箱规换算、多版改单与条款变动由程序逐项比对，大幅降低发错货赔款。</p></article>
  <article class="fde-card"><h3>料号规则沉淀成资产</h3><p>取主力客户历史订单含改单做盲测验收，同时把老跟单的料号记忆留进公司库。</p></article>
</div>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="deliverables">← 交付物</button><button type="button" class="btn btn-b" data-step="workflow">下一项：工作流程 →</button></div></section>'''

    m2_p5 = '''<section class="step-body" id="workflow" role="tabpanel" aria-labelledby="step-workflow" tabindex="0" hidden><h2>挑一个高频客户切入，先出草稿再谈对接</h2>
<div class="fde-flow">
  <article class="fde-stage">
    <span class="fde-stage-badge">阶段 1<br>看异常单</span>
    <div class="fde-stage-body">
      <h3>让销售内勤演示一笔正常单和一笔改过版的异常单</h3>
      <p>现场看客户料号如何映射厂内编号、怎样确认最终版本、哪些坑曾导致发错货。</p>
    </div>
  </article>
  <article class="fde-stage">
    <span class="fde-stage-badge">阶段 2<br>定拦截线</span>
    <div class="fde-stage-body">
      <h3>明确必须停下来人工确认的红线规则</h3>
      <p>设定料号不唯一、箱规未登记、与原报价条款不符及疑似重复下单等强制标红规则。</p>
    </div>
  </article>
  <article class="fde-stage">
    <span class="fde-stage-badge">阶段 3<br>留样回测</span>
    <div class="fde-stage-body">
      <h3>用未参与调试的历史订单逐行盲测</h3>
      <p>重点压低未标红的错料与错量漏报数，并把人工复核耗时计入总时间对比原基线。</p>
    </div>
  </article>
  <article class="fde-stage">
    <span class="fde-stage-badge">阶段 4<br>滚动扩客</span>
    <div class="fde-stage-body">
      <h3>跑通 1–3 个大客户后滚动覆盖更多模板</h3>
      <p>在日常核单中持续补齐新料号映射；确认长期稳定且有回报后再评估对接自动录入。</p>
    </div>
  </article>
</div>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="results">← 产出成果</button><button type="button" class="btn btn-b" data-step="lessons">下一项：经验教训 →</button></div></section>'''

    m2_pits = table(['容易踩的坑', '原因', '正确做法'], [
        ['首版强求全自动直接写进老 ERP', '只要 1% 料号偏差进了生产排期，损失远超省下的人工', '先做自动提取、逐行标红与标准导出，让人高效复核把关'],
        ['料号模糊匹配时自动猜一个', '工业型号差一个字母可能材质电压全不同，猜错后果严重', '非精确映射或一对多候选强制标红列候选项，由内勤点选'],
        ['只提取当前单、不对比前版改单', '客户在原订单号上发修订件，不比对极易漏看暗改条款', '把原报价与前序版本一并比对，显式标出改单差异'],
    ])
    m2_p6 = f'''<section class="step-body" id="lessons" role="tabpanel" aria-labelledby="step-lessons" tabindex="0" hidden><h2>宁可多标红一个待确认，绝不漏放一个错料单</h2>
{m2_pits}
<div class="fde-deliv">
  <article class="fde-deliv-item"><h3>错料漏报是头号验收红线</h3><p>业务最在意的不是 98% 的识别率，而是剩下 2% 拿不准的地方有没有老老实实标红让人看。</p></article>
  <article class="fde-deliv-item"><h3>极易单点切入并全厂复制</h3><p>不碰老系统、输入输出清晰，一个客户跑通后很快就能推广到全厂销售单与采购收货单核对。</p></article>
</div>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="workflow">← 工作流程</button><span></span></div></section>'''

    fde_page(
        'fde-order-po-reconciliation',
        '制造业订单核对',
        '制造业订单核对',
        '不改老 ERP，自动提取不同格式客户采购单的逐行明细、映射厂内料号与计量单位、逐行标红改单差异与异常，导出可直接复核的标准录单草稿。',
        '制造企业不改老 ERP，用 AI 自动提取客户采购单明细、完成料号映射与单位换算、拦截改单差异并导出标准录单草稿。',
        SIX_TABS,
        [m2_p1, m2_p2, m2_p3, m2_p4, m2_p5, m2_p6],
    )

    # ------------------------------------------------------------------
    # Mfg Case 03: Fast product quoting & historical non-standard quote search
    # ------------------------------------------------------------------
    m3_p1 = '''<section class="step-body" id="profile" role="tabpanel" aria-labelledby="step-profile" tabindex="0"><h2>产品选型复杂或承接非标定制的制造厂</h2>
<div class="fde-kv">
  <div class="fde-kv-item"><div class="fde-kv-k">适用行业</div><div class="fde-kv-v">机电传动、机加工、钣金、模具、工业包装与非标零部件工厂</div></div>
  <div class="fde-kv-item"><div class="fde-kv-k">标品选型痛点</div><div class="fde-kv-v">参数组合与阶梯价散落在多层 Excel 里，做一份规范报价常耗 1–2 小时，新人易套错公式。</div></div>
  <div class="fde-kv-item"><div class="fde-kv-k">非标估价痛点</div><div class="fde-kv-v">历史非标报价散落在旧文件夹和老师傅脑子里，翻找一张相似历史旧单耗时极久。</div></div>
  <div class="fde-kv-item"><div class="fde-kv-k">组织隐忧</div><div class="fde-kv-v">报价慢直接丢单，更担心核心估价老师傅离职或退休后新人接不住报价。</div></div>
</div>
<div class="step-controls"><span></span><button type="button" class="btn btn-b" data-step="needs">下一项：客户诉求 →</button></div></section>'''

    m3_p2 = '''<section class="step-body" id="needs" role="tabpanel" aria-labelledby="step-needs" tabindex="0" hidden><h2>出价更快、口径更稳，同时沉淀老师傅报价依据</h2>
<div class="fde-quote">
  <p>「客户询价等不了三天，别人半天发来报价，我们还在翻旧文件夹等老师傅看；让新人自己报又怕漏算工序直接报亏。」</p>
</div>
<div class="fde-cards3">
  <article class="fde-card"><h3>询价信息零散不全</h3><p>客户在微信或邮件里发来零碎参数，业务员反复追问规格耗费大量沟通时间。</p></article>
  <article class="fde-card"><h3>复杂表格易算漏</h3><p>材料价、加工费、起订量与折扣散落多表，改一次底价极易漏同步。</p></article>
  <article class="fde-card"><h3>历史旧单难检索</h3><p>做过几千张非标件报价，却无法按材料、尺寸、工艺与批量秒找出最像的前三张。</p></article>
</div>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="profile">← 客户简介</button><button type="button" class="btn btn-b" data-step="deliverables">下一项：交付物 →</button></div></section>'''

    m3_div = table(['AI 与程序负责', '估价员 / 销售负责人负责'], [
        ['AI 提取客户询价参数，缺项自动生成待问清单', '确认模糊技术要求，补齐图纸、公差或交期信息'],
        ['标准选型用确定性公式核价；非标件召回相似旧单并标出差异', '审核相似旧单可参考度，针对公差、工装与工艺做专业调整'],
        ['生成内外分离的对客报价草稿，自动隔离内部底价与毛利阈值', '最终审批折扣、交期与付款条件后对外发出'],
    ])
    m3_p3 = f'''<section class="step-body" id="deliverables" role="tabpanel" aria-labelledby="step-deliverables" tabindex="0" hidden><h2>「公式核价 + 历史相似件检索」报价辅助助手</h2>
<div class="fde-deliv">
  <article class="fde-deliv-item"><h3>询价提取与待问清单</h3><p>把零散微信、邮件与表格询价解析为标准参数表，缺少关键参数时自动生成待问清单。</p></article>
  <article class="fde-deliv-item"><h3>标准选型公式核价引擎</h3><p>将主力产品线散落在复杂 Excel 中的定价与选配规则固化为确定性代码，算价零幻觉。</p></article>
  <article class="fde-deliv-item"><h3>非标历史库与相似旧单比对</h3><p>沉淀历史已复核报价，新询价到达时秒推相似旧单并显式标出材料、尺寸与工艺差异，不承诺纯图纸全自动算死价。</p></article>
  <article class="fde-deliv-item"><h3>内外分离的报价草稿</h3><p>内部视图保留成本与毛利测算，对客导出自动剥离内部底价，完整留存多版调价记录。</p></article>
</div>
<h3>人机分工</h3>
{m3_div}
<div class="step-controls"><button type="button" class="btn btn-o" data-step="needs">← 客户诉求</button><button type="button" class="btn btn-b" data-step="results">下一项：产出成果 →</button></div></section>'''

    m3_p4 = '''<section class="step-body" id="results" role="tabpanel" aria-labelledby="step-results" tabindex="0" hidden><h2>报价提速、防漏项，降低对单一老师傅依赖</h2>
<div class="fde-metrics">
  <div class="fde-metric"><div class="fde-metric-val">分钟级</div><div class="fde-metric-label">标准系列快速生成规范报价草稿</div></div>
  <div class="fde-metric"><div class="fde-metric-val">秒找旧单</div><div class="fde-metric-label">非标相似历史报价与差异即时召回</div></div>
  <div class="fde-metric"><div class="fde-metric-val">经验留存</div><div class="fde-metric-label">每复核一单自动沉淀，新人也能起草初稿</div></div>
</div>
<div class="fde-cards3">
  <article class="fde-card"><h3>快一步抢成交</h3><p>在同行排期算价时率先给出专业清晰的报价单，显著提升询盘转化机会。</p></article>
  <article class="fde-card"><h3>防漏项守毛利</h3><p>把开机费、表面处理、包装与税运变成必检项，客户压价时一眼看清毛利底线。</p></article>
  <article class="fde-card"><h3>盲测验收才上线</h3><p>标准系列用历史订单盲测价差，非标件请资深估价员盲评推荐前三旧单可参考度，对外报价一律人工批准。</p></article>
</div>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="deliverables">← 交付物</button><button type="button" class="btn btn-b" data-step="workflow">下一项：工作流程 →</button></div></section>'''

    m3_p5 = '''<section class="step-body" id="workflow" role="tabpanel" aria-labelledby="step-workflow" tabindex="0" hidden><h2>先啃下一个主力产品线或一类零件</h2>
<div class="fde-flow">
  <article class="fde-stage">
    <span class="fde-stage-badge">阶段 1<br>收窄范围</span>
    <div class="fde-stage-body">
      <h3>只挑出货占比最高的一个系列或一类非标件</h3>
      <p>收集最新价目表、选配公式及 50–200 份已复核历史报价单，绝不一口气铺全厂。</p>
    </div>
  </article>
  <article class="fde-stage">
    <span class="fde-stage-badge">阶段 2<br>双轨搭建</span>
    <div class="fde-stage-body">
      <h3>区分「公式算死」与「历史参考」两部分</h3>
      <p>确定性规则写进程序公式，非标部分做相似旧单召回与差异展示，并建立防漏必检项。</p>
    </div>
  </article>
  <article class="fde-stage">
    <span class="fde-stage-badge">阶段 3<br>资深盲测</span>
    <div class="fde-stage-body">
      <h3>用未参与配置的历史询价请老师傅盲评</h3>
      <p>核对公式精度、缺参数追问及相似旧单可参考比例，把差异展示打磨到一眼看懂。</p>
    </div>
  </article>
  <article class="fde-stage">
    <span class="fde-stage-badge">阶段 4<br>边用边存</span>
    <div class="fde-stage-body">
      <h3>业务起草、老师傅把关，复核后自动回流库</h3>
      <p>经验库随日常报价越用越准，单品类跑稳后再扩展到第二个产品系列。</p>
    </div>
  </article>
</div>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="results">← 产出成果</button><button type="button" class="btn btn-b" data-step="lessons">下一项：经验教训 →</button></div></section>'''

    m3_pits = table(['容易踩的坑', '原因', '正确做法'], [
        ['承诺「纯图纸全自动报准价」', '复杂公差、装夹与隐性损耗纯靠大模型直算误差极大，报低亏钱报高丢单', '定位为相似旧单秒查 + 差异提醒 + 辅助草稿，复杂工艺与定价权留给人'],
        ['让大模型直接套复杂阶梯公式算价', '算术幻觉与漏条件会让销售不敢使用', 'AI 读询价、查旧单，所有定价与毛利计算交确定性代码'],
        ['内部底价与对客报价混在同一模板', '业务员随手转发极易把成本与毛利阈值发给客户', '系统强制隔离内部测算与对客草稿，一键导出绝不夹带内部底价'],
    ])
    m3_p6 = f'''<section class="step-body" id="lessons" role="tabpanel" aria-labelledby="step-lessons" tabindex="0" hidden><h2>严守边界，做老师傅的「超级副驾」</h2>
{m3_pits}
<div class="fde-deliv">
  <article class="fde-deliv-item"><h3>销售端只讲一句话：帮你更快接订单</h3><p>帮老师傅省掉 80% 翻旧单、抄参数、排版报价的杂活，老师傅最愿意配合沉淀经验。</p></article>
  <article class="fde-deliv-item"><h3>单系列 1–2 周先出原型</h3><p>先拿一个高频主力系列跑通询价到出稿闭环，让老板尽快看到真实提速。</p></article>
</div>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="workflow">← 工作流程</button><span></span></div></section>'''

    fde_page(
        'fde-manufacturing-smart-quoting',
        '制造业快速报价',
        '制造业快速报价',
        '把复杂选型 Excel 公式与老师傅的历史非标报价统一沉淀：标准系列用确定性公式核价，非标件秒查相似旧单并标出差异，快速生成内外分离的对客报价草稿。',
        '制造企业结合确定性公式核价与历史非标相似旧单检索，在不盲目承诺纯图纸全自动算价的前提下提升报价速度并沉淀老师傅经验。',
        SIX_TABS,
        [m3_p1, m3_p2, m3_p3, m3_p4, m3_p5, m3_p6],
    )

    # ------------------------------------------------------------------
    # Mfg Case 04: Contract milestone collection & retention money radar
    # ------------------------------------------------------------------
    m4_p1 = '''<section class="step-body" id="profile" role="tabpanel" aria-labelledby="step-profile" tabindex="0"><h2>按节点分期收款的设备制造与工程配套企业</h2>
<div class="fde-kv">
  <div class="fde-kv-item"><div class="fde-kv-k">适用行业</div><div class="fde-kv-v">设备制造、自动化产线、模具、电力及工业工程配套工厂</div></div>
  <div class="fde-kv-item"><div class="fde-kv-k">付款结构</div><div class="fde-kv-v">常见「30% 预付款 → 40% 发货款 → 20% 验收款 → 10% 一年后质保金」，且补充协议各不相同。</div></div>
  <div class="fde-kv-item"><div class="fde-kv-k">跨部门断层</div><div class="fde-kv-v">合同在销售、发货单在仓库、验收单在售后、流水在财务，没人能一眼说清今天该收哪几笔。</div></div>
  <div class="fde-kv-item"><div class="fde-kv-k">现金流痛点</div><div class="fde-kv-v">验收完成忘了催、漏开发票导致客户顺理成章拖款，更有大量跨年质保金到期无人记得。</div></div>
</div>
<div class="step-controls"><span></span><button type="button" class="btn btn-b" data-step="needs">下一项：客户诉求 →</button></div></section>'''

    m4_p2 = '''<section class="step-body" id="needs" role="tabpanel" aria-labelledby="step-needs" tabindex="0" hidden><h2>一眼看清哪些钱该收、为什么没收到、谁去跟进</h2>
<div class="fde-quote">
  <p>「账上看着赚了钱，兜里却紧巴巴——有的验收款没人去要，有的质保金过期一年早忘了，还有些其实是自己漏开了票。」</p>
</div>
<div class="fde-cards3">
  <article class="fde-card"><h3>分期条款与补充协议散乱</h3><p>几百份合同 PDF 和补充协议的付款比例、触发事件与到期天数各异，人工极难全盯。</p></article>
  <article class="fde-card"><h3>分不清该催还是缺证</h3><p>缺验收单或漏开发票就盲目催款反伤客情；真正到期可催的款项却被埋在总账里。</p></article>
  <article class="fde-card"><h3>质保金遗忘与逾期无排序</h3><p>跨年质保金换了销售就断档；欠款户多时财务和销售不知每天先联系谁。</p></article>
</div>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="profile">← 客户简介</button><button type="button" class="btn btn-b" data-step="deliverables">下一项：交付物 →</button></div></section>'''

    m4_div = table(['AI 与程序负责', '财务、销售与老板负责'], [
        ['AI 拆解合同与补充协议，提取各期收款比例、金额、触发条件与质保到期日', '复核有歧义的特殊条款，确认口径入库'],
        ['对齐发货单、验收单、开票与收款台账，实现「到期可催 / 缺凭证 / 待核销 / 争议中」四态分离', '补齐缺验收单或漏开票动作，人工处理争议款'],
        ['按金额、逾期天数与上次承诺日排出每日跟进优先级，生成沟通草稿', '审核并决定是否发出催款提醒，系统绝不自动群发催债'],
    ])
    m4_p3 = f'''<section class="step-body" id="deliverables" role="tabpanel" aria-labelledby="step-deliverables" tabindex="0" hidden><h2>不碰财务记账系统的合同回款与质保金雷达</h2>
<div class="fde-deliv">
  <article class="fde-deliv-item"><h3>合同与补充协议自动拆解</h3><p>从 PDF、扫描件与补充协议中提取预付款、发货款、验收款与质保金节点，并附合同页码依据。</p></article>
  <article class="fde-deliv-item"><h3>四态分离的应收对齐台账</h3><p>对齐发货、验收、开票与收款记录，彻底分开「到期可催」「缺证/漏票」「已到账待核销」「争议暂停」。</p></article>
  <article class="fde-deliv-item"><h3>质保金预警与每日催收排序</h3><p>提前 30/15/7 天预警即将到期的质保金与节点款，按金额与逾期天数排出每日优先跟进清单。</p></article>
  <article class="fde-deliv-item"><h3>分场景催款与对账草稿</h3><p>结合合同条款与上次沟通记录自动生成微信或邮件提醒草稿，由销售审核后发送。</p></article>
</div>
<h3>人机分工</h3>
{m4_div}
<div class="step-controls"><button type="button" class="btn btn-o" data-step="needs">← 客户诉求</button><button type="button" class="btn btn-b" data-step="results">下一项：产出成果 →</button></div></section>'''

    m4_p4 = '''<section class="step-body" id="results" role="tabpanel" aria-labelledby="step-results" tabindex="0" hidden><h2>直连现金流，追回遗忘尾款即可覆盖投入</h2>
<div class="fde-metrics">
  <div class="fde-metric"><div class="fde-metric-val">全量盯紧</div><div class="fde-metric-label">预付、发货、验收款与跨年质保金不再遗忘</div></div>
  <div class="fde-metric"><div class="fde-metric-val">四态分离</div><div class="fde-metric-label">缺证、漏票与已到账单列，杜绝误催伤客情</div></div>
  <div class="fde-metric"><div class="fde-metric-val">零侵入</div><div class="fde-metric-label">导入合同与收款台账即可启动，不改财务软件</div></div>
</div>
<div class="fde-cards3">
  <article class="fde-card"><h3>挖出存量漏款</h3><p>上线前先扫一遍近 2–3 年未结清合同，往往当场就能盘出过期质保金和遗忘验收款。</p></article>
  <article class="fde-card"><h3>卡点责任透明</h3><p>售后缺验收单、财务漏开票还是销售忘跟进，一眼分清下一步该找谁。</p></article>
  <article class="fde-card"><h3>历史合同回放验收</h3><p>用财务已结清历史合同回放过去时点，严格核对应收余额、到期日与零误催笔数。</p></article>
</div>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="deliverables">← 交付物</button><button type="button" class="btn btn-b" data-step="workflow">下一项：工作流程 →</button></div></section>'''

    m4_p5 = '''<section class="step-body" id="workflow" role="tabpanel" aria-labelledby="step-workflow" tabindex="0" hidden><h2>从抽查典型合同开始，四步建起回款雷达</h2>
<div class="fde-flow">
  <article class="fde-stage">
    <span class="fde-stage-badge">阶段 1<br>看卡点款</span>
    <div class="fde-stage-body">
      <h3>拿一份分期合同、验收单与台账复盘未收原因</h3>
      <p>摸清厂里最常卡在缺凭证、漏开票、已逾期还是已到账待认领，固化为企业专属四态规则。</p>
    </div>
  </article>
  <article class="fde-stage">
    <span class="fde-stage-badge">阶段 2<br>历史回放</span>
    <div class="fde-stage-body">
      <h3>导入 20–50 份含补充协议的合同回放校验</h3>
      <p>请财务核对条款拆解准确度、到期日和质保起算日，确认零误催。</p>
    </div>
  </article>
  <article class="fde-stage">
    <span class="fde-stage-badge">阶段 3<br>存量扫雷</span>
    <div class="fde-stage-body">
      <h3>全量扫描在手未结清合同，输出首份漏款雷达</h3>
      <p>优先标出已过质保期未收、已验收超期未催及缺证阻塞项，让老板第一时间看到真金白银。</p>
    </div>
  </article>
  <article class="fde-stage">
    <span class="fde-stage-badge">阶段 4<br>日常运转</span>
    <div class="fde-stage-body">
      <h3>每周导入最新台账，持续推送提醒与沟通草稿</h3>
      <p>新签合同随签随传，后续有需求还可叠加银行流水与未结发票自动认款匹配模块。</p>
    </div>
  </article>
</div>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="results">← 产出成果</button><button type="button" class="btn btn-b" data-step="lessons">下一项：经验教训 →</button></div></section>'''

    m4_pits = table(['容易踩的坑', '原因', '正确做法'], [
        ['系统自动向客户群发催款消息', '客户已付款未核销或设备正在售后争议时误催会毁掉大客户关系', '系统只出优先级清单与草稿，所有对外提醒一律人工确认发出'],
        ['只读主合同、漏看补充协议与验收延期', '按主合同日期死算会产生大量误报', '按项目归档主合同、补充协议与验收单，以最新生效凭证重算到期日'],
        ['把已到账未认领当成逾期去催', '合并打款或第三方代付未核销时误催非常尴尬', '把「已到账待核销」单列提醒财务先认款，不混入逾期名单'],
    ])
    m4_p6 = f'''<section class="step-body" id="lessons" role="tabpanel" aria-labelledby="step-lessons" tabindex="0" hidden><h2>不自动群发催债，先把「该催」和「缺证」分清</h2>
{m4_pits}
<div class="fde-deliv">
  <article class="fde-deliv-item"><h3>回款端只讲一句话：帮你更早把钱收回来</h3><p>直接挂钩现金流与坏账风险，老板最易拍板立项，也是做“存量漏款体检”的最佳敲门砖。</p></article>
  <article class="fde-deliv-item"><h3>高频出货工厂可延伸银行流水认款</h3><p>每月大量小额或合并打款的工厂，可在回款雷达上顺势叠加脱敏银行流水与发票匹配建议。</p></article>
</div>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="workflow">← 工作流程</button><span></span></div></section>'''

    fde_page(
        'fde-contract-collection-radar',
        '制造业合同回款',
        '制造业合同回款',
        '不改财务记账系统，自动拆解分期合同与补充协议条款并对齐发货、验收与收款台账，四态分离预警到期验收款、跨年质保金与缺证卡点，并生成跟进草稿。',
        '制造企业不改财务系统，拆解合同分期付款条款并对齐发货验收与收款台账，精准预警到期款项与质保金并生成跟进草稿。',
        SIX_TABS,
        [m4_p1, m4_p2, m4_p3, m4_p4, m4_p5, m4_p6],
    )
