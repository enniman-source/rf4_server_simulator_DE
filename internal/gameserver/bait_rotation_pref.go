package gameserver

import (
	"sort"
	"strings"
	"time"
)

// Global freshwater bait-preference rotation & specialty bait rules:
//   - Wild Grass boilies (野草 / boils_sb_fg*) & algae -> strongly targeted at grass/silver/bighead/black/wild carp, weak for others.
//   - Tigernuts (老虎坚果 / hvz_t_nuts / boils_mm_tn*) -> boosted for rare/exotic carp variants, barbel, buffalo, & special carp; softer on generic carp.
//   - Boilie / Pop-Up / Pellet / Artificial Corn flavor rotation per lake every 48 real hours (2 hot, 1 mid, 2 weak flavor families).
//   - Dough & Porridge rotation per lake every 24 real hours.
//   - Lure / Spinner preference rotation per (lake, species) every 24 real hours + RF4 star-quality weighting (obifdihmcfn 0..100).

const (
	boilieRotationPeriodSec = 48 * 3600 // 2 real days per lake
	dailyBaitRotPeriodSec   = 24 * 3600 // 1 real day for doughs, porridges, and lures
)

var freshwaterLakes17 = map[string]bool{
	"克马羚诺也湖":  true, // Moskitosee
	"惟有诺克河":   true, // Windenbach
	"旧奥斯特罗格湖": true, // Alte Festung
	"白河":      true, // Belaja
	"廓里湖":     true, // Kuori
	"梅德韦杰湖":   true, // Bärensee
	"沃尔霍夫河":   true, // Wolchow
	"北顿涅茨河":   true, // Donez
	"苏拉河":     true, // Sura
	"拉多加湖":    true, // Ladoga
	"拉多加湖群岛":  true, // Ladoga-Archipel
	"琥珀湖":     true, // Bernsteinsee
	"铜湖":      true, // Kupfersee
	"阿赫图巴河":   true, // Achtuba
	"下通古斯卡河":  true, // Untere Tunguska
	"亚马河":     true, // Jama
	"埃尔克湖":    true, // Elk Lake
}

var grassBoilieTargetSpecies = map[string]bool{
	"g_carp":        true,
	"g_carp_albino": true,
	"s_carp":        true,
	"bh_carp":       true,
	"b_carp":        true,
	"common_carp":   true,
}

var tigernutExoticSpecies = map[string]bool{
	"carp_albino": true, "carp_ghost": true, "carp_red": true,
	"m_carp_albino": true, "m_carp_ghost": true, "m_carp_red": true,
	"l_carp_albino": true, "l_carp_ghost": true,
	"r_carp_albino": true, "r_carp_ghost": true,
	"n_carp_albino": true, "n_carp_ghost": true,
	"g_carp_albino": true, "b_carp": true,
	"din_l_carp": true, "din_m_carp": true, "din_n_carp": true,
	"hi_utsri": true, "kohaku": true, "m_goshiki": true, "midori_g": true,
	"n_asagi": true, "o_ogon": true, "s_freaks": true, "yotsushiro": true,
	"alb_barbel": true, "c_barbel": true, "sh_barbel": true,
	"g_tench": true, "buffalo": true, "bl_buffalo": true,
	"n_carp": true, "l_carp": true, "r_carp": true, "common_carp": true,
}

type boilieRotFamily uint8

const (
	boilieRotNone boilieRotFamily = iota
	boilieRotFishMeat
	boilieRotBerry
	boilieRotTropical
	boilieRotCreamSweet
	boilieRotSpiceWorm
)

var allBoilieRotFamilies = []boilieRotFamily{
	boilieRotFishMeat,
	boilieRotBerry,
	boilieRotTropical,
	boilieRotCreamSweet,
	boilieRotSpiceWorm,
}

func isWildGrassBoilie(b ruleBait) bool {
	if b.id == "watergrass" || strings.HasPrefix(b.id, "boils_sb_fg") || strings.HasPrefix(b.id, "boils_mm_sh") {
		return true
	}
	return containsAnySub(b.name, "野草", "春草", "草饼", "青草")
}

func isTigernutBait(b ruleBait) bool {
	if b.id == "hvz_t_nuts" || strings.HasPrefix(b.id, "boils_mm_tn") {
		return true
	}
	return strings.Contains(b.name, "老虎坚果")
}

func isDoughOrPorridge(b ruleBait) bool {
	if b.category != 27 {
		return false
	}
	if b.baitType == 13 {
		return true
	}
	return strings.HasPrefix(b.id, "dough_") || strings.HasPrefix(b.id, "porridge_")
}

func containsAnySub(s string, subs ...string) bool {
	for _, sub := range subs {
		if strings.Contains(s, sub) {
			return true
		}
	}
	return false
}

func boilieRotFamiliesOf(b ruleBait) []boilieRotFamily {
	mask := carpBaitFlavorMask(b)
	var out []boilieRotFamily
	if mask&flavorFishMeat != 0 {
		out = append(out, boilieRotFishMeat)
	}
	if mask&flavorSweet != 0 {
		out = append(out, boilieRotCreamSweet)
	}
	if mask&(flavorSpice|flavorWorm) != 0 {
		out = append(out, boilieRotSpiceWorm)
	}
	if mask&flavorFruit != 0 {
		// Split fruit into Berry vs Tropical/Citrus/Orchard for richer rotation variety.
		isBerry := containsAnySub(b.name,
			"浆果", "草莓", "黑莓", "覆盆子", "树莓", "蓝莓", "桑葚", "桑果",
			"黑加仑", "红加仑", "蔓越莓", "樱桃", "李子", "梅", "越橘",
		)
		isTropical := containsAnySub(b.name,
			"香蕉", "菠萝", "芒果", "柑橘", "柠檬", "橙", "青柠", "桃", "甜瓜", "西瓜", "苹果", "梨", "椰", "百香果", "什锦", "水果",
		)
		if isBerry {
			out = append(out, boilieRotBerry)
		}
		if isTropical || !isBerry {
			out = append(out, boilieRotTropical)
		}
	}
	return out
}

func boilieFamilyRotationMultiplier(loc string, fam boilieRotFamily, now time.Time) float64 {
	if fam == boilieRotNone {
		return 1.0
	}
	if now.IsZero() {
		now = time.Now()
	}
	period := now.Unix() / boilieRotationPeriodSec
	pStr := int64ToDecimal(period)
	type ranked struct {
		fam   boilieRotFamily
		score uint64
	}
	arr := make([]ranked, len(allBoilieRotFamilies))
	for i, f := range allBoilieRotFamilies {
		arr[i] = ranked{
			fam:   f,
			score: spotHash64("boilie-rot", loc, pStr, int64ToDecimal(int64(f))),
		}
	}
	sort.Slice(arr, func(i, j int) bool { return arr[i].score > arr[j].score })
	for idx, it := range arr {
		if it.fam == fam {
			switch {
			case idx < 2:
				return 1.45 // 2 hot flavor families on this lake right now
			case idx == 2:
				return 0.85 // 1 moderate flavor family
			default:
				return 0.25 // 2 weak flavor families (still catchable, clearly slower)
			}
		}
	}
	return 1.0
}

// lureStarMultiplier weights artificial lures gently by RF4 star rating (obifdihmcfn 0..100).
// 0 = unknown/unset -> neutral 1.0.
func lureStarMultiplier(quality int64) float64 {
	if quality <= 0 {
		return 1.0
	}
	switch {
	case quality <= 25: // ~1 star
		return 0.82
	case quality <= 45: // ~2 stars
		return 0.90
	case quality <= 65: // ~3 stars
		return 0.98
	case quality <= 85: // ~4 stars
		return 1.06
	default: // ~4.5-5 stars
		return 1.15
	}
}

func baitPrefRotationFactor(loc, fishKey string, b ruleBait, now time.Time) float64 {
	if !freshwaterLakes17[loc] {
		return 1.0
	}
	if now.IsZero() {
		now = time.Now()
	}

	// 1. Lures / spinners / spoons / crankbaits: per-(lake, species) daily preference + star quality.
	// Kept in a realistic [0.72, 1.28] band so daily lure shifts matter (especially alongside
	// weather/light color matching) without ever burying a Tier-3 target species below bycatch.
	if b.category == catLure {
		period := now.Unix() / dailyBaitRotPeriodSec
		h := spotHash64("lure-rot", loc, fishKey, b.id, int64ToDecimal(period)) % 100
		rotMult := 1.00
		switch {
		case h < 25:
			rotMult = 1.28 // hot lure/color today for this species
		case h >= 65:
			rotMult = 0.72 // off-flavor lure today (worth swapping!)
		}
		return rotMult * lureStarMultiplier(b.quality)
	}

	if b.category != 27 {
		return 1.0
	}

	// 2. Wild Grass boilies & algae: specialist grass/silver/bighead/black/wild carp bait.
	if isWildGrassBoilie(b) {
		if grassBoilieTargetSpecies[fishKey] {
			return 1.65
		}
		return 0.15
	}

	// 3. Tigernuts: selectively favor rare/exotic carp & specialty species.
	if isTigernutBait(b) {
		if tigernutExoticSpecies[fishKey] {
			return 1.55
		}
		return 0.60
	}

	// 4. Doughs & porridges: per-lake daily preference rotation.
	if isDoughOrPorridge(b) {
		period := now.Unix() / dailyBaitRotPeriodSec
		h := spotHash64("dough-rot", loc, b.id, int64ToDecimal(period)) % 100
		switch {
		case h < 35:
			return 1.40
		case h < 70:
			return 0.85
		default:
			return 0.32
		}
	}

	// 5. Boilies, pop-ups, pellets, artificial corn: per-lake 48h flavor-family rotation.
	if isCarpRigBait(b) {
		fams := boilieRotFamiliesOf(b)
		if len(fams) == 0 {
			return 0.95 // neutral base boilie/zig
		}
		best := 0.0
		for _, f := range fams {
			if m := boilieFamilyRotationMultiplier(loc, f, now); m > best {
				best = m
			}
		}
		if best > 0 {
			return best
		}
	}

	return 1.0
}

func (s *Server) applyBaitPrefRotation(loc, fishKey string, b ruleBait, now time.Time) float64 {
	if s != nil && s.tunableF("bait_pref_rotation_enabled", 1) == 0 {
		return 1.0
	}
	return baitPrefRotationFactor(loc, fishKey, b, now)
}
