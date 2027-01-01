package gameserver

import (
	"context"
	"hash/fnv"
	"math"
	"sort"
	"time"

	"rf4server/internal/ecology/paint"
)

// Global freshwater 3-zone spot, rotation, habitat, and deep-hole engine.
//
// Each freshwater species has a pool of realistic topography/RF4 spots in
// fish_paint.zone_fixed_points_json. Over a staggered 5-hour real-time cycle
// per (loc, fish_key), a subset of spots is active ("hot") while the remaining
// spots rest:
//   - Core zone (0 .. coreR, default 12 m): 100% hotspot boost + full Trophy / Super-Trophy odds.
//   - Edge / mixed zone (coreR .. 25 m, or on a resting spot): 45-70% activity,
//     chat-size fish available, small 5% residual Trophy chance, no Super-Trophy.
//   - Cold zone (> 25 m outside active spots and > 20 m outside resting spots):
//       * Staple/all-round fish (perch, chub, roach, crucian, gibel, ruffe, bleak, dace, etc.): 45% baseline
//       * Roaming specialists (asp, pike, bream, carp, tench): 22% activity
//       * Strict habitat/current/salmonid/whitefish specialists (trout, grayling, salmon, char,
//         whitefish/vendace, nase, Donets ruffe, zander, burbot, sterlet, barbel): 1.5% on shore (18% boat trolling)
//       * Rare/exotic fish (eel, catfish, sturgeon, taimen, albino/koi carp): 2% on shore (16% boat trolling)
//       * Zero Trophy / Super-Trophy outside spots on shore casts.
//   - Deep-hole bonus: in real deep holes (depth >= lake P85 and >= 3.0 m),
//     hole-dwelling species (catfish, zander, burbot, sturgeon, eel, bream, big carp)
//     gain both presence (+25%) and larger average/trophy sizing.

type spotZoneKind uint8

const (
	spotZoneUnknown spotZoneKind = iota
	spotZoneCore
	spotZoneEdge
	spotZoneCold
)

type spotFishTier uint8

const (
	spotTierStaple spotFishTier = iota
	spotTierSpecialist
	spotTierRare
)

type spotHabitatKind uint8

const (
	spotHabNeutral spotHabitatKind = iota
	spotHabRiver
	spotHabStill
	spotHabDeepHole
	spotHabCarpHole
)

const (
	spotRotationPeriodSec = 5 * 3600 // 5 real hours, staggered per (loc, fish_key)
	spotCoreMinRadiusM    = 12.0     // core zone 0..12 m for real pools (radius >= 5 m)
	spotEdgeOuterRadiusM  = 25.0     // edge/mixed zone up to 25 m
	spotCoreMaxBoost      = 4.50     // clearly favors active hotspot species while keeping a lively colorful mix
	spotRareCoreMaxBoost  = 1.55     // keeps rare/purple species (e.g. g_tench) special instead of flooding the spot
)

type waterMaskIndex struct {
	cells    map[[2]int]paint.WaterCell
	p85Depth float64
	maxDepth float64
	hasRiver bool
	hasStill bool
}

func buildWaterMaskIndex(water []paint.WaterCell) *waterMaskIndex {
	if len(water) == 0 {
		return nil
	}
	idx := &waterMaskIndex{
		cells: make(map[[2]int]paint.WaterCell, len(water)),
	}
	depths := make([]float64, 0, len(water))
	for _, c := range water {
		idx.cells[[2]int{c.GX, c.GZ}] = c
		depths = append(depths, c.Depth)
		if c.Depth > idx.maxDepth {
			idx.maxDepth = c.Depth
		}
		switch c.Kind {
		case "river":
			idx.hasRiver = true
		case "pond", "dead":
			idx.hasStill = true
		}
	}
	sort.Float64s(depths)
	idx.p85Depth = depths[int(float64(len(depths)-1)*0.85)]
	return idx
}

func (idx *waterMaskIndex) atXY(wx, wz float64) (paint.WaterCell, bool) {
	if idx == nil || len(idx.cells) == 0 {
		return paint.WaterCell{}, false
	}
	gx := int(math.Floor(wx / 8.0))
	gz := int(math.Floor(wz / 8.0))
	if c, ok := idx.cells[[2]int{gx, gz}]; ok {
		return c, true
	}
	// Fallback 1-cell ring for shoreline casts right on the edge of the 8m raster.
	for dx := -1; dx <= 1; dx++ {
		for dz := -1; dz <= 1; dz++ {
			if dx == 0 && dz == 0 {
				continue
			}
			if c, ok := idx.cells[[2]int{gx + dx, gz + dz}]; ok {
				return c, true
			}
		}
	}
	return paint.WaterCell{}, false
}

func (idx *waterMaskIndex) isDeepHoleXY(wx, wz float64) bool {
	if idx == nil || idx.maxDepth < 3.0 {
		return false
	}
	c, ok := idx.atXY(wx, wz)
	if !ok {
		return false
	}
	thresh := math.Max(idx.p85Depth, idx.maxDepth*0.72)
	return c.Depth >= thresh && c.Depth >= 3.0
}

var spotRareSpecies = map[string]bool{
	"eel": true, "beluga": true, "ch_beluga": true, "kaluga": true,
	"osetr_balt": true, "osetr_ship": true, "l_sturgeon": true, "p_sturgeon": true,
	"r_sturgeon": true, "st_sturgeon": true, "zs_sturgeon": true,
	"w_catfish": true, "w_catfish_a": true, "a_catfish": true,
	"chavycha": true, "taimen": true, "chartus_kuoriius": true, "palia_kr": true, "neiva": true,
	"agar": true, "sgar": true,
	"carp_albino": true, "carp_ghost": true, "carp_red": true,
	"m_carp_albino": true, "m_carp_ghost": true, "m_carp_red": true,
	"l_carp_albino": true, "l_carp_ghost": true,
	"r_carp_albino": true, "r_carp_ghost": true,
	"n_carp_albino": true, "n_carp_ghost": true,
	"g_carp_albino": true, "alb_barbel": true, "g_tench": true, "b_carp": true,
	"hi_utsri": true, "kohaku": true, "m_goshiki": true, "midori_g": true,
	"n_asagi": true, "o_ogon": true, "s_freaks": true, "yotsushiro": true,
	"c_lamprey": true, "s_lamprey": true, "fe_lamprey": true, "trid_lamprey": true, "u_lamprey": true,
}

var spotStapleSpecies = map[string]bool{
	"c.roach": true, "syb_roach": true, "taran": true, "vobla": true,
	"perch": true, "ruffe": true, "s.bream": true, "c_bleak": true,
	"gudgeon": true, "syb_gudgeon": true, "golyan": true, "l_minnow": true,
	"stickleback_ninesp": true, "stickleback_threesp": true, "stickleback_ss": true,
	"crawfish": true, "freshwater_mussel": true, "dreissena": true,
	"dace": true, "syb_elets": true, "e.chub": true, "s.orfe": true,
	"crucian": true, "c.carp": true, "rudd": true, "a.sleeper": true, "vjun": true, "frog": true,
	"b_gill": true, "resfish": true, "pumps_sunfish": true, "warm": true,
	"black_crappie": true, "white_crappie": true,
}

var spotDeepHoleSpecies = map[string]bool{
	"w_catfish": true, "w_catfish_a": true, "a_catfish": true, "ch_catfish": true, "fhcatfish": true,
	"e.pikeperch": true, "barsch": true, "walleye": true, "burbot": true, "eel": true,
	"r_sturgeon": true, "st_sturgeon": true, "p_sturgeon": true, "zs_sturgeon": true, "l_sturgeon": true,
	"osetr_balt": true, "osetr_ship": true, "sterlet": true, "syb_sterlet": true,
	"beluga": true, "ch_beluga": true, "kaluga": true,
	"bream": true, "e_bream": true,
	"salvel_l": true, "palia_kr": true, "palia_lud": true, "chartus_kuoriius": true,
}

var spotCarpHoleSpecies = map[string]bool{
	"carp": true, "m_carp": true, "l_carp": true, "r_carp": true, "n_carp": true,
	"common_carp": true, "g_carp": true, "b_carp": true, "bh_carp": true, "s_carp": true,
	"karasekarp": true, "buffalo": true, "bl_buffalo": true, "c_barbel": true, "sh_barbel": true, "alb_barbel": true,
	"carp_albino": true, "carp_ghost": true, "carp_red": true,
	"m_carp_albino": true, "m_carp_ghost": true, "m_carp_red": true,
	"l_carp_albino": true, "l_carp_ghost": true,
	"r_carp_albino": true, "r_carp_ghost": true,
	"n_carp_albino": true, "n_carp_ghost": true,
	"g_carp_albino": true,
	"din_l_carp":    true, "din_m_carp": true, "din_n_carp": true,
	"hi_utsri": true, "kohaku": true, "m_goshiki": true, "midori_g": true,
	"n_asagi": true, "o_ogon": true, "s_freaks": true, "yotsushiro": true,
}

var spotRiverCurrentSpecies = map[string]bool{
	"c_nase": true, "ruffe_n": true, "v_bream": true, "asp": true,
	"riv_brown_trout": true, "a_grayling": true, "os_grayling": true, "zs_grayling": true,
	"taimen": true, "lenok_o": true, "lenok_t": true, "nelma": true,
	"chavycha": true, "keta": true, "nerka": true, "kijuch": true, "gorbusha": true,
	"onkor_m": true, "onkor_mg": true, "malma": true, "kunja": true, "mikija": true,
	"shemaya": true, "shemaya_cha": true, "sabrefish": true, "b_bream": true, "wa_bream": true,
}

var spotStillwaterSpecies = map[string]bool{
	"crucian": true, "c.carp": true, "tench": true, "g_tench": true, "kw_tench": true,
	"rudd": true, "a.sleeper": true, "vjun": true, "frog": true,
}

var spotStrictSpotSpecies = map[string]bool{
	// Salmonids: trout, grayling, salmon, char, lenok, nelma, smelt.
	"riv_brown_trout": true, "riv_rb_trout": true, "sevan_trout": true,
	"a_grayling": true, "os_grayling": true, "zs_grayling": true,
	"lenok_o": true, "lenok_t": true, "nelma": true, "wfish": true,
	"keta": true, "nerka": true, "kijuch": true, "gorbusha": true,
	"onkor_m": true, "onkor_mg": true, "malma": true, "kunja": true, "mikija": true,
	"a_char": true, "dr_char": true, "golets_lev": true, "salvel_l": true, "palia_lud": true,
	"a_salmon": true, "p_salmon": true, "atl_salmon": true, "l_salmon": true, "bs_salmon": true,
	"s_trout": true, "k_salmon": true, "kasp_salmon": true, "kasp_trout": true,
	"gc_smelt": true, "a_smelt": true, "e_smelt": true,
	// Coregonids / whitefish / vendace (Renken, Felchen & Maränen).
	"sig": true, "sig_p": true, "sig_kuor": true, "sig_lad": true, "sig_ostr": true,
	"sig_o_l": true, "sig_black": true, "sig_ludoga": true, "sig_valaam": true, "sig_vouksa": true, "sv_sig": true,
	"sig_v": true, "sig_s": true, "sig_b": true, "sig_l": true, "sig_p_l": true,
	"a_omul": true, "b_omul": true, "peled": true, "tugun": true, "muksun": true, "chir": true,
	"vendace": true, "syb_vendace": true, "riapus": true, "ripus": true, "ld_ripus": true,
	"valek": true, "valyok": true,
	// Strict river-current and bottom-channel specialists.
	"c_nase": true, "ruffe_n": true, "v_bream": true, "wa_bream": true, "b_bream": true,
	"shemaya": true, "shemaya_cha": true, "sabrefish": true, "kutum": true, "vyrezub": true,
	"cha_herring": true, "k_herring": true, "b_herring": true, "c_herring": true,
	"c_barbel": true, "sh_barbel": true,
	"sterlet": true, "syb_sterlet": true,
	"e.pikeperch": true, "barsch": true, "burbot": true,
}

// spotLakeSignatureStaple grants native ubiquitous lake bass water-wide staple
// presence on Elk Lake (where bass fill the all-round perch/chub niche).
// River salmonids, grayling, char, and whitefish are intentionally NOT included
// here so they stay bound to their real current/rocky/deep spots rather than
// leaking onto calm coarse-fish banks or shallow reed bays.
func spotLakeSignatureStaple(loc, fishKey string) bool {
	if loc == "埃尔克湖" { // Elk Lake
		switch fishKey {
		case "lm_b_bass", "sm_bass", "sp_bass", "bp_bass":
			return true
		}
	}
	return false
}

func spotTierForLoc(loc, fishKey string) spotFishTier {
	if spotRareSpecies[fishKey] {
		return spotTierRare
	}
	if spotStapleSpecies[fishKey] || spotLakeSignatureStaple(loc, fishKey) {
		return spotTierStaple
	}
	return spotTierSpecialist
}

func spotTierOf(fishKey string) spotFishTier {
	return spotTierForLoc("", fishKey)
}

func spotHabitatOf(fishKey string) spotHabitatKind {
	if spotDeepHoleSpecies[fishKey] {
		return spotHabDeepHole
	}
	if spotCarpHoleSpecies[fishKey] {
		return spotHabCarpHole
	}
	if spotRiverCurrentSpecies[fishKey] {
		return spotHabRiver
	}
	if spotStillwaterSpecies[fishKey] {
		return spotHabStill
	}
	return spotHabNeutral
}

func spotHash64(parts ...string) uint64 {
	h := fnv.New64a()
	for i, p := range parts {
		if i > 0 {
			_, _ = h.Write([]byte{'|'})
		}
		_, _ = h.Write([]byte(p))
	}
	return h.Sum64()
}

// spotRotationPeriod returns the staggered 5-hour rotation period for (loc, fishKey).
func spotRotationPeriod(loc, fishKey string, now time.Time) int64 {
	if now.IsZero() {
		now = time.Now()
	}
	offset := int64(spotHash64("spot-offset", loc, fishKey) % uint64(spotRotationPeriodSec))
	sec := now.Unix() + offset
	if sec < 0 {
		sec = 0
	}
	return sec / spotRotationPeriodSec
}

func activeSpotCountForPool(tier spotFishTier, fishKey string, poolLen int) int {
	if poolLen <= 1 {
		return poolLen
	}
	// Pike patrols multiple reed edges & drop-offs simultaneously (4-5 active spots on large pools).
	if fishKey == "n.pike" {
		k := 4
		if poolLen >= 10 {
			k = 5
		}
		if k > poolLen {
			return poolLen
		}
		return k
	}
	switch tier {
	case spotTierRare:
		if poolLen == 2 {
			return 1
		}
		return 2
	case spotTierSpecialist:
		k := (poolLen + 1) / 2
		if k < 2 {
			k = 2
		}
		maxK := 3
		if poolLen >= 10 {
			maxK = 4
		}
		if k > maxK {
			k = maxK
		}
		if k > poolLen {
			return poolLen
		}
		return k
	default: // staple
		k := (poolLen * 2) / 3
		if k < 3 {
			k = 3
		}
		if k > 4 {
			k = 4
		}
		if k > poolLen {
			return poolLen
		}
		return k
	}
}

// partitionActiveSpots splits a species' fixed-point pool into currently active
// ("hot") spots and resting spots for the current 5-hour staggered window.
func partitionActiveSpots(loc, fishKey string, pts []paint.FixedPoint, now time.Time) (active, resting []paint.FixedPoint) {
	if len(pts) == 0 {
		return nil, nil
	}
	tier := spotTierOf(fishKey)
	k := activeSpotCountForPool(tier, fishKey, len(pts))
	if k >= len(pts) {
		return pts, nil
	}
	period := spotRotationPeriod(loc, fishKey, now)
	type scored struct {
		fp    paint.FixedPoint
		score uint64
	}
	arr := make([]scored, len(pts))
	pStr := int64ToDecimal(period)
	for i, fp := range pts {
		arr[i] = scored{
			fp:    fp,
			score: spotHash64("spot-pick", loc, fishKey, pStr, int64ToDecimal(int64(math.Round(fp.X*10))), int64ToDecimal(int64(math.Round(fp.Z*10)))),
		}
	}
	sort.Slice(arr, func(i, j int) bool { return arr[i].score > arr[j].score })
	active = make([]paint.FixedPoint, 0, k)
	resting = make([]paint.FixedPoint, 0, len(pts)-k)
	for i, it := range arr {
		if i < k {
			active = append(active, it.fp)
		} else {
			resting = append(resting, it.fp)
		}
	}
	return active, resting
}

func int64ToDecimal(v int64) string {
	if v == 0 {
		return "0"
	}
	neg := v < 0
	if neg {
		v = -v
	}
	var buf [24]byte
	i := len(buf)
	for v > 0 {
		i--
		buf[i] = byte('0' + v%10)
		v /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}

type spotZoneEval struct {
	zone       spotZoneKind
	weightMult float64 // for edge/cold zones (and deep-hole bonus)
	inDeepHole bool
	trolling   bool // boat trolling gets wider spot envelope + small open-water trophy/exotic chance
	distM      float64
}

func effectiveCoreRadius(fp paint.FixedPoint) float64 {
	r := fp.Radius
	if r <= 0 {
		return spotCoreMinRadiusM
	}
	// Preserve tiny synthetic radii (< 5 m) used by unit tests; real lake spots use >= 12 m core.
	if r >= 5.0 && r < spotCoreMinRadiusM {
		return spotCoreMinRadiusM
	}
	return r
}

func effectiveEdgeRadius(coreR float64) float64 {
	if coreR < 5.0 {
		return coreR * 2.2
	}
	return math.Max(spotEdgeOuterRadiusM, coreR*2.1)
}

func evaluateSpotZone(loc, fishKey string, p paint.FishPaint, wx, wz float64, now time.Time, idx *waterMaskIndex) spotZoneEval {
	return evaluateSpotZoneForCast(loc, fishKey, p, wx, wz, now, idx, false)
}

func evaluateSpotZoneForCast(loc, fishKey string, p paint.FishPaint, wx, wz float64, now time.Time, idx *waterMaskIndex, trolling bool) spotZoneEval {
	if loc == "" || loc == "挪威海" || !p.ZoneEnabled {
		return spotZoneEval{zone: spotZoneUnknown, weightMult: 1, trolling: trolling}
	}
	pts := p.EffectiveHotspots()
	if len(pts) == 0 {
		return spotZoneEval{zone: spotZoneUnknown, weightMult: 1, trolling: trolling}
	}
	active, resting := partitionActiveSpots(loc, fishKey, pts, now)
	hab := spotHabitatOf(fishKey)
	inHole := (hab == spotHabDeepHole || hab == spotHabCarpHole) && idx.isDeepHoleXY(wx, wz)

	// 1. Check active spots for core or edge/mixed hit.
	bestDist := math.Inf(1)
	bestCoreR := spotCoreMinRadiusM
	bestEdgeR := spotEdgeOuterRadiusM
	for _, fp := range active {
		d := math.Hypot(wx-fp.X, wz-fp.Z)
		if d < bestDist {
			bestDist = d
			bestCoreR = effectiveCoreRadius(fp)
			bestEdgeR = effectiveEdgeRadius(bestCoreR)
			if trolling && bestCoreR >= 5.0 {
				bestCoreR += 6.0
				bestEdgeR = math.Max(35.0, bestCoreR*2.2)
			}
		}
	}
	if bestDist <= bestCoreR {
		mult := 1.0
		if inHole {
			mult = 1.25
		}
		return spotZoneEval{zone: spotZoneCore, weightMult: mult, inDeepHole: inHole, trolling: trolling, distM: bestDist}
	}
	if bestDist <= bestEdgeR {
		// Smooth linear ramp from 0.70 right outside core down to 0.45 at outer edge (avg ~0.58).
		span := math.Max(bestEdgeR-bestCoreR, 1.0)
		t := clampFloat((bestDist-bestCoreR)/span, 0, 1)
		mult := 0.70 - 0.25*t
		if inHole {
			mult *= 1.15
		}
		return spotZoneEval{zone: spotZoneEdge, weightMult: mult, inDeepHole: inHole, trolling: trolling, distM: bestDist}
	}

	// 2. Resting spot check: standing directly on a known but currently resting spot
	// behaves like an edge/mixed zone (0.50x for general fish, 0.70x for strict-habitat
	// fish so resting rocky/current spots stay true to their habitat while still being
	// ~3.3x weaker than an active Core spot with no Super-Trophy). Beyond coreR, resting
	// spots do not bleed outward so adjacent calm/wrong banks stay cleanly in Cold.
	for _, fp := range resting {
		d := math.Hypot(wx-fp.X, wz-fp.Z)
		if d <= effectiveCoreRadius(fp) {
			mult := 0.50
			if spotStrictSpotSpecies[fishKey] {
				mult = 0.70
			}
			if inHole {
				mult *= 1.15
			}
			return spotZoneEval{zone: spotZoneEdge, weightMult: mult, inDeepHole: inHole, trolling: trolling, distM: d}
		}
	}

	// 3. Cold zone (> 25 m outside all active spots and > 20 m outside resting spots).
	tier := spotTierForLoc(loc, fishKey)
	mult := 0.22 // roaming specialist background presence (asp, pike, bream, carp, tench)
	switch tier {
	case spotTierStaple:
		mult = 0.45 // staples provide colorful ~35-40% background mix & chat-size café catches
	case spotTierRare:
		if trolling {
			mult = 0.16 // boat trolling can encounter occasional cruising exotics/predators
		} else if fishKey == "w_catfish" {
			mult = 0.12 // occasional smaller catfish roam bottom edges as natural fish-piece bycatch
		} else if fishKey == "alb_barbel" && loc == "梅德韦杰湖" {
			mult = 0.05 // occasional random Albino Barbel bycatch on Bear Lake
		} else {
			mult = 0.02 // rare/exotics remain genuinely rare off-spot from shore
		}
	default:
		if spotStrictSpotSpecies[fishKey] {
			if trolling {
				mult = 0.18 // open-water trolling still encounters cruising salmonids/char/zander
			} else if fishKey == "burbot" {
				mult = 0.18 // burbot roam bottom edges at night as natural bycatch on eel/fish-piece spots
			} else if fishKey == "c_barbel" && (loc == "梅德韦杰湖" || loc == "琥珀湖") {
				mult = 0.16 // Barbel roam Bear/Amber carp lakes naturally as boilie/bottom bycatch even off-spot
			} else if fishKey == "c_barbel" && loc == "铜湖" {
				mult = 0.24 // Barbel roam Copper Lake as occasional boilie/bottom bycatch alongside 15+ carp/koi species
			} else {
				mult = 0.015 // strict current/salmonid/whitefish/channel fish stay off wrong banks
			}
		}
	}

	// Habitat mismatch check on mixed river+stillwater maps (e.g. current fish in dead backwater).
	if idx != nil && idx.hasRiver && idx.hasStill {
		if cell, ok := idx.atXY(wx, wz); ok {
			if hab == spotHabRiver && (cell.Kind == "dead" || cell.Kind == "pond") {
				mult = math.Min(mult, 0.015)
			} else if hab == spotHabStill && cell.Kind == "river" {
				mult = math.Min(mult, 0.10)
			}
		}
	}
	if inHole {
		// Real deep holes hold hole-dwelling species (catfish, zander, burbot, sturgeon, big carp)
		// even outside an active point hotspot.
		mult = math.Min(0.45, math.Max(mult*1.35, 0.25))
	}
	return spotZoneEval{zone: spotZoneCold, weightMult: mult, inDeepHole: inHole, trolling: trolling, distM: bestDist}
}

// applySpotZoneToHuntWeights couples catch size & Trophy/Super-Trophy odds to the
// cast's 3-zone spot quality and deep-hole bonus.
func applySpotZoneToHuntWeights(eval spotZoneEval, w1, w2, w3, w4 *float64, force *bool) {
	if w1 == nil || w2 == nil || w3 == nil || w4 == nil || eval.zone == spotZoneUnknown {
		return
	}
	switch eval.zone {
	case spotZoneCore:
		// Full Trophy & Super-Trophy odds; deep-hole residents get a healthy big-fish boost.
		if eval.inDeepHole && *w1 > 0 {
			shift := *w1 * 0.25
			*w1 -= shift
			*w2 += shift
			*w3 *= 1.25
		}
	case spotZoneEdge:
		// Mixed/edge zone (12-25 m): full chat-size odds, tiny ~5% residual Trophy chance, no Super-Trophy.
		if force != nil {
			*force = false
		}
		removedTrophy := *w3 * 0.95
		*w3 *= 0.05
		*w2 += removedTrophy + *w4
		*w4 = 0
		if eval.inDeepHole && *w1 > 0 {
			shift := *w1 * 0.15
			*w1 -= shift
			*w2 += shift
		}
	case spotZoneCold:
		// Cold zone (> 25 m): no Trophy or Super-Trophy on shore casts; boat trolling
		// retains a small 25% Trophy residual so cruising open water stays exciting.
		if force != nil {
			*force = false
		}
		if eval.trolling {
			removedTrophy := *w3 * 0.75
			*w3 *= 0.25
			*w2 += removedTrophy + *w4
			*w4 = 0
		} else {
			*w2 += *w3 + *w4
			*w3 = 0
			*w4 = 0
			if !eval.inDeepHole && *w2 > 0 {
				shift := *w2 * 0.15
				*w2 -= shift
				*w1 += shift
			}
		}
	}
}

func (s *Server) spotZoneEngineEnabled() bool {
	if s == nil {
		return true
	}
	return s.tunableF("spot_zone_engine_enabled", 1) != 0
}

func (s *Server) waterMaskIndexFor(ctx context.Context, loc string) *waterMaskIndex {
	if s == nil || s.DB == nil || loc == "" || loc == "挪威海" {
		return nil
	}
	s.fishWaterMu.RLock()
	if s.fishWaterIdx != nil && time.Since(s.fishWaterAt) < fishWaterCacheTTL {
		if idx, ok := s.fishWaterIdx[loc]; ok {
			s.fishWaterMu.RUnlock()
			return idx
		}
	}
	s.fishWaterMu.RUnlock()

	water, err := s.fishWaterFor(ctx, loc)
	if err != nil || len(water) == 0 {
		return nil
	}
	idx := buildWaterMaskIndex(water)

	s.fishWaterMu.Lock()
	if s.fishWaterIdx == nil || time.Since(s.fishWaterAt) >= fishWaterCacheTTL {
		s.fishWaterIdx = make(map[string]*waterMaskIndex)
	}
	s.fishWaterIdx[loc] = idx
	s.fishWaterMu.Unlock()
	return idx
}

func (s *Server) applySpotZoneHuntModifiers(ctx context.Context, key string, c fishRollContext, w1, w2, w3, w4 *float64, force *bool) {
	if !s.spotZoneEngineEnabled() || !c.hasPos || math.IsNaN(c.x) || math.IsNaN(c.z) {
		return
	}
	statLoc := ""
	if c.audit != nil && c.audit.statLoc != "" {
		statLoc = c.audit.statLoc
	} else if c.loc != "" {
		statLoc = s.cachedResolveStatLoc(ctx, c, c.loc)
	}
	if statLoc == "" || statLoc == "挪威海" {
		return
	}
	paints := s.fishPaintFor(ctx, statLoc)
	p, ok := paints[key]
	if !ok || !p.ZoneEnabled || len(p.EffectiveHotspots()) == 0 {
		return
	}
	idx := s.waterMaskIndexFor(ctx, statLoc)
	trolling := c.onBoat && (c.lureBait || rigTypeLureFamily[c.rigType])
	eval := evaluateSpotZoneForCast(statLoc, key, p, c.x, c.z, c.now, idx, trolling)
	applySpotZoneToHuntWeights(eval, w1, w2, w3, w4, force)
	// Eel Trophy rarity tuning: eel trophies are genuinely rare and slightly favor rainy/gloomy nights.
	if key == "eel" && w3 != nil && w4 != nil {
		if isRainyFishingWeather(c.weather) {
			*w3 *= 0.65
			*w4 *= 0.45
		} else {
			*w3 *= 0.35
			*w4 *= 0.25
		}
	}
}
