package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"image"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/liangzh77/go-sites/internal/arkimage"
	"github.com/liangzh77/go-sites/internal/papertext"
	"github.com/liangzh77/go-sites/internal/textinfer"
)

// ImageModelOptions returns the model catalog offered to local pages.
func ImageModelOptions() []arkimage.ModelOption { return arkimage.Options() }

type seedreamOutput struct {
	MainImagePath  string
	CompiledPrompt string
	QAReportJSON   string
	ModelKey       string
	ModelLabel     string
}

var skillDirByID = map[string]string{
	"medical-illustration": "medical-illustration",
	"stem-illustration":    "stem-illustration",
	"happy-figure-skill":   "happy-figure-skill",
	"biorender-mechanism":  "biorender-mechanism-figures",
	"sci-cover-layered":    "sci-ps-skill",
}

// generateWithSeedream produces the main figure through Volcengine Ark
// Seedream, optionally compiling a skill-aware prompt with the host text model.
func generateWithSeedream(parentCtx context.Context, cfg *Config, job *ClaimedJob, params JobParams, outDir, docLocalPath, baseImgPath string, report func(stage string, pct int, line string)) (*seedreamOutput, error) {
	if job.ActionType == "revise" && baseImgPath == "" {
		return nil, fmt.Errorf("缺少基准图，无法微调")
	}
	modelKey := cfg.EffectiveImageModel(params.ImageModel)
	opt, ok := arkimage.Find(modelKey)
	if !ok {
		return nil, fmt.Errorf("不支持的图片生成模型: %s", params.ImageModel)
	}
	aspect := strings.TrimSpace(params.AspectRatio)
	if aspect == "" {
		aspect = "16:9"
	}

	report("2/4 提示词编译与科学结构拆解", 35, fmt.Sprintf("[seedream] 使用模型 %s（%s）", opt.Label, opt.ID))
	var excerpt string
	if docLocalPath != "" {
		var err error
		excerpt, err = papertext.Excerpt(parentCtx, docLocalPath, 4000)
		if err != nil || excerpt == "" {
			return nil, fmt.Errorf("无法提取论文文字，请上传含文字的 PDF、DOCX 或纯文本文件")
		}
	}
	prompt, compiledByLLM := compileSeedreamPrompt(parentCtx, cfg, job, params, excerpt, baseImgPath != "")
	if !compiledByLLM {
		report("2/4 提示词编译与科学结构拆解", 45, "[seedream] 文本模型不可用，已使用内置 Skill 模板编译提示词")
	} else {
		report("2/4 提示词编译与科学结构拆解", 45, "[seedream] 已按所选 Skill 规范编译生图提示词")
	}

	var imageRef string
	if baseImgPath != "" {
		if dataURL, err := fileToDataURL(baseImgPath); err == nil {
			imageRef = dataURL
		} else {
			return nil, fmt.Errorf("无法读取基准图，请重新选择版本或检查图片大小")
		}
	}

	report("3/4 Seedream 出图", 60, fmt.Sprintf("[seedream] 正在生成高清科研插画（画幅 %s，%s）...", aspect, arkimage.SizeForAspect(aspect)))
	client := arkimage.New(arkimage.Config{APIKey: cfg.ArkAPIKey, BaseURL: cfg.ArkBaseURL})
	res, err := client.Generate(parentCtx, arkimage.GenerateRequest{
		Model:        modelKey,
		Prompt:       prompt,
		Size:         arkimage.SizeForAspect(aspect),
		Image:        imageRef,
		OutputFormat: "png",
	})
	if err != nil {
		return nil, err
	}

	info, format, err := image.DecodeConfig(bytes.NewReader(res.ImageBytes))
	if err != nil || format != "png" {
		return nil, fmt.Errorf("生图服务未返回有效的 PNG 图片")
	}
	res.Size = fmt.Sprintf("%dx%d", info.Width, info.Height)
	report("4/4 工程打包与回传归档", 86, fmt.Sprintf("[seedream] 出图完成（%s），正在保存成品与生成记录", res.Size))
	imgPath := filepath.Join(outDir, "figure.png")
	if err := writeFileAtomic(imgPath, res.ImageBytes); err != nil {
		return nil, fmt.Errorf("保存生成图片失败: %w", err)
	}
	_ = writeFileAtomic(filepath.Join(outDir, "compiled_prompt.txt"), []byte(prompt+"\n"))

	qa := map[string]any{
		"skillId":      job.SkillID,
		"status":       "generated",
		"model":        opt.Label,
		"modelId":      opt.ID,
		"compiledBy":   map[bool]string{true: "text-model", false: "skill-template"}[compiledByLLM],
		"size":         res.Size,
		"summary":      fmt.Sprintf("已由 %s 按所选 Skill 规范生成科研插画，请作者投稿前复核专业术语与比例。", opt.Label),
		"checks":       []string{"图片格式：PNG", "实际分辨率：" + res.Size, "目标画幅：" + aspect},
		"caveats":      []string{"AI 生成图片可能存在细节失真，投稿前请人工核对解剖结构与术语拼写"},
		"generatedAt":  time.Now().Unix(),
		"modelRequest": map[string]any{"model": res.Model, "size": res.Size},
	}
	qaBytes, _ := json.Marshal(qa)
	return &seedreamOutput{
		MainImagePath:  imgPath,
		CompiledPrompt: prompt,
		QAReportJSON:   string(qaBytes),
		ModelKey:       opt.Key,
		ModelLabel:     opt.Label,
	}, nil
}

// compileSeedreamPrompt asks the host text model to turn the selected Skill
// spec and user request into one Seedream-ready prompt. It falls back to a
// deterministic template when the text channel is unavailable or fails.
func compileSeedreamPrompt(ctx context.Context, cfg *Config, job *ClaimedJob, params JobParams, paperExcerpt string, isRevision bool) (string, bool) {
	fallback := buildFallbackSeedreamPrompt(job, params, paperExcerpt, isRevision)
	client := textinfer.FromEnv()
	if !client.Available() {
		return fallback, false
	}
	skillDoc := ""
	if cfg.SkillsDir != "" {
		if dir := skillDirByID[job.SkillID]; dir != "" {
			if b, err := os.ReadFile(filepath.Join(cfg.SkillsDir, dir, "SKILL.md")); err == nil {
				skillDoc = truncateRunes(string(b), 9000)
			}
		}
	}
	var user strings.Builder
	fmt.Fprintf(&user, "所选 Skill：%s\n", job.SkillID)
	if skillDoc != "" {
		fmt.Fprintf(&user, "\n【Skill 规范摘录】\n%s\n", skillDoc)
	}
	fmt.Fprintf(&user, "\n【本次任务】\n%s\n", describeJobForPrompt(job, params, paperExcerpt, isRevision))
	fmt.Fprintf(&user, "\n请直接输出一段可送入 Seedream 图片生成模型的最终提示词（中文或中英混合均可），不要输出解释、标题、Markdown 代码块或引号。")
	msgs := []textinfer.Message{
		{Role: "system", Content: seedreamSystemPrompt},
		{Role: "user", Content: user.String()},
	}
	cctx, cancel := context.WithTimeout(ctx, 100*time.Second)
	defer cancel()
	out, err := client.Chat(cctx, msgs, 1400)
	if err != nil {
		log.Printf("[figure-worker] 文本提示词编译失败 job=%s，回退模板: %v", job.JobID, err)
		return fallback, false
	}
	cleaned := cleanCompiledPrompt(out)
	if len(cleaned) < 40 {
		log.Printf("[figure-worker] 文本提示词过短 job=%s，回退模板", job.JobID)
		return fallback, false
	}
	return truncateRunes(cleaned, 8000), true
}

const seedreamSystemPrompt = `你是 Figure Studio 的科研绘图提示词工程师。你的唯一任务是把用户需求与所选 Skill 规范编译成一段可直接送入 Seedream 图片生成模型的最终提示词。

硬性要求：
1. 只输出最终生图提示词正文，不要解释、不要 Markdown 标题或代码块、不要加引号。
2. 明确写清：图表类型、主体结构、布局与阅读方向、视觉风格、配色（可用 hex）、字体与图中文字语言、关键标注术语及其准确拼写、画幅比例、背景、禁止项。
3. 绝不编造真实实验数据、统计显著性、基因/药物名称或未提供的解剖结构；不生成散点图/柱状图/折线图等真实数据图。
4. 图中可见文字严格来自用户要求与标准学术术语，宁少勿错；若任务要求无字底图，必须强调 100% 无任何文字、字母、数字、水印、签名。
5. 不要声称已生成图片，不要输出文件路径、调用参数或比例尺数值细节。`

func describeJobForPrompt(job *ClaimedJob, p JobParams, paperExcerpt string, isRevision bool) string {
	var b strings.Builder
	fmt.Fprintf(&b, "- 任务类型：%s\n", map[bool]string{true: "基于参考图微调修订", false: "新建生图"}[isRevision])
	fmt.Fprintf(&b, "- 标题：%s\n", orDefault(job.Title, "科研插画"))
	fmt.Fprintf(&b, "- Skill：%s\n", job.SkillID)
	fmt.Fprintf(&b, "- 画幅比例：%s\n", orDefault(p.AspectRatio, "16:9"))
	fmt.Fprintf(&b, "- 图中文字语言：%s\n", labelLangDesc(orDefault(p.LabelLang, "en")))
	if p.ViewPlane != "" {
		fmt.Fprintf(&b, "- 切面/视角：%s\n", p.ViewPlane)
	}
	if p.State != "" {
		fmt.Fprintf(&b, "- 状态：%s\n", p.State)
	}
	if p.TemplateID != "" {
		fmt.Fprintf(&b, "- 场景模板：%s\n", p.TemplateID)
	}
	if p.StyleVar != "" {
		fmt.Fprintf(&b, "- 视觉变体：%s\n", p.StyleVar)
	}
	if p.LayoutType != "" {
		fmt.Fprintf(&b, "- 布局类型：%s\n", p.LayoutType)
	}
	if p.CoverTitle != "" {
		fmt.Fprintf(&b, "- 封面标题：%s\n", p.CoverTitle)
	}
	if len(p.Labels) > 0 {
		fmt.Fprintf(&b, "- 必须出现/白名单标注：%s\n", strings.Join(p.Labels, ", "))
	}
	if paperExcerpt != "" {
		fmt.Fprintf(&b, "- 上传论文文档摘录：\n%s\n", paperExcerpt)
	}
	fmt.Fprintf(&b, "\n【用户需求】\n%s\n", strings.TrimSpace(job.UserPrompt))
	return b.String()
}

// buildFallbackSeedreamPrompt is the deterministic template used when the
// text model is not configured.
func buildFallbackSeedreamPrompt(job *ClaimedJob, p JobParams, paperExcerpt string, isRevision bool) string {
	aspect := orDefault(p.AspectRatio, "16:9")
	lang := labelLangDesc(orDefault(p.LabelLang, "en"))
	var b strings.Builder
	fmt.Fprintf(&b, "%s科研插画，画幅比例 %s，出版级质量，主体清晰、层次分明、边缘干净，无 watermark、无签名、无杂乱文字。\n", skillStyleDirective(job.SkillID), aspect)
	if isRevision {
		fmt.Fprintf(&b, "请严格保持参考图的整体风格、画幅与主体结构，仅按以下修改意见进行精准修订：%s\n", strings.TrimSpace(job.UserPrompt))
	} else {
		fmt.Fprintf(&b, "【科研内容与构图需求】\n%s\n", strings.TrimSpace(job.UserPrompt))
	}
	if excerpt := truncateRunes(paperExcerpt, 2500); excerpt != "" {
		fmt.Fprintf(&b, "【参考论文摘录】\n%s\n", excerpt)
	}
	switch job.SkillID {
	case "medical-illustration":
		fmt.Fprintf(&b, "切面/视角：%s；状态：%s。准确呈现解剖层次、细胞形态与比例，结构引线指向清晰。\n", orDefault(p.ViewPlane, "三维斜剖面"), orDefault(p.State, "正常解剖结构"))
	case "stem-illustration":
		fmt.Fprintf(&b, "场景模板：%s；视觉变体：%s。采用 9 段式科研示意图表达，方向与流向显式清晰，术语标准化。\n", orDefault(p.TemplateID, "09-cross-section"), orDefault(p.StyleVar, "3d-render"))
	case "happy-figure-skill":
		fmt.Fprintf(&b, "布局原型：%s。Nature/Cell 风格跨尺度机制图，分区清楚，实体跨区域特征一致。\n", orDefault(p.LayoutType, "Anatomical/Spatial Zoom"))
	case "biorender-mechanism":
		fmt.Fprintf(&b, "BioRender 风格机制流程图，扁平矢量质感图标、箭头与分区排版整洁，无重叠遮挡。\n")
	case "sci-cover-layered":
		fmt.Fprintf(&b, "Nature/Science 期刊封面级 3D 体积光科学插画，顶部预留 20%% 干净暗色负空间；必须 100%% 纯净无字：零字母、零数字、零水印、零签名。\n")
	}
	if len(p.Labels) > 0 {
		fmt.Fprintf(&b, "必须准确出现的标注术语（逐字拼写）：%s。\n", strings.Join(p.Labels, ", "))
	}
	if job.SkillID != "sci-cover-layered" && job.SkillID != "biorender-mechanism" && p.LabelLang != "unlabeled" {
		fmt.Fprintf(&b, "图中文字要求：%s；字体清晰易读，不出现拼写错误与多余字符。\n", lang)
	}
	if p.LabelLang == "unlabeled" {
		b.WriteString("图中不出现任何文字、字母或数字。\n")
	}
	return b.String()
}

func skillStyleDirective(skillID string) string {
	switch skillID {
	case "medical-illustration":
		return "出版级医学教材 / Nature Reviews 风格高清医学解剖插画，"
	case "stem-illustration":
		return "STEM 科研机制示意图，3D 剖切/矢量信息图质感，"
	case "happy-figure-skill":
		return "Nature/Cell 风格跨尺度科研机制图（Graphical Abstract），"
	case "biorender-mechanism":
		return "BioRender 风格原生矢量感科研机制图，"
	case "sci-cover-layered":
		return "Nature/Science 期刊封面级 3D 科学插画，"
	default:
		return "高水准科研插画，"
	}
}

func fileToDataURL(path string) (string, error) {
	st, err := os.Stat(path)
	if err != nil {
		return "", err
	}
	if st.Size() > 10<<20 {
		return "", fmt.Errorf("基准图超过 10MB，无法作为参考图上传")
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	mime := "image/png"
	switch strings.ToLower(filepath.Ext(path)) {
	case ".jpg", ".jpeg":
		mime = "image/jpeg"
	}
	return "data:" + mime + ";base64," + base64.StdEncoding.EncodeToString(b), nil
}

func cleanCompiledPrompt(s string) string {
	v := strings.TrimSpace(s)
	if strings.HasPrefix(v, "```") {
		if idx := strings.Index(v, "\n"); idx >= 0 {
			v = v[idx+1:]
		}
		v = strings.TrimSuffix(strings.TrimSpace(v), "```")
	}
	v = strings.TrimSpace(v)
	if len(v) >= 2 {
		for _, q := range [][2]string{{`"`, `"`}, {"“", "”"}, {"'", "'"}} {
			if strings.HasPrefix(v, q[0]) && strings.HasSuffix(v, q[1]) && len(v) > 2 {
				v = strings.TrimSpace(v[len(q[0]) : len(v)-len(q[1])])
			}
		}
	}
	return v
}

func truncateRunes(s string, max int) string {
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	return string(r[:max])
}

func writeFileAtomic(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
