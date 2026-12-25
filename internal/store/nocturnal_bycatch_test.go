package store

import "testing"

func TestNocturnalAndBycatchBalanceMigration(t *testing.T) {
	assertCount(t, openMigratedTestDB(t), "SELECT COUNT(*) FROM schema_migrations WHERE version=146", 1)

	db := openCatchHistoryDBAtVersion(t, 145)
	mustExec(t, db, `
		INSERT OR REPLACE INTO fish_paint(loc,fish_key,mode,weight,enabled,updated_by) VALUES
			('惟有诺克河','ruffe_n','area',32,1,'fish_config_all_geo_20261217'),
			('惟有诺克河','crawfish','global',10,1,'fish_config_all_geo_20261217'),
			('惟有诺克河','freshwater_mussel','global',8,1,'fish_config_all_geo_20261217'),
			('惟有诺克河','dreissena','global',8,1,'fish_config_all_geo_20261217');
		CREATE TRIGGER reject_146 BEFORE INSERT ON schema_migrations
		WHEN NEW.version=146 BEGIN SELECT RAISE(ABORT,'test rollback'); END`)
	if err := db.Migrate(); err == nil {
		t.Fatal("failed migration 146 must roll back")
	}
	assertCount(t, db, "SELECT COUNT(*) FROM schema_migrations WHERE version=146", 0)
	assertCount(t, db, "SELECT COUNT(*) FROM fish_paint WHERE loc='惟有诺克河' AND fish_key='ruffe_n' AND weight=32", 1)

	mustExec(t, db, "DROP TRIGGER reject_146")
	for range 2 {
		if err := db.Migrate(); err != nil {
			t.Fatal(err)
		}
		assertCount(t, db, "SELECT COUNT(*) FROM fish_paint WHERE loc='惟有诺克河' AND fish_key='ruffe_n' AND weight=13", 1)
		assertCount(t, db, "SELECT COUNT(*) FROM fish_paint WHERE loc='惟有诺克河' AND fish_key='crawfish' AND weight=6", 1)
		assertCount(t, db, "SELECT COUNT(*) FROM fish_paint WHERE loc='惟有诺克河' AND fish_key='freshwater_mussel' AND weight=5", 1)
		assertCount(t, db, "SELECT COUNT(*) FROM fish_paint WHERE loc='惟有诺克河' AND fish_key='dreissena' AND weight=5", 1)
	}
}
