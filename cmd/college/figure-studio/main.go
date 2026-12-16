package main

import (
	"context"
	"flag"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/liangzh77/go-sites/internal/collegehub"
)

func main() {
	cfg := LoadConfig()

	flag.StringVar(&cfg.Mode, "mode", cfg.Mode, "运行模式: all | server | worker")
	flag.StringVar(&cfg.Addr, "addr", cfg.Addr, "HTTP 监听地址 (server/all 模式)")
	flag.StringVar(&cfg.ServerURL, "server", cfg.ServerURL, "云端门户地址 (worker 模式，如 https://liangz77.cn/figure-studio)")
	flag.StringVar(&cfg.WorkerID, "worker-id", cfg.WorkerID, "本机渲染节点标识")
	flag.IntVar(&cfg.MaxConcurrent, "max-concurrent", cfg.MaxConcurrent, "最大并发 agy 任务数")
	flag.Parse()

	if err := cfg.EnsureDirs(); err != nil {
		log.Fatalf("[figure-studio] 初始化目录失败: %v", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	switch cfg.Mode {
	case "worker":
		if cfg.ServerURL == "" {
			log.Fatal("[figure-studio] worker 模式必须指定 --server 或 FIGURE_SERVER_URL")
		}
		log.Printf("[figure-studio] 启动本机算力节点 worker=%s server=%s maxConcurrent=%d agy=%s model=%s",
			cfg.WorkerID, cfg.ServerURL, cfg.MaxConcurrent, cfg.AgyBin, cfg.AgyModel)
		transport := NewHTTPTransport(cfg.ServerURL, cfg.WorkerToken, cfg.PollWait)
		runner := NewWorkerRunner(cfg, transport)
		runner.Start(ctx)
		log.Printf("[figure-studio] worker 已优雅退出")

	case "server", "all":
		st, err := OpenStore(cfg.DBPath)
		if err != nil {
			log.Fatalf("[figure-studio] 打开 SQLite(WAL) 数据库失败: %v", err)
		}
		defer st.Close()

		authMgr, err := NewAuthManager(cfg.CookieSecretPath, cfg.Production, cfg.AdminPassword)
		if err != nil {
			log.Fatalf("[figure-studio] 初始化鉴权密钥失败: %v", err)
		}
		mailer := NewMailer(cfg.SMTP)
		coord := NewCoordinator(st, cfg.MaxConcurrent, cfg.LeaseTTL)
		coord.StartBackgroundMaintenance(ctx)

		if cfg.Mode == "all" {
			localTr := &LocalTransport{
				Hub:        coord,
				OutputDir:  cfg.OutputDir,
				UploadsDir: cfg.UploadsDir,
				PollWait:   10 * time.Second,
			}
			runner := NewWorkerRunner(cfg, localTr)
			go runner.Start(ctx)
		}

		collegeClient := collegehub.ClientFromEnv(collegehub.AppFigureStudio, cfg.Production)
		srv := NewServer(cfg, st, authMgr, mailer, coord, collegeClient)
		httpServer := &http.Server{
			Addr:              cfg.Addr,
			Handler:           srv,
			ReadHeaderTimeout: 15 * time.Second,
		}

		go func() {
			<-ctx.Done()
			shutCtx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
			defer cancel()
			_ = httpServer.Shutdown(shutCtx)
		}()

		log.Printf("[figure-studio] 模式=%s 监听=http://%s (production=%v, shared=%s)",
			cfg.Mode, cfg.Addr, cfg.Production, cfg.SharedDir)
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("[figure-studio] HTTP 服务异常退出: %v", err)
		}
		log.Printf("[figure-studio] 服务已优雅退出")

	default:
		log.Fatalf("[figure-studio] 不支持的运行模式: %q（仅支持 all / server / worker）", cfg.Mode)
	}
}
