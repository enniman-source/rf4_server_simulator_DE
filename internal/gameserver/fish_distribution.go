package gameserver

import (
	"fmt"
	"math"
	"sync/atomic"
	"time"

	"rf4server/internal/store"
)

// 默认值保留旧服的重排边界及哈希结果。鱼群聚散和饵效抖动共享周期。
const distributionPeriodRealHours = 12

func (s *Server) distributionPeriodSeconds() int64 {
	if seconds, ok := store.FishDistributionPeriodSeconds(s.tunableS(store.FishDistributionPeriodKey, "")); ok {
		return seconds
	}
	return distributionPeriodRealHours * 3600
}

func distributionPeriod(now time.Time, seconds int64) int64 {
	if seconds <= 0 {
		seconds = distributionPeriodRealHours * 3600
	}
	return (now.Unix() - worldDayEpochUnix) / seconds
}

// 普通鱼常驻；稀有鱼的缺席概率按稀有度和权重份额计算。
const (
	distributionBaseZeroFloor      = 0.10
	distributionAlwaysPresentShare = 0.05
	// distributionRarityFloorStep 是稀有度对缺席判定线的抬升量：每高一级抬
	// 5 个百分点。鳗鱼这类稀有鱼在热门点位被蹲得渔获量很高、份额能进前五，
	// 如果只看份额就会变成「天天有」，与稀有度语义冲突，所以用稀有度把线抬回去。
	distributionRarityFloorStep = 0.05
	distributionZeroFloorCap    = 0.35
)

// fishRaritySnapshot 缓存 fish_key -> 物种稀有度（0 普通 / 1 稀有 / 2 超稀有），
// 供缺席判定使用。由 attachDB 在接入数据库时灌入，未加载时一律按普通鱼处理。
var fishRaritySnapshot atomic.Value // map[string]int64

func setFishRaritySnapshot(m map[string]int64) { fishRaritySnapshot.Store(m) }

func fishRarityOf(key string) int64 {
	if m, ok := fishRaritySnapshot.Load().(map[string]int64); ok {
		return m[key]
	}
	return 0
}

// 散布值低于判定线时本期缺席。高份额稀有鱼的判定线减半。
func distributionZeroFloor(share float64, rarity int64) float64 {
	if rarity <= 0 {
		return 0
	}
	floor := distributionRarityFloorStep * float64(rarity)
	if share >= distributionAlwaysPresentShare {
		floor /= 2
	}
	return math.Min(floor, distributionZeroFloorCap)
}

// 区域以饵落点的世界位置划分；缺落点时使用水域与钓点编号生成分布键。
func fishArea(loc string, c fishRollContext) string {
	if c.hasPos && !math.IsNaN(c.x) && !math.IsNaN(c.z) && !math.IsInf(c.x, 0) && !math.IsInf(c.z, 0) {
		return fmt.Sprintf("%s/%.0f/%.0f", loc, math.Floor(c.x/40), math.Floor(c.z/40))
	}
	return fmt.Sprintf("%s/%d", loc, c.spot)
}

// activityMultiplier 保留非活跃时段的少量杂口，未知鱼种使用中性昼夜权重。
// Strict nocturnal species (eel, Donets ruffe, crawfish, burbot) are suppressed
// during bright daytime hours (09:00-19:00) so players do not catch eels or
// Donets ruffe in broad daylight.
func activityMultiplier(species string, hour int64) float64 {
	daytime := hour >= 9 && hour < 19
	night := hour >= 20 || hour < 6
	dawnDusk := (hour >= 5 && hour < 9) || (hour >= 18 && hour < 22)

	switch species {
	// 1. Streng nachtaktiv
	case "eel":
		if daytime {
			return 0.01
		}
		if night {
			return 1.8
		}
		return 0.35
	case "ruffe_n":
		if daytime {
			return 0.02
		}
		if night {
			return 1.45
		}
		return 0.40
	case "crawfish":
		if daytime {
			return 0.08
		}
		if night {
			return 1.35
		}
		return 0.45
	case "burbot":
		if daytime {
			return 0.10
		}
		if night {
			return 1.55
		}
		return 0.50

	// 2. Nacht- & dämmerungsaktiv
	case "ruffe", "w_catfish", "w_catfish_a", "bullhead_syb", "ch_catfish", "fhcatfish",
		"e.pikeperch", "bream", "s.bream", "wa_bream", "tench", "r_sturgeon", "sterlet", "ch_beluga":
		if hour >= 19 || hour < 6 {
			return 1.55
		}
		return 0.35

	// 3. Tagaktiv
	case "n.pike", "perch", "c_bleak", "rudd", "barb_toni", "asp", "e.chub",
		"riv_brown_trout", "riv_rb_trout", "sevan_trout", "a_grayling", "os_grayling",
		"a_char", "a_salmon", "l_salmon", "gorbusha", "keta", "kijuch", "nerka",
		"chavycha", "lenok_o", "lenok_t", "lm_b_bass", "sm_bass":
		if hour >= 19 || hour < 6 {
			return 0.40
		}
		return 1.40

	// 4. Dämmerungsaktiv (Friedfisch & Karpfen)
	case "carp", "common_carp", "m_carp", "l_carp", "n_carp", "r_carp", "g_carp",
		"b_carp", "crucian", "c.carp", "c.roach", "s.orfe", "c_barbel", "taran", "vyrezub":
		if dawnDusk {
			return 1.45
		}
		if night {
			return 0.85
		}
		return 0.75
	}
	return 1
}

func isDaytimeBlockedNocturnal(species string, now time.Time) bool {
	if species != "eel" {
		return false
	}
	_, hour := worldDayAndHour(now.Unix())
	return hour >= 9 && hour < 19
}

func distributionMultiplier(area, species string, now time.Time, share float64) float64 {
	return distributionMultiplierEx(area, species, now, share, false, distributionPeriod(now, 0))
}

// distributionMultiplierEx 计算鱼群散布。baitFirst 时跳过硬编码昼夜档，
// 昼夜已由饵优先候选表的 baitFirstDielWeight 统一作用一次。
func distributionMultiplierEx(area, species string, now time.Time, share float64, baitFirst bool, period int64) float64 {
	_, hour := worldDayAndHour(now.Unix())
	v := fishVariation(fmt.Sprintf("%s/%s/%d", area, species, period))
	if v < distributionZeroFloor(share, fishRarityOf(species)) {
		return 0
	}
	m := 0.55 + 0.90*v
	if !baitFirst {
		m *= activityMultiplier(species, hour)
	}
	return m
}

func applyFishDistribution(loc string, keys []string, weights []float64, c fishRollContext) {
	area := fishArea(loc, c)
	period := distributionPeriod(c.now, c.distributionSeconds)
	total := 0.0
	for _, w := range weights {
		if w > 0 {
			total += w
		}
	}
	for i, key := range keys {
		share := 0.0
		if total > 0 && weights[i] > 0 {
			share = weights[i] / total
		}
		m := distributionMultiplierEx(area, key, c.now, share, c.baitFirst, period)
		// 保底杂口：本时段本格散布为 0 的鱼保底 0.15，避免连续空杆死寂；
		// 仅 pityEnv 重掷路径生效，正常判鱼不动。Strict daytime-blocked eel stays 0.
		if m == 0 && c.pityEnv && !isDaytimeBlockedNocturnal(key, c.now) {
			m = 0.15
		}
		weights[i] *= m
	}
}
