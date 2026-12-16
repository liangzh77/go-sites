package main

import (
	"archive/zip"
	"context"
	"encoding/json"
	"github.com/liangzh77/go-sites/internal/papertext"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPosterTeX(t *testing.T) {
	plan := posterPlan{Title: `100% & A_B #1 $ \input{ab} ^~`, Sections: []posterSection{{Heading: "Test", Body: "Body", Image: "chart.png"}}}
	for _, engine := range []string{"tikzposter", "beamerposter"} {
		tex := posterTeX(PosterOptions{Engine: engine, Orientation: "portrait", PaperSize: "a1"}, plan, map[string]string{"chart.png": "figures/fig1.png"})
		if strings.Contains(tex, `\input{ab}`) || !strings.Contains(tex, `100\% \& A\_B`) || !strings.Contains(tex, engine) || !strings.Contains(tex, "figures/fig1.png") {
			t.Fatalf("invalid latex for %s", engine)
		}
	}
}

func TestLocalPosterModel(t *testing.T) {
	if os.Getenv("POSTER_LIVE_TEST") != "1" {
		t.Skip("opt-in local generation")
	}
	dir := t.TempDir()
	src := filepath.Join(dir, "input", "paper_src")
	if err := extractZipSafe("web/showcase/attention-source.zip", src); err != nil {
		t.Fatal(err)
	}
	cfg := LoadConfig()
	job := &ClaimedJob{ActionType: "create", Options: PosterOptions{VenueBadge: "NeurIPS 2017", Columns: 3, Language: "zh"}}
	ctx := context.Background()
	report := func(stage string, pct int, cid, line string) { t.Log(stage, line) }
	for _, engine := range []string{"tikzposter", "beamerposter"} {
		job.Options.Engine = engine
		if engine == "beamerposter" {
			job.ActionType = "revise"
			job.UserPrompt = "把标题改成“从自注意力到 Transformer”，其他保留。"
			job.Options.PaperSize = "a1"
			job.Options.Orientation = "portrait"
		}
		if err := generatePoster(ctx, dir, cfg, job, report); err != nil {
			t.Fatal(err)
		}
		art, err := FinalizePosterOutputs(ctx, filepath.Join(dir, "layout"), cfg.TectonicBin, func(l string) { t.Log(l) })
		if err != nil {
			t.Fatal(err)
		}
		z, err := zip.OpenReader(art.SourceZipPath)
		if err != nil {
			t.Fatal(err)
		}
		z.Close()
		var plan posterPlan
		raw, _ := os.ReadFile(filepath.Join(dir, "plan.json"))
		if err = json.Unmarshal(raw, &plan); err != nil {
			t.Fatal(err)
		}
		text, err := papertext.Excerpt(ctx, art.PDFPath, 8000)
		if err != nil || len(text) < 180 {
			t.Fatalf("bad PDF: %v (%d)", err, len(text))
		}
		t.Log(engine, plan.Title, art.PreviewWidth, art.PreviewHeight, len(z.File))
		if out := os.Getenv("POSTER_TEST_DIR"); out != "" {
			for _, path := range []string{art.PreviewPath, art.PDFPath, art.SourceZipPath} {
				if err := copyFileAtomic(path, filepath.Join(out, engine+filepath.Ext(path))); err != nil {
					t.Fatal(err)
				}
			}
		}
	}
}
