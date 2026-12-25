package gameserver

import "strings"

const marineNorthSeaStatLoc = "挪威海"

type carpFlavor uint8

const (
	flavorSweet carpFlavor = 1 << iota
	flavorFruit
	flavorSpice
	flavorWorm
	flavorFishMeat
)

func isCarpRigBait(b ruleBait) bool {
	if b.category != 27 {
		return false
	}
	switch b.baitType {
	case 8, 9, 10, 17: // Boilies/Pop-Ups, Pellets, Artificial Corn, Zig
		return true
	}
	return false
}

// carpBaitFlavorMask classifies catalog boilies, pop-ups, pellets, and artificial corn
// into biological flavor families. Mixed baits (e.g. "Halibut & Berry") carry multiple
// flags so fishy mixes remain blocked for strict sweet-only panfish.
func carpBaitFlavorMask(b ruleBait) carpFlavor {
	name := b.name
	if name == "" {
		return 0
	}
	var mask carpFlavor
	for _, kw := range []string{
		"蚯蚓", "红虫", "蛆", "水蛭", "摇蚊", "昆虫", "幼虫", "蜉蝣", "飞蛾", "苍蝇", "蚱蜢",
	} {
		if strings.Contains(name, kw) {
			mask |= flavorWorm
			break
		}
	}
	for _, kw := range []string{
		"鱼", "蟹", "虾", "鱿", "贝", "贻", "牡蛎", "蛤", "螺", "肝", "血", "肉", "鲽",
		"三文", "鲱", "金枪", "磷虾", "海洋", "海鲜", "鲑", "鳕", "鲭", "鳗", "章鱼",
		"龙虾", "海藻", "水藻", "萨拉米", "熏制", "熏货",
	} {
		if strings.Contains(name, kw) {
			mask |= flavorFishMeat
			break
		}
	}
	for _, kw := range []string{
		"蒜", "辣", "胡椒", "香料", "辛香", "咖喱", "肉桂", "茴香", "奶酪", "芝士",
		"起司", "干酪", "生姜", "芥末", "罗勒", "薄荷", "大麻", "芝麻", "洋葱", "丁香",
		"香菜", "迷迭香", "鼠尾草", "百里香", "孜然", "豆蔻",
	} {
		if strings.Contains(name, kw) {
			mask |= flavorSpice
			break
		}
	}
	for _, kw := range []string{
		"莓", "樱桃", "香蕉", "菠萝", "桃", "李", "橘", "橙", "柠檬", "青柠", "柑",
		"苹果", "梨", "葡萄", "西瓜", "哈密瓜", "甜瓜", "瓜", "芒果", "百香果", "桑",
		"黑加仑", "覆盆子", "蓝莓", "草莓", "水果", "浆果", "石榴", "梅", "杏", "柚",
		"猕猴桃", "椰枣", "无花果", "醋栗", "番石榴", "荔枝", "木瓜", "热带", "果味",
		"果香", "越橘", "接骨木", "花楸", "沙棘",
	} {
		if strings.Contains(name, kw) {
			mask |= flavorFruit
			break
		}
	}
	for _, kw := range []string{
		"奶油", "椰", "蜂蜜", "蜜", "焦糖", "香草", "香子兰", "牛奶", "炼乳", "玉米",
		"巧克力", "可可", "太妃", "杏仁", "枫", "核桃", "坚果", "花生", "布丁", "蛋糕",
		"麦", "糖", "华夫", "饼干", "甜", "向日葵", "葵花", "松仁", "榛子", "栗子",
		"燕麦", "豌豆", "土豆", "马铃薯", "面包", "谷物", "豆", "松子", "开心果",
		"腰果", "冰淇淋", "棉花糖", "咖啡", "茶", "春草", "野草",
	} {
		if strings.Contains(name, kw) {
			mask |= flavorSweet
			break
		}
	}
	return mask
}

// freshwaterCarpBaitFactor applies realistic global carp-rig (boilie/pop-up/pellet/
// artificial-corn) flavor and mouth-size selectivity across all 17 freshwater waterbodies.
// Marine maps, traditional baits (porridge, dough, worms, natural corn), and unnamed
// synthetic test baits return 1.0 unchanged.
func freshwaterCarpBaitFactor(statLoc, fishKey string, natural []ruleBait) float64 {
	if statLoc == marineNorthSeaStatLoc || len(natural) == 0 {
		return 1
	}
	hasCarp := false
	hasNamedCarp := false
	hasTraditional := false
	anyFishMeat := false
	anyWorm := false
	allCornOnly := true
	maxSizedMM := 0.0
	var baitMasks []carpFlavor
	for _, b := range natural {
		if !isCarpRigBait(b) {
			hasTraditional = true
			continue
		}
		hasCarp = true
		if b.name != "" {
			hasNamedCarp = true
		}
		if b.baitType != 10 {
			allCornOnly = false
		}
		m := carpBaitFlavorMask(b)
		baitMasks = append(baitMasks, m)
		if m&flavorFishMeat != 0 {
			anyFishMeat = true
		}
		if m&flavorWorm != 0 {
			anyWorm = true
		}
		if b.baitType == 8 || b.baitType == 9 || b.baitType == 17 {
			if b.sizeMM > maxSizedMM {
				maxSizedMM = b.sizeMM
			}
		}
	}
	if !hasCarp || !hasNamedCarp || hasTraditional {
		return 1
	}
	allMatch := func(allowed carpFlavor, allowNeutral bool) bool {
		if anyFishMeat && allowed&flavorFishMeat == 0 {
			return false
		}
		for _, m := range baitMasks {
			if m == 0 {
				if !allowNeutral {
					return false
				}
				continue
			}
			if m&allowed == 0 {
				return false
			}
		}
		return true
	}

	switch fishKey {
	case "c.roach", "taran", "syb_roach", "rudd", "c_bleak", "dace", "syb_elets", "e.chub",
		"l_minnow", "golyan", "gudgeon", "syb_gudgeon", "vobla", "sabrefish",
		"shemaya", "shemaya_cha", "stickleback_ninesp", "stickleback_threesp", "stickleback_ss",
		"perch", "n.pike", "e.pikeperch", "barsch", "asp", "burbot", "eel",
		"ruffe", "ruffe_n", "a.sleeper", "vjun", "frog":
		// Non-boilie panfish & predators: never take carp boilies, pop-ups, pellets, or artificial corn.
		return 0

	case "s.bream", "b_bream", "wa_bream", "v_bream":
		// Güster, Zope, Zobel, Zährte: only small (<=10mm) sweet/caramel/cream/honey or worm baits.
		if maxSizedMM > 10.5 || !allMatch(flavorSweet|flavorWorm, false) {
			return 0
		}
		return 0.30

	case "bream", "e_bream":
		// Brasse & Ostbrasse: only small (<=14mm) sweet/cream/caramel, garlic/spice, or worm baits;
		// never fishy/meaty or fruity boilies, and never >14mm.
		if maxSizedMM > 14.5 || !allMatch(flavorSweet|flavorSpice|flavorWorm, false) {
			return 0
		}
		return 0.35

	case "crucian", "c.carp":
		// Giebel & Karausche: sweet/cream/corn, berry/fruit, mild spice (e.g. Gewürzmischung 12 /
		// Scharfe Kirsche 16), or small worm baits (<=14.5mm); NEVER fishy/meaty/crab!
		// <=16.5mm works naturally like RF4-Stat (Moskito/Kupfersee/Ladoga); >=18mm giant carp
		// boilies (Amber Lake 20-26mm) remain rare Trophy+ only.
		if !allMatch(flavorSweet|flavorFruit|flavorSpice|flavorWorm, false) {
			return 0
		}
		if anyWorm && maxSizedMM > 14.5 {
			return 0
		}
		if maxSizedMM <= 16.5 {
			return 0.35
		}
		return 0.04

	case "tench", "g_tench", "kw_tench":
		// Schleien: sweet, berry/fruit, spice/cheese/garlic, worm, or neutral — NEVER fish/meat/crab!
		// Worm boilies only <=14mm; >=24mm (24/25/26mm) only as rare Trophy+ catches.
		if anyFishMeat {
			return 0
		}
		if anyWorm && maxSizedMM > 14.5 {
			return 0
		}
		if maxSizedMM >= 24.0 {
			return 0.06
		}
		return 1

	case "s.orfe":
		// Aland: only small (<=12mm) sweet/cream/fruit/worm baits; blocked >12mm and on fish/spice.
		if maxSizedMM > 12.5 || !allMatch(flavorSweet|flavorFruit|flavorWorm, false) {
			return 0
		}
		return 0.25

	case "sterlet", "syb_sterlet", "r_sturgeon", "st_sturgeon", "p_sturgeon",
		"osetr_ship", "osetr_balt", "zs_sturgeon", "l_sturgeon", "beluga", "ch_beluga", "kaluga",
		"w_catfish", "w_catfish_a", "a_catfish", "ch_catfish", "fhcatfish":
		// Sturgeons & Catfish: ONLY fish/meat/crab/halibut/shell or worm boilies & pellets;
		// never sweet/cream/fruit boilies or pure artificial corn.
		if allCornOnly || (!anyFishMeat && !anyWorm) {
			return 0
		}
		return 1

	default:
		// All Carp, Grass Carp, Koi, Buffalo, F1, Barbel & Kutum species accept all flavors & sizes.
		return 1
	}
}

// freshwaterRequiresTrophyForBoilie enforces Trophy+ weight on oversized boilies/pellets
// for crucian/gibel (>14.5mm) and tench (>=24mm) across all 17 freshwater waterbodies.
func freshwaterRequiresTrophyForBoilie(statLoc, fishKey string, maxBoilieMM float64) bool {
	if statLoc == marineNorthSeaStatLoc {
		return false
	}
	switch fishKey {
	case "crucian", "c.carp":
		return maxBoilieMM > 16.5
	case "tench", "g_tench", "kw_tench":
		return maxBoilieMM >= 24.0
	default:
		return false
	}
}
