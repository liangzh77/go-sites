# Poster Studio 详情页重设计稿
` /ai-demo/production/poster-studio/ ` · 交付：布局规范 + Design Tokens + 热点坐标 + 交互状态 + 可落地 HTML/CSS/JS

---

## 0. 交付文件清单

| 文件 | 作用 | 依赖 |
|---|---|---|
| `index.html` | 页面结构（含契约要求的 header / CTA / poster.jpg / tikzposter 关键词） | `../../app.css`、`../../case-nav.css` |
| `poster.css` | 全部视觉与动效（零外链字体、零 CDN） | 无 |
| `poster.js` | 热点解剖 + 参数模拟器逻辑（原生 ES2017，零依赖） | 无 |

页面末尾内联一行访问统计：`navigator.sendBeacon('../../api/visit', location.pathname)`。

---

## 1. 信息架构与页面流

```
┌ header.nav.case-nav（契约原样保留，链接无 target="_blank"）
│
├ §1 HERO · 价值速读区（5 秒看懂）
│    大标题 / 短句副文 / 3 枚彩色关键词胶囊 / 四步流光流水线 / 主 CTA
│
├ §2 ANATOMY · 样张交互式热点解剖镜（亮点 A）
│    左：poster.jpg 大画框 + 5 脉冲热点 + 聚光框
│    右：解剖解说卡（随热点丝滑切换）
│    下：5 枚解剖导航胶囊（与热点联动）
│
├ §3 SANDBOX · 实时可玩版式模拟器（亮点 B）
│    左：5 组可点参数胶囊（引擎/画幅/分栏/主题/语言）
│    右：动态版式预览画板 + 规格摘要 + 带参 CTA
│
├ §4 CREDITS · 积分仪表卡 ×3
│
├ §5 FINAL CTA · 打开在线工作台
│
└ footer（站点常规）
```

扫读节奏：**「一句话价值 → 流水线 → 看得见摸得着 → 玩得起来 → 多少钱 → 走」**，每屏都有一个大字号锚点标题 + 一个彩色视觉焦点，杜绝同色文字墙。

---

## 2. Design Tokens（写入 `poster.css`）

```css
:root{
  /* —— 与全站衔接 —— */
  --paper:#fcfbf8;  --ink:#1c1c1c;  --line:#e8e6e1;
  --ink-soft:#5b5b56; --card:#ffffff;

  /* —— Poster Studio 学术色谱 —— */
  --navy:#0f3460;      /* 学术深海蓝：主品牌色 */
  --navy-deep:#0a2547;
  --teal:#0f8b8d;      /* 松石青：流水线/成功态 */
  --wine:#8a2444;      /* 学院酒红：指标/强调 */
  --amber:#e9a13b;     /* 暖琥珀：热点/高光/CTA 辅色 */
  --navy-08:rgba(15,52,96,.08);
  --amber-16:rgba(233,161,59,.16);

  /* —— 语义 —— */
  --radius-s:10px; --radius-m:16px; --radius-l:22px;
  --shadow-card:0 1px 2px rgba(15,52,96,.05),0 10px 30px -12px rgba(15,52,96,.16);
  --shadow-pop:0 18px 50px -14px rgba(15,52,96,.35);

  /* —— 动效曲线 —— */
  --spring:cubic-bezier(.34,1.42,.48,1);   /* 轻回弹，用于画板重排/聚光 */
  --ease:cubic-bezier(.33,.1,.2,1);        /* 常规过渡 */
  --dur-s:.22s; --dur-m:.45s; --dur-l:.7s;

  /* —— 字体栈（系统栈，无外链字体） —— */
  --f-display:"Georgia","Songti SC","Noto Serif SC",serif;
  --f-body:-apple-system,"PingFang SC","Microsoft YaHei",sans-serif;
  --f-mono:"SF Mono","Cascadia Code",Consolas,monospace;
}
```

配色纪律：**navy 做骨架、teal 做流程、wine 做数据、amber 只做「可交互」的信号色**（热点、悬停高亮、CTA 高光），一页内琥珀出现次数克制在 10 处以内。

---

## 3. 分区设计

### §1 HERO · 价值速读

```
┌──────────────────────────────────────────────────────────┐
│  [面包屑小标：制作 / 学术研究海报]                          │
│                                                          │
│  把 arXiv 论文，一键排成                                   │ ← 衬线大字 clamp(34px,5.4vw,58px)
│  能上墙的 A0 学术海报。                                    │   第二句中「A0 学术海报」navy + 下划琥珀粗线
│                                                          │
│  短句副文（两行，每行 ≤ 24 字）：                           │
│  丢进论文 PDF 或 arXiv 编号，自动抽图抽公式，               │
│  Tectonic 云端编译，自检齐平后交付。                        │
│                                                          │
│  [💊arXiv 源码直取] [💊印刷级单页 PDF] [💊Overleaf 可编辑 LaTeX] │ ← 三色胶囊
│                                                          │
│  ┌─①arXiv/PDF 输入─┐⇢┌─②提取原图与公式─┐⇢┌─③Tectonic 编译─┐⇢┌─④视觉自检齐平交付─┐
│                                                          │
│  [ 打开 Poster Studio ↗ ]   10 积分/张 · 失败全退          │ ← 主 CTA(navy 实心) + 次级说明
└──────────────────────────────────────────────────────────┘
```

- **关键词胶囊**：三枚分别使用 teal / navy / wine 描边浅底胶囊，hover 时上浮 2px + 色底翻转；文字带 `mono` 关键词（如 `tikzposter` 出现在 §3，此处不重复堆砌）。
- **流光流水线**：四个节点卡片 + 连接段。连接段用 `repeating-linear-gradient` 斜纹做 `background-position` 无限滚动（输送带效果），其上有一颗琥珀小圆点从节点 ① 流到 ④（3.6s 循环，各段延迟 0.9s）。节点为白卡 + navy 序号章 + 12px 说明。`prefers-reduced-motion` 下退化为静态实线。
- **禁止**：超过两行的同色正文段落。副文每行独立成行，行高 1.9。

### §2 ANATOMY · 交互式热点解剖镜

**布局（桌面 ≥1024px）**：左 62% 海报画框 / 右 38% 解说卡，画框下方一排 5 枚编号解剖胶囊。移动端纵向堆叠。

**画框**：`poster.jpg`（1400×990）置于带纸张厚度的白色画框内（内 padding 10px、双阴影模拟装裱），`border-radius:var(--radius-m)`。

**热点坐标表**（相对图片百分比，含聚光框矩形）：

| # | 名称 | 热点锚点 (left, top) | 聚光框 (x, y, w, h) | 解说要点 |
|---|---|---|---|---|
| ① | 通栏标题与 NeurIPS 徽章 | 50%, 7.5% | 4%, 2.5%, 92%, 11% | 三栏共享通栏头；标题 72pt 衬线 + 作者单位灰阶；右上角会议徽章用琥珀描边锚定视觉入口 |
| ② | 左栏 · SOTA 指标卡与注意力公式 | 15%, 33% | 4%, 18%, 28%, 34% | 3 枚高亮指标卡用 wine 大数字 + 白底圆角卡从栏内「浮」出；Scaled Dot-Product Attention 原图公式矢量级还原 |
| ③ | 中栏 · Transformer 架构原图与 O(1) 复杂度表 | 50%, 42% | 34%, 22%, 32%, 36% | 论文 Figure 1 原图直取不截图不压缩；复杂度对比表用斑马纹 + navy 表头保持 A0 远距离可读 |
| ④ | 右栏 · WMT14 翻译对比表与长距依赖矢量图 | 83%, 45% | 66%, 28%, 30%, 34% | BLEU 双行对比表 teal 高亮最优值；注意力连线矢量图 300dpi 印刷清晰 |
| ⑤ | 右下角二维码与三栏底边齐平基准线 | 88.5%, 89% | 80%, 84%, 16%, 13% | arXiv 回源二维码保证扫码可跳；三栏底边误差 <2mm 视觉自检后交付 |

> 坐标以实际样张微调；原则是锚点落在该区块的视觉重心上，聚光框包住完整栏目块。

**交互状态机**（热点与胶囊共享同一 `activeId`）：

| 状态 | 热点 | 聚光框 | 解说卡 |
|---|---|---|---|
| 默认 | 琥珀实心圆 + 白色编号，外圈双层脉冲呼吸（2.4s，交错 0.4s 延迟） | 隐藏 | 展示 ① 或最近选中项，带「点击海报上的热点 ↓」引导 |
| hover / focus | 放大 1.15×，脉冲暂停，出现 24px 提示标签（热点名称） | 淡入预览（40% 透明度遮罩） | 不切换（避免抖动） |
| active（点击后） | 变为 navy 实心 + 白色对勾，不再脉冲 | `box-shadow:0 0 0 9999px rgba(10,37,71,.5)` 压暗其余区域 + 琥珀描边框，弹簧动画滑入 | 卡内容交叉淡化切换（旧 fade-out 150ms → 新 slide-up 250ms） |

- 点击空白处或再次点击同热点 → 解除聚光。
- 解剖胶囊与热点双向同步高亮，便于移动端精准选择。

### §3 SANDBOX · 实时可玩版式模拟器

**布局**：左 380px 参数面板 / 右弹性预览画板（移动端上下堆叠，预览置顶）。

**左侧参数组**（5 组，每组标题为 11px 大写 letter-spacing 小标）：

1. **排版引擎**：`tikzposter 圆角卡片` / `beamerposter 经典色带`
2. **画幅方向**：`A0 横版` / `A0 竖版` / `48×36″ 北美横版`
3. **分栏数**：`2 栏` / `3 栏` / `4 栏`
4. **主题配色**：带 12px 色点的 `学术深蓝 ●` / `松石青绿 ●` / `学院酒红 ●` / `极简碳灰 ●`
5. **海报语言**：`简体中文` / `English`

胶囊交互：hover 上浮、active 为 navy 实心白字 + 弹簧缩放 1→1.06→1；同组排他（`role="radiogroup"` + `role="radio"`）。

**右侧预览画板**：一张等比缩小的「迷你海报」——

- **画幅**：容器 `aspect-ratio` 随选项过渡（1189/841 ↔ 841/1189 ↔ 4/3），外层同时加一个 400ms 的翻转缩放微动画提示「换了画幅」。
- **模块重排**：栏内卡片为 `position:absolute` + 百分比定位，JS 重算布局后靠 CSS `transition: all .55s var(--spring)` 弹性滑动到新位置——**不换 DOM，只换坐标**，2↔3↔4 栏切换有明确的空间连续感。
- **引擎差异**：`tikzposter` = 大圆角卡片 + 栏间留白；`beamerposter` = 直角 + 每栏顶部 6px 主题色带。切换时圆角/色带同样过渡。
- **主题**：画板自身的 CSS 变量切换，所有卡片背景/表头/色点平滑变色。
- **语言**：示例标题（`注意力机制：架构与实验` ↔ `Attention: Architecture & Experiments`）交叉淡化。
- **规格摘要条**：画板下方 mono 字体一行实时拼接，如 `tikzposter · A0 横版 · 3 栏 · 学术深蓝 · 简体中文`，每次变化短暂琥珀闪烁一次。
- **CTA**：`带着这套参数打开 Poster Studio ↗`（navy 实心 + hover 琥珀扫光），href 携带查询串：
  `https://liangz77.cn/poster-studio/?engine=tikzposter&format=a0-landscape&cols=3&theme=navy&lang=zh`

### §4 CREDITS · 积分仪表卡

三列大数字卡（移动端纵向），每张卡 = 超大数字（56px，navy/wine/teal 各一色）+ 单位小标 + 一句规则：

```
┌─────────────┐ ┌─────────────┐ ┌─────────────────────┐
│ 20 分        │ │ +20 分       │ │ 10 积分 / 张          │
│ 免登录即赠    │ │ 邮箱注册再赠  │ │ 失败或取消 100% 自动退回│
│ 进来就能试    │ │ 一杯咖啡都不到 │ │ 无付费套路 · 无隐藏扣费 │
└─────────────┘ └─────────────┘ └─────────────────────┘
```

第三张卡的「100% 自动退回」用 teal 对勾徽章强调，这是信任关键词。

### §5 FINAL CTA

navy 深底横幅（从暖白纸面唯一一次大反色），白色衬线标题「下一面会议墙，挂上你的工作。」+ 琥珀实心大按钮 `打开在线工作台 ↗`（`target="_blank" rel="noopener"`）+ 副行 mono 小字 `https://liangz77.cn/poster-studio/`。

---

## 4. 完整 HTML（`index.html`）

```html
<!DOCTYPE html>
<html lang="zh-CN">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>Poster Studio · 学术研究海报 — AI Demo · 制作</title>
<meta name="description" content="把 arXiv 论文一键排成印刷级 A0 学术海报：自动提取原图公式，Tectonic 编译 LaTeX（tikzposter/beamerposter），Overleaf 可编辑，视觉自检齐平交付。">
<link rel="stylesheet" href="../../app.css">
<link rel="stylesheet" href="../../case-nav.css">
<link rel="stylesheet" href="poster.css">
</head>
<body>

<!-- 契约：导航原样保留，header 内链接无 target="_blank" -->
<header class="nav case-nav"><a class="brand" href="../../#production"><img class="brandmark" src="../../logo.svg" width="26" height="26" alt="">AI Demo · 制作</a><a class="case-return" href="../../#production">← 全部案例</a></header>

<main id="main">

  <!-- ============ §1 HERO ============ -->
  <section class="hero wrap">
    <p class="crumb">制作 / 学术研究海报</p>
    <h1 class="hero-title">把 arXiv 论文，一键排成<br>能上墙的 <em>A0 学术海报</em>。</h1>
    <p class="hero-sub">丢进论文 PDF 或 arXiv 编号，自动抽图抽公式。<br>Tectonic 云端编译 LaTeX，自检齐平后交付。</p>

    <ul class="hero-pills" aria-label="核心能力">
      <li class="pill pill--teal"><code>arXiv</code> 源码直取</li>
      <li class="pill pill--navy">印刷级单页 PDF</li>
      <li class="pill pill--wine">Overleaf 可编辑 LaTeX 源码</li>
    </ul>

    <ol class="pipeline" aria-label="生成流水线">
      <li class="pipe-node"><b>①</b><span>arXiv / PDF 输入</span></li>
      <li class="pipe-link" aria-hidden="true"><i></i></li>
      <li class="pipe-node"><b>②</b><span>提取原图与公式</span></li>
      <li class="pipe-link" aria-hidden="true"><i></i></li>
      <li class="pipe-node"><b>③</b><span>Tectonic 编译</span></li>
      <li class="pipe-link" aria-hidden="true"><i></i></li>
      <li class="pipe-node"><b>④</b><span>视觉自检齐平交付</span></li>
    </ol>

    <div class="hero-cta">
      <a class="btn btn--primary" href="https://liangz77.cn/poster-studio/" target="_blank" rel="noopener">打开 Poster Studio ↗</a>
      <span class="hero-note">10 积分/张 · 失败自动全退</span>
    </div>
  </section>

  <!-- ============ §2 ANATOMY ============ -->
  <section class="anatomy wrap" aria-labelledby="anatomy-h">
    <header class="sec-head">
      <p class="sec-kicker">亮点 A · 样张解剖</p>
      <h2 id="anatomy-h">一张真实海报的<em>五个排版心机</em></h2>
      <p class="sec-sub">点击海报上的琥珀热点，逐项拆解排版工艺。样张：<i>Attention Is All You Need</i> · A0 横版三栏 · 学术深蓝。</p>
    </header>

    <div class="anatomy-grid">
      <figure class="frame" id="posterFrame">
        <img src="poster.jpg" width="1400" height="990"
             alt="Attention Is All You Need 论文生成的 A0 横版三栏学术海报样张">
        <div class="spotlight" id="spotlight" hidden></div>
        <!-- 热点由 JS 按坐标表注入 <button class="hotspot"> -->
      </figure>

      <article class="anatomy-card" id="anatomyCard" aria-live="polite">
        <p class="anatomy-card__no" id="acNo">01</p>
        <h3 id="acTitle">通栏标题与 NeurIPS 徽章</h3>
        <p id="acBody">三栏共享通栏头：72pt 衬线大题 + 灰阶作者单位；右上角会议徽章以琥珀描边锚定第一视觉入口。</p>
        <ul class="anatomy-card__tags" id="acTags"></ul>
        <p class="anatomy-card__hint">👆 点击海报上的热点，或下方编号胶囊切换</p>
      </article>
    </div>

    <div class="anatomy-nav" id="anatomyNav" role="tablist" aria-label="解剖导航">
      <button role="tab" aria-selected="true"  data-spot="0">① 标题徽章</button>
      <button role="tab" aria-selected="false" data-spot="1">② 指标卡</button>
      <button role="tab" aria-selected="false" data-spot="2">③ 架构原图</button>
      <button role="tab" aria-selected="false" data-spot="3">④ 翻译对比表</button>
      <button role="tab" aria-selected="false" data-spot="4">⑤ 二维码基线</button>
    </div>
  </section>

  <!-- ============ §3 SANDBOX ============ -->
  <section class="sandbox wrap" aria-labelledby="sandbox-h">
    <header class="sec-head">
      <p class="sec-kicker">亮点 B · 参数试玩台</p>
      <h2 id="sandbox-h">动手配一套，<em>画板实时变给你看</em></h2>
      <p class="sec-sub">这里点的每一项，都会原样带进在线工作台。</p>
    </header>

    <div class="sandbox-grid">
      <div class="sim-controls">
        <fieldset class="sim-group" data-key="engine" role="radiogroup" aria-label="排版引擎">
          <legend>排版引擎</legend>
          <button role="radio" aria-checked="true"  data-val="tikz">tikzposter 圆角卡片</button>
          <button role="radio" aria-checked="false" data-val="beamer">beamerposter 经典色带</button>
        </fieldset>
        <fieldset class="sim-group" data-key="format" role="radiogroup" aria-label="画幅方向">
          <legend>画幅方向</legend>
          <button role="radio" aria-checked="true"  data-val="a0-l">A0 横版</button>
          <button role="radio" aria-checked="false" data-val="a0-p">A0 竖版</button>
          <button role="radio" aria-checked="false" data-val="na">48×36″ 北美横版</button>
        </fieldset>
        <fieldset class="sim-group" data-key="cols" role="radiogroup" aria-label="分栏数">
          <legend>分栏数</legend>
          <button role="radio" aria-checked="true"  data-val="3">3 栏</button>
          <button role="radio" aria-checked="false" data-val="2">2 栏</button>
          <button role="radio" aria-checked="false" data-val="4">4 栏</button>
        </fieldset>
        <fieldset class="sim-group sim-group--theme" data-key="theme" role="radiogroup" aria-label="主题配色">
          <legend>主题配色</legend>
          <button role="radio" aria-checked="true"  data-val="navy"><i style="--dot:#0f3460"></i>学术深蓝</button>
          <button role="radio" aria-checked="false" data-val="teal"><i style="--dot:#0f8b8d"></i>松石青绿</button>
          <button role="radio" aria-checked="false" data-val="wine"><i style="--dot:#8a2444"></i>学院酒红</button>
          <button role="radio" aria-checked="false" data-val="carbon"><i style="--dot:#3a4048"></i>极简碳灰</button>
        </fieldset>
        <fieldset class="sim-group" data-key="lang" role="radiogroup" aria-label="海报语言">
          <legend>海报语言</legend>
          <button role="radio" aria-checked="true"  data-val="zh">简体中文</button>
          <button role="radio" aria-checked="false" data-val="en">English</button>
        </fieldset>
      </div>

      <div class="sim-stage">
        <div class="board-wrap">
          <div class="board theme-navy engine-tikz" id="board" aria-hidden="true">
            <div class="board__head">
              <span class="board__title" id="boardTitle">注意力机制：架构与实验</span>
              <span class="board__badge">NeurIPS</span>
            </div>
            <div class="board__cols" id="boardCols"></div>
            <div class="board__baseline"></div>
          </div>
        </div>
        <p class="sim-summary" id="simSummary">tikzposter · A0 横版 · 3 栏 · 学术深蓝 · 简体中文</p>
        <a class="btn btn--primary btn--wide" id="simCta"
           href="https://liangz77.cn/poster-studio/" target="_blank" rel="noopener">
          带着这套参数打开 Poster Studio ↗</a>
      </div>
    </div>
  </section>

  <!-- ============ §4 CREDITS ============ -->
  <section class="credits wrap" aria-labelledby="credits-h">
    <h2 id="credits-h" class="visually-hidden">积分与使用规则</h2>
    <div class="credit-grid">
      <div class="credit credit--navy"><b>20<small> 分</small></b><span>免登录即赠</span><p>进来就能试，不用先注册。</p></div>
      <div class="credit credit--wine"><b>+20<small> 分</small></b><span>邮箱注册再赠</span><p>顺手领满 40 分体验额度。</p></div>
      <div class="credit credit--teal"><b>10<small> 积分/张</small></b><span>失败或取消 100% 自动退回 ✓</span><p>无付费套路，无隐藏扣费。</p></div>
    </div>
  </section>

  <!-- ============ §5 FINAL CTA ============ -->
  <section class="final">
    <div class="wrap final__inner">
      <h2>下一面会议墙，挂上你的工作。</h2>
      <a class="btn btn--amber" href="https://liangz77.cn/poster-studio/" target="_blank" rel="noopener">打开在线工作台 ↗</a>
      <p class="final__url"><code>https://liangz77.cn/poster-studio/</code></p>
    </div>
  </section>

</main>

<script src="poster.js" defer></script>
<script>navigator.sendBeacon('../../api/visit', location.pathname)</script>
</body>
</html>
```

---

## 5. `poster.css` 核心样式

```css
/* ========== 基础 ========== */
.poster-body-fix, body{background:var(--paper);color:var(--ink);font-family:var(--f-body)}
.wrap{max-width:1120px;margin:0 auto;padding:0 24px}
.visually-hidden{position:absolute;width:1px;height:1px;overflow:hidden;clip:rect(0 0 0 0)}
section{margin:88px 0}
.sec-head{max-width:640px;margin-bottom:36px}
.sec-kicker{font:600 11px/1 var(--f-mono);letter-spacing:.18em;text-transform:uppercase;color:var(--teal);margin:0 0 10px}
.sec-head h2{font:700 clamp(26px,3.6vw,38px)/1.25 var(--f-display);margin:0 0 12px}
.sec-head h2 em{font-style:normal;color:var(--navy);box-shadow:inset 0 -0.34em var(--amber-16)}
.sec-sub{color:var(--ink-soft);font-size:15px;line-height:1.9;margin:0}

/* ========== 按钮 ========== */
.btn{display:inline-flex;align-items:center;gap:8px;padding:14px 26px;border-radius:999px;
  font:600 15px/1 var(--f-body);text-decoration:none;transition:transform var(--dur-s) var(--spring),box-shadow var(--dur-s)}
.btn--primary{background:var(--navy);color:#fff;box-shadow:0 8px 22px -8px rgba(15,52,96,.5)}
.btn--amber{background:var(--amber);color:#231703;box-shadow:0 8px 22px -8px rgba(233,161,59,.55)}
.btn:hover{transform:translateY(-2px)}
.btn:focus-visible{outline:3px solid var(--amber);outline-offset:3px}
.btn--wide{justify-content:center;width:100%}

/* ========== HERO ========== */
.hero{padding-top:72px;text-align:left}
.crumb{font:600 12px/1 var(--f-mono);letter-spacing:.14em;color:var(--teal);margin:0 0 18px}
.hero-title{font:700 clamp(34px,5.4vw,58px)/1.18 var(--f-display);margin:0 0 22px;letter-spacing:.01em}
.hero-title em{font-style:normal;color:var(--navy);box-shadow:inset 0 -0.18em var(--amber-16)}
.hero-sub{font-size:17px;line-height:1.9;color:var(--ink-soft);margin:0 0 26px}
.hero-pills{display:flex;flex-wrap:wrap;gap:12px;list-style:none;padding:0;margin:0 0 44px}
.pill{padding:10px 18px;border-radius:999px;font-size:14px;font-weight:600;border:1.5px solid;background:#fff;
  transition:transform var(--dur-s) var(--spring),background var(--dur-s),color var(--dur-s)}
.pill code{font-family:var(--f-mono)}
.pill--teal{border-color:var(--teal);color:var(--teal)}
.pill--navy{border-color:var(--navy);color:var(--navy)}
.pill--wine{border-color:var(--wine);color:var(--wine)}
.pill:hover{transform:translateY(-2px)}
.pill--teal:hover{background:var(--teal);color:#fff}
.pill--navy:hover{background:var(--navy);color:#fff}
.pill--wine:hover{background:var(--wine);color:#fff}

/* —— 流光流水线 —— */
.pipeline{display:flex;align-items:stretch;gap:0;list-style:none;padding:0;margin:0 0 44px;flex-wrap:nowrap}
.pipe-node{flex:0 0 auto;display:flex;flex-direction:column;gap:8px;background:#fff;border:1px solid var(--line);
  border-radius:var(--radius-m);padding:16px 18px;min-width:150px;box-shadow:var(--shadow-card)}
.pipe-node b{font:700 13px/1 var(--f-mono);color:var(--navy)}
.pipe-node span{font-size:13.5px;font-weight:600}
.pipe-link{flex:1 1 28px;position:relative;align-self:center;height:3px;min-width:28px;border-radius:2px;overflow:hidden;
  background:repeating-linear-gradient(-45deg,var(--teal) 0 8px,transparent 8px 16px);
  background-size:23px 100%;opacity:.55;animation:belt 1.1s linear infinite}
.pipe-link i{position:absolute;top:50%;left:0;width:9px;height:9px;margin:-4.5px 0 0;border-radius:50%;
  background:var(--amber);box-shadow:0 0 10px var(--amber);animation:travel 3.6s var(--ease) infinite}
.pipe-link:nth-of-type(2) i{animation-delay:.9s}
.pipe-link:nth-of-type(4) i{animation-delay:1.8s}
.pipe-link:nth-of-type(6) i{animation-delay:2.7s}
@keyframes belt{to{background-position:23px 0}}
@keyframes travel{0%{left:-4%;opacity:0}12%{opacity:1}88%{opacity:1}100%{left:102%;opacity:0}}
.hero-cta{display:flex;align-items:center;gap:18px;flex-wrap:wrap}
.hero-note{font:500 13px/1.6 var(--f-mono);color:var(--ink-soft)}

/* ========== ANATOMY ========== */
.anatomy-grid{display:grid;grid-template-columns:1.65fr 1fr;gap:32px;align-items:start}
.frame{position:relative;margin:0;background:#fff;padding:10px;border-radius:var(--radius-m);
  border:1px solid var(--line);box-shadow:var(--shadow-card),inset 0 0 0 1px #fff}
.frame img{display:block;width:100%;height:auto;border-radius:8px}
/* 聚光框：9999px 阴影压暗其余区域 */
.spotlight{position:absolute;border:2px solid var(--amber);border-radius:8px;pointer-events:none;z-index:2;
  box-shadow:0 0 0 9999px rgba(10,37,71,.5),0 0 0 5px rgba(233,161,59,.25);
  transition:left var(--dur-m) var(--spring),top var(--dur-m) var(--spring),
             width var(--dur-m) var(--spring),height var(--dur-m) var(--spring),opacity .25s}
.hotspot{position:absolute;z-index:3;width:34px;height:34px;margin:-17px 0 0 -17px;border-radius:50%;
  border:2px solid #fff;background:var(--amber);color:#231703;font:700 14px/32px var(--f-mono);
  text-align:center;cursor:pointer;transition:transform var(--dur-s) var(--spring),background var(--dur-s)}
.hotspot::before,.hotspot::after{content:"";position:absolute;inset:-2px;border-radius:50%;
  border:2px solid var(--amber);animation:pulse 2.4s ease-out infinite}
.hotspot::after{animation-delay:1.2s}
.hotspot:hover,.hotspot:focus-visible{transform:scale(1.15);z-index:4}
.hotspot:hover::before,.hotspot:hover::after,
.hotspot:focus-visible::before,.hotspot:focus-visible::after{animation-play-state:paused;opacity:0}
.hotspot:focus-visible{outline:3px solid var(--navy);outline-offset:3px}
.hotspot.is-active{background:var(--navy);color:#fff}
.hotspot.is-active::before,.hotspot.is-active::after{animation:none;opacity:0}
@keyframes pulse{0%{transform:scale(1);opacity:.8}70%{transform:scale(2.1);opacity:0}100%{opacity:0}}
/* hover 提示标签 */
.hotspot .tip{position:absolute;bottom:calc(100% + 10px);left:50%;transform:translateX(-50%) translateY(4px);
  white-space:nowrap;background:var(--navy);color:#fff;font:600 12px/1 var(--f-body);
  padding:7px 11px;border-radius:8px;opacity:0;pointer-events:none;transition:.2s}
.hotspot:hover .tip,.hotspot:focus-visible .tip{opacity:1;transform:translateX(-50%) translateY(0)}

.anatomy-card{position:sticky;top:84px;background:#fff;border:1px solid var(--line);
  border-radius:var(--radius-l);padding:30px;box-shadow:var(--shadow-card)}
.anatomy-card__no{font:700 44px/1 var(--f-display);color:var(--amber);margin:0 0 6px}
.anatomy-card h3{font:700 20px/1.4 var(--f-body);margin:0 0 12px;color:var(--navy)}
.anatomy-card p{font-size:14.5px;line-height:1.95;color:var(--ink-soft);margin:0}
.anatomy-card__tags{display:flex;flex-wrap:wrap;gap:8px;list-style:none;padding:0;margin:18px 0 0}
.anatomy-card__tags li{font:600 12px/1 var(--f-mono);color:var(--teal);background:rgba(15,139,141,.09);
  padding:7px 11px;border-radius:999px}
.anatomy-card__hint{margin-top:22px;font-size:12.5px;color:#a3a29b}
.anatomy-card.is-switching{animation:cardIn .3s var(--ease)}
@keyframes cardIn{from{opacity:0;transform:translateY(10px)}to{opacity:1;transform:none}}

.anatomy-nav{display:flex;flex-wrap:wrap;gap:10px;margin-top:22px}
.anatomy-nav button{padding:10px 16px;border-radius:999px;border:1.5px solid var(--line);background:#fff;
  font:600 13px/1 var(--f-body);color:var(--ink-soft);cursor:pointer;transition:.2s var(--spring)}
.anatomy-nav button:hover{transform:translateY(-2px);border-color:var(--amber)}
.anatomy-nav button[aria-selected="true"]{background:var(--navy);border-color:var(--navy);color:#fff}
.anatomy-nav button:focus-visible{outline:3px solid var(--amber);outline-offset:2px}

/* ========== SANDBOX ========== */
.sandbox-grid{display:grid;grid-template-columns:380px 1fr;gap:36px;align-items:start}
.sim-controls{display:flex;flex-direction:column;gap:22px}
.sim-group{border:0;padding:0;margin:0;display:flex;flex-wrap:wrap;gap:10px}
.sim-group legend{font:700 11px/1 var(--f-mono);letter-spacing:.16em;text-transform:uppercase;
  color:#8b8a83;margin-bottom:10px;padding:0}
.sim-group button{display:inline-flex;align-items:center;gap:8px;padding:10px 16px;border-radius:12px;
  border:1.5px solid var(--line);background:#fff;font:600 13.5px/1 var(--f-body);color:var(--ink);
  cursor:pointer;transition:transform var(--dur-s) var(--spring),background var(--dur-s),
  border-color var(--dur-s),color var(--dur-s)}
.sim-group button:hover{transform:translateY(-2px);border-color:var(--navy)}
.sim-group button[aria-checked="true"]{background:var(--navy);border-color:var(--navy);color:#fff;
  animation:pop .35s var(--spring)}
.sim-group button:focus-visible{outline:3px solid var(--amber);outline-offset:2px}
.sim-group--theme i{width:12px;height:12px;border-radius:50%;background:var(--dot);
  box-shadow:0 0 0 2px #fff,0 0 0 3.5px var(--dot)}
@keyframes pop{0%{transform:scale(1)}55%{transform:scale(1.07)}100%{transform:scale(1)}}

/* —— 预览画板 —— */
.board-wrap{display:flex;justify-content:center;background:
  radial-gradient(circle at 30% 20%,rgba(15,52,96,.05),transparent 60%);border-radius:var(--radius-l)}
.board{--b-primary:#0f3460;--b-accent:#2f6fb2;--b-card:#fff;--b-bg:#f2f6fb;--b-ink:#22303f;
  position:relative;width:min(100%,560px);aspect-ratio:1189/841;background:var(--b-bg);
  border:1px solid var(--line);border-radius:var(--radius-m);box-shadow:var(--shadow-pop);
  overflow:hidden;transition:aspect-ratio .5s var(--ease),background .4s}
.board.theme-teal  {--b-primary:#0f8b8d;--b-accent:#35b6b2;--b-bg:#f0f8f7}
.board.theme-wine  {--b-primary:#8a2444;--b-accent:#b04a6a;--b-bg:#faf3f5}
.board.theme-carbon{--b-primary:#3a4048;--b-accent:#6b7480;--b-bg:#f4f4f5}
.board__head{position:absolute;left:4%;right:4%;top:3%;height:13%;display:flex;align-items:center;gap:10px;
  background:var(--b-primary);color:#fff;border-radius:8px;padding:0 3%;
  transition:background .4s,border-radius .4s}
.board__title{font:700 clamp(11px,1.6vw,15px)/1.2 var(--f-display);flex:1;transition:opacity .2s}
.board__title.is-fade{opacity:0}
.board__badge{font:600 9px/1 var(--f-mono);border:1.5px solid var(--amber);color:var(--amber);
  padding:4px 8px;border-radius:6px}
.board__cols{position:absolute;left:4%;right:4%;top:19%;bottom:9%}
.sim-card{position:absolute;background:var(--b-card);border-radius:8px;border:1px solid rgba(15,52,96,.09);
  box-shadow:0 2px 6px rgba(15,52,96,.08);padding:6% 7%;overflow:hidden;
  transition:left .55s var(--spring),top .55s var(--spring),width .55s var(--spring),
             height .55s var(--spring),border-radius .4s,background .4s}
.sim-card::before{content:"";display:block;width:55%;height:7px;border-radius:4px;
  background:var(--b-primary);margin-bottom:12%;transition:background .4s}
.sim-card::after{content:"";display:block;height:5px;border-radius:3px;
  background:repeating-linear-gradient(90deg,rgba(34,48,63,.18) 0 92%,transparent 92% 100%);
  background-size:100% 5px;box-shadow:0 12px 0 rgba(34,48,63,.13),0 24px 0 rgba(34,48,63,.13),0 36px 0 rgba(34,48,63,.09)}
/* beamerposter：直角 + 顶部色带 */
.board.engine-beamer .sim-card{border-radius:2px;border-top:6px solid var(--b-primary)}
.board.engine-beamer .board__head{border-radius:2px}
.board__baseline{position:absolute;left:4%;right:4%;bottom:4%;height:2px;
  background:repeating-linear-gradient(90deg,var(--b-primary) 0 12px,transparent 12px 18px);opacity:.5}
/* 画幅切换时的翻转提示 */
.board.is-flip{animation:flip .45s var(--ease)}
@keyframes flip{0%{transform:scale(.96) rotate(-.6deg);opacity:.55}100%{transform:none;opacity:1}}

.sim-summary{font:600 13px/1.7 var(--f-mono);color:var(--navy);background:var(--navy-08);
  border:1px dashed rgba(15,52,96,.3);border-radius:10px;padding:12px 16px;margin:18px 0 16px;text-align:center}
.sim-summary.is-flash{animation:flash .5s}
@keyframes flash{0%{background:var(--amber-16);border-color:var(--amber)}100%{background:var(--navy-08)}}

/* ========== CREDITS ========== */
.credit-grid{display:grid;grid-template-columns:repeat(3,1fr);gap:22px}
.credit{background:#fff;border:1px solid var(--line);border-radius:var(--radius-l);padding:30px 28px;
  box-shadow:var(--shadow-card);border-top:5px solid}
.credit--navy{border-top-color:var(--navy)} .credit--wine{border-top-color:var(--wine)} .credit--teal{border-top-color:var(--teal)}
.credit b{font:700 56px/1 var(--f-display);display:block;margin-bottom:8px}
.credit--navy b{color:var(--navy)} .credit--wine b{color:var(--wine)} .credit--teal b{color:var(--teal)}
.credit b small{font-size:18px;font-weight:600}
.credit span{display:block;font-weight:700;font-size:14.5px;margin-bottom:8px}
.credit p{margin:0;font-size:13.5px;line-height:1.8;color:var(--ink-soft)}

/* ========== FINAL CTA ========== */
.final{background:linear-gradient(160deg,var(--navy),var(--navy-deep));border-radius:var(--radius-l) var(--radius-l) 0 0;margin-bottom:0}
.final__inner{text-align:center;padding:88px 24px}
.final h2{font:700 clamp(26px,4vw,40px)/1.3 var(--f-display);color:#fff;margin:0 0 30px}
.final__url{color:rgba(255,255,255,.55);margin-top:20px;font-size:13px}
.final__url code{font-family:var(--f-mono)}

/* ========== 移动端 ========== */
@media (max-width:1023px){
  .anatomy-grid{grid-template-columns:1fr}
  .anatomy-card{position:static}
  .sandbox-grid{grid-template-columns:1fr}
  .sim-stage{order:-1} /* 预览置顶，先看到效果再玩参数 */
  .credit-grid{grid-template-columns:1fr}
  .pipeline{flex-wrap:wrap;gap:10px}
  .pipe-link{flex:0 0 100%;height:3px;transform:rotate(90deg);min-width:0;width:30px;margin:0 auto}
  .hotspot{width:40px;height:40px;margin:-20px 0 0 -20px;line-height:36px}
}
@media (max-width:560px){
  section{margin:64px 0}
  .hero{padding-top:48px}
  .credit b{font-size:44px}
}

/* ========== 降级动效 ========== */
@media (prefers-reduced-motion:reduce){
  *,*::before,*::after{animation-duration:.001s!important;animation-iteration-count:1!important;
    transition-duration:.001s!important}
  .pipe-link,.pipe-link i{animation:none}
  .pipe-link{background:var(--line)}
  .hotspot::before,.hotspot::after{display:none}
}
```

---

## 6. `poster.js` 核心逻辑（原生、零依赖）

```js
/* Poster Studio 详情页交互 · 零依赖 */
(function(){
'use strict';
var reduced = matchMedia('(prefers-reduced-motion: reduce)').matches;

/* ================= 亮点 A · 热点解剖镜 ================= */
var SPOTS = [
  {n:1,x:50,  y:7.5, box:[4,2.5,92,11],  name:'通栏标题与 NeurIPS 徽章',
   body:'三栏共享通栏头：72pt 衬线大题 + 灰阶作者单位信息；右上角会议徽章以琥珀描边锚定第一视觉入口，3 米外即可定位论文主题。',
   tags:['tikzposter \\titlehead','衬线标题字','徽章锚点']},
  {n:2,x:15,  y:33,  box:[4,18,28,34],   name:'左栏 · SOTA 指标卡与注意力公式',
   body:'3 枚高亮指标卡用学院酒红大数字 + 白底圆角卡从栏内「浮」出；Scaled Dot-Product Attention 公式取自 arXiv LaTeX 源码，矢量级还原，放大不糊。',
   tags:['指标卡组件','公式矢量还原','酒红强调']},
  {n:3,x:50,  y:42,  box:[34,22,32,36],  name:'中栏 · Transformer 架构原图与 O(1) 复杂度表',
   body:'论文 Figure 1 原图从源码包中直取，不截图不压缩；复杂度对比表采用斑马纹 + 深蓝表头，A0 尺寸远距离仍可读。',
   tags:['原图直取 300dpi','斑马纹表格','O(1) 高亮']},
  {n:4,x:83,  y:45,  box:[66,28,30,34],  name:'右栏 · WMT14 翻译对比表与长距依赖图',
   body:'BLEU 双行对比表以松石青高亮最优值；注意力长距依赖连线图为矢量输出，印刷级锐度，讲点一眼可辨。',
   tags:['BLEU 高亮','矢量连线图','松石青数据色']},
  {n:5,x:88.5,y:89,  box:[80,84,16,13],  name:'二维码与三栏底边齐平基准线',
   body:'右下角 arXiv 回源二维码现场扫码可达原文；三栏底边经视觉自检对齐，误差小于 2mm，杜绝「歪底」海报。',
   tags:['arXiv 回源','底边齐平自检','<2mm 误差']}
];

var frame = document.getElementById('posterFrame'),
    spot  = document.getElementById('spotlight'),
    card  = document.getElementById('anatomyCard'),
    acNo  = document.getElementById('acNo'),
    acTi  = document.getElementById('acTitle'),
    acBo  = document.getElementById('acBody'),
    acTa  = document.getElementById('acTags'),
    tabs  = document.querySelectorAll('#anatomyNav [role="tab"]'),
    active = -1;

SPOTS.forEach(function(s,i){
  var b = document.createElement('button');
  b.className = 'hotspot';
  b.style.left = s.x + '%';
  b.style.top  = s.y + '%';
  b.setAttribute('aria-label','热点 ' + s.n + '：' + s.name);
  b.setAttribute('aria-expanded','false');
  b.innerHTML = s.n + '<span class="tip" role="tooltip">' + s.name + '</span>';
  b.addEventListener('click',function(){ select(i === active ? -1 : i); });
  frame.appendChild(b);
});
var spots = frame.querySelectorAll('.hotspot');

function select(i){
  active = i;
  spots.forEach(function(b,k){
    b.classList.toggle('is-active', k === i);
    b.setAttribute('aria-expanded', String(k === i));
  });
  tabs.forEach(function(t,k){ t.setAttribute('aria-selected', String(k === i)); });

  if(i < 0){ spot.hidden = true; return; }
  var s = SPOTS[i];
  spot.hidden = false;
  spot.style.left   = s.box[0] + '%';
  spot.style.top    = s.box[1] + '%';
  spot.style.width  = s.box[2] + '%';
  spot.style.height = s.box[3] + '%';

  acNo.textContent  = '0' + s.n;
  acTi.textContent  = s.name;
  acBo.textContent  = s.body;
  acTa.innerHTML    = s.tags.map(function(t){ return '<li>' + t + '</li>'; }).join('');
  if(!reduced){ card.classList.remove('is-switching'); void card.offsetWidth;
                card.classList.add('is-switching'); }
}
tabs.forEach(function(t){
  t.addEventListener('click',function(){ select(+t.dataset.spot); });
});
/* 键盘：← → 在热点间循环，Esc 解除 */
frame.addEventListener('keydown',function(e){
  if(e.key !== 'ArrowRight' && e.key !== 'ArrowLeft' && e.key !== 'Escape') return;
  e.preventDefault();
  if(e.key === 'Escape'){ select(-1); return; }
  var d = e.key === 'ArrowRight' ? 1 : -1,
      n = (active + d + SPOTS.length) % SPOTS.length;
  select(n); spots[n].focus();
});
select(0);

/* ================= 亮点 B · 版式模拟器 ================= */
var FORMATS = {
  'a0-l':{label:'A0 横版',       ratio:'1189/841'},
  'a0-p':{label:'A0 竖版',       ratio:'841/1189'},
  'na'  :{label:'48×36″ 北美横版', ratio:'4/3'}
};
var THEMES = {navy:'学术深蓝', teal:'松石青绿', wine:'学院酒红', carbon:'极简碳灰'};
var ENGINES = {tikz:'tikzposter', beamer:'beamerposter'};
var TITLES = {zh:'注意力机制：架构与实验', en:'Attention: Architecture & Experiments'};

var state = {engine:'tikz', format:'a0-l', cols:3, theme:'navy', lang:'zh'};

var board    = document.getElementById('board'),
    colsBox  = document.getElementById('boardCols'),
    bTitle   = document.getElementById('boardTitle'),
    summary  = document.getElementById('simSummary'),
    simCta   = document.getElementById('simCta');

/* 模块卡片池（固定 8 张，复用不换 DOM，保证位移连续） */
var POOL = 8, cards = [];
for(var i = 0; i < POOL; i++){
  var d = document.createElement('div');
  d.className = 'sim-card';
  colsBox.appendChild(d); cards.push(d);
}

function layout(){
  var n = state.cols, gap = 2.2,
      w = (100 - gap * (n - 1)) / n,
      heights = [[62],[46,42],[34,44,14],[30,26,28]];  /* 各栏卡片高度节奏 */
  var idx = 0;
  for(var c = 0; c < n; c++){
    var hs = heights[Math.min(c, heights.length - 1)],
        perCol = Math.min(hs.length, 3),
        y = 0, vgap = 3;
    for(var r = 0; r < perCol && idx < POOL; r++, idx++){
      var h = hs[r];
      var el = cards[idx];
      el.style.display = '';
      el.style.left   = (c * (w + gap)) + '%';
      el.style.top    = y + '%';
      el.style.width  = w + '%';
      el.style.height = (h * 0.92) + '%';
      y += h * 0.92 + vgap;
    }
  }
  for(; idx < POOL; idx++) cards[idx].style.display = 'none';
}

function render(changedKey){
  board.style.aspectRatio = FORMATS[state.format].ratio;
  board.className = 'board theme-' + state.theme +
                    (state.engine === 'beamer' ? ' engine-beamer' : ' engine-tikz');
  layout();

  if(changedKey === 'lang' || changedKey === undefined){
    bTitle.classList.add('is-fade');
    setTimeout(function(){
      bTitle.textContent = TITLES[state.lang];
      bTitle.classList.remove('is-fade');
    }, reduced ? 0 : 200);
  }
  if(changedKey === 'format' && !reduced){
    board.classList.remove('is-flip'); void board.offsetWidth;
    board.classList.add('is-flip');
  }

  summary.textContent =
    ENGINES[state.engine] + ' · ' + FORMATS[state.format].label + ' · ' +
    state.cols + ' 栏 · ' + THEMES[state.theme] + ' · ' +
    (state.lang === 'zh' ? '简体中文' : 'English');
  if(!reduced){ summary.classList.remove('is-flash'); void summary.offsetWidth;
                summary.classList.add('is-flash'); }

  simCta.href = 'https://liangz77.cn/poster-studio/?engine=' + ENGINES[state.engine] +
                '&format=' + state.format + '&cols=' + state.cols +
                '&theme=' + state.theme + '&lang=' + state.lang;
}

/* 参数组事件（radiogroup 语义 + 同组排他） */
document.querySelectorAll('.sim-group').forEach(function(g){
  var key = g.dataset.key;
  g.querySelectorAll('button').forEach(function(b){
    b.addEventListener('click',function(){
      var v = b.dataset.val;
      state[key] = key === 'cols' ? +v : v;
      g.querySelectorAll('button').forEach(function(x){
        x.setAttribute('aria-checked', String(x === b));
      });
      render(key);
    });
  });
});
render();
})();
```

---

## 7. 移动端适配要点

| 断点 | 策略 |
|---|---|
| ≥1024px | 解剖镜左右双栏（画框 62% + sticky 解说卡）；模拟器左控右板 |
| 640–1023px | 全部单列；模拟器**预览画板置顶**（`order:-1`），先见效果再调参数；流水线纵向折行 |
| <560px | 热点放大到 40px（触达 ≥44px 含边距）；数字卡字号降为 44px；流水线连接段转 90° 竖向串联 |
| 触屏 | 热点 hover 预览逻辑在触屏自动降级为「首次点按直接激活」；聚光框位移动画保留（性能为 transform/left 百分比过渡，单图场景无压力） |

性能说明：全部动效只使用 `transform / opacity / left / top / width / height` 过渡；画框仅一张本地 `poster.jpg`（建议 `loading="eager"`，其余区块无图）；无外部请求。

---

## 8. 键盘与无障碍

- **热点**为原生 `<button>`：Tab 可达、`:focus-visible` navy 描边、`aria-label` 描述区块、`aria-expanded` 反映聚光状态；`←/→` 在热点间循环，`Esc` 解除聚光。
- **解剖导航**用 `role="tablist"/"tab" + aria-selected`；解说卡容器 `aria-live="polite"`，切换时屏幕阅读器自动朗读。
- **参数组**用 `<fieldset><legend>` + `role="radiogroup"/"radio" + aria-checked`，与真实表单语义一致；Enter/Space 激活。
- **画板** `aria-hidden="true"`（纯视觉镜像，规格摘要文本是唯一信息源，读屏不丢信息）。
- 对比度：navy #0f3460 白字 12.6:1、wine/amber 深底均 ≥4.5:1；琥珀热点上的编号用深色 `#231703`。
- 全局 `prefers-reduced-motion:reduce`：关闭脉冲、流光、弹簧与翻转，聚光与内容切换保留为瞬时状态变化。

---

## 9. 契约自检清单（提交前逐项核对）

- [x] `<header class="nav case-nav">…</header>` 逐字符保留，header 内两个链接均无 `target="_blank"`
- [x] 引入 `../../app.css`、`../../case-nav.css`，专属 `poster.css` + `poster.js`（零外链、零 CDN、零外部字体）
- [x] 三处 CTA 均为 `href="https://liangz77.cn/poster-studio/" target="_blank" rel="noopener"`（模拟器 CTA 追加查询串，主域不变）
- [x] 样张 `<img src="poster.jpg" width="1400" height="990">`
- [x] 关键词 `tikzposter` 出现于引擎参数胶囊与规格摘要
- [x] 页面末尾 `navigator.sendBeacon('../../api/visit', location.pathname)`
- [x] 底色 `#fcfbf8` / 墨色 `#1c1c1c` / 分隔线 `#e8e6e1` 全站衔接，深海蓝 `#0f3460` 为页面主色

---

## 10. 给主开发 agent 的实现备注

1. 热点坐标（§4 表格）以实际 `poster.jpg` 渲染效果微调 ±2%，锚点对准各栏目块视觉重心即可，坐标集中在 `SPOTS` 数组一处维护。
2. 若测试环境无 `poster.jpg`，画框设了固定 `aspect-ratio` 兜底（img 自带 width/height 属性），不会布局塌陷。
3. 模拟器画幅过渡依赖 `aspect-ratio` 过渡动画，不支持的旧浏览器会瞬时切换——功能无损，仅动效降级。
4. 查询串参数名（`engine/format/cols/theme/lang`）需与工作台端解析约定对齐；若工作台暂不接收参数，保留也无副作用。
