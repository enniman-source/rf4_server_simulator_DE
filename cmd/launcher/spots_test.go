package main

import (
	"bytes"
	"encoding/json"
	"math"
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

func TestAP13All18WatersMarkersAndUnits(t *testing.T) {
	eng := NewSpotEngine(testDBPath(t))
	now := time.Date(2026, 12, 25, 9, 0, 0, 0, time.UTC)

	for _, w := range AllWaters {
		res, err := eng.WaterSpots(w.Loc, now)
		if err != nil {
			t.Fatalf("WaterSpots(%s): %v", w.NameDE, err)
		}
		if len(res.Spots) == 0 {
			t.Errorf("%s: 0 spots", w.NameDE)
			continue
		}
		var wm WaterMapData
		if !w.IsMarine {
			wm, err = eng.LoadWaterMap(w.Loc)
			if err != nil {
				t.Fatalf("LoadWaterMap(%s): %v", w.NameDE, err)
			}
			if len(wm.Cells) == 0 {
				t.Errorf("%s: WaterMap has 0 cells", w.NameDE)
			}
		}
		minX := float64(wm.MinGX)*wm.CellM - 24
		maxX := float64(wm.MaxGX+1)*wm.CellM + 24
		minZ := float64(wm.MinGZ)*wm.CellM - 24
		maxZ := float64(wm.MaxGZ+1)*wm.CellM + 24

		for _, s := range res.Spots {
			if s.DepthLabel == "" || s.ClipLabel == "" {
				t.Errorf("%s/%s: empty DepthLabel or ClipLabel", w.NameDE, s.FishKey)
			}
			if (w.IsMarine && (containsColonAndMeter(s.DepthLabel) || containsColonAndMeter(s.ClipLabel))) {
				t.Errorf("%s/%s: coordinate formatted as meter: depth=%q clip=%q", w.NameDE, s.FishKey, s.DepthLabel, s.ClipLabel)
			}
			if !w.IsMarine && len(wm.Cells) > 0 {
				if s.TargetX < minX || s.TargetX > maxX || s.TargetZ < minZ || s.TargetZ > maxZ {
					t.Errorf("%s/%s: marker (%.1f, %.1f) outside map bounds [%.1f..%.1f, %.1f..%.1f]",
						w.NameDE, s.FishKey, s.TargetX, s.TargetZ, minX, maxX, minZ, maxZ)
				}
			}
		}
	}

	// Verify Alte Festung sig_ostr shows both bottom and float depth (~3.0 m).
	ostrog, err := eng.WaterSpots("旧奥斯特罗格湖", now)
	if err != nil {
		t.Fatalf("WaterSpots(Alte Festung): %v", err)
	}
	foundSig := false
	for _, s := range ostrog.Spots {
		if s.FishKey == "sig_ostr" {
			foundSig = true
			if s.DepthLabel != "Grund 4.0 m · Pose ~3.0 m" {
				t.Errorf("Alte Festung sig_ostr DepthLabel = %q, want %q", s.DepthLabel, "Grund 4.0 m · Pose ~3.0 m")
			}
		}
	}
	if !foundSig {
		t.Errorf("Alte Festung sig_ostr not found in active spots")
	}
}

func containsColonAndMeter(s string) bool {
	return len(s) > 0 && bytes.Contains([]byte(s), []byte(":")) && bytes.Contains([]byte(s), []byte(" m"))
}

func TestHTTPAPIHandlers(t *testing.T) {
	dbPath := testDBPath(t)
	if db, err := openReadWriteDB(dbPath); err == nil {
		_, _ = db.Exec(`CREATE TABLE IF NOT EXISTS profile (uid INTEGER PRIMARY KEY, name TEXT NOT NULL, level INTEGER NOT NULL DEFAULT 1, xp INTEGER NOT NULL DEFAULT 0, silver INTEGER NOT NULL DEFAULT 0, gold INTEGER NOT NULL DEFAULT 0, region TEXT, membership INTEGER NOT NULL DEFAULT 0, membership_exp INTEGER NOT NULL DEFAULT 0, stars INTEGER NOT NULL DEFAULT 0, created_ts REAL, updated_ts REAL, last_level_key TEXT)`)
		_, _ = db.Exec(`INSERT OR IGNORE INTO profile(uid, name, level, silver) VALUES (1001001, 'TestAngler', 5, 5000)`)
		_ = db.Close()
	}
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
		"/api/points?uid=1001001",
		"/api/quests?uid=1001001",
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
	// Missing UID must be rejected with 400 (AP12-F1: no silent UID-0/1001001 fallback).
	for _, ep := range []string{"/api/points", "/api/quests"} {
		req := httptest.NewRequest(http.MethodGet, ep, nil)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Errorf("GET %s without uid returned %d, want 400", ep, rec.Code)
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
		{6, 15, "Nord-Nordost (NNO)"},
		{15, 15, "Nordosten (NO)"},
		{15, 6, "Ost-Nordost (ONO)"},
		{15, 0, "Osten (O)"},
		{15, -6, "Ost-Südost (OSO)"},
		{15, -15, "Südosten (SO)"},
		{6, -15, "Süd-Südost (SSO)"},
		{0, -15, "Süden (S)"},
		{-17, -31, "Süd-Südwest (SSW)"},
		{-15, -15, "Südwesten (SW)"},
		{-15, -5, "West-Südwest (WSW)"},
		{-15, 0, "Westen (W)"},
		{-15, 6, "West-Nordwest (WNW)"},
		{-15, 15, "Nordwesten (NW)"},
		{-6, 15, "Nord-Nordwest (NNW)"},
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
		CREATE TABLE catch_log(id INTEGER PRIMARY KEY AUTOINCREMENT, ts REAL, uid INTEGER, fish_key TEXT, grade INTEGER, weight_g INTEGER, loc_level TEXT DEFAULT '', loc TEXT DEFAULT '', tackle_cat INTEGER DEFAULT 0);
		CREATE TABLE tunables(key TEXT PRIMARY KEY, value TEXT NOT NULL, updated_by TEXT NOT NULL DEFAULT '', updated_ts REAL NOT NULL DEFAULT 0);
		CREATE TABLE admin_queue(id INTEGER PRIMARY KEY AUTOINCREMENT, payload TEXT NOT NULL, created_ts REAL NOT NULL);
		CREATE TABLE happy_hour_state(uid INTEGER PRIMARY KEY, local_day TEXT NOT NULL, used_millis INTEGER NOT NULL DEFAULT 0 CHECK(used_millis >= 0), bonus_millis INTEGER NOT NULL DEFAULT 0 CHECK(bonus_millis >= 0), last_tick INTEGER NOT NULL, session_key TEXT NOT NULL DEFAULT '', active INTEGER NOT NULL DEFAULT 0, started INTEGER NOT NULL DEFAULT 0);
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
	// Test 1x free reroll on Stage 1: succeeds once, produces a different template, 2nd attempt rejected.
	origKey := qs.Stages[0].TemplateKey
	qs, rrMsg, err := mgr.RerollWeeklyQuestStage(1001001, 1, t0.Add(15*time.Second))
	if err != nil || !qs.Stages[0].Rerolled || rrMsg == "" {
		t.Fatalf("first RerollWeeklyQuestStage(1) failed: err=%v msg=%q rerolled=%v", err, rrMsg, qs.Stages[0].Rerolled)
	}
	if origKey != "" && qs.Stages[0].TemplateKey == origKey {
		t.Fatalf("reroll should avoid repeating same template_key %q", origKey)
	}
	if _, _, err := mgr.RerollWeeklyQuestStage(1001001, 1, t0.Add(20*time.Second)); err == nil {
		t.Fatal("second RerollWeeklyQuestStage(1) without admin must fail")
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
			wt := 3500
			if obj.MinWeightG > wt {
				wt = obj.MinWeightG
			}
			locLvl := obj.LocLevel
			if locLvl == "" {
				locLvl = "level_001_lake"
			}
			tackleCat := obj.TackleCat
			if tackleCat == 0 {
				tackleCat = 3
			}
			for n := 0; n < obj.Target; n++ {
				if _, err := db.Exec(`INSERT INTO catch_log(ts, uid, fish_key, grade, weight_g, loc_level, tackle_cat) VALUES (?, 1001001, ?, ?, ?, ?, ?)`, catchTS, fk, grade, wt, locLvl, tackleCat); err != nil {
					t.Fatalf("insert catch: %v", err)
				}
			}
		}
	}

	insertMatchingCatches(qs.Stages[0], float64(t0.Unix()+30))
	qs, msg1, err := mgr.ClaimWeeklyQuestStage(1001001, 1, t0.Add(2*time.Minute))
	if err != nil || !qs.Stages[0].Claimed || !qs.Stages[1].Unlocked || msg1 == "" {
		t.Fatalf("ClaimWeeklyQuestStage(1) failed: err=%v msg=%q stage2Unlocked=%v", err, msg1, qs.Stages[1].Unlocked)
	}
	if qs.Stages[0].Reward.Points != 60 {
		t.Fatalf("expected Stage 1 reward 60 points, got %d", qs.Stages[0].Reward.Points)
	}

	// Complete Stage 2 and Stage 3, then claim Series Bonus and start a new series!
	t2 := t0.Add(5 * time.Minute)
	insertMatchingCatches(qs.Stages[1], float64(t2.Unix()+10))
	qs, _, err = mgr.ClaimWeeklyQuestStage(1001001, 2, t2.Add(time.Minute))
	if err != nil || !qs.Stages[2].Unlocked {
		t.Fatalf("ClaimWeeklyQuestStage(2) failed: err=%v", err)
	}
	if qs.Stages[1].Reward.Points != 100 {
		t.Fatalf("expected Stage 2 reward 100 points, got %d", qs.Stages[1].Reward.Points)
	}
	t3 := t2.Add(5 * time.Minute)
	insertMatchingCatches(qs.Stages[2], float64(t3.Unix()+10))
	qs, _, err = mgr.ClaimWeeklyQuestStage(1001001, 3, t3.Add(time.Minute))
	if err != nil || !qs.SeriesBonusReady {
		t.Fatalf("ClaimWeeklyQuestStage(3) failed: err=%v ready=%v", err, qs.SeriesBonusReady)
	}
	if qs.Stages[2].Reward.Points != 160 {
		t.Fatalf("expected Stage 3 reward 160 points, got %d", qs.Stages[2].Reward.Points)
	}
	qs, bonusMsg, err := mgr.ClaimWeeklySeriesBonus(1001001, t3.Add(2*time.Minute))
	if err != nil || !qs.SeriesBonusClaimed || !qs.CanStartNewSeries || bonusMsg == "" {
		t.Fatalf("ClaimWeeklySeriesBonus failed: err=%v msg=%q", err, bonusMsg)
	}
	// Verify +120 Min. Happy Hour from Series Bonus wrote non-negative used_millis and positive bonus_millis (respecting CHECK(used_millis >= 0))!
	db, _ = openReadOnlyDB(tmp)
	var usedMs, bonusMs int64
	if err := db.QueryRow(`SELECT used_millis, bonus_millis FROM happy_hour_state WHERE uid=1001001`).Scan(&usedMs, &bonusMs); err != nil || usedMs < 0 || bonusMs != 120*60*1000 {
		t.Fatalf("expected used_millis>=0 and bonus_millis=7200000 after +120m Series Bonus Happy Hour grant, got used=%d bonus=%d err=%v", usedMs, bonusMs, err)
	}
	_ = db.Close()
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

func TestFormatCatchSpotHUDNoDoubleOrigin(t *testing.T) {
	// catch_log.stand_x/stand_z are already scene-relative (3/9 PlayerPos frame).
	// On non-zero-origin maps like Copper Lake (Origin=-128) or Kuori (Origin=-500),
	// formatCatchSpotHUD must NOT subtract Origin a second time.
	cases := []struct {
		level string
		x, z  float64
		want  string
	}{
		{"level_018_moskitnoe", 331.44, 295.13, "66:59"},
		{"level_007_grass_lake", 275.65, 315.00, "55:63"},
		{"level_003_viiveri_lake", 600.0, 525.0, "120:105"},
		{"level_001_lake", 405.0, 305.0, "81:61"},
	}
	for _, tc := range cases {
		if got := formatCatchSpotHUD(tc.level, "", tc.x, tc.z); got != tc.want {
			t.Errorf("formatCatchSpotHUD(%s, %.2f, %.2f) = %q, want %q", tc.level, tc.x, tc.z, got, tc.want)
		}
	}
}

func TestLoadWaterMapAllInlandWaters(t *testing.T) {
	eng := NewSpotEngine(testDBPath(t))
	for _, w := range AllWaters {
		m, err := eng.LoadWaterMap(w.Loc)
		if err != nil {
			t.Fatalf("LoadWaterMap(%s) failed: %v", w.NameDE, err)
		}
		if w.IsMarine {
			if !m.IsMarine {
				t.Errorf("expected IsMarine=true for %s", w.NameDE)
			}
			continue
		}
		if len(m.Cells) == 0 || m.MaxDepth <= 0 {
			t.Errorf("water %s returned empty water map (cells=%d maxDepth=%v)", w.NameDE, len(m.Cells), m.MaxDepth)
		}
	}
}

func TestProceduralQuestGeneratorAllFishKeysAndLevelGating(t *testing.T) {
	db, err := openReadOnlyDB(testDBPath(t))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer db.Close()

	validFish := make(map[string]bool)
	rows, err := db.Query(`SELECT DISTINCT fish_key FROM fish_paint WHERE enabled = 1`)
	if err != nil {
		t.Fatalf("query fish_paint: %v", err)
	}
	for rows.Next() {
		var fk string
		if rows.Scan(&fk) == nil {
			validFish[fk] = true
		}
	}
	rows.Close()

	waterMinLvl := make(map[string]int, len(AllWaters))
	for _, w := range AllWaters {
		waterMinLvl[w.LevelKey] = w.Level
	}

	seenKeys := make(map[string]bool)
	now := time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC)
	levels := []int{1, 12, 16, 18, 22, 26, 29, 34}
	for _, lvl := range levels {
		var recent []string
		for run := 0; run < 20; run++ {
			st := generateWeeklyQuestSeries(1001001, "2026-W52", run+1, lvl, recent, now)
			if len(st.Stages) != 3 {
				t.Fatalf("expected 3 stages, got %d", len(st.Stages))
			}
			for _, stage := range st.Stages {
				seenKeys[stage.TemplateKey] = true
				if len(stage.Objectives) == 0 {
					t.Errorf("stage %d (%s) has no objectives", stage.Stage, stage.Title)
				}
				for _, obj := range stage.Objectives {
					if obj.Target <= 0 {
						t.Errorf("invalid target %d in %s", obj.Target, obj.LabelDE)
					}
					for _, fk := range obj.FishKeys {
						if !validFish[fk] {
							t.Errorf("invalid/missing fish_key %q in quest %q -> %q", fk, stage.Title, obj.LabelDE)
						}
					}
					if obj.LocLevel != "" {
						reqLvl, ok := waterMinLvl[obj.LocLevel]
						if !ok {
							t.Errorf("unknown loc_level %q in quest %q", obj.LocLevel, stage.Title)
						} else if reqLvl > lvl {
							t.Errorf("level %d player received water %s requiring level %d", lvl, obj.LocLevel, reqLvl)
						}
					}
				}
			}
			recent = st.RecentKeys
		}
	}
	if len(seenKeys) < 25 {
		t.Errorf("expected rich procedural quest variety (>=25 distinct keys), got %d", len(seenKeys))
	}
	t.Logf("Verified %d distinct procedural quest templates across %d player levels, 0 invalid fish_keys, 0 level-gate violations", len(seenKeys), len(levels))
}

// TestEverySpotWalkableStandAndClipAll18Waters verifies EVERY SINGLE active spot
// across all 17 inland waters + North Sea:
//   - Target is inside fish_water_mask (depth > 0)
//   - Boat spots (px=0, pz=0) exist ONLY on genuine boat waters (never on shore-only maps)
//   - Shore stands are NEVER in known unwalkable cliff/fence/island zones
//     (Belaja East Cliff X>=75, Bear Lake West Bank X<42, Amber Lake Middle Island, Winding outer East bend)
//   - Cast clip is realistic (4 m .. 55 m) with 0 land crossing along the cast ray
//   - Following the displayed 16-way German compass at clip distance lands IN WATER (not on dry land)
func TestEverySpotWalkableStandAndClipAll18Waters(t *testing.T) {
	dbPath := testDBPath(t)
	db, err := openReadOnlyDB(dbPath)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer db.Close()

	boatWaters := map[string]bool{
		"廓里湖":    true,
		"沃尔霍夫河":  true,
		"苏拉河":    true,
		"拉多加湖":   true,
		"拉多加湖群岛": true,
		"阿赫图巴河":  true,
		"下通古斯卡河": true,
		"北顿涅茨河":  true,
	}

	type cellKey struct{ gx, gz int }
	waterMask := map[string]map[cellKey]float64{}
	wRows, err := db.Query(`SELECT loc, gx, gz, depth FROM fish_water_mask WHERE kind != 'dead' AND depth > 0`)
	if err != nil {
		t.Fatalf("load fish_water_mask: %v", err)
	}
	for wRows.Next() {
		var loc string
		var gx, gz int
		var depth float64
		if err := wRows.Scan(&loc, &gx, &gz, &depth); err == nil {
			if waterMask[loc] == nil {
				waterMask[loc] = map[cellKey]float64{}
			}
			waterMask[loc][cellKey{gx, gz}] = depth
		}
	}
	wRows.Close()

	isWater := func(loc string, x, z float64) bool {
		m := waterMask[loc]
		if m == nil {
			return false
		}
		_, ok := m[cellKey{int(math.Floor(x / 8.0)), int(math.Floor(z / 8.0))}]
		return ok
	}

	type fpRow struct {
		X      float64 `json:"x"`
		Z      float64 `json:"z"`
		PX     float64 `json:"px"`
		PZ     float64 `json:"pz"`
		Active bool    `json:"active"`
		Source string  `json:"source"`
	}

	rows, err := db.Query(`SELECT loc, fish_key, zone_fixed_points_json FROM fish_paint WHERE zone_fixed_points_json != '' AND zone_fixed_points_json != '[]'`)
	if err != nil {
		t.Fatalf("query fish_paint: %v", err)
	}
	defer rows.Close()

	totalSpots := 0
	shoreSpots := 0
	boatSpots := 0
	marineSpots := 0
	watersSeen := map[string]int{}
	violations := 0

	for rows.Next() {
		var loc, fishKey, raw string
		if err := rows.Scan(&loc, &fishKey, &raw); err != nil {
			continue
		}
		var pts []fpRow
		if err := json.Unmarshal([]byte(raw), &pts); err != nil {
			t.Errorf("%s/%s invalid json: %v", loc, fishKey, err)
			continue
		}
		if loc == "挪威海" {
			marineSpots += len(pts)
			watersSeen[loc] += len(pts)
			continue
		}
		w, ok := waterByLoc[loc]
		if !ok {
			continue
		}
		ox, oz := sceneOriginFor(w.LevelKey)
		for _, p := range pts {
			if !p.Active {
				continue
			}
			totalSpots++
			watersSeen[loc]++

			if !isWater(loc, p.X, p.Z) {
				violations++
				if violations <= 20 {
					t.Errorf("%s/%s target (%.1f,%.1f) not in water mask", loc, fishKey, p.X, p.Z)
				}
				continue
			}

			if p.PX == 0 && p.PZ == 0 {
				boatSpots++
				if !boatWaters[loc] {
					violations++
					if violations <= 20 {
						t.Errorf("%s/%s has boat spot (px=0,pz=0) on shore-only water", loc, fishKey)
					}
				}
				continue
			}

			shoreSpots++
			hx := (p.PX - ox) / 5.0
			hz := (p.PZ - oz) / 5.0
			if (loc == "白河" && hx >= 75.0) ||
				(loc == "梅德韦杰湖" && hx < 42.0) ||
				(loc == "琥珀湖" && hx >= 103.0 && hx <= 123.0 && hz >= 112.0 && hz <= 131.0) ||
				(loc == "惟有诺克河" && hx >= 122.0 && hz >= 118.0) {
				violations++
				if violations <= 20 {
					t.Errorf("%s/%s stand %.0f:%.0f lies in forbidden unwalkable zone", loc, fishKey, hx, hz)
				}
				continue
			}

			dist := math.Hypot(p.X-p.PX, p.Z-p.PZ)
			if dist < 4.0 || dist > 55.0 {
				violations++
				if violations <= 20 {
					t.Errorf("%s/%s stand %.0f:%.0f unrealistic clip %.1fm", loc, fishKey, hx, hz, dist)
				}
				continue
			}

			// Direct cast ray must stay in water (no casting over land)
			steps := int(math.Max(12, dist/2.0))
			rayFailed := false
			for i := 1; i < steps; i++ {
				frac := float64(i) / float64(steps)
				if frac < 0.22 || frac > 0.95 {
					continue
				}
				sx := p.PX + (p.X-p.PX)*frac
				sz := p.PZ + (p.Z-p.PZ)*frac
				if !isWater(loc, sx, sz) {
					rayFailed = true
					break
				}
			}
			if rayFailed {
				violations++
				if violations <= 20 {
					t.Errorf("%s/%s stand %.0f:%.0f cast ray crosses land (dist=%.1fm)", loc, fishKey, hx, hz, dist)
				}
				continue
			}

			// Displayed 16-way compass center ray at clip distance must land in water
			deg := math.Atan2(p.X-p.PX, p.Z-p.PZ) * 180.0 / math.Pi
			if deg < 0 {
				deg += 360.0
			}
			cdeg := float64(int(math.Floor((deg+11.25)/22.5))%16) * 22.5
			rad := cdeg * math.Pi / 180.0
			cx := p.PX + math.Sin(rad)*dist
			cz := p.PZ + math.Cos(rad)*dist
			if !isWater(loc, cx, cz) {
				violations++
				if violations <= 20 {
					t.Errorf("%s/%s stand %.0f:%.0f 16-way compass (%s, %.0fm) lands on dry land",
						loc, fishKey, hx, hz, compassDirectionDE(p.X-p.PX, p.Z-p.PZ), dist)
				}
			}
		}
	}

	if len(watersSeen) < 18 {
		t.Errorf("expected all 18 waters covered, saw %d", len(watersSeen))
	}
	if violations > 0 {
		t.Fatalf("spot walkability/clip audit failed with %d violations across %d inland spots", violations, totalSpots)
	}
	t.Logf("100%% PASS: audited %d waters (%d inland spots: %d shore + %d boat, plus %d North Sea spots) — 0 unwalkable stands, 0 land casts, 0 bad clips",
		len(watersSeen), totalSpots, shoreSpots, boatSpots, marineSpots)
}

func TestLauncherCreateCharacterAndCommunityDefaults(t *testing.T) {
	tmp := filepath.Join(t.TempDir(), "chars_test.db")
	db, err := openReadWriteDB(tmp)
	if err != nil {
		t.Fatalf("open tmp db: %v", err)
	}
	_, err = db.Exec(`
		CREATE TABLE kv(k TEXT PRIMARY KEY, v TEXT NOT NULL);
		CREATE TABLE tunables(key TEXT PRIMARY KEY, value TEXT NOT NULL, updated_by TEXT NOT NULL DEFAULT '', updated_ts REAL NOT NULL DEFAULT 0);
		CREATE TABLE admin_queue(id INTEGER PRIMARY KEY AUTOINCREMENT, payload TEXT NOT NULL, created_ts REAL NOT NULL);
		CREATE TABLE gw_ip_uid(ip TEXT PRIMARY KEY, userid INTEGER NOT NULL);
		CREATE TABLE gw_account(
			userid INTEGER PRIMARY KEY,
			username TEXT NOT NULL UNIQUE COLLATE NOCASE,
			password_sha1 TEXT NOT NULL,
			created_ts REAL NOT NULL DEFAULT 0,
			status TEXT NOT NULL DEFAULT 'active',
			note TEXT NOT NULL DEFAULT '',
			created_by TEXT NOT NULL DEFAULT '',
			updated_ts REAL NOT NULL DEFAULT 0,
			instance_id TEXT NOT NULL DEFAULT ''
		);
		CREATE TABLE profile(
			uid INTEGER PRIMARY KEY,
			name TEXT NOT NULL DEFAULT 'Angler',
			level INTEGER NOT NULL DEFAULT 1,
			xp INTEGER NOT NULL DEFAULT 0,
			silver INTEGER NOT NULL DEFAULT 0,
			gold INTEGER NOT NULL DEFAULT 0,
			membership INTEGER NOT NULL DEFAULT 0,
			membership_exp INTEGER NOT NULL DEFAULT 0,
			created_ts REAL NOT NULL DEFAULT 0,
			updated_ts REAL NOT NULL DEFAULT 0,
			instance_id TEXT NOT NULL DEFAULT ''
		);
	`)
	db.Close()
	if err != nil {
		t.Fatalf("init schema: %v", err)
	}

	mgr := &Manager{dbPath: tmp, root: t.TempDir()}
	mgr.EnsureCommunityDefaults()

	ts, err := mgr.GetTuningState()
	if err != nil {
		t.Fatalf("GetTuningState: %v", err)
	}
	if !ts.CommunityLevelSets || !ts.EarlyDoubleSkillPoints {
		t.Fatalf("expected community defaults enabled, got %+v", ts)
	}

	// Create first Level-1 character via HTTP route
	mux := http.NewServeMux()
	registerRoutes(mux, mgr, NewSpotEngine(tmp), func() {})

	rec := httptest.NewRecorder()
	b1, _ := json.Marshal(map[string]any{"username": "TestLvl1", "password": "secret123", "nickname": "TestAngler"})
	req := httptest.NewRequest(http.MethodPost, "/api/accounts/create", bytes.NewReader(b1))
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("create character failed: status=%d body=%s", rec.Code, rec.Body.String())
	}
	var resp struct {
		OK       bool               `json:"ok"`
		Account  CharacterAccount   `json:"account"`
		Accounts []CharacterAccount `json:"accounts"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode create response: %v", err)
	}
	if !resp.OK || resp.Account.Username != "TestLvl1" || resp.Account.Nickname != "TestAngler" || resp.Account.Level != 1 {
		t.Fatalf("unexpected created character: %+v", resp.Account)
	}
	if len(resp.Accounts) != 1 {
		t.Fatalf("expected 1 account listed, got %d", len(resp.Accounts))
	}

	// Duplicate username (case-insensitive) must be rejected cleanly
	recDup := httptest.NewRecorder()
	b2, _ := json.Marshal(map[string]any{"username": "testlvl1", "password": "secret123"})
	reqDup := httptest.NewRequest(http.MethodPost, "/api/accounts/create", bytes.NewReader(b2))
	mux.ServeHTTP(recDup, reqDup)
	if recDup.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 on duplicate username, got %d: %s", recDup.Code, recDup.Body.String())
	}

	// Delete the character: everything must disappear, a backup must be written first,
	// and the username must be immediately free again.
	recDel := httptest.NewRecorder()
	bDel, _ := json.Marshal(map[string]any{"uid": resp.Account.UID})
	mux.ServeHTTP(recDel, httptest.NewRequest(http.MethodPost, "/api/accounts/delete", bytes.NewReader(bDel)))
	if recDel.Code != http.StatusOK {
		t.Fatalf("delete character failed: status=%d body=%s", recDel.Code, recDel.Body.String())
	}
	list, err := mgr.ListCharacters()
	if err != nil || len(list) != 0 {
		t.Fatalf("expected no characters after delete, got %v err=%v", list, err)
	}
	backups, _ := filepath.Glob(filepath.Join(mgr.root, "data", "backups", "*.db"))
	if len(backups) == 0 {
		t.Fatal("expected an automatic backup before deleting")
	}
	recDel2 := httptest.NewRecorder()
	mux.ServeHTTP(recDel2, httptest.NewRequest(http.MethodPost, "/api/accounts/delete", bytes.NewReader(bDel)))
	if recDel2.Code == http.StatusOK {
		t.Fatal("deleting a non-existing character must fail")
	}
	recAgain := httptest.NewRecorder()
	b3, _ := json.Marshal(map[string]any{"username": "TestLvl1", "password": "secret123"})
	mux.ServeHTTP(recAgain, httptest.NewRequest(http.MethodPost, "/api/accounts/create", bytes.NewReader(b3)))
	if recAgain.Code != http.StatusOK {
		t.Fatalf("username must be free again after delete: status=%d body=%s", recAgain.Code, recAgain.Body.String())
	}
}

func TestMultiCharacterUIDIsolation(t *testing.T) {
	tmp := filepath.Join(t.TempDir(), "test_multi_uid.db")
	db, err := openReadWriteDB(tmp)
	if err != nil {
		t.Fatalf("openReadWriteDB: %v", err)
	}
	_, err = db.Exec(`
		CREATE TABLE profile(uid INTEGER PRIMARY KEY, name TEXT, level INTEGER, xp INTEGER, silver INTEGER, gold INTEGER, membership INTEGER, membership_exp INTEGER, updated_ts REAL);
		INSERT INTO profile VALUES
			(1001, 'CharOne', 20, 0, 5000, 0, 0, 0, 0),
			(1002, 'CharTwo', 25, 0, 5000, 0, 0, 0, 0);
		CREATE TABLE catch_log(
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			ts REAL DEFAULT 0,
			uid INTEGER DEFAULT 0,
			loc_level TEXT DEFAULT '',
			loc TEXT DEFAULT '',
			fish_key TEXT DEFAULT '',
			weight_g INTEGER DEFAULT 0,
			length_m REAL DEFAULT 0,
			bait TEXT DEFAULT '',
			grade INTEGER DEFAULT 1,
			xp INTEGER DEFAULT 0,
			silver INTEGER DEFAULT 0,
			rig_type INTEGER DEFAULT 0,
			tackle_cat INTEGER DEFAULT 0,
			rod_power INTEGER DEFAULT 0,
			stand_x REAL DEFAULT 0,
			stand_z REAL DEFAULT 0
		);
		CREATE TABLE tunables(key TEXT PRIMARY KEY, value TEXT NOT NULL, updated_by TEXT NOT NULL DEFAULT '', updated_ts REAL NOT NULL DEFAULT 0);
		CREATE TABLE admin_queue(id INTEGER PRIMARY KEY AUTOINCREMENT, payload TEXT NOT NULL, created_ts REAL NOT NULL);
		CREATE TABLE spot_fish(loc TEXT, spot TEXT, fish_key TEXT, catches INTEGER);
		CREATE TABLE loc_alias(alias TEXT, loc TEXT);
		CREATE TABLE fish_paint(loc TEXT, fish_key TEXT, weight INTEGER, enabled INTEGER, zone_pref_depth REAL, zone_fixed_points_json TEXT);
		INSERT INTO loc_alias VALUES('level_010_belaya', '白河');
		INSERT INTO spot_fish VALUES('白河', '72:39', 'riv_brown_trout', 120);
		INSERT INTO fish_paint VALUES('白河', 'riv_brown_trout', 100, 1, 1.5, '["72:39"]');
	`)
	if err != nil {
		t.Fatalf("create tables: %v", err)
	}
	_ = db.Close()

	root, _ := filepath.Abs(filepath.Join("..", ".."))
	mgr := &Manager{root: root, dbPath: tmp}
	mux := http.NewServeMux()
	registerRoutes(mux, mgr, NewSpotEngine(tmp), func() {})

	// Initialize both characters' point balances (20 welcome points each).
	for _, uid := range []string{"1001", "1002"} {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/points?uid="+uid, nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("/api/points?uid=%s failed: %d %s", uid, rec.Code, rec.Body.String())
		}
	}

	// Insert catches for uid=1001 (trophy+super+trophy = +45 -> 65), uid=1002 (super = +25 -> 45), and uid=0 (must be ignored).
	db, _ = openReadWriteDB(tmp)
	_, err = db.Exec(`
		INSERT INTO catch_log(ts, uid, loc_level, loc, fish_key, weight_g, grade) VALUES
			(1700000001, 1001, 'level_010_belaya', '白河', 'riv_brown_trout', 2500, 3),
			(1700000002, 1001, 'level_010_belaya', '白河', 'riv_brown_trout', 3500, 4),
			(1700000003, 1001, 'level_010_belaya', '白河', 'riv_brown_trout', 2600, 3),
			(1700000004, 1002, 'level_010_belaya', '白河', 'taimen', 15000, 4),
			(1700000005, 0, 'level_010_belaya', '白河', 'c.roach', 150, 2);
	`)
	_ = db.Close()
	if err != nil {
		t.Fatalf("insert catches: %v", err)
	}

	// Verify points isolation: 1001 = 20+45 = 65, 1002 = 20+25 = 45.
	var pts1, pts2 PointsState
	rec1 := httptest.NewRecorder()
	mux.ServeHTTP(rec1, httptest.NewRequest(http.MethodGet, "/api/points?uid=1001", nil))
	if err := json.Unmarshal(rec1.Body.Bytes(), &pts1); err != nil {
		t.Fatalf("decode pts1: %v", err)
	}
	rec2 := httptest.NewRecorder()
	mux.ServeHTTP(rec2, httptest.NewRequest(http.MethodGet, "/api/points?uid=1002", nil))
	if err := json.Unmarshal(rec2.Body.Bytes(), &pts2); err != nil {
		t.Fatalf("decode pts2: %v", err)
	}
	if pts1.UID != 1001 || pts1.Balance != 65 {
		t.Fatalf("expected uid=1001 balance=65, got %+v", pts1)
	}
	if pts2.UID != 1002 || pts2.Balance != 45 {
		t.Fatalf("expected uid=1002 balance=45, got %+v", pts2)
	}

	// Unlock Spot-Finder pass ONLY for uid=1002 (costs 30 -> balance 15).
	passBody, _ := json.Marshal(map[string]any{"uid": 1002})
	recPass := httptest.NewRecorder()
	mux.ServeHTTP(recPass, httptest.NewRequest(http.MethodPost, "/api/spots/unlock_pass", bytes.NewReader(passBody)))
	if recPass.Code != http.StatusOK {
		t.Fatalf("unlock_pass for 1002 failed: %d %s", recPass.Code, recPass.Body.String())
	}

	// Verify /api/spots/water?loc=白河&uid=1001 is still locked, while uid=1002 is unlocked.
	var w1, w2 WaterSpotsResponse
	recW1 := httptest.NewRecorder()
	mux.ServeHTTP(recW1, httptest.NewRequest(http.MethodGet, "/api/spots/water?loc=%E7%99%BD%E6%B2%B3&uid=1001", nil))
	if recW1.Code != http.StatusOK {
		t.Fatalf("water spots uid=1001 failed: %d %s", recW1.Code, recW1.Body.String())
	}
	_ = json.Unmarshal(recW1.Body.Bytes(), &w1)
	recW2 := httptest.NewRecorder()
	mux.ServeHTTP(recW2, httptest.NewRequest(http.MethodGet, "/api/spots/water?loc=%E7%99%BD%E6%B2%B3&uid=1002", nil))
	if recW2.Code != http.StatusOK {
		t.Fatalf("water spots uid=1002 failed: %d %s", recW2.Code, recW2.Body.String())
	}
	_ = json.Unmarshal(recW2.Body.Bytes(), &w2)
	if w1.SpotFinderUnlocked {
		t.Fatal("expected uid=1001 spot finder to remain locked")
	}
	if !w2.SpotFinderUnlocked {
		t.Fatal("expected uid=1002 spot finder to be unlocked")
	}

	// Redeem a shop bundle for uid=1001 (gold_bait_10 costs 60 -> 65-60 = 5) and verify uid=1002 stays at 15.
	shopBody, _ := json.Marshal(map[string]any{"uid": 1001, "bundle_id": "gold_bait_10"})
	recShop := httptest.NewRecorder()
	mux.ServeHTTP(recShop, httptest.NewRequest(http.MethodPost, "/api/shop/redeem_bundle", bytes.NewReader(shopBody)))
	if recShop.Code != http.StatusOK {
		t.Fatalf("redeem_bundle for 1001 failed: %d %s", recShop.Code, recShop.Body.String())
	}
	st1After, _ := mgr.SyncAndGetPoints(1001)
	st2After, _ := mgr.SyncAndGetPoints(1002)
	if st1After.Balance != 5 || st2After.Balance != 15 {
		t.Fatalf("unexpected balances after shop redeem: uid1001=%d uid1002=%d", st1After.Balance, st2After.Balance)
	}

	// Verify /api/catches?uid=1001 vs ?uid=1002 only returns each character's own catches.
	var c1, c2 CatchSummary
	recC1 := httptest.NewRecorder()
	mux.ServeHTTP(recC1, httptest.NewRequest(http.MethodGet, "/api/catches?limit=30&uid=1001", nil))
	_ = json.Unmarshal(recC1.Body.Bytes(), &c1)
	recC2 := httptest.NewRecorder()
	mux.ServeHTTP(recC2, httptest.NewRequest(http.MethodGet, "/api/catches?limit=30&uid=1002", nil))
	_ = json.Unmarshal(recC2.Body.Bytes(), &c2)
	if c1.TotalCatches != 3 || len(c1.Recent) != 3 || c1.Recent[0].FishKey != "riv_brown_trout" {
		t.Fatalf("expected 3 catches (riv_brown_trout) for uid=1001, got %+v", c1)
	}
	if c2.TotalCatches != 1 || len(c2.Recent) != 1 || c2.Recent[0].FishKey != "taimen" {
		t.Fatalf("expected 1 catch (taimen) for uid=1002, got %+v", c2)
	}
}
