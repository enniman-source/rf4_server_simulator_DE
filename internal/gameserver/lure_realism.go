package gameserver

import (
	"context"
	"math"
	"strings"
	"time"
)

// Global lure realism & biological fish-class engine for all 18 waters (17 freshwater + North Sea):
//   1. Unbreakable Biological Fish Classes (all 195 freshwater species):
//        - Pure coarse / panfish / benthic / river-sturgeon species: STRICTLY 0% on metal spinners,
//          spoons, wobblers, poppers, and jerkbaits (never again dace/roach/bleak/bream/ruffe on a spinner!).
//        - Micro soft-wacky / micro-jig (sizeClass <= 1) allowed ONLY for authentic micro-predators/sunfish
//          (ruffe, gudgeon, sleeper, loach, sunfish, bluegill, barbel).
//        - Tightly scoped UL whitefish/vendace/smelt: allowed ONLY on UL mini-lures (sizeClass <= 1, damped
//          0.45x so trout/grayling/perch lead) in deep water (>= 3.5 m); blocked on large lures & jerkbaits.
//        - Strict predators (pike, zander, Volga zander, walleye, taimen, salmon, gars): STRICTLY 0% on
//          dough, porridge, bread, potato, corn, sweet/fruit boilies, AND 0% on earthworms/maggots!
//        - Insect/worm-eating salmonids & predators (trout, grayling, perch, burbot, catfish, bass, asp):
//          STRICTLY 0% on dough, porridge, bread, potato, corn, sweet/fruit boilies, cheese, algae.
//   2. Realistic lure depth attack envelope (no 99% cliff for grayling/trout/chub/perch/pike in shallow rivers;
//      strict bottom preference for zander/burbot/catfish).
//   3. Weather, sunlight, temperature, time-of-day, & retrieve-speed color affinity.
//   4. Lure type -> fish size & Trophy selectivity (Jerkbait > Topwater/Big Crank > Spoon > UL Spinner).
//   5. Shallow-water habitat guard (< 3.5 m): keeps pelagic coldwater/deep species out of shallow reed bays.

type lureColorClass uint8

const (
	lureColorNeutral lureColorClass = iota
	lureColorNatural                // silver, chrome, blue, natural scale, black, brown -> sunny/clear/midday
	lureColorBright                 // gold, copper, red, orange, yellow, neon, chartreuse, firetiger -> cloudy/rain/dusk/deep
)

// microWackyOnlyLureSpecies may bite ONLY soft micro-wacky / micro-jigs (sizeClass <= 1),
// NEVER metal spinners, spoons, wobblers, poppers, or jerkbaits.
var microWackyOnlyLureSpecies = map[string]bool{
	"ruffe":         true,
	"ruffe_n":       true,
	"gudgeon":       true,
	"syb_gudgeon":   true,
	"a.sleeper":     true,
	"vjun":          true,
	"barb_toni":     true,
	"bullhead_syb":  true,
	"pumps_sunfish": true,
	"b_gill":        true,
	"resfish":       true,
	"warm":          true,
	"fwdrum":        true,
	"c_barbel":      true,
	"alb_barbel":    true,
	"sh_barbel":     true,
}

// pureCoarseZeroLureSpecies NEVER take ANY artificial lure (0% on spinners, spoons,
// wobblers, poppers, jerkbaits, AND softplastics). Eliminates dace/roach/bleak/bream/carp/
// crucian/tench/mussels/frog/river-sturgeon on spinning tackle across all 17 freshwater waters.
var pureCoarseZeroLureSpecies = map[string]bool{
	// Dace, bleak, roach, rudd, bream family, nase, sabrefish, shemaya, minnows, sticklebacks
	"dace": true, "syb_elets": true, "c_bleak": true, "c.roach": true, "taran": true,
	"syb_roach": true, "rudd": true, "vobla": true, "bream": true, "e_bream": true,
	"s.bream": true, "b_bream": true, "wa_bream": true, "v_bream": true, "c_nase": true,
	"vyrezub": true, "kutum": true, "shemaya": true, "shemaya_cha": true, "tiulka": true,
	"golyan": true, "l_minnow": true, "stickleback_ninesp": true, "stickleback_threesp": true,
	"stickleback_ss": true, "chukuchan": true, "g_shad": true, "sabrefish": true,
	// Crucian, carp, grass/silver/bighead carp, koi, tench, buffalo
	"crucian": true, "c.carp": true, "carp": true, "carp_albino": true, "carp_ghost": true,
	"carp_red": true, "common_carp": true, "m_carp": true, "m_carp_albino": true,
	"m_carp_ghost": true, "m_carp_red": true, "n_carp": true, "n_carp_albino": true,
	"n_carp_ghost": true, "l_carp": true, "l_carp_albino": true, "l_carp_ghost": true,
	"r_carp": true, "r_carp_albino": true, "r_carp_ghost": true, "din_l_carp": true,
	"din_m_carp": true, "din_n_carp": true, "karasekarp": true, "s_freaks": true,
	"g_carp": true, "g_carp_albino": true, "b_carp": true, "s_carp": true, "bh_carp": true,
	"tench": true, "g_tench": true, "kw_tench": true, "kohaku": true, "o_ogon": true,
	"hi_utsri": true, "m_goshiki": true, "n_asagi": true, "yotsushiro": true, "midori_g": true,
	"buffalo": true, "bl_buffalo": true,
	// Amphibians, invertebrates, lampreys, eel
	"frog": true, "crawfish": true, "dreissena": true, "freshwater_mussel": true,
	"c_lamprey": true, "fe_lamprey": true, "s_lamprey": true, "trid_lamprey": true,
	"u_lamprey": true, "eel": true,
	// River sturgeons (bottom feeders; Archipel osetr_balt/l_sturgeon handled separately)
	"sterlet": true, "syb_sterlet": true, "r_sturgeon": true, "st_sturgeon": true,
	"p_sturgeon": true, "osetr_ship": true, "zs_sturgeon": true, "beluga": true,
	"ch_beluga": true, "kaluga": true,
}

// archipelTrollingSturgeons (Ladoga Archipel) may be caught on large trolling deep wobblers
// (Balsa Minnow 110F/140F, DeepRunner Minnow), never on small UL spinners/spoons/topwaters.
var archipelTrollingSturgeons = map[string]bool{
	"osetr_balt": true,
	"l_sturgeon": true,
}

// ulSmallLureSpecies: ONLY pelagic whitefish, vendace, smelt & herring (NOT dace/roach/bleak!).
var ulSmallLureSpecies = map[string]bool{
	"vendace":     true,
	"syb_vendace": true,
	"tugun":       true,
	"e_smelt":     true,
	"a_smelt":     true,
	"sig":         true,
	"sig_black":   true,
	"sig_kuor":    true,
	"sig_ludoga":  true,
	"sig_o_l":     true,
	"sig_ostr":    true,
	"sig_p":       true,
	"sig_valaam":  true,
	"sig_vouksa":  true,
	"sv_sig":      true,
	"ripus":       true,
	"peled":       true,
	"a_omul":      true,
	"b_omul":      true,
	"muksun":      true,
	"chir":        true,
	"valyok":      true,
	"b_herring":   true,
	"c_herring":   true,
	"cha_herring": true,
	"k_herring":   true,
}

// strictPredatorNoWormOrPlant NEVER take dough, porridge, bread, potato, corn, sweet/fruit
// boilies, cheese, algae, NOR earthworms/redworms/maggots/casters/bloodworm.
var strictPredatorNoWormOrPlant = map[string]bool{
	"n.pike":      true,
	"e.pikeperch": true,
	"barsch":      true,
	"walleye":     true,
	"taimen":      true,
	"a_salmon":    true,
	"l_salmon":    true,
	"k_salmon":    true,
	"bs_salmon":   true,
	"chavycha":    true,
	"kijuch":      true,
	"keta":        true,
	"nerka":       true,
	"gorbusha":    true,
	"agar":        true,
	"sgar":        true,
	"wfish":       true,
	"nelma":       true,
}

// predatorNoPlantOrDough NEVER take dough, porridge, bread, potato, corn, sweet/fruit/spice
// boilies, cheese, or algae (but MAY take worms/nightcrawlers/insects/larvae/fish-pieces as in RF4).
var predatorNoPlantOrDough = map[string]bool{
	"riv_brown_trout":  true,
	"riv_rb_trout":     true,
	"sevan_trout":      true,
	"gc_smelt":         true,
	"a_grayling":       true,
	"os_grayling":      true,
	"zs_grayling":      true,
	"lenok_o":          true,
	"lenok_t":          true,
	"mikija":           true,
	"malma":            true,
	"kunja":            true,
	"a_char":           true,
	"chartus_kuoriius": true,
	"salvel_l":         true,
	"palia_lud":        true,
	"palia_kr":         true,
	"dr_char":          true,
	"golets_lev":       true,
	"neiva":            true,
	"perch":            true,
	"burbot":           true,
	"eel":              true,
	"w_catfish":        true,
	"w_catfish_a":      true,
	"a_catfish":        true,
	"ch_catfish":       true,
	"fhcatfish":        true,
	"lm_b_bass":        true,
	"sm_bass":          true,
	"sp_bass":          true,
	"bp_bass":          true,
	"hs_bass":          true,
	"s_bass":           true,
	"wh_bass":          true,
	"asp":              true,
}

// activeLureChasers strike upward smoothly at moving spinners/spoons/topwaters in shallow
// rivers & upper water columns without hitting a 99% depth-layer cliff.
var activeLureChasers = map[string]bool{
	"riv_brown_trout": true, "riv_rb_trout": true, "sevan_trout": true, "gc_smelt": true,
	"a_grayling": true, "os_grayling": true, "zs_grayling": true,
	"lenok_o": true, "lenok_t": true, "mikija": true, "malma": true, "kunja": true,
	"e.chub": true, "s.orfe": true, "asp": true, "perch": true, "n.pike": true,
	"taimen": true, "a_salmon": true, "l_salmon": true, "k_salmon": true, "bs_salmon": true,
	"chavycha": true, "kijuch": true, "keta": true, "nerka": true, "gorbusha": true,
	"lm_b_bass": true, "sm_bass": true, "sp_bass": true, "bp_bass": true,
	"hs_bass": true, "s_bass": true, "wh_bass": true, "black_crappie": true, "white_crappie": true,
	"chartus_kuoriius": true, "a_char": true, "salvel_l": true, "dr_char": true, "golets_lev": true,
	"trib_h": true, "chan_m": true, "wfish": true, "nelma": true,
}

// bottomOnlyLurePredators stay near the bottom; shallow-running spinners near the surface
// (layer < 0.30) must strongly damp them so UL spinners don't spam undersized zander/burbot.
var bottomOnlyLurePredators = map[string]bool{
	"e.pikeperch": true,
	"barsch":      true,
	"walleye":     true,
	"burbot":      true,
	"w_catfish":   true,
	"w_catfish_a": true,
	"a_catfish":   true,
	"ch_catfish":  true,
	"fhcatfish":   true,
}

var largeLurePredators = map[string]bool{
	"n.pike": true, "e.pikeperch": true, "barsch": true, "walleye": true,
	"w_catfish": true, "w_catfish_a": true, "a_catfish": true, "taimen": true,
	"chavycha": true, "a_salmon": true, "l_salmon": true, "k_salmon": true,
	"bs_salmon": true, "salvel_l": true, "a_char": true, "chartus_kuoriius": true,
	"palia_lud": true, "palia_kr": true, "dr_char": true, "riv_brown_trout": true,
	"riv_rb_trout": true, "sevan_trout": true, "gc_smelt": true, "asp": true,
	"nelma": true, "kijuch": true, "keta": true, "kunja": true, "malma": true,
	"mikija": true, "lm_b_bass": true, "sm_bass": true, "sp_bass": true,
	"bp_bass": true, "agar": true, "sgar": true,
	"atl_cod": true, "coalfish": true, "halibut_w": true, "halibut_b": true,
	"molva": true, "m_molva": true, "lamna_n": true, "thynnus_t": true, "x_gladius": true,
}

var pelagicColdwaterZeroShallow = map[string]bool{
	"vendace": true, "syb_vendace": true, "sig": true, "sig_black": true,
	"sig_kuor": true, "sig_ludoga": true, "sig_o_l": true, "sig_ostr": true,
	"sig_p": true, "sig_valaam": true, "sig_vouksa": true, "sv_sig": true,
	"ripus": true, "peled": true,
}

var deepColdwaterShallowBlocked = map[string]bool{
	"salvel_l": true, "a_char": true, "chartus_kuoriius": true,
	"palia_lud": true, "palia_kr": true, "dr_char": true,
	"gc_smelt": true, "burbot": true,
}

var shallowReedSpecies = map[string]bool{
	"n.pike": true, "crucian": true, "c.carp": true, "tench": true,
	"g_tench": true, "rudd": true, "frog": true,
}

var fastRetrievePredators = map[string]bool{
	"asp": true, "riv_brown_trout": true, "riv_rb_trout": true, "sevan_trout": true,
	"perch": true, "a_salmon": true, "l_salmon": true, "kijuch": true, "gorbusha": true,
	"a_grayling": true, "os_grayling": true, "zs_grayling": true, "makrel": true,
}

func isSoftMicroLureType(lt int64) bool {
	switch lt {
	case 3, 8, 9, 11, 16, 19: // foam/softplastic/wacky/fly/micro-jig
		return true
	}
	return false
}

func isBiologicalPlantOrDoughBait(b ruleBait) bool {
	if b.category != catBait {
		return false
	}
	switch b.baitType {
	case 8, 9, 10, 11, 13, 17: // boilies, pellets, artificial corn, tigernuts, dough/porridge, zig
		// Fishy/meaty/worm boilies & pellets are allowed for catfish/sturgeons, handled below.
		return true
	case 1:
		low := strings.ToLower(b.id)
		for _, kw := range []string{
			"boil_", "bread", "potato", "corn", "wheat", "pea", "oat", "semolina",
			"barley", "cheese", "watergrass", "cabbage", "dough", "porridge",
			"testo", "kasha", "pasta", "milk", "honey", "garlic", "cottage",
		} {
			if strings.Contains(low, kw) {
				return true
			}
		}
	}
	return false
}

func isBiologicalEarthwormOrSmallMaggot(b ruleBait) bool {
	if b.category != catBait {
		return false
	}
	if b.baitType == 6 {
		// All earthworms, compost worms, redworms, nightcrawler, leech -> blocked for strict pike/zander/salmon/taimen
		// (exception: nightcrawler vypolzok_01 / leech black_leech allowed ONLY for non-strict predators).
		return true
	}
	if b.baitType == 2 {
		switch b.id {
		case "maggot", "maggot_caster", "bloodworm", "caddisfly", "scolytinae":
			return true
		}
	}
	return false
}

// largeTerrestrialInsectSpecies are the freshwater species that biologically feed on
// large terrestrial/aquatic insects (cricket, grasshopper, maybug, dorbeetle, waterbug).
// Excludes sleeper, roach, crucian, gibel, tench, bream, silver bream, ruffe, gudgeon,
// eel, pike, zander, burbot, carp, crayfish, and mussels.
var largeTerrestrialInsectSpecies = map[string]bool{
	"e.chub": true, "s.orfe": true, "dace": true, "syb_elets": true,
	"asp": true, "rudd": true, "sabrefish": true, "shemaya": true, "shemaya_cha": true,
	"frog": true, "c_barbel": true, "short_barbel": true,
	// Salmonids (trout, grayling, char, salmon, lenok, taimen, nelma)
	"riv_brown_trout": true, "riv_rb_trout": true, "sevan_trout": true,
	"a_grayling": true, "os_grayling": true, "zs_grayling": true,
	"a_char": true, "salvel_l": true, "chartus_kuoriius": true, "dr_char": true,
	"palia_kr": true, "palia_lud": true, "golets_lev": true, "malma": true,
	"kunja": true, "mikija": true, "neiva": true, "taimen": true,
	"lenok_o": true, "lenok_t": true, "nelma": true,
	"a_salmon": true, "l_salmon": true, "k_salmon": true, "bs_salmon": true,
	"chavycha": true, "keta": true, "nerka": true, "onkor_m": true,
	"onkor_mg": true, "kijuch": true, "gorbusha": true,
	// American bass / sunfish / crappie (Elk Lake)
	"lm_b_bass": true, "sm_bass": true, "sp_bass": true, "wh_bass": true, "str_bass": true,
	"b_gill": true, "p_sunfish": true, "warm": true, "black_crappie": true, "white_crappie": true,
	"bp_bass": true, "hs_bass": true, "rock_bass": true, "g_sunfish": true, "r_sunfish": true,
}

// flyingSurfaceInsectSpecies are the freshwater species that feed on flying surface
// insects (fly, mayfly, gadfly, gadfly_little).
var flyingSurfaceInsectSpecies = map[string]bool{
	"c_bleak": true, "frog": true, "rudd": true, "dace": true, "syb_elets": true,
	"e.chub": true, "s.orfe": true, "asp": true, "sabrefish": true,
	"shemaya": true, "shemaya_cha": true, "c_herring": true, "bs_herring": true,
	"golyan": true, "l_minnow": true, "perch": true,
	// Whitefish & coregonids
	"sig_volkhov": true, "sig_ladoga": true, "sig_vuoksa": true, "sig_kuori": true,
	"sig_p": true, "sig_valaam": true, "sig_ludoga": true, "sig_s": true,
	"peled": true, "omul": true, "muksun": true, "chir": true, "valyok": true,
	"vendace": true, "syb_vendace": true, "tugun": true,
	// Salmonids
	"riv_brown_trout": true, "riv_rb_trout": true, "sevan_trout": true,
	"a_grayling": true, "os_grayling": true, "zs_grayling": true,
	"a_char": true, "salvel_l": true, "chartus_kuoriius": true, "dr_char": true,
	"palia_kr": true, "palia_lud": true, "golets_lev": true, "malma": true,
	"kunja": true, "mikija": true, "neiva": true, "taimen": true,
	"lenok_o": true, "lenok_t": true, "nelma": true,
	"a_salmon": true, "l_salmon": true, "k_salmon": true, "bs_salmon": true,
	"chavycha": true, "keta": true, "nerka": true, "onkor_m": true,
	"onkor_mg": true, "kijuch": true, "gorbusha": true,
	// American panfish / bass (Elk Lake)
	"lm_b_bass": true, "sm_bass": true, "sp_bass": true, "wh_bass": true, "str_bass": true,
	"b_gill": true, "p_sunfish": true, "warm": true, "black_crappie": true, "white_crappie": true,
	"bp_bass": true, "hs_bass": true, "rock_bass": true, "g_sunfish": true, "r_sunfish": true,
}

// bigBottomInsectSpecies are the freshwater species that take heavy bottom-dwelling
// large insect baits (mole cricket gryllotalpa, rhino beetle larva unibeetle_larva, maybug_larva).
var bigBottomInsectSpecies = map[string]bool{
	// Sturgeons & sterlets
	"sterlet": true, "syb_sterlet": true, "r_sturgeon": true, "st_sturgeon": true,
	"p_sturgeon": true, "osetr_ship": true, "zs_sturgeon": true, "osetr_balt": true,
	"l_sturgeon": true, "beluga": true, "ch_beluga": true, "kaluga": true,
	// Catfish & burbot & barbel
	"w_catfish": true, "w_catfish_a": true, "a_catfish": true, "ch_catfish": true, "fhcatfish": true,
	"burbot": true, "c_barbel": true, "short_barbel": true,
	// Large cyprinids / carp / amur / buffalo / chub / orfe
	"e.chub": true, "s.orfe": true, "buffalo_b": true, "buffalo_black": true,
	"carp": true, "m_carp": true, "l_carp": true, "n_carp": true, "r_carp": true,
	"common_carp": true, "g_carp": true, "g_carp_albino": true, "b_carp": true,
	// Salmonids & Elk Lake bass/sunfish
	"riv_brown_trout": true, "riv_rb_trout": true, "sevan_trout": true,
	"a_grayling": true, "os_grayling": true, "zs_grayling": true, "taimen": true,
	"lenok_o": true, "lenok_t": true, "a_salmon": true, "l_salmon": true,
	"lm_b_bass": true, "sm_bass": true, "sp_bass": true, "b_gill": true, "p_sunfish": true,
	"black_crappie": true, "white_crappie": true, "fwdrum": true,
}

func freshwaterInsectBaitAllowed(fishKey string, b ruleBait) bool {
	switch b.id {
	case "cricket", "grasshopper", "maybug", "dorbeetle", "waterbug":
		if largeTerrestrialInsectSpecies[fishKey] {
			return true
		}
		if b.id == "waterbug" && (fishKey == "perch" || fishKey == "w_catfish" || fishKey == "w_catfish_a") {
			return true
		}
		if b.id == "maybug" && (fishKey == "w_catfish" || fishKey == "w_catfish_a") {
			return true
		}
		return false
	case "fly", "mayfly", "gadfly", "gadfly_little":
		return flyingSurfaceInsectSpecies[fishKey]
	case "gryllotalpa", "unibeetle_larva", "maybug_larva":
		return bigBottomInsectSpecies[fishKey]
	}
	if b.baitType == 7 {
		return largeTerrestrialInsectSpecies[fishKey] || flyingSurfaceInsectSpecies[fishKey]
	}
	return true
}

// freshwaterBiologicalNaturalBaitFactor enforces hard biological diet laws for natural baits
// across all 17 freshwater waterbodies so broken text rules or tier-1 noise can never let
// pike bite worms/dough, zander bite bread/pineapple, or sleeper/roach/tench/gibel bite insects.
func freshwaterBiologicalNaturalBaitFactor(loc, fishKey string, b ruleBait) float64 {
	if !freshwaterLakes17[loc] || b.category != catBait {
		return 1.0
	}
	// Strict biological insect separation: crickets, grasshoppers, beetles, flies, gadflies,
	// mole crickets, and large beetle larvae cannot be caught by sleeper, roach, crucian,
	// gibel, tench, bream, ruffe, gudgeon, eel, pike, or zander.
	if b.baitType == 7 || b.id == "unibeetle_larva" || b.id == "maybug_larva" {
		if !freshwaterInsectBaitAllowed(fishKey, b) {
			return 0.0
		}
	}
	// Northern Pike (n.pike) hunts livebait fish, frogs, and lures, never dead fish_pieces,
	// fish fillet strips (baitType=14), or crab/crayfish meat chunks.
	if fishKey == "n.pike" && (b.id == "fish_pieces" || b.id == "fish_flesh" || b.id == "meat_piece" ||
		b.id == "crab_meat" || b.id == "crawfish_meat" || b.baitType == 14) {
		return 0.0
	}
	// Filter-feeding bivalves (zebra mussel, river mussel) never take livebait, frogs,
	// fish pieces, boilies/pop-ups, pellets, tigernuts, artificial corn, or garlic/sweet doughs.
	if fishKey == "freshwater_mussel" || fishKey == "dreissena" {
		switch b.baitType {
		case 3, 4, 8, 9, 10, 11, 14, 15, 17:
			return 0.0
		}
		low := strings.ToLower(b.id)
		switch low {
		case "fish_pieces", "meat_piece", "dough_garlic", "dough_honey", "dough_egg",
			"dough_sweet", "dough_cottage", "dough_pea", "dough_semolina":
			return 0.0
		}
		if strings.HasPrefix(low, "dough_") || strings.HasSuffix(low, "_lf") {
			return 0.0
		}
		return 1.0
	}
	// Pure coarse freshwater species (carp, koi, F1, crucian, tench, roach, bream, dace,
	// bleak, nase, frog, etc. — excluding crayfish, eel, and bottom-feeding river sturgeons)
	// never eat fish pieces, livebait, frogs, or marine fillets/deadbaits.
	if pureCoarseZeroLureSpecies[fishKey] && fishKey != "crawfish" && fishKey != "eel" &&
		fishKey != "sterlet" && fishKey != "syb_sterlet" && fishKey != "r_sturgeon" &&
		fishKey != "st_sturgeon" && fishKey != "p_sturgeon" && fishKey != "osetr_ship" &&
		fishKey != "zs_sturgeon" && fishKey != "beluga" && fishKey != "ch_beluga" &&
		fishKey != "kaluga" {
		switch b.baitType {
		case 3, 4, 14, 15:
			return 0.0
		}
		if b.id == "fish_pieces" || b.id == "fish_flesh" || b.id == "meat_piece" || strings.HasSuffix(b.id, "_lf") {
			return 0.0
		}
	}
	// Pelagic whitefish, vendace, smelt, and herring never take carp boilies, pellets,
	// tigernuts, artificial corn, or zig balls (prevents 50g vendace swallowing 25mm krill pellets!).
	if ulSmallLureSpecies[fishKey] {
		switch b.baitType {
		case 8, 9, 10, 11, 17:
			return 0.0
		}
	}
	// Cabbage leaf (cabbage) is a classic grass/black carp (Amur) and herbivore bait;
	// regular common/mirror/leather/linear/frame/koi carp do not take cabbage leaf.
	if strings.EqualFold(b.id, "cabbage") {
		switch fishKey {
		case "carp", "m_carp", "n_carp", "l_carp", "r_carp", "common_carp", "karasekarp",
			"din_m_carp", "din_l_carp", "din_n_carp",
			"carp_albino", "carp_ghost", "carp_red",
			"m_carp_albino", "m_carp_ghost", "m_carp_red",
			"l_carp_albino", "l_carp_ghost",
			"r_carp_albino", "r_carp_ghost",
			"n_carp_albino", "n_carp_ghost",
			"hi_utsri", "kohaku", "m_goshiki", "midori_g",
			"n_asagi", "o_ogon", "s_freaks", "yotsushiro":
			return 0.0
		}
	}
	// Grass Frog (Grasfrosch): strictly takes surface fly (Fliege) and mayfly (Eintagsfliege) only.
	if fishKey == "frog" {
		if b.id == "fly" || b.id == "mayfly" {
			return 1.0
		}
		return 0.0
	}
	// Small cyprinids / panfish never take giant carp tigernuts (baitType == 11).
	if b.baitType == 11 {
		switch fishKey {
		case "dace", "syb_elets", "trib_h", "c_bleak", "c.roach", "rudd", "s.bream",
			"gudgeon", "syb_gudgeon", "vobla", "taran", "syb_roach", "l_minnow",
			"golyan", "shemaya", "shemaya_cha", "sabrefish":
			return 0.0
		}
	}
	if strictPredatorNoWormOrPlant[fishKey] {
		if isBiologicalPlantOrDoughBait(b) || isBiologicalEarthwormOrSmallMaggot(b) {
			return 0.0
		}
		return 1.0
	}
	if predatorNoPlantOrDough[fishKey] {
		if isBiologicalPlantOrDoughBait(b) {
			// Catfish may take fishy/meaty/crab/halibut/worm pellets & boilies (handled by amber_lake_rules.go).
			if fishKey == "w_catfish" || fishKey == "w_catfish_a" || fishKey == "a_catfish" ||
				fishKey == "ch_catfish" || fishKey == "fhcatfish" {
				if isCarpRigBait(b) {
					m := carpBaitFlavorMask(b)
					if m&(flavorFishMeat|flavorWorm) != 0 && b.baitType != 10 {
						return 1.0
					}
				}
			}
			return 0.0
		}
		return 1.0
	}
	return 1.0
}

// freshwaterFishPiecesPerchFactor keeps European perch (a visual daytime predator) from
// dominating dead fish_pieces bottom rigs: rare daytime occasional catch (0.10x), and
// near-zero at night (0.02x) so burbot, eel, catfish, pike, zander, and crayfish lead.
func freshwaterFishPiecesPerchFactor(loc, fishKey string, b ruleBait, now time.Time) float64 {
	if !freshwaterLakes17[loc] || fishKey != "perch" || b.category != catBait {
		return 1.0
	}
	if b.id != "fish_pieces" && b.id != "fish_flesh" {
		return 1.0
	}
	if !now.IsZero() {
		_, hour := worldDayAndHour(now.Unix())
		if hour >= 21 || hour < 5 {
			return 0.02
		}
	}
	return 0.10
}

// microMouthHookFilteredSpecies are tiny-mouth freshwater species (trophy <= ~450 g)
// that cannot realistically swallow large #1/0-#4/0 single/carp hooks (size >= 20, >= 9 mm).
var microMouthHookFilteredSpecies = map[string]bool{
	"a.sleeper": true, "gudgeon": true, "syb_gudgeon": true, "c_bleak": true,
	"ruffe": true, "ruffe_n": true, "frog": true, "vjun": true, "stone_loach": true,
	"vendace": true, "syb_vendace": true, "tugun": true, "e_smelt": true, "a_smelt": true,
	"golyan": true, "l_minnow": true, "stickleback": true, "stickleback_ss": true,
	"u_lamprey": true, "freshwater_mussel": true, "dreissena": true, "crawfish": true,
}

// smallMouthHookFilteredSpecies are small-to-medium panfish/cyprinids filtered out by
// giant #3/0-#5/0 trophy hooks (size >= 22, >= 12 mm).
var smallMouthHookFilteredSpecies = map[string]bool{
	"c.roach": true, "syb_roach": true, "taran": true, "vobla": true,
	"crucian": true, "c.carp": true, "s.bream": true, "dace": true, "syb_elets": true,
	"rudd": true, "c_nase": true, "sabrefish": true, "shemaya": true, "shemaya_cha": true,
	"w_bream": true, "b_bream": true, "v_bream": true, "b_gill": true, "p_sunfish": true,
	"perch": true,
}

// freshwaterHookSizeFactor enforces realistic hook-size selectivity on freshwater maps:
// large single/carp hooks (#1/0 = size 20, #2/0 = size 21, #3/0+ = size 22+) filter out
// tiny-mouth microfish (like 33g Amur Sleeper or 40g Gudgeon) while keeping full odds
// for large target species (eel, burbot, catfish, carp, tench, bream, pike, zander, sturgeon).
func freshwaterHookSizeFactor(loc, fishKey string, hook gearPhysicsSpec) float64 {
	if !freshwaterLakes17[loc] || !hook.HookPresent || hook.HookSize < 18 {
		return 1.0
	}
	if microMouthHookFilteredSpecies[fishKey] {
		switch {
		case hook.HookSize >= 21: // #2/0+ (>= 10 mm)
			return 0.0
		case hook.HookSize == 20: // #1/0 (9 mm)
			return 0.04
		case hook.HookSize == 19: // #1 (8.5 mm)
			return 0.18
		default: // size 18 (#2, 8 mm)
			return 0.45
		}
	}
	if smallMouthHookFilteredSpecies[fishKey] {
		switch {
		case hook.HookSize >= 24: // #5/0+ (>= 16 mm)
			return 0.0
		case hook.HookSize >= 22: // #3/0-#4/0 (12-14 mm)
			return 0.12
		case hook.HookSize == 21: // #2/0 (10 mm)
			return 0.35
		}
	}
	return 1.0
}

// lureSpeciesCompatibilityFactor applies unbreakable biological lure-size & lure-type laws
// across all 18 waters without blanket-banning UL whitefish/vendace.
func lureSpeciesCompatibilityFactor(loc, fishKey string, b ruleBait) float64 {
	if b.category != catLure || (!freshwaterLakes17[loc] && loc != marineNorthSeaStatLoc) {
		return 1.0
	}
	if pureCoarseZeroLureSpecies[fishKey] {
		return 0.0
	}
	if fishKey == "burbot" && (b.lureType == 2 || strings.Contains(strings.ToLower(b.id), "spoon")) {
		return 0.0
	}
	if archipelTrollingSturgeons[fishKey] {
		if b.lureType == 4 && b.sizeClass >= 2 {
			return 1.0
		}
		return 0.0
	}
	if microWackyOnlyLureSpecies[fishKey] {
		if isSoftMicroLureType(b.lureType) && (b.sizeClass <= 1 || b.sizeClass == 0) {
			return 1.0
		}
		return 0.0
	}
	if ulSmallLureSpecies[fishKey] {
		if b.lureType == 7 || b.sizeClass >= 3 {
			return 0.0
		}
		if b.sizeClass <= 1 {
			// Damped 0.45x so trout/grayling/perch lead on UL spinners while vendace/whitefish stay catchable.
			return 0.45
		}
		if fishKey == "vendace" || fishKey == "syb_vendace" || fishKey == "tugun" ||
			fishKey == "e_smelt" || fishKey == "a_smelt" {
			return 0.04
		}
		return 0.12
	}
	// Small-mouth river salmonids/cyprinids never hit giant trolling wobblers (110-140mm) or jerkbaits.
	switch fishKey {
	case "a_grayling", "os_grayling", "zs_grayling":
		if b.lureType == 7 || b.sizeClass >= 3 || b.sizeMM >= 95 {
			return 0.0
		}
	case "e.chub", "s.orfe", "perch":
		if b.lureType == 7 {
			return 0.0
		}
		if b.sizeClass >= 3 || b.sizeMM >= 100 {
			return 0.08
		}
	}
	return 1.0
}

// freshwaterLureLayerFactor replaces the brutal 99% cliff for lures with a biologically
// realistic vertical strike envelope:
//   - Active chasers (grayling, trout, chub, ide, perch, pike, asp, salmon, taimen, bass)
//     readily strike upward at a steady spinner/spoon in shallow rivers (<= 3.5 m).
//   - True bottom predators (zander, Volga zander, burbot, catfish) stay bottom-bound and
//     are strongly damped when a lure runs high near the surface (layer < 0.30).
func freshwaterLureLayerFactor(loc, fishKey string, target, layerMin, layerMax, waterM, floor float64) float64 {
	if !freshwaterLakes17[loc] {
		if target < layerMin-biteGateLayerTol || target > layerMax+biteGateLayerTol {
			return floor
		}
		return 1.0
	}
	if activeLureChasers[fishKey] {
		if target < layerMin {
			if waterM > 0 && waterM <= 3.5 {
				// Shallow river/bay: predators shoot up to hit surface-skimming spinners (0.80..1.0).
				gap := layerMin - target
				return clampFloat(1.0-0.25*gap, 0.78, 1.0)
			}
			// Deep lake: smooth upward reach up to 0.35 above LayerMin (0.20..1.0).
			gap := layerMin - target
			t := clampFloat(1.0-gap/0.35, 0, 1)
			return 0.20 + 0.80*t*t*(3-2*t)
		}
		if target > layerMax+biteGateLayerTol {
			gap := target - (layerMax + biteGateLayerTol)
			t := clampFloat(1.0-gap/0.30, 0, 1)
			return 0.18 + 0.82*t*t*(3-2*t)
		}
		return 1.0
	}
	if bottomOnlyLurePredators[fishKey] {
		if target < layerMin-biteGateLayerTol {
			gap := (layerMin - biteGateLayerTol) - target
			t := clampFloat(1.0-gap/0.25, 0, 1)
			return 0.03 + 0.97*t*t*(3-2*t)
		}
		if target > layerMax+biteGateLayerTol {
			return math.Max(floor, 0.20)
		}
		return 1.0
	}
	if target < layerMin-biteGateLayerTol || target > layerMax+biteGateLayerTol {
		return floor
	}
	return 1.0
}

// classifyLureColor maps catalog lure names / IDs into Natural (clear/sunny) vs
// Bright/Contrast (cloudy/rain/dusk/deep), with a stable deterministic fallback for
// numbered colorways (001..015) so every variant has a clear weather niche.
func classifyLureColor(b ruleBait) lureColorClass {
	low := strings.ToLower(b.id + " " + b.name)
	for _, kw := range []string{
		"gold", "gld", "cop", "copper", "red", "orn", "orange", "yel", "yellow", "fl", "neon",
		"chart", "fire", "tiger", "pink", "ros", "grn", "green", "lime", "fluo", "glow",
		"金", "铜", "红", "橙", "黄", "荧光", "绿", "粉",
	} {
		if strings.Contains(low, kw) {
			return lureColorBright
		}
	}
	for _, kw := range []string{
		"sil", "silver", "chr", "chrome", "blu", "blue", "blk", "black", "gry", "gray", "grey",
		"wht", "white", "brn", "brown", "nat", "perch", "vendace", "roach", "smelt", "bra", "bl_",
		"银", "蓝", "黑", "灰", "白", "棕", "自然", "原色",
	} {
		if strings.Contains(low, kw) {
			return lureColorNatural
		}
	}
	if spotHash64("lure-color", b.id)%2 == 0 {
		return lureColorNatural
	}
	return lureColorBright
}

// lureColorAndRetrieveFactor rewards authentic angling choices:
//   - Sunny / midday: natural, silver, blue, and dark tones shine; neon/shock tones dip.
//   - Cloudy / rain / fog / dusk / night / deep water (>= 8m): gold, copper, red, firetiger, neon shine.
//   - Cold water / dusk / night: slower retrieve & twitch/jig/stop-go excel; burning fast dips.
//   - Warm midday & active chasers: medium-to-fast retrieve excels.
func lureColorAndRetrieveFactor(loc, fishKey string, b ruleBait, c fishRollContext) float64 {
	if b.category != catLure || (!freshwaterLakes17[loc] && loc != marineNorthSeaStatLoc) {
		return 1.0
	}
	switch b.lureType {
	case 1, 2, 4, 5, 7, 10, 20:
	default:
		return 1.0
	}

	mult := 1.0
	color := classifyLureColor(b)

	lowLight := false
	brightSun := false
	if !c.now.IsZero() {
		_, hour := worldDayAndHour(c.now.Unix())
		if hour < 7 || hour >= 19 {
			lowLight = true
		} else if hour >= 10 && hour <= 16 {
			brightSun = true
		}
	}
	if c.weather.known {
		switch c.weather.kind {
		case fishingWeatherRain, fishingWeatherCloudy:
			lowLight = true
			brightSun = false
		case fishingWeatherClear:
			if !lowLight {
				brightSun = true
			}
		}
		if c.weather.fog >= 0.35 {
			lowLight = true
			brightSun = false
		}
	}
	if waterM := c.floatWaterDepthM(); waterM >= 8.0 && c.lureLayer >= 0.55 {
		lowLight = true
		brightSun = false
	}

	if lowLight {
		if color == lureColorBright {
			mult *= 1.32
		} else if color == lureColorNatural {
			mult *= 0.72
		}
	} else if brightSun {
		if color == lureColorNatural {
			mult *= 1.28
		} else if color == lureColorBright {
			mult *= 0.68
		}
	}

	if c.lureSpeed > 0 {
		coldOrDusk := lowLight || (c.weather.known && c.weather.airTemp <= 10.0)
		if coldOrDusk {
			switch {
			case c.lureSpeed <= 24:
				mult *= 1.16
			case c.lureSpeed >= 38:
				mult *= 0.72
			}
		} else if fastRetrievePredators[fishKey] {
			switch {
			case c.lureSpeed >= 16 && c.lureSpeed <= 38:
				mult *= 1.15
			case c.lureSpeed <= 8:
				mult *= 0.85
			}
		}
	}
	if c.lureAction != "" {
		switch c.lureAction {
		case "twitch", "walk_dog", "stop_and_go", "jig_step":
			if b.lureType == 7 || b.lureType == 5 || b.lureType == 4 || b.lureType == 10 {
				mult *= 1.12
			}
		}
	}

	return clampFloat(mult, 0.45, 1.65)
}

// freshwaterShallowDepthFactor keeps pelagic coldwater/deep species (vendace, whitefish,
// lake/arctic/Kuori char, burbot) out of shallow 1.4 m reed bays while giving reed pike
// and stillwater panfish a natural shallow-reed presence boost.
func freshwaterShallowDepthFactor(loc, fishKey string, waterM float64) float64 {
	if !freshwaterLakes17[loc] || waterM <= 0 {
		return 1.0
	}
	// On fast gravel mountain rivers (Belaya, Tunguska), humpback whitefish / Kleine Bodenrenke (sig_p)
	// actively hunts in 1.5-2.5 m current channels; keep the <2.5 m shallow-bay guard for lakes (Kuori, Ladoga, etc.).
	if pelagicColdwaterZeroShallow[fishKey] && !(fishKey == "sig_p" && (loc == "白河" || loc == "下通古斯卡河")) {
		if waterM < 2.5 {
			return 0.0
		}
		if waterM < 3.5 {
			return 0.18
		}
		return 1.0
	}
	if deepColdwaterShallowBlocked[fishKey] {
		if fishKey == "burbot" {
			// Burbot roam shallower 1.5-2.5m bottom edges at night (natural bycatch on eel spots).
			if waterM < 2.5 {
				return 0.35
			}
			if waterM < 3.5 {
				return 0.65
			}
			return 1.0
		}
		if waterM < 2.5 {
			return 0.04
		}
		if waterM < 3.5 {
			return 0.25
		}
		return 1.0
	}
	// Shallow reed pike boost applies to reed-lined lakes/slow rivers, NOT fast gravel mountain rivers (Belaya, Jama).
	if shallowReedSpecies[fishKey] && waterM >= 0.6 && waterM <= 3.5 &&
		!(fishKey == "n.pike" && (loc == "白河" || loc == "亚马河")) {
		return 1.25
	}
	return 1.0
}

// applyLureTypeHuntSelectivity couples lure type to predator size & Trophy odds:
// Jerkbait > Topwater/Popper/Big Crankbait > Spoon/Mid Wobbler > Small UL Spinner.
func applyLureTypeHuntSelectivity(fishKey string, b ruleBait, w1, w2, w3, w4 *float64) {
	if b.category != catLure || !largeLurePredators[fishKey] || w1 == nil || w2 == nil || w3 == nil || w4 == nil {
		return
	}
	switch {
	case b.lureType == 7: // Jerkbait: premier trophy/big-pike weapon
		if *w1 > 0 {
			shift := *w1 * 0.65
			*w1 -= shift
			*w2 += shift
		}
		*w3 *= 1.55
		*w4 *= 1.35
	case b.lureType == 5 || b.lureType == 10 || (b.lureType == 4 && (b.sizeClass >= 3 || b.sizeMM >= 80)):
		// Topwater / Popper / Mouse / Large Wobbler: strong big-fish selectivity
		if *w1 > 0 {
			shift := *w1 * 0.45
			*w1 -= shift
			*w2 += shift
		}
		*w3 *= 1.25
		*w4 *= 1.15
	case (b.lureType == 1 || b.lureType == 20) && b.sizeClass <= 1:
		// Tiny UL spinners catch plenty of fish, but fewer trophy apex predators
		switch fishKey {
		case "n.pike", "taimen", "e.pikeperch", "w_catfish", "w_catfish_a", "a_catfish", "chartus_kuoriius", "chavycha":
			*w3 *= 0.65
			*w4 *= 0.60
		}
	}
}

func (s *Server) primaryMountedLure(ctx context.Context, c fishRollContext) (ruleBait, bool) {
	if s == nil || s.DB == nil || len(c.baits) == 0 {
		return ruleBait{}, false
	}
	for _, id := range c.baits {
		if id == "" {
			continue
		}
		b, ok := s.cachedBaitDefinition(ctx, c, id)
		if ok && b.category == catLure {
			return b, true
		}
	}
	return ruleBait{}, false
}

func (s *Server) applyLureHuntSelectivity(ctx context.Context, key string, c fishRollContext, w1, w2, w3, w4 *float64) {
	if s != nil && s.tunableF("lure_realism_enabled", 1) == 0 {
		return
	}
	if b, ok := s.primaryMountedLure(ctx, c); ok {
		applyLureTypeHuntSelectivity(key, b, w1, w2, w3, w4)
	}
}
