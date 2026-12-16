package main

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Mode       string // all | server | worker
	Addr       string // HTTP listen address (server/all)
	ServerURL  string // Cloud server URL (worker mode)
	Production bool   // FIGURE_PRODUCTION=1

	SharedDir     string // Persistent root (data/, output/, uploads/, workspaces/)
	DBPath        string
	OutputDir     string
	UploadsDir    string
	WorkspacesDir string
	SkillsDir     string // Local directory containing the 5 skill folders
	WebDir        string // Optional disk override for web/

	WorkerID      string
	WorkerToken   string
	MaxConcurrent int
	PollWait      time.Duration
	LeaseTTL      time.Duration

	AgyBin    string
	AgyModel  string
	ChromeBin string

	CookieSecretPath string
	AdminPassword    string

	SMTP SMTPConfig
}

type SMTPConfig struct {
	Host string
	Port int
	User string
	Pass string
	From string
}

func LoadConfig() *Config {
	prod := envBool("FIGURE_PRODUCTION", false)
	mode := envStr("FIGURE_MODE", "all")
	defaultAddr := "127.0.0.1:8091"
	if prod {
		defaultAddr = "127.0.0.1:9030"
	}

	sharedDir := envStr("FIGURE_SHARED_DIR", "")
	if sharedDir == "" {
		if cwd, err := os.Getwd(); err == nil {
			sharedDir = filepath.Join(cwd, ".figure-studio-data")
		} else {
			sharedDir = "./.figure-studio-data"
		}
	}

	skillsDir := envStr("FIGURE_SKILLS_DIR", "")
	if skillsDir == "" {
		// Default to sibling skills/ directory relative to working dir or executable.
		if cwd, err := os.Getwd(); err == nil {
			cand := filepath.Join(cwd, "cmd", "college", "figure-studio", "skills")
			if st, err := os.Stat(cand); err == nil && st.IsDir() {
				skillsDir = cand
			} else if cand2 := filepath.Join(cwd, "skills"); func() bool { st2, e := os.Stat(cand2); return e == nil && st2.IsDir() }() {
				skillsDir = cand2
			}
		}
		if skillsDir == "" {
			if exe, err := os.Executable(); err == nil {
				cand := filepath.Join(filepath.Dir(exe), "skills")
				if st, err := os.Stat(cand); err == nil && st.IsDir() {
					skillsDir = cand
				}
			}
		}
	}

	hostName, _ := os.Hostname()
	if hostName == "" {
		hostName = "mac-figure-worker"
	}

	chromeBin := envStr("FIGURE_CHROME_BIN", "/Applications/Google Chrome.app/Contents/MacOS/Google Chrome")

	return &Config{
		Mode:             mode,
		Addr:             envStr("FIGURE_ADDR", defaultAddr),
		ServerURL:        strings.TrimRight(envStr("FIGURE_SERVER_URL", ""), "/"),
		Production:       prod,
		SharedDir:        sharedDir,
		DBPath:           filepath.Join(sharedDir, "data", "figure.db"),
		OutputDir:        filepath.Join(sharedDir, "output"),
		UploadsDir:       filepath.Join(sharedDir, "uploads"),
		WorkspacesDir:    filepath.Join(sharedDir, "workspaces"),
		SkillsDir:        skillsDir,
		WebDir:           envStr("FIGURE_WEB_DIR", ""),
		WorkerID:         envStr("FIGURE_WORKER_ID", hostName),
		WorkerToken:      envStr("FIGURE_WORKER_TOKEN", ""),
		MaxConcurrent:    envInt("FIGURE_MAX_CONCURRENT", 3),
		PollWait:         time.Duration(envInt("FIGURE_POLL_WAIT_SEC", 25)) * time.Second,
		LeaseTTL:         time.Duration(envInt("FIGURE_LEASE_TTL_SEC", 180)) * time.Second,
		AgyBin:           envStr("FIGURE_AGY_BIN", "agy"),
		AgyModel:         envStr("FIGURE_AGY_MODEL", "gemini-4-neon-medium"),
		ChromeBin:        chromeBin,
		CookieSecretPath: filepath.Join(sharedDir, "data", "cookie.secret"),
		AdminPassword:    envStr("FIGURE_ADMIN_PASSWORD", ""),
		SMTP: SMTPConfig{
			Host: envStr("FIGURE_SMTP_HOST", envStr("MOTION_SMTP_HOST", envStr("SMTP_HOST", ""))),
			Port: envInt("FIGURE_SMTP_PORT", envInt("MOTION_SMTP_PORT", envInt("SMTP_PORT", 465))),
			User: envStr("FIGURE_SMTP_USER", envStr("MOTION_SMTP_USER", envStr("SMTP_USER", ""))),
			Pass: envStr("FIGURE_SMTP_PASS", envStr("MOTION_SMTP_PASS", envStr("SMTP_PASS", ""))),
			From: envStr("FIGURE_SMTP_FROM", envStr("MOTION_SMTP_FROM", envStr("SMTP_FROM", ""))),
		},
	}
}

func (c *Config) EnsureDirs() error {
	dirs := []string{
		filepath.Join(c.SharedDir, "data"),
		filepath.Join(c.OutputDir, "generated"),
		c.UploadsDir,
		c.WorkspacesDir,
	}
	for _, d := range dirs {
		if err := os.MkdirAll(d, 0o755); err != nil {
			return err
		}
	}
	return nil
}

func envStr(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func envInt(key string, fallback int) int {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return fallback
}

func envBool(key string, fallback bool) bool {
	v := strings.ToLower(strings.TrimSpace(os.Getenv(key)))
	if v == "" {
		return fallback
	}
	return v == "1" || v == "true" || v == "yes"
}
