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
	if len(cards) != 3 {
		t.Fatalf("expected 3 featured farm spots, got %d", len(cards))
	}
	wantWaters := []string{"克马羚诺也湖", "惟有诺克河", "旧奥斯特罗格湖"}
	for i, wLoc := range wantWaters {
		if cards[i].Loc != wLoc {
			t.Errorf("featured spot %d got loc=%s (%s), want %s", i, cards[i].Loc, cards[i].WaterDE, wLoc)
		}
		if cards[i].Locked || !cards[i].IsFreeTip {
			t.Errorf("featured spot %d must be unlocked free farm spot", i)
		}
		if !isCasualFarmFish(cards[i].FishKey) {
			t.Errorf("featured spot %d (%s) should be a casual farm fish", i, cards[i].FishKey)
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
		"/api/quests",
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
	// Hidden shop search code rf4TopEvent unlocks classic Christmas & Anniversary events tab (case-sensitive).
	if _, err := mgr.UnlockEventsByCode("rf4topevent"); err == nil {
		t.Errorf("wrong case rf4topevent must be rejected")
	}
	req = httptest.NewRequest(http.MethodGet, "/api/shop/search?q=rf4TopEvent", nil)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !mgr.IsEventsUnlocked() {
		t.Errorf("GET /api/shop/search?q=rf4TopEvent failed to unlock events: code=%d unlocked=%v body=%s", rec.Code, mgr.IsEventsUnlocked(), rec.Body.String())
	}
	if st := mgr.LogoutEvents(); st.EventsUnlocked {
		t.Errorf("LogoutEvents should hide events tab")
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

	// 3. Unlock full 18-water Spot-Finder Pass costs 30 pts once per 5h period.
	now := time.Date(2026, 12, 25, 18, 0, 0, 0, time.UTC)
	if active, _ := mgr.HasSpotFinderPass(1001001, now); active {
		t.Fatal("Spot-Finder pass should be inactive initially")
	}
	cards := []ActiveSpotCard{
		{Loc: "白河", FishKey: "riv_brown_trout", StandHUD: "72:39", TopBaits: []string{"Spiker #2"}},
		{Loc: "廓里湖", FishKey: "lake_trout", StandHUD: "120:105", TopBaits: []string{"Blinker"}},
	}
	lockedCards := applySpotFinderPassLock(cards, false)
	if !lockedCards[0].Locked || len(lockedCards[0].TopBaits) != 0 || lockedCards[0].StandHUD == "72:39" {
		t.Fatalf("locked card leaked spot data: %+v", lockedCards[0])
	}

	st, err = mgr.UnlockSpotFinderPass(1001001, now)
	if err != nil || st.Balance != 28 {
		t.Fatalf("expected balance=28 after Spot-Finder pass (-30), got %+v err=%v", st, err)
	}
	// Repeat unlock in same 5h period is free.
	st, err = mgr.UnlockSpotFinderPass(1001001, now)
	if err != nil || st.Balance != 28 {
		t.Fatalf("expected repeat pass unlock free (28), got %+v err=%v", st, err)
	}
	if active, _ := mgr.HasSpotFinderPass(1001001, now); !active {
		t.Fatal("Spot-Finder pass should be active after purchase")
	}
	openCards := applySpotFinderPassLock(cards, true)
	if openCards[0].Locked || openCards[0].StandHUD != "72:39" || openCards[1].Locked {
		t.Fatalf("cards should be unlocked with active pass: %+v", openCards)
	}

	// 4. Test hidden rf4SuperAdmin code unlock + all 5 balanced shop bundles:
	// gold_bait_10 (-60), silver_1000 (-1000), event_mystery_box (-1500), premium_30d (-3000), gold_100 (-5000).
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
	st, err = mgr.AdminAdjustPoints(1001001, 10600, "Bonus")
	if err != nil || st.Balance != 10628 {
		t.Fatalf("expected balance=10628 after admin +10600, got %+v err=%v", st, err)
	}
	st, msgGB, err := mgr.RedeemShopBundle(1001001, "gold_bait_10")
	if err != nil || st.Balance != 10568 || msgGB == "" {
		t.Fatalf("expected balance=10568 after gold_bait_10 (-60), got %+v msg=%q err=%v", st, msgGB, err)
	}
	st, _, err = mgr.RedeemShopBundle(1001001, "silver_1000")
	if err != nil || st.Balance != 9568 {
		t.Fatalf("expected balance=9568 after silver_1000 (-1000), got %+v err=%v", st, err)
	}
	st, msg, err := mgr.RedeemShopBundle(1001001, "event_mystery_box")
	if err != nil || st.Balance != 8068 || msg == "" {
		t.Fatalf("expected balance=8068 after event_mystery_box (-1500), got %+v msg=%q err=%v", st, msg, err)
	}
	st, _, err = mgr.RedeemShopBundle(1001001, "premium_30d")
	if err != nil || st.Balance != 5068 {
		t.Fatalf("expected balance=5068 after premium_30d (-3000), got %+v err=%v", st, err)
	}
	st, _, err = mgr.RedeemShopBundle(1001001, "gold_100")
	if err != nil || st.Balance != 68 {
		t.Fatalf("expected balance=68 after gold_100 (-5000), got %+v err=%v", st, err)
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
	for _, gb := range goldBaitsPool {
		var found string
		if err := db.QueryRow(`SELECT item_id FROM item_def WHERE item_id=?`, gb.ItemID).Scan(&found); err != nil {
			t.Errorf("gold bait %q (%s) missing from static.sqlite3 item_def: %v", gb.ItemID, gb.LabelDE, err)
		}
	}
	for _, sc := range shopConsumablesPool {
		var found string
		if err := db.QueryRow(`SELECT item_id FROM item_def WHERE item_id=?`, sc.ItemID).Scan(&found); err != nil {
			t.Errorf("shop consumable %q (%s) missing from static.sqlite3 item_def: %v", sc.ItemID, sc.LabelDE, err)
		}
	}
	for _, qc := range questConsumableRewardsPool {
		var found string
		if err := db.QueryRow(`SELECT item_id FROM item_def WHERE item_id=?`, qc.ItemID).Scan(&found); err != nil {
			t.Errorf("quest consumable %q (%s) missing from static.sqlite3 item_def: %v", qc.ItemID, qc.LabelDE, err)
		}
	}
	t.Logf("Verified %d mystery + %d gold baits + %d shop consumables + %d quest consumables exist in static.sqlite3",
		len(all), len(goldBaitsPool), len(shopConsumablesPool), len(questConsumableRewardsPool))
}

func TestWeeklyQuestChainAnd30DayLoginBonus(t *testing.T) {
	tmp := filepath.Join(t.TempDir(), "quests_test.db")
	db, err := openReadWriteDB(tmp)
	if err != nil {
		t.Fatalf("open tmp db: %v", err)
	}
	_, err = db.Exec(`
		CREATE TABLE profile(uid INTEGER PRIMARY KEY, name TEXT, level INTEGER, xp INTEGER, silver INTEGER, gold INTEGER, membership INTEGER, membership_exp INTEGER, updated_ts REAL);
		INSERT INTO profile VALUES(1001001, 'QuestAngler', 15, 0, 1000, 0, 0, 0, 0);
		CREATE TABLE catch_log(id INTEGER PRIMARY KEY AUTOINCREMENT, ts REAL, uid INTEGER, fish_key TEXT, grade INTEGER, weight_g INTEGER);
		CREATE TABLE tunables(key TEXT PRIMARY KEY, value TEXT NOT NULL, updated_by TEXT NOT NULL DEFAULT '', updated_ts REAL NOT NULL DEFAULT 0);
		CREATE TABLE admin_queue(id INTEGER PRIMARY KEY AUTOINCREMENT, payload TEXT NOT NULL, created_ts REAL NOT NULL);
		CREATE TABLE happy_hour_state(uid INTEGER PRIMARY KEY, local_day TEXT, used_millis INTEGER, last_tick INTEGER, session_key TEXT, active INTEGER, started INTEGER);
	`)
	if err != nil {
		t.Fatalf("create tables: %v", err)
	}
	_ = db.Close()

	root, _ := filepath.Abs(filepath.Join("..", ".."))
	mgr := &Manager{root: root, dbPath: tmp}
	t0 := time.Date(2026, 12, 26, 10, 0, 0, 0, time.UTC)

	// 1. Weekly quest chain: Stage 1 unlocked, Stage 2 & 3 locked.
	qs, err := mgr.GetWeeklyQuests(1001001, t0)
	if err != nil || len(qs.Stages) != 3 || !qs.Stages[0].Unlocked || qs.Stages[1].Unlocked {
		t.Fatalf("unexpected initial quest state: %+v err=%v", qs, err)
	}
	// Fulfill every objective of Stage 1 by inserting matching catches into catch_log.
	insertMatchingCatches := func(stage WeeklyQuestStage, catchTS float64) {
		db, err := openReadWriteDB(tmp)
		if err != nil {
			t.Fatalf("open db for catches: %v", err)
		}
		defer db.Close()
		for _, obj := range stage.Objectives {
			fk := "c.roach"
			if len(obj.FishKeys) > 0 {
				fk = obj.FishKeys[0]
			}
			grade := 2
			if obj.MinGrade > grade {
				grade = obj.MinGrade
			}
			wt := 2500
			if obj.MinWeightG > wt {
				wt = obj.MinWeightG
			}
			for n := 0; n < obj.Target; n++ {
				if _, err := db.Exec(`INSERT INTO catch_log(ts, uid, fish_key, grade, weight_g) VALUES (?, 1001001, ?, ?, ?)`, catchTS, fk, grade, wt); err != nil {
					t.Fatalf("insert catch: %v", err)
				}
			}
		}
	}

	insertMatchingCatches(qs.Stages[0], float64(t0.Unix()+10))
	qs, msg1, err := mgr.ClaimWeeklyQuestStage(1001001, 1, t0.Add(2*time.Minute))
	if err != nil || !qs.Stages[0].Claimed || !qs.Stages[1].Unlocked || msg1 == "" {
		t.Fatalf("ClaimWeeklyQuestStage(1) failed: err=%v msg=%q stage2Unlocked=%v", err, msg1, qs.Stages[1].Unlocked)
	}
	// Verify +60 Min. Happy Hour actually wrote negative used_millis in happy_hour_state!
	db, _ = openReadOnlyDB(tmp)
	var usedMs int64
	if err := db.QueryRow(`SELECT used_millis FROM happy_hour_state WHERE uid=1001001`).Scan(&usedMs); err != nil || usedMs >= 0 {
		t.Fatalf("expected negative used_millis after +60m Happy Hour grant, got %d err=%v", usedMs, err)
	}
	_ = db.Close()

	// Complete Stage 2 and Stage 3, then claim Series Bonus and start a new series!
	t2 := t0.Add(5 * time.Minute)
	insertMatchingCatches(qs.Stages[1], float64(t2.Unix()+10))
	qs, _, err = mgr.ClaimWeeklyQuestStage(1001001, 2, t2.Add(time.Minute))
	if err != nil || !qs.Stages[2].Unlocked {
		t.Fatalf("ClaimWeeklyQuestStage(2) failed: err=%v", err)
	}
	t3 := t2.Add(5 * time.Minute)
	insertMatchingCatches(qs.Stages[2], float64(t3.Unix()+10))
	qs, _, err = mgr.ClaimWeeklyQuestStage(1001001, 3, t3.Add(time.Minute))
	if err != nil || !qs.SeriesBonusReady {
		t.Fatalf("ClaimWeeklyQuestStage(3) failed: err=%v ready=%v", err, qs.SeriesBonusReady)
	}
	qs, bonusMsg, err := mgr.ClaimWeeklySeriesBonus(1001001, t3.Add(2*time.Minute))
	if err != nil || !qs.SeriesBonusClaimed || !qs.CanStartNewSeries || bonusMsg == "" {
		t.Fatalf("ClaimWeeklySeriesBonus failed: err=%v msg=%q", err, bonusMsg)
	}
	qsNext, err := mgr.StartNewWeeklyQuestSeries(1001001, t3.Add(3*time.Minute))
	if err != nil || qsNext.SeriesNumber != 2 || !qsNext.Stages[0].Unlocked || qsNext.Stages[0].Claimed {
		t.Fatalf("StartNewWeeklyQuestSeries failed: %+v err=%v", qsNext, err)
	}

	// 2. 30-Day Login Bonus: Day 1 claimable once per day, missed days NEVER reset progress!
	lb, msgLB, err := mgr.ClaimLoginBonus(1001001, t0)
	if err != nil || lb.DaysClaimed != 1 || lb.CanClaimToday || msgLB == "" {
		t.Fatalf("ClaimLoginBonus day 1 failed: %+v msg=%q err=%v", lb, msgLB, err)
	}
	if _, _, err := mgr.ClaimLoginBonus(1001001, t0.Add(2*time.Hour)); err == nil {
		t.Fatal("second login bonus claim on same day must fail")
	}
	// Skip 4 days -> must continue smoothly at Day 2 (NO reset!).
	lb2, _, err := mgr.ClaimLoginBonus(1001001, t0.AddDate(0, 0, 4))
	if err != nil || lb2.DaysClaimed != 2 {
		t.Fatalf("expected day 2 without reset after 4 missed days, got %+v err=%v", lb2, err)
	}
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
