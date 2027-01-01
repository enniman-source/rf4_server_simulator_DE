package gameserver

import (
	"context"
	"math"
	"strings"
)

// Rig-specific skill point bonuses & real rig mechanics (Zig-Rig, Maggot-Rig,
// Chod, Hinged Stiff, Pop-Up, Snowman, Method, Loop, Inline, Paternoster).
//
// Skill point bonus rules (for the actively fished rigType):
//   - Player's own invested skill points (learned, 0..3):
//       * Trophy (w3):       +0.50 percentage points per point (3/3 -> +1.50 pp)
//       * Super-Trophy (w4): +0.01 percentage points per point (3/3 -> +0.03 pp)
//       * Size shift G1->G2: -2.5% per point (3/3 -> -7.5%)
//   - Rod/Reel equipment bonuses (GearNodes + GearMastery):
//       * Trophy (w3):       +0.01 percentage points per +1 rig bonus on rod/reel
//                            +0.01 percentage points per +1% category bonus (e.g. +7% -> +0.07%)
//       * Super-Trophy (w4): STRICTLY 0.0 (only player's own invested skill points boost Super-Trophy!)

const (
	rigTypeBottomPaternoster = int64(13)
	rigTypeBottomInline      = int64(14)
	rigTypeBottomLoop        = int64(15)
	rigTypeBottomMethod      = int64(16)
	rigTypeBottomHair        = int64(24)
	rigTypeBottomSnowman     = int64(25)
	rigTypeBottomPopup       = int64(26)
	rigTypeBottomHingedStiff = int64(27)
	rigTypeBottomChod        = int64(28)
	rigTypeBottomMaggot      = int64(29)
	rigTypeFloatCarpHair     = int64(30)
	rigTypeFloatCarpPopUp    = int64(31)
	rigTypeBottomMethodPopUp = int64(32)
	rigTypeBottomFixedZigRig = int64(34)

	rigSkillTrophyPerLearnedPt      = 0.50 // +0.50 pp Trophy weight per own invested skill point
	rigSkillSuperTrophyPerLearnedPt = 0.02 // +0.02 pp Super-Trophy weight per own invested skill point
	rigSkillSizeShiftPerLearnedPt   = 0.025
	rigGearTrophyPerBonusUnit       = 0.25 // +0.25 pp Trophy weight per +1 rod/reel bonus point
	rigGearSizeShiftPerBonusUnit    = 0.015 // -1.5% G1->G2 per +1 rod/reel bonus point
)

// rigTypeToSkillNode maps each RF4 rigType enum to its exact client skill_def node_id.
// rigType 5 (rig_Lure) is resolved dynamically from the mounted lure type (703/704/705/716).
var rigTypeToSkillNode = map[int64]int64{
	// Float (cat 1)
	1:  502, // rig_FloatSimple
	2:  504, // rig_FloatBolognese
	3:  506, // rig_FloatSlider
	4:  510, // rig_FloatLiveFish
	21: 508, // rig_FloatWaggler
	30: 518, // rig_FloatCarpHair
	31: 518, // rig_FloatCarpPopUp

	// Spin / Lure (cat 2)
	6:  706, // rig_SimpleJig
	7:  711, // rig_Texas
	8:  710, // rig_DropShot
	9:  712, // rig_Carolina
	10: 707, // rig_ThreeWay
	11: 713, // rig_Wacky
	19: 720, // rig_SbirolinoLure (shared with 516)
	20: 719, // rig_SbirolinoSoftPlastic (shared with 515)
	22: 714, // rig_JerkbaitRig
	35: 706, // rig_HairyJigRig

	// Bottom / Carp (cat 3)
	12: 301, // rig_BottomSimple
	13: 304, // rig_BottomPaternoster
	14: 306, // rig_BottomInline
	15: 308, // rig_BottomLoop
	16: 324, // rig_BottomMethod
	17: 311, // rig_BottomLiveFish
	24: 318, // rig_BottomHair
	25: 319, // rig_BottomSnowman
	26: 320, // rig_BottomPopup
	27: 321, // rig_BottomHingedStiff
	28: 322, // rig_BottomChod
	29: 323, // rig_BottomMaggot
	32: 325, // rig_BottomMethodPopUp
	34: 326, // rig_BottomFixedZigRig

	// Marine / Norwegian Sea (cat 11)
	50: 1003, // rig_MarinePilker
	51: 1004, // rig_MarineLureJig
	52: 1005, // rig_MarineFilletJig
	53: 1018, // rig_MarineGiganticLureJig
	54: 1019, // rig_MarineGiganticFishJig
	55: 1009, // rig_MarineBottomClassic
	56: 1013, // rig_MarineBottomWithRattlingSinker
	57: 1012, // rig_MarineBottomPaternoster
	58: 1011, // rig_MarineBottomWithFlyingColarLure
	59: 1022, // rig_MarineBottomWithDeadFish
	60: 1004, // rig_MarineBottomDropShot
}

func lureSkillNodeForItemID(itemID string) int64 {
	id := strings.ToLower(strings.TrimSpace(itemID))
	switch {
	case strings.Contains(id, "topwater") || strings.Contains(id, "popper") || strings.Contains(id, "walker") || strings.Contains(id, "stickbait"):
		return 705 // Topwater
	case strings.Contains(id, "wobbler") || strings.Contains(id, "crank") || strings.Contains(id, "minnow") || strings.Contains(id, "balsa") || strings.Contains(id, "dodger") || strings.Contains(id, "terminator") || strings.Contains(id, "funky"):
		return 704 // Wobbler
	case strings.Contains(id, "spoon") || strings.Contains(id, "veikko") || strings.Contains(id, "soturi") || strings.Contains(id, "kuori") || strings.Contains(id, "hunter") || strings.Contains(id, "hypnotic") || strings.Contains(id, "syclops") || strings.Contains(id, "oscillat"):
		return 716 // Spoon / Blinker
	default:
		return 703 // Spinner / Spinnerbait
	}
}

func (s *Server) skillNodeForActiveRig(ctx context.Context, rigType int64, gears ...string) int64 {
	if node, ok := rigTypeToSkillNode[rigType]; ok {
		return node
	}
	if rigType == 5 { // rig_Lure: infer spinner / spoon / wobbler / topwater from mounted lure
		if s != nil && s.DB != nil && len(gears) > 0 && gears[0] != "" {
			for _, comp := range s.storedRigComponents(ctx, gears[0]) {
				if comp.Category == catLure && comp.GUID != "" {
					var itemID string
					if err := s.DB.SQL.QueryRowContext(ctx, `SELECT item_id FROM item WHERE guid=?`, comp.GUID).Scan(&itemID); err == nil && itemID != "" {
						return lureSkillNodeForItemID(itemID)
					}
				}
			}
		}
		return 703
	}
	return 0
}

// populateRigSkillPoints fills RigSkillLearned (player's own invested points only),
// RigGearNodeBonus (rod/reel +N rig bonuses), and CatGearMasteryBonus (rod/reel +N% category mastery).
func (s *Server) populateRigSkillPoints(ctx context.Context, catID, rigType int64, b *fishingSkillBonus, effects effectiveFishingEffects, gears ...string) {
	if s == nil || s.DB == nil || b == nil {
		return
	}
	b.CatGearMasteryBonus = clampFloat(effects.GearMastery[catID], 0, 25)
	nodeID := s.skillNodeForActiveRig(ctx, rigType, gears...)
	if nodeID == 0 {
		return
	}
	ident, err := s.DB.LoadSkillIdentity(ctx)
	if err != nil {
		return
	}
	learned := ident.Project(effects.Learned)
	gearNodes := ident.Project(effects.GearNodes)

	ownPts := learned[nodeID]
	if ownPts < 0 {
		ownPts = 0
	}
	if ownPts > 3 {
		ownPts = 3
	}
	gearPts := gearNodes[nodeID]
	if gearPts < 0 {
		gearPts = 0
	}
	if gearPts > 5 {
		gearPts = 5
	}
	b.RigSkillLearned = ownPts
	b.RigGearNodeBonus = gearPts
}

// applyRigSkillAndSpecHuntModifiers applies:
//  1. Active-rig learned skill points (+0.50% Trophy, +0.10% Super-Trophy, -2.5% G1->G2 per point).
//  2. Rod/reel gear bonuses (+0.01% Trophy per +1 rig bonus or +1% cat mastery; ZERO Super-Trophy!).
//  3. Subtle big-carp presentation shift for specialized carp rigs (Chod, Hinged Stiff, Snowman, Pop-Up, Zig).
//
// Runs BEFORE applySpotZoneHuntModifiers so off-spot cold zones still stay at 0% Trophy / 0% Super-Trophy.
func (s *Server) applyRigSkillAndSpecHuntModifiers(key string, c fishRollContext, w1, w2, w3, w4 *float64, force bool) {
	if force || w1 == nil || w2 == nil || w3 == nil || w4 == nil {
		return
	}
	if s != nil && s.tunableF("rig_skill_trophy_bonus_enabled", 1) == 0 {
		return
	}

	// 0. AP16-8: Category mastery progression (10..115%, active even in Daily mode).
	effMastery := clampFloat(c.skill.EffMasteryPct, 0, 120)
	ownMastery := clampFloat(c.skill.OwnMasteryPct, 0, 100)
	if effMastery > 0 {
		if *w1 > 0 {
			shift := *w1 * (0.0008 * effMastery)
			*w1 -= shift
			*w2 += shift
		}
		*w3 *= 1.0 + 0.0025*effMastery
	}
	if ownMastery > 0 {
		*w4 *= 1.0 + 0.0015*ownMastery
	}

	// 1. Player's own invested skill points in the active rig (0..3).
	// Compute exact percentage-point additions relative to total weight (w1+w2+w3+w4)
	// so +0.50 pp Trophy and +0.02 pp Super-Trophy hold regardless of base weight.
	ownPts := c.skill.RigSkillLearned
	if ownPts > 3 {
		ownPts = 3
	}
	if ownPts > 0 {
		fp := float64(ownPts)
		total := *w1 + *w2 + *w3 + *w4
		if *w1 > 0 {
			shift := *w1 * (rigSkillSizeShiftPerLearnedPt * fp)
			*w1 -= shift
			*w2 += shift
		}
		trophyAdd := rigSkillTrophyPerLearnedPt * fp
		superAdd := rigSkillSuperTrophyPerLearnedPt * fp
		if total > 0 {
			trophyAdd = total * (rigSkillTrophyPerLearnedPt / 100.0 * fp)
			superAdd = total * (rigSkillSuperTrophyPerLearnedPt / 100.0 * fp)
			deduct := math.Min(*w1, trophyAdd+superAdd)
			*w1 -= deduct
		}
		*w3 += trophyAdd
		*w4 += superAdd
	}

	// 2. Rod/Reel rig bonuses (+1..+3 -> total 4..6): +0.25 pp Trophy & -1.5% G1->G2 per +1 bonus; NEVER Super-Trophy!
	gearRigPts := c.skill.RigGearNodeBonus
	if gearRigPts > 3 {
		gearRigPts = 3
	}
	if gearRigPts > 0 {
		fg := float64(gearRigPts)
		total := *w1 + *w2 + *w3 + *w4
		if *w1 > 0 {
			shift := *w1 * (rigGearSizeShiftPerBonusUnit * fg)
			*w1 -= shift
			*w2 += shift
		}
		trophyAdd := rigGearTrophyPerBonusUnit * fg
		if total > 0 {
			trophyAdd = total * (rigGearTrophyPerBonusUnit / 100.0 * fg)
			deduct := math.Min(*w1, trophyAdd)
			*w1 -= deduct
		}
		*w3 += trophyAdd
	}

	// 3. Specialized carp rigs give a small big-fish presentation shift for carp/amur species.
	if carpRigTargetSpecies[key] {
		switch c.rigType {
		case rigTypeBottomChod, rigTypeBottomHingedStiff, rigTypeBottomSnowman, rigTypeBottomPopup, rigTypeBottomFixedZigRig:
			if *w1 > 0 {
				shift := *w1 * 0.04
				*w1 -= shift
				*w2 += shift
			}
		}
	}
}

// --- Real Rig Mechanics (Zig-Rig, Maggot-Rig, Chod, Hinged Stiff, Pop-Up, Snowman, Method, Loop, Inline) ---

var carpRigTargetSpecies = map[string]bool{
	"carp": true, "m_carp": true, "l_carp": true, "r_carp": true, "n_carp": true,
	"common_carp": true, "g_carp": true, "b_carp": true, "bh_carp": true, "s_carp": true,
	"karasekarp": true, "buffalo": true, "bl_buffalo": true,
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

var zigRigBottomRejectSpecies = map[string]bool{
	"ruffe": true, "ruffe_n": true, "gudgeon": true, "syb_gudgeon": true,
	"freshwater_mussel": true, "dreissena": true, "crawfish": true,
	"burbot": true, "eel": true, "vjun": true, "barb_toni": true, "a.sleeper": true,
	"w_catfish": true, "w_catfish_a": true, "a_catfish": true, "ch_catfish": true, "fhcatfish": true,
	"sterlet": true, "syb_sterlet": true, "r_sturgeon": true, "st_sturgeon": true,
	"p_sturgeon": true, "zs_sturgeon": true, "l_sturgeon": true, "osetr_balt": true, "osetr_ship": true,
	"beluga": true, "ch_beluga": true, "kaluga": true,
}

var maggotRigTargetSpecies = map[string]bool{
	"tench": true, "g_tench": true, "kw_tench": true,
	"bream": true, "e_bream": true, "s.bream": true, "v_bream": true,
	"c_barbel": true, "sh_barbel": true, "alb_barbel": true,
	"crucian": true, "c.carp": true, "c.roach": true, "syb_roach": true, "s.orfe": true, "e.chub": true,
	"carp": true, "m_carp": true, "l_carp": true, "r_carp": true, "n_carp": true, "common_carp": true, "karasekarp": true,
}

var inlineFinesseSpecies = map[string]bool{
	"bream": true, "e_bream": true, "tench": true, "g_tench": true,
	"c_barbel": true, "sh_barbel": true, "c_nase": true, "v_bream": true,
	"crucian": true, "c.carp": true, "s.bream": true,
}

// mountedLeaderLengthCM reads the physical leader length (in cm) from the rod's
// mounted leader component (catLead=13) so Fixed Zig-Rig computes real bottom-up
// bait height above the lakebed.
func (s *Server) mountedLeaderLengthCM(ctx context.Context, comps map[int64]rigComp) float64 {
	if s == nil || s.DB == nil || comps == nil {
		return 0
	}
	for _, key := range rigCompKeysOfCategory(comps, catLead) {
		guid := comps[key].GUID
		if guid == "" {
			continue
		}
		row, err := s.DB.GetItemByGUID(ctx, guid)
		if err != nil || row == nil {
			continue
		}
		def, err := s.itemDefForRow(ctx, row)
		if err != nil || def == nil {
			continue
		}
		if lenCM := itemDefF32(def, gearAttrLength); lenCM > 0 {
			return lenCM
		}
	}
	return 0
}

// zigRigWaterLayer returns the suspended mid-water / upper-column layer for Fixed Zig-Rig (34).
// Depth is measured downward from the water surface (0 = surface, 1 = bottom).
// Because a Zig-Rig sinker sits on the bottom and the floating foam/pop-up rises up by the
// mounted leader length, baitDepthFromSurface = waterDepth - leaderLength.
func zigRigWaterLayer(c fishRollContext) float64 {
	waterM := 0.0
	if c.spotEnv.Known && c.spotEnv.DepthM > 0.3 {
		waterM = c.spotEnv.DepthM
	} else if d := c.floatWaterDepthM(); d > 0.3 {
		waterM = d
	}
	if c.zigLeaderCM > 0 && waterM > 0.3 {
		leaderM := c.zigLeaderCM / 100.0
		baitFromSurfaceM := waterM - leaderM
		if baitFromSurfaceM < 0.15 {
			baitFromSurfaceM = 0.15
		}
		layer := clampFloat(baitFromSurfaceM/waterM, 0.08, 0.88)
		return effectiveZigLayer(c, normalizeWaterLayer(layer))
	}
	if c.depthCM > 0 && waterM > 0.5 {
		layer := clampFloat(float64(c.depthCM)/100.0/waterM, 0.15, 0.62)
		return effectiveZigLayer(c, normalizeWaterLayer(layer))
	}
	// Default suspended mid-water / upper-column presentation (38% down from surface).
	return effectiveZigLayer(c, 0.38)
}

// rigSpecializationEnvWeight applies realistic species/substrate/current preferences
// for specialized bottom & carp rigs so each rig feels distinct like original RF4.
func rigSpecializationEnvWeight(key string, c fishRollContext) float64 {
	base := 1.0
	switch c.rigType {
	case rigTypeBottomFixedZigRig:
		if carpRigTargetSpecies[key] {
			base = 1.30
		} else if zigRigBottomRejectSpecies[key] {
			base = 0.08
		} else {
			base = 0.90
		}

	case rigTypeBottomMaggot:
		if maggotRigTargetSpecies[key] {
			base = 1.22
		}

	case rigTypeBottomChod, rigTypeBottomHingedStiff:
		w := 1.0
		if c.spotEnv.Known {
			sub := strings.ToLower(strings.TrimSpace(c.spotEnv.Substrate))
			if sub == "mud" || sub == "weed" || sub == "silt" || sub == "clay" {
				w *= 1.18
			}
		}
		if carpRigTargetSpecies[key] {
			w *= 1.10
		}
		base = w

	case rigTypeBottomPopup, rigTypeBottomSnowman, rigTypeBottomHair, rigTypeFloatCarpHair, rigTypeFloatCarpPopUp:
		if carpRigTargetSpecies[key] || key == "c_barbel" || key == "sh_barbel" || key == "alb_barbel" {
			base = 1.12
		}

	case rigTypeBottomLoop, rigTypeBottomPaternoster:
		if c.spotEnv.Known && c.spotEnv.Current >= 0.25 {
			base = 1.08
		}

	case rigTypeBottomInline:
		if inlineFinesseSpecies[key] {
			base = 1.07
		}
	}
	return base * leaderRigPresentationFactor(key, c)
}

// rigPaceMultiplier gives realistic bite-frequency differences for Method & Maggot rigs.
func rigPaceMultiplier(rigType int64) float64 {
	switch rigType {
	case rigTypeBottomMaggot:
		return 1.14
	case rigTypeBottomMethod, rigTypeBottomMethodPopUp:
		return 1.12
	default:
		return 1.0
	}
}
