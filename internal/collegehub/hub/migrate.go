package hub

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/liangzh77/go-sites/internal/collegehub"
	_ "modernc.org/sqlite"
)

// legacyCreditScale converts legacy per-app balances (old unit) into the unified
// 1 fen = 1 credit unit used by the hub today.
const legacyCreditScale = 10

type MigrateLegacyOptions struct {
	FigureDBPath    string
	PosterDBPath    string
	BackupDir       string
	DryRun          bool
	AllowActiveJobs bool
}

type MigrateLegacyReport struct {
	DryRun                   bool           `json:"dryRun"`
	FigureBackupPath         string         `json:"figureBackupPath,omitempty"`
	PosterBackupPath         string         `json:"posterBackupPath,omitempty"`
	MergedUsers              int            `json:"mergedUsers"`
	LegacyLinksCreated       int            `json:"legacyLinksCreated"`
	LegacyDevicesMarked      int            `json:"legacyDevicesMarked"`
	PreFigureCreditsTotal    int            `json:"preFigureCreditsTotal"`
	PrePosterCreditsTotal    int            `json:"prePosterCreditsTotal"`
	PostMigratedCreditsTotal int            `json:"postMigratedCreditsTotal"`
	FigureProjectsRebound    int            `json:"figureProjectsRebound"`
	PosterProjectsRebound    int            `json:"posterProjectsRebound"`
	PerEmailProjectChecks    map[string]int `json:"perEmailProjectChecks"`
	ReconciliationPassed     bool           `json:"reconciliationPassed"`
}

type legacyUserRow struct {
	appID        string
	legacyID     string
	email        string
	credits      int
	frozen       int
	boundDevID   string
	registerIP   string
	lastLoginIP  string
	createdAt    int64
	projectCount int
}

type legacyDeviceRow struct {
	appID        string
	deviceID     string
	fpHash       string
	hwHash       string
	firstIP      string
	lastIP       string
	boundUserID  string
	trialGranted int
}

// MigrateLegacy merges legacy users & available credits from figure-studio and poster-studio
// into college_hub.db (scaled permanent legacy_migration grants), marks legacy users/devices as
// trial-claimed, rebinds projects/project_versions to unified usr_... IDs (saving original IDs
// in legacy_owner_user_id), and runs strict reconciliation assertions.
func (s *Store) MigrateLegacy(ctx context.Context, opts MigrateLegacyOptions) (*MigrateLegacyReport, error) {
	rep := &MigrateLegacyReport{
		DryRun:                opts.DryRun,
		PerEmailProjectChecks: map[string]int{},
	}

	var figDB, posDB *sql.DB
	var err error
	openLegacy := func(p string) (*sql.DB, error) {
		if strings.TrimSpace(p) == "" {
			return nil, nil
		}
		if _, err := os.Stat(p); err != nil {
			return nil, fmt.Errorf("legacy db %s: %w", p, err)
		}
		dsn := "file:" + filepath.ToSlash(p) + "?_pragma=busy_timeout(8000)&_pragma=foreign_keys(OFF)"
		db, err := sql.Open("sqlite", dsn)
		if err != nil {
			return nil, err
		}
		db.SetMaxOpenConns(1)
		return db, nil
	}

	if opts.FigureDBPath != "" {
		figDB, err = openLegacy(opts.FigureDBPath)
		if err != nil {
			return nil, err
		}
		defer figDB.Close()
	}
	if opts.PosterDBPath != "" {
		posDB, err = openLegacy(opts.PosterDBPath)
		if err != nil {
			return nil, err
		}
		defer posDB.Close()
	}

	// Step 0: Pre-flight check for in-flight jobs or frozen credits unless explicitly overridden.
	if !opts.AllowActiveJobs {
		if err := checkNoActiveLegacyJobs(ctx, figDB, collegehub.AppFigureStudio); err != nil {
			return nil, err
		}
		if err := checkNoActiveLegacyJobs(ctx, posDB, collegehub.AppPosterStudio); err != nil {
			return nil, err
		}
	}

	// Step 1: Hot backup snapshots using VACUUM INTO before any mutation.
	if !opts.DryRun {
		backupDir := opts.BackupDir
		if backupDir == "" {
			backupDir = filepath.Join(filepath.Dir(s.dbPath), "backups")
		}
		if err := os.MkdirAll(backupDir, 0o755); err != nil {
			return nil, fmt.Errorf("create backup dir: %w", err)
		}
		ts := time.Now().Format("20060102-150405")
		if figDB != nil {
			bp := filepath.Join(backupDir, fmt.Sprintf("figure-pre-migrate-%s.db", ts))
			if err := vacuumInto(ctx, figDB, bp); err != nil {
				return nil, fmt.Errorf("backup figure db: %w", err)
			}
			rep.FigureBackupPath = bp
		}
		if posDB != nil {
			bp := filepath.Join(backupDir, fmt.Sprintf("poster-pre-migrate-%s.db", ts))
			if err := vacuumInto(ctx, posDB, bp); err != nil {
				return nil, fmt.Errorf("backup poster db: %w", err)
			}
			rep.PosterBackupPath = bp
		}
	}

	// Step 2: Read all legacy users & devices from both DBs.
	byEmail := map[string][]legacyUserRow{}
	var allDevices []legacyDeviceRow

	readUsers := func(db *sql.DB, appID string) (int, error) {
		if db == nil {
			return 0, nil
		}
		rows, err := db.QueryContext(ctx, `
			SELECT id, email, credits, frozen_credits, COALESCE(bound_device_id, ''), register_ip, last_login_ip, created_at
			FROM users`)
		if err != nil {
			return 0, fmt.Errorf("read %s users: %w", appID, err)
		}
		defer rows.Close()
		totalCredits := 0
		var list []legacyUserRow
		for rows.Next() {
			var r legacyUserRow
			r.appID = appID
			if err := rows.Scan(&r.legacyID, &r.email, &r.credits, &r.frozen, &r.boundDevID, &r.registerIP, &r.lastLoginIP, &r.createdAt); err != nil {
				return 0, err
			}
			// Legacy apps stored balances in the old 10x-smaller unit. The unified hub
			// now uses 1 fen = 1 credit, so imported credits scale with it and keep the
			// same purchasing power. Applied once, at read time, before reconciliation.
			r.credits *= legacyCreditScale
			r.frozen *= legacyCreditScale
			r.email = strings.ToLower(strings.TrimSpace(r.email))
			if r.email == "" {
				continue
			}
			if r.credits > 0 {
				totalCredits += r.credits
			}
			list = append(list, r)
		}
		rows.Close()

		projCols, err := tableColumns(ctx, db, "projects")
		if err != nil {
			return 0, fmt.Errorf("inspect %s projects columns: %w", appID, err)
		}
		hasLegacyOwnerCol := projCols["legacy_owner_user_id"]

		for i := range list {
			if hasLegacyOwnerCol {
				_ = db.QueryRowContext(ctx, `
					SELECT COUNT(*) FROM projects
					WHERE (owner_user_id = ? AND COALESCE(legacy_owner_user_id, '') = '')
					   OR legacy_owner_user_id = ?`, list[i].legacyID, list[i].legacyID).Scan(&list[i].projectCount)
			} else {
				_ = db.QueryRowContext(ctx, `SELECT COUNT(*) FROM projects WHERE owner_user_id = ?`, list[i].legacyID).Scan(&list[i].projectCount)
			}
			byEmail[list[i].email] = append(byEmail[list[i].email], list[i])
		}
		return totalCredits, nil
	}

	readDevices := func(db *sql.DB, appID string) error {
		if db == nil {
			return nil
		}
		cols, err := tableColumns(ctx, db, "devices")
		if err != nil {
			return fmt.Errorf("inspect %s devices columns: %w", appID, err)
		}
		if len(cols) == 0 {
			return nil
		}
		colOrEmpty := func(name string) string {
			if cols[name] {
				return fmt.Sprintf("COALESCE(%s, '')", name)
			}
			return "''"
		}
		colOrZero := func(name string) string {
			if cols[name] {
				return fmt.Sprintf("COALESCE(%s, 0)", name)
			}
			return "0"
		}
		q := fmt.Sprintf(
			`SELECT id, %s, %s, %s, %s, %s, %s FROM devices`,
			colOrEmpty("fp_hash"),
			colOrEmpty("hw_hash"),
			colOrEmpty("first_ip"),
			colOrEmpty("last_ip"),
			colOrEmpty("bound_user_id"),
			colOrZero("trial_granted"),
		)
		rows, err := db.QueryContext(ctx, q)
		if err != nil {
			return fmt.Errorf("read %s devices: %w", appID, err)
		}
		defer rows.Close()
		for rows.Next() {
			var d legacyDeviceRow
			d.appID = appID
			if err := rows.Scan(&d.deviceID, &d.fpHash, &d.hwHash, &d.firstIP, &d.lastIP, &d.boundUserID, &d.trialGranted); err != nil {
				return err
			}
			allDevices = append(allDevices, d)
		}
		return rows.Err()
	}

	rep.PreFigureCreditsTotal, err = readUsers(figDB, collegehub.AppFigureStudio)
	if err != nil {
		return nil, err
	}
	rep.PrePosterCreditsTotal, err = readUsers(posDB, collegehub.AppPosterStudio)
	if err != nil {
		return nil, err
	}
	if err := readDevices(figDB, collegehub.AppFigureStudio); err != nil {
		return nil, err
	}
	if err := readDevices(posDB, collegehub.AppPosterStudio); err != nil {
		return nil, err
	}

	emails := make([]string, 0, len(byEmail))
	for em := range byEmail {
		emails = append(emails, em)
	}
	sort.Strings(emails)

	preProjectCountByEmail := map[string]int{}
	for _, em := range emails {
		for _, r := range byEmail[em] {
			preProjectCountByEmail[em] += r.projectCount
		}
	}

	if opts.DryRun {
		rep.MergedUsers = len(emails)
		for _, em := range emails {
			for _, r := range byEmail[em] {
				rep.LegacyLinksCreated++
				if r.credits > 0 {
					rep.PostMigratedCreditsTotal += r.credits
				}
			}
			rep.PerEmailProjectChecks[em] = preProjectCountByEmail[em]
		}
		for _, d := range allDevices {
			if d.boundUserID != "" || d.trialGranted != 0 {
				rep.LegacyDevicesMarked++
			}
		}
		rep.ReconciliationPassed = rep.PostMigratedCreditsTotal == rep.PreFigureCreditsTotal+rep.PrePosterCreditsTotal
		return rep, nil
	}

	// Step 3: Commit merged users, legacy links, scaled grants and device trial claims.
	now := s.Now().Unix()
	unifiedByEmail := map[string]string{}
	legacyToUnified := map[string]string{} // "appID:legacyUID" -> unified usr_...

	s.mu.Lock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		s.mu.Unlock()
		return nil, err
	}
	defer tx.Rollback()

	for _, em := range emails {
		rows := byEmail[em]
		var uid string
		err := tx.QueryRowContext(ctx, `SELECT id FROM users WHERE email = ?`, em).Scan(&uid)
		if err == sql.ErrNoRows {
			uid = newID("usr")
			createdAt := now
			regIP := ""
			lastIP := ""
			for _, r := range rows {
				if r.createdAt > 0 && r.createdAt < createdAt {
					createdAt = r.createdAt
				}
				if regIP == "" && r.registerIP != "" {
					regIP = r.registerIP
				}
				if lastIP == "" && r.lastLoginIP != "" {
					lastIP = r.lastLoginIP
				}
			}
			if _, err := tx.ExecContext(ctx, `
				INSERT INTO users (id, email, status, trial_claimed, register_ip, last_login_ip, last_seen_at, created_at)
				VALUES (?, ?, 'active', 1, ?, ?, ?, ?)`,
				uid, em, regIP, lastIP, now, createdAt); err != nil {
				s.mu.Unlock()
				return nil, err
			}
		} else if err == nil {
			// Ensure trial_claimed is marked 1 so migrated users never re-claim trial bonus.
			_, _ = tx.ExecContext(ctx, `UPDATE users SET trial_claimed = 1 WHERE id = ?`, uid)
		} else {
			s.mu.Unlock()
			return nil, err
		}

		unifiedByEmail[em] = uid
		rep.MergedUsers++

		for _, r := range rows {
			legacyToUnified[r.appID+":"+r.legacyID] = uid
			var exists string
			if err := tx.QueryRowContext(ctx, `SELECT user_id FROM user_legacy_links WHERE app_id = ? AND legacy_user_id = ?`, r.appID, r.legacyID).Scan(&exists); err == sql.ErrNoRows {
				if _, err := tx.ExecContext(ctx, `
					INSERT INTO user_legacy_links (app_id, legacy_user_id, user_id, legacy_email, migrated_credits, migrated_at)
					VALUES (?, ?, ?, ?, ?, ?)`,
					r.appID, r.legacyID, uid, em, r.credits, now); err != nil {
					s.mu.Unlock()
					return nil, err
				}
				rep.LegacyLinksCreated++
			}
			// Grant 1:1 permanent legacy_migration credits idempotently by (source_type, source_ref_id).
			if r.credits > 0 {
				sourceRef := fmt.Sprintf("legacy:%s:%s", r.appID, r.legacyID)
				var gExists string
				if err := tx.QueryRowContext(ctx, `SELECT id FROM credit_grants WHERE source_type = 'legacy_migration' AND source_ref_id = ?`, sourceRef).Scan(&gExists); err == sql.ErrNoRows {
					gid := newID("grt")
					if _, err := tx.ExecContext(ctx, `
						INSERT INTO credit_grants (
							id, user_id, source_type, source_ref_id, initial_credits, available_credits,
							expires_at, priority, status, note, created_at, updated_at
						) VALUES (?, ?, 'legacy_migration', ?, ?, ?, NULL, ?, 'active', ?, ?, ?)`,
						gid, uid, sourceRef, r.credits, r.credits, PriorityLegacyOrAdmin,
						fmt.Sprintf("老账号余额平迁（来源 %s，原用户 %s）", r.appID, r.legacyID), now, now); err != nil {
						s.mu.Unlock()
						return nil, err
					}
					bal, _ := s.getBalanceQuery(ctx, tx, uid, now)
					_ = insertLedgerTx(ctx, tx, uid, r.appID, "grant", r.credits, bal.Available, sourceRef, "migration",
						fmt.Sprintf("历史余额按 1:%d 换算（%s +%d 永久积分）", legacyCreditScale, r.appID, r.credits), now)
				}
			}
		}
	}

	// Mark legacy devices as trial claimed so old devices cannot re-claim new-user trial bonus.
	for _, d := range allDevices {
		if d.boundUserID == "" && d.trialGranted == 0 {
			continue
		}
		claimedBy := legacyToUnified[d.appID+":"+d.boundUserID]
		if claimedBy == "" {
			claimedBy = "legacy:" + d.appID + ":" + d.deviceID
		}
		legacyDevKey := fmt.Sprintf("leg_%s_%s", d.appID, d.deviceID)
		res, err := tx.ExecContext(ctx, `
			INSERT OR IGNORE INTO device_trial_claims (device_id, fp_hash, claimed_by_user_id, granted_credits, claimed_ip, claimed_at)
			VALUES (?, ?, ?, 0, ?, ?)`,
			legacyDevKey, sanitizeHash(d.fpHash), claimedBy, d.lastIP, now)
		if err == nil {
			if n, _ := res.RowsAffected(); n > 0 {
				rep.LegacyDevicesMarked++
			}
		}
		if d.appID == collegehub.AppPosterStudio {
			_, _ = tx.ExecContext(ctx, `
				INSERT OR IGNORE INTO devices (id, fp_hash, hw_hash, first_ip, last_ip, legacy_ps_device_id, created_at, last_seen_at)
				VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
				legacyDevKey, sanitizeHash(d.fpHash), sanitizeHash(d.hwHash), d.firstIP, d.lastIP, d.deviceID, now, now)
		}
	}

	if err := tx.Commit(); err != nil {
		s.mu.Unlock()
		return nil, err
	}
	s.mu.Unlock()

	// Step 4: Rebind projects & project_versions in legacy DBs to unified user_id (preserving legacy_owner_user_id).
	rebindLegacyDB := func(db *sql.DB, appID string) (int, error) {
		if db == nil {
			return 0, nil
		}
		// Ensure legacy_owner_user_id backup columns exist.
		_, _ = db.ExecContext(ctx, `ALTER TABLE projects ADD COLUMN legacy_owner_user_id TEXT NOT NULL DEFAULT ''`)
		_, _ = db.ExecContext(ctx, `ALTER TABLE project_versions ADD COLUMN legacy_owner_user_id TEXT NOT NULL DEFAULT ''`)

		// For figure-studio, drop the old FK on projects(owner_user_id) -> users(id) if present
		// so unified usr_... IDs work cleanly with PRAGMA foreign_keys = ON later.
		if appID == collegehub.AppFigureStudio {
			if err := dropFigureProjectsUserFK(ctx, db); err != nil {
				return 0, err
			}
		}

		tx, err := db.BeginTx(ctx, nil)
		if err != nil {
			return 0, err
		}
		defer tx.Rollback()

		totalRebound := 0
		for _, em := range emails {
			newUID := unifiedByEmail[em]
			for _, r := range byEmail[em] {
				if r.appID != appID {
					continue
				}
				res, err := tx.ExecContext(ctx, `
					UPDATE projects
					SET legacy_owner_user_id = CASE WHEN legacy_owner_user_id = '' THEN owner_user_id ELSE legacy_owner_user_id END,
					    owner_user_id = ?
					WHERE owner_user_id = ?`, newUID, r.legacyID)
				if err != nil {
					return 0, err
				}
				if n, _ := res.RowsAffected(); n > 0 {
					totalRebound += int(n)
				}
				if _, err := tx.ExecContext(ctx, `
					UPDATE project_versions
					SET legacy_owner_user_id = CASE WHEN legacy_owner_user_id = '' THEN owner_user_id ELSE legacy_owner_user_id END,
					    owner_user_id = ?
					WHERE owner_user_id = ?`, newUID, r.legacyID); err != nil {
					return 0, err
				}
			}
		}
		if err := tx.Commit(); err != nil {
			return 0, err
		}
		return totalRebound, nil
	}

	rep.FigureProjectsRebound, err = rebindLegacyDB(figDB, collegehub.AppFigureStudio)
	if err != nil {
		return nil, fmt.Errorf("rebind figure db: %w", err)
	}
	rep.PosterProjectsRebound, err = rebindLegacyDB(posDB, collegehub.AppPosterStudio)
	if err != nil {
		return nil, fmt.Errorf("rebind poster db: %w", err)
	}

	// Step 5: Strict reconciliation gate.
	_ = s.db.QueryRowContext(ctx, `
		SELECT COALESCE(SUM(initial_credits), 0)
		FROM credit_grants WHERE source_type = 'legacy_migration'`).Scan(&rep.PostMigratedCreditsTotal)

	expectedCredits := rep.PreFigureCreditsTotal + rep.PrePosterCreditsTotal
	if rep.PostMigratedCreditsTotal != expectedCredits {
		return rep, fmt.Errorf("对账失败：迁移前总可用积分=%d，迁移后 college_hub.db 迁入总积分=%d", expectedCredits, rep.PostMigratedCreditsTotal)
	}

	for _, em := range emails {
		uid := unifiedByEmail[em]
		postCount := 0
		if figDB != nil {
			var n int
			_ = figDB.QueryRowContext(ctx, `SELECT COUNT(*) FROM projects WHERE owner_user_id = ? AND COALESCE(legacy_owner_user_id, '') != ''`, uid).Scan(&n)
			postCount += n
		}
		if posDB != nil {
			var n int
			_ = posDB.QueryRowContext(ctx, `SELECT COUNT(*) FROM projects WHERE owner_user_id = ? AND COALESCE(legacy_owner_user_id, '') != ''`, uid).Scan(&n)
			postCount += n
		}
		rep.PerEmailProjectChecks[em] = postCount
		if postCount != preProjectCountByEmail[em] {
			return rep, fmt.Errorf("对账失败：邮箱 %s 迁移前项目数=%d，迁移后项目数=%d", em, preProjectCountByEmail[em], postCount)
		}
	}

	rep.ReconciliationPassed = true
	return rep, nil
}

func tableColumns(ctx context.Context, db *sql.DB, tableName string) (map[string]bool, error) {
	rows, err := db.QueryContext(ctx, fmt.Sprintf("PRAGMA table_info(%s)", tableName))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	cols := map[string]bool{}
	for rows.Next() {
		var cid int
		var name, colType string
		var notNull, pk int
		var dflt sql.NullString
		if err := rows.Scan(&cid, &name, &colType, &notNull, &dflt, &pk); err != nil {
			return nil, err
		}
		cols[strings.ToLower(strings.TrimSpace(name))] = true
	}
	return cols, rows.Err()
}

func checkNoActiveLegacyJobs(ctx context.Context, db *sql.DB, appID string) error {
	if db == nil {
		return nil
	}
	userCols, err := tableColumns(ctx, db, "users")
	if err == nil && userCols["frozen_credits"] {
		var frozenUsers int
		if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM users WHERE frozen_credits > 0`).Scan(&frozenUsers); err == nil && frozenUsers > 0 {
			return fmt.Errorf("迁移前检查拦截：%s 存在 %d 个账号有冻结中积分（frozen_credits > 0），请等待在途任务完成后再迁移，或使用 --allow-active-jobs 强制继续", appID, frozenUsers)
		}
	}
	devCols, err := tableColumns(ctx, db, "devices")
	if err == nil && devCols["anon_frozen_credits"] {
		var frozenDevs int
		if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM devices WHERE anon_frozen_credits > 0`).Scan(&frozenDevs); err == nil && frozenDevs > 0 {
			return fmt.Errorf("迁移前检查拦截：%s 存在 %d 台匿名设备有冻结中积分，请等待在途任务完成后再迁移，或使用 --allow-active-jobs 强制继续", appID, frozenDevs)
		}
	}
	verCols, err := tableColumns(ctx, db, "project_versions")
	if err == nil && verCols["status"] {
		var activeJobs int
		if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM project_versions WHERE status IN ('queued', 'running')`).Scan(&activeJobs); err == nil && activeJobs > 0 {
			return fmt.Errorf("迁移前检查拦截：%s 存在 %d 个正在排队/生成中的在途任务，请等待任务完成后再迁移，或使用 --allow-active-jobs 强制继续", appID, activeJobs)
		}
	}
	return nil
}

func vacuumInto(ctx context.Context, db *sql.DB, dstPath string) error {
	_ = os.Remove(dstPath)
	escaped := strings.ReplaceAll(filepath.ToSlash(dstPath), "'", "''")
	_, err := db.ExecContext(ctx, fmt.Sprintf("VACUUM INTO '%s'", escaped))
	return err
}

func dropFigureProjectsUserFK(ctx context.Context, db *sql.DB) error {
	var createSQL string
	if err := db.QueryRowContext(ctx, `SELECT sql FROM sqlite_master WHERE type='table' AND name='projects'`).Scan(&createSQL); err != nil {
		return nil
	}
	if !strings.Contains(strings.ToUpper(createSQL), "REFERENCES USERS") {
		return nil
	}
	tx, err := db.BeginTx(ctx, nil)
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
