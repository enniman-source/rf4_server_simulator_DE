// gameserver —— 主服务器（游戏逻辑）进程。
//
// 职责：隧道服务端、会话核、RPC 处理器和运行时存储。
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"rf4server/internal/buildinfo"
	"rf4server/internal/config"
	"rf4server/internal/gamehost"
	"rf4server/internal/logging"
)

func main() { os.Exit(run()) }

func run() int {
	configPath := flag.String("config", "config.yaml", "path to config file")
	flag.Parse()

	cfg, err := config.Load(*configPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "gameserver:", err)
		return 2
	}
	log := logging.New(cfg.Log.Level, cfg.Log.Format)
	log.Info("gameserver starting",
		"version", buildinfo.Version, "commit", buildinfo.GitCommit,
		"env", cfg.Env, "tunnel", cfg.Game.Tunnel.Addr)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := gamehost.Run(ctx, cfg, log, gamehost.Hooks{}); err != nil {
		log.Error("gameserver exited with error", "err", err)
		return 1
	}
	log.Info("gameserver stopped")
	return 0
}
