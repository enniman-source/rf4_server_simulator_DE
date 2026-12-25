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
	"rf4server/internal/store"
)

// TestBelayaExhaustiveFullGridAudit tests Fluss Belaja (白河) across ALL 29 spots
// (24 verified rf4-stat.com/rf4-spots.de + user-fished coordinates + 5 cold spots)
// × 74 methods/depths (every float depth, every bottom/carp rig, every spinner/spoon/
// wobbler/popper/mouse/jig at realistic live-client 5cm-180cm swim depths) and exports
// structured JSON for Excel (.xlsx) workbook generation.
func TestBelayaExhaustiveFullGridAudit(t *testing.T) {
	if os.Getenv("RF4_BELAYA_AUDIT") == "" {
		t.Skip("set RF4_BELAYA_AUDIT=1 to run the exhaustive Belaya 29-spot × 74-method audit")
	}

	staticPath := filepath.Join("..", "..", "server_data", "static.sqlite3")
	db, err := store.OpenWithStatic(filepath.Join(t.TempDir(), "belaya_audit.db"), staticPath)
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

	const loc = "白河"
	const levelID = "level_010_belaya"

	deName := map[string]string{
		"a_grayling":        "Europ. Äsche",
		"asp":               "Rapfen",
		"bream":             "Brachse",
		"burbot":            "Quappe",
		"c.carp":            "Karausche",
		"c.roach":           "Rotauge",
		"c_bleak":           "Laube",
		"c_nase":            "Nase",
		"carp":              "Schuppenkarpfen",
		"crawfish":          "Flusskrebs",
		"crucian":           "Giebel",
		"dace":              "Hasel",
		"e.chub":            "Döbel",
		"e.pikeperch":       "Zander",
		"freshwater_mussel": "Flussmuschel",
		"frog":              "Grasfrosch",
		"gudgeon":           "Gründling",
		"n.pike":            "Hecht",
		"perch":             "Flussbarsch",
		"riv_brown_trout":   "Bachforelle",
		"ruffe":             "Kaulbarsch",
		"s.bream":           "Güster",
		"s.orfe":            "Aland",
		"sig_p":             "Kleine Bodenrenke",
		"sterlet":           "Sterlet",
		"taimen":            "Taimen",
		"w_catfish":         "Wels",
		"wa_bream":          "Zobel",
		"zs_grayling":       "Arkt. Äsche",
	}

	water, err := s.fishWaterFor(ctx, loc)
	if err != nil || len(water) == 0 {
		t.Fatalf("load Belaya water mask: err=%v len=%d", err, len(water))
	}
	snapWater := func(cx, cz float64) (float64, float64, float64) {
		px, pz := cx*5.0, cz*5.0
		bestPen := math.Inf(1)
		var bx, bz, bd float64
		for _, cell := range water {
			wx, wz := float64(cell.GX)*8.0+4.0, float64(cell.GZ)*8.0+4.0
			dist := math.Hypot(wx-px, wz-pz)
			pen := math.Abs(dist - 15.0)
			if cell.Depth < 1.2 {
				pen += 10.0
			}
			if pen < bestPen {
				bestPen, bx, bz, bd = pen, wx, wz, cell.Depth
			}
		}
		return bx, bz, bd
	}

	type bSpot struct {
		Coord     string  `json:"coord"`
		Name      string  `json:"name"`
		Substrate string  `json:"substrate"`
		IsCold    bool    `json:"is_cold"`
		WX        float64 `json:"wx"`
		WZ        float64 `json:"wz"`
		WaterM    float64 `json:"water_m"`
	}
	spotSpecs := []struct {
		cx, cz    float64
		name      string
		substrate string
		isCold    bool
	}{
		{73, 48, "Camp-Steilufer Nord (Top #1)", "Kiesig / Sand & Kies", false},
		{73, 46, "Camp-Felsen Mitte (Top #2)", "Sand & Kies / Kiesig", false},
		{73, 44, "Camp-Kiesbank (Top #3)", "Sand & Kies", false},
		{73, 45, "Camp-Strömungskante", "Sand & Kies", false},
		{73, 47, "Spiker-Hauptspot Felsen", "Kiesig", false},
		{73, 50, "Hasel/Quappe-Kante", "Kiesig", false},
		{73, 57, "Test-Spot Steg-Nord", "Kiesig", false},
		{73, 64, "Live-Test-Spot (dein Test)", "Kiesig", false},
		{72, 60, "Brachsen- & Taimen-Zug", "Sand & Kies / Kiesig", false},
		{72, 62, "Nord-Kiesbank 3m", "Sand & Kies", false},
		{72, 65, "Nordkurve Strömung", "Kiesig", false},
		{72, 68, "Nord-Loch (Quappe/Taimen)", "Sand & Kies / 4m Loch", false},
		{72, 59, "Laube/Hasel-Kante", "Sand & Kies", false},
		{71, 70, "Taimen-Loch Nord", "Kiesig / Tiefes Loch", false},
		{71, 58, "Weißfisch-Bucht", "Sand & Kies", false},
		{71, 37, "Match-Äschen-Strecke", "Kiesig", false},
		{69, 50, "Schlamm-Bucht West (Krebs/Giebel)", "Schlammig", false},
		{69, 51, "Rotauge/Güster-Ufer West", "Schlammig / Kiesig", false},
		{69, 34, "Süd-Sandbank", "Sand & Kies", false},
		{68, 48, "Barsch/Krebs-Rinne", "Schlammig / Kiesig", false},
		{68, 31, "Süd-Kurve Güster/Hecht", "Sand & Kies", false},
		{67, 30, "Süd-Bogen (Güster/Zobel)", "Sand & Kies", false},
		{65, 26, "Süd-Auslauf Strömung", "Kiesig", false},
		{72, 28, "Live-Test-Spot Süd (dein Test)", "Kiesig", false},
	}
	var spots []bSpot
	for _, sp := range spotSpecs {
		wx, wz, wm := snapWater(sp.cx, sp.cz)
		spots = append(spots, bSpot{
			Coord:     fmt.Sprintf("%.0f:%.0f", sp.cx, sp.cz),
			Name:      sp.name,
			Substrate: sp.substrate,
			IsCold:    sp.isCold,
			WX:        wx,
			WZ:        wz,
			WaterM:    wm,
		})
	}
	// Add 5 genuine Cold Spots spread across the river (>30m from all rf4-stat/rf4-spots hotspots)
	paints := s.fishPaintFor(ctx, loc)
	type coldCand struct {
		wx, wz, wm, minD float64
	}
	var cands []coldCand
	for _, cell := range water {
		if cell.Depth < 1.0 {
			continue
		}
		wx, wz := float64(cell.GX)*8.0+4.0, float64(cell.GZ)*8.0+4.0
		md := math.Inf(1)
		for _, fp := range paints {
			for _, pt := range fp.EffectiveHotspots() {
				if d := math.Hypot(wx-pt.X, wz-pt.Z); d < md {
					md = d
				}
			}
		}
		if md >= 28.0 {
			cands = append(cands, coldCand{wx, wz, cell.Depth, md})
		}
	}
	sort.Slice(cands, func(i, j int) bool { return cands[i].minD > cands[j].minD })
	coldAdded := 0
	for _, cc := range cands {
		if coldAdded >= 5 {
			break
		}
		tooClose := false
		for _, sp := range spots {
			if sp.IsCold && math.Hypot(cc.wx-sp.WX, cc.wz-sp.WZ) < 35.0 {
				tooClose = true
				break
			}
		}
		if tooClose {
			continue
		}
		coldAdded++
		spots = append(spots, bSpot{
			Coord:     fmt.Sprintf("%.0f:%.0f", cc.wx/5.0, cc.wz/5.0),
			Name:      fmt.Sprintf("Kalter Spot #%d (%.0fm abseits)", coldAdded, cc.minD),
			Substrate: "Abseits / Kiesig",
			IsCold:    true,
			WX:        cc.wx,
			WZ:        cc.wz,
			WaterM:    cc.wm,
		})
	}

	type bMethod struct {
		ID         string   `json:"id"`
		Group      string   `json:"group"`
		Name       string   `json:"name"`
		DepthLabel string   `json:"depth_label"`
		TimeLabel  string   `json:"time_label"`
		RigType    int64    `json:"rig_type"`
		Baits      []string `json:"baits"`
		DepthCM    int64    `json:"depth_cm"`
		LureLayer  float64  `json:"lure_layer"`
		LureSpeed  int64    `json:"lure_speed"`
		LureAction string   `json:"lure_action"`
		GameHour   int64    `json:"game_hour"`
		IsLure     bool     `json:"is_lure"`
		IsMetal    bool     `json:"is_metal"`
		IsPlant    bool     `json:"is_plant"`
		IsWorm     bool     `json:"is_worm"`
	}

	methods := []bMethod{
		// --- POSEN / STIPPE / BOLOGNESE / MATCH / WAGGLER (18) ---
		{ID: "fl_fly_18", Group: "Pose", Name: "Stippe Fliege", DepthLabel: "18 cm", TimeLabel: "Tag", RigType: 1, Baits: []string{"fly"}, DepthCM: 18, GameHour: 11},
		{ID: "fl_fly_25", Group: "Pose", Name: "Stippe Fliege", DepthLabel: "25 cm", TimeLabel: "Tag", RigType: 1, Baits: []string{"fly"}, DepthCM: 25, GameHour: 11},
		{ID: "fl_mayfly_25", Group: "Pose", Name: "Bolognese Eintagsfliege", DepthLabel: "25 cm", TimeLabel: "Tag", RigType: 2, Baits: []string{"mayfly"}, DepthCM: 25, GameHour: 11},
		{ID: "fl_caster_18", Group: "Pose", Name: "Stippe Caster", DepthLabel: "18 cm", TimeLabel: "Tag", RigType: 1, Baits: []string{"maggot_caster"}, DepthCM: 18, GameHour: 10, IsWorm: true},
		{ID: "fl_caster_60", Group: "Pose", Name: "Bolognese Caster", DepthLabel: "60 cm", TimeLabel: "Tag", RigType: 2, Baits: []string{"maggot_caster"}, DepthCM: 60, GameHour: 10, IsWorm: true},
		{ID: "fl_maggot_80", Group: "Pose", Name: "Bolognese Made", DepthLabel: "80 cm", TimeLabel: "Tag", RigType: 2, Baits: []string{"maggot"}, DepthCM: 80, GameHour: 10, IsWorm: true},
		{ID: "fl_caddis_80", Group: "Pose", Name: "Pose Köcherfliegenlarve", DepthLabel: "80 cm", TimeLabel: "Tag", RigType: 1, Baits: []string{"caddisfly"}, DepthCM: 80, GameHour: 10},
		{ID: "fl_bread_60", Group: "Pose", Name: "Bolognese Nassbrot", DepthLabel: "60 cm", TimeLabel: "Tag", RigType: 2, Baits: []string{"bread"}, DepthCM: 60, GameHour: 10, IsPlant: true},
		{ID: "fl_semolina_70", Group: "Pose", Name: "Stippe Grießbrei", DepthLabel: "70 cm", TimeLabel: "Tag", RigType: 1, Baits: []string{"porridge_semolina"}, DepthCM: 70, GameHour: 10, IsPlant: true},
		{ID: "fl_barley_90", Group: "Pose", Name: "Pose Perlgraupen", DepthLabel: "90 cm", TimeLabel: "Tag", RigType: 1, Baits: []string{"porridge_pearl_barley"}, DepthCM: 90, GameHour: 10, IsPlant: true},
		{ID: "fl_dungbeetle_75", Group: "Pose", Name: "Match Mistkäfer", DepthLabel: "75 cm", TimeLabel: "Tag", RigType: 3, Baits: []string{"dorbeetle"}, DepthCM: 75, GameHour: 11},
		{ID: "fl_hopper_beetle_85", Group: "Pose", Name: "Match Mistkäfer+Grashüpfer", DepthLabel: "85 cm", TimeLabel: "Tag", RigType: 3, Baits: []string{"dorbeetle", "grasshopper"}, DepthCM: 85, GameHour: 11},
		{ID: "fl_maybeetle_70", Group: "Pose", Name: "Waggler Maikäfer", DepthLabel: "70 cm", TimeLabel: "Tag", RigType: 21, Baits: []string{"maybug"}, DepthCM: 70, GameHour: 12},
		{ID: "fl_naiad_bot", Group: "Pose", Name: "Waggler Eintagsfl.-Larve", DepthLabel: "Grundnah", TimeLabel: "Tag", RigType: 21, Baits: []string{"naiad"}, DepthCM: -1, GameHour: 10},
		{ID: "fl_bloodworm_bot", Group: "Pose", Name: "Pose Zuckmückenlarve", DepthLabel: "Grundnah", TimeLabel: "Tag", RigType: 1, Baits: []string{"bloodworm"}, DepthCM: -1, GameHour: 10, IsWorm: true},
		{ID: "fl_live_bleak", Group: "Pose", Name: "Köderfisch-Pose (Laube)", DepthLabel: "100 cm", TimeLabel: "Tag", RigType: 4, Baits: []string{"c_bleak_lf"}, DepthCM: 100, GameHour: 11},
		{ID: "fl_frog_night", Group: "Pose", Name: "Frosch-Pose Nacht", DepthLabel: "Grundnah", TimeLabel: "Nacht", RigType: 4, Baits: []string{"baitfrog"}, DepthCM: -1, GameHour: 23},
		{ID: "fl_carp_popup", Group: "Pose", Name: "Karpfen-Pose Erdbeere 20", DepthLabel: "Grundnah", TimeLabel: "Tag", RigType: 31, Baits: []string{"boils_op_str_pu20"}, DepthCM: -1, GameHour: 10, IsPlant: true},

		// --- GRUND / FEEDER / TEIG / BREI / WURM / NATUR (21) ---
		{ID: "bot_worm_day", Group: "Grund", Name: "Paternoster Regenwurm", DepthLabel: "Grund", TimeLabel: "Tag", RigType: 13, Baits: []string{"worm_01"}, GameHour: 10, IsWorm: true},
		{ID: "bot_muck_day", Group: "Grund", Name: "Paternoster Roter Kompostwurm", DepthLabel: "Grund", TimeLabel: "Tag", RigType: 13, Baits: []string{"muckworm"}, GameHour: 10, IsWorm: true},
		{ID: "bot_muck_night", Group: "Grund", Name: "Paternoster Roter Kompostwurm", DepthLabel: "Grund", TimeLabel: "Nacht", RigType: 13, Baits: []string{"muckworm"}, GameHour: 22, IsWorm: true},
		{ID: "bot_nightcrawler", Group: "Grund", Name: "Paternoster Tauwurm", DepthLabel: "Grund", TimeLabel: "Nacht", RigType: 13, Baits: []string{"vypolzok_01"}, GameHour: 22, IsWorm: true},
		{ID: "bot_leech", Group: "Grund", Name: "Paternoster Blutegel", DepthLabel: "Grund", TimeLabel: "Nacht", RigType: 13, Baits: []string{"black_leech"}, GameHour: 22, IsWorm: true},
		{ID: "bot_mole", Group: "Grund", Name: "Paternoster Maulwurfsgrille", DepthLabel: "Grund", TimeLabel: "Nacht", RigType: 13, Baits: []string{"gryllotalpa"}, GameHour: 22},
		{ID: "bot_rhino", Group: "Grund", Name: "Paternoster Nashornkäferlarve", DepthLabel: "Grund", TimeLabel: "Nacht", RigType: 13, Baits: []string{"unibeetle_larva"}, GameHour: 22},
		{ID: "bot_garlic", Group: "Grund", Name: "Inline Knoblauchteig", DepthLabel: "Grund", TimeLabel: "Nacht", RigType: 14, Baits: []string{"dough_garlic"}, GameHour: 22, IsPlant: true},
		{ID: "bot_cottage", Group: "Grund", Name: "Inline Quarkteig", DepthLabel: "Grund", TimeLabel: "Nacht", RigType: 14, Baits: []string{"dough_cottage"}, GameHour: 22, IsPlant: true},
		{ID: "bot_honey", Group: "Grund", Name: "Inline Honigteig", DepthLabel: "Grund", TimeLabel: "Tag", RigType: 14, Baits: []string{"dough_honey"}, GameHour: 10, IsPlant: true},
		{ID: "bot_sweet", Group: "Grund", Name: "Inline Süßer Teig", DepthLabel: "Grund", TimeLabel: "Tag", RigType: 14, Baits: []string{"dough_sweet"}, GameHour: 10, IsPlant: true},
		{ID: "bot_cheese", Group: "Grund", Name: "Inline Käsewürfel", DepthLabel: "Grund", TimeLabel: "Tag", RigType: 14, Baits: []string{"cheese_cube"}, GameHour: 10, IsPlant: true},
		{ID: "bot_pea", Group: "Grund", Name: "Inline Erbsenbrei", DepthLabel: "Grund", TimeLabel: "Tag", RigType: 14, Baits: []string{"porridge_pea"}, GameHour: 10, IsPlant: true},
		{ID: "bot_corn", Group: "Grund", Name: "Inline Mais", DepthLabel: "Grund", TimeLabel: "Tag", RigType: 14, Baits: []string{"corn"}, GameHour: 11, IsPlant: true},
		{ID: "bot_potato", Group: "Grund", Name: "Schlaufe Kartoffelwürfel", DepthLabel: "Grund", TimeLabel: "Tag", RigType: 15, Baits: []string{"potato"}, GameHour: 10, IsPlant: true},
		{ID: "bot_gammarus", Group: "Grund", Name: "Schlaufe Flohkrebs", DepthLabel: "Grund", TimeLabel: "Tag", RigType: 15, Baits: []string{"gammarus_fresh"}, GameHour: 10},
		{ID: "bot_mussel", Group: "Grund", Name: "Schlaufe Flussmuschelfleisch", DepthLabel: "Grund", TimeLabel: "Nacht", RigType: 15, Baits: []string{"unio_crassus"}, GameHour: 22},
		{ID: "bot_fishp_day", Group: "Grund", Name: "Grund Fischfetzen", DepthLabel: "Grund", TimeLabel: "Tag", RigType: 13, Baits: []string{"fish_pieces"}, GameHour: 12},
		{ID: "bot_fishp_night", Group: "Grund", Name: "Grund Fischfetzen", DepthLabel: "Grund", TimeLabel: "Nacht", RigType: 13, Baits: []string{"fish_pieces"}, GameHour: 23},
		{ID: "bot_live_roach", Group: "Grund", Name: "Köderfisch-Grund (Rotauge)", DepthLabel: "Grund", TimeLabel: "Nacht", RigType: 17, Baits: []string{"c_roach_lf"}, GameHour: 22},
		{ID: "bot_live_ruffe", Group: "Grund", Name: "Köderfisch-Grund (Kaulbarsch)", DepthLabel: "Grund", TimeLabel: "Tag", RigType: 17, Baits: []string{"ruffe_lf"}, GameHour: 11},

		// --- KARPFEN-MONTAGEN & BOILIES / PELLETS (11) ---
		{ID: "carp_coco16", Group: "Karpfen", Name: "Karpfen Kokos&Sahne 16 Pop-Up", DepthLabel: "Grund", TimeLabel: "Tag", RigType: 24, Baits: []string{"boils_op_cc_pu16"}, GameHour: 10, IsPlant: true},
		{ID: "carp_spice12", Group: "Karpfen", Name: "Karpfen Gewürzmischung 12", DepthLabel: "Grund", TimeLabel: "Tag", RigType: 24, Baits: []string{"boils_sb_sm_pu12"}, GameHour: 10, IsPlant: true},
		{ID: "carp_caramel8", Group: "Karpfen", Name: "Chod Karamell-Pudding 8 (Güster)", DepthLabel: "Grund", TimeLabel: "Tag", RigType: 28, Baits: []string{"boils_op_cb8"}, GameHour: 10, IsPlant: true},
		{ID: "carp_honey20", Group: "Karpfen", Name: "Haar Honig 20 Sinkend", DepthLabel: "Grund", TimeLabel: "Tag", RigType: 24, Baits: []string{"boils_op_hon20"}, GameHour: 10, IsPlant: true},
		{ID: "carp_snowman", Group: "Karpfen", Name: "Snowman Banane+Erdbeere", DepthLabel: "Grund", TimeLabel: "Tag", RigType: 25, Baits: []string{"boils_op_ban20", "boils_op_str_pu20"}, GameHour: 10, IsPlant: true},
		{ID: "carp_hinged", Group: "Karpfen", Name: "Hinged-Stiff Kunstmais", DepthLabel: "Grund", TimeLabel: "Tag", RigType: 27, Baits: []string{"crn_cb_cffc"}, GameHour: 10, IsPlant: true},
		{ID: "carp_method14", Group: "Karpfen", Name: "Method Kaviar Pellets 14", DepthLabel: "Grund", TimeLabel: "Tag", RigType: 16, Baits: []string{"plt_cb_cvr14"}, GameHour: 10},
		{ID: "carp_maggot", Group: "Karpfen", Name: "Maggot-Rig Made", DepthLabel: "Grund", TimeLabel: "Tag", RigType: 29, Baits: []string{"maggot"}, GameHour: 10, IsWorm: true},
		{ID: "carp_zig13", Group: "Karpfen", Name: "Zig-Rig Zig Ball 13", DepthLabel: "Mittelw.", TimeLabel: "Tag", RigType: 34, Baits: []string{"zbb_mm_bg_13"}, GameHour: 12, IsPlant: true},
		{ID: "carp_salkrill", Group: "Karpfen", Name: "Haar Lachs 20 + Krill 25", DepthLabel: "Grund", TimeLabel: "Tag", RigType: 24, Baits: []string{"boils_op_sal20", "plt_op_fkp25"}, GameHour: 12},
		{ID: "carp_tiger", Group: "Karpfen", Name: "Haar Tigernuss", DepthLabel: "Grund", TimeLabel: "Tag", RigType: 24, Baits: []string{"hvz_t_nuts"}, GameHour: 11, IsPlant: true},

		// --- SPINN / UL / BLINKER / WOBBLER / TOPWATER / MAUS / JIG (24 — incl. LIVE-CLIENT 5cm-180cm!) ---
		{ID: "sp_spiker006_5", Group: "Spinn/UL", Name: "Spiker #2 006 (flach 5cm)", DepthLabel: "5 cm", TimeLabel: "Tag", RigType: 5, Baits: []string{"spinnerbaits_2228"}, DepthCM: 5, LureLayer: 0.03, LureSpeed: 18, LureAction: "steady", GameHour: 11, IsLure: true, IsMetal: true},
		{ID: "sp_spiker006_25", Group: "Spinn/UL", Name: "Spiker #2 006 (25cm)", DepthLabel: "25 cm", TimeLabel: "Tag", RigType: 5, Baits: []string{"spinnerbaits_2228"}, DepthCM: 25, LureLayer: 0.15, LureSpeed: 18, LureAction: "steady", GameHour: 11, IsLure: true, IsMetal: true},
		{ID: "sp_spiker016_10", Group: "Spinn/UL", Name: "Spiker #2 016 (10cm)", DepthLabel: "10 cm", TimeLabel: "Tag", RigType: 5, Baits: []string{"spinnerbaits_2238"}, DepthCM: 10, LureLayer: 0.06, LureSpeed: 18, LureAction: "steady", GameHour: 11, IsLure: true, IsMetal: true},
		{ID: "sp_spiker016_60", Group: "Spinn/UL", Name: "Spiker #2 016 (60cm)", DepthLabel: "60 cm", TimeLabel: "Tag", RigType: 5, Baits: []string{"spinnerbaits_2238"}, DepthCM: 60, LureLayer: 0.30, LureSpeed: 16, LureAction: "steady", GameHour: 11, IsLure: true, IsMetal: true},
		{ID: "sp_spiker018_10", Group: "Spinn/UL", Name: "Spiker #2 018 (10cm)", DepthLabel: "10 cm", TimeLabel: "Tag", RigType: 5, Baits: []string{"spinnerbaits_2240"}, DepthCM: 10, LureLayer: 0.06, LureSpeed: 18, LureAction: "steady", GameHour: 11, IsLure: true, IsMetal: true},
		{ID: "sp_spiker018_120", Group: "Spinn/UL", Name: "Spiker #2 018 (tief 120cm)", DepthLabel: "120 cm", TimeLabel: "Tag", RigType: 5, Baits: []string{"spinnerbaits_2240"}, DepthCM: 120, LureLayer: 0.60, LureSpeed: 14, LureAction: "steady", GameHour: 11, IsLure: true, IsMetal: true},
		{ID: "sp_hornet001", Group: "Spinn/UL", Name: "Hornet #1 001 (15cm)", DepthLabel: "15 cm", TimeLabel: "Tag", RigType: 5, Baits: []string{"spinnerbaits_2259"}, DepthCM: 15, LureLayer: 0.10, LureSpeed: 18, LureAction: "steady", GameHour: 11, IsLure: true, IsMetal: true},
		{ID: "sp_soturi_25", Group: "Spinn/Blinker", Name: "Soturi 22g Blinker (25cm)", DepthLabel: "25 cm", TimeLabel: "Tag", RigType: 5, Baits: []string{"spoon_lures_1852"}, DepthCM: 25, LureLayer: 0.15, LureSpeed: 22, LureAction: "steady", GameHour: 11, IsLure: true, IsMetal: true},
		{ID: "sp_soturi_120", Group: "Spinn/Blinker", Name: "Soturi 22g Blinker (120cm)", DepthLabel: "120 cm", TimeLabel: "Tag", RigType: 5, Baits: []string{"spoon_lures_1852"}, DepthCM: 120, LureLayer: 0.60, LureSpeed: 16, LureAction: "steady", GameHour: 11, IsLure: true, IsMetal: true},
		{ID: "sp_crank65", Group: "Wobbler", Name: "Wooden Crank 65S (30cm)", DepthLabel: "30 cm", TimeLabel: "Tag", RigType: 5, Baits: []string{"hm_crank_65s_hq"}, DepthCM: 30, LureLayer: 0.20, LureSpeed: 20, LureAction: "steady", GameHour: 10, IsLure: true, IsMetal: true},
		{ID: "sp_minnow140", Group: "Wobbler", Name: "Balsa Minnow 140F (120cm)", DepthLabel: "120 cm", TimeLabel: "Tag", RigType: 5, Baits: []string{"hm_pl_min_140f_001_hq"}, DepthCM: 120, LureLayer: 0.50, LureSpeed: 18, LureAction: "steady", GameHour: 10, IsLure: true, IsMetal: true},
		{ID: "sp_deeprunner", Group: "Wobbler", Name: "DeepRunner Minnow 15 (180cm)", DepthLabel: "180 cm", TimeLabel: "Tag", RigType: 5, Baits: []string{"plug_m_1833"}, DepthCM: 180, LureLayer: 0.75, LureSpeed: 18, LureAction: "steady", GameHour: 10, IsLure: true, IsMetal: true},
		{ID: "sp_popper4", Group: "Topwater", Name: "Orig Popper 4-F006 (5cm)", DepthLabel: "5 cm", TimeLabel: "Tag", RigType: 5, Baits: []string{"topwater_1928"}, DepthCM: 5, LureLayer: 0.02, LureSpeed: 20, LureAction: "walk_dog", GameHour: 11, IsLure: true, IsMetal: true},
		{ID: "sp_jerkf7", Group: "Jerkbait", Name: "Ripper Jerk F7 (25cm)", DepthLabel: "25 cm", TimeLabel: "Tag", RigType: 5, Baits: []string{"jerkbaits_1148"}, DepthCM: 25, LureLayer: 0.20, LureSpeed: 22, LureAction: "twitch", GameHour: 10, IsLure: true, IsMetal: true},
		{ID: "sp_mouse_night", Group: "Topwater/Nacht", Name: "Maus Nacht (Mouse 20, 5cm)", DepthLabel: "5 cm", TimeLabel: "Nacht", RigType: 5, Baits: []string{"popper_2584"}, DepthCM: 5, LureLayer: 0.02, LureSpeed: 14, LureAction: "walk_dog", GameHour: 23, IsLure: true, IsMetal: true},
		{ID: "sp_spinnerbait", Group: "Spinn/UL", Name: "Spinnerbait Colorado 3/8", DepthLabel: "25 cm", TimeLabel: "Tag", RigType: 5, Baits: []string{"spinner_2700"}, DepthCM: 25, LureLayer: 0.25, LureSpeed: 20, LureAction: "steady", GameHour: 11, IsLure: true, IsMetal: true},
		{ID: "sp_sbiro", Group: "Finesse", Name: "Sbirolino + Tube 2.5", DepthLabel: "25 cm", TimeLabel: "Tag", RigType: 20, Baits: []string{"softplastic_2627"}, DepthCM: 25, LureLayer: 0.20, LureSpeed: 18, LureAction: "steady", GameHour: 11, IsLure: true},
		{ID: "jig_simple", Group: "Jig", Name: "Simple-Jig Tiny Fish 4", DepthLabel: "Grund", TimeLabel: "Tag", RigType: 6, Baits: []string{"softplastic_m_1338"}, DepthCM: 180, LureLayer: 0.88, LureSpeed: 18, LureAction: "jig_step", GameHour: 11, IsLure: true},
		{ID: "jig_craw", Group: "Jig", Name: "Jig-Montage Perfect Craw 3.5", DepthLabel: "Grund", TimeLabel: "Tag", RigType: 8, Baits: []string{"softplastic_2610"}, DepthCM: 180, LureLayer: 0.88, LureSpeed: 18, LureAction: "jig_step", GameHour: 12, IsLure: true},
		{ID: "jig_texas", Group: "Jig", Name: "Texas-Rig Organic Tube 2.5", DepthLabel: "Grund", TimeLabel: "Tag", RigType: 7, Baits: []string{"softplastic_2627"}, DepthCM: 180, LureLayer: 0.88, LureSpeed: 16, LureAction: "jig_step", GameHour: 11, IsLure: true},
		{ID: "jig_carolina", Group: "Jig", Name: "Carolina-Rig Schaumgummi", DepthLabel: "Grund", TimeLabel: "Tag", RigType: 9, Baits: []string{"hm_foamr_80black_hq"}, DepthCM: 180, LureLayer: 0.90, LureSpeed: 18, LureAction: "jig_step", GameHour: 12, IsLure: true},
		{ID: "jig_threeway", Group: "Jig", Name: "Seitenarm-Rig Tiny Fish 4", DepthLabel: "Grund", TimeLabel: "Tag", RigType: 10, Baits: []string{"softplastic_m_1338"}, DepthCM: 180, LureLayer: 0.88, LureSpeed: 18, LureAction: "jig_step", GameHour: 12, IsLure: true},
		{ID: "jig_hair", Group: "Jig", Name: "Hair-Jig HQS Flip Jig", DepthLabel: "Grund", TimeLabel: "Tag", RigType: 35, Baits: []string{"hjig_2736"}, DepthCM: 180, LureLayer: 0.88, LureSpeed: 18, LureAction: "jig_step", GameHour: 11, IsLure: true},
		{ID: "jig_wacky", Group: "Finesse", Name: "Wacky Nasty Worm 4.5", DepthLabel: "90 cm", TimeLabel: "Tag", RigType: 11, Baits: []string{"wacky_worm_1446"}, DepthCM: 90, LureLayer: 0.55, LureSpeed: 14, LureAction: "twitch", GameHour: 11, IsLure: true},
	}

	type speciesHit struct {
		MethodID   string  `json:"method_id"`
		MethodName string  `json:"method_name"`
		Group      string  `json:"group"`
		DepthLabel string  `json:"depth_label"`
		TimeLabel  string  `json:"time_label"`
		Coord      string  `json:"coord"`
		SpotName   string  `json:"spot_name"`
		SharePct   float64 `json:"share_pct"`
	}
	type methodSummary struct {
		ID         string             `json:"id"`
		Group      string             `json:"group"`
		Name       string             `json:"name"`
		DepthLabel string             `json:"depth_label"`
		TimeLabel  string             `json:"time_label"`
		Baits      []string           `json:"baits"`
		HSTop      map[string]float64 `json:"hs_top"`
		ColdTop    map[string]float64 `json:"cold_top"`
		HSEmpty    int                `json:"hs_empty"`
		ColdEmpty  int                `json:"cold_empty"`
		Anomalies  int                `json:"anomalies"`
		Status     string             `json:"status"`
	}
	type spotRow struct {
		Coord       string            `json:"coord"`
		Name        string            `json:"name"`
		Substrate   string            `json:"substrate"`
		IsCold      bool              `json:"is_cold"`
		WaterM      float64           `json:"water_m"`
		GroupTop    map[string]string `json:"group_top"`
		ActiveCount int               `json:"active_count"`
		EmptyCount  int               `json:"empty_count"`
	}

	// Collect all 29 species keys from Belaya's fish_paint
	allBelayaSpecies := make([]string, 0, len(paints))
	for fk, fp := range paints {
		if fp.Enabled {
			allBelayaSpecies = append(allBelayaSpecies, fk)
		}
	}
	sort.Strings(allBelayaSpecies)

	speciesHits := map[string][]speciesHit{}
	methodSummaries := make([]methodSummary, 0, len(methods))
	spotGroupAcc := make([]map[string]map[string]float64, len(spots))
	spotGroupCnt := make([]map[string]int, len(spots))
	spotActive := make([]int, len(spots))
	spotEmpty := make([]int, len(spots))
	for i := range spots {
		spotGroupAcc[i] = map[string]map[string]float64{}
		spotGroupCnt[i] = map[string]int{}
	}

	totalScenarios := 0
	totalAnomalies := 0

	for _, m := range methods {
		hsAcc := map[string]float64{}
		coldAcc := map[string]float64{}
		hsN, coldN := 0, 0
		hsEmpty, coldEmpty := 0, 0
		mAnom := 0

		now := time.Unix(worldDayEpochUnix+m.GameHour*realSecPerGameHour, 0)
		lureMask := uint32(0)
		if m.IsLure {
			lureMask = 0x400
			if m.LureAction == "jig_step" {
				lureMask |= lureMotionJigBit
			}
		}

		for si, sp := range spots {
			totalScenarios++
			depthCM := m.DepthCM
			if depthCM == -1 {
				depthCM = int64(math.Round(math.Max(0.4, sp.WaterM-0.10) * 100))
			}
			c := fishRollContext{
				loc:                 levelID,
				x:                   sp.WX,
				z:                   sp.WZ,
				hasPos:              true,
				now:                 now,
				baits:               m.Baits,
				lureBait:            m.IsLure,
				rigType:             m.RigType,
				depthCM:             depthCM,
				measuredWaterDepthM: sp.WaterM,
				lureLayer:           m.LureLayer,
				lureSpeed:           m.LureSpeed,
				lureAction:          m.LureAction,
				lureMask:            lureMask,
				weather:             fishingWeather{known: true, airTemp: 15, kind: fishingWeatherCloudy},
				cache:               newFishingRollCache(),
			}
			r := dbFishRoll{s: s, c: c, strict: true, distribution: true}
			roster := r.loadRoster(ctx, levelID)
			ok := len(roster) > 0
			if ok {
				r.buildCandidates(ctx, roster)
				ok = r.applyGates(ctx) && r.applyBaitRules() && r.applyEnvironment(ctx) && r.applyBaitPreferences(ctx, m.Baits[0])
			}
			tot := 0.0
			if ok {
				for _, w := range r.wts {
					if w > 0 {
						tot += w
					}
				}
			}
			if !ok || tot <= 0 {
				if sp.IsCold {
					coldEmpty++
				} else {
					hsEmpty++
				}
				spotEmpty[si]++
				continue
			}
			spotActive[si]++
			if sp.IsCold {
				coldN++
			} else {
				hsN++
			}
			bucket := m.Group
			if strings.HasPrefix(bucket, "Spinn") || bucket == "Wobbler" || bucket == "Topwater" || bucket == "Jerkbait" || bucket == "Topwater/Nacht" {
				bucket = "Spinn/Wobbler"
			} else if bucket == "Jig" || bucket == "Finesse" {
				bucket = "Jig/Finesse"
			}
			if spotGroupAcc[si][bucket] == nil {
				spotGroupAcc[si][bucket] = map[string]float64{}
			}
			spotGroupCnt[si][bucket]++

			for ki, fk := range r.keys {
				w := r.wts[ki]
				if w <= 0 {
					continue
				}
				pct := 100.0 * w / tot
				if sp.IsCold {
					coldAcc[fk] += pct
				} else {
					hsAcc[fk] += pct
				}
				spotGroupAcc[si][bucket][fk] += pct
				if pct >= 1.0 {
					speciesHits[fk] = append(speciesHits[fk], speciesHit{
						MethodID:   m.ID,
						MethodName: m.Name,
						Group:      m.Group,
						DepthLabel: m.DepthLabel,
						TimeLabel:  m.TimeLabel,
						Coord:      sp.Coord,
						SpotName:   sp.Name,
						SharePct:   math.Round(pct*10) / 10,
					})
				}
				// Biological sanity checks
				if m.IsMetal && pureCoarseZeroLureSpecies[fk] && pct > 0.1 {
					mAnom++
					totalAnomalies++
					t.Errorf("ANOMALY coarse on metal lure: %s %s %.1f%% at %s", m.ID, fk, pct, sp.Coord)
				}
				if (m.IsPlant || m.IsWorm) && strictPredatorNoWormOrPlant[fk] && pct > 0.1 {
					mAnom++
					totalAnomalies++
					t.Errorf("ANOMALY strict predator on plant/worm: %s %s %.1f%% at %s", m.ID, fk, pct, sp.Coord)
				}
			}
		}

		avgMap := func(acc map[string]float64, n int) map[string]float64 {
			out := map[string]float64{}
			if n == 0 {
				return out
			}
			for k, v := range acc {
				out[k] = math.Round((v/float64(n))*10) / 10
			}
			return out
		}
		status := "OK"
		if mAnom > 0 {
			status = fmt.Sprintf("FEHLER (%d)", mAnom)
		} else if hsN == 0 && coldN == 0 {
			status = "LEER (keine Zielart)"
		}
		methodSummaries = append(methodSummaries, methodSummary{
			ID:         m.ID,
			Group:      m.Group,
			Name:       m.Name,
			DepthLabel: m.DepthLabel,
			TimeLabel:  m.TimeLabel,
			Baits:      m.Baits,
			HSTop:      avgMap(hsAcc, hsN),
			ColdTop:    avgMap(coldAcc, coldN),
			HSEmpty:    hsEmpty,
			ColdEmpty:  coldEmpty,
			Anomalies:  mAnom,
			Status:     status,
		})
	}

	// Build per-spot summary rows
	formatTop := func(acc map[string]float64, n int) string {
		if n == 0 || len(acc) == 0 {
			return "-"
		}
		type kv struct {
			k string
			v float64
		}
		var arr []kv
		for k, v := range acc {
			arr = append(arr, kv{k, v / float64(n)})
		}
		sort.Slice(arr, func(i, j int) bool { return arr[i].v > arr[j].v })
		var parts []string
		for i := 0; i < len(arr) && i < 4; i++ {
			if arr[i].v < 1.0 {
				break
			}
			nm := deName[arr[i].k]
			if nm == "" {
				nm = arr[i].k
			}
			parts = append(parts, fmt.Sprintf("%s %.1f%%", nm, arr[i].v))
		}
		if len(parts) == 0 {
			return "-"
		}
		return strings.Join(parts, ", ")
	}
	spotRows := make([]spotRow, 0, len(spots))
	for si, sp := range spots {
		gt := map[string]string{}
		for _, g := range []string{"Spinn/Wobbler", "Jig/Finesse", "Pose", "Grund", "Karpfen"} {
			gt[g] = formatTop(spotGroupAcc[si][g], spotGroupCnt[si][g])
		}
		spotRows = append(spotRows, spotRow{
			Coord:       sp.Coord,
			Name:        sp.Name,
			Substrate:   sp.Substrate,
			IsCold:      sp.IsCold,
			WaterM:      math.Round(sp.WaterM*10) / 10,
			GroupTop:    gt,
			ActiveCount: spotActive[si],
			EmptyCount:  spotEmpty[si],
		})
	}

	// Verify EVERY SINGLE ONE of Belaya's 29 species is catchable!
	type speciesReport struct {
		FishKey     string       `json:"fish_key"`
		NameDE      string       `json:"name_de"`
		Weight      int          `json:"weight"`
		Mode        string       `json:"mode"`
		DepthBands  string       `json:"depth_bands"`
		Catchable   bool         `json:"catchable"`
		BestShare   float64      `json:"best_share"`
		BestMethods []speciesHit `json:"best_methods"`
	}
	speciesReports := make([]speciesReport, 0, len(allBelayaSpecies))
	uncatchable := 0
	for _, fk := range allBelayaSpecies {
		hits := speciesHits[fk]
		sort.Slice(hits, func(i, j int) bool { return hits[i].SharePct > hits[j].SharePct })
		// Deduplicate by MethodID for top 5 diverse methods
		seenM := map[string]bool{}
		var topM []speciesHit
		for _, h := range hits {
			if seenM[h.MethodID] {
				continue
			}
			seenM[h.MethodID] = true
			topM = append(topM, h)
			if len(topM) >= 6 {
				break
			}
		}
		bestShare := 0.0
		if len(topM) > 0 {
			bestShare = topM[0].SharePct
		}
		fp := paints[fk]
		dbJSON, _ := json.Marshal(fp.DepthBands)
		catchable := len(topM) > 0
		if !catchable {
			uncatchable++
			t.Errorf("UNCATCHABLE BELAYA SPECIES: %s (%s)", fk, deName[fk])
		}
		speciesReports = append(speciesReports, speciesReport{
			FishKey:     fk,
			NameDE:      deName[fk],
			Weight:      fp.Weight,
			Mode:        fp.Mode,
			DepthBands:  string(dbJSON),
			Catchable:   catchable,
			BestShare:   bestShare,
			BestMethods: topM,
		})
	}

	// Print key headline Belaya verification lines to test log
	for _, ms := range methodSummaries {
		if strings.HasPrefix(ms.ID, "sp_spiker") || ms.ID == "sp_popper4" || ms.ID == "sp_mouse_night" || ms.ID == "bot_fishp_night" || ms.ID == "fl_fly_18" {
			type kv struct {
				k string
				v float64
			}
			var arr []kv
			for k, v := range ms.HSTop {
				arr = append(arr, kv{k, v})
			}
			sort.Slice(arr, func(i, j int) bool { return arr[i].v > arr[j].v })
			var top []string
			for i := 0; i < len(arr) && i < 6; i++ {
				top = append(top, fmt.Sprintf("%s %.1f%%", deName[arr[i].k], arr[i].v))
			}
			t.Logf("%-28s -> %s", ms.Name, strings.Join(top, ", "))
		}
	}
	t.Logf("BELAYA EXHAUSTIVE AUDIT: spots=%d methods=%d scenarios=%d species=%d uncatchable=%d anomalies=%d",
		len(spots), len(methods), totalScenarios, len(allBelayaSpecies), uncatchable, totalAnomalies)

	if outPath := os.Getenv("RF4_BELAYA_JSON"); outPath != "" {
		payload := map[string]any{
			"generated_at":    time.Now().Format(time.RFC3339),
			"total_spots":     len(spots),
			"total_methods":   len(methods),
			"total_scenarios": totalScenarios,
			"total_species":   len(allBelayaSpecies),
			"uncatchable":     uncatchable,
			"total_anomalies": totalAnomalies,
			"de_names":        deName,
			"methods":         methodSummaries,
			"species":         speciesReports,
			"spots":           spotRows,
		}
		raw, err := json.MarshalIndent(payload, "", "  ")
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(outPath, raw, 0o644); err != nil {
			t.Fatal(err)
		}
	}
}
