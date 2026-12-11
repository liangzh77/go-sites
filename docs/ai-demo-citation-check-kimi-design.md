# AI Demo ·「高校 · 学生论文引用假文献核查」设计稿

> 交付范围：`/ai-demo/college/citation-check/index.html`、`citation.css`、`citation.js` 完整设计方案 + 首页「高校」分类卡片微缩封面。纯原生 HTML5 + CSS3 + ES6，零外部依赖，内联线性 SVG。

---

## 0. 文件结构与页面地图

```
/ai-demo/
├─ index.html                     ← 新增「高校」分类卡片（含 .shot 微缩封面）
└─ college/
   └─ citation-check/
      ├─ index.html               ← 本页
      ├─ citation.css
      └─ citation.js
```

**页面信息架构（单页四区块 + 页脚）：**

| 锚点 | 区块 | 内容 |
|---|---|---|
| `#top` | 顶栏 | 硬性契约 header，不动 |
| `#hero` | A · Hero | 眉标 / 主标题 / 三步机制条 / 双锚点按钮 |
| `#sample` | B · 教学样本 | 左「论文纸页」↔ 右「6 张证据卡」双向联动 + 状态筛选 |
| `#workbench` | C · 实时工作台 | Tab 输入（粘贴 / 上传）→ 隐私勾选 → 提交 → 结果仪表条 + 证据卡 + 反馈单 |
| `#boundary` | D · 方法边界 | 3 条边界卡 + 页脚 |

---

## 1. 布局方案（1440 / 768 / 375）

### 1.1 全局骨架

- 内容容器：`.wrap{max-width:1180px;margin:0 auto;padding:0 28px}`；768px 时 `padding:0 22px`；375px 时 `padding:0 16px`。
- 防横向溢出（回归测试硬指标）：所有栅格轨道一律 `minmax(0, 1fr)`；长字符串（DOI、URL）`overflow-wrap:anywhere`；`img,svg,textarea{max-width:100%}`；根元素不加 `overflow-x:hidden` 遮羞，靠子元素约束真实达标。

### 1.2 桌面 1440px

- **Hero**：左文右留白，最大行宽 720px；三步机制条横向单行（步骤间细箭头）。
- **样本区（核心）**：`.sample-grid` 双栏 `grid-template-columns: minmax(0,5fr) minmax(0,7fr); gap:32px`。
  - 左栏论文纸页 `position:sticky; top:84px; align-self:start`，最大高度 `calc(100vh - 108px)`，内部 `overflow:auto`（纸页自滚动，不撑页）。
  - 右栏证据卡单列流，卡片间距 18px。
- **工作台**：输入区单栏最大宽 860px 居中；结果区与样本区同宽栅格（结果只出右栏式单列卡，不再分栏，避免嵌套复杂）。

### 1.3 平板 768px

- 样本区退化为**上下结构**：论文纸页在上（取消 sticky，恢复正常流），证据卡在下；筛选胶囊横向可滚动（`overflow-x:auto; scrollbar-width:none`），不折行挤压。
- 三步机制条保持横向，字号降至 13px，箭头间距收紧。
- 工作台不变（本就单栏）。

### 1.4 手机 375px

- 全部单栏。Hero 主标题 26px/1.3；机制条改为**竖向三步**（左侧竖细线串联圆点，箭头旋转 90° 或省略为连线）。
- 论文纸页：正文 15px/1.8；引用角标胶囊保持 ≥ 28px 高可点（正文内联不破坏行距，用 `padding:0 5px; vertical-align:1px`）。
- 证据卡：卡片头允许两行（第一行 `[n]` + 徽章，第二行数据源微标签）；「声称 vs 实际」对比盒由左右双格**转为上下堆叠**（中间箭头旋转为 ↓）；字段差异表转为**键值堆叠**（`display:block`，每行字段名加粗前置）。
- 顶栏：`.brand` 15px、`.case-return` 13px，仍一行两端（flex + `white-space:nowrap`），`.case-return` `min-height:44px`。

---

## 2. Design Tokens（`citation.css` 开头）

### 2.1 基础变量（复用既有规范，仅补充本页所需）

```css
:root{
  /* —— 既有家族 token（与全站一致，重复声明保证单文件可测） —— */
  --bg:#fcfbf8; --ink:#1c1c1c; --muted:#6b675f;
  --line:#e8e6e1; --soft:#f5f3ee; --card:#ffffff;
  --grad:linear-gradient(135deg,#ff6b35 0%,#ff3d8b 50%,#7b61ff 100%);
  --accent:#b84e10;                       /* 暖棕橙强调（白底对比≈5.1:1，AA）*/
  --radius:16px; --radius-s:12px;
  --shadow:0 1px 2px rgba(0,0,0,.04),0 10px 30px rgba(0,0,0,.06);
  --serif:"Songti SC","Noto Serif CJK SC","Source Han Serif SC",Georgia,serif;
  --sans:-apple-system,BlinkMacSystemFont,"PingFang SC","Hiragino Sans GB",
         "Microsoft YaHei","Segoe UI",sans-serif;
  --mono:ui-monospace,SFMono-Regular,Menlo,Consolas,monospace;

  /* —— 五态徽章系统（ink 文字 / bg 浅底 / line 描边 / dot 色点）—— */
  --ok-ink:#1e6b3c;   --ok-bg:#edf5ee;   --ok-line:#bcd9c2;   /* ✓ 已核实   ≈5.9:1 */
  --risk-ink:#a02c1c; --risk-bg:#faefeb; --risk-line:#e6c2b4; /* ✕ 高度可疑 ≈6.7:1 */
  --warn-ink:#7a5200; --warn-bg:#fbf4df; --warn-line:#e7d49b; /* △ 信息有误 ≈6.3:1 */
  --quote-ink:#4636a6;--quote-bg:#f0eefa;--quote-line:#cbc4ea;/* ‽ 引述存疑 ≈8.2:1 */
  --rev-ink:#4b5866;  --rev-bg:#eff1f4;  --rev-line:#d4dae0;  /* ? 待复核   ≈7.3:1 */
}
```

> 五态文字色对其浅底均 **≥ 4.5:1（WCAG AA）**；徽章符号仅作冗余编码（色盲友好：颜色 + 符号 + 文字三通道），文字标签本身完整表意，符号缺字形（如 `‽` 个别字体缺）时回退不影响理解。

### 2.2 徽章映射表（开发对照）

| 状态 | class | 符号 | 文案 | 细分原因小签示例 |
|---|---|---|---|---|
| 已核实 | `.st-ok` | ✓ | 已核实 | — |
| 高度可疑 | `.st-risk` | ✕ | 高度可疑 | `DOI 张冠李戴` / `DOI 不存在 · 全库未检出` |
| 信息有误 | `.st-warn` | △ | 信息有误 | `年份与刊物不符` |
| 引述存疑 | `.st-quote` | ‽ | 引述存疑 | `真文献 · 正文数据失实` |
| 待人工复核 | `.st-rev` | ? | 待人工复核 | `中文期刊 · 需查知网/万方` |

---

## 3. `citation.css` 核心样式

```css
/* ============ 0. Reset & Guard ============ */
*,*::before,*::after{box-sizing:border-box}
html{scroll-behavior:smooth}
@media (prefers-reduced-motion:reduce){
  html{scroll-behavior:auto}
  *,*::before,*::after{animation-duration:.01ms!important;transition-duration:.01ms!important}
}
body{margin:0;background:var(--bg);color:var(--ink);font:15px/1.7 var(--sans);
     -webkit-font-smoothing:antialiased}
img,svg,textarea,video{max-width:100%}
a{color:var(--accent);text-decoration:none}
button{font:inherit;color:inherit;cursor:pointer;background:none;border:0}
:focus-visible{outline:2px solid var(--accent);outline-offset:2px;border-radius:4px}
.wrap{max-width:1180px;margin:0 auto;padding:0 28px}
.eyebrow{display:inline-flex;align-items:center;gap:8px;font-size:13px;
  letter-spacing:.08em;color:var(--muted)}
.eyebrow::before{content:"";width:8px;height:8px;border-radius:50%;background:var(--grad)}

/* ============ 1. 顶栏（契约结构，仅样式） ============ */
.case-nav{display:flex;align-items:center;justify-content:space-between;
  gap:12px;max-width:1180px;margin:0 auto;padding:10px 28px;
  border-bottom:1px solid var(--line);background:rgba(252,251,248,.9);
  position:sticky;top:0;z-index:50;backdrop-filter:blur(8px)}
.brand{display:inline-flex;align-items:center;gap:8px;font-weight:700;
  font-size:15px;color:var(--ink);white-space:nowrap;min-height:44px}
.brandmark{display:block;border-radius:6px}
.case-return{display:inline-flex;align-items:center;min-height:44px;
  padding:0 14px;font-size:13px;color:var(--muted);white-space:nowrap;
  border:1px solid var(--line);border-radius:999px;background:var(--card)}
.case-return:hover{color:var(--ink);border-color:#d8d4cc}
@media (max-width:560px){.case-nav{padding:8px 16px}.brand{font-size:14px}}

/* ============ 2. Hero ============ */
.hero{padding:72px 0 40px}
.hero h1{margin:14px 0 12px;font:700 40px/1.25 var(--sans);letter-spacing:-.01em;max-width:18em}
.hero h1 em{font-style:normal;color:var(--accent)}
.hero .sub{color:var(--muted);max-width:46em;margin:0 0 26px}
.mech{display:flex;align-items:center;flex-wrap:wrap;gap:10px 14px;
  padding:14px 18px;margin:0 0 28px;max-width:860px;
  background:var(--card);border:1px solid var(--line);border-radius:var(--radius);
  box-shadow:var(--shadow);font-size:13.5px;color:var(--ink)}
.mech li{list-style:none;display:flex;align-items:center;gap:8px}
.mech .num{display:inline-flex;align-items:center;justify-content:center;
  width:22px;height:22px;border-radius:50%;background:var(--soft);
  border:1px solid var(--line);font-size:12px;color:var(--muted);flex:none}
.mech .arr{color:#c9c4ba;flex:none}
.hero-cta{display:flex;flex-wrap:wrap;gap:12px}
.btn{display:inline-flex;align-items:center;justify-content:center;gap:8px;
  min-height:46px;padding:0 22px;border-radius:999px;font-size:14.5px;
  border:1px solid transparent;transition:transform .15s,box-shadow .15s}
.btn-ink{background:var(--ink);color:#fff}
.btn-ink:hover{transform:translateY(-1px);box-shadow:var(--shadow)}
.btn-ink[disabled]{opacity:.5;cursor:not-allowed;transform:none;box-shadow:none}
.btn-ghost{background:var(--card);border-color:var(--line);color:var(--ink)}
.btn-ghost:hover{border-color:#d0ccc2}
.btn-s{min-height:36px;padding:0 14px;font-size:13px}
@media (max-width:768px){
  .hero{padding:48px 0 32px}.hero h1{font-size:30px}
  .mech{font-size:13px}
}
@media (max-width:560px){
  .hero h1{font-size:26px}
  .mech{flex-direction:column;align-items:stretch;gap:10px;position:relative}
  .mech .arr{display:none}
  .mech li::after{content:""}   /* 竖向靠 padding 节奏即可 */
}

/* ============ 3. 样本区：双栏审稿台 ============ */
.section{padding:56px 0}
.section-head{margin-bottom:26px}
.section-head h2{margin:8px 0 6px;font-size:26px;letter-spacing:-.01em}
.section-head p{color:var(--muted);margin:0;max-width:52em}
.sample-grid{display:grid;grid-template-columns:minmax(0,5fr) minmax(0,7fr);
  gap:32px;align-items:start}
@media (max-width:1023px){.sample-grid{grid-template-columns:minmax(0,1fr)}}

/* —— 左：论文纸页 —— */
.paper{background:var(--card);border:1px solid var(--line);border-radius:var(--radius);
  box-shadow:var(--shadow);padding:34px 36px;position:sticky;top:84px;
  max-height:calc(100vh - 108px);overflow:auto}
@media (max-width:1023px){.paper{position:static;max-height:none;padding:26px 22px}}
.paper .ptag{display:inline-block;font-size:12px;color:var(--muted);
  border:1px dashed var(--line);border-radius:999px;padding:2px 10px;margin-bottom:14px}
.paper h3{font:600 20px/1.5 var(--serif);margin:0 0 4px}
.paper .pmeta{font-size:12.5px;color:var(--muted);margin-bottom:18px}
.paper p.body{font:15px/2 var(--serif);margin:0 0 14px;overflow-wrap:break-word;
  border-radius:8px;padding:2px 6px;margin-left:-6px;margin-right:-6px;
  transition:background .25s}
.paper p.body.is-lit{background:#fdf3e7}        /* 引用句高亮（暖橙浅底） */
.paper .refs{margin-top:22px;border-top:1px solid var(--line);padding-top:14px}
.paper .refs h4{font-size:13px;color:var(--muted);margin:0 0 10px;font-weight:600}
.paper .refs ol{margin:0;padding-left:0;list-style:none;font:12.5px/1.8 var(--serif)}
.paper .refs li{padding:4px 6px;border-radius:6px;overflow-wrap:anywhere}
.paper .refs li.is-lit{background:#fdf3e7}

/* —— 正文引用角标胶囊 —— */
.mark{display:inline-flex;align-items:center;gap:4px;vertical-align:2px;
  padding:0 6px;margin:0 1px;min-height:22px;border-radius:7px;
  font:600 12px/1 var(--mono);border:1px solid var(--line);
  background:var(--soft);color:var(--ink);transition:transform .15s}
.mark .dot{width:6px;height:6px;border-radius:50%;flex:none}
.mark:hover{transform:translateY(-1px)}
.mark.is-active{outline:2px solid var(--accent);outline-offset:1px}
.mark[data-st="ok"] .dot{background:var(--ok-ink)}
.mark[data-st="risk"] .dot{background:var(--risk-ink)}
.mark[data-st="warn"] .dot{background:var(--warn-ink)}
.mark[data-st="quote"] .dot{background:var(--quote-ink)}
.mark[data-st="rev"] .dot{background:var(--rev-ink)}
.mark[data-st="risk"]{border-color:var(--risk-line);background:var(--risk-bg)}

/* —— 右：筛选胶囊 —— */
.filters{display:flex;gap:8px;overflow-x:auto;padding:2px 2px 12px;
  scrollbar-width:none;margin-bottom:6px}
.filters::-webkit-scrollbar{display:none}
.fchip{flex:none;display:inline-flex;align-items:center;gap:6px;min-height:34px;
  padding:0 13px;border-radius:999px;border:1px solid var(--line);
  background:var(--card);font-size:13px;color:var(--muted);white-space:nowrap}
.fchip[aria-pressed="true"]{border-color:var(--ink);color:var(--ink);font-weight:600}
.fchip .n{font-family:var(--mono);font-size:12px}
.fchip[data-f="risk"][aria-pressed="true"]{border-color:var(--risk-ink);color:var(--risk-ink)}
/* 其余状态同理（ok/warn/quote/rev），用各自 *-ink 着色描边 */

/* ============ 4. 五态徽章 & 证据卡 ============ */
.badge{display:inline-flex;align-items:center;gap:6px;padding:3px 11px;
  border-radius:999px;font-size:12.5px;font-weight:600;border:1px solid;white-space:nowrap}
.badge .sym{font-weight:700}
.st-ok   {color:var(--ok-ink);   background:var(--ok-bg);   border-color:var(--ok-line)}
.st-risk {color:var(--risk-ink); background:var(--risk-bg); border-color:var(--risk-line)}
.st-warn {color:var(--warn-ink); background:var(--warn-bg); border-color:var(--warn-line)}
.st-quote{color:var(--quote-ink);background:var(--quote-bg);border-color:var(--quote-line)}
.st-rev  {color:var(--rev-ink);  background:var(--rev-bg);  border-color:var(--rev-line)}
.subtag{display:inline-block;font-size:12px;padding:1px 9px;border-radius:6px;
  border:1px dashed currentColor;opacity:.85;white-space:nowrap}

.card{background:var(--card);border:1px solid var(--line);border-left:3px solid var(--line);
  border-radius:var(--radius);box-shadow:var(--shadow);padding:20px 22px;
  margin-bottom:18px;scroll-margin-top:88px;transition:border-color .2s,box-shadow .2s}
.card.is-highlight{border-color:var(--accent);box-shadow:0 0 0 3px rgba(184,78,16,.12),var(--shadow)}
.card[data-st="ok"]{border-left-color:var(--ok-ink)}
.card[data-st="risk"]{border-left-color:var(--risk-ink)}
.card[data-st="warn"]{border-left-color:var(--warn-ink)}
.card[data-st="quote"]{border-left-color:var(--quote-ink)}
.card[data-st="rev"]{border-left-color:var(--rev-ink)}
.card-top{display:flex;flex-wrap:wrap;align-items:center;gap:8px;margin-bottom:12px}
.card-top .idx{font:700 13px/1 var(--mono);background:var(--soft);
  border:1px solid var(--line);border-radius:7px;padding:4px 7px}
.card-top .srcs{margin-left:auto;display:flex;gap:5px;flex-wrap:wrap}
.src{font:11px/1 var(--mono);color:var(--muted);border:1px solid var(--line);
  border-radius:5px;padding:3px 6px;background:var(--bg)}
.src.hit{color:var(--ok-ink);border-color:var(--ok-line)}
.src.miss{color:var(--risk-ink);border-color:var(--risk-line)}
.card .cit{font:14px/1.8 var(--serif);margin:0 0 4px;overflow-wrap:anywhere}
.card .said{font-size:13px;color:var(--muted);margin:0 0 14px;
  border-left:2px solid var(--line);padding-left:10px}
.card .said b{color:var(--ink);font-weight:600}

/* —— 证据块：声称 vs 实际（张冠李戴 / 引述存疑）—— */
.vs{display:grid;grid-template-columns:minmax(0,1fr) 28px minmax(0,1fr);
  gap:10px;align-items:stretch;margin:0 0 14px}
.vs .cell{border:1px solid var(--line);border-radius:var(--radius-s);
  padding:12px 14px;font-size:13px;line-height:1.7;overflow-wrap:anywhere}
.vs .cell h5{margin:0 0 5px;font-size:11.5px;letter-spacing:.06em;color:var(--muted);
  font-weight:600;text-transform:uppercase}
.vs .cell.truth{background:var(--soft);border-color:#dcd8cf}
.vs .cell.truth a{font-family:var(--mono);font-size:12.5px}
.vs .mid{display:flex;align-items:center;justify-content:center;color:#c9c4ba}
@media (max-width:560px){
  .vs{grid-template-columns:minmax(0,1fr)}
  .vs .mid svg{transform:rotate(90deg)}
}

/* —— 证据块：字段差异小表 —— */
.diff{width:100%;border-collapse:collapse;font-size:13px;margin:0 0 14px}
.diff th,.diff td{text-align:left;padding:8px 10px;border-bottom:1px solid var(--line);
  vertical-align:top;overflow-wrap:anywhere}
.diff th{font-size:11.5px;letter-spacing:.06em;color:var(--muted);font-weight:600}
.diff td.bad{background:var(--warn-bg);color:var(--warn-ink);font-weight:600;border-radius:4px}
@media (max-width:560px){
  .diff thead{display:none}
  .diff tr{display:block;border-bottom:1px solid var(--line);padding:6px 0}
  .diff td{display:block;border:0;padding:3px 0}
  .diff td::before{content:attr(data-th);display:inline-block;min-width:4.5em;
    color:var(--muted);font-size:12px;margin-right:8px}
}

/* —— 证据块：待人工复核提示 —— */
.notebox{display:flex;gap:10px;align-items:flex-start;background:var(--rev-bg);
  border:1px solid var(--rev-line);border-radius:var(--radius-s);
  padding:12px 14px;font-size:13px;color:var(--rev-ink);margin:0 0 14px}

/* —— 卡片底栏：教师行动 —— */
.card-foot{display:flex;flex-wrap:wrap;gap:10px;align-items:center;
  border-top:1px solid var(--line);padding-top:12px}
.card-foot .ask{font-size:13px;color:var(--muted);flex:1 1 260px}
.card-foot .ask b{color:var(--ink);font-weight:600}
.mini{display:inline-flex;align-items:center;gap:6px;min-height:34px;padding:0 12px;
  border-radius:8px;border:1px solid var(--line);background:var(--card);
  font-size:12.5px;color:var(--ink)}
.mini:hover{border-color:#d0ccc2}

/* ============ 5. 工作台 ============ */
.wb{background:var(--card);border:1px solid var(--line);border-radius:var(--radius);
  box-shadow:var(--shadow);max-width:900px;margin:0 auto;overflow:hidden}
.wb-tabs{display:flex;border-bottom:1px solid var(--line)}
.wb-tab{flex:1;padding:14px 10px;font-size:14px;color:var(--muted);
  border-bottom:2px solid transparent;background:var(--soft)}
.wb-tab[aria-selected="true"]{color:var(--ink);font-weight:600;
  border-bottom-color:var(--ink);background:var(--card)}
.wb-body{padding:22px}
.samples-bar{display:flex;flex-wrap:wrap;gap:8px;margin-bottom:12px}
.ta{width:100%;min-height:220px;resize:vertical;border:1px solid var(--line);
  border-radius:var(--radius-s);padding:14px;font:13.5px/1.8 var(--mono);
  background:var(--bg);color:var(--ink)}
.ta-count{display:flex;justify-content:flex-end;font-size:12px;color:var(--muted);
  font-family:var(--mono);margin-top:6px}
.drop{border:1.5px dashed #d8d4cc;border-radius:var(--radius-s);padding:34px 20px;
  text-align:center;color:var(--muted);font-size:13.5px;background:var(--bg)}
.drop.is-over{border-color:var(--accent);background:#fdf3e7;color:var(--ink)}
.filechip{display:flex;align-items:center;gap:10px;margin-top:12px;padding:10px 14px;
  border:1px solid var(--line);border-radius:var(--radius-s);background:var(--card);
  font-size:13px}
.filechip .sz{color:var(--muted);font-family:var(--mono);font-size:12px}
.privacy{margin:16px 0 12px;padding:13px 15px;background:var(--soft);
  border:1px solid var(--line);border-radius:var(--radius-s);
  font-size:12.5px;color:var(--muted);line-height:1.8}
.consent{display:flex;gap:10px;align-items:flex-start;font-size:13.5px;margin:0 0 16px}
.consent input{width:18px;height:18px;margin-top:2px;accent-color:var(--ink);flex:none}
.submit-row{display:flex;flex-wrap:wrap;align-items:center;gap:12px}
.runstat{font-size:13px;color:var(--muted);display:inline-flex;align-items:center;gap:8px}
.spin{width:14px;height:14px;border-radius:50%;flex:none;
  border:2px solid var(--line);border-top-color:var(--accent);
  animation:rot .8s linear infinite}
@keyframes rot{to{transform:rotate(360deg)}}

/* 模型状态指示 */
.modelstat{display:inline-flex;align-items:center;gap:8px;font-size:12.5px;
  color:var(--muted);border:1px solid var(--line);background:var(--card);
  border-radius:999px;padding:5px 12px}
.modelstat .pulse{width:8px;height:8px;border-radius:50%;background:var(--ok-ink);
  animation:pulse 2s infinite}
@keyframes pulse{0%,100%{box-shadow:0 0 0 0 rgba(30,107,60,.35)}
  50%{box-shadow:0 0 0 5px rgba(30,107,60,0)}}

/* ============ 6. 结果区 ============ */
.result{max-width:900px;margin:26px auto 0}
.empty{border:1.5px dashed var(--line);border-radius:var(--radius);
  padding:44px 24px;text-align:center;color:var(--muted);font-size:13.5px}
.meter{display:flex;flex-wrap:wrap;align-items:center;gap:8px;
  padding:14px 16px;margin-bottom:18px;background:var(--card);
  border:1px solid var(--line);border-radius:var(--radius);box-shadow:var(--shadow)}
.meter .total{font-size:14px;font-weight:600;margin-right:6px}
.meter .grow{flex:1}
.feedback details{margin-top:8px}
.feedback summary{cursor:pointer;font-size:13.5px;color:var(--accent);padding:10px 0}
.feedback textarea{width:100%;min-height:220px;border:1px solid var(--line);
  border-radius:var(--radius-s);padding:14px;font:13px/1.8 var(--mono);
  background:var(--bg);color:var(--ink)}

/* ============ 7. 边界卡 / 页脚 / Toast ============ */
.bounds{display:grid;grid-template-columns:repeat(3,minmax(0,1fr));gap:18px}
@media (max-width:900px){.bounds{grid-template-columns:minmax(0,1fr)}}
.bound{background:var(--card);border:1px solid var(--line);border-radius:var(--radius);
  padding:20px;font-size:13.5px;color:var(--muted);line-height:1.8}
.bound h3{font-size:14.5px;color:var(--ink);margin:0 0 8px}
.bound .bn{display:inline-flex;width:24px;height:24px;border-radius:50%;
  background:var(--soft);border:1px solid var(--line);align-items:center;
  justify-content:center;font-size:12px;margin-right:8px;color:var(--muted)}
footer.site{border-top:1px solid var(--line);margin-top:64px;padding:28px 0 40px;
  color:var(--muted);font-size:12.5px;text-align:center}
.toast{position:fixed;left:50%;bottom:28px;transform:translateX(-50%) translateY(20px);
  background:var(--ink);color:#fff;font-size:13.5px;padding:11px 20px;border-radius:999px;
  box-shadow:var(--shadow);opacity:0;pointer-events:none;transition:.25s;z-index:99;
  max-width:calc(100vw - 32px);text-align:center}
.toast.show{opacity:1;transform:translateX(-50%) translateY(0)}
```

---

## 4. 关键 HTML 结构

### 4.1 顶栏（契约，原样）

```html
<header class="nav case-nav">
  <a class="brand" href="../../#college"><img class="brandmark" src="../../logo.svg" width="26" height="26" alt="">AI Demo</a>
  <a class="case-return" href="../../#college">← 全部案例</a>
</header>
```

### 4.2 Hero（区块 A）

```html
<section class="hero wrap" id="hero">
  <span class="eyebrow">高校教学 · 论文引用核查</span>
  <h1>格式看着全对，<br><em>这篇文献真的存在吗？</em></h1>
  <p class="sub">AI 负责拆引文、跑数据库，程序逐条比对 Crossref / OpenAlex / DOI 权威记录，
    把「张冠李戴的 DOI、编造的条目、真文献假引述」变成可核对的证据清单——结论由你下。</p>

  <ol class="mech" aria-label="核查机制">
    <li><span class="num">1</span>AI 拆解引文与正文论断</li>
    <li class="arr" aria-hidden="true">→</li>
    <li><span class="num">2</span>Crossref / OpenAlex / DOI 实时查库</li>
    <li class="arr" aria-hidden="true">→</li>
    <li><span class="num">3</span>输出差异证据与追问清单（教师复核）</li>
  </ol>

  <div class="hero-cta">
    <a class="btn btn-ink" href="#workbench">核查我的论文片段 ↓</a>
    <a class="btn btn-ghost" href="#sample">先看一份典型样本 ↓</a>
  </div>
</section>
```

### 4.3 样本区（区块 B）—— 双栏联动

```html
<section class="section wrap" id="sample" aria-labelledby="sampleH">
  <div class="section-head">
    <span class="eyebrow">教学模拟样本 · 预置查证结果</span>
    <h2 id="sampleH">一篇课程论文，6 条文献，5 种结局</h2>
    <p>点击正文中的引用角标，右侧自动定位对应的查库证据卡；也可以按状态筛选。</p>
  </div>

  <div class="sample-grid">
    <!-- 左栏：论文纸页 -->
    <article class="paper" aria-label="学生论文节选">
      <span class="ptag">学生论文节选（模拟）</span>
      <h3>生成式 AI 辅助高校课程学习的教学反思</h3>
      <div class="pmeta">课程论文 · 节选第 2、3 节 · 参考文献 6 条</div>

      <p class="body" id="para">
        ……生成式人工智能已被证明能显著改变知识生产方式
        <button class="mark" data-ref="1" data-st="ok" aria-label="文献1，已核实，查看核查证据"><span class="dot"></span>[1]</button>。
        Li 与 Wang 的跨校区研究表明，AI 辅助写作组的成绩显著优于对照组
        <button class="mark" data-ref="2" data-st="risk" aria-label="文献2，高度可疑，查看核查证据"><span class="dot"></span>[2]</button>；
        Chen 等人的元分析进一步支持了这一结论
        <button class="mark" data-ref="3" data-st="risk" aria-label="文献3，高度可疑，查看核查证据"><span class="dot"></span>[3]</button>。
      </p>
      <p class="body">
        大语言模型的少样本能力为个性化学习提供了新路径
        <button class="mark" data-ref="4" data-st="warn" aria-label="文献4，信息有误，查看核查证据"><span class="dot"></span>[4]</button>。
        Vaswani 等人在一项 1,200 名本科生的对照实验中发现，AI 辅助组写作成绩提升 37%
        <button class="mark" data-ref="5" data-st="quote" aria-label="文献5，引述存疑，查看核查证据"><span class="dot"></span>[5]</button>。
        国内学界亦对生成式 AI 融入高校教学的路径展开了讨论
        <button class="mark" data-ref="6" data-st="rev" aria-label="文献6，待人工复核，查看核查证据"><span class="dot"></span>[6]</button>。
      </p>

      <div class="refs">
        <h4>参考文献</h4>
        <ol>
          <li data-refli="1">[1] Zawacki-Richter O, et al. Systematic review of research on artificial intelligence applications in higher education. <i>Int J Educ Technol High Educ</i>, 2019, 16:39. DOI:10.1186/s41239-019-0171-0</li>
          <li data-refli="2">[2] Li M, Wang Y. Generative AI and college writing: a multi-campus study. <i>Nat Hum Behav</i>, 2023. DOI:10.1038/nature14539</li>
          <li data-refli="3">[3] Chen X, et al. Large language models improve argumentative writing in Chinese universities. <i>J AI Educ</i>, 2024, 12(3):45-61. DOI:10.1007/s40993-024-03821-x</li>
          <li data-refli="4">[4] Brown T, et al. Language models are few-shot learners. <i>J Mach Learn Res</i>, 2024.</li>
          <li data-refli="5">[5] Vaswani A, et al. Attention is all you need. <i>NeurIPS</i>, 2017.</li>
          <li data-refli="6">[6] 王雪梅, 陈丽. 生成式人工智能融入高校教学的实践路径. <i>现代教育技术</i>, 2022, 32(5):88-95.</li>
        </ol>
      </div>
    </article>

    <!-- 右栏：证据卡列表 -->
    <div>
      <div class="filters" role="group" aria-label="按核查状态筛选">
        <button class="fchip" data-f="all"   aria-pressed="true">全部 <span class="n">6</span></button>
        <button class="fchip" data-f="risk"  aria-pressed="false">高度可疑 <span class="n">2</span></button>
        <button class="fchip" data-f="warn"  aria-pressed="false">信息有误 <span class="n">1</span></button>
        <button class="fchip" data-f="quote" aria-pressed="false">引述存疑 <span class="n">1</span></button>
        <button class="fchip" data-f="rev"   aria-pressed="false">待人工复核 <span class="n">1</span></button>
        <button class="fchip" data-f="ok"    aria-pressed="false">已核实 <span class="n">1</span></button>
      </div>
      <p class="sr-only" aria-live="polite" id="filterStat"></p>
      <div id="cardList"><!-- 6 张证据卡，见 4.4 --></div>
    </div>
  </div>
</section>
```

> 补一条 `.sr-only` 工具类（视觉隐藏、读屏可读）：`position:absolute;width:1px;height:1px;overflow:hidden;clip:rect(0 0 0 0);white-space:nowrap`。

### 4.4 五类差异化证据卡

**[2] 高度可疑 · DOI 张冠李戴：**

```html
<article class="card" data-st="risk" id="card-2" tabindex="-1" aria-labelledby="c2h">
  <div class="card-top">
    <span class="idx" id="c2h">[2]</span>
    <span class="badge st-risk"><span class="sym" aria-hidden="true">✕</span>高度可疑</span>
    <span class="subtag st-risk">DOI 张冠李戴</span>
    <span class="srcs"><span class="src hit">Crossref</span><span class="src hit">OpenAlex</span><span class="src hit">DOI.org</span></span>
  </div>
  <p class="cit">Li M, Wang Y. Generative AI and college writing: a multi-campus study. <i>Nat Hum Behav</i>, 2023. DOI:10.1038/nature14539</p>
  <p class="said">正文引述：「Li 与 Wang 的跨校区研究表明，AI 辅助写作组的成绩显著优于对照组」</p>

  <div class="vs">
    <div class="cell">
      <h5>论文声称的文献</h5>
      《Generative AI and college writing: a multi-campus study》· 标注发表于 <i>Nature Human Behaviour</i>, 2023
    </div>
    <div class="mid" aria-hidden="true">
      <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M5 12h14M13 6l6 6-6 6"/></svg>
    </div>
    <div class="cell truth">
      <h5>该 DOI 实际指向</h5>
      《Deep learning》· LeCun, Bengio &amp; Hinton · <i>Nature</i>, 2015<br>
      <a href="https://doi.org/10.1038/nature14539" target="_blank" rel="noopener">10.1038/nature14539 ↗</a>
    </div>
  </div>

  <div class="card-foot">
    <p class="ask"><b>建议追问：</b>请提供该文原文 PDF 首页。所给 DOI 实际对应 2015 年 Nature 综述《Deep learning》，与所引标题不符，可能是粘贴错 DOI，也可能需要更换引用来源。</p>
    <button class="mini" data-copy="2">复制此条反馈</button>
    <a class="mini" href="https://doi.org/10.1038/nature14539" target="_blank" rel="noopener">核对 DOI ↗</a>
  </div>
</article>
```

**[4] 信息有误 · 年份与刊物不符（字段差异表）：**

```html
<article class="card" data-st="warn" id="card-4" tabindex="-1">
  <div class="card-top">
    <span class="idx">[4]</span>
    <span class="badge st-warn"><span class="sym" aria-hidden="true">△</span>信息有误</span>
    <span class="subtag st-warn">年份与刊物不符</span>
    <span class="srcs"><span class="src hit">Crossref</span><span class="src hit">OpenAlex</span></span>
  </div>
  <p class="cit">Brown T, et al. Language models are few-shot learners. <i>J Mach Learn Res</i>, 2024.</p>
  <table class="diff">
    <thead><tr><th>字段</th><th>学生所写</th><th>权威库记录</th></tr></thead>
    <tbody>
      <tr><td data-th="字段">标题</td><td data-th="学生所写">Language models are few-shot learners</td><td data-th="权威库记录">一致 ✓</td></tr>
      <tr><td data-th="字段">年份</td><td data-th="学生所写" class="bad">2024</td><td data-th="权威库记录" class="bad">2020（NeurIPS 2020）</td></tr>
      <tr><td data-th="字段">载体</td><td data-th="学生所写" class="bad">J. Mach. Learn. Res.</td><td data-th="权威库记录" class="bad">Advances in Neural Information Processing Systems 33</td></tr>
    </tbody>
  </table>
  <div class="card-foot">
    <p class="ask"><b>建议追问：</b>文献真实存在，但年份与发表载体均需更正为权威记录，请核对参考文献导出源后修改。</p>
    <button class="mini" data-copy="4">复制此条反馈</button>
  </div>
</article>
```

**[5] 引述存疑 · 真文献假引述：**

```html
<article class="card" data-st="quote" id="card-5" tabindex="-1">
  <div class="card-top">
    <span class="idx">[5]</span>
    <span class="badge st-quote"><span class="sym" aria-hidden="true">‽</span>引述存疑</span>
    <span class="subtag st-quote">真文献 · 正文数据失实</span>
    <span class="srcs"><span class="src hit">Crossref</span><span class="src hit">OpenAlex</span></span>
  </div>
  <p class="cit">Vaswani A, et al. Attention is all you need. <i>NeurIPS</i>, 2017. <b style="color:var(--ok-ink)">（文献本身已核实 ✓）</b></p>
  <div class="vs">
    <div class="cell"><h5>学生正文声称</h5>「1,200 名本科生对照实验中，AI 辅助组写作成绩提升 37%」</div>
    <div class="mid" aria-hidden="true"><svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M5 12h14M13 6l6 6-6 6"/></svg></div>
    <div class="cell truth"><h5>原论文真实内容</h5>该文提出 Transformer 架构，研究对象为机器翻译任务（WMT 2014 英德/英法），<b>不含任何高校写作实验或本科生样本</b>。</div>
  </div>
  <div class="card-foot">
    <p class="ask"><b>建议追问：</b>该实验数据的实际出处是哪一篇？请提供原始文献或删除该论断。引用真实文献支撑其并未包含的数据，同样需要更正。</p>
    <button class="mini" data-copy="5">复制此条反馈</button>
  </div>
</article>
```

**[3] / [6] / [1] 要点（结构相同，差异说明）：**

- **[3] 高度可疑 · 全库未检出**：`.srcs` 三个微标签全部 `.miss`；证据块用 `.notebox`（risk 配色）写明「Crossref / OpenAlex / DOI.org 均未检出该 DOI 与标题；该刊名 Journal of AI in Education 未检索到对应 ISSN」，话术：「请提供原文链接或 PDF，以确认该文献真实存在」。
- **[6] 待人工复核**：证据块为 `.notebox`（rev 配色）——「中文期刊，无国际 DOI；开放学术库未收录属正常范围，<b>不代表文献有问题</b>，请移步知网/万方核对」，附按钮 `<button class="mini" data-cn="王雪梅 生成式人工智能 现代教育技术 2022">复制知网检索词</button>`。
- **[1] 已核实**：证据块为一行成功提示（ok 配色 `.notebox`）：「DOI 有效，标题 / 作者 / 年份 / 刊名与 Crossref 记录一致。」无追问话术，底栏仅「复制此条反馈」。

### 4.5 实时工作台（区块 C）

```html
<section class="section wrap" id="workbench" aria-labelledby="wbH">
  <div class="section-head" style="display:flex;flex-wrap:wrap;align-items:flex-end;gap:14px">
    <div style="flex:1;min-width:240px">
      <span class="eyebrow">Live Workbench</span>
      <h2 id="wbH">实时核查论文引用</h2>
      <p>粘贴论文片段或上传文档，现场连接权威开放学术库逐条核对。</p>
    </div>
    <span class="modelstat" id="modelStatus" role="status">
      <span class="pulse" aria-hidden="true"></span>
      核查引擎：Ollama Cloud · deepseek-v4.1-flash ＋ Crossref / OpenAlex
    </span>
  </div>

  <div class="wb">
    <div class="wb-tabs" role="tablist" aria-label="输入方式">
      <button class="wb-tab" role="tab" id="tab-paste" aria-selected="true"  aria-controls="panel-paste">粘贴论文片段或参考文献</button>
      <button class="wb-tab" role="tab" id="tab-file"  aria-selected="false" aria-controls="panel-file" tabindex="-1">上传论文文档</button>
    </div>

    <div class="wb-body">
      <div id="panel-paste" role="tabpanel" aria-labelledby="tab-paste">
        <div class="samples-bar">
          <button class="btn btn-ghost btn-s" id="fillA">填入测试样例 A（含伪造/错位 DOI）</button>
          <button class="btn btn-ghost btn-s" id="fillB">填入测试样例 B（含乱引数据与中文文献）</button>
        </div>
        <textarea class="ta" id="srcText" maxlength="12000"
          placeholder="建议同时粘贴正文段落 + 文末参考文献；也可以只粘贴参考文献列表……"></textarea>
        <div class="ta-count"><span id="charN">0</span> / 12000 字</div>
      </div>

      <div id="panel-file" role="tabpanel" aria-labelledby="tab-file" hidden>
        <div class="drop" id="drop">
          拖拽文件到此处，或 <label for="file" style="color:var(--accent);cursor:pointer;text-decoration:underline">点击选择文件</label>
          <input type="file" id="file" accept=".docx,.txt,.md,.bib" hidden>
          <div style="margin-top:8px;font-size:12px">支持 .docx / .txt / .md / .bib，单个文件最大 4MB</div>
        </div>
        <div class="filechip" id="filechip" hidden>
          <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6" aria-hidden="true"><path d="M14 3H6a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V9z"/><path d="M14 3v6h6"/></svg>
          <span id="fname">论文.docx</span><span class="sz" id="fsize">128 KB</span>
          <button class="mini" id="fremove" style="margin-left:auto">移除</button>
        </div>
      </div>

      <div class="privacy">
        提交前请先删去学生姓名、学号等个人信息。本站不保存论文原文与上传文件；
        仅将提取出的书目元数据发送至 Crossref / OpenAlex / DOI.org / PubMed 公开接口核验。
      </div>
      <label class="consent">
        <input type="checkbox" id="consent">
        <span>同意将本次文本发送至模型服务提取引文，并向公开学术数据库查询书目信息</span>
      </label>
      <div class="submit-row">
        <button class="btn btn-ink" id="run" disabled>开始核查文献</button>
        <button class="btn btn-ghost" id="clear">清空</button>
        <span class="runstat" id="runStat" aria-live="polite"></span>
      </div>
    </div>
  </div>

  <div class="result" id="liveResult" aria-live="polite">
    <div class="empty" id="resultEmpty">核查结果将在这里逐条呈现——每条文献一张证据卡，只陈述检索到的记录与差异，结论由你判断。</div>
  </div>
</section>
```

**结果完成态结构（JS 渲染进 `#liveResult`）：**

```html
<div class="meter" role="group" aria-label="核查汇总与筛选">
  <span class="total">共核查 8 条文献</span>
  <button class="fchip" aria-pressed="true">全部 8</button>
  <button class="fchip" data-f="risk" aria-pressed="false">高度可疑 2</button>
  <!-- …按需渲染有计数的状态… -->
  <span class="grow"></span>
  <button class="btn btn-ink btn-s" id="copyReport">复制给学生的核查反馈单</button>
</div>
<div id="liveCards"><!-- 复用 .card 结构渲染 --></div>
<div class="feedback">
  <details>
    <summary>预览 / 编辑《给学生的文献核查反馈清单》</summary>
    <textarea id="reportText">同学你好，已对你提交的论文参考文献做逐条检索核对，请按以下清单核对或补充材料（本清单仅陈述数据库检索结果，具体认定以师生沟通为准）：

[2] 所标 DOI 10.1038/nature14539 实际指向《Deep learning》(Nature, 2015)，与你所引标题不符。请提供该文原文 PDF 首页，或更正引用来源。
[4] 文献真实存在，但年份应为 2020、载体应为 NeurIPS 2020 论文集，请更正。
……</textarea>
    <div style="display:flex;gap:10px;margin-top:10px">
      <button class="btn btn-ink btn-s" id="copyReport2">复制反馈单</button>
    </div>
  </details>
</div>
```

### 4.6 区块 D + 页脚 + Toast

```html
<section class="section wrap" id="boundary" aria-labelledby="bdH">
  <div class="section-head">
    <span class="eyebrow">方法与边界</span>
    <h2 id="bdH">查证讲证据，定性留给人</h2>
  </div>
  <div class="bounds">
    <div class="bound"><h3><span class="bn">1</span>收录范围边界</h3>
      核对基于 Crossref / OpenAlex / DOI.org / PubMed 等开放学术库。无国际 DOI 的中文期刊未检出属正常范围，一律标记「待人工复核」，请前往知网/万方核对，不据此判定问题。</div>
    <div class="bound"><h3><span class="bn">2</span>年份浮动边界</h3>
      Online First 与正式刊出跨年 1 年是正常出版现象，年份差异在 ±1 年内仅提示、不计入「信息有误」。</div>
    <div class="bound"><h3><span class="bn">3</span>处置建议边界</h3>
      工具只提供检索证据与差异。发现疑点后，建议通过「要求学生提交原文 PDF + 课堂或答辩追问核心方法与数据出处」进一步确认，不单凭工具结果定性。</div>
  </div>
</section>

<footer class="site">
  <div class="wrap">AI Demo · 高校论文引用核查 — 证据来自公开学术数据库，结论由教师复核作出。</div>
</footer>
<div class="toast" id="toast" role="status"></div>
```

### 4.7 首页「高校」分类卡片微缩封面 `.shot`

一眼传达「逐条打钩 / 标疑」：一张小纸页上是三条参考文献条目，各带状态符号，中间一条被「差异高亮」。

```html
<!-- 首页卡片 .cover 内部 -->
<div class="cover">
  <div class="shot refshot" aria-hidden="true">
    <div class="refshot-paper">
      <div class="refshot-bar"></div>
      <div class="refline"><i class="rl-sym ok">✓</i><i class="rl-bar w70"></i></div>
      <div class="refline lit"><i class="rl-sym risk">✕</i><i class="rl-bar w55"></i><i class="rl-tag">DOI 不符</i></div>
      <div class="refline"><i class="rl-sym warn">△</i><i class="rl-bar w62"></i></div>
      <div class="refline"><i class="rl-sym rev">?</i><i class="rl-bar w48"></i></div>
    </div>
  </div>
</div>
```

```css
/* 追加到首页样式（或站内既有 .shot 体系） */
.refshot{display:flex;align-items:center;justify-content:center;height:132px;
  background:linear-gradient(160deg,#f5f3ee,#fcfbf8)}
.refshot-paper{width:78%;max-width:250px;background:#fff;border:1px solid #e8e6e1;
  border-radius:10px;box-shadow:0 1px 2px rgba(0,0,0,.04),0 10px 30px rgba(0,0,0,.06);
  padding:12px 14px;display:grid;gap:7px}
.refshot-bar{width:38%;height:6px;border-radius:3px;
  background:linear-gradient(135deg,#ff6b35,#ff3d8b,#7b61ff);opacity:.85;margin-bottom:2px}
.refline{display:flex;align-items:center;gap:7px}
.rl-sym{width:15px;height:15px;border-radius:50%;font:700 9px/15px var(--sans);
  text-align:center;font-style:normal;flex:none}
.rl-sym.ok{color:#1e6b3c;background:#edf5ee}.rl-sym.risk{color:#a02c1c;background:#faefeb}
.rl-sym.warn{color:#7a5200;background:#fbf4df}.rl-sym.rev{color:#4b5866;background:#eff1f4}
.rl-bar{height:5px;border-radius:3px;background:#e8e6e1}
.w70{width:70%}.w62{width:62%}.w55{width:46%}.w48{width:48%}
.refline.lit{background:#fdf3e7;border-radius:6px;padding:3px 5px;margin:-3px -5px}
.rl-tag{font:600 8.5px/1 var(--sans);font-style:normal;color:#a02c1c;
  border:1px dashed #e6c2b4;border-radius:4px;padding:2px 4px;margin-left:auto}
```

卡片文字区：`标题：论文引用假文献核查`，副标：「AI 拆引文 + 权威学术库逐条比对，给证据不给定论」。

---

## 5. 交互与状态细节（`citation.js` 关键逻辑）

### 5.1 角标 ↔ 卡片双向高亮

```js
const cardList = document.getElementById('cardList');
function linkRef(n, {focus=false} = {}) {
  document.querySelectorAll('.card.is-highlight').forEach(c=>c.classList.remove('is-highlight'));
  document.querySelectorAll('.mark.is-active').forEach(m=>m.classList.remove('is-active'));
  document.querySelectorAll('.paper .is-lit').forEach(el=>el.classList.remove('is-lit'));
  const card = document.getElementById('card-'+n);
  const mark = document.querySelector(`.mark[data-ref="${n}"]`);
  if (!card) return;
  if (card.hidden) setFilter('all');               // 被筛掉时先复位筛选
  card.classList.add('is-highlight');
  mark?.classList.add('is-active');
  mark?.closest('p.body')?.classList.add('is-lit'); // 高亮引用该文献的正文句
  document.querySelector(`[data-refli="${n}"]`)?.classList.add('is-lit');
  card.scrollIntoView({block:'nearest', behavior:'smooth'});
  if (focus) card.focus({preventScroll:true});
}
cardList.addEventListener('click', e => {           // 反向：点卡片头角标 → 左栏滚动到引用句
  const idx = e.target.closest('.idx'); if (!idx) return;
  const n = idx.closest('.card').id.slice(5);
  const mark = document.querySelector(`.mark[data-ref="${n}"]`);
  linkRef(n); mark?.scrollIntoView({block:'center', behavior:'smooth'});
});
```

- 高亮 2.4s 后仅保留 `.is-active`（卡片描边常亮取消，避免长页面多处抢焦）；`.is-highlight` 用 `setTimeout` 移除。
- 筛选胶囊：`setFilter(f)` 切换 `aria-pressed` 与 `card.hidden = (f!=='all' && card.dataset.st!==f)`，并向 `#filterStat` 写入「已筛选出 X 条文献」（aria-live 播报）。

### 5.2 键盘与无障碍

- **引用角标组（roving tabindex）**：所有 `.mark` 初始 `tabindex="0"` 仅第一个，其余 `-1`；`ArrowRight/ArrowLeft`（375 屏阅读方向亦支持 `ArrowDown/Up`）在 6 个角标间循环移动焦点，`Enter/Space` 触发 `linkRef(n,{focus:true})`。
- **Tab 控件**：标准 `tablist` 模式——`ArrowLeft/Right` 切换并激活，`Tab` 移入 panel；`hidden` 管理面板显隐。
- **卡片**：`tabindex="-1"` 仅作程序化焦点目标，不进 Tab 序列。
- **live region**：`#runStat`、`#liveResult`、`#filterStat`、Toast 均为 `aria-live="polite"`；提交开始播报「开始核查，共识别 N 条参考文献」，完成播报「核查完成：高度可疑 2 条，信息有误 1 条……」。
- 筛选胶囊用 `aria-pressed`；卡片徽章符号 `aria-hidden="true"`，语义由文字承担；外链统一 `rel="noopener"`。

### 5.3 提交流程与加载阶段

```js
const STAGES = ['正在提取正文引述与参考文献条目…',
                '正在核对 Crossref / OpenAlex 记录…',
                '正在比对 DOI 指向与字段差异…',
                '正在整理差异证据与追问建议…'];
// 点击 #run：consent 未勾选→shake+toast；否则 disable 按钮，
// #runStat 显示 .spin + STAGES 文案每 1.6s 轮换，fetch(ENDPOINT,{method:'POST',body})
```

- **接口约定**：`const ENDPOINT = '../api/citation-check';`（置于文件顶部常量，按站点既有 demo 的后端约定调整），请求体 `{text}` 或 `{file}`（FormData），响应 `{status, citations:[{index, citation, quote, state, reason, sources, evidence, advice}]}`。渲染函数与样本区共用同一个 `renderCard(item)`，保证视觉语言一致。
- **状态文案**：完成 → `核查完成 · 共 8 条`；失败 → 按钮恢复、输入内容**保留**。

### 5.4 空 / 错误 / 配额态

| 场景 | 表现 |
|---|---|
| 未提交 | `#resultEmpty` 安静占位（上图文案） |
| 识别不到条目 | 结果区显示温和提示：「未识别到参考文献条目。请确认文本包含编号参考文献列表（如 [1] …），或尝试粘贴文末参考文献部分。」 |
| 网络错误 | Toast「网络异常，请稍后重试」+ 结果区插入可关闭错误条，输入保留 |
| 配额耗尽（429） | 错误条：「当前时段核查配额已用完，示例区仍可自由浏览；你的文本已保留，可稍后再提交。」并附 `href="#sample"` 链接 |
| 文件超限/类型不符 | Toast：「仅支持 .docx / .txt / .md / .bib，且不超过 4MB」 |

### 5.5 其余行为

- **字数统计**：`input` 事件更新 `#charN`，超 11000 字变 `var(--warn-ink)` 提示。
- **样例按钮 A/B**：写入对应预置文本并 `focus` 到提交按钮；再次点击可追加（先确认非空则覆盖前 toast 确认？——简化为直接覆盖 + Toast「已填入样例 A」）。
- **复制**：`navigator.clipboard.writeText`，失败回退 `execCommand`；成功 Toast「已复制」。
- **复制知网检索词**（样本 [6]）：复制 `王雪梅 生成式人工智能 现代教育技术 2022`。
- **反馈单生成**：按 state 分组拼接固定话术模板，开头固定声明「本清单仅陈述数据库检索结果，具体认定以师生沟通为准」。
- **Toast**：`show(msg)` —— 加 `.show`，2.6s 后移除；连续调用复用同一元素并重置计时器。

---

## 6. 验收 Checklist（移交开发）

1. 顶栏结构与 class 一字不改；375/768/1440 下 `.brand` 与 `.case-return` 同行两端，`.case-return` 高度 ≥44px；全页唯一返回入口。
2. 三档视口 `documentElement.scrollWidth <= innerWidth`（重点排查：`.vs` 网格、`.diff` 表、长 DOI、筛选胶囊横向滚动）。
3. 五态徽章三色通道齐全，文字对比 ≥4.5:1。
4. 点击 `[2]`：右栏卡片定位+高亮、左栏正文句+参考文献条目同步高亮；筛选激活状态下点击被隐藏卡片会自动复位筛选。
5. 键盘：角标组方向键漫游、Tab 控件箭头切换、全程可见 `:focus-visible`。
6. 未勾选 `#consent` 时提交按钮禁用；提交中按钮禁用 + 阶段文案轮换；429 有专属提示。
7. `prefers-reduced-motion` 下无平滑滚动与动画。
8. 话术全文检索：不得出现「学术不端 / 作弊 / 造假 / 实锤」等审判性字眼。

以上设计稿可直接进入实现；如需我补充任一部分的完整代码（如 `renderCard` 全量模板或反馈单话术模板全文），随时指出。
