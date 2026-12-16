package main

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync/atomic"
	"time"

	_ "modernc.org/sqlite"
)

type PublicProject struct {
	Relevance     *Relevance `json:"relevance,omitempty"`
	ID            string     `json:"id"`
	ProjectTitle  string     `json:"project_title"`
	PI            string     `json:"pi"`
	Institution   string     `json:"institution"`
	DeptCode      string     `json:"dept_code"`
	SubjectCode   string     `json:"subject_code"`
	Category      string     `json:"category"`
	Year          int        `json:"year"`
	AmountWan     float64    `json:"amount_wan"`
	AmountLabel   string     `json:"amount_label"`
	IsExactAmount bool       `json:"is_exact_amount"`
	GrantID       string     `json:"grant_id"`
	IsMasked      bool       `json:"is_masked"`
	SourceURL     string     `json:"source_url"`
}

type PaperGrant struct {
	Relevance    *Relevance `json:"relevance,omitempty"`
	GrantID      string     `json:"grant_id"`
	Year         int        `json:"year"`
	DeptCode     string     `json:"dept_code"`
	DeptName     string     `json:"dept_name"`
	Category     string     `json:"category"`
	AmountWan    float64    `json:"amount_wan"`
	AmountLabel  string     `json:"amount_label"`
	PaperTitle   string     `json:"paper_title"`
	PaperDOI     string     `json:"paper_doi"`
	PubDate      string     `json:"pub_date"`
	Institutions string     `json:"institutions"`
	Authors      string     `json:"authors"`
}

type GuidelineItem struct {
	Relevance   *Relevance `json:"relevance,omitempty"`
	ID          string     `json:"id"`
	Title       string     `json:"title"`
	PubDate     string     `json:"pub_date"`
	Year        int        `json:"year"`
	DeptCode    string     `json:"dept_code"`
	ProgramType string     `json:"program_type"`
	AmountWan   float64    `json:"amount_wan"`
	AmountLabel string     `json:"amount_label"`
	Summary     string     `json:"summary"`
	URL         string     `json:"url"`
}

type BenchmarkItem struct {
	Relevance    *Relevance `json:"relevance,omitempty"`
	GrantID      string     `json:"grant_id"`
	Title        string     `json:"title"`
	Year         int        `json:"year"`
	EndYear      int        `json:"end_year"`
	DeptCode     string     `json:"dept_code"`
	DeptName     string     `json:"dept_name"`
	Category     string     `json:"category"`
	AmountWan    float64    `json:"amount_wan"`
	PI           string     `json:"pi"`
	Institution  string     `json:"institution"`
	OutputsCount int        `json:"outputs_count"`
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

type indexedPublic struct {
	item       PublicProject
	catLower   string
	searchText string
}

type indexedPaperGrant struct {
	item       PaperGrant
	catLower   string
	searchText string
}

type indexedGuideline struct {
	item       GuidelineItem
	catLower   string
	searchText string
}

type indexedBenchmark struct {
	item       BenchmarkItem
	catLower   string
	searchText string
}

type grantMatches struct {
	pub []PublicProject
	pg  []PaperGrant
	bm  []BenchmarkItem
}

type memSnapshot struct {
	publics    []indexedPublic
	papers     []indexedPaperGrant
	guidelines []indexedGuideline
	benchmarks []indexedBenchmark
	paper2026  int
	deptCounts map[string][4]int // [0]=pub, [1]=pg, [2]=gl, [3]=bm
	byGrantID  map[string]*grantMatches
}

type Store struct {
	db   *sql.DB
	snap atomic.Pointer[memSnapshot]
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
CREATE TABLE IF NOT EXISTS meta_kv (
	key TEXT PRIMARY KEY,
	val TEXT NOT NULL DEFAULT ''
);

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

CREATE TABLE IF NOT EXISTS query_passes (
	query_hash TEXT PRIMARY KEY,
	user_id    TEXT NOT NULL,
	expires_at INTEGER NOT NULL,
	created_at INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_query_passes_exp ON query_passes(expires_at);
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

func (s *Store) QueryPassExpiry(ctx context.Context, queryHash string) (int64, error) {
	var exp int64
	err := s.db.QueryRowContext(ctx, `SELECT expires_at FROM query_passes WHERE query_hash = ?`, queryHash).Scan(&exp)
	if err == sql.ErrNoRows {
		return 0, nil
	}
	return exp, err
}

func (s *Store) SaveQueryPass(ctx context.Context, queryHash, userID string, expiresAt, nowUnix int64) error {
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO query_passes (query_hash, user_id, expires_at, created_at)
		VALUES (?, ?, ?, ?)
		ON CONFLICT(query_hash) DO UPDATE SET expires_at = excluded.expires_at, created_at = excluded.created_at`,
		queryHash, userID, expiresAt, nowUnix)
	// Opportunistically clean expired passes.
	_, _ = s.db.ExecContext(ctx, `DELETE FROM query_passes WHERE expires_at <= ?`, nowUnix-3600)
	return err
}

// SeedFromGzipJSON 按 SHA-256 幂等校验导入内嵌 Gzip 压缩四层真实种子库，并构建内存高速检索快照。
func (s *Store) SeedFromGzipJSON(ctx context.Context, gz []byte) error {
	if len(gz) == 0 {
		return s.ReloadSnapshot(ctx)
	}
	sum := sha256.Sum256(gz)
	hashHex := hex.EncodeToString(sum[:])

	var prevHash string
	_ = s.db.QueryRowContext(ctx, `SELECT val FROM meta_kv WHERE key = 'seed_sha256'`).Scan(&prevHash)
	var pgCount int
	_ = s.db.QueryRowContext(ctx, `SELECT COUNT(1) FROM paper_grants`).Scan(&pgCount)
	if prevHash == hashHex && pgCount > 0 {
		return s.ReloadSnapshot(ctx)
	}

	zr, err := gzip.NewReader(bytes.NewReader(gz))
	if err != nil {
		return fmt.Errorf("gzip reader: %w", err)
	}
	defer zr.Close()

	var bundle SeedBundle
	if err := json.NewDecoder(zr).Decode(&bundle); err != nil {
		return fmt.Errorf("decode gzipped seed: %w", err)
	}
	if err := s.seedBundleTx(ctx, &bundle, hashHex); err != nil {
		return err
	}
	return s.ReloadSnapshot(ctx)
}

// SeedFromJSON 兼容导入未压缩 JSON 种子数据并刷新内存快照。
func (s *Store) SeedFromJSON(ctx context.Context, raw []byte) error {
	if len(raw) == 0 {
		return s.ReloadSnapshot(ctx)
	}
	sum := sha256.Sum256(raw)
	hashHex := "raw:" + hex.EncodeToString(sum[:])

	var bundle SeedBundle
	if err := json.Unmarshal(raw, &bundle); err != nil {
		return fmt.Errorf("unmarshal seed: %w", err)
	}
	if err := s.seedBundleTx(ctx, &bundle, hashHex); err != nil {
		return err
	}
	return s.ReloadSnapshot(ctx)
}

func (s *Store) seedBundleTx(ctx context.Context, bundle *SeedBundle, hashHex string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	now := time.Now().Unix()

	// L1 公开真题无后台动态写入源，全量替换以消除历史版本残余 ID。
	if len(bundle.PublicProjects) > 0 {
		if _, err := tx.ExecContext(ctx, `DELETE FROM public_projects`); err != nil {
			return err
		}
	}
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

	stmtPG, err := tx.PrepareContext(ctx, `INSERT OR REPLACE INTO paper_grants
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

	stmtBM, err := tx.PrepareContext(ctx, `INSERT OR REPLACE INTO benchmarks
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

	if hashHex != "" {
		if _, err := tx.ExecContext(ctx, `INSERT OR REPLACE INTO meta_kv(key, val) VALUES ('seed_sha256', ?)`, hashHex); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// ReloadSnapshot 从 SQLite 构建预归一化的内存只读快照，使 5 万+ 条跨层检索稳定在毫秒级。
func (s *Store) ReloadSnapshot(ctx context.Context) error {
	snap := &memSnapshot{
		deptCounts: make(map[string][4]int, 12),
		byGrantID:  make(map[string]*grantMatches, 48000),
	}
	ensureGrant := func(gid string) *grantMatches {
		m := snap.byGrantID[gid]
		if m == nil {
			m = &grantMatches{}
			snap.byGrantID[gid] = m
		}
		return m
	}

	// 1. public_projects
	rows1, err := s.db.QueryContext(ctx, `SELECT id, project_title, pi, institution, dept_code, subject_code, category, year, amount_wan, amount_label, is_exact_amount, grant_id, is_masked, source_url FROM public_projects ORDER BY is_exact_amount DESC, amount_wan DESC, id ASC`)
	if err != nil {
		return err
	}
	for rows1.Next() {
		var p PublicProject
		var exact, masked int
		if rows1.Scan(&p.ID, &p.ProjectTitle, &p.PI, &p.Institution, &p.DeptCode, &p.SubjectCode, &p.Category, &p.Year, &p.AmountWan, &p.AmountLabel, &exact, &p.GrantID, &masked, &p.SourceURL) != nil {
			continue
		}
		p.IsExactAmount = exact == 1
		p.IsMasked = masked == 1
		snap.publics = append(snap.publics, indexedPublic{
			item:       p,
			catLower:   strings.ToLower(p.Category),
			searchText: strings.ToLower(p.ProjectTitle + " " + p.Institution + " " + p.PI + " " + p.SubjectCode + " " + p.GrantID),
		})
		dc := snap.deptCounts[p.DeptCode]
		dc[0]++
		snap.deptCounts[p.DeptCode] = dc
		if gid := strings.ToUpper(strings.TrimSpace(p.GrantID)); gid != "" {
			gm := ensureGrant(gid)
			gm.pub = append(gm.pub, p)
		}
	}
	rows1.Close()

	// 2. paper_grants
	rows2, err := s.db.QueryContext(ctx, `SELECT grant_id, year, dept_code, dept_name, category, amount_wan, amount_label, paper_title, paper_doi, pub_date, institutions, authors FROM paper_grants ORDER BY year DESC, pub_date DESC, grant_id ASC`)
	if err != nil {
		return err
	}
	for rows2.Next() {
		var g PaperGrant
		if rows2.Scan(&g.GrantID, &g.Year, &g.DeptCode, &g.DeptName, &g.Category, &g.AmountWan, &g.AmountLabel, &g.PaperTitle, &g.PaperDOI, &g.PubDate, &g.Institutions, &g.Authors) != nil {
			continue
		}
		snap.papers = append(snap.papers, indexedPaperGrant{
			item:       g,
			catLower:   strings.ToLower(g.Category),
			searchText: strings.ToLower(g.PaperTitle + " " + g.Institutions + " " + g.Authors + " " + g.GrantID + " " + g.DeptName),
		})
		if g.Year >= 2026 {
			snap.paper2026++
		}
		dc := snap.deptCounts[g.DeptCode]
		dc[1]++
		snap.deptCounts[g.DeptCode] = dc
		if gid := strings.ToUpper(strings.TrimSpace(g.GrantID)); gid != "" {
			gm := ensureGrant(gid)
			gm.pg = append(gm.pg, g)
		}
	}
	rows2.Close()

	// 3. guidelines
	rows3, err := s.db.QueryContext(ctx, `SELECT id, title, pub_date, year, dept_code, program_type, amount_wan, amount_label, summary, url FROM guidelines ORDER BY pub_date DESC, id DESC`)
	if err != nil {
		return err
	}
	for rows3.Next() {
		var g GuidelineItem
		if rows3.Scan(&g.ID, &g.Title, &g.PubDate, &g.Year, &g.DeptCode, &g.ProgramType, &g.AmountWan, &g.AmountLabel, &g.Summary, &g.URL) != nil {
			continue
		}
		snap.guidelines = append(snap.guidelines, indexedGuideline{
			item:       g,
			catLower:   strings.ToLower(g.ProgramType + " 专项指南"),
			searchText: strings.ToLower(g.Title + " " + g.Summary + " " + g.ProgramType),
		})
		dc := snap.deptCounts[g.DeptCode]
		dc[2]++
		snap.deptCounts[g.DeptCode] = dc
	}
	rows3.Close()

	// 4. benchmarks
	rows4, err := s.db.QueryContext(ctx, `SELECT grant_id, title, year, end_year, dept_code, dept_name, category, amount_wan, pi, institution, outputs_count FROM benchmarks ORDER BY year DESC, amount_wan DESC`)
	if err != nil {
		return err
	}
	for rows4.Next() {
		var b BenchmarkItem
		if rows4.Scan(&b.GrantID, &b.Title, &b.Year, &b.EndYear, &b.DeptCode, &b.DeptName, &b.Category, &b.AmountWan, &b.PI, &b.Institution, &b.OutputsCount) != nil {
			continue
		}
		snap.benchmarks = append(snap.benchmarks, indexedBenchmark{
			item:       b,
			catLower:   strings.ToLower(b.Category),
			searchText: strings.ToLower(b.Title + " " + b.Institution + " " + b.PI + " " + b.GrantID),
		})
		dc := snap.deptCounts[b.DeptCode]
		dc[3]++
		snap.deptCounts[b.DeptCode] = dc
		if gid := strings.ToUpper(strings.TrimSpace(b.GrantID)); gid != "" {
			gm := ensureGrant(gid)
			gm.bm = append(gm.bm, b)
		}
	}
	rows4.Close()

	s.snap.Store(snap)
	return nil
}

func (s *Store) currentSnapshot(ctx context.Context) (*memSnapshot, error) {
	if snap := s.snap.Load(); snap != nil {
		return snap, nil
	}
	if err := s.ReloadSnapshot(ctx); err != nil {
		return nil, err
	}
	return s.snap.Load(), nil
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
	snap, err := s.currentSnapshot(ctx)
	if err != nil {
		return nil, err
	}

	ov := &OverviewStats{
		Official2026Total: 69563,
		PublicCount:       len(snap.publics),
		PaperGrantCount:   len(snap.papers),
		Paper2026Count:    snap.paper2026,
		GuidelineCount:    len(snap.guidelines),
		BenchmarkCount:    len(snap.benchmarks),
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
	ov.TotalRecords = ov.PublicCount + ov.PaperGrantCount + ov.GuidelineCount + ov.BenchmarkCount

	for _, dm := range AllDepartments {
		dc := snap.deptCounts[dm.Code]
		ds := DepartmentStat{
			DepartmentMeta: dm,
			PublicCount:    dc[0],
			PaperCount:     dc[1],
			GuidelineCount: dc[2],
			BenchmarkCount: dc[3],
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
	Layer     string // all | l1 | l2 | l3 | l4
	Offset    int
	Limit     int
}

type DeptShare struct {
	Code             string   `json:"code"`
	Name             string   `json:"name"`
	ShortName        string   `json:"shortName"`
	Hits             int      `json:"hits"`
	SharePct         float64  `json:"sharePct"`
	GeneralBenchmark float64  `json:"generalBenchmark"`
	SampleCodes      []string `json:"sampleCodes"`
}

type RadarAnalytics struct {
	TotalHits           int                `json:"totalHits"`
	PublicHits          int                `json:"publicHits"`
	PaperGrantHits      int                `json:"paperGrantHits"`
	PaperDOIs           int                `json:"paperDOIs"`
	MultiGrantDOIs      int                `json:"multiGrantDOIs"`
	GuidelineHits       int                `json:"guidelineHits"`
	BenchmarkHits       int                `json:"benchmarkHits"`
	MedianAmountWan     float64            `json:"medianAmountWan"`
	MeanAmountWan       float64            `json:"meanAmountWan"`
	PrimaryDeptAdvice   string             `json:"primaryDeptAdvice"`
	CrossDeptAdvice     string             `json:"crossDeptAdvice"`
	DeptDistribution    []DeptShare        `json:"deptDistribution"`
	FundingBuckets      map[string]int     `json:"fundingBuckets"`
	TitleSampleCount    int                `json:"titleSampleCount"`
	TitlePatterns       []TitlePatternStat `json:"titlePatterns"`
	ExpandedTermsSample []string           `json:"expandedTermsSample,omitempty"`
}

type RadarResponse struct {
	Query          string          `json:"query"`
	Layer          string          `json:"layer,omitempty"`
	Offset         int             `json:"offset"`
	Limit          int             `json:"limit"`
	Analytics      RadarAnalytics  `json:"analytics"`
	PublicProjects []PublicProject `json:"publicProjects"`
	PaperGrants    []PaperGrant    `json:"paperGrants"`
	Guidelines     []GuidelineItem `json:"guidelines"`
	Benchmarks     []BenchmarkItem `json:"benchmarks"`
}

func matchCategoryLower(catFilter, lowCat string) bool {
	if catFilter == "" || catFilter == "all" {
		return true
	}
	switch catFilter {
	case "youth", "青年C":
		return strings.Contains(lowCat, "青年") && !strings.Contains(lowCat, "a类") && !strings.Contains(lowCat, "a 类") && !strings.Contains(lowCat, "b类") && !strings.Contains(lowCat, "b 类") && !strings.Contains(lowCat, "杰出") && !strings.Contains(lowCat, "优秀")
	case "general", "面上":
		return strings.Contains(lowCat, "面上")
	case "key", "重点":
		return strings.Contains(lowCat, "重点") || strings.Contains(lowCat, "重大") || strings.Contains(lowCat, "联合")
	case "region", "地区":
		return strings.Contains(lowCat, "地区")
	case "talent", "人才", "青年A/B":
		return strings.Contains(lowCat, "a类") || strings.Contains(lowCat, "a 类") || strings.Contains(lowCat, "b类") || strings.Contains(lowCat, "b 类") || strings.Contains(lowCat, "杰出") || strings.Contains(lowCat, "优秀") || strings.Contains(lowCat, "群体")
	case "special", "专项指南":
		return strings.Contains(lowCat, "专项") || strings.Contains(lowCat, "指南") || strings.Contains(lowCat, "原创") || strings.Contains(lowCat, "计划")
	}
	return strings.Contains(lowCat, strings.ToLower(catFilter))
}

func matchLowerTermGroups(lowText string, groups [][]string) bool {
	if len(groups) == 0 {
		return true
	}
	for _, g := range groups {
		hit := false
		for _, term := range g {
			if strings.Contains(lowText, term) {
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
	snap, err := s.currentSnapshot(ctx)
	if err != nil {
		return nil, err
	}
	if rq.Limit <= 0 || rq.Limit > 200 {
		rq.Limit = 40
	}
	if rq.Offset < 0 {
		rq.Offset = 0
	}
	layer := strings.ToLower(strings.TrimSpace(rq.Layer))
	wantAll := layer == "" || layer == "all"
	wantL1 := wantAll || layer == "l1"
	wantL2 := wantAll || layer == "l2"
	wantL3 := wantAll || layer == "l3"
	wantL4 := wantAll || layer == "l4"

	termGroups := ExpandQueryTerms(rq.Q)
	ranker := newTitleRanker(rq.Q, termGroups)

	var expandedFlat []string
	if wantAll {
		seenTerm := map[string]bool{}
		for _, g := range termGroups {
			for _, t := range g {
				if !seenTerm[t] && len(expandedFlat) < 12 {
					seenTerm[t] = true
					expandedFlat = append(expandedFlat, t)
				}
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
		if !wantAll || w <= 0 {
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
	var chineseTitles []titleSample

	// 1. Scan L1 public_projects
	var pubOut rankedHits[PublicProject]
	pubHits := 0
	if wantL1 && (rq.Year == "" || rq.Year == "all" || rq.Year == "2026") {
		for i := range snap.publics {
			rec := &snap.publics[i]
			p := &rec.item
			if rq.Dept != "" && rq.Dept != "all" && p.DeptCode != rq.Dept {
				continue
			}
			if !matchCategoryLower(rq.Category, rec.catLower) {
				continue
			}
			if rq.MinAmount > 0 && p.AmountWan < rq.MinAmount {
				continue
			}
			if rq.MaxAmount > 0 && p.AmountWan > rq.MaxAmount {
				continue
			}
			if !matchLowerTermGroups(rec.searchText, termGroups) {
				continue
			}
			pubHits++
			if wantAll {
				deptHits[p.DeptCode]++
				recordAmount(p.AmountWan)
				if !p.IsMasked {
					chineseTitles = append(chineseTitles, titleSample{p.ProjectTitle, "公开立项 · " + p.Institution})
				}
			}
			row := *p
			row.Relevance = ranker.rank(row.ProjectTitle)
			pubOut.add(row, row.Relevance, rq)
		}
	}

	// 2. Scan L2 paper_grants
	var pgOut rankedHits[PaperGrant]
	pgHits := 0
	paperCounts := make(map[string]int)
	multiGrantDOIs := 0
	if wantL2 && (rq.Year == "" || rq.Year == "all" || rq.Year == "2026" || rq.Year == "2025") {
		for i := range snap.papers {
			rec := &snap.papers[i]
			g := &rec.item
			if rq.Year == "2026" && g.Year != 2026 {
				continue
			}
			if rq.Year == "2025" && g.Year != 2025 {
				continue
			}
			if rq.Dept != "" && rq.Dept != "all" && g.DeptCode != rq.Dept {
				continue
			}
			if !matchCategoryLower(rq.Category, rec.catLower) {
				continue
			}
			if rq.MinAmount > 0 && g.AmountWan < rq.MinAmount {
				continue
			}
			if rq.MaxAmount > 0 && g.AmountWan > rq.MaxAmount {
				continue
			}
			if !matchLowerTermGroups(rec.searchText, termGroups) {
				continue
			}
			pgHits++
			if wantAll {
				if doi := strings.ToLower(strings.TrimSpace(g.PaperDOI)); doi != "" {
					doi = strings.TrimPrefix(strings.TrimPrefix(doi, "https://doi.org/"), "http://doi.org/")
					paperCounts[doi]++
					if paperCounts[doi] == 2 {
						multiGrantDOIs++
					}
				}
				deptHits[g.DeptCode]++
				recordAmount(g.AmountWan)
			}
			row := *g
			row.Relevance = ranker.rank(row.PaperTitle)
			pgOut.add(row, row.Relevance, rq)
		}
	}

	// 3. Scan L3 guidelines
	var glOut rankedHits[GuidelineItem]
	glHits := 0
	if wantL3 && (rq.Year == "" || rq.Year == "all" || rq.Year == "2027" || rq.Year == "2026" || rq.Year == "2025") {
		for i := range snap.guidelines {
			rec := &snap.guidelines[i]
			g := &rec.item
			if (rq.Year == "2027" && g.Year != 2027) || (rq.Year == "2026" && g.Year != 2026) || (rq.Year == "2025" && g.Year != 2025) {
				continue
			}
			if rq.Dept != "" && rq.Dept != "all" && g.DeptCode != rq.Dept {
				continue
			}
			if rq.Category != "" && rq.Category != "all" && !matchCategoryLower(rq.Category, rec.catLower) {
				continue
			}
			if rq.MinAmount > 0 && g.AmountWan > 0 && g.AmountWan < rq.MinAmount {
				continue
			}
			if rq.MaxAmount > 0 && g.AmountWan > 0 && g.AmountWan > rq.MaxAmount {
				continue
			}
			if !matchLowerTermGroups(rec.searchText, termGroups) {
				continue
			}
			glHits++
			if wantAll {
				deptHits[g.DeptCode]++
				if g.AmountWan > 0 {
					recordAmount(g.AmountWan)
				}
			}
			row := *g
			row.Relevance = ranker.rank(row.Title)
			glOut.add(row, row.Relevance, rq)
		}
	}

	// 4. Scan L4 historical benchmarks
	var bmOut rankedHits[BenchmarkItem]
	bmHits := 0
	if wantL4 && (rq.Year == "" || rq.Year == "all" || rq.Year == "history") {
		for i := range snap.benchmarks {
			rec := &snap.benchmarks[i]
			b := &rec.item
			if rq.Dept != "" && rq.Dept != "all" && b.DeptCode != rq.Dept {
				continue
			}
			if !matchCategoryLower(rq.Category, rec.catLower) {
				continue
			}
			if rq.MinAmount > 0 && b.AmountWan < rq.MinAmount {
				continue
			}
			if rq.MaxAmount > 0 && b.AmountWan > rq.MaxAmount {
				continue
			}
			if !matchLowerTermGroups(rec.searchText, termGroups) {
				continue
			}
			bmHits++
			if wantAll {
				deptHits[b.DeptCode]++
				recordAmount(b.AmountWan)
				chineseTitles = append(chineseTitles, titleSample{b.Title, "历年结题 · " + b.GrantID})
			}
			row := *b
			row.Relevance = ranker.rank(row.Title)
			bmOut.add(row, row.Relevance, rq)
		}
	}

	totalHits := pubHits + pgHits + glHits + bmHits
	var dist []DeptShare
	var medianWan, meanWan float64
	primaryAdv := "暂未命中特定学部，请放宽筛选词或尝试学科核心概念词。"
	crossAdv := ""
	var titlePats []TitlePatternStat
	var titleSampleCount int

	if wantAll {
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

		if len(amounts) > 0 {
			sort.Float64s(amounts)
			medianWan = amounts[len(amounts)/2]
			sum := 0.0
			for _, v := range amounts {
				sum += v
			}
			meanWan = math.Round(sum/float64(len(amounts))*10) / 10
		}

		if len(dist) >= 1 {
			d0 := dist[0]
			primaryAdv = fmt.Sprintf("主报推荐：%s（占比 %.1f%%，面上标准约 %.0f 万 / 青年C 30 万包干）", d0.Name, d0.SharePct, d0.GeneralBenchmark)
		}
		if len(dist) >= 2 {
			d1 := dist[1]
			crossAdv = fmt.Sprintf("交叉备选：%s（占比 %.1f%%，面上标准约 %.0f 万，避开单一热门代码红海）", d1.Name, d1.SharePct, d1.GeneralBenchmark)
		}
		titlePats, titleSampleCount = analyzeTitlePatterns(chineseTitles)
	}

	return &RadarResponse{
		Query:  rq.Q,
		Layer:  layer,
		Offset: rq.Offset,
		Limit:  rq.Limit,
		Analytics: RadarAnalytics{
			TotalHits:           totalHits,
			PublicHits:          pubHits,
			PaperGrantHits:      pgHits,
			PaperDOIs:           len(paperCounts),
			MultiGrantDOIs:      multiGrantDOIs,
			GuidelineHits:       glHits,
			BenchmarkHits:       bmHits,
			MedianAmountWan:     medianWan,
			MeanAmountWan:       meanWan,
			PrimaryDeptAdvice:   primaryAdv,
			CrossDeptAdvice:     crossAdv,
			DeptDistribution:    dist,
			FundingBuckets:      buckets,
			TitlePatterns:       titlePats,
			TitleSampleCount:    titleSampleCount,
			ExpandedTermsSample: expandedFlat,
		},
		PublicProjects: pubOut.page(rq),
		PaperGrants:    pgOut.page(rq),
		Guidelines:     glOut.page(rq),
		Benchmarks:     bmOut.page(rq),
	}, nil
}

// FindGrantMatches 通过内存哈希表 O(1) 查询某个 8 位批准号在三张带批准号表中的已有记录。
func (s *Store) FindGrantMatches(ctx context.Context, grantID string) (pub []PublicProject, pg []PaperGrant, bm []BenchmarkItem) {
	gid := strings.ToUpper(strings.TrimSpace(grantID))
	if gid == "" {
		return
	}
	snap, err := s.currentSnapshot(ctx)
	if err != nil || snap == nil {
		return
	}
	if gm := snap.byGrantID[gid]; gm != nil {
		pub = append(pub, gm.pub...)
		pg = append(pg, gm.pg...)
		bm = append(bm, gm.bm...)
	}
	return
}
