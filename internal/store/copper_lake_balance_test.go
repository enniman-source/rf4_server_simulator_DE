package store

import "testing"

func TestCopperLakeBalanceMigration(t *testing.T) {
	assertCount(t, openMigratedTestDB(t), "SELECT COUNT(*) FROM schema_migrations WHERE version=141", 1)

	db := openCatchHistoryDBAtVersion(t, 140)
	mustExec(t, db, `
		INSERT OR REPLACE INTO fish_paint(loc,fish_key,mode,weight,enabled,updated_by) VALUES
			('铜湖','kw_tench','area',39,1,'fish_config_all_geo_20261217'),
			('铜湖','tench','area',33,1,'fish_config_all_geo_20261217'),
			('铜湖','karasekarp','global',35,1,'fish_config_all_geo_20261217'),
			('铜湖','m_carp','area',38,1,'fish_config_all_geo_20261217'),
			('铜湖','carp','area',36,1,'fish_config_all_geo_20261217'),
			('铜湖','o_ogon','area',11,1,'fish_config_all_geo_20261217'),
			('铜湖','kohaku','area',5,1,'fish_config_all_geo_20261217');
		CREATE TRIGGER reject_141 BEFORE INSERT ON schema_migrations
		WHEN NEW.version=141 BEGIN SELECT RAISE(ABORT,'test rollback'); END`)
	if err := db.Migrate(); err == nil {
		t.Fatal("failed migration 141 must roll back")
	}
	assertCount(t, db, "SELECT COUNT(*) FROM schema_migrations WHERE version=141", 0)
	assertCount(t, db, "SELECT COUNT(*) FROM fish_paint WHERE loc='铜湖' AND fish_key='kw_tench' AND weight=39", 1)

	mustExec(t, db, "DROP TRIGGER reject_141")
	for range 2 {
		if err := db.Migrate(); err != nil {
			t.Fatal(err)
		}
		assertCount(t, db, "SELECT COUNT(*) FROM fish_bite_setting WHERE loc='铜湖' AND bite_delay_scale=2.0 AND bite_delay_max=65.0", 1)
		assertCount(t, db, "SELECT COUNT(*) FROM fish_paint WHERE loc='铜湖' AND fish_key='kw_tench' AND weight=15", 1)
		assertCount(t, db, "SELECT COUNT(*) FROM fish_paint WHERE loc='铜湖' AND fish_key='tench' AND weight=15", 1)
		assertCount(t, db, "SELECT COUNT(*) FROM fish_paint WHERE loc='铜湖' AND fish_key='karasekarp' AND weight=18", 1)
		assertCount(t, db, "SELECT COUNT(*) FROM fish_paint WHERE loc='铜湖' AND fish_key='m_carp' AND weight=32", 1)
		assertCount(t, db, "SELECT COUNT(*) FROM fish_paint WHERE loc='铜湖' AND fish_key='carp' AND weight=30", 1)
		assertCount(t, db, "SELECT COUNT(*) FROM fish_paint WHERE loc='铜湖' AND fish_key='o_ogon' AND weight=12", 1)
		assertCount(t, db, "SELECT COUNT(*) FROM fish_paint WHERE loc='铜湖' AND fish_key='kohaku' AND weight=9", 1)
	}
}
