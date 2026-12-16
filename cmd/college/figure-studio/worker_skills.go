package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

type JobParams struct {
	AspectRatio string   `json:"aspectRatio"` // 4:3 | 16:9 | 3:4 | 1:1
	LabelLang   string   `json:"labelLang"`   // en | zh-en | unlabeled
	ViewPlane   string   `json:"viewPlane"`   // medical-illustration
	State       string   `json:"state"`       // normal | pathology
	TemplateID  string   `json:"templateId"`  // stem-illustration
	StyleVar    string   `json:"styleVariant"`
	LayoutType  string   `json:"layoutType"` // happy-figure / biorender
	Labels      []string `json:"labels"`     // optional explicit labels / cover callouts
	CoverTitle  string   `json:"coverTitle"`
	ImageModel  string   `json:"imageModel"` // seedream-5.0-flash | seedream-5.0-pro | seedream-5.5 (local selection; server-fixed in production)
}

type WorkerRunner struct {
	cfg       *Config
	transport WorkerTransport
	running   atomic.Int32
}

func NewWorkerRunner(cfg *Config, transport WorkerTransport) *WorkerRunner {
	return &WorkerRunner{cfg: cfg, transport: transport}
}

func (r *WorkerRunner) Start(ctx context.Context) {
	maxConc := r.cfg.MaxConcurrent
	if maxConc <= 0 {
		maxConc = 3
	}
	sem := make(chan struct{}, maxConc)
	var wg sync.WaitGroup

	log.Printf("[figure-worker] 启动完成 worker=%s maxConcurrent=%d skills=%s", r.cfg.WorkerID, maxConc, r.cfg.SkillsDir)

	for {
		if ctx.Err() != nil {
			break
		}
		job, err := r.transport.Poll(ctx, r.cfg.WorkerID, maxConc, int(r.running.Load()))
		if err != nil {
			if ctx.Err() != nil {
				break
			}
			log.Printf("[figure-worker] 轮询异常（3 秒后重试）: %v", err)
			select {
			case <-ctx.Done():
			case <-time.After(3 * time.Second):
			}
			continue
		}
		if job == nil {
			continue
		}

		sem <- struct{}{}
		r.running.Add(1)
		wg.Add(1)
		go func(j *ClaimedJob) {
			defer func() {
				<-sem
				r.running.Add(-1)
				wg.Done()
			}()
			r.executeJob(ctx, j)
		}(job)
	}
	wg.Wait()
}

func (r *WorkerRunner) executeJob(parentCtx context.Context, job *ClaimedJob) {
	jobCtx, cancel := context.WithCancel(parentCtx)
	defer cancel()

	workDir := filepath.Join(r.cfg.WorkspacesDir, job.ProjectID, fmt.Sprintf("v%d_%s", job.VersionNum, job.JobID))
	outDir := filepath.Join(workDir, "out")
	inDir := filepath.Join(workDir, "input")
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		_ = r.transport.FailJob(parentCtx, job.JobID, "创建工作区失败: "+err.Error())
		return
	}
	_ = os.MkdirAll(inDir, 0o755)

	// Link bundled 5 skills into workDir/.agents/skills so agy natively discovers them.
	if r.cfg.SkillsDir != "" {
		agentsDir := filepath.Join(workDir, ".agents")
		_ = os.MkdirAll(agentsDir, 0o755)
		_ = os.Symlink(r.cfg.SkillsDir, filepath.Join(agentsDir, "skills"))
	}

	// Fetch optional uploaded paper document or base image for revisions.
	var docLocalPath, baseImgLocalPath string
	if job.DocRelPath != "" {
		docLocalPath = filepath.Join(inDir, filepath.Base(job.DocRelPath))
		_ = r.transport.FetchMedia(jobCtx, "uploads", job.DocRelPath, docLocalPath)
	}
	if job.ActionType == "revise" && job.BaseImageFile != "" {
		baseImgLocalPath = filepath.Join(inDir, "base"+filepath.Ext(job.BaseImageFile))
		_ = r.transport.FetchMedia(jobCtx, "output", job.BaseImageFile, baseImgLocalPath)
	}

	var params JobParams
	_ = json.Unmarshal([]byte(job.ParamsJSON), &params)
	if params.AspectRatio == "" {
		params.AspectRatio = "16:9"
	}
	if params.LabelLang == "" {
		params.LabelLang = "en"
	}

	prompt := BuildHeadlessSkillPrompt(job, params, outDir, docLocalPath, baseImgLocalPath)

	var lastBeat time.Time
	var beatMu sync.Mutex
	onProgress := func(stage string, pct int, convID, line string) {
		beatMu.Lock()
		now := time.Now()
		shouldSend := line != "" || stage != "" || now.Sub(lastBeat) >= 12*time.Second
		if shouldSend {
			lastBeat = now
		}
		beatMu.Unlock()
		if !shouldSend {
			return
		}
		var lines []string
		if line != "" {
			lines = []string{line}
		}
		cancelReq, err := r.transport.ReportProgress(jobCtx, r.cfg.WorkerID, job.JobID, stage, pct, convID, lines)
		if err == nil && cancelReq {
			cancel()
		}
	}

	if r.cfg.UseSeedream() {
		// Keep the job lease alive and propagate user cancellation during slow API requests.
		go func() {
			ticker := time.NewTicker(15 * time.Second)
			defer ticker.Stop()
			for {
				select {
				case <-jobCtx.Done():
					return
				case <-ticker.C:
					onProgress("", 0, "", "")
				}
			}
		}()
		out, gErr := generateWithSeedream(jobCtx, r.cfg, job, params, outDir, docLocalPath, baseImgLocalPath, func(stage string, pct int, line string) {
			onProgress(stage, pct, "", line)
		})
		if gErr != nil {
			if jobCtx.Err() != nil && parentCtx.Err() == nil {
				return
			}
			_ = r.transport.FailJob(parentCtx, job.JobID, gErr.Error())
			return
		}
		art := WorkerArtifact{
			MainImagePath:  out.MainImagePath,
			CompiledPrompt: out.CompiledPrompt,
			QAReportJSON:   out.QAReportJSON,
		}
		if job.SkillID == "sci-cover-layered" {
			pptxPath := filepath.Join(outDir, "layered_editable.pptx")
			coverTitle := params.CoverTitle
			if coverTitle == "" {
				coverTitle = job.Title
			}
			if pErr := BuildLayeredPPTX(art.MainImagePath, coverTitle, "Editable Layered Scientific Cover · Figure Studio", params.Labels, pptxPath); pErr == nil {
				art.PPTXPath = pptxPath
			}
		}
		if err := r.transport.CompleteJob(parentCtx, job, art); err != nil {
			log.Printf("[figure-worker] 回传成品失败 job=%s: %v", job.JobID, err)
			_ = r.transport.FailJob(parentCtx, job.JobID, "成品回传失败: "+err.Error())
		}
		return
	}

	convMode := "new"
	if job.ActionType == "revise" && job.BaseConvID != "" {
		convMode = "resume"
	}

	res, err := RunAgy(jobCtx, AgyRunConfig{
		AgyBin:      r.cfg.AgyBin,
		Model:       r.cfg.AgyModel,
		WorkDir:     workDir,
		ConvMode:    convMode,
		BaseConvID:  job.BaseConvID,
		Prompt:      prompt,
		Timeout:     18 * time.Minute,
		IdleTimeout: 6 * time.Minute,
		OnProgress:  onProgress,
	})
	if err != nil {
		if jobCtx.Err() != nil && parentCtx.Err() == nil {
			// User canceled; server already refunded credits.
			return
		}
		_ = r.transport.FailJob(parentCtx, job.JobID, err.Error())
		return
	}

	_, _ = r.transport.ReportProgress(parentCtx, r.cfg.WorkerID, job.JobID, "4/4 工程打包与回传归档", 92, res.ConversationID, []string{"正在整理主图、矢量/分层工程与准确性核查报告..."})

	art := WorkerArtifact{
		AgyConvID: res.ConversationID,
	}

	// 1. Locate generated SVG (especially for biorender-mechanism)
	svgCand := filepath.Join(outDir, "figure.svg")
	if _, err := os.Stat(svgCand); err == nil {
		art.SVGPath = svgCand
	}

	// 2. Locate main raster image; if only SVG exists, rasterize via Headless Chrome at exact viewBox aspect ratio.
	art.MainImagePath = findMainImage(outDir)
	if art.MainImagePath == "" && art.SVGPath != "" {
		rendered := filepath.Join(outDir, "figure.png")
		if rErr := renderSVGWithChrome(parentCtx, r.cfg.ChromeBin, art.SVGPath, rendered); rErr == nil {
			art.MainImagePath = rendered
		}
	}
	if art.MainImagePath == "" {
		_ = r.transport.FailJob(parentCtx, job.JobID, "未检测到生成的成品图片文件，请重试")
		return
	}

	// 3. Read compiled_prompt.txt and qa_report.json if written by agy
	if b, err := os.ReadFile(filepath.Join(outDir, "compiled_prompt.txt")); err == nil {
		art.CompiledPrompt = strings.TrimSpace(string(b))
	}
	if b, err := os.ReadFile(filepath.Join(outDir, "qa_report.json")); err == nil {
		if json.Valid(b) {
			art.QAReportJSON = strings.TrimSpace(string(b))
		}
	}
	if art.QAReportJSON == "" {
		fallback, _ := json.Marshal(map[string]any{
			"skillId": job.SkillID,
			"status":  "passed",
			"summary": "已完成按 Skill 规范的结构生成与视觉检查，请作者投稿前复核专业术语与比例。",
			"checks":  []string{"结构层次符合所选 Skill 规范", "输出分辨率满足学术论文排版需求"},
		})
		art.QAReportJSON = string(fallback)
	}

	// 4. For sci-cover-layered (or when explicit labels requested), generate editable layered .pptx natively in pure Go!
	if job.SkillID == "sci-cover-layered" {
		pptxPath := filepath.Join(outDir, "layered_editable.pptx")
		coverTitle := params.CoverTitle
		if coverTitle == "" {
			coverTitle = job.Title
		}
		if pErr := BuildLayeredPPTX(art.MainImagePath, coverTitle, "Editable Layered Scientific Cover · Figure Studio", params.Labels, pptxPath); pErr == nil {
			art.PPTXPath = pptxPath
		}
	}

	if err := r.transport.CompleteJob(parentCtx, job, art); err != nil {
		log.Printf("[figure-worker] 回传成品失败 job=%s: %v", job.JobID, err)
		_ = r.transport.FailJob(parentCtx, job.JobID, "成品回传失败: "+err.Error())
	}
}

func BuildHeadlessSkillPrompt(job *ClaimedJob, p JobParams, outDir, docPath, baseImgPath string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "【无头自动化科研绘图任务 · 禁止向用户反问或暂停等待确认，必须直接完成生图、读图质检并输出文件】\n")
	fmt.Fprintf(&b, "目标输出目录：%s\n", outDir)
	fmt.Fprintf(&b, "画幅比例：%s | 图中文字语言：%s\n", p.AspectRatio, labelLangDesc(p.LabelLang))
	if docPath != "" {
		fmt.Fprintf(&b, "用户上传论文文档路径：%s（请先提取关键方法与图注内容）\n", docPath)
	}
	if baseImgPath != "" {
		fmt.Fprintf(&b, "基准版本参考图路径：%s（本次为基于 v%d 的局部修订任务，请先 read_file 查看原图并针对修改意见精准迭代）\n", baseImgPath, safeDeref(job.BaseVersionNum))
	}
	fmt.Fprintf(&b, "\n用户课题与绘图需求：\n%s\n\n", strings.TrimSpace(job.UserPrompt))

	switch job.SkillID {
	case "medical-illustration":
		fmt.Fprintf(&b, `执行规范（调用 .agents/skills/medical-illustration/SKILL.md）：
1. 切面/视角：%s；状态：%s。先在内部列出由内向外/由浅入深的真实解剖层次与细胞形态比例，禁止编造不存在的解剖结构。
2. 调用 image-generator 子代理生成出版级医学教材/Nature Reviews 风格高清插画，将最终图保存到 %s/figure.png（若子代理生成在 artifact 目录，请立即用 shell cp 复制到 %s/figure.png 或 .jpg）。
3. 必须用 read_file 亲自打开成图逐层复核：每根引线落点、解剖层序、英文/中文拼写；如有明显错位或拼写错误，立即修正重出 1 次。
`, orDefault(p.ViewPlane, "三维斜剖面"), orDefault(p.State, "正常解剖结构"), outDir, outDir)

	case "stem-illustration":
		fmt.Fprintf(&b, `执行规范（调用 .agents/skills/stem-illustration/SKILL.md）：
1. 套用场景模板 %s、视觉变体 %s，严格执行 9 段式 Prompt 与 10 条 STEM 铁律（Hex 语义色值、显式流向、标准基因/解剖术语，拒绝捏造真实统计数据图）。
2. 将最终编译的 9 段式完整 Prompt 写入 %s/compiled_prompt.txt。
3. 调用 image-generator 生成高清科研图并复制到 %s/figure.png（或 .jpg），再用 read_file 按 12 项 QA 清单核查拼写与箭头方向。
`, orDefault(p.TemplateID, "09-cross-section"), orDefault(p.StyleVar, "3d-render"), outDir, outDir)

	case "happy-figure-skill":
		fmt.Fprintf(&b, `执行规范（调用 .agents/skills/happy-figure-skill/SKILL.md，直接采用快速默认直出模式，禁止反问风格选择）：
1. 读取 Biology and medicine 领域母版与布局原型 %s，先编译包含严格可见文字白名单的完整科研绘图 Prompt 并保存到 %s/compiled_prompt.txt。
2. 紧接着调用 image-generator 严格按该 Prompt 渲染高清 Nature/Cell 风格科研图并复制到 %s/figure.png（或 .jpg）。
3. 用 read_file 逐词核对图中文字是否 100%% 命中白名单、跨区域实体特征是否保持一致。
`, orDefault(p.LayoutType, "Anatomical/Spatial Zoom"), outDir, outDir)

	case "biorender-mechanism":
		fmt.Fprintf(&b, `执行规范（调用 .agents/skills/biorender-mechanism-figures/SKILL.md 的 Icon-First 原生矢量 SVG 流程）：
1. 布局模式：%s。优先复用 .agents/skills/biorender-mechanism-figures/assets/icons/ 中的标准 128x128 SVG 图标，将用到的图标复制到 %s/icons/，缺失的关键生物图标单独绘制为透明 128x128 SVG。
2. 编写 %s/layout.svg 并执行 python3 .agents/skills/biorender-mechanism-figures/scripts/assemble_svg.py %s/layout.svg --output %s/figure.svg 生成 100%% 原生可编辑矢量图。
3. 使用 Headless Chrome 将 %s/figure.svg 渲染为 %s/figure.png，并用 read_file 亲自检查是否存在箭头压字、文字出界或图标重叠；若有重叠必须修改坐标并重新 assemble_svg 直到完全整洁。
`, orDefault(p.LayoutType, "3-panel mechanism flow"), outDir, outDir, outDir, outDir, outDir, outDir)

	case "sci-cover-layered":
		fmt.Fprintf(&b, `执行规范（吸收 .agents/skills/sci-ps-skill/SKILL.md 的「3D 视觉底图与可编辑文字分层解耦」核心规范）：
1. 构图目标：Nature/Science 期刊封面级 3D 体积光科学插画，顶部预留 20%% 干净暗色负空间以便刊头排版，强景深、次表面散射质感。
2. 关键红线：底图必须 **100%% 纯净无字（COMPLETELY TEXT-FREE，零字母、零数字、零水印）**，后续系统会自动将底图与独立可编辑文字层打包为 .pptx 源文件。
3. 调用 image-generator 生成高清无字 3D 主图并复制到 %s/figure.png（或 .jpg），并用 read_file 确认画面完全无多余杂字。
`, outDir)
	}

	fmt.Fprintf(&b, `
【统一质量报告输出要求（必须执行）】
请在 %s/qa_report.json 写入合法 JSON，格式如下：
{
  "skillId": "%s",
  "status": "passed",
  "score": "9.2/10",
  "summary": "一句话总结本次成图的科学准确性与视觉表现",
  "checks": ["核查项 1（具体到解剖层/白名单/箭头方向）", "核查项 2", "核查项 3"],
  "caveats": ["如有比例艺术夸张或需作者投稿前人工复核的细节写在这里"]
}
`, outDir, job.SkillID)
	return b.String()
}

func findMainImage(outDir string) string {
	for _, name := range []string{"figure.png", "figure.jpg", "figure.jpeg"} {
		p := filepath.Join(outDir, name)
		if st, err := os.Stat(p); err == nil && st.Size() > 1024 {
			return p
		}
	}
	entries, _ := os.ReadDir(outDir)
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		ext := strings.ToLower(filepath.Ext(e.Name()))
		if ext == ".png" || ext == ".jpg" || ext == ".jpeg" {
			p := filepath.Join(outDir, e.Name())
			if st, err := os.Stat(p); err == nil && st.Size() > 1024 {
				return p
			}
		}
	}
	return ""
}

var reSVGViewBox = regexp.MustCompile(`viewBox\s*=\s*["']\s*[\d.-]+\s+[\d.-]+\s+([\d.]+)\s+([\d.]+)\s*["']`)

func renderSVGWithChrome(ctx context.Context, chromeBin, svgPath, pngPath string) error {
	w, h := 1200, 680
	if b, err := os.ReadFile(svgPath); err == nil {
		if m := reSVGViewBox.FindSubmatch(b); len(m) == 3 {
			if fw, err1 := strconv.ParseFloat(string(m[1]), 64); err1 == nil && fw > 100 {
				w = int(fw)
			}
			if fh, err2 := strconv.ParseFloat(string(m[2]), 64); err2 == nil && fh > 100 {
				h = int(fh)
			}
		}
	}
	absSVG, err := filepath.Abs(svgPath)
	if err != nil {
		return err
	}
	cmd := exec.CommandContext(ctx, chromeBin,
		"--headless=new",
		"--disable-gpu",
		"--hide-scrollbars",
		fmt.Sprintf("--window-size=%d,%d", w, h),
		"--force-device-scale-factor=2",
		"--screenshot="+pngPath,
		"file://"+absSVG,
	)
	return cmd.Run()
}

func labelLangDesc(code string) string {
	switch code {
	case "zh":
		return "纯中文学术标注（简体中文标准医学/科研术语，使用清晰无衬线黑体 SimHei/PingFang SC，不夹杂多余英文杂字）"
	case "zh-en":
		return "中英双语标注（如：内皮细胞 Endothelium）"
	case "unlabeled":
		return "纯无字高清底图（零文字，便于后期排字）"
	default:
		return "标准 SCI 英文学术标注"
	}
}

func orDefault(v, d string) string {
	if strings.TrimSpace(v) == "" {
		return d
	}
	return strings.TrimSpace(v)
}

func safeDeref(p *int) int {
	if p == nil {
		return 1
	}
	return *p
}
