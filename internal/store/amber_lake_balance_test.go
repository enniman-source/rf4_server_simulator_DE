package store

import "testing"

func TestAmberLakeBalanceMigration(t *testing.T) {
	assertCount(t, openMigratedTestDB(t), "SELECT COUNT(*) FROM schema_migrations WHERE version=142", 1)

	db := openCatchHistoryDBAtVersion(t, 141)
	mustExec(t, db, `
		INSERT OR REPLACE INTO fish_paint(loc,fish_key,mode,weight,enabled,updated_by) VALUES
			('琥珀湖','bream','area',37,1,'fish_config_all_geo_20261217'),
			('琥珀湖','tench','area',36,1,'fish_config_all_geo_20261217'),
			('琥珀湖','crucian','global',31,1,'fish_config_all_geo_20261217'),
			('琥珀湖','c.roach','global',32,1,'fish_config_all_geo_20261217'),
			('琥珀湖','s.bream','area',24,1,'fish_config_all_geo_20261217'),
			('琥珀湖','m_carp','area',38,1,'fish_config_all_geo_20261217'),
			('琥珀湖','carp','area',35,1,'fish_config_all_geo_20261217'),
			('琥珀湖','carp_ghost','area',9,1,'fish_config_all_geo_20261217');
		CREATE TRIGGER reject_142 BEFORE INSERT ON schema_migrations
		WHEN NEW.version=142 BEGIN SELECT RAISE(ABORT,'test rollback'); END`)
	if err := db.Migrate(); err == nil {
		t.Fatal("failed migration 142 must roll back")
	}
	assertCount(t, db, "SELECT COUNT(*) FROM schema_migrations WHERE version=142", 0)
	assertCount(t, db, "SELECT COUNT(*) FROM fish_paint WHERE loc='琥珀湖' AND fish_key='bream' AND weight=37", 1)

	mustExec(t, db, "DROP TRIGGER reject_142")
	for range 2 {
		if err := db.Migrate(); err != nil {
			t.Fatal(err)
		}
		assertCount(t, db, "SELECT COUNT(*) FROM fish_paint WHERE loc='琥珀湖' AND fish_key='bream' AND weight=20", 1)
		assertCount(t, db, "SELECT COUNT(*) FROM fish_paint WHERE loc='琥珀湖' AND fish_key='tench' AND weight=18", 1)
		assertCount(t, db, "SELECT COUNT(*) FROM fish_paint WHERE loc='琥珀湖' AND fish_key='crucian' AND weight=14", 1)
		assertCount(t, db, "SELECT COUNT(*) FROM fish_paint WHERE loc='琥珀湖' AND fish_key='c.roach' AND weight=18", 1)
		assertCount(t, db, "SELECT COUNT(*) FROM fish_paint WHERE loc='琥珀湖' AND fish_key='s.bream' AND weight=14", 1)
		assertCount(t, db, "SELECT COUNT(*) FROM fish_paint WHERE loc='琥珀湖' AND fish_key='m_carp' AND weight=32", 1)
		assertCount(t, db, "SELECT COUNT(*) FROM fish_paint WHERE loc='琥珀湖' AND fish_key='carp' AND weight=30", 1)
		assertCount(t, db, "SELECT COUNT(*) FROM fish_paint WHERE loc='琥珀湖' AND fish_key='carp_ghost' AND weight=11", 1)
	}
}
