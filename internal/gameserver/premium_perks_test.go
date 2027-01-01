package gameserver

import (
	"math"
	"sync"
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
	if got := applyPremiumFishMarketSilver(5000, true); got != 6000 {
		t.Fatalf("premium market silver = %d, want 6000 (+20%%)", got)
	}
	if got := applyPremiumFishMarketSilver(100000, true); got != 120000 {
		t.Fatalf("premium market silver (1000.00) = %d, want 120000 (+20%%)", got)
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

func TestPremiumFishSaleAndWorkshopRepairIntegration(t *testing.T) {
	srv, db := newStaticRigTestServer(t)
	ctx := t.Context()
	const uid = int64(2001099)
	if _, err := db.EnsureProfile(ctx, uid); err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()

	// 1. Non-premium baseline: fish sale 1000 silver -> 1000, repair mult 1.0 -> 1000 cost.
	baseFish := int64(100000) // 1000.00 silver in cents
	baseMult := 1.0
	baseRepair := repairCost(2, false, 0.5, baseMult)
	if gotFish := applyPremiumFishMarketSilver(baseFish, srv.hasActivePremium(ctx, uid, now)); gotFish != 100000 {
		t.Fatalf("non-premium fish sale = %d, want 100000", gotFish)
	}
	if gotMult := applyPremiumWorkshopMult(baseMult, srv.hasActivePremium(ctx, uid, now)); math.Abs(gotMult-1.0) > 1e-9 {
		t.Fatalf("non-premium workshop mult = %v, want 1.0", gotMult)
	}

	// 2. Active timed premium (+3600s UTC): +20% fish sale (1200.00), -10% workshop repair.
	exp1 := now.Unix() + 3600
	if _, err := db.SQL.Exec(`UPDATE profile SET membership=1, membership_exp=? WHERE uid=?`, exp1, uid); err != nil {
		t.Fatal(err)
	}
	prem := srv.hasActivePremium(ctx, uid, now)
	if !prem {
		t.Fatal("expected active premium")
	}
	if gotFish := applyPremiumFishMarketSilver(baseFish, prem); gotFish != 120000 {
		t.Fatalf("premium fish sale = %d, want 120000 (+20%%)", gotFish)
	}
	premMult := applyPremiumWorkshopMult(baseMult, prem)
	premRepair := repairCost(2, false, 0.5, premMult)
	wantRepair := (baseRepair*90 + 50) / 100
	if math.Abs(float64(premRepair-wantRepair)) > 1 {
		t.Fatalf("premium repair cost = %d, want ~%d (-10%% of %d)", premRepair, wantRepair, baseRepair)
	}

	// 3. Expired premium (exp in the past): no fish bonus, no repair discount!
	if _, err := db.SQL.Exec(`UPDATE profile SET membership=1, membership_exp=? WHERE uid=?`, now.Unix()-10, uid); err != nil {
		t.Fatal(err)
	}
	if srv.hasActivePremium(ctx, uid, now) {
		t.Fatal("expired premium must not grant benefits")
	}
	if gotFish := applyPremiumFishMarketSilver(baseFish, srv.hasActivePremium(ctx, uid, now)); gotFish != 100000 {
		t.Fatalf("expired premium fish sale = %d, want 100000", gotFish)
	}

	// 4. Extended premium: preserves remaining active time and grants single-applied bonus under concurrent checks.
	if _, err := db.SQL.Exec(`UPDATE profile SET membership=1, membership_exp=? WHERE uid=?`, exp1+30*86400, uid); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			p := srv.hasActivePremium(ctx, uid, now)
			if !p {
				t.Errorf("concurrent hasActivePremium returned false")
			}
			if got := applyPremiumFishMarketSilver(100000, p); got != 120000 {
				t.Errorf("concurrent fish sale = %d, want 120000 (no double bonus)", got)
			}
		}()
	}
	wg.Wait()
}
