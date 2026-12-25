package gameserver

import (
	"testing"

	"rf4server/internal/store"
)

// C1 判鱼链只认 c.depthCM（厘米 /100 转米）与图一真源 measuredWaterDepthM；
// spotEnv.DepthM 是哈希模拟值，不得作水层判据。
func TestFishPaintDepthSource(t *testing.T) {
	c := fishRollContext{depthCM: 500, measuredWaterDepthM: 2,
		spotEnv: fishSpotEnvironment{Known: true, DepthM: 200}}
	if d, ok := fishPaintDepthM(c); !ok || d != 5 {
		t.Fatalf("depthCM 应优先并 /100 转米: d=%v ok=%v", d, ok)
	}
	c.depthCM = 0
	if d, ok := fishPaintDepthM(c); !ok || d != 2 {
		t.Fatalf("应回落图一真源: d=%v ok=%v", d, ok)
	}
	c.measuredWaterDepthM = 0
	if d, ok := fishPaintDepthM(c); ok || d != 0 {
		t.Fatalf("两个真源都缺应返回 unknown: d=%v ok=%v", d, ok)
	}
}

// 带外鱼不能被哈希水深误放：spotEnv.DepthM=200 但真源 depthCM=5000（50m），
// 适配带 [1,10] 的 area 鱼必须返回 0。
func TestFishPaintWeightIgnoresHashDepth(t *testing.T) {
	p := store.FishPaint{
		Enabled: true, Mode: "area", Weight: 40,
		DepthBands: [][2]float64{{1, 10}},
	}
	c := fishRollContext{depthCM: 5000, spotEnv: fishSpotEnvironment{Known: true, DepthM: 2}}
	if w := fishPaintWeightFor(p, c); w != 0 {
		t.Fatalf("带外鱼被哈希水深放行: w=%v", w)
	}
	c.depthCM = 500
	if w := fishPaintWeightFor(p, c); w != 40 {
		t.Fatalf("带内鱼应放行: w=%v", w)
	}
}

// Regression test: spinning/lure rigs report 5-25 cm lure swim depth via c.depthCM
// (from client 14/7 LureDepthCM). fishPaintDepthM must use the spot's true water depth
// (maskWaterDepthM / measuredWaterDepthM) so shallow-running spinners/poppers never
// wipe out area-mode trout/salmon/taimen/bass whose habitat depth bands start at >= 0.5 m.
func TestFishPaintLureUsesWaterDepthNotSwimDepth(t *testing.T) {
	p := store.FishPaint{
		Enabled: true, Mode: "area", Weight: 30,
		DepthBands: [][2]float64{{0.5, 6.0}},
	}
	c := fishRollContext{
		rigType:         5, // Classic Spinning
		depthCM:         5, // 5 cm shallow spinner retrieve
		maskWaterDepthM: 2.0,
	}
	if d, ok := fishPaintDepthM(c); !ok || d != 2.0 {
		t.Fatalf("lure rig should use spot water depth 2.0m, got d=%v ok=%v", d, ok)
	}
	if w := fishPaintWeightFor(p, c); w != 30 {
		t.Fatalf("area brown trout in 2.0m river must stay active on 5cm spinner, got w=%v", w)
	}
	// Still blocked if the actual water depth is truly too shallow (0.3m < 0.5m).
	c.maskWaterDepthM = 0.3
	if w := fishPaintWeightFor(p, c); w != 0 {
		t.Fatalf("area brown trout in 0.3m water should remain filtered, got w=%v", w)
	}
}
