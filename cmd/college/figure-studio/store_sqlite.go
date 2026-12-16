package main

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	_ "modernc.org/sqlite"
)

var (
	ErrNotFound          = errors.New("not found")
	ErrAlreadyTerminated = errors.New("already terminated")
	ErrCodeCooldown      = errors.New("code cooldown")
	ErrInvalidCode       = errors.New("invalid or expired code")
	ErrTooManyActiveJobs = errors.New("too many active jobs")
)

type Store struct {
	db              *sql.DB
	ExternalBilling bool
}

func OpenStore(dbPath string) (*Store, error) {
	if err := os.MkdirAll(filepath.Dir(dbPath), 0o755); err != nil {
		return nil, err
	}
	dsn := dbPath + "?_pragma=journal_mode(WAL)&_pragma=busy_timeout(8000)&_pragma=foreign_keys(ON)&_pragma=synchronous(NORMAL)"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	// Single-writer pool avoids SQLITE_BUSY under concurrent HTTP + worker goroutines.
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)

	s := &Store{db: db}
	if err := s.migrate(context.Background()); err != nil {
		_ = db.Close()
		return nil, err
	}
	return s, nil
}

func (s *Store) Close() error {
	if s == nil || s.db == nil {
		return nil
	}
	return s.db.Close()
}

func (s *Store) DB() *sql.DB { return s.db }

func (s *Store) migrate(ctx context.Context) error {
	schema := `
CREATE TABLE IF NOT EXISTS devices (
	id            TEXT PRIMARY KEY,
	fp_hash       TEXT NOT NULL DEFAULT '',
	first_ip      TEXT NOT NULL DEFAULT '',
	last_ip       TEXT NOT NULL DEFAULT '',
	user_agent    TEXT NOT NULL DEFAULT '',
	bound_user_id TEXT,
	last_seen_at  INTEGER NOT NULL,
	created_at    INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_devices_fp_ip ON devices(fp_hash, last_ip);
CREATE INDEX IF NOT EXISTS idx_devices_bound_user ON devices(bound_user_id);

CREATE TABLE IF NOT EXISTS users (
	id                    TEXT PRIMARY KEY,
	email                 TEXT NOT NULL UNIQUE,
	credits               INTEGER NOT NULL DEFAULT 0,
	frozen_credits        INTEGER NOT NULL DEFAULT 0,
	total_spent_credits   INTEGER NOT NULL DEFAULT 0,
	total_generated_count INTEGER NOT NULL DEFAULT 0,
	bound_device_id       TEXT NOT NULL DEFAULT '',
	register_ip           TEXT NOT NULL DEFAULT '',
	last_login_ip         TEXT NOT NULL DEFAULT '',
	last_seen_at          INTEGER NOT NULL,
	created_at            INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS email_verification_codes (
	id          INTEGER PRIMARY KEY AUTOINCREMENT,
	email       TEXT NOT NULL,
	code_hash   TEXT NOT NULL,
	device_id   TEXT NOT NULL,
	ip          TEXT NOT NULL,
	attempts    INTEGER NOT NULL DEFAULT 0,
	used        INTEGER NOT NULL DEFAULT 0,
	expires_at  INTEGER NOT NULL,
	created_at  INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_email_codes_lookup ON email_verification_codes(email, used, id DESC);

CREATE TABLE IF NOT EXISTS user_sessions (
	token_hash  TEXT PRIMARY KEY,
	user_id     TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	device_id   TEXT NOT NULL,
	ip          TEXT NOT NULL,
	expires_at  INTEGER NOT NULL,
	created_at  INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS credit_ledger (
	id            INTEGER PRIMARY KEY AUTOINCREMENT,
	user_id       TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	device_id     TEXT,
	job_id        TEXT,
	kind          TEXT NOT NULL,
	delta         INTEGER NOT NULL,
	balance_after INTEGER NOT NULL,
	note          TEXT NOT NULL,
	created_at    INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_ledger_user ON credit_ledger(user_id, id DESC);

CREATE TABLE IF NOT EXISTS projects (
	id                   TEXT PRIMARY KEY,
	owner_user_id        TEXT NOT NULL,
	legacy_owner_user_id TEXT NOT NULL DEFAULT '',
	owner_device_id      TEXT NOT NULL,
	title                TEXT NOT NULL,
	skill_id             TEXT NOT NULL,
	latest_version       INTEGER NOT NULL DEFAULT 1,
	created_at           INTEGER NOT NULL,
	updated_at           INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_projects_owner ON projects(owner_user_id, updated_at DESC);

CREATE TABLE IF NOT EXISTS project_versions (
	job_id              TEXT PRIMARY KEY,
	project_id          TEXT NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
	version_num         INTEGER NOT NULL,
	base_version_num    INTEGER,
	owner_user_id       TEXT NOT NULL,
	legacy_owner_user_id TEXT NOT NULL DEFAULT '',
	skill_id            TEXT NOT NULL,
	action_type         TEXT NOT NULL,
	params_json         TEXT NOT NULL DEFAULT '{}',
	user_prompt         TEXT NOT NULL DEFAULT '',
	doc_rel_path        TEXT NOT NULL DEFAULT '',
	status              TEXT NOT NULL,
	reserved_credits    INTEGER NOT NULL DEFAULT 10,
	attempts            INTEGER NOT NULL DEFAULT 0,
	worker_id           TEXT NOT NULL DEFAULT '',
	lease_expires_at    INTEGER NOT NULL DEFAULT 0,
	stage               TEXT NOT NULL DEFAULT '',
	pct                 INTEGER NOT NULL DEFAULT 0,
	logs_json           TEXT NOT NULL DEFAULT '[]',
	agy_conversation_id TEXT NOT NULL DEFAULT '',
	main_image_file     TEXT NOT NULL DEFAULT '',
	thumb_file          TEXT NOT NULL DEFAULT '',
	svg_file            TEXT NOT NULL DEFAULT '',
	pptx_file           TEXT NOT NULL DEFAULT '',
	compiled_prompt     TEXT NOT NULL DEFAULT '',
	qa_report_json      TEXT NOT NULL DEFAULT '',
	width               INTEGER NOT NULL DEFAULT 0,
	height              INTEGER NOT NULL DEFAULT 0,
	error_msg           TEXT NOT NULL DEFAULT '',
	cancel_requested    INTEGER NOT NULL DEFAULT 0,
	created_at          INTEGER NOT NULL,
	updated_at          INTEGER NOT NULL,
	completed_at        INTEGER NOT NULL DEFAULT 0
);
CREATE INDEX IF NOT EXISTS idx_versions_queue ON project_versions(status, lease_expires_at, created_at);
CREATE INDEX IF NOT EXISTS idx_versions_project ON project_versions(project_id, version_num DESC);
CREATE INDEX IF NOT EXISTS idx_versions_owner ON project_versions(owner_user_id, created_at DESC);
`
	_, err := s.db.ExecContext(ctx, schema)
	if err != nil {
		return err
	}
	_, _ = s.db.ExecContext(ctx, `ALTER TABLE projects ADD COLUMN legacy_owner_user_id TEXT NOT NULL DEFAULT ''`)
	_, _ = s.db.ExecContext(ctx, `ALTER TABLE project_versions ADD COLUMN legacy_owner_user_id TEXT NOT NULL DEFAULT ''`)
	return s.ensureProjectsNoUserFK(ctx)
}

func (s *Store) ensureProjectsNoUserFK(ctx context.Context) error {
	var createSQL string
	if err := s.db.QueryRowContext(ctx, `SELECT sql FROM sqlite_master WHERE type='table' AND name='projects'`).Scan(&createSQL); err != nil {
		return nil
	}
	if !strings.Contains(strings.ToUpper(createSQL), "REFERENCES USERS") {
		return nil
	}
	_, _ = s.db.ExecContext(ctx, `PRAGMA foreign_keys = OFF`)
	defer func() { _, _ = s.db.ExecContext(ctx, `PRAGMA foreign_keys = ON`) }()

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `
		CREATE TABLE projects_v2 (
			id                   TEXT PRIMARY KEY,
			owner_user_id        TEXT NOT NULL,
			legacy_owner_user_id TEXT NOT NULL DEFAULT '',
			owner_device_id      TEXT NOT NULL DEFAULT '',
			title                TEXT NOT NULL,
			skill_id             TEXT NOT NULL,
			latest_version       INTEGER NOT NULL DEFAULT 1,
			created_at           INTEGER NOT NULL,
			updated_at           INTEGER NOT NULL
		)`); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO projects_v2 (id, owner_user_id, legacy_owner_user_id, owner_device_id, title, skill_id, latest_version, created_at, updated_at)
		SELECT id, owner_user_id, COALESCE(legacy_owner_user_id, ''), owner_device_id, title, skill_id, latest_version, created_at, updated_at
		FROM projects`); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DROP TABLE projects`); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `ALTER TABLE projects_v2 RENAME TO projects`); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `CREATE INDEX IF NOT EXISTS idx_projects_owner ON projects(owner_user_id, updated_at DESC)`); err != nil {
		return err
	}
	return tx.Commit()
}

func newID(prefix string) string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return fmt.Sprintf("%s_%s", prefix, hex.EncodeToString(b))
}

func sanitizeFPHash(raw string) string {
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
