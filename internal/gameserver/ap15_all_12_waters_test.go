package gameserver

import "testing"

func standardPoseCareer(baits []string) []ap15RigChoice {
	return []ap15RigChoice{
		{"Pose", "Stipprute Laufpose (2)", "tele_10012_tl16", "", "braid_15006", 2, false, "", 1.0, baits},
		{"Pose", "Bolognese Laufpose (3)", "bolo_10021_LB500", "bclp_5031", "braid_15012", 3, false, "", 1.6, baits},
	}
}

func standardPoseL30(baits []string) []ap15RigChoice {
	return []ap15RigChoice{
		{"Pose", "Bolognese Laufpose (3)", "bolo_10021_LB600", "bclp_5031", "braid_15012", 3, false, "", 1.4, baits},
		{"Pose", "Matchrute Waggler (21)", "match_10028_M140XH", "bclp_5033", "braid_15018", 21, false, "", 2.4, baits},
	}
}

func standardGrundCareer(baits []string) []ap15RigChoice {
	return []ap15RigChoice{
		{"Grund", "Einfache Grund (12)", "feeder_10048_FD390", "bclp_5031", "braid_15007", 12, false, "bottom_motionless", 3.5, baits},
		{"Grund", "Paternoster Grund (13)", "feeder_10048_FD420", "bclp_5033", "braid_15018", 13, false, "bottom_motionless", 4.0, baits},
	}
}

func standardGrundL30(baits []string, carpFocus bool) []ap15RigChoice {
	rigs := []ap15RigChoice{
		{"Grund", "Schlaufenmontage (15)", "feeder_10050_FD360M", "bclp_5033", "braid_15018", 15, false, "bottom_motionless", 4.5, baits},
		{"Grund", "Method Feeder (16)", "feeder_10050_FD390XH", "bclp_5033", "braid_15018", 16, false, "bottom_motionless", 4.0, baits},
	}
	if carpFocus {
		rigs = append(rigs, ap15RigChoice{"Grund", "Karpfen Haarmontage (24)", "carp_10086_CF128XH", "bclp_5067", "braid_15024", 24, false, "bottom_motionless", 3.5, baits})
	} else {
		rigs = append(rigs, ap15RigChoice{"Grund", "Schwere Grundmontage (12)", "carp_10046_360XH", "bclp_5067", "braid_15024", 12, false, "bottom_motionless", 5.0, baits})
	}
	return rigs
}

func standardSpinCareer(lures []string) []ap15RigChoice {
	return []ap15RigChoice{
		{"Spinning", "Spinner / Blinker (5)", "spin_10001_S60L", "bclp_5031", "braid_15008", 5, true, "steady", 1.8, lures},
		{"Spinning", "Simple Jig (6)", "spin_10001_S60MH", "bclp_5031", "braid_15008", 6, true, "jig", 3.5, lures},
	}
}

func standardSpinL30(lures []string) []ap15RigChoice {
	return []ap15RigChoice{
		{"Spinning", "Wobbler / Blinker (5)", "spin_10036_S98H", "bclp_5327", "braid_15020", 5, true, "steady", 2.0, lures},
		{"Spinning", "Texas-Rig (7)", "spin_10036_S98H", "bclp_5327", "braid_15020", 7, true, "jig", 4.0, lures},
		{"Spinning", "Drop-Shot-Rig (8)", "spin_10036_S98H", "bclp_5327", "braid_15020", 8, true, "jig", 4.0, lures},
		{"Spinning", "Jerkbait-Rig (22)", "cast_10006_C70H", "bclp_5327", "braid_15020", 22, true, "twitch", 2.0, lures},
	}
}

// Batch 1: L16 - L22
func TestAP15_06_Kuori_Sandbox(t *testing.T) {
	runAP15WaterFullTest(t, ap15WaterConfig{
		Number: 6, WaterAlias: "level_003_viiveri_lake", WaterLoc: "廓里湖", WaterNameDE: "Kuori",
		UnlockLevel: 16, FilePrefix: "AP15_06_KUORI", CSVPrefix: "ap15_06_kuori", OutTitle: "AP15 – Gewässer 6: Kuori",
		BoatStoreID: "boatstation_viiveri", BoatTicketID: "ticket_boat_vii_120",
		DeepSpots: []ap15SpotSpec{
			{label: "Loch_10m_Nord_105_115", mapX: 105, mapZ: 115, depthM: 10.0, targetFish: "k_char", isDeepHole: true},
			{label: "Loch_15m_Mitte_112_102", mapX: 112, mapZ: 102, depthM: 15.0, targetFish: "burbot", isDeepHole: true},
			{label: "Grundrauschen_95_95", mapX: 95, mapZ: 95, depthM: 3.0, isBaseline: true},
		},
		CareerPose:  standardPoseCareer([]string{"fly", "mayfly", "bloodworm", "maggot", "worm_01"}),
		L30Pose:     standardPoseL30([]string{"mayfly", "cricket", "fly", "caddisfly", "fish_pieces"}),
		CareerGrund: standardGrundCareer([]string{"worm_01", "muckworm", "fish_pieces", "bloodworm"}),
		L30Grund:    standardGrundL30([]string{"fish_pieces", "worm_01", "muckworm", "mayfly"}, false),
		CareerSpin:  standardSpinCareer([]string{"spoon_2400", "spinnerbaits_2228", "softplastic_m_1333", "shad_2556"}),
		L30Spin:     standardSpinL30([]string{"shad_2571", "spoon_2400", "spinnerbaits_2228", "softplastic_m_1953"}),
		Seed:        2026123106,
	})
}

func TestAP15_07_Baerensee_Sandbox(t *testing.T) {
	runAP15WaterFullTest(t, ap15WaterConfig{
		Number: 7, WaterAlias: "level_007_grass_lake", WaterLoc: "梅德韦杰湖", WaterNameDE: "Bärensee",
		UnlockLevel: 18, FilePrefix: "AP15_07_BAERENSEE", CSVPrefix: "ap15_07_baerensee", OutTitle: "AP15 – Gewässer 7: Bärensee",
		DeepSpots: []ap15SpotSpec{
			{label: "Loch_5m_Mitte_55_33", mapX: 55, mapZ: 33, depthM: 5.0, targetFish: "carp", isDeepHole: true},
			{label: "Grundrauschen_48_40", mapX: 48, mapZ: 40, depthM: 2.2, isBaseline: true},
		},
		CareerPose:  standardPoseCareer([]string{"corn", "cheese_cube", "bread", "worm_01", "porridge_pearl_barley"}),
		L30Pose:     standardPoseL30([]string{"corn", "boils_cb_bg20", "pb_d_choc", "cheese_cube", "porridge_pea"}),
		CareerGrund: standardGrundCareer([]string{"corn", "cheese_cube", "boils_cb_bg16", "worm_01"}),
		L30Grund:    standardGrundL30([]string{"boils_cb_bg20", "boils_cb_bg_pu16", "pb_d_choc", "corn", "cheese_cube"}, true),
		CareerSpin:  standardSpinCareer([]string{"spinnerbaits_2228", "softplastic_m_1333"}),
		L30Spin:     standardSpinL30([]string{"shad_2571", "spinnerbaits_2228", "softplastic_m_1953"}),
		Seed:        2026123107,
	})
}

func TestAP15_08_Wolchow_Sandbox(t *testing.T) {
	runAP15WaterFullTest(t, ap15WaterConfig{
		Number: 8, WaterAlias: "level_005_volhov", WaterLoc: "沃尔霍夫河", WaterNameDE: "Wolchow",
		UnlockLevel: 20, FilePrefix: "AP15_08_WOLCHOW", CSVPrefix: "ap15_08_wolchow", OutTitle: "AP15 – Gewässer 8: Wolchow",
		BoatStoreID: "boatstation_volhov", BoatTicketID: "ticket_boat_volh_120",
		DeepSpots: []ap15SpotSpec{
			{label: "Loch_10m_Staudamm_110_110", mapX: 110, mapZ: 110, depthM: 10.0, targetFish: "w_catfish", isDeepHole: true},
			{label: "Grundrauschen_90_90", mapX: 90, mapZ: 90, depthM: 3.0, isBaseline: true},
		},
		CareerPose:  standardPoseCareer([]string{"worm_01", "bloodworm", "maggot", "fly", "corn"}),
		L30Pose:     standardPoseL30([]string{"mayfly", "caddisfly", "cheese_cube", "corn", "bloodworm"}),
		CareerGrund: standardGrundCareer([]string{"worm_01", "muckworm", "fish_pieces", "porridge_pea"}),
		L30Grund:    standardGrundL30([]string{"fish_pieces", "cheese_cube", "muckworm", "black_leech", "corn"}, false),
		CareerSpin:  standardSpinCareer([]string{"shad_2556", "spinnerbaits_2228", "spoon_2400", "softplastic_m_1333"}),
		L30Spin:     standardSpinL30([]string{"shad_2571", "spoon_2400", "softplastic_m_1953", "softplastic_g_1285"}),
		Seed:        2026123108,
	})
}

func TestAP15_09_Donez_Sandbox(t *testing.T) {
	runAP15WaterFullTest(t, ap15WaterConfig{
		Number: 9, WaterAlias: "level_013_sev_don", WaterLoc: "北顿涅茨河", WaterNameDE: "Donez",
		UnlockLevel: 22, FilePrefix: "AP15_09_DONEZ", CSVPrefix: "ap15_09_donez", OutTitle: "AP15 – Gewässer 9: Donez",
		BoatStoreID: "boatstation_013", BoatTicketID: "ticket_boat_donetc_120",
		DeepSpots: []ap15SpotSpec{
			{label: "Loch_7.5m_Fluss_120_110", mapX: 120, mapZ: 110, depthM: 7.5, targetFish: "beluga", isDeepHole: true},
			{label: "Grundrauschen_100_100", mapX: 100, mapZ: 100, depthM: 2.5, isBaseline: true},
		},
		CareerPose:  standardPoseCareer([]string{"worm_01", "bloodworm", "maggot", "fly", "caddisfly"}),
		L30Pose:     standardPoseL30([]string{"mayfly", "cricket", "bloodworm", "corn", "cheese_cube"}),
		CareerGrund: standardGrundCareer([]string{"worm_01", "muckworm", "fish_pieces", "bloodworm"}),
		L30Grund:    standardGrundL30([]string{"fish_pieces", "black_leech", "muckworm", "corn", "cheese_cube"}, false),
		CareerSpin:  standardSpinCareer([]string{"spinnerbaits_2228", "spoon_2400", "softplastic_m_1333", "shad_2556"}),
		L30Spin:     standardSpinL30([]string{"shad_2571", "spoon_2400", "softplastic_m_1953", "spinnerbaits_2228"}),
		Seed:        2026123109,
	})
}

// Batch 2: L24 - L27
func TestAP15_10_Sura_Sandbox(t *testing.T) {
	runAP15WaterFullTest(t, ap15WaterConfig{
		Number: 10, WaterAlias: "level_008_sura_river", WaterLoc: "苏拉河", WaterNameDE: "Sura",
		UnlockLevel: 24, FilePrefix: "AP15_10_SURA", CSVPrefix: "ap15_10_sura", OutTitle: "AP15 – Gewässer 10: Sura",
		BoatStoreID: "boatstation_sura", BoatTicketID: "ticket_boat_sura_120",
		DeepSpots: []ap15SpotSpec{
			{label: "Loch_7.5m_Sura_80_50", mapX: 80, mapZ: 50, depthM: 7.5, targetFish: "st_sturgeon", isDeepHole: true},
			{label: "Loch_8m_Sura_95_35", mapX: 95, mapZ: 35, depthM: 8.0, targetFish: "w_catfish", isDeepHole: true},
			{label: "Grundrauschen_70_50", mapX: 70, mapZ: 50, depthM: 3.0, isBaseline: true},
		},
		CareerPose:  standardPoseCareer([]string{"worm_01", "bloodworm", "maggot", "caddisfly"}),
		L30Pose:     standardPoseL30([]string{"mayfly", "bloodworm", "cheese_cube", "corn", "fish_pieces"}),
		CareerGrund: standardGrundCareer([]string{"worm_01", "muckworm", "fish_pieces", "black_leech"}),
		L30Grund:    standardGrundL30([]string{"fish_pieces", "black_leech", "muckworm", "cheese_cube", "porridge_pea"}, false),
		CareerSpin:  standardSpinCareer([]string{"softplastic_m_1333", "shad_2556", "spoon_2400"}),
		L30Spin:     standardSpinL30([]string{"softplastic_m_1953", "softplastic_g_1285", "shad_2571", "spoon_2400"}),
		Seed:        2026123110,
	})
}

func TestAP15_11_Ladogasee_Sandbox(t *testing.T) {
	runAP15WaterFullTest(t, ap15WaterConfig{
		Number: 11, WaterAlias: "level_006_ladoga", WaterLoc: "拉多加湖", WaterNameDE: "Ladogasee",
		UnlockLevel: 26, FilePrefix: "AP15_11_LADOGASEE", CSVPrefix: "ap15_11_ladogasee", OutTitle: "AP15 – Gewässer 11: Ladogasee",
		BoatStoreID: "boatstation_006", BoatTicketID: "ticket_boat_ladoga_120",
		DeepSpots: []ap15SpotSpec{
			{label: "Loch_14m_Ladoga_55_55", mapX: 55, mapZ: 55, depthM: 14.0, targetFish: "char_l", isDeepHole: true},
			{label: "Grundrauschen_45_55", mapX: 45, mapZ: 55, depthM: 4.0, isBaseline: true},
		},
		CareerPose:  standardPoseCareer([]string{"worm_01", "bloodworm", "fly", "mayfly", "maggot"}),
		L30Pose:     standardPoseL30([]string{"mayfly", "caddisfly", "bloodworm", "fish_pieces"}),
		CareerGrund: standardGrundCareer([]string{"worm_01", "muckworm", "fish_pieces", "bloodworm"}),
		L30Grund:    standardGrundL30([]string{"fish_pieces", "black_leech", "muckworm", "worm_01"}, false),
		CareerSpin:  standardSpinCareer([]string{"spoon_2400", "shad_2556", "softplastic_m_1333"}),
		L30Spin:     standardSpinL30([]string{"shad_2571", "spoon_2400", "softplastic_m_1953", "spinnerbaits_2228"}),
		Seed:        2026123111,
	})
}

func TestAP15_12_Bernsteinsee_Sandbox(t *testing.T) {
	runAP15WaterFullTest(t, ap15WaterConfig{
		Number: 12, WaterAlias: "level_014_carp_lake", WaterLoc: "琥珀湖", WaterNameDE: "Bernsteinsee",
		UnlockLevel: 26, FilePrefix: "AP15_12_BERNSTEINSEE", CSVPrefix: "ap15_12_bernsteinsee", OutTitle: "AP15 – Gewässer 12: Bernsteinsee",
		DeepSpots: []ap15SpotSpec{
			{label: "Loch_5m_Bernstein_80_100", mapX: 80, mapZ: 100, depthM: 5.0, targetFish: "carp", isDeepHole: true},
			{label: "Grundrauschen_120_120", mapX: 120, mapZ: 120, depthM: 2.5, isBaseline: true},
		},
		CareerPose:  standardPoseCareer([]string{"corn", "cheese_cube", "worm_01", "bread"}),
		L30Pose:     standardPoseL30([]string{"corn", "boils_cb_bg20", "pb_d_choc", "cheese_cube"}),
		CareerGrund: standardGrundCareer([]string{"corn", "boils_cb_bg16", "cheese_cube", "worm_01"}),
		L30Grund:    standardGrundL30([]string{"boils_cb_bg20", "boils_cb_bg26", "boils_cb_bg_pu16", "pb_d_choc", "corn"}, true),
		CareerSpin:  standardSpinCareer([]string{"spinnerbaits_2228", "softplastic_m_1333"}),
		L30Spin:     standardSpinL30([]string{"shad_2571", "spoon_2400", "softplastic_m_1953"}),
		Seed:        2026123112,
	})
}

func TestAP15_13_LadogaArchipel_Sandbox(t *testing.T) {
	runAP15WaterFullTest(t, ap15WaterConfig{
		Number: 13, WaterAlias: "level_011_ladoga_02", WaterLoc: "拉多加湖群岛", WaterNameDE: "Ladoga-Archipel",
		UnlockLevel: 27, FilePrefix: "AP15_13_LADOGA_ARCHIPEL", CSVPrefix: "ap15_13_ladoga_archipel", OutTitle: "AP15 – Gewässer 13: Ladoga-Archipel",
		BoatStoreID: "boatstation_011", BoatTicketID: "ticket_boat_ladoga_2_120",
		DeepSpots: []ap15SpotSpec{
			{label: "Loch_25m_Archipel_200_200", mapX: 200, mapZ: 200, depthM: 25.0, targetFish: "char_l", isDeepHole: true},
			{label: "Grundrauschen_150_150", mapX: 150, mapZ: 150, depthM: 6.0, isBaseline: true},
		},
		CareerPose:  standardPoseCareer([]string{"worm_01", "bloodworm", "fly", "mayfly"}),
		L30Pose:     standardPoseL30([]string{"mayfly", "caddisfly", "fish_pieces", "bloodworm"}),
		CareerGrund: standardGrundCareer([]string{"worm_01", "fish_pieces", "muckworm", "bloodworm"}),
		L30Grund:    standardGrundL30([]string{"fish_pieces", "black_leech", "muckworm", "worm_01"}, false),
		CareerSpin:  standardSpinCareer([]string{"spoon_2400", "shad_2556", "spinnerbaits_2228"}),
		L30Spin:     standardSpinL30([]string{"shad_2571", "spoon_2400", "softplastic_m_1953", "spinnerbaits_2228"}),
		Seed:        2026123113,
	})
}

// Batch 3: L28 - L32
func TestAP15_14_Achtuba_Sandbox(t *testing.T) {
	runAP15WaterFullTest(t, ap15WaterConfig{
		Number: 14, WaterAlias: "level_009_ahtuba", WaterLoc: "阿赫图巴河", WaterNameDE: "Achtuba",
		UnlockLevel: 28, FilePrefix: "AP15_14_ACHTUBA", CSVPrefix: "ap15_14_achtuba", OutTitle: "AP15 – Gewässer 14: Achtuba",
		BoatStoreID: "boatstation_009", BoatTicketID: "ticket_boat_ahtuba_120",
		DeepSpots: []ap15SpotSpec{
			{label: "Loch_15m_Achtuba_80_80", mapX: 80, mapZ: 80, depthM: 15.0, targetFish: "beluga", isDeepHole: true},
			{label: "Grundrauschen_100_100", mapX: 100, mapZ: 100, depthM: 3.5, isBaseline: true},
		},
		CareerPose:  standardPoseCareer([]string{"worm_01", "bloodworm", "maggot", "fly", "corn"}),
		L30Pose:     standardPoseL30([]string{"mayfly", "cricket", "corn", "cheese_cube", "fish_pieces"}),
		CareerGrund: standardGrundCareer([]string{"worm_01", "muckworm", "fish_pieces", "black_leech"}),
		L30Grund:    standardGrundL30([]string{"fish_pieces", "black_leech", "muckworm", "corn", "boils_cb_bg20"}, false),
		CareerSpin:  standardSpinCareer([]string{"shad_2556", "spoon_2400", "softplastic_m_1333", "spinnerbaits_2228"}),
		L30Spin:     standardSpinL30([]string{"shad_2571", "softplastic_m_1953", "spoon_2400", "spinnerbaits_2228"}),
		Seed:        2026123114,
	})
}

func TestAP15_15_Kupfersee_Sandbox(t *testing.T) {
	runAP15WaterFullTest(t, ap15WaterConfig{
		Number: 15, WaterAlias: "level_018_moskitnoe", WaterLoc: "铜湖", WaterNameDE: "Kupfersee",
		UnlockLevel: 29, FilePrefix: "AP15_15_KUPFERSEE", CSVPrefix: "ap15_15_kupfersee", OutTitle: "AP15 – Gewässer 15: Kupfersee",
		DeepSpots: []ap15SpotSpec{
			{label: "Loch_5m_Kupfer_50_50", mapX: 50, mapZ: 50, depthM: 5.0, targetFish: "carp", isDeepHole: true},
			{label: "Grundrauschen_45_45", mapX: 45, mapZ: 45, depthM: 2.2, isBaseline: true},
		},
		CareerPose:  standardPoseCareer([]string{"corn", "cheese_cube", "worm_01", "bread"}),
		L30Pose:     standardPoseL30([]string{"corn", "boils_cb_bg20", "pb_d_choc", "cheese_cube"}),
		CareerGrund: standardGrundCareer([]string{"corn", "boils_cb_bg16", "cheese_cube", "worm_01"}),
		L30Grund:    standardGrundL30([]string{"boils_cb_bg20", "boils_cb_bg26", "boils_cb_bg_pu16", "pb_d_choc", "corn"}, true),
		CareerSpin:  standardSpinCareer([]string{"spinnerbaits_2228", "softplastic_m_1333"}),
		L30Spin:     standardSpinL30([]string{"shad_2571", "spoon_2400", "softplastic_m_1953"}),
		Seed:        2026123115,
	})
}

func TestAP15_16_UntereTunguska_Sandbox(t *testing.T) {
	runAP15WaterFullTest(t, ap15WaterConfig{
		Number: 16, WaterAlias: "level_015_tunguska", WaterLoc: "下通古斯卡河", WaterNameDE: "Untere Tunguska",
		UnlockLevel: 30, FilePrefix: "AP15_16_UNTERE_TUNGUSKA", CSVPrefix: "ap15_16_untere_tunguska", OutTitle: "AP15 – Gewässer 16: Untere Tunguska",
		BoatStoreID: "boatstation_015", BoatTicketID: "ticket_boat_tunguska_120",
		DeepSpots: []ap15SpotSpec{
			{label: "Loch_17m_Tunguska_100_100", mapX: 100, mapZ: 100, depthM: 17.0, targetFish: "taimen", isDeepHole: true},
			{label: "Grundrauschen_90_90", mapX: 90, mapZ: 90, depthM: 3.5, isBaseline: true},
		},
		CareerPose:  standardPoseCareer([]string{"fly", "mayfly", "caddisfly", "worm_01", "bloodworm"}),
		L30Pose:     standardPoseL30([]string{"mayfly", "cricket", "fly", "caddisfly", "fish_pieces"}),
		CareerGrund: standardGrundCareer([]string{"worm_01", "muckworm", "fish_pieces", "black_leech"}),
		L30Grund:    standardGrundL30([]string{"fish_pieces", "black_leech", "muckworm", "bloodworm"}, false),
		CareerSpin:  standardSpinCareer([]string{"spinnerbaits_2228", "spoon_2400", "shad_2556", "softplastic_m_1333"}),
		L30Spin:     standardSpinL30([]string{"shad_2571", "spoon_2400", "spinnerbaits_2228", "softplastic_m_1953"}),
		Seed:        2026123116,
	})
}

func TestAP15_17_Jama_Sandbox(t *testing.T) {
	runAP15WaterFullTest(t, ap15WaterConfig{
		Number: 17, WaterAlias: "level_016_yama", WaterLoc: "亚马河", WaterNameDE: "Jama",
		UnlockLevel: 32, FilePrefix: "AP15_17_JAMA", CSVPrefix: "ap15_17_jama", OutTitle: "AP15 – Gewässer 17: Jama",
		DeepSpots: []ap15SpotSpec{
			{label: "Loch_6m_Jama_120_120", mapX: 120, mapZ: 120, depthM: 6.0, targetFish: "keta", isDeepHole: true},
			{label: "Grundrauschen_100_100", mapX: 100, mapZ: 100, depthM: 2.5, isBaseline: true},
		},
		CareerPose:  standardPoseCareer([]string{"fly", "mayfly", "caddisfly", "worm_01", "bloodworm"}),
		L30Pose:     standardPoseL30([]string{"mayfly", "cricket", "fly", "caddisfly", "fish_pieces"}),
		CareerGrund: standardGrundCareer([]string{"worm_01", "muckworm", "fish_pieces", "bloodworm"}),
		L30Grund:    standardGrundL30([]string{"fish_pieces", "black_leech", "muckworm", "worm_01"}, false),
		CareerSpin:  standardSpinCareer([]string{"spinnerbaits_2228", "spoon_2400", "shad_2556", "softplastic_m_1333"}),
		L30Spin:     standardSpinL30([]string{"shad_2571", "spoon_2400", "spinnerbaits_2228", "softplastic_m_1953"}),
		Seed:        2026123117,
	})
}
