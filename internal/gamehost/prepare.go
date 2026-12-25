package gamehost

import (
	"context"
	"fmt"
	"log/slog"

	"rf4server/internal/gameserver"
)

// prepare 在允许接入前按依赖顺序完成存档修复。物品物理状态出错时中止启动。
func prepare(ctx context.Context, srv *gameserver.Server, log *slog.Logger) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if n, err := srv.SyncHookBiteProfiles(ctx); err != nil {
		log.Warn("hook bite profile sync failed", "profiles", n, "err", err)
	} else {
		log.Info("hook bite profiles synced", "profiles", n)
	}
	if err := srv.RepairItemPhysics(ctx); err != nil {
		return fmt.Errorf("item physics repair failed: %w", err)
	}
	if n, err := srv.BackfillRigProjections(ctx); err != nil {
		log.Warn("rig projection backfill failed", "rods", n, "err", err)
	} else {
		log.Info("rig projections backfilled", "rods", n)
	}
	if n, err := srv.RecoverStorePurchases(ctx); err != nil {
		log.Warn("legacy store purchase recovery failed", "restored", n, "err", err)
	} else {
		log.Info("legacy store purchase recovery complete", "restored", n)
	}
	if n, err := srv.ConsolidateNonReturnableItemStacks(ctx); err != nil {
		log.Warn("legacy item stack consolidation failed, rolled back", "removed", n, "err", err)
	} else if n > 0 {
		log.Info("legacy item stacks consolidated", "duplicates_removed", n)
	}
	if n, path, err := srv.LoadCompatTable(); err != nil {
		log.Info("workshop compatibility table not loaded", "err", err)
	} else {
		log.Info("workshop compatibility table loaded", "alternatives", n, "path", path)
	}
	if n, err := srv.RepairReelComponents(ctx); err != nil {
		log.Warn("reel component repair failed", "reels", n, "err", err)
	} else {
		log.Info("reel components repaired", "reels", n)
	}
	if n, err := srv.RepairReelEnginePower(ctx); err != nil {
		log.Warn("reel engine power backfill failed", "reels", n, "err", err)
	} else if n > 0 {
		log.Info("reel engine power backfilled", "reels", n)
	}
	if n, err := srv.RebuildReelPerformance(ctx); err != nil {
		log.Warn("reel physics rebuild failed", "reels", n, "err", err)
	} else {
		log.Info("reel physics synced", "reels", n)
	}
	return ctx.Err()
}
