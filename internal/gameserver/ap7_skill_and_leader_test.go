package gameserver

import (
	"fmt"
	"math"
	"path/filepath"
	"testing"
)

func TestAP7SkillBonusesInStandardGradeRatioMode(t *testing.T) {
	srv := huntWeightsTestServer(map[string]float64{"grade_ratio_enabled": 1})
	lines := cachedGradeLines{
		val:    ptrInt64(1000),
		trophy: ptrInt64(5000),
		blue:   ptrInt64(8000),
	}

	// 1. Baseline: 0/3 skill points in Schlaufenmontage (rigType 15)
	ctx0 := fishRollContext{
		rigType: rigTypeBottomLoop,
		skill:   fishingSkillBonus{RigSkillLearned: 0},
	}
	m0, ok0 := srv.gradeRatioModelWithContext("bream", lines, 1.0, 1.0, 0, ctx0)
	if !ok0 || len(m0.weights) != 4 {
		t.Fatalf("expected 4 grade bands for 0/3 skill, got ok=%v len=%d", ok0, len(m0.weights))
	}

	// 2. 3/3 skill points in Schlaufenmontage (rigType 15):
	//    +1.50 pp Trophy, +0.03 pp Super-Trophy, -7.5% G1 -> G2 shift.
	ctx3 := fishRollContext{
		rigType: rigTypeBottomLoop,
		skill: fishingSkillBonus{
			RigSkillLearned: 3,
		},
	}
	m3, ok3 := srv.gradeRatioModelWithContext("bream", lines, 1.0, 1.0, 0, ctx3)
	if !ok3 || len(m3.weights) != 4 {
		t.Fatalf("expected 4 grade bands for 3/3 skill, got ok=%v len=%d", ok3, len(m3.weights))
	}

	p0 := func(idx int) float64 { return m0.weights[idx] / m0.total * 100.0 }
	p3 := func(idx int) float64 { return m3.weights[idx] / m3.total * 100.0 }

	// G1 (under-chat) must decrease with 3/3 skill points; Trophy (G3) must increase by ~1.50 pp; SuperTrophy (G4) by ~0.03 pp.
	if !(p3(0) < p0(0)) {
		t.Fatalf("expected G1 share to drop with 3/3 skill: 0/3=%.4f%%, 3/3=%.4f%%", p0(0), p3(0))
	}
	if d3 := p3(2) - p0(2); math.Abs(d3-1.50) > 0.25 {
		t.Fatalf("expected Trophy share delta ~+1.50 pp in grade_ratio_enabled=1, got %+.4f pp (0/3=%.4f%%, 3/3=%.4f%%)", d3, p0(2), p3(2))
	}
	if d4 := p3(3) - p0(3); math.Abs(d4-0.06) > 0.02 {
		t.Fatalf("expected Super-Trophy share delta ~+0.06 pp in grade_ratio_enabled=1, got %+.4f pp (0/3=%.4f%%, 3/3=%.4f%%)", d4, p0(3), p3(3))
	}

	// 3. Reproducible Monte-Carlo sampling check (2000 rolls each) in grade_ratio_enabled=1
	nSamples := 2000
	trophies0, trophies3 := 0, 0
	var sum0, sum3 int64
	for i := 0; i < nSamples; i++ {
		w0, ok := srv.sampleWeightByGradeRatioWithContext("bream", lines, 1.0, 1.0, 0, ctx0)
		if !ok || w0 <= 0 {
			t.Fatalf("sample 0/3 failed at %d", i)
		}
		sum0 += w0
		if w0 >= 5000 {
			trophies0++
		}
		w3, ok := srv.sampleWeightByGradeRatioWithContext("bream", lines, 1.0, 1.0, 0, ctx3)
		if !ok || w3 <= 0 {
			t.Fatalf("sample 3/3 failed at %d", i)
		}
		sum3 += w3
		if w3 >= 5000 {
			trophies3++
		}
	}
	t.Logf("AP7 grade_ratio_enabled=1 Schlaufenmontage (n=%d): 0/3 avg=%dg trophies=%d | 3/3 avg=%dg trophies=%d",
		nSamples, sum0/int64(nSamples), trophies0, sum3/int64(nSamples), trophies3)
	if sum3 <= sum0 {
		t.Errorf("expected 3/3 skill points to yield higher average weight than 0/3 (%d <= %d)", sum3/int64(nSamples), sum0/int64(nSamples))
	}
}

func TestAP7AllRigsWithAllLeaderMaterials(t *testing.T) {
	rigs := []struct {
		id   int64
		name string
		key  string
		bait string
	}{
		{1, "Pose (Einfach)", "c.roach", "worm_01"},
		{2, "Bolognese", "e.chub", "worm_01"},
		{3, "Laufpose", "tench", "worm_01"},
		{4, "Köderfisch-Pose", "n.pike", "livefish"},
		{21, "Waggler", "bream", "worm_01"},
		{30, "Pose Karpfen-Haar", "carp", "boil_18"},
		{31, "Pose Karpfen-PopUp", "carp", "popup_16"},
		{12, "Einfache Grundmontage", "bream", "worm_01"},
		{13, "Paternoster", "bream", "worm_01"},
		{14, "Inline", "bream", "worm_01"},
		{15, "Schlaufenmontage", "bream", "worm_01"},
		{16, "Method-Feeder", "carp", "boil_14"},
		{24, "Haarmontage", "carp", "boil_18"},
		{25, "Snowman", "carp", "popup_16"},
		{26, "Pop-Up", "carp", "popup_16"},
		{27, "Hinged Stiff", "carp", "popup_16"},
		{28, "Chod Rig", "carp", "popup_16"},
		{29, "Maggot-Rig", "tench", "maggot"},
		{32, "Method Pop-Up", "carp", "popup_16"},
		{34, "Fixed Zig-Rig", "carp", "zig_foam"},
		{5, "Spinn-Montage", "perch", "spinner"},
		{6, "Jig-Montage", "e.pikeperch", "soft_shad"},
		{7, "Texas Rig", "perch", "soft_worm"},
		{8, "Drop-Shot", "perch", "soft_worm"},
		{9, "Carolina Rig", "perch", "soft_worm"},
		{10, "Three-Way Rig", "e.pikeperch", "soft_shad"},
		{11, "Wacky Rig", "e.chub", "wacky_worm"},
		{19, "Sbirolino (Hardbait)", "riv_brown_trout", "spinner"},
		{20, "Sbirolino (Softbait)", "riv_brown_trout", "soft_worm"},
		{22, "Jerkbait", "n.pike", "jerkbait"},
		{50, "Marine Pilker", "atl_cod", "pilkerlures_2691"},
		{55, "Marine Doppel-Rig", "halibut_w", "monojig_2453"},
		{57, "Marine Paternoster 3x", "red_fish", "fb_lugworm"},
	}

	materials := []struct {
		id   int64
		name string
		dia  float64
	}{
		{1, "Nylon/Monofil", 0.18},
		{2, "Fluorocarbon", 0.22},
		{3, "Geflecht (Braid)", 0.20},
		{4, "Stahl/Ummantelt", 0.45},
	}

	var csvRows [][]string
	for _, rg := range rigs {
		for _, mat := range materials {
			dia := mat.dia
			if rg.id >= 50 && mat.id != 3 {
				dia = 0.55
			}
			c := fishRollContext{
				rigType:     rg.id,
				baits:       []string{rg.bait},
				zigLeaderCM: 150,
				spotEnv:     fishSpotEnvironment{Known: true, DepthM: 3.0, Substrate: "mud"},
				leader: leaderRigSpec{
					known:       true,
					material:    mat.id,
					lengthCM:    25,
					diameterMM:  dia,
					hookWeightG: 0.6,
				},
			}
			factor := leaderRigPresentationFactor(rg.key, c)
			if factor <= 0 {
				t.Fatalf("rig %d (%s) material %s produced invalid factor %v", rg.id, rg.name, mat.name, factor)
			}
			zigLayerStr := "-"
			if rg.id == 34 {
				zigLayerStr = fmt.Sprintf("%.2f", zigRigWaterLayer(c))
			}
			csvRows = append(csvRows, []string{
				fmt.Sprintf("%d", rg.id), rg.name, rg.key, mat.name,
				fmt.Sprintf("%.2f", dia), fmt.Sprintf("%.2f", factor), zigLayerStr,
			})
		}
	}

	outPath := filepath.Join("..", "..", "reports", "ap7", "ap7_leader_all_rigs_matrix.csv")
	if err := writeAP6BOMCSV(outPath, []string{
		"Rig_ID", "Montage", "Test_Zielfisch", "Vorfachmaterial", "Durchmesser_mm", "Präsentations_Faktor", "Zig_Wassertiefe_Schicht",
	}, csvRows); err != nil {
		t.Fatalf("write ap7_leader_all_rigs_matrix.csv: %v", err)
	}
	t.Logf("AP7 verified %d rig x material combinations -> %s", len(csvRows), outPath)
}
