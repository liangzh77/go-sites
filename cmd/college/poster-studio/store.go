package main

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	_ "modernc.org/sqlite"
)

const (
	PosterCostCredits   = 10 // 每生成或微调一张海报消耗 10 积分
	TrialGiftCredits    = 20 // 未登录机器首次访问赠送 20 积分
	RegisterGiftCredits = 20 // 邮箱验证首次注册额外赠送 20 积分
)

var (
	ErrNotFound          = errors.New("not found")
	ErrAlreadyTerminated = errors.New("job already terminated")
	ErrCodeCooldown      = errors.New("verification code cooldown active")
	ErrInvalidCode       = errors.New("invalid or expired verification code")
	ErrTooManyActiveJobs = errors.New("too many active jobs for current user")
)

type InsufficientCreditsError struct {
	Required  int
	Available int
}

func (e *InsufficientCreditsError) Error() string {
	return fmt.Sprintf("积分不足：本次生成需要 %d 积分，当前可用 %d 积分", e.Required, e.Available)
}

type DeviceBoundError struct {
	MaskedEmail string
}

func (e *DeviceBoundError) Error() string {
	return fmt.Sprintf("当前设备已绑定账号 %s，每台设备仅限注册或登录一个账号", e.MaskedEmail)
}

type ActorRef struct {
	UserID   string
	DeviceID string
	IsAdmin  bool
}

type PricingInfo struct {
	PosterCostCredits   int `json:"posterCostCredits"`
	TrialGiftCredits    int `json:"trialGiftCredits"`
	RegisterGiftCredits int `json:"registerGiftCredits"`
}

type UserDTO struct {
	ID                  string `json:"id"`
	Email               string `json:"email"`
	MaskedEmail         string `json:"maskedEmail"`
	Credits             int    `json:"credits"`
	FrozenCredits       int    `json:"frozenCredits"`
	TotalSpentCredits   int    `json:"totalSpentCredits"`
	TotalGeneratedCount int    `json:"totalGeneratedCount"`
	BoundDeviceID       string `json:"boundDeviceId,omitempty"`
	RegisterIP          string `json:"registerIp,omitempty"`
	LastLoginIP         string `json:"lastLoginIp,omitempty"`
	LastSeenAtUnix      int64  `json:"lastSeenAtUnix"`
	CreatedAtUnix       int64  `json:"createdAtUnix"`
}

type DeviceDTO struct {
	ID                 string `json:"id"`
	FPHashPrefix       string `json:"fpHashPrefix"`
	FirstIP            string `json:"firstIp"`
	LastIP             string `json:"lastIp"`
	BoundUserID        string `json:"boundUserId,omitempty"`
	BoundUserEmail     string `json:"boundUserEmail,omitempty"`
	AnonCredits        int    `json:"anonCredits"`
	AnonFrozenCredits  int    `json:"anonFrozenCredits"`
	AnonSpentCredits   int    `json:"anonSpentCredits"`
	AnonGeneratedCount int    `json:"anonGeneratedCount"`
	LastSeenAtUnix     int64  `json:"lastSeenAtUnix"`
	CreatedAtUnix      int64  `json:"createdAtUnix"`
}

type LedgerEntry struct {
	ID            int64  `json:"id"`
	UserID        string `json:"userId,omitempty"`
	UserEmail     string `json:"userEmail,omitempty"`
	DeviceID      string `json:"deviceId,omitempty"`
	JobID         string `json:"jobId,omitempty"`
	Kind          string `json:"kind"`
	Delta         int    `json:"delta"`
	BalanceAfter  int    `json:"balanceAfter"`
	Note          string `json:"note"`
	CreatedAtUnix int64  `json:"createdAtUnix"`
}

type ActorProfile struct {
	DeviceID          string        `json:"deviceId"`
	LoggedIn          bool          `json:"loggedIn"`
	IsAdmin           bool          `json:"isAdmin"`
	User              *UserDTO      `json:"user,omitempty"`
	DeviceBoundEmail  string        `json:"deviceBoundEmail,omitempty"`
	Credits           int           `json:"credits"`
	FrozenCredits     int           `json:"frozenCredits"`
	TotalSpentCredits int           `json:"totalSpentCredits"`
	Pricing           PricingInfo   `json:"pricing"`
	RecentLedger      []LedgerEntry `json:"recentLedger"`
}

type ResolveActorInput struct {
	SessionToken     string
	VerifiedDeviceID string
	FPHash           string
	HWHash           string
	IP               string
	UserAgent        string
	IsAdmin          bool
}

type PosterOptions struct {
	Engine      string `json:"engine"`      // "tikzposter" | "beamerposter"
	PaperSize   string `json:"paperSize"`   // "a0" | "a1" | "36x48"
	Orientation string `json:"orientation"` // "landscape" | "portrait"
	Columns     int    `json:"columns"`     // 2 | 3 | 4
	Palette     string `json:"palette"`     // "academic-blue" | "emerald-slate" | "burgundy-warm" | "minimal-mono"
	Language    string `json:"language"`    // "zh" | "en"
	Density     string `json:"density"`     // "balanced" | "visual" | "detailed"
	VenueBadge  string `json:"venueBadge"`  // optional badge text e.g. "NeurIPS 2026"
	ExtraNotes  string `json:"extraNotes"`  // optional user instructions
}

func NormalizePosterOptions(o PosterOptions) PosterOptions {
	switch o.Engine {
	case "tikzposter", "beamerposter":
	default:
		o.Engine = "tikzposter"
	}
	switch o.PaperSize {
	case "a0", "a1", "36x48":
	default:
		o.PaperSize = "a0"
	}
	switch o.Orientation {
	case "landscape", "portrait":
	default:
		o.Orientation = "landscape"
	}
	if o.Columns < 2 || o.Columns > 4 {
		o.Columns = 3
	}
	switch o.Palette {
	case "academic-blue", "emerald-slate", "burgundy-warm", "minimal-mono":
	default:
		o.Palette = "academic-blue"
	}
	switch o.Language {
	case "zh", "en":
	default:
		o.Language = "zh"
	}
	switch o.Density {
	case "balanced", "visual", "detailed":
	default:
		o.Density = "balanced"
	}
	o.VenueBadge = truncateStr(strings.TrimSpace(o.VenueBadge), 80)
	o.ExtraNotes = truncateStr(strings.TrimSpace(o.ExtraNotes), 1200)
	return o
}

type ProjectDTO struct {
	ID            string          `json:"id"`
	Title         string          `json:"title"`
	InputKind     string          `json:"inputKind"` // "arxiv" | "pdf_url" | "upload_pdf" | "upload_archive"
	PaperURL      string          `json:"paperUrl,omitempty"`
	ArxivID       string          `json:"arxivId,omitempty"`
	UploadedName  string          `json:"uploadedName,omitempty"`
	OwnerUserID   string          `json:"ownerUserId,omitempty"`
	OwnerDeviceID string          `json:"ownerDeviceId,omitempty"`
	CreatedAtUnix int64           `json:"createdAtUnix"`
	UpdatedAtUnix int64           `json:"updatedAtUnix"`
	Versions      []VersionDTO    `json:"versions"`
}

type VersionDTO struct {
	JobID          string        `json:"jobId"`
	ProjectID      string        `json:"projectId"`
	VersionNum     int           `json:"versionNum"`
	BaseVersionNum *int          `json:"baseVersionNum,omitempty"`
	ActionType     string        `json:"actionType"` // "create" | "revise"
	Options        PosterOptions `json:"options"`
	UserPrompt     string        `json:"userPrompt"`
	Status         string        `json:"status"`
	Stage          string        `json:"stage"`
	Pct            int           `json:"pct"`
	ErrorMsg       string        `json:"errorMsg,omitempty"`
	PDFURL         string        `json:"pdfUrl,omitempty"`
	PreviewURL     string        `json:"previewUrl,omitempty"`
	SourceZipURL   string        `json:"sourceZipUrl,omitempty"`
	PDFFile        string        `json:"-"`
	PreviewFile    string        `json:"-"`
	SourceZipFile  string        `json:"-"`
	PDFSizeBytes   int64         `json:"pdfSizeBytes,omitempty"`
	PreviewWidth   int           `json:"previewWidth,omitempty"`
	PreviewHeight  int           `json:"previewHeight,omitempty"`
	CreatedAtUnix  int64         `json:"createdAtUnix"`
	StartedAtUnix  int64         `json:"startedAtUnix,omitempty"`
	FinishedAtUnix int64         `json:"finishedAtUnix,omitempty"`
	DurationSec    int64         `json:"durationSec,omitempty"`
}

func computeVersionDurationSec(createdAt, startedAt, finishedAt int64) int64 {
	start := startedAt
	if start <= 0 {
		start = createdAt
	}
	if finishedAt <= 0 || start <= 0 {
		return 0
	}
	d := finishedAt - start
	if d < 1 {
		d = 1
	}
	return d
}

type ActiveJob struct {
	JobID          string        `json:"jobId"`
	ProjectID      string        `json:"projectId"`
	ProjectTitle   string        `json:"projectTitle"`
	VersionNum     int           `json:"versionNum"`
	BaseVersionNum *int          `json:"baseVersionNum,omitempty"`
	ActionType     string        `json:"actionType"`
	Options        PosterOptions `json:"options"`
	Prompt         string        `json:"prompt"`
	Status         string        `json:"status"`
	Stage          string        `json:"stage"`
	Pct            int           `json:"pct"`
	OwnerUserID    string        `json:"ownerUserId,omitempty"`
	OwnerDeviceID  string        `json:"ownerDeviceId,omitempty"`
	CreatedAtUnix  int64         `json:"createdAtUnix"`
	StartedAtUnix  int64         `json:"startedAtUnix,omitempty"`
}

type ClaimedJob struct {
	JobID          string        `json:"jobId"`
	ProjectID      string        `json:"projectId"`
	ProjectTitle   string        `json:"projectTitle"`
	VersionNum     int           `json:"versionNum"`
	BaseVersionNum *int          `json:"baseVersionNum,omitempty"`
	ActionType     string        `json:"actionType"` // "create" | "revise"
	ConvMode       string        `json:"convMode"`   // "new" | "resume"
	BaseConvID     string        `json:"baseConvId,omitempty"`
	BaseGitTag     string        `json:"baseGitTag,omitempty"`
	InputKind      string        `json:"inputKind"`
	PaperURL       string        `json:"paperUrl,omitempty"`
	ArxivID        string        `json:"arxivId,omitempty"`
	InputFileRel   string        `json:"inputFileRel,omitempty"`
	UploadedName   string        `json:"uploadedName,omitempty"`
	Options        PosterOptions `json:"options"`
	UserPrompt     string        `json:"userPrompt"`
	LineageSummary string        `json:"lineageSummary,omitempty"`
}

type CompleteJobInput struct {
	PDFFile       string
	PreviewFile   string
	SourceZipFile string
	PDFSizeBytes  int64
	PreviewWidth  int
	PreviewHeight int
	AgyConvID     string
	GitTag        string
}

type Store struct {
	db              *sql.DB
	dbPath          string
	writeMu         sync.Mutex
	ExternalBilling bool
}

const posterSchemaSQL = `
CREATE TABLE IF NOT EXISTS users (
	id                    TEXT PRIMARY KEY,
	email                 TEXT NOT NULL UNIQUE,
	credits               INTEGER NOT NULL DEFAULT 0,
	frozen_credits        INTEGER NOT NULL DEFAULT 0,
	total_spent_credits   INTEGER NOT NULL DEFAULT 0,
	total_generated_count INTEGER NOT NULL DEFAULT 0,
	bound_device_id       TEXT,
	register_ip           TEXT NOT NULL DEFAULT '',
	last_login_ip         TEXT NOT NULL DEFAULT '',
	last_seen_at          INTEGER NOT NULL,
	created_at            INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS devices (
	id                   TEXT PRIMARY KEY,
	fp_hash              TEXT NOT NULL DEFAULT '',
	first_ip             TEXT NOT NULL DEFAULT '',
	last_ip              TEXT NOT NULL DEFAULT '',
	user_agent           TEXT NOT NULL DEFAULT '',
	bound_user_id        TEXT REFERENCES users(id) ON DELETE SET NULL,
	anon_credits         INTEGER NOT NULL DEFAULT 20,
	anon_frozen_credits  INTEGER NOT NULL DEFAULT 0,
	anon_spent_credits   INTEGER NOT NULL DEFAULT 0,
	anon_generated_count INTEGER NOT NULL DEFAULT 0,
	trial_granted        INTEGER NOT NULL DEFAULT 1,
	last_seen_at         INTEGER NOT NULL,
	created_at           INTEGER NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_ps_devices_fp_ip
	ON devices(fp_hash, last_ip, first_ip);
CREATE INDEX IF NOT EXISTS idx_ps_devices_bound_user
	ON devices(bound_user_id);

CREATE TABLE IF NOT EXISTS user_sessions (
	token_hash TEXT PRIMARY KEY,
	user_id    TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	device_id  TEXT NOT NULL,
	ip         TEXT NOT NULL DEFAULT '',
	expires_at INTEGER NOT NULL,
	created_at INTEGER NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_ps_sessions_user
	ON user_sessions(user_id);

CREATE TABLE IF NOT EXISTS email_verification_codes (
	id         INTEGER PRIMARY KEY AUTOINCREMENT,
	email      TEXT NOT NULL,
	code_hash  TEXT NOT NULL,
	device_id  TEXT NOT NULL DEFAULT '',
	ip         TEXT NOT NULL DEFAULT '',
	attempts   INTEGER NOT NULL DEFAULT 0,
	used       INTEGER NOT NULL DEFAULT 0,
	expires_at INTEGER NOT NULL,
	created_at INTEGER NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_ps_email_codes
	ON email_verification_codes(email, used, expires_at);

CREATE TABLE IF NOT EXISTS credit_ledger (
	id            INTEGER PRIMARY KEY AUTOINCREMENT,
	user_id       TEXT,
	device_id     TEXT,
	job_id        TEXT,
	kind          TEXT NOT NULL,
	delta         INTEGER NOT NULL,
	balance_after INTEGER NOT NULL,
	note          TEXT NOT NULL DEFAULT '',
	created_at    INTEGER NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_ps_ledger_user
	ON credit_ledger(user_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_ps_ledger_device
	ON credit_ledger(device_id, created_at DESC);

CREATE TABLE IF NOT EXISTS projects (
	id              TEXT PRIMARY KEY,
	title           TEXT NOT NULL,
	input_kind      TEXT NOT NULL CHECK (input_kind IN ('arxiv', 'pdf_url', 'upload_pdf', 'upload_archive')),
	paper_url       TEXT NOT NULL DEFAULT '',
	arxiv_id        TEXT NOT NULL DEFAULT '',
	input_file_rel  TEXT NOT NULL DEFAULT '',
	uploaded_name   TEXT NOT NULL DEFAULT '',
	owner_user_id   TEXT,
	owner_device_id TEXT,
	created_at      INTEGER NOT NULL,
	updated_at      INTEGER NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_ps_projects_owner_user
	ON projects(owner_user_id, updated_at DESC);
CREATE INDEX IF NOT EXISTS idx_ps_projects_owner_dev
	ON projects(owner_device_id, updated_at DESC);

CREATE TABLE IF NOT EXISTS project_versions (
	id                  INTEGER PRIMARY KEY AUTOINCREMENT,
	job_id              TEXT NOT NULL UNIQUE,
	project_id          TEXT NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
	version_num         INTEGER NOT NULL,
	base_version_num    INTEGER,
	action_type         TEXT NOT NULL CHECK (action_type IN ('create', 'revise')),
	conv_mode           TEXT NOT NULL CHECK (conv_mode IN ('new', 'resume')),
	base_conv_id        TEXT NOT NULL DEFAULT '',
	agy_conversation_id TEXT NOT NULL DEFAULT '',
	git_tag             TEXT NOT NULL DEFAULT '',
	options_json        TEXT NOT NULL DEFAULT '{}',
	user_prompt         TEXT NOT NULL DEFAULT '',
	lineage_summary     TEXT NOT NULL DEFAULT '',
	pdf_file            TEXT NOT NULL DEFAULT '',
	preview_file        TEXT NOT NULL DEFAULT '',
	source_zip_file     TEXT NOT NULL DEFAULT '',
	pdf_size_bytes      INTEGER NOT NULL DEFAULT 0,
	preview_width       INTEGER NOT NULL DEFAULT 0,
	preview_height      INTEGER NOT NULL DEFAULT 0,
	reserved_credits    INTEGER NOT NULL DEFAULT 10,
	credits_settled     INTEGER NOT NULL DEFAULT 0,
	owner_user_id       TEXT,
	owner_device_id     TEXT,
	status              TEXT NOT NULL CHECK (status IN ('queued', 'running', 'succeeded', 'failed', 'canceled')),
	stage               TEXT NOT NULL DEFAULT '',
	pct                 INTEGER NOT NULL DEFAULT 0,
	error_msg           TEXT NOT NULL DEFAULT '',
	lease_owner         TEXT NOT NULL DEFAULT '',
	lease_expires_at    INTEGER NOT NULL DEFAULT 0,
	requeue_count       INTEGER NOT NULL DEFAULT 0,
	cancel_requested    INTEGER NOT NULL DEFAULT 0,
	created_at          INTEGER NOT NULL,
	started_at          INTEGER NOT NULL DEFAULT 0,
	finished_at         INTEGER NOT NULL DEFAULT 0,
	UNIQUE(project_id, version_num)
);

CREATE INDEX IF NOT EXISTS idx_ps_versions_status
	ON project_versions(status, created_at, id);
`

func OpenStore(path string) (*Store, error) {
	if dir := filepath.Dir(path); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, fmt.Errorf("create db dir: %w", err)
		}
	}
	dsn := "file:" + filepath.ToSlash(path) +
		"?_pragma=journal_mode(WAL)" +
		"&_pragma=busy_timeout(5000)" +
		"&_pragma=synchronous(NORMAL)" +
		"&_pragma=foreign_keys(1)"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(6)
	db.SetMaxIdleConns(3)
	db.SetConnMaxLifetime(time.Hour)
	if _, err := db.Exec(posterSchemaSQL); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("init schema: %w", err)
	}
	// Backwards-compatible migration for coarse cross-browser hardware hash & legacy user backup columns
	_, _ = db.Exec(`ALTER TABLE devices ADD COLUMN hw_hash TEXT NOT NULL DEFAULT ''`)
	_, _ = db.Exec(`ALTER TABLE projects ADD COLUMN legacy_owner_user_id TEXT NOT NULL DEFAULT ''`)
	_, _ = db.Exec(`ALTER TABLE project_versions ADD COLUMN legacy_owner_user_id TEXT NOT NULL DEFAULT ''`)
	_, _ = db.Exec(`CREATE INDEX IF NOT EXISTS idx_ps_devices_fp ON devices(fp_hash)`)
	_, _ = db.Exec(`CREATE INDEX IF NOT EXISTS idx_ps_devices_hw_ip ON devices(hw_hash, last_ip)`)
	return &Store{db: db, dbPath: path}, nil
}

// ClaimLegacyDeviceProjects attaches unclaimed anonymous projects created on a legacy ps_did
// device to the newly logged-in unified user_id. Idempotent.
func (s *Store) ClaimLegacyDeviceProjects(ctx context.Context, legacyDeviceID, unifiedUserID string) (int, error) {
	legacyDeviceID = strings.TrimSpace(legacyDeviceID)
	unifiedUserID = strings.TrimSpace(unifiedUserID)
	if legacyDeviceID == "" || unifiedUserID == "" {
		return 0, nil
	}
	s.writeMu.Lock()
	defer s.writeMu.Unlock()

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	res, err := tx.ExecContext(ctx, `
		UPDATE projects
		SET owner_user_id = ?
		WHERE owner_device_id = ? AND (owner_user_id IS NULL OR owner_user_id = '')`,
		unifiedUserID, legacyDeviceID)
	if err != nil {
		return 0, err
	}
	n, _ := res.RowsAffected()
	if _, err := tx.ExecContext(ctx, `
		UPDATE project_versions
		SET owner_user_id = ?
		WHERE owner_device_id = ? AND (owner_user_id IS NULL OR owner_user_id = '')`,
		unifiedUserID, legacyDeviceID); err != nil {
		return 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return int(n), nil
}

func (s *Store) CountActiveJobsForActor(ctx context.Context, actor ActorRef) int {
	if actor.IsAdmin {
		return 0
	}
	var cnt int
	if actor.UserID != "" {
		_ = s.db.QueryRowContext(ctx, `
			SELECT COUNT(*) FROM project_versions
			WHERE owner_user_id = ? AND status IN ('queued', 'running')`, actor.UserID).Scan(&cnt)
	}
	return cnt
}

func (s *Store) CanReviseProject(ctx context.Context, projectID string, actor ActorRef) bool {
	var owUser, owDev sql.NullString
	if err := s.db.QueryRowContext(ctx, `SELECT owner_user_id, owner_device_id FROM projects WHERE id = ?`, projectID).Scan(&owUser, &owDev); err != nil {
		return false
	}
	return ActorOwnsJob(actor, owUser.String, owDev.String)
}

func (s *Store) Close() error {
	if s == nil || s.db == nil {
		return nil
	}
	return s.db.Close()
}

func (s *Store) DB() *sql.DB { return s.db }

func HashToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

func MaskEmail(email string) string {
	at := strings.IndexByte(email, '@')
	if at <= 0 {
		return email
	}
	local := email[:at]
	domain := email[at:]
	if len(local) <= 2 {
		return local[:1] + "***" + domain
	}
	return local[:1] + "***" + local[len(local)-1:] + domain
}

func DefaultPricing() PricingInfo {
	return PricingInfo{
		PosterCostCredits:   PosterCostCredits,
		TrialGiftCredits:    TrialGiftCredits,
		RegisterGiftCredits: RegisterGiftCredits,
	}
}

func newID(prefix string) string {
	var b [8]byte
	_, _ = rand.Read(b[:])
	return prefix + "_" + hex.EncodeToString(b[:])
}

func sanitizeFPHash(fp string) string {
	fp = strings.ToLower(strings.TrimSpace(fp))
	if len(fp) > 128 {
		fp = fp[:128]
	}
	for i := 0; i < len(fp); i++ {
		c := fp[i]
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f')) {
			return ""
		}
	}
	return fp
}

func truncateStr(str string, maxRunes int) string {
	r := []rune(str)
	if len(r) <= maxRunes {
		return str
	}
	return string(r[:maxRunes])
}

func nullIfEmpty(v string) any {
	if strings.TrimSpace(v) == "" {
		return nil
	}
	return v
}

// ── Actor Resolution, 1-Device-1-Account Lock & Email OTP ─────────────────────

func (s *Store) GetDeviceBoundEmail(ctx context.Context, deviceID string) (string, error) {
	if strings.TrimSpace(deviceID) == "" {
		return "", nil
	}
	var email string
	err := s.db.QueryRowContext(ctx, `
		SELECT u.email
		FROM devices d
		JOIN users u ON u.id = d.bound_user_id
		WHERE d.id = ?`, deviceID).Scan(&email)
	if err == sql.ErrNoRows {
		return "", nil
	}
	return strings.ToLower(strings.TrimSpace(email)), err
}

func (s *Store) ResolveOrCreateActor(ctx context.Context, in ResolveActorInput) (*ActorProfile, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()

	now := time.Now().Unix()
	fp := sanitizeFPHash(in.FPHash)
	hw := sanitizeFPHash(in.HWHash)
	ip := strings.TrimSpace(in.IP)
	ua := truncateStr(strings.TrimSpace(in.UserAgent), 240)
	isHeadless := strings.Contains(ua, "HeadlessChrome") || strings.Contains(ua, "Playwright") || strings.Contains(ua, "Puppeteer")

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	var sessUser *UserDTO
	var sessDeviceID string
	if tok := strings.TrimSpace(in.SessionToken); tok != "" {
		th := HashToken(tok)
		var u UserDTO
		var boundDev sql.NullString
		var exp int64
		err := tx.QueryRowContext(ctx, `
			SELECT u.id, u.email, u.credits, u.frozen_credits, u.total_spent_credits,
			       u.total_generated_count, u.bound_device_id,
			       u.register_ip, u.last_login_ip, u.last_seen_at, u.created_at,
			       s.device_id, s.expires_at
			FROM user_sessions s
			JOIN users u ON u.id = s.user_id
			WHERE s.token_hash = ?`, th).Scan(
			&u.ID, &u.Email, &u.Credits, &u.FrozenCredits, &u.TotalSpentCredits,
			&u.TotalGeneratedCount, &boundDev,
			&u.RegisterIP, &u.LastLoginIP, &u.LastSeenAtUnix, &u.CreatedAtUnix,
			&sessDeviceID, &exp,
		)
		if err == nil && exp > now {
			u.BoundDeviceID = boundDev.String
			u.MaskedEmail = MaskEmail(u.Email)
			sessUser = &u
		} else if err == nil && exp <= now {
			_, _ = tx.ExecContext(ctx, `DELETE FROM user_sessions WHERE token_hash = ?`, th)
		}
	}

	var devID string
	var devBoundUser sql.NullString
	var anonCredits, anonFrozen, anonSpent int
	var existingFP, existingHW string

	tryLoadDevice := func(candidateID string) bool {
		if candidateID == "" {
			return false
		}
		err := tx.QueryRowContext(ctx, `
			SELECT id, fp_hash, COALESCE(hw_hash, ''), bound_user_id, anon_credits, anon_frozen_credits, anon_spent_credits
			FROM devices WHERE id = ?`, candidateID).
			Scan(&devID, &existingFP, &existingHW, &devBoundUser, &anonCredits, &anonFrozen, &anonSpent)
		return err == nil
	}

	// Layer 1: Signed Cookie / localStorage / IndexedDB cryptographic device token (VPN-immune)
	found := tryLoadDevice(strings.TrimSpace(in.VerifiedDeviceID))
	// Layer 2: Logged-in user session's bound device (VPN-immune)
	if !found && sessUser != nil && sessUser.BoundDeviceID != "" {
		found = tryLoadDevice(sessUser.BoundDeviceID)
	}
	if !found && sessDeviceID != "" {
		found = tryLoadDevice(sessDeviceID)
	}
	// Layer 3: High-entropy cross-browser OS+hardware+font fingerprint (VPN-immune: matches even when IP changes)
	if !found && len(fp) >= 32 {
		var matchedID string
		err := tx.QueryRowContext(ctx, `
			SELECT id FROM devices
			WHERE fp_hash = ?
			ORDER BY CASE WHEN bound_user_id IS NOT NULL THEN 0 ELSE 1 END, created_at ASC
			LIMIT 1`, fp).Scan(&matchedID)
		if err == nil && matchedID != "" {
			found = tryLoadDevice(matchedID)
		}
	}
	// Layer 4: Coarse cross-browser hardware signature + same IP fallback (handles Dock resize + storage clear)
	if !found && len(hw) >= 32 && ip != "" {
		var matchedID string
		err := tx.QueryRowContext(ctx, `
			SELECT id FROM devices
			WHERE hw_hash = ? AND (last_ip = ? OR first_ip = ?)
			ORDER BY CASE WHEN bound_user_id IS NOT NULL THEN 0 ELSE 1 END, created_at ASC
			LIMIT 1`, hw, ip, ip).Scan(&matchedID)
		if err == nil && matchedID != "" {
			found = tryLoadDevice(matchedID)
		}
	}
	// Layer 5: Automated headless browsers from an IP that already has a device reuse it instead of minting duplicates
	if !found && isHeadless && ip != "" {
		var matchedID string
		err := tx.QueryRowContext(ctx, `
			SELECT id FROM devices
			WHERE last_ip = ? OR first_ip = ?
			ORDER BY CASE WHEN bound_user_id IS NOT NULL THEN 0 ELSE 1 END, created_at ASC
			LIMIT 1`, ip, ip).Scan(&matchedID)
		if err == nil && matchedID != "" {
			found = tryLoadDevice(matchedID)
		}
	}

	if !found {
		devID = newID("dev")
		anonCredits = TrialGiftCredits
		_, err := tx.ExecContext(ctx, `
			INSERT INTO devices (
				id, fp_hash, hw_hash, first_ip, last_ip, user_agent,
				anon_credits, anon_frozen_credits, anon_spent_credits,
				trial_granted, last_seen_at, created_at
			) VALUES (?, ?, ?, ?, ?, ?, ?, 0, 0, 1, ?, ?)`,
			devID, fp, hw, ip, ip, ua, TrialGiftCredits, now, now,
		)
		if err != nil {
			return nil, fmt.Errorf("insert device: %w", err)
		}
		_, err = tx.ExecContext(ctx, `
			INSERT INTO credit_ledger (user_id, device_id, kind, delta, balance_after, note, created_at)
			VALUES (NULL, ?, 'trial_gift', ?, ?, ?, ?)`,
			devID, TrialGiftCredits, TrialGiftCredits, fmt.Sprintf("新访客设备首次访问赠送 %d 体验积分", TrialGiftCredits), now,
		)
		if err != nil {
			return nil, fmt.Errorf("insert trial ledger: %w", err)
		}
	} else {
		// Do not overwrite a real browser's fingerprint/UA when an automated headless check reuses the row
		newFP := existingFP
		if fp != "" && (!isHeadless || existingFP == "") {
			newFP = fp
		}
		newHW := existingHW
		if hw != "" && (!isHeadless || existingHW == "") {
			newHW = hw
		}
		updateUA := ua
		if isHeadless && existingFP != "" {
			updateUA = ""
		}
		_, _ = tx.ExecContext(ctx, `
			UPDATE devices
			SET fp_hash = ?,
			    hw_hash = ?,
			    last_ip = CASE WHEN ? != '' THEN ? ELSE last_ip END,
			    user_agent = CASE WHEN ? != '' THEN ? ELSE user_agent END,
			    last_seen_at = ?
			WHERE id = ?`,
			newFP, newHW, ip, ip, updateUA, updateUA, now, devID,
		)
	}

	// Enforce 1-device-1-account invariant on active sessions
	if sessUser != nil && devBoundUser.Valid && devBoundUser.String != "" && devBoundUser.String != sessUser.ID {
		if tok := strings.TrimSpace(in.SessionToken); tok != "" {
			_, _ = tx.ExecContext(ctx, `DELETE FROM user_sessions WHERE token_hash = ?`, HashToken(tok))
		}
		sessUser = nil
	}
	if sessUser != nil {
		_, _ = tx.ExecContext(ctx, `UPDATE users SET last_seen_at = ? WHERE id = ?`, now, sessUser.ID)
	}

	var boundEmailMasked string
	if devBoundUser.Valid && devBoundUser.String != "" {
		var bEmail string
		if err := tx.QueryRowContext(ctx, `SELECT email FROM users WHERE id = ?`, devBoundUser.String).Scan(&bEmail); err == nil && bEmail != "" {
			boundEmailMasked = MaskEmail(bEmail)
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	prof := &ActorProfile{
		DeviceID:         devID,
		LoggedIn:         sessUser != nil,
		IsAdmin:          in.IsAdmin,
		User:             sessUser,
		DeviceBoundEmail: boundEmailMasked,
		Pricing:          DefaultPricing(),
	}
	if sessUser != nil {
		prof.Credits = sessUser.Credits
		prof.FrozenCredits = sessUser.FrozenCredits
		prof.TotalSpentCredits = sessUser.TotalSpentCredits
		prof.RecentLedger, _ = s.ListActorLedger(ctx, sessUser.ID, devID, 20)
	} else {
		prof.Credits = anonCredits
		prof.FrozenCredits = anonFrozen
		prof.TotalSpentCredits = anonSpent
		prof.RecentLedger, _ = s.ListActorLedger(ctx, "", devID, 20)
	}
	return prof, nil
}

func (s *Store) ListActorLedger(ctx context.Context, userID, deviceID string, limit int) ([]LedgerEntry, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	var rows *sql.Rows
	var err error
	if userID != "" {
		rows, err = s.db.QueryContext(ctx, `
			SELECT id, COALESCE(user_id, ''), COALESCE(device_id, ''), COALESCE(job_id, ''),
			       kind, delta, balance_after, note, created_at
			FROM credit_ledger
			WHERE user_id = ?
			ORDER BY id DESC LIMIT ?`, userID, limit)
	} else {
		rows, err = s.db.QueryContext(ctx, `
			SELECT id, COALESCE(user_id, ''), COALESCE(device_id, ''), COALESCE(job_id, ''),
			       kind, delta, balance_after, note, created_at
			FROM credit_ledger
			WHERE device_id = ? AND user_id IS NULL
			ORDER BY id DESC LIMIT ?`, deviceID, limit)
	}
	if err != nil {
		return []LedgerEntry{}, err
	}
	defer rows.Close()

	out := []LedgerEntry{}
	for rows.Next() {
		var e LedgerEntry
		if err := rows.Scan(&e.ID, &e.UserID, &e.DeviceID, &e.JobID, &e.Kind, &e.Delta, &e.BalanceAfter, &e.Note, &e.CreatedAtUnix); err != nil {
			return out, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

func (s *Store) PrepareEmailCode(ctx context.Context, deviceID, email, rawCode, ip string) (isNewUser bool, err error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()

	now := time.Now().Unix()
	normEmail := strings.ToLower(strings.TrimSpace(email))

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	defer tx.Rollback()

	// 1. Check if this device is already bound to a different account
	var boundUID sql.NullString
	err = tx.QueryRowContext(ctx, `SELECT bound_user_id FROM devices WHERE id = ?`, deviceID).Scan(&boundUID)
	if err != nil && err != sql.ErrNoRows {
		return false, err
	}
	if boundUID.Valid && boundUID.String != "" {
		var boundEmail string
		if err := tx.QueryRowContext(ctx, `SELECT email FROM users WHERE id = ?`, boundUID.String).Scan(&boundEmail); err == nil && boundEmail != "" {
			if !strings.EqualFold(boundEmail, normEmail) {
				return false, &DeviceBoundError{MaskedEmail: MaskEmail(boundEmail)}
			}
		}
	}

	// 2. Check if email already exists (and if that existing user is bound to another device that already locked differently)
	var existingUID string
	var existingBoundDev sql.NullString
	err = tx.QueryRowContext(ctx, `SELECT id, bound_device_id FROM users WHERE email = ?`, normEmail).Scan(&existingUID, &existingBoundDev)
	if err == sql.ErrNoRows {
		isNewUser = true
	} else if err != nil {
		return false, err
	}

	// 3. Cooldown & IP rate limit: 1 pending send per 55s per email/device, max 12 per hour per IP
	var recent int
	_ = tx.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM email_verification_codes
		WHERE used = 0
		  AND (email = ? OR (device_id != '' AND device_id = ?))
		  AND created_at > ?`, normEmail, deviceID, now-55).Scan(&recent)
	if recent > 0 {
		return false, ErrCodeCooldown
	}
	if ip != "" {
		var ipHourCount int
		_ = tx.QueryRowContext(ctx, `
			SELECT COUNT(*) FROM email_verification_codes
			WHERE ip = ? AND created_at > ?`, ip, now-3600).Scan(&ipHourCount)
		if ipHourCount >= 12 {
			return false, ErrCodeCooldown
		}
	}

	_, err = tx.ExecContext(ctx, `
		INSERT INTO email_verification_codes (email, code_hash, device_id, ip, attempts, used, expires_at, created_at)
		VALUES (?, ?, ?, ?, 0, 0, ?, ?)`,
		normEmail, HashToken(rawCode), deviceID, ip, now+600, now,
	)
	if err != nil {
		return false, err
	}
	return isNewUser, tx.Commit()
}

func (s *Store) InvalidateUnusedEmailCodes(ctx context.Context, email string) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	_, _ = s.db.ExecContext(ctx, `UPDATE email_verification_codes SET used = 1 WHERE email = ? AND used = 0`, strings.ToLower(strings.TrimSpace(email)))
}

func (s *Store) VerifyEmailCodeAndLogin(ctx context.Context, deviceID, email, rawCode, rawSessionToken, ip string) (*UserDTO, int, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()

	now := time.Now().Unix()
	normEmail := strings.ToLower(strings.TrimSpace(email))
	wantHash := HashToken(strings.TrimSpace(rawCode))

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, 0, err
	}
	defer tx.Rollback()

	var boundUID sql.NullString
	var anonCredits, anonFrozen, anonSpent, anonCount int
	err = tx.QueryRowContext(ctx, `
		SELECT bound_user_id, anon_credits, anon_frozen_credits, anon_spent_credits, anon_generated_count
		FROM devices WHERE id = ?`, deviceID).
		Scan(&boundUID, &anonCredits, &anonFrozen, &anonSpent, &anonCount)
	if err != nil {
		return nil, 0, fmt.Errorf("device lookup: %w", err)
	}
	if boundUID.Valid && boundUID.String != "" {
		var boundEmail string
		if err := tx.QueryRowContext(ctx, `SELECT email FROM users WHERE id = ?`, boundUID.String).Scan(&boundEmail); err == nil && boundEmail != "" {
			if !strings.EqualFold(boundEmail, normEmail) {
				return nil, 0, &DeviceBoundError{MaskedEmail: MaskEmail(boundEmail)}
			}
		}
	}

	var codeID int64
	var storedHash string
	var attempts int
	var expiresAt int64
	err = tx.QueryRowContext(ctx, `
		SELECT id, code_hash, attempts, expires_at
		FROM email_verification_codes
		WHERE email = ? AND used = 0
		ORDER BY id DESC LIMIT 1`, normEmail).
		Scan(&codeID, &storedHash, &attempts, &expiresAt)
	if err == sql.ErrNoRows || expiresAt < now || attempts >= 5 {
		return nil, 0, ErrInvalidCode
	}
	if err != nil {
		return nil, 0, err
	}
	if storedHash != wantHash {
		_, _ = tx.ExecContext(ctx, `UPDATE email_verification_codes SET attempts = attempts + 1 WHERE id = ?`, codeID)
		_ = tx.Commit()
		return nil, 0, ErrInvalidCode
	}

	if _, err := tx.ExecContext(ctx, `UPDATE email_verification_codes SET used = 1 WHERE id = ?`, codeID); err != nil {
		return nil, 0, err
	}

	var user UserDTO
	var bonusGranted int
	var existingBoundDev sql.NullString
	err = tx.QueryRowContext(ctx, `
		SELECT id, email, credits, frozen_credits, total_spent_credits,
		       total_generated_count, bound_device_id,
		       register_ip, last_login_ip, last_seen_at, created_at
		FROM users WHERE email = ?`, normEmail).
		Scan(&user.ID, &user.Email, &user.Credits, &user.FrozenCredits, &user.TotalSpentCredits,
			&user.TotalGeneratedCount, &existingBoundDev,
			&user.RegisterIP, &user.LastLoginIP, &user.LastSeenAtUnix, &user.CreatedAtUnix)

	if err == sql.ErrNoRows {
		if boundUID.Valid && boundUID.String != "" {
			return nil, 0, &DeviceBoundError{MaskedEmail: "已注册账号"}
		}
		user = UserDTO{
			ID:                  newID("usr"),
			Email:               normEmail,
			MaskedEmail:         MaskEmail(normEmail),
			Credits:             anonCredits + RegisterGiftCredits,
			FrozenCredits:       anonFrozen,
			TotalSpentCredits:   anonSpent,
			TotalGeneratedCount: anonCount,
			BoundDeviceID:       deviceID,
			RegisterIP:          ip,
			LastLoginIP:         ip,
			LastSeenAtUnix:      now,
			CreatedAtUnix:       now,
		}
		bonusGranted = RegisterGiftCredits

		_, err = tx.ExecContext(ctx, `
			INSERT INTO users (
				id, email, credits, frozen_credits, total_spent_credits,
				total_generated_count, bound_device_id,
				register_ip, last_login_ip, last_seen_at, created_at
			) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			user.ID, user.Email, user.Credits, user.FrozenCredits, user.TotalSpentCredits,
			user.TotalGeneratedCount, deviceID,
			ip, ip, now, now,
		)
		if err != nil {
			return nil, 0, fmt.Errorf("insert user: %w", err)
		}

		_, err = tx.ExecContext(ctx, `
			UPDATE devices
			SET bound_user_id = ?, anon_credits = 0, anon_frozen_credits = 0, last_seen_at = ?
			WHERE id = ?`, user.ID, now, deviceID)
		if err != nil {
			return nil, 0, err
		}

		_, _ = tx.ExecContext(ctx, `UPDATE projects SET owner_user_id = ? WHERE owner_device_id = ? AND owner_user_id IS NULL`, user.ID, deviceID)
		_, _ = tx.ExecContext(ctx, `UPDATE project_versions SET owner_user_id = ? WHERE owner_device_id = ? AND owner_user_id IS NULL`, user.ID, deviceID)

		if anonCredits > 0 {
			_, _ = tx.ExecContext(ctx, `
				INSERT INTO credit_ledger (user_id, device_id, kind, delta, balance_after, note, created_at)
				VALUES (?, ?, 'transfer_from_device', ?, ?, '继承本机剩余体验积分', ?)`,
				user.ID, deviceID, anonCredits, anonCredits, now)
		}
		_, err = tx.ExecContext(ctx, `
			INSERT INTO credit_ledger (user_id, device_id, kind, delta, balance_after, note, created_at)
			VALUES (?, ?, 'register_gift', ?, ?, ?, ?)`,
			user.ID, deviceID, RegisterGiftCredits, user.Credits, fmt.Sprintf("邮箱验证注册赠送 %d 积分", RegisterGiftCredits), now)
		if err != nil {
			return nil, 0, err
		}
	} else if err != nil {
		return nil, 0, err
	} else {
		user.BoundDeviceID = existingBoundDev.String
		user.MaskedEmail = MaskEmail(user.Email)

		if !boundUID.Valid || boundUID.String == "" {
			if anonFrozen > 0 {
				user.FrozenCredits += anonFrozen
				_, _ = tx.ExecContext(ctx, `UPDATE users SET frozen_credits = frozen_credits + ? WHERE id = ?`, anonFrozen, user.ID)
			}
			_, _ = tx.ExecContext(ctx, `
				UPDATE devices
				SET bound_user_id = ?, anon_credits = 0, anon_frozen_credits = 0, last_seen_at = ?
				WHERE id = ?`, user.ID, now, deviceID)
			if user.BoundDeviceID == "" {
				user.BoundDeviceID = deviceID
				_, _ = tx.ExecContext(ctx, `UPDATE users SET bound_device_id = ? WHERE id = ?`, deviceID, user.ID)
			}
			_, _ = tx.ExecContext(ctx, `UPDATE projects SET owner_user_id = ? WHERE owner_device_id = ? AND owner_user_id IS NULL`, user.ID, deviceID)
			_, _ = tx.ExecContext(ctx, `UPDATE project_versions SET owner_user_id = ? WHERE owner_device_id = ? AND owner_user_id IS NULL`, user.ID, deviceID)
		}
		_, _ = tx.ExecContext(ctx, `UPDATE users SET last_login_ip = ?, last_seen_at = ? WHERE id = ?`, ip, now, user.ID)
	}

	_, err = tx.ExecContext(ctx, `
		INSERT INTO user_sessions (token_hash, user_id, device_id, ip, expires_at, created_at)
		VALUES (?, ?, ?, ?, ?, ?)`,
		HashToken(rawSessionToken), user.ID, deviceID, ip, now+30*86400, now,
	)
	if err != nil {
		return nil, 0, err
	}
	if err := tx.Commit(); err != nil {
		return nil, 0, err
	}
	return &user, bonusGranted, nil
}

func (s *Store) LogoutSession(ctx context.Context, rawSessionToken string) error {
	if strings.TrimSpace(rawSessionToken) == "" {
		return nil
	}
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	_, err := s.db.ExecContext(ctx, `DELETE FROM user_sessions WHERE token_hash = ?`, HashToken(rawSessionToken))
	return err
}

// ── Credit Hold / Settle / Refund Helpers ─────────────────────────────────────

func holdCreditsTx(ctx context.Context, tx *sql.Tx, ownerUserID, ownerDeviceID, jobID string, reserve int, note string, now int64) error {
	if reserve <= 0 {
		return nil
	}
	if ownerUserID != "" {
		var cur int
		if err := tx.QueryRowContext(ctx, `SELECT credits FROM users WHERE id = ?`, ownerUserID).Scan(&cur); err != nil {
			return err
		}
		if cur < reserve {
			return &InsufficientCreditsError{Required: reserve, Available: cur}
		}
		after := cur - reserve
		if _, err := tx.ExecContext(ctx, `UPDATE users SET credits = ?, frozen_credits = frozen_credits + ? WHERE id = ?`, after, reserve, ownerUserID); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, `
			INSERT INTO credit_ledger (user_id, device_id, job_id, kind, delta, balance_after, note, created_at)
			VALUES (?, ?, ?, 'job_hold', ?, ?, ?, ?)`,
			ownerUserID, nullIfEmpty(ownerDeviceID), jobID, -reserve, after, note, now)
		return err
	}
	var cur int
	if err := tx.QueryRowContext(ctx, `SELECT anon_credits FROM devices WHERE id = ?`, ownerDeviceID).Scan(&cur); err != nil {
		return err
	}
	if cur < reserve {
		return &InsufficientCreditsError{Required: reserve, Available: cur}
	}
	after := cur - reserve
	if _, err := tx.ExecContext(ctx, `UPDATE devices SET anon_credits = ?, anon_frozen_credits = anon_frozen_credits + ? WHERE id = ?`, after, reserve, ownerDeviceID); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, `
		INSERT INTO credit_ledger (user_id, device_id, job_id, kind, delta, balance_after, note, created_at)
		VALUES (NULL, ?, ?, 'job_hold', ?, ?, ?, ?)`,
		ownerDeviceID, jobID, -reserve, after, note, now)
	return err
}

func settleCreditsTx(ctx context.Context, tx *sql.Tx, ownerUserID, ownerDeviceID, jobID string, reserved int, note string, now int64) error {
	if reserved <= 0 {
		return nil
	}
	if ownerUserID != "" {
		var cur, frozen int
		if err := tx.QueryRowContext(ctx, `SELECT credits, frozen_credits FROM users WHERE id = ?`, ownerUserID).Scan(&cur, &frozen); err != nil {
			return err
		}
		newFrozen := frozen - reserved
		if newFrozen < 0 {
			newFrozen = 0
		}
		if _, err := tx.ExecContext(ctx, `
			UPDATE users
			SET frozen_credits = ?,
			    total_spent_credits = total_spent_credits + ?,
			    total_generated_count = total_generated_count + 1
			WHERE id = ?`, newFrozen, reserved, ownerUserID); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, `
			INSERT INTO credit_ledger (user_id, device_id, job_id, kind, delta, balance_after, note, created_at)
			VALUES (?, ?, ?, 'job_settle', 0, ?, ?, ?)`,
			ownerUserID, nullIfEmpty(ownerDeviceID), jobID, cur, note, now)
		return err
	}
	if ownerDeviceID != "" {
		var cur, frozen int
		if err := tx.QueryRowContext(ctx, `SELECT anon_credits, anon_frozen_credits FROM devices WHERE id = ?`, ownerDeviceID).Scan(&cur, &frozen); err != nil {
			return err
		}
		newFrozen := frozen - reserved
		if newFrozen < 0 {
			newFrozen = 0
		}
		if _, err := tx.ExecContext(ctx, `
			UPDATE devices
			SET anon_frozen_credits = ?,
			    anon_spent_credits = anon_spent_credits + ?,
			    anon_generated_count = anon_generated_count + 1
			WHERE id = ?`, newFrozen, reserved, ownerDeviceID); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, `
			INSERT INTO credit_ledger (user_id, device_id, job_id, kind, delta, balance_after, note, created_at)
			VALUES (NULL, ?, ?, 'job_settle', 0, ?, ?, ?)`,
			ownerDeviceID, jobID, cur, note, now)
		return err
	}
	return nil
}

func refundCreditsTx(ctx context.Context, tx *sql.Tx, ownerUserID, ownerDeviceID, jobID string, reserved int, note string, now int64) error {
	if reserved <= 0 {
		return nil
	}
	if ownerUserID != "" {
		var cur, frozen int
		if err := tx.QueryRowContext(ctx, `SELECT credits, frozen_credits FROM users WHERE id = ?`, ownerUserID).Scan(&cur, &frozen); err != nil {
			return err
		}
		newFrozen := frozen - reserved
		if newFrozen < 0 {
			newFrozen = 0
		}
		after := cur + reserved
		if _, err := tx.ExecContext(ctx, `UPDATE users SET credits = ?, frozen_credits = ? WHERE id = ?`, after, newFrozen, ownerUserID); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, `
			INSERT INTO credit_ledger (user_id, device_id, job_id, kind, delta, balance_after, note, created_at)
			VALUES (?, ?, ?, 'job_refund', ?, ?, ?, ?)`,
			ownerUserID, nullIfEmpty(ownerDeviceID), jobID, reserved, after, note, now)
		return err
	}
	if ownerDeviceID != "" {
		var cur, frozen int
		if err := tx.QueryRowContext(ctx, `SELECT anon_credits, anon_frozen_credits FROM devices WHERE id = ?`, ownerDeviceID).Scan(&cur, &frozen); err != nil {
			return err
		}
		newFrozen := frozen - reserved
		if newFrozen < 0 {
			newFrozen = 0
		}
		after := cur + reserved
		if _, err := tx.ExecContext(ctx, `UPDATE devices SET anon_credits = ?, anon_frozen_credits = ? WHERE id = ?`, after, newFrozen, ownerDeviceID); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, `
			INSERT INTO credit_ledger (user_id, device_id, job_id, kind, delta, balance_after, note, created_at)
			VALUES (NULL, ?, ?, 'job_refund', ?, ?, ?, ?)`,
			ownerDeviceID, jobID, reserved, after, note, now)
		return err
	}
	return nil
}

// ── Projects, Revisions & Queue Operations ────────────────────────────────────

type CreateProjectInput struct {
	JobID           string
	Title           string
	InputKind       string // "arxiv" | "pdf_url" | "upload_pdf" | "upload_archive"
	PaperURL        string
	ArxivID         string
	InputFileRel    string
	UploadedName    string
	Options         PosterOptions
	Actor           ActorRef
	ReservedCredits int
}

func ActorOwnsJob(actor ActorRef, ownerUserID, ownerDeviceID string) bool {
	if actor.IsAdmin {
		return true
	}
	if actor.UserID != "" && ownerUserID != "" && actor.UserID == ownerUserID {
		return true
	}
	if actor.DeviceID != "" && ownerDeviceID != "" && actor.DeviceID == ownerDeviceID {
		if ownerUserID == "" || actor.UserID == ownerUserID {
			return true
		}
	}
	return false
}

func (s *Store) CreateProjectAndQueueJob(ctx context.Context, in CreateProjectInput) (*ProjectDTO, *ActiveJob, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()

	now := time.Now().Unix()
	opts := NormalizePosterOptions(in.Options)
	optBytes, _ := json.Marshal(opts)

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, nil, err
	}
	defer tx.Rollback()

	if err := checkActiveJobCapTx(ctx, tx, in.Actor); err != nil {
		return nil, nil, err
	}

	projID := newID("pst")
	jobID := strings.TrimSpace(in.JobID)
	if jobID == "" {
		jobID = newID("job")
	}
	title := truncateStr(strings.TrimSpace(in.Title), 140)
	if title == "" {
		title = "学术研究海报"
	}

	reserved := in.ReservedCredits
	if reserved <= 0 {
		reserved = PosterCostCredits
	}
	note := fmt.Sprintf("生成海报《%s》v1 预冻结 %d 积分", truncateStr(title, 36), reserved)
	if !s.ExternalBilling && !in.Actor.IsAdmin {
		if err := holdCreditsTx(ctx, tx, in.Actor.UserID, in.Actor.DeviceID, jobID, reserved, note, now); err != nil {
			return nil, nil, err
		}
	}
	if in.Actor.IsAdmin && !s.ExternalBilling {
		reserved = 0
	}

	_, err = tx.ExecContext(ctx, `
		INSERT INTO projects (
			id, title, input_kind, paper_url, arxiv_id, input_file_rel, uploaded_name,
			owner_user_id, owner_device_id, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		projID, title, in.InputKind, in.PaperURL, in.ArxivID, in.InputFileRel, in.UploadedName,
		nullIfEmpty(in.Actor.UserID), nullIfEmpty(in.Actor.DeviceID), now, now,
	)
	if err != nil {
		return nil, nil, fmt.Errorf("insert project: %w", err)
	}

	userPrompt := opts.ExtraNotes
	stage := "排队等待本机渲染节点..."
	_, err = tx.ExecContext(ctx, `
		INSERT INTO project_versions (
			job_id, project_id, version_num, base_version_num, action_type, conv_mode,
			options_json, user_prompt, reserved_credits, credits_settled,
			owner_user_id, owner_device_id, status, stage, pct, created_at
		) VALUES (?, ?, 1, NULL, 'create', 'new', ?, ?, ?, 0, ?, ?, 'queued', ?, 5, ?)`,
		jobID, projID, string(optBytes), userPrompt, reserved,
		nullIfEmpty(in.Actor.UserID), nullIfEmpty(in.Actor.DeviceID), stage, now,
	)
	if err != nil {
		return nil, nil, fmt.Errorf("insert version: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return nil, nil, err
	}

	proj := &ProjectDTO{
		ID:            projID,
		Title:         title,
		InputKind:     in.InputKind,
		PaperURL:      in.PaperURL,
		ArxivID:       in.ArxivID,
		UploadedName:  in.UploadedName,
		OwnerUserID:   in.Actor.UserID,
		OwnerDeviceID: in.Actor.DeviceID,
		CreatedAtUnix: now,
		UpdatedAtUnix: now,
		Versions: []VersionDTO{{
			JobID:         jobID,
			ProjectID:     projID,
			VersionNum:    1,
			ActionType:    "create",
			Options:       opts,
			UserPrompt:    userPrompt,
			Status:        "queued",
			Stage:         stage,
			Pct:           5,
			CreatedAtUnix: now,
		}},
	}
	aj := &ActiveJob{
		JobID:         jobID,
		ProjectID:     projID,
		ProjectTitle:  title,
		VersionNum:    1,
		ActionType:    "create",
		Options:       opts,
		Prompt:        describePosterSpec(opts, userPrompt),
		Status:        "queued",
		Stage:         stage,
		Pct:           5,
		OwnerUserID:   in.Actor.UserID,
		OwnerDeviceID: in.Actor.DeviceID,
		CreatedAtUnix: now,
	}
	return proj, aj, nil
}

type CreateRevisionInput struct {
	JobID           string
	ProjectID       string
	BaseVersionNum  int
	UserPrompt      string
	Options         *PosterOptions // optional override
	Actor           ActorRef
	ReservedCredits int
}

func (s *Store) CreateRevisionAndQueueJob(ctx context.Context, in CreateRevisionInput) (*VersionDTO, *ActiveJob, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()

	now := time.Now().Unix()
	prompt := truncateStr(strings.TrimSpace(in.UserPrompt), 1500)
	if prompt == "" {
		return nil, nil, errors.New("请填写具体的修改意见")
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, nil, err
	}
	defer tx.Rollback()

	if err := checkActiveJobCapTx(ctx, tx, in.Actor); err != nil {
		return nil, nil, err
	}

	var projTitle string
	var pOwnerUser, pOwnerDev sql.NullString
	err = tx.QueryRowContext(ctx, `
		SELECT title, owner_user_id, owner_device_id FROM projects WHERE id = ?`, in.ProjectID).
		Scan(&projTitle, &pOwnerUser, &pOwnerDev)
	if err == sql.ErrNoRows {
		return nil, nil, ErrNotFound
	}
	if err != nil {
		return nil, nil, err
	}
	if !ActorOwnsJob(in.Actor, pOwnerUser.String, pOwnerDev.String) {
		return nil, nil, ErrNotFound
	}

	baseVer := in.BaseVersionNum
	if baseVer <= 0 {
		_ = tx.QueryRowContext(ctx, `
			SELECT COALESCE(MAX(version_num), 0) FROM project_versions
			WHERE project_id = ? AND status = 'succeeded'`, in.ProjectID).Scan(&baseVer)
	}
	if baseVer <= 0 {
		return nil, nil, errors.New("基准版本尚未完成，无法基于该版本继续修改")
	}

	var baseStatus, baseConvID, baseOptJSON, baseLineage, basePrompt string
	err = tx.QueryRowContext(ctx, `
		SELECT status, agy_conversation_id, options_json, lineage_summary, user_prompt
		FROM project_versions
		WHERE project_id = ? AND version_num = ?`, in.ProjectID, baseVer).
		Scan(&baseStatus, &baseConvID, &baseOptJSON, &baseLineage, &basePrompt)
	if err == sql.ErrNoRows {
		return nil, nil, ErrNotFound
	}
	if err != nil {
		return nil, nil, err
	}
	if baseStatus != "succeeded" {
		return nil, nil, errors.New("只能基于已成功生成的版本进行修改")
	}

	var opts PosterOptions
	_ = json.Unmarshal([]byte(baseOptJSON), &opts)
	if in.Options != nil {
		opts = NormalizePosterOptions(*in.Options)
	} else {
		opts = NormalizePosterOptions(opts)
	}
	optBytes, _ := json.Marshal(opts)

	// If another revision already resumed baseConvID linearly, branch with conv_mode="new" using git tag snapshot.
	convMode := "new"
	if baseConvID != "" {
		var resumedCount int
		_ = tx.QueryRowContext(ctx, `
			SELECT COUNT(*) FROM project_versions
			WHERE project_id = ? AND base_version_num = ? AND conv_mode = 'resume' AND status != 'canceled'`,
			in.ProjectID, baseVer).Scan(&resumedCount)
		if resumedCount == 0 {
			convMode = "resume"
		}
	}

	var maxVer int
	_ = tx.QueryRowContext(ctx, `SELECT COALESCE(MAX(version_num), 0) FROM project_versions WHERE project_id = ?`, in.ProjectID).Scan(&maxVer)
	nextVer := maxVer + 1
	jobID := strings.TrimSpace(in.JobID)
	if jobID == "" {
		jobID = newID("job")
	}

	reserved := in.ReservedCredits
	if reserved <= 0 {
		reserved = PosterCostCredits
	}
	note := fmt.Sprintf("微调海报《%s》v%d 预冻结 %d 积分", truncateStr(projTitle, 32), nextVer, reserved)
	if !s.ExternalBilling && !in.Actor.IsAdmin {
		if err := holdCreditsTx(ctx, tx, in.Actor.UserID, in.Actor.DeviceID, jobID, reserved, note, now); err != nil {
			return nil, nil, err
		}
	}
	if in.Actor.IsAdmin && !s.ExternalBilling {
		reserved = 0
	}

	lineage := baseLineage
	if basePrompt != "" {
		if lineage != "" {
			lineage += " -> "
		}
		lineage += fmt.Sprintf("v%d(%s)", baseVer, truncateStr(basePrompt, 60))
	}

	stage := "排队等待本机渲染节点..."
	_, err = tx.ExecContext(ctx, `
		INSERT INTO project_versions (
			job_id, project_id, version_num, base_version_num, action_type, conv_mode, base_conv_id,
			options_json, user_prompt, lineage_summary, reserved_credits, credits_settled,
			owner_user_id, owner_device_id, status, stage, pct, created_at
		) VALUES (?, ?, ?, ?, 'revise', ?, ?, ?, ?, ?, ?, 0, ?, ?, 'queued', ?, 5, ?)`,
		jobID, in.ProjectID, nextVer, baseVer, convMode, baseConvID,
		string(optBytes), prompt, lineage, reserved,
		nullIfEmpty(in.Actor.UserID), nullIfEmpty(in.Actor.DeviceID), stage, now,
	)
	if err != nil {
		return nil, nil, err
	}
	_, _ = tx.ExecContext(ctx, `UPDATE projects SET updated_at = ? WHERE id = ?`, now, in.ProjectID)

	if err := tx.Commit(); err != nil {
		return nil, nil, err
	}

	bv := baseVer
	ver := &VersionDTO{
		JobID:          jobID,
		ProjectID:      in.ProjectID,
		VersionNum:     nextVer,
		BaseVersionNum: &bv,
		ActionType:     "revise",
		Options:        opts,
		UserPrompt:     prompt,
		Status:         "queued",
		Stage:          stage,
		Pct:            5,
		CreatedAtUnix:  now,
	}
	aj := &ActiveJob{
		JobID:          jobID,
		ProjectID:      in.ProjectID,
		ProjectTitle:   projTitle,
		VersionNum:     nextVer,
		BaseVersionNum: &bv,
		ActionType:     "revise",
		Options:        opts,
		Prompt:         fmt.Sprintf("基于 v%d 修改：%s", baseVer, prompt),
		Status:         "queued",
		Stage:          stage,
		Pct:            5,
		OwnerUserID:    in.Actor.UserID,
		OwnerDeviceID:  in.Actor.DeviceID,
		CreatedAtUnix:  now,
	}
	return ver, aj, nil
}

func checkActiveJobCapTx(ctx context.Context, tx *sql.Tx, actor ActorRef) error {
	if actor.IsAdmin {
		return nil
	}
	var cnt int
	if actor.UserID != "" {
		_ = tx.QueryRowContext(ctx, `
			SELECT COUNT(*) FROM project_versions
			WHERE owner_user_id = ? AND status IN ('queued', 'running')`, actor.UserID).Scan(&cnt)
	} else if actor.DeviceID != "" {
		_ = tx.QueryRowContext(ctx, `
			SELECT COUNT(*) FROM project_versions
			WHERE owner_device_id = ? AND status IN ('queued', 'running')`, actor.DeviceID).Scan(&cnt)
	}
	if cnt >= 3 {
		return ErrTooManyActiveJobs
	}
	return nil
}

func describePosterSpec(o PosterOptions, extra string) string {
	lang := "中文"
	if o.Language == "en" {
		lang = "English"
	}
	orient := "横版"
	if o.Orientation == "portrait" {
		orient = "竖版"
	}
	s := fmt.Sprintf("%s · %s %s · %d栏 · %s", o.Engine, strings.ToUpper(o.PaperSize), orient, o.Columns, lang)
	if extra != "" {
		s += " · " + truncateStr(extra, 50)
	}
	return s
}

func (s *Store) ClaimNextJob(ctx context.Context, workerID string, leaseTTL time.Duration) (*ClaimedJob, *ActiveJob, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()

	now := time.Now().Unix()
	leaseExp := time.Now().Add(leaseTTL).Unix()

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, nil, err
	}
	defer tx.Rollback()

	var cj ClaimedJob
	var baseVer sql.NullInt64
	var optJSON string
	var owUser, owDev sql.NullString
	var createdAt int64

	err = tx.QueryRowContext(ctx, `
		SELECT v.job_id, v.project_id, p.title, v.version_num, v.base_version_num,
		       v.action_type, v.conv_mode, v.base_conv_id, v.options_json,
		       v.user_prompt, v.lineage_summary,
		       p.input_kind, p.paper_url, p.arxiv_id, p.input_file_rel, p.uploaded_name,
		       v.owner_user_id, v.owner_device_id, v.created_at
		FROM project_versions v
		JOIN projects p ON p.id = v.project_id
		WHERE v.status = 'queued' AND v.cancel_requested = 0
		ORDER BY v.created_at ASC, v.id ASC
		LIMIT 1`).Scan(
		&cj.JobID, &cj.ProjectID, &cj.ProjectTitle, &cj.VersionNum, &baseVer,
		&cj.ActionType, &cj.ConvMode, &cj.BaseConvID, &optJSON,
		&cj.UserPrompt, &cj.LineageSummary,
		&cj.InputKind, &cj.PaperURL, &cj.ArxivID, &cj.InputFileRel, &cj.UploadedName,
		&owUser, &owDev, &createdAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil, nil
	}
	if err != nil {
		return nil, nil, err
	}
	_ = json.Unmarshal([]byte(optJSON), &cj.Options)
	cj.Options = NormalizePosterOptions(cj.Options)

	if baseVer.Valid {
		bv := int(baseVer.Int64)
		cj.BaseVersionNum = &bv
		_ = tx.QueryRowContext(ctx, `
			SELECT git_tag FROM project_versions
			WHERE project_id = ? AND version_num = ?`, cj.ProjectID, bv).Scan(&cj.BaseGitTag)
	}

	stage := "1/5 获取论文源码与提取原图..."
	_, err = tx.ExecContext(ctx, `
		UPDATE project_versions
		SET status = 'running',
		    stage = ?,
		    pct = 10,
		    lease_owner = ?,
		    lease_expires_at = ?,
		    started_at = CASE WHEN started_at = 0 THEN ? ELSE started_at END
		WHERE job_id = ?`,
		stage, workerID, leaseExp, now, cj.JobID,
	)
	if err != nil {
		return nil, nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, nil, err
	}

	aj := &ActiveJob{
		JobID:          cj.JobID,
		ProjectID:      cj.ProjectID,
		ProjectTitle:   cj.ProjectTitle,
		VersionNum:     cj.VersionNum,
		BaseVersionNum: cj.BaseVersionNum,
		ActionType:     cj.ActionType,
		Options:        cj.Options,
		Prompt:         describePosterSpec(cj.Options, cj.UserPrompt),
		Status:         "running",
		Stage:          stage,
		Pct:            10,
		OwnerUserID:    owUser.String,
		OwnerDeviceID:  owDev.String,
		CreatedAtUnix:  createdAt,
		StartedAtUnix:  now,
	}
	return &cj, aj, nil
}

func (s *Store) UpdateJobProgress(ctx context.Context, workerID, jobID, stage string, pct int, agyConvID string, leaseTTL time.Duration) (*ActiveJob, bool, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()

	leaseExp := time.Now().Add(leaseTTL).Unix()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, false, err
	}
	defer tx.Rollback()

	var status, curStage, curConv, optJSON, userPrompt, projID, projTitle, actionType string
	var curPct, cancelReq, verNum int
	var baseVer sql.NullInt64
	var owUser, owDev sql.NullString
	var createdAt, startedAt int64

	err = tx.QueryRowContext(ctx, `
		SELECT v.status, v.stage, v.pct, v.cancel_requested, v.agy_conversation_id,
		       v.options_json, v.user_prompt, v.project_id, p.title, v.version_num,
		       v.base_version_num, v.action_type, v.owner_user_id, v.owner_device_id,
		       v.created_at, v.started_at
		FROM project_versions v
		JOIN projects p ON p.id = v.project_id
		WHERE v.job_id = ?`, jobID).Scan(
		&status, &curStage, &curPct, &cancelReq, &curConv,
		&optJSON, &userPrompt, &projID, &projTitle, &verNum,
		&baseVer, &actionType, &owUser, &owDev,
		&createdAt, &startedAt,
	)
	if err == sql.ErrNoRows {
		return nil, true, ErrNotFound
	}
	if err != nil {
		return nil, false, err
	}
	if status == "succeeded" || status == "failed" || status == "canceled" {
		return nil, true, ErrAlreadyTerminated
	}
	if stage == "" {
		stage = curStage
	}
	if pct < curPct {
		pct = curPct
	}
	if pct > 98 {
		pct = 98
	}
	if agyConvID == "" {
		agyConvID = curConv
	}

	_, err = tx.ExecContext(ctx, `
		UPDATE project_versions
		SET stage = ?, pct = ?, agy_conversation_id = ?, lease_owner = ?, lease_expires_at = ?
		WHERE job_id = ?`,
		stage, pct, agyConvID, workerID, leaseExp, jobID)
	if err != nil {
		return nil, false, err
	}
	if err := tx.Commit(); err != nil {
		return nil, false, err
	}

	var opts PosterOptions
	_ = json.Unmarshal([]byte(optJSON), &opts)
	var bvPtr *int
	if baseVer.Valid {
		bv := int(baseVer.Int64)
		bvPtr = &bv
	}
	aj := &ActiveJob{
		JobID:          jobID,
		ProjectID:      projID,
		ProjectTitle:   projTitle,
		VersionNum:     verNum,
		BaseVersionNum: bvPtr,
		ActionType:     actionType,
		Options:        opts,
		Prompt:         describePosterSpec(opts, userPrompt),
		Status:         status,
		Stage:          stage,
		Pct:            pct,
		OwnerUserID:    owUser.String,
		OwnerDeviceID:  owDev.String,
		CreatedAtUnix:  createdAt,
		StartedAtUnix:  startedAt,
	}
	return aj, cancelReq == 1, nil
}

func (s *Store) CompleteJob(ctx context.Context, jobID string, in CompleteJobInput) (*VersionDTO, string, string, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()

	now := time.Now().Unix()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, "", "", err
	}
	defer tx.Rollback()

	var status, projID, projTitle, actionType, optJSON, userPrompt string
	var verNum, reserved, settled, cancelReq int
	var baseVer sql.NullInt64
	var owUser, owDev sql.NullString
	var createdAt, startedAt int64

	err = tx.QueryRowContext(ctx, `
		SELECT v.status, v.project_id, p.title, v.version_num, v.base_version_num,
		       v.action_type, v.options_json, v.user_prompt,
		       v.reserved_credits, v.credits_settled, v.cancel_requested,
		       v.owner_user_id, v.owner_device_id, v.created_at, v.started_at
		FROM project_versions v
		JOIN projects p ON p.id = v.project_id
		WHERE v.job_id = ?`, jobID).Scan(
		&status, &projID, &projTitle, &verNum, &baseVer,
		&actionType, &optJSON, &userPrompt,
		&reserved, &settled, &cancelReq,
		&owUser, &owDev, &createdAt, &startedAt,
	)
	if err == sql.ErrNoRows {
		return nil, "", "", ErrNotFound
	}
	if err != nil {
		return nil, "", "", err
	}
	if status == "canceled" || status == "failed" || status == "succeeded" || cancelReq == 1 {
		return nil, "", "", ErrAlreadyTerminated
	}

	if !s.ExternalBilling && settled == 0 && reserved > 0 {
		note := fmt.Sprintf("完成海报《%s》v%d 结算 %d 积分", truncateStr(projTitle, 32), verNum, reserved)
		if err := settleCreditsTx(ctx, tx, owUser.String, owDev.String, jobID, reserved, note, now); err != nil {
			return nil, "", "", err
		}
	}

	_, err = tx.ExecContext(ctx, `
		UPDATE project_versions
		SET status = 'succeeded',
		    stage = '生成完成',
		    pct = 100,
		    pdf_file = ?,
		    preview_file = ?,
		    source_zip_file = ?,
		    pdf_size_bytes = ?,
		    preview_width = ?,
		    preview_height = ?,
		    agy_conversation_id = CASE WHEN ? != '' THEN ? ELSE agy_conversation_id END,
		    git_tag = CASE WHEN ? != '' THEN ? ELSE git_tag END,
		    credits_settled = 1,
		    lease_expires_at = 0,
		    finished_at = ?
		WHERE job_id = ?`,
		in.PDFFile, in.PreviewFile, in.SourceZipFile, in.PDFSizeBytes, in.PreviewWidth, in.PreviewHeight,
		in.AgyConvID, in.AgyConvID, in.GitTag, in.GitTag, now, jobID,
	)
	if err != nil {
		return nil, "", "", err
	}
	_, _ = tx.ExecContext(ctx, `UPDATE projects SET updated_at = ? WHERE id = ?`, now, projID)

	if err := tx.Commit(); err != nil {
		return nil, "", "", err
	}

	var opts PosterOptions
	_ = json.Unmarshal([]byte(optJSON), &opts)
	var bvPtr *int
	if baseVer.Valid {
		bv := int(baseVer.Int64)
		bvPtr = &bv
	}
	ver := &VersionDTO{
		JobID:          jobID,
		ProjectID:      projID,
		VersionNum:     verNum,
		BaseVersionNum: bvPtr,
		ActionType:     actionType,
		Options:        opts,
		UserPrompt:     userPrompt,
		Status:         "succeeded",
		Stage:          "生成完成",
		Pct:            100,
		PDFFile:        in.PDFFile,
		PreviewFile:    in.PreviewFile,
		SourceZipFile:  in.SourceZipFile,
		PDFURL:         "./media/output/" + in.PDFFile,
		PreviewURL:     "./media/output/" + in.PreviewFile,
		SourceZipURL:   "./media/output/" + in.SourceZipFile,
		PDFSizeBytes:   in.PDFSizeBytes,
		PreviewWidth:   in.PreviewWidth,
		PreviewHeight:  in.PreviewHeight,
		CreatedAtUnix:  createdAt,
		StartedAtUnix:  startedAt,
		FinishedAtUnix: now,
		DurationSec:    computeVersionDurationSec(createdAt, startedAt, now),
	}
	return ver, owUser.String, owDev.String, nil
}

func (s *Store) FailJob(ctx context.Context, jobID, errMsg string) (string, string, string, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()

	now := time.Now().Unix()
	errMsg = truncateStr(strings.TrimSpace(errMsg), 500)
	if errMsg == "" {
		errMsg = "海报生成异常中断"
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return "", "", "", err
	}
	defer tx.Rollback()

	var status, projID, projTitle string
	var verNum, reserved, settled int
	var owUser, owDev sql.NullString
	err = tx.QueryRowContext(ctx, `
		SELECT v.status, v.project_id, p.title, v.version_num, v.reserved_credits, v.credits_settled, v.owner_user_id, v.owner_device_id
		FROM project_versions v
		JOIN projects p ON p.id = v.project_id
		WHERE v.job_id = ?`, jobID).
		Scan(&status, &projID, &projTitle, &verNum, &reserved, &settled, &owUser, &owDev)
	if err == sql.ErrNoRows {
		return "", "", "", ErrNotFound
	}
	if err != nil {
		return "", "", "", err
	}
	if status == "succeeded" || status == "failed" || status == "canceled" {
		return projID, owUser.String, owDev.String, ErrAlreadyTerminated
	}

	if !s.ExternalBilling && settled == 0 && reserved > 0 {
		note := fmt.Sprintf("任务失败退回《%s》v%d 预冻结 %d 积分", truncateStr(projTitle, 32), verNum, reserved)
		if err := refundCreditsTx(ctx, tx, owUser.String, owDev.String, jobID, reserved, note, now); err != nil {
			return "", "", "", err
		}
	}

	_, err = tx.ExecContext(ctx, `
		UPDATE project_versions
		SET status = 'failed', stage = '生成失败（积分已退回）', error_msg = ?,
		    credits_settled = 1, lease_expires_at = 0, finished_at = ?
		WHERE job_id = ?`, errMsg, now, jobID)
	if err != nil {
		return "", "", "", err
	}
	_, _ = tx.ExecContext(ctx, `UPDATE projects SET updated_at = ? WHERE id = ?`, now, projID)

	if err := tx.Commit(); err != nil {
		return "", "", "", err
	}
	return projID, owUser.String, owDev.String, nil
}

func (s *Store) RequestCancelJob(ctx context.Context, jobID string, actor ActorRef) (string, string, string, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()

	now := time.Now().Unix()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return "", "", "", err
	}
	defer tx.Rollback()

	var status, projID, projTitle string
	var verNum, reserved, settled int
	var owUser, owDev sql.NullString
	err = tx.QueryRowContext(ctx, `
		SELECT v.status, v.project_id, p.title, v.version_num, v.reserved_credits, v.credits_settled, v.owner_user_id, v.owner_device_id
		FROM project_versions v
		JOIN projects p ON p.id = v.project_id
		WHERE v.job_id = ?`, jobID).
		Scan(&status, &projID, &projTitle, &verNum, &reserved, &settled, &owUser, &owDev)
	if err == sql.ErrNoRows {
		return "", "", "", ErrNotFound
	}
	if err != nil {
		return "", "", "", err
	}
	if !ActorOwnsJob(actor, owUser.String, owDev.String) {
		return "", "", "", ErrNotFound
	}
	if status == "succeeded" || status == "failed" || status == "canceled" {
		return projID, owUser.String, owDev.String, ErrAlreadyTerminated
	}

	if !s.ExternalBilling && settled == 0 && reserved > 0 {
		note := fmt.Sprintf("取消任务退回《%s》v%d 预冻结 %d 积分", truncateStr(projTitle, 32), verNum, reserved)
		if err := refundCreditsTx(ctx, tx, owUser.String, owDev.String, jobID, reserved, note, now); err != nil {
			return "", "", "", err
		}
	}

	_, err = tx.ExecContext(ctx, `
		UPDATE project_versions
		SET status = 'canceled', cancel_requested = 1, stage = '已取消（积分已退回）',
		    credits_settled = 1, lease_expires_at = 0, finished_at = ?
		WHERE job_id = ?`, now, jobID)
	if err != nil {
		return "", "", "", err
	}
	_, _ = tx.ExecContext(ctx, `UPDATE projects SET updated_at = ? WHERE id = ?`, now, projID)

	if err := tx.Commit(); err != nil {
		return "", "", "", err
	}
	return projID, owUser.String, owDev.String, nil
}

func (s *Store) SweepExpiredLeases(ctx context.Context) (requeued int, failedJobs []string) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()

	now := time.Now().Unix()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, nil
	}
	defer tx.Rollback()

	rows, err := tx.QueryContext(ctx, `
		SELECT v.job_id, v.project_id, p.title, v.version_num, v.requeue_count,
		       v.reserved_credits, v.credits_settled, v.owner_user_id, v.owner_device_id
		FROM project_versions v
		JOIN projects p ON p.id = v.project_id
		WHERE v.status = 'running' AND v.lease_expires_at > 0 AND v.lease_expires_at < ?`, now)
	if err != nil {
		return 0, nil
	}
	type expItem struct {
		jobID, projID, title string
		verNum, reqCnt       int
		reserved, settled    int
		owUser, owDev        string
	}
	var items []expItem
	for rows.Next() {
		var it expItem
		var u, d sql.NullString
		if err := rows.Scan(&it.jobID, &it.projID, &it.title, &it.verNum, &it.reqCnt, &it.reserved, &it.settled, &u, &d); err == nil {
			it.owUser = u.String
			it.owDev = d.String
			items = append(items, it)
		}
	}
	rows.Close()
	if len(items) == 0 {
		return 0, nil
	}

	for _, it := range items {
		if it.reqCnt < 1 {
			_, _ = tx.ExecContext(ctx, `
				UPDATE project_versions
				SET status = 'queued', stage = '渲染节点失联，重新排队中...', lease_owner = '', lease_expires_at = 0, requeue_count = requeue_count + 1
				WHERE job_id = ?`, it.jobID)
			requeued++
		} else {
			if !s.ExternalBilling && it.settled == 0 && it.reserved > 0 {
				note := fmt.Sprintf("渲染节点超时中断，退回《%s》v%d 预冻结 %d 积分", truncateStr(it.title, 28), it.verNum, it.reserved)
				_ = refundCreditsTx(ctx, tx, it.owUser, it.owDev, it.jobID, it.reserved, note, now)
			}
			_, _ = tx.ExecContext(ctx, `
				UPDATE project_versions
				SET status = 'failed', stage = '渲染节点超时（积分已退回）', error_msg = '渲染节点心跳超时，系统已自动退回积分',
				    credits_settled = 1, lease_expires_at = 0, finished_at = ?
				WHERE job_id = ?`, now, it.jobID)
			failedJobs = append(failedJobs, it.jobID)
		}
	}
	_ = tx.Commit()
	return requeued, failedJobs
}

func (s *Store) RecoverLocalAllMode(ctx context.Context) (int, error) {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()

	res, err := s.db.ExecContext(ctx, `
		UPDATE project_versions
		SET status = 'queued', stage = '服务重启后恢复排队...', lease_owner = '', lease_expires_at = 0
		WHERE status = 'running'`)
	if err != nil {
		return 0, err
	}
	n, _ := res.RowsAffected()
	return int(n), nil
}

func (s *Store) ListActiveJobs(ctx context.Context) ([]ActiveJob, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT v.job_id, v.project_id, p.title, v.version_num, v.base_version_num,
		       v.action_type, v.options_json, v.user_prompt, v.status, v.stage, v.pct,
		       COALESCE(v.owner_user_id, ''), COALESCE(v.owner_device_id, ''),
		       v.created_at, v.started_at
		FROM project_versions v
		JOIN projects p ON p.id = v.project_id
		WHERE v.status IN ('queued', 'running')
		ORDER BY v.created_at ASC, v.id ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []ActiveJob{}
	for rows.Next() {
		var aj ActiveJob
		var baseVer sql.NullInt64
		var optJSON, userPrompt string
		if err := rows.Scan(&aj.JobID, &aj.ProjectID, &aj.ProjectTitle, &aj.VersionNum, &baseVer,
			&aj.ActionType, &optJSON, &userPrompt, &aj.Status, &aj.Stage, &aj.Pct,
			&aj.OwnerUserID, &aj.OwnerDeviceID, &aj.CreatedAtUnix, &aj.StartedAtUnix); err != nil {
			return out, err
		}
		_ = json.Unmarshal([]byte(optJSON), &aj.Options)
		if baseVer.Valid {
			bv := int(baseVer.Int64)
			aj.BaseVersionNum = &bv
		}
		aj.Prompt = describePosterSpec(aj.Options, userPrompt)
		out = append(out, aj)
	}
	return out, rows.Err()
}

func (s *Store) GetJobOwner(ctx context.Context, jobID string) (userID, deviceID string) {
	_ = s.db.QueryRowContext(ctx, `
		SELECT COALESCE(owner_user_id, ''), COALESCE(owner_device_id, '')
		FROM project_versions WHERE job_id = ?`, jobID).Scan(&userID, &deviceID)
	return
}

func (s *Store) GetJobInputFile(ctx context.Context, jobID string) (relPath string, err error) {
	err = s.db.QueryRowContext(ctx, `
		SELECT p.input_file_rel
		FROM project_versions v
		JOIN projects p ON p.id = v.project_id
		WHERE v.job_id = ?`, jobID).Scan(&relPath)
	if err == sql.ErrNoRows {
		return "", ErrNotFound
	}
	return relPath, err
}

func (s *Store) ListProjectsForActor(ctx context.Context, actor ActorRef) ([]ProjectDTO, error) {
	var rows *sql.Rows
	var err error
	if actor.IsAdmin {
		rows, err = s.db.QueryContext(ctx, `
			SELECT id, title, input_kind, paper_url, arxiv_id, uploaded_name,
			       COALESCE(owner_user_id, ''), COALESCE(owner_device_id, ''), created_at, updated_at
			FROM projects ORDER BY updated_at DESC LIMIT 80`)
	} else if actor.UserID != "" {
		rows, err = s.db.QueryContext(ctx, `
			SELECT id, title, input_kind, paper_url, arxiv_id, uploaded_name,
			       COALESCE(owner_user_id, ''), COALESCE(owner_device_id, ''), created_at, updated_at
			FROM projects
			WHERE owner_user_id = ? OR (owner_user_id IS NULL AND owner_device_id = ?)
			ORDER BY updated_at DESC LIMIT 60`, actor.UserID, actor.DeviceID)
	} else {
		rows, err = s.db.QueryContext(ctx, `
			SELECT id, title, input_kind, paper_url, arxiv_id, uploaded_name,
			       COALESCE(owner_user_id, ''), COALESCE(owner_device_id, ''), created_at, updated_at
			FROM projects
			WHERE owner_device_id = ? AND owner_user_id IS NULL
			ORDER BY updated_at DESC LIMIT 60`, actor.DeviceID)
	}
	if err != nil {
		return []ProjectDTO{}, err
	}
	defer rows.Close()

	projects := []ProjectDTO{}
	idxByID := map[string]int{}
	var ids []any
	var placeholders []string

	for rows.Next() {
		var p ProjectDTO
		if err := rows.Scan(&p.ID, &p.Title, &p.InputKind, &p.PaperURL, &p.ArxivID, &p.UploadedName,
			&p.OwnerUserID, &p.OwnerDeviceID, &p.CreatedAtUnix, &p.UpdatedAtUnix); err != nil {
			return projects, err
		}
		p.Versions = []VersionDTO{}
		idxByID[p.ID] = len(projects)
		projects = append(projects, p)
		ids = append(ids, p.ID)
		placeholders = append(placeholders, "?")
	}
	if len(projects) == 0 {
		return projects, nil
	}

	vRows, err := s.db.QueryContext(ctx, fmt.Sprintf(`
		SELECT job_id, project_id, version_num, base_version_num, action_type,
		       options_json, user_prompt, status, stage, pct, error_msg,
		       pdf_file, preview_file, source_zip_file, pdf_size_bytes, preview_width, preview_height,
		       created_at, started_at, finished_at
		FROM project_versions
		WHERE project_id IN (%s)
		ORDER BY version_num ASC`, strings.Join(placeholders, ",")), ids...)
	if err != nil {
		return projects, err
	}
	defer vRows.Close()

	for vRows.Next() {
		var v VersionDTO
		var baseVer sql.NullInt64
		var optJSON string
		if err := vRows.Scan(&v.JobID, &v.ProjectID, &v.VersionNum, &baseVer, &v.ActionType,
			&optJSON, &v.UserPrompt, &v.Status, &v.Stage, &v.Pct, &v.ErrorMsg,
			&v.PDFFile, &v.PreviewFile, &v.SourceZipFile, &v.PDFSizeBytes, &v.PreviewWidth, &v.PreviewHeight,
			&v.CreatedAtUnix, &v.StartedAtUnix, &v.FinishedAtUnix); err != nil {
			return projects, err
		}
		v.DurationSec = computeVersionDurationSec(v.CreatedAtUnix, v.StartedAtUnix, v.FinishedAtUnix)
		_ = json.Unmarshal([]byte(optJSON), &v.Options)
		if baseVer.Valid {
			bv := int(baseVer.Int64)
			v.BaseVersionNum = &bv
		}
		if v.Status == "succeeded" {
			if v.PDFFile != "" {
				v.PDFURL = "./media/output/" + v.PDFFile
			}
			if v.PreviewFile != "" {
				v.PreviewURL = "./media/output/" + v.PreviewFile
			}
			if v.SourceZipFile != "" {
				v.SourceZipURL = "./media/output/" + v.SourceZipFile
			}
		}
		if pi, ok := idxByID[v.ProjectID]; ok {
			projects[pi].Versions = append(projects[pi].Versions, v)
		}
	}
	return projects, nil
}

func (s *Store) CanAccessOutputFile(ctx context.Context, actor ActorRef, relPath string) bool {
	if actor.IsAdmin {
		return true
	}
	relPath = filepath.ToSlash(strings.TrimPrefix(strings.TrimSpace(relPath), "/"))
	if relPath == "" || strings.Contains(relPath, "..") {
		return false
	}
	var owUser, owDev sql.NullString
	err := s.db.QueryRowContext(ctx, `
		SELECT owner_user_id, owner_device_id
		FROM project_versions
		WHERE pdf_file = ? OR preview_file = ? OR source_zip_file = ?
		LIMIT 1`, relPath, relPath, relPath).Scan(&owUser, &owDev)
	if err != nil {
		return false
	}
	return ActorOwnsJob(actor, owUser.String, owDev.String)
}

// ── Admin Operations ──────────────────────────────────────────────────────────

type AdminOverviewDTO struct {
	Users        []UserDTO     `json:"users"`
	Devices      []DeviceDTO   `json:"devices"`
	RecentLedger []LedgerEntry `json:"recentLedger"`
}

func (s *Store) GetAdminOverview(ctx context.Context) (*AdminOverviewDTO, error) {
	out := &AdminOverviewDTO{
		Users:        []UserDTO{},
		Devices:      []DeviceDTO{},
		RecentLedger: []LedgerEntry{},
	}

	uRows, err := s.db.QueryContext(ctx, `
		SELECT id, email, credits, frozen_credits, total_spent_credits, total_generated_count,
		       COALESCE(bound_device_id, ''), register_ip, last_login_ip, last_seen_at, created_at
		FROM users ORDER BY created_at DESC LIMIT 100`)
	if err == nil {
		defer uRows.Close()
		for uRows.Next() {
			var u UserDTO
			if uRows.Scan(&u.ID, &u.Email, &u.Credits, &u.FrozenCredits, &u.TotalSpentCredits,
				&u.TotalGeneratedCount, &u.BoundDeviceID, &u.RegisterIP, &u.LastLoginIP, &u.LastSeenAtUnix, &u.CreatedAtUnix) == nil {
				u.MaskedEmail = MaskEmail(u.Email)
				out.Users = append(out.Users, u)
			}
		}
	}

	dRows, err := s.db.QueryContext(ctx, `
		SELECT d.id, SUBSTR(d.fp_hash, 1, 12), d.first_ip, d.last_ip,
		       COALESCE(d.bound_user_id, ''), COALESCE(u.email, ''),
		       d.anon_credits, d.anon_frozen_credits, d.anon_spent_credits, d.anon_generated_count,
		       d.last_seen_at, d.created_at
		FROM devices d
		LEFT JOIN users u ON u.id = d.bound_user_id
		ORDER BY d.last_seen_at DESC LIMIT 100`)
	if err == nil {
		defer dRows.Close()
		for dRows.Next() {
			var d DeviceDTO
			if dRows.Scan(&d.ID, &d.FPHashPrefix, &d.FirstIP, &d.LastIP,
				&d.BoundUserID, &d.BoundUserEmail, &d.AnonCredits, &d.AnonFrozenCredits,
				&d.AnonSpentCredits, &d.AnonGeneratedCount, &d.LastSeenAtUnix, &d.CreatedAtUnix) == nil {
				out.Devices = append(out.Devices, d)
			}
		}
	}

	lRows, err := s.db.QueryContext(ctx, `
		SELECT l.id, COALESCE(l.user_id, ''), COALESCE(u.email, ''), COALESCE(l.device_id, ''),
		       COALESCE(l.job_id, ''), l.kind, l.delta, l.balance_after, l.note, l.created_at
		FROM credit_ledger l
		LEFT JOIN users u ON u.id = l.user_id
		ORDER BY l.id DESC LIMIT 80`)
	if err == nil {
		defer lRows.Close()
		for lRows.Next() {
			var e LedgerEntry
			if lRows.Scan(&e.ID, &e.UserID, &e.UserEmail, &e.DeviceID, &e.JobID, &e.Kind, &e.Delta, &e.BalanceAfter, &e.Note, &e.CreatedAtUnix) == nil {
				out.RecentLedger = append(out.RecentLedger, e)
			}
		}
	}
	return out, nil
}

func (s *Store) AdminAdjustCredits(ctx context.Context, emailOrUserID, deviceID string, delta int, note string) (int, error) {
	if delta == 0 {
		return 0, errors.New("delta cannot be zero")
	}
	s.writeMu.Lock()
	defer s.writeMu.Unlock()

	now := time.Now().Unix()
	if strings.TrimSpace(note) == "" {
		note = "管理员手动调整积分"
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	if q := strings.TrimSpace(emailOrUserID); q != "" {
		var uid string
		var cur int
		err := tx.QueryRowContext(ctx, `SELECT id, credits FROM users WHERE id = ? OR LOWER(email) = LOWER(?)`, q, q).Scan(&uid, &cur)
		if err != nil {
			return 0, fmt.Errorf("未找到用户 %s", q)
		}
		after := cur + delta
		if after < 0 {
			after = 0
		}
		if _, err := tx.ExecContext(ctx, `UPDATE users SET credits = ? WHERE id = ?`, after, uid); err != nil {
			return 0, err
		}
		_, _ = tx.ExecContext(ctx, `
			INSERT INTO credit_ledger (user_id, kind, delta, balance_after, note, created_at)
			VALUES (?, 'admin_adjust', ?, ?, ?, ?)`, uid, delta, after, note, now)
		return after, tx.Commit()
	}

	if d := strings.TrimSpace(deviceID); d != "" {
		var cur int
		err := tx.QueryRowContext(ctx, `SELECT anon_credits FROM devices WHERE id = ?`, d).Scan(&cur)
		if err != nil {
			return 0, fmt.Errorf("未找到设备 %s", d)
		}
		after := cur + delta
		if after < 0 {
			after = 0
		}
		if _, err := tx.ExecContext(ctx, `UPDATE devices SET anon_credits = ? WHERE id = ?`, after, d); err != nil {
			return 0, err
		}
		_, _ = tx.ExecContext(ctx, `
			INSERT INTO credit_ledger (device_id, kind, delta, balance_after, note, created_at)
			VALUES (?, 'admin_adjust', ?, ?, ?, ?)`, d, delta, after, note, now)
		return after, tx.Commit()
	}
	return 0, errors.New("必须提供邮箱/用户ID 或 设备ID")
}

func (s *Store) AdminUnbindDevice(ctx context.Context, deviceID string) error {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var boundUID sql.NullString
	if err := tx.QueryRowContext(ctx, `SELECT bound_user_id FROM devices WHERE id = ?`, deviceID).Scan(&boundUID); err != nil {
		return ErrNotFound
	}
	_, _ = tx.ExecContext(ctx, `UPDATE devices SET bound_user_id = NULL WHERE id = ?`, deviceID)
	if boundUID.Valid && boundUID.String != "" {
		_, _ = tx.ExecContext(ctx, `UPDATE users SET bound_device_id = NULL WHERE id = ? AND bound_device_id = ?`, boundUID.String, deviceID)
		_, _ = tx.ExecContext(ctx, `DELETE FROM user_sessions WHERE device_id = ?`, deviceID)
	}
	return tx.Commit()
}
