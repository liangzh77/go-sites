package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type WorkerArtifact struct {
	MainImagePath  string
	SVGPath        string
	PPTXPath       string
	CompiledPrompt string
	QAReportJSON   string
	AgyConvID      string
}

type WorkerTransport interface {
	Poll(ctx context.Context, workerID string, maxConc, runningSlots int) (*ClaimedJob, error)
	ReportProgress(ctx context.Context, workerID, jobID, stage string, pct int, agyConvID string, lines []string) (cancel bool, err error)
	CompleteJob(ctx context.Context, job *ClaimedJob, art WorkerArtifact) error
	FailJob(ctx context.Context, jobID, errMsg string) error
	FetchMedia(ctx context.Context, kind, relPath, dstPath string) error
}

// LocalTransport connects an in-process worker directly to the local Coordinator (--mode=all).
type LocalTransport struct {
	Hub        *Coordinator
	OutputDir  string
	UploadsDir string
	PollWait   time.Duration
}

func (t *LocalTransport) Poll(ctx context.Context, workerID string, maxConc, runningSlots int) (*ClaimedJob, error) {
	return t.Hub.PollForJob(ctx, workerID, maxConc, runningSlots, t.PollWait)
}

func (t *LocalTransport) ReportProgress(ctx context.Context, workerID, jobID, stage string, pct int, agyConvID string, lines []string) (bool, error) {
	return t.Hub.ReportProgress(ctx, workerID, jobID, stage, pct, agyConvID, lines)
}

func (t *LocalTransport) CompleteJob(ctx context.Context, job *ClaimedJob, art WorkerArtifact) error {
	targetDir := filepath.Join(t.OutputDir, "generated", job.ProjectID)
	if err := os.MkdirAll(targetDir, 0o755); err != nil {
		return err
	}
	copyOut := func(src, name string) (string, string, error) {
		if src == "" {
			return "", "", nil
		}
		dst := filepath.Join(targetDir, name)
		if err := copyFileAtomic(src, dst); err != nil {
			return "", "", err
		}
		return filepath.ToSlash(filepath.Join("generated", job.ProjectID, name)), dst, nil
	}

	ext := strings.ToLower(filepath.Ext(art.MainImagePath))
	if ext != ".png" && ext != ".jpg" && ext != ".jpeg" {
		ext = ".png"
	}
	mainRel, mainAbs, err := copyOut(art.MainImagePath, fmt.Sprintf("v%d%s", job.VersionNum, ext))
	if err != nil {
		return err
	}
	svgRel, _, _ := copyOut(art.SVGPath, fmt.Sprintf("v%d.svg", job.VersionNum))
	pptxRel, _, _ := copyOut(art.PPTXPath, fmt.Sprintf("v%d.pptx", job.VersionNum))

	var imgW, imgH int
	if f, err := os.Open(mainAbs); err == nil {
		if cfg, _, err := image.DecodeConfig(f); err == nil {
			imgW, imgH = cfg.Width, cfg.Height
		}
		f.Close()
	}
	_, err = t.Hub.ReportComplete(ctx, job.JobID, CompleteJobInput{
		MainImageFile:  mainRel,
		ThumbFile:      mainRel,
		SVGFile:        svgRel,
		PPTXFile:       pptxRel,
		CompiledPrompt: art.CompiledPrompt,
		QAReportJSON:   art.QAReportJSON,
		AgyConvID:      art.AgyConvID,
		Width:          imgW,
		Height:         imgH,
	})
	return err
}

func (t *LocalTransport) FailJob(ctx context.Context, jobID, errMsg string) error {
	return t.Hub.ReportFail(ctx, jobID, errMsg)
}

func (t *LocalTransport) FetchMedia(ctx context.Context, kind, relPath, dstPath string) error {
	base := t.OutputDir
	if kind == "uploads" {
		base = t.UploadsDir
	}
	return copyFileAtomic(filepath.Join(base, filepath.FromSlash(relPath)), dstPath)
}

// HTTPTransport connects a standalone Mac worker (--mode=worker) to the cloud server via outbound HTTPS.
type HTTPTransport struct {
	ServerURL string
	Token     string
	PollWait  time.Duration
	Client    *http.Client
}

func NewHTTPTransport(serverURL, token string, pollWait time.Duration) *HTTPTransport {
	if pollWait <= 0 {
		pollWait = 25 * time.Second
	}
	return &HTTPTransport{
		ServerURL: strings.TrimRight(serverURL, "/"),
		Token:     token,
		PollWait:  pollWait,
		Client:    &http.Client{Timeout: 3 * time.Minute},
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
	pollCtx, cancel := context.WithTimeout(ctx, h.PollWait+15*time.Second)
	defer cancel()
	var resp struct {
		Job *ClaimedJob `json:"job"`
	}
	code, err := h.doJSON(pollCtx, http.MethodPost, "/api/worker/poll", map[string]any{
		"workerId":      workerID,
		"maxConcurrent": maxConc,
		"runningSlots":  runningSlots,
	}, &resp)
	if err != nil || code == http.StatusNoContent {
		return nil, err
	}
	return resp.Job, nil
}

func (h *HTTPTransport) ReportProgress(ctx context.Context, workerID, jobID, stage string, pct int, agyConvID string, lines []string) (bool, error) {
	var resp struct {
		Cancel bool `json:"cancel"`
	}
	_, err := h.doJSON(ctx, http.MethodPost, "/api/worker/jobs/"+url.PathEscape(jobID)+"/progress", map[string]any{
		"workerId":          workerID,
		"stage":             stage,
		"pct":               pct,
		"agyConversationId": agyConvID,
		"lines":             lines,
	}, &resp)
	return resp.Cancel, err
}

func (h *HTTPTransport) CompleteJob(ctx context.Context, job *ClaimedJob, art WorkerArtifact) error {
	sha, err := fileSHA256(art.MainImagePath)
	if err != nil {
		return err
	}

	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	_ = mw.WriteField("sha256", sha)
	_ = mw.WriteField("agyConversationId", art.AgyConvID)
	_ = mw.WriteField("compiledPrompt", art.CompiledPrompt)
	_ = mw.WriteField("qaReport", art.QAReportJSON)

	addFile := func(field, path string) error {
		if path == "" {
			return nil
		}
		f, err := os.Open(path)
		if err != nil {
			return err
		}
		defer f.Close()
		part, err := mw.CreateFormFile(field, filepath.Base(path))
		if err != nil {
			return err
		}
		_, err = io.Copy(part, f)
		return err
	}

	if err := addFile("image", art.MainImagePath); err != nil {
		return err
	}
	_ = addFile("svg", art.SVGPath)
	_ = addFile("pptx", art.PPTXPath)
	if err := mw.Close(); err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		h.ServerURL+"/api/worker/jobs/"+url.PathEscape(job.JobID)+"/complete", &buf)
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

func (h *HTTPTransport) FailJob(ctx context.Context, jobID, errMsg string) error {
	_, err := h.doJSON(ctx, http.MethodPost, "/api/worker/jobs/"+url.PathEscape(jobID)+"/fail", map[string]any{
		"errorMsg": errMsg,
	}, nil)
	return err
}

func (h *HTTPTransport) FetchMedia(ctx context.Context, kind, relPath, dstPath string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet,
		h.ServerURL+"/api/worker/media/"+url.PathEscape(kind)+"/"+relPath, nil)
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
	if resp.StatusCode >= 400 {
		return fmt.Errorf("fetch media HTTP %d", resp.StatusCode)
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
		out.Close()
		_ = os.Remove(tmp)
		return err
	}
	if err := out.Close(); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return os.Rename(tmp, dst)
}

func fileSHA256(path string) (string, error) {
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
