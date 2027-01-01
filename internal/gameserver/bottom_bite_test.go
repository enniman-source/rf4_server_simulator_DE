package gameserver

import (
	"math"
	"testing"
)

func TestBottomRigBiteDecisivenessBoosts105WithoutTouchingFloatOrFight(t *testing.T) {
	s, _ := newStaticRigTestServer(t)

	share105 := func(species string, rigType int64) (float64, float64) {
		f := &RolledFish{FishGUID: newFishGUID(), Species: species, WeightG: 120, Grade: 2}
		obj := rigRequestTree(t, s.buildFish27(f, "", "", rigType)).ArgItem(0)
		var wNib, w105, wFight float64
		for _, row := range obj.Field(21).Val.Items {
			id := row.Fields[0].U32()
			prio := row.Fields[15].U32()
			w := f32At(row, 1)
			if prio == 0 {
				switch id {
				case 101, 102, 103, 104:
					wNib += w
				case 105:
					w105 += w
				}
			}
			if id >= 300 {
				wFight += w
			}
		}
		if wNib+w105 <= 0 {
			return 0, wFight
		}
		return w105 / (wNib + w105), wFight
	}

	for _, sp := range []string{"ruffe_n", "c.roach", "gudgeon", "crucian", "wa_bream"} {
		floatShare, floatFight := share105(sp, 1)
		bottomSimpleShare, bottomFight := share105(sp, 12)
		bottomLoopShare, _ := share105(sp, 15)
		if floatShare >= 0.25 {
			t.Fatalf("%s float rig 105 share unexpectedly high: %.3f", sp, floatShare)
		}
		if math.Abs(bottomSimpleShare-0.45) > 0.01 {
			t.Fatalf("%s simple bottom rig 105 share = %.3f, want ~0.45", sp, bottomSimpleShare)
		}
		if math.Abs(bottomLoopShare-0.78) > 0.01 {
			t.Fatalf("%s loop bottom rig 105 share = %.3f, want ~0.78", sp, bottomLoopShare)
		}
		if math.Abs(floatFight-bottomFight) > 1e-4 {
			t.Fatalf("%s fight row weights changed between float (%.4f) and bottom (%.4f)", sp, floatFight, bottomFight)
		}
	}

	// Setting bottom_bite_commit_share=0 disables the boost cleanly.
	setBaitRuleTunable(t, s, "bottom_bite_commit_share", "0")
	disabledBottom, _ := share105("ruffe_n", 12)
	floatOrig, _ := share105("ruffe_n", 1)
	if math.Abs(disabledBottom-floatOrig) > 1e-4 {
		t.Fatalf("bottom_bite_commit_share=0 should match float share: got %.4f want %.4f", disabledBottom, floatOrig)
	}
}

func TestHuntBandBoundsGrade1AvoidsMicroFish(t *testing.T) {
	// Donets Ruffe (qualified=40g): Grade 1 should start at >=15g, mode ~27g, never 10g.
	lo, hi, mode, ok := huntBandBounds(40, 250, 350, 1)
	if !ok || lo < 15 || hi != 39 || mode < 25 {
		t.Fatalf("ruffe_n G1 bounds = [%.1f, %.1f] mode=%.1f ok=%v", lo, hi, mode, ok)
	}
	// Gudgeon (qualified=35g): Grade 1 should start at >=13g, mode ~24g, never 9g.
	lo, hi, mode, ok = huntBandBounds(35, 110, 150, 1)
	if !ok || lo < 13 || hi != 34 || mode < 22 {
		t.Fatalf("gudgeon G1 bounds = [%.1f, %.1f] mode=%.1f ok=%v", lo, hi, mode, ok)
	}
}

func TestSpitBaitLossRateDefaultsTo33Percent(t *testing.T) {
	s, _ := newStaticRigTestServer(t)
	lost := 0
	const n = 3000
	for i := 0; i < n; i++ {
		if s.shouldConsumeBaitOnSpit(newFishGUID()) {
			lost++
		}
	}
	ratio := float64(lost) / float64(n)
	if ratio < 0.29 || ratio > 0.37 {
		t.Fatalf("spit bait loss ratio = %.3f (%d/%d), want ~0.33", ratio, lost, n)
	}
	setBaitRuleTunable(t, s, "spit_bait_loss_rate", "0")
	if s.shouldConsumeBaitOnSpit("fixed-guid-1") {
		t.Fatal("spit_bait_loss_rate=0 should never consume bait")
	}
	setBaitRuleTunable(t, s, "spit_bait_loss_rate", "1")
	if !s.shouldConsumeBaitOnSpit("fixed-guid-1") {
		t.Fatal("spit_bait_loss_rate=1 should always consume bait")
	}
}
