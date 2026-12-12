package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
)

func TestDecodeGrantID(t *testing.T) {
	cases := []struct {
		id       string
		deptCode string
		year     int
		estWan   float64
	}{
		{"62601001", "F", 2026, 30},
		{"82660089", "H", 2026, 32},
		{"72673058", "G", 2026, 42},
		{"52675605", "E", 2026, 50},
		{"U26A2031", "T", 2026, 260},
	}
	for _, tc := range cases {
		dec := DecodeGrantID(tc.id)
		if !dec.Valid {
			t.Fatalf("expected %s valid, got err: %s", tc.id, dec.ErrorMessage)
		}
		if dec.DeptCode != tc.deptCode || dec.ApprovalYear != tc.year || dec.EstimatedWan != tc.estWan {
			t.Fatalf("DecodeGrantID(%s) = dept:%s year:%d wan:%.0f, want dept:%s year:%d wan:%.0f",
				tc.id, dec.DeptCode, dec.ApprovalYear, dec.EstimatedWan, tc.deptCode, tc.year, tc.estWan)
		}
		if len(dec.Segments) != 4 {
			t.Fatalf("expected 4 segments for %s, got %d", tc.id, len(dec.Segments))
		}
	}

	invalid := DecodeGrantID("abc")
	if invalid.Valid {
		t.Fatal("expected invalid grant ID to return Valid=false")
	}
}

func TestStoreSeedAndRadarSearch(t *testing.T) {
	dbFile := filepath.Join(t.TempDir(), "test.db")
	st, err := OpenStore(dbFile)
	if err != nil {
		t.Fatalf("OpenStore: %v", err)
	}
	defer st.Close()

	ctx := context.Background()
	if err := st.SeedFromGzipJSON(ctx, embeddedSeedGZ); err != nil {
		t.Fatalf("SeedFromGzipJSON: %v", err)
	}

	ov, err := st.GetOverview(ctx)
	if err != nil {
		t.Fatalf("GetOverview: %v", err)
	}
	if ov.PublicCount < 200 || ov.PaperGrantCount < 600 || ov.GuidelineCount < 80 || ov.BenchmarkCount < 900 {
		t.Fatalf("unexpected seeded counts: %+v", ov)
	}

	// Test pagination (layer + offset + limit)
	page1, err := st.QueryRadar(ctx, RadarQuery{Layer: "l2", Offset: 0, Limit: 5})
	if err != nil {
		t.Fatalf("QueryRadar page1: %v", err)
	}
	page2, err := st.QueryRadar(ctx, RadarQuery{Layer: "l2", Offset: 5, Limit: 5})
	if err != nil {
		t.Fatalf("QueryRadar page2: %v", err)
	}
	if len(page1.PaperGrants) != 5 || len(page2.PaperGrants) != 5 || page1.PaperGrants[0].GrantID == page2.PaperGrants[0].GrantID {
		t.Fatalf("pagination failed: p1[0]=%s p2[0]=%s", page1.PaperGrants[0].GrantID, page2.PaperGrants[0].GrantID)
	}

	// Test bilingual search: Chinese query "大模型" should match BOTH Chinese public_projects/guidelines AND English LLM/LMM paper_grants!
	res, err := st.QueryRadar(ctx, RadarQuery{Q: "大模型"})
	if err != nil {
		t.Fatalf("QueryRadar(大模型): %v", err)
	}
	if res.Analytics.PublicHits == 0 {
		t.Fatal("expected Chinese publicProjects hits for 大模型")
	}
	if res.Analytics.PaperGrantHits == 0 {
		t.Fatal("expected bilingual paperGrants hits (LLM/LMM/Foundation Model) for 大模型")
	}
	if len(res.Analytics.DeptDistribution) == 0 {
		t.Fatal("expected non-empty department distribution")
	}

	// Test HTTP endpoints
	srv, err := NewServer(st, nil, embeddedWebFS)
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}

	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("/healthz status = %d", rec.Code)
	}

	recDec := httptest.NewRecorder()
	srv.ServeHTTP(recDec, httptest.NewRequest(http.MethodGet, "/api/decode-grant?id=62601001", nil))
	if recDec.Code != http.StatusOK {
		t.Fatalf("/api/decode-grant status = %d", recDec.Code)
	}
	var decPayload struct {
		Decoded     DecodedGrant `json:"decoded"`
		PaperGrants []PaperGrant `json:"paperGrants"`
	}
	if err := json.Unmarshal(recDec.Body.Bytes(), &decPayload); err != nil {
		t.Fatalf("unmarshal decode-grant: %v", err)
	}
	if !decPayload.Decoded.Valid || len(decPayload.PaperGrants) == 0 {
		t.Fatalf("expected 62601001 to match seeded Shanghai Jiao Tong paper grant, got %+v", decPayload)
	}
}
