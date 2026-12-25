package store

import "testing"

func TestFreshwaterValueTiersMigration(t *testing.T) {
	assertCount(t, openMigratedTestDB(t), "SELECT COUNT(*) FROM schema_migrations WHERE version=147", 1)

	db := openCatchHistoryDBAtVersion(t, 146)
	mustExec(t, db, `
		INSERT OR REPLACE INTO fish_paint(loc,fish_key,mode,weight,enabled,updated_by) VALUES
			('北顿涅茨河','asp','area',43,1,'fish_config_all_geo_20261217'),
			('北顿涅茨河','bs_salmon','area',30,1,'fish_config_all_geo_20261217'),
			('苏拉河','asp','area',41,1,'fish_config_all_geo_20261217'),
			('阿赫图巴河','asp','area',45,1,'fish_config_all_geo_20261217'),
			('阿赫图巴河','bh_carp','area',43,1,'fish_config_all_geo_20261217'),
			('拉多加湖','l_sturgeon','area',30,1,'fish_config_all_geo_20261217'),
			('惟有诺克河','dace','global',41,1,'fish_config_all_geo_20261217'),
			('惟有诺克河','crucian','global',8,1,'fish_config_all_geo_20261217'),
			('埃尔克湖','b_gill','global',60,1,'fish_config_all_geo_20261217'),
			('埃尔克湖','agar','global',3,1,'fish_config_all_geo_20261217');
		CREATE TRIGGER reject_147 BEFORE INSERT ON schema_migrations
		WHEN NEW.version=147 BEGIN SELECT RAISE(ABORT,'test rollback'); END`)
	if err := db.Migrate(); err == nil {
		t.Fatal("failed migration 147 must roll back")
	}
	assertCount(t, db, "SELECT COUNT(*) FROM schema_migrations WHERE version=147", 0)
	assertCount(t, db, "SELECT COUNT(*) FROM fish_paint WHERE loc='北顿涅茨河' AND fish_key='asp' AND weight=43", 1)

	mustExec(t, db, "DROP TRIGGER reject_147")
	for range 2 {
		if err := db.Migrate(); err != nil {
			t.Fatal(err)
		}
		assertCount(t, db, "SELECT COUNT(*) FROM fish_paint WHERE loc='北顿涅茨河' AND fish_key='asp' AND weight=12", 1)
		assertCount(t, db, "SELECT COUNT(*) FROM fish_paint WHERE loc='北顿涅茨河' AND fish_key='bs_salmon' AND weight=7", 1)
		assertCount(t, db, "SELECT COUNT(*) FROM fish_paint WHERE loc='苏拉河' AND fish_key='asp' AND weight=12", 1)
		assertCount(t, db, "SELECT COUNT(*) FROM fish_paint WHERE loc='阿赫图巴河' AND fish_key='asp' AND weight=13", 1)
		assertCount(t, db, "SELECT COUNT(*) FROM fish_paint WHERE loc='阿赫图巴河' AND fish_key='bh_carp' AND weight=16", 1)
		// Migration 00152 zeros the non-roster orphan l_sturgeon at Ladoga Lake after 00147.
		assertCount(t, db, "SELECT COUNT(*) FROM fish_paint WHERE loc='拉多加湖' AND fish_key='l_sturgeon' AND weight=0", 1)
		assertCount(t, db, "SELECT COUNT(*) FROM fish_paint WHERE loc='惟有诺克河' AND fish_key='dace' AND weight=28", 1)
		assertCount(t, db, "SELECT COUNT(*) FROM fish_paint WHERE loc='惟有诺克河' AND fish_key='crucian' AND weight=14", 1)
		assertCount(t, db, "SELECT COUNT(*) FROM fish_paint WHERE loc='埃尔克湖' AND fish_key='b_gill' AND weight=24", 1)
		assertCount(t, db, "SELECT COUNT(*) FROM fish_paint WHERE loc='埃尔克湖' AND fish_key='agar' AND weight=4", 1)
	}
}
