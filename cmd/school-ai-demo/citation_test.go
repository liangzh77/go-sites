package main

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/liangzh77/go-sites/internal/modelusage"
)

func buildTestDocx(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for name, content := range files {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatalf("zip create %s: %v", name, err)
		}
		if _, err := w.Write([]byte(content)); err != nil {
			t.Fatalf("zip write %s: %v", name, err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatalf("zip close: %v", err)
	}
	return buf.Bytes()
}

func TestExtractDocxText(t *testing.T) {
	t.Run("valid docx with document and endnotes", func(t *testing.T) {
		raw := buildTestDocx(t, map[string]string{
			"word/document.xml": `<?xml version="1.0" encoding="UTF-8"?>
<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main">
  <w:body>
    <w:p><w:r><w:t>第一段正文</w:t><w:tab/><w:t>引用[1]</w:t></w:r></w:p>
    <w:p><w:r><w:t>第二段</w:t><w:br/><w:t>换行内容</w:t></w:r></w:p>
  </w:body>
</w:document>`,
			"word/endnotes.xml": `<?xml version="1.0" encoding="UTF-8"?>
<w:endnotes xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main">
  <w:endnote><w:p><w:r><w:t>[1] Vaswani A, et al. Attention is all you need. 2017.</w:t></w:r></w:p></w:endnote>
</w:endnotes>`,
		})
		text, err := extractDocxText(raw)
		if err != nil {
			t.Fatalf("extractDocxText error: %v", err)
		}
		for _, want := range []string{"第一段正文\t引用[1]", "第二段\n换行内容", "Attention is all you need"} {
			if !strings.Contains(text, want) {
				t.Errorf("extracted text missing %q:\n%s", want, text)
			}
		}
	})

	t.Run("corrupted zip rejected", func(t *testing.T) {
		if _, err := extractDocxText([]byte("not a zip archive")); err == nil {
			t.Fatal("expected error for corrupted zip")
		}
	})

	t.Run("missing word/document.xml rejected", func(t *testing.T) {
		raw := buildTestDocx(t, map[string]string{"other.txt": "hello"})
		if _, err := extractDocxText(raw); err == nil {
			t.Fatal("expected error when word/document.xml is missing")
		}
	})

	t.Run("too many zip entries rejected", func(t *testing.T) {
		files := map[string]string{
			"word/document.xml": `<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"><w:body><w:p><w:r><w:t>ok</w:t></w:r></w:p></w:body></w:document>`,
		}
		for i := 0; i < citationMaxZipEntries+5; i++ {
			files[fmt.Sprintf("extra/f%03d.txt", i)] = "x"
		}
		raw := buildTestDocx(t, files)
		if _, err := extractDocxText(raw); err == nil {
			t.Fatal("expected error when zip entries exceed safety limit")
		}
	})

	t.Run("oversized xml stream bounded by LimitReader", func(t *testing.T) {
		var big strings.Builder
		big.WriteString(`<?xml version="1.0"?><w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"><w:body>`)
		chunk := `<w:p><w:r><w:t>` + strings.Repeat("A", 1000) + `</w:t></w:r></w:p>`
		// Build > 5MB uncompressed XML (highly compressible in ZIP, well under 4MB raw ZIP).
		for i := 0; i < 5200; i++ {
			big.WriteString(chunk)
		}
		big.WriteString(`</w:body></w:document>`)
		raw := buildTestDocx(t, map[string]string{"word/document.xml": big.String()})
		text, err := extractDocxText(raw)
		if err != nil {
			t.Fatalf("expected bounded extraction without crash, got error: %v", err)
		}
		if len(text) == 0 || len(text) > citationMaxXMLBytes {
			t.Fatalf("unexpected bounded length: %d", len(text))
		}
	})
}

func TestCrossrefSubtitleOpenAlexAbstractAndDOI(t *testing.T) {
	w := parseCrossrefWork(crossrefWork{
		Title:          []string{"ChatGPT for good?"},
		Subtitle:       []string{"On opportunities and challenges of large language models for education"},
		ContainerTitle: []string{"Learning and Individual Differences"},
		DOI:            "10.1016/j.lindif.2023.102274",
		Issued:         crossrefDate{DateParts: [][]int{{2023}}},
		Author: []struct {
			Given  string `json:"given"`
			Family string `json:"family"`
			Name   string `json:"name"`
		}{{Given: "Enkelejda", Family: "Kasneci"}},
	})
	if w == nil {
		t.Fatal("parseCrossrefWork returned nil")
	}
	wantTitle := "ChatGPT for good?: On opportunities and challenges of large language models for education"
	if w.Title != wantTitle {
		t.Fatalf("title = %q, want %q", w.Title, wantTitle)
	}

	abs := reconstructOpenAlexAbstract(map[string][]int{
		"Transformer":  {1},
		"The":          {0},
		"architecture": {2},
		"translates":   {3},
		"languages.":   {4},
	})
	if abs != "The Transformer architecture translates languages." {
		t.Fatalf("abstract = %q", abs)
	}

	// Truncate abstract beyond 1200 runes
	longInv := map[string][]int{}
	for i := 0; i < 400; i++ {
		longInv[fmt.Sprintf("word%03d", i)] = []int{i}
	}
	longAbs := reconstructOpenAlexAbstract(longInv)
	if len([]rune(longAbs)) > citationAbstractMaxRunes {
		t.Fatalf("abstract runes = %d, want <= %d", len([]rune(longAbs)), citationAbstractMaxRunes)
	}

	// DOI cleaning
	for raw, want := range map[string]string{
		"https://doi.org/10.1038/nature14539.":              "10.1038/nature14539",
		"doi:10.1145/3442188.3445922)":                      "10.1145/3442188.3445922",
		"DOI: 10.48550/arXiv.1706.03762,":                   "10.48550/arXiv.1706.03762",
		"see https://dx.doi.org/10.1186/s41239-019-0171-0;": "10.1186/s41239-019-0171-0",
	} {
		if got := cleanDOI(raw); got != want {
			t.Errorf("cleanDOI(%q) = %q, want %q", raw, got, want)
		}
	}

	// Title similarity & author matching
	if sim := titleSimilarity("Attention is all you need", "Attention Is All You Need"); sim < 0.99 {
		t.Errorf("exact english similarity = %v", sim)
	}
	if !authorsMatch([]string{"Li M", "Wang Y"}, []string{"Ming Li", "Yan Wang"}) {
		t.Error("expected GB/T 7714 authors Li M, Wang Y to match Ming Li, Yan Wang")
	}
	if !authorsMatch([]string{"Kasneci, E."}, []string{"Enkelejda Kasneci", "Kathrin Sessler"}) {
		t.Error("expected Kasneci, E. to match Enkelejda Kasneci")
	}
	if authorsMatch([]string{"FakeAuthor, Z."}, []string{"Yann LeCun", "Geoffrey Hinton"}) {
		t.Error("expected FakeAuthor not to match LeCun")
	}
	if venueConflict("Int J Educ Technol High Educ", "International Journal of Educational Technology in Higher Education") {
		t.Error("standard ISO abbreviation should not conflict")
	}
	if !venueConflict("Journal of Artificial Intelligence Research", "Proceedings of the 2021 ACM Conference on Fairness, Accountability, and Transparency") {
		t.Error("JAIR vs ACM FAccT should conflict")
	}
}

func newMockAcademicServer(t *testing.T, force504 *atomic.Bool) (*httptest.Server, *academicVerifier) {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if force504 != nil && force504.Load() {
			w.WriteHeader(http.StatusGatewayTimeout)
			return
		}
		path := r.URL.Path
		q := r.URL.Query()
		w.Header().Set("Content-Type", "application/json")

		switch {
		// Crossref DOI lookup
		case strings.HasPrefix(path, "/crossref/works/"):
			doi := strings.TrimPrefix(path, "/crossref/works/")
			switch doi {
			case "10.1186/s41239-019-0171-0":
				_ = json.NewEncoder(w).Encode(map[string]any{
					"message": map[string]any{
						"title":           []string{"Systematic review of research on artificial intelligence applications in higher education"},
						"subtitle":        []string{"where are the educators?"},
						"container-title": []string{"International Journal of Educational Technology in Higher Education"},
						"DOI":             "10.1186/s41239-019-0171-0",
						"issued":          map[string]any{"date-parts": [][]int{{2019}}},
						"author":          []map[string]string{{"given": "Olaf", "family": "Zawacki-Richter"}},
					},
				})
			case "10.1038/nature14539":
				_ = json.NewEncoder(w).Encode(map[string]any{
					"message": map[string]any{
						"title":           []string{"Deep learning"},
						"container-title": []string{"Nature"},
						"DOI":             "10.1038/nature14539",
						"issued":          map[string]any{"date-parts": [][]int{{2015}}},
						"author": []map[string]string{
							{"given": "Yann", "family": "LeCun"},
							{"given": "Yoshua", "family": "Bengio"},
							{"given": "Geoffrey", "family": "Hinton"},
						},
					},
				})
			default:
				w.WriteHeader(http.StatusNotFound)
			}

		// Crossref bibliographic search
		case path == "/crossref/works":
			bq := strings.ToLower(q.Get("query.bibliographic"))
			switch {
			case strings.Contains(bq, "stochastic parrots"):
				_ = json.NewEncoder(w).Encode(map[string]any{
					"message": map[string]any{
						"items": []any{map[string]any{
							"title":           []string{"On the Dangers of Stochastic Parrots: Can Language Models Be Too Big?"},
							"container-title": []string{"Proceedings of the 2021 ACM Conference on Fairness, Accountability, and Transparency"},
							"DOI":             "10.1145/3442188.3445922",
							"issued":          map[string]any{"date-parts": [][]int{{2021}}},
							"author": []map[string]string{
								{"given": "Emily M.", "family": "Bender"},
								{"given": "Timnit", "family": "Gebru"},
								{"given": "Angelina", "family": "McMillan-Major"},
							},
						}},
					},
				})
			case strings.Contains(bq, "attention is all you need"):
				_ = json.NewEncoder(w).Encode(map[string]any{
					"message": map[string]any{
						"items": []any{map[string]any{
							"title":           []string{"Attention Is All You Need"},
							"container-title": []string{"Advances in Neural Information Processing Systems"},
							"issued":          map[string]any{"date-parts": [][]int{{2017}}},
							"author": []map[string]string{
								{"given": "Ashish", "family": "Vaswani"},
								{"given": "Noam", "family": "Shazeer"},
							},
						}},
					},
				})
			default:
				_ = json.NewEncoder(w).Encode(map[string]any{"message": map[string]any{"items": []any{}}})
			}

		// OpenAlex DOI lookup (includes DataCite arXiv DOI that Crossref 404s!)
		case strings.HasPrefix(path, "/openalex/works/https://doi.org/"):
			doi := strings.TrimPrefix(path, "/openalex/works/https://doi.org/")
			switch doi {
			case "10.48550/arXiv.1706.03762":
				_ = json.NewEncoder(w).Encode(map[string]any{
					"id":               "https://openalex.org/W2963403868",
					"doi":              "https://doi.org/10.48550/arXiv.1706.03762",
					"display_name":     "Attention Is All You Need",
					"publication_year": 2017,
					"primary_location": map[string]any{"source": map[string]any{"display_name": "arXiv"}},
					"authorships": []any{
						map[string]any{"author": map[string]any{"display_name": "Ashish Vaswani"}},
					},
					"abstract_inverted_index": map[string][]int{
						"We": {0}, "propose": {1}, "the": {2}, "Transformer": {3}, "for": {4}, "machine": {5}, "translation.": {6},
					},
				})
			case "10.1186/s41239-019-0171-0":
				_ = json.NewEncoder(w).Encode(map[string]any{
					"id":               "https://openalex.org/W2981920001",
					"doi":              "https://doi.org/10.1186/s41239-019-0171-0",
					"display_name":     "Systematic review of research on artificial intelligence applications in higher education – where are the educators?",
					"publication_year": 2019,
					"primary_location": map[string]any{"source": map[string]any{"display_name": "International Journal of Educational Technology in Higher Education"}},
					"authorships": []any{
						map[string]any{"author": map[string]any{"display_name": "Olaf Zawacki-Richter"}},
					},
					"abstract_inverted_index": map[string][]int{
						"Systematic": {0}, "review": {1}, "of": {2}, "AI": {3}, "in": {4}, "higher": {5}, "education.": {6},
					},
				})
			default:
				w.WriteHeader(http.StatusNotFound)
			}

		// OpenAlex search
		case path == "/openalex/works":
			sq := strings.ToLower(q.Get("search"))
			if strings.Contains(sq, "attention is all you need") {
				_ = json.NewEncoder(w).Encode(map[string]any{
					"results": []any{map[string]any{
						"id":               "https://openalex.org/W2963403868",
						"display_name":     "Attention Is All You Need",
						"publication_year": 2017,
						"primary_location": map[string]any{"source": map[string]any{"display_name": "Advances in Neural Information Processing Systems"}},
						"authorships": []any{
							map[string]any{"author": map[string]any{"display_name": "Ashish Vaswani"}},
							map[string]any{"author": map[string]any{"display_name": "Noam Shazeer"}},
						},
						"abstract_inverted_index": map[string][]int{
							"We": {0}, "propose": {1}, "the": {2}, "Transformer": {3}, "architecture": {4}, "for": {5}, "WMT": {6}, "2014": {7}, "machine": {8}, "translation": {9}, "tasks.": {10},
						},
					}},
				})
			} else {
				_ = json.NewEncoder(w).Encode(map[string]any{"results": []any{}})
			}

		// DOI Handle API
		case strings.HasPrefix(path, "/doi/api/handles/"):
			doi := strings.TrimPrefix(path, "/doi/api/handles/")
			if doi == "10.13328/j.cnki.cn.2023.001" {
				_ = json.NewEncoder(w).Encode(map[string]any{"responseCode": 1, "handle": doi})
			} else {
				w.WriteHeader(http.StatusNotFound)
				_ = json.NewEncoder(w).Encode(map[string]any{"responseCode": 100})
			}

		// PubMed esearch
		case path == "/pubmed/esearch.fcgi":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"esearchresult": map[string]any{"idlist": []string{}},
			})
		case path == "/pubmed/esummary.fcgi":
			_ = json.NewEncoder(w).Encode(map[string]any{"result": map[string]any{}})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(srv.Close)

	verifier := &academicVerifier{
		http:         srv.Client(),
		crossrefBase: srv.URL + "/crossref",
		openalexBase: srv.URL + "/openalex",
		doiBase:      srv.URL + "/doi",
		pubmedBase:   srv.URL + "/pubmed",
		userAgent:    citationUserAgent,
	}
	return srv, verifier
}

func TestCitationVerificationFiveVerdictsAndFailSafe(t *testing.T) {
	var force504 atomic.Bool
	_, verifier := newMockAcademicServer(t, &force504)

	t.Run("verified with +/-1 year Online First tolerance", func(t *testing.T) {
		res := verifier.verifyBibliographicItem(context.Background(), extractedCitation{
			ID: "1", Marker: "[1]",
			Title:   "Systematic review of research on artificial intelligence applications in higher education – where are the educators?",
			Authors: []string{"Zawacki-Richter O"},
			Year:    2020, // Actual is 2019 -> diff 1 should stay verified
			Venue:   "Int J Educ Technol High Educ",
			DOI:     "10.1186/s41239-019-0171-0",
			Lang:    "en", DocType: "journal",
		})
		if res.Verdict != verdictVerified {
			t.Fatalf("verdict = %s (%s), want verified; diffs=%v", res.Verdict, res.EvidenceSummary, res.Diffs)
		}
		if !strings.Contains(res.EvidenceSummary, "Online First") {
			t.Errorf("expected Online First tolerance note, got %q", res.EvidenceSummary)
		}
	})

	t.Run("DataCite arXiv DOI not misclassified as 404", func(t *testing.T) {
		res := verifier.verifyBibliographicItem(context.Background(), extractedCitation{
			ID: "a1", Marker: "[1]",
			Title:   "Attention Is All You Need",
			Authors: []string{"Ashish Vaswani"},
			Year:    2017,
			Venue:   "arXiv",
			DOI:     "10.48550/arXiv.1706.03762",
			Lang:    "en", DocType: "preprint",
		})
		if res.Verdict != verdictVerified {
			t.Fatalf("DataCite DOI verdict = %s (%s), want verified", res.Verdict, res.EvidenceSummary)
		}
	})

	t.Run("CNKI handle-only DOI not misclassified as 404", func(t *testing.T) {
		res := verifier.verifyBibliographicItem(context.Background(), extractedCitation{
			ID: "c1", Marker: "[1]",
			Title:   "生成式人工智能融入高校教学的实践路径",
			Authors: []string{"王雪梅"},
			Year:    2023,
			Venue:   "现代教育技术",
			DOI:     "10.13328/j.cnki.cn.2023.001",
			Lang:    "zh", DocType: "journal",
		})
		if res.Verdict != verdictManualCheck {
			t.Fatalf("CNKI DOI verdict = %s, want manual_check", res.Verdict)
		}
	})

	t.Run("high_risk DOI 404", func(t *testing.T) {
		res := verifier.verifyBibliographicItem(context.Background(), extractedCitation{
			ID: "3", Marker: "[3]",
			Title:   "Longitudinal effects of generative AI feedback on undergraduate academic writing self-efficacy",
			Authors: []string{"Chen X", "Thompson R"},
			Year:    2024,
			Venue:   "Assess Eval High Educ",
			DOI:     "10.1080/02602938.2024.9984127",
			Lang:    "en", DocType: "journal",
		})
		if res.Verdict != verdictHighRisk {
			t.Fatalf("verdict = %s, want high_risk", res.Verdict)
		}
	})

	t.Run("high_risk hijacked DOI", func(t *testing.T) {
		res := verifier.verifyBibliographicItem(context.Background(), extractedCitation{
			ID: "2", Marker: "[2]",
			Title:   "Generative AI and college writing: a multi-campus study",
			Authors: []string{"Li M", "Wang Y"},
			Year:    2023,
			Venue:   "Nat Hum Behav",
			DOI:     "10.1038/nature14539",
			Lang:    "en", DocType: "journal",
		})
		if res.Verdict != verdictHighRisk || res.DOIActualWork == nil || res.DOIActualWork.Title != "Deep learning" {
			t.Fatalf("got verdict=%s doiActual=%+v", res.Verdict, res.DOIActualWork)
		}
	})

	t.Run("high_risk english journal unfound across all 200 open DBs", func(t *testing.T) {
		res := verifier.verifyBibliographicItem(context.Background(), extractedCitation{
			ID: "e1", Marker: "[1]",
			Title:   "Completely Nonexistent Randomized Controlled Trial of Quantum Essay Grading in Universities",
			Authors: []string{"Smith J"},
			Year:    2024,
			Venue:   "Nature Education",
			Lang:    "en", DocType: "journal",
		})
		if res.Verdict != verdictHighRisk {
			t.Fatalf("verdict = %s, want high_risk", res.Verdict)
		}
	})

	t.Run("metadata_mismatch year and venue drift", func(t *testing.T) {
		res := verifier.verifyBibliographicItem(context.Background(), extractedCitation{
			ID: "4", Marker: "[4]",
			Title:   "On the dangers of stochastic parrots: can language models be too big?",
			Authors: []string{"Bender E M", "McMillan-Major A"},
			Year:    2024,
			Venue:   "Journal of Artificial Intelligence Research",
			Lang:    "en", DocType: "journal",
		})
		if res.Verdict != verdictMetadataMismatch || len(res.Diffs) < 2 {
			t.Fatalf("verdict = %s, diffs = %+v", res.Verdict, res.Diffs)
		}
	})

	t.Run("manual_check chinese journal without DOI", func(t *testing.T) {
		res := verifier.verifyBibliographicItem(context.Background(), extractedCitation{
			ID: "6", Marker: "[6]",
			Title:   "生成式人工智能融入高校教学的实践路径",
			Authors: []string{"王雪梅", "陈丽"},
			Year:    2022,
			Venue:   "现代教育技术",
			Lang:    "zh", DocType: "journal",
		})
		if res.Verdict != verdictManualCheck {
			t.Fatalf("verdict = %s, want manual_check", res.Verdict)
		}
	})

	t.Run("manual_check fail-safe on external 504 timeout", func(t *testing.T) {
		force504.Store(true)
		defer force504.Store(false)
		res := verifier.verifyBibliographicItem(context.Background(), extractedCitation{
			ID: "t1", Marker: "[1]",
			Title:   "Completely Nonexistent Randomized Controlled Trial of Quantum Essay Grading in Universities",
			Authors: []string{"Smith J"},
			Year:    2024,
			Venue:   "Nature Education",
			Lang:    "en", DocType: "journal",
		})
		if res.Verdict != verdictManualCheck {
			t.Fatalf("504 timeout verdict = %s, want manual_check (never high_risk)", res.Verdict)
		}
		if !strings.Contains(res.EvidenceSummary, "超时") {
			t.Errorf("expected timeout explanation, got %q", res.EvidenceSummary)
		}
	})
}

func TestCitationEndToEndAPIQuotaUsageOriginAndSubpage(t *testing.T) {
	_, verifier := newMockAcademicServer(t, nil)

	var modelCalls atomic.Int32
	var lastPrompt string
	fakeAI := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		modelCalls.Add(1)
		var req struct {
			Messages []struct {
				Role    string `json:"role"`
				Content string `json:"content"`
			} `json:"messages"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		if len(req.Messages) > 1 {
			lastPrompt = req.Messages[1].Content
		}
		w.Header().Set("Content-Type", "application/json")

		reply := "```json\n" + `{
			"totalDetected": 3,
			"items": [
				{
					"id": "1", "marker": "[1]",
					"rawCitation": "Vaswani A, Shazeer N. Attention is all you need. NeurIPS, 2017.",
					"title": "Attention is all you need",
					"authors": ["Vaswani A", "Shazeer N"],
					"year": 2017, "venue": "NeurIPS",
					"lang": "en", "docType": "conference"
				},
				{
					"id": "2", "marker": "[2]",
					"rawCitation": "Li M, Wang Y. Generative AI and college writing: a multi-campus study. Nat Hum Behav, 2023. DOI:10.1038/nature14539",
					"title": "Generative AI and college writing: a multi-campus study",
					"authors": ["Li M", "Wang Y"],
					"year": 2023, "venue": "Nat Hum Behav",
					"doi": "10.1038/nature14539",
					"lang": "en", "docType": "journal"
				},
				{
					"id": "3", "marker": "[3]",
					"rawCitation": "王雪梅, 陈丽. 生成式人工智能融入高校教学的实践路径[J]. 现代教育技术, 2022, 32(5): 88-95.",
					"title": "生成式人工智能融入高校教学的实践路径",
					"authors": ["王雪梅", "陈丽"],
					"year": 2022, "venue": "现代教育技术",
					"lang": "zh", "docType": "journal"
				}
			]
		}` + "\n```"
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []any{map[string]any{"message": map[string]any{"content": reply}}},
		})
	}))
	defer fakeAI.Close()

	usageDB, err := modelusage.Open(t.TempDir(), time.Now())
	if err != nil {
		t.Fatalf("open modelusage: %v", err)
	}
	defer usageDB.Close()

	var fillRecorded atomic.Int32
	ai := &aiClient{
		apiKey:        "test-key",
		endpoint:      fakeAI.URL,
		model:         "fake-citation-model",
		http:          fakeAI.Client(),
		recordSuccess: func() { fillRecorded.Add(1) },
	}
	svc := newTestService(t, ai)
	svc.dailyLimit = 2
	svc.usageDB = usageDB
	svc.academic = verifier

	// 1. Subdirectory static page 200 OK & trailing slash redirect
	pageRec := do(t, svc, httptest.NewRequest(http.MethodGet, defaultBasePath+"/cases/citation-check/", nil))
	if pageRec.Code != http.StatusOK || !strings.Contains(pageRec.Body.String(), "论文引用假文献核查") {
		t.Fatalf("subpage status = %d", pageRec.Code)
	}
	redirRec := do(t, svc, httptest.NewRequest(http.MethodGet, defaultBasePath+"/cases/citation-check", nil))
	if redirRec.Code != http.StatusMovedPermanently || redirRec.Header().Get("Location") != defaultBasePath+"/cases/citation-check/" {
		t.Fatalf("subpage redirect = %d loc=%q", redirRec.Code, redirRec.Header().Get("Location"))
	}

	// 2. Origin 403 rejection
	badOrigin := httptest.NewRequest(http.MethodPost, defaultBasePath+"/api/citation-check",
		strings.NewReader(`{"text":"hello","consent":true}`))
	badOrigin.Header.Set("Content-Type", "application/json")
	badOrigin.Header.Set("Origin", "https://evil.example")
	rec := do(t, svc, badOrigin)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("cross-origin status = %d, want 403", rec.Code)
	}

	// 3. Consent required (400)
	noConsent := httptest.NewRequest(http.MethodPost, defaultBasePath+"/api/citation-check",
		strings.NewReader(`{"text":"hello","consent":false}`))
	noConsent.Header.Set("Content-Type", "application/json")
	rec = do(t, svc, noConsent)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("missing consent status = %d, want 400", rec.Code)
	}

	// 4. Full end-to-end bibliographic check (Stage 1 + Stage 2 only; no Stage 3 model call,
	//    and oversized preceding paper body is sliced away before hitting the model).
	oversizedPaper := "目录\n五、参考文献\t23\n" + strings.Repeat("这是很长的论文正文段落，不应发给大模型浪费时间。", 600) +
		"\n五、参考文献\n[1] Vaswani A, Shazeer N. Attention is all you need. NeurIPS, 2017.\n\n致谢\n感谢各位老师。"
	bodyPayload, _ := json.Marshal(map[string]any{"text": oversizedPaper, "consent": true})
	req := httptest.NewRequest(http.MethodPost, defaultBasePath+"/api/citation-check",
		bytes.NewReader(bodyPayload))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", "http://example.com")
	req.Host = "example.com"
	rec = do(t, svc, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("citation check status = %d: %s", rec.Code, rec.Body.String())
	}
	if modelCalls.Load() != 1 {
		t.Fatalf("expected exactly 1 model call (bibliographic extraction only), got %d", modelCalls.Load())
	}
	if strings.Contains(lastPrompt, "这是很长的论文正文段落") || strings.Contains(lastPrompt, "感谢各位老师") {
		t.Fatalf("expected sliceReferenceSection to strip body and acknowledgements, got prompt: %s", lastPrompt)
	}
	out := decodeBody(t, rec)
	if _, hasBodyField := out["hasBodyText"]; hasBodyField {
		t.Fatalf("hasBodyText should no longer be emitted: %+v", out)
	}
	summary := out["summary"].(map[string]any)
	if _, hasClaimField := summary["claimSuspect"]; hasClaimField {
		t.Fatalf("claimSuspect should no longer be emitted: %+v", summary)
	}
	if summary["total"] != float64(3) || summary["verified"] != float64(1) || summary["highRisk"] != float64(1) || summary["manualCheck"] != float64(1) {
		t.Fatalf("unexpected summary = %+v", summary)
	}
	draft, _ := out["feedbackDraft"].(string)
	for _, banned := range []string{"学术不端", "作弊", "造假", "实锤", "剽窃"} {
		if strings.Contains(draft, banned) {
			t.Errorf("feedbackDraft contains banned accusation word %q", banned)
		}
	}

	// Verify modelusage recorded exactly 1 time for "高校/论文引用假文献核查", and 0 times for fill callback!
	if fillRecorded.Load() != 0 {
		t.Fatalf("fill recordSuccess was called %d times, want 0", fillRecorded.Load())
	}
	todayCount, err := modelusage.TodayCount(context.Background(), usageDB, time.Now())
	if err != nil || todayCount != 1 {
		t.Fatalf("modelusage todayCount = %d (err=%v), want 1 (even though Stage 1 & 3 both called AI)", todayCount, err)
	}
	days, err := modelusage.DaysRange(context.Background(), usageDB, time.Now(), time.Now())
	if err != nil || len(days) != 1 || len(days[0].Sources) != 1 || days[0].Sources[0].Source != citationUsageSource || days[0].Sources[0].Count != 1 {
		t.Fatalf("unexpected usage sources: %+v", days)
	}

	// Verify usage_admin resolvePage mapping (both canonical /cases/ and legacy /college/)
	if href, title := resolvePage("/ai-demo/cases/citation-check/"); href != "/ai-demo/cases/citation-check/" || title != citationUsageSource {
		t.Fatalf("resolvePage canonical = (%q, %q)", href, title)
	}
	if href, title := resolvePage("/ai-demo/college/citation-check/"); href != "/ai-demo/cases/citation-check/" || title != citationUsageSource {
		t.Fatalf("resolvePage legacy = (%q, %q)", href, title)
	}

	// 5. Multipart .docx upload test (consumes 2nd quota slot)
	docxBytes := buildTestDocx(t, map[string]string{
		"word/document.xml": `<?xml version="1.0"?><w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"><w:body><w:p><w:r><w:t>[1] Vaswani A. Attention is all you need. 2017.</w:t></w:r></w:p></w:body></w:document>`,
	})
	var mbuf bytes.Buffer
	mw := multipart.NewWriter(&mbuf)
	_ = mw.WriteField("consent", "yes")
	part, _ := mw.CreateFormFile("file", "paper.docx")
	_, _ = part.Write(docxBytes)
	mw.Close()
	mreq := httptest.NewRequest(http.MethodPost, defaultBasePath+"/api/citation-check", &mbuf)
	mreq.Header.Set("Content-Type", mw.FormDataContentType())
	mrec := do(t, svc, mreq)
	if mrec.Code != http.StatusOK {
		t.Fatalf("docx upload status = %d: %s", mrec.Code, mrec.Body.String())
	}

	// 6. Quota exhausted (dailyLimit=2, now used=2) -> 429 QUOTA_EXCEEDED
	qreq := httptest.NewRequest(http.MethodPost, defaultBasePath+"/api/citation-check",
		strings.NewReader(`{"text":"再来一次","consent":true}`))
	qreq.Header.Set("Content-Type", "application/json")
	qrec := do(t, svc, qreq)
	if qrec.Code != http.StatusTooManyRequests {
		t.Fatalf("quota exceeded status = %d, want 429", qrec.Code)
	}
	if decodeBody(t, qrec)["code"] != "QUOTA_EXCEEDED" {
		t.Fatalf("expected QUOTA_EXCEEDED: %s", qrec.Body.String())
	}
}

func TestCitationQuotaRefundOnModelFailure(t *testing.T) {
	failAI := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
		_, _ = w.Write([]byte(`{"error":{"message":"upstream down"}}`))
	}))
	defer failAI.Close()

	svc := newTestService(t, &aiClient{apiKey: "k", endpoint: failAI.URL, model: "m", http: failAI.Client()})
	svc.dailyLimit = 1

	req := httptest.NewRequest(http.MethodPost, defaultBasePath+"/api/citation-check",
		strings.NewReader(`{"text":"[1] Test paper 2024","consent":true}`))
	req.Header.Set("Content-Type", "application/json")
	rec := do(t, svc, req)
	if rec.Code != http.StatusBadGateway {
		t.Fatalf("status = %d, want 502", rec.Code)
	}

	q, err := svc.st.quota(svc.clock(), svc.dailyLimit)
	if err != nil {
		t.Fatal(err)
	}
	if q.Used != 0 || q.Remaining != 1 {
		t.Fatalf("quota should be refunded on AI failure, got %+v", q)
	}
}

func TestCitationRateLimitAndBusyConcurrency(t *testing.T) {
	t.Run("per-IP rate limit trusts X-Real-IP only from loopback", func(t *testing.T) {
		svc := newTestService(t, &aiClient{apiKey: "k", endpoint: "http://127.0.0.1:1", model: "m", http: http.DefaultClient})
		now := time.Date(2026, 12, 11, 10, 0, 0, 0, time.UTC)
		svc.now = func() time.Time { return now }

		for i := 0; i < citationRateLimitPerMin; i++ {
			req := httptest.NewRequest(http.MethodPost, defaultBasePath+"/api/citation-check",
				strings.NewReader(`{"text":"","consent":false}`))
			req.RemoteAddr = "127.0.0.1:54321"
			req.Header.Set("X-Real-IP", "203.0.113.55")
			req.Header.Set("Content-Type", "application/json")
			rec := do(t, svc, req)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("attempt %d: status = %d, want 400 (before rate limit)", i+1, rec.Code)
			}
		}
		// 6th attempt from same X-Real-IP via loopback -> 429 RATE_LIMITED
		req6 := httptest.NewRequest(http.MethodPost, defaultBasePath+"/api/citation-check",
			strings.NewReader(`{"text":"hello","consent":true}`))
		req6.RemoteAddr = "127.0.0.1:54321"
		req6.Header.Set("X-Real-IP", "203.0.113.55")
		req6.Header.Set("Content-Type", "application/json")
		rec6 := do(t, svc, req6)
		if rec6.Code != http.StatusTooManyRequests || decodeBody(t, rec6)["code"] != "RATE_LIMITED" {
			t.Fatalf("6th attempt = %d %s, want 429 RATE_LIMITED", rec6.Code, rec6.Body.String())
		}
	})

	t.Run("concurrency semaphore returns 429 BUSY when full", func(t *testing.T) {
		svc := newTestService(t, &aiClient{apiKey: "k", endpoint: "http://127.0.0.1:1", model: "m", http: http.DefaultClient})
		svc.initCitationRuntime()
		// Fill both concurrency slots.
		svc.citationSem <- struct{}{}
		svc.citationSem <- struct{}{}
		defer func() {
			<-svc.citationSem
			<-svc.citationSem
		}()

		req := httptest.NewRequest(http.MethodPost, defaultBasePath+"/api/citation-check",
			strings.NewReader(`{"text":"[1] Some citation","consent":true}`))
		req.Header.Set("Content-Type", "application/json")
		rec := do(t, svc, req)
		if rec.Code != http.StatusTooManyRequests || decodeBody(t, rec)["code"] != "BUSY" {
			t.Fatalf("busy status = %d %s, want 429 BUSY", rec.Code, rec.Body.String())
		}
	})
}

func TestNamesakeTitleDisambiguationAndDOISegmentEscape(t *testing.T) {
	if got := escapeDOISegments("10.1000/abc?x=1#frag"); got != "10.1000/abc%3Fx=1%23frag" {
		t.Fatalf("escapeDOISegments = %q", got)
	}
	item := extractedCitation{
		Title:   "Attention is all you need",
		Authors: []string{"Vaswani A", "Shazeer N"},
		Year:    2017,
		Venue:   "NeurIPS",
	}
	cands := []*academicWork{
		{
			Title:   "Attention Is All You Need",
			Authors: []string{"Some Blogger"},
			Year:    2025,
			DOI:     "10.65215/r5bs2d54",
			Source:  "Crossref",
		},
		{
			Title:    "Attention Is All You Need",
			Authors:  []string{"Ashish Vaswani", "Noam Shazeer"},
			Year:     2017,
			Venue:    "neural information processing systems",
			Abstract: "We propose the Transformer architecture.",
			Source:   "OpenAlex",
		},
	}
	best, sim := pickBestCandidate(item, cands)
	if best == nil || sim < 0.99 || best.Year != 2017 {
		t.Fatalf("expected 2017 Vaswani candidate, got %+v (sim=%v)", best, sim)
	}
	enriched := enrichMatchedCandidate(best, cands)
	if enriched.DOI == "10.65215/r5bs2d54" {
		t.Fatalf("enrichMatchedCandidate wrongly merged 2025 namesake DOI onto 2017 work: %+v", enriched)
	}
}

func TestCrossref429RetryMultiSourceResilienceAndIntrinsicAnomalies(t *testing.T) {
	var crAttempts atomic.Int32
	var crAlways429 atomic.Bool

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		p := r.URL.Path

		if strings.HasPrefix(p, "/crossref/") {
			n := crAttempts.Add(1)
			if crAlways429.Load() || n == 1 {
				w.WriteHeader(http.StatusTooManyRequests)
				return
			}
			if p == "/crossref/works/10.1038/s41586-023-06291-2" {
				_ = json.NewEncoder(w).Encode(map[string]any{
					"message": map[string]any{
						"title":           []string{"Large language models encode clinical knowledge"},
						"container-title": []string{"Nature"},
						"DOI":             "10.1038/s41586-023-06291-2",
						"issued":          map[string]any{"date-parts": [][]int{{2023}}},
						"author":          []map[string]string{{"given": "Karan", "family": "Singhal"}},
					},
				})
				return
			}
			w.WriteHeader(http.StatusNotFound)
			return
		}

		if strings.HasPrefix(p, "/openalex/works/https://doi.org/") {
			doi := strings.TrimPrefix(p, "/openalex/works/https://doi.org/")
			if doi == "10.1038/s41586-021-03819-2" {
				_ = json.NewEncoder(w).Encode(map[string]any{
					"id":               "https://openalex.org/W3177828909",
					"doi":              "https://doi.org/10.1038/s41586-021-03819-2",
					"display_name":     "Highly accurate protein structure prediction with AlphaFold",
					"publication_year": 2021,
					"primary_location": map[string]any{"source": map[string]any{"display_name": "Nature"}},
					"authorships":      []any{map[string]any{"author": map[string]any{"display_name": "John Jumper"}}},
				})
				return
			}
			w.WriteHeader(http.StatusNotFound)
			return
		}

		if p == "/openalex/works" {
			_ = json.NewEncoder(w).Encode(map[string]any{"results": []any{}})
			return
		}

		if strings.HasPrefix(p, "/doi/api/handles/") {
			w.WriteHeader(http.StatusNotFound)
			_ = json.NewEncoder(w).Encode(map[string]any{"responseCode": 100})
			return
		}

		if p == "/europepmc/search" {
			q := r.URL.Query().Get("query")
			if strings.Contains(q, "人工智能辅助影像诊断的多中心临床研究") {
				_ = json.NewEncoder(w).Encode(map[string]any{
					"resultList": map[string]any{
						"result": []any{map[string]any{
							"id":           "38000001",
							"pmid":         "38000001",
							"title":        "人工智能辅助影像诊断的多中心临床研究.",
							"authorString": "张伟, 李娜.",
							"pubYear":      "2023",
							"journalTitle": "中华放射学杂志",
							"abstractText": "本研究评估了人工智能辅助影像诊断在多中心临床中的准确性。",
						}},
					},
				})
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"resultList": map[string]any{"result": []any{}}})
			return
		}

		if p == "/pubmed/esearch.fcgi" {
			_ = json.NewEncoder(w).Encode(map[string]any{"esearchresult": map[string]any{"idlist": []string{}}})
			return
		}

		w.WriteHeader(http.StatusNotFound)
	}))
	t.Cleanup(srv.Close)

	verifier := &academicVerifier{
		http:          srv.Client(),
		crossrefBase:  srv.URL + "/crossref",
		openalexBase:  srv.URL + "/openalex",
		doiBase:       srv.URL + "/doi",
		pubmedBase:    srv.URL + "/pubmed",
		europepmcBase: srv.URL + "/europepmc",
		userAgent:     citationUserAgent,
	}

	t.Run("transient Crossref 429 succeeds via automatic retry", func(t *testing.T) {
		crAttempts.Store(0)
		crAlways429.Store(false)
		res := verifier.verifyBibliographicItem(context.Background(), extractedCitation{
			ID: "1", Marker: "[1]",
			Title:   "Large language models encode clinical knowledge",
			Authors: []string{"Singhal K"},
			Year:    2023,
			Venue:   "Nature",
			DOI:     "10.1038/s41586-023-06291-2",
			Lang:    "en", DocType: "journal",
		})
		if res.Verdict != verdictVerified {
			t.Fatalf("expected verified after retry, got %s (%s)", res.Verdict, res.EvidenceSummary)
		}
		if crAttempts.Load() < 2 {
			t.Fatalf("expected retry on 429, attempts = %d", crAttempts.Load())
		}
	})

	t.Run("persistent Crossref 429 does NOT mask 404 fake DOI or hijacked DOI when OpenAlex and DOI.org succeed", func(t *testing.T) {
		crAlways429.Store(true)

		fakeDOI := verifier.verifyBibliographicItem(context.Background(), extractedCitation{
			ID: "3", Marker: "[3]",
			Title:   "Retrieval-grounded diagnostic verification across electronic health records in emergency departments",
			Authors: []string{"Reynolds M K", "Zhou W"},
			Year:    2024,
			Venue:   "Journal of Biomedical Informatics",
			DOI:     "10.1016/j.jbi.2024.997831",
			Lang:    "en", DocType: "journal",
		})
		if fakeDOI.Verdict != verdictHighRisk {
			t.Fatalf("fake 404 DOI should still be high_risk even when Crossref 429s, got %s (%s)", fakeDOI.Verdict, fakeDOI.EvidenceSummary)
		}

		hijacked := verifier.verifyBibliographicItem(context.Background(), extractedCitation{
			ID: "2", Marker: "[2]",
			Title:   "Multi-turn clinical reasoning and hallucination mitigation in outpatient triage dialogues",
			Authors: []string{"Zhao L", "Harrison P"},
			Year:    2024,
			Venue:   "Nature Medicine",
			DOI:     "10.1038/s41586-021-03819-2",
			Lang:    "en", DocType: "journal",
		})
		if hijacked.Verdict != verdictHighRisk || hijacked.DOIActualWork == nil {
			t.Fatalf("hijacked DOI should still be high_risk even when Crossref 429s, got %s (%s)", hijacked.Verdict, hijacked.EvidenceSummary)
		}
	})

	t.Run("Chinese paper indexed in EuropePMC is verified automatically", func(t *testing.T) {
		crAlways429.Store(false)
		zhOK := verifier.verifyBibliographicItem(context.Background(), extractedCitation{
			ID: "z1", Marker: "[1]",
			Title:   "人工智能辅助影像诊断的多中心临床研究",
			Authors: []string{"张伟", "李娜"},
			Year:    2023,
			Venue:   "中华放射学杂志",
			Lang:    "zh", DocType: "journal",
		})
		if zhOK.Verdict != verdictVerified {
			t.Fatalf("expected Chinese paper in EuropePMC to be verified, got %s (%s)", zhOK.Verdict, zhOK.EvidenceSummary)
		}
	})

	t.Run("intrinsic page inversion and future year caught even for closed-DB Chinese citation", func(t *testing.T) {
		invPages := verifier.verifyBibliographicItem(context.Background(), extractedCitation{
			ID: "z2", Marker: "[2]",
			Title:   "闭源期刊测试论文标题",
			Authors: []string{"王某"},
			Year:    2024,
			Venue:   "某中文期刊",
			Pages:   "95-88",
			Lang:    "zh", DocType: "journal",
		})
		if invPages.Verdict != verdictMetadataMismatch {
			t.Fatalf("expected inverted pages metadata_mismatch, got %s (%s)", invPages.Verdict, invPages.EvidenceSummary)
		}

		futureYr := verifier.verifyBibliographicItem(context.Background(), extractedCitation{
			ID: "z3", Marker: "[3]",
			Title:   "未来年份异常测试标题",
			Authors: []string{"王某"},
			Year:    2099,
			Venue:   "某中文期刊",
			Lang:    "zh", DocType: "journal",
		})
		if futureYr.Verdict != verdictHighRisk {
			t.Fatalf("expected future year high_risk, got %s (%s)", futureYr.Verdict, futureYr.EvidenceSummary)
		}
	})
}

func TestBaiduWebEvidenceChineseTitleRecord(t *testing.T) {
	var mu sync.Mutex
	var queries []string
	var siteFilters []int // number of sites in search_filter per request
	mock := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasPrefix(r.URL.Path, "/crossref"), strings.HasPrefix(r.URL.Path, "/openalex"),
			strings.HasPrefix(r.URL.Path, "/europepmc"), strings.HasPrefix(r.URL.Path, "/pubmed"):
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"message":{"items":[]},"results":[],"resultList":{"result":[]}}`))
		case strings.HasPrefix(r.URL.Path, "/doi"):
			w.WriteHeader(http.StatusNotFound)
		case strings.HasPrefix(r.URL.Path, "/baidu"):
			if got := r.Header.Get("Authorization"); got != "Bearer test-key" {
				t.Errorf("missing bearer auth: %q", got)
			}
			raw, _ := io.ReadAll(r.Body)
			var payload struct {
				Messages []struct {
					Content string `json:"content"`
				} `json:"messages"`
				SearchFilter struct {
					Match struct {
						Site []string `json:"site"`
					} `json:"match"`
				} `json:"search_filter"`
			}
			if err := json.Unmarshal(raw, &payload); err != nil {
				t.Errorf("decode payload: %v", err)
				return
			}
			if len(payload.Messages) == 0 || strings.TrimSpace(payload.Messages[0].Content) == "" {
				t.Errorf("empty search query: %s", raw)
			}
			mu.Lock()
			queries = append(queries, payload.Messages[0].Content)
			siteFilters = append(siteFilters, len(payload.SearchFilter.Match.Site))
			mu.Unlock()

			q := payload.Messages[0].Content
			// Case A: standard journal paper hits on Pass 1 (site-restricted).
			if len(payload.SearchFilter.Match.Site) > 0 && strings.Contains(q, "面向临床辅助决策的医疗大模型知识核验机制研究") {
				_, _ = w.Write([]byte(`{"code":0,"references":[
					{"title":"面向临床辅助决策的医疗大模型知识核验机制研究 - 万方数据","url":"https://d.wanfangdata.com.cn/periodical/zgszyx202404006","content":"刘洋,周敏.中国数字医学,2024,19(4):31-37. 摘要:探讨知识核验机制。相似文献：[1] 赵六. 另一篇论文[J]. 教育研究, 2019."}]}`))
				return
			}
			// Case B: academy-hosted journal (.ac.cn) not in baiduScholarlySites — misses Pass 1, hits Pass 2 (open web).
			if len(payload.SearchFilter.Match.Site) == 0 && strings.Contains(q, "大模型辅助高校课程评价的实证分析") {
				_, _ = w.Write([]byte(`{"code":0,"references":[
					{"title":"转载书单","url":"https://blog.example.com/list","content":"大模型辅助高校课程评价的实证分析"},
					{"title":"大模型辅助高校课程评价的实证分析","url":"https://journal.cas.ac.cn/CN/10.1234/2023","content":"【作者】周洁；林涛 【刊名】科研信息化技术与应用 , 2023 (2) :12-20"}]}`))
				return
			}
			_, _ = w.Write([]byte(`{"code":0,"references":[
				{"title":"无关网页","url":"https://news.example.com/x","content":"别的新闻"}]}`))
		default:
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{}`))
		}
	}))
	defer mock.Close()

	verifier := &academicVerifier{
		http:           mock.Client(),
		crossrefBase:   mock.URL + "/crossref",
		openalexBase:   mock.URL + "/openalex",
		doiBase:        mock.URL + "/doi",
		pubmedBase:     mock.URL + "/pubmed",
		europepmcBase:  mock.URL + "/europepmc",
		baiduBase:      mock.URL + "/baidu",
		baiduKey:       "test-key",
		userAgent:      citationUserAgent,
		crossrefPacer:  newHostPacer(2, 0),
		openalexPacer:  newHostPacer(3, 0),
		pubmedPacer:    newHostPacer(2, 0),
		europepmcPacer: newHostPacer(3, 0),
		baiduPacer:     newHostPacer(2, 0),
		cache:          make(map[string]cachedHTTPResponse),
	}

	// 1. Standard Wanfang paper: Pass 1 (academic sites) hits on the VERY FIRST query (saves 50% quota),
	//    confirms author/venue/year, and ignores trailing "相似文献" sidebar noise.
	hit := verifier.verifyBibliographicItem(context.Background(), extractedCitation{
		ID: "6", Marker: "[6]",
		Title:   "面向临床辅助决策的医疗大模型知识核验机制研究",
		Authors: []string{"刘洋", "周敏"},
		Year:    2024,
		Venue:   "中国数字医学",
		Pages:   "31-37",
		Lang:    "zh", DocType: "journal",
	})
	if hit.Verdict != verdictVerified {
		t.Fatalf("site-restricted title-record hit should verify, got %s (%s)", hit.Verdict, hit.EvidenceSummary)
	}
	if !strings.Contains(hit.ReasonTag, "字段吻合") {
		t.Errorf("expected field-confirmed reasonTag, got %q (%s)", hit.ReasonTag, hit.EvidenceSummary)
	}
	mu.Lock()
	if len(queries) != 1 || siteFilters[0] == 0 {
		t.Fatalf("expected 1 single site-restricted Baidu query on Pass 1 hit, got queries=%+v siteFilters=%+v", queries, siteFilters)
	}
	mu.Unlock()
	foundWanfang := false
	for _, e := range hit.WebEvidence {
		if strings.Contains(e.URL, "wanfangdata") {
			foundWanfang = true
		}
	}
	if !foundWanfang {
		t.Fatalf("expected a wanfang evidence link, got %+v", hit.WebEvidence)
	}

	// 2. Stitched Chinese citation: real paper title on Wanfang, but student fabricated author, venue, and year!
	verifier.cache = make(map[string]cachedHTTPResponse)
	stitched := verifier.verifyBibliographicItem(context.Background(), extractedCitation{
		ID: "7", Marker: "[7]",
		Title:   "面向临床辅助决策的医疗大模型知识核验机制研究",
		Authors: []string{"张三", "李四"},
		Year:    2020,
		Venue:   "计算机学报",
		Lang:    "zh", DocType: "journal",
	})
	if stitched.Verdict != verdictMetadataMismatch {
		t.Fatalf("expected stitched Chinese citation to be metadata_mismatch, got %s (%s)", stitched.Verdict, stitched.EvidenceSummary)
	}
	if len(stitched.Diffs) != 3 {
		t.Fatalf("expected 3 diffs (作者/年份/发表载体), got %+v", stitched.Diffs)
	}

	// 3. Journal hosted on .ac.cn outside baiduScholarlySites: misses Pass 1, falls back to Pass 2 (open web),
	//    and prefers scholarly .ac.cn record over generic blog repost.
	mu.Lock()
	queries = nil
	siteFilters = nil
	mu.Unlock()
	verifier.cache = make(map[string]cachedHTTPResponse)
	acHit := verifier.verifyBibliographicItem(context.Background(), extractedCitation{
		ID: "8", Marker: "[8]",
		Title:   "大模型辅助高校课程评价的实证分析",
		Authors: []string{"周洁", "林涛"},
		Year:    2023,
		Venue:   "科研信息化技术与应用",
		Lang:    "zh", DocType: "journal",
	})
	if acHit.Verdict != verdictVerified {
		t.Fatalf("expected Pass 2 .ac.cn hit to verify, got %s (%s)", acHit.Verdict, acHit.EvidenceSummary)
	}
	mu.Lock()
	if len(queries) != 2 || siteFilters[0] == 0 || siteFilters[1] != 0 {
		t.Fatalf("expected Pass 1 site-restricted then Pass 2 open-web, got queries=%+v siteFilters=%+v", queries, siteFilters)
	}
	mu.Unlock()
}

func TestArxivOfficialLookupAndHijackDetection(t *testing.T) {
	var crossrefCalls atomic.Int32
	mock := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasPrefix(r.URL.Path, "/arxiv/query"):
			id := r.URL.Query().Get("id_list")
			w.Header().Set("Content-Type", "application/atom+xml; charset=utf-8")
			switch id {
			case "2108.07258":
				_, _ = w.Write([]byte(`<?xml version="1.0" encoding="UTF-8"?>
<feed xmlns="http://www.w3.org/2005/Atom" xmlns:arxiv="http://arxiv.org/schemas/atom">
  <entry>
    <id>http://arxiv.org/abs/2108.07258v3</id>
    <published>2021-08-16T17:55:42Z</published>
    <title>On the Opportunities and Risks of
      Foundation Models</title>
    <summary>AI is undergoing a paradigm shift with the rise of foundation models.</summary>
    <author><name>Rishi Bommasani</name></author>
    <author><name>Drew A. Hudson</name></author>
  </entry>
</feed>`))
			case "1706.03762":
				_, _ = w.Write([]byte(`<?xml version="1.0" encoding="UTF-8"?>
<feed xmlns="http://www.w3.org/2005/Atom">
  <entry>
    <id>http://arxiv.org/abs/1706.03762v7</id>
    <published>2017-06-12T17:57:34Z</published>
    <title>Attention Is All You Need</title>
    <summary>The dominant sequence transduction models are based on complex recurrent or convolutional neural networks.</summary>
    <author><name>Ashish Vaswani</name></author>
    <author><name>Noam Shazeer</name></author>
  </entry>
</feed>`))
			default:
				// Well-formed but non-existent arXiv ID returns 0 entries.
				_, _ = w.Write([]byte(`<?xml version="1.0" encoding="UTF-8"?><feed xmlns="http://www.w3.org/2005/Atom"></feed>`))
			}
		case strings.HasPrefix(r.URL.Path, "/crossref"), strings.HasPrefix(r.URL.Path, "/openalex"),
			strings.HasPrefix(r.URL.Path, "/europepmc"), strings.HasPrefix(r.URL.Path, "/pubmed"):
			if strings.HasPrefix(r.URL.Path, "/crossref") {
				crossrefCalls.Add(1)
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"message":{"items":[]},"results":[],"resultList":{"result":[]}}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer mock.Close()

	verifier := &academicVerifier{
		http:          mock.Client(),
		crossrefBase:  mock.URL + "/crossref",
		openalexBase:  mock.URL + "/openalex",
		arxivBase:     mock.URL + "/arxiv",
		pubmedBase:    mock.URL + "/pubmed",
		europepmcBase: mock.URL + "/europepmc",
		userAgent:     citationUserAgent,
	}

	// 1. Valid arXiv preprint resolves in 1 direct arXiv API call without hitting Crossref/OpenAlex.
	okRes := verifier.verifyBibliographicItem(context.Background(), extractedCitation{
		ID: "1", Marker: "[1]",
		Title:   "On the opportunities and risks of foundation models",
		Authors: []string{"Bommasani R", "Hudson D A"},
		Year:    2021,
		Venue:   "arXiv",
		ArxivID: "arXiv:2108.07258v3",
		Lang:    "en", DocType: "preprint",
	})
	if okRes.Verdict != verdictVerified || okRes.MatchedWork == nil || okRes.MatchedWork.URL != "https://arxiv.org/abs/2108.07258" {
		t.Fatalf("expected direct arXiv verification, got %s (%s) matched=%+v", okRes.Verdict, okRes.EvidenceSummary, okRes.MatchedWork)
	}
	if crossrefCalls.Load() != 0 {
		t.Fatalf("expected waterfall short-circuit after arXiv confirmation, but crossrefCalls=%d", crossrefCalls.Load())
	}

	// 2. Non-existent arXiv ID -> high_risk
	fakeID := verifier.verifyBibliographicItem(context.Background(), extractedCitation{
		ID: "2", Marker: "[2]",
		Title:   "Quantum Prompt Engineering for Undergraduate Sociology Seminars",
		Authors: []string{"Smith J"},
		Year:    2024,
		Venue:   "arXiv",
		ArxivID: "2405.99999",
		Lang:    "en", DocType: "preprint",
	})
	if fakeID.Verdict != verdictHighRisk || !strings.Contains(fakeID.ReasonTag, "arXiv 编号不存在") {
		t.Fatalf("expected fake arXiv ID high_risk, got %s tag=%q (%s)", fakeID.Verdict, fakeID.ReasonTag, fakeID.EvidenceSummary)
	}

	// 3. Hijacked arXiv ID (real arXiv:1706.03762 attached to a fabricated paper) -> high_risk + DOIActualWork
	hijacked := verifier.verifyBibliographicItem(context.Background(), extractedCitation{
		ID: "3", Marker: "[3]",
		Title:   "Multi-campus randomized trial of AI essay grading",
		Authors: []string{"Li M"},
		Year:    2024,
		Venue:   "arXiv",
		ArxivID: "1706.03762",
		Lang:    "en", DocType: "preprint",
	})
	if hijacked.Verdict != verdictHighRisk || hijacked.DOIActualWork == nil || hijacked.DOIActualWork.Title != "Attention Is All You Need" {
		t.Fatalf("expected hijacked arXiv ID high_risk pointing to Attention Is All You Need, got %s actual=%+v", hijacked.Verdict, hijacked.DOIActualWork)
	}
	if !strings.Contains(hijacked.TeacherQuestion, "1706.03762") {
		t.Errorf("expected teacher question to mention hijacked arXiv ID, got %q", hijacked.TeacherQuestion)
	}
}

func TestSplitCitationInputAndDynamicPrompt(t *testing.T) {
	// Short input stays in one chunk.
	if got := splitCitationInput("短文本", 100); len(got) != 1 {
		t.Fatalf("short input chunks = %d, want 1", len(got))
	}

	// Long input is cut at line boundaries, never mid-line when avoidable,
	// and never exceeds four chunks.
	var b strings.Builder
	for i := 0; i < 60; i++ {
		b.WriteString(strings.Repeat("参考文献测试内容", 20))
		b.WriteString("\n")
	}
	chunks := splitCitationInput(b.String(), 1000)
	if len(chunks) < 2 || len(chunks) > 4 {
		t.Fatalf("chunk count = %d, want 2..4", len(chunks))
	}
	for _, c := range chunks {
		if n := len([]rune(c)); n > 1000 {
			t.Fatalf("chunk too long: %d runes", n)
		}
	}

	prompt := citationExtractSystemPrompt(40)
	if !strings.Contains(prompt, "列出前 40 条参考文献") {
		t.Fatalf("prompt did not embed the item cap: %q", prompt[:200])
	}

	// Bare reference list without a standalone heading stays untouched.
	bare := "[1] Vaswani A. Attention is all you need. 2017.\n[2] Devlin J. BERT. 2019."
	if got := sliceReferenceSection(bare); got != bare {
		t.Fatalf("bare list should remain untouched, got %q", got)
	}
}

func TestSSEWriterFrames(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/citation-check", nil)
	req.Header.Set("Accept", "text/event-stream")
	s := newSSEWriter(rec, req)
	if s == nil {
		t.Fatal("expected an SSE writer for text/event-stream")
	}
	s.send(map[string]any{"type": "meta", "checking": 2})
	s.send(map[string]any{"type": "item", "index": 0})
	s.close()

	body := rec.Body.String()
	if ct := rec.Header().Get("Content-Type"); !strings.Contains(ct, "text/event-stream") {
		t.Fatalf("content-type = %q", ct)
	}
	if strings.Count(body, "data: ") < 3 {
		t.Fatalf("expected 3 frames, got %q", body)
	}
	if !strings.Contains(body, `"type":"meta"`) || !strings.Contains(body, `"type":"end"`) {
		t.Fatalf("missing expected frames: %q", body)
	}

	// Requests that do not ask for a stream keep the JSON behaviour.
	plainReq := httptest.NewRequest(http.MethodPost, "/api/citation-check", nil)
	if got := newSSEWriter(httptest.NewRecorder(), plainReq); got != nil {
		t.Fatal("non-streaming request should not get an SSE writer")
	}
}

func TestVerifyAllStreamEmitsEachItem(t *testing.T) {
	_, verifier := newMockAcademicServer(t, nil)

	items := []extractedCitation{
		{ID: "1", Marker: "[1]", Title: "Large language models encode clinical knowledge", Authors: []string{"Singhal K"}, Year: 2023, Venue: "Nature", DOI: "10.1038/s41586-023-06291-2", Lang: "en", DocType: "journal"},
		{ID: "2", Marker: "[2]", Title: "Attention Is All You Need", Authors: []string{"Vaswani A"}, Year: 2017, Venue: "NeurIPS", Lang: "en", DocType: "conference"},
		{ID: "3", Marker: "[3]", Title: "闭源期刊测试论文标题", Authors: []string{"王某"}, Year: 2024, Venue: "某中文期刊", Lang: "zh", DocType: "journal"},
	}

	var mu sync.Mutex
	seen := map[int]bool{}
	results := verifier.verifyAllStream(context.Background(), items, func(index int, res citationItemResult) {
		mu.Lock()
		defer mu.Unlock()
		if _, dup := seen[index]; dup {
			t.Errorf("item %d emitted twice", index)
		}
		seen[index] = true
		if res.ID != items[index].ID {
			t.Errorf("callback item %d has id %q", index, res.ID)
		}
	})
	if len(seen) != len(items) {
		t.Fatalf("callback fired for %d/%d items", len(seen), len(items))
	}
	if len(results) != len(items) || results[2].ID != "3" {
		t.Fatalf("results out of order: %+v", results)
	}
}

func TestChineseTitleNotFoundAfterBothBaiduPasses(t *testing.T) {
	// Two passes (open web + site-restricted) return plenty of results, none of
	// them carrying the citation title: that is now reported as a finding rather
	// than sending the teacher to repeat the same search by hand.
	var mu sync.Mutex
	calls := 0
	mock := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasPrefix(r.URL.Path, "/crossref"), strings.HasPrefix(r.URL.Path, "/openalex"),
			strings.HasPrefix(r.URL.Path, "/europepmc"), strings.HasPrefix(r.URL.Path, "/pubmed"):
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"message":{"items":[]},"results":[],"resultList":{"result":[]}}`))
		case strings.HasPrefix(r.URL.Path, "/doi"):
			w.WriteHeader(http.StatusNotFound)
		case strings.HasPrefix(r.URL.Path, "/baidu"):
			mu.Lock()
			calls++
			n := calls
			mu.Unlock()
			var refs []string
			for i := 1; i <= 6; i++ {
				refs = append(refs, fmt.Sprintf(`{"title":"学术规范制度 %d","url":"https://example.edu/rules%d","content":"科研诚信与学术规范"}`, i*n, i*n))
			}
			_, _ = w.Write([]byte(`{"code":0,"references":[` + strings.Join(refs, ",") + `]}`))
		default:
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{}`))
		}
	}))
	defer mock.Close()

	verifier := &academicVerifier{
		http:           mock.Client(),
		crossrefBase:   mock.URL + "/crossref",
		openalexBase:   mock.URL + "/openalex",
		doiBase:        mock.URL + "/doi",
		pubmedBase:     mock.URL + "/pubmed",
		europepmcBase:  mock.URL + "/europepmc",
		baiduBase:      mock.URL + "/baidu",
		baiduKey:       "test-key",
		userAgent:      citationUserAgent,
		crossrefPacer:  newHostPacer(2, 0),
		openalexPacer:  newHostPacer(3, 0),
		pubmedPacer:    newHostPacer(2, 0),
		europepmcPacer: newHostPacer(3, 0),
		baiduPacer:     newHostPacer(2, 0),
		cache:          make(map[string]cachedHTTPResponse),
	}

	res := verifier.verifyBibliographicItem(context.Background(), extractedCitation{
		ID: "13", Marker: "[13]",
		Title:   "高校论文引用规范与学术诚信建设研究",
		Authors: []string{"陈立"},
		Year:    2018,
		Venue:   "教育评论",
		Pages:   "102-108",
		Lang:    "zh", DocType: "journal",
	})
	if res.Verdict != verdictHighRisk {
		t.Fatalf("expected high_risk after two fruitless passes, got %s (%s)", res.Verdict, res.EvidenceSummary)
	}
	if !strings.Contains(res.ReasonTag, "题录未匹配") {
		t.Fatalf("reason tag = %q", res.ReasonTag)
	}
	if len(res.WebEvidence) != 0 {
		t.Fatalf("irrelevant search noise must not be shown, got %+v", res.WebEvidence)
	}
	if res.WebSearchCount < 5 {
		t.Fatalf("expected the real result count to be reported, got %d", res.WebSearchCount)
	}
	if q := defaultTeacherQuestion(&res); !strings.Contains(q, "题录检索") {
		t.Fatalf("teacher question should reflect the search, got %q", q)
	}
}

func TestWanfangChineseCitationVerification(t *testing.T) {
	baiduHits := 0
	mock := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/wanfang":
			if r.Header.Get("X-Ca-AppKey") != "wf-test-key" {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}
			var req wanfangQueryRequest
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				http.Error(w, "bad json", http.StatusBadRequest)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			if strings.Contains(req.Query, "美国推进STEM教育的策略") {
				io.WriteString(w, `{"documents":[{"resourceType":"Periodical","Periodical":{"Id":"bjjyyj201912012","Title":["美国推进STEM教育的策略"],"Creator":["李小红","李玉娇"],"PeriodicalTitle":["比较教育研究"],"PublishYear":2019,"DOI":"10.3969/j.issn.1003-7667.2019.12.012","Abstract":["美国在推进STEM教育方面积累了丰富的经验。"]}}]}`)
				return
			}
			io.WriteString(w, `{"documents":[]}`)
		case strings.HasPrefix(r.URL.Path, "/baidu"):
			baiduHits++
			w.Header().Set("Content-Type", "application/json")
			io.WriteString(w, `{"references":[]}`)
		default:
			w.Header().Set("Content-Type", "application/json")
			io.WriteString(w, `{}`)
		}
	}))
	defer mock.Close()

	verifier := &academicVerifier{
		http:           mock.Client(),
		crossrefBase:   mock.URL + "/crossref",
		openalexBase:   mock.URL + "/openalex",
		doiBase:        mock.URL + "/doi",
		pubmedBase:     mock.URL + "/pubmed",
		europepmcBase:  mock.URL + "/europepmc",
		wanfangBase:    mock.URL + "/wanfang",
		wanfangKey:     "wf-test-key",
		baiduBase:      mock.URL + "/baidu",
		baiduKey:       "baidu-test-key",
		userAgent:      citationUserAgent,
		crossrefPacer:  newHostPacer(2, 0),
		openalexPacer:  newHostPacer(3, 0),
		pubmedPacer:    newHostPacer(2, 0),
		europepmcPacer: newHostPacer(3, 0),
		wanfangPacer:   newHostPacer(3, 0),
		baiduPacer:     newHostPacer(2, 0),
		cache:          make(map[string]cachedHTTPResponse),
	}

	// Case 1: Exact Chinese journal match -> verified via 万方数据, Baidu skipped.
	resOK := verifier.verifyBibliographicItem(context.Background(), extractedCitation{
		ID: "1", Marker: "[1]",
		Title:   "美国推进STEM教育的策略",
		Authors: []string{"李小红", "李玉娇"},
		Year:    2019,
		Venue:   "比较教育研究",
		Lang:    "zh", DocType: "journal",
	})
	if resOK.Verdict != verdictVerified {
		t.Fatalf("expected verified, got %s (%s)", resOK.Verdict, resOK.EvidenceSummary)
	}
	if resOK.MatchedWork == nil || resOK.MatchedWork.URL != "https://d.wanfangdata.com.cn/periodical/bjjyyj201912012" {
		t.Fatalf("unexpected matched work: %+v", resOK.MatchedWork)
	}
	if baiduHits != 0 {
		t.Fatalf("expected Baidu to be skipped after Wanfang hit, got %d hits", baiduHits)
	}

	// Case 2: Year tampered (2022 instead of 2019) -> metadata_mismatch with diff.
	resMismatch := verifier.verifyBibliographicItem(context.Background(), extractedCitation{
		ID: "2", Marker: "[2]",
		Title:   "美国推进STEM教育的策略",
		Authors: []string{"李小红", "李玉娇"},
		Year:    2022,
		Venue:   "比较教育研究",
		Lang:    "zh", DocType: "journal",
	})
	if resMismatch.Verdict != verdictMetadataMismatch {
		t.Fatalf("expected metadata_mismatch, got %s (%s)", resMismatch.Verdict, resMismatch.EvidenceSummary)
	}
	if len(resMismatch.Diffs) == 0 {
		t.Fatalf("expected year diff to be reported")
	}

	// Case 3: Not found in Wanfang -> gracefully falls through to Baidu.
	resMiss := verifier.verifyBibliographicItem(context.Background(), extractedCitation{
		ID: "3", Marker: "[3]",
		Title:   "基于量子区块链的中医脉象虚构研究",
		Authors: []string{"王明远"},
		Year:    2024,
		Venue:   "虚构期刊",
		Lang:    "zh", DocType: "journal",
	})
	if resMiss.Verdict != verdictManualCheck && resMiss.Verdict != verdictHighRisk {
		t.Fatalf("expected manual_check or high_risk, got %s", resMiss.Verdict)
	}
	if baiduHits == 0 {
		t.Fatalf("expected fallback to Baidu when Wanfang has 0 hits")
	}
}
