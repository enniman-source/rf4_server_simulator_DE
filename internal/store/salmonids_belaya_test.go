package store

import "testing"

func TestSalmonidsAndBelayaBalanceMigration(t *testing.T) {
	assertCount(t, openMigratedTestDB(t), "SELECT COUNT(*) FROM schema_migrations WHERE version=144", 1)

	db := openCatchHistoryDBAtVersion(t, 143)
	mustExec(t, db, `
		INSERT OR REPLACE INTO fish_ecology(fish_key,profile_version,layer_min,layer_pref,layer_max,diet_json,enabled) VALUES
			('chavycha',5,0.2363,0.6163,0.6363,'{"crustacean":0.9,"fish":1.45,"lure":0.61,"plant":1,"worm":1.32}',1),
			('salvel_l',5,0.3,0.365,0.56,'{"lure":2.0}',1),
			('sig_ludoga',5,0.3,0.38,0.62,'{"lure":1.9}',1),
			('a_salmon',5,0.3,0.54,0.62,'{"lure":1.96}',1);
		INSERT OR REPLACE INTO fish_paint(loc,fish_key,mode,weight,enabled,updated_by) VALUES
			('白河','riv_brown_trout','area',19,1,'fish_config_all_geo_20261217'),
			('白河','a_grayling','area',16,1,'fish_config_all_geo_20261217'),
			('白河','dace','global',39,1,'fish_config_all_geo_20261217'),
			('白河','carp','global',29,1,'fish_config_all_geo_20261217');
		CREATE TRIGGER reject_144 BEFORE INSERT ON schema_migrations
		WHEN NEW.version=144 BEGIN SELECT RAISE(ABORT,'test rollback'); END`)
	if err := db.Migrate(); err == nil {
		t.Fatal("failed migration 144 must roll back")
	}
	assertCount(t, db, "SELECT COUNT(*) FROM schema_migrations WHERE version=144", 0)
	assertCount(t, db, "SELECT COUNT(*) FROM fish_paint WHERE loc='白河' AND fish_key='riv_brown_trout' AND weight=19", 1)

	mustExec(t, db, "DROP TRIGGER reject_144")
	for range 2 {
		if err := db.Migrate(); err != nil {
			t.Fatal(err)
		}
		assertCount(t, db, "SELECT COUNT(*) FROM fish_ecology WHERE fish_key='chavycha' AND layer_pref=0.34 AND diet_json LIKE '%\"lure\":2.02%' AND diet_json NOT LIKE '%plant%'", 1)
		assertCount(t, db, "SELECT COUNT(*) FROM fish_ecology WHERE fish_key='salvel_l' AND layer_min=0.48 AND layer_pref=0.78 AND layer_max=0.98", 1)
		assertCount(t, db, "SELECT COUNT(*) FROM fish_ecology WHERE fish_key='sig_ludoga' AND layer_min=0.4 AND layer_pref=0.76 AND layer_max=0.96", 1)
		assertCount(t, db, "SELECT COUNT(*) FROM fish_ecology WHERE fish_key='a_salmon' AND layer_min=0.12 AND layer_pref=0.38 AND layer_max=0.65", 1)
		assertCount(t, db, "SELECT COUNT(*) FROM fish_paint WHERE loc='白河' AND fish_key='riv_brown_trout' AND weight=34", 1)
		assertCount(t, db, "SELECT COUNT(*) FROM fish_paint WHERE loc='白河' AND fish_key='a_grayling' AND weight=36", 1)
		assertCount(t, db, "SELECT COUNT(*) FROM fish_paint WHERE loc='白河' AND fish_key='dace' AND weight=20", 1)
		assertCount(t, db, "SELECT COUNT(*) FROM fish_paint WHERE loc='白河' AND fish_key='carp' AND weight=6", 1)
	}
}
