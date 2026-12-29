package gameserver

import (
	"math"
	"testing"
	"time"
)

func TestPremiumPerksMathAndEntitlement(t *testing.T) {
	// 1. Pure math checks: non-Premium unchanged, Premium applies exact percentages.
	if got := applyPremiumShopSilver(10000, false); got != 10000 {
		t.Fatalf("non-premium shop silver = %d, want 10000", got)
	}
	if got := applyPremiumShopSilver(10000, true); got != 9000 {
		t.Fatalf("premium shop silver = %d, want 9000 (-10%%)", got)
	}
	if got := applyPremiumWorkshopMult(1.2, false); math.Abs(got-1.2) > 1e-9 {
		t.Fatalf("non-premium workshop mult = %v, want 1.2", got)
	}
	if got := applyPremiumWorkshopMult(1.2, true); math.Abs(got-1.08) > 1e-9 {
		t.Fatalf("premium workshop mult = %v, want 1.08 (-10%%)", got)
	}
	if got := applyPremiumFishMarketSilver(5000, false); got != 5000 {
		t.Fatalf("non-premium market silver = %d, want 5000", got)
	}
	if got := applyPremiumFishMarketSilver(5000, true); got != 5500 {
		t.Fatalf("premium market silver = %d, want 5500 (+10%%)", got)
	}
	if got := applyPremiumCafeSilver(10000, false); got != 10000 {
		t.Fatalf("non-premium cafe silver = %d, want 10000", got)
	}
	if got := applyPremiumCafeSilver(10000, true); got != 11500 {
		t.Fatalf("premium cafe silver = %d, want 11500 (+15%%)", got)
	}

	// 2. DB entitlement checks (0=none, 1=timed expired/active, 2=permanent, tunable off).
	srv, db := newStaticRigTestServer(t)
	ctx := t.Context()
	const uid = int64(2001001)
	if _, err := db.EnsureProfile(ctx, uid); err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	if srv.hasActivePremium(ctx, uid, now) {
		t.Fatal("default profile without membership must not have active premium")
	}
	if _, err := db.SQL.Exec(`UPDATE profile SET membership=1, membership_exp=? WHERE uid=?`, now.Unix()-60, uid); err != nil {
		t.Fatal(err)
	}
	if srv.hasActivePremium(ctx, uid, now) {
		t.Fatal("expired timed membership must not have active premium")
	}
	if _, err := db.SQL.Exec(`UPDATE profile SET membership=1, membership_exp=? WHERE uid=?`, now.Unix()+3600, uid); err != nil {
		t.Fatal(err)
	}
	if !srv.hasActivePremium(ctx, uid, now) {
		t.Fatal("active timed membership must enable premium perks")
	}
	if _, err := db.SQL.Exec(`UPDATE profile SET membership=2, membership_exp=0 WHERE uid=?`, uid); err != nil {
		t.Fatal(err)
	}
	if !srv.hasActivePremium(ctx, uid, now) {
		t.Fatal("permanent membership must enable premium perks")
	}
	srv.tunCache = map[string]float64{"premium_perks_enabled": 0}
	srv.tunAt = time.Now()
	if srv.hasActivePremium(ctx, uid, now) {
		t.Fatal("premium_perks_enabled=0 must disable premium perks")
	}
}
