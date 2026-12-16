package testfixture

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

func BuildDocx(t *testing.T, files map[string]string) []byte {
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

func NewAcademicServer(t *testing.T, force504 *atomic.Bool) *httptest.Server {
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

	return srv
}
