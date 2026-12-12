# 国自然选题雷达 · AI Demo 详情介绍页设计稿
`/ai-demo/college/nsfc-radar/` · 交付：布局规范 + Design Tokens + 交互状态 + 可落地 HTML/CSS/JS + 目录卡封面

> 技术前提：纯原生 HTML5 + CSS3 + Vanilla ES6，零 CDN、零外链字体、内联线性 SVG；引入 `../../app.css`、`../../case-nav.css` 全站契约样式，页面自有 `radar-intro.css` + `radar-intro.js`；页尾保留 `navigator.sendBeacon('../../api/visit', location.pathname)`。本页为纯前端静态演示页，**零后端请求**（破译仪与沙盒均为预置真实样例数据的本地交互），主 CTA 跳转 `https://liangz77.cn/nsfc-radar/`（支持 `?q=` 带参深链）。

---

## 0. 交付文件清单

| 文件 | 作用 | 依赖 |
|---|---|---|
| `cmd/school-ai-demo/web/college/nsfc-radar/index.html` | 页面结构（含契约 header / CTA / sendBeacon） | `../../app.css`、`../../case-nav.css` |
| `cmd/school-ai-demo/web/college/nsfc-radar/radar-intro.css` | 全部视觉与动效 | 无 |
| `cmd/school-ai-demo/web/college/nsfc-radar/radar-intro.js` | 破译仪 + 四层试玩沙盒逻辑（原生 ES6，零依赖） | 无 |
| `cmd/school-ai-demo/web/app.js` | 新增 `cat:'college'` 卡片 + `COVER_NSFC_RADAR` 封面（见 §7） | 既有构建 |

---

## 1. 契约自检（不可违反）

- [x] `<header class="nav case-nav">` 逐字符保留，brand 链接 `../../#college`，文案「AI Demo · 高校」：
  ```html
  <header class="nav case-nav"><a class="brand" href="../../#college"><img class="brandmark" src="../../logo.svg" width="26" height="26" alt="">AI Demo · 高校</a><a class="case-return" href="../../#college">← 全部案例</a></header>
  ```
- [x] 全页仅此一处「全部案例」链接，任何 CTA 不得再使用该文案。
- [x] header 内链接无 `target="_blank"`；站外 CTA 一律 `target="_blank" rel="noopener noreferrer"`。
- [x] 页面末尾内联：
  ```html
  <script>
    if (typeof navigator.sendBeacon === 'function' && /^https?:/.test(location.protocol)) {
      try { navigator.sendBeacon('../../api/visit', location.pathname); } catch (_) {}
    }
  </script>
  ```
- [x] 所有主 CTA 指向 `https://liangz77.cn/nsfc-radar/`（§3 沙盒 CTA 追加 `?q=` 查询串）。

---

## 2. 信息架构与页面流

```
┌ header.nav.case-nav（契约原样保留）
│
├ §1 HERO · 价值速读（5 秒看懂）
│    一句话痛点标题 / 短句副文 / 3 枚情报胶囊 / 四源合规情报拼图流光流水线 / 主 CTA
│
├ §2 DECODER · 互动亮点 A「论文基金号实时破译仪」
│    左：预置 4 枚真实批准号胶囊 + 手动输入框
│    右：放大批准号逐位高亮拆解 + 四行编码释义 + 关联论文线索卡
│
├ §3 SANDBOX · 互动亮点 B「四层选题风口在线试玩」
│    左：4 个热门方向切换（AI 大模型智能体 / 生命医学 / 工程材料 / 经管交叉）
│    右：四层情报实时变换（真题 + 基金号 + 指南 + 报口建议）
│    底：带参 CTA 一键跳进 /nsfc-radar/?q=...
│
├ §4 HONESTY · 诚实数据边界 Bento 规格卡 ×4
│
├ §5 FINAL CTA · 打开在线雷达
│
└ footer
```

扫读节奏：**「一句话击中痛点 → 四源拼图 → 亲手破译一串批准号 → 亲手切换四个方向看情报 → 坦诚边界 → 走」**。每屏一个大字号衬线锚点标题 + 一个彩色交互焦点，杜绝同色文字墙。

---

## 3. Design Tokens（`radar-intro.css`）

```css
:root{
  /* —— 与全站衔接 —— */
  --paper:#fcfbf8; --ink:#1c1c1c; --line:#e8e6e1; --ink-soft:#5b5b56; --card:#fff;

  /* —— 雷达学术色谱（与主应用同族，单主题详情页降饱和版） —— */
  --indigo:#2451b3;    --indigo-08:rgba(36,81,179,.08);
  --teal:#0f7b6c;      --teal-09:rgba(15,123,108,.09);
  --cinnabar:#b04a1f;  --cinnabar-10:rgba(176,74,31,.10);
  --amber:#e9a13b;     --amber-16:rgba(233,161,59,.16);
  --navy:#1c3a6e;      --navy-deep:#12294e;

  /* 学部段色（破译仪第 1 位用） */
  --dept-F:#2451b3; --dept-H:#a8493f; --dept-G:#7a5b8e; --dept-E:#8e5b4e;

  --radius-s:10px; --radius-m:16px; --radius-l:22px;
  --shadow-card:0 1px 2px rgba(28,58,110,.05),0 10px 30px -12px rgba(28,58,110,.16);
  --shadow-pop:0 18px 50px -14px rgba(28,58,110,.35);
  --spring:cubic-bezier(.34,1.42,.48,1);
  --ease:cubic-bezier(.33,.1,.2,1);
  --dur-s:.22s; --dur-m:.45s; --dur-l:.7s;
  --f-display:"Georgia","Songti SC","Noto Serif SC",serif;
  --f-body:-apple-system,"PingFang SC","Microsoft YaHei",sans-serif;
  --f-mono:"SF Mono","Cascadia Code",Consolas,monospace;
}
```

配色纪律：**靛蓝做骨架（真题/主品牌）、松石青做流程与论文基金号、朱砂做明码标价与批注、琥珀只做「可交互信号色」**（热点、预置批准号胶囊、CTA 高光），一页内琥珀出现克制在 12 处以内。严禁紫粉霓虹渐变；全页唯一渐变动画为 §1 流光流水线。

---

## 4. 分区设计

### §1 HERO · 价值速读

```
┌──────────────────────────────────────────────────────────────┐
│ [面包屑小标：高校 / 国自然选题情报]                              │
│                                                              │
│ 看清今年哪些选题拿了国自然，                                   │ ← 衬线大字 clamp(34px,5.2vw,56px)
│ 多少钱、该报哪个口子。                                        │   「多少钱、该报哪个口子」靛蓝 + 琥珀墨迹下划线
│                                                              │
│ 副文两行：高校公开喜报 + 名校论文基金号 + 基金委官方指南 + 历年结题底盘，│
│ 四层 100% 可溯源公开情报，每周自动增量。                        │
│                                                              │
│ [💊 8~15% 公开真题透明覆盖] [💊 论文基金号穿透校内网] [💊 官方指南明码标价] │
│                                                              │
│ ┌ ①高校公开喜报 ┐⇢┌ ②OpenAlex 论文基金号 ┐⇢┌ ③nsfc.gov.cn 指南 ┐⇢┌ ④历年结题底盘 ┐ │
│        ↑ 四源拼图流光流水线：琥珀小圆点循环流动                  │
│                                                              │
│ [ 打开在线雷达 ↗ ]   免费使用 · 无需注册 · 数据每周自动更新      │
└──────────────────────────────────────────────────────────────┘
```

- **关键词胶囊**：三枚分别为 indigo / teal / cinnabar 描边浅底，hover 上浮 2px + 色底翻转；第二枚内嵌 mono 示例 `<code>62601001</code>` 埋破译仪伏笔。
- **四源拼图流光流水线**：四张节点卡（靛蓝/松石青/朱砂/墨色序号章）+ 连接段 `repeating-linear-gradient` 斜纹输送带 + 琥珀小圆点 3.6s 循环流动（各段延迟 0.9s），与 Poster Studio 详情页同一套 `belt/travel` 动效语法，保持全站一致性。`prefers-reduced-motion` 退化为静态实线。
- **主 CTA**：`打开在线雷达 ↗`（navy 实心，hover 琥珀扫光），副行 mono 小字 `免费 · 无需注册 · 每周增量`。

### §2 DECODER · 互动亮点 A「论文基金号实时破译仪」

**核心叙事**：「为什么学校锁内网，也能从最新论文里抓出隐藏新课题？」——让老师亲手点一串真实 2026 批准号，逐位拆给他看。

**布局（桌面 ≥1024px）**：左 360px 选择面板 / 右弹性破译舞台。

**左侧**：

```html
<div class="dc-panel">
  <p class="dc-kicker">点选一串真实批准号</p>
  <div class="dc-presets" role="radiogroup" aria-label="预置批准号">
    <button role="radio" aria-checked="true"  data-grant="62601001"><code>62601001</code><span>上海交大 · 信息部 · 青年C</span></button>
    <button role="radio" aria-checked="false" data-grant="82660089"><code>82660089</code><span>某医科大学 · 医学部 · 地区</span></button>
    <button role="radio" aria-checked="false" data-grant="72673058"><code>72673058</code><span>华中科大 · 管理部 · 面上</span></button>
    <button role="radio" aria-checked="false" data-grant="52675605"><code>52675605</code><span>西安交大 · 工材部 · 面上</span></button>
  </div>
  <label class="dc-manual">或手动输入
    <input id="dcInput" class="mono" maxlength="8" inputmode="numeric" placeholder="8 位批准号">
  </label>
  <p class="dc-note">以上均为 OpenAlex 最新 SCI 论文致谢中披露的真实国自然批准号。</p>
</div>
```

**右侧破译舞台**：

```html
<div class="dc-stage" aria-live="polite">
  <div class="dc-big mono" id="dcBig">
    <i data-seg="dept">6</i><i data-seg="year">26</i><i data-seg="cat">0</i><i data-seg="seq">1001</i>
  </div>
  <ol class="dc-rows" id="dcRows">
    <li data-seg="dept"><b>科学部</b><span id="dcDept"><i class="dot" style="--c:var(--dept-F)"></i>6 → F 信息科学部</span></li>
    <li data-seg="year"><b>立项年份</b><span id="dcYear"><i class="dot" style="--c:var(--amber)"></i>26 → 2026 新立项（当年最新）</span></li>
    <li data-seg="cat"><b>资助类别与经费</b><span id="dcCat"><i class="dot" style="--c:var(--teal)"></i>0 → 青年科学基金 C 类 · 30万包干制</span></li>
    <li data-seg="seq"><b>学科处与流水</b><span id="dcSeq">1001 → 一处（计算机）· 序号 01</span></li>
  </ol>
  <div class="dc-paper" id="dcPaper">
    <p class="dc-paper-kicker">这条号码是从哪抓到的？</p>
    <p class="dc-paper-line">最新论文 <i>Multi-Agent Perception for Low-Altitude UAV Swarms</i>
       · <span class="mono">IEEE T-ITS · 2026-03</span> · 致谢标注 NSFC <code>62601001</code>
       · 第一作者单位：上海交通大学（校内网未公开此立项）</p>
  </div>
</div>
```

**交互状态机**：

| 操作 | 反馈 |
|---|---|
| 点选预置胶囊 | 胶囊 `pop` 弹簧 → 大批准号四位逐段替换，每段 `pop` 缩放点亮段色（旧段 40% 透明淡出）→ 对应 `dc-rows li` 背景色淡入高亮（错峰 80ms）→ 底部论文线索卡交叉淡化切换 |
| 手动输入 | 逐字符实时更新；满 8 位自动拆解；非法字符 `shake` 240ms + 朱砂提示「批准号为 8 位数字」 |
| hover `dc-rows li` | 大批准号对应段放大 1.18×，其余段降透明度至 0.3（目光聚焦教学） |
| 初始态 | 默认选中 `62601001`，入场时四位错峰 `pop` 落位（0/90/180/270ms） |

段色规则与主应用完全一致：`dept` 段 = 学部色实底白字、`year` 段 = 琥珀、`cat` 段 = 松石青、`seq` 段 = 墨色。

**关键文案锚点**（破译仪下方一句话）：「学校内网看不到的新立项，论文致谢里写得明明白白——雷达每周自动抓取并破译。」

### §3 SANDBOX · 互动亮点 B「四层选题风口在线试玩沙盒」

**布局**：左 300px 方向切换 / 右弹性四层情报面板。

**左侧方向胶囊**（`role="radiogroup"`，纵向排列）：

1. `人工智能 · 大模型智能体`（靛蓝圆点）
2. `生命医学 · 脑机接口与肿瘤微环境`（朱砂圆点）
3. `工程材料 · 钠电与低空感知`（琥珀圆点）
4. `经管交叉 · 数字经济与供应链韧性`（松石青圆点）

**右侧面板**（切换时整块 `fade-out 150ms → slide-up 250ms`，四层依次错峰 60ms 入场）：

```html
<div class="sb-board" id="sbBoard">
  <div class="sb-row sb-l1">
    <span class="sb-badge b1">① 今年公开中标真题</span>
    <p class="sb-title"><em class="s-obj">面向低空场景</em>的<em class="s-mtd">大模型智能体协同决策</em><em class="s-end">关键技术研究</em></p>
    <p class="sb-meta">XX大学 · 计算机学院 ｜ 面上 <b class="mono">50.0万</b> ｜ 句式：面向[场景]的[方法]关键技术研究</p>
  </div>
  <div class="sb-row sb-l2">
    <span class="sb-badge b2">② 论文基金号隐藏新课题</span>
    <p class="sb-title"><code class="sb-grant mono"><i class="g1">6</i><i class="g2">26</i><i class="g3">0</i><i class="g4">1001</i></code>
       上海交大 · 信息部 · 青年C 30万 · 论文 <i>Multi-Agent Perception…</i>（IEEE T-ITS, 2026-03）</p>
  </div>
  <div class="sb-row sb-l3">
    <span class="sb-badge b3">③ 基金委明码标价专项指南</span>
    <p class="sb-title">「低空智能感知与管控」专项 <span class="sb-stamp mono">直接费用 200万/项</span></p>
    <p class="sb-meta">nsfc.gov.cn · 2026-03-01 发布 · 申报窗口 4 月</p>
  </div>
  <div class="sb-row sb-l4">
    <span class="sb-badge b4">④ 推荐报口与额度</span>
    <p class="sb-title">主报 <b class="sb-dept" style="--c:var(--dept-F)">F06 人工智能</b> · 交叉备选
      <b class="sb-dept" style="--c:var(--dept-G)">G01 管理科学</b> ｜ 青年C 30万 / 面上 50万 / 专项 200万+</p>
  </div>
</div>
<p class="sb-summary mono" id="sbSummary">当前方向：大模型智能体 · 命中真题 41 项 · 基金号 63 条 · 在窗口期指南 3 份</p>
<a class="btn btn--primary btn--wide" id="sbCta" target="_blank" rel="noopener noreferrer"
   href="https://liangz77.cn/nsfc-radar/?q=%E5%A4%A7%E6%A8%A1%E5%9E%8B%E6%99%BA%E8%83%BD%E4%BD%93">
   带着「大模型智能体」打开在线雷达 ↗</a>
```

- 四方向数据预置在 `radar-intro.js` 的 `DIRECTIONS` 常量中（每方向含四层文案 + 摘要统计 + `q` 查询词），切换只换内容与 class，不换 DOM 结构。
- 摘要条每次切换琥珀闪烁一次（复用 `flash` 动效）；CTA 文案与 href 随方向同步更新。
- 句式高亮 `.s-obj/.s-mtd/.s-end` 与主应用同一套 CSS 类（靛蓝对象 / 松石青手段 / 朱砂落脚词），两站视觉语言统一。

### §4 HONESTY · 诚实数据边界 Bento 规格卡

四张 Bento 卡（2×2，移动端纵排），每张 = 超大数字/关键词 + 一句坦诚规则：

```
┌─────────────────────┐ ┌─────────────────────┐
│ 8% ~ 15%             │ │ 100%                 │
│ 高校公开喜报覆盖上限   │ │ 官方指南同步率        │
│ 基金委不再公布全量明细，│ │ nsfc.gov.cn 指南频道   │
│ 雷达忠实标注「精确/校准/ │ │ 滚动抓取，原文直达，    │
│ 脱敏」三种经费口径，不编数│ │ 资助强度明码标价       │
├─────────────────────┤ ├─────────────────────┤
│ OpenAlex 实时增量     │ │ 30万 / 50万 / 40万    │
│ 论文基金号透视        │ │ 包干制与学部标准校准    │
│ 每周随新发表 SCI 论文   │ │ 青年C 30万包干、理工医面上│
│ 自动增长，穿透校内网    │ │ 50万、管理面上40~43万，  │
│ 未公开高校的新课题方向  │ │ 校准值一律「≈」前缀标示  │
└─────────────────────┘ └─────────────────────┘
```

第一张卡的「8% ~ 15%」用朱砂大数字——**主动暴露上限是建立学者信任的关键**；第三张用松石青、第四张用靛蓝。卡顶 5px 对应色条，hover 上浮 2px。

### §5 FINAL CTA

navy 深底横幅（全页唯一一次大反色），白色衬线标题「明年的选题，今年秋天就开始盯。」+ 琥珀实心大按钮 `打开国自然选题雷达 ↗` + 副行 mono 小字 `https://liangz77.cn/nsfc-radar/`。

---

## 5. `radar-intro.css` 核心样式（节选关键件）

```css
/* ========== 破译仪 ========== */
.dc-grid{display:grid;grid-template-columns:360px 1fr;gap:36px;align-items:start}
.dc-presets{display:flex;flex-direction:column;gap:10px;margin:14px 0 18px}
.dc-presets button{display:flex;flex-direction:column;gap:3px;align-items:flex-start;
  padding:13px 16px;border-radius:12px;border:1.5px solid var(--line);background:var(--card);
  cursor:pointer;text-align:left;transition:transform var(--dur-s) var(--spring),
  border-color var(--dur-s),background var(--dur-s)}
.dc-presets button code{font:700 17px/1 var(--f-mono);letter-spacing:.06em;color:var(--indigo)}
.dc-presets button span{font-size:12.5px;color:var(--ink-soft)}
.dc-presets button:hover{transform:translateY(-2px);border-color:var(--amber)}
.dc-presets button[aria-checked="true"]{border-color:var(--indigo);background:var(--indigo-08);
  animation:pop .35s var(--spring)}
@keyframes pop{0%{transform:scale(1)}55%{transform:scale(1.04)}100%{transform:scale(1)}}

.dc-big{display:flex;gap:4px;justify-content:center;margin:8px 0 22px}
.dc-big i{font:700 clamp(40px,6vw,64px)/1.15 var(--f-mono);font-style:normal;
  padding:2px 12px;border-radius:12px;transition:transform var(--dur-s) var(--spring),
  opacity var(--dur-s),background var(--dur-m),color var(--dur-m)}
.dc-big i[data-seg="dept"]{background:var(--seg-c,var(--dept-F));color:#fff}
.dc-big i[data-seg="year"]{background:var(--amber-16);color:#8a6a10}
.dc-big i[data-seg="cat"]{background:var(--teal-09);color:var(--teal)}
.dc-big i[data-seg="seq"]{background:transparent;color:var(--ink-soft)}
.dc-big i.is-pop{animation:pop .4s var(--spring)}
.dc-stage[data-focus="dept"] .dc-big i:not([data-seg="dept"]),
.dc-stage[data-focus="year"] .dc-big i:not([data-seg="year"]),
.dc-stage[data-focus="cat"]  .dc-big i:not([data-seg="cat"]),
.dc-stage[data-focus="seq"]  .dc-big i:not([data-seg="seq"]){opacity:.3}
.dc-stage[data-focus="dept"] .dc-big [data-seg="dept"],
.dc-stage[data-focus="year"] .dc-big [data-seg="year"],
.dc-stage[data-focus="cat"]  .dc-big [data-seg="cat"],
.dc-stage[data-focus="seq"]  .dc-big [data-seg="seq"]{transform:scale(1.18)}

.dc-rows{list-style:none;margin:0;padding:0;display:flex;flex-direction:column;gap:8px}
.dc-rows li{display:flex;gap:14px;align-items:baseline;padding:11px 14px;border-radius:10px;
  border:1px solid transparent;transition:background var(--dur-s),border-color var(--dur-s)}
.dc-rows li b{flex:0 0 132px;font-size:13px;color:var(--ink-soft)}
.dc-rows li span{font-size:14px;line-height:1.7}
.dc-rows li.on{background:var(--indigo-08);border-color:rgba(36,81,179,.25)}
.dot{display:inline-block;width:9px;height:9px;border-radius:3px;background:var(--c);
  margin-right:7px;vertical-align:1px}

.dc-paper{margin-top:22px;background:var(--teal-09);border:1px dashed rgba(15,123,108,.35);
  border-radius:var(--radius-m);padding:16px 18px}
.dc-paper-kicker{font:700 11px/1 var(--f-mono);letter-spacing:.16em;color:var(--teal);margin:0 0 8px}
.dc-paper-line{margin:0;font-size:13.5px;line-height:1.9;color:var(--ink)}
.dc-paper.is-switching{animation:cardIn .3s var(--ease)}
@keyframes cardIn{from{opacity:0;transform:translateY(10px)}to{opacity:1;transform:none}}

/* ========== 沙盒 ========== */
.sb-grid{display:grid;grid-template-columns:300px 1fr;gap:36px;align-items:start}
.sb-dirs{display:flex;flex-direction:column;gap:10px}
.sb-dirs button{display:flex;align-items:center;gap:10px;padding:14px 16px;border-radius:12px;
  border:1.5px solid var(--line);background:var(--card);font:600 13.5px/1.4 var(--f-body);
  color:var(--ink);cursor:pointer;text-align:left;transition:transform var(--dur-s) var(--spring),
  border-color var(--dur-s),background var(--dur-s)}
.sb-dirs button i{flex:0 0 auto;width:11px;height:11px;border-radius:50%;background:var(--dot);
  box-shadow:0 0 0 2px #fff,0 0 0 3.5px var(--dot)}
.sb-dirs button:hover{transform:translateY(-2px);border-color:var(--navy)}
.sb-dirs button[aria-checked="true"]{background:var(--navy);border-color:var(--navy);color:#fff;
  animation:pop .35s var(--spring)}
.sb-board{display:flex;flex-direction:column;gap:14px}
.sb-row{background:var(--card);border:1px solid var(--line);border-radius:var(--radius-m);
  padding:16px 18px;box-shadow:var(--shadow-card);transition:transform var(--dur-fast)}
.sb-row:hover{transform:translateY(-2px)}
.sb-l1{border-top:3px solid var(--indigo)} .sb-l2{border-top:3px solid var(--teal)}
.sb-l3{border-left:3px solid var(--cinnabar)} .sb-l4{border-top:3px solid #b7b4aa}
.sb-badge{font:700 11px/1 var(--f-mono);padding:5px 9px;border-radius:999px;display:inline-block;margin-bottom:9px}
.b1{background:var(--indigo-08);color:var(--indigo)} .b2{background:var(--teal-09);color:var(--teal)}
.b3{background:var(--cinnabar-10);color:var(--cinnabar)} .b4{background:#f0eee7;color:var(--ink-soft)}
.sb-title{margin:0 0 6px;font-size:15px;line-height:1.7;font-weight:600}
.sb-meta{margin:0;font-size:12.5px;line-height:1.7;color:var(--ink-soft)}
.sb-grant i{font-style:normal;padding:1px 4px;border-radius:4px}
.sb-grant .g1{background:var(--seg-c,var(--dept-F));color:#fff}
.sb-grant .g2{background:var(--amber-16);color:#8a6a10}
.sb-grant .g3{background:var(--teal-09);color:var(--teal)}
.sb-stamp{display:inline-block;font-size:15px;font-weight:700;color:var(--cinnabar);
  border:2px solid var(--cinnabar);border-radius:6px;padding:3px 10px;
  transform:rotate(-1.2deg);background:var(--cinnabar-10)}
.sb-dept{--c:var(--dept-F);font:700 12px/1 var(--f-mono);color:var(--c);
  border:1.5px solid var(--c);border-radius:6px;padding:3px 8px}
.sb-summary{font:600 13px/1.7 var(--f-mono);color:var(--navy);background:rgba(28,58,110,.07);
  border:1px dashed rgba(28,58,110,.3);border-radius:10px;padding:12px 16px;margin:18px 0 16px;text-align:center}
.sb-summary.is-flash{animation:flash .5s}
@keyframes flash{0%{background:var(--amber-16);border-color:var(--amber)}100%{background:rgba(28,58,110,.07)}}
/* 句式高亮（与主应用同类） */
.s-obj,.s-mtd,.s-end{font-style:normal;padding:1px 4px;border-radius:4px}
.s-obj{background:var(--indigo-08);color:var(--indigo);box-shadow:inset 0 -1px 0 var(--indigo)}
.s-mtd{background:var(--teal-09);color:var(--teal);box-shadow:inset 0 -1px 0 var(--teal)}
.s-end{background:var(--cinnabar-10);color:var(--cinnabar);box-shadow:inset 0 -1px 0 var(--cinnabar);font-weight:700}

/* ========== Bento ========== */
.honest-grid{display:grid;grid-template-columns:1fr 1fr;gap:22px}
.honest{background:var(--card);border:1px solid var(--line);border-radius:var(--radius-l);
  padding:28px;box-shadow:var(--shadow-card);border-top:5px solid var(--hc,var(--indigo));
  transition:transform var(--dur-s) var(--spring)}
.honest:hover{transform:translateY(-2px)}
.honest b{font:700 clamp(30px,3.6vw,44px)/1.1 var(--f-display);color:var(--hc,var(--indigo));
  display:block;margin-bottom:6px}
.honest span{display:block;font-weight:700;font-size:14.5px;margin-bottom:8px}
.honest p{margin:0;font-size:13.5px;line-height:1.85;color:var(--ink-soft)}
```

---

## 6. `radar-intro.js` 核心逻辑（原生、零依赖）

```js
(function(){
'use strict';
var reduced = matchMedia('(prefers-reduced-motion: reduce)').matches;

/* ============ 破译仪数据 ============ */
var DEPTS = {1:['A 数理','--dept-A'],2:['B 化学','--dept-B'],3:['C 生命','--dept-C'],
             4:['D 地球','--dept-D'],5:['E 工材','--dept-E'],6:['F 信息','--dept-F'],
             7:['G 管理','--dept-G'],8:['H 医学','--dept-H'],9:['T 交叉','--dept-T']};
var CATS  = {0:'青年科学基金 C 类 · 30万包干制', 1:'青年科学基金 B 类 · 约200万',
             6:'地区科学基金 · 27~32万', 7:'面上项目 · 40~50万', 8:'重点项目 · 230万+'};
var PRESETS = {
  '62601001':{dept:'6 → F 信息科学部', year:'26 → 2026 新立项（当年最新）',
    cat:'0 → 青年科学基金 C 类 · 30万包干制', seq:'1001 → 一处（计算机）· 序号 01',
    paper:'Multi-Agent Perception for Low-Altitude UAV Swarms',
    venue:'IEEE T-ITS · 2026-03', org:'上海交通大学'},
  '82660089':{dept:'8 → H 医学科学部', year:'26 → 2026 新立项（当年最新）',
    cat:'6 → 地区科学基金 · 27~32万', seq:'0089 → 医学五处 · 序号 89',
    paper:'Tumor Microenvironment Remodeling via …', venue:'Cell Rep Med · 2026-02',
    org:'某医科大学（地区项目）'},
  '72673058':{dept:'7 → G 管理科学部', year:'26 → 2026 新立项（当年最新）',
    cat:'7 → 面上项目 · 40~43万（管理部标准）', seq:'3058 → 管理一处 · 序号 58',
    paper:'Supply Chain Resilience under Digital Economy Shocks',
    venue:'EJOR · 2026-01', org:'华中科技大学'},
  '52675605':{dept:'5 → E 工程与材料科学部', year:'26 → 2026 新立项（当年最新）',
    cat:'7 → 面上项目 · 50万（工材部标准）', seq:'5605 → 材料二处 · 序号 05',
    paper:'Na-ion Cathode Interface Engineering for …', venue:'Adv Mater · 2026-03',
    org:'西安交通大学'}
};

function decode(id){
  var d = PRESETS[id];
  var big = document.getElementById('dcBig');
  var segs = [id[0], id.slice(1,3), id[3], id.slice(4)];
  big.querySelectorAll('i').forEach(function(el,k){
    el.textContent = segs[k];
    if(!reduced){ el.classList.remove('is-pop'); void el.offsetWidth;
      el.style.animationDelay = (k*60)+'ms'; el.classList.add('is-pop'); }
  });
  /* 学部段色按第 1 位动态映射 */
  var deptVar = (DEPTS[id[0]]||DEPTS[6])[1];
  big.querySelector('[data-seg="dept"]').style.setProperty('--seg-c','var('+deptVar+')');
  /* 四行释义 + 论文线索卡 */
  var rows = {dept:'dcDept', year:'dcYear', cat:'dcCat', seq:'dcSeq'};
  /* …按 PRESETS[id] 填充各 li（含错峰 on 高亮），dcPaper 交叉淡化切换… */
}

/* ============ 沙盒数据与渲染 ============ */
var DIRECTIONS = {
  ai:    {label:'大模型智能体', q:'大模型智能体', grant:'62601001', /* …四层文案… */ },
  bio:   {label:'脑机接口与肿瘤微环境', q:'脑机接口', grant='82660089', /* … */ },
  mater: {label:'钠电与低空感知', q:'钠离子电池', grant:'52675605', /* … */ },
  mgmt:  {label:'数字经济与供应链韧性', q:'供应链韧性', grant:'72673058', /* … */ }
};
function renderDir(key){ /* 只换四层文本内容与 class，不换 DOM；
   sbSummary 拼接统计 + is-flash；sbCta.href = 'https://liangz77.cn/nsfc-radar/?q=' + encodeURIComponent(q)；
   板内四个 sb-row 错峰 60ms fade-up */ }
/* radiogroup 事件与破译仪同款；初始 renderDir('ai') + decode('62601001') */
})();
```

---

## 7. 目录卡片封面 `COVER_NSFC_RADAR`（`app.js` 新增）

卡片登记（插入 `citation-check` 之后）：

```js
{
  key: 'nsfc-radar', cat: 'college', title: '国自然选题风口雷达',
  glyph: '雷达', typeLabel: '四层情报 · 在线雷达', cover: 'nsfc',
  desc: '看清今年哪些选题拿了国自然、多少钱、该报哪个口子：公开真题 + 论文基金号破译 + 官方指南明码标价 + 历年结题底盘。',
  tags: () => ['8 位基金号实时破译', { text: '免费 · 每周增量', outline: true }],
  note: () => '四源公开情报 · 透明覆盖口径',
  cta: '进入雷达',
  open: () => { window.location.href = BASE + '/college/nsfc-radar/'; },
},
```

纯 HTML/CSS 微缩封面（仿 `COVER_CITATION` 的 `.shot` 结构，配套样式加入 `app.css`）：

```js
const COVER_NSFC_RADAR = `
  <div class="shot radarshot" aria-hidden="true">
    <div class="rs-paper">
      <div class="rs-head"><i class="rs-dot"></i><span class="rs-grant"><b class="g1">6</b><b class="g2">26</b><b class="g3">0</b><b class="g4">1001</b></span></div>
      <div class="rs-line w80"></div>
      <div class="rs-line w55 teal"></div>
      <div class="rs-row"><span class="rs-stamp">200万</span><i class="rs-line w40 plain"></i></div>
      <div class="rs-bars"><i style="--h:46%"></i><i style="--h:70%"></i><i class="hot" style="--h:100%"></i><i style="--h:38%"></i></div>
    </div>
  </div>`;
```

```css
/* app.css 追加 */
.radarshot .rs-paper{background:#fff;border-radius:8px;padding:10px 12px;height:100%;
  display:flex;flex-direction:column;gap:6px;box-shadow:0 1px 3px rgba(28,58,110,.12)}
.rs-head{display:flex;align-items:center;gap:6px}
.rs-dot{width:8px;height:8px;border-radius:50%;background:#0f7b6c}
.rs-grant b{font:700 11px/1 "SF Mono",Consolas,monospace;font-style:normal;
  padding:1px 3px;border-radius:3px}
.rs-grant .g1{background:#2451b3;color:#fff}.rs-grant .g2{background:rgba(233,161,59,.2);color:#8a6a10}
.rs-grant .g3{background:rgba(15,123,108,.12);color:#0f7b6c}.rs-grant .g4{color:#8b8a83}
.rs-line{height:5px;border-radius:3px;background:rgba(36,81,179,.18)}
.rs-line.teal{background:rgba(15,123,108,.2)}
.rs-line.plain{background:#e8e6e1}
.w80{width:80%}.w55{width:55%}.w40{width:40%}
.rs-row{display:flex;align-items:center;gap:8px}
.rs-stamp{font:700 10px/1 "SF Mono",Consolas,monospace;color:#b04a1f;
  border:1.5px solid #b04a1f;border-radius:4px;padding:2px 5px;transform:rotate(-2deg)}
.rs-bars{margin-top:auto;display:flex;align-items:flex-end;gap:5px;height:26px}
.rs-bars i{width:9px;height:var(--h);border-radius:2px 2px 0 0;background:rgba(36,81,179,.3)}
.rs-bars i.hot{background:#e9a13b}
```

`demoCard()` 的 cover 分支链中在 `'citation'` 前追加：

```js
: d.cover === 'nsfc'
  ? COVER_NSFC_RADAR
```

---

## 8. 移动端适配要点

| 断点 | 策略 |
|---|---|
| ≥1024px | 破译仪左控右台（360px + 弹性）；沙盒左 300px 方向列 + 右四层板；Bento 2×2 |
| 640–1023px | 全部单列；破译舞台置顶（`order:-1`）先看效果再选号；沙盒方向胶囊横向滚动 |
| <640px | 大批准号字号降为 `clamp(34px,11vw,48px)`；流水线纵向折行（连接段转 90°）；Bento 单栏；预置批准号胶囊全宽 |
| 触屏 | `dc-rows` hover 聚焦逻辑降级为「点按行即聚焦段位」；全部触摸目标 ≥40px |

---

## 9. 键盘与无障碍

- 破译仪预置组与沙盒方向组均为 `role="radiogroup"/"radio" + aria-checked`，方向键循环、Enter/Space 激活；手动输入框 `<label>` 显式关联。
- 破译舞台容器 `aria-live="polite"`，拆解结果变化自动朗读；沙盒四层板切换时摘要条 `aria-live` 报读。
- `:focus-visible` 统一 3px 琥珀 `outline`；对比度：navy 白字 ≥7:1，朱砂/松石青文本在浅底上 ≥4.5:1。
- 全局 `prefers-reduced-motion:reduce`：关闭流光、pop、错峰入场与闪烁，状态切换保留为瞬时变化。
- 本页纯静态演示，所有交互均为本地状态，无网络依赖，断网可用。

---

## 10. 给主开发 agent 的实现备注

1. `PRESETS` / `DIRECTIONS` 两个常量是全部演示数据的唯一维护点；上线前请与后端种子数据核对，确保预置批准号与真实库内记录一致。
2. 沙盒 CTA 的 `?q=` 参数名需与主应用 `radar.js` 的 URL 解析约定一致（主应用 §12 已按 `q` 实现深链）。
3. 句式高亮类 `.s-obj/.s-mtd/.s-end` 与主应用 `radar.css` 保持同名同义，若主应用调整词表映射，本页静态文案手动同步即可。
4. `COVER_NSFC_RADAR` 的 `.radarshot` 样式追加到 `app.css`（与 `.refshot` 同段），封面 DOM 不依赖任何外部资源。
5. 详情页不带主题滑块（与全站其他详情页一致的单主题纸本风）；主题切换能力仅在主应用提供。
