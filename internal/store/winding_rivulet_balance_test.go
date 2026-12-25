package store

import "testing"

func TestWindingRivuletAndRiverBalanceMigration(t *testing.T) {
	assertCount(t, openMigratedTestDB(t), "SELECT COUNT(*) FROM schema_migrations WHERE version=139", 1)

	db := openCatchHistoryDBAtVersion(t, 138)
	mustExec(t, db, `
		INSERT OR REPLACE INTO fish_ecology(fish_key,profile_version,layer_min,layer_pref,layer_max,enabled) VALUES
			('c_nase',5,0.3,0.615,0.72,1),
			('barsch',5,0.3,0.56,0.72,1),
			('gudgeon',5,0.405,0.62,0.855,1);
		INSERT OR REPLACE INTO fish_weight_override(loc,fish_key,weight,enabled,updated_ts,updated_by) VALUES
			('惟有诺克河','ruffe_n',7,1,0,'fish_config_all_geo_20261217'),
			('惟有诺克河','c_nase',23,1,0,'fish_config_all_geo_20261217'),
			('惟有诺克河','wa_bream',27,1,0,'fish_config_all_geo_20261217'),
			('惟有诺克河','a.sleeper',27,1,0,'fish_config_all_geo_20261217'),
			('惟有诺克河','c.carp',30,1,0,'fish_config_all_geo_20261217'),
			('惟有诺克河','crawfish',33,1,0,'fish_config_all_geo_20261217'),
			('北顿涅茨河','ruffe_n',8,1,0,'fish_config_all_geo_20261217'),
			('阿赫图巴河','wa_bream',34,1,0,'fish_config_all_geo_20261217');
		INSERT OR REPLACE INTO fish_paint(loc,fish_key,mode,weight,color,enabled,updated_ts,updated_by) VALUES
			('惟有诺克河','ruffe_n','global',7,'#fff',1,0,'fish_config_all_geo_20261217'),
			('惟有诺克河','c_nase','area',23,'#fff',1,0,'fish_config_all_geo_20261217'),
			('惟有诺克河','wa_bream','area',27,'#fff',1,0,'fish_config_all_geo_20261217'),
			('惟有诺克河','a.sleeper','global',27,'#fff',1,0,'fish_config_all_geo_20261217'),
			('惟有诺克河','c.carp','global',30,'#fff',1,0,'fish_config_all_geo_20261217'),
			('惟有诺克河','crawfish','global',33,'#fff',1,0,'fish_config_all_geo_20261217'),
			('北顿涅茨河','ruffe_n','global',8,'#fff',1,0,'fish_config_all_geo_20261217'),
			('阿赫图巴河','wa_bream','area',34,'#fff',1,0,'fish_config_all_geo_20261217');
		CREATE TRIGGER reject_139 BEFORE INSERT ON schema_migrations
		WHEN NEW.version=139 BEGIN SELECT RAISE(ABORT,'test rollback'); END`)

	if err := db.Migrate(); err == nil {
		t.Fatal("failed migration 139 must roll back")
	}
	assertCount(t, db, "SELECT COUNT(*) FROM schema_migrations WHERE version=139", 0)
	assertCount(t, db, "SELECT COUNT(*) FROM fish_ecology WHERE fish_key='c_nase' AND layer_max=0.72", 1)

	mustExec(t, db, "DROP TRIGGER reject_139")
	for range 2 {
		if err := db.Migrate(); err != nil {
			t.Fatal(err)
		}
		assertCount(t, db, "SELECT COUNT(*) FROM fish_ecology WHERE fish_key='c_nase' AND layer_min=0.55 AND layer_pref=0.85 AND layer_max=1", 1)
		assertCount(t, db, "SELECT COUNT(*) FROM fish_ecology WHERE fish_key='barsch' AND layer_min=0.50 AND layer_pref=0.85 AND layer_max=1", 1)
		assertCount(t, db, "SELECT COUNT(*) FROM fish_ecology WHERE fish_key='gudgeon' AND layer_min=0.45 AND layer_pref=0.80 AND layer_max=1", 1)
		assertCount(t, db, "SELECT COUNT(*) FROM fish_paint WHERE loc='惟有诺克河' AND fish_key='ruffe_n' AND weight=13", 1)
		assertCount(t, db, "SELECT COUNT(*) FROM fish_paint WHERE loc='惟有诺克河' AND fish_key='c_nase' AND weight=22", 1)
		assertCount(t, db, "SELECT COUNT(*) FROM fish_paint WHERE loc='惟有诺克河' AND fish_key='wa_bream' AND weight=8", 1)
		assertCount(t, db, "SELECT COUNT(*) FROM fish_paint WHERE loc='惟有诺克河' AND fish_key='a.sleeper' AND weight=7", 1)
		assertCount(t, db, "SELECT COUNT(*) FROM fish_paint WHERE loc='惟有诺克河' AND fish_key='c.carp' AND weight=14", 1)
		assertCount(t, db, "SELECT COUNT(*) FROM fish_paint WHERE loc='惟有诺克河' AND fish_key='crawfish' AND weight=6", 1)
		assertCount(t, db, "SELECT COUNT(*) FROM fish_paint WHERE loc='北顿涅茨河' AND fish_key='ruffe_n' AND weight=13", 1)
		assertCount(t, db, "SELECT COUNT(*) FROM fish_paint WHERE loc='阿赫图巴河' AND fish_key='wa_bream' AND weight=8", 1)
	}
}
