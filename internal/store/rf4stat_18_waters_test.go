package store

import (
	"context"
	"encoding/json"
	"testing"
)

func TestRF4Stat18WatersSpotsAndMarineMigration(t *testing.T) {
	full := openMigratedTestDB(t)
	assertCount(t, full, "SELECT COUNT(*) FROM schema_migrations WHERE version=148", 1)

	// 1. Verify European North Sea (挪威海) value-tier weight calibration on fresh migrated DB.
	wantMarine := map[string]float64{
		"m_scorpius":     30,
		"piksha":         29,
		"makrel":         28,
		"atl_cod":        26,
		"turbot":         18,
		"halibut_w":      15,
		"halibut_b":      10,
		"mytilus_ed":     6,
		"somniosus_m":    5,
		"b_scabbardfish": 3,
		"himant_g":       2,
	}
	for fk, want := range wantMarine {
		var got float64
		if err := full.SQL.QueryRow(
			`SELECT weight FROM fish_paint WHERE loc='挪威海' AND fish_key=?`, fk,
		).Scan(&got); err != nil {
			t.Fatalf("query marine %s: %v", fk, err)
		}
		if got != want {
			t.Fatalf("挪威海/%s fish_paint weight = %v, want %v", fk, got, want)
		}
	}

	// 2. Verify Kuori vendace spots contain verified RF4-Stat deep spots and no western reed-bay spot (wx < -80).
	var vendaceJSON string
	if err := full.SQL.QueryRow(
		`SELECT zone_fixed_points_json FROM fish_paint WHERE loc='廓里湖' AND fish_key='vendace'`,
	).Scan(&vendaceJSON); err != nil {
		t.Fatalf("query Kuori vendace: %v", err)
	}
	var pts []struct {
		X      float64 `json:"x"`
		Z      float64 `json:"z"`
		Source string  `json:"source"`
	}
	if err := json.Unmarshal([]byte(vendaceJSON), &pts); err != nil {
		t.Fatalf("unmarshal Kuori vendace spots: %v", err)
	}
	if len(pts) < 4 {
		t.Fatalf("Kuori vendace spot count = %d, want >= 4", len(pts))
	}
	hasRF4Stat := false
	for _, p := range pts {
		if p.X < -80 {
			t.Fatalf("Kuori vendace still has shallow western-bay spot at x=%v, z=%v", p.X, p.Z)
		}
		if p.Source == "rf4stat_148" {
			hasRF4Stat = true
		}
	}
	if !hasRF4Stat {
		t.Fatalf("Kuori vendace missing rf4stat_148 spots: %s", vendaceJSON)
	}

	// 3. Rollback safety and idempotency from v147 -> v148.
	db := openCatchHistoryDBAtVersion(t, 147)
	mustExec(t, db, `
		INSERT OR REPLACE INTO fish_paint(loc,fish_key,mode,weight,enabled,updated_by) VALUES
			('挪威海','halibut_w','area',31,1,'fish_config_all_geo_20261217'),
			('挪威海','turbot','area',35,1,'fish_config_all_geo_20261217'),
			('挪威海','himant_g','area',4,1,'fish_config_all_geo_20261217');
		CREATE TRIGGER reject_148 BEFORE INSERT ON schema_migrations
		WHEN NEW.version=148 BEGIN SELECT RAISE(ABORT,'test rollback'); END`)
	if err := db.Migrate(); err == nil {
		t.Fatal("failed migration 148 must roll back")
	}
	assertCount(t, db, "SELECT COUNT(*) FROM schema_migrations WHERE version=148", 0)
	assertCount(t, db, "SELECT COUNT(*) FROM fish_paint WHERE loc='挪威海' AND fish_key='halibut_w' AND weight=31", 1)

	mustExec(t, db, "DROP TRIGGER reject_148")
	for range 2 {
		if err := db.Migrate(); err != nil {
			t.Fatal(err)
		}
		assertCount(t, db, "SELECT COUNT(*) FROM fish_paint WHERE loc='挪威海' AND fish_key='halibut_w' AND weight=15", 1)
		assertCount(t, db, "SELECT COUNT(*) FROM fish_paint WHERE loc='挪威海' AND fish_key='turbot' AND weight=18", 1)
		assertCount(t, db, "SELECT COUNT(*) FROM fish_paint WHERE loc='挪威海' AND fish_key='himant_g' AND weight=2", 1)
	}
}

func TestRF4Stat30DHeatmapAndBaitsMigration149(t *testing.T) {
	full := openMigratedTestDB(t)
	assertCount(t, full, "SELECT COUNT(*) FROM schema_migrations WHERE version=149", 1)

	// Part A: 30-day heatmap spots present on previously sparse lakes, and Kuori vendace remains deep-only.
	for _, pair := range [][2]string{
		{"沃尔霍夫河", "b_bream"},
		{"北顿涅茨河", "taran"},
		{"苏拉河", "asp"},
		{"铜湖", "kohaku"},
		{"阿赫图巴河", "w_catfish"},
		{"下通古斯卡河", "zs_sturgeon"},
	} {
		assertCount(t, full,
			`SELECT COUNT(*) FROM fish_paint WHERE loc='`+pair[0]+`' AND fish_key='`+pair[1]+`' AND zone_fixed_points_json LIKE '%rf4stat30d_149%'`, 1)
	}

	// Part B: North Sea sonar banks/holes populated in rf4stat_sea_bank_fish overlay.
	assertCount(t, full, "SELECT COUNT(*) FROM rf4stat_sea_bank_fish WHERE loc='挪威海' AND spot='34' AND fish_key='s_saurus' AND catches >= 164", 1)
	assertCount(t, full, "SELECT COUNT(*) FROM rf4stat_sea_bank_fish WHERE loc='挪威海' AND spot='80' AND fish_key='x_gladius' AND catches >= 109", 1)
	assertCount(t, full, "SELECT COUNT(*) FROM rf4stat_sea_bank_fish WHERE loc='挪威海' AND spot='170' AND fish_key='halibut_b' AND catches >= 95", 1)
	assertCount(t, full, "SELECT COUNT(*) FROM rf4stat_sea_bank_fish WHERE loc='挪威海' AND spot='215' AND fish_key='ambl_h' AND catches >= 13", 1)
	assertCount(t, full, "SELECT COUNT(*) FROM rf4stat_sea_bank_fish WHERE loc='挪威海' AND spot='215' AND fish_key='himant_g' AND catches >= 2", 1)

	// Part C: Verified 30-day top bait links in rf4stat_bait_fish_pref overlay & BaitTiers() merge.
	assertCount(t, full, "SELECT COUNT(*) FROM rf4stat_bait_fish_pref WHERE bait_id='boils_op_car8' AND fish_key='s.bream' AND tier=3", 1)
	assertCount(t, full, "SELECT COUNT(*) FROM rf4stat_bait_fish_pref WHERE bait_id='boils_op_cb8' AND fish_key='s.bream' AND tier=3", 1)
	assertCount(t, full, "SELECT COUNT(*) FROM rf4stat_bait_fish_pref WHERE bait_id='boils_sb_sm_pu12' AND fish_key='karasekarp' AND tier=3", 1)
	assertCount(t, full, "SELECT COUNT(*) FROM rf4stat_bait_fish_pref WHERE bait_id='boils_op_str_pu20' AND fish_key='kohaku' AND tier=3", 1)
	assertCount(t, full, "SELECT COUNT(*) FROM rf4stat_bait_fish_pref WHERE bait_id='boils_sb_fg_pu22' AND fish_key='bh_carp' AND tier=3", 1)
	assertCount(t, full, "SELECT COUNT(*) FROM rf4stat_bait_fish_pref WHERE bait_id='boils_hvz_sh20' AND fish_key='g_carp' AND tier=3", 1)
	if tiers := full.BaitTiers(context.Background(), "boils_op_cb8"); tiers["s.bream"] != 3 {
		t.Fatalf("BaitTiers(boils_op_cb8)[s.bream] = %d, want 3", tiers["s.bream"])
	}

	// Rollback & double-migrate idempotency from v148 -> v149.
	db := openCatchHistoryDBAtVersion(t, 148)
	mustExec(t, db, `
		CREATE TRIGGER reject_149 BEFORE INSERT ON schema_migrations
		WHEN NEW.version=149 BEGIN SELECT RAISE(ABORT,'test rollback'); END`)
	if err := db.Migrate(); err == nil {
		t.Fatal("failed migration 149 must roll back")
	}
	assertCount(t, db, "SELECT COUNT(*) FROM schema_migrations WHERE version=149", 0)

	mustExec(t, db, "DROP TRIGGER reject_149")
	for range 2 {
		if err := db.Migrate(); err != nil {
			t.Fatal(err)
		}
		assertCount(t, db, "SELECT COUNT(*) FROM rf4stat_sea_bank_fish WHERE loc='挪威海' AND spot='215' AND fish_key='ambl_h' AND catches >= 13", 1)
		assertCount(t, db, "SELECT COUNT(*) FROM rf4stat_bait_fish_pref WHERE bait_id='boils_op_cb8' AND fish_key='s.bream' AND tier=3", 1)
	}
}

func TestRF4Spots501Migration150(t *testing.T) {
	full := openMigratedTestDB(t)
	assertCount(t, full, "SELECT COUNT(*) FROM schema_migrations WHERE version=150", 1)

	// Part A: rf4-spots.de multi-year spots merged across freshwater lakes.
	for _, pair := range [][2]string{
		{"白河", "riv_brown_trout"},
		{"惟有诺克河", "dace"},
		{"梅德韦杰湖", "g_carp"},
		{"琥珀湖", "l_carp"},
		{"下通古斯卡河", "a_char"},
		{"阿赫图巴河", "r_sturgeon"},
	} {
		assertCount(t, full,
			`SELECT COUNT(*) FROM fish_paint WHERE loc='`+pair[0]+`' AND fish_key='`+pair[1]+`' AND zone_fixed_points_json LIKE '%rf4spots_150%'`, 1)
	}

	// Kuori vendace shallow-bay invariant MUST still hold after 00150!
	var vendaceJSON string
	if err := full.SQL.QueryRow(
		`SELECT zone_fixed_points_json FROM fish_paint WHERE loc='廓里湖' AND fish_key='vendace'`,
	).Scan(&vendaceJSON); err != nil {
		t.Fatalf("query Kuori vendace after 150: %v", err)
	}
	var pts []struct {
		X float64 `json:"x"`
		Z float64 `json:"z"`
	}
	if err := json.Unmarshal([]byte(vendaceJSON), &pts); err != nil {
		t.Fatalf("unmarshal Kuori vendace after 150: %v", err)
	}
	for _, p := range pts {
		if p.X < -80 {
			t.Fatalf("Kuori vendace re-introduced shallow western-bay spot at x=%v, z=%v", p.X, p.Z)
		}
	}

	// Part B: North Sea bank enrichment from rf4-spots.de.
	assertCount(t, full, "SELECT COUNT(*) FROM rf4stat_sea_bank_fish WHERE loc='挪威海' AND spot='170' AND fish_key='lophius_p' AND catches >= 10", 1)
	assertCount(t, full, "SELECT COUNT(*) FROM rf4stat_sea_bank_fish WHERE loc='挪威海' AND spot='215' AND fish_key='lampris_g' AND catches >= 10", 1)

	// Rollback & double-migrate idempotency from v149 -> v150.
	db := openCatchHistoryDBAtVersion(t, 149)
	mustExec(t, db, `
		CREATE TRIGGER reject_150 BEFORE INSERT ON schema_migrations
		WHEN NEW.version=150 BEGIN SELECT RAISE(ABORT,'test rollback'); END`)
	if err := db.Migrate(); err == nil {
		t.Fatal("failed migration 150 must roll back")
	}
	assertCount(t, db, "SELECT COUNT(*) FROM schema_migrations WHERE version=150", 0)

	mustExec(t, db, "DROP TRIGGER reject_150")
	for range 2 {
		if err := db.Migrate(); err != nil {
			t.Fatal(err)
		}
		assertCount(t, db, "SELECT COUNT(*) FROM rf4stat_sea_bank_fish WHERE loc='挪威海' AND spot='215' AND fish_key='lampris_g' AND catches >= 10", 1)
	}
}
