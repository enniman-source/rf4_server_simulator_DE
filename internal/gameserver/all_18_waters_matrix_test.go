package gameserver

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"rf4server/internal/config"
	"rf4server/internal/fishmaps"
	"rf4server/internal/store"
)

type matrixSpot struct {
	Label  string // HUD coordinate or North Sea bank
	HudX   float64
	HudZ   float64
	WaterM float64 // representative water depth in meters
	Bank   int     // North Sea sonar bank/guide spot (>0 for marine)
}

type matrixMethod struct {
	Name       string
	RigType    int64 // 1=Float, 3=Bottom/Feeder, 5=Spinning, 50=Marine Pilker
	Baits      []string
	BaitLabel  string
	DepthCM    int64   // float depth in cm (for RigType 1)
	LureLayer  float64 // 0..1 lure depth ratio (for RigType 5/50)
	LureSpeed  int64
	LureAction string
	OnBoat     bool
	GameHour   int64 // 0..23
	IsLure     bool
	IsMetal    bool
	IsPlant    bool
	IsWorm     bool
}

type matrixWater struct {
	NameDE  string
	StatLoc string
	LevelID string
	Spots   []matrixSpot
	Methods []matrixMethod
}

func TestAll18WatersMultiSpotMultiMethodAudit(t *testing.T) {
	staticPath := filepath.Join("..", "..", "server_data", "static.sqlite3")
	db, err := store.OpenWithStatic(filepath.Join(t.TempDir(), "audit18.db"), staticPath)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := db.Migrate(); err != nil {
		t.Fatal(err)
	}

	s := NewServer(config.Game{}, slog.New(slog.NewTextHandler(io.Discard, nil)), nil)
	s.SetDB(db)
	ctx := context.Background()

	for k, v := range map[string]string{
		"fish_bait_rules_enabled":    "1",
		"bite_gate_enabled":          "1",
		"fish_ecology_enabled":       "1",
		"fish_distribution_enabled":  "1",
		"fish_weather_enabled":       "1",
		"lure_realism_enabled":       "1",
		"bait_pref_rotation_enabled": "1",
		"spot_zone_engine_enabled":   "1",
	} {
		setWeatherTestTunable(t, s, k, v)
	}

	// Build German display names from static loc_fish (fallback to key).
	deFishName := map[string]string{
		"a.sleeper": "Schläfergrundel", "a_catfish": "Amurwels", "a_char": "Seesaibling",
		"a_grayling": "Europ. Äsche", "a_omul": "Arkt. Maräne", "a_salmon": "Atl. Lachs",
		"a_smelt": "Regenbogenstint", "agar": "Alligatorhecht", "alb_barbel": "Albino-Barbe",
		"asp": "Rapfen", "b_bream": "Zope", "b_carp": "Schwarzer Amur", "b_gill": "Blauer Sonnenbarsch",
		"b_omul": "Baikal-Maräne", "barsch": "Steinschill", "beluga": "Beluga", "bh_carp": "Marmorkarpfen",
		"bl_buffalo": "Schw. Büffelfisch", "black_crappie": "Schw. Crappie", "bp_bass": "Augenfleckenbarsch",
		"bream": "Brachse", "bs_salmon": "Schwarzmeerforelle", "buffalo": "Großm. Büffelfisch",
		"burbot": "Quappe", "c.carp": "Karausche", "c.roach": "Rotauge", "c_barbel": "Barbe",
		"c_bleak": "Laube", "c_nase": "Nase", "carp": "Schuppenkarpfen", "carp_albino": "Albino-Karpfen",
		"carp_ghost": "Geister-Schuppi", "carp_red": "Goldkarpfen", "ch_catfish": "Gabelwels",
		"cha_herring": "Donauhering", "chan_m": "Mongol. Rotfeder", "chartus_kuoriius": "Kuori-Saibling",
		"chavycha": "Königslachs", "chir": "Gr. Bodenrenke", "common_carp": "Wildkarpfen",
		"crawfish": "Flusskrebs", "crucian": "Giebel", "dace": "Hasel", "din_l_carp": "Dinkelsb. Zeilenkarpfen",
		"din_m_carp": "Dinkelsb. Spiegelkarpfen", "dr_char": "Dryagin-Saibling", "dreissena": "Wandermuschel",
		"e.chub": "Döbel", "e.pikeperch": "Zander", "e_bream": "Ostbrasse", "e_smelt": "Stint",
		"eel": "Aal", "fhcatfish": "Flachkopfwels", "freshwater_mussel": "Flussmuschel", "frog": "Grasfrosch",
		"fwdrum": "Süßwassertrommler", "g_carp": "Weißer Amur", "g_carp_albino": "Albino-Graskarpfen",
		"g_shad": "Amerik. Maifisch", "chukuchan": "Chukuchan", "din_n_carp": "Dinkelsb. Lederkarpfen",
		"s_bass":  "Streifenbarsch (S)",
		"g_tench": "Goldschleie", "gc_smelt": "Seeforelle", "golets_lev": "Chereshnev Saibling",
		"golyan": "Sumpfelritze", "gorbusha": "Buckellachs", "gudgeon": "Gründling", "hi_utsri": "Hi Utsuri",
		"hs_bass": "Streifenbarsch", "k_herring": "Kasp. Hering", "k_salmon": "Kasp. Forelle",
		"karasekarp": "F1 Karpfen", "keta": "Keta-Lachs", "kijuch": "Silberlachs", "kohaku": "Kohaku",
		"kunja": "Japan. Saibling", "kutum": "Kutum", "kw_tench": "Kvolsdorfsky-Schleie",
		"l_carp": "Zeilkarpfen", "l_minnow": "See-Elritze", "l_salmon": "Ladoga-Lachs",
		"l_sturgeon": "Ladoga-Stör", "lenok_o": "Lenok", "lenok_t": "Brachymystax",
		"lm_b_bass": "Forellenbarsch", "m_carp": "Spiegelkarpfen", "m_carp_ghost": "Geister-Spiegelkarpfen",
		"m_carp_red": "Gold. Spiegelkarpfen", "m_goshiki": "Goshiki", "malma": "Dolly-Varden",
		"midori_g": "Midori Goi", "mikija": "Kamtschatka-Forelle", "muksun": "Muksun",
		"n.pike": "Hecht", "n_asagi": "Narumi Asagi", "n_carp": "Lederkarpfen", "nelma": "Nelma",
		"nerka": "Rotlachs", "o_ogon": "Orenji Ogon", "onkor_m": "Masu-Lachs",
		"onkor_mg": "Masu-Lachs (Sessh.)", "os_grayling": "Ostsib. Äsche", "osetr_balt": "Baltischer Stör",
		"p_sturgeon": "Persischer Stör", "palia_kr": "Klotzsaibling", "palia_lud": "Ludoga-Saibling",
		"peled": "Peledmaräne", "perch": "Flussbarsch", "pumps_sunfish": "Kürbiskernbarsch",
		"r_carp": "Gerahmter Spiegelkarpfen", "r_sturgeon": "Russischer Stör", "resfish": "Rotohr-Sonnenbarsch",
		"ripus": "Ripus-Maräne", "riv_brown_trout": "Bachforelle", "riv_rb_trout": "Regenbogenforelle",
		"rudd": "Rotfeder", "ruffe": "Kaulbarsch", "ruffe_n": "Don-Kaulbarsch", "s.bream": "Güster",
		"s.orfe": "Aland", "s_carp": "Silberkarpfen", "s_freaks": "C2 SuperFreak", "sabrefish": "Sichling",
		"salvel_l": "Bachsaibling", "sevan_trout": "Sewan-Forelle", "sgar": "Knochenhecht",
		"sh_barbel": "Aral-Barbe", "shemaya": "Seelaube", "shemaya_cha": "Schwarzm.-Seelaube",
		"sig": "Wolchow-Renke", "sig_black": "Schwarzes Felchen", "sig_kuor": "Kuori-Felchen",
		"sig_ludoga": "Ludoga-Renke", "sig_o_l": "Ladogasee-Felchen", "sig_ostr": "Ostrog-Felchen",
		"sig_p": "Kl. Bodenrenke", "sig_valaam": "Valaam-Maräne", "sig_vouksa": "Vuoksi-Renke",
		"sm_bass": "Schwarzbarsch", "sp_bass": "Gepunkt. Barsch", "st_sturgeon": "Scherg",
		"sterlet": "Sterlet", "sv_sig": "Svir-Felchen", "syb_elets": "Sib. Hasel",
		"syb_gudgeon": "Sib. Gründling", "syb_roach": "Tunguska-Rotauge", "syb_sterlet": "Sib. Sterlet",
		"syb_vendace": "Kl. Sib. Maräne", "taimen": "Taimen", "taran": "Sib. Plötze",
		"tench": "Schleie", "tiulka": "Tyulka-Sardine", "trib_h": "Ugui", "tugun": "Tugun",
		"v_bream": "Zährte", "valyok": "Prosopium", "vendace": "Zwergmaräne", "vjun": "Schlammpeitzger",
		"vobla": "Wobla", "vyrezub": "Schwarzm.-Kutum", "w_catfish": "Wels", "wa_bream": "Zobel",
		"walleye": "Walleye", "warm": "Warmouth", "wfish": "Weißlachs", "wh_bass": "Weißbarsch",
		"white_crappie": "Weißer Crappie", "yotsushiro": "Yotsushiro", "zs_grayling": "Arkt. Äsche",
		"zs_sturgeon": "Sib. Stör",
		// Marine
		"atl_cod": "Atl. Kabeljau", "atl_herring": "Atl. Hering", "ambl_h": "Arkt. Rochen",
		"ambl_r": "Sternrochen", "b_scabbardfish": "Schw. Degenfisch", "c_anguineus": "Kragenhai",
		"c_squid": "Gem. Kalmar", "centroloph_n": "Schwarzfisch", "cetorhinus_m": "Riesenhai",
		"chimaera": "Seekatze", "coalfish": "Köhler", "conger": "Conger", "d_zubatka": "Blauer Seewolf",
		"halibut_b": "Schw. Heilbutt", "halibut_w": "Heilbutt", "himant_g": "Fußballfisch",
		"hippoglos_p": "Doggerscharbe", "katran": "Dornhai", "lamna_n": "Heringshai",
		"lampris_g": "Gotteslachs", "lh_kambala": "Kliesche", "lophius_p": "Seeteufel",
		"lycodes_e": "Esmarks Aalmutter", "lycodes_s": "Langohr-Aalmutter", "m_molva": "Gew. Leng",
		"m_scorpius": "Seeskorpion", "m_zubatka": "Gefl. Seewolf", "macrourus_b": "Grenadierfisch",
		"makrel": "Makrele", "meagre": "Adlerfisch", "menek": "Lumb", "merlang": "Wittling",
		"merluza": "Seehecht", "molva": "Blauleng", "p_zubatka": "Gestr. Seewolf",
		"piksha": "Schellfisch", "pinagor": "Seehase", "pollachius": "Steinköhler",
		"polyprion": "Wrackbarsch", "poutassou": "Blauer Wittling", "red_fish": "Kl. Rotbarsch",
		"s_saurus": "Makrelenhecht", "sardina_p": "Europ. Sardine", "sea_kambala": "Scholle",
		"sebastes_m": "Tiefenrotbarsch", "sebastes_n": "Rotbarsch", "somniosus_m": "Grönlandhai",
		"thynnus_t": "Blaufl.-Thunfisch", "turbot": "Steinbutt", "x_gladius": "Schwertfisch",
		"zoarces_v": "Aalmutter",
	}
	labelOf := func(fk string) string {
		if n, ok := deFishName[fk]; ok {
			return n
		}
		return fk
	}

	// Reusable method presets
	mFloatFly := matrixMethod{Name: "Pose (Oberfl. 25cm)", RigType: 1, Baits: []string{"fly"}, BaitLabel: "Fliege", DepthCM: 25, GameHour: 13}
	mFloatCaddis := matrixMethod{Name: "Pose (Mittelw. 80cm)", RigType: 1, Baits: []string{"caddisfly"}, BaitLabel: "Köcherfliegenlarve", DepthCM: 80, GameHour: 10}
	mFloatBarley := matrixMethod{Name: "Pose (Mittelw. 90cm)", RigType: 1, Baits: []string{"porridge_pearl_barley"}, BaitLabel: "Perlgraupenbrei", DepthCM: 90, GameHour: 10, IsPlant: true}
	mFloatBeetle := matrixMethod{Name: "Pose/Match (70cm)", RigType: 1, Baits: []string{"dorbeetle", "cricket"}, BaitLabel: "Mistkäfer+Grille", DepthCM: 70, GameHour: 12}
	mBottomWorm := matrixMethod{Name: "Grund (Kompostwurm)", RigType: 12, Baits: []string{"muckworm"}, BaitLabel: "Roter Kompostwurm", GameHour: 22, IsWorm: true}
	mBottomGarlic := matrixMethod{Name: "Grund (Knoblauchteig)", RigType: 12, Baits: []string{"dough_garlic"}, BaitLabel: "Knoblauchteig", GameHour: 22, IsPlant: true}
	mBottomNightFish := matrixMethod{Name: "Grund (Fischfetzen Nacht)", RigType: 12, Baits: []string{"fish_pieces"}, BaitLabel: "Fischfetzen", GameHour: 23}
	mBottomMussel := matrixMethod{Name: "Grund (Seealgen)", RigType: 12, Baits: []string{"watergrass"}, BaitLabel: "Seealgen", GameHour: 12, IsPlant: true}
	mBottomCoconut16 := matrixMethod{Name: "Karpfen (Kokos&Sahne 16)", RigType: 17, Baits: []string{"boils_op_cc_pu16"}, BaitLabel: "Kokos & Sahne 16 Pop-Up", GameHour: 10, IsPlant: true}
	mBottomSalmonKrill := matrixMethod{Name: "Karpfen (Lachs 20 + Krill 25)", RigType: 17, Baits: []string{"boils_op_sal20", "plt_op_fkp25"}, BaitLabel: "Lachs 20 + Süßw.-Krill 25", GameHour: 12, IsPlant: true}
	mBottomSpice12 := matrixMethod{Name: "Karpfen (Gewürzmisch. 12)", RigType: 17, Baits: []string{"boils_sb_sm_pu12"}, BaitLabel: "Gewürzmischung 12 Pop-Up", GameHour: 10, IsPlant: true}
	mBottomStraw20 := matrixMethod{Name: "Karpfen (Erdbeere 20)", RigType: 17, Baits: []string{"boils_op_str_pu20"}, BaitLabel: "Erdbeere 20 Pop-Up", GameHour: 10, IsPlant: true}
	mBottomGrass20 := matrixMethod{Name: "Karpfen (Frühlingskr. 20)", RigType: 17, Baits: []string{"boils_mm_sh_pu20"}, BaitLabel: "Frühlingskräuter 20 Pop-Up", GameHour: 11, IsPlant: true}
	mBottomCray14 := matrixMethod{Name: "Grund (Flusskrebs 14)", RigType: 17, Baits: []string{"plt_cb_cwf14"}, BaitLabel: "Flusskrebs Pellets 14", GameHour: 22}
	mBottomMaybug := matrixMethod{Name: "Grund (Maikäferlarve)", RigType: 12, Baits: []string{"maybug_larva"}, BaitLabel: "Maikäferlarve", GameHour: 22}
	mBottomLive := matrixMethod{Name: "Grund (Köderfisch)", RigType: 12, Baits: []string{"c_roach_lf"}, BaitLabel: "Köderfisch (Rotauge)", GameHour: 22}
	mSpinSpiker := matrixMethod{Name: "Spin UL (Spiker #2 016)", RigType: 5, Baits: []string{"spinnerbaits_2238"}, BaitLabel: "Spiker #2 016", LureLayer: 0.08, LureSpeed: 18, LureAction: "steady", GameHour: 11, IsLure: true, IsMetal: true}
	mSpinSoturi := matrixMethod{Name: "Spin Blinker (Soturi 22g)", RigType: 5, Baits: []string{"spoon_lures_1852"}, BaitLabel: "Soturi 22g-001", LureLayer: 0.35, LureSpeed: 22, LureAction: "steady", GameHour: 11, IsLure: true, IsMetal: true}
	mSpinPopper := matrixMethod{Name: "Spin Topwater (Orig Popper)", RigType: 5, Baits: []string{"topwater_1928"}, BaitLabel: "Orig Popper 4-F006", LureLayer: 0.03, LureSpeed: 20, LureAction: "walk_dog", GameHour: 11, IsLure: true, IsMetal: true}
	mSpinCrank := matrixMethod{Name: "Spin Wobbler (Wooden Crank)", RigType: 5, Baits: []string{"hm_crank_65s_hq"}, BaitLabel: "Wooden Crank 65S", LureLayer: 0.35, LureSpeed: 20, LureAction: "steady", OnBoat: true, GameHour: 10, IsLure: true, IsMetal: true}
	mSpinMinnow140 := matrixMethod{Name: "Schleppen (Balsa Minnow 140F)", RigType: 5, Baits: []string{"hm_pl_min_140f_001_hq"}, BaitLabel: "Balsa Minnow 140F", LureLayer: 0.45, LureSpeed: 18, LureAction: "steady", OnBoat: true, GameHour: 10, IsLure: true, IsMetal: true}
	mSpinJerk := matrixMethod{Name: "Jerkbait (Ripper Jerk)", RigType: 5, Baits: []string{"jerkbaits_1148"}, BaitLabel: "Ripper Jerk F7", LureLayer: 0.25, LureSpeed: 22, LureAction: "twitch", GameHour: 10, IsLure: true, IsMetal: true}
	mSpinWalker := matrixMethod{Name: "Spin Topwater (Balsa Walker)", RigType: 5, Baits: []string{"topwater_w_1443"}, BaitLabel: "Balsa Walker 65F", LureLayer: 0.04, LureSpeed: 20, LureAction: "walk_dog", GameHour: 11, IsLure: true, IsMetal: true}
	mSpinCraw := matrixMethod{Name: "Spin Jig (Perfect Craw 3.5)", RigType: 5, Baits: []string{"softplastic_2610"}, BaitLabel: "Perfect Craw 3.5", LureLayer: 0.85, LureSpeed: 18, LureAction: "jig_step", GameHour: 12, IsLure: true}
	mSpinHunter := matrixMethod{Name: "Spin Blinker (Hunter 1-006)", RigType: 5, Baits: []string{"spoon_lures_1741"}, BaitLabel: "Hunter 1-006", LureLayer: 0.40, LureSpeed: 20, LureAction: "steady", GameHour: 11, IsLure: true, IsMetal: true}
	// Marine methods
	mSeaPilker := matrixMethod{Name: "Pilken (Jiggmeister 110)", RigType: 50, Baits: []string{"pilkerlures_2630"}, BaitLabel: "Jiggmeister DC 110", LureLayer: 0.85, LureSpeed: 20, LureAction: "jig_step", OnBoat: true, GameHour: 12, IsLure: true}
	mSeaHunter1000 := matrixMethod{Name: "Tiefsee (Hunter 1000 + Squid)", RigType: 50, Baits: []string{"pilkerlures_2691", "okt_21094_3"}, BaitLabel: "Hunter 1000-5 + Squid 23", LureLayer: 0.85, LureSpeed: 18, LureAction: "jig_step", OnBoat: true, GameHour: 12, IsLure: true}
	mSeaWorm := matrixMethod{Name: "Grund/Paternoster (Seeringelwurm)", RigType: 50, Baits: []string{"fb_nereis"}, BaitLabel: "Seeringelwurm", LureLayer: 0.95, OnBoat: true, GameHour: 12}

	waters := []matrixWater{
		{
			NameDE: "1. Moskito-See", StatLoc: "克马羚诺也湖", LevelID: "level_001_lake",
			Spots: []matrixSpot{
				{"53:87 (Schilf/Schleie)", 53, 87, 1.8, 0}, {"50:80 (Aland-Bucht)", 50, 80, 2.2, 0},
				{"87:87 (Kaulbarsch/Karpfen)", 87, 87, 2.5, 0}, {"81:90 (Frosch-Ufer)", 81, 90, 1.2, 0},
				{"89:87 (Karpfen-Kante)", 89, 87, 3.0, 0}, {"58:90 (Barsch-Kante)", 58, 90, 2.4, 0},
			},
			Methods: []matrixMethod{mFloatCaddis, mBottomWorm, mBottomCoconut16, mSpinSpiker},
		},
		{
			NameDE: "2. Elk Lake", StatLoc: "埃尔克湖", LevelID: "level_019_american_pond",
			Spots: []matrixSpot{
				{"114:106 (Bass-Bucht)", 114, 106, 2.8, 0}, {"65:93 (Crappie/Sonnenbarsch)", 65, 93, 2.2, 0},
				{"106:95 (Walleye/Wels)", 106, 95, 3.8, 0}, {"84:83 (Warmouth-Ufer)", 84, 83, 1.8, 0},
				{"98:93 (Gabelwels)", 98, 93, 3.2, 0}, {"143:113 (Flachkopfwels)", 143, 113, 3.5, 0},
			},
			Methods: []matrixMethod{mFloatCaddis, mBottomNightFish, mSpinWalker, mSpinCraw},
		},
		{
			NameDE: "3. Windenbach", StatLoc: "惟有诺克河", LevelID: "level_002_kirzah_river",
			Spots: []matrixSpot{
				{"72:85 (Döbel/Hasel-Steg)", 72, 85, 1.8, 0}, {"118:124 (Don-Kaulb./Krebs)", 118, 124, 1.5, 0},
				{"99:121 (Muschel/Nase)", 99, 121, 2.0, 0}, {"106:99 (Güster-Kurve)", 106, 99, 1.8, 0},
				{"99:108 (Zander/Quappe-Loch)", 99, 108, 4.2, 0}, {"91:113 (Tümpel Karausche)", 91, 113, 1.4, 0},
			},
			Methods: []matrixMethod{mFloatFly, mBottomWorm, mBottomMussel, mSpinPopper},
		},
		{
			NameDE: "4. Alte Festung", StatLoc: "旧奥斯特罗格湖", LevelID: "level_004_torfyanoe_ozero",
			Spots: []matrixSpot{
				{"21:67 (Amur/Karpfen)", 21, 67, 2.5, 0}, {"27:27 (Brachsen-Spot)", 27, 27, 3.0, 0},
				{"09:50 (Brachse/Güster)", 9, 50, 2.4, 0}, {"35:58 (Aal/Schleie)", 35, 58, 2.2, 0},
				{"52:32 (Brachsen-Rinne)", 52, 32, 3.2, 0}, {"31:33 (Frosch/Hecht-Schilf)", 31, 33, 1.5, 0},
			},
			Methods: []matrixMethod{mFloatFly, mBottomGarlic, mBottomNightFish, mSpinJerk},
		},
		{
			NameDE: "5. Fluss Belaja", StatLoc: "白河", LevelID: "level_010_belaya",
			Spots: []matrixSpot{
				{"73:48 (Äsche/Forelle)", 73, 48, 2.0, 0}, {"73:46 (Hauptströmung)", 73, 46, 2.2, 0},
				{"73:44 (Forelle/Sterlet)", 73, 44, 1.9, 0}, {"72:62 (Brachse/Aland)", 72, 62, 2.4, 0},
				{"71:70 (Taimen-Loch)", 71, 70, 4.5, 0}, {"68:48 (Barsch/Krebs)", 68, 48, 2.1, 0},
			},
			Methods: []matrixMethod{mFloatCaddis, mBottomWorm, mSpinSpiker, mSpinPopper},
		},
		{
			NameDE: "6. Kuori", StatLoc: "廓里湖", LevelID: "level_003_viiveri_lake",
			Spots: []matrixSpot{
				{"129:109 (Steg-Becken)", 129, 109, 7.5, 0}, {"92:100 (Insel/Felchen)", 92, 100, 6.5, 0},
				{"120:113 (Saibling-Kante)", 120, 113, 8.0, 0}, {"112:92 (Quappe-Loch)", 112, 92, 11.0, 0},
				{"75:113 (Schilfbucht Hecht)", 75, 113, 1.6, 0}, {"69:94 (West-Schilf Hecht)", 69, 94, 1.8, 0},
			},
			Methods: []matrixMethod{mBottomNightFish, mSpinSpiker, mSpinCrank, mSpinJerk},
		},
		{
			NameDE: "7. Bärensee", StatLoc: "梅德韦杰湖", LevelID: "level_007_grass_lake",
			Spots: []matrixSpot{
				{"55:31 (Goldschleie/Barbe)", 55, 31, 3.0, 0}, {"44:50 (Karpfen/Amur)", 44, 50, 3.2, 0},
				{"55:63 (Weißer Amur)", 55, 63, 2.8, 0}, {"79:77 (Güster-Bucht)", 79, 77, 2.2, 0},
				{"59:62 (Laube/Rotauge)", 59, 62, 1.8, 0}, {"44:55 (Schleie/Karausche)", 44, 55, 2.4, 0},
			},
			Methods: []matrixMethod{mFloatFly, mBottomCoconut16, mBottomCray14, mBottomWorm},
		},
		{
			NameDE: "8. Wolchow", StatLoc: "沃尔霍夫河", LevelID: "level_005_volhov",
			Spots: []matrixSpot{
				{"138:56 (Zope/Rotauge)", 138, 56, 3.5, 0}, {"105:92 (Aal/Quappe)", 105, 92, 4.0, 0},
				{"164:109 (Zobel/Zährte/Rapfen)", 164, 109, 4.5, 0}, {"75:65 (Zobel/Brachse)", 75, 65, 3.2, 0},
				{"29:47 (Zander-Loch)", 29, 47, 6.5, 0}, {"70:100 (Ladoga-Lachs)", 70, 100, 5.5, 0},
			},
			Methods: []matrixMethod{mFloatCaddis, mBottomGarlic, mBottomNightFish, mSpinSoturi},
		},
		{
			NameDE: "9. Siwerskyj Donez", StatLoc: "北顿涅茨河", LevelID: "level_013_sev_don",
			Spots: []matrixSpot{
				{"41:144 (Sib. Plötze)", 41, 144, 2.0, 0}, {"107:125 (Kutum/Stör)", 107, 125, 3.5, 0},
				{"121:88 (Schleie/Amur)", 121, 88, 2.2, 0}, {"163:111 (Seelaube/Hering)", 163, 111, 2.8, 0},
				{"95:140 (Krebs/Don-Kaulb.)", 95, 140, 2.4, 0}, {"57:141 (Sonnenbarsch/Hecht)", 57, 141, 2.0, 0},
			},
			Methods: []matrixMethod{mFloatBarley, mBottomWorm, mBottomCoconut16, mSpinJerk},
		},
		{
			NameDE: "10. Fluss Sura", StatLoc: "苏拉河", LevelID: "level_008_sura_river",
			Spots: []matrixSpot{
				{"29:99 (Rapfen-Strömung)", 29, 99, 3.5, 0}, {"81:32 (Marmor-/Silberkarpfen)", 81, 32, 4.5, 0},
				{"98:39 (Sichling/Sterlet)", 98, 39, 5.0, 0}, {"45:45 (Rotfeder/Rotauge)", 45, 45, 1.8, 0},
				{"140:91 (Karpfen-Arm)", 140, 91, 3.0, 0}, {"64:32 (Zander/Wels-Loch)", 64, 32, 7.5, 0},
			},
			Methods: []matrixMethod{mFloatCaddis, mBottomGrass20, mBottomMaybug, mSpinSoturi},
		},
		{
			NameDE: "11. Ladogasee", StatLoc: "拉多加湖", LevelID: "level_006_ladoga",
			Spots: []matrixSpot{
				{"61:63 (Zwergmaräne/Renke)", 61, 63, 6.0, 0}, {"27:45 (Vuoksi-Renke)", 27, 45, 5.5, 0},
				{"66:60 (Ripus/Zährte/Hecht)", 66, 60, 6.5, 0}, {"43:70 (Giebel/Karausche)", 43, 70, 2.0, 0},
				{"59:63 (Saibling-Kante)", 59, 63, 10.0, 0}, {"73:55 (Renke/Hecht)", 73, 55, 4.5, 0},
			},
			Methods: []matrixMethod{mFloatCaddis, mBottomCoconut16, mSpinSpiker, mSpinJerk},
		},
		{
			NameDE: "12. Bernstein-See", StatLoc: "琥珀湖", LevelID: "level_014_carp_lake",
			Spots: []matrixSpot{
				{"83:145 (Haupt-Karpfenspot)", 83, 145, 3.5, 0}, {"169:83 (Süd-Karpfen)", 169, 83, 3.8, 0},
				{"95:136 (Kurzclip 8m)", 95, 136, 2.6, 0}, {"64:94 (Geister-/Goldkarpfen)", 64, 94, 4.0, 0},
				{"40:132 (West-Bucht)", 40, 132, 2.5, 0}, {"132:147 (Nord-Kante)", 132, 147, 3.4, 0},
			},
			Methods: []matrixMethod{mBottomSalmonKrill, mBottomSpice12, mBottomCray14},
		},
		{
			NameDE: "13. Ladoga-Archipel", StatLoc: "拉多加湖群岛", LevelID: "level_011_ladoga_02",
			Spots: []matrixSpot{
				{"268:298 (Felchen-Bucht)", 268, 298, 8.0, 0}, {"242:345 (Lachs/Hecht)", 242, 345, 10.0, 0},
				{"251:317 (Balt. Stör/Saibling)", 251, 317, 14.0, 0}, {"351:268 (Ost-Schleppkante)", 351, 268, 12.0, 0},
				{"300:310 (Freiwasser-Schleppen)", 300, 310, 18.0, 0}, {"220:360 (Hecht-Schäre)", 220, 360, 4.5, 0},
			},
			Methods: []matrixMethod{mBottomWorm, mSpinMinnow140, mSpinCrank},
		},
		{
			NameDE: "14. Achtuba", StatLoc: "阿赫图巴河", LevelID: "level_009_ahtuba",
			Spots: []matrixSpot{
				{"60:112 (Wobla/Aral-Barbe)", 60, 112, 3.5, 0}, {"126:133 (Büffelfisch/Amur)", 126, 133, 3.0, 0},
				{"33:103 (Störe/Aral-Barbe)", 33, 103, 5.5, 0}, {"100:57 (Wels-Loch)", 100, 57, 9.0, 0},
				{"51:68 (Aral-Barbe-Kante)", 51, 68, 4.0, 0}, {"63:133 (Zobel/Zope/Hering)", 63, 133, 4.5, 0},
			},
			Methods: []matrixMethod{mFloatCaddis, mBottomCray14, mBottomLive, mSpinCrank},
		},
		{
			NameDE: "15. Kupfersee", StatLoc: "铜湖", LevelID: "level_018_moskitnoe",
			Spots: []matrixSpot{
				{"56:50 (Kohaku/Dinkelsbühler)", 56, 50, 2.8, 0}, {"55:61 (F1/Schleie)", 55, 61, 2.2, 0},
				{"67:57 (F1/Giebel/Schleie)", 67, 57, 2.0, 0}, {"47:44 (Koi-Bucht)", 47, 44, 3.0, 0},
				{"61:53 (Mitte/Barbe)", 61, 53, 2.6, 0}, {"46:46 (Koi-Steg)", 46, 46, 2.4, 0},
			},
			Methods: []matrixMethod{mBottomSpice12, mBottomStraw20, mBottomCoconut16},
		},
		{
			NameDE: "16. Untere Tunguska", StatLoc: "下通古斯卡河", LevelID: "level_015_tunguska",
			Spots: []matrixSpot{
				{"114:114 (Bach Äsche/Forelle)", 114, 114, 2.0, 0}, {"124:64 (Sib. Stör/Sterlet)", 124, 64, 7.5, 0},
				{"88:96 (Ostbrasse/Maräne)", 88, 96, 3.5, 0}, {"57:116 (Taimen/Bodenrenke)", 57, 116, 5.0, 0},
				{"95:187 (Dryagin-Saibling)", 95, 187, 8.0, 0}, {"44:127 (Prosopium/Nelma)", 44, 127, 4.0, 0},
			},
			Methods: []matrixMethod{mFloatCaddis, mBottomMaybug, mSpinPopper, mSpinHunter},
		},
		{
			NameDE: "17. Fluss Jama", StatLoc: "亚马河", LevelID: "level_016_yama",
			Spots: []matrixSpot{
				{"137:196 (Lenok/Masu-Lachs)", 137, 196, 2.5, 0}, {"95:158 (Ugui/Dolly-Varden)", 95, 158, 3.0, 0},
				{"206:193 (Brachymystax/Masu)", 206, 193, 2.8, 0}, {"264:183 (Saibling/Stichling)", 264, 183, 2.4, 0},
				{"188:200 (Masu/Königslachs)", 188, 200, 3.5, 0}, {"99:126 (Rotfeder/Saibling)", 99, 126, 2.6, 0},
			},
			Methods: []matrixMethod{mFloatBeetle, mSpinSpiker, mSpinSoturi},
		},
		{
			NameDE: "18. Europäisches Nordmeer", StatLoc: "挪威海", LevelID: "level_012_north_sea",
			Spots: []matrixSpot{
				{"Bank 34m (Flachbank)", 0, 0, 34, 34}, {"Bank 41m (Köhler/Schellf.)", 0, 0, 41, 41},
				{"Bank 55m (Heilbutt/Seewolf)", 0, 0, 55, 55}, {"Bank 80m (Schwertf./Thun)", 0, 0, 80, 80},
				{"Loch 120m (Rotbarsch/Leng)", 0, 0, 120, 120}, {"Loch 170m (Schw. Heilbutt)", 0, 0, 170, 170},
				{"Loch 215m (Tiefsee-Exoten)", 0, 0, 215, 215},
			},
			Methods: []matrixMethod{mSeaPilker, mSeaHunter1000, mSeaWorm},
		},
	}

	var report strings.Builder
	report.WriteString("# Vollständiger 18-Gewässer-Simulationstest (Säulen 1–4)\n\n")
	report.WriteString("Automatisierte Auswertung aller **18 Gewässer** (je **6–7 reale Spots** × **3–4 Angelmethoden** = exakte normierte Fangwahrscheinlichkeiten nach allen 5 Server-Stufen: `applyFishPaint`, `applyBiteGates`, `applyFishHotspot`, `applyBaitRules`, `applyEnvironment`).\n\n")

	totalScenarios := 0
	totalViolations := 0

	for _, w := range waters {
		report.WriteString(fmt.Sprintf("## %s (`%s`)\n\n", w.NameDE, w.StatLoc))
		report.WriteString("| Spot (Tiefe) | Methode & Köder | Top-Fangerwartung (exakte Anteile) | Plausibilität |\n")
		report.WriteString("|---|---|---|---|\n")

		scene := fishmaps.Scenes[w.LevelID]
		for _, sp := range w.Spots {
			wx := scene.OriginX + sp.HudX*5.0
			wz := scene.OriginZ + sp.HudZ*5.0

			for _, m := range w.Methods {
				totalScenarios++
				ts := time.Unix(worldDayEpochUnix+m.GameHour*realSecPerGameHour, 0)
				c := fishRollContext{
					loc:                 w.LevelID,
					rigType:             m.RigType,
					baits:               m.Baits,
					lureBait:            m.IsLure,
					hasPos:              sp.Bank == 0,
					x:                   wx,
					z:                   wz,
					depthCM:             m.DepthCM,
					measuredWaterDepthM: sp.WaterM,
					lureLayer:           m.LureLayer,
					lureSpeed:           m.LureSpeed,
					lureAction:          m.LureAction,
					onBoat:              m.OnBoat,
					boatKnown:           true,
					now:                 ts,
					weather:             fishingWeather{known: true, kind: fishingWeatherFewClouds, airTemp: 16},
					cache:               newFishingRollCache(),
				}
				if m.IsLure {
					c.lureMask = 0x400
				}
				r := dbFishRoll{s: s, c: c, strict: true, distribution: true}
				roster := r.loadRoster(ctx, w.LevelID)
				if sp.Bank > 0 && r.c.runtime != nil {
					r.c.runtime.chartKnown = true
					r.c.runtime.guideKnown = true
					r.c.runtime.guideSpot = sp.Bank
					r.c.runtime.spotPref, r.c.runtime.spotData = s.loadFishSpotPreference(ctx, w.StatLoc, &r.c)
				}
				// Ensure the matrix scenario's target depth is preserved if mask lookup missed.
				if sp.Bank == 0 && sp.WaterM > 0 && r.c.floatWaterDepthM() <= 0 {
					r.c.maskWaterDepthM = sp.WaterM
				}
				r.buildCandidates(ctx, roster)
				ok := r.applyGates(ctx)
				if ok {
					ok = r.applyBaitRules()
				}
				if ok {
					ok = r.applyEnvironment(ctx)
				}
				if ok && len(m.Baits) > 0 {
					ok = r.applyBaitPreferences(ctx, m.Baits[0])
				}

				type kv struct {
					k string
					w float64
				}
				var dist []kv
				sum := 0.0
				if ok {
					for i, fk := range r.keys {
						if r.wts[i] > 0 {
							dist = append(dist, kv{fk, r.wts[i]})
							sum += r.wts[i]
						}
					}
				}
				sort.Slice(dist, func(i, j int) bool { return dist[i].w > dist[j].w })

				// HARD BIOLOGICAL & REALISM ASSERTIONS ON EVERY SINGLE SCENARIO!
				var errs []string
				if sum <= 0 {
					errs = append(errs, "LEER (0 Fische)")
				}
				for _, x := range dist {
					pct := 100 * x.w / sum
					if w.StatLoc != "挪威海" && m.IsMetal && pureCoarseZeroLureSpecies[x.k] {
						errs = append(errs, fmt.Sprintf("VERBOTEN: %s (%.1f%%) auf Metallkunstköder", x.k, pct))
					}
					if w.StatLoc != "挪威海" && (m.IsPlant || m.IsWorm) && strictPredatorNoWormOrPlant[x.k] {
						errs = append(errs, fmt.Sprintf("VERBOTEN: %s (%.1f%%) auf Wurm/Pflanze", x.k, pct))
					}
					if w.StatLoc != "挪威海" && x.k == "eel" && m.GameHour >= 9 && m.GameHour < 19 {
						errs = append(errs, fmt.Sprintf("VERBOTEN: Aal tagsüber (%.1f%%)", pct))
					}
					if w.StatLoc == "廓里湖" && sp.WaterM < 2.5 && (x.k == "vendace" || x.k == "sig_kuor") && pct > 1.5 {
						errs = append(errs, fmt.Sprintf("FLACHWASSER-LECK: %s (%.1f%%) bei %.1fm", x.k, pct, sp.WaterM))
					}
					if w.StatLoc != "挪威海" && (x.k == "dreissena" || x.k == "freshwater_mussel") &&
						(m.Baits[0] == "c_roach_lf" || m.Baits[0] == "fish_pieces" || m.Baits[0] == "dough_garlic" || strings.HasPrefix(m.Baits[0], "boils_")) {
						errs = append(errs, fmt.Sprintf("VERBOTEN: Muschel %s (%.1f%%) auf %s", x.k, pct, m.Baits[0]))
					}
					if m.Baits[0] == "hm_pl_min_140f_001_hq" && (x.k == "a_grayling" || x.k == "os_grayling" || x.k == "zs_grayling") {
						errs = append(errs, fmt.Sprintf("VERBOTEN: Äsche %s (%.1f%%) auf 140mm Schleppwobbler", x.k, pct))
					}
				}
				// Specific Belaja Spiker #2 016 sanity assertion!
				if w.StatLoc == "白河" && m.Baits[0] == "spinnerbaits_2238" && sum > 0 {
					targetPct := 0.0
					zanderPct := 0.0
					for _, x := range dist {
						pct := 100 * x.w / sum
						switch x.k {
						case "riv_brown_trout", "a_grayling", "zs_grayling", "e.chub", "taimen", "asp", "perch", "s.orfe":
							targetPct += pct
						case "e.pikeperch":
							zanderPct += pct
						}
					}
					if targetPct < 70 {
						errs = append(errs, fmt.Sprintf("Belaja UL-Zielfische nur %.1f%% (<70%%)", targetPct))
					}
					if zanderPct > 5 {
						errs = append(errs, fmt.Sprintf("Belaja UL-Zander zu hoch %.1f%% (>5%%)", zanderPct))
					}
				}

				topParts := []string{}
				for i := 0; i < len(dist) && i < 5; i++ {
					pct := 100 * dist[i].w / sum
					if pct < 0.5 {
						continue
					}
					topParts = append(topParts, fmt.Sprintf("%s %.1f%%", labelOf(dist[i].k), pct))
				}
				topStr := strings.Join(topParts, ", ")
				if topStr == "" {
					topStr = "*(kein Biss)*"
				}
				status := "✅ OK"
				if len(errs) > 0 {
					status = "❌ " + strings.Join(errs, "; ")
					totalViolations++
					t.Errorf("[%s | %s | %s (%s)] %s | Top: %s",
						w.NameDE, sp.Label, m.Name, m.BaitLabel, strings.Join(errs, "; "), topStr)
				}
				report.WriteString(fmt.Sprintf("| %s (`%.1fm`) | %s · %s | %s | %s |\n",
					sp.Label, sp.WaterM, m.Name, m.BaitLabel, topStr, status))
			}
		}
		report.WriteString("\n")
	}

	report.WriteString(fmt.Sprintf("---\n**Gesamt:** `%d` getestete Spot×Methoden-Szenarien über alle 18 Gewässer, **Verstöße:** `%d`.\n",
		totalScenarios, totalViolations))

	if outPath := os.Getenv("RF4_AUDIT_REPORT_PATH"); outPath != "" {
		if err := os.WriteFile(outPath, []byte(report.String()), 0o644); err != nil {
			t.Fatalf("write audit report: %v", err)
		}
	}
	t.Logf("Completed %d spot-method scenarios across 18 waters (violations=%d)", totalScenarios, totalViolations)
}
