package store

import "testing"

func TestBivalveLayerMigration(t *testing.T) {
	assertCount(t, openMigratedTestDB(t), "SELECT COUNT(*) FROM schema_migrations WHERE version=137", 1)
	db := openCatchHistoryDBAtVersion(t, 136)
	mustExec(t, db, `INSERT INTO fish_ecology(fish_key,profile_version,layer_min,layer_pref,layer_max,enabled)
		VALUES
			('freshwater_mussel',5,0.429,0.609,0.849,1),
			('dreissena',5,0.4192,0.5992,0.8392,0),
			('chlamys_isl',5,0.285,0.6225,0.735,1),
			('mytilus_ed',5,0.3159,0.5909,0.7659,1),
			('ostrea_ed',5,0.285,0.6225,0.735,1),
			('bream',5,0.535,0.7642,0.985,1);
		CREATE TRIGGER reject_bivalve BEFORE INSERT ON schema_migrations
		WHEN NEW.version=137 BEGIN SELECT RAISE(ABORT,'test rollback'); END`)
	if err := db.Migrate(); err == nil {
		t.Fatal("failed migration registration must roll back")
	}
	assertCount(t, db, "SELECT COUNT(*) FROM schema_migrations WHERE version=137", 0)
	assertCount(t, db, "SELECT COUNT(*) FROM fish_ecology WHERE fish_key='freshwater_mussel' AND layer_min=0.429", 1)

	mustExec(t, db, "DROP TRIGGER reject_bivalve")
	for range 2 {
		if err := db.Migrate(); err != nil {
			t.Fatal(err)
		}
		assertCount(t, db, "SELECT COUNT(*) FROM fish_ecology WHERE fish_key IN ('freshwater_mussel','dreissena','chlamys_isl','mytilus_ed','ostrea_ed') AND layer_min=0.90 AND layer_pref=0.98 AND layer_max=1", 5)
		assertCount(t, db, "SELECT COUNT(*) FROM fish_ecology WHERE fish_key='dreissena' AND enabled=0", 1)
		assertCount(t, db, "SELECT COUNT(*) FROM fish_ecology WHERE fish_key='bream' AND layer_min=0.535 AND layer_pref=0.7642 AND layer_max=0.985", 1)
	}

	custom := openCatchHistoryDBAtVersion(t, 136)
	mustExec(t, custom, `INSERT INTO fish_ecology(fish_key,profile_version,layer_min,layer_pref,layer_max)
		VALUES ('freshwater_mussel',5,0.429,0.70,0.849)`)
	if err := custom.Migrate(); err != nil {
		t.Fatal(err)
	}
	assertCount(t, custom, "SELECT COUNT(*) FROM fish_ecology WHERE fish_key='freshwater_mussel' AND layer_pref=0.70", 1)
}
