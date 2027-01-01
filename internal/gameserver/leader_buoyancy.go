package gameserver

import (
	"context"
	"strings"

	"rf4server/internal/store"
)

// leaderRigSpec captures the mounted leader, hook weight, and terminal weight
// for rig-specific presentation & buoyancy modeling.
//
// Material enum (matching item_def gearAttrMaterial / castLineMaterialFactor):
//   1 = Nylon / Monofilament (positive buoyancy, ideal for Zig-Rig & Chod/Pop-Up)
//   2 = Fluorocarbon (sinks, low visibility, stiff)
//   3 = Braid (soft/flexible, non-buoyant/neutral-sinking, high visibility)
//   4 = Steel / Coated / Stiff
type leaderRigSpec struct {
	known           bool
	material        int64
	lengthCM        float64
	diameterMM      float64
	hookWeightG     float64
	terminalWeightG float64
}

// mountedLeaderSpec extracts leader material/length/diameter, hook weight, and
// sinker/feeder weight from the active rig components.
func (s *Server) mountedLeaderSpec(ctx context.Context, comps map[int64]rigComp) leaderRigSpec {
	var spec leaderRigSpec
	if s == nil || s.DB == nil || comps == nil {
		return spec
	}
	loadDef := func(guid string) *store.ItemDef {
		if guid == "" {
			return nil
		}
		row, err := s.DB.GetItemByGUID(ctx, guid)
		if err != nil || row == nil {
			return nil
		}
		def, err := s.itemDefForRow(ctx, row)
		if err != nil {
			return nil
		}
		return def
	}

	for _, key := range rigCompKeysOfCategory(comps, catLead) {
		def := loadDef(comps[key].GUID)
		if def == nil {
			continue
		}
		spec.known = true
		if lenCM := itemDefF32(def, gearAttrLength); lenCM > 0 {
			spec.lengthCM = lenCM
		}
		if mat := int64(itemDefInt(def, gearAttrMaterial)); mat > 0 {
			spec.material = mat
		}
		if dia := itemDefF32(def, gearAttrDiameter); dia > 0 {
			spec.diameterMM = dia
		}
		if inner := itemDefNested(def, gearAttrLeaderIn); inner != nil {
			if spec.diameterMM == 0 {
				spec.diameterMM = nestedF32(inner, gearAttrDiameter)
			}
			if spec.material == 0 {
				spec.material = int64(nestedInt(inner, gearAttrMaterial))
			}
		}
		break
	}

	for _, key := range rigCompKeysOfCategory(comps, catHook) {
		def := loadDef(comps[key].GUID)
		if def == nil {
			continue
		}
		if w := itemDefF32(def, gearAttrWeight); w > 0 {
			spec.hookWeightG = w
		}
		break
	}

	for _, cat := range []int64{29, 31} {
		for _, key := range rigCompKeysOfCategory(comps, cat) {
			def := loadDef(comps[key].GUID)
			if def == nil {
				continue
			}
			if w := itemDefF32(def, gearAttrWeight); w > 0 {
				spec.terminalWeightG += w
			}
		}
	}
	return spec
}

func isFloatingRigBait(baits []string) bool {
	for _, b := range baits {
		low := strings.ToLower(b)
		if strings.Contains(low, "popup") || strings.Contains(low, "pop_up") ||
			strings.Contains(low, "zig") || strings.Contains(low, "foam") ||
			strings.Contains(low, "corn") || strings.Contains(low, "art_corn") {
			return true
		}
	}
	return false
}

// effectiveZigLayer adjusts the Zig-Rig water layer for leader material buoyancy
// and hook weight. Nylon (1) keeps Zig foam suspended at full leader height;
// Fluorocarbon (2) and Braid (3) sag deeper because they lack positive buoyancy,
// and heavy hooks (hookWeightG >= 1.5g) pull the foam down further.
func effectiveZigLayer(c fishRollContext, baseLayer float64) float64 {
	if !c.leader.known {
		return baseLayer
	}
	layer := baseLayer
	switch c.leader.material {
	case 2: // Fluorocarbon sinks
		layer += 0.14
	case 3: // Braid does not provide nylon's positive buoyancy
		layer += 0.22
	case 4: // Heavy/coated/steel
		layer += 0.28
	}
	if c.leader.hookWeightG >= 1.5 {
		layer += 0.08
	}
	return normalizeWaterLayer(clampFloat(layer, 0.08, 0.92))
}

// leaderRigPresentationFactor models how leader material, length, diameter,
// hook weight, and bait buoyancy interact with each rig's presentation.
// This is a deterministic gameplay presentation model (not a 3D CFD solver).
func leaderRigPresentationFactor(key string, c fishRollContext) float64 {
	if !c.leader.known {
		return 1.0
	}
	w := 1.0
	sub := ""
	if c.spotEnv.Known {
		sub = strings.ToLower(strings.TrimSpace(c.spotEnv.Substrate))
	}
	isSoftBottom := sub == "mud" || sub == "weed" || sub == "silt" || sub == "clay"
	floating := isFloatingRigBait(c.baits)

	switch c.rigType {
	case rigTypeBottomFixedZigRig:
		switch c.leader.material {
		case 1: // Nylon/mono keeps Zig foam cleanly suspended
			w *= 1.05
		case 2: // Fluorocarbon sags slightly
			w *= 0.84
		case 3: // Braided leader collapses Zig suspension
			w *= 0.72
		case 4:
			w *= 0.65
		}
		if c.leader.hookWeightG >= 1.5 {
			w *= 0.85
		}

	case rigTypeBottomPopup, rigTypeBottomChod, rigTypeBottomHingedStiff, rigTypeFloatCarpPopUp, rigTypeBottomMethodPopUp:
		// Pop-Up, Chod, and Hinged Stiff rely on stiff mono/fluoro/coated rigs to stand above bottom debris.
		switch c.leader.material {
		case 1, 2, 4:
			if isSoftBottom {
				w *= 1.05
			}
		case 3: // Soft braid cannot hold Chod / Hinged Stiff / Pop-Up upright
			w *= 0.78
		}
		if floating && c.leader.hookWeightG >= 2.0 {
			w *= 0.86
		}
		if c.rigType == rigTypeBottomChod && c.leader.lengthCM > 0 && c.leader.lengthCM <= 15 {
			w *= 1.03
		}

	case rigTypeBottomHair, rigTypeBottomSnowman, rigTypeBottomMaggot, rigTypeFloatCarpHair:
		// Classic Hair Rig (bottom & float) works naturally with soft braid (3) as well as fluoro (2);
		// Maggot + floating corn / Snowman suffer only if hook is overly heavy.
		if c.leader.material == 2 {
			w *= 1.03
		}
		if (c.rigType == rigTypeBottomSnowman || c.rigType == rigTypeBottomMaggot) && floating && c.leader.hookWeightG >= 2.0 {
			w *= 0.88
		}
		if isSoftBottom && c.leader.lengthCM >= 30 {
			w *= 1.05
		}
		if c.rigType == rigTypeFloatCarpHair && c.leader.diameterMM >= 0.45 {
			w *= 0.90
		}

	case 12, rigTypeBottomPaternoster, rigTypeBottomInline, rigTypeBottomLoop, rigTypeBottomMethod:
		if c.leader.material == 2 {
			w *= 1.05
		}
		if c.rigType == rigTypeBottomMethod && c.leader.lengthCM > 0 && c.leader.lengthCM <= 15 {
			w *= 1.04
		} else if isSoftBottom && c.leader.lengthCM >= 35 {
			w *= 1.05
		}

	case 1, 2, 3, 4, 21: // Float rigs (Simple, Bolognese, Slider, LiveFish, Waggler)
		if (c.leader.material == 1 || c.leader.material == 2) && (c.leader.diameterMM == 0 || c.leader.diameterMM <= 0.18) {
			w *= 1.04
		} else if c.leader.material == 3 || c.leader.diameterMM >= 0.30 {
			w *= 0.88
		}

	case 5, 6, 7, 8, 9, 10, 11, 19, 20, 22, 35: // Spinning, Jig, Texas, DropShot, Carolina, ThreeWay, Wacky, Sbirolino, Jerkbait
		if c.leader.material == 2 { // Fluorocarbon low visibility
			w *= 1.04
		} else if c.leader.material == 4 && key != "n.pike" && key != "pike" {
			// Stiff steel leader reduces bite presentation on wary non-pike predators
			if c.rigType == 8 || c.rigType == 11 || c.rigType == 19 || c.rigType == 20 {
				w *= 0.88
			} else {
				w *= 0.94
			}
		}
		if (c.rigType == 8 || c.rigType == 11 || c.rigType == 19 || c.rigType == 20) && c.leader.diameterMM >= 0.45 {
			w *= 0.90
		}

	case 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60: // Marine rigs
		if c.leader.material == 2 || (c.leader.material == 1 && (c.leader.diameterMM == 0 || c.leader.diameterMM >= 0.40)) {
			w *= 1.04
		} else if c.leader.material == 3 && (c.rigType == 55 || c.rigType == 56 || c.rigType == 57 || c.rigType == 59) {
			// Soft braid tangles more easily on multi-hook/heavy marine bottom rigs
			w *= 0.90
		}
		if c.leader.diameterMM > 0 && c.leader.diameterMM < 0.30 {
			w *= 0.88
		}
	}

	// AP16-5: Wary coarse/salmonid species react more strongly to leader visibility.
	switch key {
	case "riv_brown_trout", "riv_rb_trout", "a_grayling", "zs_grayling", "os_grayling",
		"lenok_o", "lenok_t", "e.chub", "bream", "tench", "g_tench", "c.roach":
		if c.leader.material == 2 && (c.leader.diameterMM == 0 || c.leader.diameterMM <= 0.25) {
			w *= 1.06
		} else if c.leader.material == 3 || c.leader.material == 4 || c.leader.diameterMM >= 0.32 {
			w *= 0.82
		}
	}

	return clampFloat(w, 0.55, 1.18)
}
