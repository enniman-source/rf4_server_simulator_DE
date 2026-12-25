package gameserver

import (
	"math"
	"testing"
	"time"
)

func TestWildGrassBoiliesAndTigernuts(t *testing.T) {
	now := time.Unix(1_798_097_500, 0)
	grass := ruleBait{id: "boils_sb_fg22", name: "野草 22", category: 27, baitType: 8, sizeMM: 22}
	if m := baitPrefRotationFactor("梅德韦杰湖", "g_carp", grass, now); math.Abs(m-1.65) > 1e-9 {
		t.Fatalf("grass carp on wild grass boilie = %v, want 1.65", m)
	}
	if m := baitPrefRotationFactor("梅德韦杰湖", "carp", grass, now); math.Abs(m-0.15) > 1e-9 {
		t.Fatalf("common mirror/scale carp on wild grass boilie = %v, want 0.15", m)
	}

	tiger := ruleBait{id: "hvz_t_nuts", name: "老虎坚果", category: 27, baitType: 11}
	if m := baitPrefRotationFactor("琥珀湖", "carp_ghost", tiger, now); math.Abs(m-1.55) > 1e-9 {
		t.Fatalf("ghost carp on tigernut = %v, want 1.55", m)
	}
	if m := baitPrefRotationFactor("琥珀湖", "carp", tiger, now); math.Abs(m-0.60) > 1e-9 {
		t.Fatalf("generic carp on tigernut = %v, want 0.60", m)
	}
}

func TestBoilieFlavorRotationPerLake(t *testing.T) {
	t0 := time.Unix(1_798_097_500, 0)
	baits := []ruleBait{
		{id: "b_fish", name: "鲑鱼 20", category: 27, baitType: 8},
		{id: "b_berry", name: "草莓 20", category: 27, baitType: 8},
		{id: "b_trop", name: "香蕉 20", category: 27, baitType: 8},
		{id: "b_sweet", name: "椰子奶油 20", category: 27, baitType: 8},
		{id: "b_spice", name: "大蒜辣椒 20", category: 27, baitType: 8},
	}
	hot, mid, weak := 0, 0, 0
	for _, b := range baits {
		m := baitPrefRotationFactor("梅德韦杰湖", "carp", b, t0)
		switch {
		case math.Abs(m-1.45) < 1e-9:
			hot++
		case math.Abs(m-0.85) < 1e-9:
			mid++
		case math.Abs(m-0.25) < 1e-9:
			weak++
		default:
			t.Fatalf("unexpected multiplier %v for %s", m, b.name)
		}
	}
	if hot != 2 || mid != 1 || weak != 2 {
		t.Fatalf("expected 2 hot / 1 mid / 2 weak flavor families, got %d/%d/%d", hot, mid, weak)
	}

	// Verify flavor preference rotates across 48h windows.
	seen := map[float64]bool{}
	for step := 0; step < 8; step++ {
		ts := t0.Add(time.Duration(step*48) * time.Hour)
		seen[baitPrefRotationFactor("梅德韦杰湖", "carp", baits[0], ts)] = true
	}
	if len(seen) < 2 {
		t.Fatalf("expected boilie flavor to rotate over 48h cycles, saw %v", seen)
	}
}

func TestLureStarQualityAndRotationAndMarineSkip(t *testing.T) {
	now := time.Unix(1_798_097_500, 0)
	lowStar := ruleBait{id: "spiker_1", name: "Spiker 1", category: 17, quality: 20}
	highStar := ruleBait{id: "spiker_1", name: "Spiker 1", category: 17, quality: 100}
	mLow := baitPrefRotationFactor("白河", "a_grayling", lowStar, now)
	mHigh := baitPrefRotationFactor("白河", "a_grayling", highStar, now)
	if mHigh <= mLow {
		t.Fatalf("5-star lure (%v) must score higher than 1-star lure (%v)", mHigh, mLow)
	}
	if ratio := mHigh / mLow; math.Abs(ratio-(1.15/0.82)) > 1e-6 {
		t.Fatalf("5-star / 1-star ratio = %v, want %v", ratio, 1.15/0.82)
	}

	// North Sea & synthetic test maps remain untouched (1.0).
	if m := baitPrefRotationFactor("挪威海", "a_grayling", highStar, now); m != 1.0 {
		t.Fatalf("North Sea must stay 1.0, got %v", m)
	}
	if m := baitPrefRotationFactor("rules-test", "c.roach", highStar, now); m != 1.0 {
		t.Fatalf("synthetic rules-test must stay 1.0, got %v", m)
	}
}

func TestStrictDaytimeNocturnalBlock(t *testing.T) {
	if m := activityMultiplier("eel", 13); m > 0.02 {
		t.Fatalf("eel at 13:00 must be <= 0.02, got %v", m)
	}
	if m := activityMultiplier("eel", 23); m <= 1.0 {
		t.Fatalf("eel at 23:00 must be > 1.0, got %v", m)
	}
	// Verify daytime hard gate on freshwater maps blocks eel completely at 13:00 in-game.
	dayTS := time.Unix(worldDayEpochUnix+13*150, 0) // 13:00 in-game (1 in-game hour = 150 real sec)
	if !isDaytimeBlockedNocturnal("eel", dayTS) {
		t.Fatalf("expected eel daytime hard block at 13:00 in-game")
	}
	if m := activityMultiplier("ruffe_n", 13); m > 0.05 {
		t.Fatalf("Donets ruffe at 13:00 must be <= 0.05, got %v", m)
	}
	if m := activityMultiplier("ruffe_n", 23); m <= 1.0 {
		t.Fatalf("Donets ruffe at 23:00 must be > 1.0, got %v", m)
	}
}
