package main

import (
	"archive/zip"
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"image/png"
	"io"
	"io/fs"
	"log"
	"mime/multipart"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
)

// ── Worker Transport (Local In-Process & Remote HTTPS Long-Poll) ──────────────

type FinalizedPoster struct {
	PDFPath       string
	PreviewPath   string
	SourceZipPath string
	PDFSizeBytes  int64
	PreviewWidth  int
	PreviewHeight int
}

type Transport interface {
	Poll(ctx context.Context, workerID string, maxConc, runningSlots int) (*ClaimedJob, error)
	ReportProgress(ctx context.Context, workerID, jobID, stage string, pct int, agyConvID string, lines []string) (cancelRequested bool, err error)
	CompleteJob(ctx context.Context, job *ClaimedJob, art *FinalizedPoster, agyConvID, gitTag string) error
	FailJob(ctx context.Context, jobID, errMsg string) error
	FetchInput(ctx context.Context, jobID, relPath, dstPath string) error
}

type LocalTransport struct {
	Hub       *Coordinator
	InputsDir string
	OutputDir string
	PollWait  time.Duration
}

func (t *LocalTransport) Poll(ctx context.Context, workerID string, maxConc, runningSlots int) (*ClaimedJob, error) {
	wait := t.PollWait
	if wait <= 0 {
		wait = 15 * time.Second
	}
	return t.Hub.PollForJob(ctx, workerID, maxConc, runningSlots, wait)
}

func (t *LocalTransport) ReportProgress(ctx context.Context, workerID, jobID, stage string, pct int, agyConvID string, lines []string) (bool, error) {
	return t.Hub.ReportProgress(ctx, workerID, jobID, stage, pct, agyConvID, lines)
}

func (t *LocalTransport) CompleteJob(ctx context.Context, job *ClaimedJob, art *FinalizedPoster, agyConvID, gitTag string) error {
	relDir := filepath.ToSlash(filepath.Join("generated", job.ProjectID, fmt.Sprintf("v%d", job.VersionNum)))
	absDir := filepath.Join(t.OutputDir, filepath.FromSlash(relDir))
	if err := os.MkdirAll(absDir, 0o755); err != nil {
		return err
	}
	if err := copyFileAtomic(art.PDFPath, filepath.Join(absDir, "poster.pdf")); err != nil {
		return err
	}
	if err := copyFileAtomic(art.PreviewPath, filepath.Join(absDir, "preview.png")); err != nil {
		return err
	}
	relZip := ""
	if art.SourceZipPath != "" {
		if err := copyFileAtomic(art.SourceZipPath, filepath.Join(absDir, "source.zip")); err == nil {
			relZip = relDir + "/source.zip"
		}
	}
	_, err := t.Hub.ReportComplete(ctx, job.JobID, CompleteJobInput{
		PDFFile:       relDir + "/poster.pdf",
		PreviewFile:   relDir + "/preview.png",
		SourceZipFile: relZip,
		PDFSizeBytes:  art.PDFSizeBytes,
		PreviewWidth:  art.PreviewWidth,
		PreviewHeight: art.PreviewHeight,
		AgyConvID:     agyConvID,
		GitTag:        gitTag,
	})
	return err
}

func (t *LocalTransport) FailJob(ctx context.Context, jobID, errMsg string) error {
	return t.Hub.ReportFail(ctx, jobID, errMsg)
}

func (t *LocalTransport) FetchInput(ctx context.Context, jobID, relPath, dstPath string) error {
	src := filepath.Join(t.InputsDir, filepath.FromSlash(relPath))
	return copyFileAtomic(src, dstPath)
}

type HTTPTransport struct {
	ServerURL string
	Token     string
	Client    *http.Client
	PollWait  time.Duration
}

func NewHTTPTransport(serverURL, token string, pollWait time.Duration) *HTTPTransport {
	if pollWait <= 0 {
		pollWait = 20 * time.Second
	}
	return &HTTPTransport{
		ServerURL: strings.TrimRight(serverURL, "/"),
		Token:     token,
		PollWait:  pollWait,
		Client:    &http.Client{Timeout: 5 * time.Minute},
	}
}

func (h *HTTPTransport) doJSON(ctx context.Context, method, path string, body any, out any) (int, error) {
	var r io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return 0, err
		}
		r = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, h.ServerURL+path, r)
	if err != nil {
		return 0, err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if h.Token != "" {
		req.Header.Set("Authorization", "Bearer "+h.Token)
	}
	resp, err := h.Client.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNoContent {
		return resp.StatusCode, nil
	}
	data, _ := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if resp.StatusCode >= 400 {
		return resp.StatusCode, fmt.Errorf("HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(data)))
	}
	if out != nil && len(data) > 0 {
		if err := json.Unmarshal(data, out); err != nil {
			return resp.StatusCode, err
		}
	}
	return resp.StatusCode, nil
}

func (h *HTTPTransport) Poll(ctx context.Context, workerID string, maxConc, runningSlots int) (*ClaimedJob, error) {
	pCtx, cancel := context.WithTimeout(ctx, h.PollWait+15*time.Second)
	defer cancel()
	var resp struct {
		Job *ClaimedJob `json:"job"`
	}
	code, err := h.doJSON(pCtx, http.MethodPost, "/api/worker/poll", map[string]any{
		"workerId":      workerID,
		"maxConcurrent": maxConc,
		"runningSlots":  runningSlots,
	}, &resp)
	if err != nil {
		return nil, err
	}
	if code == http.StatusNoContent {
		return nil, nil
	}
	return resp.Job, nil
}

func (h *HTTPTransport) ReportProgress(ctx context.Context, workerID, jobID, stage string, pct int, agyConvID string, lines []string) (bool, error) {
	var resp struct {
		Cancel bool `json:"cancel"`
	}
	_, err := h.doJSON(ctx, http.MethodPost, "/api/worker/jobs/"+jobID+"/progress", map[string]any{
		"workerId":          workerID,
		"stage":             stage,
		"pct":               pct,
		"agyConversationId": agyConvID,
		"lines":             lines,
	}, &resp)
	return resp.Cancel, err
}

func (h *HTTPTransport) FailJob(ctx context.Context, jobID, errMsg string) error {
	_, err := h.doJSON(ctx, http.MethodPost, "/api/worker/jobs/"+jobID+"/fail", map[string]any{
		"errorMsg": errMsg,
	}, nil)
	return err
}

func (h *HTTPTransport) FetchInput(ctx context.Context, jobID, relPath, dstPath string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, h.ServerURL+"/api/worker/inputs/"+jobID, nil)
	if err != nil {
		return err
	}
	if h.Token != "" {
		req.Header.Set("Authorization", "Bearer "+h.Token)
	}
	resp, err := h.Client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download input HTTP %d", resp.StatusCode)
	}
	if err := os.MkdirAll(filepath.Dir(dstPath), 0o755); err != nil {
		return err
	}
	f, err := os.Create(dstPath)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = io.Copy(f, resp.Body)
	return err
}

func (h *HTTPTransport) CompleteJob(ctx context.Context, job *ClaimedJob, art *FinalizedPoster, agyConvID, gitTag string) error {
	pdfSHA, err := sha256File(art.PDFPath)
	if err != nil {
		return err
	}

	pr, pw := io.Pipe()
	mw := multipart.NewWriter(pw)

	go func() {
		var wErr error
		defer func() {
			_ = mw.Close()
			if wErr != nil {
				_ = pw.CloseWithError(wErr)
			} else {
				_ = pw.Close()
			}
		}()

		writeField := func(k, v string) error {
			return mw.WriteField(k, v)
		}
		writeFilePart := func(field, filename, srcPath string) error {
			part, err := mw.CreateFormFile(field, filename)
			if err != nil {
				return err
			}
			f, err := os.Open(srcPath)
			if err != nil {
				return err
			}
			defer f.Close()
			_, err = io.Copy(part, f)
			return err
		}

		_ = writeField("pdfSha256", pdfSHA)
		_ = writeField("agyConversationId", agyConvID)
		_ = writeField("gitTag", gitTag)
		_ = writeField("previewWidth", strconv.Itoa(art.PreviewWidth))
		_ = writeField("previewHeight", strconv.Itoa(art.PreviewHeight))

		if wErr = writeFilePart("pdf", "poster.pdf", art.PDFPath); wErr != nil {
			return
		}
		if wErr = writeFilePart("preview", "preview.png", art.PreviewPath); wErr != nil {
			return
		}
		if art.SourceZipPath != "" {
			if wErr = writeFilePart("sourceZip", "source.zip", art.SourceZipPath); wErr != nil {
				return
			}
		}
	}()

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, h.ServerURL+"/api/worker/jobs/"+job.JobID+"/complete", pr)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", mw.FormDataContentType())
	if h.Token != "" {
		req.Header.Set("Authorization", "Bearer "+h.Token)
	}
	resp, err := h.Client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
		return fmt.Errorf("upload complete HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(b)))
	}
	return nil
}

// ── Git Worktree Workspace Manager ────────────────────────────────────────────

type WorkspaceManager struct {
	RootDir  string
	GitBin   string
	SkillDir string

	mu    sync.Mutex
	locks map[string]*sync.Mutex
}

func NewWorkspaceManager(rootDir, gitBin, skillDir string) *WorkspaceManager {
	return &WorkspaceManager{
		RootDir:  rootDir,
		GitBin:   gitBin,
		SkillDir: skillDir,
		locks:    make(map[string]*sync.Mutex),
	}
}

func (wm *WorkspaceManager) projectLock(projectID string) *sync.Mutex {
	wm.mu.Lock()
	defer wm.mu.Unlock()
	l, ok := wm.locks[projectID]
	if !ok {
		l = &sync.Mutex{}
		wm.locks[projectID] = l
	}
	return l
}

func (wm *WorkspaceManager) RepoDir(projectID string) string {
	return filepath.Join(wm.RootDir, projectID, "repo")
}

func (wm *WorkspaceManager) JobDir(projectID string, versionNum int) string {
	return filepath.Join(wm.RootDir, projectID, "jobs", fmt.Sprintf("v%d", versionNum))
}

func (wm *WorkspaceManager) ensureRepoLocked(ctx context.Context, projectID string) (string, error) {
	repoDir := wm.RepoDir(projectID)
	if _, err := os.Stat(filepath.Join(repoDir, ".git")); err == nil {
		return repoDir, nil
	}
	if err := os.MkdirAll(repoDir, 0o755); err != nil {
		return "", err
	}
	if err := wm.runGit(ctx, repoDir, "init", "-q"); err != nil {
		return "", err
	}
	_ = wm.runGit(ctx, repoDir, "config", "user.name", "Poster Studio")
	_ = wm.runGit(ctx, repoDir, "config", "user.email", "poster-studio@local")

	// Note: keep input/paper_src tracked or preserved across revisions so v2 revisions retain extracted paper figures!
	gitignore := "out/*.pdf\nout/*.zip\n.agents/\n.DS_Store\n*.log\n*.aux\n*.xdv\n"
	if err := os.WriteFile(filepath.Join(repoDir, ".gitignore"), []byte(gitignore), 0o644); err != nil {
		return "", err
	}
	_ = wm.runGit(ctx, repoDir, "add", ".gitignore")
	_ = wm.runGit(ctx, repoDir, "commit", "-q", "-m", "init poster workspace")
	return repoDir, nil
}

func (wm *WorkspaceManager) PrepareJobWorktree(ctx context.Context, projectID string, versionNum int, baseGitTag string) (string, error) {
	lock := wm.projectLock(projectID)
	lock.Lock()
	defer lock.Unlock()

	repoDir, err := wm.ensureRepoLocked(ctx, projectID)
	if err != nil {
		return "", fmt.Errorf("init repo: %w", err)
	}
	jobDir := wm.JobDir(projectID, versionNum)
	_ = wm.removeWorktreeLocked(ctx, repoDir, jobDir, versionNum)
	if err := os.MkdirAll(filepath.Dir(jobDir), 0o755); err != nil {
		return "", err
	}

	startPoint := "HEAD"
	if baseGitTag != "" {
		if err := wm.runGit(ctx, repoDir, "rev-parse", "--verify", "--quiet", baseGitTag); err == nil {
			startPoint = baseGitTag
		}
	}
	branch := fmt.Sprintf("job-v%d", versionNum)
	_ = wm.runGit(ctx, repoDir, "branch", "-D", branch)
	if err := wm.runGit(ctx, repoDir, "worktree", "add", "-q", "-b", branch, jobDir, startPoint); err != nil {
		return "", fmt.Errorf("git worktree add: %w", err)
	}

	for _, sub := range []string{"input", "out"} {
		if err := os.MkdirAll(filepath.Join(jobDir, sub), 0o755); err != nil {
			return "", err
		}
	}

	// Inject latex-posters skill into .agents/skills/latex-posters
	if wm.SkillDir != "" {
		dstSkill := filepath.Join(jobDir, ".agents", "skills", "latex-posters")
		_ = os.MkdirAll(filepath.Dir(dstSkill), 0o755)
		_ = os.RemoveAll(dstSkill)
		_ = os.Symlink(wm.SkillDir, dstSkill)
	}
	return jobDir, nil
}

func (wm *WorkspaceManager) CommitAndTag(ctx context.Context, projectID string, versionNum int) (string, error) {
	lock := wm.projectLock(projectID)
	lock.Lock()
	defer lock.Unlock()

	jobDir := wm.JobDir(projectID, versionNum)
	tag := fmt.Sprintf("v%d", versionNum)
	if err := wm.runGit(ctx, jobDir, "add", "-A"); err != nil {
		return "", err
	}
	if err := wm.runGit(ctx, jobDir, "commit", "-q", "--allow-empty", "-m", "poster "+tag); err != nil {
		return "", err
	}
	if err := wm.runGit(ctx, jobDir, "tag", "-f", tag); err != nil {
		return "", err
	}
	return tag, nil
}

func (wm *WorkspaceManager) CleanupJobWorktree(ctx context.Context, projectID string, versionNum int) {
	lock := wm.projectLock(projectID)
	lock.Lock()
	defer lock.Unlock()

	repoDir := wm.RepoDir(projectID)
	jobDir := wm.JobDir(projectID, versionNum)
	_ = wm.removeWorktreeLocked(ctx, repoDir, jobDir, versionNum)
}

func (wm *WorkspaceManager) removeWorktreeLocked(ctx context.Context, repoDir, jobDir string, versionNum int) error {
	_ = wm.runGit(ctx, repoDir, "worktree", "remove", "--force", jobDir)
	_ = os.RemoveAll(jobDir)
	_ = wm.runGit(ctx, repoDir, "worktree", "prune")
	_ = wm.runGit(ctx, repoDir, "branch", "-D", fmt.Sprintf("job-v%d", versionNum))
	return nil
}

func (wm *WorkspaceManager) runGit(ctx context.Context, dir string, args ...string) error {
	cmd := exec.CommandContext(ctx, wm.GitBin, args...)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("git %v: %w (%s)", args, err, string(out))
	}
	return nil
}

// ── Prompt Builder ────────────────────────────────────────────────────────────

// promoteSeedPosterIfPresent checks if input/paper_src/poster.tex already exists (e.g. when revising from a showcase seed bundle)
// and promotes its files to jobDir root so the agent edits the existing poster directly instead of starting from scratch.
func promoteSeedPosterIfPresent(jobDir string) bool {
	seedTex := filepath.Join(jobDir, "input", "paper_src", "poster.tex")
	rootTex := filepath.Join(jobDir, "poster.tex")
	if _, err := os.Stat(rootTex); err == nil {
		return true
	}
	if st, err := os.Stat(seedTex); err != nil || st.IsDir() {
		return false
	}
	srcRoot := filepath.Join(jobDir, "input", "paper_src")
	_ = filepath.WalkDir(srcRoot, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		rel, rErr := filepath.Rel(srcRoot, path)
		if rErr != nil {
			return nil
		}
		dst := filepath.Join(jobDir, rel)
		_ = copyFileAtomic(path, dst)
		return nil
	})
	_, err := os.Stat(rootTex)
	return err == nil
}

func BuildPosterExecutionPrompt(job *ClaimedJob, tectonicBin string, hasSeedPoster bool) string {
	o := NormalizePosterOptions(job.Options)

	var sizeSpec string
	switch o.PaperSize {
	case "a1":
		if o.Orientation == "portrait" {
			sizeSpec = "A1 竖版（594 × 841 mm，portrait）"
		} else {
			sizeSpec = "A1 横版（841 × 594 mm，landscape）"
		}
	case "36x48":
		if o.Orientation == "portrait" {
			sizeSpec = "北美会议标准 36 × 48 inches 竖版（91.44 × 121.92 cm，portrait）"
		} else {
			sizeSpec = "北美会议标准 48 × 36 inches 横版（121.92 × 91.44 cm，landscape）"
		}
	default:
		if o.Orientation == "portrait" {
			sizeSpec = "A0 竖版（841 × 1189 mm，a0paper, portrait）"
		} else {
			sizeSpec = "A0 横版（1189 × 841 mm，a0paper, landscape）"
		}
	}

	var paletteSpec string
	switch o.Palette {
	case "emerald-slate":
		paletteSpec = "松石青绿（主色深松石绿 RGB(15,82,87)，辅色青蓝 RGB(20,130,135)，强调色暖琥珀 RGB(217,119,6)，页面浅冷灰底 RGB(241,246,245) + 纯白卡片）"
	case "burgundy-warm":
		paletteSpec = "经典学院酒红（主色深酒红 RGB(114,28,36)，辅色暖赤褐 RGB(166,58,66)，强调色古铜金 RGB(180,105,14)，页面暖白灰底 RGB(247,244,242) + 纯白卡片）"
	case "minimal-mono":
		paletteSpec = "极简高对比碳灰（主色深碳黑 RGB(24,24,27)，辅色钢蓝灰 RGB(63,63,70)，强调色宝蓝 RGB(37,99,235)，页面浅灰底 RGB(244,244,245) + 纯白卡片）"
	default:
		paletteSpec = "现代学术深蓝（主色深海蓝 RGB(15,52,96)，辅色科技蓝 RGB(31,111,178)，强调色琥珀橙 RGB(217,119,6)，页面浅冷灰蓝底 RGB(241,245,249) + 纯白圆角卡片）"
	}

	var langSpec string
	if o.Language == "en" {
		langSpec = "English（英文原汁原味国际顶会风格，使用 fontspec 设置 Helvetica Neue 无衬线字体）"
	} else {
		langSpec = "简体中文（精炼中文学术解读版，标题可保留英文原名+中文副标题；必须使用 fontspec + xeCJK，设置 \\setmainfont{Helvetica Neue}、\\setsansfont{Helvetica Neue}、\\setCJKmainfont{Hiragino Sans GB}、\\setCJKsansfont{Hiragino Sans GB}、\\setCJKmonofont{Hiragino Sans GB}，禁止硬编码 STHeiti Medium 作为 BoldFont）"
	}

	var densitySpec string
	switch o.Density {
	case "visual":
		densitySpec = "视觉极简型（总词数约 300-450 词，大图少字、短要点列表，留白充裕）"
	case "detailed":
		densitySpec = "详实技术型（总词数约 700-900 词，完整呈现核心数学公式、架构图、主实验对比表与消融结论）"
	default:
		densitySpec = "均衡图文型（总词数约 500-700 词，包含研究痛点、关键指标亮点、核心公式、原论文架构图与实验结果对比表）"
	}

	tectonicCmd := tectonicBin
	if tectonicCmd == "" {
		tectonicCmd = "tectonic"
	}

	if job.ActionType == "revise" || (hasSeedPoster && strings.TrimSpace(o.ExtraNotes) != "") {
		baseVer := 1
		if job.BaseVersionNum != nil {
			baseVer = *job.BaseVersionNum
		}
		revText := strings.TrimSpace(job.UserPrompt)
		if revText == "" {
			revText = strings.TrimSpace(o.ExtraNotes)
		}
		return fmt.Sprintf(`请阅读并遵循 .agents/skills/latex-posters/SKILL.md 的质量规范，在当前工作目录已有的海报源码（poster.tex，基准版本 v%d）基础上进行修改。

【用户的修改意见】：
%s

【当前目标版式参数】：
- LaTeX 宏包/模板：%s
- 纸张画幅与方向：%s
- 分栏数：%d 栏
- 配色方案：%s
- 海报语言：%s
- 信息密度：%s

【工程执行与强制视觉校对要求】：
1. 注意：在 tikzposter 的 \settitle 或 \block 内严禁嵌套 \begin{tikzpicture}（请使用 \fcolorbox / \parbox 制作徽章或指标卡），且不要加载与 tikzposter 冲突的 hyperref 宏包，使用 \tikzposterlatexaffectionproofoff 去除右下角水印。
2. 修改 poster.tex 后，运行 %q -X compile poster.tex 编译出 poster.pdf，并复制到 out/poster.pdf。
3. 使用 macOS swift CoreGraphics 将 out/poster.pdf 第 1 页渲染为 2400px 宽的 PNG 保存到 out/preview.png。
4. 必须调用 read_file 查看 out/preview.png 做视觉质检：确认严格只有 1 页、各栏底部对齐、无任何卡片掉出页面底边被截断、无文字溢出或重叠；如发现排版瑕疵必须继续微调 poster.tex 并重编直到版面美观对齐！`,
			baseVer, strings.TrimSpace(job.UserPrompt),
			o.Engine, sizeSpec, o.Columns, paletteSpec, langSpec, densitySpec, tectonicCmd,
		)
	}

	extraClause := ""
	if o.VenueBadge != "" {
		extraClause += fmt.Sprintf("\n- 标题栏右上角徽章文字：%s", o.VenueBadge)
	}
	if o.ExtraNotes != "" {
		extraClause += fmt.Sprintf("\n- 用户补充要求：%s", o.ExtraNotes)
	}

	return fmt.Sprintf(`请先阅读 .agents/skills/latex-posters/SKILL.md，将当前目录 input/ 下的学术论文制作成一张高水准、印刷级的学术研究海报。

【输入论文位置与原图保真铁律】：
- 若 input/paper_src/ 存在，其中包含该论文的官方 LaTeX 源码（.tex）与高清/矢量原图素材：你必须使用 \includegraphics 直接引用原作者提供的矢量原图（.pdf / .eps）或原始最高清位图（.png / .jpg），严禁将矢量图二次截图转存为低清位图或缩小图片分辨率！
- 若只有 input/paper.pdf（无 TeX 源码）：如需插入原论文架构图或实验图，优先使用 \includegraphics[page=页码, trim=左 下 右 上, clip]{input/paper.pdf} 直接做矢量级无损裁切引用，或从已为你预渲染的 3200px 超清页面图 input/pdf_pages/page_*.png 中原尺寸无损裁剪保存到 figures/ 目录引用，严禁降低分辨率或捏造任何实验图表！

【海报设计规格】：
- LaTeX 宏包/模板：%s
- 纸张画幅与方向：%s
- 分栏布局：%d 栏（各栏内容高度须均衡协调、底边尽量齐平）
- 配色方案：%s
- 海报语言：%s
- 信息密度：%s%s

【必须遵循的排雷与工程交付要求】：
1. 若使用 tikzposter：使用 \tikzposterlatexaffectionproofoff 关闭右下角水印；不要加载 hyperref（避免 .aux 报错）；在 \settitle 和 \block 内部绝对不要嵌套 \begin{tikzpicture}（徽章和高亮数字卡片请用 \fcolorbox + \parbox 实现）；若论文有链接（如 arXiv 链接），可在角落用 qrcode 宏包放一个二维码。
2. 将主文件命名为工作目录根下的 poster.tex（引用的图片使用相对路径）。
3. 使用命令 %q -X compile poster.tex 编译生成单页 PDF，并将最终 PDF 复制为 out/poster.pdf。
4. 使用 swift CoreGraphics 脚本（或图像工具）将 out/poster.pdf 渲染成宽度 2400px 的高清预览图 out/preview.png。
5. 【强制视觉自检闭环】：你必须用 read_file 查看渲染出的 out/preview.png！仔细检查：(a) PDF 是否严格只有 1 页；(b) 右栏/中栏/左栏底部是否有卡片超出页面被截断；(c) 图片顶部/底部是否裁切不当、表格是否过窄或超宽。若有任何问题，立即调整 poster.tex 图片高度/间距并重新编译渲染，再次查看 out/preview.png 直至排版达到出版级水准！`,
		o.Engine, sizeSpec, o.Columns, paletteSpec, langSpec, densitySpec, extraClause, tectonicCmd,
	)
}

// ── Agy Process Runner ────────────────────────────────────────────────────────

type AgyRunConfig struct {
	AgyBin     string
	Model      string
	WorkDir    string
	ConvMode   string // "new" | "resume"
	BaseConvID string
	Prompt     string
	Timeout    time.Duration
	OnProgress func(stage string, pct int, convID string, logLine string)
}

type AgyRunResult struct {
	ConversationID string
	ResponseText   string
}

type agyStreamEnvelope struct {
	Event          string `json:"event"`
	Type           string `json:"type"`
	ConversationID string `json:"conversation_id"`
	ToolName       string `json:"tool_name"`
	Name           string `json:"name"`
	Error          string `json:"error"`
	Result         *struct {
		ConversationID string `json:"conversation_id"`
		Status         string `json:"status"`
		Response       string `json:"response"`
		Error          string `json:"error"`
	} `json:"result"`
}

func RunAgyPoster(ctx context.Context, cfg AgyRunConfig) (*AgyRunResult, error) {
	runCtx := ctx
	var cancel context.CancelFunc
	if cfg.Timeout > 0 {
		runCtx, cancel = context.WithTimeout(ctx, cfg.Timeout)
		defer cancel()
	}

	var argv []string
	if strings.TrimSpace(cfg.Model) != "" {
		argv = append(argv, "--model", strings.TrimSpace(cfg.Model))
	}
	argv = append(argv, "--dangerously-skip-permissions", "--output-format", "stream-json")
	if cfg.ConvMode == "resume" && strings.TrimSpace(cfg.BaseConvID) != "" {
		argv = append(argv, "--conversation", strings.TrimSpace(cfg.BaseConvID))
	}
	argv = append(argv, "-p", cfg.Prompt)

	cmd := exec.Command(cfg.AgyBin, argv...)
	cmd.Dir = cfg.WorkDir
	cmd.Env = buildWorkerChildEnv()
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		log.Printf("[poster-worker] start agy (%s) failed: %v", cfg.AgyBin, err)
		return nil, errors.New("启动海报排版引擎失败")
	}

	pgid := cmd.Process.Pid
	doneCh := make(chan struct{})
	var killOnce sync.Once
	terminateGroup := func() {
		killOnce.Do(func() {
			_ = syscall.Kill(-pgid, syscall.SIGTERM)
			timer := time.NewTimer(8 * time.Second)
			defer timer.Stop()
			select {
			case <-doneCh:
			case <-timer.C:
				_ = syscall.Kill(-pgid, syscall.SIGKILL)
			}
		})
	}
	go func() {
		select {
		case <-runCtx.Done():
			terminateGroup()
		case <-doneCh:
		}
	}()

	res := &AgyRunResult{}
	var mu sync.Mutex
	curStage := "2/5 阅读论文与提炼核心图表..."
	curPct := 22

	emit := func(stage string, pct int, convID, line string) {
		mu.Lock()
		if convID != "" {
			res.ConversationID = convID
		}
		if pct > curPct {
			curPct = pct
		}
		if stage != "" {
			curStage = stage
		}
		st, p, cid := curStage, curPct, res.ConversationID
		mu.Unlock()
		if cfg.OnProgress != nil {
			cfg.OnProgress(st, p, cid, line)
		}
	}

	emit(curStage, curPct, "", "[engine] 已启动学术海报排版引擎，开始解析论文结构...")

	var wg sync.WaitGroup
	wg.Add(2)

	// Parse stream-json stdout
	go func() {
		defer wg.Done()
		sc := bufio.NewScanner(stdout)
		sc.Buffer(make([]byte, 0, 64*1024), 4<<20)
		toolCalls := 0
		for sc.Scan() {
			line := strings.TrimSpace(sc.Text())
			if line == "" || !strings.HasPrefix(line, "{") {
				continue
			}
			var env agyStreamEnvelope
			if json.Unmarshal([]byte(line), &env) != nil {
				continue
			}
			cid := env.ConversationID
			if env.Result != nil && env.Result.ConversationID != "" {
				cid = env.Result.ConversationID
			}
			tool := env.ToolName
			if tool == "" {
				tool = env.Name
			}
			if tool != "" {
				toolCalls++
				switch tool {
				case "read_file":
					emit("2/5 阅读论文结构与审查图表...", minInt(38, 22+toolCalls*2), cid, "[engine] 正在阅读论文结构与审视原图素材...")
				case "write_file", "edit_file":
					emit("3/5 编写与微调 LaTeX 海报排版源码...", minInt(66, 42+toolCalls*3), cid, "[engine] 正在编写与微调 poster.tex 排版源码...")
				case "run_command":
					emit("4/5 Tectonic 编译 PDF 与渲染高清预览...", minInt(86, 68+toolCalls*3), cid, "[compile] 正在执行 LaTeX 编译与版面视觉校验...")
				default:
					emit("", minInt(85, curPct+1), cid, "")
				}
			}
			if env.Result != nil {
				mu.Lock()
				if env.Result.Response != "" {
					res.ResponseText = env.Result.Response
				}
				if env.Result.ConversationID != "" {
					res.ConversationID = env.Result.ConversationID
				}
				mu.Unlock()
			}
		}
	}()

	// Drain stderr
	var stderrTail []string
	var stderrMu sync.Mutex
	go func() {
		defer wg.Done()
		sc := bufio.NewScanner(stderr)
		sc.Buffer(make([]byte, 0, 16*1024), 512*1024)
		for sc.Scan() {
			t := strings.TrimSpace(sc.Text())
			if t == "" {
				continue
			}
			stderrMu.Lock()
			stderrTail = append(stderrTail, t)
			if len(stderrTail) > 12 {
				stderrTail = stderrTail[len(stderrTail)-12:]
			}
			stderrMu.Unlock()
		}
	}()

	// Periodic heartbeat while agy is thinking/compiling so cloud lease never expires
	hbDone := make(chan struct{})
	go func() {
		ticker := time.NewTicker(20 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-hbDone:
				return
			case <-runCtx.Done():
				return
			case <-ticker.C:
				emit("", curPct, "", "")
			}
		}
	}()

	waitErr := cmd.Wait()
	close(doneCh)
	close(hbDone)
	wg.Wait()

	if runCtx.Err() != nil {
		return res, runCtx.Err()
	}
	if waitErr != nil {
		stderrMu.Lock()
		tail := strings.Join(stderrTail, " | ")
		stderrMu.Unlock()
		log.Printf("[poster-worker] agy exited with error (%v): %s", waitErr, tail)
		return res, fmt.Errorf("排版引擎执行异常 (%v)", waitErr)
	}
	return res, nil
}

func buildWorkerChildEnv() []string {
	env := os.Environ()
	home := homeDir()
	extraPaths := []string{
		filepath.Join(home, ".local", "bin"),
		"/opt/homebrew/bin",
		"/usr/local/bin",
		"/Library/TeX/texbin",
	}
	pathIdx := -1
	curPath := ""
	for i, kv := range env {
		if strings.HasPrefix(kv, "PATH=") {
			pathIdx = i
			curPath = kv[5:]
			break
		}
	}
	merged := strings.Join(extraPaths, string(os.PathListSeparator))
	if curPath != "" {
		merged = merged + string(os.PathListSeparator) + curPath
	}
	if pathIdx >= 0 {
		env[pathIdx] = "PATH=" + merged
	} else {
		env = append(env, "PATH="+merged)
	}
	return env
}

// ── Deterministic Post-Compile, Preview Render & Source Zip Packaging ─────────

func FinalizePosterOutputs(ctx context.Context, jobDir, tectonicBin string, logFn func(string)) (*FinalizedPoster, error) {
	texPath := findPosterTex(jobDir)
	outDir := filepath.Join(jobDir, "out")
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return nil, err
	}

	outPDF := filepath.Join(outDir, "poster.pdf")
	if _, err := os.Stat(outPDF); os.IsNotExist(err) {
		// Check if poster.pdf was compiled next to poster.tex
		if texPath != "" {
			candPDF := strings.TrimSuffix(texPath, filepath.Ext(texPath)) + ".pdf"
			if _, sErr := os.Stat(candPDF); sErr == nil {
				_ = copyFileAtomic(candPDF, outPDF)
			} else if tectonicBin != "" {
				logFn("[compile] 正在执行 Tectonic 最终编译校验...")
				cCtx, cancel := context.WithTimeout(ctx, 3*time.Minute)
				cmd := exec.CommandContext(cCtx, tectonicBin, "-X", "compile", texPath)
				cmd.Dir = filepath.Dir(texPath)
				out, cErr := cmd.CombinedOutput()
				cancel()
				if cErr != nil {
					return nil, fmt.Errorf("LaTeX 编译失败: %v (%s)", cErr, truncateStr(SanitizePublicText(string(out)), 220))
				}
				if _, sErr := os.Stat(candPDF); sErr == nil {
					_ = copyFileAtomic(candPDF, outPDF)
				}
			}
		}
	}

	st, err := os.Stat(outPDF)
	if err != nil || st.Size() < 512 {
		return nil, errors.New("未生成有效的 poster.pdf 海报文件")
	}
	if err := ensureValidPDF(outPDF); err != nil {
		return nil, err
	}

	outPNG := filepath.Join(outDir, "preview.png")
	pages, w, h, renderErr := renderOrInspectPreview(ctx, outPDF, outPNG)
	if renderErr != nil {
		return nil, renderErr
	}
	if pages > 1 {
		return nil, fmt.Errorf("生成了 %d 页，海报必须为单页", pages)
	}

	outZip := filepath.Join(outDir, "source.zip")
	if err := packageLatexSourceZip(jobDir, texPath, outZip); err != nil {
		log.Printf("[poster-worker] packageLatexSourceZip err: %v", err)
		logFn("[warn] 打包源码 ZIP 失败（不影响 PDF 交付）")
		outZip = ""
	}

	return &FinalizedPoster{
		PDFPath:       outPDF,
		PreviewPath:   outPNG,
		SourceZipPath: outZip,
		PDFSizeBytes:  st.Size(),
		PreviewWidth:  w,
		PreviewHeight: h,
	}, nil
}

func findPosterTex(jobDir string) string {
	candidates := []string{
		filepath.Join(jobDir, "poster.tex"),
		filepath.Join(jobDir, "out", "poster.tex"),
		filepath.Join(jobDir, "main.tex"),
	}
	for _, c := range candidates {
		if st, err := os.Stat(c); err == nil && !st.IsDir() {
			return c
		}
	}
	var found string
	_ = filepath.WalkDir(jobDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			if d != nil && d.IsDir() && (d.Name() == "paper_src" || d.Name() == ".git" || d.Name() == ".agents") {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasSuffix(strings.ToLower(d.Name()), ".tex") && found == "" {
			found = path
		}
		return nil
	})
	return found
}

func renderOrInspectPreview(ctx context.Context, pdfPath, pngPath string) (pages, width, height int, err error) {
	if runtime.GOOS == "darwin" {
		if _, lookErr := exec.LookPath("swift"); lookErr == nil {
			const swiftRender = `
import Foundation
import CoreGraphics
import ImageIO
import UniformTypeIdentifiers

let args = CommandLine.arguments
guard args.count >= 3 else { exit(2) }
guard let doc = CGPDFDocument(URL(fileURLWithPath: args[1]) as CFURL), let page = doc.page(at: 1) else {
    fputs("cannot open pdf\n", stderr); exit(1)
}
let box = page.getBoxRect(.mediaBox)
let targetLongEdge: CGFloat = 5600.0
let scale: CGFloat = targetLongEdge / max(box.width, box.height, 1.0)
let w = max(Int(box.width * scale), 1)
let h = max(Int(box.height * scale), 1)
let cs = CGColorSpaceCreateDeviceRGB()
guard let ctx = CGContext(data: nil, width: w, height: h, bitsPerComponent: 8, bytesPerRow: 0, space: cs, bitmapInfo: CGImageAlphaInfo.premultipliedLast.rawValue) else { exit(1) }
ctx.interpolationQuality = .high
ctx.setAllowsAntialiasing(true)
ctx.setShouldAntialias(true)
ctx.setFillColor(CGColor(red: 1, green: 1, blue: 1, alpha: 1))
ctx.fill(CGRect(x: 0, y: 0, width: w, height: h))
ctx.scaleBy(x: scale, y: scale)
ctx.drawPDFPage(page)
guard let img = ctx.makeImage(),
      let dest = CGImageDestinationCreateWithURL(URL(fileURLWithPath: args[2]) as CFURL, UTType.png.identifier as CFString, 1, nil) else { exit(1) }
CGImageDestinationAddImage(dest, img, nil)
CGImageDestinationFinalize(dest)
print("\(doc.numberOfPages) \(w) \(h)")
`
			// Always render fresh preview from final PDF so preview 100% matches final poster.pdf
			rCtx, cancel := context.WithTimeout(ctx, 40*time.Second)
			defer cancel()
			out, sErr := exec.CommandContext(rCtx, "swift", "-e", swiftRender, pdfPath, pngPath).Output()
			if sErr == nil {
				parts := strings.Fields(strings.TrimSpace(string(out)))
				if len(parts) == 3 {
					pages, _ = strconv.Atoi(parts[0])
					width, _ = strconv.Atoi(parts[1])
					height, _ = strconv.Atoi(parts[2])
					return pages, width, height, nil
				}
			}
		}
	}

	// Fallback if preview.png was already created by the agent or test stub
	if f, oErr := os.Open(pngPath); oErr == nil {
		defer f.Close()
		cfg, pErr := png.DecodeConfig(f)
		if pErr == nil {
			return 1, cfg.Width, cfg.Height, nil
		}
	}
	return 0, 0, 0, errors.New("无法将生成的 PDF 渲染为 PNG 预览图")
}

func packageLatexSourceZip(jobDir, texPath, outZipPath string) error {
	if texPath == "" {
		return errors.New("no poster.tex found")
	}
	texBytes, err := os.ReadFile(texPath)
	if err != nil {
		return err
	}
	texContent := string(texBytes)
	baseDir := filepath.Dir(texPath)

	zf, err := os.Create(outZipPath)
	if err != nil {
		return err
	}
	defer zf.Close()

	zw := zip.NewWriter(zf)
	defer zw.Close()

	addFile := func(srcAbs, zipRel string) error {
		zipRel = filepath.ToSlash(strings.TrimPrefix(zipRel, "/"))
		f, err := os.Open(srcAbs)
		if err != nil {
			return err
		}
		defer f.Close()
		st, err := f.Stat()
		if err != nil {
			return err
		}
		hdr, err := zip.FileInfoHeader(st)
		if err != nil {
			return err
		}
		hdr.Name = zipRel
		hdr.Method = zip.Deflate
		w, err := zw.CreateHeader(hdr)
		if err != nil {
			return err
		}
		_, err = io.Copy(w, f)
		return err
	}

	if err := addFile(texPath, filepath.Base(texPath)); err != nil {
		return err
	}

	// Include any local .cls / .sty / .bib and any images inside figures/ or referenced from input/paper_src/
	_ = filepath.WalkDir(baseDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		rel, rErr := filepath.Rel(baseDir, path)
		if rErr != nil || rel == "." {
			return nil
		}
		relSlash := filepath.ToSlash(rel)
		if d.IsDir() {
			if d.Name() == ".git" || d.Name() == ".agents" || d.Name() == "out" || d.Name() == "pdf_pages" {
				return filepath.SkipDir
			}
			return nil
		}
		if path == texPath {
			return nil
		}
		ext := strings.ToLower(filepath.Ext(d.Name()))
		switch ext {
		case ".cls", ".sty", ".bib":
			if !strings.HasPrefix(relSlash, "input/paper_src/") {
				_ = addFile(path, relSlash)
			}
		case ".png", ".jpg", ".jpeg", ".pdf":
			if d.Name() == "poster.pdf" || d.Name() == "paper.pdf" {
				return nil
			}
			baseNoExt := strings.TrimSuffix(relSlash, filepath.Ext(relSlash))
			if strings.HasPrefix(relSlash, "figures/") ||
				strings.Contains(texContent, relSlash) ||
				strings.Contains(texContent, baseNoExt) ||
				strings.Contains(texContent, d.Name()) {
				_ = addFile(path, relSlash)
			}
		}
		return nil
	})
	return nil
}

// ── Worker Loop Runner ────────────────────────────────────────────────────────

type WorkerRunner struct {
	Cfg       Config
	Transport Transport
	Workspace *WorkspaceManager
	// CustomExecHook allows deterministic unit testing without invoking real agy.
	CustomExecHook func(ctx context.Context, job *ClaimedJob, jobDir string, report func(stage string, pct int, line string)) (convID string, err error)

	running atomic.Int32
}

func NewWorkerRunner(cfg Config, tr Transport) *WorkerRunner {
	return &WorkerRunner{
		Cfg:       cfg,
		Transport: tr,
		Workspace: NewWorkspaceManager(cfg.WorkspacesDir, cfg.GitBin, cfg.SkillDir),
	}
}

func (wr *WorkerRunner) Start(ctx context.Context) {
	maxConc := wr.Cfg.MaxConcurrent
	if maxConc < 1 {
		maxConc = 1
	}
	sem := make(chan struct{}, maxConc)
	var wg sync.WaitGroup

	for {
		if ctx.Err() != nil {
			break
		}
		select {
		case <-ctx.Done():
			wg.Wait()
			return
		case sem <- struct{}{}:
		}

		job, err := wr.Transport.Poll(ctx, wr.Cfg.WorkerID, maxConc, int(wr.running.Load()))
		if err != nil {
			<-sem
			if ctx.Err() != nil {
				break
			}
			log.Printf("[poster-worker] 轮询云端队列异常: %v", err)
			select {
			case <-ctx.Done():
			case <-time.After(4 * time.Second):
			}
			continue
		}
		if job == nil {
			<-sem
			continue
		}

		wr.running.Add(1)
		wg.Add(1)
		go func(j *ClaimedJob) {
			defer func() {
				wr.running.Add(-1)
				<-sem
				wg.Done()
			}()
			wr.executeJob(ctx, j)
		}(job)
	}
	wg.Wait()
}

func (wr *WorkerRunner) executeJob(parentCtx context.Context, job *ClaimedJob) {
	jobCtx, cancelJob := context.WithCancel(parentCtx)
	defer cancelJob()

	log.Printf("[poster-worker] 开始执行任务 job=%s project=%s v%d (%s)", job.JobID, job.ProjectID, job.VersionNum, job.ActionType)

	report := func(stage string, pct int, convID, line string) {
		var lines []string
		if line != "" {
			lines = []string{SanitizePublicText(line)}
		}
		pCtx, cancel := context.WithTimeout(parentCtx, 15*time.Second)
		cancelReq, err := wr.Transport.ReportProgress(pCtx, wr.Cfg.WorkerID, job.JobID, stage, pct, convID, lines)
		cancel()
		if err == nil && cancelReq {
			cancelJob()
		}
	}

	fail := func(msg string) {
		if jobCtx.Err() != nil && parentCtx.Err() == nil {
			// Canceled by user via cancelReq
			return
		}
		log.Printf("[poster-worker] 任务失败 job=%s: %s", job.JobID, msg)
		fCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		_ = wr.Transport.FailJob(fCtx, job.JobID, SanitizePublicText(msg))
		cancel()
	}

	jobDir, err := wr.Workspace.PrepareJobWorktree(jobCtx, job.ProjectID, job.VersionNum, job.BaseGitTag)
	if err != nil {
		log.Printf("[poster-worker] PrepareJobWorktree err: %v", err)
		fail("初始化排版工作区失败")
		return
	}
	defer wr.Workspace.CleanupJobWorktree(context.Background(), job.ProjectID, job.VersionNum)

	useModel := wr.Cfg.TextBackend == "deepseek" && wr.CustomExecHook == nil
	if useModel {
		go func() {
			ticker := time.NewTicker(15 * time.Second)
			defer ticker.Stop()
			for {
				select {
				case <-jobCtx.Done():
					return
				case <-ticker.C:
					report("", 0, "", "")
				}
			}
		}()
	}
	if err := preparePaperInput(jobCtx, job, jobDir, wr.Transport, func(line string) {
		report("1/5 获取论文源码与提取原图...", 16, "", line)
	}, !useModel); err != nil {
		fail(err.Error())
		return
	}
	if jobCtx.Err() != nil {
		return
	}

	hasSeed := !useModel && promoteSeedPosterIfPresent(jobDir)

	var convID string
	if wr.CustomExecHook != nil {
		cid, hErr := wr.CustomExecHook(jobCtx, job, jobDir, func(stage string, pct int, line string) {
			report(stage, pct, "", line)
		})
		if hErr != nil {
			fail(hErr.Error())
			return
		}
		convID = cid
	} else if useModel {
		ctx, cancel := context.WithTimeout(jobCtx, wr.Cfg.JobTimeout)
		defer cancel()
		if err := generatePoster(ctx, jobDir, wr.Cfg, job, report); err != nil {
			log.Printf("[poster-worker] 生成失败 job=%s: %v", job.JobID, err)
			fail("海报生成失败：" + err.Error())
			return
		}
	} else {
		prompt := BuildPosterExecutionPrompt(job, wr.Cfg.TectonicBin, hasSeed)
		agyRes, aErr := RunAgyPoster(jobCtx, AgyRunConfig{
			AgyBin:     wr.Cfg.AgyBin,
			Model:      wr.Cfg.AgyModel,
			WorkDir:    jobDir,
			ConvMode:   job.ConvMode,
			BaseConvID: job.BaseConvID,
			Prompt:     prompt,
			Timeout:    wr.Cfg.JobTimeout,
			OnProgress: report,
		})
		if aErr != nil {
			fail("海报排版生成失败: " + aErr.Error())
			return
		}
		convID = agyRes.ConversationID
	}

	if jobCtx.Err() != nil {
		return
	}

	report("5/5 最终 PDF 预检与打包源码...", 92, convID, "[finalize] 正在校验 PDF 页数、高清预览图与打包 LaTeX 源码包...")
	finalDir := jobDir
	if useModel {
		finalDir = filepath.Join(jobDir, "layout")
	}
	finalArt, err := FinalizePosterOutputs(jobCtx, finalDir, wr.Cfg.TectonicBin, func(line string) {
		report("5/5 最终 PDF 预检与打包源码...", 94, convID, line)
	})
	if err != nil {
		fail(err.Error())
		return
	}

	if useModel && finalArt.SourceZipPath == "" {
		fail("打包海报源码失败")
		return
	}
	gitTag, tagErr := wr.Workspace.CommitAndTag(jobCtx, job.ProjectID, job.VersionNum)
	if useModel && tagErr != nil {
		fail("保存海报修订版本失败")
		return
	}

	uCtx, cancelUp := context.WithTimeout(parentCtx, 3*time.Minute)
	defer cancelUp()
	if err := wr.Transport.CompleteJob(uCtx, job, finalArt, convID, gitTag); err != nil {
		fail("回传海报成品至云端失败: " + err.Error())
		return
	}
	log.Printf("[poster-worker] 任务完成 job=%s project=%s v%d (%d bytes)", job.JobID, job.ProjectID, job.VersionNum, finalArt.PDFSizeBytes)
}

func copyFileAtomic(src, dst string) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	tmp := dst + ".tmp"
	out, err := os.Create(tmp)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		_ = out.Close()
		_ = os.Remove(tmp)
		return err
	}
	if err := out.Close(); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return os.Rename(tmp, dst)
}

func sha256File(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}
