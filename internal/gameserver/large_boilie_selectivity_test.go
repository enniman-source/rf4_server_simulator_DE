package gameserver

import (
	"math"
	"testing"
)

func TestLargeBoilieSelectivityShiftsUnderChatIntoQualifiedWithoutInflatingTrophies(t *testing.T) {
	// 18mm boilie keeps 40% of w1 and shifts 60% into w2; w3/w4 stay untouched.
	w1, w2, w3, w4 := 35.0, 64.0, 0.8, 0.2
	applyLargeBoilieSelectivity(&w1, &w2, 18)
	if math.Abs(w1-14.0) > 1e-9 || math.Abs(w2-85.0) > 1e-9 || w3 != 0.8 || w4 != 0.2 {
		t.Fatalf("18mm weights = (%.2f, %.2f, %.2f, %.2f), want (14, 85, 0.8, 0.2)", w1, w2, w3, w4)
	}

	// 24mm+ boilie keeps 12% of w1 and shifts 88% into w2.
	w1, w2 = 35.0, 64.0
	applyLargeBoilieSelectivity(&w1, &w2, 25)
	if math.Abs(w1-4.2) > 1e-9 || math.Abs(w2-94.8) > 1e-9 {
		t.Fatalf("25mm weights = (%.2f, %.2f), want (4.2, 94.8)", w1, w2)
	}

	// Below 18mm does not modify weights.
	w1, w2 = 35.0, 64.0
	applyLargeBoilieSelectivity(&w1, &w2, 14)
	if w1 != 35.0 || w2 != 64.0 {
		t.Fatalf("14mm should not change weights: (%.2f, %.2f)", w1, w2)
	}
}

func TestMaxMountedBoilieSizeMMFromStaticCatalog(t *testing.T) {
	s, _ := newStaticRigTestServer(t)
	ctx := t.Context()

	got24 := s.maxMountedBoilieSizeMM(ctx, fishRollContext{baits: []string{"boils_mm_bc_pu24", "crn_op_bccp"}, cache: newFishingRollCache()})
	if got24 < 24 {
		t.Fatalf("boils_mm_bc_pu24 + corn maxBoilieMM = %.1f, want >= 24", got24)
	}
	got18 := s.maxMountedBoilieSizeMM(ctx, fishRollContext{baits: []string{"boils_hvz_tf18"}, cache: newFishingRollCache()})
	if got18 < 18 || got18 >= 20 {
		t.Fatalf("boils_hvz_tf18 maxBoilieMM = %.1f, want ~18", got18)
	}
	gotWorm := s.maxMountedBoilieSizeMM(ctx, fishRollContext{baits: []string{"worm_01"}, cache: newFishingRollCache()})
	if gotWorm != 0 {
		t.Fatalf("worm_01 maxBoilieMM = %.1f, want 0", gotWorm)
	}
}
