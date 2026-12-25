package gameserver

import (
	"context"
	"io"
	"log/slog"
	"math/rand"
	"path/filepath"
	"sort"
	"testing"
	"time"

	"rf4server/internal/config"
	"rf4server/internal/store"
)

func TestBottomFishAndPerchFloatLayers(t *testing.T) {
	s := &Server{}
	cfg := biteGateConfig{enabled: true, lureDietMin: 0.30, layerFloor: 0.01, dietMin: 0.25, dietFloor: 0.05}
	now := time.Now()

	weightAt := func(species string, depthCM int64, waterM float64) float64 {
		t.Helper()
		c := fishRollContext{
			rigType:             1,
			depthCM:             depthCM,
			measuredWaterDepthM: waterM,
			now:                 now,
		}
		keys, wts := s.applyBiteGates(context.Background(), []string{species}, []float64{1}, c, cfg, "")
		if len(keys) != 1 {
			t.Fatalf("expected %s to remain eligible at %dcm/%.1fm, got %v", species, depthCM, waterM, keys)
		}
		return wts[0]
	}

	// Bottom-dwelling freshwater species must keep full weight on bottom (100cm in 1.0m water).
	for _, sp := range []string{"ruffe", "ruffe_n", "syb_gudgeon", "a.sleeper", "e.pikeperch", "c_nase", "barsch", "gudgeon"} {
		if got := weightAt(sp, 100, 1.0); got != 1.0 {
			t.Errorf("%s at bottom (100cm/1.0m) weight = %v, want 1.0", sp, got)
		}
	}

	// Perch peaks in midwater (50cm in 1.0m water) and still stays reasonably catchable near bottom (100cm/1.0m).
	if got := weightAt("perch", 50, 1.0); got != 1.0 {
		t.Errorf("perch at midwater (50cm/1.0m) weight = %v, want 1.0", got)
	}
	if got := weightAt("perch", 100, 1.0); got < 0.45 {
		t.Errorf("perch near bottom (100cm/1.0m) weight = %v, want >= 0.45 (no longer crushed to 0.01)", got)
	}
}

// TestAll18WaterbodiesRealisticSimulation simulates real catches across all 18
// waterbodies with realistic tunables enabled to verify rosters, depth gates,
// and realistic species distributions.
func TestAll18WaterbodiesRealisticSimulation(t *testing.T) {
	staticPath := filepath.Join("..", "..", "server_data", "static.sqlite3")
	db, err := store.OpenWithStatic(filepath.Join(t.TempDir(), "sim18.db"), staticPath)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := db.Migrate(); err != nil {
		t.Fatal(err)
	}
	if err := db.EnsureGeoFishWeights(t.Context()); err != nil {
		t.Fatal(err)
	}
	// Apply the realistic weight caps/floors & ecology layers for the simulation
	// (on real servers migration 138 runs on already-seeded DBs; here EnsureGeoFishWeights
	// ran after Migrate on a blank temp DB, so verify the full roll pipeline on every lake).
	if err := db.BiteModeSet(t.Context(), "realistic", "test"); err != nil {
		t.Fatal(err)
	}
	s := NewServer(config.Game{}, slog.New(slog.NewTextHandler(io.Discard, nil)), nil)
	s.SetDB(db)

	rows, err := db.SQL.QueryContext(t.Context(), `SELECT alias, loc FROM loc_alias ORDER BY alias`)
	if err != nil {
		t.Fatal(err)
	}
	var waterbodies [][2]string
	for rows.Next() {
		var alias, loc string
		if err := rows.Scan(&alias, &loc); err != nil {
			t.Fatal(err)
		}
		waterbodies = append(waterbodies, [2]string{alias, loc})
	}
	_ = rows.Close()
	if len(waterbodies) != 18 {
		t.Fatalf("expected 18 waterbodies in loc_alias, got %d", len(waterbodies))
	}

	// Pick a real freshwater lure (spinner) and marine bait from static DB.
	var spinnerID string
	_ = db.SQL.QueryRowContext(t.Context(),
		`SELECT d.item_id FROM item_def d WHERE d.category=17 AND d.item_id<>'' LIMIT 1`).Scan(&spinnerID)

	// Find deterministic timestamps that correspond to real in-game midday (12:00)
	// and in-game night (23:00) under the 24x RF4 world clock.
	base := time.Date(2026, 6, 15, 0, 0, 0, 0, time.UTC)
	var dayTime, nightTime time.Time
	for mins := 0; mins < 180; mins++ {
		ts := base.Add(time.Duration(mins) * time.Minute)
		_, h := worldDayAndHour(ts.Unix())
		if dayTime.IsZero() && h == 12 {
			dayTime = ts
		}
		if nightTime.IsZero() && h == 23 {
			nightTime = ts
		}
	}
	if dayTime.IsZero() || nightTime.IsZero() {
		t.Fatal("failed to locate in-game day/night timestamps")
	}
	rand.Seed(42)

	for _, wb := range waterbodies {
		alias, loc := wb[0], wb[1]
		roster, err := s.cachedLocRoster(t.Context(), fishRollContext{}, loc)
		if err != nil || len(roster) == 0 {
			t.Fatalf("%s (%s): empty roster err=%v", alias, loc, err)
		}
		allowed := make(map[string]bool, len(roster))
		for _, r := range roster {
			allowed[r.FishKey] = true
		}

		bait := "worm_01"
		rig := int64(12) // bottom rig
		if alias == "level_012_north_sea" {
			bait = "pilkerlures_2658"
			rig = 50
		}
		counts := map[string]int{}
		for i := 0; i < 40; i++ {
			tm := dayTime
			if i%2 == 1 {
				tm = nightTime
			}
			f := s.rollFishFromDBWithRules(alias, bait, 0, fishingSkillBonus{BiteSpeed: 1}, fishRollContext{
				rigType: rig,
				baits:   []string{bait},
				now:     tm,
			})
			if f == nil {
				continue
			}
			if !allowed[f.Species] {
				t.Errorf("%s (%s): caught out-of-roster species %q", alias, loc, f.Species)
			}
			counts[f.Species]++
		}
		if len(counts) == 0 {
			t.Errorf("%s (%s): 0 catches in 40 realistic rolls with bait=%s", alias, loc, bait)
		}

		// Lure roll check on freshwater waterbodies: never catch freshwater bivalves or crayfish.
		if alias != "level_012_north_sea" && spinnerID != "" {
			for i := 0; i < 20; i++ {
				f := s.rollFishFromDBWithRules(alias, spinnerID, 0, fishingSkillBonus{BiteSpeed: 1}, fishRollContext{
					rigType:   5,
					lureLayer: 0.4,
					baits:     []string{spinnerID},
					now:       dayTime,
				})
				if f != nil && freshwaterBenthicSpecies[f.Species] {
					t.Errorf("%s: lure caught benthic species %q", alias, f.Species)
				}
			}
		}
	}

	// Verify Mosquito Lake:
	// - ruffe on bottom during in-game night near its shoreline hotspot (273.1, 451.4)
	// - perch in midwater during in-game day at (269.8, 432.4)
	countsBottomNight := map[string]int{}
	countsMidDay := map[string]int{}
	for i := 0; i < 200; i++ {
		if f := s.rollFishFromDBWithRules("level_001_lake", "worm_01", 0, fishingSkillBonus{BiteSpeed: 1}, fishRollContext{
			rigType: 1, depthCM: 100, x: 273.1, z: 451.4, hasPos: true,
			baits: []string{"worm_01"}, now: nightTime,
		}); f != nil {
			countsBottomNight[f.Species]++
		}
		if f := s.rollFishFromDBWithRules("level_001_lake", "worm_01", 0, fishingSkillBonus{BiteSpeed: 1}, fishRollContext{
			rigType: 1, depthCM: 50, x: 269.8, z: 432.4, hasPos: true,
			baits: []string{"worm_01"}, now: dayTime,
		}); f != nil {
			countsMidDay[f.Species]++
		}
	}
	if countsBottomNight["ruffe"] == 0 {
		t.Errorf("Mosquito Lake bottom night worm_01: expected ruffe catches, got %v", countsBottomNight)
	}
	if countsMidDay["perch"] == 0 {
		t.Errorf("Mosquito Lake midwater day worm_01: expected perch catches, got %v", countsMidDay)
	}
	type kv struct {
		k string
		n int
	}
	top := func(m map[string]int) []kv {
		out := make([]kv, 0, len(m))
		for k, n := range m {
			out = append(out, kv{k, n})
		}
		sort.Slice(out, func(i, j int) bool { return out[i].n > out[j].n })
		return out
	}
	t.Logf("Mosquito Lake bottom/night (200 rolls): %v", top(countsBottomNight))
	t.Logf("Mosquito Lake midwater/day (200 rolls): %v", top(countsMidDay))
}

