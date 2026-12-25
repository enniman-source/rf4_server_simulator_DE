package gameserver

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"math"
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

// TestDeepAll18WatersFullAudit runs an exhaustive ~9,000-scenario audit across ALL 18 waters:
//   - 17 freshwater waters × 21 spots (16 real hotspots + 5 true cold spots >= 25 m off hotspots) × 25 methods
//   - European North Sea × 15 spots (all 10 sonar banks + 5 cold open-sea depths) × 6 marine methods
//
// Gated behind RF4_DEEP_AUDIT=1 so routine `go test ./...` stays fast (~5s via the 405-scenario matrix).
func TestDeepAll18WatersFullAudit(t *testing.T) {
	if os.Getenv("RF4_DEEP_AUDIT") == "" {
		t.Skip("set RF4_DEEP_AUDIT=1 to run the exhaustive 9,000-scenario 18-water deep audit")
	}

	staticPath := filepath.Join("..", "..", "server_data", "static.sqlite3")
	db, err := store.OpenWithStatic(filepath.Join(t.TempDir(), "deep_audit18.db"), staticPath)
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

	deName := map[string]string{
		"a.sleeper": "Schläfergrundel", "a_catfish": "Amurwels", "a_char": "Seesaibling",
		"a_grayling": "Europ. Äsche", "a_omul": "Arkt. Maräne", "a_salmon": "Atl. Lachs",
		"a_smelt": "Regenbogenstint", "agar": "Alligatorhecht", "alb_barbel": "Albino-Barbe",
		"asp": "Rapfen", "b_bream": "Zope", "b_carp": "Schwarzer Amur", "b_gill": "Blauer Sonnenbarsch",
		"b_omul": "Baikal-Maräne", "barb_toni": "Sib. Bachschmerle", "barsch": "Steinschill", "beluga": "Beluga", "bh_carp": "Marmorkarpfen",
		"bl_buffalo": "Schw. Büffelfisch", "black_crappie": "Schw. Crappie", "bp_bass": "Augenfleckenbarsch",
		"bream": "Brachse", "bs_salmon": "Schwarzmeerforelle", "buffalo": "Großm. Büffelfisch",
		"burbot": "Quappe", "c.carp": "Karausche", "c.roach": "Rotauge", "c_barbel": "Barbe",
		"c_bleak": "Laube", "c_nase": "Nase", "carp": "Schuppenkarpfen", "carp_albino": "Albino-Karpfen",
		"carp_ghost": "Geister-Schuppi", "carp_red": "Goldkarpfen", "ch_catfish": "Gabelwels",
		"cha_herring": "Donauhering", "chan_m": "Mongol. Rotfeder", "chartus_kuoriius": "Kuori-Saibling",
		"chavycha": "Königslachs", "chir": "Gr. Bodenrenke", "chukuchan": "Chukuchan",
		"common_carp": "Wildkarpfen", "crawfish": "Flusskrebs", "crucian": "Giebel", "dace": "Hasel",
		"din_l_carp": "Dinkelsb. Zeilenkarpfen", "din_m_carp": "Dinkelsb. Spiegelkarpfen",
		"din_n_carp": "Dinkelsb. Lederkarpfen", "dr_char": "Dryagin-Saibling", "dreissena": "Wandermuschel",
		"e.chub": "Döbel", "e.pikeperch": "Zander", "e_bream": "Ostbrasse", "e_smelt": "Stint",
		"eel": "Aal", "fhcatfish": "Flachkopfwels", "freshwater_mussel": "Flussmuschel", "frog": "Grasfrosch",
		"fwdrum": "Süßwassertrommler", "g_carp": "Weißer Amur", "g_carp_albino": "Albino-Graskarpfen",
		"g_shad": "Amerik. Maifisch", "g_tench": "Goldschleie", "gc_smelt": "Seeforelle",
		"golets_lev": "Chereshnev Saibling", "golyan": "Sumpfelritze", "gorbusha": "Buckellachs",
		"gudgeon": "Gründling", "hi_utsri": "Hi Utsuri", "hs_bass": "Streifenbarsch",
		"k_herring": "Kasp. Hering", "k_salmon": "Kasp. Forelle", "karasekarp": "F1 Karpfen",
		"keta": "Keta-Lachs", "kijuch": "Silberlachs", "kohaku": "Kohaku", "kunja": "Japan. Saibling",
		"kutum": "Kutum", "kw_tench": "Kvolsdorfsky-Schleie", "l_carp": "Zeilkarpfen",
		"l_minnow": "See-Elritze", "l_salmon": "Ladoga-Lachs", "l_sturgeon": "Ladoga-Stör",
		"lenok_o": "Lenok", "lenok_t": "Brachymystax", "lm_b_bass": "Forellenbarsch",
		"m_carp": "Spiegelkarpfen", "m_carp_albino": "Albino-Spiegelkarpfen",
		"m_carp_ghost": "Geister-Spiegelkarpfen", "m_carp_red": "Gold. Spiegelkarpfen",
		"m_goshiki": "Goshiki", "malma": "Dolly-Varden", "midori_g": "Midori Goi",
		"mikija": "Kamtschatka-Forelle", "muksun": "Muksun", "n.pike": "Hecht", "n_asagi": "Narumi Asagi",
		"n_carp": "Lederkarpfen", "nelma": "Nelma", "nerka": "Rotlachs", "o_ogon": "Orenji Ogon",
		"onkor_m": "Masu-Lachs", "onkor_mg": "Masu-Lachs (Sessh.)", "os_grayling": "Ostsib. Äsche",
		"osetr_balt": "Baltischer Stör", "osetr_ship": "Glattdick", "p_sturgeon": "Persischer Stör",
		"palia_kr": "Klotzsaibling", "palia_lud": "Ludoga-Saibling", "peled": "Peledmaräne",
		"perch": "Flussbarsch", "pumps_sunfish": "Kürbiskernbarsch", "r_carp": "Gerahmter Spiegelkarpfen",
		"r_sturgeon": "Russischer Stör", "resfish": "Rotohr-Sonnenbarsch", "ripus": "Ripus-Maräne",
		"riv_brown_trout": "Bachforelle", "riv_rb_trout": "Regenbogenforelle", "rudd": "Rotfeder",
		"ruffe": "Kaulbarsch", "ruffe_n": "Don-Kaulbarsch", "s.bream": "Güster", "s.orfe": "Aland",
		"s_bass": "Streifenbarsch (S)", "s_carp": "Silberkarpfen", "s_freaks": "C2 SuperFreak",
		"sabrefish": "Sichling", "salvel_l": "Bachsaibling", "sevan_trout": "Sewan-Forelle",
		"sgar": "Knochenhecht", "sh_barbel": "Aral-Barbe", "shemaya": "Seelaube",
		"shemaya_cha": "Schwarzm.-Seelaube", "sig": "Felchen", "sig_black": "Schwarze Maräne",
		"sig_kuor": "Kuori-Felchen", "sig_ludoga": "Ludoga-Felchen", "sig_o_l": "Ladoga-Felchen",
		"sig_ostr": "Ostrog-Felchen", "sig_p": "Buckelmaräne", "sig_valaam": "Walaam-Felchen",
		"sig_vouksa": "Vuoksi-Renke", "sm_bass": "Schwarzbarsch", "sp_bass": "Gepunkt. Barsch",
		"st_sturgeon": "Sternhausen", "sterlet": "Sterlet", "stickleback_ninesp": "Neunst. Stichling",
		"stickleback_ss": "Süd. Stichling", "stickleback_threesp": "Dreist. Stichling",
		"sv_sig": "Swir-Felchen", "syb_elets": "Sib. Hasel", "syb_gudgeon": "Sib. Gründling",
		"syb_roach": "Tunguska-Rotauge", "syb_sterlet": "Sib. Sterlet", "syb_vendace": "Kl. Sib. Maräne",
		"taimen": "Taimen", "taran": "Sib. Plötze", "tench": "Schleie", "tiulka": "Tjulka",
		"trib_h": "Ugui", "tugun": "Tugun", "v_bream": "Zährte", "valyok": "Prosopium",
		"vendace": "Zwergmaräne", "vjun": "Schlammpeitzger", "vobla": "Wobla", "vyrezub": "Schwarzm.-Kutum",
		"w_catfish": "Wels", "w_catfish_a": "Albino-Wels", "wa_bream": "Zobel", "walleye": "Walleye",
		"warm": "Warmouth", "wfish": "Weißlachs", "wh_bass": "Weißbarsch", "white_crappie": "Weißer Crappie",
		"yotsushiro": "Yotsushiro", "zs_grayling": "Arkt. Äsche", "zs_sturgeon": "Sib. Stör",
		// Marine
		"alfonsino": "Alfonsino", "ambl_h": "Sternrochen", "atl_cod": "Atl. Kabeljau",
		"b_scabbardfish": "Schw. Degenfisch", "c_squid": "Gem. Kalmar", "centroloph_n": "Schwarzfisch",
		"coalfish": "Köhler", "conger_c": "Meeraal", "coryph_h": "Goldmakrele",
		"ershovatka": "Kliesche", "halibut_b": "Schw. Heilbutt", "halibut_w": "Heilbutt",
		"himant_g": "Tiefsee-Angler", "hippoglos_p": "Doggerscharbe (P)", "katran": "Dornhai", "lamna_n": "Heringshai",
		"lampris_g": "Gotteslachs", "lh_kambala": "Doggerscharbe", "lophius_p": "Seeteufel",
		"m_molva": "Gew. Leng", "m_scorpius": "Seeskorpion", "m_zubatka": "Gefl. Seewolf",
		"makrel": "Makrele", "menek": "Lumb", "merlang": "Wittling", "merluza": "Seehecht",
		"molva": "Blauleng", "mytilus_ed": "Miesmuschel", "p_zubatka": "Gestr. Seewolf",
		"piksha": "Schellfisch", "pinagor": "Seehase", "pollachius": "Steinköhler",
		"polyprion": "Wrackbarsch", "poutassou": "Blauer Wittling", "red_fish": "Kl. Rotbarsch",
		"s_saurus": "Makrelenhecht", "sardina_p": "Europ. Sardine", "sea_kambala": "Scholle",
		"sebastes_m": "Tiefenrotbarsch", "sebastes_n": "Rotbarsch", "somniosus_m": "Grönlandhai",
		"thynnus_t": "Blaufl.-Thunfisch", "turbot": "Steinbutt", "x_gladius": "Schwertfisch",
		"zoarces_v": "Aalmutter",
	}
	labelOf := func(fk string) string {
		if n, ok := deName[fk]; ok {
			return n
		}
		return fk
	}

	type deepMethod struct {
		ID         string
		Group      string
		Name       string
		RigType    int64
		Baits      []string
		DepthCM    int64 // -1 means bottom-10cm for float
		LureLayer  float64
		LureSpeed  int64
		LureAction string
		OnBoat     bool
		GameHour   int64
		IsLure     bool
		IsMetal    bool
		IsPlant    bool
		IsWorm     bool
		IsNight    bool
	}

	fwMethods := []deepMethod{
		// Pose / Match (5)
		{ID: "pose_top", Group: "Pose", Name: "Pose Oberfl. 25cm (Fliege)", RigType: 1, Baits: []string{"fly"}, DepthCM: 25, GameHour: 13},
		{ID: "pose_mid_larva", Group: "Pose", Name: "Pose Mittelw. 80cm (Köcherfl.)", RigType: 1, Baits: []string{"caddisfly"}, DepthCM: 80, GameHour: 10},
		{ID: "pose_mid_barley", Group: "Pose", Name: "Pose Mittelw. 90cm (Perlgraupen)", RigType: 1, Baits: []string{"porridge_pearl_barley"}, DepthCM: 90, GameHour: 10, IsPlant: true},
		{ID: "pose_bed_blood", Group: "Pose", Name: "Pose Grundnah (Zuckmückenl.)", RigType: 1, Baits: []string{"bloodworm"}, DepthCM: -1, GameHour: 10, IsWorm: true},
		{ID: "match_insect", Group: "Pose", Name: "Match 70cm (Mistkäfer+Grille)", RigType: 3, Baits: []string{"dorbeetle", "cricket"}, DepthCM: 70, GameHour: 12},
		// Grund / Feeder (8)
		{ID: "grund_worm", Group: "Grund", Name: "Grund Kompostwurm (Nacht)", RigType: 12, Baits: []string{"muckworm"}, GameHour: 22, IsWorm: true, IsNight: true},
		{ID: "grund_nc", Group: "Grund", Name: "Grund Tauwurm (Nacht)", RigType: 12, Baits: []string{"vypolzok_01"}, GameHour: 22, IsWorm: true, IsNight: true},
		{ID: "grund_garlic", Group: "Grund", Name: "Grund Knoblauchteig", RigType: 12, Baits: []string{"dough_garlic"}, GameHour: 22, IsPlant: true, IsNight: true},
		{ID: "grund_honey", Group: "Grund", Name: "Grund Honigteig", RigType: 12, Baits: []string{"dough_honey"}, GameHour: 10, IsPlant: true},
		{ID: "grund_potato", Group: "Grund", Name: "Grund Kartoffelwürfel", RigType: 12, Baits: []string{"potato"}, GameHour: 11, IsPlant: true},
		{ID: "grund_fish_day", Group: "Grund", Name: "Grund Fischfetzen (Tag)", RigType: 12, Baits: []string{"fish_pieces"}, GameHour: 12},
		{ID: "grund_fish_night", Group: "Grund", Name: "Grund Fischfetzen (Nacht)", RigType: 12, Baits: []string{"fish_pieces"}, GameHour: 23, IsNight: true},
		{ID: "grund_live", Group: "Grund", Name: "Grund Köderfisch (Rotauge)", RigType: 12, Baits: []string{"c_roach_lf"}, GameHour: 22, IsNight: true},
		// Karpfen-Haarrig (5)
		{ID: "carp_coco16", Group: "Karpfen", Name: "Karpfen Kokos&Sahne 16 Pop-Up", RigType: 17, Baits: []string{"boils_op_cc_pu16"}, GameHour: 10, IsPlant: true},
		{ID: "carp_spice12", Group: "Karpfen", Name: "Karpfen Gewürzmisch. 12 Pop-Up", RigType: 17, Baits: []string{"boils_sb_sm_pu12"}, GameHour: 10, IsPlant: true},
		{ID: "carp_salkrill", Group: "Karpfen", Name: "Karpfen Lachs 20 + Krill 25", RigType: 17, Baits: []string{"boils_op_sal20", "plt_op_fkp25"}, GameHour: 12},
		{ID: "carp_tiger", Group: "Karpfen", Name: "Karpfen Tigernuss", RigType: 17, Baits: []string{"hvz_t_nuts"}, GameHour: 11, IsPlant: true},
		{ID: "carp_grass20", Group: "Karpfen", Name: "Karpfen Frühlingskr. 20 Pop-Up", RigType: 17, Baits: []string{"boils_mm_sh_pu20"}, GameHour: 11, IsPlant: true},
		// Spinn / Casting / Jig / Wacky (8) — with realistic live-client LureDepthCM (5-30 cm shallow retrieves!)
		{ID: "spin_ul", Group: "Spin", Name: "Spin UL (Spiker #2 016)", RigType: 5, Baits: []string{"spinnerbaits_2238"}, DepthCM: 10, LureLayer: 0.08, LureSpeed: 18, LureAction: "steady", GameHour: 11, IsLure: true, IsMetal: true},
		{ID: "spin_spoon", Group: "Spin", Name: "Spin Blinker (Soturi 22g)", RigType: 5, Baits: []string{"spoon_lures_1852"}, DepthCM: 25, LureLayer: 0.35, LureSpeed: 22, LureAction: "steady", GameHour: 11, IsLure: true, IsMetal: true},
		{ID: "cast_crank", Group: "Cast", Name: "Cast Wobbler (Wooden Crank 65S)", RigType: 5, Baits: []string{"hm_crank_65s_hq"}, DepthCM: 30, LureLayer: 0.35, LureSpeed: 20, LureAction: "steady", OnBoat: true, GameHour: 10, IsLure: true, IsMetal: true},
		{ID: "cast_troll140", Group: "Cast", Name: "Cast Schleppen (Balsa Minnow 140F)", RigType: 5, Baits: []string{"hm_pl_min_140f_001_hq"}, DepthCM: 150, LureLayer: 0.45, LureSpeed: 18, LureAction: "steady", OnBoat: true, GameHour: 10, IsLure: true, IsMetal: true},
		{ID: "cast_popper", Group: "Cast", Name: "Cast Topwater (Orig Popper 4)", RigType: 5, Baits: []string{"topwater_1928"}, DepthCM: 5, LureLayer: 0.03, LureSpeed: 20, LureAction: "walk_dog", GameHour: 11, IsLure: true, IsMetal: true},
		{ID: "cast_jerk", Group: "Cast", Name: "Cast Jerkbait (Ripper Jerk F7)", RigType: 5, Baits: []string{"jerkbaits_1148"}, DepthCM: 25, LureLayer: 0.25, LureSpeed: 22, LureAction: "twitch", GameHour: 10, IsLure: true, IsMetal: true},
		{ID: "jig_craw", Group: "Jig", Name: "Jig-Montage (Perfect Craw 3.5)", RigType: 8, Baits: []string{"softplastic_2610"}, DepthCM: 180, LureLayer: 0.88, LureSpeed: 18, LureAction: "jig_step", GameHour: 12, IsLure: true},
		{ID: "wacky_worm", Group: "Jig", Name: "Wacky-Montage (Nasty Worm 4.5)", RigType: 11, Baits: []string{"wacky_worm_1446"}, DepthCM: 90, LureLayer: 0.55, LureSpeed: 14, LureAction: "twitch", GameHour: 11, IsLure: true},
	}

	seaMethods := []deepMethod{
		{ID: "sea_pilk_light", Group: "Pilken", Name: "Pilken leicht (Jiggmeister 110)", RigType: 50, Baits: []string{"pilkerlures_2630"}, LureLayer: 0.85, LureSpeed: 20, LureAction: "jig_step", OnBoat: true, GameHour: 12, IsLure: true},
		{ID: "sea_pilk_heavy", Group: "Tiefsee", Name: "Tiefsee-Pilker (Hunter 1000 + Squid)", RigType: 50, Baits: []string{"pilkerlures_2691", "okt_21094_3"}, LureLayer: 0.90, LureSpeed: 18, LureAction: "jig_step", OnBoat: true, GameHour: 12, IsLure: true},
		{ID: "sea_worm", Group: "Paternoster", Name: "Paternoster (Seeringelwurm)", RigType: 50, Baits: []string{"fb_nereis"}, LureLayer: 0.95, OnBoat: true, GameHour: 12},
		{ID: "sea_fillet", Group: "Naturköder", Name: "Tiefsee-Filet (Makrelenfilet)", RigType: 50, Baits: []string{"fb_bf_makrel"}, LureLayer: 0.92, OnBoat: true, GameHour: 12},
		{ID: "sea_deadbait", Group: "Naturköder", Name: "Totköderfisch (Tote Makrele)", RigType: 50, Baits: []string{"fb_d_makrel"}, LureLayer: 0.92, OnBoat: true, GameHour: 12},
		{ID: "sea_soft", Group: "Gummi", Name: "Meeres-Gummi (Flying Worm 200)", RigType: 50, Baits: []string{"sw_21152_2"}, LureLayer: 0.85, LureSpeed: 18, LureAction: "jig_step", OnBoat: true, GameHour: 12, IsLure: true},
	}

	type waterDef struct {
		Num     int
		NameDE  string
		StatLoc string
		LevelID string
	}
	allWaters := []waterDef{
		{1, "Moskito-See", "克马羚诺也湖", "level_001_lake"},
		{2, "Elk Lake", "埃尔克湖", "level_019_american_pond"},
		{3, "Windenbach", "惟有诺克河", "level_002_kirzah_river"},
		{4, "Alte Festung", "旧奥斯特罗格湖", "level_004_torfyanoe_ozero"},
		{5, "Fluss Belaja", "白河", "level_010_belaya"},
		{6, "Kuori", "廓里湖", "level_003_viiveri_lake"},
		{7, "Bärensee", "梅德韦杰湖", "level_007_grass_lake"},
		{8, "Wolchow", "沃尔霍夫河", "level_005_volhov"},
		{9, "Siwerskyj Donez", "北顿涅茨河", "level_013_sev_don"},
		{10, "Fluss Sura", "苏拉河", "level_008_sura_river"},
		{11, "Ladogasee", "拉多加湖", "level_006_ladoga"},
		{12, "Bernstein-See", "琥珀湖", "level_014_carp_lake"},
		{13, "Ladoga-Archipel", "拉多加湖群岛", "level_011_ladoga_02"},
		{14, "Achtuba", "阿赫图巴河", "level_009_ahtuba"},
		{15, "Kupfersee", "铜湖", "level_018_moskitnoe"},
		{16, "Untere Tunguska", "下通古斯卡河", "level_015_tunguska"},
		{17, "Fluss Jama", "亚马河", "level_016_yama"},
		{18, "Europäisches Nordmeer", "挪威海", "level_012_north_sea"},
	}

	type auditSpot struct {
		Label  string
		WX, WZ float64
		DepthM float64
		IsCold bool
		Bank   int // >0 for North Sea bank
	}

	// Helper: extract 16 spatially distinct real hotspots + 5 true cold spots (>=25m from all hotspots)
	// directly from fish_paint + fish_water_mask!
	selectSpots := func(w waterDef) []auditSpot {
		if w.StatLoc == "挪威海" {
			var out []auditSpot
			for _, b := range []int{34, 41, 55, 65, 75, 80, 120, 155, 170, 215} {
				out = append(out, auditSpot{Label: fmt.Sprintf("Bank/Loch %dm", b), DepthM: float64(b), Bank: b})
			}
			for _, d := range []float64{28, 48, 95, 140, 195} {
				out = append(out, auditSpot{Label: fmt.Sprintf("Kalt-Freiwasser %.0fm", d), DepthM: d, IsCold: true, Bank: 0})
			}
			return out
		}
		scene := fishmaps.Scenes[w.LevelID]
		type pt struct {
			X, Z float64
			Cnt  int
		}
		// Count hotspot frequency per 8m grid cell across all species on this lake.
		cellHits := map[[2]int]int{}
		var allHS [][2]float64
		rows, err := db.SQL.QueryContext(ctx,
			`SELECT zone_fixed_points_json FROM fish_paint WHERE loc=? AND enabled=1 AND zone_fixed_points_json <> '[]'`,
			w.StatLoc)
		if err != nil {
			t.Fatalf("query fish_paint %s: %v", w.StatLoc, err)
		}
		for rows.Next() {
			var js string
			if rows.Scan(&js) == nil {
				var pts []struct {
					X float64 `json:"x"`
					Z float64 `json:"z"`
				}
				if json.Unmarshal([]byte(js), &pts) == nil {
					for _, p := range pts {
						if p.X == 0 && p.Z == 0 {
							continue
						}
						allHS = append(allHS, [2]float64{p.X, p.Z})
						gx := int(math.Floor(p.X / 8.0))
						gz := int(math.Floor(p.Z / 8.0))
						cellHits[[2]int{gx, gz}]++
					}
				}
			}
		}
		rows.Close()

		// Load water cells with real depth.
		type wcell struct {
			WX, WZ, Depth float64
			Hits          int
			MinDistHS     float64
		}
		var cells []wcell
		wrows, err := db.SQL.QueryContext(ctx,
			`SELECT gx, gz, depth FROM fish_water_mask WHERE loc=? AND depth > 0`, w.StatLoc)
		if err != nil {
			t.Fatalf("query fish_water_mask %s: %v", w.StatLoc, err)
		}
		for wrows.Next() {
			var gx, gz int
			var depth float64
			if wrows.Scan(&gx, &gz, &depth) == nil {
				wx, wz := float64(gx)*8.0+4.0, float64(gz)*8.0+4.0
				hits := cellHits[[2]int{gx, gz}]
				md := 9999.0
				for _, h := range allHS {
					d := math.Hypot(wx-h[0], wz-h[1])
					if d < md {
						md = d
					}
				}
				cells = append(cells, wcell{WX: wx, WZ: wz, Depth: depth, Hits: hits, MinDistHS: md})
			}
		}
		wrows.Close()

		// Pick 16 spatially spread hotspots (most species hits first, >= 16m apart; relax spacing if tiny pond).
		hotCands := make([]wcell, 0, len(cells))
		for _, c := range cells {
			if c.Hits > 0 {
				hotCands = append(hotCands, c)
			}
		}
		sort.Slice(hotCands, func(i, j int) bool {
			if hotCands[i].Hits != hotCands[j].Hits {
				return hotCands[i].Hits > hotCands[j].Hits
			}
			return hotCands[i].Depth > hotCands[j].Depth
		})
		var chosen []auditSpot
		for _, minGap := range []float64{24.0, 14.0, 8.0} {
			for _, c := range hotCands {
				if len(chosen) >= 16 {
					break
				}
				far := true
				for _, ex := range chosen {
					if math.Hypot(c.WX-ex.WX, c.WZ-ex.WZ) < minGap {
						far = false
						break
					}
				}
				if far {
					hx := int(math.Round((c.WX - scene.OriginX) / 5.0))
					hz := int(math.Round((c.WZ - scene.OriginZ) / 5.0))
					chosen = append(chosen, auditSpot{
						Label:  fmt.Sprintf("HS %d:%d (%.1fm, %d Arten)", hx, hz, c.Depth, c.Hits),
						WX:     c.WX,
						WZ:     c.WZ,
						DepthM: c.Depth,
					})
				}
			}
		}

		// Pick 5 spatially spread COLD spots (>= 25m from ALL hotspots, sorted by MinDistHS desc).
		coldCands := make([]wcell, 0)
		for _, c := range cells {
			if c.MinDistHS >= 25.0 {
				coldCands = append(coldCands, c)
			}
		}
		sort.Slice(coldCands, func(i, j int) bool { return coldCands[i].MinDistHS > coldCands[j].MinDistHS })
		var coldChosen []auditSpot
		for _, minGap := range []float64{30.0, 14.0, 6.0} {
			for _, c := range coldCands {
				if len(coldChosen) >= 5 {
					break
				}
				far := true
				for _, ex := range coldChosen {
					if math.Hypot(c.WX-ex.WX, c.WZ-ex.WZ) < minGap {
						far = false
						break
					}
				}
				if far {
					hx := int(math.Round((c.WX - scene.OriginX) / 5.0))
					hz := int(math.Round((c.WZ - scene.OriginZ) / 5.0))
					coldChosen = append(coldChosen, auditSpot{
						Label:  fmt.Sprintf("KALT %d:%d (%.1fm, %.0fm Abseits)", hx, hz, c.Depth, c.MinDistHS),
						WX:     c.WX,
						WZ:     c.WZ,
						DepthM: c.Depth,
						IsCold: true,
					})
				}
			}
		}
		return append(chosen, coldChosen...)
	}

	var report strings.Builder
	report.WriteString("# Tiefen-Audit aller 18 Gewässer (Hotspots + Kalte Spots × Alle Angelmethoden)\n\n")

	type anomalyEntry struct {
		Water, Spot, Method, Code, Detail, Top string
	}
	var anomalies []anomalyEntry
	anomalyCounts := map[string]int{}
	totalScenarios := 0
	totalEmpty := 0
	totalHotspots := 0
	totalColdspots := 0

	// Per-method aggregate summary across each water (so the report is both super readable AND exhaustive!)
	for _, w := range allWaters {
		spots := selectSpots(w)
		methods := fwMethods
		if w.StatLoc == "挪威海" {
			methods = seaMethods
		}
		hotN, coldN := 0, 0
		for _, sp := range spots {
			if sp.IsCold {
				coldN++
			} else {
				hotN++
			}
		}
		totalHotspots += hotN
		totalColdspots += coldN

		report.WriteString(fmt.Sprintf("## %d. %s (`%s`) — %d Hotspots + %d Kalte Spots × %d Methoden\n\n",
			w.Num, w.NameDE, w.StatLoc, hotN, coldN, len(methods)))

		// Aggregate top species per method across hotspots vs cold spots
		type mAgg struct {
			hotSum   map[string]float64
			hotN     int
			hotZero  int
			coldSum  map[string]float64
			coldN    int
			coldZero int
			issues   []string
		}
		aggs := make([]*mAgg, len(methods))
		for i := range methods {
			aggs[i] = &mAgg{hotSum: map[string]float64{}, coldSum: map[string]float64{}}
		}

		waterAnom := 0
		for _, sp := range spots {
			for mi, m := range methods {
				totalScenarios++
				depthCM := m.DepthCM
				if depthCM < 0 {
					depthCM = int64(math.Max(20, math.Round(sp.DepthM*100-10)))
				}
				ts := time.Unix(worldDayEpochUnix+m.GameHour*realSecPerGameHour, 0)
				c := fishRollContext{
					loc:                 w.LevelID,
					rigType:             m.RigType,
					baits:               m.Baits,
					lureBait:            m.IsLure,
					hasPos:              w.StatLoc != "挪威海",
					x:                   sp.WX,
					z:                   sp.WZ,
					depthCM:             depthCM,
					measuredWaterDepthM: sp.DepthM,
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
				if w.StatLoc == "挪威海" && r.c.runtime != nil {
					if sp.Bank > 0 {
						r.c.runtime.chartKnown = true
						r.c.runtime.guideKnown = true
						r.c.runtime.guideSpot = sp.Bank
						r.c.runtime.spotPref, r.c.runtime.spotData = s.loadFishSpotPreference(ctx, w.StatLoc, &r.c)
					} else {
						r.c.runtime.chartKnown = true
						r.c.runtime.guideKnown = false
						r.c.runtime.guideSpot = 0
						r.c.runtime.spotPref, r.c.runtime.spotData = map[string]float64{}, false
					}
					r.c.spotEnv.DepthM = sp.DepthM
				}
				if w.StatLoc != "挪威海" && sp.DepthM > 0 && r.c.floatWaterDepthM() <= 0 {
					r.c.maskWaterDepthM = sp.DepthM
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

				ag := aggs[mi]
				if sp.IsCold {
					ag.coldN++
					if sum <= 0 {
						ag.coldZero++
					} else {
						for _, x := range dist {
							ag.coldSum[x.k] += 100 * x.w / sum
						}
					}
				} else {
					ag.hotN++
					if sum <= 0 {
						ag.hotZero++
					} else {
						for _, x := range dist {
							ag.hotSum[x.k] += 100 * x.w / sum
						}
					}
				}

				// Top-4 string
				var topP []string
				for i := 0; i < len(dist) && i < 4; i++ {
					pct := 100 * dist[i].w / sum
					if pct >= 0.8 {
						topP = append(topP, fmt.Sprintf("%s %.1f%%", labelOf(dist[i].k), pct))
					}
				}
				topStr := strings.Join(topP, ", ")
				if topStr == "" {
					topStr = "(0 Fische)"
				}

				addAnom := func(code, detail string) {
					anomalyCounts[code]++
					waterAnom++
					anomalies = append(anomalies, anomalyEntry{w.NameDE, sp.Label, m.Name, code, detail, topStr})
					if len(ag.issues) < 3 {
						ag.issues = append(ag.issues, code+": "+detail)
					}
				}

				if sum <= 0 {
					totalEmpty++
					// Empty is ONLY expected when a specialist method has zero matching species on that lake
					// (e.g. Jerkbait on Copper Lake/Bear Lake/Amber Lake where there are NO pike; Grass20 on lakes without silver/bighead/grass carp;
					//  Carp boilies on Elk Lake/Yama where there are NO carp/tench/crucian).
					// Record it separately as EMPTY_POOL so we can inspect EVERY single empty method!
					anomalyCounts["EMPTY:"+w.NameDE+":"+m.ID]++
					continue
				}

				for _, x := range dist {
					pct := 100 * x.w / sum
					if w.StatLoc != "挪威海" {
						if m.IsMetal && pureCoarseZeroLureSpecies[x.k] {
							addAnom("COARSE_ON_METAL", fmt.Sprintf("%s %.1f%%", x.k, pct))
						}
						if (m.ID == "jig_craw" || m.ID == "wacky_worm") && pureCoarseZeroLureSpecies[x.k] {
							addAnom("COARSE_ON_JIG_WACKY", fmt.Sprintf("%s %.1f%%", x.k, pct))
						}
						if (m.IsPlant || m.IsWorm) && strictPredatorNoWormOrPlant[x.k] {
							addAnom("PREDATOR_ON_PLANT_WORM", fmt.Sprintf("%s %.1f%%", x.k, pct))
						}
						if m.IsPlant && predatorNoPlantOrDough[x.k] {
							addAnom("PREDATOR_ON_PLANT", fmt.Sprintf("%s %.1f%%", x.k, pct))
						}
						if x.k == "eel" && m.GameHour >= 9 && m.GameHour < 19 {
							addAnom("DAYTIME_EEL", fmt.Sprintf("Aal %.1f%%", pct))
						}
						if (x.k == "dreissena" || x.k == "freshwater_mussel") &&
							(m.ID == "grund_live" || m.ID == "grund_fish_day" || m.ID == "grund_fish_night" ||
								m.ID == "grund_garlic" || m.ID == "grund_honey" || m.ID == "grund_potato" ||
								strings.HasPrefix(m.ID, "carp_") || m.ID == "pose_top") {
							addAnom("BIVALVE_BAD_BAIT", fmt.Sprintf("%s %.1f%%", x.k, pct))
						}
						if m.ID == "grund_fish_night" && x.k == "perch" && pct > 15.0 {
							addAnom("PERCH_NIGHT_FISH_PIECES", fmt.Sprintf("Flussbarsch %.1f%% nachts auf Fischfetzen", pct))
						}
						if m.ID == "grund_fish_day" && x.k == "perch" && pct > 25.0 {
							addAnom("PERCH_DAY_FISH_PIECES", fmt.Sprintf("Flussbarsch %.1f%% tags auf Fischfetzen", pct))
						}
						if sp.DepthM < 2.5 && pelagicColdwaterZeroShallow[x.k] && !(x.k == "sig_p" && (w.StatLoc == "白河" || w.StatLoc == "下通古斯卡河")) && pct > 0.5 {
							addAnom("SHALLOW_PELAGIC_LEAK", fmt.Sprintf("%s %.1f%% bei %.1fm", x.k, pct, sp.DepthM))
						}
						if m.ID == "cast_troll140" && (x.k == "a_grayling" || x.k == "os_grayling" || x.k == "zs_grayling") {
							addAnom("GRAYLING_ON_140MM", fmt.Sprintf("%s %.1f%%", x.k, pct))
						}
						if m.ID == "cast_jerk" && (x.k == "perch" || x.k == "e.chub" || x.k == "s.orfe" || x.k == "a_grayling") {
							addAnom("SMALLFISH_ON_JERK", fmt.Sprintf("%s %.1f%%", x.k, pct))
						}
						if m.ID == "carp_salkrill" && (x.k == "c.roach" || x.k == "s.bream" || x.k == "rudd" || x.k == "crucian" || x.k == "c.carp" || ulSmallLureSpecies[x.k]) && pct > 1.0 {
							addAnom("PANFISH_OR_WHITEFISH_ON_BIG_FISH_BOILIE", fmt.Sprintf("%s %.1f%%", x.k, pct))
						}
						if (m.ID == "grund_fish_day" || m.ID == "grund_fish_night") && (x.k == "m_carp" || x.k == "karasekarp" || x.k == "carp" || x.k == "c.carp" || x.k == "crucian") {
							addAnom("CARP_ON_FISH_PIECES", fmt.Sprintf("%s %.1f%%", x.k, pct))
						}
						if m.ID == "carp_tiger" && (x.k == "dace" || x.k == "trib_h" || x.k == "c.roach" || x.k == "c_bleak") {
							addAnom("SMALLFISH_ON_TIGERNUT", fmt.Sprintf("%s %.1f%%", x.k, pct))
						}
					}
				}
			}
		}

		// Write clean per-water method table (Hotspot average vs Cold-Spot average!)
		report.WriteString("| Methode & Köder | Ø Hotspots (Top-Arten) | Ø Kalte Spots (Top-Arten) | Leer (HS/Kalt) | Auffälligkeiten |\n")
		report.WriteString("|---|---|---|---|---|\n")
		fmtTop := func(m map[string]float64, n int) string {
			if n == 0 || len(m) == 0 {
				return "*(kein Biss)*"
			}
			type kv struct {
				k string
				v float64
			}
			var arr []kv
			for k, v := range m {
				arr = append(arr, kv{k, v / float64(n)})
			}
			sort.Slice(arr, func(i, j int) bool { return arr[i].v > arr[j].v })
			var parts []string
			for i := 0; i < len(arr) && i < 4; i++ {
				if arr[i].v >= 1.0 {
					parts = append(parts, fmt.Sprintf("%s %.1f%%", labelOf(arr[i].k), arr[i].v))
				}
			}
			if len(parts) == 0 {
				return "*(kein Biss)*"
			}
			return strings.Join(parts, ", ")
		}
		for mi, m := range methods {
			ag := aggs[mi]
			hotStr := fmtTop(ag.hotSum, ag.hotN-ag.hotZero)
			coldStr := fmtTop(ag.coldSum, ag.coldN-ag.coldZero)
			flagStr := "✅ OK"
			if len(ag.issues) > 0 {
				flagStr = "⚠️ " + strings.Join(ag.issues, "; ")
			} else if ag.hotZero == ag.hotN && ag.coldZero == ag.coldN {
				flagStr = "ℹ️ keine Zielart im Gewässer"
			}
			report.WriteString(fmt.Sprintf("| %s | %s | %s | %d/%d | %s |\n",
				m.Name, hotStr, coldStr, ag.hotZero, ag.coldZero, flagStr))
		}
		report.WriteString("\n")
		t.Logf("[%2d. %-22s] spots=%d (%d HS + %d Cold) × %d methods | anomalies=%d",
			w.Num, w.NameDE, len(spots), hotN, coldN, len(methods), waterAnom)
	}

	// Summary of all anomalies by code
	report.WriteString("---\n## Gesamtauswertung & Anomalie-Zusammenfassung\n\n")
	report.WriteString(fmt.Sprintf("- **Gesamtszenarien:** `%d` (`%d` Hotspots + `%d` Kalte Spots über alle 18 Gewässer)\n",
		totalScenarios, totalHotspots, totalColdspots))
	report.WriteString(fmt.Sprintf("- **Biologische/Realismus-Verstöße:** `%d`\n", len(anomalies)))
	report.WriteString(fmt.Sprintf("- **Leere Kombinationen (z. B. Jerkbait ohne Hecht im Gewässer):** `%d`\n\n", totalEmpty))

	var codes []string
	for k := range anomalyCounts {
		if !strings.HasPrefix(k, "EMPTY:") {
			codes = append(codes, k)
		}
	}
	sort.Strings(codes)
	for _, c := range codes {
		t.Logf("ANOMALY CODE %-28s : %d", c, anomalyCounts[c])
		report.WriteString(fmt.Sprintf("- `%s`: **%d**\n", c, anomalyCounts[c]))
	}

	// Also log top EMPTY methods per water so we spot any broken method immediately!
	var emptyKeys []string
	for k := range anomalyCounts {
		if strings.HasPrefix(k, "EMPTY:") {
			emptyKeys = append(emptyKeys, k)
		}
	}
	sort.Strings(emptyKeys)
	report.WriteString("\n### Methoden mit 0 Bissen pro Gewässer (Prüfung auf fehlende Zielarten vs. Bug)\n\n")
	for _, k := range emptyKeys {
		report.WriteString(fmt.Sprintf("- `%s`: %d Spots\n", strings.TrimPrefix(k, "EMPTY:"), anomalyCounts[k]))
	}

	if outPath := os.Getenv("RF4_DEEP_AUDIT_REPORT"); outPath != "" {
		if err := os.WriteFile(outPath, []byte(report.String()), 0o644); err != nil {
			t.Fatalf("write deep audit report: %v", err)
		}
	}
	if len(anomalies) > 0 {
		t.Errorf("Deep audit found %d realism/biological anomalies across %d scenarios (see report for full breakdown)",
			len(anomalies), totalScenarios)
	}
}
