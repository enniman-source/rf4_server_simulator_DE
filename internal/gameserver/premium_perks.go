package gameserver

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"rf4server/internal/store"
)

// Premium membership economy perks (RF4 Lokal DE):
// Active Premium (permanent membership=2 or timed membership=1 with exp>now)
// grants meaningful, client-visible benefits across the core economy:
//   - Shops:      -10% Silver prices (shown directly in 22/1 & billed in 22/2)
//   - Workshop:   -10% Silver repair quotes & billing (21/2, 21/3, 21/4)
//   - FishMarket: +10% Silver fish sale quotes & payouts (20/1, 20/2)
//   - Café:       +15% Silver order rewards & payouts (20/3, 20/4)
const (
	premiumShopDiscountPct     int64 = 10
	premiumWorkshopDiscountPct int64 = 10
	premiumFishMarketBonusPct  int64 = 10
	premiumCafeBonusPct        int64 = 15
)

func (s *Server) hasActivePremium(ctx context.Context, uid int64, now time.Time) bool {
	if s == nil || s.DB == nil || uid <= 0 {
		return false
	}
	if s.tunableF("premium_perks_enabled", 1) == 0 {
		return false
	}
	if now.IsZero() {
		now = time.Now()
	}
	var kind, expires int64
	err := s.DB.SQL.QueryRowContext(ctx,
		`SELECT COALESCE(membership,0), COALESCE(membership_exp,0) FROM profile WHERE uid=?`, uid).
		Scan(&kind, &expires)
	if err != nil {
		if !errors.Is(err, sql.ErrNoRows) {
			return false
		}
		return false
	}
	return store.HappyHourEntitled(kind, expires, now.Unix()).Qualified
}

func applyPremiumShopSilver(base uint64, premium bool) uint64 {
	if !premium || base == 0 {
		return base
	}
	out := (base*uint64(100-premiumShopDiscountPct) + 50) / 100
	if out == 0 {
		return 1
	}
	return out
}

func applyPremiumWorkshopMult(mult float64, premium bool) float64 {
	if !premium || mult <= 0 {
		return mult
	}
	return mult * float64(100-premiumWorkshopDiscountPct) / 100.0
}

func applyPremiumFishMarketSilver(base int64, premium bool) int64 {
	if !premium || base <= 0 {
		return base
	}
	return (base*(100+premiumFishMarketBonusPct) + 50) / 100
}

func applyPremiumCafeSilver(base int64, premium bool) int64 {
	if !premium || base <= 0 {
		return base
	}
	return (base*(100+premiumCafeBonusPct) + 50) / 100
}
