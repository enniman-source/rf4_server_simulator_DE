package gameserver

import (
	"testing"
	"time"
)

func TestCommunityLevelUpSetsAndStaggeredPremiumVouchers(t *testing.T) {
	t.Parallel()
	s, db := newRigTestServer(t)
	ctx := t.Context()
	uid := int64(2009101)
	if _, err := db.EnsureProfile(ctx, uid); err != nil {
		t.Fatal(err)
	}
	if err := db.TunableSet(ctx, "community_level_sets_enabled", "1", "test"); err != nil {
		t.Fatal(err)
	}
	s.tunAt = time.Time{}

	// Level 1 -> 14 in steps, then 33 -> 34 (Nordmeer)
	grants := s.grantLevelUpGifts(ctx, uid, 1, 14, 1)
	if len(grants) != 13 {
		t.Fatalf("expected 13 level-up gift milestones from L1->L14, got %d", len(grants))
	}
	seaGrants := s.grantLevelUpGifts(ctx, uid, 33, 34, 1)
	if len(seaGrants) != 1 {
		t.Fatalf("expected 1 level-up gift milestone at L34, got %d", len(seaGrants))
	}

	// Idempotency: re-running L1->L14 must grant 0 new items
	dup := s.grantLevelUpGifts(ctx, uid, 1, 14, 1)
	if len(dup) != 0 {
		t.Fatalf("expected 0 duplicate grants on replay, got %d", len(dup))
	}

	wantCounts := map[string]int64{
		"box_float_start":        1,
		"box_ff_pearl_barley_10": 1,
		"worm_01":                30,
		"box_float_start_plus":   2,
		"ef_land_net_3m":         1,
		"premium_7d":             2,
		"dough_honey":            30,
		"dough_sweet":            30,
		"porridge_semolina":      30,
		"camp_lamp":              1,
		"box_bloodworm_20":       1,
		"box_float_pro":          2,
		"f_chair_03_camo":        1,
		"mono_15067":             1,
		"box_ff_pearl_barley_20": 1,
		"premium_3d":             2,
		"feeder_10048_FD390":     1,
		"box_cast_belaya":        1,
		"box_bloodworm_50":       1,
	}
	for itemID, want := range wantCounts {
		var got int64
		if err := db.SQL.QueryRow(`SELECT COALESCE(SUM(qty),0) FROM item WHERE uid=? AND item_id=? AND container='backpack'`,
			uid, itemID).Scan(&got); err != nil {
			t.Fatalf("query %s: %v", itemID, err)
		}
		if got != want {
			t.Errorf("backpack qty for %s = %d, want %d", itemID, got, want)
		}
	}

	// Verify premium_7d voucher rows from L4 + L14 exist as distinct usable voucher rows (2 rows of qty 1)
	var prem7Rows int
	if err := db.SQL.QueryRow(`SELECT COUNT(*) FROM item WHERE uid=? AND item_id='premium_7d'`, uid).Scan(&prem7Rows); err != nil {
		t.Fatal(err)
	}
	if prem7Rows != 2 {
		t.Fatalf("expected 2 distinct usable premium_7d voucher rows, got %d", prem7Rows)
	}
}

func TestEarlyDoubleSkillPointsFromLevel1(t *testing.T) {
	t.Parallel()
	db := openSkillCraftTestDB(t)
	srv := newSkillsCraftServer(t, db)
	ctx := t.Context()
	uid := int64(2009102)
	if _, err := db.EnsureProfile(ctx, uid); err != nil {
		t.Fatal(err)
	}
	if _, err := db.SQL.Exec(`UPDATE profile SET level=10, xp=? WHERE uid=?`, baseXp(10), uid); err != nil {
		t.Fatal(err)
	}

	// Default (off in bare test DB): L10 -> 9 points
	if got := srv.skillAvailablePoints(ctx, uid); got != 9 {
		t.Fatalf("baseline L10 skill points = %d, want 9", got)
	}

	// Enable early_double_skill_points = 1: 2 pts/level from L2..L19
	if err := db.TunableSet(ctx, "early_double_skill_points", "1", "test"); err != nil {
		t.Fatal(err)
	}
	srv.tunAt = time.Time{}

	cases := []struct {
		lvl  int64
		want int64
	}{
		{1, 0},
		{2, 2},
		{3, 4},
		{5, 8},
		{10, 18},
		{19, 36},
		{20, 38},
		{30, 59},
		{58, 171},
	}
	for _, tc := range cases {
		if got := srv.skillPointsTotalForLevel(tc.lvl); got != tc.want {
			t.Errorf("skillPointsTotalForLevel(%d) = %d, want %d", tc.lvl, got, tc.want)
		}
	}

	if got := srv.skillAvailablePoints(ctx, uid); got != 18 {
		t.Fatalf("boosted L10 skillAvailablePoints = %d, want 18", got)
	}
	tree, err := srv.BuildSkillTree311(ctx, uid, ^uint64(0))
	if err != nil {
		t.Fatalf("BuildSkillTree311: %v", err)
	}
	if avail := u32Of(tree.Field(0).Num); avail != 18 {
		t.Fatalf("BuildSkillTree311 avail = %d, want 18", avail)
	}

	// Verify admin panel DB helper matches gameserver 1:1
	total, spent, bonus, avail := db.SkillPointsAvailable(ctx, uid)
	if total != 18 || spent != 0 || bonus != 0 || avail != 18 {
		t.Fatalf("db.SkillPointsAvailable = (%d,%d,%d,%d), want (18,0,0,18)", total, spent, bonus, avail)
	}
}
