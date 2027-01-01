package main

import (
	"bytes"
	"encoding/json"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"rf4server/internal/ecology/paint"
)

func TestMasterLauncherQuestLoginIdempotencyAndAuth(t *testing.T) {
	tmp := filepath.Join(t.TempDir(), "master_launcher.db")
	db, err := openReadWriteDB(tmp)
	if err != nil {
		t.Fatalf("openReadWriteDB: %v", err)
	}
	defer db.Close()
	_, err = db.Exec(`
		CREATE TABLE profile(uid INTEGER PRIMARY KEY, name TEXT, level INTEGER, xp INTEGER, silver INTEGER, gold INTEGER, membership INTEGER, membership_exp INTEGER, updated_ts REAL);
		INSERT INTO profile VALUES
			(2001, 'LowChar', 5, 0, 10000, 0, 0, 0, 0),
			(2002, 'HighChar', 40, 0, 10000, 0, 0, 0, 0);
		CREATE TABLE catch_log(id INTEGER PRIMARY KEY AUTOINCREMENT, ts REAL DEFAULT 0, uid INTEGER DEFAULT 0, loc_level TEXT DEFAULT '', loc TEXT DEFAULT '', fish_key TEXT DEFAULT '', weight_g INTEGER DEFAULT 0, grade INTEGER DEFAULT 1, tackle_cat INTEGER DEFAULT 0);
		CREATE TABLE tunables(key TEXT PRIMARY KEY, value TEXT NOT NULL, updated_by TEXT NOT NULL DEFAULT '', updated_ts REAL NOT NULL DEFAULT 0);
		CREATE TABLE admin_queue(id INTEGER PRIMARY KEY AUTOINCREMENT, payload TEXT NOT NULL, created_ts REAL NOT NULL);
		CREATE TABLE happy_hour_state(uid INTEGER PRIMARY KEY, day_key TEXT NOT NULL DEFAULT '', used_millis INTEGER NOT NULL DEFAULT 0, bonus_millis INTEGER NOT NULL DEFAULT 0, updated_ts REAL NOT NULL DEFAULT 0);
	`)
	if err != nil {
		t.Fatalf("create tables: %v", err)
	}
	_ = db.Close()

	root, _ := filepath.Abs(filepath.Join("..", ".."))
	mgr := &Manager{root: root, dbPath: tmp}
	mux := http.NewServeMux()
	registerRoutes(mux, mgr, NewSpotEngine(tmp), func() {})

	// 1. playerLevelForUID must NOT leak HighChar's level (40) to an unknown UID (9999).
	dbRO, _ := openReadOnlyDB(tmp)
	if got := playerLevelForUID(dbRO, 9999); got != 1 {
		t.Fatalf("playerLevelForUID(9999) = %d, want 1 (must not leak MAX(level))", got)
	}
	_ = dbRO.Close()

	// 2. Concurrent ClaimLoginBonus for uid=2001 must succeed at most once.
	now := time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC)
	var wg sync.WaitGroup
	var mu sync.Mutex
	successes := 0
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, _, err := mgr.ClaimLoginBonus(2001, now); err == nil {
				mu.Lock()
				successes++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	if successes != 1 {
		t.Fatalf("expected exactly 1 ClaimLoginBonus success, got %d", successes)
	}

	// 3. UnlockSpotFinderPass called twice in same period must deduct 30 pts only once.
	if _, err := mgr.SyncAndGetPoints(2001); err != nil {
		t.Fatal(err)
	}
	// Give 2001 enough points (add 50 -> total 70+login).
	dbRW, _ := openReadWriteDB(tmp)
	_, _ = dbRW.Exec(`UPDATE launcher_points SET balance = 100 WHERE uid = 2001`)
	_ = dbRW.Close()
	if _, err := mgr.UnlockSpotFinderPass(2001, now); err != nil {
		t.Fatalf("first UnlockSpotFinderPass failed: %v", err)
	}
	st2, err := mgr.UnlockSpotFinderPass(2001, now)
	if err != nil {
		t.Fatalf("second UnlockSpotFinderPass failed: %v", err)
	}
	if st2.Balance != 70 {
		t.Fatalf("expected balance=70 after idempotent UnlockSpotFinderPass, got %d", st2.Balance)
	}

	// 4. Privileged POST endpoints must return 403 when locked.
	for _, tc := range []struct {
		path string
		body string
	}{
		{"/api/tuning", `{"bite_delay_scale":1.0}`},
		{"/api/players/happy_hour_reset", `{"uid":2001}`},
		{"/api/players/grant", `{"uid":2001,"item_id":"worm_01","qty":1}`},
		{"/api/events", `{"happy_hour":true}`},
	} {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, tc.path, bytes.NewBufferString(tc.body))
		mux.ServeHTTP(rec, req)
		if rec.Code != http.StatusForbidden {
			t.Errorf("POST %s when locked returned %d, want 403", tc.path, rec.Code)
		}
	}

	// 5. rigMethodLabelDE must map rigType 6..11 and 19..20 accurately.
	wantRigs := map[int]string{
		6:  "Jig-Montage",
		7:  "Texas-Rig",
		8:  "Drop-Shot",
		9:  "Carolina-Rig",
		10: "Three-Way-Rig",
		11: "Wacky-Rig",
		19: "Sbirolino",
		20: "Sbirolino",
	}
	for rt, want := range wantRigs {
		if got := rigMethodLabelDE(rt, 2); got != want {
			t.Errorf("rigMethodLabelDE(%d, 2) = %q, want %q", rt, got, want)
		}
	}
	_ = json.Valid
}

func TestMasterLauncher18QuestWatersAndSpotSuitability(t *testing.T) {
	// 1. All 18 waters from AllWaters must be present in questWaterThemes.
	themeByLevel := make(map[string]questWaterTheme, len(questWaterThemes))
	for _, wt := range questWaterThemes {
		themeByLevel[wt.LocLevel] = wt
	}
	for _, w := range AllWaters {
		if _, ok := themeByLevel[w.LevelKey]; !ok {
			t.Errorf("water %s (%s) is missing from questWaterThemes", w.NameDE, w.LevelKey)
		}
	}

	// 2. Verify Stage 2/3 quest generation at level 35 can actually roll Ladoga, Ladoga-Archipel, and Achtuba.
	seenNew := map[string]bool{}
	now := time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC)
	for run := 0; run < 250; run++ {
		st := generateWeeklyQuestSeries(3001, "2026-W53", run+1, 35, nil, now)
		for _, stage := range st.Stages {
			for _, obj := range stage.Objectives {
				if obj.LocLevel == "level_006_ladoga" || obj.LocLevel == "level_011_ladoga_02" || obj.LocLevel == "level_009_ahtuba" {
					seenNew[obj.LocLevel] = true
				}
			}
		}
		if len(seenNew) == 3 {
			break
		}
	}
	for _, req := range []string{"level_006_ladoga", "level_011_ladoga_02", "level_009_ahtuba"} {
		if !seenNew[req] {
			t.Errorf("quest generation never rolled %s within 250 runs", req)
		}
	}

	// 3. Verify computeSpotSuitability detects whip (<=12m, <=2.5m), trolling on boatable waters, jig/texas & deep_hole.
	ladoga := waterByLoc["拉多加湖"]
	mWhip, _, deep1, float1 := computeSpotSuitability(waterByLoc["惟有诺克河"], "c.roach", "coarse", 8, 1.5)
	if !float1 || deep1 {
		t.Fatalf("expected float1=true deep1=false for 8m/1.5m roach spot, got float=%v deep=%v", float1, deep1)
	}
	hasWhip := false
	for _, m := range mWhip {
		if m == "whip" {
			hasWhip = true
		}
	}
	if !hasWhip {
		t.Fatalf("expected whip in suitable methods, got %v", mWhip)
	}

	mDeep, _, deep2, _ := computeSpotSuitability(ladoga, "e.pikeperch", "predator", 25, 6.0)
	if !deep2 {
		t.Fatalf("expected isDeepHole=true for 6.0m Ladoga zander spot")
	}
	wantSet := map[string]bool{"trolling": false, "jig": false, "texas": false, "deep_hole": false}
	for _, m := range mDeep {
		if _, ok := wantSet[m]; ok {
			wantSet[m] = true
		}
	}
	for k, ok := range wantSet {
		if !ok {
			t.Errorf("expected %s in Ladoga zander spot suitability, got %v", k, mDeep)
		}
	}

	// 4. Verify WaterSpots deduplicates physical spots and exposes Kupfersee rigs (zig, maggot, hair, popup, method).
	eng := NewSpotEngine(testDBPath(t))
	resCopper, err := eng.WaterSpots("铜湖", now)
	if err != nil {
		t.Fatalf("WaterSpots(铜湖) failed: %v", err)
	}
	seenCoords := map[string]bool{}
	seenMethods := map[string]bool{}
	for _, card := range resCopper.Spots {
		k := card.StandHUD + "|" + card.TargetHUD
		if seenCoords[k] {
			t.Errorf("duplicate physical spot emitted for Kupfersee: %s", k)
		}
		seenCoords[k] = true
		for _, m := range card.SuitableMethods {
			seenMethods[m] = true
		}
	}
	for _, reqM := range []string{"hair", "popup", "method", "maggot", "zig"} {
		if !seenMethods[reqM] {
			t.Errorf("expected Kupfersee Spot-Finder to include method %q, got %v", reqM, seenMethods)
		}
	}
}

func TestMasterLauncher18WatersSpotCategoriesABCD(t *testing.T) {
	eng := NewSpotEngine(testDBPath(t))
	db, err := openReadOnlyDB(eng.dbPath)
	if err != nil {
		t.Fatalf("openReadOnlyDB: %v", err)
	}
	defer db.Close()

	for _, w := range AllWaters {
		depths := eng.loadWaterDepths(db, w.Loc)
		rows, err := db.Query(`
			SELECT fish_key, zone_pref_depth, zone_fixed_points_json
			FROM fish_paint
			WHERE loc = ? AND enabled = 1 AND weight > 0
		`, w.Loc)
		if err != nil {
			t.Fatalf("query fish_paint %s: %v", w.NameDE, err)
		}
		type spotAgg struct {
			clipM       int
			depthM      float64
			hasStand    bool
			floatCapable bool
		}
		uniq := map[string]*spotAgg{}
		for rows.Next() {
			var fk, ptsJSON string
			var prefD float64
			if err := rows.Scan(&fk, &prefD, &ptsJSON); err != nil {
				continue
			}
			var pts []paint.FixedPoint
			_ = json.Unmarshal([]byte(ptsJSON), &pts)
			_, mCode := classifyMethod(fk, w.IsMarine)
			for _, p := range pts {
				if p.Dormant {
					continue
				}
				hasStand := p.PX != 0 || p.PZ != 0
				clipM := 0
				if hasStand {
					clipM = int(math.Round(math.Hypot(p.X-p.PX, p.Z-p.PZ)))
				}
				d := lookupDepth(depths, p.X, p.Z, prefD)
				key := formatSpotKeyForAudit(p)
				ag, ok := uniq[key]
				if !ok {
					ag = &spotAgg{clipM: clipM, depthM: d, hasStand: hasStand}
					uniq[key] = ag
				}
				if !w.IsMarine && (mCode == "float" || mCode == "coarse" || (mCode == "carp" && d <= 3.5)) {
					ag.floatCapable = true
				}
			}
		}
		rows.Close()

		var catA, catB, catC, catD int
		for _, ag := range uniq {
			if w.IsMarine {
				catD++
				continue
			}
			if w.IsBoatable {
				catD++
			}
			if ag.hasStand && ag.clipM <= 12 {
				catA++
				if ag.depthM >= 0.6 && ag.depthM <= 2.2 && ag.floatCapable {
					catB++
				} else if ag.depthM > 2.5 {
					catC++
				}
			}
		}
		t.Logf("%-22s | unique=%3d | A_short<=12m=%2d | B_shallowFloat(0.6-2.2m)=%2d | C_deepShore(>2.5m)=%2d | D_boatOrMarine=%3d",
			w.NameDE, len(uniq), catA, catB, catC, catD)
	}
}

func formatSpotKeyForAudit(p paint.FixedPoint) string {
	return jsonNumberKey(p.X, p.Z, p.PX, p.PZ)
}

func jsonNumberKey(a, b, c, d float64) string {
	b1, _ := json.Marshal([4]int{int(math.Round(a)), int(math.Round(b)), int(math.Round(c)), int(math.Round(d))})
	return string(b1)
}

func TestArbeitspaket1DailyQuests(t *testing.T) {
	tmp := filepath.Join(t.TempDir(), "ap1_daily.db")
	db, err := openReadWriteDB(tmp)
	if err != nil {
		t.Fatalf("openReadWriteDB: %v", err)
	}
	defer db.Close()
	_, err = db.Exec(`
		CREATE TABLE profile(uid INTEGER PRIMARY KEY, name TEXT, level INTEGER, xp INTEGER, silver INTEGER, gold INTEGER, membership INTEGER, membership_exp INTEGER, updated_ts REAL);
		INSERT INTO profile VALUES
			(4001, 'Newbie', 3, 0, 1000, 0, 0, 0, 0),
			(4002, 'MidChar', 18, 0, 5000, 0, 0, 0, 0);
		CREATE TABLE catch_log(id INTEGER PRIMARY KEY AUTOINCREMENT, ts REAL DEFAULT 0, uid INTEGER DEFAULT 0, loc_level TEXT DEFAULT '', loc TEXT DEFAULT '', fish_key TEXT DEFAULT '', weight_g INTEGER DEFAULT 0, grade INTEGER DEFAULT 1, tackle_cat INTEGER DEFAULT 0);
		CREATE TABLE skill(uid INTEGER, skill_id INTEGER, points REAL, PRIMARY KEY(uid, skill_id));
		CREATE TABLE skill_node(uid INTEGER, node_id INTEGER, level INTEGER, PRIMARY KEY(uid, node_id));
		CREATE TABLE tunables(key TEXT PRIMARY KEY, value TEXT NOT NULL, updated_by TEXT NOT NULL DEFAULT '', updated_ts REAL NOT NULL DEFAULT 0);
		CREATE TABLE admin_queue(id INTEGER PRIMARY KEY AUTOINCREMENT, payload TEXT NOT NULL, created_ts REAL NOT NULL);
	`)
	if err != nil {
		t.Fatalf("create tables: %v", err)
	}
	_ = db.Close()

	// 1. Level-3 player must ONLY receive Level-1 starter waters (never Belaja/Festungssee/Bärensee/Kuori/Ladoga/Nordmeer).
	dbRO, _ := openReadOnlyDB(tmp)
	now := time.Date(2026, 12, 30, 10, 0, 0, 0, time.UTC)
	allowedLvl3 := map[string]bool{
		"level_002_kirzah_river":  true,
		"level_001_lake":          true,
		"level_019_american_pond": true,
	}
	forbiddenHigh := map[string]bool{
		"level_003_viiveri_lake": true, "level_006_ladoga": true,
		"level_011_ladoga_02": true, "level_009_ahtuba": true, "level_012_north_sea": true,
	}
	for run := 0; run < 60; run++ {
		st := generateDailyQuests(dbRO, 4001, "Newbie", 3, "2026-12-30", nil, now)
		if len(st.Quests) != 2 {
			t.Fatalf("expected 2 daily quests, got %d", len(st.Quests))
		}
		if st.Quests[0].RewardPoints != 25 || st.Quests[1].RewardPoints != 45 {
			t.Fatalf("unexpected reward points: %d, %d", st.Quests[0].RewardPoints, st.Quests[1].RewardPoints)
		}
		for _, q := range st.Quests {
			for _, obj := range q.Objectives {
				if obj.LocLevel != "" && !allowedLvl3[obj.LocLevel] {
					t.Fatalf("level-3 character received invalid daily water %q", obj.LocLevel)
				}
			}
		}
	}

	// 2. Level-18 player may receive Bärensee, but NEVER Kuori/Ladoga/Achtuba/Nordmeer.
	seenBear := false
	for run := 0; run < 200; run++ {
		st := generateDailyQuests(dbRO, 4002, "MidChar", 18, "2026-12-30", nil, now)
		for _, q := range st.Quests {
			for _, obj := range q.Objectives {
				if forbiddenHigh[obj.LocLevel] {
					t.Fatalf("daily quest leaked high-level water %q", obj.LocLevel)
				}
				if obj.LocLevel == "level_007_grass_lake" {
					seenBear = true
				}
			}
		}
	}
	if !seenBear {
		t.Log("note: Bärensee not hit in 200 random rolls (allowed)")
	}

	// 3. Skill/node eligibility check blocks templates whose MinSkillPct/RequiredNodeID is unmet.
	needSkill := dailyQuestTemplate{Key: "need30", MinLevel: 1, SkillCat: 1, MinSkillPct: 30}
	if dailyQuestEligible(dbRO, 4001, 3, needSkill) {
		t.Fatal("dailyQuestEligible must reject MinSkillPct=30 when character has 0%")
	}
	needNode := dailyQuestTemplate{Key: "needNode", MinLevel: 1, RequiredNodeID: 326}
	if dailyQuestEligible(dbRO, 4001, 3, needNode) {
		t.Fatal("dailyQuestEligible must reject RequiredNodeID=326 when unlearned")
	}
	_ = dbRO.Close()

	// 4. UID isolation & idempotent claim via HTTP.
	root, _ := filepath.Abs(filepath.Join("..", ".."))
	mgr := &Manager{root: root, dbPath: tmp}
	mux := http.NewServeMux()
	registerRoutes(mux, mgr, NewSpotEngine(tmp), func() {})

	st1, err := mgr.GetDailyQuests(4001, now)
	if err != nil {
		t.Fatalf("GetDailyQuests(4001): %v", err)
	}
	st2, err := mgr.GetDailyQuests(4002, now)
	if err != nil {
		t.Fatalf("GetDailyQuests(4002): %v", err)
	}

	// Fulfill Quest 1 for 4001 by inserting matching catches for uid=4001 only.
	dbRW, _ := openReadWriteDB(tmp)
	obj := st1.Quests[0].Objectives[0]
	fk := "c.roach"
	if len(obj.FishKeys) > 0 {
		fk = obj.FishKeys[0]
	}
	tCat := obj.TackleCat
	if tCat == 0 {
		tCat = 1
	}
	for i := 0; i < obj.Target; i++ {
		_, err = dbRW.Exec(`INSERT INTO catch_log(ts, uid, loc_level, fish_key, weight_g, grade, tackle_cat) VALUES (?, 4001, 'level_002_kirzah_river', ?, 200, 1, ?)`,
			float64(now.Unix()+10+int64(i)), fk, tCat)
		if err != nil {
			t.Fatalf("insert catch: %v", err)
		}
	}
	_ = dbRW.Close()

	// 4001 Quest 1 must be completed; 4002 must NOT be affected by 4001's catches.
	st1Check, _ := mgr.GetDailyQuests(4001, now)
	if !st1Check.Quests[0].Completed {
		t.Fatalf("expected uid=4001 Quest 1 completed, got %+v", st1Check.Quests[0])
	}
	st2Check, _ := mgr.GetDailyQuests(4002, now)
	if st2Check.Quests[0].Completed && st2Check.Quests[0].Objectives[0].Current > 0 {
		t.Fatalf("uid=4002 progress leaked from uid=4001 catches: %+v", st2Check.Quests[0])
	}
	_ = st2

	// Concurrent claims for 4001 Quest 1 must succeed exactly once (+25 points).
	var wg sync.WaitGroup
	var mu sync.Mutex
	okCnt := 0
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, _, err := mgr.ClaimDailyQuest(4001, 1, now); err == nil {
				mu.Lock()
				okCnt++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	if okCnt != 1 {
		t.Fatalf("expected exactly 1 ClaimDailyQuest success, got %d", okCnt)
	}
	pts, _ := mgr.SyncAndGetPoints(4001)
	if pts.Balance < 20+25 {
		t.Fatalf("expected balance >= 45 after daily quest claim, got %d", pts.Balance)
	}
}

func TestArbeitspaket2WeeklyQuests(t *testing.T) {
	tmp := filepath.Join(t.TempDir(), "user_ap2.sqlite3")
	db, err := openReadWriteDB(tmp)
	if err != nil {
		t.Fatalf("openReadWriteDB: %v", err)
	}
	defer db.Close()
	schema := `
	CREATE TABLE profile (
		uid INTEGER PRIMARY KEY, name TEXT, level INTEGER DEFAULT 1,
		xp INTEGER DEFAULT 0, silver REAL DEFAULT 0, gold REAL DEFAULT 0,
		membership INTEGER DEFAULT 0, membership_exp INTEGER DEFAULT 0, updated_ts REAL DEFAULT 0
	);
	CREATE TABLE skill (uid INTEGER, skill_id INTEGER, points REAL);
	CREATE TABLE skill_node (uid INTEGER, node_id INTEGER, level INTEGER);
	CREATE TABLE catch_log (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		ts REAL, uid INTEGER, fish_key TEXT, grade INTEGER, weight_g INTEGER,
		length_m REAL DEFAULT 0, bait TEXT DEFAULT '', xp INTEGER DEFAULT 0,
		silver REAL DEFAULT 0, rig_type INTEGER DEFAULT 0, rod_power INTEGER DEFAULT 0,
		stand_x REAL DEFAULT 0, stand_z REAL DEFAULT 0,
		loc_level TEXT DEFAULT '', loc TEXT DEFAULT '', tackle_cat INTEGER DEFAULT 1
	);
	CREATE TABLE happy_hour_state (
		uid INTEGER PRIMARY KEY, local_day TEXT NOT NULL DEFAULT '',
		used_millis INTEGER NOT NULL DEFAULT 0 CHECK(used_millis >= 0),
		bonus_millis INTEGER NOT NULL DEFAULT 0 CHECK(bonus_millis >= 0),
		last_tick INTEGER NOT NULL DEFAULT 0, session_key TEXT NOT NULL DEFAULT '',
		active INTEGER NOT NULL DEFAULT 0, started INTEGER NOT NULL DEFAULT 0
	);
	CREATE TABLE kv (
		k TEXT PRIMARY KEY,
		v TEXT NOT NULL
	);
	CREATE TABLE admin_queue (id INTEGER PRIMARY KEY AUTOINCREMENT, payload TEXT NOT NULL, created_ts REAL NOT NULL);
	CREATE TABLE tunables (key TEXT PRIMARY KEY, value TEXT NOT NULL, updated_by TEXT NOT NULL DEFAULT '', updated_ts REAL NOT NULL DEFAULT 0);`
	if _, err := db.Exec(schema); err != nil {
		t.Fatalf("create schema: %v", err)
	}
	// UID 5001: Lvl 2 beginner (no Spinnangeln, only starter waters).
	// UID 5002: Lvl 18 mid-player with Spinnangeln skill = 0 (unlocked Kuori/Bärensee, no Spinn).
	// UID 5003: Lvl 26 player with Spinnangeln skill = 35% (unlocked up to Ladoga/Bernsteinsee).
	// UID 5004: Lvl 35 endgame player with Spinnangeln skill = 80% (all 18 waters unlocked).
	_, _ = db.Exec(`INSERT INTO profile(uid, name, level) VALUES
		(5001, 'Lvl2Beginner', 2),
		(5002, 'Lvl18NoSpin', 18),
		(5003, 'Lvl26Allround', 26),
		(5004, 'Lvl35Endgame', 35)`)
	_, _ = db.Exec(`INSERT INTO skill(uid, skill_id, points) VALUES
		(5001, 1, 5), (5001, 3, 5),
		(5002, 1, 40), (5002, 2, 0), (5002, 3, 40),
		(5003, 1, 50), (5003, 2, 35), (5003, 3, 50),
		(5004, 1, 80), (5004, 2, 80), (5004, 3, 80)`)
	if err := ensurePointsSchema(db); err != nil {
		t.Fatalf("ensurePointsSchema: %v", err)
	}
	_ = db.Close()

	// 1. Verify questWaterThemes MinLevel matches AllWaters for all 18 waters.
	waterMinLvl := make(map[string]int, len(AllWaters))
	for _, w := range AllWaters {
		waterMinLvl[w.LevelKey] = w.Level
	}
	for _, wt := range questWaterThemes {
		want, ok := waterMinLvl[wt.LocLevel]
		if !ok {
			t.Fatalf("questWaterThemes contains unknown LocLevel %q", wt.LocLevel)
		}
		if wt.MinLevel != want {
			t.Fatalf("questWaterThemes[%s] MinLevel=%d, want AllWaters level %d", wt.Key, wt.MinLevel, want)
		}
	}

	root, _ := filepath.Abs(filepath.Join("..", ".."))
	mgr := &Manager{root: root, dbPath: tmp}
	now := time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC)

	// 2. Level < 16 (Lvl 2): no locked waters (>Lvl 2) and no Spinnangeln (TackleCat 2).
	dbRO, _ := openReadOnlyDB(tmp)
	defer dbRO.Close()
	for run := 0; run < 120; run++ {
		st := generateWeeklyQuestSeriesWithDB(dbRO, 5001, "2026-W53", run+1, 2, nil, now)
		for _, sg := range st.Stages {
			for _, obj := range sg.Objectives {
				if obj.LocLevel != "" && waterMinLvl[obj.LocLevel] > 2 {
					t.Fatalf("Lvl 2 player got locked water %s (MinLevel=%d)", obj.LocLevel, waterMinLvl[obj.LocLevel])
				}
				if obj.TackleCat == 2 {
					t.Fatalf("Lvl 2 player got Spinnangeln objective %+v", obj)
				}
			}
		}
	}

	// 3. Level 16..29 without Spinnangeln skill (UID 5002, Lvl 18, skill_id=2 -> 0%):
	//    May get Kuori (16) and Bärensee (18), NEVER >18 and NEVER Spinnangeln (TackleCat 2).
	sawBearOrKuori := false
	for run := 0; run < 150; run++ {
		st := generateWeeklyQuestSeriesWithDB(dbRO, 5002, "2026-W53", run+1, 18, nil, now)
		for _, sg := range st.Stages {
			for _, obj := range sg.Objectives {
				if obj.LocLevel != "" {
					if waterMinLvl[obj.LocLevel] > 18 {
						t.Fatalf("Lvl 18 player got locked water %s (MinLevel=%d)", obj.LocLevel, waterMinLvl[obj.LocLevel])
					}
					if obj.LocLevel == "level_003_viiveri_lake" || obj.LocLevel == "level_007_grass_lake" {
						sawBearOrKuori = true
					}
				}
				if obj.TackleCat == 2 {
					t.Fatalf("UID 5002 (0%% spin skill) got Spinnangeln objective %+v", obj)
				}
			}
		}
	}
	if !sawBearOrKuori {
		t.Fatal("expected Lvl 18 player to be able to roll Kuori (16) or Bärensee (18)")
	}

	// 4. Level 26 with Spinnangeln skill (UID 5003): unlocked up to 26, NEVER >26, CAN get Spinnangeln.
	sawSpin := false
	for run := 0; run < 150; run++ {
		st := generateWeeklyQuestSeriesWithDB(dbRO, 5003, "2026-W53", run+1, 26, nil, now)
		for _, sg := range st.Stages {
			for _, obj := range sg.Objectives {
				if obj.LocLevel != "" && waterMinLvl[obj.LocLevel] > 26 {
					t.Fatalf("Lvl 26 player got locked water %s (MinLevel=%d)", obj.LocLevel, waterMinLvl[obj.LocLevel])
				}
				if obj.TackleCat == 2 {
					sawSpin = true
				}
			}
		}
	}
	if !sawSpin {
		t.Fatal("expected UID 5003 (35% spin skill) to be eligible for Spinnangeln weekly quests")
	}

	// 5. Level >= 30 (UID 5004, Lvl 35): Stage 1 has NO pool[:6] cap, so waters beyond index 6 appear in Stage 1.
	sawHighWaterInStage1 := false
	for run := 0; run < 300; run++ {
		st := generateWeeklyQuestSeriesWithDB(dbRO, 5004, "2026-W53", run+1, 35, nil, now)
		for _, obj := range st.Stages[0].Objectives {
			if obj.LocLevel != "" && waterMinLvl[obj.LocLevel] >= 20 {
				sawHighWaterInStage1 = true
			}
		}
	}
	if !sawHighWaterInStage1 {
		t.Fatal("expected Lvl 35 player to see waters >= Lvl 20 in Stage 1 after removing pool[:6] cap")
	}
	_ = dbRO.Close()

	// 6. UID isolation + character switch + full 3-stage completion (60/100/160 pts) + Series Bonus + concurrency.
	st5001, err := mgr.GetWeeklyQuests(5001, now)
	if err != nil || len(st5001.Stages) != 3 {
		t.Fatalf("GetWeeklyQuests(5001): %v", err)
	}
	st5003, err := mgr.GetWeeklyQuests(5003, now)
	if err != nil || len(st5003.Stages) != 3 {
		t.Fatalf("GetWeeklyQuests(5003): %v", err)
	}
	if st5001.Stages[0].Reward.Points != 60 || st5001.Stages[1].Reward.Points != 100 || st5001.Stages[2].Reward.Points != 160 {
		t.Fatalf("unexpected stage points: %d / %d / %d", st5001.Stages[0].Reward.Points, st5001.Stages[1].Reward.Points, st5001.Stages[2].Reward.Points)
	}

	insertCatches := func(uid int64, sg WeeklyQuestStage, ts float64) {
		dbW, err := openReadWriteDB(tmp)
		if err != nil {
			t.Fatalf("openReadWriteDB: %v", err)
		}
		defer dbW.Close()
		for _, obj := range sg.Objectives {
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
			tcat := obj.TackleCat
			if tcat == 0 {
				tcat = 1
			}
			for n := 0; n < obj.Target; n++ {
				if _, err := dbW.Exec(`INSERT INTO catch_log(ts, uid, fish_key, grade, weight_g, loc_level, tackle_cat) VALUES (?, ?, ?, ?, ?, ?, ?)`,
					ts, uid, fk, grade, wt, locLvl, tcat); err != nil {
					t.Fatalf("insert catch: %v", err)
				}
			}
		}
	}

	// Insert catches ONLY for UID 5001 Stage 1; UID 5003 must remain unaffected.
	insertCatches(5001, st5001.Stages[0], float64(now.Unix()+15))
	st5001Check, _ := mgr.GetWeeklyQuests(5001, now)
	if !st5001Check.Stages[0].Completed {
		t.Fatalf("expected 5001 Stage 1 completed")
	}
	st5003Check, _ := mgr.GetWeeklyQuests(5003, now)
	if st5003Check.Stages[0].Completed {
		t.Fatalf("UID 5003 must not receive catch progress from UID 5001")
	}

	// Concurrent claims on Stage 1 for UID 5001: only 1 succeeds (+60 pts).
	var wg sync.WaitGroup
	var mu sync.Mutex
	okCnt := 0
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, _, err := mgr.ClaimWeeklyQuestStage(5001, 1, now.Add(time.Minute)); err == nil {
				mu.Lock()
				okCnt++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	if okCnt != 1 {
		t.Fatalf("expected exactly 1 concurrent ClaimWeeklyQuestStage(1) success, got %d", okCnt)
	}

	// Complete & claim Stage 2 (+100 pts) and Stage 3 (+160 pts).
	t2 := now.Add(2 * time.Minute)
	st5001, _ = mgr.GetWeeklyQuests(5001, t2)
	insertCatches(5001, st5001.Stages[1], float64(t2.Unix()+10))
	if _, _, err := mgr.ClaimWeeklyQuestStage(5001, 2, t2.Add(30*time.Second)); err != nil {
		t.Fatalf("ClaimWeeklyQuestStage(2): %v", err)
	}
	t3 := now.Add(4 * time.Minute)
	st5001, _ = mgr.GetWeeklyQuests(5001, t3)
	insertCatches(5001, st5001.Stages[2], float64(t3.Unix()+10))
	if _, _, err := mgr.ClaimWeeklyQuestStage(5001, 3, t3.Add(30*time.Second)); err != nil {
		t.Fatalf("ClaimWeeklyQuestStage(3): %v", err)
	}

	// Concurrent Series Bonus claims: only 1 succeeds (+50 pts, +120m HH, EventConsBox).
	okBonus := 0
	var bonusErrs []error
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, _, err := mgr.ClaimWeeklySeriesBonus(5001, t3.Add(time.Minute)); err == nil {
				mu.Lock()
				okBonus++
				mu.Unlock()
			} else {
				mu.Lock()
				bonusErrs = append(bonusErrs, err)
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	if okBonus != 1 {
		t.Fatalf("expected exactly 1 concurrent ClaimWeeklySeriesBonus success, got %d (errs=%v)", okBonus, bonusErrs)
	}

	// Total quest + series bonus points for UID 5001: 60 + 100 + 160 + 50 = 370 (UID 5003 still 0).
	pts5001, _ := mgr.SyncAndGetPoints(5001)
	if pts5001.Balance < 370 {
		t.Fatalf("expected balance >= 370 for 5001 (60+100+160+50 + catch points), got %d", pts5001.Balance)
	}
	dbCheck, _ := openReadOnlyDB(tmp)
	defer dbCheck.Close()
	var questPts int
	if err := dbCheck.QueryRow(`SELECT COALESCE(SUM(delta),0) FROM launcher_point_ledger WHERE uid=5001 AND (reason LIKE 'Quest Stufe%' OR reason LIKE '%Wochen%')`).Scan(&questPts); err != nil || questPts != 370 {
		t.Fatalf("expected exact 370 quest+series points in ledger for 5001, got %d (err=%v)", questPts, err)
	}
	pts5003, _ := mgr.SyncAndGetPoints(5003)
	if pts5003.Balance != 20 {
		t.Fatalf("expected 20 welcome-only points for 5003 after character switch (0 quest points), got %d", pts5003.Balance)
	}
}

func TestArbeitspaket3LoginBonus(t *testing.T) {
	tmp := filepath.Join(t.TempDir(), "user_ap3.sqlite3")
	db, err := openReadWriteDB(tmp)
	if err != nil {
		t.Fatalf("openReadWriteDB: %v", err)
	}
	defer db.Close()
	schema := `
	CREATE TABLE profile (
		uid INTEGER PRIMARY KEY, name TEXT, level INTEGER DEFAULT 1,
		xp INTEGER DEFAULT 0, silver REAL DEFAULT 0, gold REAL DEFAULT 0,
		membership INTEGER DEFAULT 0, membership_exp INTEGER DEFAULT 0, updated_ts REAL DEFAULT 0
	);
	CREATE TABLE happy_hour_state (
		uid INTEGER PRIMARY KEY, local_day TEXT NOT NULL DEFAULT '',
		used_millis INTEGER NOT NULL DEFAULT 0 CHECK(used_millis >= 0),
		bonus_millis INTEGER NOT NULL DEFAULT 0 CHECK(bonus_millis >= 0),
		last_tick INTEGER NOT NULL DEFAULT 0, session_key TEXT NOT NULL DEFAULT '',
		active INTEGER NOT NULL DEFAULT 0, started INTEGER NOT NULL DEFAULT 0
	);
	CREATE TABLE catch_log (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		ts REAL, uid INTEGER, fish_key TEXT, grade INTEGER, weight_g INTEGER,
		length_m REAL DEFAULT 0, bait TEXT DEFAULT '', xp INTEGER DEFAULT 0,
		silver REAL DEFAULT 0, rig_type INTEGER DEFAULT 0, rod_power INTEGER DEFAULT 0,
		stand_x REAL DEFAULT 0, stand_z REAL DEFAULT 0,
		loc_level TEXT DEFAULT '', loc TEXT DEFAULT '', tackle_cat INTEGER DEFAULT 1
	);
	CREATE TABLE kv (
		k TEXT PRIMARY KEY,
		v TEXT NOT NULL
	);
	CREATE TABLE admin_queue (id INTEGER PRIMARY KEY AUTOINCREMENT, payload TEXT NOT NULL, created_ts REAL NOT NULL);
	CREATE TABLE tunables (key TEXT PRIMARY KEY, value TEXT NOT NULL, updated_by TEXT NOT NULL DEFAULT '', updated_ts REAL NOT NULL DEFAULT 0);`
	if _, err := db.Exec(schema); err != nil {
		t.Fatalf("create schema: %v", err)
	}
	_, _ = db.Exec(`INSERT INTO profile(uid, name, level, silver, gold, membership, membership_exp) VALUES
		(6001, 'CharOne', 10, 0, 0, 0, 0),
		(6002, 'CharTwo', 10, 0, 0, 0, 0)`)
	if err := ensurePointsSchema(db); err != nil {
		t.Fatalf("ensurePointsSchema: %v", err)
	}
	_ = db.Close()

	// 1. Verify 30-day calendar definitions for Day 15 and Day 30.
	cal := buildLoginBonusCalendar()
	if len(cal) != 30 {
		t.Fatalf("expected 30 login bonus days, got %d", len(cal))
	}
	d15 := cal[14]
	if d15.Day != 15 || !d15.Milestone || d15.Reward.Gold != 20 || d15.Reward.Points != 30 || d15.Reward.GoldBaitQty != 5 {
		t.Fatalf("unexpected Day 15 spec: %+v", d15)
	}
	d30 := cal[29]
	if d30.Day != 30 || !d30.Milestone || d30.Reward.PremiumDays != 30 {
		t.Fatalf("unexpected Day 30 spec: %+v", d30)
	}

	root, _ := filepath.Abs(filepath.Join("..", ".."))
	mgr := &Manager{root: root, dbPath: tmp}
	t0 := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)

	// 2. Claim Days 1..14 (including a 4-day gap between Day 1 and Day 2 -> no reset!).
	if _, _, err := mgr.ClaimLoginBonus(6001, t0); err != nil {
		t.Fatalf("ClaimLoginBonus day 1: %v", err)
	}
	// Concurrent duplicate claim on the same day must succeed 0 times.
	if _, _, err := mgr.ClaimLoginBonus(6001, t0.Add(time.Hour)); err == nil {
		t.Fatal("expected duplicate same-day ClaimLoginBonus to fail")
	}
	// Skip 4 days -> Day 2.
	dayPtr := t0.AddDate(0, 0, 5)
	lb2, _, err := mgr.ClaimLoginBonus(6001, dayPtr)
	if err != nil || lb2.DaysClaimed != 2 {
		t.Fatalf("expected Day 2 after skipped days, got %+v err=%v", lb2, err)
	}
	for d := 3; d <= 14; d++ {
		dayPtr = dayPtr.AddDate(0, 0, 1)
		if _, _, err := mgr.ClaimLoginBonus(6001, dayPtr); err != nil {
			t.Fatalf("ClaimLoginBonus day %d: %v", d, err)
		}
	}

	// Capture gold & points before Day 15.
	dbRO, _ := openReadOnlyDB(tmp)
	var goldBefore float64
	_ = dbRO.QueryRow(`SELECT gold FROM profile WHERE uid=6001`).Scan(&goldBefore)
	_ = dbRO.Close()
	ptsBefore, err := mgr.SyncAndGetPoints(6001)
	if err != nil {
		t.Fatalf("SyncAndGetPoints before Day 15: %v", err)
	}

	// 3. Claim Day 15: +20 Gold (+2000 internal), +30 Points, +5 Goldbaits.
	day15Time := dayPtr.AddDate(0, 0, 1)
	lb15, msg15, err := mgr.ClaimLoginBonus(6001, day15Time)
	if err != nil || lb15.DaysClaimed != 15 || msg15 == "" {
		t.Fatalf("ClaimLoginBonus day 15: %+v err=%v", lb15, err)
	}
	dbRO, _ = openReadOnlyDB(tmp)
	var goldAfter float64
	_ = dbRO.QueryRow(`SELECT gold FROM profile WHERE uid=6001`).Scan(&goldAfter)
	_ = dbRO.Close()
	if int64(goldAfter-goldBefore) != 2000 {
		t.Fatalf("expected +20 Gold (2000 units) on Day 15, got delta=%v", goldAfter-goldBefore)
	}
	ptsAfter, err := mgr.SyncAndGetPoints(6001)
	if err != nil {
		t.Fatalf("SyncAndGetPoints after Day 15: %v", err)
	}
	if ptsAfter.Balance-ptsBefore.Balance != 30 {
		t.Fatalf("expected +30 points on Day 15, got delta=%d", ptsAfter.Balance-ptsBefore.Balance)
	}

	// 4. Advance Days 16..29, then clear any prior premium to test exact 30-day Premium booking on Day 30.
	dayPtr = day15Time
	for d := 16; d <= 29; d++ {
		dayPtr = dayPtr.AddDate(0, 0, 1)
		if _, _, err := mgr.ClaimLoginBonus(6001, dayPtr); err != nil {
			t.Fatalf("ClaimLoginBonus day %d: %v", d, err)
		}
	}
	dbW, _ := openReadWriteDB(tmp)
	_, _ = dbW.Exec(`UPDATE profile SET membership=0, membership_exp=0 WHERE uid=6001`)
	_ = dbW.Close()

	// Concurrent Day 30 claims: only 1 succeeds, booking 30 days Premium directly to profile!
	day30Time := dayPtr.AddDate(0, 0, 1)
	var wg sync.WaitGroup
	var mu sync.Mutex
	ok30 := 0
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, _, err := mgr.ClaimLoginBonus(6001, day30Time); err == nil {
				mu.Lock()
				ok30++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	if ok30 != 1 {
		t.Fatalf("expected exactly 1 concurrent Day 30 claim success, got %d", ok30)
	}

	dbRO, _ = openReadOnlyDB(tmp)
	var memType, memExp int64
	_ = dbRO.QueryRow(`SELECT membership, membership_exp FROM profile WHERE uid=6001`).Scan(&memType, &memExp)
	var mem6002, exp6002 int64
	_ = dbRO.QueryRow(`SELECT membership, membership_exp FROM profile WHERE uid=6002`).Scan(&mem6002, &exp6002)
	_ = dbRO.Close()

	wantExp := day30Time.Unix() + 30*86400
	if memType != 1 || memExp != wantExp {
		t.Fatalf("expected membership=1 and membership_exp=%d (30 days) on Day 30, got type=%d exp=%d", wantExp, memType, memExp)
	}
	if mem6002 != 0 || exp6002 != 0 {
		t.Fatalf("UID 6002 premium leaked from UID 6001: type=%d exp=%d", mem6002, exp6002)
	}

	// 5. Next day rolls into Cycle 2, Day 1; UID 6002 is still at Day 0 / NextDay 1.
	lbNext, err := mgr.GetLoginBonusState(6001, day30Time.AddDate(0, 0, 1))
	if err != nil || lbNext.NextDay != 1 || !lbNext.CanClaimToday {
		t.Fatalf("expected rollover to NextDay=1 after Day 30, got %+v err=%v", lbNext, err)
	}
	lb6002, err := mgr.GetLoginBonusState(6002, day30Time)
	if err != nil || lb6002.DaysClaimed != 0 || lb6002.NextDay != 1 {
		t.Fatalf("expected UID 6002 isolated at DaysClaimed=0, got %+v err=%v", lb6002, err)
	}
}

func TestArbeitspaket4WishItemShop(t *testing.T) {
	// 1. Unit tests for computeItemPointCost (1 Silver = 1 Pt, 1 Gold = 50 Pts, no 300/350 caps).
	if got := computeItemPointCost(50, 0); got != 1 {
		t.Fatalf("0.50 Silver expected 1 pt, got %d", got)
	}
	if got := computeItemPointCost(180, 0); got != 2 {
		t.Fatalf("1.80 Silver expected 2 pts, got %d", got)
	}
	if got := computeItemPointCost(100000, 0); got != 1000 {
		t.Fatalf("1000 Silver expected 1000 pts (no 300 cap), got %d", got)
	}
	if got := computeItemPointCost(0, 100); got != 50 {
		t.Fatalf("1 Gold expected 50 pts, got %d", got)
	}
	if got := computeItemPointCost(0, 10000); got != 5000 {
		t.Fatalf("100 Gold expected 5000 pts, got %d", got)
	}
	if got := computeItemPointCost(0, 25000); got != 12500 {
		t.Fatalf("250 Gold reel expected 12500 pts, got %d", got)
	}
	if got := computeItemPointCost(0, 27142); got != 13571 {
		t.Fatalf("271.42 Gold reel expected 13571 pts, got %d", got)
	}
	// When both silver and gold exist on shop_item (e.g. braid_40407: 39870s, 373g), neither undercuts the other.
	if got := computeItemPointCost(39870, 373); got != 399 {
		t.Fatalf("398.70 Silver / 3.73 Gold expected 399 pts, got %d", got)
	}

	root, _ := filepath.Abs(filepath.Join("..", ".."))
	tmp := filepath.Join(t.TempDir(), "user_ap4.sqlite3")
	db, err := openReadWriteDB(tmp)
	if err != nil {
		t.Fatalf("openReadWriteDB: %v", err)
	}
	defer db.Close()
	schema := `
	CREATE TABLE profile (
		uid INTEGER PRIMARY KEY, name TEXT, level INTEGER DEFAULT 1,
		xp INTEGER DEFAULT 0, silver REAL DEFAULT 0, gold REAL DEFAULT 0,
		membership INTEGER DEFAULT 0, membership_exp INTEGER DEFAULT 0, updated_ts REAL DEFAULT 0
	);
	CREATE TABLE catch_log (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		ts REAL, uid INTEGER, fish_key TEXT, grade INTEGER, weight_g INTEGER,
		length_m REAL DEFAULT 0, bait TEXT DEFAULT '', xp INTEGER DEFAULT 0,
		silver REAL DEFAULT 0, rig_type INTEGER DEFAULT 0, rod_power INTEGER DEFAULT 0,
		stand_x REAL DEFAULT 0, stand_z REAL DEFAULT 0,
		loc_level TEXT DEFAULT '', loc TEXT DEFAULT '', tackle_cat INTEGER DEFAULT 1
	);
	CREATE TABLE kv (
		k TEXT PRIMARY KEY,
		v TEXT NOT NULL
	);
	CREATE TABLE admin_queue (id INTEGER PRIMARY KEY AUTOINCREMENT, payload TEXT NOT NULL, created_ts REAL NOT NULL);
	CREATE TABLE item_def (
		numeric_id INTEGER PRIMARY KEY, item_id TEXT, category INTEGER, kind TEXT, brand TEXT, attrs_json TEXT
	);
	CREATE TABLE shop_item (store_id TEXT, item_id TEXT, silver INTEGER, gold INTEGER, stock INTEGER);
	CREATE TABLE item_price (item_id TEXT PRIMARY KEY, silver INTEGER, gold INTEGER, stock INTEGER);`
	if _, err := db.Exec(schema); err != nil {
		t.Fatalf("create schema: %v", err)
	}

	// Copy real item_def rows from static.sqlite3 into user test DB for SearchPointShopItems/RedeemShopItem.
	staticPath := filepath.Join(root, "server_data", "static.sqlite3")
	sdb, err := openReadOnlyDB(staticPath)
	if err != nil {
		t.Fatalf("open static.sqlite3: %v", err)
	}
	rows, err := sdb.Query(`SELECT numeric_id, item_id, COALESCE(category,0), COALESCE(kind,''), COALESCE(brand,''), COALESCE(attrs_json,'{}') FROM item_def`)
	if err != nil {
		t.Fatalf("query static item_def: %v", err)
	}
	stmt, _ := db.Prepare(`INSERT INTO item_def(numeric_id, item_id, category, kind, brand, attrs_json) VALUES (?, ?, ?, ?, ?, ?)`)
	for rows.Next() {
		var nid, cat int
		var id, kind, brand, attrs string
		if rows.Scan(&nid, &id, &cat, &kind, &brand, &attrs) == nil {
			_, _ = stmt.Exec(nid, id, cat, kind, brand, attrs)
		}
	}
	stmt.Close()
	rows.Close()
	_ = sdb.Close()

	// Add synthetic test items: mid-tier reel (50G = 2500 pts), cheap set cheaper than components (1000s vs 10x 180s = 1800s -> must be >= 18).
	_, _ = db.Exec(`INSERT INTO item_def(numeric_id, item_id, category, kind, brand, attrs_json) VALUES
		(990001, 'test_mid_reel_50g', 6, 'test', 'test', '{"dlmaaeecbci": 10}'),
		(990002, 'test_underpriced_set', 55, 'test', 'test', '{"dlmaaeecbci": 1, "nbkhfhenbag": [{"cemjmlpafmc": "worm_01", "ljnnpokapig": 10}]}')`)
	_, _ = db.Exec(`INSERT INTO shop_item(store_id, item_id, silver, gold, stock) VALUES
		('test', 'test_mid_reel_50g', 0, 5000, 10),
		('test', 'test_underpriced_set', 500, 0, 10)`)

	// UID 7001: Lvl 5 beginner with 20000 points.
	// UID 7002: Lvl 35 endgame with 20000 points.
	_, _ = db.Exec(`INSERT INTO profile(uid, name, level) VALUES (7001, 'Lvl5Buyer', 5), (7002, 'Lvl35Buyer', 35)`)
	if err := ensurePointsSchema(db); err != nil {
		t.Fatalf("ensurePointsSchema: %v", err)
	}
	_, _ = db.Exec(`INSERT INTO launcher_points(uid, balance, updated_ts) VALUES (7001, 20000, 0), (7002, 20000, 0)`)
	_ = db.Close()

	mgr := &Manager{root: root, dbPath: tmp}
	prices := mgr.loadItemPointPricesWithDB(nil)
	dbRO, _ := openReadOnlyDB(tmp)
	pricesWithDB := mgr.loadItemPointPricesWithDB(dbRO)
	_ = dbRO.Close()

	// 2. Real static.sqlite3 price checks (no 300/350 caps, shop_item priority over item_price):
	// worm_01: shop_item silver=180 (1.80S) -> 2 pts
	if prices["worm_01"] != 2 {
		t.Fatalf("worm_01 expected 2 pts, got %d", prices["worm_01"])
	}
	// braid_40407: shop_item silver=39870 (398.70S) vs item_price silver=0, gold=373 -> must be 399 pts!
	if prices["braid_40407"] != 399 {
		t.Fatalf("braid_40407 expected 399 pts (shop_item silver priority), got %d", prices["braid_40407"])
	}
	// High-value reel conv_5712 (321.14 Gold) -> 16057 pts!
	if prices["conv_5712"] != 16057 {
		t.Fatalf("conv_5712 (321.14 Gold) expected 16057 pts, got %d", prices["conv_5712"])
	}
	// High-value boat motor ecl_omotor_150hp (349.53 Gold) -> 17477 pts!
	if prices["ecl_omotor_150hp"] != 17477 {
		t.Fatalf("ecl_omotor_150hp (349.53 Gold) expected 17477 pts, got %d", prices["ecl_omotor_150hp"])
	}
	// Expensive rod check: spin_10005_S70H (shop_item silver=31500 -> 315 pts) and high-end rods > 1000 pts.
	if prices["spin_10005_S70H"] != 315 {
		t.Fatalf("spin_10005_S70H expected 315 pts, got %d", prices["spin_10005_S70H"])
	}
	// Mid-tier reel: 50G -> 2500 pts.
	if pricesWithDB["test_mid_reel_50g"] != 2500 {
		t.Fatalf("test_mid_reel_50g expected 2500 pts, got %d", pricesWithDB["test_mid_reel_50g"])
	}
	// Set / box anti-exploit: 10x worm_01 (2 pts each = 20 pts) > direct 500s (5 pts) -> must be 20 pts!
	if pricesWithDB["test_underpriced_set"] < 20 {
		t.Fatalf("test_underpriced_set expected >= 20 pts (10x worm_01), got %d", pricesWithDB["test_underpriced_set"])
	}
	// Unpriced event item (ny_2023_quest_cup, category=72) must have category fallback > 0 (150 pts, not 45/60).
	if prices["ny_2023_quest_cup"] != 150 {
		t.Fatalf("ny_2023_quest_cup expected 150 pts event fallback, got %d", prices["ny_2023_quest_cup"])
	}

	// 3. Wallet items must be excluded from search AND blocked from RedeemShopItem.
	walletSearch, err := mgr.SearchPointShopItems("wallet", 20)
	if err != nil {
		t.Fatalf("SearchPointShopItems(wallet): %v", err)
	}
	for _, opt := range walletSearch {
		if strings.HasPrefix(opt.ItemID, "wallet_") {
			t.Fatalf("blocked wallet item %q appeared in search results", opt.ItemID)
		}
	}
	if _, _, err := mgr.RedeemShopItem(7002, "wallet_100", 1); err == nil {
		t.Fatal("expected wallet_100 purchase to be blocked")
	}

	// 4. Level gating: UID 7001 (Lvl 5) cannot buy conv_5712 (Lvl 34).
	if _, _, err := mgr.RedeemShopItem(7001, "conv_5712", 1); err == nil {
		t.Fatal("expected Lvl 5 buyer to be blocked from Lvl 34 reel conv_5712")
	}

	// 5. Quantity limit: reels/rods/expensive items reject qty > 1; consumables reject qty > 20.
	if _, _, err := mgr.RedeemShopItem(7002, "conv_5712", 2); err == nil {
		t.Fatal("expected qty=2 on reel conv_5712 to be rejected")
	}
	if _, _, err := mgr.RedeemShopItem(7001, "worm_01", 21); err == nil {
		t.Fatal("expected qty=21 on worm_01 to be rejected")
	}

	// 6. Insufficient points: UID 7002 has 20000; buying ecl_omotor_150hp (17477) then conv_5712 (16057) fails on 2nd.
	// Also test concurrent purchase on UID 7002: 4 goroutines try to buy conv_5712 (16057 pts out of 20000) -> exactly 1 succeeds!
	var wg sync.WaitGroup
	var mu sync.Mutex
	okBuy := 0
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, _, err := mgr.RedeemShopItem(7002, "conv_5712", 1); err == nil {
				mu.Lock()
				okBuy++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	if okBuy != 1 {
		t.Fatalf("expected exactly 1 concurrent conv_5712 purchase (16057 out of 20000 pts), got %d", okBuy)
	}

	// 7. UID isolation: UID 7002 balance is 20000 - 16057 = 3943; UID 7001 balance is still 20000.
	pts7002, _ := mgr.SyncAndGetPoints(7002)
	if pts7002.Balance != 20000-16057 {
		t.Fatalf("expected UID 7002 balance 3943, got %d", pts7002.Balance)
	}
	pts7001, _ := mgr.SyncAndGetPoints(7001)
	if pts7001.Balance != 20000 {
		t.Fatalf("expected UID 7001 balance untouched at 20000, got %d", pts7001.Balance)
	}
	// UID 7002 cannot buy another expensive reel (insufficient balance 3943 < 16057).
	if _, _, err := mgr.RedeemShopItem(7002, "conv_5712", 1); err == nil {
		t.Fatal("expected insufficient points error on second conv_5712 purchase")
	}
}

func TestArbeitspaket5PremiumExtensionPreservesExistingTime(t *testing.T) {
	tmp := filepath.Join(t.TempDir(), "user_ap5.sqlite3")
	db, err := openReadWriteDB(tmp)
	if err != nil {
		t.Fatalf("openReadWriteDB: %v", err)
	}
	defer db.Close()
	schema := `
	CREATE TABLE profile (
		uid INTEGER PRIMARY KEY, name TEXT, level INTEGER DEFAULT 1,
		xp INTEGER DEFAULT 0, silver REAL DEFAULT 0, gold REAL DEFAULT 0,
		membership INTEGER DEFAULT 0, membership_exp INTEGER DEFAULT 0, updated_ts REAL DEFAULT 0
	);
	CREATE TABLE catch_log (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		ts REAL, uid INTEGER, fish_key TEXT, grade INTEGER, weight_g INTEGER,
		length_m REAL DEFAULT 0, bait TEXT DEFAULT '', xp INTEGER DEFAULT 0,
		silver REAL DEFAULT 0, rig_type INTEGER DEFAULT 0, rod_power INTEGER DEFAULT 0,
		stand_x REAL DEFAULT 0, stand_z REAL DEFAULT 0,
		loc_level TEXT DEFAULT '', loc TEXT DEFAULT '', tackle_cat INTEGER DEFAULT 1
	);
	CREATE TABLE kv (
		k TEXT PRIMARY KEY,
		v TEXT NOT NULL
	);
	CREATE TABLE admin_queue (id INTEGER PRIMARY KEY AUTOINCREMENT, payload TEXT NOT NULL, created_ts REAL NOT NULL);`
	if _, err := db.Exec(schema); err != nil {
		t.Fatalf("create schema: %v", err)
	}
	now := time.Now().UTC()
	existingExp := now.Unix() + 10*86400 // 10 days remaining
	_, _ = db.Exec(`INSERT INTO profile(uid, name, level, membership, membership_exp) VALUES (8001, 'PremExt', 15, 1, ?)`, existingExp)
	if err := ensurePointsSchema(db); err != nil {
		t.Fatalf("ensurePointsSchema: %v", err)
	}
	_, _ = db.Exec(`INSERT INTO launcher_points(uid, balance, updated_ts) VALUES (8001, 6000, 0)`)
	_ = db.Close()

	root, _ := filepath.Abs(filepath.Join("..", ".."))
	mgr := &Manager{root: root, dbPath: tmp}

	// Concurrent RedeemShopBundle("premium_30d") when balance is 6000 (cost 3000 -> enough for 2, let's test 1x first and verify existingExp + 30d).
	if _, _, err := mgr.RedeemShopBundle(8001, "premium_30d"); err != nil {
		t.Fatalf("RedeemShopBundle(premium_30d): %v", err)
	}
	dbRO, _ := openReadOnlyDB(tmp)
	var memType, newExp int64
	_ = dbRO.QueryRow(`SELECT membership, membership_exp FROM profile WHERE uid=8001`).Scan(&memType, &newExp)
	_ = dbRO.Close()

	wantExp := existingExp + 30*86400
	if memType != 1 || newExp != wantExp {
		t.Fatalf("expected membership=1 and preserved extension exp=%d (10d+30d), got type=%d exp=%d", wantExp, memType, newExp)
	}
}

func TestSpotFinderCatchabilityAndRigCoverage(t *testing.T) {
	root, _ := filepath.Abs(filepath.Join("..", ".."))
	staticPath := filepath.Join(root, "server_data", "static.sqlite3")
	eng := NewSpotEngine(staticPath)

	// 1. Verify fishing_bait_rules.txt is parsed and enforces burbot NoSpoon & e_bream/bream NoLure.
	rules := loadFishingBaitRules(staticPath)
	if !rules["burbot"].NoSpoon {
		t.Fatalf("expected burbot rule NoSpoon=true, got %+v", rules["burbot"])
	}
	if !rules["e_bream"].NoLure || !rules["bream"].NoLure {
		t.Fatalf("expected e_bream & bream NoLure=true, got e_bream=%+v bream=%+v", rules["e_bream"], rules["bream"])
	}

	// 2. Verify loadBaitAndMethodEvidence loads real companion_bait_fish baits and respects rules.
	db, err := openReadOnlyDB(staticPath)
	if err != nil {
		t.Fatalf("open static.sqlite3: %v", err)
	}
	baitsMap, methodSupport := eng.loadBaitAndMethodEvidence(db)
	_ = db.Close()

	if len(baitsMap["bream"]) == 0 || len(baitsMap["burbot"]) == 0 || len(baitsMap["perch"]) == 0 {
		t.Fatalf("expected real baits from companion_bait_fish for bream/burbot/perch, got bream=%v burbot=%v perch=%v",
			baitsMap["bream"], baitsMap["burbot"], baitsMap["perch"])
	}
	for _, b := range baitsMap["burbot"] {
		if strings.Contains(strings.ToLower(b), "blinker") || strings.Contains(strings.ToLower(b), "spoon") || strings.Contains(strings.ToLower(b), "löffel") {
			t.Fatalf("burbot top baits must not include spoons/blinkers, got %v", baitsMap["burbot"])
		}
	}
	if methodSupport["e_bream"]["spin"] || methodSupport["e_bream"]["jig"] || methodSupport["e_bream"]["texas"] {
		t.Fatalf("e_bream (NoLure) must not support lure methods: %+v", methodSupport["e_bream"])
	}

	// 3. Verify all 18 waters in WaterSpots return real catchable spots and valid methods.
	now := time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC)
	seenMethods := map[string]bool{}
	for _, w := range AllWaters {
		resp, err := eng.WaterSpots(w.Loc, now)
		if err != nil {
			t.Fatalf("WaterSpots(%s): %v", w.NameDE, err)
		}
		if len(resp.Spots) == 0 {
			t.Fatalf("WaterSpots(%s) returned 0 spots", w.NameDE)
		}
		for _, sp := range resp.Spots {
			if len(sp.TopBaits) == 0 {
				t.Fatalf("%s / %s has no TopBaits", w.NameDE, sp.FishKey)
			}
			if len(sp.SuitableMethods) == 0 {
				t.Fatalf("%s / %s has no SuitableMethods", w.NameDE, sp.FishKey)
			}
			for _, m := range sp.SuitableMethods {
				seenMethods[m] = true
				if sp.FishKey == "e_bream" && (m == "spin" || m == "jig" || m == "texas" || m == "wacky" || m == "sbirolino") {
					t.Fatalf("%s / e_bream illegally marked suitable for lure method %q", w.NameDE, m)
				}
			}
		}
	}
	for _, req := range []string{"float", "whip", "bottom", "loop", "hair", "popup", "method", "maggot", "spin", "jig", "texas", "trolling", "marine"} {
		if !seenMethods[req] {
			t.Errorf("expected method %q to appear across the 18 waters, seen=%v", req, seenMethods)
		}
	}
}

func TestArbeitspaket9LauncherAndCharacterMgmt(t *testing.T) {
	tmp := filepath.Join(t.TempDir(), "user_ap9.sqlite3")
	db, err := openReadWriteDB(tmp)
	if err != nil {
		t.Fatalf("openReadWriteDB: %v", err)
	}
	defer db.Close()
	schema := `
	CREATE TABLE profile (
		uid INTEGER PRIMARY KEY, name TEXT, level INTEGER DEFAULT 1,
		xp INTEGER DEFAULT 0, silver REAL DEFAULT 0, gold REAL DEFAULT 0,
		membership INTEGER DEFAULT 0, membership_exp INTEGER DEFAULT 0, updated_ts REAL DEFAULT 0
	);
	CREATE TABLE happy_hour_state (
		uid INTEGER PRIMARY KEY, local_day TEXT NOT NULL DEFAULT '',
		used_millis INTEGER NOT NULL DEFAULT 0 CHECK(used_millis >= 0),
		bonus_millis INTEGER NOT NULL DEFAULT 0 CHECK(bonus_millis >= 0),
		last_tick INTEGER NOT NULL DEFAULT 0, session_key TEXT NOT NULL DEFAULT '',
		active INTEGER NOT NULL DEFAULT 0, started INTEGER NOT NULL DEFAULT 0
	);
	CREATE TABLE catch_log (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		ts REAL, uid INTEGER, fish_key TEXT, grade INTEGER, weight_g INTEGER,
		length_m REAL DEFAULT 0, bait TEXT DEFAULT '', xp INTEGER DEFAULT 0,
		silver REAL DEFAULT 0, rig_type INTEGER DEFAULT 0, rod_power INTEGER DEFAULT 0,
		stand_x REAL DEFAULT 0, stand_z REAL DEFAULT 0,
		loc_level TEXT DEFAULT '', loc TEXT DEFAULT '', tackle_cat INTEGER DEFAULT 1
	);
	CREATE TABLE player_skills (
		uid INTEGER NOT NULL,
		skill_id TEXT NOT NULL,
		points INTEGER NOT NULL DEFAULT 0,
		PRIMARY KEY (uid, skill_id)
	);
	CREATE TABLE kv (
		k TEXT PRIMARY KEY,
		v TEXT NOT NULL
	);
	CREATE TABLE admin_queue (id INTEGER PRIMARY KEY AUTOINCREMENT, payload TEXT NOT NULL, created_ts REAL NOT NULL);
	CREATE TABLE tunables (key TEXT PRIMARY KEY, value TEXT NOT NULL, updated_by TEXT NOT NULL DEFAULT '', updated_ts REAL NOT NULL DEFAULT 0);`
	if _, err := db.Exec(schema); err != nil {
		t.Fatalf("create schema: %v", err)
	}
	now := time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC)
	nowTs := float64(now.Unix())
	_, err = db.Exec(`INSERT INTO profile(uid, name, level, xp, silver, gold, membership, membership_exp) VALUES
		(9001, 'AlphaAngler', 12, 0, 100, 0, 0, 0),
		(9002, 'BetaAngler', 5, 0, 50, 0, 0, 0)`)
	if err != nil {
		t.Fatalf("insert profiles: %v", err)
	}
	_, err = db.Exec(`INSERT INTO catch_log(ts, uid, fish_key, grade, weight_g, loc_level, loc, tackle_cat) VALUES
		(?, 9001, 'roach', 1, 250, 'level_001_lake', '克马羚诺也湖', 1),
		(?, 9001, 'perch', 2, 1200, 'level_001_lake', '克马羚诺也湖', 2),
		(?, 9001, 'bream', 1, 1800, 'level_010_belaya', '白河', 3),
		(?, 9002, 'crucian', 1, 300, 'level_018_moskitnoe', '铜湖', 1)`,
		nowTs, nowTs, nowTs, nowTs)
	if err != nil {
		t.Fatalf("insert catch_log: %v", err)
	}
	if err := ensurePointsSchema(db); err != nil {
		t.Fatalf("ensurePointsSchema: %v", err)
	}
	_ = db.Close()

	root, _ := filepath.Abs(filepath.Join("..", ".."))
	mgr := &Manager{root: root, dbPath: tmp}
	spots := NewSpotEngine(tmp)

	// 1. CatchBook strict UID isolation
	c9001, err := spots.RecentCatchesForUID(30, 9001)
	if err != nil {
		t.Fatalf("RecentCatchesForUID(9001): %v", err)
	}
	c9002, err := spots.RecentCatchesForUID(30, 9002)
	if err != nil {
		t.Fatalf("RecentCatchesForUID(9002): %v", err)
	}
	if c9001.TotalCatches != 3 || c9002.TotalCatches != 1 {
		t.Fatalf("expected isolated catch counts 3 vs 1, got %d vs %d", c9001.TotalCatches, c9002.TotalCatches)
	}

	// 2. Daily & Weekly Quests isolation
	dq1, err := mgr.GetDailyQuests(9001, now)
	if err != nil || dq1.UID != 9001 || len(dq1.Quests) == 0 {
		t.Fatalf("GetDailyQuests(9001) failed: %+v err=%v", dq1, err)
	}
	dq2, err := mgr.GetDailyQuests(9002, now)
	if err != nil || dq2.UID != 9002 || len(dq2.Quests) == 0 {
		t.Fatalf("GetDailyQuests(9002) failed: %+v err=%v", dq2, err)
	}
	wq1, err := mgr.GetWeeklyQuests(9001, now)
	if err != nil || wq1.UID != 9001 {
		t.Fatalf("GetWeeklyQuests(9001) failed: %+v err=%v", wq1, err)
	}
	wq2, err := mgr.GetWeeklyQuests(9002, now)
	if err != nil || wq2.UID != 9002 {
		t.Fatalf("GetWeeklyQuests(9002) failed: %+v err=%v", wq2, err)
	}

	// 3. Login Bonus isolation
	lb1, _, err := mgr.ClaimLoginBonus(9001, now)
	if err != nil || lb1.DaysClaimed != 1 {
		t.Fatalf("ClaimLoginBonus(9001) failed: %+v err=%v", lb1, err)
	}
	lb2, err := mgr.GetLoginBonusState(9002, now)
	if err != nil || lb2.DaysClaimed != 0 || !lb2.CanClaimToday {
		t.Fatalf("expected UID 9002 login bonus untouched, got %+v err=%v", lb2, err)
	}

	// 4. Points & Wish-Item Shop isolation
	pts1Before, err := mgr.SyncAndGetPoints(9001)
	if err != nil {
		t.Fatalf("SyncAndGetPoints(9001): %v", err)
	}
	pts2Before, err := mgr.SyncAndGetPoints(9002)
	if err != nil {
		t.Fatalf("SyncAndGetPoints(9002): %v", err)
	}
	if _, err := mgr.AdminAdjustPoints(9001, 500, "AP9 Unauth Test"); err == nil {
		t.Fatal("expected AdminAdjustPoints without admin unlock to fail")
	}
	if _, err := mgr.UnlockAdminByCode(sandboxUnlockCode); err != nil {
		t.Fatalf("UnlockAdminByCode: %v", err)
	}
	if _, err := mgr.AdminAdjustPoints(9001, 500, "AP9 Isolation Test"); err != nil {
		t.Fatalf("AdminAdjustPoints(9001): %v", err)
	}
	pts1After, _ := mgr.SyncAndGetPoints(9001)
	pts2After, _ := mgr.SyncAndGetPoints(9002)
	if pts1After.Balance != pts1Before.Balance+500 {
		t.Fatalf("expected UID 9001 +500 pts, got %d -> %d", pts1Before.Balance, pts1After.Balance)
	}
	if pts2After.Balance != pts2Before.Balance {
		t.Fatalf("expected UID 9002 balance unchanged (%d), got %d", pts2Before.Balance, pts2After.Balance)
	}
	if _, _, err := mgr.RedeemShopBundle(9002, "happy_hour_1h"); err == nil {
		// If Beta has < bundle cost, ensure insufficient points error is returned; if Beta has enough, check isolation.
		pts2Check, _ := mgr.SyncAndGetPoints(9002)
		if pts2Check.Balance == pts2After.Balance {
			t.Fatalf("unexpected bundle redemption with unchanged balance")
		}
	}

	// 5. Skill Bonus isolation
	if err := mgr.SavePlayerSkillBonus(9001, 7); err != nil {
		t.Fatalf("SavePlayerSkillBonus(9001): %v", err)
	}
	b1, err := mgr.GetPlayerSkillBonus(9001)
	if err != nil || b1 != 7 {
		t.Fatalf("expected skill bonus 7 for 9001, got %d err=%v", b1, err)
	}
	b2, err := mgr.GetPlayerSkillBonus(9002)
	if err != nil || b2 != 0 {
		t.Fatalf("expected skill bonus 0 for 9002, got %d err=%v", b2, err)
	}

	// 6. UI Character Switch & Refresh consistency check in cmd/launcher/ui/index.html
	uiBytes, err := os.ReadFile(filepath.Join(root, "cmd", "launcher", "ui", "index.html"))
	if err != nil {
		t.Fatalf("read ui/index.html: %v", err)
	}
	ui := string(uiBytes)
	for _, needle := range []string{
		"function selectCharacterUID(",
		"e.target.id === 'globalCharSelect'",
		"if (Number(state.selectedUid) === Number(uid)) state.selectedUid = 0;",
		"loadQuests();",
		"loadPoints();",
		"loadCatches();",
	} {
		if !strings.Contains(ui, needle) {
			t.Errorf("ui/index.html missing expected character switch/refresh marker %q", needle)
		}
	}
}

func TestAP12SpotFinderMapAndMethodFilterParity(t *testing.T) {
	root, _ := filepath.Abs(filepath.Join("..", ".."))
	staticPath := filepath.Join(root, "server_data", "static.sqlite3")
	eng := NewSpotEngine(staticPath)
	now := time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC)

	methodSeen := map[string]int{}
	for _, w := range AllWaters {
		resp, err := eng.WaterSpots(w.Loc, now)
		if err != nil {
			t.Fatalf("WaterSpots(%s): %v", w.NameDE, err)
		}
		if len(resp.Spots) == 0 {
			t.Fatalf("WaterSpots(%s) returned 0 spots", w.NameDE)
		}
		for _, sp := range resp.Spots {
			if len(sp.SuitableMethods) == 0 {
				t.Fatalf("%s / %s has empty SuitableMethods", w.NameDE, sp.FishKey)
			}
			for _, m := range sp.SuitableMethods {
				methodSeen[m]++
			}
		}
	}
	for _, req := range []string{"whip", "float", "bottom", "spin", "jig", "texas", "trolling", "marine", "method", "hair"} {
		if methodSeen[req] == 0 {
			t.Errorf("expected method %q to have >= 1 suitable spot across 18 waters", req)
		}
	}

	uiBytes, err := os.ReadFile(filepath.Join(root, "cmd", "launcher", "ui", "index.html"))
	if err != nil {
		t.Fatalf("read ui/index.html: %v", err)
	}
	ui := string(uiBytes)
	if !strings.Contains(ui, "function spotMatchesFilter(s, methodFilter, query)") {
		t.Fatal("ui/index.html missing shared spotMatchesFilter helper")
	}
	if strings.Contains(ui, "s.method_code !== state.methodFilter") {
		t.Fatal("ui/index.html still contains broken s.method_code !== state.methodFilter map filter")
	}
	if strings.Count(ui, "spotMatchesFilter(s, state.methodFilter, q)") != 2 {
		t.Fatal("ui/index.html must use spotMatchesFilter in both renderFilteredWaterSpots and getFilteredSpotsForMap")
	}
}

func TestAP12F1CentralCharacterManagement(t *testing.T) {
	tmp := filepath.Join(t.TempDir(), "ap12_f1.db")

	db, err := openReadWriteDB(tmp)
	if err != nil {
		t.Fatalf("openReadWriteDB: %v", err)
	}
	defer db.Close()
	if _, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS gw_account (
			userid INTEGER PRIMARY KEY,
			username TEXT NOT NULL UNIQUE,
			password_sha1 TEXT NOT NULL,
			created_ts REAL,
			status TEXT,
			note TEXT,
			created_by TEXT,
			updated_ts REAL
		);
		CREATE TABLE IF NOT EXISTS profile (
			uid INTEGER PRIMARY KEY,
			name TEXT NOT NULL,
			level INTEGER NOT NULL DEFAULT 1,
			xp INTEGER NOT NULL DEFAULT 0,
			silver INTEGER NOT NULL DEFAULT 0,
			gold INTEGER NOT NULL DEFAULT 0,
			region TEXT,
			membership INTEGER NOT NULL DEFAULT 0,
			membership_exp INTEGER NOT NULL DEFAULT 0,
			stars INTEGER NOT NULL DEFAULT 0,
			created_ts REAL,
			updated_ts REAL,
			last_level_key TEXT
		);
		CREATE TABLE IF NOT EXISTS catch_log (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			ts REAL DEFAULT 0,
			uid INTEGER DEFAULT 0,
			loc_level TEXT DEFAULT '',
			loc TEXT DEFAULT '',
			fish_key TEXT DEFAULT '',
			weight_g INTEGER DEFAULT 0,
			grade INTEGER DEFAULT 1,
			tackle_cat INTEGER DEFAULT 0
		);
		CREATE TABLE IF NOT EXISTS skill (
			uid INTEGER,
			skill_id INTEGER,
			points REAL,
			PRIMARY KEY(uid, skill_id)
		);
		CREATE TABLE IF NOT EXISTS skill_node (
			uid INTEGER,
			node_id INTEGER,
			level INTEGER,
			PRIMARY KEY(uid, node_id)
		);
		CREATE TABLE IF NOT EXISTS tunables (
			key TEXT PRIMARY KEY,
			value TEXT NOT NULL,
			updated_by TEXT NOT NULL DEFAULT '',
			updated_ts REAL NOT NULL DEFAULT 0
		);
		CREATE TABLE IF NOT EXISTS admin_queue (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			payload TEXT NOT NULL,
			created_ts REAL NOT NULL
		);
		INSERT INTO gw_account(userid, username, password_sha1, created_ts, status) VALUES (1001001, 'main_acc', 'x', 1700000000, 'active');
		INSERT INTO profile(uid, name, level, silver, created_ts) VALUES (1001001, 'MainAngler', 5, 10000, 1700000000);
		INSERT INTO profile(uid, name, level, silver, created_ts) VALUES (1001009, 'player', 12, 53362, 1700000100);
	`); err != nil {
		db.Close()
		t.Fatalf("seed profiles: %v", err)
	}
	db.Close()

	mgr := &Manager{dbPath: tmp}
	chars, err := mgr.ListCharacters()
	if err != nil {
		t.Fatalf("ListCharacters: %v", err)
	}
	var found1001, found1009 *CharacterAccount
	for i := range chars {
		if chars[i].UID == 1001001 {
			found1001 = &chars[i]
		}
		if chars[i].UID == 1001009 {
			found1009 = &chars[i]
		}
	}
	if found1001 == nil || !found1001.HasLogin {
		t.Fatalf("expected uid 1001001 with HasLogin=true, got %+v", found1001)
	}
	if found1009 == nil || found1009.Nickname != "player" || found1009.Level != 12 || found1009.HasLogin {
		t.Fatalf("expected uid 1001009 ('player', Lvl 12, HasLogin=false), got %+v", found1009)
	}

	now := time.Now()
	// Verify zero/unknown UIDs are strictly rejected (no fallback to 1001001 or LIMIT 1)
	if _, err := mgr.SyncAndGetPoints(0); err == nil {
		t.Fatal("SyncAndGetPoints(0) must return error")
	}
	if _, err := mgr.SyncAndGetPoints(9999999); err == nil {
		t.Fatal("SyncAndGetPoints(9999999) must return error")
	}
	if _, err := mgr.GetWeeklyQuests(0, now); err == nil {
		t.Fatal("GetWeeklyQuests(0) must return error")
	}
	if _, err := mgr.GetDailyQuests(0, now); err == nil {
		t.Fatal("GetDailyQuests(0) must return error")
	}
	if _, err := mgr.GetLoginBonusState(0, now); err == nil {
		t.Fatal("GetLoginBonusState(0) must return error")
	}
	if _, err := mgr.UnlockSpotFinderPass(0, now); err == nil {
		t.Fatal("UnlockSpotFinderPass(0) must return error")
	}
	if _, _, err := mgr.RedeemShopBundle(0, "gold_bait_10"); err == nil {
		t.Fatal("RedeemShopBundle(0) must return error")
	}
	if _, _, err := mgr.RedeemShopItem(0, "worm_01", 1); err == nil {
		t.Fatal("RedeemShopItem(0) must return error")
	}
	if ok, _ := mgr.HasSpotFinderPass(0, now); ok {
		t.Fatal("HasSpotFinderPass(0) must be false")
	}

	// Verify mutations target UID 1001009 exclusively
	mgr.setAdminUnlocked(true)
	if _, err := mgr.AdminAdjustPoints(1001009, 250, "ap12_f1_test"); err != nil {
		t.Fatalf("AdminAdjustPoints(1001009): %v", err)
	}
	pts1009, err := mgr.SyncAndGetPoints(1001009)
	if err != nil || pts1009.UID != 1001009 || pts1009.Balance != 270 {
		t.Fatalf("unexpected points for 1001009: %+v err=%v", pts1009, err)
	}
	pts1001, err := mgr.SyncAndGetPoints(1001001)
	if err != nil || pts1001.UID != 1001001 || pts1001.Balance != 20 {
		t.Fatalf("uid 1001001 must remain untouched (only 20 welcome pts), got %+v err=%v", pts1001, err)
	}

	// Verify central UI UID source
	uiBytes, err := os.ReadFile(filepath.Join("ui", "index.html"))
	if err != nil {
		t.Fatalf("read ui/index.html: %v", err)
	}
	ui := string(uiBytes)
	for _, want := range []string{
		"function getActiveUID()",
		"function requireActiveUID(actionLabel)",
		"return getActiveUID();",
		"UID ${a.uid}",
		"[Nur Profil]",
	} {
		if !strings.Contains(ui, want) {
			t.Errorf("ui/index.html missing %q", want)
		}
	}
}

func TestAP12F3SpecializationQuestPools(t *testing.T) {
	tmp := filepath.Join(t.TempDir(), "ap12_f3.db")
	db, err := openReadWriteDB(tmp)
	if err != nil {
		t.Fatalf("openReadWriteDB: %v", err)
	}
	defer db.Close()
	if _, err := db.Exec(`
		CREATE TABLE profile (uid INTEGER PRIMARY KEY, name TEXT, level INTEGER, xp INTEGER DEFAULT 0, silver INTEGER DEFAULT 0, gold INTEGER DEFAULT 0, membership INTEGER DEFAULT 0, membership_exp INTEGER DEFAULT 0, updated_ts REAL DEFAULT 0);
		CREATE TABLE kv (k TEXT PRIMARY KEY, v TEXT NOT NULL);
		CREATE TABLE skill (uid INTEGER, skill_id INTEGER, points REAL, PRIMARY KEY(uid, skill_id));
		CREATE TABLE skill_node (uid INTEGER, node_id INTEGER, level INTEGER, PRIMARY KEY(uid, node_id));
		CREATE TABLE catch_log (id INTEGER PRIMARY KEY AUTOINCREMENT, ts REAL DEFAULT 0, uid INTEGER DEFAULT 0, loc_level TEXT DEFAULT '', loc TEXT DEFAULT '', fish_key TEXT DEFAULT '', weight_g INTEGER DEFAULT 0, grade INTEGER DEFAULT 1, tackle_cat INTEGER DEFAULT 0);
		CREATE TABLE tunables (key TEXT PRIMARY KEY, value TEXT NOT NULL, updated_by TEXT NOT NULL DEFAULT '', updated_ts REAL NOT NULL DEFAULT 0);
		CREATE TABLE admin_queue (id INTEGER PRIMARY KEY AUTOINCREMENT, payload TEXT NOT NULL, created_ts REAL NOT NULL);
		INSERT INTO profile(uid, name, level) VALUES
			(3001, 'FloatKV', 12),
			(3002, 'FloatSkillInferred', 12),
			(3003, 'BottomKV', 12),
			(3004, 'SpinKV', 12),
			(3005, 'AllroundKV', 12);
		INSERT INTO kv(k, v) VALUES
			('angler_type:3001', 'float'),
			('angler_type:3003', 'bottom'),
			('angler_type:3004', 'spin'),
			('angler_type:3005', 'allrounder');
		INSERT INTO skill(uid, skill_id, points) VALUES
			(3001, 1, 16.0),
			(3002, 1, 16.0),
			(3003, 3, 16.0),
			(3004, 2, 16.0);
	`); err != nil {
		db.Close()
		t.Fatalf("seed db: %v", err)
	}
	now := time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC)

	// 1. Float specialists (both explicit KV and skill-inferred like UID 1001009) must NEVER receive bottom/spin methods or zander/burbot.
	for _, uid := range []int64{3001, 3002} {
		for i := 0; i < 30; i++ {
			dq := generateDailyQuests(db, uid, "Float", 12, "2026-12-30", nil, now)
			for _, q := range dq.Quests {
				for _, obj := range q.Objectives {
					if obj.TackleCat == 2 || obj.TackleCat == 3 {
						t.Fatalf("float uid=%d got forbidden daily tackle_cat=%d (%s)", uid, obj.TackleCat, q.TemplateKey)
					}
				}
			}
			wq := generateWeeklyQuestSeriesWithDB(db, uid, "2026-W53", 1, 12, nil, now)
			for _, st := range wq.Stages {
				if st.TemplateKey == "s3_heavy_carp" || st.TemplateKey == "s3_predator_pro" {
					t.Fatalf("float uid=%d got forbidden weekly stage %s", uid, st.TemplateKey)
				}
				for _, obj := range st.Objectives {
					if obj.TackleCat == 2 || obj.TackleCat == 3 {
						t.Fatalf("float uid=%d got forbidden weekly tackle_cat=%d (%s)", uid, obj.TackleCat, st.TemplateKey)
					}
					for _, fk := range obj.FishKeys {
						if (fk == "e.pikeperch" || fk == "burbot") && st.Stage == 2 {
							t.Fatalf("float uid=%d L12 got zander/burbot in stage 2 (%s)", uid, st.TemplateKey)
						}
					}
				}
			}
		}
	}

	// 2. Bottom specialist must NEVER receive float/spin tackle_cat.
	for i := 0; i < 30; i++ {
		dq := generateDailyQuests(db, 3003, "Bottom", 12, "2026-12-30", nil, now)
		for _, q := range dq.Quests {
			for _, obj := range q.Objectives {
				if obj.TackleCat == 1 || obj.TackleCat == 2 {
					t.Fatalf("bottom got forbidden daily tackle_cat=%d (%s)", obj.TackleCat, q.TemplateKey)
				}
			}
		}
		wq := generateWeeklyQuestSeriesWithDB(db, 3003, "2026-W53", 1, 12, nil, now)
		for _, st := range wq.Stages {
			for _, obj := range st.Objectives {
				if obj.TackleCat == 1 || obj.TackleCat == 2 {
					t.Fatalf("bottom got forbidden weekly tackle_cat=%d (%s)", obj.TackleCat, st.TemplateKey)
				}
			}
		}
	}

	// 3. Spin specialist must NEVER receive float/bottom tackle_cat.
	for i := 0; i < 30; i++ {
		dq := generateDailyQuests(db, 3004, "Spin", 12, "2026-12-30", nil, now)
		for _, q := range dq.Quests {
			for _, obj := range q.Objectives {
				if obj.TackleCat == 1 || obj.TackleCat == 3 {
					t.Fatalf("spin got forbidden daily tackle_cat=%d (%s)", obj.TackleCat, q.TemplateKey)
				}
			}
		}
		wq := generateWeeklyQuestSeriesWithDB(db, 3004, "2026-W53", 1, 12, nil, now)
		for _, st := range wq.Stages {
			if st.TemplateKey == "s3_heavy_carp" || st.TemplateKey == "s3_night_shift" {
				t.Fatalf("spin got forbidden weekly stage %s", st.TemplateKey)
			}
			for _, obj := range st.Objectives {
				if obj.TackleCat == 1 || obj.TackleCat == 3 {
					t.Fatalf("spin got forbidden weekly tackle_cat=%d (%s)", obj.TackleCat, st.TemplateKey)
				}
			}
		}
	}
	_ = db.Close()
}

func TestAP12F4SpotFinderMoskitoseeReferenceAndAll18Waters(t *testing.T) {
	dbPath := testDBPath(t)
	eng := NewSpotEngine(dbPath)
	now := time.Now()

	// 1. Verify Moskitosee real-session reference (c.roach & s.bream whip/float spots)
	mosRes, err := eng.WaterSpots("克马羚诺也湖", now)
	if err != nil {
		t.Fatalf("WaterSpots(Moskitosee): %v", err)
	}
	var roachOK, sbreamOK bool
	for _, sp := range mosRes.Spots {
		hasWhip, hasFloat := false, false
		for _, m := range sp.SuitableMethods {
			if m == "whip" {
				hasWhip = true
			}
			if m == "float" {
				hasFloat = true
			}
		}
		if sp.FishKey == "c.roach" && hasWhip && hasFloat && sp.DepthM > 0 && len(sp.TopBaits) > 0 {
			roachOK = true
		}
		if sp.FishKey == "s.bream" && hasWhip && hasFloat && sp.DepthM > 0 && len(sp.TopBaits) > 0 {
			sbreamOK = true
		}
	}
	if !roachOK || !sbreamOK {
		t.Fatalf("Moskitosee reference regression: roachOK=%v sbreamOK=%v (spots=%d)", roachOK, sbreamOK, len(mosRes.Spots))
	}

	// 2. Verify all 18 waters return active spots, valid methods, coordinates, and map data
	if len(AllWaters) != 18 {
		t.Fatalf("expected 18 waters, got %d", len(AllWaters))
	}
	for _, w := range AllWaters {
		res, err := eng.WaterSpots(w.Loc, now)
		if err != nil {
			t.Fatalf("WaterSpots(%s): %v", w.NameDE, err)
		}
		if len(res.Spots) == 0 {
			t.Errorf("water %s (%s) has 0 active spots", w.NameDE, w.Loc)
			continue
		}
		for _, sp := range res.Spots {
			if len(sp.SuitableMethods) == 0 {
				t.Errorf("%s spot %s (%s) has empty SuitableMethods", w.NameDE, sp.FishKey, sp.TargetHUD)
			}
			if sp.StandHUD == "" || sp.TargetHUD == "" {
				t.Errorf("%s spot %s missing HUD coords", w.NameDE, sp.FishKey)
			}
			if sp.FishDE == "" || sp.FishKey == "" {
				t.Errorf("%s spot missing FishDE/FishKey", w.NameDE)
			}
		}
		if _, err := eng.LoadWaterMap(w.Loc); err != nil {
			t.Errorf("LoadWaterMap(%s): %v", w.NameDE, err)
		}
	}
}

func TestAP13UXAndAll18WatersMapMarkersAndNorthSeaUnits(t *testing.T) {
	// 1. Verify AP13 UX consolidation in ui/index.html
	uiBytes, err := os.ReadFile(filepath.Join("ui", "index.html"))
	if err != nil {
		t.Fatalf("read ui/index.html: %v", err)
	}
	ui := string(uiBytes)
	for _, want := range []string{
		`id="brandActiveCharMeta"`,
		`id="globalCharSelect"`,
		`id="btnCharSaveAll"`,
		`function updateBrandActiveCharUI()`,
	} {
		if !strings.Contains(ui, want) {
			t.Errorf("ui/index.html missing AP13 element %q", want)
		}
	}
	for _, forbidden := range []string{
		`id="questCharSelect"`,
		`id="charTabPlayer"`,
		`id="selPlayer"`,
		`id="btnSavePlayer"`,
		`id="btnCharSaveSkills"`,
		`id="btnCharSaveProfile"`,
	} {
		if strings.Contains(ui, forbidden) {
			t.Errorf("ui/index.html still contains redundant AP13-removed element %q", forbidden)
		}
	}

	// 2. Verify North Sea units (no coordinate + " m" mixing like "439:473 m") and all 18 waters' map bounds
	dbPath := testDBPath(t)
	eng := NewSpotEngine(dbPath)
	now := time.Now()

	nsRes, err := eng.WaterSpots("挪威海", now)
	if err != nil {
		t.Fatalf("WaterSpots(Nordmeer): %v", err)
	}
	for _, sp := range nsRes.Spots {
		if strings.Contains(sp.StandHUD, ":") && strings.Contains(sp.StandHUD, " m") {
			t.Errorf("Nordmeer coordinate StandHUD wrongly has ' m' unit: %q", sp.StandHUD)
		}
		if strings.Contains(sp.TargetHUD, ":") && strings.Contains(sp.TargetHUD, " m") {
			t.Errorf("Nordmeer coordinate TargetHUD wrongly has ' m' unit: %q", sp.TargetHUD)
		}
	}

	for _, w := range AllWaters {
		res, err := eng.WaterSpots(w.Loc, now)
		if err != nil {
			t.Fatalf("WaterSpots(%s): %v", w.NameDE, err)
		}
		if w.IsMarine {
			continue
		}
		mData, err := eng.LoadWaterMap(w.Loc)
		if err != nil {
			t.Fatalf("LoadWaterMap(%s): %v", w.NameDE, err)
		}
		if len(mData.Cells) == 0 {
			t.Errorf("%s has 0 water_mask cells", w.NameDE)
			continue
		}
		minX := float64(mData.MinGX)*mData.CellM - mData.CellM*4
		maxX := float64(mData.MaxGX+1)*mData.CellM + mData.CellM*4
		minZ := float64(mData.MinGZ)*mData.CellM - mData.CellM*4
		maxZ := float64(mData.MaxGZ+1)*mData.CellM + mData.CellM*4
		for _, sp := range res.Spots {
			if sp.TargetX < minX || sp.TargetX > maxX || sp.TargetZ < minZ || sp.TargetZ > maxZ {
				t.Errorf("%s spot %s target (%.1f, %.1f) outside map bounds [%.1f..%.1f, %.1f..%.1f]",
					w.NameDE, sp.FishKey, sp.TargetX, sp.TargetZ, minX, maxX, minZ, maxZ)
			}
		}
	}
}

func TestGermanItemSearchAndEventBadges(t *testing.T) {
	dbPath := testDBPath(t)
	mgr := &Manager{dbPath: dbPath}

	// 1. "Alpha" -> Sputnik Alfa 1000..8000 (spin_5191..spin_5195)
	alfaRes, err := mgr.SearchItems("Alpha", 60)
	if err != nil {
		t.Fatalf("SearchItems(Alpha): %v", err)
	}
	foundAlfa := map[string]bool{}
	for _, it := range alfaRes {
		foundAlfa[it.ItemID] = true
	}
	for _, want := range []string{"spin_5191", "spin_5192", "spin_5193", "spin_5194", "spin_5195"} {
		if !foundAlfa[want] {
			t.Errorf("SearchItems(Alpha) missing %s (got %d results)", want, len(alfaRes))
		}
	}

	// 2. "V-Lara" -> Velara 1000, 3000, 6000, 8000 (spin_6024..spin_6027)
	velRes, err := mgr.SearchItems("V-Lara", 60)
	if err != nil {
		t.Fatalf("SearchItems(V-Lara): %v", err)
	}
	foundVel := map[string]bool{}
	for _, it := range velRes {
		foundVel[it.ItemID] = true
	}
	for _, want := range []string{"spin_6024", "spin_6025", "spin_6026", "spin_6027"} {
		if !foundVel[want] {
			t.Errorf("SearchItems(V-Lara) missing %s (got %d results)", want, len(velRes))
		}
	}

	// 3. "Stippruten" -> telescopic rods with CategoryTag == "Stipprute"
	stipRes, err := mgr.SearchItems("Stippruten", 60)
	if err != nil {
		t.Fatalf("SearchItems(Stippruten): %v", err)
	}
	if len(stipRes) == 0 || stipRes[0].CategoryTag != "Stipprute" {
		t.Fatalf("SearchItems(Stippruten) expected Stipprute results, got %d", len(stipRes))
	}

	// 4. "Sets" -> category 55 gift sets
	setRes, err := mgr.SearchItems("Sets", 60)
	if err != nil {
		t.Fatalf("SearchItems(Sets): %v", err)
	}
	if len(setRes) == 0 || !strings.HasPrefix(setRes[0].CategoryTag, "Set") {
		t.Fatalf("SearchItems(Sets) expected Set results, got %d", len(setRes))
	}

	// 5. Event badges (Weihnachtsmarktstand / Weihnachten & Neujahr / Event 6-9 Jahre)
	for _, evQ := range []string{"X-Mas", "Weihnachtsmarkt", "Weihnachtsmarktstand", "Event", "Weihnachten", "Neujahr", "Geburtstag", "6 Jahre", "7 Jahre", "8 Jahre", "9 Jahre"} {
		evRes, err := mgr.SearchItems(evQ, 200)
		if err != nil {
			t.Fatalf("SearchItems(%s): %v", evQ, err)
		}
		if len(evRes) == 0 || evRes[0].EventTag == "" {
			t.Errorf("SearchItems(%s) expected results with EventTag, got %d", evQ, len(evRes))
		}
	}
	checkEventTag := func(q, id, wantTag string) {
		res, err := mgr.SearchItems(q, 50)
		if err != nil {
			t.Fatalf("SearchItems(%s): %v", q, err)
		}
		for _, it := range res {
			if it.ItemID == id {
				if it.EventTag != wantTag {
					t.Errorf("item %s EventTag = %q, want %q", id, it.EventTag, wantTag)
				}
				return
			}
		}
		t.Errorf("item %s not found in SearchItems(%s)", id, q)
	}
	checkEventTag("pomor_rod_4o", "pomor_rod_4o", "Weihnachtsmarktstand")
	checkEventTag("christmas_dish", "christmas_dish", "Weihnachtsmarktstand")
	checkEventTag("pom_mono_box", "pom_mono_box", "Event 7 Jahre")
	checkEventTag("pom_mono_box_8", "pom_mono_box_8", "Event 8 Jahre")
	checkEventTag("pom_mono_box_g", "pom_mono_box_g", "Event 9 Jahre")
	checkEventTag("spin_6007", "spin_6007", "Event 7 Jahre")
	checkEventTag("cast_10148_CF77XH_NY26", "cast_10148_CF77XH_NY26", "Event Weihnachten / Neujahr")
	checkEventTag("worm_01", "worm_01", "")
}
