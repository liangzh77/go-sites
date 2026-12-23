"""Six-tab FDE case definitions (Cases 02-09), imported by build_cases.py."""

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
    own1_p1 = '''<section class="step-body" id="profile" role="tabpanel" aria-labelledby="step-profile" tabindex="0"><h2>客户简介：高频消耗短视频素材的广告投放团队</h2>
<p class="step-desc">短剧、游戏、APP 与电商广告投放高度依赖短视频素材的批量测跑量，人工逐条剪辑根本跟不上投放消耗速度。</p>
<div class="fde-kv">
  <div class="fde-kv-item"><div class="fde-kv-k">适用行业</div><div class="fde-kv-v">短剧、游戏、APP、电商等效果广告投放领域</div></div>
  <div class="fde-kv-item"><div class="fde-kv-k">素材产能需求</div><div class="fde-kv-v">需要高频、大批量产出不同开头钩子与高光组合的广告短视频（单次需生成<strong>数百条</strong>）。</div></div>
  <div class="fde-kv-item"><div class="fde-kv-k">成片包装要素</div><div class="fde-kv-v">除画面剪辑外，每条成片均需搭配音乐素材、文字贴纸、动画效果与字幕。</div></div>
  <div class="fde-kv-item"><div class="fde-kv-k">传统做法瓶颈</div><div class="fde-kv-v">人工逐条筛选素材高光、剪辑并逐项加包装，高度重复耗时；而直接调用市面第三方智能剪辑 API，单条成本高达约 <strong>1 毛 3</strong>。</div></div>
</div>
<div class="step-controls"><span></span><button type="button" class="btn btn-b" data-step="needs">下一项：客户诉求 →</button></div></section>'''

    own1_p2 = '''<section class="step-body" id="needs" role="tabpanel" aria-labelledby="step-needs" tabindex="0" hidden><h2>客户诉求：从「解放人工剪辑」到打穿批量生成的单条成本</h2>
<div class="fde-quote">
  <span class="fde-quote-label">核心诉求</span>
  <p>「让机器自动识别素材里的高光点和钩子点，一次批量剪出几百条可直接投放的广告视频，同时把单条生成成本降到最低。」</p>
  <small>最初只聚焦智能自动剪辑；深入业务按真实批量投放量算账后，才发现「第三方 API 1 毛 3 一条」是必须攻克的成本生死线。</small>
</div>
<h3>两层待解决的现实痛点</h3>
<div class="fde-cards3">
  <article class="fde-card"><span class="fde-card-tag">痛点 1</span><h3>人工剪辑耗时且重复</h3><p>从大量素材中反复挑高光、切钩子、配乐、贴文字贴纸与字幕，人力成本高、产能上限低。</p></article>
  <article class="fde-card"><span class="fde-card-tag">痛点 2</span><h3>第三方剪辑 API 太贵</h3><p>开发过程中实测调用市面智能剪辑 API 单条成本约 1 毛 3，按一次数百条的投放量计算成本难以承受。</p></article>
  <article class="fde-card"><span class="fde-card-tag">痛点 3</span><h3>固定算力闲置浪费</h3><p>视频渲染呈明显波峰波谷特征，常驻高配渲染服务器会造成大量闲置费用，必须按需弹性伸缩。</p></article>
</div>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="profile">← 客户简介</button><button type="button" class="btn btn-b" data-step="deliverables">下一项：交付物 →</button></div></section>'''

    own1_p3 = '''<section class="step-body" id="deliverables" role="tabpanel" aria-labelledby="step-deliverables" tabindex="0" hidden><h2>交付物：智能自动剪辑 APP + 自建按需云渲染集群</h2>
<p class="step-desc">不仅交付面向投放人员的自动剪辑应用，更在底层自研弹性云渲染方案，从工程侧彻底打穿生成成本：</p>
<div class="fde-deliv">
  <article class="fde-deliv-item"><span class="fde-deliv-no">交付物 01</span><h3>素材高光点与钩子点自动识别引擎</h3><p>快速批量扫描原始视频素材，精准定位最吸睛的高光片段与黄金前几秒钩子点。</p></article>
  <article class="fde-deliv-item"><span class="fde-deliv-no">交付物 02</span><h3>智能自动视频剪辑 APP</h3><p>一键批量混剪生成数百条广告视频，自动叠加音乐素材、文字贴纸、动画效果与字幕，直接可用于广告投放。</p></article>
  <article class="fde-deliv-item"><span class="fde-deliv-no">交付物 03</span><h3>自建按需云渲染服务器</h3><p>自主研发的视频云渲染服务，完全替代高价第三方剪辑 API，支撑大规模并发出片。</p></article>
  <article class="fde-deliv-item"><span class="fde-deliv-no">交付物 04</span><h3>用完即释放的弹性调度机制</h3><p>渲染任务到来时按需租用服务器集群，批量出片完成后自动释放，零空转浪费。</p></article>
</div>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="needs">← 客户诉求</button><button type="button" class="btn btn-b" data-step="results">下一项：产出成果 →</button></div></section>'''

    own1_p4 = '''<section class="step-body" id="results" role="tabpanel" aria-labelledby="step-results" tabindex="0" hidden><h2>产出成果：单条成本压至 2 分钱以内，一次批量产出数百条</h2>
<div class="fde-metrics">
  <div class="fde-metric"><div class="fde-metric-val">&lt; 2 分钱</div><div class="fde-metric-label">单条视频生成成本</div><div class="fde-metric-sub">由第三方剪辑 API 约 1 毛 3 骤降至 2 分钱以内（降本超 84%）</div></div>
  <div class="fde-metric"><div class="fde-metric-val">数百条 / 次</div><div class="fde-metric-label">单次批量生成产能</div><div class="fde-metric-sub">自动完成高光钩子剪辑与配乐、贴纸、动画、字幕包装</div></div>
  <div class="fde-metric"><div class="fde-metric-val">按需释放</div><div class="fde-metric-label">云渲染服务器计费模式</div><div class="fde-metric-sub">用时租用、跑完释放，无常驻闲置算力开销</div></div>
</div>
<h3>业务价值</h3>
<div class="fde-cards3">
  <article class="fde-card"><span class="fde-card-tag">效率</span><h3>释放大量人工剪辑时间</h3><p>投放与剪辑人员不再深陷重复机械操作，把精力转向创意策略与投放数据分析。</p></article>
  <article class="fde-card"><span class="fde-card-tag">成本</span><h3>真正跑通批量投放经济账</h3><p>单条不到 2 分钱让大规模素材 A/B 测试成为常态，不再被 API 调用账单卡脖子。</p></article>
  <article class="fde-card"><span class="fde-card-tag">通用性</span><h3>多行业投放直接复用</h3><p>同一套高光识别 + 批量包装 + 按需渲染能力可直接服务短剧、游戏、APP、电商等多类广告主。</p></article>
</div>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="deliverables">← 交付物</button><button type="button" class="btn btn-b" data-step="workflow">下一项：工作流程 →</button></div></section>'''

    own1_p5 = '''<section class="step-body" id="workflow" role="tabpanel" aria-labelledby="step-workflow" tabindex="0" hidden><h2>工作流程：跑通智能剪辑 → 算清 API 成本 → 自建弹性云渲染</h2>
<div class="fde-flow">
  <article class="fde-stage">
    <span class="fde-stage-badge">阶段 1<br>剪辑闭环</span>
    <div class="fde-stage-body">
      <h3>打通素材高光/钩子识别与批量包装出片</h3>
      <p>围绕广告投放核心诉求，先实现素材高光点与钩子点批量识别，自动组合配乐、文字贴纸、动画与字幕，验证一次生成数百条广告视频的产品闭环。</p>
      <div class="fde-stage-out">本阶段产出：可批量出片的智能剪辑 APP 原型</div>
    </div>
  </article>
  <article class="fde-stage">
    <span class="fde-stage-badge">阶段 2<br>成本发现</span>
    <div class="fde-stage-body">
      <h3>按真实批量规模核算，发现第三方 API 成本瓶颈</h3>
      <p>在开发深入业务的过程中测算单位成本，发现调用第三方智能剪辑 API 单条高达约 1 毛 3，一旦放量到每天成百上千条，成本结构难以成立。</p>
      <div class="fde-stage-out">本阶段产出：明确「自建渲染替代第三方 API」的降本方向</div>
    </div>
  </article>
  <article class="fde-stage">
    <span class="fde-stage-badge">阶段 3<br>自研渲染</span>
    <div class="fde-stage-body">
      <h3>调研并实施自建按需云渲染服务器方案</h3>
      <p>调研视频渲染架构并付诸工程实施，打造支持「按需租用、批量并发渲染、用完自动释放」的自建云渲染服务，取代昂贵的外部 API。</p>
      <div class="fde-stage-out">本阶段产出：稳定低成本的弹性云渲染集群</div>
    </div>
  </article>
  <article class="fde-stage">
    <span class="fde-stage-badge">阶段 4<br>规模交付</span>
    <div class="fde-stage-body">
      <h3>全链路打通，单条成本稳控在 2 分钱以内</h3>
      <p>将前端批量剪辑 APP 与自建按需云渲染无缝衔接，实现一次批量生成数百条成片、单条成本压至 2 分钱以内。</p>
      <div class="fde-stage-out">本阶段产出：兼具高产能与极低单位成本的生产级产品</div>
    </div>
  </article>
</div>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="results">← 产出成果</button><button type="button" class="btn btn-b" data-step="lessons">下一项：经验教训 →</button></div></section>'''

    own1_p6 = '''<section class="step-body" id="lessons" role="tabpanel" aria-labelledby="step-lessons" tabindex="0" hidden><h2>经验教训：真正的降本突破口，往往在深入业务的过程中浮现</h2>
<div class="fde-deliv">
  <article class="fde-deliv-item"><span class="fde-deliv-no">洞察 1</span><h3>自建云渲染不是原需求，而是深入业务算出来的</h3><p>最初客户只提了「做智能剪辑」，但站在真实批量投放规模下算账，立刻暴露出 1 毛 3/条的 API 成本黑洞。主动往下多走一步做工程替代，直接把单条成本压到 2 分钱以内。</p></article>
  <article class="fde-deliv-item"><span class="fde-deliv-no">洞察 2</span><h3>AI 应用的竞争力 = 智能效果 × 单位经济账</h3><p>演示阶段不觉得贵的 API 账单，放进「一次几百条」的真实生产环境就会变成卡点；用「按需租用、用完释放」的工程架构托底，才能让 AI 产品真正大规模用起来。</p></article>
</div>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="workflow">← 工作流程</button><span></span></div></section>'''

    fde_page(
        'fde-auto-video-editing',
        '智能自动视频剪辑与自建云渲染',
        '批量自动剪辑数百条广告视频，自建云渲染压至 2 分钱以内',
        '自动识别素材高光点与钩子点，批量生成带配乐、贴纸、动画与字幕的投放视频；在深入业务发现第三方剪辑 API 成本高达 1 毛 3/条后，自研按需租用、用完释放的云渲染服务器，将单条成本压到 2 分钱以内。',
        '智能自动视频剪辑 APP 如何批量识别高光点与钩子点生成数百条广告视频，并通过自建按需云渲染将单条成本从 1 毛 3 降至 2 分钱以内。',
        SIX_TABS,
        [own1_p1, own1_p2, own1_p3, own1_p4, own1_p5, own1_p6],
    )

    # ------------------------------------------------------------------
    # Own Case 02: AI-native R&D team workflow & collaboration transformation
    # ------------------------------------------------------------------
    own2_p1 = '''<section class="step-body" id="profile" role="tabpanel" aria-labelledby="step-profile" tabindex="0"><h2>客户简介：已用上 AI 写代码、却仍被传统协作拖慢的开发团队</h2>
<p class="step-desc">团队成员虽然都已经用 AI 辅助开发，但模块划分、接口联调、测试验证仍完全沿用传统研发流程，导致整体交付依然低效。</p>
<div class="fde-kv">
  <div class="fde-kv-item"><div class="fde-kv-k">团队现状</div><div class="fde-kv-v">已普遍使用 AI 编程工具，但成员的 AI 开发思维与实战技巧参差不齐。</div></div>
  <div class="fde-kv-item"><div class="fde-kv-k">原有组织分工</div><div class="fde-kv-v">整个系统按模块切分，每人只负责一个模块，跨模块改动依赖写 API 文档沟通、等他人改完再联调。</div></div>
  <div class="fde-kv-item"><div class="fde-kv-k">原有测试流程</div><div class="fde-kv-v">每个功能开发完都必须交给测试团队闭环验证，测试团队长期超负荷运转。</div></div>
  <div class="fde-kv-item"><div class="fde-kv-k">效率卡点</div><div class="fde-kv-v">大量时间耗在人与人的等待上——等接口变更、等联调、等测试排期，动辄几小时甚至一两天。</div></div>
</div>
<div class="step-controls"><span></span><button type="button" class="btn btn-b" data-step="needs">下一项：客户诉求 →</button></div></section>'''

    own2_p2 = '''<section class="step-body" id="needs" role="tabpanel" aria-labelledby="step-needs" tabindex="0" hidden><h2>客户诉求：用基于 AI 的思考方式，重构研发协作与测试闭环</h2>
<div class="fde-quote">
  <span class="fde-quote-label">核心诊断</span>
  <p>「真正拖慢团队的不是个人写代码慢，而是模块之间等接口、开发完等人工测试的人际等待。」</p>
  <small>当大模型的全系统阅读与通盘思考能力越来越强，继续按传统方式拆文档、等联调、人工全量回归，反而浪费了 AI 最大的红利。</small>
</div>
<h3>亟待打破的三大低效卡点</h3>
<div class="fde-cards3">
  <article class="fde-card"><span class="fde-card-tag">卡点 1</span><h3>跨模块等待耗时久</h3><p>需求拆分到各模块、设计并维护 API 文档、等各方改完再联调，中间人际等待动辄数小时到一两天。</p></article>
  <article class="fde-card"><span class="fde-card-tag">卡点 2</span><h3>测试积压成瓶颈</h3><p>所有大小改动都压向测试团队闭环，测试超负荷运转，开发完的功能排长队等待验证。</p></article>
  <article class="fde-card"><span class="fde-card-tag">卡点 3</span><h3>AI 技巧与业务理解不均</h3><p>AI 时代开发思维与技巧高低直接决定产出天差地别；若开发不懂真实业务，也无法把需求准确传给大模型。</p></article>
</div>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="profile">← 客户简介</button><button type="button" class="btn btn-b" data-step="deliverables">下一项：交付物 →</button></div></section>'''

    own2_p3 = '''<section class="step-body" id="deliverables" role="tabpanel" aria-labelledby="step-deliverables" tabindex="0" hidden><h2>交付物：「无限开火权 + 自动化测试 + 业务与 AI 技巧培训」三件套</h2>
<p class="step-desc">从组织机制、工程保障与人员能力三个维度同步改造，让 AI 能力真正转化为整支团队的交付效率与质量：</p>
<div class="fde-deliv">
  <article class="fde-deliv-item"><span class="fde-deliv-no">改造 01</span><h3>打破模块壁垒，赋予「无限开火权」</h3><p>保留每人负责的业务模块归属，但在实现自己模块功能时，<strong>允许在全系统范围内跨模块修改</strong>——由大模型查看全部模块、通盘思考、通盘联动修改。</p></article>
  <article class="fde-deliv-item"><span class="fde-deliv-no">改造 02</span><h3>用户故事驱动的自动化测试系统</h3><p>把功能拆解为用户故事 → 推导完整测试用例 → 由大模型全部写成自动化测试脚本，开发人员改完代码即可自助运行验证闭环。</p></article>
  <article class="fde-deliv-item"><span class="fde-deliv-no">改造 03</span><h3>全员深入业务与用户的认知训练</h3><p>培训所有开发者走出代码、与真实用户和系统使用者深入交流，学会站在用户视角深刻理解需求，并把真实需求转化为最佳修改方案传递给大模型。</p></article>
  <article class="fde-deliv-item"><span class="fde-deliv-no">改造 04</span><h3>AI 开发思维与实战技巧全员培训</h3><p>系统拉齐每位开发人员使用 AI 开发软件的思维方式与工程技巧，缩小团队内部产出差距。</p></article>
</div>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="needs">← 客户诉求</button><button type="button" class="btn btn-b" data-step="results">下一项：产出成果 →</button></div></section>'''

    own2_p4 = '''<section class="step-body" id="results" role="tabpanel" aria-labelledby="step-results" tabindex="0" hidden><h2>产出成果：消除跨模块与测试等待，效率与质量同步跃升</h2>
<div class="fde-metrics">
  <div class="fde-metric"><div class="fde-metric-val">无限开火权</div><div class="fde-metric-label">跨模块沟通等待大幅消除</div><div class="fde-metric-sub">大模型通盘协调与修改不仅更快，实际运行质量也高于分段人肉联调</div></div>
  <div class="fde-metric"><div class="fde-metric-val">自动化测试</div><div class="fde-metric-label">测试积压瓶颈彻底松绑</div><div class="fde-metric-sub">常规问题全自动验证闭环，测试人员只需聚焦核心端到端测试</div></div>
  <div class="fde-metric"><div class="fde-metric-val">全员提档</div><div class="fde-metric-label">业务理解 + AI 技巧双升</div><div class="fde-metric-sub">开发者能准确把业务需求转译给大模型，团队整体开发能力显著提高</div></div>
</div>
<h3>新旧协作模式对比</h3>''' + table(['环节', '改造前（传统分段协作）', '改造后（AI 原生协作）'], [
        ['跨模块开发', '拆需求 → 写 API 文档 → 等他人改完 → 联调，等待几小时到一两天', '开发者拥有全系统「无限开火权」，大模型通盘读取与修改，即时完成'],
        ['测试验证', '大小改动全压给测试团队闭环，测试超负荷、任务积压', '用户故事 → 测试用例 → 大模型脚本全自动回归；测试只盯关键端到端'],
        ['开发者角色', '按文档只盯自己模块写代码，AI 使用技巧参差不齐', '深入一线懂业务与用户，熟练驾驭 AI 开发技巧指引大模型高质落地'],
    ]) + '''
<div class="step-controls"><button type="button" class="btn btn-o" data-step="deliverables">← 交付物</button><button type="button" class="btn btn-b" data-step="workflow">下一项：工作流程 →</button></div></section>'''

    own2_p5 = '''<section class="step-body" id="workflow" role="tabpanel" aria-labelledby="step-workflow" tabindex="0" hidden><h2>工作流程：识别等待卡点 → 放开跨模块权限 → 建自动测试 → 训业务与技巧</h2>
<div class="fde-flow">
  <article class="fde-stage">
    <span class="fde-stage-badge">阶段 1<br>卡点诊断</span>
    <div class="fde-stage-body">
      <h3>看穿传统研发流程中的「人际等待」黑洞</h3>
      <p>梳理需求从提出到上线的完整流转，锁定两大效率杀手：模块间靠文档沟通 API 导致的联调等待，以及测试团队超负荷导致的验证积压。</p>
      <div class="fde-stage-out">本阶段产出：协作与测试瓶颈诊断结论</div>
    </div>
  </article>
  <article class="fde-stage">
    <span class="fde-stage-badge">阶段 2<br>打破壁垒</span>
    <div class="fde-stage-body">
      <h3>推行全系统「无限开火权」，发挥大模型通盘能力</h3>
      <p>仍按模块明确业务负责人，但允许每位开发者在开发功能时跨模块修改全系统，让大模型通盘查看所有代码、统一设计与联动修改，省去模块间等待。</p>
      <div class="fde-stage-out">本阶段产出：跨模块 AI 协同开发新机制</div>
    </div>
  </article>
  <article class="fde-stage">
    <span class="fde-stage-badge">阶段 3<br>自动测试</span>
    <div class="fde-stage-body">
      <h3>从用户故事推导测试用例，由大模型全部脚本化</h3>
      <p>把系统功能拆解成用户故事并推导测试用例，交给大模型全部实现为自动化测试脚本；开发者改完即刻自测，小问题自动闭环，测试人员只需做关键端到端把关。</p>
      <div class="fde-stage-out">本阶段产出：开发者自助运行的自动化测试体系</div>
    </div>
  </article>
  <article class="fde-stage">
    <span class="fde-stage-badge">阶段 4<br>全员赋能</span>
    <div class="fde-stage-body">
      <h3>同步培训「深入业务理解」与「AI 开发实战技巧」</h3>
      <p>安排全体开发者深入接触业务和系统真实使用者，学会站在用户角度精准转化需求给大模型；同时系统培训 AI 开发思维与技巧，把团队效率与质量整体拉高。</p>
      <div class="fde-stage-out">本阶段产出：懂业务、精 AI 的高协同研发团队</div>
    </div>
  </article>
</div>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="results">← 产出成果</button><button type="button" class="btn btn-b" data-step="lessons">下一项：经验教训 →</button></div></section>'''

    own2_p6 = '''<section class="step-body" id="lessons" role="tabpanel" aria-labelledby="step-lessons" tabindex="0" hidden><h2>经验教训：AI 时代研发提效，必须同步改流程、建测试、育人才</h2>
<div class="fde-deliv">
  <article class="fde-deliv-item"><span class="fde-deliv-no">洞察 1</span><h3>大模型的通盘协调能力，往往比分段人工联调更快更稳</h3><p>实际运行验证，当大模型能够读取全部模块并通盘修改时，不仅省掉了数小时到一两天的沟通等待，跨模块一致性与修改质量也比传统分段开发更高。</p></article>
  <article class="fde-deliv-item"><span class="fde-deliv-no">洞察 2</span><h3>「无限开火权」必须配「自动化测试 + 懂业务」才安全高效</h3><p>放开跨模块修改后，自动化测试是质量安全网，而开发者深入业务、站在用户视角把需求精准传给大模型，则是决定产出上限的关键。</p></article>
</div>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="workflow">← 工作流程</button><span></span></div></section>'''

    fde_page(
        'fde-ai-team-transformation',
        'AI 时代研发团队流程与协作改造',
        '打破模块壁垒与测试积压，重塑 AI 原生研发协作流程',
        '当团队人人都用了 AI 写代码却仍被传统协作拖慢时，通过赋予开发者全系统「无限开火权」、搭建用户故事驱动的自动化测试闭环，并系统培训业务理解与 AI 开发技巧，实现研发效率与质量双提升。',
        '软件开发团队如何打破模块壁垒推行全系统无限开火权、用大模型实现自动化测试闭环并培训业务理解与 AI 开发技巧，显著提升研发效率与质量。',
        SIX_TABS,
        [own2_p1, own2_p2, own2_p3, own2_p4, own2_p5, own2_p6],
    )

    # ------------------------------------------------------------------
    # Case 02: DMV online service document review automation
    # ------------------------------------------------------------------
    c2_p1 = '''<section class="step-body" id="profile" role="tabpanel" aria-labelledby="step-profile" tabindex="0"><h2>客户简介：前台已数字化、后台仍靠肉眼审图的车管所网办业务</h2>
<p class="step-desc">政务交管网办服务让群众可以线上提交资料，但后台审核与跨系统录入仍依赖大量人工，且既有业务系统老旧、难以二次开发。</p>
<div class="fde-kv">
  <div class="fde-kv-item"><div class="fde-kv-k">所属场景</div><div class="fde-kv-v">车管所网办业务（交管政务服务）</div></div>
  <div class="fde-kv-item"><div class="fde-kv-k">办件量级</div><div class="fde-kv-v">改造前日均办件约 <strong>700–800 件</strong>，单件全流程审核约 <strong>15 分钟</strong></div></div>
  <div class="fde-kv-item"><div class="fde-kv-k">材料形态</div><div class="fde-kv-v">群众线上上传身份证、营业执照、合同、发票等约 9 类图片材料，拍摄质量参差不齐（复印件再拍、字体极小、残缺拍摄等）。</div></div>
  <div class="fde-kv-item"><div class="fde-kv-k">既有 IT 现状</div><div class="fde-kv-v">原承建商已停摆，源代码不完整、文档缺失，横跨桌面客户端、移动端显示与 Web 调度系统，在原系统上继续开发可行性极低。</div></div>
  <div class="fde-kv-item full"><div class="fde-kv-k">人工现状</div><div class="fde-kv-v">工作人员每天一张张点开图片肉眼核对材料真伪与完整性，再手工填写并录入多个互不打通的业务系统，总结为三个字：<strong>慢、累、量上不去</strong>。</div></div>
</div>
<div class="step-controls"><span></span><button type="button" class="btn btn-b" data-step="needs">下一项：客户诉求 →</button></div></section>'''

    c2_p2 = '''<section class="step-body" id="needs" role="tabpanel" aria-labelledby="step-needs" tabindex="0" hidden><h2>客户诉求：老旧系统改不动，如何释放卡在人工审图的产能</h2>
<div class="fde-quote">
  <span class="fde-quote-label">客户最初反应</span>
  <p>「现在这样不也能干吗，为什么还要再花钱上一套新东西？」</p>
  <small>这套人工流程运行多年，最初甚至没被当成紧急问题；直到人员投入压力增大、业务量需要往上冲，效率瓶颈才瞬间变痛。</small>
</div>
<h3>核心顾虑与真实需求</h3>
<div class="fde-cards3">
  <article class="fde-card"><span class="fde-card-tag">顾虑 1</span><h3>旧系统不敢也不好改</h3><p>历史系统源码残缺、文档缺失，推倒重做风险与预算极高，必须在不动原有主系统的前提下提效。</p></article>
  <article class="fde-card"><span class="fde-card-tag">顾虑 2</span><h3>担心 AI 搞不定真实脏图</h3><p>群众上传的图片五花八门、合同格式各异，客户对市面通用能力能否扛住真实政务场景没把握。</p></article>
  <article class="fde-card"><span class="fde-card-tag">真需求</span><h3>让机器替人干重复动作</h3><p>压缩单件审核耗时、释放日均办件产能，同时把工作人员从伤眼重复的看图录单中解放出来。</p></article>
</div>
<div class="vat-diff">
  <h3>把人工动作拆成五个动词，技术路径自然浮现</h3>
  <ul class="fde-bullets">
    <li><strong>看 / 读：</strong>打开杂乱图片与票据，识别材料类型并提取关键字段（机器视觉 + OCR + 大模型）；</li>
    <li><strong>判：</strong>核对信息是否完整、合规（规则校验，异常件交人工）；</li>
    <li><strong>填 / 搬：</strong>把核验结果自动填入表单并在多个既有业务系统间流转数据（RPA）。</li>
  </ul>
</div>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="profile">← 客户简介</button><button type="button" class="btn btn-b" data-step="deliverables">下一项：交付物 →</button></div></section>'''

    c2_div = table(['自动化链路做', '工作人员做'], [
        ['机器视觉 + OCR 识别 9 类图片材料类型并提取关键字段', '仅在材料异常或规则边界模糊时人工介入核验'],
        ['大模型辅助提取格式多样的合同等复杂文本信息', '查看审核结果与运行报表，不再逐张肉眼审图'],
        ['RPA 自动填写表单并在多个既有业务系统间搬运数据', '把握业务合规尺度与管理规则的最终决策'],
    ])
    c2_p3 = f'''<section class="step-body" id="deliverables" role="tabpanel" aria-labelledby="step-deliverables" tabindex="0" hidden><h2>交付物：不推翻老系统的端到端自动化办件链路</h2>
<p class="step-desc">不做孤立的「识图 Demo」，而是把识别、核验、填表和跨系统流转串成一条完整链路，工作人员不改变原有习惯：</p>
<div class="fde-deliv">
  <article class="fde-deliv-item"><span class="fde-deliv-no">交付物 01</span><h3>9 类材料样本库与高准识别能力</h3><p>覆盖合同、发票、营业执照、身份证复印件等约 9 类图像材料，沉淀大量现场异常样本与负样本。</p></article>
  <article class="fde-deliv-item"><span class="fde-deliv-no">交付物 02</span><h3>复杂合同大模型信息抽取能力</h3><p>针对不同金融机构格式迥异的抵押合同，引入大模型抽取关键条款与主体字段。</p></article>
  <article class="fde-deliv-item"><span class="fde-deliv-no">交付物 03</span><h3>RPA 跨系统填表与流转链路</h3><p>在不改造老旧核心系统的前提下，自动完成表单填写与多个业务系统之间的数据搬运。</p></article>
  <article class="fde-deliv-item"><span class="fde-deliv-no">交付物 04</span><h3>「正常自动 + 异常人工」作业模式与报表</h3><p>常规办件自动走完，异常材料精准推送人工复核，并提供运行与办件报表。</p></article>
</div>
<h3>人机分工</h3>
{c2_div}
<div class="step-controls"><button type="button" class="btn btn-o" data-step="needs">← 客户诉求</button><button type="button" class="btn btn-b" data-step="results">下一项：产出成果 →</button></div></section>'''

    c2_p4 = '''<section class="step-body" id="results" role="tabpanel" aria-labelledby="step-results" tabindex="0" hidden><h2>产出成果：释放卡在人工审核环节的办件产能</h2>
<div class="fde-metrics">
  <div class="fde-metric"><div class="fde-metric-val">3–5 分钟</div><div class="fde-metric-label">单件全流程审核耗时</div><div class="fde-metric-sub">由人工约 15 分钟大幅压缩</div></div>
  <div class="fde-metric"><div class="fde-metric-val">~1100 件</div><div class="fde-metric-label">日均办件量</div><div class="fde-metric-sub">由日均约 700–800 件显著提升</div></div>
  <div class="fde-metric"><div class="fde-metric-val">~98%</div><div class="fde-metric-label">9 类材料识别率</div><div class="fde-metric-sub">由初期 70% 多经真实样本持续迭代提升</div></div>
</div>
<h3>业务与合作侧变化</h3>
<div class="fde-cards3">
  <article class="fde-card"><span class="fde-card-tag">变化 1</span><h3>产能自然释放</h3><p>自动化并未凭空创造业务需求，而是把原本卡在人工审图与录单环节的办件产能释放了出来。</p></article>
  <article class="fde-card"><span class="fde-card-tag">变化 2</span><h3>岗位体验改善</h3><p>工作人员从每天紧盯屏幕逐张审图、手工敲录，转向查看结果报表与处理少数异常件。</p></article>
  <article class="fde-card"><span class="fde-card-tag">变化 3</span><h3>从单项目到长期共研</h3><p>验收通过后持续获得新业务延伸，并与甲方共同成立 AI 创新实验室持续研发新应用。</p></article>
</div>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="deliverables">← 交付物</button><button type="button" class="btn btn-b" data-step="workflow">下一项：工作流程 →</button></div></section>'''

    c2_p5 = '''<section class="step-body" id="workflow" role="tabpanel" aria-labelledby="step-workflow" tabindex="0" hidden><h2>工作流程：驻场观察 → 磨能力 → 嵌流程 → 建信任</h2>
<div class="fde-flow">
  <article class="fde-stage">
    <span class="fde-stage-badge">阶段 1<br>驻场切入</span>
    <div class="fde-stage-body">
      <h3>接手遗留系统运维，在现场看清「看、读、判、填、搬」</h3>
      <p>不是带着 AI 方案硬推，而是从别人不愿接的老旧系统运维切入，长期驻场观察网办业务每天重复发生且限制产能的审图与录单动作，拆解出看、读、判、填、搬五个动词。</p>
      <div class="fde-stage-out">本阶段产出：拆解到动作层的真实瓶颈清单</div>
    </div>
  </article>
  <article class="fde-stage">
    <span class="fde-stage-badge">阶段 2<br>样本打磨</span>
    <div class="fde-stage-body">
      <h3>用真实异常样本持续迭代 9 类材料识别</h3>
      <p>逐类收集真实群众上传素材、标注、训练并上线观察；针对只拍国徽面、复印件再拍、字体极小等真实脏数据，不断回收异常样本、补正负样本调参，将识别率从 70% 多磨到约 98%。</p>
      <div class="fde-stage-out">本阶段产出：高准确率多材料识别模型与样本库</div>
    </div>
  </article>
  <article class="fde-stage">
    <span class="fde-stage-badge">阶段 3<br>串联原流程</span>
    <div class="fde-stage-body">
      <h3>OCR + 大模型 + RPA 串成一条链，零改造接入老系统</h3>
      <p>拒绝只做「识别完告诉你这是什么图」的孤立 Demo，用 RPA 把识别、判核、填单与跨系统流转彻底打通，保证识别完业务能自动往下跑。</p>
      <div class="fde-stage-out">本阶段产出：端到端自动化办件流水线</div>
    </div>
  </article>
  <article class="fde-stage">
    <span class="fde-stage-badge">阶段 4<br>先效后立项</span>
    <div class="fde-stage-body">
      <h3>小场景跑出效果建立信任，规则灰区交由业务拍板</h3>
      <p>前期先挑部分场景跑出真实效果，配合原有运维稳定交付积累口碑；当自动审核暴露出过去人工审核的「放宽」灰区时，客观呈现不同尺度下的异常量与办件量，由业务负责人定平衡点。</p>
      <div class="fde-stage-out">本阶段产出：顺利通过验收并转为长期共同研发</div>
    </div>
  </article>
</div>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="results">← 产出成果</button><button type="button" class="btn btn-b" data-step="lessons">下一项：经验教训 →</button></div></section>'''

    c2_pits = table(['踩过的真坑', '为什么会出问题', '现场改法'], [
        ['第一次提案被拒（「现在不也能干吗」）', '流程虽慢但还能转，客户对 AI 效果和投入回报没把握', '不辩论，先选最小场景跑出真实效果，靠稳定运维建口碑，等效率压力上来顺势立项'],
        ['自动审核暴露过去人工的「放宽」灰区', '机器严格按规则判定，导致异常率升高，引发合规与办件量的两难', '只呈现数据不做裁决：列出不同尺度下的异常与办件量变化，交业务负责人拍板'],
        ['老旧系统无接口、文档缺失', '强行二次开发成本高且风险不可控', '外围用 OCR + 大模型 + RPA 串联「看、读、判、填、搬」，不动原系统照样自动化'],
    ])
    c2_p6 = f'''<section class="step-body" id="lessons" role="tabpanel" aria-labelledby="step-lessons" tabindex="0" hidden><h2>经验教训：小切口进场 + 动词拆解 + 灰区不越权</h2>
<h3>踩过的三个坑与现场改法</h3>
{c2_pits}
<div class="fde-deliv">
  <article class="fde-deliv-item"><span class="fde-deliv-no">立项四问</span><h3>判断一个场景值不值得做</h3><p>高频吗？影响效率/收入/成本/服务质量吗？业务部门有解决意愿吗？有预算吗？四条都成立再正式立项。</p></article>
  <article class="fde-deliv-item"><span class="fde-deliv-no">边界话术</span><h3>FDE 的职责边界</h3><p>把技术能力做出来，把问题暴露出来，把不同选择的结果说明白；涉及业务利益与管理规则的最终决策，必须交给业务负责人。</p></article>
</div>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="workflow">← 工作流程</button><span></span></div></section>'''

    fde_page(
        'fde-dmv-automation',
        '车管所网办材料自动化审核',
        '从人工审材料到自动化办件',
        '网办前台已经数字化，后台却仍靠人工逐张审图、填表并在多个老旧系统间搬运数据。不推翻既有系统，用 OCR、大模型与 RPA 自动实现看、读、判、填、搬。',
        '车管所网办业务在不改造老旧系统的前提下，通过 OCR、大模型与 RPA 自动完成看、读、判、填、搬，将单件审核从 15 分钟压缩至 3–5 分钟。',
        SIX_TABS,
        [c2_p1, c2_p2, c2_p3, c2_p4, c2_p5, c2_p6],
    )

    # ------------------------------------------------------------------
    # Case 03: Litigation workflow & long-running case memory
    # ------------------------------------------------------------------
    c3_p1 = '''<section class="step-body" id="profile" role="tabpanel" aria-labelledby="step-profile" tabindex="0"><h2>客户简介：被海量卷宗与长周期案情困住的诉讼律师团队</h2>
<p class="step-desc">商事诉讼团队的真正瓶颈往往不在「查法条慢」，而在海量非结构化材料处理与长达数月甚至一年以上的案件记忆维护。</p>
<div class="fde-kv">
  <div class="fde-kv-item"><div class="fde-kv-k">所属行业</div><div class="fde-kv-v">法律服务 · 商事诉讼律师团队</div></div>
  <div class="fde-kv-item"><div class="fde-kv-k">核心业务</div><div class="fde-kv-v">商事合同纠纷、公司股权争议等复杂诉讼案件</div></div>
  <div class="fde-kv-item"><div class="fde-kv-k">案件材料量级</div><div class="fde-kv-v">单个案件含合同、微信聊天记录、财务凭证、证据文件等数十种材料，动辄<strong>上千页</strong>；复杂案件涉及<strong>十几个当事人</strong>。</div></div>
  <div class="fde-kv-item"><div class="fde-kv-k">既有工具痛点</div><div class="fde-kv-v">已有法律数据库、文档系统与早期问答工具，但各管一段，律师要在五六个系统间来回切换，案件上下文被割裂，工具沦为单纯查法条。</div></div>
  <div class="fde-kv-item full"><div class="fde-kv-k">核心矛盾</div><div class="fde-kv-v">律师既是专业决策者，又是被案头整理困住的执行者——仅材料整理就常耗 <strong>3–5 个工作日</strong>，十几个当事人关系梳理要 <strong>2–3 天</strong>。</div></div>
</div>
<div class="step-controls"><span></span><button type="button" class="btn btn-b" data-step="needs">下一项：客户诉求 →</button></div></section>'''

    c3_p2 = '''<section class="step-body" id="needs" role="tabpanel" aria-labelledby="step-needs" tabindex="0" hidden><h2>客户诉求：把 AI 嵌进完整办案流程，输出「能直接交付的结果」</h2>
<div class="fde-quote">
  <span class="fde-quote-label">核心诉求标准</span>
  <p>「AI 生成的必须是律师能直接使用、能交付给客户、法院或其他专业人员的结果。」</p>
  <small>不需要律师学复杂的提示词工程，而是用专业语言直接沟通，解决办案中最耗时的三件事。</small>
</div>
<h3>律师团队的三大核心痛点</h3>
<div class="fde-cards3">
  <article class="fde-card"><span class="fde-card-tag">痛点 1</span><h3>大规模非结构化材料</h3><p>合同、聊天记录、凭证混杂上千页，人工通读整理、梳理证据链与人物关系耗时动辄数天。</p></article>
  <article class="fde-card"><span class="fde-card-tag">痛点 2</span><h3>口语转化为法律要件事实</h3><p>当事人说的是日常口语，需提炼为有法律意义的要件事实并匹配请求权基础，新人与资深律师效率差 3–5 倍。</p></article>
  <article class="fde-card"><span class="fde-card-tag">痛点 3</span><h3>长期案件信息持续维护</h3><p>诉讼周期数月甚至一年以上，新证据、新争议不断涌入，每次重新进入案件都要花大量时间恢复记忆。</p></article>
</div>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="profile">← 客户简介</button><button type="button" class="btn btn-b" data-step="deliverables">下一项：交付物 →</button></div></section>'''

    c3_div = table(['AI 与案件系统负责', '律师负责'], [
        ['通读大规模非结构化材料，整理案件概要、证据清单与人物关系图谱', '把握核心法律判断与最终诉讼策略选择'],
        ['将当事人日常用语提炼为要件事实，结构化检索法条与判例并附依据', '复核关键事实认定与对外法律文书定稿'],
        ['在统一案件工作空间持续维护历史事件、新证据与过程记录', '面对客户与法庭沟通，承担专业决策责任'],
    ])
    c3_p3 = f'''<section class="step-body" id="deliverables" role="tabpanel" aria-labelledby="step-deliverables" tabindex="0" hidden><h2>交付物：「先建案、再交互」的一体化案件工作台</h2>
<p class="step-desc">放弃一次性聊天框，将「大模型理解」与「专业系统检索/知识图谱」融进统一案件空间，让 AI 持续陪伴案件全周期：</p>
<div class="fde-deliv">
  <article class="fde-deliv-item"><span class="fde-deliv-no">交付物 01</span><h3>统一案件工作空间（长期记忆容器）</h3><p>先上传案件材料自动建案，所有分析、策略建议、文书草稿与新证据持续沉淀在同一空间，全程可追溯。</p></article>
  <article class="fde-deliv-item"><span class="fde-deliv-no">交付物 02</span><h3>案件知识图谱与精确检索系统</h3><p>自动生成人物关系、证据关系与法律关系图谱，结合法条结构化检索与判例精确匹配，确保引用可溯源。</p></article>
  <article class="fde-deliv-item"><span class="fde-deliv-no">交付物 03</span><h3>7 个标准办案模块</h3><p>沿「接案 → 读材料 → 梳事实 → 找依据 → 定策略 → 写文书」拆出 7 个模块，将请求权基础分析等专家思维沉淀为系统节点。</p></article>
  <article class="fde-deliv-item"><span class="fde-deliv-no">交付物 04</span><h3>自然专业语言交互</h3><p>律师无需学提示词，直接说「基于本案材料分析诉讼策略」「整理证据清单」「形成给客户看的报告」即可调用。</p></article>
</div>
<h3>人机分工</h3>
{c3_div}
<div class="step-controls"><button type="button" class="btn btn-o" data-step="needs">← 客户诉求</button><button type="button" class="btn btn-b" data-step="results">下一项：产出成果 →</button></div></section>'''

    c3_p4 = '''<section class="step-body" id="results" role="tabpanel" aria-labelledby="step-results" tabindex="0" hidden><h2>产出成果：真实高压案件中验证效率跃升</h2>
<div class="fde-metrics">
  <div class="fde-metric"><div class="fde-metric-val">1 个晚上</div><div class="fde-metric-label">14 名被告复杂案件分析</div><div class="fde-metric-sub">过去单被告 2–3 小时，全部需 2–3 天</div></div>
  <div class="fde-metric"><div class="fde-metric-val">1 天内</div><div class="fde-metric-label">100 万字临期材料整体梳理</div><div class="fde-metric-sub">距开庭 3 天完成脉络梳理与开庭策略</div></div>
  <div class="fde-metric"><div class="fde-metric-val">约 +70%</div><div class="fde-metric-label">材料整理效率提升</div><div class="fde-metric-sub">对比纯人工整理百万字案件材料</div></div>
</div>
<h3>业务侧变化</h3>
<div class="fde-cards3">
  <article class="fde-card"><span class="fde-card-tag">变化 1</span><h3>从执行者回到决策者</h3><p>把海量非结构化阅读、事实整理与记忆恢复交给系统，律师专注策略判断与客户沟通。</p></article>
  <article class="fde-card"><span class="fde-card-tag">变化 2</span><h3>优秀办案方法可复制</h3><p>资深律师的请求权基础分析与证据链逻辑被工程化沉淀，团队整体交付质量更稳定。</p></article>
  <article class="fde-card"><span class="fde-card-tag">变化 3</span><h3>快速跨团队推广</h3><p>上线两个月即在多地律师团队中推广使用，验证了产品形态的可复用性。</p></article>
</div>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="deliverables">← 交付物</button><button type="button" class="btn btn-b" data-step="workflow">下一项：工作流程 →</button></div></section>'''

    c3_p5 = '''<section class="step-body" id="workflow" role="tabpanel" aria-labelledby="step-workflow" tabindex="0" hidden><h2>工作流程：贴身跟班 → 拆模块 → 推翻聊天框重做工作台</h2>
<div class="fde-flow">
  <article class="fde-stage">
    <span class="fde-stage-badge">阶段 1<br>贴身观察</span>
    <div class="fde-stage-body">
      <h3>从「早上九点打开电脑」跟班，旁听案件讨论会</h3>
      <p>持续进入真实办案环境，观察律师收邮件、翻卷宗、跨系统查信息的完整动作，旁听合伙人如何从聊天记录里判断当事人真实意思表示，并用四连问锁死交付物：几步？每步交什么？给谁看？什么才算能用？</p>
      <div class="fde-stage-out">本阶段产出：真实办案链路 + 交付物清单</div>
    </div>
  </article>
  <article class="fde-stage">
    <span class="fde-stage-badge">阶段 2<br>边界与模块</span>
    <div class="fde-stage-body">
      <h3>用一句话划清人机边界，拆出 7 个标准模块</h3>
      <p>深度访谈合伙人律师：「哪些地方即使省了时间，你们也不放心？」不放心的留给人，重复且高价值的信息处理拆成 7 个标准模块，将专家思维框架转成可执行流程节点。</p>
      <div class="fde-stage-out">本阶段产出：人机信任边界 + 7 个标准办案模块</div>
    </div>
  </article>
  <article class="fde-stage">
    <span class="fde-stage-badge">阶段 3<br>形态重构</span>
    <div class="fde-stage-body">
      <h3>现场推翻聊天框，改造成「先建案、再交互」工作台</h3>
      <p>最初做成对话框，现场观察发现律师每次提问前都要重述庞大案情，反而增加负担。果断推翻改为案件工作台：先上传材料自动建知识图谱，AI 带着完整上下文交互并持续记录全过程。</p>
      <div class="fde-stage-out">本阶段产出：大模型 + 专业知识图谱一体化案件空间</div>
    </div>
  </article>
  <article class="fde-stage">
    <span class="fde-stage-badge">阶段 4<br>价值引导</span>
    <div class="fde-stage-body">
      <h3>首次使用直接上传材料，用当场产出替代说教培训</h3>
      <p>很多律师第一次进来仍习惯找输入框。不讲教程，直接引导上传第一份真实材料，当场生成案件概要和人物关系图，亲眼见到价值后自然切入日常使用。</p>
      <div class="fde-stage-out">本阶段产出：真实案件跑通并快速扩散使用</div>
    </div>
  </article>
</div>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="results">← 产出成果</button><button type="button" class="btn btn-b" data-step="lessons">下一项：经验教训 →</button></div></section>'''

    c3_pits = table(['踩过的真坑', '为什么会出问题', '现场改法'], [
        ['最初默认做成智能聊天框', '复杂案件信息量巨大，律师每次提问都要重新复述案情，反而更累', '推翻改为「先建案、再交互」的案件工作台，先沉淀上下文与知识图谱再交互'],
        ['用户进系统习惯找输入框', '习惯了普通聊天 AI，不理解为什么要先传材料建案', '不做长篇培训，首次使用直接引导上传第一份材料，当场输出概要与人物关系图'],
        ['只做通用问答，法律引用不可追溯', '专业法律场景容不得大模型编造法条与判例', '大模型负责理解与提炼，专业系统负责知识图谱、法条检索与判例精确匹配'],
    ])
    c3_p6 = f'''<section class="step-body" id="lessons" role="tabpanel" aria-labelledby="step-lessons" tabindex="0" hidden><h2>经验教训：长期项目需要「记忆容器」，可泛化到任意长周期业务</h2>
<h3>踩过的三个坑与现场改法</h3>
{c3_pits}
<div class="fde-deliv">
  <article class="fde-deliv-item"><span class="fde-deliv-no">高度可泛化</span><h3>长期项目 Agent 的通用形态</h3><p>「历史事件持续跟踪 + 专属知识库持续维护」的模式绝不限于诉讼案件，可泛化到大客户跟进、工程项目、咨询交付等任何长周期项目，定制成持续梳理项目的专属 Agent。</p></article>
  <article class="fde-deliv-item"><span class="fde-deliv-no">定边界金句</span><h3>一问划清人机分工</h3><p>「哪些地方即使省了时间，你们也不放心？」——把专家真正不放心的策略与签字环节留给人，其余结构化整理交给系统。</p></article>
</div>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="workflow">← 工作流程</button><span></span></div></section>'''

    fde_page(
        'fde-litigation-workflow',
        '诉讼办案工作流与长期案件记忆',
        '把 AI 嵌进完整办案工作流，持续维护长期案件记忆',
        '面对上千页非结构化材料与跨越数月甚至一年以上的复杂诉讼，放弃一次性聊天框，改用「先建案、再交互」的案件工作台，实现历史事件跟踪、要件事实提炼与知识库持续沉淀。',
        '商事诉讼团队如何用案件工作台替代聊天框，分析大规模非结构化材料、提炼要件事实并持续维护长期案件记忆，将百万字材料整理效率提升约 70%。',
        SIX_TABS,
        [c3_p1, c3_p2, c3_p3, c3_p4, c3_p5, c3_p6],
    )

    # ------------------------------------------------------------------
    # Case 04 (from Case 05): Cross-border influencer marketing pipeline
    # ------------------------------------------------------------------
    c4_p1 = '''<section class="step-body" id="profile" role="tabpanel" aria-labelledby="step-profile" tabindex="0"><h2>客户简介：海外短视频生态的达人营销合作平台（TAP）</h2>
<p class="step-desc">当选品池从几百个涨到上万个、达人覆盖海量中小达人与百万粉头部达人后，靠人工记进度和翻表格已经彻底跑不动。</p>
<div class="fde-kv">
  <div class="fde-kv-item"><div class="fde-kv-k">业务模式</div><div class="fde-kv-v">海外短视频生态达人营销合作平台（TAP）：承接商家新品/营销节点，筛达人、推接品、寄样、创作、挂车。</div></div>
  <div class="fde-kv-item"><div class="fde-kv-k">业务量级</div><div class="fde-kv-v">选品池达<strong>上万个商品</strong>，合作覆盖大量达人（含几百万粉丝、接近明星级别的头部达人）。</div></div>
  <div class="fde-kv-item"><div class="fde-kv-k">协作角色</div><div class="fde-kv-v">达人 BD、履约运营、财务等多小组协同。</div></div>
  <div class="fde-kv-item"><div class="fde-kv-k">原有方式</div><div class="fde-kv-v">平台数据 + Excel + 飞书 + 财务系统各自维护，早期靠运营人脑记忆谁收了样、谁没拍，起量后彻底失控。</div></div>
</div>
<div class="step-controls"><span></span><button type="button" class="btn btn-b" data-step="needs">下一项：客户诉求 →</button></div></section>'''

    c4_p2 = '''<section class="step-body" id="needs" role="tabpanel" aria-labelledby="step-needs" tabindex="0" hidden><h2>客户诉求：从一句宽泛的「怎么用 AI 赋能」，拆出四大业务瓶颈</h2>
<div class="fde-quote">
  <span class="fde-quote-label">客户原话</span>
  <p>「我们团队怎么用 AI 赋能？」</p>
  <small>最典型的模糊需求——FDE 没有急着答技术，而是反问四句：业务怎么跑？哪个环节最慢？谁每天最累？哪里最容易出错？</small>
</div>
<h3>反问后浮现的四大真实痛点</h3>
<div class="fde-deliv">
  <article class="fde-deliv-item"><span class="fde-deliv-no">痛点 1</span><h3>达人建联「大海捞针」</h3><p>运营在平台上人工找人、看属性、判断适不适合再发消息，效率极低。</p></article>
  <article class="fde-deliv-item"><span class="fde-deliv-no">痛点 2</span><h3>上万商品与达人匹配难</h3><p>上万个 SKU 面对运动、生活方式等不同内容标签的达人，靠人工记卖点很难精准匹配。</p></article>
  <article class="fde-deliv-item"><span class="fde-deliv-no">痛点 3</span><h3>履约周期长达 1 个月</h3><p>寄样、收样、沟通拍摄、提交视频全靠运营每天翻表人工「催」，大量精力耗在追进度上。</p></article>
  <article class="fde-deliv-item"><span class="fde-deliv-no">痛点 4</span><h3>数据分散、漏斗看不清</h3><p>建联、履约、样品成本与 GMV 散落在平台、表格与财务系统里，老板无法追溯单达人投入产出。</p></article>
</div>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="profile">← 客户简介</button><button type="button" class="btn btn-b" data-step="deliverables">下一项：交付物 →</button></div></section>'''

    c4_div = table(['系统与 AI 做（找、配、写、催、统）', '运营与管理者做（谈、判断、决策）'], [
        ['初筛高匹配度达人名单、提取商品卖点做选品匹配', '复核建联名单，亲自负责高粉丝头部达人的商务谈判与关系维护'],
        ['结合达人特点 + 商品卖点 + 爆款参考，自动生成可选拍摄脚本', '根据达人反馈灵活调整合作条件与创意方向'],
        ['按履约状态机自动提醒收样/拍摄/截止节点，汇总全链路 GMV 视图', '处理超时未履约的升级事项，依据漏斗数据做经营复盘与资源分配'],
    ])
    c4_p3 = f'''<section class="step-body" id="deliverables" role="tabpanel" aria-labelledby="step-deliverables" tabindex="0" hidden><h2>交付物：五段模块化能力，只把「找、配、写、催、统」交给系统</h2>
<p class="step-desc">不是追求全自动建联，而是按「工作台 + 自动提醒」形态落地五个务实模块，主动把「谈」留给人：</p>
<div class="fde-deliv">
  <article class="fde-deliv-item"><span class="fde-deliv-no">找 / 配</span><h3>达人初筛与商品匹配规则体系</h3><p>提炼商品卖点维度与达人内容属性标签，AI 先筛出精准名单与选品建议，运营确认后再推进。</p></article>
  <article class="fde-deliv-item"><span class="fde-deliv-no">写（利他切口）</span><h3>达人拍摄脚本生成能力</h3><p>结合达人风格、商品卖点与爆款参考提供多个可选脚本，帮达人解决「拿到样品不知道怎么拍」的卡点。</p></article>
  <article class="fde-deliv-item"><span class="fde-deliv-no">催</span><h3>履约状态机与自动提醒机制</h3><p>自动判断谁已收样、谁未拍、谁临近截止并主动提醒，仍不履约再升级转交人工。</p></article>
  <article class="fde-deliv-item"><span class="fde-deliv-no">统</span><h3>「达人—履约—GMV」统一数据视图</h3><p>贯通新增达人、建联、履约、样品成本与 GMV 漏斗，让管理者一眼看清整条业务链。</p></article>
</div>
<h3>人机分工</h3>
{c4_div}
<div class="step-controls"><button type="button" class="btn btn-o" data-step="needs">← 客户诉求</button><button type="button" class="btn btn-b" data-step="results">下一项：产出成果 →</button></div></section>'''

    c4_p4 = '''<section class="step-body" id="results" role="tabpanel" aria-labelledby="step-results" tabindex="0" hidden><h2>产出成果：从「管理一堆表格」升级为「管理一条业务链路」</h2>
<div class="fde-metrics">
  <div class="fde-metric"><div class="fde-metric-val">约 18 天</div><div class="fde-metric-label">配合达人平均履约周期</div><div class="fde-metric-sub">试运行后由约 1 个月大幅缩短</div></div>
  <div class="fde-metric"><div class="fde-metric-val">5 段闭环</div><div class="fde-metric-label">找、配、写、催、统落地</div><div class="fde-metric-sub">主动保留高价值达人人工沟通红线</div></div>
  <div class="fde-metric"><div class="fde-metric-val">自然二期</div><div class="fde-metric-label">客户主动提出延续需求</div><div class="fde-metric-sub">一期跑出成效后业务方自然提出二期扩展</div></div>
</div>
<h3>业务与管理侧变化</h3>
<div class="fde-cards3">
  <article class="fde-card"><span class="fde-card-tag">运营侧</span><h3>精力回到关系维护</h3><p>运营从机械找人、翻表找任务中解放，把时间集中到高价值达人的深度沟通与关系维护上。</p></article>
  <article class="fde-card"><span class="fde-card-tag">生态侧</span><h3>达人配合度明显提升</h3><p>通过帮达人写拍摄脚本这一「利他」功能，降低达人创作门槛，加快履约流转。</p></article>
  <article class="fde-card"><span class="fde-card-tag">管理侧</span><h3>全链路可追溯</h3><p>管理者首次能围绕「达人—履约—样品成本—GMV」看到完整漏斗，而不再翻一堆零散表格。</p></article>
</div>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="deliverables">← 交付物</button><button type="button" class="btn btn-b" data-step="workflow">下一项：工作流程 →</button></div></section>'''

    c4_p5 = '''<section class="step-body" id="workflow" role="tabpanel" aria-labelledby="step-workflow" tabindex="0" hidden><h2>工作流程：逐层访谈 → 链路五问 → 合规前置 → 模块落地</h2>
<div class="fde-flow">
  <article class="fde-stage">
    <span class="fde-stage-badge">阶段 1<br>逐层调研</span>
    <div class="fde-stage-body">
      <h3>对上对下全访谈，用「标准四问」破题</h3>
      <p>从老板到部门负责人再到各小组负责人逐层访谈（老板给战略目标，一线给日常卡点），先抛四问：业务怎么跑？哪个环节最慢？谁每天最累？哪里最容易出错？</p>
      <div class="fde-stage-out">本阶段产出：四大核心业务瓶颈与各角色真实卡点</div>
    </div>
  </article>
  <article class="fde-stage">
    <span class="fde-stage-badge">阶段 2<br>链路拆解</span>
    <div class="fde-stage-body">
      <h3>沿全链路做「五问」，用三条红线重新分工</h3>
      <p>从达人进入 → 建联 → 选品匹配 → 拿样 → 创作 → 履约 → 复盘，每步追问：谁在做？输入？输出？需要什么判断？哪些必须人做？确立分工红线：高频重复 → AI；明确规则/状态 → 系统自动化；依赖信任关系与微妙商务判断 → 人。</p>
      <div class="fde-stage-out">本阶段产出：清晰画出的全业务链路图与人机分工红线</div>
    </div>
  </article>
  <article class="fde-stage">
    <span class="fde-stage-badge">阶段 3<br>打通合规</span>
    <div class="fde-stage-body">
      <h3>先花近一个月啃下跨境数据合规与权限</h3>
      <p>海外生态数据涉及跨境隐私、留存与服务器部署要求，申请反复被打回与确认；先把数据能不能出境、留在哪、账号权限彻底理顺，避免系统做完拿不到数据。</p>
      <div class="fde-stage-out">本阶段产出：合规可用的数据通路与部署方案</div>
    </div>
  </article>
  <article class="fde-stage">
    <span class="fde-stage-badge">阶段 4<br>落地试跑</span>
    <div class="fde-stage-body">
      <h3>五模块分步上线试运行，讲清「帮忙不换人」</h3>
      <p>向团队明确系统是来帮忙提效、不是来替代人的；主动放弃高粉丝达人的全自动建联，五个模块试运行后即把履约周期压到约 18 天，并自然引出二期需求。</p>
      <div class="fde-stage-out">本阶段产出：稳定试运行的链路管理系统</div>
    </div>
  </article>
</div>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="results">← 产出成果</button><button type="button" class="btn btn-b" data-step="lessons">下一项：经验教训 →</button></div></section>'''

    c4_playbook = table(['可复用方法 / 话术', '核心要点'], [
        ['标准四问', '业务怎么跑？哪个环节最慢？谁每天最累？哪里最容易出错？——问完再谈技术。'],
        ['画链路五问', '每步追问：谁在做？输入？输出？需要什么判断？哪些必须人做？'],
        ['分工红线一句话', '高频重复有规则 → AI/系统；依赖信任、关系、判断 → 人（高粉达人一句话说错的损失远超省下的人力）。'],
        ['找「利他」切口', '不只做甲方内部提效，让生态伙伴也受益（如帮达人写脚本），接受度会大幅提高。'],
        ['数据合规前置', '跨境项目第一周就查数据出境、留存与账号权限，别等系统做完再卡壳。'],
        ['对上对下访谈 + 反替代话术', '老板给目标、一线给卡点；明确「这套系统是来帮忙的，不是来换人的」。'],
    ])
    c4_p6 = f'''<section class="step-body" id="lessons" role="tabpanel" aria-labelledby="step-lessons" tabindex="0" hidden><h2>经验教训：七条可直接带进客户现场的方法与话术</h2>
{c4_playbook}
<div class="step-controls"><button type="button" class="btn btn-o" data-step="workflow">← 工作流程</button><span></span></div></section>'''

    fde_page(
        'fde-influencer-pipeline',
        '跨境电商达人营销链路管理',
        '把达人营销从「大海捞针」变成链路管理',
        '面对「我们团队怎么用 AI 赋能」的模糊诉求，通过逐层访谈与调研四问摸清真实卡点，用链路五问与三条红线重新划分人机分工，把「找、配、写、催、统」交给系统，把「谈」留给人。',
        '跨境电商达人营销平台如何通过调研四问、链路五问与人机分工红线，将达人平均履约周期从约 1 个月缩短至约 18 天，并沉淀七条可复用方法话术。',
        SIX_TABS,
        [c4_p1, c4_p2, c4_p3, c4_p4, c4_p5, c4_p6],
    )

    # ------------------------------------------------------------------
    # Case 05 (from Case 06): Cross-border logistics loading & visual guide
    # ------------------------------------------------------------------
    c5_p1 = '''<section class="step-body" id="profile" role="tabpanel" aria-labelledby="step-profile" tabindex="0"><h2>客户简介：按「方」算利润的跨境公路物流装车场景</h2>
<p class="step-desc">机电产品跨境公路出口按车厢容积计费，装载率不是技术指标，而是直接决定盈亏的利润开关。</p>
<div class="fde-kv">
  <div class="fde-kv-item"><div class="fde-kv-k">所属场景</div><div class="fde-kv-v">跨境公路物流 · 机电产品出口装车</div></div>
  <div class="fde-kv-item"><div class="fde-kv-k">核心经济账</div><div class="fde-kv-v">一辆约 <strong>110 方</strong>货车，<strong>98 方是保本线</strong>；每超保本线 1 立方米多增收 <strong>100 美元</strong>运费。</div></div>
  <div class="fde-kv-item"><div class="fde-kv-k">人工现状</div><div class="fde-kv-v">老师傅人工装车需 <strong>5–6 小时</strong>、通常装 95–98 方；缺乏标准三维规划时，整体空间利用率仅 <strong>60%–65%</strong>。</div></div>
  <div class="fde-kv-item"><div class="fde-kv-k">三方利益结构</div><div class="fde-kv-v">装车工人（按车次计收入）、物流公司（看周转效率）、货主（看每车是否越过 98 方保本线）。</div></div>
</div>
<div class="step-controls"><span></span><button type="button" class="btn btn-b" data-step="needs">下一项：客户诉求 →</button></div></section>'''

    c5_p2 = '''<section class="step-body" id="needs" role="tabpanel" aria-labelledby="step-needs" tabindex="0" hidden><h2>客户诉求：不仅要「算得满」，更要让工人站在车门口「照着装得出来」</h2>
<div class="fde-quote">
  <span class="fde-quote-label">核心矛盾</span>
  <p>「算得出最优解，不代表现场能够执行。」</p>
  <small>过去不少数字化工具只生成复杂三维方案，现场工人看不懂也无法钻进车厢反复挪货，最后还是退回老师傅凭经验装。</small>
</div>
<h3>「装不满、耗时久」的三层根因</h3>
<div class="fde-cards3">
  <article class="fde-card"><span class="fde-card-tag">归因 1</span><h3>车厢真实空间不准</h3><p>车辆通常只有外部尺寸，实际可用内净空间受壁厚、保温层影响，比理论数据少 5%–8%。</p></article>
  <article class="fde-card"><span class="fde-card-tag">归因 2</span><h3>复杂组合人工算不出</h3><p>多车型、多规格货物同时装车，要兼顾空间、重量与顺序，超出人工经验极限且经验无法复制给新人。</p></article>
  <article class="fde-card"><span class="fde-card-tag">归因 3</span><h3>理论最优无法现场执行</h3><p>要求工人踩踏货物钻进车厢内部搬运或频繁调整位置，在真实装车环境里既不安全也不现实。</p></article>
</div>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="profile">← 客户简介</button><button type="button" class="btn btn-b" data-step="deliverables">下一项：交付物 →</button></div></section>'''

    c5_p3 = '''<section class="step-body" id="deliverables" role="tabpanel" aria-labelledby="step-deliverables" tabindex="0" hidden><h2>交付物：大模型调度算法 + 降维成一张纸的装车指导图</h2>
<p class="step-desc">放弃华而不实的三维大屏，用低成本硬件采集真实尺寸、专业算法精确求解，最终输出一张工人站车门口就能照做的纸质指导图：</p>
<div class="fde-deliv">
  <article class="fde-deliv-item"><span class="fde-deliv-no">交付物 01</span><h3>大模型调度 + Python 三维装箱算法集</h3><p>大模型理解业务需求、调工具与解释结果；Python 算法（3D 高度图追踪、贪心、多策略排序、遗传算法）负责硬核空间计算。</p></article>
  <article class="fde-deliv-item"><span class="fde-deliv-no">交付物 02</span><h3>可打印「装车指导图」模板</h3><p>包含货物编号、摆放方向、截面示意、装载顺序四要素，工人在装车现场无需频繁看手机或电脑。</p></article>
  <article class="fde-deliv-item"><span class="fde-deliv-no">交付物 03</span><h3>「截面法」现场作业规则</h3><p>按车厢截面从里向外规划顺序，工人只需站在车门位置依次装载，无需踩踏货物钻进车厢。</p></article>
  <article class="fde-deliv-item"><span class="fde-deliv-no">交付物 04</span><h3>低成本车厢内净尺寸采集方案</h3><p>用 iPad Pro LiDAR + 激光测距代替昂贵专业三维扫描仪，硬件总成本控制在约 8500 元。</p></article>
</div>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="needs">← 客户诉求</button><button type="button" class="btn btn-b" data-step="results">下一项：产出成果 →</button></div></section>'''

    c5_win = table(['参与方', '增量收益'], [
        ['装车工人', '按车次计收入，装车时间压缩后同工时可装更多车次，收入提升'],
        ['物流公司', '单车装车更快、车辆周转效率大幅提高'],
        ['货主', '每车稳定越过 98 方保本线，每超 1 方多增收 100 美元运费'],
    ])
    c5_p4 = f'''<section class="step-body" id="results" role="tabpanel" aria-labelledby="step-results" tabindex="0" hidden><h2>产出成果：原型实测稳定越过保本线，三方共享增量</h2>
<div class="fde-metrics">
  <div class="fde-metric"><div class="fde-metric-val">~99 方</div><div class="fde-metric-label">实测稳定装载量</div><div class="fde-metric-sub">越过 98 方保本线（内净约 108 方车辆 + 11 种规格测试）</div></div>
  <div class="fde-metric"><div class="fde-metric-val">预计 ~2 小时</div><div class="fde-metric-label">单车装车耗时</div><div class="fde-metric-sub">由人工约 5 小时预计压缩，同工时车次接近翻倍</div></div>
  <div class="fde-metric"><div class="fde-metric-val">约 8500 元</div><div class="fde-metric-label">尺寸采集硬件成本</div><div class="fde-metric-sub">iPad Pro LiDAR + 激光测距，远低于专业扫描设备</div></div>
</div>
<h3>三方增量共赢账</h3>
{c5_win}
<p class="case-note neutral">口径说明：当前处于原型验证阶段，99 方为真实车辆与真实规格模拟装载的实测值，装车耗时压至约 2 小时为预计值，汇报时严格区分。</p>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="deliverables">← 交付物</button><button type="button" class="btn btn-b" data-step="workflow">下一项：工作流程 →</button></div></section>'''

    c5_p5 = '''<section class="step-body" id="workflow" role="tabpanel" aria-labelledby="step-workflow" tabindex="0" hidden><h2>工作流程：进现场看装车 → 重设目标函数 → 降维输出</h2>
<div class="fde-flow">
  <article class="fde-stage">
    <span class="fde-stage-badge">阶段 1<br>现场拆解</span>
    <div class="fde-stage-body">
      <h3>进装车现场拆出七段流程，听工人反馈改写目标</h3>
      <p>把装车拆成「真实尺寸获取 → 货物整理 → 方案计算 → 多车调度 → 生成指导 → 现场执行 → 结果反馈」七段；发现理论最优方案要工人钻进车厢操作后，立刻把优化目标改为效率、安全与操作便利的平衡。</p>
      <div class="fde-stage-out">本阶段产出：七段装车骨架 + 现场可执行四项约束</div>
    </div>
  </article>
  <article class="fde-stage">
    <span class="fde-stage-badge">阶段 2<br>硬件与算法</span>
    <div class="fde-stage-body">
      <h3>低成本测准内净尺寸，大模型与 Python 算法分工</h3>
      <p>用约 8500 元消费级硬件测准车厢真实内净空间；大模型只负责解析需求与调用工具，复杂三维装箱交给 Python 专业算法求解。</p>
      <div class="fde-stage-out">本阶段产出：真实车厢尺寸 + 可求解装箱算法</div>
    </div>
  </article>
  <article class="fde-stage">
    <span class="fde-stage-badge">阶段 3<br>截面法降维</span>
    <div class="fde-stage-body">
      <h3>发明「截面法」，把三维算法压成一张打印指导图</h3>
      <p>放弃手机/电脑三维交互，按车厢截面从里向外排布顺序，输出带编号、方向、截面示意与顺序的纸质指导图，让工人只站在车门口作业。</p>
      <div class="fde-stage-out">本阶段产出：截面法规则 + 可打印装车指导图</div>
    </div>
  </article>
  <article class="fde-stage">
    <span class="fde-stage-badge">阶段 4<br>模拟验证</span>
    <div class="fde-stage-body">
      <h3>用真实车辆尺寸与 11 种规格目录验证保本线</h3>
      <p>在长 16.4m × 宽 2.47m × 高 2.67m（内净约 108 方）车辆与 11 种产品目录上模拟装载，不依赖老师傅稳定达到约 99 方，越过 98 方保本线。</p>
      <div class="fde-stage-out">本阶段产出：越过保本线的原型验证结果</div>
    </div>
  </article>
</div>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="results">← 产出成果</button><button type="button" class="btn btn-b" data-step="lessons">下一项：经验教训 →</button></div></section>'''

    c5_pits = table(['踩过的真坑', '为什么会出问题', '现场改法'], [
        ['算法理论最优，但工人装不进去', '只优化空间利用率，忽略车厢内操作空间与安全限制', '把「现场可执行性」当第一约束，发明从里向外的「截面法」让工人站车门口作业'],
        ['做三维可视化大屏，一线不愿看', '装车现场双手忙着搬货，不适合频繁滑手机或看电脑', '输出形态降维：把算法结果压成一张打印纸（编号、方向、截面、顺序）'],
        ['专业三维扫描设备太贵', '企业接受度有限，硬件门槛直接卡死项目', '改用 iPad Pro LiDAR + 激光测距，约 8500 元解决精度够用的数据采集'],
    ])
    c5_p6 = f'''<section class="step-body" id="lessons" role="tabpanel" aria-labelledby="step-lessons" tabindex="0" hidden><h2>经验教训：先算经济账，再把可执行性当第一约束</h2>
{c5_pits}
<div class="fde-deliv">
  <article class="fde-deliv-item"><span class="fde-deliv-no">可执行四问</span><h3>检验任何优化方案</h3><p>从哪开始放？顺序合理吗？要不要钻进设备/车厢？符合安全要求吗？</p></article>
  <article class="fde-deliv-item"><span class="fde-deliv-no">增量话术</span><h3>三方分账降抵触</h3><p>不讲「省了多少人」，讲「多出来的车次和方数，工人、物流公司、货主三方一起分」。</p></article>
</div>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="workflow">← 工作流程</button><span></span></div></section>'''

    fde_page(
        'fde-logistics-loading',
        '跨境物流智能装车与指导图',
        '把老师傅装车经验，变成一张现场指导图',
        '算得出最优解，不代表现场能够执行。面对跨境公路物流「装不满、耗时久」的痛点，用大模型调度专业三维装箱算法，再把结果降维成一张站车门口就能照做的打印装车指导图。',
        '跨境公路物流如何用大模型调度三维装箱算法、发明截面法并输出打印装车指导图，在约 8500 元硬件成本下实现单车稳定装载约 99 方。',
        SIX_TABS,
        [c5_p1, c5_p2, c5_p3, c5_p4, c5_p5, c5_p6],
    )

    # ------------------------------------------------------------------
    # Case 06 (from Case 07): Fund company R&D team Spec Coding transformation
    # ------------------------------------------------------------------
    c6_p1 = '''<section class="step-body" id="profile" role="tabpanel" aria-labelledby="step-profile" tabindex="0"><h2>客户简介：高频零碎需求下的基金公司内部研发团队</h2>
<p class="step-desc">团队不是没用 AI，而是个人已经用得很深、但极其分散——企业真正缺的是把个人技巧升级为团队共用的研发协作方式。</p>
<div class="fde-kv">
  <div class="fde-kv-item"><div class="fde-kv-k">所属行业</div><div class="fde-kv-v">金融基金行业（偏投研类业务，内部研发团队）</div></div>
  <div class="fde-kv-item"><div class="fde-kv-k">需求节奏</div><div class="fde-kv-v">业务与产品每天都会提多个零碎需求，期待的是<strong>日颗粒度吞吐量提升</strong>（如每天完成功能点从 3 个提到 10 个），而非大项目周期压缩。</div></div>
  <div class="fde-kv-item"><div class="fde-kv-k">AI 使用现状</div><div class="fde-kv-v">研发各自使用 Codex、Claude Code 等不同工具，个人习惯越成熟，统一工具的阻力反而越大。</div></div>
  <div class="fde-kv-item"><div class="fde-kv-k">四层利益相关方</div><div class="fde-kv-v"><strong>老板</strong>看组织转型；<strong>研发</strong>看工具是否真提效；<strong>产品经理</strong>看旧流程怎么变；<strong>HR</strong> 看五天半每天有什么产出。</div></div>
</div>
<div class="step-controls"><span></span><button type="button" class="btn btn-b" data-step="needs">下一项：客户诉求 →</button></div></section>'''

    c6_p2 = '''<section class="step-body" id="needs" role="tabpanel" aria-labelledby="step-needs" tabindex="0" hidden><h2>客户诉求：从「人人各自用 AI」升级为「团队统一用 AI 协作」</h2>
<div class="fde-quote">
  <span class="fde-quote-label">一线真实阻力</span>
  <p>「我用这个工具效率高，你让我换另一个，我反而不会干活。」</p>
  <small>客户预算已批、技术方向已定，但「买了之后团队具体怎么协作」没有现成答案。</small>
</div>
<h3>工作介质变化引发的三层问题</h3>
<div class="fde-cards3">
  <article class="fde-card"><span class="fde-card-tag">问题 1</span><h3>认知没统一</h3><p>人人都在用 AI，但对 AI Coding 能做到什么程度、自己处于什么水平缺乏共同标尺。</p></article>
  <article class="fde-card"><span class="fde-card-tag">问题 2</span><h3>工具与文档协作炸开</h3><p>工作介质从单份飞书 PRD 变成十几份 Markdown/TXT 文件：谁写哪份、多人同时改怎么避免冲突？</p></article>
  <article class="fde-card"><span class="fde-card-tag">问题 3</span><h3>角色边界需重构</h3><p>产品、前端、后端、测试与运维的原分工在新研发模式下失效，但行业还没有现成标准答案。</p></article>
</div>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="profile">← 客户简介</button><button type="button" class="btn btn-b" data-step="deliverables">下一项：交付物 →</button></div></section>'''

    c6_p3 = '''<section class="step-body" id="deliverables" role="tabpanel" aria-labelledby="step-deliverables" tabindex="0" hidden><h2>交付物：从 0 到 1 共创的 Spec Coding 团队协作体系</h2>
<p class="step-desc">不把旧方法贬低为错误，而是顺着 AI 改变介质的现实，交付一套不依赖外部专家在场就能内部复用的协作规范：</p>
<div class="fde-deliv">
  <article class="fde-deliv-item"><span class="fde-deliv-no">交付物 01</span><h3>一套 Spec 规范文档</h3><p>从 0 到 1 与客户共创，明确多份 Markdown 规范文档如何拆分、各角色归属及冲突处理规则。</p></article>
  <article class="fde-deliv-item"><span class="fde-deliv-no">交付物 02</span><h3>研发角色分工与协作方法</h3><p>重新划定产品、前后端、测试与运维在 AI Coding 流程里的职责边界与协作节奏。</p></article>
  <article class="fde-deliv-item"><span class="fde-deliv-no">交付物 03</span><h3>五天半转型故事线与实战素材</h3><p>按「为何转型 → 研发为何用 → 工具进原流程 → 角色怎么变 → 如何沉淀方法」串联的线下工作坊体系。</p></article>
  <article class="fde-deliv-item"><span class="fde-deliv-no">交付物 04</span><h3>团队自我复用能力</h3><p>工具统一、协作方式统一、Spec 模板沉淀在企业内部，不再依赖某个人现场演示。</p></article>
</div>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="needs">← 客户诉求</button><button type="button" class="btn btn-b" data-step="results">下一项：产出成果 →</button></div></section>'''

    c6_p4 = '''<section class="step-body" id="results" role="tabpanel" aria-labelledby="step-results" tabindex="0" hidden><h2>产出成果：组织协作统一 + 同套方法可迁移量化参考</h2>
<div class="fde-metrics">
  <div class="fde-metric"><div class="fde-metric-val">三期共创</div><div class="fde-metric-label">从研发培训扩至组织转型</div><div class="fde-metric-sub">五天半线下持续迭代，后期产品与业务人员同步进入</div></div>
  <div class="fde-metric"><div class="fde-metric-val">写码 −1/3</div><div class="fde-metric-label">同套方法可迁移参考</div><div class="fde-metric-sub">另一制造业客户三小组短期内部统计</div></div>
  <div class="fde-metric"><div class="fde-metric-val">文档省半+</div><div class="fde-metric-label">同套方法可迁移参考</div><div class="fde-metric-sub">写文档时间省一半多，测试时间基本持平</div></div>
</div>
<p class="case-note neutral">口径说明：本案基金公司未开放可对外披露的 ROI 数据；上述「写码 −1/3、文档省半+」为同套 Spec Coding 方法与模板在另一制造业客户几天内的内部统计，属真实短期反馈，不作为长期完整 ROI 结论。</p>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="deliverables">← 交付物</button><button type="button" class="btn btn-b" data-step="workflow">下一项：工作流程 →</button></div></section>'''

    c6_p5 = '''<section class="step-body" id="workflow" role="tabpanel" aria-labelledby="step-workflow" tabindex="0" hidden><h2>工作流程：分角色拆诉求 → 三期递进 → 小步抛出共创</h2>
<div class="fde-flow">
  <article class="fde-stage">
    <span class="fde-stage-badge">阶段 1<br>拆解诉求</span>
    <div class="fde-stage-body">
      <h3>把老板、研发、产品、HR 四层诉求拆开对齐</h3>
      <p>进场先问清目标是个人提效、团队提效还是流程重构，为不同角色准备不同话语体系与大量备用素材，准备现场按真实水平灵活升降级。</p>
      <div class="fde-stage-out">本阶段产出：分角色诉求清单 + 弹性工作坊方案</div>
    </div>
  </article>
  <article class="fde-stage">
    <span class="fde-stage-badge">阶段 2<br>第一期校准</span>
    <div class="fde-stage-body">
      <h3>通过真实操作与快速原型摸清现场真实水平</h3>
      <p>不轻信前期调研或问卷，第一期直接上真机操作与快速原型校准团队能力——基础没通当场降级从头讲，团队熟练则立刻拿出高阶实战。</p>
      <div class="fde-stage-out">本阶段产出：校准后的团队能力基线</div>
    </div>
  </article>
  <article class="fde-stage">
    <span class="fde-stage-badge">阶段 3<br>小步共创</span>
    <div class="fde-stage-body">
      <h3>暴露不确定性，分块抛出 Spec 文档逐块确认</h3>
      <p>行业没有现成标准答案时，不假装拿出 100 分方案，而是先出 70–80 分分块确认、不对就改，最终产出的 Spec 贴合度高到让客户以为是成熟大厂内部提炼版。</p>
      <div class="fde-stage-out">本阶段产出：贴合现场的团队 Spec 规范文档</div>
    </div>
  </article>
  <article class="fde-stage">
    <span class="fde-stage-badge">阶段 4<br>扩围沉淀</span>
    <div class="fde-stage-body">
      <h3>第二、三期引入产品与业务，完成组织级协作落地</h3>
      <p>按上一期反馈持续调整节奏，从纯研发扩展到产品与业务协同参与，最终把协作规范留在企业内部自行运转。</p>
      <div class="fde-stage-out">本阶段产出：跨角色统一工具与可自运转的研发协作流</div>
    </div>
  </article>
</div>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="results">← 产出成果</button><button type="button" class="btn btn-b" data-step="lessons">下一项：经验教训 →</button></div></section>'''

    c6_pits = table(['踩过的真坑', '为什么会出问题', '现场改法'], [
        ['调研失真（高估或低估团队水平）', '企业自述能力往往不等于现场真实操作水平', '保持现场升降级灵活度，用真实操作和快速原型当场校准'],
        ['没有行业标准答案时的心理压力', '闭门憋出所谓「完美标准」，一拿到现场就被否定', '坦诚暴露不确定性，先出七八十分小步抛出、逐块共创迭代'],
        ['企业一上来就想大投入', '盲目买一体机、做模型微调、推翻全部旧工作流，风险极高', '坚持由轻到重：先用轻量方案验证业务价值，除非有明确合规硬要求'],
    ])
    c6_p6 = f'''<section class="step-body" id="lessons" role="tabpanel" aria-labelledby="step-lessons" tabindex="0" hidden><h2>经验教训：调研会失真、无标准就共创、坚持由轻到重</h2>
{c6_pits}
<div class="step-controls"><button type="button" class="btn btn-o" data-step="workflow">← 工作流程</button><span></span></div></section>'''

    fde_page(
        'fde-spec-coding',
        '基金公司研发团队 Spec Coding 协作转型',
        '把 Spec Coding 带进基金公司研发团队',
        '企业里「人人都会用 AI」不等于「团队能用 AI」。通过 5.5 天三期共创，把散落的个人 AI 编程工具改造为团队共用的 Spec 协作方式，并沉淀调研升降级、暴露不确定性、由轻到重三条实战经验。',
        '基金公司研发团队如何从个人零散使用 AI 升级为团队 Spec Coding 协作，以及调研失真升降级、无标准答案小步共创、由轻到重反大投入三条实战经验。',
        SIX_TABS,
        [c6_p1, c6_p2, c6_p3, c6_p4, c6_p5, c6_p6],
    )

    # ------------------------------------------------------------------
    # Case 07 (from Case 22): Cross-border e-commerce inventory -> restock -> ads
    # ------------------------------------------------------------------
    c7_p1 = '''<section class="step-body" id="profile" role="tabpanel" aria-labelledby="step-profile" tabindex="0"><h2>客户简介：数千 SKU 高频上新的服装跨境电商小团队</h2>
<p class="step-desc">团队不大但 SKU 极多——当商品数涨到几千个后，原本靠一个人在 Excel、聚合 SaaS 和飞书间来回搬数据的做法彻底失灵。</p>
<div class="fde-kv">
  <div class="fde-kv-item"><div class="fde-kv-k">所属行业</div><div class="fde-kv-v">服装跨境电商</div></div>
  <div class="fde-kv-item"><div class="fde-kv-k">团队与 SKU 规模</div><div class="fde-kv-v"><strong>10–15 人</strong>团队；每个颜色 × 每个尺码都是独立 SKU，每季新增 500–800 个、全年约 <strong>2500–3000 个</strong>。</div></div>
  <div class="fde-kv-item"><div class="fde-kv-k">原有工具三件套</div><div class="fde-kv-v">多平台聚合 SaaS（存库存）+ 飞书（新品与业务信息）+ Excel（补货公式计算），两边完全不通。</div></div>
  <div class="fde-kv-item"><div class="fde-kv-k">原有补货逻辑</div><div class="fde-kv-v">看 SKU 近三个月销量叠加预测，业务逻辑本身成立，只是被埋在大量人工扒数、抄写与转模板里。</div></div>
</div>
<div class="step-controls"><span></span><button type="button" class="btn btn-b" data-step="needs">下一项：客户诉求 →</button></div></section>'''

    c7_p2 = '''<section class="step-body" id="needs" role="tabpanel" aria-labelledby="step-needs" tabindex="0" hidden><h2>客户诉求：表面只问「打通两个系统」，录屏后浮现三条真痛点</h2>
<div class="fde-quote">
  <span class="fde-quote-label">客户原话</span>
  <p>「能不能把这个 SaaS 和飞书打通？」</p>
  <small>客户知道痛点，只是习惯用「打通接口」来表达。如果照字面做，只会交付一个没人用得上的 API。</small>
</div>
<h3>让客户录屏演示一周后浮现的三大真痛点</h3>
<div class="fde-cards3">
  <article class="fde-card"><span class="fde-card-tag">痛点 1</span><h3>物流靠人工看图录单</h3><p>工厂发货不用扫码枪，靠拍照、人工肉眼识图填单号与进度，1 人每天耗 4–5 小时。</p></article>
  <article class="fde-card"><span class="fde-card-tag">痛点 2</span><h3>补货靠跨表手工搬运</h3><p>从 SaaS 扒数 → 填 Excel → 套自有公式 → 填模板 → 出 PDF 发供应商，每次耗 2–3 小时。</p></article>
  <article class="fde-card"><span class="fde-card-tag">痛点 3</span><h3>低库存仍在空烧广告</h3><p>Google、TikTok 广告持续投放，某 SKU 库存见底仍继续烧钱，顾客下单却发不出货。</p></article>
</div>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="profile">← 客户简介</button><button type="button" class="btn btn-b" data-step="deliverables">下一项：交付物 →</button></div></section>'''

    c7_p3 = '''<section class="step-body" id="deliverables" role="tabpanel" aria-labelledby="step-deliverables" tabindex="0" hidden><h2>交付物：不新增客户端，用中转库 + Agent 串起全链路</h2>
<p class="step-desc">全部落在客户熟悉的飞书多维表、原有 SaaS 与自动生成的 PDF 里；全程保留人工最后确认（Human in the loop）：</p>
<div class="fde-deliv">
  <article class="fde-deliv-item"><span class="fde-deliv-no">交付物 01</span><h3>云端数据库（Supabase）数据中转层</h3><p>绕过聚合 SaaS 接口开放度低、Key 会失效且无法多团队共用的限制，实现 SaaS → Supabase → 飞书实时同步。</p></article>
  <article class="fde-deliv-item"><span class="fde-deliv-no">交付物 02</span><h3>物流照片识图回填 Agent</h3><p>自动识别工厂发货照片中的单号与进度并回填系统，由运营做最后核对确认。</p></article>
  <article class="fde-deliv-item"><span class="fde-deliv-no">交付物 03</span><h3>固化私有公式的补货 Agent</h3><p>沿用客户原有补货公式自动筛出需补货 SKU、预计周期与数量，人工确认后一键生成 PDF 订单发供应商。</p></article>
  <article class="fde-deliv-item"><span class="fde-deliv-no">交付物 04</span><h3>库存—广告联动规则</h3><p>库存跌破阈值时自动判断并提示调低广告额度甚至暂停投放，避免无货空烧广告费。</p></article>
</div>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="needs">← 客户诉求</button><button type="button" class="btn btn-b" data-step="results">下一项：产出成果 →</button></div></section>'''

    c7_p4 = '''<section class="step-body" id="results" role="tabpanel" aria-labelledby="step-results" tabindex="0" hidden><h2>产出成果：从「人工搬数据」跃迁到「库存反推广告决策」</h2>
<div class="fde-metrics">
  <div class="fde-metric"><div class="fde-metric-val">1 小时以内</div><div class="fde-metric-label">物流照片与数据录入</div><div class="fde-metric-sub">由 1 人每天 4–5 小时压缩（AI 回填 + 人工核对）</div></div>
  <div class="fde-metric"><div class="fde-metric-val">自动出单</div><div class="fde-metric-label">补货计算与 PDF 下单</div><div class="fde-metric-sub">替代原 2–3 小时跨表扒数、套公式、整理订单</div></div>
  <div class="fde-metric"><div class="fde-metric-val">三链打通</div><div class="fde-metric-label">库存—补货—广告联动</div><div class="fde-metric-sub">实时库存直接反向约束广告预算与暂停动作</div></div>
</div>
<p class="case-note neutral">口径说明：交付后客户收回了团队系统权限，营收、广告成本节省与利润等最终财务指标未拿到，此处不做推测。</p>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="deliverables">← 交付物</button><button type="button" class="btn btn-b" data-step="workflow">下一项：工作流程 →</button></div></section>'''

    c7_p5 = '''<section class="step-body" id="workflow" role="tabpanel" aria-labelledby="step-workflow" tabindex="0" hidden><h2>工作流程：录屏摸链 → 中转打通 → 渐进长出四段闭环</h2>
<div class="fde-flow">
  <article class="fde-stage">
    <span class="fde-stage-badge">阶段 1<br>录屏调研</span>
    <div class="fde-stage-body">
      <h3>花一周连开三四轮会，让客户录屏演示真实操作</h3>
      <p>拒绝把需求当纯接口活，用录屏还原「订单与库存 → 物流 → 补货 → 供应商下单 → 广告投放」完整链条，并逐段判断：规则死的写脚本/定时任务，只有识图、语义与跨系统判断才上 Agent。</p>
      <div class="fde-stage-out">本阶段产出：全链路流程图 + 脚本/Agent 技术分工</div>
    </div>
  </article>
  <article class="fde-stage">
    <span class="fde-stage-badge">阶段 2<br>数据打通</span>
    <div class="fde-stage-body">
      <h3>加一层 Supabase 中转，绕过难用的 SaaS API</h3>
      <p>坚守「业务目标不变，实现路径可灵活调整」，用开源云端数据库中转解决 Key 失效与多团队权限冲突，把实时库存送进客户熟悉的飞书多维表。</p>
      <div class="fde-stage-out">本阶段产出：稳定同步的飞书实时库存视图</div>
    </div>
  </article>
  <article class="fde-stage">
    <span class="fde-stage-badge">阶段 3<br>识图与补货</span>
    <div class="fde-stage-body">
      <h3>按瓶颈顺序落地物流识图与自动补货出单</h3>
      <p>数据通了以后人工瓶颈立刻显形：先由 Agent 接手物流照片识图回填，再把客户私有补货公式固化为 Agent 自动算量并出 PDF 订单，均保留人工最终核对。</p>
      <div class="fde-stage-out">本阶段产出：物流识图 + 自动补货出单闭环</div>
    </div>
  </article>
  <article class="fde-stage">
    <span class="fde-stage-badge">阶段 4<br>广告联动</span>
    <div class="fde-stage-body">
      <h3>客户主动提出「库存反过来控制广告」，自然长出二期</h3>
      <p>看到实时库存后，客户自己提出让库存阈值联动 Google/TikTok 广告投放，低库存自动提示降预算或暂停，完成全链协同。</p>
      <div class="fde-stage-out">本阶段产出：库存—广告阈值联动规则</div>
    </div>
  </article>
</div>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="results">← 产出成果</button><button type="button" class="btn btn-b" data-step="lessons">下一项：经验教训 →</button></div></section>'''

    c7_pits = table(['踩过的真坑', '为什么会出问题', '现场改法与复盘'], [
        ['照字面做「打通 API」', '客户用技术词表达业务痛点，只接接口解决不了真正耗时环节', '用一周三四轮「客户录屏演示」还原全链路，看见真正值钱的痛点'],
        ['以为「有 API」就能直接连', '对方 API 开放度低、Key 会失效且不支持多团队同时调用', '加一层开源云端数据库（Supabase）做中转，绕过接口限制'],
        ['交付后权限被收回，无法归因 ROI', '上线前没把耗时与财务基线约定成持续追踪机制', '一开始就设计「效果基线」：上线前记录各环节人工耗时，上线后持续对比'],
    ])
    c7_p6 = f'''<section class="step-body" id="lessons" role="tabpanel" aria-labelledby="step-lessons" tabindex="0" hidden><h2>经验教训：录屏看真相、能写脚本不上 Agent、上线前定基线</h2>
{c7_pits}
<div class="step-controls"><button type="button" class="btn btn-o" data-step="workflow">← 工作流程</button><span></span></div></section>'''

    fde_page(
        'fde-ecommerce-inventory-ads',
        '跨境电商库存—补货—广告联动',
        '从「打通两个系统」到库存—补货—广告全链联动',
        '客户起初只问「能不能把聚合 SaaS 和飞书打通」。团队用一周录屏还原真实操作，通过云端数据库中转绕过 API 限制，再逐步串起物流识图、自动补货与库存联动广告。',
        '十几人规模服装跨境电商如何通过录屏调研、云端数据库中转与人机协同 Agent，将物流照片录入从 4–5 小时压至 1 小时内并实现库存联动广告。',
        SIX_TABS,
        [c7_p1, c7_p2, c7_p3, c7_p4, c7_p5, c7_p6],
    )

    # ------------------------------------------------------------------
    # Case 08 (from Case 11): Foreign trade local asset organization & local agent delivery
    # ------------------------------------------------------------------
    c8_p1 = '''<section class="step-body" id="profile" role="tabpanel" aria-labelledby="step-profile" tabindex="0"><h2>客户简介：人少体量大的外贸礼品企业，核心资产散落在各电脑里</h2>
<p class="step-desc">多年业务积累了海量样图、美工图、客户交付图与产品模板，却散落在不同员工的电脑文件夹里，既不愿交出数据，又缺人陪跑落地。</p>
<div class="fde-kv">
  <div class="fde-kv-item"><div class="fde-kv-k">所属行业</div><div class="fde-kv-v">外贸礼品企业（含起瓶器等小商品定制出口）</div></div>
  <div class="fde-kv-item"><div class="fde-kv-k">规模体量</div><div class="fde-kv-v">团队仅<strong>十几人</strong>，年销售额达<strong>数亿元</strong>。</div></div>
  <div class="fde-kv-item"><div class="fde-kv-k">数字资产现状</div><div class="fde-kv-v">合同、客户资料、样图、美工图与模板散落各台电脑，文件之间无关联，且属公司核心机密（部分连内部其他员工都看不到）。</div></div>
  <div class="fde-kv-item"><div class="fde-kv-k">过往踩坑经历</div><div class="fde-kv-v">老板曾花约 <strong>5 万元</strong>买过标准化外贸数字化服务，产品本身有用，但遇到个性化碎需求后无人继续陪跑。</div></div>
</div>
<div class="step-controls"><span></span><button type="button" class="btn btn-b" data-step="needs">下一项：客户诉求 →</button></div></section>'''

    c8_p2 = '''<section class="step-body" id="needs" role="tabpanel" aria-labelledby="step-needs" tabindex="0" hidden><h2>客户诉求：四个「不高大上」的小需求，背后藏着三个真问题</h2>
<div class="fde-quote">
  <span class="fde-quote-label">老板原话</span>
  <p>「能不能以后我直接跟 AI 说一句话，比如『帮我找一下某个客户之前用过的某个模板』，AI 就直接把东西找出来？」</p>
  <small>另外三个诉求：看外贸 B2B 平台数据判断换词、帮网站持续发文章、产品海报自动套进已有模板。</small>
</div>
<h3>表面小需求底下的三个真问题</h3>
<div class="fde-cards3">
  <article class="fde-card"><span class="fde-card-tag">问题 1</span><h3>资产没有关系网</h3><p>文件都在电脑里，但归属哪个客户、哪个产品、哪个项目彼此割裂，AI 找不到、人也未必找得到。</p></article>
  <article class="fde-card"><span class="fde-card-tag">问题 2</span><h3>缺少可运行的底层环境</h3><p>内网多年自行接了 4 台路由器、2 台光猫、1 台交换机、1 个软路由，极不稳定；买个大模型账号不等于能跑进企业。</p></article>
  <article class="fde-card"><span class="fde-card-tag">问题 3</span><h3>数据隐私与信任门槛</h3><p>老板知道「这里不太顺」，但几十上百个碎需求写不成需求文档，且核心资料绝不能打包带走。</p></article>
</div>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="profile">← 客户简介</button><button type="button" class="btn btn-b" data-step="deliverables">下一项：交付物 →</button></div></section>'''

    c8_p3 = '''<section class="step-body" id="deliverables" role="tabpanel" aria-labelledby="step-deliverables" tabindex="0" hidden><h2>交付物：数据留在企业，把「开发能力」送进客户电脑</h2>
<p class="step-desc">不搬走客户一字节核心数据，而是把规范、任务包与工具部署到客户本地 Agent，让企业长出自己解决下一批问题的能力：</p>
<div class="fde-deliv">
  <article class="fde-deliv-item"><span class="fde-deliv-no">交付物 01</span><h3>统一的本地网络与运行环境</h3><p>理顺多级混乱内网，摸清并统一各台电脑的权限与运行环境，消除反复报错的返工循环。</p></article>
  <article class="fde-deliv-item"><span class="fde-deliv-no">交付物 02</span><h3>文件关系图谱与文档化规范</h3><p>重新组织各台电脑上的散落文件，建立「客户—产品—项目」归属与关联，并文档化沉淀。</p></article>
  <article class="fde-deliv-item"><span class="fde-deliv-no">交付物 03</span><h3>可部署的 Harness 任务包 + 业务 Skill</h3><p>把框架、原则、规范、Demo 打包部署到客户本地 Codex（框架几小时 + 本地跑约 40 小时），沉淀找图、关键词、发文、海报等工作流。</p></article>
  <article class="fde-deliv-item"><span class="fde-deliv-no">交付物 04</span><h3>远程通道与夜间长任务协同机制</h3><p>后台连接客户侧 AI，日志与问题由客户侧 AI 整理回传，长任务放到晚上自动跑，不打扰员工白天办公。</p></article>
</div>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="needs">← 客户诉求</button><button type="button" class="btn btn-b" data-step="results">下一项：产出成果 →</button></div></section>'''

    c8_p4 = '''<section class="step-body" id="results" role="tabpanel" aria-labelledby="step-results" tabindex="0" hidden><h2>产出成果：10 分钟现场破冰，企业从观望转向全面拥抱</h2>
<div class="fde-metrics">
  <div class="fde-metric"><div class="fde-metric-val">10 分钟</div><div class="fde-metric-label">现场解出三角尺刻度难题</div><div class="fde-metric-sub">老板原估需研究 1–2 天，且当场产出矢量图</div></div>
  <div class="fde-metric"><div class="fde-metric-val">10–20 个</div><div class="fde-metric-label">自然延伸出的新需求</div><div class="fde-metric-sub">从 1 个低试错成本的小切口迅速打开局面</div></div>
  <div class="fde-metric"><div class="fde-metric-val">约 40 小时</div><div class="fde-metric-label">客户本地 Agent 自主运行</div><div class="fde-metric-sub">数据不出门，框架几小时即可驱动本地持续开发</div></div>
</div>
<p class="case-note neutral">口径说明：该项目仍处于第一阶段、交付尚未全部完成，暂不宣称整体效率提升百分比；最核心的变化是企业从「要不要试 AI」变成「公司还有哪些问题可以这样解决」。</p>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="deliverables">← 交付物</button><button type="button" class="btn btn-b" data-step="workflow">下一项：工作流程 →</button></div></section>'''

    c8_p5 = '''<section class="step-body" id="workflow" role="tabpanel" aria-labelledby="step-workflow" tabindex="0" hidden><h2>工作流程：修内网 → 10 分钟破冰 → 理文件关系 → 送能力入本地</h2>
<div class="fde-flow">
  <article class="fde-stage">
    <span class="fde-stage-badge">阶段 1<br>先修内网</span>
    <div class="fde-stage-body">
      <h3>进场第一天先当网络工程师，理顺基础设施</h3>
      <p>面对 4 台路由器、2 台光猫、1 台交换机、1 个软路由串成的混乱内网，先把网络、权限和每台机器的运行环境摸清统一，扫清 AI 进场的物理障碍。</p>
      <div class="fde-stage-out">本阶段产出：稳定可用的内网与本地运行环境</div>
    </div>
  </article>
  <article class="fde-stage">
    <span class="fde-stage-badge">阶段 2<br>现场破冰</span>
    <div class="fde-stage-body">
      <h3>不写一行代码，10 分钟解决卡了很久的三角尺样件</h3>
      <p>老板手上一个带不规则刻度的三角尺样件，美工和 3D 打样都没搞清。直接把照片丢给 AI 查来源、判含义，约 10 分钟确认刻度其实是角度并当场做出矢量图，瞬间建立深度信任。</p>
      <div class="fde-stage-out">本阶段产出：老板信任建立 + 十几个新需求浮现</div>
    </div>
  </article>
  <article class="fde-stage">
    <span class="fde-stage-badge">阶段 3<br>资产整理</span>
    <div class="fde-stage-body">
      <h3>把散落文件理出「客户—产品—项目」关系并文档化</h3>
      <p>不止把文件塞进知识库，而是梳理跨电脑文件的归属与关联，让 AI 与人都能按自然语言精准检索。</p>
      <div class="fde-stage-out">本阶段产出：结构化的文件关系图谱与文档规范</div>
    </div>
  </article>
  <article class="fde-stage">
    <span class="fde-stage-badge">阶段 4<br>本地交付</span>
    <div class="fde-stage-body">
      <h3>Harness 任务包部署客户本地 Codex + 夜间长任务迭代</h3>
      <p>前期几小时搭好框架与规范交给客户本地 Codex 跑约 40 小时；老板测试后由客户侧 AI 整理日志回传，再通过远程通道在夜间持续迭代，不占员工白天时间。</p>
      <div class="fde-stage-out">本阶段产出：数据不出门的本地持续开发与运维机制</div>
    </div>
  </article>
</div>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="results">← 产出成果</button><button type="button" class="btn btn-b" data-step="lessons">下一项：经验教训 →</button></div></section>'''

    c8_pits = table(['踩过的真坑（全非模型问题）', '为什么会拖慢项目', '现场改法'], [
        ['现场机器环境不一致', '本地跑得好，发到客户每台 Windows 机器就反复报错返工', '把环境当第一现场问题，进场先摸清并统一网络、权限与运行环境'],
        ['核心资料涉及隐私无法带走', '合同与客户图是核心资产，传统打包带走开发完全行不通', '数据留企业、能力送进去：Harness 任务包部署客户本地 Agent 跑'],
        ['老板常不在、员工白天要办公', '定制工具没人测试改不动，白天调试又会打断员工正常业务', '自研远程通道连接客户侧 AI，长任务放到晚上自动跑、日志自动回传'],
    ])
    c8_p6 = f'''<section class="step-body" id="lessons" role="tabpanel" aria-labelledby="step-lessons" tabindex="0" hidden><h2>经验教训：破冰不写代码、数据不出门、接受大量工作并不「AI」</h2>
{c8_pits}
<div class="step-controls"><button type="button" class="btn btn-o" data-step="workflow">← 工作流程</button><span></span></div></section>'''

    fde_page(
        'fde-trade-local-agent',
        '外贸企业本地资产整理与能力交付',
        '把外贸企业的散乱资料变成可用资产，数据不出门',
        '不搬走企业核心数据，而是把开发规范和任务包部署到客户本地 Agent。进场先修内网、10 分钟当场解决一个卡壳难题建立信任，再逐步把散落在各电脑里的文件变成可检索的企业资产。',
        '外贸礼品企业如何通过先修基础设施、10 分钟现场破冰与「数据留本地、能力送进去」的本地 Agent 交付模式，把散乱资料转化为可用资产。',
        SIX_TABS,
        [c8_p1, c8_p2, c8_p3, c8_p4, c8_p5, c8_p6],
    )

    # ------------------------------------------------------------------
    # Case 09 (from Case 08): Industrial procurement waste reduction & semantic search
    # ------------------------------------------------------------------
    c9_p1 = '''<section class="step-body" id="profile" role="tabpanel" aria-labelledby="step-profile" tabindex="0"><h2>客户简介：约 15 个团队共用一套老 ERP 的工业企业</h2>
<p class="step-desc">企业早已完成基础 ERP 数字化，但随着海量物料历史数据越积越多，传统关键词检索率先顶不住，暗中引发持续的采购浪费。</p>
<div class="fde-kv">
  <div class="fde-kv-item"><div class="fde-kv-k">所属行业</div><div class="fde-kv-v">工业制造企业</div></div>
  <div class="fde-kv-item"><div class="fde-kv-k">协作规模</div><div class="fde-kv-v">围绕同一套运行多年的 ERP，涉及录入、采购、合同、仓储等约 <strong>15 个团队</strong>。</div></div>
  <div class="fde-kv-item"><div class="fde-kv-k">物料复杂度</div><div class="fde-kv-v">小到手套、螺丝钉、耳塞，大到卡车、机械臂全部进同一库；同一物料存在多名称、多描述、多单位。</div></div>
  <div class="fde-kv-item"><div class="fde-kv-k">工业采购特点</div><div class="fde-kv-v">不像消费品买错可退款，工业采购买错往往退不回去，只能再买对的，错买件留在仓库多年后报废。</div></div>
</div>
<div class="step-controls"><span></span><button type="button" class="btn btn-b" data-step="needs">下一项：客户诉求 →</button></div></section>'''

    c9_p2 = '''<section class="step-body" id="needs" role="tabpanel" aria-labelledby="step-needs" tabindex="0" hidden><h2>客户诉求：从一句「ERP 不好用」，一路追到真实财务损失</h2>
<div class="fde-quote">
  <span class="fde-quote-label">一线原话</span>
  <p>「我明明知道这个部件数据库里有，我上次还用过，但现在就是找不到。」</p>
  <small>几乎所有部门都在抱怨「ERP 不好用」，但抱怨不能直接交给工程师，必须追问出背后的财务因果链。</small>
</div>
<div class="vat-diff">
  <h3>一路追出来的财务因果链</h3>
  <p><strong>搜索困难 → 重复录入 → 数据污染 → 错误/重复采购 → 库存积压 → 最终报废 → 产生真实财务损失</strong></p>
  <p style="margin-top:8px">把「找不到」追到「每年因错买报废浪费多少钱」，才知道这个 AI 项目到底值多少钱，也明确这笔账不该算在一线员工头上，而是搜索系统先顶不住了。</p>
</div>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="profile">← 客户简介</button><button type="button" class="btn btn-b" data-step="deliverables">下一项：交付物 →</button></div></section>'''

    c9_p3 = '''<section class="step-body" id="deliverables" role="tabpanel" aria-labelledby="step-deliverables" tabindex="0" hidden><h2>交付物：一点都不性感的方案——数据清洗 + 语义检索 + 完整方法资产</h2>
<p class="step-desc">不把采购决策权塞给大模型（最终买不买、买多少仍由业务人员拍板），聚焦治理源头数据与检索精准度：</p>
<div class="fde-deliv">
  <article class="fde-deliv-item"><span class="fde-deliv-no">交付物 01</span><h3>历史物料数据清洗与标准化</h3><p>在检索之前先清理历史库中的重复条目与命名不一致，给语义检索打好干净底子。</p></article>
  <article class="fde-deliv-item"><span class="fde-deliv-no">交付物 02</span><h3>工业物料语义检索能力</h3><p>理解业务人员口语描述背后的真实物料语义，把同一部件的不同叫法与单位精准对上号。</p></article>
  <article class="fde-deliv-item"><span class="fde-deliv-no">交付物 03</span><h3>15 个功能点诊断与投票优先级清单</h3><p>跨 15 个团队梳理出的问题清单、七八维落地打分结果及各业务部门共同投票确认的排期。</p></article>
  <article class="fde-deliv-item"><span class="fde-deliv-no">交付物 04</span><h3>历史数据基线与分阶段 ROI 验证体系</h3><p>从操作摩擦追到财务报表的因果链模板，以及上线后持续追踪重复数据与错误采购的基线指标。</p></article>
</div>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="needs">← 客户诉求</button><button type="button" class="btn btn-b" data-step="results">下一项：产出成果 →</button></div></section>'''

    c9_val = table(['维度', '做法与验收口径'], [
        ['过程指标（仅参考）', '模型准确率、员工主观觉得搜索快了多少——只作过程参考，不当最终交付标准'],
        ['业务指标（真验收）', '对比历史基线分阶段验证四件事：重复数据是否减少、库清洁度是否提高、错误采购是否下降、采购浪费是否被避免'],
        ['价值确认方式', '价值不能由 FDE 自己宣布，须用严格计算得出并由客户业务人员亲口确认「这笔钱确实省下来了」才算成立'],
    ])
    c9_p4 = f'''<section class="step-body" id="results" role="tabpanel" aria-labelledby="step-results" tabindex="0" hidden><h2>产出成果：把模糊抱怨变成可衡量、由业务签认的经营改善</h2>
<div class="fde-metrics">
  <div class="fde-metric"><div class="fde-metric-val">15 个团队</div><div class="fde-metric-label">跨部门对齐与投票排序</div><div class="fde-metric-sub">收敛约 15 个可处理功能点并排定优先级</div></div>
  <div class="fde-metric"><div class="fde-metric-val">两周快赢</div><div class="fde-metric-label">早期即可见到初步结果</div><div class="fde-metric-sub">先摘低垂果实，稳住业务部门信心与配合度</div></div>
  <div class="fde-metric"><div class="fde-metric-val">业务签认</div><div class="fde-metric-label">ROI 最终验收标准</div><div class="fde-metric-sub">以采购行为改变与历史基线对比为准</div></div>
</div>
{c9_val}
<p class="case-note neutral">口径说明：本案未对外披露具体节省金额与库存下降百分比；核心变化是把「大家都知道有问题但算不清多少钱」变成了可发现、可干预、可持续衡量的经营问题。</p>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="deliverables">← 交付物</button><button type="button" class="btn btn-b" data-step="workflow">下一项：工作流程 →</button></div></section>'''

    c9_p5 = '''<section class="step-body" id="workflow" role="tabpanel" aria-labelledby="step-workflow" tabindex="0" hidden><h2>工作流程：原则 + 反复验证，而非死板甘特图</h2>
<div class="fde-flow">
  <article class="fde-stage">
    <span class="fde-stage-badge">阶段 1<br>空杯调研</span>
    <div class="fde-stage-body">
      <h3>不带现成产品进场，坐到业务旁边看真实操作</h3>
      <p>第一次去现场不预设答案，围绕 ERP 上下游 15 个团队深入访谈并旁观日常操作，用「为什么 → 然后呢 → 最终影响了什么」追出财务因果链。</p>
      <div class="fde-stage-out">本阶段产出：约 15 个功能点 + 财务因果链</div>
    </div>
  </article>
  <article class="fde-stage">
    <span class="fde-stage-badge">阶段 2<br>两层筛选</span>
    <div class="fde-stage-body">
      <h3>七八维打分排雷 + 业务部门代表投票排优先级</h3>
      <p>先过业务四问，再从七八个维度打分排除四类「能做但落地会死」的坑（无数据、老系统不让写回、业务不愿碰系统、一线不信输出），最后召集各部门投票定先后。</p>
      <div class="fde-stage-out">本阶段产出：高胜率、多部门共识的落地优先级</div>
    </div>
  </article>
  <article class="fde-stage">
    <span class="fde-stage-badge">阶段 3<br>快赢与反复</span>
    <div class="fde-stage-body">
      <h3>历史数据建基线，争取两周见效，允许中途反复与缩回重校</h3>
      <p>先做最易见效的场景，争取几周甚至两周让业务见到初步结果；做到一半发现问题定义不对就回到问题发现，范围铺太大就立刻缩回——每一步建立在前一步验证之上。</p>
      <div class="fde-stage-out">本阶段产出：小范围验证通过的数据清洗与语义检索</div>
    </div>
  </article>
  <article class="fde-stage">
    <span class="fde-stage-badge">阶段 4<br>移交追踪</span>
    <div class="fde-stage-body">
      <h3>移交业务部门后持续盯效果，绝不「收钱撤走」</h3>
      <p>上线后移交业务方决定真实采纳，并持续追踪效果还在不在、和启动目标相比有没有衰减及原因，直到业务方亲口确认节省成立。</p>
      <div class="fde-stage-out">本阶段产出：可持续衡量的采购浪费治理闭环</div>
    </div>
  </article>
</div>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="results">← 产出成果</button><button type="button" class="btn btn-b" data-step="lessons">下一项：经验教训 →</button></div></section>'''

    c9_pits = table(['踩过的真坑', '为什么会出问题', '现场改法'], [
        ['找到真正的问题耗时很长', '工程师习惯拿需求写代码，不愿花时间啃看似和 AI 无关的旧 ERP 流程', '肯啃脏活累活；不做底层拆解，AI 只是在错误的问题上做得更漂亮'],
        ['跨部门隐性冲突协调难', '十几个团队诉求不同，改变流程的抵触往往不会在大会上说出来', '不只开大会，提前一对一沟通不同利益相关方化解分歧'],
        ['技术能做、落地却死', '写完才发现老系统不让写回或业务不愿配合', '构建前先七八维打分排雷，再让业务代表投票锁定优先级'],
    ])
    c9_p6 = f'''<section class="step-body" id="lessons" role="tabpanel" aria-labelledby="step-lessons" tabindex="0" hidden><h2>经验教训：不拿 AI 找问题，ROI 定义前置，上线后持续衡量</h2>
{c9_pits}
<div class="fde-deliv">
  <article class="fde-deliv-item"><span class="fde-deliv-no">ROI 前置四问</span><h3>开工前就定好怎么算账</h3><p>问题解决了企业一年少损失多少？数字怎么算？数据从哪来？最后谁来确认？</p></article>
  <article class="fde-deliv-item"><span class="fde-deliv-no">持续负责</span><h3>FDE 不能「做完、收钱、撤走」</h3><p>上线只是进入真实业务检验的开始，盯住采购行为是否真的改变，才是 AI 落地与演示的分水岭。</p></article>
</div>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="workflow">← 工作流程</button><span></span></div></section>'''

    fde_page(
        'fde-industrial-procurement',
        '工业企业采购浪费治理与语义检索',
        '从「ERP 不好用」一路追到减少工业采购浪费',
        '不带现成产品进场，坐到业务旁边把「ERP 不好用」追成一条直指库存报废与财务损失的因果链；用数据清洗 + 语义检索治理重复录入，以历史基线、两周快赢与上线后持续追踪保障真实采纳。',
        '工业企业如何通过根因追问、多维场景打分、两周快赢与业务方签认 ROI 的方法，用数据清洗与语义检索减少重复录入和采购浪费。',
        SIX_TABS,
        [c9_p1, c9_p2, c9_p3, c9_p4, c9_p5, c9_p6],
    )

    # ------------------------------------------------------------------
    # Mfg Case 01: Raw-material procurement quote comparison & landed cost
    # ------------------------------------------------------------------
    m1_p1 = '''<section class="step-body" id="profile" role="tabpanel" aria-labelledby="step-profile" tabindex="0"><h2>客户简介：高频多批次采购原材料与外购件的制造企业</h2>
<p class="step-desc">金属加工、五金、机械装配与化工等制造工厂，每次采购钢材、合金、紧固件或包材往往要同时向 5–10 家供应商询价，比价核算几乎全靠采购员手工整理。</p>
<div class="fde-kv">
  <div class="fde-kv-item"><div class="fde-kv-k">适用行业</div><div class="fde-kv-v">五金铸造、机加工、机电装配、化工包材等离散与流程制造企业</div></div>
  <div class="fde-kv-item"><div class="fde-kv-k">报价输入现状</div><div class="fde-kv-v">同一批物料收到多种格式报价：Excel 附件、PDF 报价单、微信聊天文字或手机拍图。</div></div>
  <div class="fde-kv-item"><div class="fde-kv-k">口径差异复杂</div><div class="fde-kv-v">有的含税、有的未税；有的包运到厂、有的需自提；账期涵盖现款、月结 30/60 天；同一材料的牌号、计量单位写法各异。</div></div>
  <div class="fde-kv-item"><div class="fde-kv-k">系统环境特点</div><div class="fde-kv-v">厂内老 ERP 难以改造接口，询比价过程本身长期发生在邮箱、微信和个人表格里，<strong>无需改 ERP 即可独立切入</strong>。</div></div>
</div>
<div class="step-controls"><span></span><button type="button" class="btn btn-b" data-step="needs">下一项：客户诉求 →</button></div></section>'''

    m1_p2 = '''<section class="step-body" id="needs" role="tabpanel" aria-labelledby="step-needs" tabindex="0" hidden><h2>客户诉求：把口径各异的报价单，快速算清真实到厂成本</h2>
<div class="fde-quote">
  <span class="fde-quote-label">典型痛点</span>
  <p>「每次询完 8 家供应商，光是把微信、PDF 和表格拆出来换算含税、运费和账期，就要耗掉大半天；少看一个自提或税点，看着便宜其实买贵了。」</p>
  <small>采购真正怕的不是算加法，而是口径没对齐就仓促定标，或者漏看隐性附加条件。</small>
</div>
<h3>三大高频卡点</h3>
<div class="fde-cards3">
  <article class="fde-card"><span class="fde-card-tag">卡点 1</span><h3>格式杂乱难汇总</h3><p>微信文字、图片、PDF 和多版 Excel 混杂，人工逐条抄录进统一比价表耗时且易抄错。</p></article>
  <article class="fde-card"><span class="fde-card-tag">卡点 2</span><h3>裸价误导定标决策</h3><p>单看表面单价最低往往不准——加上税率、运费、包装费、起订量与资金账期后，真实到厂排名常常反转。</p></article>
  <article class="fde-card"><span class="fde-card-tag">卡点 3</span><h3>缺项与异常难一眼发现</h3><p>某家漏报运费、悄悄改了材料等级或交期拉长，混在几十行数字里极易被忽略。</p></article>
</div>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="profile">← 客户简介</button><button type="button" class="btn btn-b" data-step="deliverables">下一项：交付物 →</button></div></section>'''

    m1_div = table(['AI 与程序负责', '采购员与老板负责'], [
        ['AI 解析微信截图、PDF、邮件与表格，抽取材质、规格、单价、税率、运费与账期，并附原文溯源', '核对材质等级或规格存疑的条目，确认是否属同一可比物料'],
        ['确定性程序按采购确认的公式，统一折算含税到厂单价、账期资金成本与总价排名', '结合供应商交期、质量稳定性与合作历史做出最终定标决定'],
        ['自动单列缺运费、缺税率、起订量不符或偏离历史价过大的异常报价，生成谈判清单', '拿着差异点与谈判要点直接与供应商议价，不让系统自动发单'],
    ])
    m1_p3 = f'''<section class="step-body" id="deliverables" role="tabpanel" aria-labelledby="step-deliverables" tabindex="0" hidden><h2>交付物：零侵入的「采购智能比价与到厂成本助手」</h2>
<p class="step-desc">第一版完全不碰厂内老 ERP，只吃采购日常收到的报价文件，用「AI 读非结构化文档 + 确定性公式算账」直接产出老板可拍板的比价表：</p>
<div class="fde-deliv">
  <article class="fde-deliv-item"><span class="fde-deliv-no">交付物 01</span><h3>多格式报价单自动提取器</h3><p>支持直接上传或粘贴 PDF、Excel、邮件正文及报价截图，按统一字段提取供应商报价明细，每条数字保留原文依据位置。</p></article>
  <article class="fde-deliv-item"><span class="fde-deliv-no">交付物 02</span><h3>统一到厂成本换算引擎</h3><p>按企业自定的税率、运费、包装、汇率及账期折算规则，由确定性代码完成换算，绝不让大模型直接做算术。</p></article>
  <article class="fde-deliv-item"><span class="fde-deliv-no">交付物 03</span><h3>缺项预警与历史价偏离提示</h3><p>凡是缺少运费、含税口径不明、规格不一致或明显高于历史成交价的报价，自动标红单列，防止“看着便宜实际亏钱”。</p></article>
  <article class="fde-deliv-item"><span class="fde-deliv-no">交付物 04</span><h3>一键导出比价表与谈判要点</h3><p>生成可直接呈报老板审批的统一比价表，并按供应商整理待追问项与议价切入点。</p></article>
</div>
<h3>人机分工边界</h3>
{m1_div}
<div class="step-controls"><button type="button" class="btn btn-o" data-step="needs">← 客户诉求</button><button type="button" class="btn btn-b" data-step="results">下一项：产出成果 →</button></div></section>'''

    m1_p4 = '''<section class="step-body" id="results" role="tabpanel" aria-labelledby="step-results" tabindex="0" hidden><h2>产出成果与验收口径：不靠空头承诺，用已定标旧单直接检验</h2>
<div class="fde-metrics">
  <div class="fde-metric"><div class="fde-metric-val">零改造</div><div class="fde-metric-label">首版不接老 ERP</div><div class="fde-metric-sub">直接处理现有报价邮件、表格与截图，1–2 周可出首版试跑</div></div>
  <div class="fde-metric"><div class="fde-metric-val">分钟级</div><div class="fde-metric-label">多供应商统一比价出表</div><div class="fde-metric-sub">将跨格式手工抄录与换算压缩至人工复核时间</div></div>
  <div class="fde-metric"><div class="fde-metric-val">全溯源</div><div class="fde-metric-label">每个数字可回查原文</div><div class="fde-metric-sub">任何会改变排名的缺项与隐性费用全部显性提示</div></div>
</div>
<h3>核心经营价值</h3>
<div class="fde-cards3">
  <article class="fde-card"><span class="fde-card-tag">直接省钱</span><h3>堵住口径差异造成的隐性多花</h3><p>不再被“未税裸价”误导，把运费、税点、账期全部拉齐到同一工厂门口再比价。</p></article>
  <article class="fde-card"><span class="fde-card-tag">议价有据</span><h3>用历史价与同行差价支撑谈判</h3><p>快速对照历次采购价与各家分项报价，帮采购员带着具体数字去谈降价。</p></article>
  <article class="fde-card"><span class="fde-card-tag">留痕可查</span><h3>每次定标自动沉淀报价档案</h3><p>告别报价单散落在个人微信和电脑桌面，后续复盘涨价与换人交接都有完整底稿。</p></article>
</div>
<p class="case-note neutral">验收方式：抽取企业最近已定标的 10–20 批历史采购单重算，逐项核对到厂单价、排名一致率、缺项拦截率及整理耗时（含人工复核时间），达标后再扩品类。</p>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="deliverables">← 交付物</button><button type="button" class="btn btn-b" data-step="workflow">下一项：工作流程 →</button></div></section>'''

    m1_p5 = '''<section class="step-body" id="workflow" role="tabpanel" aria-labelledby="step-workflow" tabindex="0" hidden><h2>工作流程：拿最近一批真实定标资料，四步小步跑通</h2>
<div class="fde-flow">
  <article class="fde-stage">
    <span class="fde-stage-badge">阶段 1<br>看实物单</span>
    <div class="fde-stage-body">
      <h3>请采购经理拿出上次定标的几份原始报价和最终比价表</h3>
      <p>不谈空泛需求，现场看同一批原材料里，究竟是哪一项运费、税费、账期或包装条件真正改变了最终排名。</p>
      <div class="fde-stage-out">本阶段产出：核心品类比价字段清单与隐性成本项</div>
    </div>
  </article>
  <article class="fde-stage">
    <span class="fde-stage-badge">阶段 2<br>定规则库</span>
    <div class="fde-stage-body">
      <h3>固化计量单位、税率与到厂成本换算公式</h3>
      <p>与采购及财务共同确认换算口径，明确哪些字段缺失必须停下来标红提醒，不能自动补默认零值。</p>
      <div class="fde-stage-out">本阶段产出：经业务签认的到厂成本计算规则与异常处理规范</div>
    </div>
  </article>
  <article class="fde-stage">
    <span class="fde-stage-badge">阶段 3<br>旧单盲测</span>
    <div class="fde-stage-body">
      <h3>用未参与配置的已定标历史报价单回测</h3>
      <p>故意包含缺运费、改规格、不同单位和手拍图片等例外单据，对比系统产出与原人工比价表的排名及总耗时。</p>
      <div class="fde-stage-out">本阶段产出：带原文溯源的比价表与验收基线报告</div>
    </div>
  </article>
  <article class="fde-stage">
    <span class="fde-stage-badge">阶段 4<br>扩类迭代</span>
    <div class="fde-stage-body">
      <h3>单品类上线跑稳后，再叠加历史涨价复盘与更多品类</h3>
      <p>在真实采购周里跟着采购员迭代界面与导出格式，确认省时省钱后，再逐步扩展到外购件及年度历史价格异常排查。</p>
      <div class="fde-stage-out">本阶段产出：采购团队日常真正在用的智能比价工作台</div>
    </div>
  </article>
</div>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="results">← 产出成果</button><button type="button" class="btn btn-b" data-step="lessons">下一项：经验教训 →</button></div></section>'''

    m1_pits = table(['容易踩的坑', '为什么会翻车', '正确做法'], [
        ['让大模型直接算总价和账期折算', '大模型做多位小数加减乘除与单位换算容易出现幻觉误差，财务与采购一旦发现算错一次就会彻底不信任', 'AI 只负责把非结构化文字/表格提取成结构化字段，所有税率、运费与单价换算全部由确定性代码计算'],
        ['不同材质等级仅凭名称相似强行比价', '钢材牌号、表面处理或公差等级差一点，单价可能差 20%，强行放进同一行对比会严重误导决策', '规格或等级不一致的条目单独高亮提示，须采购员确认可替代后再合并排名'],
        ['一上来就要求双向打通老 ERP 下采购单', '老系统接口改造周期长、权限与审计风险高，还没证明省钱就先拖垮项目进度', '首版只做文件输入与标准比价表导出，跑通真实业务价值后再评估是否对接下游系统'],
    ])
    m1_p6 = f'''<section class="step-body" id="lessons" role="tabpanel" aria-labelledby="step-lessons" tabindex="0" hidden><h2>经验教训：用确定性公式托底，靠透明溯源赢得采购信任</h2>
{m1_pits}
<div class="fde-deliv">
  <article class="fde-deliv-item"><span class="fde-deliv-no">切入原则</span><h3>采购端只讲一句话：帮你少花钱</h3><p>围绕「避免买贵、抓出漏项、拿数据议价」算账，管理层和一线采购都能立刻理解价值，推进阻力最小。</p></article>
  <article class="fde-deliv-item"><span class="fde-deliv-no">自然延伸</span><h3>比价跑稳后顺手做「历史涨价复盘」</h3><p>当报价数据持续沉淀下来，下一步就能自动拉出同一物料历年涨价曲线，找出原材料已跌价却未回调的供应商重新谈判。</p></article>
</div>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="workflow">← 工作流程</button><span></span></div></section>'''

    fde_page(
        'fde-procurement-quote-compare',
        '制造业采购智能比价与到厂成本核算',
        '把杂乱的多家报价单，一键折算成真实到厂成本',
        '针对原材料与外购件采购中微信、PDF、表格混杂及含税/运费/账期口径不一的痛点，不改老 ERP，用 AI 提取原文依据、确定性代码统一算账并标红缺项异常，帮采购快速出表、精准议价。',
        '制造业如何不改老 ERP，用 AI 提取多格式供应商报价并由确定性公式统一折算含税、运费与账期到厂成本，拦截漏项异常并辅助谈判。',
        SIX_TABS,
        [m1_p1, m1_p2, m1_p3, m1_p4, m1_p5, m1_p6],
    )

    # ------------------------------------------------------------------
    # Mfg Case 02: Customer PO extraction & SKU reconciliation
    # ------------------------------------------------------------------
    m2_p1 = '''<section class="step-body" id="profile" role="tabpanel" aria-labelledby="step-profile" tabindex="0"><h2>客户简介：高频接收多格式客户采购单的制造与配套企业</h2>
<p class="step-desc">化工、润滑油、汽配、电子元器件、五金与外贸代工厂，每天都会收到大量客户发来的邮件附件、PDF 或 Excel 采购单（PO），销售内勤与跟单员需要逐行核对并录入内部表格或订单系统。</p>
<div class="fde-kv">
  <div class="fde-kv-item"><div class="fde-kv-k">适用行业</div><div class="fde-kv-v">工业耗材、汽配、电子配套、五金批发及出口制造企业</div></div>
  <div class="fde-kv-item"><div class="fde-kv-k">订单复杂度</div><div class="fde-kv-v">单张采购单常含十几到几十行产品明细，客户模板各不相同，且频繁在发货前发送修订改单。</div></div>
  <div class="fde-kv-item"><div class="fde-kv-k">人工录入痛点</div><div class="fde-kv-v">客户物料编码、品名和包装单位（箱/件/公斤/升）常与厂内料号不一致，人工查对照表逐行录单耗时且极易出错。</div></div>
  <div class="fde-kv-item"><div class="fde-kv-k">错误代价高</div><div class="fde-kv-v">录错一个料号、看漏箱支换算或把旧版订单当新版发进车间，直接导致发错货、返工赔款与客户索赔。</div></div>
</div>
<div class="step-controls"><span></span><button type="button" class="btn btn-b" data-step="needs">下一项：客户诉求 →</button></div></section>'''

    m2_p2 = '''<section class="step-body" id="needs" role="tabpanel" aria-labelledby="step-needs" tabindex="0" hidden><h2>客户诉求：把内勤从枯燥录单中解放出来，把错料错量拦在车间之前</h2>
<div class="fde-quote">
  <span class="fde-quote-label">典型痛点</span>
  <p>「旺季一天几十份客户 PO 单，一份四五十行，光对照料号、算箱数和查有没有改单就眼睛发花；忙中出错漏看一行，赔一单的钱够付半年软件费。」</p>
  <small>客户真正要的不只是「快」，而是「快的同时绝不悄悄把错料、错量放进生产与发货环节」。</small>
</div>
<h3>跟单内勤最怕踩的三类雷</h3>
<div class="fde-cards3">
  <article class="fde-card"><span class="fde-card-tag">风险 1</span><h3>客户料号与厂内料号对不上</h3><p>同一产品在不同客户单据里叫法、规格写法和编码完全不同，新人极易选错相似型号。</p></article>
  <article class="fde-card"><span class="fde-card-tag">风险 2</span><h3>计量单位与箱规混用</h3><p>客户写箱（CTN）或套，厂内按件（PCS）或公斤入库，金额算术看着没错，数量却差了一倍。</p></article>
  <article class="fde-card"><span class="fde-card-tag">风险 3</span><h3>多轮改单与条款暗改</h3><p>客户发了 Rev1/Rev2 修订版，或在旧模板里带入了错误的账期、交期和收货地址，人工比对极易漏看。</p></article>
</div>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="profile">← 客户简介</button><button type="button" class="btn btn-b" data-step="deliverables">下一项：交付物 →</button></div></section>'''

    m2_div = table(['AI 与程序负责', '销售内勤与跟单负责'], [
        ['AI 解析客户 PDF/图片/Excel/邮件订单，提取逐行明细、收货地址、交期与备注条款', '逐条复核系统标红的异常行，确认最终可执行内容'],
        ['按客户—厂内料号对照表自动匹配内部编码、换算箱支单位，并比对原报价或历史版本找出改动项', '遇到一对多料号、新料号或条款冲突时，与客户或业务员澄清确认'],
        ['生成标准化的 Excel/CSV 订单导入草稿，并关联原始单据位置便于抽查', '审核通过后，按厂内权限导入或转交排产发货，系统不自动放行生产'],
    ])
    m2_p3 = f'''<section class="step-body" id="deliverables" role="tabpanel" aria-labelledby="step-deliverables" tabindex="0" hidden><h2>交付物：不侵入老 ERP 的「客户订单提取与核对工作台」</h2>
<p class="step-desc">避开高成本的 ERP 实时接口开发，先以「上传客户单据 → 自动核对标红 → 导出标准导入表」的轻量方式快速见效：</p>
<div class="fde-deliv">
  <article class="fde-deliv-item"><span class="fde-deliv-no">交付物 01</span><h3>多模板客户采购单自动提取</h3><p>无需为每个客户写死固定坐标模板，自动识别不同版式的 PDF、扫描件与表格订单中的逐行品名、数量、单价、交期与地址。</p></article>
  <article class="fde-deliv-item"><span class="fde-deliv-no">交付物 02</span><h3>客户—厂内料号与单位映射引擎</h3><p>结合企业历史对照表完成料号映射与箱支/重量换算；遇到映射不唯一或未收录新品时强制留空标红，绝不瞎猜。</p></article>
  <article class="fde-deliv-item"><span class="fde-deliv-no">交付物 03</span><h3>改单差异与条款异常清单</h3><p>自动对照原报价单或上一版 PO，逐行标出数量增减、单价偏差、重复下单、账期变化与地址改动。</p></article>
  <article class="fde-deliv-item"><span class="fde-deliv-no">交付物 04</span><h3>一键导出厂内标准录单表</h3><p>复核确认后导出可直接用于厂内模板导入或打印的订单草稿，保留完整原始附件关联。</p></article>
</div>
<h3>人机分工边界</h3>
{m2_div}
<div class="step-controls"><button type="button" class="btn btn-o" data-step="needs">← 客户诉求</button><button type="button" class="btn btn-b" data-step="results">下一项：产出成果 →</button></div></section>'''

    m2_p4 = '''<section class="step-body" id="results" role="tabpanel" aria-labelledby="step-results" tabindex="0" hidden><h2>产出成果与验收口径：提效与防错双线验收</h2>
<div class="fde-metrics">
  <div class="fde-metric"><div class="fde-metric-val">分钟级</div><div class="fde-metric-label">几十行多明细订单整理</div><div class="fde-metric-sub">将原本动辄半小时的逐行核对与录表压缩为快速抽查复核</div></div>
  <div class="fde-metric"><div class="fde-metric-val">逐行标红</div><div class="fde-metric-label">错料、错量与改单前置拦截</div><div class="fde-metric-sub">未提示的错料、错量单列为严重错误，验收一票否决</div></div>
  <div class="fde-metric"><div class="fde-metric-val">标准导出</div><div class="fde-metric-label">首版不改现有订单系统</div><div class="fde-metric-sub">先导出标准 Excel 草稿跑稳，再视需要评估自动写回</div></div>
</div>
<h3>业务侧直接收益</h3>
<div class="fde-cards3">
  <article class="fde-card"><span class="fde-card-tag">省人力</span><h3>跟单员不再做纯复制粘贴</h3><p>大客户旺季集中下单时不用连夜加班录单，同样人手可承接更高订单量。</p></article>
  <article class="fde-card"><span class="fde-card-tag">防赔款</span><h3>把低级错误挡在排产发货前</h3><p>箱规换算、多版本改单和条款变动由程序逐项比对，大幅降低发错货和售后扯皮风险。</p></article>
  <article class="fde-card"><span class="fde-card-tag">易交接</span><h3>料号映射规则沉淀为公司资产</h3><p>不再依赖老跟单员凭脑子记“某客户写的简称对应厂里哪个编号”，新人接班也能稳稳核单。</p></article>
</div>
<p class="case-note neutral">验收方式：取 1–2 个主力客户的历史订单（含改单、多单位与异常项）做盲测，逐行核对料号、数量、单位、交期与地址准确率，并把人工复核耗时计入总时间对比基线。</p>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="deliverables">← 交付物</button><button type="button" class="btn btn-b" data-step="workflow">下一项：工作流程 →</button></div></section>'''

    m2_p5 = '''<section class="step-body" id="workflow" role="tabpanel" aria-labelledby="step-workflow" tabindex="0" hidden><h2>工作流程：挑一个高频客户切入，先出草稿再谈对接</h2>
<div class="fde-flow">
  <article class="fde-stage">
    <span class="fde-stage-badge">阶段 1<br>看异常单</span>
    <div class="fde-stage-body">
      <h3>请销售内勤演示一笔正常单和一笔改过版的异常单</h3>
      <p>现场看客户的物料号如何对应厂内料号、怎样确认哪份邮件才是最后一版、哪些坑以前导致过发错货。</p>
      <div class="fde-stage-out">本阶段产出：高频客户订单样本、料号对照表与厂内导入模板</div>
    </div>
  </article>
  <article class="fde-stage">
    <span class="fde-stage-badge">阶段 2<br>建核对规</span>
    <div class="fde-stage-body">
      <h3>明确必须停下来人工确认的红线规则</h3>
      <p>设定料号不唯一、箱规未登记、与原报价单价/条款不符、疑似重复下单等强制拦截条件。</p>
      <div class="fde-stage-out">本阶段产出：字段提取模板、映射表与异常拦截规则</div>
    </div>
  </article>
  <article class="fde-stage">
    <span class="fde-stage-badge">阶段 3<br>留样回测</span>
    <div class="fde-stage-body">
      <h3>用未参与调试的历史订单做逐行压力测试</h3>
      <p>专门统计「未标红的错料与错量」数量，把漏报严重错误压到零，同时测算含人工复核在内的真实提效。</p>
      <div class="fde-stage-out">本阶段产出：回测准确率与复核耗时基线</div>
    </div>
  </article>
  <article class="fde-stage">
    <span class="fde-stage-badge">阶段 4<br>逐步扩客</span>
    <div class="fde-stage-body">
      <h3>先跑通 1–3 个大客户，再滚动覆盖更多客户模板</h3>
      <p>在跟单员日常核单中持续补充新料号映射；只有确认长期稳定且有 ROI 时，才评估对接现有系统接口或 RPA 录入。</p>
      <div class="fde-stage-out">本阶段产出：稳定运行的订单核对与标准导出工作台</div>
    </div>
  </article>
</div>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="results">← 产出成果</button><button type="button" class="btn btn-b" data-step="lessons">下一项：经验教训 →</button></div></section>'''

    m2_pits = table(['容易踩的坑', '为什么会翻车', '正确做法'], [
        ['追求 100% 全自动直接写进老 ERP', '只要出现 1% 的料号映射偏差直接进了生产排期，损失远超省下的人工时间', '先做「自动提取 + 异常标红 + 标准导出」，把人工变成高效复核员而不是瞎猜自动化'],
        ['料号模糊匹配时默认挑最像的一个', '工业品型号往往只差一个字母或后缀（材质、电压、涂层不同），自动猜错后果严重', '非精确映射或一对多候选必须强制标红列出候选项，交由内勤点选确认'],
        ['忽略改单历史与修订版本比对', '客户在原订单号上发修订件，若只做单份提取而不对比前版，极易漏看暗改条款', '把原报价单与前序版本一并纳入比对，显式输出“变了哪几行、变了什么”'],
    ])
    m2_p6 = f'''<section class="step-body" id="lessons" role="tabpanel" aria-labelledby="step-lessons" tabindex="0" hidden><h2>经验教训：宁可多标红一个待确认，绝不漏放一个错料单</h2>
{m2_pits}
<div class="fde-deliv">
  <article class="fde-deliv-item"><span class="fde-deliv-no">工程经验</span><h3>把「错料/错量漏报」定为头号验收红线</h3><p>字段识别率 98% 不够说明问题，业务真正在意的是：剩下 2% 拿不准的地方系统有没有老老实实标出来让人看。</p></article>
  <article class="fde-deliv-item"><span class="fde-deliv-no">复用优势</span><h3>最容易单点切入并快速复制</h3><p>不碰老系统、输入输出边界极清，一个客户跑通后，同一套架构可以很快推广到全厂订单与采购收货单核对。</p></article>
</div>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="workflow">← 工作流程</button><span></span></div></section>'''

    fde_page(
        'fde-order-po-reconciliation',
        '制造业客户订单识别与料号自动核对',
        '几十行客户采购单，自动提明细、对料号、拦改单',
        '针对多 SKU 制造企业销售内勤手工核对客户 PO 单耗时易错的痛点，不改老 ERP，自动提取多格式订单明细、映射厂内料号与单位、标红异常与改单差异，导出可直接复核的标准录单草稿。',
        '制造企业如何不改老 ERP，用 AI 自动提取不同格式客户采购单明细、映射厂内料号与计量单位、拦截改单差异并导出标准录单草稿。',
        SIX_TABS,
        [m2_p1, m2_p2, m2_p3, m2_p4, m2_p5, m2_p6],
    )

    # ------------------------------------------------------------------
    # Mfg Case 03: Fast product quoting & historical non-standard quote search
    # ------------------------------------------------------------------
    m3_p1 = '''<section class="step-body" id="profile" role="tabpanel" aria-labelledby="step-profile" tabindex="0"><h2>客户简介：产品选型复杂或承接非标定制的制造企业</h2>
<p class="step-desc">减速机、电机、泵阀、紧固件、包装、铝型材、机加工与钣金厂，每天都在面对两类报价难题：标准选型靠层层嵌套的复杂 Excel 算得太慢，非标定制件则全靠老估价员翻旧单凭经验拍脑袋。</p>
<div class="fde-kv">
  <div class="fde-kv-item"><div class="fde-kv-k">适用行业</div><div class="fde-kv-v">机电传动、机加工、钣金、模具、工业包装与非标零部件制造厂</div></div>
  <div class="fde-kv-item"><div class="fde-kv-k">标品选型痛点</div><div class="fde-kv-v">参数组合多、阶梯价与选配规则散落在多个 Excel 表格里，做一份规范报价常耗时 1–2 小时，新人极易漏算附件或套错公式。</div></div>
  <div class="fde-kv-item"><div class="fde-kv-k">非标估价痛点</div><div class="fde-kv-v">历史报价散落在旧文件夹、纸质单和老师傅脑子里；客户催得急，找一张相似历史旧单常常要翻半天。</div></div>
  <div class="fde-kv-item"><div class="fde-kv-k">企业隐忧</div><div class="fde-kv-v">报价速度慢直接丢单，更怕核心估价老师傅退休或离职后，新人完全接不住报价工作。</div></div>
</div>
<div class="step-controls"><span></span><button type="button" class="btn btn-b" data-step="needs">下一项：客户诉求 →</button></div></section>'''

    m3_p2 = '''<section class="step-body" id="needs" role="tabpanel" aria-labelledby="step-needs" tabindex="0" hidden><h2>客户诉求：让报价更快、口径更稳，同时把老师傅的报价依据留下来</h2>
<div class="fde-quote">
  <span class="fde-quote-label">典型痛点</span>
  <p>「客户询价等不了三天，别人半天把报价单发过去，我们还在翻去年的旧文件夹、等老师傅有空看；可让新人自己报，又怕漏算表面处理和损耗直接报亏。」</p>
  <small>工厂真正需要的不是“让 AI 瞎猜一个报价发给客户”，而是把固定公式算准、把相似旧单秒找出来，让报价草稿又快又有依据。</small>
</div>
<h3>报价环节三大瓶颈</h3>
<div class="fde-cards3">
  <article class="fde-card"><span class="fde-card-tag">瓶颈 1</span><h3>询价信息不全且写法乱</h3><p>客户在微信或邮件里发来零散参数，业务员来回追问确认规格耗费大量沟通时间。</p></article>
  <article class="fde-card"><span class="fde-card-tag">瓶颈 2</span><h3>复杂表格难维护、易算漏</h3><p>材料价、加工费、起订量与折扣规则分散在不同表里，改一次材料底价容易漏同步。</p></article>
  <article class="fde-card"><span class="fde-card-tag">瓶颈 3</span><h3>历史非标经验检索极难</h3><p>做过几千张非标件报价单，却无法按材料、尺寸、工艺和批量快速找出最像的前三张作参考。</p></article>
</div>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="profile">← 客户简介</button><button type="button" class="btn btn-b" data-step="deliverables">下一项：交付物 →</button></div></section>'''

    m3_div = table(['AI 与程序负责', '估价员 / 销售负责人负责'], [
        ['AI 解析客户询价文字与表格，提取规格、材料、数量、工艺要求，缺项自动生成待问清单', '确认模糊技术要求，必要时向客户补齐图纸、公差或交期信息'],
        ['标准选型由确定性公式按最新价目表自动算价；非标件检索最相似的历史已复核旧单并列出差异', '审核相似旧单是否可参考，针对公差、工装、特殊工艺与损耗做专业调整'],
        ['一键生成规范对客报价单草稿（自动隔离内部底价与毛利阈值）', '最终审批折扣、交期与付款条件，由负责人确认后对外发出'],
    ])
    m3_p3 = f'''<section class="step-body" id="deliverables" role="tabpanel" aria-labelledby="step-deliverables" tabindex="0" hidden><h2>交付物：「公式核价 + 历史相似件检索」双模式报价辅助助手</h2>
<p class="step-desc">严格区分“可公式化的标准选型”与“需参考经验的非标估价”，绝不承诺脱离审核的纯图纸全自动算死价，确保落地稳妥可控：</p>
<div class="fde-deliv">
  <article class="fde-deliv-item"><span class="fde-deliv-no">交付物 01</span><h3>询价需求提取与缺项待问清单</h3><p>把客户零散的微信、邮件与表格询价解析成标准参数表；凡缺少关键选型或报价参数，自动列出需追问客户的问题清单。</p></article>
  <article class="fde-deliv-item"><span class="fde-deliv-no">交付物 02</span><h3>可复用的标准选型公式核价模块</h3><p>将主力产品线原本散落在复杂 Excel 中的定价、选配与阶梯规则固化为确定性计算引擎，单价与毛利测算零幻觉。</p></article>
  <article class="fde-deliv-item"><span class="fde-deliv-no">交付物 03</span><h3>非标历史报价库与相似件差异对照</h3><p>将过往复核过的历史报价按材料、尺寸、工艺、批量结构化沉淀；新询价进来时秒推最相似旧单，并显式标出工艺与尺寸差异。</p></article>
  <article class="fde-deliv-item"><span class="fde-deliv-no">交付物 04</span><h3>内外分离的报价草稿与多版本留痕</h3><p>内部视图保留成本拆分与毛利测算，对客草稿一键导出干净报价单，完整留存每一版调价记录。</p></article>
</div>
<h3>人机分工边界</h3>
{m3_div}
<div class="step-controls"><button type="button" class="btn btn-o" data-step="needs">← 客户诉求</button><button type="button" class="btn btn-b" data-step="results">下一项：产出成果 →</button></div></section>'''

    m3_p4 = '''<section class="step-body" id="results" role="tabpanel" aria-labelledby="step-results" tabindex="0" hidden><h2>产出成果与验收口径：出稿提速、漏项减少、经验留得住</h2>
<div class="fde-metrics">
  <div class="fde-metric"><div class="fde-metric-val">分钟级出稿</div><div class="fde-metric-label">标准系列快速生成报价草稿</div><div class="fde-metric-sub">将复杂查表与反复核对压缩为参数确认与审核</div></div>
  <div class="fde-metric"><div class="fde-metric-val">秒找旧单</div><div class="fde-metric-label">非标历史相似报价精准召回</div><div class="fde-metric-sub">显式列出材料、工艺与批量差异，不再翻纸质旧档案</div></div>
  <div class="fde-metric"><div class="fde-metric-val">经验沉淀</div><div class="fde-metric-label">降低对单一老师傅的依赖</div><div class="fde-metric-sub">新人可依托历史依据与防漏项检查快速起草初稿</div></div>
</div>
<h3>核心商业价值</h3>
<div class="fde-cards3">
  <article class="fde-card"><span class="fde-card-tag">抢成交</span><h3>报价快一步，成交率高一截</h3><p>在同行还在排期算价时率先给出专业、清晰的报价单，大幅提升询盘转化机会。</p></article>
  <article class="fde-card"><span class="fde-card-tag">守利润</span><h3>防止漏算工序与特殊要求</h3><p>把容易遗忘的开机费、表面处理、包装与税运项变成必检项，客户压价时一眼看清毛利底线。</p></article>
  <article class="fde-card"><span class="fde-card-tag">保传承</span><h3>报价资产留在企业内部</h3><p>每一次经老师傅复核确认的新报价自动回流历史库，越用越准，组织不再害怕核心员工流失。</p></article>
</div>
<p class="case-note neutral">验收方式：标准选型用未参与配置的历史订单盲测选型与价格一致率；非标件由资深估价员盲评系统推荐的前三张历史旧单可参考比例及找单耗时。对外报价一律须人工批准。</p>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="deliverables">← 交付物</button><button type="button" class="btn btn-b" data-step="workflow">下一项：工作流程 →</button></div></section>'''

    m3_p5 = '''<section class="step-body" id="workflow" role="tabpanel" aria-labelledby="step-workflow" tabindex="0" hidden><h2>工作流程：绝不贪大求全，先啃下一个主力产品线或一类零件</h2>
<div class="fde-flow">
  <article class="fde-stage">
    <span class="fde-stage-badge">阶段 1<br>收窄范围</span>
    <div class="fde-stage-body">
      <h3>只挑出货占比最高的一个产品系列或一类常见非标件</h3>
      <p>收集该品类最新的价格表、选配公式以及 50–200 份已复核的历史报价单，先不试图一口气覆盖全厂几千种零件。</p>
      <div class="fde-stage-out">本阶段产出：单一主力品类的报价规则表与结构化旧单样本</div>
    </div>
  </article>
  <article class="fde-stage">
    <span class="fde-stage-badge">阶段 2<br>双轨搭建</span>
    <div class="fde-stage-body">
      <h3>明确区分“公式算死”和“历史参考”两部分</h3>
      <p>凡是确定性规则写进程序公式；凡是依赖工艺判断的非标部分做成相似旧单召回与差异清单，同时建立必检防漏项。</p>
      <div class="fde-stage-out">本阶段产出：报价辅助助手首版（含内部试算与对客草稿分离）</div>
    </div>
  </article>
  <article class="fde-stage">
    <span class="fde-stage-badge">阶段 3<br>资深盲测</span>
    <div class="fde-stage-body">
      <h3>用未参与配置的历史询价单，请老师傅和销售盲评</h3>
      <p>核对公式误差、缺参数追问是否到位、推荐的相似旧单是否真有参考价值，把差异项展示打磨到一眼能看懂。</p>
      <div class="fde-stage-out">本阶段产出：经业务认可的准确率基线与修订后的防漏规则</div>
    </div>
  </article>
  <article class="fde-stage">
    <span class="fde-stage-badge">阶段 4<br>边用边存</span>
    <div class="fde-stage-body">
      <h3>上线做报价草稿，每复核一单自动沉淀回知识库</h3>
      <p>由业务起草、老师傅审核微调并确认归档，让经验库随业务运转持续生长，再按需扩展到第二个产品系列。</p>
      <div class="fde-stage-out">本阶段产出：越用越准的企业级报价辅助系统</div>
    </div>
  </article>
</div>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="results">← 产出成果</button><button type="button" class="btn btn-b" data-step="lessons">下一项：经验教训 →</button></div></section>'''

    m3_pits = table(['容易踩的坑', '为什么会翻车', '正确做法'], [
        ['盲目承诺「上传 2D/3D 图纸 AI 全自动报准价」', '复杂图纸的形位公差、装夹方式与隐性废品率目前纯靠大模型直接算价误差极大，报低亏钱、报高丢单', '把非标定位为「历史相似件秒查 + 差异显式提醒 + 辅助核价草稿」，复杂工艺与最终报价权牢牢留给人'],
        ['让大模型直接套用复杂阶梯折扣算价', '算术幻觉和漏条件会让销售完全不敢用', 'AI 只负责读懂客户杂乱询价、抽取参数与检索旧单，所有定价公式和毛利计算全交确定性程序'],
        ['内部成本表与对客报价单混在同一模板', '业务员随手转发时极易把材料底价和毛利阈值误发给客户', '系统层面强制隔离内部测算视图与对客报价导出草稿，一键复制绝不带内部敏感数据'],
    ])
    m3_p6 = f'''<section class="step-body" id="lessons" role="tabpanel" aria-labelledby="step-lessons" tabindex="0" hidden><h2>经验教训：严守能力边界，做老师傅的「超级副驾」而非替代品</h2>
{m3_pits}
<div class="fde-deliv">
  <article class="fde-deliv-item"><span class="fde-deliv-no">切入原则</span><h3>销售端只讲一句话：帮你更快接订单</h3><p>不挑战老师傅的权威，而是帮他省去 80% 翻旧单、抄参数、排版报价单的杂活，老师傅反而最愿意配合沉淀经验。</p></article>
  <article class="fde-deliv-item"><span class="fde-deliv-no">落地节奏</span><h3>从单个主力系列切入，1–2 周见原型</h3><p>切忌一开始梳理全厂所有物料，拿一个高频系列跑通「询价 → 算价/查旧单 → 出草稿」闭环，老板立刻能看到回报。</p></article>
</div>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="workflow">← 工作流程</button><span></span></div></section>'''

    fde_page(
        'fde-manufacturing-smart-quoting',
        '制造业快速报价与历史报价检索助手',
        '标准选型用公式快算，非标估价秒找相似旧单',
        '把散落在复杂 Excel 里的选型定价规则与老估价员的历史非标报价统一沉淀：AI 提取杂乱询价参数并召回相似历史旧单与差异，确定性程序算清成本与毛利，快速生成对客报价草稿，降低对单一老师傅的依赖。',
        '制造企业如何结合确定性公式核价与历史非标报价相似件检索，在不盲目承诺纯图纸全自动算价的前提下，大幅提升报价响应速度并沉淀老师傅经验。',
        SIX_TABS,
        [m3_p1, m3_p2, m3_p3, m3_p4, m3_p5, m3_p6],
    )

    # ------------------------------------------------------------------
    # Mfg Case 04: Contract milestone collection & retention money radar
    # ------------------------------------------------------------------
    m4_p1 = '''<section class="step-body" id="profile" role="tabpanel" aria-labelledby="step-profile" tabindex="0"><h2>客户简介：按节点分期收款的设备制造与工程配套企业</h2>
<p class="step-desc">非标自动化设备、工业机械、模具与工程配套工厂，一份合同通常分预付款、发货款、验收款与质保金 3–4 个阶段收款。同时在手几百份合同，靠人工翻表盯回款极易漏催、错催。</p>
<div class="fde-kv">
  <div class="fde-kv-item"><div class="fde-kv-k">适用行业</div><div class="fde-kv-v">设备制造、自动化产线、模具、电力及工业工程配套企业</div></div>
  <div class="fde-kv-item"><div class="fde-kv-k">典型付款结构</div><div class="fde-kv-v">如「30% 预付款 → 40% 发货前 → 20% 验收后 30 天 → 10% 一年后质保金」，且每份合同及补充协议各有例外条款。</div></div>
  <div class="fde-kv-item"><div class="fde-kv-k">跨部门断层</div><div class="fde-kv-v">合同在销售手里、发货单在仓库、验收单在售后、到账流水在财务——谁都说不清今天到底哪几笔款已经达到收款条件。</div></div>
  <div class="fde-kv-item"><div class="fde-kv-k">现金流痛点</div><div class="fde-kv-v">验收完成了销售忘了催、漏开发票导致客户顺理成章拖着不付，更有大量一年期质保金到期半年无人记得，直接变成呆账。</div></div>
</div>
<div class="step-controls"><span></span><button type="button" class="btn btn-b" data-step="needs">下一项：客户诉求 →</button></div></section>'''

    m4_p2 = '''<section class="step-body" id="needs" role="tabpanel" aria-labelledby="step-needs" tabindex="0" hidden><h2>客户诉求：每天一眼看清哪些钱该收、为什么还没收到、该由谁去催</h2>
<div class="fde-quote">
  <span class="fde-quote-label">典型痛点</span>
  <p>「账上看着赚了钱，兜里却紧巴巴。有些客户早就验收了但没人去要，有些质保金过期一年早忘了，还有些款拖着其实是咱自己漏开了票。」</p>
  <small>回款慢往往不是全靠“凶一点去催”，而是先把每一笔款的触发条件、缺失凭证、到期日和责任人彻底理清。</small>
</div>
<h3>应收回款最常见的四大盲区</h3>
<div class="fde-cards3">
  <article class="fde-card"><span class="fde-card-tag">盲区 1</span><h3>分期条款与补充协议散乱</h3><p>几百份合同 PDF 和补充协议的付款比例、触发事件和到期天数各不相同，人工很难全量盯住。</p></article>
  <article class="fde-card"><span class="fde-card-tag">盲区 2</span><h3>分不清“该催”还是“缺证”</h3><p>没拿到签收单或漏开发票就盲目催款反而得罪客户；真正到期可催的款项又被埋没在总账里。</p></article>
  <article class="fde-card"><span class="fde-card-tag">盲区 3</span><h3>质保金跨年遗忘与逾期无排序</h3><p>跨年质保金换了跟进销售就彻底断档；逾期客户多时，财务与销售不知道每天该优先联系谁。</p></article>
</div>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="profile">← 客户简介</button><button type="button" class="btn btn-b" data-step="deliverables">下一项：交付物 →</button></div></section>'''

    m4_div = table(['AI 与程序负责', '财务、销售与老板负责'], [
        ['AI 解析合同扫描件与补充协议，自动拆解各期收款比例、金额、触发条件与质保到期日', '复核特殊或有歧义的付款条款，确认口径无误后入库'],
        ['对齐发货单、验收单、开票记录与收款台账，自动归类：到期可催 / 缺凭证 / 未到期 / 已逾期 / 争议中', '针对「缺验收单/漏开票」内部补齐动作，针对争议款人工介入沟通'],
        ['按金额、逾期天数与上次承诺付款日生成每日催款优先级清单及温和/正式沟通草稿', '审核并决定是否发出催款信息，记录客户新承诺日；系统不自动群发催债'],
    ])
    m4_p3 = f'''<section class="step-body" id="deliverables" role="tabpanel" aria-labelledby="step-deliverables" tabindex="0" hidden><h2>交付物：不碰财务记账系统的「合同回款与质保金雷达」</h2>
<p class="step-desc">无需对接老财务软件自动记账，只需上传合同、凭证与导出的收款台账，每天给老板、财务和销售一份清晰的应收行动清单：</p>
<div class="fde-deliv">
  <article class="fde-deliv-item"><span class="fde-deliv-no">交付物 01</span><h3>合同与补充协议条款自动拆解</h3><p>从 PDF、扫描件与补充协议中抽取预付款、发货款、验收款、质保金的金额、触发条件与原合同页码依据。</p></article>
  <article class="fde-deliv-item"><span class="fde-deliv-no">交付物 02</span><h3>四态分离的应收证据对齐台账</h3><p>关联发货单、验收单、开票与收款记录，把「已到期可催」「缺验收/漏开票」「已到账待核销」「争议暂停」彻底分开。</p></article>
  <article class="fde-deliv-item"><span class="fde-deliv-no">交付物 03</span><h3>质保金到期预警与每日催收优先级</h3><p>提前 30/15/7 天预警即将到期的质保金与节点款，按金额、逾期天数与失信次数自动排出每日优先跟进顺序。</p></article>
  <article class="fde-deliv-item"><span class="fde-deliv-no">交付物 04</span><h3>分场景催款与对账沟通草稿</h3><p>结合历史沟通记录、合同条款与欠款明细，自动生成微信或邮件提醒草稿，交由对应销售审核后发送。</p></article>
</div>
<h3>人机分工边界</h3>
{m4_div}
<div class="step-controls"><button type="button" class="btn btn-o" data-step="needs">← 客户诉求</button><button type="button" class="btn btn-b" data-step="results">下一项：产出成果 →</button></div></section>'''

    m4_p4 = '''<section class="step-body" id="results" role="tabpanel" aria-labelledby="step-results" tabindex="0" hidden><h2>产出成果与验收口径：直连企业现金流，老板最易算清回报</h2>
<div class="fde-metrics">
  <div class="fde-metric"><div class="fde-metric-val">全量盯紧</div><div class="fde-metric-label">预付 / 发货 / 验收 / 质保金</div><div class="fde-metric-sub">跨年质保金与验收尾款到期自动浮出水面，告别遗忘</div></div>
  <div class="fde-metric"><div class="fde-metric-val">四态隔离</div><div class="fde-metric-label">避免缺证误催与已付重催</div><div class="fde-metric-sub">先把缺验收单、漏开票和争议款单独分流，催得准且不伤客情</div></div>
  <div class="fde-metric"><div class="fde-metric-val">零侵入</div><div class="fde-metric-label">导入台账与合同即可启动</div><div class="fde-metric-sub">不改现有财务记账系统，追回一两笔遗忘尾款即覆盖投入</div></div>
</div>
<h3>老板最看重的三大变化</h3>
<div class="fde-cards3">
  <article class="fde-card"><span class="fde-card-tag">找漏款</span><h3>把睡在合同里的尾款与质保金挖出来</h3><p>上线前先扫一遍近 2–3 年未结清合同，往往当场就能盘出被遗忘的到期质保金和验收款。</p></article>
  <article class="fde-card"><span class="fde-card-tag">促协同</span><h3>卡在哪个部门一眼透明</h3><p>是售后没拿回验收单、财务漏开发票，还是销售忘了跟进，责任人与下一步动作清清楚楚。</p></article>
  <article class="fde-card"><span class="fde-card-tag">可衡量</span><h3>收益直接用追回与提前回款衡量</h3><p>不讲抽象效率，直接对照回款周期缩短、逾期跟进覆盖率提升及实际追回的尾款金额算账。</p></article>
</div>
<p class="case-note neutral">验收方式：请财务提供一批已结清历史合同回放过去某一时点，核对应收余额、到期日准确度及「误催笔数」（绝不能把未到期、缺凭证或已到账款项标成逾期）。</p>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="deliverables">← 交付物</button><button type="button" class="btn btn-b" data-step="workflow">下一项：工作流程 →</button></div></section>'''

    m4_p5 = '''<section class="step-body" id="workflow" role="tabpanel" aria-labelledby="step-workflow" tabindex="0" hidden><h2>工作流程：从抽查 10 份典型合同开始，四步建立回款雷达</h2>
<div class="fde-flow">
  <article class="fde-stage">
    <span class="fde-stage-badge">阶段 1<br>看卡点款</span>
    <div class="fde-stage-body">
      <h3>拿一份分期合同、验收单和收款台账，复盘上一笔为什么没收到</h3>
      <p>弄清厂里最常卡在缺凭证、漏开票、已逾期还是已到账待认领，把真实卡点写成状态机规则。</p>
      <div class="fde-stage-out">本阶段产出：企业专属分期回款状态定义与凭证清单</div>
    </div>
  </article>
  <article class="fde-stage">
    <span class="fde-stage-badge">阶段 2<br>历史回放</span>
    <div class="fde-stage-body">
      <h3>导入 20–50 份合同（含补充协议与变更）做条款拆解与回放测试</h3>
      <p>请财务核对系统算出的到期日与应收金额，重点排查特殊补充条款和质保起算日是否准确。</p>
      <div class="fde-stage-out">本阶段产出：经财务签认的条款抽取准确度与零误催校验</div>
    </div>
  </article>
  <article class="fde-stage">
    <span class="fde-stage-badge">阶段 3<br>存量扫雷</span>
    <div class="fde-stage-body">
      <h3>全量导入在手未结清合同，输出第一份「漏款与到期雷达」</h3>
      <p>优先标出已过质保期未收款、已验收超期未催、以及缺开票/缺验收单的阻塞项，先帮老板看到真金白银的价值。</p>
      <div class="fde-stage-out">本阶段产出：首份全厂应收与质保金存量排查清单</div>
    </div>
  </article>
  <article class="fde-stage">
    <span class="fde-stage-badge">阶段 4<br>日常运转</span>
    <div class="fde-stage-body">
      <h3>每周导入最新收款与验收台账，自动推送提醒与跟进草稿</h3>
      <p>新签合同随签随传，财务与销售按统一看板推进回款；有需求时再叠加银行流水与发票自动匹配认款模块。</p>
      <div class="fde-stage-out">本阶段产出：常态化运行的应收回款与质保金跟踪机制</div>
    </div>
  </article>
</div>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="results">← 产出成果</button><button type="button" class="btn btn-b" data-step="lessons">下一项：经验教训 →</button></div></section>'''

    m4_pits = table(['容易踩的坑', '为什么会翻车', '正确做法'], [
        ['系统自动给客户群发催款消息', '一旦客户已经打款未核销、或设备正在售后争议中，自动催款会严重损害大客户关系', '系统只生成优先级清单与沟通草稿，所有对外催款一律由销售或财务确认后发出'],
        ['只读主合同、漏看补充协议和验收延期单', '设备类项目常有变更单和延期验收，按主合同日期死算会产生大量误报', '按项目/合同号归档主合同、补充协议与验收凭证，以最新生效凭证动态重算起算日'],
        ['把「已到账未认领」当成逾期去催', '客户合并打款或第三方代付时，若未先核对收款台账，误催会让财务和销售极其尴尬', '把「已到账待核销」单独列出提醒财务先认款，绝不混入逾期催收名单'],
    ])
    m4_p6 = f'''<section class="step-body" id="lessons" role="tabpanel" aria-labelledby="step-lessons" tabindex="0" hidden><h2>经验教训：不自动群发催债，先把「该催」和「缺证」分清</h2>
{m4_pits}
<div class="fde-deliv">
  <article class="fde-deliv-item"><span class="fde-deliv-no">切入原则</span><h3>回款端只讲一句话：帮你更早把钱收回来</h3><p>直接挂钩现金流与坏账风险，老板最容易拍板立项，也是最适合与客户探讨“先诊断、看存量漏款”的敲门砖场景。</p></article>
  <article class="fde-deliv-item"><span class="fde-deliv-no">自然延伸</span><h3>高频出货工厂可再接「银行流水认款核销」</h3><p>对于每月大量小额打款、合并付款的制造厂，可在回款雷达上顺势叠加脱敏银行流水与未结发票的自动匹配建议模块。</p></article>
</div>
<div class="step-controls"><button type="button" class="btn btn-o" data-step="workflow">← 工作流程</button><span></span></div></section>'''

    fde_page(
        'fde-contract-collection-radar',
        '制造业合同分期回款与质保金雷达',
        '把预付、发货、验收与质保金盯紧，不再漏催一笔钱',
        '针对设备与项目制工厂几百份分期合同难追踪、验收款漏催与质保金遗忘的痛点，不改财务记账系统，通过合同条款拆解、凭证对齐与逾期优先级预警，每天告诉老板和财务今天该收哪笔钱、缺什么凭证、该怎么催。',
        '制造企业如何不改财务系统，通过 AI 拆解合同分期付款条款并对齐发货验收与收款台账，精准预警到期款项与质保金、区分缺证与逾期并生成跟进草稿。',
        SIX_TABS,
        [m4_p1, m4_p2, m4_p3, m4_p4, m4_p5, m4_p6],
    )
