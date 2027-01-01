package gameserver

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"math"
	"math/rand"
	"sort"
	"sync"

	"rf4server/internal/store"
)

//go:embed assets/cafe_reward_templates.json
var cafeRewardJSON []byte

type cafeRewardTemplate struct {
	Species             string `json:"species"`
	MinWeightG          int64  `json:"minWeightG"`
	Quantity            int64  `json:"quantity"`
	MinRewardCents      int64  `json:"minRewardCents"`
	MaxRewardCents      int64  `json:"maxRewardCents"`
	ObservedRewardCents int64  `json:"observedRewardCents,omitempty"`
}

var cafeRewards struct {
	sync.Once
	Version int64
	Waters  map[string][]cafeRewardTemplate
	Err     error
}

func loadCafeRewards() {
	var data struct {
		PricingVersion int64                           `json:"pricingVersion"`
		Waters         map[string][]cafeRewardTemplate `json:"waters"`
	}
	cafeRewards.Err = json.Unmarshal(cafeRewardJSON, &data)
	cafeRewards.Version, cafeRewards.Waters = data.PricingVersion, data.Waters
}

// 父鱼种按游戏本体的变种名称核对；不改变实际发鱼概率。
var cafeVariantParents = map[string]string{
	"alb_barbel": "c_barbel", "carp_albino": "carp", "carp_ghost": "carp", "carp_red": "carp",
	"g_carp_albino": "g_carp", "l_carp_albino": "l_carp", "l_carp_ghost": "l_carp",
	"m_carp_albino": "m_carp", "m_carp_ghost": "m_carp", "m_carp_red": "m_carp",
	"n_carp_albino": "n_carp", "n_carp_ghost": "n_carp", "r_carp_albino": "r_carp", "r_carp_ghost": "r_carp",
	"w_catfish_a": "w_catfish",
}

func cafeReward(r *rand.Rand, row cafeRewardTemplate) int64 {
	if row.ObservedRewardCents > 0 {
		return row.ObservedRewardCents
	}
	return row.MinRewardCents + r.Int63n(row.MaxRewardCents-row.MinRewardCents+1)
}

// cafeScaledReward 按重量比例折算整单奖励，以整数分四舍五入。
func cafeScaledReward(baseCents, baseGrams, grams int64) (int64, error) {
	if baseCents <= 0 || baseGrams <= 0 || grams <= 0 || baseCents > math.MaxInt64/grams {
		return 0, store.ErrCafeOrderInvalid
	}
	n := baseCents * grams
	q, rem := n/baseGrams, n%baseGrams
	if rem >= baseGrams-rem {
		q++
	}
	return q, nil
}

func (s *Server) calibratedCafeTemplates(ctx context.Context, level string, now, anchor, refreshSeq int64) ([]store.CafeOrderTemplate, error) {
	return CafeDefaultTemplates(ctx, s.DB, level, now, s.tunableF("cafe_order_time_scale", 1), anchor, refreshSeq)
}

// CafeHasBuiltin 报告编译期内置报价资产是否覆盖该水域（只看资产，不查库）。
// 与是否保存过后台覆盖无关，管理端用它区分「内置报价」与「无内置报价」。
func CafeHasBuiltin(level string) bool {
	cafeRewards.Do(loadCafeRewards)
	if cafeRewards.Err != nil {
		return false
	}
	return len(cafeRewards.Waters[level]) > 0
}

// CafeDefaultTemplates 按内置报价资产生成某水域当前时刻的默认订单板。
// 管理端也用它给未覆盖的水域提供编辑起点；timeScale 只缩放刷新周期。
// anchor/refreshSeq 是「立即刷单」的锚点与序号：锚点大于 0 时把相位钉到锚点，
// 让当前这一轮从点击时刻重新计时，并把序号编进版本号与随机种子，
// 保证每次刷单都换一批新订单行、也换一批新题目。
func CafeDefaultTemplates(ctx context.Context, db *store.DB, level string, now int64, timeScale float64, anchor, refreshSeq int64) ([]store.CafeOrderTemplate, error) {
	cafeRewards.Do(loadCafeRewards)
	if cafeRewards.Err != nil {
		return nil, cafeRewards.Err
	}
	catalog := cafeRewards.Waters[level]
	if len(catalog) == 0 {
		return nil, nil
	}
	// 同一水域的报价资产会重复出现同一鱼种，且末尾生成的十个槽位还会
	// 再次读取这些鱼种的档位线。按本次模板生成生命周期缓存，避免重复查询
	// 静态库，同时保持 GradeLines 的缺失字段语义不变。
	type gradeLines struct {
		val, trophy, blue *int64
	}
	gradeCache := make(map[string]gradeLines, len(catalog))
	getGradeLines := func(species string) gradeLines {
		if cached, ok := gradeCache[species]; ok {
			return cached
		}
		v, t, b := db.GradeLines(ctx, species)
		cached := gradeLines{val: v, trophy: t, blue: b}
		gradeCache[species] = cached
		return cached
	}
	ordinary, large := []cafeRewardTemplate{}, []cafeRewardTemplate{}
	highest := map[string]cafeRewardTemplate{}
	for _, row := range catalog {
		lines := getGradeLines(row.Species)
		if gradeFromLines(lines.val, lines.trophy, lines.blue, row.MinWeightG) >= 3 {
			large = append(large, row)
		} else {
			ordinary = append(ordinary, row)
		}
		if row.Quantity == 1 && row.MinWeightG > highest[row.Species].MinWeightG {
			highest[row.Species] = row
		}
	}
	if len(ordinary) < 9 || len(large) == 0 {
		return nil, fmt.Errorf("咖啡厅模板不足: %s", level)
	}
	// 固定分组使一个槽位到期不会改变其他槽位的条件，也避免重复单。
	groupRand := cafeRandom("cafe-groups/" + level)
	groupRand.Shuffle(len(ordinary), func(i, j int) { ordinary[i], ordinary[j] = ordinary[j], ordinary[i] })
	buckets := make([][]cafeRewardTemplate, 9)
	for i, row := range ordinary {
		buckets[i%9] = append(buckets[i%9], row)
	}
	type rareDemand struct {
		species string
		base    cafeRewardTemplate
		lo, hi  int64
	}
	var variants, extremes []rareDemand
	roster, err := db.LocRoster(ctx, db.ResolveStatLoc(ctx, level))
	if err != nil {
		return nil, err
	}
	for _, fish := range roster {
		parent, isVariant := cafeVariantParents[fish.FishKey]
		if !isVariant {
			parent = fish.FishKey
		}
		base, ok := highest[parent]
		if !ok {
			continue
		}
		lines := getGradeLines(fish.FishKey)
		if lines.trophy == nil || lines.blue == nil || *lines.trophy <= 0 || *lines.blue <= *lines.trophy {
			continue
		}
		lo := *lines.blue
		if isVariant {
			lo = max(*lines.trophy, base.MinWeightG)
		}
		hi := *lines.blue + *lines.blue/50
		var naturalMax int64
		if err := db.SQL.QueryRowContext(ctx, `SELECT COALESCE(max_g,0) FROM species_weight WHERE fish_key=?`, fish.FishKey).Scan(&naturalMax); err != nil {
			return nil, err
		}
		if naturalMax > 0 {
			hi = min(hi, naturalMax)
		}
		if hi < lo {
			continue
		}
		d := rareDemand{fish.FishKey, base, lo, hi}
		if isVariant {
			variants = append(variants, d)
		} else {
			extremes = append(extremes, d)
		}
	}
	sort.Slice(variants, func(i, j int) bool { return variants[i].species < variants[j].species })
	sort.Slice(extremes, func(i, j int) bool { return extremes[i].species < extremes[j].species })
	if math.IsNaN(timeScale) || math.IsInf(timeScale, 0) || timeScale < 0.01 || timeScale > 100 {
		timeScale = 1
	}
	out := make([]store.CafeOrderTemplate, 0, 10)
	seenSpeciesCount := make(map[string]int, 16)
	for slot := 0; slot < 10; slot++ {
		clock := cafeRandom(fmt.Sprintf("cafe-clock/%s/%d", level, slot))
		var minutes int
		switch {
		case slot < 4: // Slots 1-4: Beginner / everyday (1-4h)
			minutes = 60 + clock.Intn(181)
		case slot < 7: // Slots 5-7: Standard / solid (3-6h)
			minutes = 180 + clock.Intn(181)
		case slot == 7: // Slot 8: Challenging (6-12h)
			minutes = 360 + clock.Intn(361)
		case slot == 8: // Slot 9: Heavy / near-Trophy (8-16h)
			minutes = 480 + clock.Intn(481)
		default: // Slot 10: Top / Trophy / Rare (12-36h)
			minutes = 720 + clock.Intn(1441)
		}
		period := int64(math.Round(float64(minutes*60) * timeScale))
		phase := clock.Int63n(period)
		version := cafeRewards.Version
		seed := fmt.Sprintf("cafe-demand/v%d/%s/%d", cafeRewards.Version, level, slot)
		if anchor > 0 {
			phase = anchor % period
			seq := refreshSeq
			if seq < 1 {
				seq = 1
			}
			version = cafeBountyBuiltinRefreshBase + seq
			seed = fmt.Sprintf("%s/%d/%d", seed, anchor, seq)
		}
		cycle := int64(0)
		if now >= phase {
			cycle = (now - phase) / period
		}
		r := cafeRandom(fmt.Sprintf("%s/%d", seed, cycle))
		pool := large
		if slot < 8 {
			pool = buckets[slot]
		} else if slot == 9 {
			pool = buckets[8]
		}
		// Pick a candidate preferring unused species (count == 0) across all 18 waters;
		// only fall back to count == 1 if fewer than 10 species are available in the pool.
		row := pool[r.Intn(len(pool))]
		if seenSpeciesCount[row.Species] > 0 {
			picked := false
			for _, cand := range pool {
				if seenSpeciesCount[cand.Species] == 0 {
					row = cand
					picked = true
					break
				}
			}
			if !picked {
				for _, cand := range ordinary {
					if seenSpeciesCount[cand.Species] == 0 {
						row = cand
						picked = true
						break
					}
				}
			}
			if !picked && seenSpeciesCount[row.Species] >= 2 {
				for _, cand := range ordinary {
					if seenSpeciesCount[cand.Species] < 2 {
						row = cand
						break
					}
				}
			}
		}
		weight, qty, reward := row.MinWeightG, row.Quantity, cafeReward(r, row)
		isRareSlot9 := false
		if slot == 9 && r.Intn(4) == 0 {
			rarePool := variants
			if len(rarePool) == 0 {
				rarePool = extremes
			}
			if len(rarePool) > 0 {
				d := rarePool[r.Intn(len(rarePool))]
				row = d.base
				row.Species = d.species
				weight = d.lo + r.Int63n(d.hi-d.lo+1)
				qty = 1
				reward, err = cafeScaledReward(cafeReward(r, d.base), d.base.MinWeightG, weight)
				if err != nil {
					return nil, err
				}
				isRareSlot9 = true
			}
		}
		lines := getGradeLines(row.Species)
		seenSpeciesCount[row.Species]++
		// AP16-5: 10-slot weight & reward calibration across all 18 waters.
		if lines.trophy != nil && *lines.trophy > 0 {
			t := float64(*lines.trophy)
			switch {
			case slot < 4:
				if maxW := int64(t * 0.40); maxW > 0 && weight > maxW {
					weight = maxW
				}
				if qty < 2 {
					qty = 2
				}
			case slot < 7:
				if maxW := int64(t * 0.65); maxW > 0 && weight > maxW {
					weight = maxW
				}
			case slot == 7:
				if maxW := int64(t * 0.85); maxW > 0 && weight > maxW {
					weight = maxW
				}
			case slot == 8:
				if maxW := int64(t); maxW > 0 && weight > maxW {
					weight = maxW
				}
			default: // Slot 10: cap non-rare rolls at 115% Trophy
				if !isRareSlot9 {
					if maxW := int64(t * 1.15); maxW > 0 && weight > maxW {
						weight = maxW
					}
				}
			}
		}
		if gradeFromLines(lines.val, lines.trophy, lines.blue, weight) >= 3 {
			qty = 1
		}
		if level == "level_012_north_sea" && lines.trophy != nil && *lines.trophy > 0 && weight > int64(float64(*lines.trophy)*0.85) {
			weight = int64(float64(*lines.trophy) * 0.65)
		}
		grade := gradeFromLines(lines.val, lines.trophy, lines.blue, weight)
		minMktMult := 1.25
		switch {
		case slot >= 4 && slot < 7:
			minMktMult = 1.35
		case slot == 7:
			minMktMult = 1.50
		case slot == 8:
			minMktMult = 1.65
		case slot == 9:
			minMktMult = 1.90
		}
		mktUnit := marketPriceCentsForMap(&store.KeepnetEntry{Species: row.Species, WeightG: weight, Cat: grade, TS: float64(now)}, float64(now), level)
		if mktTotal := mktUnit * int64(qty); mktTotal > 0 {
			if minReward := int64(math.Ceil(float64(mktTotal) * minMktMult)); reward < minReward {
				reward = minReward
			}
		}
		out = append(out, store.CafeOrderTemplate{Species: row.Species, MinWeightG: weight, Quantity: qty, RewardCents: reward, OfferSize: grade, PeriodSeconds: period, PhaseSeconds: phase, PricingVersion: version})
	}
	return out, nil
}
