package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"
)

func testDBPath(t *testing.T) string {
	t.Helper()
	p := filepath.Join("..", "..", "data", "rf4server.db")
	if !fileExists(p) {
		t.Skip("data/rf4server.db not present in workspace")
	}
	return p
}

func TestFeaturedSpotsDiverseAndValid(t *testing.T) {
	eng := NewSpotEngine(testDBPath(t))
	now := time.Date(2026, 12, 25, 9, 0, 0, 0, time.UTC)

	cards, err := eng.FeaturedSpots(0, now)
	if err != nil {
		t.Fatalf("FeaturedSpots failed: %v", err)
	}
	if len(cards) != 5 {
		t.Fatalf("expected 5 featured spots, got %d", len(cards))
	}
	if !isStarterFreeWater(cards[0].Loc) || !isStarterFreeWater(cards[1].Loc) {
		t.Errorf("first 2 featured spots must be from free starter waters, got %s and %s", cards[0].WaterDE, cards[1].WaterDE)
	}
	for i := 2; i < 5; i++ {
		if isStarterFreeWater(cards[i].Loc) {
			t.Errorf("featured spot %d should be a non-starter water, got %s", i, cards[i].WaterDE)
		}
	}
	seenWaters := map[string]bool{}
	for _, c := range cards {
		if c.WaterDE == "" || c.FishDE == "" || c.StandHUD == "" || c.TargetHUD == "" || len(c.TopBaits) == 0 {
			t.Errorf("incomplete featured card: %+v", c)
		}
		if seenWaters[c.Loc] {
			t.Errorf("duplicate water in featured spots: %s", c.WaterDE)
		}
		seenWaters[c.Loc] = true
		t.Logf("Featured: %s | %s (%s) | %s -> %s | %s | %s | %v | %s",
			c.WaterDE, c.FishDE, c.Method, c.StandHUD, c.TargetHUD, c.ClipLabel, c.DepthLabel, c.TopBaits, c.RemainingTxt)
	}

	// Shuffle=1 should produce a different set than shuffle=0.
	cards2, err := eng.FeaturedSpots(1, now)
	if err != nil {
		t.Fatalf("FeaturedSpots(1) failed: %v", err)
	}
	same := 0
	for i := range cards {
		if i < len(cards2) && cards[i].Loc == cards2[i].Loc && cards[i].FishKey == cards2[i].FishKey {
			same++
		}
	}
	if same == len(cards) {
		t.Errorf("shuffle=1 returned identical spots to shuffle=0")
	}
}

func TestAll18WatersHaveActiveSpots(t *testing.T) {
	eng := NewSpotEngine(testDBPath(t))
	now := time.Date(2026, 12, 25, 9, 0, 0, 0, time.UTC)

	for _, w := range AllWaters {
		res, err := eng.WaterSpots(w.Loc, now)
		if err != nil {
			t.Fatalf("WaterSpots(%s) failed: %v", w.NameDE, err)
		}
		if len(res.Spots) == 0 {
			t.Errorf("water %s (%s) returned 0 active spots", w.NameDE, w.Loc)
		}
		t.Logf("%-22s (Lvl %2d): %2d aktive Spots (Top: %s @ %s -> %s, %s)",
			w.NameDE, w.Level, len(res.Spots), res.Spots[0].FishDE, res.Spots[0].StandHUD, res.Spots[0].TargetHUD, res.Spots[0].ClipLabel)
	}
}

func TestHTTPAPIHandlers(t *testing.T) {
	dbPath := testDBPath(t)
	root, _ := filepath.Abs(filepath.Join("..", ".."))
	mgr := &Manager{
		root:       root,
		configPath: filepath.Join(root, "config.yaml"),
		dbPath:     dbPath,
		prefsPath:  filepath.Join(root, "data", "launcher_prefs.json"),
		ports:      loadServerPorts(filepath.Join(root, "config.yaml")),
		httpClient: &http.Client{Timeout: 300 * time.Millisecond},
	}
	eng := NewSpotEngine(dbPath)
	mux := http.NewServeMux()
	registerRoutes(mux, mgr, eng, func() {})

	endpoints := []string{
		"/",
		"/api/ping",
		"/api/status",
		"/api/waters",
		"/api/spots/featured",
		"/api/spots/water?loc=%E7%99%BD%E6%B2%B3", // Belaja
		"/api/catches?limit=5",
		"/api/events",
		"/api/tuning",
		"/api/players",
		"/api/points",
		"/api/admin/auth",
		"/api/shop/bundles",
		"/api/shop/search?q=premium",
	}
	for _, ep := range endpoints {
		req := httptest.NewRequest(http.MethodGet, ep, nil)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Errorf("GET %s returned %d: %s", ep, rec.Code, rec.Body.String())
			continue
		}
		if ep != "/" {
			var v any
			if err := json.Unmarshal(rec.Body.Bytes(), &v); err != nil {
				t.Errorf("GET %s invalid JSON: %v", ep, err)
			}
		}
	}
	// Admin-only endpoint must reject when locked.
	req := httptest.NewRequest(http.MethodGet, "/api/items/search?q=premium", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Errorf("GET /api/items/search when locked returned %d, want 403", rec.Code)
	}
	// Hidden shop search code rf4SuperAdmin unlocks admin session.
	req = httptest.NewRequest(http.MethodGet, "/api/shop/search?q=rf4SuperAdmin", nil)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !mgr.IsAdminUnlocked() {
		t.Errorf("GET /api/shop/search?q=rf4SuperAdmin failed to unlock: code=%d unlocked=%v body=%s", rec.Code, mgr.IsAdminUnlocked(), rec.Body.String())
	}
	req = httptest.NewRequest(http.MethodGet, "/api/items/search?q=premium", nil)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("GET /api/items/search after unlock returned %d, want 200", rec.Code)
	}
}

func TestExclusiveEventToggleOnTempDB(t *testing.T) {
	tmp := filepath.Join(t.TempDir(), "test.db")
	db, err := openReadWriteDB(tmp)
	if err != nil {
		t.Fatalf("open tmp db: %v", err)
	}
	_, err = db.Exec(`
		CREATE TABLE tunables(key TEXT PRIMARY KEY, value TEXT NOT NULL, updated_by TEXT NOT NULL DEFAULT '', updated_ts REAL NOT NULL DEFAULT 0);
		CREATE TABLE admin_queue(id INTEGER PRIMARY KEY AUTOINCREMENT, payload TEXT NOT NULL, created_ts REAL NOT NULL);
	`)
	if err != nil {
		t.Fatalf("create tables: %v", err)
	}
	_ = db.Close()

	root, _ := filepath.Abs(filepath.Join("..", ".."))
	mgr := &Manager{root: root, dbPath: tmp}

	// Default factory state before any rows exist: all 12 branches active.
	st, err := mgr.GetEventsState()
	if err != nil || !st.IsFactoryAll {
		t.Fatalf("expected factory all state, got %+v err=%v", st, err)
	}

	// Verify all 6 active events have non-empty reward paths (including NY2024!).
	for _, opt := range st.Options {
		if opt.ID == "off" {
			continue
		}
		if len(opt.RewardPaths) != 2 {
			t.Errorf("event %s expected 2 reward branch paths, got %d", opt.ID, len(opt.RewardPaths))
		}
	}

	// Enable ONLY Neujahr 2024 WITH rewards -> branches 9,10 and RewardsActive=true!
	yes := true
	st, err = mgr.SetExclusiveEvent(EventActivateRequest{EventID: "ny2024", IncludeRewards: &yes, BranchMode: "both", DurationDays: 180})
	if err != nil {
		t.Fatalf("SetExclusiveEvent(ny2024): %v", err)
	}
	if st.ActiveID != "ny2024" || !st.NewYearEnabled || st.AnnivEnabled || st.CurrentBranches != "9,10" || !st.RewardsActive {
		t.Fatalf("unexpected state after ny2024: %+v", st)
	}

	// Enable ONLY 7-Jahre Jubiläum (2024) standard branch only -> branch 11, anniversary=1.
	st, err = mgr.SetExclusiveEvent(EventActivateRequest{EventID: "anniv2024", IncludeRewards: &yes, BranchMode: "main", DurationDays: 90})
	if err != nil {
		t.Fatalf("SetExclusiveEvent(anniv2024): %v", err)
	}
	if st.ActiveID != "anniv2024" || !st.AnnivEnabled || st.NewYearEnabled || st.CurrentBranches != "11" || !st.RewardsActive {
		t.Fatalf("unexpected state after anniv2024: %+v", st)
	}

	// Turn ALL events OFF -> both 0 and branches empty.
	st, err = mgr.SetExclusiveEvent(EventActivateRequest{EventID: "off"})
	if err != nil {
		t.Fatalf("SetExclusiveEvent(off): %v", err)
	}
	if st.ActiveID != "off" || st.AnnivEnabled || st.NewYearEnabled || st.CurrentBranches != "" || st.RewardsActive {
		t.Fatalf("unexpected state after off: %+v", st)
	}

	// Test Tuning save & read roundtrip on temp DB.
	ts, err := mgr.SaveTuningState(TuningState{
		WorkshopInstantRepair: true,
		ConditionHealthOn:     false,
		ConditionFishingPause: true,
		HappyHourEnabled:      true,
		HappyHourDailyMinutes: 180,
		BiteOffEnabled:        false,
		BiteDelayScale:        0.85,
		SonarEcho:             true,
		SkillGainMode:         "fixed100",
	})
	if err != nil {
		t.Fatalf("SaveTuningState: %v", err)
	}
	if !ts.WorkshopInstantRepair || ts.ConditionHealthOn || !ts.ConditionFishingPause || ts.HappyHourDailyMinutes != 180 || ts.SkillGainMode != "fixed100" {
		t.Fatalf("unexpected tuning state: %+v", ts)
	}
}

func TestCompassDirectionAndActiveTime(t *testing.T) {
	cases := []struct {
		dx, dz float64
		want   string
	}{
		{0, 15, "Norden (N)"},
		{15, 15, "Nordosten (NO)"},
		{15, 0, "Osten (O)"},
		{15, -15, "Südosten (SO)"},
		{0, -15, "Süden (S)"},
		{-15, -15, "Südwesten (SW)"},
		{-15, -5, "Westen (W)"},
		{-15, 15, "Nordwesten (NW)"},
	}
	for _, tc := range cases {
		if got := compassDirectionDE(tc.dx, tc.dz); got != tc.want {
			t.Errorf("compassDirectionDE(%v,%v) = %q, want %q", tc.dx, tc.dz, got, tc.want)
		}
	}
	if got := activeTimeLabelFor("eel"); got != "Nacht (19–09 Uhr)" {
		t.Errorf("activeTimeLabelFor(eel) = %q, want Nacht (19–09 Uhr)", got)
	}
}

func TestPointsSystemSpotUnlockShopAndAdminAuth(t *testing.T) {
	tmp := filepath.Join(t.TempDir(), "points_test.db")
	db, err := openReadWriteDB(tmp)
	if err != nil {
		t.Fatalf("open tmp db: %v", err)
	}
	_, err = db.Exec(`
		CREATE TABLE profile(uid INTEGER PRIMARY KEY, name TEXT, level INTEGER, xp INTEGER, silver INTEGER, gold INTEGER, membership INTEGER, membership_exp INTEGER, updated_ts REAL);
		INSERT INTO profile VALUES(1001001, 'TestAngler', 20, 0, 5000, 0, 0, 0, 0);
		CREATE TABLE catch_log(id INTEGER PRIMARY KEY AUTOINCREMENT, uid INTEGER, fish_key TEXT, grade INTEGER, weight_g INTEGER);
		CREATE TABLE tunables(key TEXT PRIMARY KEY, value TEXT NOT NULL, updated_by TEXT NOT NULL DEFAULT '', updated_ts REAL NOT NULL DEFAULT 0);
		CREATE TABLE admin_queue(id INTEGER PRIMARY KEY AUTOINCREMENT, payload TEXT NOT NULL, created_ts REAL NOT NULL);
	`)
	if err != nil {
		t.Fatalf("create tables: %v", err)
	}
	_ = db.Close()

	root, _ := filepath.Abs(filepath.Join("..", ".."))
	mgr := &Manager{root: root, dbPath: tmp}

	// 1. Initial welcome points = 20.
	st, err := mgr.SyncAndGetPoints(1001001)
	if err != nil || st.Balance != 20 {
		t.Fatalf("expected 20 initial welcome points, got %+v err=%v", st, err)
	}

	// 2. Insert 4 new catches: normal(+1), chat(+2), trophy(+10), super(+25) => +38 => 58 pts.
	db, _ = openReadWriteDB(tmp)
	_, err = db.Exec(`
		INSERT INTO catch_log(uid, fish_key, grade, weight_g) VALUES
			(1001001, 'c.roach', 1, 120),
			(1001001, 'c.roach', 2, 450),
			(1001001, 'tench', 3, 4200),
			(1001001, 'eel', 4, 4900);
	`)
	_ = db.Close()
	if err != nil {
		t.Fatalf("insert catches: %v", err)
	}

	st, err = mgr.SyncAndGetPoints(1001001)
	if err != nil || st.Balance != 58 || st.NewlyEarned != 38 {
		t.Fatalf("expected balance=58 newly=38, got %+v err=%v", st, err)
	}
	// Re-syncing must NOT double-count catches!
	st2, err := mgr.SyncAndGetPoints(1001001)
	if err != nil || st2.Balance != 58 || st2.NewlyEarned != 0 {
		t.Fatalf("double-count detected: %+v err=%v", st2, err)
	}

	// 3. Unlock a spot costs 10 pts once per 5h period.
	now := time.Date(2026, 12, 25, 18, 0, 0, 0, time.UTC)
	st, err = mgr.UnlockSpot(1001001, "白河", "riv_brown_trout", now)
	if err != nil || st.Balance != 48 {
		t.Fatalf("expected balance=48 after spot unlock, got %+v err=%v", st, err)
	}
	// Second unlock for same spot in same period is free.
	st, err = mgr.UnlockSpot(1001001, "白河", "riv_brown_trout", now)
	if err != nil || st.Balance != 48 {
		t.Fatalf("expected repeat unlock free (48), got %+v err=%v", st, err)
	}

	// Verify spot locking: 2 free starter tips (Moskitosee & Windenbach), 1 unlocked Belaja, 1 locked Belaja, 1 locked Kuori.
	unlockedMap := mgr.UnlockedSpotsMap(1001001, now)
	cards := []ActiveSpotCard{
		{Loc: "克马羚诺也湖", FishKey: "eel", StandHUD: "50:80", TopBaits: []string{"Fischfetzen"}},
		{Loc: "惟有诺克河", FishKey: "burbot", StandHUD: "108:101", TopBaits: []string{"Köderfisch"}},
		{Loc: "白河", FishKey: "riv_brown_trout", StandHUD: "72:39", TopBaits: []string{"Spiker #2"}},
		{Loc: "白河", FishKey: "taimen", StandHUD: "71:70", TopBaits: []string{"Wobbler"}},
		{Loc: "廓里湖", FishKey: "lake_trout", StandHUD: "120:105", TopBaits: []string{"Blinker"}},
	}
	masked := applySpotLocks(cards, unlockedMap, false, 2)
	if masked[0].Locked || !masked[0].IsFreeTip || masked[1].Locked || !masked[1].IsFreeTip {
		t.Fatalf("first 2 starter cards should be free tips, got %+v and %+v", masked[0], masked[1])
	}
	if masked[2].Locked || masked[2].StandHUD != "72:39" {
		t.Fatalf("unlocked card should be visible, got %+v", masked[2])
	}
	if !masked[3].Locked || len(masked[3].TopBaits) != 0 || masked[3].StandHUD == "71:70" {
		t.Fatalf("locked card leaked spot data: %+v", masked[3])
	}
	if !masked[4].Locked || masked[4].IsFreeTip {
		t.Fatalf("non-starter card must stay locked: %+v", masked[4])
	}

	// 4. Test hidden rf4SuperAdmin code unlock + silver_1000 (-100), gold_100 (-5000),
	// event_mystery_box (-60), and premium_30d (-2000).
	if _, err := mgr.AdminAdjustPoints(1001001, 100, "test"); err == nil {
		t.Fatal("AdminAdjustPoints must fail when admin is locked")
	}
	if _, err := mgr.UnlockAdminByCode("falsch"); err == nil {
		t.Fatal("wrong code must be rejected")
	}
	if _, err := mgr.UnlockAdminByCode("rf4superadmin"); err == nil {
		t.Fatal("wrong case code must be rejected")
	}
	auth, err := mgr.UnlockAdminByCode("rf4SuperAdmin")
	if err != nil || !auth.Unlocked {
		t.Fatalf("valid code unlock failed: %+v err=%v", auth, err)
	}
	auth = mgr.LogoutAdmin()
	if auth.Unlocked {
		t.Fatal("expected locked after logout")
	}
	if auth, err := mgr.UnlockAdminByCode("rf4SuperAdmin"); err != nil || !auth.Unlocked {
		t.Fatalf("re-unlock failed: %+v err=%v", auth, err)
	}
	st, err = mgr.AdminAdjustPoints(1001001, 7200, "Bonus")
	if err != nil || st.Balance != 7248 {
		t.Fatalf("expected balance=7248 after admin +7200, got %+v err=%v", st, err)
	}
	st, _, err = mgr.RedeemShopBundle(1001001, "silver_1000")
	if err != nil || st.Balance != 7148 {
		t.Fatalf("expected balance=7148 after silver_1000 (-100), got %+v err=%v", st, err)
	}
	st, _, err = mgr.RedeemShopBundle(1001001, "gold_100")
	if err != nil || st.Balance != 2148 {
		t.Fatalf("expected balance=2148 after gold_100 (-5000), got %+v err=%v", st, err)
	}
	st, msg, err := mgr.RedeemShopBundle(1001001, "event_mystery_box")
	if err != nil || st.Balance != 2088 || msg == "" {
		t.Fatalf("expected balance=2088 after event_mystery_box (-60), got %+v msg=%q err=%v", st, msg, err)
	}
	st, _, err = mgr.RedeemShopBundle(1001001, "premium_30d")
	if err != nil || st.Balance != 88 {
		t.Fatalf("expected balance=88 after premium_30d (-2000), got %+v err=%v", st, err)
	}

	// Verify profile balances updated correctly: silver=5000+100000, gold=0+10000, membership=1.
	db, err = openReadOnlyDB(tmp)
	if err != nil {
		t.Fatalf("reopen tmp db: %v", err)
	}
	defer db.Close()
	var silver, gold, mem int64
	if err := db.QueryRow(`SELECT silver, gold, membership FROM profile WHERE uid=1001001`).Scan(&silver, &gold, &mem); err != nil {
		t.Fatalf("scan profile: %v", err)
	}
	if silver != 105000 || gold != 10000 || mem != 1 {
		t.Fatalf("unexpected profile after bundles: silver=%d gold=%d membership=%d", silver, gold, mem)
	}
}

func TestEventMysteryBoxItemsExistInStaticDB(t *testing.T) {
	staticPath := filepath.Join("..", "..", "server_data", "static.sqlite3")
	if !fileExists(staticPath) {
		t.Skip("server_data/static.sqlite3 not present")
	}
	db, err := openReadOnlyDB(staticPath)
	if err != nil {
		t.Fatalf("open static.sqlite3: %v", err)
	}
	defer db.Close()

	all := make([]mysteryReward, 0, len(eventMysteryBoxesPool)+len(eventMysteryExtrasPool)+len(eventMysteryGrandPool))
	all = append(all, eventMysteryBoxesPool...)
	all = append(all, eventMysteryExtrasPool...)
	all = append(all, eventMysteryGrandPool...)

	seen := map[string]bool{}
	for _, r := range all {
		if seen[r.ItemID] {
			t.Errorf("duplicate item_id in mystery pools: %s", r.ItemID)
		}
		seen[r.ItemID] = true
		var found string
		if err := db.QueryRow(`SELECT item_id FROM item_def WHERE item_id=?`, r.ItemID).Scan(&found); err != nil {
			t.Errorf("mystery reward item_id %q (%s) missing from static.sqlite3 item_def: %v", r.ItemID, r.LabelDE, err)
		}
	}
	t.Logf("Verified %d unique Event Mystery Box items exist in static.sqlite3", len(all))
}

func TestCatchBookHighlightsAndLimit30(t *testing.T) {
	eng := NewSpotEngine(testDBPath(t))
	sum, err := eng.RecentCatches(30)
	if err != nil {
		t.Fatalf("RecentCatches(30) failed: %v", err)
	}
	if len(sum.Recent) > 30 {
		t.Fatalf("expected at most 30 recent catches, got %d", len(sum.Recent))
	}
	if sum.TotalCatches > 0 {
		if sum.BestSilverVal <= 0 || sum.BestSilverInfo == "" {
			t.Errorf("expected best silver highlight, got val=%d info=%q", sum.BestSilverVal, sum.BestSilverInfo)
		}
		if sum.StrongestFishDE == "" || sum.StrongestInfo == "" {
			t.Errorf("expected strongest fish highlight, got %q / %q", sum.StrongestFishDE, sum.StrongestInfo)
		}
		if sum.RiskiestFishDE == "" || sum.RiskiestInfo == "" {
			t.Errorf("expected riskiest fish highlight, got %q / %q", sum.RiskiestFishDE, sum.RiskiestInfo)
		}
		t.Logf("Fangbuch Highlights: Total=%d | Arten=%d | Größter=%s (%s) | Silber=%s (%s) | Kampfstärkster=%s (%s) | Riskantester=%s (%s · %s)",
			sum.TotalCatches, sum.SpeciesCaught,
			sum.BiggestFishDE, sum.BiggestWeightTxt,
			sum.BestSilverTxt, sum.BestSilverInfo,
			sum.StrongestFishDE, sum.StrongestInfo,
			sum.RiskiestFishDE, sum.RiskiestBadgeTxt, sum.RiskiestInfo)
	}
}
