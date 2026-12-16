package main

import (
	"context"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/liangzh77/go-sites/internal/collegehub"
)

func main() {
	addr := envOr("NSFC_RADAR_ADDR", "127.0.0.1:9052")
	dbPath := envOr("NSFC_RADAR_DB", "./data/nsfc_radar.db")
	syncHours := 6
	noAutoSync := false

	flag.StringVar(&addr, "addr", addr, "HTTP 监听地址")
	flag.StringVar(&dbPath, "db", dbPath, "SQLite 数据库文件路径")
	flag.IntVar(&syncHours, "sync-hours", syncHours, "后台定时增量巡检间隔（小时）")
	flag.BoolVar(&noAutoSync, "no-auto-sync", noAutoSync, "禁用后台定时增量巡检")
	flag.Parse()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	st, err := OpenStore(dbPath)
	if err != nil {
		log.Fatalf("[nsfc-radar] 打开 SQLite(WAL) 失败: %v", err)
	}
	defer st.Close()

	if err := st.SeedFromGzipJSON(ctx, embeddedSeedGZ); err != nil {
		log.Fatalf("[nsfc-radar] 导入内嵌四层种子数据失败: %v", err)
	}

	syncer := NewSyncer(st)
	if !noAutoSync && syncHours > 0 {
		syncer.StartPeriodic(ctx, time.Duration(syncHours)*time.Hour)
	}

	prod := strings.TrimSpace(os.Getenv("COLLEGE_PRODUCTION")) == "1" || strings.EqualFold(strings.TrimSpace(os.Getenv("COLLEGE_PRODUCTION")), "true")
	hubClient := collegehub.ClientFromEnv(collegehub.AppNSFCRadar, prod)

	srv, err := NewServer(st, syncer, embeddedWebFS, hubClient)
	if err != nil {
		log.Fatalf("[nsfc-radar] 初始化 HTTP 服务失败: %v", err)
	}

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

	log.Printf("[nsfc-radar] 启动成功 监听=http://%s db=%s autoSync=%v", addr, dbPath, !noAutoSync)
	if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("[nsfc-radar] HTTP 服务异常退出: %v", err)
	}
	log.Printf("[nsfc-radar] 服务已优雅退出")
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
