package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

type PublicProject struct {
	ID            string  `json:"id"`
	ProjectTitle  string  `json:"project_title"`
	PI            string  `json:"pi"`
	Institution   string  `json:"institution"`
	DeptCode      string  `json:"dept_code"`
	SubjectCode   string  `json:"subject_code"`
	Category      string  `json:"category"`
	Year          int     `json:"year"`
	AmountWan     float64 `json:"amount_wan"`
	AmountLabel   string  `json:"amount_label"`
	IsExactAmount bool    `json:"is_exact_amount"`
	GrantID       string  `json:"grant_id"`
	IsMasked      bool    `json:"is_masked"`
	SourceURL     string  `json:"source_url"`
}

type PaperGrant struct {
	GrantID      string  `json:"grant_id"`
	Year         int     `json:"year"`
	DeptCode     string  `json:"dept_code"`
	DeptName     string  `json:"dept_name"`
	Category     string  `json:"category"`
	AmountWan    float64 `json:"amount_wan"`
	AmountLabel  string  `json:"amount_label"`
	PaperTitle   string  `json:"paper_title"`
	PaperDOI     string  `json:"paper_doi"`
	PubDate      string  `json:"pub_date"`
	Institutions string  `json:"institutions"`
	Authors      string  `json:"authors"`
}

type GuidelineItem struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	PubDate     string  `json:"pub_date"`
	Year        int     `json:"year"`
	DeptCode    string  `json:"dept_code"`
	ProgramType string  `json:"program_type"`
	AmountWan   float64 `json:"amount_wan"`
	AmountLabel string  `json:"amount_label"`
	Summary     string  `json:"summary"`
	URL         string  `json:"url"`
}

type BenchmarkItem struct {
	GrantID      string  `json:"grant_id"`
	Title        string  `json:"title"`
	Year         int     `json:"year"`
	EndYear      int     `json:"end_year"`
	DeptCode     string  `json:"dept_code"`
	DeptName     string  `json:"dept_name"`
	Category     string  `json:"category"`
	AmountWan    float64 `json:"amount_wan"`
	PI           string  `json:"pi"`
	Institution  string  `json:"institution"`
	OutputsCount int     `json:"outputs_count"`
}

type SyncSourceState struct {
	Source       string `json:"source"`
	Label        string `json:"label"`
	LastSyncUnix int64  `json:"lastSyncUnix"`
	LastStatus   string `json:"lastStatus"`
	LastAdded    int    `json:"lastAdded"`
	TotalRuns    int    `json:"totalRuns"`
	LastError    string `json:"lastError,omitempty"`
}

type SeedBundle struct {
	GeneratedAt       string          `json:"generated_at"`
	Official2026Total int             `json:"official_2026_total"`
	PublicProjects    []PublicProject `json:"public_projects"`
	PaperGrants       []PaperGrant    `json:"paper_grants"`
	Guidelines        []GuidelineItem `json:"guidelines"`
	Benchmarks        []BenchmarkItem `json:"benchmarks"`
}

type Store struct {
	db *sql.DB
}

func OpenStore(dbPath string) (*Store, error) {
	if err := os.MkdirAll(filepath.Dir(dbPath), 0o755); err != nil {
		return nil, fmt.Errorf("create db dir: %w", err)
	}
	dsn := fmt.Sprintf("file:%s?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)&_pragma=synchronous(NORMAL)&_pragma=foreign_keys(ON)", dbPath)
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(4)
	db.SetMaxIdleConns(2)

	st := &Store{db: db}
	if err := st.migrate(); err != nil {
		_ = db.Close()
		return nil, err
	}
	return st, nil
}

func (s *Store) Close() error {
	return s.db.Close()
}

func (s *Store) migrate() error {
	schema := `
CREATE TABLE IF NOT EXISTS public_projects (
	id TEXT PRIMARY KEY,
	project_title TEXT NOT NULL,
	pi TEXT NOT NULL DEFAULT '',
	institution TEXT NOT NULL DEFAULT '',
	dept_code TEXT NOT NULL DEFAULT 'T',
	subject_code TEXT NOT NULL DEFAULT '',
	category TEXT NOT NULL DEFAULT '',
	year INTEGER NOT NULL DEFAULT 2026,
	amount_wan REAL NOT NULL DEFAULT 50,
	amount_label TEXT NOT NULL DEFAULT '',
	is_exact_amount INTEGER NOT NULL DEFAULT 0,
	grant_id TEXT NOT NULL DEFAULT '',
	is_masked INTEGER NOT NULL DEFAULT 0,
	source_url TEXT NOT NULL DEFAULT ''
);
CREATE INDEX IF NOT EXISTS idx_pub_dept ON public_projects(dept_code);
CREATE INDEX IF NOT EXISTS idx_pub_year ON public_projects(year);

CREATE TABLE IF NOT EXISTS paper_grants (
	grant_id TEXT PRIMARY KEY,
	year INTEGER NOT NULL,
	dept_code TEXT NOT NULL,
	dept_name TEXT NOT NULL,
	category TEXT NOT NULL,
	amount_wan REAL NOT NULL,
	amount_label TEXT NOT NULL,
	paper_title TEXT NOT NULL,
	paper_doi TEXT NOT NULL DEFAULT '',
	pub_date TEXT NOT NULL DEFAULT '',
	institutions TEXT NOT NULL DEFAULT '',
	authors TEXT NOT NULL DEFAULT '',
	updated_at INTEGER NOT NULL DEFAULT 0
);
CREATE INDEX IF NOT EXISTS idx_pg_dept ON paper_grants(dept_code);
CREATE INDEX IF NOT EXISTS idx_pg_year ON paper_grants(year);
CREATE INDEX IF NOT EXISTS idx_pg_pubdate ON paper_grants(pub_date DESC);

CREATE TABLE IF NOT EXISTS guidelines (
	id TEXT PRIMARY KEY,
	title TEXT NOT NULL,
	pub_date TEXT NOT NULL,
	year INTEGER NOT NULL,
	dept_code TEXT NOT NULL,
	program_type TEXT NOT NULL,
	amount_wan REAL NOT NULL DEFAULT 0,
	amount_label TEXT NOT NULL DEFAULT '',
	summary TEXT NOT NULL DEFAULT '',
	url TEXT NOT NULL DEFAULT '',
	updated_at INTEGER NOT NULL DEFAULT 0
);
CREATE INDEX IF NOT EXISTS idx_gl_dept ON guidelines(dept_code);
CREATE INDEX IF NOT EXISTS idx_gl_date ON guidelines(pub_date DESC);

CREATE TABLE IF NOT EXISTS benchmarks (
	grant_id TEXT PRIMARY KEY,
	title TEXT NOT NULL,
	year INTEGER NOT NULL,
	end_year INTEGER NOT NULL,
	dept_code TEXT NOT NULL,
	dept_name TEXT NOT NULL,
	category TEXT NOT NULL,
	amount_wan REAL NOT NULL,
	pi TEXT NOT NULL DEFAULT '',
	institution TEXT NOT NULL DEFAULT '',
	outputs_count INTEGER NOT NULL DEFAULT 0
);
CREATE INDEX IF NOT EXISTS idx_bm_dept ON benchmarks(dept_code);
CREATE INDEX IF NOT EXISTS idx_bm_year ON benchmarks(year DESC);

CREATE TABLE IF NOT EXISTS sync_state (
	source TEXT PRIMARY KEY,
	label TEXT NOT NULL,
	last_sync_unix INTEGER NOT NULL DEFAULT 0,
	last_status TEXT NOT NULL DEFAULT 'ready',
	last_added INTEGER NOT NULL DEFAULT 0,
	total_runs INTEGER NOT NULL DEFAULT 0,
	last_error TEXT NOT NULL DEFAULT ''
);
`
	if _, err := s.db.Exec(schema); err != nil {
		return fmt.Errorf("migrate schema: %w", err)
	}

	now := time.Now().Unix()
	_, _ = s.db.Exec(`INSERT OR IGNORE INTO sync_state(source, label, last_sync_unix, last_status) VALUES
		('nsfc_guidelines', '基金委官网项目指南 (nsfc.gov.cn)', ?, 'seeded'),
		('openalex_grants', 'OpenAlex 最新论文基金号雷达', ?, 'seeded'),
		('public_announcements', '全国高校/院所公开立项清单', ?, 'seeded')`, now, now, now)
	return nil
}

// SeedFromJSON 幂等导入内嵌四层真实种子数据，不覆盖后续动态增量抓取记录。
func (s *Store) SeedFromJSON(ctx context.Context, raw []byte) error {
	if len(raw) == 0 {
		return nil
	}
	var bundle SeedBundle
	if err := json.Unmarshal(raw, &bundle); err != nil {
		return fmt.Errorf("unmarshal seed: %w", err)
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	now := time.Now().Unix()

	stmtPub, err := tx.PrepareContext(ctx, `INSERT OR REPLACE INTO public_projects
		(id, project_title, pi, institution, dept_code, subject_code, category, year, amount_wan, amount_label, is_exact_amount, grant_id, is_masked, source_url)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`)
	if err != nil {
		return err
	}
	defer stmtPub.Close()
	for _, p := range bundle.PublicProjects {
		exact, masked := 0, 0
		if p.IsExactAmount {
			exact = 1
		}
		if p.IsMasked {
			masked = 1
		}
		if _, err := stmtPub.ExecContext(ctx, p.ID, p.ProjectTitle, p.PI, p.Institution, p.DeptCode, p.SubjectCode, p.Category, p.Year, p.AmountWan, p.AmountLabel, exact, p.GrantID, masked, p.SourceURL); err != nil {
			return err
		}
	}

	stmtPG, err := tx.PrepareContext(ctx, `INSERT OR IGNORE INTO paper_grants
		(grant_id, year, dept_code, dept_name, category, amount_wan, amount_label, paper_title, paper_doi, pub_date, institutions, authors, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`)
	if err != nil {
		return err
	}
	defer stmtPG.Close()
	for _, g := range bundle.PaperGrants {
		if _, err := stmtPG.ExecContext(ctx, g.GrantID, g.Year, g.DeptCode, g.DeptName, g.Category, g.AmountWan, g.AmountLabel, g.PaperTitle, g.PaperDOI, g.PubDate, g.Institutions, g.Authors, now); err != nil {
			return err
		}
	}

	stmtGL, err := tx.PrepareContext(ctx, `INSERT OR REPLACE INTO guidelines
		(id, title, pub_date, year, dept_code, program_type, amount_wan, amount_label, summary, url, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`)
	if err != nil {
		return err
	}
	defer stmtGL.Close()
	for _, g := range bundle.Guidelines {
		if _, err := stmtGL.ExecContext(ctx, g.ID, g.Title, g.PubDate, g.Year, g.DeptCode, g.ProgramType, g.AmountWan, g.AmountLabel, g.Summary, g.URL, now); err != nil {
			return err
		}
	}

	stmtBM, err := tx.PrepareContext(ctx, `INSERT OR IGNORE INTO benchmarks
		(grant_id, title, year, end_year, dept_code, dept_name, category, amount_wan, pi, institution, outputs_count)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`)
	if err != nil {
		return err
	}
	defer stmtBM.Close()
	for _, b := range bundle.Benchmarks {
		if _, err := stmtBM.ExecContext(ctx, b.GrantID, b.Title, b.Year, b.EndYear, b.DeptCode, b.DeptName, b.Category, b.AmountWan, b.PI, b.Institution, b.OutputsCount); err != nil {
			return err
		}
	}

	return tx.Commit()
}

func (s *Store) UpsertGuideline(ctx context.Context, g GuidelineItem) (bool, error) {
	var exists int
	_ = s.db.QueryRowContext(ctx, `SELECT COUNT(1) FROM guidelines WHERE id = ?`, g.ID).Scan(&exists)
	_, err := s.db.ExecContext(ctx, `INSERT OR REPLACE INTO guidelines
		(id, title, pub_date, year, dept_code, program_type, amount_wan, amount_label, summary, url, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		g.ID, g.Title, g.PubDate, g.Year, g.DeptCode, g.ProgramType, g.AmountWan, g.AmountLabel, g.Summary, g.URL, time.Now().Unix())
	return exists == 0 && err == nil, err
}

func (s *Store) InsertPaperGrantIfNew(ctx context.Context, g PaperGrant) (bool, error) {
	res, err := s.db.ExecContext(ctx, `INSERT OR IGNORE INTO paper_grants
		(grant_id, year, dept_code, dept_name, category, amount_wan, amount_label, paper_title, paper_doi, pub_date, institutions, authors, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		g.GrantID, g.Year, g.DeptCode, g.DeptName, g.Category, g.AmountWan, g.AmountLabel, g.PaperTitle, g.PaperDOI, g.PubDate, g.Institutions, g.Authors, time.Now().Unix())
	if err != nil {
		return false, err
	}
	aff, _ := res.RowsAffected()
	return aff > 0, nil
}

func (s *Store) RecordSyncResult(ctx context.Context, source, status string, added int, errMsg string) {
	_, _ = s.db.ExecContext(ctx, `UPDATE sync_state
		SET last_sync_unix = ?, last_status = ?, last_added = ?, total_runs = total_runs + 1, last_error = ?
		WHERE source = ?`, time.Now().Unix(), status, added, errMsg, source)
}

type OverviewStats struct {
	Official2026Total int               `json:"official2026Total"`
	PublicCount       int               `json:"publicCount"`
	PaperGrantCount   int               `json:"paperGrantCount"`
	Paper2026Count    int               `json:"paper2026Count"`
	GuidelineCount    int               `json:"guidelineCount"`
	BenchmarkCount    int               `json:"benchmarkCount"`
	TotalRecords      int               `json:"totalRecords"`
	Departments       []DepartmentStat  `json:"departments"`
	SyncStates        []SyncSourceState `json:"syncStates"`
	HotTopics         []HotTopicChip    `json:"hotTopics"`
}

type DepartmentStat struct {
	DepartmentMeta
	PublicCount    int `json:"publicCount"`
	PaperCount     int `json:"paperCount"`
	GuidelineCount int `json:"guidelineCount"`
	BenchmarkCount int `json:"benchmarkCount"`
	TotalCount     int `json:"totalCount"`
}

type HotTopicChip struct {
	Query string `json:"query"`
	Label string `json:"label"`
	Tag   string `json:"tag"`
}

func (s *Store) GetOverview(ctx context.Context) (*OverviewStats, error) {
	ov := &OverviewStats{
		Official2026Total: 69563,
		HotTopics: []HotTopicChip{
			{Query: "大模型", Label: "大模型与多模态推理", Tag: "F 信息 · 飙升"},
			{Query: "智能体", Label: "Agent 智能体协同与安全", Tag: "F 信息 · 2026新风口"},
			{Query: "脑机接口", Label: "脑机接口与神经解码", Tag: "T 交叉 · 专项重仓"},
			{Query: "低空", Label: "低空经济与无人机导航", Tag: "T/F · 指南点名"},
			{Query: "电池", Label: "钠离子/固态电池界面", Tag: "E/B · 面上高发"},
			{Query: "肿瘤", Label: "肿瘤免疫微环境与靶向", Tag: "H 医学 · 刚需大盘"},
			{Query: "供应链", Label: "供应链韧性与数智治理", Tag: "G 管理 · 高公开率"},
			{Query: "遥感", Label: "极地/月球遥感反演", Tag: "D 地球 · 重点集群"},
			{Query: "量子", Label: "量子调控与拓扑超导", Tag: "A 数理 · 原创倾斜"},
			{Query: "催化", Label: "CO2 光电催化转化", Tag: "B 化学 · 持续热门"},
		},
	}

	_ = s.db.QueryRowContext(ctx, `SELECT COUNT(1) FROM public_projects`).Scan(&ov.PublicCount)
	_ = s.db.QueryRowContext(ctx, `SELECT COUNT(1) FROM paper_grants`).Scan(&ov.PaperGrantCount)
	_ = s.db.QueryRowContext(ctx, `SELECT COUNT(1) FROM paper_grants WHERE year >= 2026`).Scan(&ov.Paper2026Count)
	_ = s.db.QueryRowContext(ctx, `SELECT COUNT(1) FROM guidelines`).Scan(&ov.GuidelineCount)
	_ = s.db.QueryRowContext(ctx, `SELECT COUNT(1) FROM benchmarks`).Scan(&ov.BenchmarkCount)
	ov.TotalRecords = ov.PublicCount + ov.PaperGrantCount + ov.GuidelineCount + ov.BenchmarkCount

	countByDept := func(table string) map[string]int {
		m := map[string]int{}
		rows, err := s.db.QueryContext(ctx, "SELECT dept_code, COUNT(1) FROM "+table+" GROUP BY dept_code")
		if err != nil {
			return m
		}
		defer rows.Close()
		for rows.Next() {
			var k string
			var c int
			if rows.Scan(&k, &c) == nil {
				m[k] = c
			}
		}
		return m
	}

	pubMap := countByDept("public_projects")
	pgMap := countByDept("paper_grants")
	glMap := countByDept("guidelines")
	bmMap := countByDept("benchmarks")

	for _, dm := range AllDepartments {
		ds := DepartmentStat{
			DepartmentMeta: dm,
			PublicCount:    pubMap[dm.Code],
			PaperCount:     pgMap[dm.Code],
			GuidelineCount: glMap[dm.Code],
			BenchmarkCount: bmMap[dm.Code],
		}
		ds.TotalCount = ds.PublicCount + ds.PaperCount + ds.GuidelineCount + ds.BenchmarkCount
		ov.Departments = append(ov.Departments, ds)
	}

	rows, err := s.db.QueryContext(ctx, `SELECT source, label, last_sync_unix, last_status, last_added, total_runs, last_error FROM sync_state ORDER BY source`)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var st SyncSourceState
			if rows.Scan(&st.Source, &st.Label, &st.LastSyncUnix, &st.LastStatus, &st.LastAdded, &st.TotalRuns, &st.LastError) == nil {
				ov.SyncStates = append(ov.SyncStates, st)
			}
		}
	}
	return ov, nil
}

type RadarQuery struct {
	Q         string
	Dept      string // all | A..H | T
	Category  string // all | youth | general | key | region | talent | special
	MinAmount float64
	MaxAmount float64
	Year      string // all | 2027 | 2026 | 2025 | history
	Limit     int
}

type DeptShare struct {
	Code            string  `json:"code"`
	Name            string  `json:"name"`
	ShortName       string  `json:"shortName"`
	Hits            int     `json:"hits"`
	SharePct        float64 `json:"sharePct"`
	GeneralBenchmark float64 `json:"generalBenchmark"`
	SampleCodes     []string `json:"sampleCodes"`
}

type RadarAnalytics struct {
	TotalHits           int                `json:"totalHits"`
	PublicHits          int                `json:"publicHits"`
	PaperGrantHits      int                `json:"paperGrantHits"`
	GuidelineHits       int                `json:"guidelineHits"`
	BenchmarkHits       int                `json:"benchmarkHits"`
	MedianAmountWan     float64            `json:"medianAmountWan"`
	MeanAmountWan       float64            `json:"meanAmountWan"`
	PrimaryDeptAdvice   string             `json:"primaryDeptAdvice"`
	CrossDeptAdvice     string             `json:"crossDeptAdvice"`
	DeptDistribution    []DeptShare        `json:"deptDistribution"`
	FundingBuckets      map[string]int     `json:"fundingBuckets"`
	TitlePatterns       []TitlePatternStat `json:"titlePatterns"`
	ExpandedTermsSample []string           `json:"expandedTermsSample,omitempty"`
}

type RadarResponse struct {
	Query          string          `json:"query"`
	Analytics      RadarAnalytics  `json:"analytics"`
	PublicProjects []PublicProject `json:"publicProjects"`
	PaperGrants    []PaperGrant    `json:"paperGrants"`
	Guidelines     []GuidelineItem `json:"guidelines"`
	Benchmarks     []BenchmarkItem `json:"benchmarks"`
}

func matchCategoryFilter(catFilter, rawCat string) bool {
	if catFilter == "" || catFilter == "all" {
		return true
	}
	c := strings.ToLower(rawCat)
	switch catFilter {
	case "youth", "青年C":
		return (strings.Contains(c, "青年") && !strings.Contains(c, "a类") && !strings.Contains(c, "a 类") && !strings.Contains(c, "b类") && !strings.Contains(c, "b 类") && !strings.Contains(c, "杰出") && !strings.Contains(c, "优秀"))
	case "general", "面上":
		return strings.Contains(c, "面上")
	case "key", "重点":
		return strings.Contains(c, "重点") || strings.Contains(c, "重大") || strings.Contains(c, "联合")
	case "region", "地区":
		return strings.Contains(c, "地区")
	case "talent", "人才", "青年A/B":
		return strings.Contains(c, "a类") || strings.Contains(c, "a 类") || strings.Contains(c, "b类") || strings.Contains(c, "b 类") || strings.Contains(c, "杰出") || strings.Contains(c, "优秀") || strings.Contains(c, "群体")
	case "special", "专项指南":
		return strings.Contains(c, "专项") || strings.Contains(c, "指南") || strings.Contains(c, "原创") || strings.Contains(c, "计划")
	}
	return strings.Contains(c, strings.ToLower(catFilter))
}

func matchTermGroups(text string, groups [][]string) bool {
	if len(groups) == 0 {
		return true
	}
	low := strings.ToLower(text)
	for _, g := range groups {
		hit := false
		for _, term := range g {
			if strings.Contains(low, term) {
				hit = true
				break
			}
		}
		if !hit {
			return false
		}
	}
	return true
}

func (s *Store) QueryRadar(ctx context.Context, rq RadarQuery) (*RadarResponse, error) {
	if rq.Limit <= 0 || rq.Limit > 120 {
		rq.Limit = 40
	}
	termGroups := ExpandQueryTerms(rq.Q)

	var expandedFlat []string
	seenTerm := map[string]bool{}
	for _, g := range termGroups {
		for _, t := range g {
			if !seenTerm[t] && len(expandedFlat) < 12 {
				seenTerm[t] = true
				expandedFlat = append(expandedFlat, t)
			}
		}
	}

	deptHits := map[string]int{}
	var amounts []float64
	buckets := map[string]int{
		"youth_30":   0, // <=35万 青年/地区
		"general_50": 0, // 36~99万 面上/培育
		"key_200":    0, // >=100万 重点/专项/人才/重大
	}
	recordAmount := func(w float64) {
		if w <= 0 {
			return
		}
		amounts = append(amounts, w)
		switch {
		case w <= 35:
			buckets["youth_30"]++
		case w < 100:
			buckets["general_50"]++
		default:
			buckets["key_200"]++
		}
	}
	var chineseTitles []string

	// 1. Scan public_projects
	var pubOut []PublicProject
	pubHits := 0
	if rq.Year == "" || rq.Year == "all" || rq.Year == "2026" {
		rows, err := s.db.QueryContext(ctx, `SELECT id, project_title, pi, institution, dept_code, subject_code, category, year, amount_wan, amount_label, is_exact_amount, grant_id, is_masked, source_url FROM public_projects ORDER BY is_exact_amount DESC, amount_wan DESC, id ASC`)
		if err == nil {
			defer rows.Close()
			for rows.Next() {
				var p PublicProject
				var exact, masked int
				if rows.Scan(&p.ID, &p.ProjectTitle, &p.PI, &p.Institution, &p.DeptCode, &p.SubjectCode, &p.Category, &p.Year, &p.AmountWan, &p.AmountLabel, &exact, &p.GrantID, &masked, &p.SourceURL) != nil {
					continue
				}
				p.IsExactAmount = exact == 1
				p.IsMasked = masked == 1
				if rq.Dept != "" && rq.Dept != "all" && p.DeptCode != rq.Dept {
					continue
				}
				if !matchCategoryFilter(rq.Category, p.Category) {
					continue
				}
				if rq.MinAmount > 0 && p.AmountWan < rq.MinAmount {
					continue
				}
				if rq.MaxAmount > 0 && p.AmountWan > rq.MaxAmount {
					continue
				}
				if !matchTermGroups(p.ProjectTitle+" "+p.Institution+" "+p.PI+" "+p.SubjectCode+" "+p.GrantID, termGroups) {
					continue
				}
				pubHits++
				deptHits[p.DeptCode]++
				recordAmount(p.AmountWan)
				chineseTitles = append(chineseTitles, p.ProjectTitle)
				if len(pubOut) < rq.Limit {
					pubOut = append(pubOut, p)
				}
			}
		}
	}

	// 2. Scan paper_grants
	var pgOut []PaperGrant
	pgHits := 0
	if rq.Year == "" || rq.Year == "all" || rq.Year == "2026" || rq.Year == "2025" {
		rows, err := s.db.QueryContext(ctx, `SELECT grant_id, year, dept_code, dept_name, category, amount_wan, amount_label, paper_title, paper_doi, pub_date, institutions, authors FROM paper_grants ORDER BY year DESC, pub_date DESC, grant_id ASC`)
		if err == nil {
			defer rows.Close()
			for rows.Next() {
				var g PaperGrant
				if rows.Scan(&g.GrantID, &g.Year, &g.DeptCode, &g.DeptName, &g.Category, &g.AmountWan, &g.AmountLabel, &g.PaperTitle, &g.PaperDOI, &g.PubDate, &g.Institutions, &g.Authors) != nil {
					continue
				}
				if rq.Year == "2026" && g.Year != 2026 {
					continue
				}
				if rq.Year == "2025" && g.Year != 2025 {
					continue
				}
				if rq.Dept != "" && rq.Dept != "all" && g.DeptCode != rq.Dept {
					continue
				}
				if !matchCategoryFilter(rq.Category, g.Category) {
					continue
				}
				if rq.MinAmount > 0 && g.AmountWan < rq.MinAmount {
					continue
				}
				if rq.MaxAmount > 0 && g.AmountWan > rq.MaxAmount {
					continue
				}
				if !matchTermGroups(g.PaperTitle+" "+g.Institutions+" "+g.Authors+" "+g.GrantID+" "+g.DeptName, termGroups) {
					continue
				}
				pgHits++
				deptHits[g.DeptCode]++
				recordAmount(g.AmountWan)
				if len(pgOut) < rq.Limit {
					pgOut = append(pgOut, g)
				}
			}
		}
	}

	// 3. Scan guidelines
	var glOut []GuidelineItem
	glHits := 0
	if rq.Year == "" || rq.Year == "all" || rq.Year == "2027" || rq.Year == "2026" || rq.Year == "2025" {
		rows, err := s.db.QueryContext(ctx, `SELECT id, title, pub_date, year, dept_code, program_type, amount_wan, amount_label, summary, url FROM guidelines ORDER BY pub_date DESC, id DESC`)
		if err == nil {
			defer rows.Close()
			for rows.Next() {
				var g GuidelineItem
				if rows.Scan(&g.ID, &g.Title, &g.PubDate, &g.Year, &g.DeptCode, &g.ProgramType, &g.AmountWan, &g.AmountLabel, &g.Summary, &g.URL) != nil {
					continue
				}
				if (rq.Year == "2027" && g.Year != 2027) || (rq.Year == "2026" && g.Year != 2026) || (rq.Year == "2025" && g.Year != 2025) {
					continue
				}
				if rq.Dept != "" && rq.Dept != "all" && g.DeptCode != rq.Dept {
					continue
				}
				if rq.Category != "" && rq.Category != "all" && !matchCategoryFilter(rq.Category, g.ProgramType+" 专项指南") {
					continue
				}
				if rq.MinAmount > 0 && g.AmountWan > 0 && g.AmountWan < rq.MinAmount {
					continue
				}
				if rq.MaxAmount > 0 && g.AmountWan > 0 && g.AmountWan > rq.MaxAmount {
					continue
				}
				if !matchTermGroups(g.Title+" "+g.Summary+" "+g.ProgramType, termGroups) {
					continue
				}
				glHits++
				deptHits[g.DeptCode]++
				if g.AmountWan > 0 {
					recordAmount(g.AmountWan)
				}
				if len(glOut) < rq.Limit {
					glOut = append(glOut, g)
				}
			}
		}
	}

	// 4. Scan historical benchmarks
	var bmOut []BenchmarkItem
	bmHits := 0
	if rq.Year == "" || rq.Year == "all" || rq.Year == "history" {
		rows, err := s.db.QueryContext(ctx, `SELECT grant_id, title, year, end_year, dept_code, dept_name, category, amount_wan, pi, institution, outputs_count FROM benchmarks ORDER BY year DESC, amount_wan DESC`)
		if err == nil {
			defer rows.Close()
			for rows.Next() {
				var b BenchmarkItem
				if rows.Scan(&b.GrantID, &b.Title, &b.Year, &b.EndYear, &b.DeptCode, &b.DeptName, &b.Category, &b.AmountWan, &b.PI, &b.Institution, &b.OutputsCount) != nil {
					continue
				}
				if rq.Dept != "" && rq.Dept != "all" && b.DeptCode != rq.Dept {
					continue
				}
				if !matchCategoryFilter(rq.Category, b.Category) {
					continue
				}
				if rq.MinAmount > 0 && b.AmountWan < rq.MinAmount {
					continue
				}
				if rq.MaxAmount > 0 && b.AmountWan > rq.MaxAmount {
					continue
				}
				if !matchTermGroups(b.Title+" "+b.Institution+" "+b.PI+" "+b.GrantID, termGroups) {
					continue
				}
				bmHits++
				deptHits[b.DeptCode]++
				recordAmount(b.AmountWan)
				chineseTitles = append(chineseTitles, b.Title)
				if len(bmOut) < rq.Limit {
					bmOut = append(bmOut, b)
				}
			}
		}
	}

	totalHits := pubHits + pgHits + glHits + bmHits
	var dist []DeptShare
	for code, h := range deptHits {
		if h <= 0 {
			continue
		}
		dm, ok := deptByCode[code]
		if !ok {
			dm = DepartmentMeta{Code: code, Name: "交叉科学部", ShortName: "交叉 T", GeneralAmountWan: 50}
		}
		pct := 0.0
		if totalHits > 0 {
			pct = math.Round(float64(h)/float64(totalHits)*1000) / 10
		}
		codes := dm.SampleCodes
		if len(codes) > 4 {
			codes = codes[:4]
		}
		dist = append(dist, DeptShare{
			Code:             code,
			Name:             dm.Name,
			ShortName:        dm.ShortName,
			Hits:             h,
			SharePct:         pct,
			GeneralBenchmark: dm.GeneralAmountWan,
			SampleCodes:      codes,
		})
	}
	sort.Slice(dist, func(i, j int) bool { return dist[i].Hits > dist[j].Hits })

	var medianWan, meanWan float64
	if len(amounts) > 0 {
		sort.Float64s(amounts)
		medianWan = amounts[len(amounts)/2]
		sum := 0.0
		for _, v := range amounts {
			sum += v
		}
		meanWan = math.Round(sum/float64(len(amounts))*10) / 10
	}

	primaryAdv := "暂未命中特定学部，请放宽筛选词或尝试学科核心概念词。"
	crossAdv := ""
	if len(dist) >= 1 {
		d0 := dist[0]
		primaryAdv = fmt.Sprintf("主报推荐：%s（占比 %.1f%%，面上标准约 %.0f 万 / 青年C 30 万包干）", d0.Name, d0.SharePct, d0.GeneralBenchmark)
	}
	if len(dist) >= 2 {
		d1 := dist[1]
		crossAdv = fmt.Sprintf("交叉备选：%s（占比 %.1f%%，面上标准约 %.0f 万，避开单一热门代码红海）", d1.Name, d1.SharePct, d1.GeneralBenchmark)
	}

	if pubOut == nil {
		pubOut = []PublicProject{}
	}
	if pgOut == nil {
		pgOut = []PaperGrant{}
	}
	if glOut == nil {
		glOut = []GuidelineItem{}
	}
	if bmOut == nil {
		bmOut = []BenchmarkItem{}
	}

	return &RadarResponse{
		Query: rq.Q,
		Analytics: RadarAnalytics{
			TotalHits:           totalHits,
			PublicHits:          pubHits,
			PaperGrantHits:      pgHits,
			GuidelineHits:       glHits,
			BenchmarkHits:       bmHits,
			MedianAmountWan:     medianWan,
			MeanAmountWan:       meanWan,
			PrimaryDeptAdvice:   primaryAdv,
			CrossDeptAdvice:     crossAdv,
			DeptDistribution:    dist,
			FundingBuckets:      buckets,
			TitlePatterns:       AnalyzeTitlePatterns(chineseTitles),
			ExpandedTermsSample: expandedFlat,
		},
		PublicProjects: pubOut,
		PaperGrants:    pgOut,
		Guidelines:     glOut,
		Benchmarks:     bmOut,
	}, nil
}

// FindGrantMatches 查询某个 8 位批准号在三张带批准号表中的已有记录。
func (s *Store) FindGrantMatches(ctx context.Context, grantID string) (pub []PublicProject, pg []PaperGrant, bm []BenchmarkItem) {
	gid := strings.ToUpper(strings.TrimSpace(grantID))
	if gid == "" {
		return
	}
	rows1, err := s.db.QueryContext(ctx, `SELECT id, project_title, pi, institution, dept_code, subject_code, category, year, amount_wan, amount_label, is_exact_amount, grant_id, is_masked, source_url FROM public_projects WHERE UPPER(grant_id) = ?`, gid)
	if err == nil {
		defer rows1.Close()
		for rows1.Next() {
			var p PublicProject
			var ex, mk int
			if rows1.Scan(&p.ID, &p.ProjectTitle, &p.PI, &p.Institution, &p.DeptCode, &p.SubjectCode, &p.Category, &p.Year, &p.AmountWan, &p.AmountLabel, &ex, &p.GrantID, &mk, &p.SourceURL) == nil {
				p.IsExactAmount = ex == 1
				p.IsMasked = mk == 1
				pub = append(pub, p)
			}
		}
	}
	rows2, err := s.db.QueryContext(ctx, `SELECT grant_id, year, dept_code, dept_name, category, amount_wan, amount_label, paper_title, paper_doi, pub_date, institutions, authors FROM paper_grants WHERE UPPER(grant_id) = ?`, gid)
	if err == nil {
		defer rows2.Close()
		for rows2.Next() {
			var g PaperGrant
			if rows2.Scan(&g.GrantID, &g.Year, &g.DeptCode, &g.DeptName, &g.Category, &g.AmountWan, &g.AmountLabel, &g.PaperTitle, &g.PaperDOI, &g.PubDate, &g.Institutions, &g.Authors) == nil {
				pg = append(pg, g)
			}
		}
	}
	rows3, err := s.db.QueryContext(ctx, `SELECT grant_id, title, year, end_year, dept_code, dept_name, category, amount_wan, pi, institution, outputs_count FROM benchmarks WHERE UPPER(grant_id) = ?`, gid)
	if err == nil {
		defer rows3.Close()
		for rows3.Next() {
			var b BenchmarkItem
			if rows3.Scan(&b.GrantID, &b.Title, &b.Year, &b.EndYear, &b.DeptCode, &b.DeptName, &b.Category, &b.AmountWan, &b.PI, &b.Institution, &b.OutputsCount) == nil {
				bm = append(bm, b)
			}
		}
	}
	return
}
