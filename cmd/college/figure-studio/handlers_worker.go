package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

func (s *Server) handleWorkerPoll(w http.ResponseWriter, r *http.Request) {
	var req struct {
		WorkerID      string `json:"workerId"`
		MaxConcurrent int    `json:"maxConcurrent"`
		RunningSlots  int    `json:"runningSlots"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid json")
		return
	}
	if req.WorkerID == "" {
		req.WorkerID = "mac-figure-worker"
	}
	job, err := s.Hub.PollForJob(r.Context(), req.WorkerID, req.MaxConcurrent, req.RunningSlots, s.Cfg.PollWait)
	if err != nil {
		if r.Context().Err() != nil {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	if job == nil {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"job": job})
}

func (s *Server) handleWorkerProgress(w http.ResponseWriter, r *http.Request) {
	jobID := strings.TrimSpace(r.PathValue("jobId"))
	var req struct {
		WorkerID          string   `json:"workerId"`
		Stage             string   `json:"stage"`
		Pct               int      `json:"pct"`
		AgyConversationID string   `json:"agyConversationId"`
		Lines             []string `json:"lines"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid json")
		return
	}
	cancelReq, err := s.Hub.ReportProgress(r.Context(), req.WorkerID, jobID, req.Stage, req.Pct, req.AgyConversationID, req.Lines)
	if errors.Is(err, ErrNotFound) || errors.Is(err, ErrAlreadyTerminated) {
		writeJSON(w, http.StatusOK, map[string]any{"cancel": true})
		return
	}
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"cancel": cancelReq})
}

func (s *Server) handleWorkerComplete(w http.ResponseWriter, r *http.Request) {
	jobID := strings.TrimSpace(r.PathValue("jobId"))
	if jobID == "" {
		writeErr(w, http.StatusBadRequest, "missing jobId")
		return
	}

	var projID string
	var verNum int
	if err := s.Store.DB().QueryRowContext(r.Context(),
		`SELECT project_id, version_num FROM project_versions WHERE job_id = ?`, jobID).
		Scan(&projID, &verNum); err != nil {
		writeErr(w, http.StatusNotFound, "job not found")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 64<<20)
	mr, err := r.MultipartReader()
	if err != nil {
		writeErr(w, http.StatusBadRequest, "multipart form required")
		return
	}

	targetDir := filepath.Join(s.Cfg.OutputDir, "generated", projID)
	if err := os.MkdirAll(targetDir, 0o755); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}

	var expectedSHA, agyConvID, compiledPrompt, qaReportJSON string
	var mainRel, svgRel, pptxRel string
	var mainAbs string
	var mainHasher = sha256.New()
	gotMain := false

	savePart := func(part io.Reader, filename string, hash bool) (string, string, error) {
		abs := filepath.Join(targetDir, filename)
		f, err := os.Create(abs + ".tmp")
		if err != nil {
			return "", "", err
		}
		var dst io.Writer = f
		if hash {
			dst = io.MultiWriter(f, mainHasher)
		}
		if _, err := io.Copy(dst, part); err != nil {
			f.Close()
			_ = os.Remove(abs + ".tmp")
			return "", "", err
		}
		if err := f.Close(); err != nil {
			_ = os.Remove(abs + ".tmp")
			return "", "", err
		}
		if err := os.Rename(abs+".tmp", abs); err != nil {
			_ = os.Remove(abs + ".tmp")
			return "", "", err
		}
		rel := filepath.ToSlash(filepath.Join("generated", projID, filename))
		return rel, abs, nil
	}

	for {
		part, err := mr.NextPart()
		if err == io.EOF {
			break
		}
		if err != nil {
			writeErr(w, http.StatusBadRequest, "read multipart: "+err.Error())
			return
		}
		switch part.FormName() {
		case "sha256":
			b, _ := io.ReadAll(io.LimitReader(part, 128))
			expectedSHA = strings.TrimSpace(string(b))
		case "agyConversationId":
			b, _ := io.ReadAll(io.LimitReader(part, 256))
			agyConvID = strings.TrimSpace(string(b))
		case "compiledPrompt":
			b, _ := io.ReadAll(io.LimitReader(part, 256<<10))
			compiledPrompt = strings.TrimSpace(string(b))
		case "qaReport":
			b, _ := io.ReadAll(io.LimitReader(part, 256<<10))
			qaReportJSON = strings.TrimSpace(string(b))
		case "image":
			ext := strings.ToLower(filepath.Ext(part.FileName()))
			if ext != ".png" && ext != ".jpg" && ext != ".jpeg" {
				ext = ".png"
			}
			rel, abs, err := savePart(part, fmt.Sprintf("v%d%s", verNum, ext), true)
			if err != nil {
				part.Close()
				writeErr(w, http.StatusInternalServerError, "save image: "+err.Error())
				return
			}
			mainRel, mainAbs, gotMain = rel, abs, true
		case "svg":
			rel, _, err := savePart(part, fmt.Sprintf("v%d.svg", verNum), false)
			if err == nil {
				svgRel = rel
			}
		case "pptx":
			rel, _, err := savePart(part, fmt.Sprintf("v%d.pptx", verNum), false)
			if err == nil {
				pptxRel = rel
			}
		}
		part.Close()
	}

	if !gotMain {
		writeErr(w, http.StatusBadRequest, "missing main image part")
		return
	}
	actualSHA := hex.EncodeToString(mainHasher.Sum(nil))
	if expectedSHA != "" && !strings.EqualFold(expectedSHA, actualSHA) {
		_ = os.Remove(mainAbs)
		writeErr(w, http.StatusBadRequest, "sha256 mismatch")
		return
	}

	var imgW, imgH int
	if f, err := os.Open(mainAbs); err == nil {
		if cfg, _, err := image.DecodeConfig(f); err == nil {
			imgW, imgH = cfg.Width, cfg.Height
		}
		f.Close()
	}

	ver, err := s.Hub.ReportComplete(r.Context(), jobID, CompleteJobInput{
		MainImageFile:  mainRel,
		ThumbFile:      mainRel,
		SVGFile:        svgRel,
		PPTXFile:       pptxRel,
		CompiledPrompt: compiledPrompt,
		QAReportJSON:   qaReportJSON,
		AgyConvID:      agyConvID,
		Width:          imgW,
		Height:         imgH,
	})
	if errors.Is(err, ErrAlreadyTerminated) {
		_ = os.Remove(mainAbs)
		writeErr(w, http.StatusConflict, "job was canceled")
		return
	}
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "version": ver})
}

func (s *Server) handleWorkerFail(w http.ResponseWriter, r *http.Request) {
	jobID := strings.TrimSpace(r.PathValue("jobId"))
	var req struct {
		ErrorMsg string `json:"errorMsg"`
	}
	_ = json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&req)
	if strings.TrimSpace(req.ErrorMsg) == "" {
		req.ErrorMsg = "科研插画生成失败，已自动退回积分"
	}
	if err := s.Hub.ReportFail(r.Context(), jobID, req.ErrorMsg); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleWorkerMedia(w http.ResponseWriter, r *http.Request) {
	kind := r.PathValue("kind")
	rel := r.PathValue("path")
	switch kind {
	case "uploads":
		serveSafeFile(w, r, s.Cfg.UploadsDir, rel)
	case "output":
		serveSafeFile(w, r, s.Cfg.OutputDir, rel)
	default:
		http.NotFound(w, r)
	}
}
