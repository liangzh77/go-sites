# Poster Studio · 学术研究海报在线工作台 — 前端整体重设计方案

> 技术前提确认：纯原生 HTML5 + CSS3 + Vanilla ES6，零构建、零 CDN，全部图标内联线性 SVG，严格遵守 CSP（`script-src 'self' 'unsafe-inline'` 等），所有资源与接口使用 `./...` 相对路径。本方案中全部代码均为可直接落地的原生实现。

---

## 一、视觉概念（双主题情绪板）

| | ☀ 亮色 · **Editorial Academic Paper Studio** | ☾ 暗色 · **Deep Research Darkroom** |
|---|---|---|
| 意象 | 学术出版编辑室：温润纸张、油墨、蓝黑钢笔、铜版纸卡 | 深夜科研审稿台：墨蓝暗房、台灯下的纸稿、低辉光仪表 |
| 底色 | 暖白纸底 `#F6F4EF`，卡片 `#FDFCFA` | 墨蓝底 `#0D131C`，面板 `#131B27` |
| 主色 | 学术靛蓝 Academic Indigo `#2451B3` | 柔化靛蓝 `#8FB2F0`（降饱和防荧光） |
| 编辑色（微调模式） | 朱砂校订色 Cinnabar `#B04A1F`（红笔批注意象） | 暖铜 `#E39A6B` |
| 字体情绪 | 衬线标题（Source Serif / Noto Serif SC 回退栈）+ 人文无衬线正文 + 等宽数字/日志 | 同左，字重略降，行高略增 |
| 明令禁止 | 紫粉霓虹渐变、玻璃拟态滥用、大面积发光边框、AI 套壳插画 | 同左 |

**核心质感原则**：阴影用「纸面堆叠」式多层柔和投影；分割线用 1px 半透明墨色；强调用「下划线墨迹」「角标印章」而非发光；所有渐变仅出现在**进度轨道流光**与**海报配色预览**两处功能语义场景。

---

## 二、信息架构与整体布局

### 2.1 页面骨架（≥1280px 桌面）

```
┌──────────────────────────────────────────────────────────────┐
│ TopBar 56px: Logo·Poster Studio │ 积分胶囊 │ 头像/登录 │ ◐☀☾滑块 │
├──────────────────┬───────────────────────────────────────────┤
│ 左栏 384px        │ 右栏 弹性 · 审阅舞台                        │
│ ┌──────────────┐ │ ┌───────────────────────────────────────┐ │
│ │ 吸顶:         │ │ │ 舞台工具条: 适应|100%|150%|200% 滑块    │ │
│ │ Blueprint 沙盘│ │ │ 网格 标尺 全屏 │ A0 · 1189×841mm 徽章  │ │
│ ├──────────────┤ │ ├───────────────────────────────────────┤ │
│ │ 分段控制:      │ │ │                                       │ │
│ │ 新建 / 微调    │ │ │     Pan & Zoom Canvas Stage           │ │
│ │ (基准版本小卡) │ │ │     (海报 PDF 预览 / 空态 / 流水线)     │ │
│ ├──────────────┤ │ │                                       │ │
│ │ ① 论文来源     │ │ ├───────────────────────────────────────┤ │
│ │  链接|上传Tab │ │ │ 5-Stage Pipeline (运行时展开) + 日志窗  │ │
│ │ ② 引擎与画幅   │ │ └───────────────────────────────────────┘ │
│ │ ③ 配色与密度   │ │                                           │
│ │ ④ 徽章与备注   │ │        [管理后台] ← 右下固定 opacity .28   │
│ │ [生成按钮 CTA] │ │                                           │
│ ├──────────────┤ │                                           │
│ │ 我的项目/版本   │ │                                           │
│ └──────────────┘ │                                           │
└──────────────────┴───────────────────────────────────────────┘
```

- **左栏** `position: sticky` 顶部沙盘 + 其余分区独立滚动（`overscroll-behavior: contain`）。
- **右栏舞台**占据剩余空间，深色幕布底（两主题下均为深一档的中性色，突出纸稿）。
- 底部右侧固定管理入口（见 §8.4）。
- 登录/注册、积分流水、全屏灯箱均为 modal 层，统一管理 `z-index`（tokens 定义）。

### 2.2 视图状态机

| 状态 | 触发 | 左栏 | 舞台 |
|---|---|---|---|
| `idle-empty` | 首次进入未选版本 | 新建模式 | 空态插画 + Showcase 样片卡 |
| `idle-preview` | 选中项目版本/样片 | 可切微调 | Pan&Zoom 渲染 PDF 预览图 |
| `running` | POST /projects 或 /revisions 成功 | 表单禁用态 + Pipeline 展开 | Pipeline 占据舞台中心 |
| `revision` | 切到微调分段 | 基准版本小卡 + 提示词框 + 灵感胶囊 | 基准海报带「校订角标」 |

---

## 三、Design Tokens（精确值）

### 3.1 色彩

```css
:root {
  /* ── 亮色 · Editorial Paper Studio ── */
  --paper-0: #F6F4EF;            /* 页面底 */
  --paper-1: #FDFCFA;            /* 卡片 */
  --paper-2: #EFEDE6;            /* 凹陷/轨道 */
  --ink-1:   #1B2432;            /* 主文字 */
  --ink-2:   #4A5568;            /* 次文字 */
  --ink-3:   #8A93A3;            /* 弱文字/占位 */
  --line:    rgba(27,36,50,.12);
  --line-strong: rgba(27,36,50,.22);

  --accent:      #2451B3;        /* 学术靛蓝 */
  --accent-hover:#1D4196;
  --accent-soft: rgba(36,81,179,.10);
  --accent-ink:  #FFFFFF;

  --edit:        #B04A1F;        /* 微调朱砂 */
  --edit-hover:  #983D16;
  --edit-soft:   rgba(176,74,31,.10);

  --ok: #2E7D5B;  --warn: #B07908;  --err: #B3322B;
  --stage-bg: #E8E6DF;           /* 舞台幕布 */
  --stage-grid: rgba(27,36,50,.07);

  --shadow-card: 0 1px 2px rgba(27,36,50,.06), 0 4px 12px rgba(27,36,50,.06);
  --shadow-pop:  0 2px 6px rgba(27,36,50,.08), 0 12px 32px rgba(27,36,50,.14);
  --focus-ring: 0 0 0 3px rgba(36,81,179,.32);
}

[data-theme="dark"] {
  /* ── 暗色 · Deep Research Darkroom ── */
  --paper-0: #0D131C;
  --paper-1: #131B27;
  --paper-2: #0A0F16;
  --ink-1:   #E7EBF2;
  --ink-2:   #A6B1C2;
  --ink-3:   #5F6C80;
  --line:    rgba(231,235,242,.10);
  --line-strong: rgba(231,235,242,.20);

  --accent:      #8FB2F0;
  --accent-hover:#AAC4F6;
  --accent-soft: rgba(143,178,240,.14);
  --accent-ink:  #0D131C;

  --edit:        #E39A6B;
  --edit-hover:  #EFB08A;
  --edit-soft:   rgba(227,154,107,.14);

  --ok: #5BB892;  --warn: #D9A83F;  --err: #E06A5E;
  --stage-bg: #090E15;
  --stage-grid: rgba(231,235,242,.06);

  --shadow-card: 0 1px 2px rgba(0,0,0,.4), 0 6px 16px rgba(0,0,0,.35);
  --shadow-pop:  0 2px 8px rgba(0,0,0,.5), 0 16px 40px rgba(0,0,0,.5);
  --focus-ring: 0 0 0 3px rgba(143,178,240,.38);
}
```

### 3.2 海报配色方案（4 套枚举的沙盘/预览色板）

| palette | 主色 | 辅色 | 卡片底 | 语义 |
|---|---|---|---|---|
| `academic-blue` | `#2451B3` | `#7FA3E0` | `#F4F7FD` | 经典学会蓝 |
| `emerald-slate` | `#1F6E5C` | `#7DB5A8` | `#F2F8F6` | 墨绿石板 |
| `burgundy-warm` | `#8C2F39` | `#C98A90` | `#FBF4F4` | 酒红暖调 |
| `minimal-mono` | `#2A2F36` | `#9AA2AC` | `#F6F6F5` | 极简黑白 |

沙盘与选项按钮均用双角色板（主色块 60% + 辅色 40%）呈现，选中态见 §6.3。

### 3.3 字体 / 间距 / 圆角 / 动效

```css
:root {
  --font-ui: -apple-system, "Segoe UI", "PingFang SC", "Noto Sans SC", sans-serif;
  --font-serif: "Source Serif 4", "Noto Serif SC", Georgia, "Songti SC", serif;
  --font-mono: ui-monospace, "SF Mono", "JetBrains Mono", Menlo, Consolas, monospace;
  --fs-xs: 12px; --fs-sm: 13px; --fs-md: 14px; --fs-lg: 16px;
  --fs-xl: 20px; --fs-2xl: 26px;

  --sp-1: 4px; --sp-2: 8px; --sp-3: 12px; --sp-4: 16px;
  --sp-5: 24px; --sp-6: 32px; --sp-8: 48px;

  --r-sm: 6px; --r-md: 10px; --r-lg: 14px; --r-pill: 999px;

  /* 动效曲线：克制弹性，绝不 overshoot 过度 */
  --ease-spring: cubic-bezier(.34,1.4,.4,1);     /* 沙盘容器回弹 */
  --ease-out:    cubic-bezier(.22,.8,.3,1);
  --ease-inout:  cubic-bezier(.6,.05,.2,1);
  --dur-fast: 140ms; --dur-med: 260ms; --dur-slow: 460ms;

  --z-stage: 1; --z-sticky: 10; --z-topbar: 50;
  --z-fab: 60; --z-modal: 100; --z-toast: 120;
}

@media (prefers-reduced-motion: reduce) {
  :root { --dur-fast: 1ms; --dur-med: 1ms; --dur-slow: 1ms; }
  *, *::before, *::after { animation-duration: 1ms !important; animation-iteration-count: 1 !important; }
}
```

---

## 四、顶栏与三段主题滑块

### 4.1 HTML

```html
<header class="topbar">
  <a class="brand" href="./">
    <svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor"
         stroke-width="1.6" aria-hidden="true">
      <rect x="3" y="3" width="18" height="18" rx="2"/>
      <path d="M3 9h18M9 9v12"/>
    </svg>
    <span class="brand-name">Poster Studio</span>
    <span class="brand-sub">学术研究海报工作台</span>
  </a>
  <div class="topbar-right">
    <button class="credit-pill" id="creditPill" title="积分明细">
      <svg …diamond icon…></svg><span id="creditNum">—</span>
    </button>
    <button class="btn-ghost" id="authBtn">登录</button>
    <div class="theme-switch" role="radiogroup" aria-label="界面主题">
      <span class="theme-pill" aria-hidden="true"></span>
      <button role="radio" data-theme-opt="system" aria-checked="true">◐<span>跟随系统</span></button>
      <button role="radio" data-theme-opt="light"  aria-checked="false">☀<span>亮色</span></button>
      <button role="radio" data-theme-opt="dark"   aria-checked="false">☾<span>暗色</span></button>
    </div>
  </div>
</header>
```

### 4.2 滑块底衬 CSS

```css
.theme-switch {
  position: relative; display: grid; grid-template-columns: repeat(3, 1fr);
  padding: 3px; background: var(--paper-2); border-radius: var(--r-pill);
  border: 1px solid var(--line);
}
.theme-switch button {
  position: relative; z-index: 1; display: flex; gap: 5px; align-items: center;
  padding: 5px 12px; border: 0; background: none; cursor: pointer;
  font-size: var(--fs-sm); color: var(--ink-2); border-radius: var(--r-pill);
  transition: color var(--dur-med) var(--ease-out);
}
.theme-switch button[aria-checked="true"] { color: var(--ink-1); font-weight: 600; }
.theme-switch button:focus-visible { outline: none; box-shadow: var(--focus-ring); }
.theme-pill {
  position: absolute; top: 3px; bottom: 3px; left: 3px; width: 0;
  background: var(--paper-1); border-radius: var(--r-pill);
  box-shadow: var(--shadow-card), inset 0 0 0 1px var(--line);
  transition: transform var(--dur-med) var(--ease-spring),
              width var(--dur-med) var(--ease-spring);
}
```

### 4.3 零闪烁初始化 + 滑块定位 JS

```html
<!-- 必须内联在 <head> 最前，绘制前执行，杜绝 FOUC -->
<script>
(function () {
  var t = 'system';
  try { t = localStorage.getItem('ps-theme') || 'system'; } catch (e) {}
  var dark = t === 'dark' || (t === 'system' &&
    matchMedia('(prefers-color-scheme: dark)').matches);
  document.documentElement.dataset.theme = dark ? 'dark' : 'light';
  document.documentElement.dataset.themeOpt = t;
  document.documentElement.style.colorScheme = dark ? 'dark' : 'light';
})();
</script>
<script>
  // 主题切换：写 storage → 更新 dataset → 移动 pill
  function applyTheme(opt) {
    var dark = opt === 'dark' || (opt === 'system' &&
      matchMedia('(prefers-color-scheme: dark)').matches);
    document.documentElement.dataset.theme = dark ? 'dark' : 'light';
    document.documentElement.style.colorScheme = dark ? 'dark' : 'light';
    try { localStorage.setItem('ps-theme', opt); } catch (e) {}
    document.querySelectorAll('.theme-switch [role=radio]').forEach(function (b, i) {
      var on = b.dataset.themeOpt === opt;
      b.setAttribute('aria-checked', on);
      if (on) movePill(b);
    });
  }
  function movePill(btn) {
    var pill = document.querySelector('.theme-pill');
    pill.style.width = btn.offsetWidth + 'px';
    pill.style.transform = 'translateX(' + (btn.offsetLeft - 3) + 'px)';
  }
  // ResizeObserver 保证窗口/字号变化后 pill 不错位
  new ResizeObserver(function () {
    var cur = document.querySelector('.theme-switch [aria-checked="true"]');
    if (cur) movePill(cur);
  }).observe(document.querySelector('.theme-switch'));
  matchMedia('(prefers-color-scheme: dark)').addEventListener('change', function () {
    if ((localStorage.getItem('ps-theme') || 'system') === 'system') applyTheme('system');
  });
</script>
```

**主题切换过渡**：仅对背景/文字色做过渡，避免全局 `* { transition }` 性能陷阱：

```css
body, .topbar, .card, .panel, .stage { transition: background-color 260ms var(--ease-out), border-color 260ms var(--ease-out); }
h1,h2,h3,p,span,button { transition: color 260ms var(--ease-out); }
```

---

## 五、互动亮点 A · Live Poster Blueprint 迷你版式沙盘

### 5.1 规格

- 位于左栏**吸顶区**（`position: sticky; top: 0`），下方表单滚动时沙盘始终可见并带渐显底部分隔阴影。
- 沙盘是配置项 `orientation / columns / engine / palette / density / venueBadge` 的**纯函数渲染**，任何输入变化 → 沙盘 ≤1 帧内响应。

### 5.2 HTML 结构

```html
<div class="blueprint-wrap">
  <div class="blueprint" id="blueprint"
       data-orient="landscape" data-engine="tikzposter"
       style="--bp-main:#2451B3; --bp-sub:#7FA3E0; --bp-card:#F4F7FD;">
    <div class="bp-badge" id="bpBadge">NeurIPS</div>
    <div class="bp-title"></div>
    <div class="bp-cols" id="bpCols">
      <div class="bp-col"><i class="bp-block t"></i><i class="bp-block fig"></i>…</div>
      <!-- 列数由 JS 按 columns 渲染 -->
    </div>
  </div>
  <div class="bp-meta" id="bpMeta">A0 横版 · 3 栏 · tikzposter</div>
</div>
```

### 5.3 关键动态 CSS

```css
.blueprint {
  position: relative; margin: 0 auto; overflow: hidden;
  background: var(--bp-card);
  border: 1px solid var(--line); border-radius: var(--r-md);
  box-shadow: var(--shadow-card);
  width: 100%; max-width: 312px;
  aspect-ratio: 1.414 / 1;                    /* 横版 A 系 */
  transition: aspect-ratio var(--dur-slow) var(--ease-spring),
              max-width var(--dur-slow) var(--ease-spring),
              background-color var(--dur-med) var(--ease-out);
}
.blueprint[data-orient="portrait"] {
  aspect-ratio: 1 / 1.414; max-width: 208px;  /* 竖版收窄，等比弹性 */
}
.bp-title {
  height: 12%; margin: 6% 6% 4%;
  border-radius: 3px;
  background: linear-gradient(90deg, var(--bp-main) 62%, var(--bp-sub));
  transition: background var(--dur-med) var(--ease-out),
              border-radius var(--dur-med) var(--ease-out);
}
/* 引擎语义：tikzposter 圆角悬浮卡片 / beamerposter 平直色带 */
.blueprint[data-engine="beamerposter"] .bp-title { border-radius: 0; }
.blueprint[data-engine="beamerposter"] .bp-block { border-radius: 0; box-shadow: none; border-top: 3px solid var(--bp-main); }
.bp-cols { display: flex; gap: 4%; margin: 0 6%; height: 68%; }
.bp-col { flex: 1; display: flex; flex-direction: column; gap: 6%;
          animation: bpColIn var(--dur-slow) var(--ease-spring) both; }
.bp-col:nth-child(2){ animation-delay: 50ms } .bp-col:nth-child(3){ animation-delay: 100ms }
.bp-col:nth-child(4){ animation-delay: 150ms }
@keyframes bpColIn { from { opacity: 0; transform: translateY(6px) scale(.96); } }
.bp-block { border-radius: 3px; background: var(--paper-1, #fff);
            box-shadow: 0 1px 2px rgba(0,0,0,.10); border: 1px solid var(--line);
            flex: var(--h, 1); }
/* 密度语义：visual 图表大块少行 / balanced / detailed 文字行多 */
.blueprint[data-density="visual"]   .bp-block.txt { --h: .55; }
.blueprint[data-density="visual"]   .bp-block.fig { --h: 1.6; }
.blueprint[data-density="detailed"] .bp-block.txt { --h: 1.5; }
.blueprint[data-density="detailed"] .bp-block.fig { --h: .7; }
.bp-badge {
  position: absolute; top: 4px; right: 4px; z-index: 2;
  font-size: 9px; padding: 2px 6px; border-radius: var(--r-pill);
  background: var(--bp-main); color: #fff; letter-spacing: .02em;
  transition: background var(--dur-med) var(--ease-out);
}
.bp-badge:empty { display: none; }
```

### 5.4 响应式更新要点

- 监听所有配置控件 `change/input`，调用 `renderBlueprint(opts)`：
  - `columns` 变化：重建 `.bp-col` 列表，靠 `bpColIn` 逐列交错入场（不改列数的更新复用节点避免抖动）。
  - `palette` 变化：只改 `--bp-main/--bp-sub/--bp-card` 三个变量，由 CSS transition 完成丝滑渐变，**零重排**。
  - `venueBadge` 输入：`input` 事件节流到 120ms 实时回显徽章文字。
  - 下方 `bpMeta` 行同步拼接文案（含 paperSize 物理尺寸）。

---

## 六、互动亮点 B · Pan & Zoom Canvas 审阅舞台

### 6.1 结构与工具条

```html
<section class="stage" id="stage">
  <div class="stage-toolbar">
    <div class="seg" role="group" aria-label="缩放">
      <button data-zoom="fit" class="on">适应</button>
      <button data-zoom="1">100%</button>
      <button data-zoom="1.5">150%</button>
      <button data-zoom="2">200%</button>
    </div>
    <input type="range" class="zoom-slider" min="10" max="300" value="100"
           aria-label="缩放比例">
    <button id="gridBtn" aria-pressed="false" title="网格参考线">▦</button>
    <button id="rulerBtn" aria-pressed="true" title="尺寸标尺">📏</button>
    <button id="fsBtn" title="全屏灯箱">⛶</button>
    <span class="size-chip" id="sizeChip">A0 · 1189 × 841 mm</span>
  </div>
  <div class="stage-viewport" id="viewport" tabindex="0"
       aria-label="海报预览，使用方向键平移，加减键缩放">
    <div class="stage-canvas" id="canvas">
      <img class="poster-img" src="./showcase/attention-preview.png" alt="海报预览" draggable="false">
    </div>
    <div class="stage-grid-overlay" hidden></div>
    <div class="ruler ruler-x" id="rulerX"></div>
    <div class="ruler ruler-y" id="rulerY"></div>
  </div>
</section>
```

### 6.2 交互规范

| 操作 | 行为 |
|---|---|
| `Ctrl/Cmd + 滚轮` | 以**指针位置为锚点**缩放（10%–300%，步进 ×1.12），`preventDefault` |
| 双击 | fit ↔ 100% 切换，260ms 缓动动画 |
| 按住拖拽（zoom > fit） | pan，光标 `grab → grabbing`，带 90ms 惯性衰减；fit 状态下禁用并显示 `default` |
| `+ / -` 与方向键（viewport focus 时） | 键盘缩放 / 平移 40px（Shift ×4） |
| 适应按钮 | 计算 `min(vw/imgW, vh/imgH)` 并动画至 fit |
| 网格开关 | 叠加 `background-image` 线性渐变网格（随 zoom 缩放，10mm 物理间距换算） |
| 标尺开关 | 上下左缘毫米刻度尺，CSS `repeating-linear-gradient` 刻度 + JS 标注数字；随 pan/zoom 同步 transform |
| 全屏灯箱 | `requestFullscreen()` + 同一 canvas 迁移，ESC 还原 |
| 尺寸徽章 | 依 `paperSize+orientation` 显示 `A0 · 1189×841 mm` / `36×48 in` 等，切换时数字滚动动效（`@keyframes chipFlip`） |

### 6.3 核心变换 JS（单一 transform 源，避免抖动）

```js
const view = { x: 0, y: 0, k: 1 };          // 唯一状态源
let anim = null;
function apply() {
  canvas.style.transform =
    `translate3d(${view.x}px, ${view.y}px, 0) scale(${view.k})`;
  syncRulers(); updateSlider();
}
function animateTo(target, dur = 260) {     // 双击/按钮的缓动
  cancelAnimationFrame(anim);
  const t0 = performance.now(), from = { ...view };
  const step = (t) => {
    const p = Math.min(1, (t - t0) / dur), e = 1 - Math.pow(1 - p, 3);
    view.x = from.x + (target.x - from.x) * e;
    view.y = from.y + (target.y - from.y) * e;
    view.k = from.k + (target.k - from.k) * e;
    apply(); if (p < 1) anim = requestAnimationFrame(step);
  };
  anim = requestAnimationFrame(step);
}
viewport.addEventListener('wheel', (e) => {
  if (!e.ctrlKey && !e.metaKey) return;
  e.preventDefault();
  const rect = viewport.getBoundingClientRect();
  const px = e.clientX - rect.left, py = e.clientY - rect.top;
  const k2 = clamp(view.k * Math.pow(1.12, -e.deltaY / 100), .1, 3);
  // 锚点保持：缩放前后指针下的内容点不动
  view.x = px - (px - view.x) * (k2 / view.k);
  view.y = py - (py - view.y) * (k2 / view.k);
  view.k = k2; apply();
}, { passive: false });
// Pointer Events 拖拽（兼容触屏单指）
viewport.addEventListener('pointerdown', (e) => {
  if (!isPannable()) return;
  viewport.setPointerCapture(e.pointerId);
  /* 记录起点，pointermove 累加 view.x/y，pointerup 施加惯性 */
});
```

**性能约束**：预览图用 `image-rendering: auto` + `will-change: transform` 仅拖拽期间开启；标尺重绘节流至每帧一次；网格用 CSS 渐变而非 DOM 节点。

---

## 七、互动亮点 C · 5-Stage Live Pipeline 流水线

### 7.1 阶段定义与 SSE 映射

| # | 阶段 | 后端事件映射 |
|---|---|---|
| ① 拉取源码原图 | `job_upsert` status=`fetching` / log 前缀 `[fetch]` |
| ② 提炼公式图表 | status=`extracting` / `[extract]` |
| ③ 编排 LaTeX | status=`composing` / `[compose]` |
| ④ Tectonic 编译 | status=`compiling` / `[tectonic]` |
| ⑤ 视觉自检定稿 | status=`reviewing` / `[review]` |
| 终态 | `job_finished`（ok → 载入预览 + 下载卡；fail → 节点标红 + 日志定位） |

### 7.2 HTML

```html
<div class="pipeline" id="pipeline" hidden>
  <ol class="pipe-track">
    <li class="pipe-node" data-stage="0">
      <span class="pipe-dot"><i></i></span><span class="pipe-label">拉取源码原图</span>
    </li>
    <!-- ×5 -->
  </ol>
  <div class="pipe-rail"><div class="pipe-fill" id="pipeFill"></div></div>
  <button class="pipe-log-toggle" aria-expanded="false" aria-controls="pipeLog">
    终端日志 <svg class="chev">…</svg>
  </button>
  <pre class="pipe-log" id="pipeLog" tabindex="0" aria-live="polite"></pre>
</div>
```

### 7.3 动态 CSS

```css
.pipe-track { display: flex; justify-content: space-between; position: relative; }
.pipe-node { display: flex; flex-direction: column; align-items: center; gap: 6px; }
.pipe-dot {
  width: 22px; height: 22px; border-radius: 50%;
  border: 2px solid var(--line-strong); background: var(--paper-1);
  display: grid; place-items: center;
  transition: border-color var(--dur-med), background var(--dur-med);
}
.pipe-dot i { width: 8px; height: 8px; border-radius: 50%; background: transparent; }
/* 激活：呼吸脉冲（双层 ring，错峰） */
.pipe-node.active .pipe-dot { border-color: var(--accent); }
.pipe-node.active .pipe-dot i { background: var(--accent); animation: pulse 1.6s var(--ease-inout) infinite; }
.pipe-node.active .pipe-dot::after {
  content: ""; position: absolute; inset: -6px; border-radius: 50%;
  border: 2px solid var(--accent); opacity: 0;
  animation: ripple 1.6s var(--ease-out) infinite;
}
@keyframes pulse  { 50% { transform: scale(.62); } }
@keyframes ripple { 15% { opacity: .55; } 100% { transform: scale(1.5); opacity: 0; } }
.pipe-node.done .pipe-dot { border-color: var(--ok); background: var(--ok); }
.pipe-node.done .pipe-dot i { background: #fff; clip-path: polygon(14% 44%,0 60%,40% 100%,100% 16%,86% 2%,38% 70%); width:10px; height:10px; }
.pipe-node.fail .pipe-dot { border-color: var(--err); background: var(--err); }
/* 流光进度轨道：唯一允许的功能性渐变动画 */
.pipe-rail { height: 3px; margin: 12px 11px 0; background: var(--paper-2); border-radius: 2px; overflow: hidden; }
.pipe-fill {
  height: 100%; width: 0%; border-radius: 2px;
  background: linear-gradient(90deg, var(--accent) 0%, var(--accent) 55%, rgba(255,255,255,.85) 65%, var(--accent) 75%);
  background-size: 220% 100%;
  transition: width var(--dur-slow) var(--ease-inout);
  animation: shimmer 1.8s linear infinite;
}
@keyframes shimmer { to { background-position: -220% 0; } }
/* 日志窗 */
.pipe-log {
  max-height: 0; overflow: hidden; margin: 0;
  transition: max-height var(--dur-med) var(--ease-inout);
  font: 11px/1.65 var(--font-mono); color: var(--ink-2);
  background: var(--paper-2); border-radius: var(--r-sm);
}
.pipe-log.open { max-height: 180px; overflow-y: auto; padding: 10px 12px; margin-top: 10px; }
```

**进度推进**：`job_upsert` 阶段序号 n → `pipeFill.style.width = (n / 5 * 100) + '%'`，节点 0..n-1 置 `done`、n 置 `active`；`job_log` 追加行并自动滚底（用户上翻时暂停跟随，回底恢复）；`job_finished.ok` → 第五节点 600ms 后打勾，随后舞台淡出流水线、淡入 PDF 预览（`crossfade 300ms`）。

---

## 八、互动亮点 D · 新建态 vs 微调态（Revision Mode）

### 8.1 分段控制器

复用主题开关的 sliding-pill 模式（两段「新建学术海报 / 基于此版微调」），但进入微调态时：

- pill 颜色变量切换：`--seg-active-bg: var(--edit)`，面板整体焦点色 `--accent → --edit`（通过 `.panel[data-mode="revision"]` 作用域覆盖变量，所有派生色自动渐变）。
- 面板顶部滑入**基准版本小卡**（高度 0 → auto，`grid-template-rows: 0fr→1fr` 技巧平滑展开）：

```html
<div class="base-card" id="baseCard">
  <img class="base-thumb" src="" alt="基准海报缩略图">
  <div class="base-info">
    <strong id="baseTitle">Attention Is All You Need</strong>
    <span class="ver-badge" id="baseVer">v2</span>
    <span class="base-meta" id="baseMeta">a0 · 3栏 · academic-blue</span>
  </div>
  <button class="base-close" aria-label="退出微调模式">×</button>
</div>
```

- 主 CTA 文案与光晕切换：「✦ 生成学术海报」→「✎ 基于此版微调生成 v{n+1}」；`box-shadow: 0 0 0 0 edit-soft → 聚焦时 var(--focus-ring)` 换为 edit 色调。
- 提示词框下方**快捷改版灵感胶囊**（点击即填入 textarea 并聚焦）：

```html
<div class="hint-chips" role="group" aria-label="改版灵感">
  <button>换成 4 栏并突出方法图</button>
  <button>配色改为 burgundy-warm</button>
  <button>精简为 visual 密度</button>
  <button>加上 ACL 2025 徽章</button>
  <button>摘要改写成英文</button>
</div>
```

- 无基准版本时「基于此版微调」段 `disabled` 并附 tooltip「请先在下方选择一个版本，或使用示范样片」；Showcase 样片卡上提供「✎ 基于样片微调」直入口（调 `POST ./api/showcase/{id}/revisions`）。

### 8.2 变量作用域切换（关键技巧）

```css
.panel { --mode: var(--accent); --mode-soft: var(--accent-soft); }
.panel[data-mode="revision"] { --mode: var(--edit); --mode-soft: var(--edit-soft); }
.cta { background: var(--mode); transition: background var(--dur-med) var(--ease-out); }
.field:focus-within { box-shadow: 0 0 0 3px var(--mode-soft); }
```

---

## 九、其余组件规范（简表）

### 9.1 表单控件

| 控件 | 规格 |
|---|---|
| 来源 Tab（arXiv 链接 / 上传文件） | 下划线墨迹指示器滑动；上传态为虚线 dropzone，dragover 时边框实化 + 背景 `accent-soft`，显示文件名与大小，`accept=".pdf,.zip,.tar.gz,.tgz"` |
| 引擎选择 | 双卡 radio：tikzposter「圆角卡片风」/ beamerposter「平直色带风」，各带 48×32 迷你示意 SVG |
| 画幅/方向/栏数/密度 | 分段控制器（pill 滑块，同主题开关模式） |
| 配色 | 4 枚双角色板 radio，选中态 `outline: 2px solid var(--accent); outline-offset: 3px` + 左上角对勾印章 |
| venueBadge / extraNotes | 文本输入 / textarea（3 行，`maxlength` 计数器） |
| 提交 CTA | 高 44px，图标 + 文案 + 积分子文案（`-N 积分`，来自 `me.pricing`）；提交后进入 `running`：整表单 `aria-disabled`、CTA 变 spinner + 「排队中…/生成中…」，附「取消任务」次级按钮（调 `/api/jobs/{id}/cancel`） |

### 9.2 项目与版本列表

- 左栏底部「我的项目」手风琴：项目标题 + 状态点（queued/running/done/failed 四色）+ 版本链 `v1 → v2 → v3` 横向节点；点击版本 → 舞台载入其 `previewUrl`，并把它设为微调基准。
- 完成版本卡提供三键：**下载 PDF**（`./api` 返回的 url，`<a download>`）、**下载源码 .zip**、**基于此版微调**（直接切 revision 模式）。

### 9.3 登录 / 积分

- 邮箱验证码 modal：两步（输入邮箱 → 6 位验证码分格输入框，自动跳格、粘贴自动拆分）；`devCode` 存在时开发环境直接回填提示；409 `DEVICE_BOUND_OTHER` → 错误横幅「此设备已绑定其他邮箱（一机一号）」+ 显示 `deviceBoundEmail` 脱敏。
- 积分胶囊点击弹出流水抽屉（`recentLedger`）：正绿负红，时间相对化（「3 分钟前」）。

### 9.4 管理入口

```css
.admin-fab {
  position: fixed; right: 16px; bottom: 16px; z-index: var(--z-fab);
  font-size: var(--fs-xs); padding: 6px 12px; border-radius: var(--r-pill);
  background: var(--paper-1); border: 1px solid var(--line);
  color: var(--ink-3); opacity: .28; cursor: pointer;
  transition: opacity var(--dur-med) var(--ease-out), color var(--dur-med);
}
.admin-fab:hover, .admin-fab:focus-visible { opacity: 1; color: var(--ink-1); box-shadow: var(--shadow-pop); }
```

点击弹出管理员 modal（密码 → `/api/admin/login`）；成功后展示 overview 表格（设备/积分/任务槽位 `runningSlots/maxConcurrent`）、积分调整与设备解绑操作，均二次确认。

### 9.5 空态 / Toast / 加载

- 空态：衬线标题「从一篇论文，到一面墙。」+ 三张 Showcase 样片卡（缩略图 hover 抬升 `translateY(-3px)` + 阴影加深，提供「预览 / 下载 PDF / ✎ 基于样片微调」）。
- Toast：右下堆叠（避开 admin-fab，fab 置于 toast 之下层或左移），成功描边绿、失败描边红，4s 自动消失，可手动关闭。

---

## 十、移动端与窄屏适配

| 断点 | 布局 |
|---|---|
| ≥1280px | 左栏 384px 固定 + 右栏弹性 |
| 768–1279px | 左栏收窄至 320px；工具条缩放段折叠为滑块；blueprint 缩至 200px 宽 |
| <768px | 单栏 + **底部三段 Tab**「配置 / 预览 / 任务」：配置页全宽表单（沙盘降为表单顶部非吸顶），预览页全屏 stage（双指捏合缩放 + 单指拖拽，工具条悬浮半透明），任务页 pipeline + 项目列表。topbar 精简为 Logo + 主题滑块（滑块压缩为仅图标）。 |
| 通用 | `body { overflow-x: hidden }`，所有面板 `min-width: 0`；触摸目标 ≥40px；`Ctrl+滚轮` 在触屏退化为捏合（Pointer Events 双点缓存实现）。 |

---

## 十一、无障碍规范

1. ** reduced-motion**：全局时长 token 置 1ms（§3.3）；pipeline 脉冲/流光降级为静态进度填充；沙盘过渡降级为即时切换。
2. **键盘**：全站可见 `:focus-visible` 环（`--focus-ring`）；主题开关/分段控制器用 `role=radiogroup` + 方向键循环；舞台 viewport 可聚焦，方向键平移、`+/-` 缩放、`0` 复位 fit；modal 焦点陷阱 + ESC 关闭 + 返回焦点。
3. **语义**：pipeline 用 `<ol>` + `aria-current="step"`；日志 `aria-live="polite"`；表单全量 `<label for>`；配色 radio 附文字名（不单独依赖颜色）；缩放状态 `aria-live` 报读（「缩放 150%」）。
4. **对比度**：亮色正文 ≥7:1，暗色 ≥7:1；accent 按钮白字 ≥4.5:1；`ink-3` 仅用于装饰性文本。
5. **色彩无关性**：任务状态点同时配图标（✓/…/✕），密度/引擎差异同时体现在形状语义。

---

## 十二、SSE 接入要点（`./api/jobs/events`）

```js
function connectEvents() {
  const es = new EventSource(`./api/jobs/events?dt=${dt}&fp=${fp}`);
  es.addEventListener('snapshot',      e => hydrateJobs(JSON.parse(e.data)));
  es.addEventListener('worker_status', e => renderWorker(JSON.parse(e.data))); // 顶栏小圆点：online 绿/离线灰
  es.addEventListener('job_upsert',    e => upsertJob(JSON.parse(e.data)));    // → pipeline 阶段 + 列表状态点
  es.addEventListener('job_log',       e => appendLog(JSON.parse(e.data)));
  es.addEventListener('job_finished',  e => onJobFinished(JSON.parse(e.data)));// → 刷新 projects + 载入预览 + 积分胶囊数字滚动更新
  es.onerror = () => { /* EventSource 自动重连；超过 3 次显示「连接中断，重试中…」横幅 */ };
}
```

设备凭证：`localStorage` 存 `deviceToken`，`fp` 由 Canvas+UA+语言等生成稳定哈希；`GET ./api/me` 每次启动携带两请求头初始化顶栏与积分。

---

## 十三、交付清单

| 文件 | 内容 |
|---|---|
| `./index.html` | 单页骨架（含 head 防 FOUC 内联脚本） |
| `./styles.css` | tokens + 双主题 + 全部组件 + 响应式 + reduced-motion |
| `./app.js` | 状态机、API 层、SSE、主题、沙盘渲染、stage 变换、pipeline、revision 模式 |
| `./assets/icons.svg`（或逐处内联） | 线性图标集（stroke 1.6，圆角端点） |

以上设计全部基于既有 API 契约与枚举字段实现，无新增框架依赖，可直接进入开发整合阶段。
