package main

import (
	"bufio"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Mode          string // "all" | "server" | "worker"
	Addr          string
	Production    bool
	SharedDir     string
	DBPath        string
	InputsDir     string
	OutputDir     string
	WorkspacesDir string
	SkillDir      string
	WebDir        string // empty => use embedded web/*

	// Worker & Hub settings
	ServerURL     string
	WorkerID      string
	WorkerToken   string
	MaxConcurrent int
	JobTimeout    time.Duration
	IdleTimeout   time.Duration
	LeaseTTL      time.Duration
	PollWait      time.Duration

	TextBackend string // POSTER_TEXT_BACKEND: deepseek | agy

	// External tool binaries (used by worker)
	AgyBin      string
	AgyModel    string
	TectonicBin string
	GitBin      string

	// Auth, Admin & SMTP settings
	AdminPassword string
	CookieSecret  string
	SMTPHost      string
	SMTPPort      int
	SMTPUser      string
	SMTPPass      string
	SMTPFrom      string
}

func LoadConfig() Config {
	rawShared := strings.TrimSpace(os.Getenv("POSTER_SHARED_DIR"))
	if rawShared != "" {
		loadDotEnvIfPresent(filepath.Join(rawShared, ".env"), filepath.Join(rawShared, "config.env"))
	}
	if h := homeDir(); h != "" {
		loadDotEnvIfPresent(filepath.Join(h, ".config", "poster-studio", "worker.env"))
	}
	loadDotEnvIfPresent(".env")

	prod := os.Getenv("POSTER_PRODUCTION") == "1"
	mode := strings.TrimSpace(os.Getenv("POSTER_MODE"))
	if mode == "" {
		mode = "all"
	}

	addr := strings.TrimSpace(os.Getenv("POSTER_ADDR"))
	if addr == "" {
		if prod {
			addr = "127.0.0.1:9048"
		} else {
			addr = "127.0.0.1:8094"
		}
	}

	sharedDir := strings.TrimSpace(os.Getenv("POSTER_SHARED_DIR"))
	if sharedDir == "" {
		sharedDir = "./poster-studio-data"
	}
	if abs, err := filepath.Abs(sharedDir); err == nil {
		sharedDir = abs
	}

	dbPath := envOr("POSTER_DB_PATH", filepath.Join(sharedDir, "data", "poster.db"))
	inputsDir := envOr("POSTER_INPUTS_DIR", filepath.Join(sharedDir, "inputs"))
	outputDir := envOr("POSTER_OUTPUT_DIR", filepath.Join(sharedDir, "output"))
	wsDir := envOr("POSTER_WORKSPACES_DIR", filepath.Join(sharedDir, "workspaces"))

	maxConc := envInt("POSTER_MAX_CONCURRENT", 3)
	if maxConc < 1 {
		maxConc = 1
	}
	if maxConc > 12 {
		maxConc = 12
	}

	return Config{
		Mode:          mode,
		Addr:          addr,
		Production:    prod,
		SharedDir:     sharedDir,
		DBPath:        dbPath,
		InputsDir:     inputsDir,
		OutputDir:     outputDir,
		WorkspacesDir: wsDir,
		SkillDir:      resolveSkillDir(os.Getenv("POSTER_SKILL_DIR")),
		WebDir:        strings.TrimSpace(os.Getenv("POSTER_WEB_DIR")),

		ServerURL:     strings.TrimRight(strings.TrimSpace(os.Getenv("POSTER_SERVER_URL")), "/"),
		WorkerID:      envOr("POSTER_WORKER_ID", "poster-worker-01"),
		WorkerToken:   strings.TrimSpace(os.Getenv("POSTER_WORKER_TOKEN")),
		MaxConcurrent: maxConc,
		JobTimeout:    envDuration("POSTER_JOB_TIMEOUT", 25*time.Minute),
		IdleTimeout:   envDuration("POSTER_IDLE_TIMEOUT", 5*time.Minute),
		LeaseTTL:      envDuration("POSTER_LEASE_TTL", 2*time.Minute),
		PollWait:      envDuration("POSTER_POLL_WAIT", 20*time.Second),

		TextBackend: strings.ToLower(envOr("POSTER_TEXT_BACKEND", "agy")),
		AgyBin:      resolveBin(os.Getenv("POSTER_AGY_BIN"), "agy", filepath.Join(homeDir(), ".local", "bin", "agy"), "/usr/local/bin/agy", "/opt/homebrew/bin/agy"),
		AgyModel:    envOr("POSTER_AGY_MODEL", "gemini-4-neon-xhigh"),
		TectonicBin: resolveBin(os.Getenv("POSTER_TECTONIC_BIN"), "tectonic", filepath.Join(homeDir(), ".local", "bin", "tectonic"), "/opt/homebrew/bin/tectonic", "/usr/local/bin/tectonic"),
		GitBin:      resolveBin(os.Getenv("POSTER_GIT_BIN"), "git", "/usr/bin/git", "/usr/local/bin/git"),

		AdminPassword: strings.TrimSpace(os.Getenv("POSTER_ADMIN_PASSWORD")),
		CookieSecret:  strings.TrimSpace(os.Getenv("POSTER_COOKIE_SECRET")),
		SMTPHost:      envFirst("POSTER_SMTP_HOST", "SMTP_HOST"),
		SMTPPort:      envIntFirst(465, "POSTER_SMTP_PORT", "SMTP_PORT"),
		SMTPUser:      envFirst("POSTER_SMTP_USER", "SMTP_USER"),
		SMTPPass:      envFirst("POSTER_SMTP_PASS", "SMTP_PASS", "POSTER_SMTP_PASSWORD", "SMTP_PASSWORD"),
		SMTPFrom:      envFirst("POSTER_SMTP_FROM", "SMTP_FROM"),
	}
}

func (c Config) EnsureDirs() error {
	var dirs []string
	if c.Mode == "all" || c.Mode == "server" {
		dirs = append(dirs,
			filepath.Dir(c.DBPath),
			c.InputsDir,
			c.OutputDir,
			filepath.Join(c.OutputDir, "generated"),
		)
	}
	if c.Mode == "all" || c.Mode == "worker" {
		dirs = append(dirs, c.WorkspacesDir)
	}
	for _, d := range dirs {
		if d == "" {
			continue
		}
		if err := os.MkdirAll(d, 0o755); err != nil {
			return err
		}
	}
	return nil
}

func resolveSkillDir(explicit string) string {
	candidates := []string{
		strings.TrimSpace(explicit),
		".agents/skills/latex-posters",
		"../../../.agents/skills/latex-posters",
		"../../.agents/skills/latex-posters",
		filepath.Join(homeDir(), ".local", "share", "poster-studio", ".agents", "skills", "latex-posters"),
	}
	if exe, err := os.Executable(); err == nil {
		exeDir := filepath.Dir(exe)
		candidates = append(candidates,
			filepath.Join(exeDir, ".agents", "skills", "latex-posters"),
			filepath.Join(exeDir, "skills", "latex-posters"),
		)
	}
	for _, c := range candidates {
		if c == "" {
			continue
		}
		if st, err := os.Stat(filepath.Join(c, "SKILL.md")); err == nil && !st.IsDir() {
			if abs, err := filepath.Abs(c); err == nil {
				return abs
			}
			return c
		}
	}
	return ""
}

func envOr(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func envFirst(keys ...string) string {
	for _, k := range keys {
		if v := strings.TrimSpace(os.Getenv(k)); v != "" {
			return v
		}
	}
	return ""
}

func envIntFirst(fallback int, keys ...string) int {
	for _, k := range keys {
		if v := strings.TrimSpace(os.Getenv(k)); v != "" {
			if n, err := strconv.Atoi(v); err == nil && n > 0 {
				return n
			}
		}
	}
	return fallback
}

func envInt(key string, fallback int) int {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return fallback
	}
	return n
}

func envDuration(key string, fallback time.Duration) time.Duration {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback
	}
	d, err := time.ParseDuration(v)
	if err != nil || d <= 0 {
		return fallback
	}
	return d
}

func homeDir() string {
	h, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return h
}

func resolveBin(explicit, name string, fallbacks ...string) string {
	if s := strings.TrimSpace(explicit); s != "" {
		return s
	}
	if p, err := exec.LookPath(name); err == nil {
		return p
	}
	for _, f := range fallbacks {
		if f == "" {
			continue
		}
		if info, err := os.Stat(f); err == nil && !info.IsDir() {
			return f
		}
	}
	return name
}

func loadDotEnvIfPresent(paths ...string) {
	for _, p := range paths {
		if p == "" {
			continue
		}
		f, err := os.Open(p)
		if err != nil {
			continue
		}
		sc := bufio.NewScanner(f)
		sc.Buffer(make([]byte, 0, 16*1024), 256*1024)
		for sc.Scan() {
			line := strings.TrimSpace(sc.Text())
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}
			line = strings.TrimPrefix(line, "export ")
			eq := strings.IndexByte(line, '=')
			if eq <= 0 {
				continue
			}
			key := strings.TrimSpace(line[:eq])
			val := strings.TrimSpace(line[eq+1:])
			if len(val) >= 2 && ((val[0] == '"' && val[len(val)-1] == '"') || (val[0] == '\'' && val[len(val)-1] == '\'')) {
				val = val[1 : len(val)-1]
			}
			if key == "" {
				continue
			}
			if _, exists := os.LookupEnv(key); !exists {
				_ = os.Setenv(key, val)
			}
		}
		_ = f.Close()
	}
}
