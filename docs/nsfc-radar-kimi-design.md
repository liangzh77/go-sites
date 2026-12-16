# 国自然选题风口与情报雷达 · 主应用前端与交互设计方案
`https://liangz77.cn/nsfc-radar/` · 交付：视觉规范 + 布局骨架 + Design Tokens + 核心组件 DOM + 响应式断点 + 微交互细节

> 技术前提（与 `docs/nsfc-radar-plan.md` 对齐）：纯原生 HTML5 + CSS3 + Vanilla ES6，零构建、零 CDN、零外链字体，全部图标内联线性 SVG（stroke 1.6、圆角端点），全部接口使用 `./api/...` 相对路径（`GET ./api/overview`、`GET ./api/radar`、`GET ./api/decode-grant`、`POST ./api/sync`、`GET ./healthz`），严格兼容全站 CSP。本方案全部代码可直接落地。

---

## 一、视觉概念 · Editorial Academic Intelligence

| | ☀ 亮色 · **温润纸本编辑室** | ☾ 暗色 · **深夜科研审稿台** |
|---|---|---|
| 意象 | 基金委纸质申报书 + 编辑室批注稿：暖白纸、油墨、靛蓝钢笔、朱砂批注、琥珀荧光笔 | 深夜审稿台：墨蓝暗房、台灯下摊开的中标清单、低辉光仪表盘 |
| 底色 | 暖白纸底 `#F6F4EF`，卡片 `#FDFCFA` | 墨蓝底 `#0D131C`，面板 `#131B27` |
| 主色 | 学术靛蓝 Academic Indigo `#2451B3` | 柔化靛蓝 `#8FB2F0` |
| 情报色 | 松石青 `#0F7B6C`（论文基金号/增量同步）、朱砂 `#B04A1F`（批注/句式高亮/重点专项）、暖琥珀 `#B07908`（经费信号/热点） | 松石青 `#5BB892`、暖铜 `#E39A6B`、琥珀 `#D9A83F` |
| 字体情绪 | 衬线标题（Noto Serif SC / Songti SC 回退栈）+ 人文无衬线正文 + 等宽数字（经费/批准号一律 mono） | 同左，字重略降，行高略增 |
| 明令禁止 | 紫粉 AI 霓虹渐变、玻璃拟态滥用、大面积发光边框、AI 套壳插画、彩色 Emoji 堆砌 | 同左 |

**核心质感原则**（继承全站学术工具纪律）：

1. 阴影用「纸面堆叠」式多层柔和投影，不用辉光；
2. 分割线用 1px 半透明墨色，不用彩色实线；
3. 强调用「下划线墨迹」「角标印章」「句读下划线」，不用发光描边；
4. 全页唯一允许的功能性渐变动画出现在两处：**四层情报拼图流光流水线**（详情页与首页空态复用）与**跨学部报口分布条形图的琥珀推荐高亮**；
5. 经费一律用等宽字体 + 琥珀色底小徽章；批准号一律等宽字体 + 分段着色。

**四层情报的色彩身份**（全站统一，暗色自动降饱和）：

| 层 | 数据表 | 身份色 | 视觉签名 |
|---|---|---|---|
| L1 公开中标真题 | `public_projects` | 学术靛蓝 `--indigo` | 「2026 真题」角标 + 句式高亮下划线 |
| L2 论文基金号透视 | `paper_grants` | 松石青 `--teal` | 8 位批准号分段着色 + DOI 链结图标 |
| L3 官方指南明码标价 | `guidelines` | 朱砂 `--cinnabar` | 大额直接费用印章（如 `直接费用 200万/项`） |
| L4 历年结题底盘 | `benchmarks` | 中性墨色 `--ink` + 琥珀基线 | 精确到元的 mono 经费 + 历年基准对比条 |

---

## 二、Design Tokens（`radar.css` 顶部）

```css
:root{
  /* ── 亮色 · 温润纸本编辑室 ── */
  --paper-0:#F6F4EF;  --paper-1:#FDFCFA;  --paper-2:#EFEDE6;
  --ink-1:#1B2432;    --ink-2:#4A5568;    --ink-3:#8A93A3;
  --line:rgba(27,36,50,.12);        --line-strong:rgba(27,36,50,.22);

  --indigo:#2451B3;      --indigo-hover:#1D4196;
  --indigo-soft:rgba(36,81,179,.10); --indigo-ink:#FFFFFF;
  --teal:#0F7B6C;        --teal-soft:rgba(15,123,108,.10);
  --cinnabar:#B04A1F;    --cinnabar-soft:rgba(176,74,31,.10);
  --amber:#B07908;       --amber-soft:rgba(176,121,8,.12);
  --ok:#2E7D5B; --err:#B3322B;

  /* 学部代码九色（低饱和编辑室色板，明暗主题共用色相） */
  --dept-A:#5B6FA8; --dept-B:#6E8E4E; --dept-C:#4E8E7A; --dept-D:#8E7A4E;
  --dept-E:#8E5B4E; --dept-F:#2451B3; --dept-G:#7A5B8E; --dept-H:#A8493F;
  --dept-T:#0F7B6C;

  --shadow-card:0 1px 2px rgba(27,36,50,.06),0 4px 12px rgba(27,36,50,.06);
  --shadow-pop:0 2px 6px rgba(27,36,50,.08),0 12px 32px rgba(27,36,50,.14);
  --focus-ring:0 0 0 3px rgba(36,81,179,.32);

  --font-ui:-apple-system,"Segoe UI","PingFang SC","Noto Sans SC",sans-serif;
  --font-serif:"Source Serif 4","Noto Serif SC",Georgia,"Songti SC",serif;
  --font-mono:ui-monospace,"SF Mono","JetBrains Mono",Menlo,Consolas,monospace;
  --fs-xs:12px; --fs-sm:13px; --fs-md:14px; --fs-lg:16px; --fs-xl:20px; --fs-2xl:26px;
  --sp-1:4px; --sp-2:8px; --sp-3:12px; --sp-4:16px; --sp-5:24px; --sp-6:32px; --sp-8:48px;
  --r-sm:6px; --r-md:10px; --r-lg:14px; --r-pill:999px;
  --ease-spring:cubic-bezier(.34,1.4,.4,1);
  --ease-out:cubic-bezier(.22,.8,.3,1);
  --ease-inout:cubic-bezier(.6,.05,.2,1);
  --dur-fast:140ms; --dur-med:260ms; --dur-slow:460ms;
  --z-topbar:50; --z-strip:30; --z-drawer:80; --z-modal:100; --z-toast:120;
}

[data-theme="dark"]{
  --paper-0:#0D131C;  --paper-1:#131B27;  --paper-2:#0A0F16;
  --ink-1:#E7EBF2;    --ink-2:#A6B1C2;    --ink-3:#5F6C80;
  --line:rgba(231,235,242,.10);       --line-strong:rgba(231,235,242,.20);
  --indigo:#8FB2F0;      --indigo-hover:#AAC4F6;
  --indigo-soft:rgba(143,178,240,.14); --indigo-ink:#0D131C;
  --teal:#5BB892;        --teal-soft:rgba(91,184,146,.14);
  --cinnabar:#E39A6B;    --cinnabar-soft:rgba(227,154,107,.14);
  --amber:#D9A83F;       --amber-soft:rgba(217,168,63,.16);
  --ok:#5BB892; --err:#E06A5E;
  --dept-A:#8FA3D0; --dept-B:#9DBB7D; --dept-C:#7DBBA5; --dept-D:#BBAA7D;
  --dept-E:#BB8B7D; --dept-F:#8FB2F0; --dept-G:#AA8BBB; --dept-H:#D0796F;
  --dept-T:#5BB892;
  --shadow-card:0 1px 2px rgba(0,0,0,.4),0 6px 16px rgba(0,0,0,.35);
  --shadow-pop:0 2px 8px rgba(0,0,0,.5),0 16px 40px rgba(0,0,0,.5);
  --focus-ring:0 0 0 3px rgba(143,178,240,.38);
}

@media (prefers-reduced-motion:reduce){
  :root{ --dur-fast:1ms; --dur-med:1ms; --dur-slow:1ms; }
  *,*::before,*::after{ animation-duration:1ms!important; animation-iteration-count:1!important; }
}
```

---

## 三、整体布局骨架（桌面 ≥1280px）

```
┌──────────────────────────────────────────────────────────────────┐
│ TopBar 56px · 吸顶                                                  │
│ ◉ 雷达 Logo · 国自然选题雷达 │ 热门词胶囊 ×N │ 同步状态胶囊 │ ◐☀☾ 滑块 │
├──────────────────────────────────────────────────────────────────┤
│ SearchDock（吸顶在 TopBar 下）                                       │
│ ┌──────────────────────────────┐  [ 多维筛选条: 学部|类别|经费|年份 ] │
│ │ 🔍 输入选题关键词…           │                                   │
│ └──────────────────────────────┘                                   │
├──────────────────────────────────────────────────────────────────┤
│ Intelligence Strip · 选题情报总览带（检索结果上方，吸顶可折叠）        │
│ ┌──────────────┬──────────────────┬───────────────────────────┐ │
│ │ 跨学部报口分布 │ 经费档位速览      │ 中标题目高频句式拆解         │ │
│ │ 条形图+主/交叉 │ 30万/50万/200万+ │ 研究对象·手段·落脚词高亮    │ │
│ └──────────────┴──────────────────┴───────────────────────────┘ │
├──────────────────────────────────────────────────────────────────┤
│ 视图切换：[四维全景同屏] | [L1 真题] [L2 基金号] [L3 指南] [L4 底盘] │
│ ┌───────────────┬───────────────┐                                  │
│ │ L1 真题卡列表  │ L2 基金号卡列表│   ← 全景模式 2×2 网格            │
│ ├───────────────┼───────────────┤     单层 Tab 模式为全宽流式列表    │
│ │ L3 指南卡列表  │ L4 底盘卡列表 │                                  │
│ └───────────────┴───────────────┘                                  │
├──────────────────────────────────────────────────────────────────┤
│ Footer · 数据边界声明（8~15% 公开覆盖上限 · OpenAlex 增量 · 官方100%）│
└──────────────────────────────────────────────────────────────────┘
        [ ⊟ 8位基金号破译器 ]  ← 右下固定 FAB（琥珀描边）
```

**关键布局决策**：

- **TopBar 吸顶**：`position:sticky; top:0; z-index:var(--z-topbar)`，含 Logo、热门词胶囊（窄屏横向滚动）、同步状态胶囊、主题滑块。
- **SearchDock 吸顶**：`top:56px`，检索时一直跟随，保证「边看结果边改词」。带毛边纸感分隔阴影（滚动超过 24px 后出现 `box-shadow`）。
- **Intelligence Strip**：仅在已有检索词（`q` 非空）或选中热门词时出现；空检索时该位置展示「全局概览带」（`./api/overview`：四层总量 + 热词榜 + 学部分布）。带右上角「折叠」按钮，折叠后收缩为 40px 摘要行。
- **四维全景 / 单层 Tab**：分段控制器（复用主题滑块的 sliding-pill 模式，5 段）。全景模式 2×2 网格，每栏内独立纵向滚动（`overscroll-behavior:contain`），栏头吸顶；单层模式全宽列表 + 无限滚动（`offset/limit` 分页）。
- **破译器 FAB**：右下固定，琥珀描边胶囊「⊟ 8位基金号破译器」，点击展开右侧抽屉（见 §7）。

---

## 四、TopBar · 主题滑块 · 同步状态胶囊

### 4.1 TopBar HTML

```html
<header class="topbar">
  <a class="brand" href="./">
    <svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor"
         stroke-width="1.6" stroke-linecap="round" aria-hidden="true">
      <circle cx="12" cy="12" r="9"/><circle cx="12" cy="12" r="4.5"/>
      <path d="M12 12 18.5 5.5"/><circle cx="18.5" cy="5.5" r="1" fill="currentColor" stroke="none"/>
    </svg>
    <span class="brand-name">国自然选题雷达</span>
    <span class="brand-sub">NSFC Topic &amp; Funding Intelligence</span>
  </a>

  <nav class="hot-words" aria-label="热门风口词">
    <button data-q="大模型智能体">大模型智能体</button>
    <button data-q="脑机接口">脑机接口</button>
    <button data-q="钠离子电池">钠离子电池</button>
    <button data-q="低空经济">低空经济</button>
    <button data-q="肿瘤免疫">肿瘤免疫</button>
    <button data-q="供应链韧性">供应链韧性</button>
    <button data-q="遥感反演">遥感反演</button>
    <button data-q="量子调控">量子调控</button>
  </nav>

  <div class="topbar-right">
    <button class="sync-pill" id="syncPill" title="检查更新（15 分钟冷却）">
      <span class="sync-dot" aria-hidden="true"></span>
      <span class="sync-text" id="syncText">已同步 · 12 分钟前</span>
      <svg class="sync-refresh" width="13" height="13" viewBox="0 0 24 24" fill="none"
           stroke="currentColor" stroke-width="2" stroke-linecap="round" aria-hidden="true">
        <path d="M21 12a9 9 0 1 1-2.6-6.4"/><path d="M21 3v6h-6"/>
      </svg>
    </button>
    <div class="theme-switch" role="radiogroup" aria-label="界面主题">
      <span class="theme-pill" aria-hidden="true"></span>
      <button role="radio" data-theme-opt="system" aria-checked="true" title="跟随系统">◐<span>跟随系统</span></button>
      <button role="radio" data-theme-opt="light"  aria-checked="false" title="亮色">☀<span>亮色</span></button>
      <button role="radio" data-theme-opt="dark"   aria-checked="false" title="暗色">☾<span>暗色</span></button>
    </div>
  </div>
</header>
```

### 4.2 三态主题滑块（复用全站契约）

与 `poster-studio-kimi-design.md` §4 完全同款：`<head>` 最前内联防 FOUC 脚本（`localStorage 'nsfc-theme'`），sliding-pill 用 `transform` + `width` 弹簧动画，`ResizeObserver` 校正错位，`prefers-color-scheme` 变化时 system 态自动跟随。主题过渡仅作用于 `background-color / border-color / color` 三类属性，不做全局 `* { transition }`。

### 4.3 同步状态胶囊状态机

数据源：`GET ./api/overview` 返回的 `sync`（最近一次增量同步时间、两上游通道状态）；点击触发 `POST ./api/sync`。

| 状态 | 圆点 | 文案 | 交互 |
|---|---|---|---|
| `fresh` | 松石青常亮 | `已同步 · 12 分钟前` | 可点，hover 出现 tooltip「点击检查更新」 |
| `syncing` | 松石青旋转（圆点改为 SVG 弧旋转 1.2s） | `正在增量同步…` | 禁用，tooltip 显示进度说明 |
| `added` | 琥珀脉冲两秒后回青 | `本次新增 +37 条` | 8 秒后自动回 `fresh` |
| `cooling` | 灰 | `冷却中 · 还有 6 分钟` | 禁用（409 cooldown 响应后进入） |
| `stale` | 琥珀常亮 | `上游异常 · 数据截至昨日` | 可点重试 |

文案相对时间每 60s 由 `setInterval` 刷新；数字滚动用 `chipFlip` 微动画。

---

## 五、SearchDock · 快捷搜索与多维筛选条

### 5.1 DOM 结构

```html
<div class="search-dock" id="searchDock">
  <form class="search-box" id="searchForm" role="search">
    <svg class="search-ic" width="17" height="17" viewBox="0 0 24 24" fill="none"
         stroke="currentColor" stroke-width="1.8" stroke-linecap="round" aria-hidden="true">
      <circle cx="11" cy="11" r="7"/><path d="m20 20-3.5-3.5"/>
    </svg>
    <input id="q" type="search" autocomplete="off" spellcheck="false"
           placeholder="输入选题关键词，如：大模型 智能体（空格分词 AND 匹配）"
           aria-label="选题关键词检索">
    <kbd class="search-kbd">/</kbd>
    <button class="search-go" type="submit">检索</button>
  </form>

  <div class="filter-bar" role="group" aria-label="多维筛选">
    <!-- 学部：横向可滚动胶囊组，多选 -->
    <div class="fgroup" data-key="dept" role="group" aria-label="科学部">
      <button class="fchip on" data-val="all" aria-pressed="true">全部学部</button>
      <button class="fchip" data-val="A" aria-pressed="false"><i style="--c:var(--dept-A)"></i>A 数理</button>
      <button class="fchip" data-val="B" aria-pressed="false"><i style="--c:var(--dept-B)"></i>B 化学</button>
      <button class="fchip" data-val="C" aria-pressed="false"><i style="--c:var(--dept-C)"></i>C 生命</button>
      <button class="fchip" data-val="D" aria-pressed="false"><i style="--c:var(--dept-D)"></i>D 地球</button>
      <button class="fchip" data-val="E" aria-pressed="false"><i style="--c:var(--dept-E)"></i>E 工材</button>
      <button class="fchip" data-val="F" aria-pressed="false"><i style="--c:var(--dept-F)"></i>F 信息</button>
      <button class="fchip" data-val="G" aria-pressed="false"><i style="--c:var(--dept-G)"></i>G 管理</button>
      <button class="fchip" data-val="H" aria-pressed="false"><i style="--c:var(--dept-H)"></i>H 医学</button>
      <button class="fchip" data-val="T" aria-pressed="false"><i style="--c:var(--dept-T)"></i>T 交叉</button>
    </div>
    <!-- 项目类别：单选 -->
    <div class="fgroup" data-key="category" role="group" aria-label="项目类别">
      <button class="fchip on" data-val="all" aria-pressed="true">全部类别</button>
      <button class="fchip" data-val="青年C" aria-pressed="false">青年C · 30万</button>
      <button class="fchip" data-val="面上" aria-pressed="false">面上 · 40–50万</button>
      <button class="fchip" data-val="重点" aria-pressed="false">重点 · 230万+</button>
      <button class="fchip" data-val="地区" aria-pressed="false">地区基金</button>
      <button class="fchip" data-val="专项指南" aria-pressed="false">专项指南</button>
    </div>
    <!-- 经费区间：滑块 + 双输入 -->
    <div class="fgroup fgroup--range" data-key="amount" aria-label="经费区间（万元）">
      <label>经费 <output id="amtOut">0–300万</output></label>
      <input type="range" id="amtMin" min="0" max="300" step="10" value="0" aria-label="最低经费">
      <input type="range" id="amtMax" min="0" max="300" step="10" value="300" aria-label="最高经费">
    </div>
    <!-- 年份：单选 -->
    <div class="fgroup" data-key="year" role="group" aria-label="年份">
      <button class="fchip on" data-val="all" aria-pressed="true">全部年份</button>
      <button class="fchip" data-val="2027" aria-pressed="false">2027</button>
      <button class="fchip" data-val="2026" aria-pressed="false">2026</button>
      <button class="fchip" data-val="2025" aria-pressed="false">2025</button>
      <button class="fchip" data-val="history" aria-pressed="false">历年</button>
    </div>
  </div>
</div>
```

### 5.2 交互规范

- 全局快捷键 `/` 聚焦搜索框（输入框内除外）；`Esc` 清空并失焦；`Enter` 提交。
- 输入防抖 350ms 自动检索（同时更新 URL `?q=` 深链，`history.replaceState`）；筛选变化立即重新检索并回滚到顶部。
- 双滑块经费区间：两条 `input[type=range]` 叠加，JS 钳制 `min ≤ max - 10`；`output` 文案实时拼接 mono 字体。
- 选中态 `fchip[aria-pressed="true"]`：靛蓝实心白字 + `pop` 弹簧缩放（1→1.06→1）。
- 活跃筛选数在「筛选」标签上显示角标计数（如 `筛选 ·3`）。

---

## 六、Intelligence Strip · 选题情报总览带

检索命中后，`analytics` 字段驱动三段式总览带。这是本产品的「主编按语」位置——用户先看这里，再下钻四层卡片。

### 6.1 布局与 DOM

```html
<section class="intel-strip" id="intelStrip" aria-label="选题情报总览">
  <button class="strip-fold" id="stripFold" aria-expanded="true" aria-controls="stripBody">
    情报总览 <svg class="chev" width="12" height="12" viewBox="0 0 24 24" fill="none"
      stroke="currentColor" stroke-width="2" stroke-linecap="round"><path d="m6 9 6 6 6-6"/></svg>
  </button>
  <div class="strip-body" id="stripBody">

    <!-- 左 · 跨学部报口分布 -->
    <div class="strip-col strip-dept">
      <h3>跨学部报口分布 <small>命中 128 项</small></h3>
      <div class="dept-bars" id="deptBars"><!-- JS 注入 --></div>
      <p class="dept-advice" id="deptAdvice">
        建议主报 <b class="dept-tag" style="--c:var(--dept-F)">F 信息</b>，
        交叉备选 <b class="dept-tag" style="--c:var(--dept-G)">G 管理</b> ·
        <b class="dept-tag" style="--c:var(--dept-H)">H 医学</b>
      </p>
    </div>

    <!-- 中 · 经费档位速览 -->
    <div class="strip-col strip-amount">
      <h3>经费档位速览</h3>
      <div class="amt-tiers" id="amtTiers">
        <div class="tier"><b class="mono">30万</b><span>青年C 包干</span><i data-n="41"></i></div>
        <div class="tier"><b class="mono">50万</b><span>面上（理工医）</span><i data-n="63"></i></div>
        <div class="tier"><b class="mono">40万</b><span>面上（管理）</span><i data-n="12"></i></div>
        <div class="tier tier--big"><b class="mono">200万+</b><span>专项 / 重点指南</span><i data-n="7"></i></div>
      </div>
      <p class="strip-note">中位资助 <b class="mono" id="medianAmt">49.8万</b> · 均值 <b class="mono" id="avgAmt">52.3万</b></p>
    </div>

    <!-- 右 · 中标题目句式拆解 -->
    <div class="strip-col strip-syntax">
      <h3>中标题目高频句式</h3>
      <ul class="syntax-list" id="syntaxList">
        <li>
          <code class="syn"><em class="s-obj">面向[低空场景]</em>的<em class="s-mtd">[多模态感知]</em><em class="s-end">关键技术研究</em></code>
          <span class="syn-n mono">×23</span>
        </li>
        <li>
          <code class="syn"><em class="s-obj">[分子A]</em>通过<em class="s-mtd">[通路B]</em>调控<em class="s-obj">[表型C]</em>的<em class="s-end">机制研究</em></code>
          <span class="syn-n mono">×17</span>
        </li>
      </ul>
      <p class="strip-note">句式来自命中真题标题的 NLP 归纳，可直接套用命名你的选题。</p>
    </div>
  </div>
</section>
```

### 6.2 跨学部报口条形图（纯 CSS 条形图）

```css
.dept-bar{ display:grid; grid-template-columns:44px 1fr 42px; align-items:center;
  gap:10px; padding:5px 0; }
.dept-bar .lbl{ font:600 12px/1 var(--font-mono); color:var(--ink-2); }
.dept-bar .lbl i{ display:inline-block; width:8px; height:8px; border-radius:2px;
  background:var(--c); margin-right:5px; }
.dept-bar .track{ height:14px; background:var(--paper-2); border-radius:4px; overflow:hidden; }
.dept-bar .fill{ height:100%; width:0; background:var(--c); border-radius:4px;
  transition:width var(--dur-slow) var(--ease-inout); }
.dept-bar .n{ font:600 12px/1 var(--font-mono); color:var(--ink-2); text-align:right; }
/* 主报推荐：琥珀流光高亮（全站唯二功能性渐变之一） */
.dept-bar.primary .fill{
  background:linear-gradient(90deg, var(--c) 0 70%, rgba(255,255,255,.75) 78%, var(--c) 88%);
  background-size:220% 100%; animation:shimmer 2.4s linear infinite;
}
.dept-bar.primary .lbl{ color:var(--ink-1); font-weight:700; }
@keyframes shimmer{ to{ background-position:-220% 0; } }
```

- 入场时各条 `width` 从 0 弹性伸展，交错 60ms；检索条件变化时平滑过渡。
- 占比第一的学部自动加 `primary` 类（琥珀流光）并在 `deptAdvice` 中作为「建议主报」；占比 15% 以上且非第一的列为「交叉备选」。

### 6.3 句式高亮语法

```css
.syn em{ font-style:normal; padding:1px 4px; border-radius:4px; }
.syn .s-obj{ background:var(--indigo-soft); color:var(--indigo);
  box-shadow:inset 0 -1px 0 var(--indigo); }          /* 研究对象：靛蓝墨迹下划线 */
.syn .s-mtd{ background:var(--teal-soft); color:var(--teal);
  box-shadow:inset 0 -1px 0 var(--teal); }            /* 技术手段：松石青 */
.syn .s-end{ background:var(--cinnabar-soft); color:var(--cinnabar);
  box-shadow:inset 0 -1px 0 var(--cinnabar); font-weight:700; } /* 落脚词：朱砂批注 */
```

同一套 `.s-obj/.s-mtd/.s-end` 类在 L1 真题卡的标题中也复用——后端/前端共用一个分词映射表（研究对象/技术手段/落脚词词典），实现「总览带教你看句式 → 真题卡里看到活样本」的一致性。

---

## 七、四层情报联动视图 · 卡片设计

### 7.1 视图切换器

```html
<div class="view-switch" role="radiogroup" aria-label="情报视图">
  <span class="theme-pill" aria-hidden="true"></span>
  <button role="radio" data-view="all"  aria-checked="true">四维全景</button>
  <button role="radio" data-view="l1"   aria-checked="false">L1 真题</button>
  <button role="radio" data-view="l2"   aria-checked="false">L2 基金号</button>
  <button role="radio" data-view="l3"   aria-checked="false">L3 指南</button>
  <button role="radio" data-view="l4"   aria-checked="false">L4 底盘</button>
</div>
```

复用 sliding-pill；切换时旧层 `fade-out 150ms` → 新层 `slide-up 250ms`，层头徽章数字同步更新（如 `L1 真题 · 128`）。

### 7.2 L1 · 高校公开中标真题卡

```html
<article class="card card-l1">
  <header class="card-top">
    <span class="layer-badge b-l1">L1 · 2026 真题</span>
    <span class="dept-tag" style="--c:var(--dept-F)">F 信息</span>
    <span class="cat-chip">面上</span>
    <span class="amt-badge mono">50.0万</span>          <!-- 精确披露 -->
    <!-- 或：<span class="amt-badge mono est" title="按学部均值校准">≈49万 校准</span> -->
    <span class="mask-flag" title="原喜报网页已脱敏">*** 脱敏</span>  <!-- 仅在原网页打码时出现 -->
  </header>
  <h4 class="card-title">
    <em class="s-obj">面向低空复杂场景</em>的<em class="s-mtd">多模态智能体协同感知</em><em class="s-end">关键技术研究</em>
  </h4>
  <p class="card-meta">负责人 · 王XX ｜ XX大学 · 计算机科学与技术学院</p>
  <footer class="card-foot">
    <a class="src-link" href="https://example.edu.cn/news/xxx" target="_blank" rel="noopener">
      官方喜报出处 ↗</a>
    <button class="mini-btn" data-decode-similar>找同句式基金号</button>
  </footer>
</article>
```

- 「精确 / 校准」经费徽章：精确披露为琥珀实底白字；校准值为琥珀描边 + `≈` 前缀 + tooltip 说明校准口径（青年C 30万包干 / 理工医面上 50万 / 管理面上 40~43万 / 地区 27~32万）。
- 诚实脱敏角标：原网页负责人或经费打 `***` 时，显示灰底 `*** 脱敏` 角标，**绝不猜测填充**；tooltip：「原高校喜报网页已脱敏，本雷达忠实呈现」。
- hover：卡片 `translateY(-2px)` + 阴影加深；句式高亮下划线加粗。

### 7.3 L2 · 名校论文基金号透视卡

```html
<article class="card card-l2">
  <header class="card-top">
    <span class="layer-badge b-l2">L2 · 论文基金号透视</span>
    <span class="sync-mini mono" title="该论文发表日期">SCI · 2026-03-12</span>
  </header>
  <!-- 批准号分段着色：点击呼出破译详情 -->
  <button class="grant-id mono" data-grant="62601001" aria-label="破译批准号 62601001">
    <i class="g-dept">6</i><i class="g-year">26</i><i class="g-cat">0</i><i class="g-seq">1001</i>
  </button>
  <ul class="grant-decode">
    <li><i style="--c:var(--dept-F)"></i>6 · 信息科学部</li>
    <li><i style="--c:var(--amber)"></i>26 · 2026 新立项</li>
    <li><i style="--c:var(--teal)"></i>0 · 青年C · 30万包干</li>
  </ul>
  <p class="paper-line">关联论文：<i>Multi-Agent Perception for Low-Altitude UAV Swarms</i>
     · <span class="mono">IEEE T-ITS</span> · 上海交通大学（第一作者单位）</p>
  <footer class="card-foot">
    <a class="src-link" href="https://doi.org/10.xxxx/xxxxx" target="_blank" rel="noopener">DOI 直达 ↗</a>
    <button class="mini-btn" data-decode="62601001">破译详情</button>
  </footer>
</article>
```

批准号四段着色（mono 字号 17px，卡内视觉焦点）：

```css
.grant-id{ display:inline-flex; gap:2px; border:1px solid var(--line);
  background:var(--paper-2); border-radius:var(--r-sm); padding:5px 9px;
  font-size:17px; cursor:pointer; transition:box-shadow var(--dur-med), transform var(--dur-fast); }
.grant-id:hover{ box-shadow:var(--focus-ring); transform:translateY(-1px); }
.grant-id i{ font-style:normal; padding:0 3px; border-radius:3px; }
.grant-id .g-dept{ background:var(--dept-F); color:#fff; }              /* 第1位：学部色 */
.grant-id .g-year{ background:var(--amber-soft); color:var(--amber); }  /* 第2-3位：琥珀 */
.grant-id .g-cat { background:var(--teal-soft); color:var(--teal); }    /* 第4位：松石青 */
.grant-id .g-seq { color:var(--ink-2); }                                /* 第5-8位：墨色 */
```

> `.g-dept` 的背景色由 JS 按第 1 位数字映射到 `--dept-A~H/T` 变量，实现「学部一眼可辨」。

### 7.4 L3 · 官方滚动指南明码标价卡

```html
<article class="card card-l3">
  <header class="card-top">
    <span class="layer-badge b-l3">L3 · 基金委官方指南</span>
    <time class="mono" datetime="2026-03-01">2026-03-01 发布</time>
  </header>
  <h4 class="card-title">「低空智能感知与管控」专项项目指南</h4>
  <p class="card-meta">指南方向：多源异构感知、集群协同决策、空域动态管控</p>
  <div class="price-stamp mono">直接费用 200万/项</div>
  <footer class="card-foot">
    <a class="src-link" href="https://www.nsfc.gov.cn/p1/3381/2824/xxxx.html"
       target="_blank" rel="noopener">nsfc.gov.cn 原文 ↗</a>
    <span class="cat-chip">专项项目</span>
  </footer>
</article>
```

价格印章（朱砂色编辑室「定价章」意象，卡内最强焦点）：

```css
.price-stamp{ display:inline-block; font-size:19px; font-weight:700; color:var(--cinnabar);
  border:2px solid var(--cinnabar); border-radius:var(--r-sm); padding:6px 14px;
  transform:rotate(-1.2deg); background:var(--cinnabar-soft); letter-spacing:.02em; }
```

- 1000 万级重大项目印章字号升至 24px 并加双层描边；60 万级降为 16px。强度即视觉权重。
- 卡片左缘 3px 朱砂竖线，与 L1/L2/L4 形成扫读区分。

### 7.5 L4 · 历年结题代码底盘对标卡

```html
<article class="card card-l4">
  <header class="card-top">
    <span class="layer-badge b-l4">L4 · 历年结题底盘</span>
    <button class="grant-id mono sm" data-grant="62177001">
      <i class="g-dept">6</i><i class="g-year">21</i><i class="g-cat">7</i><i class="g-seq">7001</i>
    </button>
  </header>
  <h4 class="card-title">面向智慧教育的多模态学习分析方法研究</h4>
  <p class="card-meta">北京师范大学 · 王XX ｜ 批准经费 <b class="mono">54.00万元</b>（精确到元披露）</p>
  <div class="bench-bar" role="img" aria-label="该项目经费为历年同方向基准的 108%">
    <span class="bench-fill" style="width:72%"></span>
    <span class="bench-mid" style="left:66%" title="历年同方向中位基准 49.8万"></span>
  </div>
  <footer class="card-foot"><span class="strip-note">同方向历年基准中位 <b class="mono">49.8万</b> · 本项目 <b class="mono ok">+8%</b></span></footer>
</article>
```

`bench-bar`：灰底轨道 + 墨色填充 + 琥珀竖线标记「历年同方向中位基准」，一眼看出该项目高于/低于基准多少。

### 7.6 卡片通用规范

```css
.card{ background:var(--paper-1); border:1px solid var(--line);
  border-radius:var(--r-lg); padding:18px 20px; box-shadow:var(--shadow-card);
  transition:transform var(--dur-fast) var(--ease-out), box-shadow var(--dur-fast); }
.card:hover{ transform:translateY(-2px); box-shadow:var(--shadow-pop); }
.card-l1{ border-top:3px solid var(--indigo); }
.card-l2{ border-top:3px solid var(--teal); }
.card-l3{ border-left:3px solid var(--cinnabar); }
.card-l4{ border-top:3px solid var(--ink-3); }
.layer-badge{ font:700 11px/1 var(--font-mono); padding:5px 9px; border-radius:var(--r-pill); }
.b-l1{ background:var(--indigo-soft); color:var(--indigo); }
.b-l2{ background:var(--teal-soft); color:var(--teal); }
.b-l3{ background:var(--cinnabar-soft); color:var(--cinnabar); }
.b-l4{ background:var(--paper-2); color:var(--ink-2); }
.amt-badge{ font-size:12px; padding:4px 9px; border-radius:var(--r-sm);
  background:var(--amber); color:#fff; }
.amt-badge.est{ background:transparent; border:1px dashed var(--amber); color:var(--amber); }
.mask-flag{ font:600 11px/1 var(--font-mono); color:var(--ink-3);
  border:1px solid var(--line); border-radius:var(--r-sm); padding:4px 7px; }
```

---

## 八、8 位国自然基金号破译器（Grant ID Decoder）

### 8.1 触发与形态

- **FAB**：右下固定 `⊟ 8位基金号破译器`（琥珀描边胶囊，`z-index: var(--z-drawer) - 1`）。
- **任意批准号点击**：L2/L4 卡上的 `.grant-id`、Intelligence Strip 中的批准号均可点击呼出。
- **形态**：右侧抽屉（桌面 400px 宽，`transform: translateX(100%)→0` 弹簧滑入 + 背后 40% 墨色遮罩）；移动端全屏底部上滑 sheet（`border-radius: 18px 18px 0 0`，可下滑关闭）。

### 8.2 抽屉 DOM

```html
<aside class="decoder" id="decoder" role="dialog" aria-modal="true" aria-labelledby="decoderH" hidden>
  <header class="decoder-head">
    <h2 id="decoderH">8 位基金号破译器</h2>
    <button class="decoder-close" aria-label="关闭破译器">×</button>
  </header>

  <div class="decoder-input">
    <input id="grantInput" class="mono" inputmode="numeric" maxlength="9"
           placeholder="输入批准号，如 62601001" aria-label="国自然项目批准号">
    <p class="decoder-hint">支持 8 位常规号与 U26A20xx 联合基金号，实时拆解。</p>
  </div>

  <!-- 逐位动态拆解 -->
  <div class="grant-big mono" id="grantBig" aria-live="polite">
    <i class="g-dept" data-seg="dept">6</i><i class="g-year" data-seg="year">26</i><i class="g-cat" data-seg="cat">0</i><i class="g-seq" data-seg="seq">1001</i>
  </div>

  <ol class="decode-rows" id="decodeRows">
    <li data-seg="dept"><b>第 1 位 · 科学部</b><span><i class="dot" style="--c:var(--dept-F)"></i>6 → F 信息科学部</span></li>
    <li data-seg="year"><b>第 2–3 位 · 立项年份</b><span><i class="dot" style="--c:var(--amber)"></i>26 → 2026 年新立项（当年最新）</span></li>
    <li data-seg="cat"><b>第 4 位 · 资助类别</b><span><i class="dot" style="--c:var(--teal)"></i>0 → 青年科学基金 C 类 · 30万包干制</span></li>
    <li data-seg="seq"><b>第 5–8 位 · 学科处与流水</b><span>1001 → 学科处代码 10 · 序号 01</span></li>
  </ol>

  <!-- 库内关联成果 -->
  <div class="decode-assoc" id="decodeAssoc">
    <h3>库内关联成果</h3>
    <!-- JS 注入：命中的 paper_grants / benchmarks 精简卡，或空态 -->
  </div>

  <a class="decoder-cta" id="decoderCta" href="./?q=62601001">在雷达中检索该批准号 →</a>
</aside>
```

### 8.3 实时拆解交互

- 输入逐字符触发：每敲一位，对应 `.grant-big i` 段 `pop` 弹簧缩放并点亮颜色；下方 `decode-rows li[data-seg]` 同步高亮（背景 `*-soft` 淡入）。未输入的段位显示灰色占位 `·`。
- 非法字符即时抖动（`@keyframes shake` 240ms）+ 朱砂提示文案，不清空已输入内容。
- 输入满 8 位后 300ms 防抖调用 `GET ./api/decode-grant?id=...`，返回后「库内关联成果」区交叉淡化注入结果卡（含论文标题 / DOI / 依托单位 / 精确经费）。
- 逐位高亮联动：hover `decode-rows li` 时，`.grant-big` 中对应段位放大 1.15×，其余段位降透明度至 0.35——「目光聚焦教学法」。
- 键盘：`Esc` 关闭并返回焦点至触发元素；焦点陷阱在抽屉内循环。

---

## 九、空态 · 加载 · 错误

| 场景 | 设计 |
|---|---|
| 首次进入（无 q） | Intelligence Strip 位置展示全局概览带（`./api/overview`：四层总量大数字卡 ×4 + 学部九宫格分布 + 飙升热词榜），下方四层各展示 3 张「最新入库」卡。衬线大标题「今年谁拿了国自然，多少钱，该报哪个口子。」 |
| 检索无结果 | 中央衬线句「这个方向还没被公开情报覆盖。」+ 三个建议：放宽筛选 / 换同义词（给出 3 个联想词胶囊）/ 点击「检查更新」触发增量同步 |
| 骨架屏 | 卡片位为 `linear-gradient` 斜向扫光骨架（`@keyframes skeleton` 1.4s），不动布局 |
| 接口失败 | 顶部琥珀横幅「数据加载失败，点击重试」，已缓存内容保留不清空 |
| `POST /api/sync` 409 | 同步胶囊进入 `cooling` 态并 toast 提示剩余冷却分钟数 |

---

## 十、响应式断点

| 断点 | 布局策略 |
|---|---|
| **≥1440px** | 内容最大宽 1320px 居中；Intelligence Strip 三栏 `1.2fr 1fr 1.4fr`；四维全景严格 2×2 网格（每列 ≥560px）；破译抽屉 400px |
| **768–1439px** | 内容宽自适应；Strip 三栏折为「报口分布 + 经费」双栏、句式拆解通栏在下；全景 2×2 保留但卡片内边距收紧；热门词胶囊横向滚动（隐藏滚动条）；破译抽屉 360px |
| **375–767px** | 单栏流：SearchDock → Strip（三段纵排，默认折叠为摘要行，点击展开）→ 视图切换改为横向滚动 Tab → 单层卡片流（全景模式改为四层手风琴，层头常驻吸顶显示命中数）。筛选条收纳进「筛选 ·N」弹出 sheet；主题滑块压缩为仅图标；破译器为全屏底部 sheet；批准号字号降为 15px 防溢出 |

通用约束：`body{overflow-x:hidden}`；所有网格 `minmax(0,1fr)` 防溢出；触摸目标 ≥40px；批准号、经费等 mono 元素设 `overflow-wrap:anywhere` 兜底。

---

## 十一、微交互清单

| 元素 | 微交互 |
|---|---|
| 热门词胶囊 | hover 上浮 2px + 色底翻转；点击后 `pop` 弹簧 + 自动填入搜索框并检索，页面平滑滚动至结果区 |
| 条形图 | 入场 0→值 弹性伸展（交错 60ms）；hover 显示精确数值 tooltip；主报条琥珀流光 |
| 批准号 | hover 浮起 + 聚焦环；点击抽屉滑入；段色块入场逐段 `pop` |
| 价格印章 | 卡片入场时印章 `rotate(-6deg) scale(1.2)` → `rotate(-1.2deg) scale(1)` 盖章动效（260ms 弹簧） |
| 经费徽章 | 检索结果刷新时数字滚动（`requestAnimationFrame` 300ms 计数动画） |
| 句式高亮 | hover 句式模板时，L1 列表中所有同结构标题同步闪现一次高亮（跨组件联动） |
| 同步胶囊 | 增量完成后 `+37` 数字从胶囊中浮出上升淡出 |
| 卡片列表 | 筛选/检索结果更新使用 FLIP 过渡：留存卡片平滑位移，新卡片 `fade-up` 入场 |
| 破译抽屉 | 遮罩 `fade 200ms` + 抽屉 `spring slide`；关闭反向 |
| Toast | 右下堆叠（避开 FAB），成功松石青描边、失败朱砂描边，4s 自动消失 |

所有动效在 `prefers-reduced-motion` 下退化为瞬时状态变化（token 已置 1ms）。

---

## 十二、API 对接与状态管理要点

```js
const state = { q:'', dept:'all', category:'all', min:0, max:300, year:'all',
                view:'all', offset:0, limit:24 };

async function search(){
  const p = new URLSearchParams({
    q:state.q, dept:state.dept, category:state.category,
    min_amount:state.min, max_amount:state.max, year:state.year,
    limit:state.limit, offset:state.offset });
  history.replaceState(null,'','?'+p);            // 深链可分享
  const r = await fetch('./api/radar?'+p);
  const d = await r.json();
  renderStrip(d.analytics);                        // 总览带
  renderLayers(d);                                 // 四层卡片
}
/* 启动：GET ./api/overview → 渲染概览带 + 同步胶囊 + 热词榜
   破译：GET ./api/decode-grant?id=xxx → 抽屉
   同步：POST ./api/sync → 409 进入冷却倒计时；200 刷新 overview 并展示新增数 */
```

- 所有请求带 `AbortController`，新检索发起时取消旧请求，避免竞态错乱。
- `?q=` 深链启动：页面加载时若 URL 含参数，直接回填筛选并检索（供详情页 `?q=...` 带参跳入）。
- 无登录、无积分、无 SSE——本应用为纯查询型情报工具，交互复杂度刻意低于 Poster Studio。

---

## 十三、交付文件清单

| 文件 | 内容 |
|---|---|
| `cmd/college/nsfc-radar/web/index.html` | 单页骨架 + head 防 FOUC 内联脚本 |
| `cmd/college/nsfc-radar/web/radar.css` | tokens + 双主题 + 全部组件 + 响应式 + reduced-motion |
| `cmd/college/nsfc-radar/web/radar.js` | 状态机、API 层、主题、Strip 渲染、四层列表、破译抽屉、同步胶囊 |
| 内联 SVG | Logo 雷达图标、搜索、刷新、外链、DOI 图标（stroke 1.6 圆角端点） |

以上设计基于 `docs/nsfc-radar-plan.md` 既有 API 契约，无新增框架依赖，可直接进入开发整合阶段。
