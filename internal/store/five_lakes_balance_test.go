package store

import "testing"

func TestFiveLakesBalanceMigration(t *testing.T) {
	assertCount(t, openMigratedTestDB(t), "SELECT COUNT(*) FROM schema_migrations WHERE version=143", 1)

	db := openCatchHistoryDBAtVersion(t, 142)
	mustExec(t, db, `
		INSERT OR REPLACE INTO fish_paint(loc,fish_key,mode,weight,enabled,updated_by) VALUES
			('旧奥斯特罗格湖','e.chub','global',41,1,'fish_config_all_geo_20261217'),
			('旧奥斯特罗格湖','eel','area',3,1,'fish_config_all_geo_20261217'),
			('梅德韦杰湖','e.chub','global',43,1,'fish_config_all_geo_20261217'),
			('梅德韦杰湖','m_carp','area',39,1,'fish_config_all_geo_20261217'),
			('廓里湖','ruffe','global',37,1,'fish_config_all_geo_20261217'),
			('廓里湖','chartus_kuoriius','area',8,1,'fish_config_all_geo_20261217'),
			('沃尔霍夫河','a.sleeper','global',31,1,'fish_config_all_geo_20261217'),
			('阿赫图巴河','tench','area',45,1,'fish_config_all_geo_20261217'),
			('阿赫图巴河','r_sturgeon','area',10,1,'fish_config_all_geo_20261217');
		CREATE TRIGGER reject_143 BEFORE INSERT ON schema_migrations
		WHEN NEW.version=143 BEGIN SELECT RAISE(ABORT,'test rollback'); END`)
	if err := db.Migrate(); err == nil {
		t.Fatal("failed migration 143 must roll back")
	}
	assertCount(t, db, "SELECT COUNT(*) FROM schema_migrations WHERE version=143", 0)
	assertCount(t, db, "SELECT COUNT(*) FROM fish_paint WHERE loc='梅德韦杰湖' AND fish_key='e.chub' AND weight=43", 1)

	mustExec(t, db, "DROP TRIGGER reject_143")
	for range 2 {
		if err := db.Migrate(); err != nil {
			t.Fatal(err)
		}
		assertCount(t, db, "SELECT COUNT(*) FROM fish_paint WHERE loc='旧奥斯特罗格湖' AND fish_key='e.chub' AND weight=16", 1)
		assertCount(t, db, "SELECT COUNT(*) FROM fish_paint WHERE loc='旧奥斯特罗格湖' AND fish_key='eel' AND weight=8", 1)
		assertCount(t, db, "SELECT COUNT(*) FROM fish_paint WHERE loc='梅德韦杰湖' AND fish_key='e.chub' AND weight=15", 1)
		assertCount(t, db, "SELECT COUNT(*) FROM fish_paint WHERE loc='梅德韦杰湖' AND fish_key='m_carp' AND weight=32", 1)
		assertCount(t, db, "SELECT COUNT(*) FROM fish_paint WHERE loc='廓里湖' AND fish_key='ruffe' AND weight=16", 1)
		assertCount(t, db, "SELECT COUNT(*) FROM fish_paint WHERE loc='廓里湖' AND fish_key='chartus_kuoriius' AND weight=18", 1)
		assertCount(t, db, "SELECT COUNT(*) FROM fish_paint WHERE loc='沃尔霍夫河' AND fish_key='a.sleeper' AND weight=9", 1)
		assertCount(t, db, "SELECT COUNT(*) FROM fish_paint WHERE loc='阿赫图巴河' AND fish_key='tench' AND weight=18", 1)
		assertCount(t, db, "SELECT COUNT(*) FROM fish_paint WHERE loc='阿赫图巴河' AND fish_key='r_sturgeon' AND weight=10", 1)
	}
}
