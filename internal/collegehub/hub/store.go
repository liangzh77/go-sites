package hub

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"math/big"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	_ "modernc.org/sqlite"
)

var (
	ErrNotFound         = errors.New("not found")
	ErrCodeCooldown     = errors.New("verification code cooldown active")
	ErrInvalidCode      = errors.New("invalid or expired verification code")
	ErrInvalidTicket    = errors.New("invalid or expired auth ticket")
	ErrUserDeactivated  = errors.New("user is deactivated")
	ErrUserDeleted      = errors.New("user is deleted")
	ErrAlreadyActive    = errors.New("user is already active")
	ErrInvalidEmail     = errors.New("invalid email address")
	ErrOrderNotFound    = errors.New("order not found")
	ErrRedeemInvalid    = errors.New("invalid or used redeem code")
	ErrRefundNotAllowed = errors.New("order cannot be refunded")
	ErrInvalidAmount    = errors.New("invalid amount")

	reEmail = regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)
)

// Priority ordering for same expires_at (smaller number is consumed FIRST).
const (
	PriorityTrialOrCompensate = 10
	PriorityMonthlySub        = 20
	PriorityLegacyOrAdmin     = 30
	PriorityCreditPack        = 40
)

// ShanghaiLoc returns Asia/Shanghai timezone, falling back to fixed UTC+8 if tzdata is missing.
func ShanghaiLoc() *time.Location {
	loc, err := time.LoadLocation("Asia/Shanghai")
	if err != nil {
		return time.FixedZone("CST", 8*3600)
	}
	return loc
}

// FormatBJ formats a Unix timestamp in Beijing time (Asia/Shanghai).
func FormatBJ(unixSec int64) string {
	if unixSec <= 0 {
		return ""
	}
	return time.Unix(unixSec, 0).In(ShanghaiLoc()).Format("2006-01-02 15:04")
}

// AddAnchoredMonths adds n calendar months in Asia/Shanghai anchored to anchorDay (1..31).
// If the target month has fewer days than anchorDay, the last day of that month is used.
func AddAnchoredMonths(base time.Time, anchorDay int, months int) time.Time {
	loc := ShanghaiLoc()
	t := base.In(loc)
	if anchorDay < 1 {
		anchorDay = t.Day()
	}
	if anchorDay > 31 {
		anchorDay = 31
	}
	y, m, _ := t.Date()
	totalMonths := int(m) - 1 + months
	ny := y + totalMonths/12
	nm := time.Month(totalMonths%12 + 1)
	if totalMonths < 0 {
		// Handle negative months safely just in case.
		ny = y + (totalMonths-11)/12
		nm = time.Month(((totalMonths%12)+12)%12 + 1)
	}
	lastDay := daysInMonth(ny, nm)
	day := anchorDay
	if day > lastDay {
		day = lastDay
	}
	return time.Date(ny, nm, day, t.Hour(), t.Minute(), t.Second(), 0, loc)
}

func daysInMonth(year int, month time.Month) int {
	return time.Date(year, month+1, 0, 0, 0, 0, 0, time.UTC).Day()
}

type Store struct {
	db      *sql.DB
	dbPath  string
	mu      sync.Mutex
	NowFunc func() time.Time
}

func (s *Store) Now() time.Time {
	if s != nil && s.NowFunc != nil {
		return s.NowFunc()
	}
	return time.Now()
}

func (s *Store) DB() *sql.DB { return s.db }

func (s *Store) DBPath() string { return s.dbPath }

func (s *Store) Close() error {
	if s == nil || s.db == nil {
		return nil
	}
	return s.db.Close()
}

const hubSchemaSQL = `
CREATE TABLE IF NOT EXISTS users (
	id             TEXT PRIMARY KEY,
	email          TEXT NOT NULL UNIQUE,
	status         TEXT NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'deactivated', 'deleted')),
	trial_claimed  INTEGER NOT NULL DEFAULT 0,
	deactivated_at INTEGER NOT NULL DEFAULT 0,
	recovered_at   INTEGER NOT NULL DEFAULT 0,
	deleted_at     INTEGER NOT NULL DEFAULT 0,
	register_ip    TEXT NOT NULL DEFAULT '',
	last_login_ip  TEXT NOT NULL DEFAULT '',
	last_seen_at   INTEGER NOT NULL,
	created_at     INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_hub_users_status ON users(status, created_at DESC);

CREATE TABLE IF NOT EXISTS user_legacy_links (
	app_id           TEXT NOT NULL,
	legacy_user_id   TEXT NOT NULL,
	user_id          TEXT NOT NULL REFERENCES users(id),
	legacy_email     TEXT NOT NULL DEFAULT '',
	migrated_credits INTEGER NOT NULL DEFAULT 0,
	migrated_at      INTEGER NOT NULL,
	PRIMARY KEY (app_id, legacy_user_id)
);
CREATE INDEX IF NOT EXISTS idx_hub_legacy_user ON user_legacy_links(user_id);

CREATE TABLE IF NOT EXISTS devices (
	id                  TEXT PRIMARY KEY,
	fp_hash             TEXT NOT NULL DEFAULT '',
	hw_hash             TEXT NOT NULL DEFAULT '',
	first_ip            TEXT NOT NULL DEFAULT '',
	last_ip             TEXT NOT NULL DEFAULT '',
	user_agent          TEXT NOT NULL DEFAULT '',
	legacy_ps_device_id TEXT NOT NULL DEFAULT '',
	created_at          INTEGER NOT NULL,
	last_seen_at        INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_hub_devices_fp ON devices(fp_hash);

CREATE TABLE IF NOT EXISTS device_trial_claims (
	device_id          TEXT PRIMARY KEY,
	fp_hash            TEXT NOT NULL DEFAULT '',
	claimed_by_user_id TEXT NOT NULL,
	granted_credits    INTEGER NOT NULL,
	claimed_ip         TEXT NOT NULL DEFAULT '',
	claimed_at         INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_hub_trial_fp ON device_trial_claims(fp_hash);

-- Guest searches consume the same lifetime offer as registration. Store
-- only the query digest, never a visitor's raw search terms.
CREATE TABLE IF NOT EXISTS guest_radar_usage (
	device_id  TEXT NOT NULL REFERENCES devices(id),
	fp_hash    TEXT NOT NULL,
	query_hash TEXT NOT NULL,
	credits    INTEGER NOT NULL CHECK (credits >= 0),
	used_at    INTEGER NOT NULL,
	PRIMARY KEY (device_id, query_hash, used_at)
);
CREATE INDEX IF NOT EXISTS idx_guest_radar_fp ON guest_radar_usage(fp_hash);
CREATE INDEX IF NOT EXISTS idx_guest_radar_time ON guest_radar_usage(used_at);

CREATE TABLE IF NOT EXISTS user_sessions (
	token_hash TEXT PRIMARY KEY,
	user_id    TEXT NOT NULL REFERENCES users(id),
	device_id  TEXT NOT NULL DEFAULT '',
	ip         TEXT NOT NULL DEFAULT '',
	user_agent TEXT NOT NULL DEFAULT '',
	expires_at INTEGER NOT NULL,
	revoked_at INTEGER NOT NULL DEFAULT 0,
	created_at INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_hub_sessions_user ON user_sessions(user_id, revoked_at);

CREATE TABLE IF NOT EXISTS email_verification_codes (
	id         INTEGER PRIMARY KEY AUTOINCREMENT,
	email      TEXT NOT NULL,
	purpose    TEXT NOT NULL DEFAULT 'login',
	code_hash  TEXT NOT NULL,
	device_id  TEXT NOT NULL DEFAULT '',
	ip         TEXT NOT NULL DEFAULT '',
	attempts   INTEGER NOT NULL DEFAULT 0,
	used       INTEGER NOT NULL DEFAULT 0,
	expires_at INTEGER NOT NULL,
	created_at INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_hub_codes_lookup ON email_verification_codes(email, purpose, used, id DESC);

CREATE TABLE IF NOT EXISTS auth_tickets (
	token_hash TEXT PRIMARY KEY,
	kind       TEXT NOT NULL CHECK (kind IN ('register', 'recover', 'deactivate', 'delete')),
	email      TEXT NOT NULL,
	user_id    TEXT NOT NULL DEFAULT '',
	device_id  TEXT NOT NULL DEFAULT '',
	return_to  TEXT NOT NULL DEFAULT '/college/',
	used       INTEGER NOT NULL DEFAULT 0,
	expires_at INTEGER NOT NULL,
	created_at INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS credit_grants (
	id                TEXT PRIMARY KEY,
	user_id           TEXT NOT NULL REFERENCES users(id),
	source_type       TEXT NOT NULL CHECK (source_type IN ('trial_gift', 'monthly_sub', 'credit_pack', 'legacy_migration', 'compensate', 'admin_adjust')),
	source_ref_id     TEXT NOT NULL,
	initial_credits   INTEGER NOT NULL,
	available_credits INTEGER NOT NULL,
	frozen_credits    INTEGER NOT NULL DEFAULT 0,
	consumed_credits  INTEGER NOT NULL DEFAULT 0,
	expired_credits   INTEGER NOT NULL DEFAULT 0,
	revoked_credits   INTEGER NOT NULL DEFAULT 0,
	expires_at        INTEGER,
	priority          INTEGER NOT NULL DEFAULT 30,
	status            TEXT NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'exhausted', 'expired', 'revoked')),
	note              TEXT NOT NULL DEFAULT '',
	created_at        INTEGER NOT NULL,
	updated_at        INTEGER NOT NULL,
	UNIQUE(source_type, source_ref_id)
);
CREATE INDEX IF NOT EXISTS idx_hub_grants_user_active ON credit_grants(user_id, status, expires_at, priority, created_at);
CREATE INDEX IF NOT EXISTS idx_hub_grants_expiry ON credit_grants(status, expires_at);

CREATE TABLE IF NOT EXISTS credit_reservations (
	id             TEXT PRIMARY KEY,
	task_id        TEXT NOT NULL UNIQUE,
	user_id        TEXT NOT NULL REFERENCES users(id),
	app_id         TEXT NOT NULL,
	action_type    TEXT NOT NULL,
	total_credits  INTEGER NOT NULL,
	price_snapshot INTEGER NOT NULL,
	status         TEXT NOT NULL CHECK (status IN ('reserved', 'settled', 'released')),
	note           TEXT NOT NULL DEFAULT '',
	created_at     INTEGER NOT NULL,
	finalized_at   INTEGER NOT NULL DEFAULT 0
);
CREATE INDEX IF NOT EXISTS idx_hub_res_user ON credit_reservations(user_id, status, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_hub_res_finalized ON credit_reservations(status, finalized_at);

CREATE TABLE IF NOT EXISTS credit_reservation_items (
	id             INTEGER PRIMARY KEY AUTOINCREMENT,
	reservation_id TEXT NOT NULL REFERENCES credit_reservations(id) ON DELETE CASCADE,
	grant_id       TEXT NOT NULL REFERENCES credit_grants(id),
	amount         INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_hub_res_items_res ON credit_reservation_items(reservation_id);

CREATE TABLE IF NOT EXISTS credit_ledger (
	id              INTEGER PRIMARY KEY AUTOINCREMENT,
	user_id         TEXT NOT NULL,
	app_id          TEXT NOT NULL DEFAULT 'college-hub',
	kind            TEXT NOT NULL CHECK (kind IN ('grant', 'consume', 'refund_task', 'expire', 'order_refund', 'admin_adjust', 'compensate')),
	delta           INTEGER NOT NULL,
	available_after INTEGER NOT NULL,
	ref_id          TEXT NOT NULL DEFAULT '',
	operator        TEXT NOT NULL DEFAULT '',
	note            TEXT NOT NULL DEFAULT '',
	created_at      INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_hub_ledger_user ON credit_ledger(user_id, id DESC);
CREATE INDEX IF NOT EXISTS idx_hub_ledger_app ON credit_ledger(app_id, kind, created_at DESC);

CREATE TABLE IF NOT EXISTS pricing_rules (
	app_id      TEXT NOT NULL,
	action_type TEXT NOT NULL,
	credits     INTEGER NOT NULL,
	label       TEXT NOT NULL DEFAULT '',
	version     INTEGER NOT NULL DEFAULT 1,
	updated_at  INTEGER NOT NULL,
	PRIMARY KEY (app_id, action_type)
);

CREATE TABLE IF NOT EXISTS products (
	id              TEXT PRIMARY KEY,
	product_type    TEXT NOT NULL CHECK (product_type IN ('monthly_sub', 'credit_pack')),
	name            TEXT NOT NULL,
	description     TEXT NOT NULL DEFAULT '',
	amount_fen      INTEGER NOT NULL,
	credits_amount  INTEGER NOT NULL,
	duration_months INTEGER NOT NULL DEFAULT 0,
	enabled         INTEGER NOT NULL DEFAULT 1,
	sort_order      INTEGER NOT NULL DEFAULT 0,
	updated_at      INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS hub_settings (
	key        TEXT PRIMARY KEY,
	value      TEXT NOT NULL,
	updated_at INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS orders (
	id               TEXT PRIMARY KEY,
	user_id          TEXT NOT NULL REFERENCES users(id),
	product_id       TEXT NOT NULL,
	product_type     TEXT NOT NULL,
	product_name     TEXT NOT NULL,
	amount_fen       INTEGER NOT NULL,
	credits_amount   INTEGER NOT NULL,
	pay_channel      TEXT NOT NULL,
	channel_trade_no TEXT NOT NULL DEFAULT '',
	status           TEXT NOT NULL CHECK (status IN ('pending', 'paid', 'closed', 'refunded')),
	return_to        TEXT NOT NULL DEFAULT '/college/',
	paid_at          INTEGER NOT NULL DEFAULT 0,
	refunded_at      INTEGER NOT NULL DEFAULT 0,
	refund_reason    TEXT NOT NULL DEFAULT '',
	created_at       INTEGER NOT NULL,
	updated_at       INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_hub_orders_user ON orders(user_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_hub_orders_status ON orders(status, created_at DESC);
CREATE UNIQUE INDEX IF NOT EXISTS idx_hub_waffo_trade ON orders(channel_trade_no)
	WHERE pay_channel='waffo' AND channel_trade_no<>'';

CREATE TABLE IF NOT EXISTS subscriptions (
	id                    TEXT PRIMARY KEY,
	user_id               TEXT NOT NULL UNIQUE REFERENCES users(id),
	product_id            TEXT NOT NULL,
	status                TEXT NOT NULL CHECK (status IN ('active', 'expired', 'canceled')),
	auto_renew            INTEGER NOT NULL DEFAULT 0,
	channel_agreement_no  TEXT NOT NULL DEFAULT '',
	anchor_day            INTEGER NOT NULL,
	current_period_start  INTEGER NOT NULL,
	current_period_end    INTEGER NOT NULL,
	monthly_credits_quota INTEGER NOT NULL DEFAULT 500,
	created_at            INTEGER NOT NULL,
	updated_at            INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS subscription_periods (
	id              TEXT PRIMARY KEY,
	subscription_id TEXT NOT NULL REFERENCES subscriptions(id),
	user_id         TEXT NOT NULL REFERENCES users(id),
	order_id        TEXT NOT NULL UNIQUE REFERENCES orders(id),
	period_start    INTEGER NOT NULL,
	period_end      INTEGER NOT NULL,
	credits_granted INTEGER NOT NULL,
	grant_id        TEXT NOT NULL,
	status          TEXT NOT NULL CHECK (status IN ('active', 'expired', 'refunded')),
	created_at      INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS redeem_codes (
	code               TEXT PRIMARY KEY,
	batch_id           TEXT NOT NULL,
	product_id         TEXT NOT NULL,
	status             TEXT NOT NULL DEFAULT 'unused' CHECK (status IN ('unused', 'redeemed', 'revoked')),
	redeemed_by_user_id TEXT NOT NULL DEFAULT '',
	order_id           TEXT NOT NULL DEFAULT '',
	note               TEXT NOT NULL DEFAULT '',
	expires_at         INTEGER,
	created_by         TEXT NOT NULL DEFAULT 'admin',
	created_at         INTEGER NOT NULL,
	redeemed_at        INTEGER NOT NULL DEFAULT 0
);
CREATE INDEX IF NOT EXISTS idx_hub_redeem_batch ON redeem_codes(batch_id, status);
`

// OpenStore opens or creates college_hub.db in WAL mode with single-writer serialization.
func OpenStore(dbPath string) (*Store, error) {
	if dir := filepath.Dir(dbPath); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, fmt.Errorf("create hub db dir: %w", err)
		}
	}
	dsn := "file:" + filepath.ToSlash(dbPath) +
		"?_pragma=journal_mode(WAL)" +
		"&_pragma=busy_timeout(8000)" +
		"&_pragma=foreign_keys(ON)" +
		"&_pragma=synchronous(NORMAL)"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	// Single-writer connection pool ensures clean transaction serialization without SQLITE_BUSY.
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)

	if _, err := db.Exec(hubSchemaSQL); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("init hub schema: %w", err)
	}
	st := &Store{db: db, dbPath: dbPath}
	if err := st.upgradeCreditUnit(context.Background()); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("upgrade credit unit: %w", err)
	}
	if err := st.applyCurrentCatalog(context.Background()); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("apply current catalog: %w", err)
	}
	if err := st.seedDefaults(context.Background()); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("seed defaults: %w", err)
	}
	return st, nil
}

func (s *Store) seedDefaults(ctx context.Context) error {
	now := s.Now().Unix()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Issuance per device and site-wide daily consumption are independent.
	if _, err := tx.ExecContext(ctx, `
		INSERT OR IGNORE INTO hub_settings (key, value, updated_at) VALUES ('daily_trial_limit', '1000', ?)`, now); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT OR IGNORE INTO hub_settings (key, value, updated_at) VALUES ('trial_gift_credits', '300', ?)`, now); err != nil {
		return err
	}

	// Marker for the one-time credit-unit upgrade in upgradeCreditUnit, so that
	// a database created after the switch never gets scaled twice.
	if _, err := tx.ExecContext(ctx, `
		INSERT OR IGNORE INTO hub_settings (key, value, updated_at) VALUES ('credit_unit_fen', '1', ?)`, now); err != nil {
		return err
	}

	// Retire grant decoding from billable actions without changing past ledger entries
	// or the administrator's price for a keyword search.
	const radarQueryLabel = "国自然雷达（按关键词检索，30 分钟内筛选、翻页和复查免费）"
	if _, err := tx.ExecContext(ctx, `DELETE FROM pricing_rules WHERE app_id = 'nsfc-radar' AND action_type = 'decode_grant'`); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE pricing_rules SET label = ?, updated_at = ?
		WHERE app_id = 'nsfc-radar' AND action_type = 'query' AND label = ?`,
		radarQueryLabel, now, "国自然雷达（新检索条件，30分钟内同条件翻页免费）"); err != nil {
		return err
	}

	// Default pricing_rules for the 4 tools.
	rules := []struct {
		appID   string
		action  string
		credits int
		label   string
	}{
		{"citation-check", "verify", 30, "论文引用核查（单次核查报告）"},
		{"nsfc-radar", "query", 10, radarQueryLabel},
		{"figure-studio", "generate", 100, "科研插画（新建生图）"},
		{"figure-studio", "revise", 100, "科研插画（微调修订）"},
		{"poster-studio", "generate", 100, "学术海报（新建排版，含PDF与源码包）"},
		{"poster-studio", "revise", 100, "学术海报（基于历史版本微调）"},
	}
	for _, r := range rules {
		if _, err := tx.ExecContext(ctx, `
			INSERT OR IGNORE INTO pricing_rules (app_id, action_type, credits, label, version, updated_at)
			VALUES (?, ?, ?, ?, 1, ?)`, r.appID, r.action, r.credits, r.label, now); err != nil {
			return err
		}
	}

	// Default products (amounts stored in integer fen).
	products := []struct {
		id      string
		ptype   string
		name    string
		desc    string
		fen     int
		credits int
		months  int
		sortOrd int
	}{
		{"sub_monthly", "monthly_sub", "科研月度订阅", "1 个自然月有效 · 可续期叠加", 4900, 10000, 1, 10},
		{"pack_small", "credit_pack", "小积分包", "永久有效 · 四款工具通用", 1000, 1000, 0, 20},
		{"pack_large", "credit_pack", "大积分包", "永久有效 · 四款工具通用", 5000, 5000, 0, 30},
	}
	for _, p := range products {
		if _, err := tx.ExecContext(ctx, `
			INSERT OR IGNORE INTO products (id, product_type, name, description, amount_fen, credits_amount, duration_months, enabled, sort_order, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, 1, ?, ?)`,
			p.id, p.ptype, p.name, p.desc, p.fen, p.credits, p.months, p.sortOrd, now); err != nil {
			return err
		}
	}

	return tx.Commit()
}

// upgradeCreditUnit moves an existing database onto the "1 fen = 1 credit" unit
// exactly once. Prices, grants, reservations, ledger rows and orders are all
// multiplied by 10 together, so balances keep the same purchasing power and the
// real money cost of every action is unchanged.
//
// A database created after the switch already seeds products and pricing at the
// new scale and carries the credit_unit_fen marker, so this returns immediately.
func (s *Store) upgradeCreditUnit(ctx context.Context) error {
	var marker string
	err := s.db.QueryRowContext(ctx, `SELECT value FROM hub_settings WHERE key = 'credit_unit_fen'`).Scan(&marker)
	if err == nil {
		return nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	// Nothing seeded yet: a brand new database, seedDefaults will write the new unit.
	var pricingRows int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM pricing_rules`).Scan(&pricingRows); err != nil {
		return err
	}
	if pricingRows == 0 {
		return nil
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	now := s.Now().Unix()
	stmts := []struct {
		query string
		args  []any
	}{
		{`UPDATE pricing_rules SET credits = credits * 10, version = version + 1, updated_at = ?`, []any{now}},
		{`UPDATE products SET credits_amount = credits_amount * 10, updated_at = ?`, []any{now}},
		{`UPDATE hub_settings SET value = CAST(CAST(value AS INTEGER) * 10 AS TEXT), updated_at = ? WHERE key = 'trial_gift_credits'`, []any{now}},
		{`UPDATE credit_grants SET initial_credits = initial_credits * 10, available_credits = available_credits * 10,
			frozen_credits = frozen_credits * 10, consumed_credits = consumed_credits * 10,
			expired_credits = expired_credits * 10, revoked_credits = revoked_credits * 10, updated_at = ?`, []any{now}},
		{`UPDATE credit_reservations SET total_credits = total_credits * 10, price_snapshot = price_snapshot * 10`, nil},
		{`UPDATE credit_reservation_items SET amount = amount * 10`, nil},
		{`UPDATE credit_ledger SET delta = delta * 10, available_after = available_after * 10`, nil},
		{`UPDATE orders SET credits_amount = credits_amount * 10`, nil},
	}
	for _, st := range stmts {
		if _, err := tx.ExecContext(ctx, st.query, st.args...); err != nil {
			return err
		}
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO hub_settings (key, value, updated_at) VALUES ('credit_unit_fen', '1', ?)
		ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_at = excluded.updated_at`, now); err != nil {
		return err
	}
	return tx.Commit()
}

// applyCurrentCatalog rewrites the three built-in products to the current price
// list exactly once per database. Prices are money-facing, so the numbers live
// here and in seedDefaults only; admins can still edit them afterwards from the
// operations console without the next start overwriting their change.
func (s *Store) applyCurrentCatalog(ctx context.Context) error {
	const marker = "catalog_2026_12_concise_copy"
	var existing string
	err := s.db.QueryRowContext(ctx, `SELECT value FROM hub_settings WHERE key = ?`, marker).Scan(&existing)
	if err == nil {
		return nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return err
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	now := s.Now().Unix()
	catalog := []struct {
		id      string
		name    string
		desc    string
		fen     int
		credits int
		months  int
	}{
		{"sub_monthly", "科研月度订阅", "1 个自然月有效 · 可续期叠加", 4900, 10000, 1},
		{"pack_small", "小积分包", "永久有效 · 四款工具通用", 1000, 1000, 0},
		{"pack_large", "大积分包", "永久有效 · 四款工具通用", 5000, 5000, 0},
	}
	for _, c := range catalog {
		if _, err := tx.ExecContext(ctx, `
			UPDATE products
			SET name = ?, description = ?, amount_fen = ?, credits_amount = ?, duration_months = ?, updated_at = ?
			WHERE id = ?`, c.name, c.desc, c.fen, c.credits, c.months, now, c.id); err != nil {
			return err
		}
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO hub_settings (key, value, updated_at) VALUES (?, '1', ?)`, marker, now); err != nil {
		return err
	}
	return tx.Commit()
}

func newID(prefix string) string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return fmt.Sprintf("%s_%s", prefix, hex.EncodeToString(b))
}

func NewRandomToken(nBytes int) string {
	if nBytes <= 0 {
		nBytes = 32
	}
	b := make([]byte, nBytes)
	_, _ = rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}

func NewSixDigitCode() string {
	n, err := rand.Int(rand.Reader, big.NewInt(1000000))
	if err != nil {
		return "384920"
	}
	return fmt.Sprintf("%06d", n.Int64())
}

func HashToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

func NormalizeEmail(raw string) (string, error) {
	email := strings.ToLower(strings.TrimSpace(raw))
	if !reEmail.MatchString(email) || len(email) > 120 {
		return "", ErrInvalidEmail
	}
	return email, nil
}

func MaskEmail(email string) string {
	parts := strings.SplitN(email, "@", 2)
	if len(parts) != 2 {
		return email
	}
	local, dom := parts[0], parts[1]
	if len(local) <= 2 {
		return local[:1] + "***@" + dom
	}
	return local[:2] + "***@" + dom
}

func sanitizeHash(raw string) string {
	s := strings.ToLower(strings.TrimSpace(raw))
	if len(s) > 128 {
		s = s[:128]
	}
	var out strings.Builder
	for _, r := range s {
		if (r >= '0' && r <= '9') || (r >= 'a' && r <= 'f') || r == '-' || r == '_' {
			out.WriteRune(r)
		}
	}
	return out.String()
}

func truncateStr(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max]
}
