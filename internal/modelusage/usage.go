// Package modelusage stores daily counts of successful inference responses only.
package modelusage

import (
	"context"
	"database/sql"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"
)

// Shanghai stays at UTC+8; this ledger only tracks dates from its installation.
var shanghai = time.FixedZone("Asia/Shanghai", 8*60*60)

func day(t time.Time) string { return t.In(shanghai).Format(time.DateOnly) }

func Open(dataDir string, now time.Time) (*sql.DB, error) {
	db, err := sql.Open("sqlite", filepath.Join(dataDir, "model-usage.db")+"?_pragma=busy_timeout(5000)")
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS successes(day TEXT PRIMARY KEY, n INTEGER NOT NULL);
CREATE TABLE IF NOT EXISTS tracking(id INTEGER PRIMARY KEY CHECK(id=1), start_day TEXT NOT NULL);
CREATE TABLE IF NOT EXISTS visits(
	ip TEXT NOT NULL,
	day TEXT NOT NULL,
	n INTEGER NOT NULL,
	last_at TEXT NOT NULL,
	last_path TEXT NOT NULL DEFAULT '',
	PRIMARY KEY (ip, day)
);
CREATE TABLE IF NOT EXISTS visit_pages(
	ip TEXT NOT NULL,
	day TEXT NOT NULL,
	path TEXT NOT NULL,
	n INTEGER NOT NULL,
	last_at TEXT NOT NULL,
	PRIMARY KEY (ip, day, path)
);`); err != nil {
		db.Close()
		return nil, err
	}
	if _, err := db.Exec(`INSERT OR IGNORE INTO tracking(id,start_day) VALUES(1,?)`, day(now)); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

// Record increments the day only after a usable inference response.
func Record(db *sql.DB, now time.Time) error {
	if db == nil {
		return nil
	}
	_, err := db.Exec(`INSERT INTO successes(day,n) VALUES(?,1) ON CONFLICT(day) DO UPDATE SET n=n+1`, day(now))
	return err
}

type Day struct {
	Date  string
	Count int
}

// Days returns up to the latest 30 days, including zeroes only after tracking starts.
func Days(ctx context.Context, db *sql.DB, now time.Time) ([]Day, error) {
	var start string
	if err := db.QueryRowContext(ctx, `SELECT start_day FROM tracking WHERE id=1`).Scan(&start); err != nil {
		return nil, err
	}
	end := now.In(shanghai)
	first := end.AddDate(0, 0, -29)
	if day(first) < start {
		var err error
		first, err = time.ParseInLocation(time.DateOnly, start, shanghai)
		if err != nil {
			return nil, err
		}
	}
	rows, err := db.QueryContext(ctx, `SELECT day,n FROM successes WHERE day BETWEEN ? AND ?`, day(first), day(end))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	counts := map[string]int{}
	for rows.Next() {
		var d Day
		if err := rows.Scan(&d.Date, &d.Count); err != nil {
			return nil, err
		}
		counts[d.Date] = d.Count
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	var out []Day
	for t := first; !t.After(end); t = t.AddDate(0, 0, 1) {
		d := day(t)
		out = append(out, Day{d, counts[d]})
	}
	return out, nil
}

// RecordVisit increments the per-IP daily page visit counter and per-page breakdown.
func RecordVisit(db *sql.DB, now time.Time, ip, path string) error {
	if db == nil || ip == "" {
		return nil
	}
	d := day(now)
	ts := now.In(shanghai).Format("2006-01-02 15:04:05")
	if _, err := db.Exec(
		`INSERT INTO visits(ip,day,n,last_at,last_path) VALUES(?,?,1,?,?)
		 ON CONFLICT(ip,day) DO UPDATE SET n=n+1, last_at=excluded.last_at, last_path=excluded.last_path`,
		ip, d, ts, path,
	); err != nil {
		return err
	}
	if path != "" {
		if _, err := db.Exec(
			`INSERT INTO visit_pages(ip,day,path,n,last_at) VALUES(?,?,?,1,?)
			 ON CONFLICT(ip,day,path) DO UPDATE SET n=n+1, last_at=excluded.last_at`,
			ip, d, path, ts,
		); err != nil {
			return err
		}
	}
	return nil
}

type VisitPage struct {
	Path   string
	Title  string
	Count  int
	LastAt string
}

type VisitIP struct {
	IP         string
	TodayCount int
	TotalCount int
	LastPath   string
	LastTitle  string
	LastAt     string
	Pages      []VisitPage
	HoverText  string
}

type VisitDay struct {
	Date      string
	Visits    int
	UniqueIPs int
}

type VisitSummary struct {
	TodayVisits int
	TodayIPs    int
	TotalVisits int
	TotalIPs    int
	IPs         []VisitIP
	Days        []VisitDay
}

// Visits returns page visit statistics over the latest 30 Shanghai calendar days.
func Visits(ctx context.Context, db *sql.DB, now time.Time) (VisitSummary, error) {
	var out VisitSummary
	today := day(now)
	first := day(now.In(shanghai).AddDate(0, 0, -29))

	rows, err := db.QueryContext(ctx, `
		SELECT
			ip,
			SUM(CASE WHEN day = ? THEN n ELSE 0 END) AS today_n,
			SUM(n) AS total_n,
			MAX(last_at) AS max_at,
			(SELECT v2.last_path FROM visits v2 WHERE v2.ip = visits.ip AND v2.day BETWEEN ? AND ? ORDER BY v2.last_at DESC LIMIT 1) AS lp
		FROM visits
		WHERE day BETWEEN ? AND ?
		GROUP BY ip
		ORDER BY total_n DESC, max_at DESC
		LIMIT 200
	`, today, first, today, first, today)
	if err != nil {
		return out, err
	}
	defer rows.Close()
	for rows.Next() {
		var item VisitIP
		if err := rows.Scan(&item.IP, &item.TodayCount, &item.TotalCount, &item.LastAt, &item.LastPath); err != nil {
			return out, err
		}
		out.IPs = append(out.IPs, item)
	}
	if err := rows.Err(); err != nil {
		return out, err
	}

	prows, err := db.QueryContext(ctx, `
		SELECT ip, path, SUM(n) AS cnt, MAX(last_at) AS max_at
		FROM visit_pages
		WHERE day BETWEEN ? AND ?
		GROUP BY ip, path
		ORDER BY cnt DESC, max_at DESC
	`, first, today)
	if err != nil {
		return out, err
	}
	defer prows.Close()
	byIP := map[string][]VisitPage{}
	for prows.Next() {
		var ip string
		var vp VisitPage
		if err := prows.Scan(&ip, &vp.Path, &vp.Count, &vp.LastAt); err != nil {
			return out, err
		}
		byIP[ip] = append(byIP[ip], vp)
	}
	if err := prows.Err(); err != nil {
		return out, err
	}
	for i := range out.IPs {
		pages := byIP[out.IPs[i].IP]
		if len(pages) == 0 && out.IPs[i].LastPath != "" {
			pages = []VisitPage{{Path: out.IPs[i].LastPath, Count: out.IPs[i].TotalCount, LastAt: out.IPs[i].LastAt}}
		}
		out.IPs[i].Pages = pages
	}

	if err := db.QueryRowContext(ctx, `
		SELECT
			COALESCE(SUM(CASE WHEN day = ? THEN n ELSE 0 END), 0),
			COUNT(DISTINCT CASE WHEN day = ? THEN ip END),
			COALESCE(SUM(n), 0),
			COUNT(DISTINCT ip)
		FROM visits
		WHERE day BETWEEN ? AND ?
	`, today, today, first, today).Scan(&out.TodayVisits, &out.TodayIPs, &out.TotalVisits, &out.TotalIPs); err != nil {
		return out, err
	}

	drows, err := db.QueryContext(ctx, `
		SELECT day, SUM(n), COUNT(DISTINCT ip)
		FROM visits
		WHERE day BETWEEN ? AND ?
		GROUP BY day
		ORDER BY day DESC
	`, first, today)
	if err != nil {
		return out, err
	}
	defer drows.Close()
	for drows.Next() {
		var d VisitDay
		if err := drows.Scan(&d.Date, &d.Visits, &d.UniqueIPs); err != nil {
			return out, err
		}
		out.Days = append(out.Days, d)
	}
	return out, drows.Err()
}
