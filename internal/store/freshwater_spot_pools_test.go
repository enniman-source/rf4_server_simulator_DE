package store

import (
	"encoding/json"
	"testing"
)

func TestFreshwaterSpotPoolsMigration(t *testing.T) {
	assertCount(t, openMigratedTestDB(t), "SELECT COUNT(*) FROM schema_migrations WHERE version=145", 1)

	db := openCatchHistoryDBAtVersion(t, 144)
	mustExec(t, db, `
		INSERT OR REPLACE INTO fish_paint(loc,fish_key,mode,weight,enabled,zone_enabled,zone_fixed_points_json,updated_by) VALUES
			('埃尔克湖','lm_b_bass','area',47,1,0,'[]','fish_config_all_geo_20261217'),
			('惟有诺克河','c_nase','area',30,1,1,'[{"x":36.7,"z":-7.0,"radius":7.0,"shape":"round","active":true,"source":"catch_table"}]','fish_config_all_geo_20261217'),
			('惟有诺克河','tench','global',8,1,1,'[{"x":579.7,"z":609.1,"radius":8.0,"shape":"round","active":true,"source":"exclusive_fallback"}]','fish_config_all_geo_20261217'),
			('白河','zs_grayling','area',26,1,0,'[]','fish_config_all_geo_20261217'),
			('廓里湖','sig_kuor','area',28,1,0,'[]','fish_config_all_geo_20261217'),
			('沃尔霍夫河','w_catfish','area',14,1,0,'[]','fish_config_all_geo_20261217');
		CREATE TRIGGER reject_145 BEFORE INSERT ON schema_migrations
		WHEN NEW.version=145 BEGIN SELECT RAISE(ABORT,'test rollback'); END`)
	if err := db.Migrate(); err == nil {
		t.Fatal("failed migration 145 must roll back")
	}
	assertCount(t, db, "SELECT COUNT(*) FROM schema_migrations WHERE version=145", 0)
	assertCount(t, db, "SELECT COUNT(*) FROM fish_paint WHERE loc='埃尔克湖' AND fish_key='lm_b_bass' AND zone_fixed_points_json='[]'", 1)

	mustExec(t, db, "DROP TRIGGER reject_145")
	for range 2 {
		if err := db.Migrate(); err != nil {
			t.Fatal(err)
		}
		for _, tc := range []struct {
			loc, fish string
			minPts    int
		}{
			{"埃尔克湖", "lm_b_bass", 3},
			{"惟有诺克河", "c_nase", 4},
			{"惟有诺克河", "tench", 3},
			{"白河", "zs_grayling", 4},
			{"廓里湖", "sig_kuor", 4},
			{"沃尔霍夫河", "w_catfish", 3},
		} {
			var raw string
			var enabled int
			if err := db.SQL.QueryRow(
				`SELECT zone_enabled, zone_fixed_points_json FROM fish_paint WHERE loc=? AND fish_key=?`,
				tc.loc, tc.fish,
			).Scan(&enabled, &raw); err != nil {
				t.Fatalf("%s/%s query failed: %v", tc.loc, tc.fish, err)
			}
			if enabled != 1 {
				t.Fatalf("%s/%s expected zone_enabled=1, got %d", tc.loc, tc.fish, enabled)
			}
			var pts []map[string]any
			if err := json.Unmarshal([]byte(raw), &pts); err != nil {
				t.Fatalf("%s/%s invalid JSON: %v", tc.loc, tc.fish, err)
			}
			if len(pts) < tc.minPts {
				t.Fatalf("%s/%s got %d spots, want >= %d", tc.loc, tc.fish, len(pts), tc.minPts)
			}
		}
		// Verify dry-land OOB fallback (579.7, 609.1) was removed from Winding Rivulet tench.
		assertCount(t, db, `SELECT COUNT(*) FROM fish_paint WHERE loc='惟有诺克河' AND fish_key='tench' AND zone_fixed_points_json LIKE '%579.7%'`, 0)
	}
}
