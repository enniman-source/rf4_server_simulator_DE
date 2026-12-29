package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"hash/fnv"
	"math"
	"sort"
	"strings"
	"time"

	"rf4server/internal/ecology/paint"
	"rf4server/internal/fishmaps"
	"rf4server/internal/i18n"
)

const spotRotationPeriodSec = 5 * 3600

type WaterInfo struct {
	Loc      string `json:"loc"`
	LevelKey string `json:"level_key"`
	NameDE   string `json:"name_de"`
	Level    int    `json:"level"`
	Category string `json:"category"` // See, Fluss, Karpfensee, Salmoniden, Archipel, Meer
	IsMarine bool   `json:"is_marine"`
	Tagline  string `json:"tagline"`
}

// All 18 waters in canonical RF4 progression order.
var AllWaters = []WaterInfo{
	{Loc: "克马羚诺也湖", LevelKey: "level_001_lake", NameDE: "Moskitosee", Level: 1, Category: "See", Tagline: "Idyllischer Einsteigersee für Friedfisch, Schleie & Barsch"},
	{Loc: "埃尔克湖", LevelKey: "level_019_american_pond", NameDE: "Elk Lake", Level: 1, Category: "See", Tagline: "Amerikanischer See mit Schwarzbarschen, Sonnenbarschen & Welsen"},
	{Loc: "惟有诺克河", LevelKey: "level_002_kirzah_river", NameDE: "Windenbach", Level: 1, Category: "Fluss", Tagline: "Flusslauf mit Nase, Döbel, Kaulbarsch, Donaukaulbarsch & Quappe"},
	{Loc: "旧奥斯特罗格湖", LevelKey: "level_004_torfyanoe_ozero", NameDE: "Alter Festungssee", Level: 12, Category: "See", Tagline: "Krautschneisen & Seerosen für Amur, Schleie, Aal & Hecht"},
	{Loc: "白河", LevelKey: "level_010_belaya", NameDE: "Belaja", Level: 12, Category: "Salmoniden", Tagline: "Felsufer für Bachforelle, Äsche & Taimen; Westufer für Friedfisch"},
	{Loc: "廓里湖", LevelKey: "level_003_viiveri_lake", NameDE: "Kuori", Level: 16, Category: "Salmoniden", Tagline: "Glasklarer Bergsee für Saiblinge, Forellen, Maränen & Schilf-Hechte"},
	{Loc: "梅德韦杰湖", LevelKey: "level_007_grass_lake", NameDE: "Bärensee", Level: 18, Category: "Karpfensee", Tagline: "Klassischer Karpfensee mit Schuppen-, Spiegel-, Gras- & Schwarzem Amur"},
	{Loc: "沃尔霍夫河", LevelKey: "level_005_volhov", NameDE: "Wolchow", Level: 20, Category: "Fluss", Tagline: "Mächtiger Strom für Atlantiklachs, Zander, Rapfen, Brasse & Aal"},
	{Loc: "北顿涅茨河", LevelKey: "level_013_sev_don", NameDE: "Donez", Level: 22, Category: "Fluss", Tagline: "Artenreicher Fluss für Hering, Schemaja, Zander, Barsch & Brasse"},
	{Loc: "苏拉河", LevelKey: "level_008_sura_river", NameDE: "Sura", Level: 24, Category: "Fluss", Tagline: "Tiefe Löcher für Stör, Sterlet, Wels, Zander & Sazan"},
	{Loc: "拉多加湖", LevelKey: "level_006_ladoga", NameDE: "Ladogasee", Level: 26, Category: "Salmoniden", Tagline: "Großsee für Palia, Felchen, Stör, Hecht & riesige Barsche"},
	{Loc: "琥珀湖", LevelKey: "level_014_carp_lake", NameDE: "Bernsteinsee", Level: 26, Category: "Karpfensee", Tagline: "Karpfen-Paradies mit Leder-, Zeilen-, Albino-, Ghost- & Koi-Karpfen"},
	{Loc: "拉多加湖群岛", LevelKey: "level_011_ladoga_02", NameDE: "Ladoga-Archipel", Level: 27, Category: "Archipel", Tagline: "Schlepp- & Schärengewässer für Lachs, Forelle, Maräne & Hecht"},
	{Loc: "阿赫图巴河", LevelKey: "level_009_ahtuba", NameDE: "Achtuba", Level: 28, Category: "Fluss", Tagline: "Legendärer Großfluss für Beluga, Störe, Büffel, Wels & Weißlachs"},
	{Loc: "铜湖", LevelKey: "level_018_moskitnoe", NameDE: "Kupfersee", Level: 29, Category: "Karpfensee", Tagline: "Feines Karpfen- & Koi-Gewässer mit Schleien & Barben"},
	{Loc: "下通古斯卡河", LevelKey: "level_015_tunguska", NameDE: "Untere Tunguska", Level: 30, Category: "Salmoniden", Tagline: "Sibirische Wildnis für Taimen, Lenok, Nelma, Omul & Chir"},
	{Loc: "亚马河", LevelKey: "level_016_yama", NameDE: "Jama", Level: 32, Category: "Salmoniden", Tagline: "Fernöstlicher Lachsfluss für Königslachs, Keta, Nerka, Malma & Mikizha"},
	{Loc: "挪威海", LevelKey: "level_012_north_sea", NameDE: "Europäisches Nordmeer", Level: 34, Category: "Meer", IsMarine: true, Tagline: "10 Hochsee-Bänke (34–215 m) für Heilbutt, Dorsch, Köhler & Rotbarsch"},
}

var waterByLoc = func() map[string]WaterInfo {
	m := make(map[string]WaterInfo, len(AllWaters))
	for _, w := range AllWaters {
		m[w.Loc] = w
	}
	return m
}()

type ActiveSpotCard struct {
	Loc          string   `json:"loc"`
	WaterDE      string   `json:"water_de"`
	WaterCat     string   `json:"water_category"`
	WaterLevel   int      `json:"water_level"`
	FishKey      string   `json:"fish_key"`
	FishDE       string   `json:"fish_de"`
	TierLabel    string   `json:"tier_label"` // Rarität, Zielfisch, Allrounder, Hochsee-Bank
	Method       string   `json:"method"`     // Spinn / UL, Karpfen / Boilie, Grund / Feeder, Pose / Match, Köderfisch / Raub, Meeresangeln
	MethodCode   string   `json:"method_code"`
	StandHUD     string   `json:"stand_hud"`
	TargetHUD    string   `json:"target_hud"`
	StandX       float64  `json:"stand_x,omitempty"`
	StandZ       float64  `json:"stand_z,omitempty"`
	TargetX      float64  `json:"target_x,omitempty"`
	TargetZ      float64  `json:"target_z,omitempty"`
	HasStand     bool     `json:"has_stand,omitempty"`
	Direction    string   `json:"direction,omitempty"`   // e.g. "Westen (W)", "Nordosten (NO)"
	ActiveTime   string   `json:"active_time,omitempty"` // e.g. "Nacht (19–09 Uhr)" for eel
	ClipLabel    string   `json:"clip_label"`
	ClipM        int      `json:"clip_m"`
	DepthLabel   string   `json:"depth_label"`
	DepthM       float64  `json:"depth_m"`
	TopBaits     []string `json:"top_baits"`
	CoActiveFish []string `json:"co_active_fish"`
	RemainingMin int      `json:"remaining_min"`
	RemainingTxt string   `json:"remaining_txt"`
	ActivePool   string   `json:"active_pool"` // e.g. "3 / 8 Spots aktiv"
	Weight       int      `json:"weight"`
	IsMarine     bool     `json:"is_marine"`
	BankDepth    string   `json:"bank_depth,omitempty"`
	Locked       bool     `json:"locked"`
	UnlockCost   int      `json:"unlock_cost"`
	IsFreeTip    bool     `json:"is_free_tip,omitempty"`
}

type WaterSpotsResponse struct {
	Water                  WaterInfo        `json:"water"`
	UpdatedAt              string           `json:"updated_at"`
	SpotCount              int              `json:"spot_count"`
	SpeciesCnt             int              `json:"species_count"`
	Spots                  []ActiveSpotCard `json:"spots"`
	IsMarine               bool             `json:"is_marine"`
	SpotFinderUnlocked     bool             `json:"spot_finder_unlocked"`
	SpotFinderPassCost     int              `json:"spot_finder_pass_cost"`
	SpotFinderRemainingTxt string           `json:"spot_finder_remaining_txt"`
}

type CatchRecord struct {
	ID            int64  `json:"id"`
	TimeStr       string `json:"time_str"`
	WaterDE       string `json:"water_de"`
	SpotHUD       string `json:"spot_hud"`
	MethodDE      string `json:"method_de"`
	RodPowerLabel string `json:"rod_power_label"`
	FishKey       string `json:"fish_key"`
	FishDE        string `json:"fish_de"`
	WeightG       int    `json:"weight_g"`
	WeightTxt     string `json:"weight_txt"`
	LengthTxt     string `json:"length_txt"`
	BaitDE        string `json:"bait_de"`
	Grade         int    `json:"grade"`
	GradeLabel    string `json:"grade_label"` // Untermäßig, Normal, Chat, Trophäe, Super-Trophäe
	XP            int    `json:"xp"`
	Silver        int    `json:"silver"`
	PointsEarned  int    `json:"points_earned"`
}

type FishRecordCard struct {
	FishKey    string `json:"fish_key"`
	FishDE     string `json:"fish_de"`
	WaterDE    string `json:"water_de"`
	SpotHUD    string `json:"spot_hud"`
	MethodDE   string `json:"method_de"`
	BaitDE     string `json:"bait_de"`
	WeightG    int    `json:"weight_g"`
	WeightTxt  string `json:"weight_txt"`
	LengthTxt  string `json:"length_txt"`
	Grade      int    `json:"grade"`
	GradeLabel string `json:"grade_label"`
	TimeStr    string `json:"time_str"`
	CatchCount int    `json:"catch_count"`
}

type CatchSummary struct {
	TotalCatches       int              `json:"total_catches"`
	TodayCatches       int              `json:"today_catches"`
	Trophies           int              `json:"trophies"`
	SuperTrophies      int              `json:"super_trophies"`
	SpeciesCaught      int              `json:"species_caught"`
	BiggestFishDE      string           `json:"biggest_fish_de"`
	BiggestWaterDE     string           `json:"biggest_water_de"`
	BiggestWeightTxt   string           `json:"biggest_weight_txt"`
	BestSilverVal      int              `json:"best_silver_val"`
	BestSilverTxt      string           `json:"best_silver_txt"`
	BestSilverInfo     string           `json:"best_silver_info"`
	StrongestFishDE    string           `json:"strongest_fish_de"`
	StrongestWeightTxt string           `json:"strongest_weight_txt"`
	StrongestInfo      string           `json:"strongest_info"`
	RiskiestFishDE     string           `json:"riskiest_fish_de"`
	RiskiestBadgeTxt   string           `json:"riskiest_badge_txt"`
	RiskiestInfo       string           `json:"riskiest_info"`
	WatersCaught       []string         `json:"waters_caught"`
	PersonalBests      []FishRecordCard `json:"personal_bests"`
	Recent             []CatchRecord    `json:"recent"`
}

// --- Exact parity with internal/gameserver/spot_zones.go ---

var launcherRareSpecies = map[string]bool{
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

var launcherStapleSpecies = map[string]bool{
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

func spotRotationPeriodAndRemaining(loc, fishKey string, now time.Time) (int64, int) {
	if now.IsZero() {
		now = time.Now()
	}
	offset := int64(spotHash64("spot-offset", loc, fishKey) % uint64(spotRotationPeriodSec))
	sec := now.Unix() + offset
	if sec < 0 {
		sec = 0
	}
	period := sec / spotRotationPeriodSec
	remSec := spotRotationPeriodSec - (sec % spotRotationPeriodSec)
	remMin := int((remSec + 59) / 60)
	return period, remMin
}

func activeSpotCountForPool(fishKey string, poolLen int) int {
	if poolLen <= 1 {
		return poolLen
	}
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
	if launcherRareSpecies[fishKey] {
		if poolLen == 2 {
			return 1
		}
		return 2
	}
	if launcherStapleSpecies[fishKey] {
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
	// Specialist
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
}

func partitionActiveSpots(loc, fishKey string, pts []paint.FixedPoint, now time.Time) (active []paint.FixedPoint, remMin int) {
	period, rem := spotRotationPeriodAndRemaining(loc, fishKey, now)
	if len(pts) == 0 {
		return nil, rem
	}
	k := activeSpotCountForPool(fishKey, len(pts))
	if k >= len(pts) {
		return pts, rem
	}
	type scored struct {
		fp    paint.FixedPoint
		score uint64
	}
	arr := make([]scored, len(pts))
	pStr := fmt.Sprintf("%d", period)
	for i, fp := range pts {
		arr[i] = scored{
			fp:    fp,
			score: spotHash64("spot-pick", loc, fishKey, pStr, fmt.Sprintf("%d", int64(math.Round(fp.X*10))), fmt.Sprintf("%d", int64(math.Round(fp.Z*10)))),
		}
	}
	sort.Slice(arr, func(i, j int) bool { return arr[i].score > arr[j].score })
	active = make([]paint.FixedPoint, 0, k)
	for i := 0; i < k; i++ {
		active = append(active, arr[i].fp)
	}
	return active, rem
}

// --- Method & Bait Classification ---

var carpSpeciesSet = map[string]bool{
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

var spinSalmonidSet = map[string]bool{
	"riv_brown_trout": true, "riv_rb_trout": true, "sevan_trout": true,
	"a_grayling": true, "os_grayling": true, "zs_grayling": true,
	"taimen": true, "lenok_o": true, "lenok_t": true, "nelma": true,
	"chavycha": true, "keta": true, "nerka": true, "kijuch": true, "gorbusha": true,
	"onkor_m": true, "onkor_mg": true, "malma": true, "kunja": true, "mikija": true,
	"a_char": true, "dr_char": true, "golets_lev": true, "salvel_l": true, "palia_lud": true, "palia_kr": true,
	"chartus_kuoriius": true, "neiva": true, "syb_char": true, "sib_char": true, "golets_sib": true,
	"a_salmon": true, "p_salmon": true, "atl_salmon": true, "l_salmon": true, "bs_salmon": true,
	"s_trout": true, "k_salmon": true, "kasp_salmon": true, "kasp_trout": true,
	"asp": true, "n.pike": true, "lm_b_bass": true, "sm_bass": true, "sp_bass": true, "bp_bass": true,
	"agar": true, "sgar": true,
}

var predatorBottomSet = map[string]bool{
	"e.pikeperch": true, "barsch": true, "burbot": true, "eel": true, "walleye": true,
	"w_catfish": true, "w_catfish_a": true, "a_catfish": true, "ch_catfish": true, "fhcatfish": true,
	"beluga": true, "ch_beluga": true, "kaluga": true,
	"osetr_balt": true, "osetr_ship": true, "l_sturgeon": true, "p_sturgeon": true,
	"r_sturgeon": true, "st_sturgeon": true, "zs_sturgeon": true, "sterlet": true, "syb_sterlet": true,
}

var floatSurfaceSet = map[string]bool{
	"c_bleak": true, "dace": true, "syb_elets": true, "rudd": true, "frog": true,
	"shemaya": true, "shemaya_cha": true, "sabrefish": true, "cha_herring": true,
	"k_herring": true, "b_herring": true, "c_herring": true, "tugun": true,
	"riapus": true, "vendace": true, "syb_vendace": true, "tench": true, "g_tench": true, "kw_tench": true,
}

func classifyMethod(fishKey string, isMarine bool) (label, code string) {
	if isMarine {
		return "Meeresangeln", "marine"
	}
	if carpSpeciesSet[fishKey] {
		return "Karpfen / Boilie", "carp"
	}
	if spinSalmonidSet[fishKey] {
		return "Spinn / UL", "spin"
	}
	if predatorBottomSet[fishKey] {
		return "Grund / Raubfisch", "predator"
	}
	if floatSurfaceSet[fishKey] {
		return "Pose / Match", "float"
	}
	return "Grund / Pose", "coarse"
}

func tierLabelFor(fishKey string, isMarine bool) string {
	if isMarine {
		return "Hochsee-Bank"
	}
	if launcherRareSpecies[fishKey] {
		return "Rarität"
	}
	if launcherStapleSpecies[fishKey] {
		return "Allrounder"
	}
	return "Zielfisch"
}

func fallbackBaitsDE(fishKey string, isMarine bool) []string {
	if isMarine {
		return []string{"Pilker / Gummifisch", "Fischfetzen", "Makrelenfilet"}
	}
	switch {
	case fishKey == "g_carp" || fishKey == "g_carp_albino" || fishKey == "b_carp":
		return []string{"Kohlblatt + Kartoffel", "Süße Pop-Ups", "Mais"}
	case carpSpeciesSet[fishKey]:
		return []string{"Pop-Up Boilies 16–20", "Pellets + Mais", "Tigernuss / Kartoffel"}
	case fishKey == "n.pike":
		return []string{"Jerkbait / Topwater", "Köderfisch (Rotauge/Barsch)", "Großer Wobbler"}
	case spinSalmonidSet[fishKey]:
		return []string{"Spiker #2 / Spinner", "Blinker (Aikkila / Veikko)", "Wobbler / Crank"}
	case fishKey == "eel" || fishKey == "burbot" || fishKey == "w_catfish" || fishKey == "w_catfish_a":
		return []string{"Fischfetzen", "Tauwurm", "Köderfisch"}
	case fishKey == "e.pikeperch" || fishKey == "barsch":
		return []string{"Jig-Gummifisch", "Köderfisch (Ukelei)", "Tauwurm"}
	case predatorBottomSet[fishKey]:
		return []string{"Maulwurfsgrille", "Nashornkäferlarve", "Tauwurm / Köderfisch"}
	case fishKey == "frog":
		return []string{"Fliege (17–30 cm)", "Eintagsfliege"}
	case fishKey == "c_bleak":
		return []string{"Fliege (17–30 cm)", "Mücke / Eintagsfliege", "Made"}
	case fishKey == "c.roach" || fishKey == "syb_roach" || fishKey == "taran" || fishKey == "vobla":
		return []string{"Süßer Teig / Perlgraupen", "Made", "Borkenkäferlarve / Mistwurm"}
	case fishKey == "crucian" || fishKey == "c.carp":
		return []string{"Honigteig", "Süßer Teig / Grießbrei", "Mistwurm / Made"}
	case fishKey == "ruffe":
		return []string{"Mistwurm / Rotwurm", "Made", "Zuckmückenlarve"}
	case fishKey == "tench" || fishKey == "g_tench":
		return []string{"Quarkteig", "Honigteig / Käse", "Mistwurm"}
	case fishKey == "bream" || fishKey == "e_bream":
		return []string{"Erbsenbrei", "Knoblauchteig", "Mistwurm / Graupen"}
	case fishKey == "c_nase" || fishKey == "ruffe_n":
		return []string{"Mistwurm", "Eintagsfliegenlarve", "Borkenkäferlarve"}
	default:
		return []string{"Mistwurm / Rotwurm", "Made", "Süßer Teig / Brei"}
	}
}

func containsCJK(s string) bool {
	for _, r := range s {
		if (r >= 0x4E00 && r <= 0x9FFF) || (r >= 0x3400 && r <= 0x4DBF) {
			return true
		}
	}
	return false
}

func fishNameDE(key string) string {
	n := strings.TrimSpace(i18n.FishName("de", key, ""))
	if n != "" && n != key && !containsCJK(n) {
		return n
	}
	en := strings.TrimSpace(i18n.FishName("en", key, ""))
	if en != "" && en != key && !containsCJK(en) {
		return en
	}
	return key
}

func looksLikeRawID(s string) bool {
	if s == "" || containsCJK(s) {
		return true
	}
	if !strings.Contains(s, " ") && strings.Contains(s, "_") {
		return true
	}
	return false
}

func baitNameDE(baitID string) string {
	if baitID == "" {
		return "—"
	}
	if n := strings.TrimSpace(i18n.ItemName("de", baitID, "")); n != "" && n != baitID && !looksLikeRawID(n) {
		return n
	}
	if en := strings.TrimSpace(i18n.ItemName("en", baitID, "")); en != "" && en != baitID && !looksLikeRawID(en) {
		return en
	}
	return baitID
}

func formatRemaining(mins int) string {
	if mins <= 0 {
		return "wechselt gleich"
	}
	h := mins / 60
	m := mins % 60
	if h == 0 {
		return fmt.Sprintf("noch %d Min", m)
	}
	return fmt.Sprintf("noch %dh %02dm", h, m)
}

func formatWeight(g int) string {
	if g >= 1000 {
		return fmt.Sprintf("%.3f kg", float64(g)/1000.0)
	}
	return fmt.Sprintf("%d g", g)
}

func gradeLabelDE(grade int) string {
	switch {
	case grade >= 4:
		return "Super-Trophäe"
	case grade == 3:
		return "Trophäe"
	case grade == 2:
		return "Chat-Größe"
	case grade == 1:
		return "Normal"
	default:
		return "Untermäßig"
	}
}

type SpotEngine struct {
	dbPath string
}

func NewSpotEngine(dbPath string) *SpotEngine {
	return &SpotEngine{dbPath: dbPath}
}

func (e *SpotEngine) loadTopBaitsMap(db *sql.DB) map[string][]string {
	out := map[string][]string{}
	rows, err := db.Query(`
		SELECT p.fish_key, p.bait_id, COALESCE(ic.name, '')
		FROM rf4stat_bait_fish_pref p
		LEFT JOIN item_catalog ic ON ic.item_id = p.bait_id
		WHERE p.tier >= 2
		ORDER BY p.fish_key, p.tier DESC, p.evidence DESC
	`)
	if err != nil {
		return out
	}
	defer rows.Close()
	for rows.Next() {
		var fk, bid, catName string
		if err := rows.Scan(&fk, &bid, &catName); err != nil {
			continue
		}
		if len(out[fk]) >= 3 {
			continue
		}
		label := baitNameDE(bid)
		if looksLikeRawID(label) {
			if strings.TrimSpace(catName) != "" && !looksLikeRawID(catName) {
				label = strings.TrimSpace(catName)
			} else {
				continue // skip raw IDs and Chinese labels; fallbackBaitsDE fills clean German baits
			}
		}
		dup := false
		for _, ex := range out[fk] {
			if ex == label {
				dup = true
				break
			}
		}
		if !dup {
			out[fk] = append(out[fk], label)
		}
	}
	return out
}

func (e *SpotEngine) loadWaterDepths(db *sql.DB, loc string) map[[2]int]float64 {
	depths := map[[2]int]float64{}
	rows, err := db.Query(`SELECT gx, gz, depth FROM fish_water_mask WHERE loc = ?`, loc)
	if err != nil {
		return depths
	}
	defer rows.Close()
	for rows.Next() {
		var gx, gz int
		var d float64
		if err := rows.Scan(&gx, &gz, &d); err == nil {
			depths[[2]int{gx, gz}] = d
		}
	}
	return depths
}

func lookupDepth(depths map[[2]int]float64, wx, wz, prefDepth float64) float64 {
	gx := int(math.Floor(wx / 8.0))
	gz := int(math.Floor(wz / 8.0))
	if d, ok := depths[[2]int{gx, gz}]; ok && d > 0 {
		return d
	}
	for dx := -1; dx <= 1; dx++ {
		for dz := -1; dz <= 1; dz++ {
			if d, ok := depths[[2]int{gx + dx, gz + dz}]; ok && d > 0 {
				return d
			}
		}
	}
	return prefDepth
}

func sceneOriginFor(levelKey string) (ox, oz float64) {
	if sc, ok := fishmaps.Scenes[levelKey]; ok {
		return sc.OriginX, sc.OriginZ
	}
	return 0, 0
}

// compassDirectionDE computes the German 16-way compass direction from shore stand (px, pz)
// to cast target (x, z) in RF4 world coordinates (+X = East, +Z = North).
// Using 16 sectors (22.5° each) prevents shoreline casts like 208° (SSW) from rounding to SW (225°) onto land.
func compassDirectionDE(dx, dz float64) string {
	if math.Hypot(dx, dz) < 1.5 {
		return "Ufernah / Direkt"
	}
	deg := math.Atan2(dx, dz) * 180.0 / math.Pi
	if deg < 0 {
		deg += 360.0
	}
	dirs := []string{
		"Norden (N)",
		"Nord-Nordost (NNO)",
		"Nordosten (NO)",
		"Ost-Nordost (ONO)",
		"Osten (O)",
		"Ost-Südost (OSO)",
		"Südosten (SO)",
		"Süd-Südost (SSO)",
		"Süden (S)",
		"Süd-Südwest (SSW)",
		"Südwesten (SW)",
		"West-Südwest (WSW)",
		"Westen (W)",
		"West-Nordwest (WNW)",
		"Nordwesten (NW)",
		"Nord-Nordwest (NNW)",
	}
	idx := int(math.Floor((deg+11.25)/22.5)) % 16
	return dirs[idx]
}

func activeTimeLabelFor(fishKey string) string {
	switch fishKey {
	case "eel":
		return "Nacht (19–09 Uhr)"
	case "burbot", "ruffe_n", "w_catfish", "w_catfish_a":
		return "Nacht / Dämmerung"
	default:
		return ""
	}
}

func formatSpotCoords(levelKey string, fp paint.FixedPoint, depthM float64, methodCode string) (standHUD, targetHUD, direction, clipLabel string, clipM int, depthLabel string) {
	ox, oz := sceneOriginFor(levelKey)
	tx := int(math.Round((fp.X - ox) / 5.0))
	tz := int(math.Round((fp.Z - oz) / 5.0))
	targetHUD = fmt.Sprintf("%d:%d", tx, tz)

	if fp.PX != 0 || fp.PZ != 0 {
		px := int(math.Round((fp.PX - ox) / 5.0))
		pz := int(math.Round((fp.PZ - oz) / 5.0))
		standHUD = fmt.Sprintf("%d:%d", px, pz)
		direction = compassDirectionDE(fp.X-fp.PX, fp.Z-fp.PZ)
		dist := math.Hypot(fp.X-fp.PX, fp.Z-fp.PZ)
		clipM = int(math.Round(dist))
		if clipM >= 5 && clipM <= 120 {
			clipLabel = fmt.Sprintf("%d m Clip", clipM)
		} else if clipM > 0 && clipM < 5 {
			clipLabel = "Ufernah (6–10 m)"
			clipM = 8
		} else {
			clipLabel = "Ufer / Boot"
		}
	} else {
		standHUD = targetHUD
		direction = "Boot / Direkt"
		clipLabel = "Boot / Direkt"
	}

	if depthM > 0 {
		if methodCode == "float" && depthM > 1.2 {
			depthLabel = fmt.Sprintf("Pose %.1f–%.1f m (Grund %.1f m)", math.Min(0.6, depthM*0.4), math.Min(1.5, depthM*0.8), depthM)
		} else {
			depthLabel = fmt.Sprintf("Grund %.1f m", depthM)
		}
	} else {
		depthLabel = "variabel"
	}
	return
}

// WaterSpots returns all currently active spots for the requested water (including North Sea banks).
func (e *SpotEngine) WaterSpots(loc string, now time.Time) (WaterSpotsResponse, error) {
	w, ok := waterByLoc[loc]
	if !ok {
		w = AllWaters[0]
		loc = w.Loc
	}
	if now.IsZero() {
		now = time.Now()
	}
	resp := WaterSpotsResponse{
		Water:     w,
		UpdatedAt: now.Format("15:04:05"),
		IsMarine:  w.IsMarine,
		Spots:     []ActiveSpotCard{},
	}
	db, err := openReadOnlyDB(e.dbPath)
	if err != nil {
		return resp, err
	}
	defer db.Close()

	baitsMap := e.loadTopBaitsMap(db)

	if w.IsMarine {
		cards := e.loadMarineBanks(db, w, baitsMap)
		resp.Spots = cards
		resp.SpotCount = len(cards)
		resp.SpeciesCnt = len(cards)
		return resp, nil
	}

	depths := e.loadWaterDepths(db, loc)

	type spRow struct {
		fishKey   string
		weight    int
		prefDepth float64
		poolLen   int
		active    []paint.FixedPoint
		remMin    int
	}
	rows, err := db.Query(`
		SELECT fish_key, weight, zone_pref_depth, zone_fixed_points_json
		FROM fish_paint
		WHERE loc = ? AND enabled = 1 AND weight > 0
		ORDER BY weight DESC, fish_key ASC
	`, loc)
	if err != nil {
		return resp, err
	}
	defer rows.Close()

	speciesRows := []spRow{}
	for rows.Next() {
		var fk, ptsJSON string
		var wt int
		var prefD float64
		if err := rows.Scan(&fk, &wt, &prefD, &ptsJSON); err != nil {
			continue
		}
		var rawPts []paint.FixedPoint
		_ = json.Unmarshal([]byte(ptsJSON), &rawPts)
		validPts := make([]paint.FixedPoint, 0, len(rawPts))
		for _, p := range rawPts {
			if p.Dormant {
				continue
			}
			validPts = append(validPts, p)
		}
		if len(validPts) == 0 {
			continue
		}
		act, rem := partitionActiveSpots(loc, fk, validPts, now)
		if len(act) == 0 {
			continue
		}
		speciesRows = append(speciesRows, spRow{
			fishKey:   fk,
			weight:    wt,
			prefDepth: prefD,
			poolLen:   len(validPts),
			active:    act,
			remMin:    rem,
		})
	}

	resp.SpeciesCnt = len(speciesRows)

	for _, sr := range speciesRows {
		methodLbl, methodCode := classifyMethod(sr.fishKey, false)
		topBaits := baitsMap[sr.fishKey]
		if len(topBaits) == 0 {
			topBaits = fallbackBaitsDE(sr.fishKey, false)
		}
		// Pick the best active spot (prefer one with real shore stand coords px,pz != 0)
		bestFP := sr.active[0]
		for _, cand := range sr.active {
			if (cand.PX != 0 || cand.PZ != 0) && (bestFP.PX == 0 && bestFP.PZ == 0) {
				bestFP = cand
				break
			}
		}

		// Find co-active species within 20 m of this active spot.
		coActive := []string{}
		for _, other := range speciesRows {
			if other.fishKey == sr.fishKey {
				continue
			}
			near := false
			for _, ofp := range other.active {
				if math.Hypot(ofp.X-bestFP.X, ofp.Z-bestFP.Z) <= 22.0 {
					near = true
					break
				}
			}
			if near {
				coActive = append(coActive, fishNameDE(other.fishKey))
				if len(coActive) >= 4 {
					break
				}
			}
		}

		depthM := lookupDepth(depths, bestFP.X, bestFP.Z, sr.prefDepth)
		standHUD, targetHUD, direction, clipLabel, clipM, depthLabel := formatSpotCoords(w.LevelKey, bestFP, depthM, methodCode)

		hasStand := bestFP.PX != 0 || bestFP.PZ != 0
		resp.Spots = append(resp.Spots, ActiveSpotCard{
			Loc:          loc,
			WaterDE:      w.NameDE,
			WaterCat:     w.Category,
			WaterLevel:   w.Level,
			FishKey:      sr.fishKey,
			FishDE:       fishNameDE(sr.fishKey),
			TierLabel:    tierLabelFor(sr.fishKey, false),
			Method:       methodLbl,
			MethodCode:   methodCode,
			StandHUD:     standHUD,
			TargetHUD:    targetHUD,
			StandX:       round2(bestFP.PX),
			StandZ:       round2(bestFP.PZ),
			TargetX:      round2(bestFP.X),
			TargetZ:      round2(bestFP.Z),
			HasStand:     hasStand,
			Direction:    direction,
			ActiveTime:   activeTimeLabelFor(sr.fishKey),
			ClipLabel:    clipLabel,
			ClipM:        clipM,
			DepthLabel:   depthLabel,
			DepthM:       round2(depthM),
			TopBaits:     topBaits,
			CoActiveFish: coActive,
			RemainingMin: sr.remMin,
			RemainingTxt: formatRemaining(sr.remMin),
			ActivePool:   fmt.Sprintf("%d / %d Spots aktiv", len(sr.active), sr.poolLen),
			Weight:       sr.weight,
		})
	}

	// Sort: Zielfisch/Rarität & higher weight first so interesting fish appear at the top.
	sort.Slice(resp.Spots, func(i, j int) bool {
		pi := spotDisplayPriority(resp.Spots[i])
		pj := spotDisplayPriority(resp.Spots[j])
		if pi != pj {
			return pi > pj
		}
		if resp.Spots[i].Weight != resp.Spots[j].Weight {
			return resp.Spots[i].Weight > resp.Spots[j].Weight
		}
		return resp.Spots[i].FishDE < resp.Spots[j].FishDE
	})
	resp.SpotCount = len(resp.Spots)
	return resp, nil
}

func spotDisplayPriority(c ActiveSpotCard) int {
	switch c.TierLabel {
	case "Zielfisch":
		return 3
	case "Rarität":
		return 2
	default:
		return 1
	}
}

func (e *SpotEngine) loadMarineBanks(db *sql.DB, w WaterInfo, baitsMap map[string][]string) []ActiveSpotCard {
	rows, err := db.Query(`
		SELECT spot, fish_key, catches
		FROM rf4stat_sea_bank_fish
		WHERE loc = ?
		ORDER BY CAST(spot AS INTEGER) ASC, catches DESC
	`, w.Loc)
	if err != nil {
		return nil
	}
	defer rows.Close()

	type bankFish struct {
		fk      string
		catches int
	}
	byBank := map[string][]bankFish{}
	bankOrder := []string{}
	for rows.Next() {
		var sp, fk string
		var cnt int
		if err := rows.Scan(&sp, &fk, &cnt); err != nil {
			continue
		}
		if _, exists := byBank[sp]; !exists {
			bankOrder = append(bankOrder, sp)
		}
		byBank[sp] = append(byBank[sp], bankFish{fk: fk, catches: cnt})
	}

	cards := make([]ActiveSpotCard, 0, len(bankOrder))
	for _, bank := range bankOrder {
		list := byBank[bank]
		if len(list) == 0 {
			continue
		}
		top := list[0]
		co := []string{}
		for i := 1; i < len(list) && len(co) < 4; i++ {
			co = append(co, fishNameDE(list[i].fk))
		}
		baits := baitsMap[top.fk]
		if len(baits) == 0 {
			baits = fallbackBaitsDE(top.fk, true)
		}
		var depthVal float64
		fmt.Sscanf(bank, "%f", &depthVal)
		rigHint := "Pilker / Paternoster"
		if depthVal >= 120 {
			rigHint = "Schweres Grundblei / Deep-Pilk"
		} else if depthVal <= 55 {
			rigHint = "Leichter Pilker / Gummifisch"
		}
		cards = append(cards, ActiveSpotCard{
			Loc:          w.Loc,
			WaterDE:      w.NameDE,
			WaterCat:     w.Category,
			WaterLevel:   w.Level,
			FishKey:      top.fk,
			FishDE:       fishNameDE(top.fk),
			TierLabel:    "Hochsee-Bank",
			Method:       rigHint,
			MethodCode:   "marine",
			StandHUD:     bank + " m Bank",
			TargetHUD:    "Echolot " + bank + " m",
			ClipLabel:    "Drift / Boot",
			DepthLabel:   bank + " m Wassertiefe",
			DepthM:       depthVal,
			TopBaits:     baits,
			CoActiveFish: co,
			RemainingMin: 300,
			RemainingTxt: "dauerhaft aktiv",
			ActivePool:   fmt.Sprintf("%d Arten auf der %sm-Bank", len(list), bank),
			Weight:       top.catches,
			IsMarine:     true,
			BankDepth:    bank,
		})
	}
	return cards
}

// isCasualFarmFish returns true for beginner-friendly coarse/float fish
// suited for relaxed Silver & XP farming with standard bottom/float tackle
// (no specialized carp boilie, pike, zander, or catfish setups).
func isCasualFarmFish(fishKey string) bool {
	switch fishKey {
	case "c.roach", "bream", "s.bream", "crucian", "c.carp", "rudd",
		"tench", "c_bleak", "gudgeon", "ruffe", "ruffe_n", "nase",
		"e.chub", "s.orfe", "ide", "dace", "perch", "frog", "a.sleeper", "vjun":
		return true
	default:
		return false
	}
}

// FeaturedSpots picks 3 relaxed, beginner-friendly farming spots on the Home page:
// 1x Moskitosee, 1x Windenbach, 1x Alter Festungssee (always unlocked for everyone).
func (e *SpotEngine) FeaturedSpots(shuffle int, now time.Time) ([]ActiveSpotCard, error) {
	if now.IsZero() {
		now = time.Now()
	}
	hourSeed := now.Unix() / 3600
	seed := uint64(hourSeed)*31 + uint64(shuffle)*131

	homeWaters := []string{"克马羚诺也湖", "惟有诺克河", "旧奥斯特罗格湖"}
	selected := make([]ActiveSpotCard, 0, 3)

	for _, loc := range homeWaters {
		ws, err := e.WaterSpots(loc, now)
		if err != nil || len(ws.Spots) == 0 {
			continue
		}
		// Prefer casual coarse/float farm fish with real shore coordinates + clip.
		cands := make([]ActiveSpotCard, 0, len(ws.Spots))
		for _, c := range ws.Spots {
			if !isCasualFarmFish(c.FishKey) {
				continue
			}
			if c.StandHUD == c.TargetHUD && c.ClipM == 0 {
				continue
			}
			cands = append(cands, c)
		}
		if len(cands) == 0 {
			for _, c := range ws.Spots {
				if isCasualFarmFish(c.FishKey) {
					cands = append(cands, c)
				}
			}
		}
		if len(cands) == 0 {
			cands = ws.Spots
		}
		sort.Slice(cands, func(i, j int) bool {
			hi := spotHash64("featured_farm", fmt.Sprintf("%d", seed), loc, cands[i].FishKey, "")
			hj := spotHash64("featured_farm", fmt.Sprintf("%d", seed), loc, cands[j].FishKey, "")
			if (cands[i].RemainingMin >= 25) != (cands[j].RemainingMin >= 25) {
				return cands[i].RemainingMin >= 25
			}
			return hi > hj
		})
		card := cands[0]
		card.Locked = false
		card.IsFreeTip = true
		selected = append(selected, card)
	}
	return selected, nil
}

// RecentCatches reads player catch statistics and latest catches from catch_log.
func (e *SpotEngine) RecentCatches(limit int) (CatchSummary, error) {
	if limit <= 0 || limit > 100 {
		limit = 30
	}
	out := CatchSummary{Recent: []CatchRecord{}}
	db, err := openReadOnlyDB(e.dbPath)
	if err != nil {
		return out, err
	}
	defer db.Close()

	// Load loc_alias map (level_002_kirzah_river -> 惟有诺克河 -> Windenbach).
	aliasToWaterDE := map[string]string{}
	if rows, err := db.Query(`SELECT alias, loc FROM loc_alias`); err == nil {
		for rows.Next() {
			var alias, loc string
			if err := rows.Scan(&alias, &loc); err == nil {
				if w, ok := waterByLoc[loc]; ok {
					aliasToWaterDE[alias] = w.NameDE
				} else {
					aliasToWaterDE[alias] = loc
				}
			}
		}
		rows.Close()
	}

	resolveWater := func(locLevel, loc string) string {
		if n, ok := aliasToWaterDE[locLevel]; ok {
			return n
		}
		if w, ok := waterByLoc[loc]; ok {
			return w.NameDE
		}
		if locLevel != "" {
			return locLevel
		}
		return loc
	}

	_ = db.QueryRow(`SELECT COUNT(*) FROM catch_log`).Scan(&out.TotalCatches)
	_ = db.QueryRow(`SELECT COUNT(*) FROM catch_log WHERE grade = 3`).Scan(&out.Trophies)
	_ = db.QueryRow(`SELECT COUNT(*) FROM catch_log WHERE grade >= 4`).Scan(&out.SuperTrophies)

	todayStart := time.Now().Truncate(24 * time.Hour).Unix()
	_ = db.QueryRow(`SELECT COUNT(*) FROM catch_log WHERE ts >= ?`, todayStart).Scan(&out.TodayCatches)

	var bigFK, bigLocLvl, bigLoc string
	var bigW int
	if err := db.QueryRow(`
		SELECT fish_key, COALESCE(loc_level,''), COALESCE(loc,''), weight_g
		FROM catch_log
		ORDER BY weight_g DESC
		LIMIT 1
	`).Scan(&bigFK, &bigLocLvl, &bigLoc, &bigW); err == nil && bigW > 0 {
		out.BiggestFishDE = fishNameDE(bigFK)
		out.BiggestWaterDE = resolveWater(bigLocLvl, bigLoc)
		out.BiggestWeightTxt = formatWeight(bigW)
	}

	rows, err := db.Query(`
		SELECT id, ts, COALESCE(loc_level,''), COALESCE(loc,''), COALESCE(fish_key,''),
		       COALESCE(weight_g,0), COALESCE(length_m,0), COALESCE(bait,''), COALESCE(grade,0),
		       COALESCE(xp,0), COALESCE(silver,0), COALESCE(rig_type,0), COALESCE(tackle_cat,0),
		       COALESCE(rod_power,0), COALESCE(stand_x,0), COALESCE(stand_z,0)
		FROM catch_log
		ORDER BY id DESC
		LIMIT ?
	`, limit)
	if err != nil {
		// Fallback for older DBs before Migration 00156 (without stand_x/stand_z).
		rows, err = db.Query(`
			SELECT id, ts, COALESCE(loc_level,''), COALESCE(loc,''), COALESCE(fish_key,''),
			       COALESCE(weight_g,0), COALESCE(length_m,0), COALESCE(bait,''), COALESCE(grade,0),
			       COALESCE(xp,0), COALESCE(silver,0), COALESCE(rig_type,0), COALESCE(tackle_cat,0),
			       COALESCE(rod_power,0), 0, 0
			FROM catch_log
			ORDER BY id DESC
			LIMIT ?
		`, limit)
		if err != nil {
			return out, err
		}
	}
	defer rows.Close()

	for rows.Next() {
		var rec CatchRecord
		var ts, lengthM, standX, standZ float64
		var locLvl, loc, baitID string
		var rigType, tackleCat, rodPower int
		if err := rows.Scan(&rec.ID, &ts, &locLvl, &loc, &rec.FishKey, &rec.WeightG, &lengthM, &baitID, &rec.Grade, &rec.XP, &rec.Silver, &rigType, &tackleCat, &rodPower, &standX, &standZ); err != nil {
			continue
		}
		rec.TimeStr = time.Unix(int64(ts), 0).Format("02.01. 15:04")
		rec.WaterDE = resolveWater(locLvl, loc)
		rec.SpotHUD = formatCatchSpotHUD(locLvl, loc, standX, standZ)
		rec.MethodDE = rigMethodLabelDE(rigType, tackleCat)
		rec.RodPowerLabel = rodClassLabelDE(rodPower)
		rec.FishDE = fishNameDE(rec.FishKey)
		rec.WeightTxt = formatWeight(rec.WeightG)
		rec.LengthTxt = formatLengthCM(lengthM)
		rec.BaitDE = baitNameDE(baitID)
		rec.GradeLabel = gradeLabelDE(rec.Grade)
		rec.PointsEarned = pointsForGrade(rec.Grade)
		out.Recent = append(out.Recent, rec)
	}

	// Build personal bests per species, waters fished, and highlight KPIs
	// (most silver, strongest fighter, riskiest catch).
	out.PersonalBests = []FishRecordCard{}
	out.WatersCaught = []string{}
	waterSet := map[string]bool{}
	allRows, err := db.Query(`
		SELECT ts, COALESCE(loc_level,''), COALESCE(loc,''), COALESCE(fish_key,''),
		       COALESCE(weight_g,0), COALESCE(length_m,0), COALESCE(bait,''), COALESCE(grade,0),
		       COALESCE(silver,0), COALESCE(rig_type,0), COALESCE(tackle_cat,0),
		       COALESCE(rod_power,0), COALESCE(stand_x,0), COALESCE(stand_z,0)
		FROM catch_log
		WHERE fish_key <> '' AND weight_g > 0
		ORDER BY weight_g DESC, id DESC
	`)
	if err != nil {
		allRows, err = db.Query(`
			SELECT ts, COALESCE(loc_level,''), COALESCE(loc,''), COALESCE(fish_key,''),
			       COALESCE(weight_g,0), COALESCE(length_m,0), COALESCE(bait,''), COALESCE(grade,0),
			       COALESCE(silver,0), COALESCE(rig_type,0), COALESCE(tackle_cat,0),
			       COALESCE(rod_power,0), 0, 0
			FROM catch_log
			WHERE fish_key <> '' AND weight_g > 0
			ORDER BY weight_g DESC, id DESC
		`)
	}
	if err == nil {
		defer allRows.Close()
		bestByFish := map[string]*FishRecordCard{}
		var bestSilver, bestSilverWeight int
		var bestStrongScore float64
		var bestRiskRatio float64
		for allRows.Next() {
			var ts, lengthM, standX, standZ float64
			var locLvl, loc, fk, baitID string
			var weightG, grade, silver, rigType, tackleCat, rodPower int
			if err := allRows.Scan(&ts, &locLvl, &loc, &fk, &weightG, &lengthM, &baitID, &grade, &silver, &rigType, &tackleCat, &rodPower, &standX, &standZ); err != nil {
				continue
			}
			wName := resolveWater(locLvl, loc)
			fName := fishNameDE(fk)
			wTxt := formatWeight(weightG)
			if wName != "" {
				waterSet[wName] = true
			}

			// Most silver highlight.
			if silver > bestSilver || (silver > 0 && silver == bestSilver && weightG > bestSilverWeight) {
				bestSilver = silver
				bestSilverWeight = weightG
				out.BestSilverVal = silver
				out.BestSilverTxt = fmt.Sprintf("%d Silber", silver)
				out.BestSilverInfo = fmt.Sprintf("%s (%s · %s)", fName, wTxt, wName)
			}

			// Strongest fighter highlight (weight * biological species fight factor).
			fightMult := fishFightMultiplier(fk)
			fightScore := (float64(weightG) / 1000.0) * fightMult
			if fightScore > bestStrongScore {
				bestStrongScore = fightScore
				out.StrongestFishDE = fName
				out.StrongestWeightTxt = wTxt
				out.StrongestInfo = fmt.Sprintf("%s · %s (Kraft %.1f)", wTxt, wName, fightScore)
			}

			// Riskiest catch highlight (fight load relative to rod power class).
			if nomKg := rodClassNominalKg(rodPower); nomKg > 0 {
				riskRatio := fightScore / nomKg
				if riskRatio > bestRiskRatio {
					bestRiskRatio = riskRatio
					riskPct := int(math.Round(riskRatio * 100))
					if riskPct < 1 {
						riskPct = 1
					}
					out.RiskiestFishDE = fName
					out.RiskiestBadgeTxt = fmt.Sprintf("%s (%s)", wTxt, rodClassLabelDE(rodPower))
					out.RiskiestInfo = fmt.Sprintf("%s · Risiko %d %%", wName, riskPct)
				}
			}

			if existing, ok := bestByFish[fk]; ok {
				existing.CatchCount++
				continue
			}
			bestByFish[fk] = &FishRecordCard{
				FishKey:    fk,
				FishDE:     fName,
				WaterDE:    wName,
				SpotHUD:    formatCatchSpotHUD(locLvl, loc, standX, standZ),
				MethodDE:   rigMethodLabelDE(rigType, tackleCat),
				BaitDE:     baitNameDE(baitID),
				WeightG:    weightG,
				WeightTxt:  wTxt,
				LengthTxt:  formatLengthCM(lengthM),
				Grade:      grade,
				GradeLabel: gradeLabelDE(grade),
				TimeStr:    time.Unix(int64(ts), 0).Format("02.01. 15:04"),
				CatchCount: 1,
			}
		}
		out.SpeciesCaught = len(bestByFish)
		for _, card := range bestByFish {
			out.PersonalBests = append(out.PersonalBests, *card)
		}
		sort.Slice(out.PersonalBests, func(i, j int) bool {
			if out.PersonalBests[i].Grade != out.PersonalBests[j].Grade {
				return out.PersonalBests[i].Grade > out.PersonalBests[j].Grade
			}
			return out.PersonalBests[i].WeightG > out.PersonalBests[j].WeightG
		})
		for w := range waterSet {
			out.WatersCaught = append(out.WatersCaught, w)
		}
		sort.Strings(out.WatersCaught)
	}
	return out, nil
}

func rodClassLabelDE(rodPower int) string {
	switch rodPower {
	case 1:
		return "UL-Rute"
	case 2:
		return "L-Rute"
	case 3:
		return "ML-Rute"
	case 4:
		return "M-Rute"
	case 5:
		return "MH-Rute"
	case 6:
		return "H-Rute"
	case 7:
		return "XH-Rute"
	default:
		return ""
	}
}

func rodClassNominalKg(rodPower int) float64 {
	switch rodPower {
	case 1:
		return 4.5
	case 2:
		return 8.5
	case 3:
		return 13.0
	case 4:
		return 19.0
	case 5:
		return 28.0
	case 6:
		return 42.0
	case 7:
		return 60.0
	default:
		return 0
	}
}

func fishFightMultiplier(fishKey string) float64 {
	switch fishKey {
	case "taimen", "chavycha", "atl_salmon", "casp_trout",
		"beluga", "ch_beluga", "kaluga", "osetr_balt", "osetr_ship",
		"l_sturgeon", "p_sturgeon", "r_sturgeon", "st_sturgeon", "zs_sturgeon", "sterlet",
		"hippoglos_p", "halibut", "swordfish", "tuna", "bluefin_tuna",
		"shark", "porbeagle", "g_shark", "spiny_dogfish":
		return 1.70
	case "asp", "keta", "gorbusha", "nerka", "coho_salmon", "masu_salmon", "lad_salmon",
		"chartus_kuoriius", "a_char", "palia_kr", "neiva",
		"lake_trout", "riv_brown_trout", "rainbow_trout", "sevan_trout", "brook_trout",
		"dolly_varden", "lenok", "grayling", "a_grayling", "es_grayling",
		"saithe", "pollack", "cod":
		return 1.45
	case "sazan", "w_amur", "b_amur", "carp", "m_carp", "l_carp", "r_carp", "n_carp", "f_carp", "g_carp", "b_carp",
		"carp_albino", "carp_ghost", "carp_red", "m_carp_albino", "m_carp_ghost", "m_carp_red",
		"l_carp_albino", "l_carp_ghost", "r_carp_albino", "r_carp_ghost", "n_carp_albino", "n_carp_ghost", "g_carp_albino",
		"barbel", "alb_barbel", "short_barbel", "w_catfish", "w_catfish_a", "a_catfish",
		"n.pike", "muskie", "largemouth_bass", "smallmouth_bass":
		return 1.30
	case "e.pikeperch", "eel", "burbot", "tench", "g_tench", "kw_tench", "perch", "e.chub", "s.orfe", "ide",
		"karasekarp", "hi_utsri", "kohaku", "m_goshiki", "midori_g", "n_asagi", "o_ogon", "s_freaks", "yotsushiro":
		return 1.05
	case "bream", "s.bream", "b_bream", "c.roach", "syb_roach", "crucian", "c.carp", "rudd",
		"ruffe", "ruffe_n", "a.sleeper", "gudgeon", "c_bleak", "frog":
		return 0.80
	default:
		return 0.90
	}
}

func formatLengthCM(lengthM float64) string {
	if lengthM <= 0 {
		return ""
	}
	cm := int(math.Round(lengthM * 100))
	if cm <= 0 {
		return ""
	}
	return fmt.Sprintf("%d cm", cm)
}

func formatCatchSpotHUD(locLevel, loc string, standX, standZ float64) string {
	if standX != 0 || standZ != 0 {
		// catch_log.stand_x/stand_z are stored in scene-relative meters (World - Origin),
		// matching the 3/9 player position packet; RF4 HUD coords are 5 m per grid unit.
		px := int(math.Round(standX / 5.0))
		pz := int(math.Round(standZ / 5.0))
		return fmt.Sprintf("%d:%d", px, pz)
	}
	if strings.TrimSpace(loc) != "" {
		// Short clean sector tag fallback for historical catches before Migration 00156.
		return "Sektor " + strings.TrimSpace(loc)
	}
	return "—"
}

func rigMethodLabelDE(rigType, tackleCat int) string {
	switch rigType {
	case 1:
		return "Stipprute (Pose)"
	case 2:
		return "Bolognese (Pose)"
	case 3, 21:
		return "Match-Pose"
	case 4:
		return "Köderfisch-Pose"
	case 5:
		return "Spinnrute (Kunstköder)"
	case 6:
		return "Jig-Montage"
	case 7:
		return "Drop-Shot"
	case 8:
		return "Texas-Rig"
	case 9:
		return "Carolina-Rig"
	case 10:
		return "Wacky-Rig"
	case 11:
		return "Sbirolino"
	case 12:
		return "Grund · Einfach"
	case 13:
		return "Grund · Paternoster"
	case 14:
		return "Grund · Inline"
	case 15:
		return "Grund · Schlaufe"
	case 16:
		return "Karpfen · Method"
	case 17:
		return "Grund · Köderfisch"
	case 22:
		return "Spinn · Jerkbait"
	case 24:
		return "Karpfen · Haarmontage"
	case 25:
		return "Karpfen · Snowman"
	case 26:
		return "Karpfen · Pop-Up"
	case 27:
		return "Karpfen · Hinged Stiff"
	case 28:
		return "Karpfen · Chod-Rig"
	case 29:
		return "Karpfen · Maggot-Rig"
	case 30, 31:
		return "Karpfen · Pop-Up Method"
	case 32:
		return "Karpfen · Klassisch Method"
	case 34:
		return "Karpfen · Zig-Rig"
	case 40, 41, 42, 43, 44, 45, 50, 51, 52, 53:
		return "Meeresangeln"
	}
	switch tackleCat {
	case 1:
		return "Posenangeln"
	case 2:
		return "Spinnangeln"
	case 3:
		return "Grundangeln"
	case 11:
		return "Meeresangeln"
	default:
		return "Angeln"
	}
}

// applySpotFinderPassLock reveals all Spot-Finder cards when the 5h Spot-Finder pass
// (or admin mode) is active; otherwise coordinates, direction, clip, depth, and baits are masked.
func applySpotFinderPassLock(cards []ActiveSpotCard, passActive bool) []ActiveSpotCard {
	out := make([]ActiveSpotCard, len(cards))
	for i, c := range cards {
		c.UnlockCost = spotFinderPassCost
		if passActive {
			c.Locked = false
			out[i] = c
			continue
		}
		c.Locked = true
		c.StandHUD = "🔒 Gesperrt"
		c.TargetHUD = ""
		c.StandX = 0
		c.StandZ = 0
		c.TargetX = 0
		c.TargetZ = 0
		c.HasStand = false
		c.Direction = "Spot-Finder für 30 Pkt. freischalten"
		c.ClipLabel = "•••"
		c.ClipM = 0
		c.DepthLabel = "•••"
		c.DepthM = 0
		c.TopBaits = nil
		c.CoActiveFish = nil
		out[i] = c
	}
	return out
}

// WaterMapData holds a compact, license-free schematic depth grid derived strictly
// from the server's numeric fish_water_mask table (zero RF4 game map assets).
type WaterMapData struct {
	Loc      string   `json:"loc"`
	WaterDE  string   `json:"water_de"`
	LevelKey string   `json:"level_key"`
	IsMarine bool     `json:"is_marine"`
	OriginX  float64  `json:"origin_x"`
	OriginZ  float64  `json:"origin_z"`
	CellM    float64  `json:"cell_m"`
	MinGX    int      `json:"min_gx"`
	MaxGX    int      `json:"max_gx"`
	MinGZ    int      `json:"min_gz"`
	MaxGZ    int      `json:"max_gz"`
	MaxDepth float64  `json:"max_depth"`
	Cells    [][3]int `json:"cells"` // [gx, gz, depth_dm]
}

// LoadWaterMap returns the schematic numeric depth grid for the requested water.
func (e *SpotEngine) LoadWaterMap(loc string) (WaterMapData, error) {
	w, ok := waterByLoc[loc]
	if !ok {
		w = AllWaters[0]
		loc = w.Loc
	}
	ox, oz := sceneOriginFor(w.LevelKey)
	out := WaterMapData{
		Loc:      loc,
		WaterDE:  w.NameDE,
		LevelKey: w.LevelKey,
		IsMarine: w.IsMarine,
		OriginX:  ox,
		OriginZ:  oz,
		CellM:    8.0,
		Cells:    [][3]int{},
	}
	if w.IsMarine {
		return out, nil
	}
	db, err := openReadOnlyDB(e.dbPath)
	if err != nil {
		return out, err
	}
	defer db.Close()

	rows, err := db.Query(`SELECT gx, gz, depth FROM fish_water_mask WHERE loc = ?`, loc)
	if err != nil {
		return out, err
	}
	defer rows.Close()

	first := true
	for rows.Next() {
		var gx, gz int
		var d float64
		if err := rows.Scan(&gx, &gz, &d); err != nil {
			continue
		}
		if d < 0 {
			d = 0
		}
		dm := int(math.Round(d * 10.0))
		if dm < 1 {
			dm = 1
		}
		if first {
			out.MinGX, out.MaxGX = gx, gx
			out.MinGZ, out.MaxGZ = gz, gz
			first = false
		} else {
			if gx < out.MinGX {
				out.MinGX = gx
			}
			if gx > out.MaxGX {
				out.MaxGX = gx
			}
			if gz < out.MinGZ {
				out.MinGZ = gz
			}
			if gz > out.MaxGZ {
				out.MaxGZ = gz
			}
		}
		if d > out.MaxDepth {
			out.MaxDepth = d
		}
		out.Cells = append(out.Cells, [3]int{gx, gz, dm})
	}
	out.MaxDepth = round2(out.MaxDepth)
	return out, nil
}
