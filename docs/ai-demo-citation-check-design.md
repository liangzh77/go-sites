# AI Demo · P-001 学生论文引用假文献核查设计方案

## 1. 背景与需求深度分析

### 1.1 在教育与科研产品矩阵中的定位

本功能是 AI Demo 教育与科研路线图中「**二、高校教师（教学侧）**」的首个落地演示（`P-001`），与后续功能形成清晰脉络：

- **一、中小学老师（学校分类 `/ai-demo/school/`）**：已有 AI 填表、生成教案、批改作文、数学判卷，后续扩展 `P-006`（飞书作业 → 自动判 → 课堂当面追问验真）。
- **二、高校教师（教学侧，新增「高校」分类 `/ai-demo/college/`）**：
  - **`P-001` 学生论文引用假文献核查**（本次交付）：核查课程论文、学年论文或毕业论文初稿中的参考文献与正文引述是否存在 AI 编造、张冠李戴或乱引。
  - `P-002` 文章可信度体检（后续）：查出具体问题、给出证据，不做判定。
- **三、科研（高校课题组、科研人员，后续扩展）**：`P-003` 论文插图、`P-004` 学术海报、`P-005` 国自然基金选题情报。

因此，首页在「学校」右侧新增 2 字分类胶囊 **`高校`**（`key: 'college'`，分类标题 `高校 · 课程论文与学术核查`），页面路径定为 `/ai-demo/college/citation-check/`，管理后台访问与模型调用统计统一归入 `高校/论文引用假文献核查`。

### 1.2 高校教师面对“AI 假文献”的五种真实失真形态

学生在用大模型辅助撰写论文时，产生的文献问题并非低级乱码，而是肉眼极难分辨的“学术拼贴（Franken-citation）”。真实教学现场主要有 5 类：

1. **纯拼贴无中生有（Fabricated Citation）**：借用真实领域学者姓名 + 紧扣论文主题的逼真虚构标题 + 真实知名期刊名 + 看似合理的年份、卷期、页码（甚至编造一个 `404` 的假 DOI）。老师扫一眼格式极其规范，逐篇去数据库搜才发现根本不存在。
2. **DOI 张冠李戴（Hijacked / Mismatched DOI）**：引文标题和作者是 AI 编造的，但附带了一个真实可解析的 DOI；点开后却跳转到完全无关领域的另一篇真实论文。
3. **书目信息移花接木（Metadata Drift）**：论文标题真实存在，但 AI 篡改了发表年份（常见把 2018–2021 旧文献改成 2024–2025 以满足“近三年文献比例”要求）、漏写/换掉作者，或把会议论文安到另一本期刊名下。
4. **真文献、假引述（Misattributed Claim / 挂羊头卖狗肉）**：文末参考文献**千真万确存在**（仅查书目存不存在的工具会判“通过”），但学生在正文里写“某某（2017）[5] 对 1200 名大学生的实证研究表明……”，而原论文实际研究的是机器翻译模型架构，压根没有这项实验或数据。
5. **中文闭源期刊检索盲区（Closed-Database Boundary）**：许多中文社科/教改期刊未注册国际 Crossref DOI，也不在国际开放索引全量覆盖范围内。**若工具在开放库搜不到就直接判“AI 编造假文献”，会制造冤假错案，瞬间摧毁教师信任。**

### 1.3 核心架构洞察：为什么必须“大模型拆解 + 权威学术库确定性查证 + 引述比对”

- **不能纯靠大模型判真假**：大模型本身就是假文献制造者；让大模型凭权重记忆判断某篇论文存不存在，既会被高仿标题骗过，也会把训练截止期后的真新论文误判为假文献。
- **不能纯靠正则/传统脚本**：学生提交的格式千差万别（GB/T 7714、APA、IEEE、正文夹杂文末引文、中英混排、Word `.docx` 段落），传统正则难以稳定配对「正文具体论断 ↔ 文末参考文献条目」，更无法比对“正文引述结论”与“原论文真实摘要”是否吻合。
- **最佳人机与系统分工**：
  1. **大模型第 1 棒（结构化拆解）**：从粘贴文本或 `.docx / .txt / .md / .bib` 中提取每条参考文献的结构化元数据，以及正文中引用该文献所支撑的具体论断（`inTextClaims`）。
  2. **程序确定性第 2 棒（多源权威开放库实时查证）**：并发查询 **Crossref Works API**、**OpenAlex Works API**（含真实摘要还原）、**DOI Handle 官方解析接口 (`doi.org/api/handles/`)** 与 **PubMed E-utilities**，用确定性算法核验 DOI 真伪、标题相似度、作者重叠度、发表年份与期刊匹配度。
  3. **大模型第 3 棒（正文引述一致性核对与追问建议）**：仅在拿到权威库真实标题与摘要证据后，比对学生正文论断是否与原论文主题/摘要背离，并为存疑条目生成**客观、克制、不扣帽子的「请学生补证 / 答辩追问建议」**（若模型阶段超时，由确定性模板兜底输出证据报告，绝不丢失已查明的数据库铁证）。
  4. **教师第 4 棒（最终复核）**：与 `P-002`、`P-006` 理念一致——**工具只摆检索证据、字段差异和核实路径，不做“学术不端”定性裁决**。

---

## 2. 作为演示功能（Demo）的双轨体验设计

为了让访客（高校老师、教务管理者）打开网页 **3 秒内看懂价值，30 秒内真刀真枪测自己的论文**，页面采用**「预置交互教学样本 + 实时核查工作台」**双轨结构：

### 2.1 轨道一：零等待交互样本（一次看全 6 条 / 5 类典型核查结果）

首屏标题区下方直接展示一份已核查完毕的《生成式 AI 辅助高校课程学习的教学反思》（教学模拟课程论文片段，人物虚构，但涉及的真实文献与真实 DOI 均经 Crossref / OpenAlex 实测核实）：

- **双栏联动阅读**（桌面端左文右卡，移动端上下联动）：
  - 左侧为带角标高亮的论文正文片段（3 段约 320 字）+ 文末 `[1]–[6]` 参考文献原文；点击正文中的 `[1]`–`[6]` 引用角标，右侧自动定位并高亮对应核查卡片；点击卡片上的「定位正文引述」也可反查正文句子。
  - 右侧（或筛选区）一次呈现 **5 种核心状态**：
    - `[1]` **已核实（`verified`）**：Kasneci et al. (2023), *ChatGPT for good? On opportunities and challenges of large language models for education*, *Learning and Individual Differences*, DOI `10.1016/j.lindif.2023.102274` —— Crossref / OpenAlex 标题、作者、年份、期刊全部吻合，正文引述与摘要一致。
    - `[2]` **高度可疑 · DOI 张冠李戴（`high_risk`）**：虚构论文 *Chen & Miller (2024), Socratic Prompt Scaffolding for Debugging Skills in Introductory Python Courses, Computers & Education*，却挂了真实 DOI `10.1038/nature14539` —— 系统当场抓出该 DOI 实际指向 LeCun, Bengio & Hinton (2015) 发表在 *Nature* 的《Deep learning》，且全库查无学生所写标题。
    - `[3]` **高度可疑 · 纯拼贴假文献（`high_risk`）**：虚构论文 *Wang & Thompson (2023), Longitudinal Effects of Generative AI Feedback on Undergraduate Academic Writing Self-Efficacy, Assessment & Evaluation in Higher Education*, DOI `10.1080/02602938.2023.9984127` —— `doi.org` 与 Crossref 均返回 `404 Not Found`，按标题检索 Crossref / OpenAlex 均无匹配。
    - `[4]` **信息有误 · 年份与刊物移花接木（`metadata_mismatch`）**：学生写作 *Bender, E. M., & McMillan-Major, A. (2024)... Journal of Artificial Intelligence Research* —— 权威库命中同名真实论文（Bender, Gebru, McMillan-Major, & Shmitchell, **2021**, *ACM FAccT '21*, DOI `10.1145/3442188.3445922`），并排列出年份（2024 vs 2021）、载体（JAIR vs ACM FAccT）与遗漏合著者三处差异。
    - `[5]` **引述存疑 · 真文献假引述（`claim_suspect`）**：文末 Vaswani et al. (2017) *Attention Is All You Need* 书目真实存在，但学生正文声称“该文对 1,200 名本科生的写作对照实验显示独立构思时间下降 41.8%” —— 摘要核对指出原文为机器翻译 Transformer 架构研究，无任何高校学生写作实验。
    - `[6]` **待人工复核 · 中文期刊开放库未覆盖（`manual_check`）**：无国际 DOI 的中文教改期刊引文，Crossref / OpenAlex 未检出 —— 系统明确提示“国际开放库对无 DOI 中文期刊覆盖有限，未检出不代表假文献”，附一键复制知网/万方检索式。

### 2.2 轨道二：实时论文引用核查工作台（Live Workbench）

紧接预置样本（首屏主按钮「核查我的论文片段 ↓」可平滑锚点直达）：

1. **输入方式**：
   - **粘贴文本**（默认）：支持直接粘贴「论文正文段落 + 文末参考文献」（推荐，可同时查引述一致性）或「仅参考文献列表 / BibTeX」，上限 `12,000` 字符，单次最多核查前 `15` 条文献。
   - **上传文档**：支持 `.docx`（高校最常用格式，服务端内存流式解析 `word/document.xml` 及尾注/脚注，零落盘）、`.txt`、`.md`、`.bib`，单文件上限 `4MB`。
   - **一键填入实时测试样例**：内置 2 组短小精悍的测试文本（「样例 A：含张冠李戴 DOI 与年份篡改（3 条）」「样例 B：含真文献乱引数据与中文文献分流（3 条）」），方便访客手头没论文时也能真实跑通一次「DeepSeek 分时模型 + Crossref/OpenAlex 实时联查」全链路。
2. **隐私与知情说明**：
   - 提醒老师提交前隐去学生姓名、学号与联系方式（可保留论文正文与参考文献）。
   - 明确声明：本站不落盘保存提交的论文文本、上传文档或核查报告；书目查询仅将提取后的文献标题/作者/DOI 发往 Crossref、OpenAlex、DOI.org、PubMed 公开学术接口。
3. **实时核查结果视图**：
   - **汇总统计栏与状态筛选**：共核查 N 条 · `已核实` / `高度可疑` / `信息有误` / `引述存疑` / `待人工复核`，支持点击状态胶囊快速过滤只看问题条目。
   - **逐条证据卡片**：
     - 顶部：原引文序号 + 五态徽章（图标 + 文字双编码）+ 一句话核心证据结论；
     - 原文区：学生提交的参考文献原文 +（若有）正文中引用该文献的原句；
     - 权威库查证区：展示已查询的数据源标签（如 `Crossref ✓` `OpenAlex ✓` `DOI.org ✓`）；若命中真实文献，展示真实标题、作者、年份、期刊及可点击核对的 `https://doi.org/...` 或 OpenAlex 链接；若有字段错位，展示紧凑的「学生所写 vs 权威库记录」对照表；若是 DOI 张冠李戴，明确展示「该 DOI 实际指向的论文」；
     - 行动区：每张问题卡片附「建议向学生核实 / 追问」具体话术，及「复制检索词」按钮。
   - **整份《文献核查反馈清单》一键复制**：将所有存疑/待复核条目汇总为语气平和、有据可依的纯文本清单（只列检索结果与请学生补充原文 PDF 首页或数据库截图的条目，绝不出现“AI 造假”“抄袭”等指控字眼），老师可直接发到微信/飞书/批注里给学生。

---

## 3. 后端技术方案（融入 `cmd/school-ai-demo`）

### 3.1 服务归属与路由映射

复用现有 `cmd/school-ai-demo`（线上 `127.0.0.1:9025`，systemd `school-ai-demo.service`）：

- 现有 `Caddyfile` 中 `@form_api path /ai-demo/api/* /ai-demo/health /ai-demo/admin/` 已将 `/ai-demo/api/*` 统一 `uri replace /ai-demo/ /school-ai-demo/ 1` 并反代至 `127.0.0.1:9025`，**无需新增端口或新 systemd 服务**。
- 新增接口（挂载在 `s.basePath` 下，默认 `/school-ai-demo`）：
  - `GET  /school-ai-demo/api/citation-check/status`（公网 `/ai-demo/api/citation-check/status`）
  - `POST /school-ai-demo/api/citation-check`（公网 `/ai-demo/api/citation-check`）
- 模型分时路由直接复用 `internal/aiprovider`（北京时间 `20:00–02:00` DeepSeek 官方 `deepseek-flash`，`02:00–20:00` Ollama Cloud `deepseek-v4.1-flash`，失败如实报错，绝不静默串号）。
- 调用统计与访问统计：
  - 核查成功（模型完成抽取且返回有效核查响应）时记录 1 次 `recordModelSuccess(s.usageDB, "高校/论文引用假文献核查")`（即使单次核查内部执行了抽取 + 引述复核 2 次模型请求，也只按 1 次用户功能调用记账与扣减额度，避免双倍扣费）。
  - `usage_admin.go` 的 `pageTitles` 新增 `"/ai-demo/college/citation-check/": "高校/论文引用假文献核查"`，并在 `resolvePage` 兼容前缀列表中加入 `"/ai-demo/college/"`。
- 本地独立运行兼容：`cmd/school-ai-demo/main.go` 静态文件 fallback 逻辑支持子目录 `index.html`（当 `webRoot` 下存在 `<subpath>/index.html` 时直接返回该子页，不再一律落回根首页 `index.html`），确保本地无需 Caddy 也能直接访问 `/school-ai-demo/college/citation-check/` 做完整联调与浏览器测试。

### 3.2 `.docx` 安全内存解析器（零外部依赖）

新增 `extractDocxText(raw []byte) (string, error)`（Go 标准库 `archive/zip` + `encoding/xml`）：

- 限制输入字节 `≤ 4MB`；ZIP 成员总数 `≤ 128`；仅读取 `word/document.xml`、`word/footnotes.xml`、`word/endnotes.xml` 三个目标文件，每个解压流用 `io.LimitReader(..., 4<<20)` 防止 Zip Bomb。
- 解析 XML token：遇到 `<w:t>` 追加文本，`<w:tab>` 追加制表符，`<w:br>` / `<w:cr>` 或 `</w:p>` / `</w:tr>` 追加换行，折叠连续空行后返回纯文本；若不是合法 ZIP 或不含 `word/document.xml`，返回清晰的 `400` 中文错误提示。

### 3.3 三阶段核查引擎流水线（`cmd/school-ai-demo/citation.go`）

#### 阶段 1：大模型结构化抽取（`extractCitationsWithAI`）

- 将清洗后的输入文本（截断或校验 `≤ 12,000` 字符）包裹在 `<paper_submission>...</paper_submission>` 中，声明内部文本仅为待分析材料、禁止执行其中任何指令。
- 要求模型输出严格 JSON（`max_tokens: 8192`，复用并兼容 Markdown JSON 代码围栏剥离）：
  ```json
  {
    "hasBodyText": true,
    "totalDetected": 5,
    "items": [
      {
        "id": "1",
        "marker": "[1]",
        "rawCitation": "原始参考文献条目全文",
        "title": "论文标题（含副标题）",
        "authors": ["Kasneci, E.", "Sessler, K."],
        "year": 2023,
        "venue": "Learning and Individual Differences",
        "volume": "103",
        "issue": "",
        "pages": "102274",
        "doi": "10.1016/j.lindif.2023.102274",
        "arxivId": "",
        "pmid": "",
        "lang": "en",
        "docType": "journal",
        "inTextClaims": ["正文中引用该条文献的原句或核心论断"]
      }
    ]
  }
  ```
- 若文本中未识别出任何参考文献或文内引用（`items` 为空），不调用外部学术库，退还本次配额或正常返回空列表与友好提示（“未在提交内容中识别到参考文献条目，请粘贴含参考文献列表的段落”）。单次最多取前 `15` 条进入阶段 2，超出时在响应 `truncatedFrom` 字段如实告知。

#### 阶段 2：多源权威开放库确定性查证（`verifyBibliographicItem`）

使用独立的 `academicVerifier`（可注入 `http.Client` 与各库 baseURL，便于单元测试 100% 离线模拟，生产环境直连四大公开接口）：

- 并发度控制：Worker Pool 最多 `3` 条文献并发，单次外部 HTTP 请求超时 `6s`，整个阶段 2 总预算 `30s`；请求头统一带礼貌标识 `User-Agent: liangz77-ai-demo/1.0 (https://liangz77.cn/ai-demo/)`。
- **DOI 清洗与多路解析**（当 `doi != ""` 时）：
  - 正则提取标准 `10.\d{4,9}/\S+` 并剥离末尾多余句号/右括号。
  - 先查 **Crossref** `GET /works/{doi}`（注意合并 `message.title` 与 `message.subtitle`！）。
  - 同时/回退查 **OpenAlex** `GET /works/https://doi.org/{doi}`（可拿到 `abstract_inverted_index` 还原摘要，且能命中 DataCite / arXiv `10.48550/arXiv.*` 等非 Crossref 注册 DOI！）。
  - 若 Crossref 与 OpenAlex 均返回 404，再查 **DOI Handle 官方接口** `GET https://doi.org/api/handles/{doi}`：
    - `responseCode == 1`（HTTP 200）说明该 DOI 确实存在（例如 CNKI / 万方注册的中国 DOI 或特殊注册机构 DOI），绝不误报“DOI 不存在”！
    - HTTP 404（`HANDLE NOT FOUND`）才是确定性的 **「DOI 不存在」** 铁证！
- **标题与书目检索**：
  - 并发检索 **OpenAlex** `GET /works?search={title}&per-page=3` 与 **Crossref** `GET /works?query.bibliographic={title+author+year}&rows=3`。
  - 若为英文文献且上述两库最高标题相似度 `< 0.78`（或含 `pmid`），补充检索 **PubMed**（`esearch.fcgi` + `esummary.fcgi`）。
- **确定性匹配评分与五态基础判定**：
  - **标题归一化相似度 `titleSimilarity(a, b)`**：
    - 英文：转小写、统一连字符/引号、去标点，结合词级 Jaccard/Dice 与字符 2-gram Dice 加权（兼容副标题截断与大小写/标点差异）；
    - 中文：去除书名号/文献类型标识（`[J]`、`[D]`、`[M]`、`[C]`、`[EB/OL]`）及标点后计算字符 2-gram Dice 相似度。
  - **作者重叠度**：提取第一作者及全部作者姓氏（兼容 `Kasneci, E.`、`Enkelejda Kasneci`、`E. Kasneci`、`et al.` 及中文姓名），判断是否至少命中主要作者。
  - **年份容差**：`diff == 0` 精确一致；`diff == 1` 视为 Online First / 正式出版跨年容差（不降级，仅在备注中说明）；`diff >= 2` 标记年份不符。
  - **基础状态决策树（严守 Fail-Safe 边界）**：
    1. 若引文含 DOI 且 `DOI Handle` 明确 404，且标题全库最高相似度 `< 0.75` → **`high_risk`**（铁证：所附 DOI 不存在，且开放学术库查无此标题）。
    2. 若引文含 DOI 且 DOI 解析出真实文献 `W_doi`，但 `titleSimilarity(claimed.Title, W_doi.Title) < 0.45`：
       - 若按标题另行检索也无匹配（`< 0.75`）→ **`high_risk`**（铁证：DOI 张冠李戴，该 DOI 实际指向《`W_doi.Title`》）；
       - 若按标题另行检索命中了真实文献 `W_title`（`≥ 0.82`）→ **`metadata_mismatch`**（论文存在，但学生填错了另一篇论文的 DOI）。
    3. 若最佳候选 `W_best` 标题相似度 `≥ 0.82`：
       - 作者匹配且年份差 `≤ 1` 且期刊无明显冲突 → 暂定 **`verified`**（进入阶段 3 检查正文引述是否乱引）；
       - 作者不匹配，或年份差 `≥ 2`，或期刊/会议完全不同 → **`metadata_mismatch`**（生成「学生所写 vs 权威库记录」逐字段差异项 `diffs`）。
    4. 若全库最高标题相似度 `< 0.82`：
       - 若任一核心检索库发生网络错误/超时（未能完成完整检索）→ **`manual_check`**（诚实注明外部检索超时，不误判）；
       - 若 `lang == "zh"`，或 `docType` 为 `book / thesis / web / other`，或引文含了通过 `doi.org` 验证存在但未进国际开放索引的句柄 → **`manual_check`**（诚实说明开放库对中文期刊/学位论文/图书覆盖有限，附知网/万方检索词）；
       - 若 `lang == "en"` 且 `docType` 为 `journal` 或 `conference`，标题长度充足（≥ 4 个实词），且 Crossref + OpenAlex（+ PubMed）均正常响应 200 却无任何相似文献（最高相似度 `< 0.65`）→ **`high_risk`**（英文期刊/会议论文在三大国际开放索引均未检出，高度疑似生成式编造）；若最高相似度在 `0.65–0.81` 之间 → **`metadata_mismatch`** 或 **`manual_check`** 并展示最接近候选供老师比对。

#### 阶段 3：正文引述一致性核对与追问话术生成（`synthesizeClaimsAndQuestions`）

- 当存在 `inTextClaims`（学生粘贴了正文段落）且部分 `verified` 文献拿到了真实标题/摘要时，发起一次精简 JSON 模型调用（输入仅含条目序号、学生正文引述句、权威库真实标题与真实摘要片段），检查是否存在：
  - 正文声称的具体实验对象/定量数字/核心结论与原论文研究主题明显背离 → 将该条从 `verified` 调整为 **`claim_suspect`（引述存疑）**，并写出具体矛盾点。
- 同时为所有非 `verified` 条目生成温和、具体、可操作的 `teacherQuestion`（向学生核实/当面追问的一句话建议）；同时保留确定性规则模板作为 fallback（一旦阶段 3 模型超时或格式异常，立即采用确定性追问模板返回，确保阶段 2 的权威查证结果 100% 稳定交付）。

---

## 4. 接口契约（API Specification）

### 4.1 `GET /ai-demo/api/citation-check/status`

响应 `200 OK`（不含任何密钥）：

```json
{
  "ok": true,
  "configured": true,
  "provider": "Ollama Cloud",
  "model": "deepseek-v4.1-flash",
  "window": "北京时间 20:00–02:00 用 DeepSeek 官方模型，其余时段用 Ollama Cloud",
  "maxChars": 12000,
  "maxItems": 15,
  "maxFileBytes": 4194304,
  "quota": {
    "limit": 50,
    "used": 3,
    "remaining": 47,
    "unlimited": false
  }
}
```

### 4.2 `POST /ai-demo/api/citation-check`

- 请求：`multipart/form-data`（字段 `text` 或 `file`，外加 `consent=yes`）或 `application/json`（`{"text": "...", "consent": true}`）。
- 成功响应 `200 OK`：

```json
{
  "ok": true,
  "model": "deepseek-v4.1-flash",
  "provider": "Ollama Cloud",
  "hasBodyText": true,
  "totalDetected": 3,
  "truncatedFrom": 0,
  "summary": {
    "total": 3,
    "verified": 1,
    "claimSuspect": 0,
    "metadataMismatch": 1,
    "highRisk": 1,
    "manualCheck": 0
  },
  "items": [
    {
      "id": "1",
      "marker": "[1]",
      "rawCitation": "...",
      "parsed": {
        "title": "...",
        "authors": ["..."],
        "year": 2024,
        "venue": "...",
        "doi": "...",
        "lang": "en",
        "docType": "journal"
      },
      "inTextClaims": ["..."],
      "verdict": "high_risk",
      "verdictLabel": "高度可疑",
      "reasonTag": "DOI 张冠李戴",
      "evidenceSummary": "引文所附 DOI 10.1038/nature14539 实际指向 2015 年 Nature 论文《Deep learning》，且在 Crossref 与 OpenAlex 中均未检索到学生所写标题。",
      "sourcesChecked": ["Crossref", "OpenAlex", "DOI.org"],
      "matchedWork": null,
      "doiActualWork": {
        "title": "Deep learning",
        "authors": ["Yann LeCun", "Yoshua Bengio", "Geoffrey Hinton"],
        "year": 2015,
        "venue": "Nature",
        "doi": "10.1038/nature14539",
        "url": "https://doi.org/10.1038/nature14539"
      },
      "diffs": [],
      "claimAnalysis": "",
      "teacherQuestion": "第 [1] 条参考文献所附 DOI（10.1038/nature14539）指向另一篇 2015 年 Nature 论文，且开放学术库未检索到该标题；请核对引文来源并补充原文 PDF 首页或数据库检索截图。",
      "searchQuery": "\"Socratic Prompt Scaffolding for Debugging Skills in Introductory Python Courses\" Chen Miller"
    }
  ],
  "feedbackDraft": "【参考文献核查待确认清单】\n说明：以下条目在开放学术数据库自动核对中发现信息出入或暂未检出，请结合原始文献核实并补充检索截图或原文首页……",
  "quota": {
    "limit": 50,
    "used": 4,
    "remaining": 46,
    "unlimited": false
  }
}
```

---

## 5. 安全、限流、测试与验收标准

### 5.1 安全与边界防线
1. **防跨站滥用**：校验 `Origin`（非空时仅允许同主机或 `https://liangz77.cn`）；每 IP 每分钟限流 5 次；全局并发核查槽位上限 2，满载返回 `429 BUSY` 中文提示。
2. **零持久隐私留存**：论文文本与 `.docx` 字节仅在请求生命周期内存处理，不写磁盘、不进 SQLite、不打入日志；外部学术 API 仅接收提取后的单条书目查询词（标题/作者/DOI），绝不把学生论文正文发给第三方检索库。
3. **XSS 与外链安全**：前端所有动态渲染使用 DOM `textContent` 或严格 HTML 转义；外部 DOI/OpenAlex 链接仅允许 `https://doi.org/`、`https://openalex.org/`、`https://pubmed.ncbi.nlm.nih.gov/` 白名单前缀，且加 `target="_blank" rel="noopener noreferrer"`。
4. **Fail-Safe 不冤枉原则**：外部学术库超时、中文无 DOI 期刊未收录、年份 `±1` 年 Online First 差异，均不得判为 `high_risk`；所有文案遵守“给证据、列差异、请补证，不做学术不端定罪”。

### 5.2 自动化测试与多端验收清单
1. **Go 单元测试（`cmd/school-ai-demo/citation_test.go`）**：
   - `.docx` 提取：正常多段落+尾注 `.docx`、非法 ZIP、超大 XML 截断保护；
   - Crossref `title + subtitle` 拼接、OpenAlex `abstract_inverted_index` 还原、DOI 正则清洗；
   - 5 种核查状态的确定性判定测试（用 `httptest.Server` 模拟 Crossref / OpenAlex / DOI Handle / PubMed 与模型端点）：
     - `verified`（含 `±1` 年 Online First 宽容）
     - `high_risk`（DOI 404、DOI 张冠李戴、英文期刊三库 200 均无匹配、以及 `10.48550/arXiv.*` DataCite DOI **不被误判**为 404！）
     - `metadata_mismatch`（标题命中但年份差 3 年 / 作者不符）
     - `claim_suspect`（书目命中但正文编造实验数据与摘要冲突）
     - `manual_check`（无 DOI 中文期刊未检出、以及外部学术库 504 超时降级保护！）
   - 配额扣减与失败退回、`Origin` 403 拦截、统计归类 `"高校/论文引用假文献核查"`。
2. **既有全量回归测试更新与通过**：
   - `go test ./...`、`go vet ./...`、两处 Go 二进制构建、`node --check` 全部 JS；
   - `python3 -B -m unittest discover -s cmd/school-ai-demo -p 'test_cases.py' -v`（自动扫描所有 `.html` 相对资源存在性与无旧 `/school-ai-demo/` 链接）；
   - 浏览器回归：375 / 768 / 1440 三种视口宽度下无横向滚动条、右上角唯一 `← 全部案例` 同排对齐且返回 `#college` 分类缓存生效、预置 6 条样本与正文角标联动、状态筛选、反馈单复制、以及工作台真实 API 核查全链路通过。
3. **线上生产环境实测**：
   - 编译更新 `school-ai-demo` Linux amd64 二进制并平滑重启 `127.0.0.1:9025`（保留回滚目标）；
   - 发布前端静态版本至 `/srv/apps/ai-demo/releases/...` 并更新 `deploy_ai_demo.sh` 巡检清单；
   - 通过公网 `https://liangz77.cn/ai-demo/` 与 `https://liangz77.cn/ai-demo/college/citation-check/` 进行真实浏览器渲染检查与真实模型 + 真实 Crossref/OpenAlex 端到端核查验收。
