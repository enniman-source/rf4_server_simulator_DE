// admin —— Web 管理后台进程。
//
// JWT 登录 + 玩家管理（改数据/发物品/发测试包/踢人/封禁）+ 运行参数热更 +
// 审计日志；前端为内嵌 SPA（internal/admin/web，无外部依赖）。
// 运行时指令写入共享 SQLite 队列，由 gameserver 轮询消费。
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"rf4server/internal/admin"
	"rf4server/internal/buildinfo"
	"rf4server/internal/config"
	"rf4server/internal/logging"
	"rf4server/internal/metrics"
	"rf4server/internal/store"
)

func main() {
	configPath := flag.String("config", "config.yaml", "path to config file")
	initAdmin := flag.String("init-admin", "", "initialize admin: -init-admin user:password (only when table is empty)")
	flag.Parse()

	cfg, err := config.Load(*configPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "admin:", err)
		os.Exit(2)
	}
	log := logging.New(cfg.Log.Level, cfg.Log.Format)
	log.Info("admin starting",
		"version", buildinfo.Version, "commit", buildinfo.GitCommit,
		"env", cfg.Env, "http", cfg.Admin.HTTPAddr)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	obs := metrics.NewServer(cfg.Admin.ObsAddr, "admin")
	obsErrCh, err := obs.Start()
	if err != nil {
		log.Error("metrics server failed to start", "err", err)
		os.Exit(1)
	}

	db, err := store.OpenWithStatic(cfg.SQLite.Path, cfg.SQLite.StaticPath)
	if err != nil {
		log.Error("SQLite open failed", "path", cfg.SQLite.Path, "static", cfg.SQLite.StaticPath, "err", err)
		os.Exit(1)
	}
	defer db.Close()
	if err := db.Migrate(); err != nil {
		log.Error("migration failed", "err", err)
		os.Exit(1)
	}
	if err := db.ImportIPUIDs(ctx, cfg.Gateway.UseridMapFile, cfg.Gateway.UseridStart); err != nil {
		log.Error("failed to import legacy IP mappings", "err", err)
		os.Exit(1)
	}
	if *initAdmin != "" {
		user, pass, ok := splitColon(*initAdmin)
		if !ok {
			log.Error("init-admin must be formatted as user:password")
			os.Exit(2)
		}
		if err := db.EnsureAdmin(ctx, user, pass); err != nil {
			log.Error("failed to initialize admin", "err", err)
			os.Exit(1)
		}
		log.Info("admin ensured (created only when empty)", "user", user)
	}
	adminUser, adminPass := cfg.Admin.EffectiveCredentials()
	created, err := db.UpsertAdminPassword(ctx, adminUser, adminPass)
	if err != nil {
		log.Error("failed to sync admin credentials", "err", err)
		os.Exit(1)
	}
	if created {
		log.Info("admin created", "user", adminUser)
	} else {
		log.Info("admin credentials synced", "user", adminUser)
	}

	for _, warn := range cfg.Admin.WeakWarningsForLanguage("en") {
		log.Warn(warn)
	}
	if cfg.Admin.ListenAllInterfaces() {
		log.Warn("admin listening on " + cfg.Admin.HTTPAddr + " (LAN reachable); set admin.http_addr to 127.0.0.1:8080 for localhost-only use")
	}

	srv := admin.NewServer(cfg.Admin, db, log, admin.WebFS())
	adminErrCh, err := srv.Start()
	if err != nil {
		log.Error("admin listen failed", "err", err)
		os.Exit(1)
	}
	log.Info("admin ready", "addr", srv.Addr())
	obs.SetReady(true)

	// Online session count: read shared KV (updated every 5s by gameserver).
	go func() {
		for {
			if n, ok, _ := db.KVGet(ctx, "stats:sessions"); ok {
				var v int64
				fmt.Sscanf(n, "%d", &v)
				srv.SetSessionCount(v)
			}
			time.Sleep(5 * time.Second)
		}
	}()

	select {
	case <-ctx.Done():
	case err := <-obsErrCh:
		log.Error("metrics server exited with error", "err", err)
	case err := <-adminErrCh:
		log.Error("admin server exited with error", "err", err)
	}

	obs.SetReady(false)
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutdownCtx)
	_ = obs.Shutdown(shutdownCtx)
	db.Close()
	log.Info("admin stopped")
}

func splitColon(s string) (string, string, bool) {
	for i := 0; i < len(s); i++ {
		if s[i] == ':' {
			return s[:i], s[i+1:], true
		}
	}
	return "", "", false
}
