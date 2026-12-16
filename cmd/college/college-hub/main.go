package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/liangzh77/go-sites/internal/collegehub"
	"github.com/liangzh77/go-sites/internal/collegehub/hub"
)

func main() {
	// Support subcommand form: `college-hub migrate-legacy --figure-db=... --poster-db=...`
	if len(os.Args) > 1 && os.Args[1] == "migrate-legacy" {
		runMigrateCLI(os.Args[2:])
		return
	}

	prod := envBool("COLLEGE_PRODUCTION", false)
	enableSandbox := envBool("COLLEGE_ENABLE_SANDBOX_PAY", !prod)
	mode := envStr("COLLEGE_MODE", "server")
	addr := envStr("COLLEGE_ADDR", "127.0.0.1:9060")
	sharedDir := envStr("COLLEGE_SHARED_DIR", "")
	if sharedDir == "" {
		if cwd, err := os.Getwd(); err == nil {
			sharedDir = filepath.Join(cwd, ".college-hub-data")
		} else {
			sharedDir = "./.college-hub-data"
		}
	}
	dbPath := envStr("COLLEGE_DB_PATH", filepath.Join(sharedDir, "data", "college_hub.db"))
	webDir := envStr("COLLEGE_WEB_DIR", "")
	figureDB := ""
	posterDB := ""
	backupDir := ""
	dryRun := false
	allowActiveJobs := false

	flag.StringVar(&mode, "mode", mode, "运行模式: server | migrate-legacy")
	flag.StringVar(&addr, "addr", addr, "HTTP 监听地址")
	flag.StringVar(&dbPath, "hub-db", dbPath, "college_hub.db 数据库路径")
	flag.StringVar(&figureDB, "figure-db", "", "migrate-legacy 模式下的 figure.db 路径")
	flag.StringVar(&posterDB, "poster-db", "", "migrate-legacy 模式下的 poster.db 路径")
	flag.StringVar(&backupDir, "backup-dir", "", "migrate-legacy 备份目录")
	flag.BoolVar(&dryRun, "dry-run", false, "仅试运行迁移与对账，不修改数据库")
	flag.BoolVar(&allowActiveJobs, "allow-active-jobs", false, "允许在旧库存在在途任务/冻结积分时强制迁移")
	flag.Parse()

	if mode == "migrate-legacy" {
		executeMigrate(dbPath, figureDB, posterDB, backupDir, dryRun, allowActiveJobs)
		return
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	st, err := hub.OpenStore(dbPath)
	if err != nil {
		log.Fatalf("[college-hub] 打开数据库失败: %v", err)
	}
	defer st.Close()

	secretPath := filepath.Join(filepath.Dir(dbPath), "cookie.secret")
	adminPass := envStr("COLLEGE_ADMIN_PASSWORD", "")
	authMgr, err := hub.NewAuthManager(secretPath, prod, adminPass)
	if err != nil {
		log.Fatalf("[college-hub] 初始化鉴权密钥失败: %v", err)
	}

	mailer := hub.NewMailer(hub.SMTPConfig{
		Host: envFirst("COLLEGE_SMTP_HOST", "FIGURE_SMTP_HOST", "POSTER_SMTP_HOST", "SMTP_HOST"),
		Port: envIntFirst(465, "COLLEGE_SMTP_PORT", "FIGURE_SMTP_PORT", "POSTER_SMTP_PORT", "SMTP_PORT"),
		User: envFirst("COLLEGE_SMTP_USER", "FIGURE_SMTP_USER", "POSTER_SMTP_USER", "SMTP_USER"),
		Pass: envFirst("COLLEGE_SMTP_PASS", "FIGURE_SMTP_PASS", "POSTER_SMTP_PASS", "SMTP_PASS", "SMTP_PASSWORD"),
		From: envFirst("COLLEGE_SMTP_FROM", "FIGURE_SMTP_FROM", "POSTER_SMTP_FROM", "SMTP_FROM"),
	})

	var webFS fs.FS
	if webDir != "" {
		webFS = os.DirFS(webDir)
	} else {
		sub, err := fs.Sub(embeddedWebFS, "web")
		if err != nil {
			log.Fatalf("[college-hub] 加载内嵌前端失败: %v", err)
		}
		webFS = sub
	}

	var checkout hub.PaymentProvider
	if envBool("COLLEGE_ENABLE_WAFFO", false) {
		checkout, err = hub.NewWaffoProvider(hub.WaffoConfig{
			MerchantID: envStr("WAFFO_MERCHANT_ID", ""),
			PrivateKey: envStr("WAFFO_PRIVATE_KEY", ""),
			StoreID:    envStr("WAFFO_STORE_ID", ""),
			Products: map[string]string{
				"custom_recharge": envStr("WAFFO_PRODUCT_CUSTOM", ""),
				"pack_small":      envStr("WAFFO_PRODUCT_SMALL", ""),
				"pack_large":      envStr("WAFFO_PRODUCT_LARGE", ""),
				"sub_monthly":     envStr("WAFFO_PRODUCT_MONTHLY", ""),
			},
		})
		if err != nil {
			log.Fatalf("[college-hub] 初始化收银台失败: %v", err)
		}
		enableSandbox = false
	}
	srv := hub.NewServer(hub.ServerConfig{
		Checkout:         checkout,
		Production:       prod,
		EnableSandboxPay: enableSandbox,
		InternalToken:    envStr("COLLEGE_INTERNAL_TOKEN", ""),
		SandboxSecret:    envStr("COLLEGE_SANDBOX_SECRET", ""),
		CookieOpts:       collegehub.CookieOptionsFromEnv(prod),
		WebFS:            webFS,
		SweepInterval:    15 * time.Minute,
	}, st, authMgr, mailer)
	srv.StartBackgroundSweep(ctx)

	httpServer := &http.Server{
		Addr:              addr,
		Handler:           srv,
		ReadHeaderTimeout: 15 * time.Second,
	}

	go func() {
		<-ctx.Done()
		shutCtx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancel()
		_ = httpServer.Shutdown(shutCtx)
	}()

	log.Printf("[college-hub] 启动成功 监听=http://%s db=%s production=%v smtp=%v",
		addr, dbPath, prod, mailer.Configured())
	if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("[college-hub] HTTP 服务异常退出: %v", err)
	}
	log.Printf("[college-hub] 服务已优雅退出")
}

func runMigrateCLI(args []string) {
	fs := flag.NewFlagSet("migrate-legacy", flag.ExitOnError)
	hubDB := fs.String("hub-db", envStr("COLLEGE_DB_PATH", "./.college-hub-data/data/college_hub.db"), "college_hub.db 路径")
	figureDB := fs.String("figure-db", "", "figure-studio SQLite 路径")
	posterDB := fs.String("poster-db", "", "poster-studio SQLite 路径")
	backupDir := fs.String("backup-dir", "", "备份目录（默认与 hub-db 同级的 backups/）")
	dryRun := fs.Bool("dry-run", false, "仅试迁移对账，不落盘")
	allowActiveJobs := fs.Bool("allow-active-jobs", false, "允许在旧库存在在途任务/冻结积分时强制迁移")
	_ = fs.Parse(args)
	executeMigrate(*hubDB, *figureDB, *posterDB, *backupDir, *dryRun, *allowActiveJobs)
}

func executeMigrate(hubDB, figureDB, posterDB, backupDir string, dryRun, allowActiveJobs bool) {
	if figureDB == "" && posterDB == "" {
		log.Fatal("[college-hub] migrate-legacy 至少需要指定 --figure-db 或 --poster-db 之一")
	}
	st, err := hub.OpenStore(hubDB)
	if err != nil {
		log.Fatalf("[college-hub] 打开目标库 %s 失败: %v", hubDB, err)
	}
	defer st.Close()

	rep, err := st.MigrateLegacy(context.Background(), hub.MigrateLegacyOptions{
		FigureDBPath:    figureDB,
		PosterDBPath:    posterDB,
		BackupDir:       backupDir,
		DryRun:          dryRun,
		AllowActiveJobs: allowActiveJobs,
	})
	if rep != nil {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(rep)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "[college-hub] 迁移失败: %v\n", err)
		os.Exit(1)
	}
}

func envStr(key, fallback string) string {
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

func envBool(key string, fallback bool) bool {
	v := strings.ToLower(strings.TrimSpace(os.Getenv(key)))
	if v == "" {
		return fallback
	}
	return v == "1" || v == "true" || v == "yes"
}
