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

	// Verify every level in all 4 community tables has <= 3 items (client UI limit).
	for _, tbl := range []map[int64][]levelGift{communityLevelGiftTable, communityFloatGiftTable, communityBottomGiftTable, communitySpinGiftTable} {
		for lvl, gifts := range tbl {
			if len(gifts) > 3 {
				t.Fatalf("level %d has %d gifts (max 3 allowed for client display)", lvl, len(gifts))
			}
		}
	}

	// Level 1 -> 16 in steps, then L29 (Kupfersee) and L34 (Nordmeer)
	grants := s.grantLevelUpGifts(ctx, uid, 1, 16, 1)
	if len(grants) != 15 {
		t.Fatalf("expected 15 level-up gift milestones from L1->L16, got %d", len(grants))
	}
	copperGrants := s.grantLevelUpGifts(ctx, uid, 28, 29, 1)
	if len(copperGrants) != 1 {
		t.Fatalf("expected 1 level-up gift milestone at L29, got %d", len(copperGrants))
	}
	seaGrants := s.grantLevelUpGifts(ctx, uid, 33, 34, 1)
	if len(seaGrants) != 1 {
		t.Fatalf("expected 1 level-up gift milestone at L34, got %d", len(seaGrants))
	}

	// Idempotency: re-running L1->L16 must grant 0 new items
	dup := s.grantLevelUpGifts(ctx, uid, 1, 16, 1)
	if len(dup) != 0 {
		t.Fatalf("expected 0 duplicate grants on replay, got %d", len(dup))
	}

	wantCounts := map[string]int64{
		"box_baits_01":          1,
		"muckworm":              100,
		"porridge_pearl_barley": 200,
		"box_float_start":       1,
		"ef_land_net_3m":        1,
		"bloodworm":             300,
		"binoculars_01":         1,
		"camp_lamp":             1,
		"shovel_ny25":           1,
		"christmas_cup":         200,
		"christmas_dish":        200,
		"premium_7d":            3,
		"box_float_start_plus":  1,
		"box_float_pro":         1,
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

	// Verify premium_7d voucher rows from L5 + L10 + L12 exist as distinct usable voucher rows (3 rows of qty 1)
	var prem7Rows int
	if err := db.SQL.QueryRow(`SELECT COUNT(*) FROM item WHERE uid=? AND item_id='premium_7d'`, uid).Scan(&prem7Rows); err != nil {
		t.Fatal(err)
	}
	if prem7Rows != 3 {
		t.Fatalf("expected 3 distinct usable premium_7d voucher rows, got %d", prem7Rows)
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
		{18, 34},
		{19, 35},
		{20, 41},
		{21, 43},
		{25, 56},
		{30, 71},
		{31, 74},
		{40, 111},
		{50, 161},
		{60, 221},
		{61, 227},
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

func TestSkillPointsMilestoneAndProgression(t *testing.T) {
	t.Parallel()
	db := openSkillCraftTestDB(t)
	srv := newSkillsCraftServer(t, db)
	ctx := t.Context()

	// 0. Vanilla baseline (early_double_skill_points = 0) must remain unchanged (no milestones, 1/2/3/4/5).
	if got := srv.skillPointsTotalForLevel(10); got != 9 {
		t.Fatalf("vanilla L10 = %d, want 9", got)
	}
	if got := srv.skillPointsTotalForLevel(20); got != 20 {
		t.Fatalf("vanilla L20 = %d, want 20", got)
	}

	if err := db.TunableSet(ctx, "early_double_skill_points", "1", "test"); err != nil {
		t.Fatal(err)
	}
	srv.tunAt = time.Time{}

	// 1. Verify exact per-level delta (regular + milestone) for all transitions in the user table.
	deltaCases := []struct {
		lvl       int64
		wantDelta int64
	}{
		{2, 2}, {10, 2}, {18, 2}, {19, 1}, {20, 6}, {21, 2},
		{25, 7}, {30, 7}, {31, 3}, {35, 8}, {40, 8}, {41, 4},
		{45, 9}, {50, 9}, {51, 5}, {60, 10}, {61, 6},
	}
	for _, tc := range deltaCases {
		got := srv.skillPointsTotalForLevel(tc.lvl) - srv.skillPointsTotalForLevel(tc.lvl-1)
		if got != tc.wantDelta {
			t.Errorf("level %d delta = %d, want %d", tc.lvl, got, tc.wantDelta)
		}
	}

	// 2. Multi-level jump (18 -> 26 crosses L19, L20+5, L21..24, L25+5, L26), repeated sync & UID separation.
	uidA := int64(2009201)
	uidB := int64(2009202)
	if _, err := db.EnsureProfile(ctx, uidA); err != nil {
		t.Fatal(err)
	}
	if _, err := db.EnsureProfile(ctx, uidB); err != nil {
		t.Fatal(err)
	}
	_, _ = db.SQL.Exec(`UPDATE profile SET level=18, xp=? WHERE uid=?`, baseXp(18), uidA)
	_, _ = db.SQL.Exec(`UPDATE profile SET level=5, xp=? WHERE uid=?`, baseXp(5), uidB)

	if got := srv.skillAvailablePoints(ctx, uidA); got != 34 {
		t.Fatalf("uidA L18 skillAvailablePoints = %d, want 34", got)
	}
	// Multi-level jump to 26: L25=56 + L26(+2) = 58.
	_, _ = db.SQL.Exec(`UPDATE profile SET level=26, xp=? WHERE uid=?`, baseXp(26), uidA)
	for i := 0; i < 3; i++ {
		if got := srv.skillAvailablePoints(ctx, uidA); got != 58 {
			t.Fatalf("uidA L26 repeated check %d = %d, want 58", i, got)
		}
		if gotB := srv.skillAvailablePoints(ctx, uidB); gotB != 8 {
			t.Fatalf("uidB L5 skillAvailablePoints = %d, want 8", gotB)
		}
	}
	totA, _, _, avA := db.SkillPointsAvailable(ctx, uidA)
	if totA != 58 || avA != 58 {
		t.Fatalf("db.SkillPointsAvailable(uidA L26) = (%d, %d), want (58, 58)", totA, avA)
	}
}

func TestAnglerTypeOverridesRigSkillCatForLevelGifts(t *testing.T) {
	t.Parallel()
	db := openSkillCraftTestDB(t)
	srv := newSkillsCraftServer(t, db)
	ctx := t.Context()

	if err := db.TunableSet(ctx, "community_level_sets_enabled", "1", "test"); err != nil {
		t.Fatal(err)
	}
	srv.tunAt = time.Time{}

	// 1. Allrounder leveling up on a float rod (skillCat=1) must receive Allrounder L2 gifts (bloodworm=100), NOT float L2 gifts (porridge_pearl_barley).
	uidAll := int64(2009201)
	if _, err := db.EnsureProfile(ctx, uidAll); err != nil {
		t.Fatal(err)
	}
	if _, err := db.SQL.Exec(`INSERT INTO kv(k, v) VALUES(?, ?)`, "angler_type:2009201", "allrounder"); err != nil {
		t.Fatal(err)
	}
	grantsAll := srv.grantLevelUpGifts(ctx, uidAll, 1, 2, 1)
	if len(grantsAll) != 1 {
		t.Fatalf("expected 1 level grant for Allrounder L2, got %d", len(grantsAll))
	}
	var gotBloodworm int
	_ = db.SQL.QueryRow(`SELECT COALESCE(SUM(qty),0) FROM item WHERE uid=? AND item_id='bloodworm' AND container='backpack'`, uidAll).Scan(&gotBloodworm)
	if gotBloodworm != 100 {
		t.Fatalf("Allrounder L2 expected bloodworm=100, got %d", gotBloodworm)
	}

	// 2. Spinning angler leveling up on a float rod (skillCat=1) to L3 must receive Spin L3 gifts (box_spin_start=1), NOT float L3 gifts.
	uidSpin := int64(2009202)
	if _, err := db.EnsureProfile(ctx, uidSpin); err != nil {
		t.Fatal(err)
	}
	if _, err := db.SQL.Exec(`INSERT INTO kv(k, v) VALUES(?, ?)`, "angler_type:2009202", "spin"); err != nil {
		t.Fatal(err)
	}
	grantsSpin := srv.grantLevelUpGifts(ctx, uidSpin, 2, 3, 1)
	if len(grantsSpin) != 1 {
		t.Fatalf("expected 1 level grant for Spin L3, got %d", len(grantsSpin))
	}
	var gotSpinBox int
	_ = db.SQL.QueryRow(`SELECT COALESCE(SUM(qty),0) FROM item WHERE uid=? AND item_id='box_spin_start' AND container='backpack'`, uidSpin).Scan(&gotSpinBox)
	if gotSpinBox != 1 {
		t.Fatalf("Spin L3 expected box_spin_start=1, got %d", gotSpinBox)
	}
}

func TestAP12LevelGiftsNoDuplicateEquipmentAndL1To50Plan(t *testing.T) {
	t.Parallel()
	s, db := newRigTestServer(t)
	ctx := t.Context()
	if err := db.TunableSet(ctx, "community_level_sets_enabled", "1", "test"); err != nil {
		t.Fatal(err)
	}
	s.tunAt = time.Time{}

	specs := []struct {
		uid        int64
		anglerType string
		rigCat     int64
	}{
		{2009301, "float", 1},
		{2009302, "bottom", 3},
		{2009303, "spin", 2},
		{2009304, "allrounder", 0},
	}

	for _, sp := range specs {
		if _, err := db.EnsureProfile(ctx, sp.uid); err != nil {
			t.Fatal(err)
		}
		if _, err := db.SQL.Exec(`INSERT INTO kv(k, v) VALUES(?, ?)`, "angler_type:"+string(rune('0'))+""+
			func() string { return "" }(), sp.anglerType); err == nil {
		}
		if _, err := db.SQL.Exec(`INSERT OR REPLACE INTO kv(k, v) VALUES(?, ?)`,
			"angler_type:"+fmtInt64(sp.uid), sp.anglerType); err != nil {
			t.Fatal(err)
		}

		// Level 1 -> 14 and milestone progression up to Level 50
		g14 := s.grantLevelUpGifts(ctx, sp.uid, 1, 14, sp.rigCat)
		if len(g14) != 13 {
			t.Fatalf("%s: expected 13 milestones L1->L14, got %d", sp.anglerType, len(g14))
		}
		g50 := s.grantLevelUpGifts(ctx, sp.uid, 14, 50, sp.rigCat)
		if len(g50) == 0 {
			t.Fatalf("%s: expected milestone gifts between L15 and L50", sp.anglerType)
		}

		// Verify no unique equipment/box/tool was granted twice to this UID
		rows, err := db.SQL.Query(`
			SELECT i.item_id, COUNT(*)
			FROM item i
			JOIN item_def d ON d.item_id = i.item_id
			WHERE i.uid = ? AND d.category IN (3, 6, 35, 40, 41, 55)
			GROUP BY i.item_id
			HAVING COUNT(*) > 1`, sp.uid)
		if err != nil {
			t.Fatal(err)
		}
		for rows.Next() {
			var iid string
			var cnt int
			_ = rows.Scan(&iid, &cnt)
			t.Errorf("%s (uid=%d): duplicate unique equipment/box %q granted %d times", sp.anglerType, sp.uid, iid, cnt)
		}
		rows.Close()
	}

	// Verify sub-part duplicate check: owning tele_10049_WS20 individually blocks box_float_start_plus at L6
	uidSub := int64(2009305)
	if _, err := db.EnsureProfile(ctx, uidSub); err != nil {
		t.Fatal(err)
	}
	if _, err := db.SQL.Exec(`INSERT OR REPLACE INTO kv(k, v) VALUES(?, ?)`, "angler_type:2009305", "float"); err != nil {
		t.Fatal(err)
	}
	rodItem, err := s.prepareNewItem(ctx, uidSub, "tele_10049_WS20", "backpack", 1, "")
	if err != nil {
		t.Fatalf("prepareNewItem tele_10049_WS20: %v", err)
	}
	txSub, err := beginEconomyTx(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := grantPreparedItemTx(ctx, txSub, rodItem, true); err != nil {
		_ = txSub.Rollback()
		t.Fatal(err)
	}
	if err := txSub.Commit(); err != nil {
		t.Fatal(err)
	}
	_ = s.grantLevelUpGifts(ctx, uidSub, 5, 6, 1)
	var gotFloatPlus int
	_ = db.SQL.QueryRow(`SELECT COUNT(*) FROM item WHERE uid=? AND item_id='box_float_start_plus'`, uidSub).Scan(&gotFloatPlus)
	if gotFloatPlus != 0 {
		t.Fatalf("expected box_float_start_plus to be skipped when tele_10049_WS20 is already owned, got %d", gotFloatPlus)
	}

	// Verify Baitcasting skill prerequisite: spin L14 without Baitcasting skill skips box_cast_belaya
	uidNoCast := int64(2009306)
	if _, err := db.EnsureProfile(ctx, uidNoCast); err != nil {
		t.Fatal(err)
	}
	if _, err := db.SQL.Exec(`INSERT OR REPLACE INTO kv(k, v) VALUES(?, ?)`, "angler_type:2009306", "spin"); err != nil {
		t.Fatal(err)
	}
	_ = s.grantLevelUpGifts(ctx, uidNoCast, 13, 14, 2)
	var gotCastBox int
	_ = db.SQL.QueryRow(`SELECT COUNT(*) FROM item WHERE uid=? AND item_id='box_cast_belaya'`, uidNoCast).Scan(&gotCastBox)
	if gotCastBox != 0 {
		t.Fatalf("expected box_cast_belaya to be skipped without Baitcasting skill, got %d", gotCastBox)
	}
}

func fmtInt64(v int64) string {
	if v == 0 {
		return "0"
	}
	var buf [20]byte
	i := len(buf)
	for v > 0 {
		i--
		buf[i] = byte('0' + v%10)
		v /= 10
	}
	return string(buf[i:])
}
