package store

import "testing"

func TestRealisticEcologyAndWeightsMigration(t *testing.T) {
	assertCount(t, openMigratedTestDB(t), "SELECT COUNT(*) FROM schema_migrations WHERE version=138", 1)

	db := openCatchHistoryDBAtVersion(t, 137)
	mustExec(t, db, `
		INSERT OR REPLACE INTO fish_ecology(fish_key,profile_version,layer_min,layer_pref,layer_max,enabled) VALUES
			('ruffe',5,0.3,0.405,0.72,1),
			('ruffe_n',5,0.3,0.615,0.72,1),
			('syb_gudgeon',5,0.3,0.38,0.62,1),
			('a.sleeper',5,0.3,0.405,0.72,1),
			('e.pikeperch',5,0.3,0.56,0.72,1),
			('perch',5,0.245,0.45,0.695,1),
			('bream',5,0.535,0.7642,0.985,1);
		INSERT OR REPLACE INTO fish_weight_override(loc,fish_key,weight,enabled,updated_ts,updated_by) VALUES
			('阿赫图巴河','freshwater_mussel',45,1,0,'fish_config_all_geo_20261217'),
			('挪威海','mytilus_ed',41,1,0,'fish_config_all_geo_20261217'),
			('廓里湖','n.pike',38,1,0,'fish_config_all_geo_20261217'),
			('廓里湖','c.roach',21,1,0,'fish_config_all_geo_20261217'),
			('廓里湖','perch',32,1,0,'fish_config_all_geo_20261217'),
			('廓里湖','frog',20,1,0,'fish_config_all_geo_20261217'),
			('克马羚诺也湖','c.roach',15,1,0,'admin'),
			('克马羚诺也湖','perch',20,1,0,'admin'),
			('克马羚诺也湖','frog',28,1,0,'admin');
		INSERT OR REPLACE INTO fish_paint(loc,fish_key,mode,weight,color,enabled,updated_ts,updated_by) VALUES
			('阿赫图巴河','freshwater_mussel','global',45,'#fff',1,0,'fish_config_all_geo_20261217'),
			('挪威海','mytilus_ed','global',41,'#fff',1,0,'fish_config_all_geo_20261217'),
			('廓里湖','n.pike','global',38,'#fff',1,0,'fish_config_all_geo_20261217'),
			('廓里湖','c.roach','global',21,'#fff',1,0,'fish_config_all_geo_20261217'),
			('廓里湖','perch','global',32,'#fff',1,0,'fish_config_all_geo_20261217'),
			('廓里湖','frog','global',20,'#fff',1,0,'fish_config_all_geo_20261217'),
			('克马羚诺也湖','c.roach','global',15,'#fff',1,0,'admin'),
			('克马羚诺也湖','perch','global',20,'#fff',1,0,'admin'),
			('克马羚诺也湖','frog','global',28,'#fff',1,0,'admin');
		INSERT OR REPLACE INTO fish_bite_setting(loc,bite_probability,bite_delay_fixed,bite_delay_scale,bite_delay_max,bite_delay_lure_max,updated_ts,updated_by)
			VALUES ('克马羚诺也湖',1.0,0.0,1.0,20.0,6.0,0,'admin');
		CREATE TRIGGER reject_138 BEFORE INSERT ON schema_migrations
		WHEN NEW.version=138 BEGIN SELECT RAISE(ABORT,'test rollback'); END`)

	if err := db.Migrate(); err == nil {
		t.Fatal("failed migration registration must roll back")
	}
	assertCount(t, db, "SELECT COUNT(*) FROM schema_migrations WHERE version=138", 0)
	assertCount(t, db, "SELECT COUNT(*) FROM fish_ecology WHERE fish_key='ruffe' AND layer_max=0.72", 1)

	mustExec(t, db, "DROP TRIGGER reject_138")
	for range 2 {
		if err := db.Migrate(); err != nil {
			t.Fatal(err)
		}
		assertCount(t, db, "SELECT COUNT(*) FROM fish_ecology WHERE fish_key IN ('ruffe','ruffe_n') AND layer_min=0.65 AND layer_pref=0.90 AND layer_max=1", 2)
		assertCount(t, db, "SELECT COUNT(*) FROM fish_ecology WHERE fish_key='a.sleeper' AND layer_min=0.55 AND layer_pref=0.85 AND layer_max=1", 1)
		assertCount(t, db, "SELECT COUNT(*) FROM fish_ecology WHERE fish_key='syb_gudgeon' AND layer_min=0.45 AND layer_pref=0.80 AND layer_max=1", 1)
		assertCount(t, db, "SELECT COUNT(*) FROM fish_ecology WHERE fish_key='e.pikeperch' AND layer_min=0.50 AND layer_pref=0.85 AND layer_max=1", 1)
		assertCount(t, db, "SELECT COUNT(*) FROM fish_ecology WHERE fish_key='perch' AND layer_min=0.25 AND layer_pref=0.55 AND layer_max=0.85", 1)
		assertCount(t, db, "SELECT COUNT(*) FROM fish_ecology WHERE fish_key='bream' AND layer_min=0.535 AND layer_max=0.985", 1)
		assertCount(t, db, "SELECT COUNT(*) FROM fish_paint WHERE loc='阿赫图巴河' AND fish_key='freshwater_mussel' AND weight=5", 1)
		assertCount(t, db, "SELECT COUNT(*) FROM fish_paint WHERE loc='挪威海' AND fish_key='mytilus_ed' AND weight=6", 1)
		assertCount(t, db, "SELECT COUNT(*) FROM fish_paint WHERE loc='廓里湖' AND fish_key='n.pike' AND weight=12", 1)
		assertCount(t, db, "SELECT COUNT(*) FROM fish_paint WHERE loc='廓里湖' AND fish_key='c.roach' AND weight=22", 1)
		assertCount(t, db, "SELECT COUNT(*) FROM fish_paint WHERE loc='廓里湖' AND fish_key='perch' AND weight=14", 1)
		assertCount(t, db, "SELECT COUNT(*) FROM fish_paint WHERE loc='廓里湖' AND fish_key='frog' AND weight=8", 1)
		assertCount(t, db, "SELECT COUNT(*) FROM fish_paint WHERE loc='克马羚诺也湖' AND fish_key='c.roach' AND weight=28", 1)
		assertCount(t, db, "SELECT COUNT(*) FROM fish_paint WHERE loc='克马羚诺也湖' AND fish_key='perch' AND weight=26", 1)
		assertCount(t, db, "SELECT COUNT(*) FROM fish_paint WHERE loc='克马羚诺也湖' AND fish_key='frog' AND weight=9", 1)
		assertCount(t, db, "SELECT COUNT(*) FROM fish_bite_setting WHERE loc='克马羚诺也湖' AND bite_delay_scale=1.12 AND bite_delay_max=26.0", 1)
	}

	// Custom admin ecology edit must not be overwritten.
	custom := openCatchHistoryDBAtVersion(t, 137)
	mustExec(t, custom, `INSERT OR REPLACE INTO fish_ecology(fish_key,profile_version,layer_min,layer_pref,layer_max)
		VALUES ('ruffe',5,0.4,0.7,0.9)`)
	if err := custom.Migrate(); err != nil {
		t.Fatal(err)
	}
	assertCount(t, custom, "SELECT COUNT(*) FROM fish_ecology WHERE fish_key='ruffe' AND layer_min=0.4 AND layer_pref=0.7 AND layer_max=0.9", 1)
}
