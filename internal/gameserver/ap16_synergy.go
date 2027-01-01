package gameserver

import (
	"context"
	"strings"
)

// isStarterWaterLoc returns true for the three starter waters where players
// should not be forced to use groundbait to catch target fish or trophies.
func isStarterWaterLoc(loc string) bool {
	switch loc {
	case "克马羚诺也湖", "惟有诺克河", "埃尔克湖":
		return true
	default:
		return false
	}
}

// groundbaitTargetMatch returns true when the active groundbait deposit
// explicitly targets fishKey (including close carp/crucian/ide relatives).
func groundbaitTargetMatch(st groundbaitSpotState, fishKey string) bool {
	if len(st.targetShare) == 0 || fishKey == "" {
		return false
	}
	if st.targetShare[fishKey] > 0 {
		return true
	}
	switch fishKey {
	case "c.carp":
		return st.targetShare["crucian"] > 0
	case "crucian":
		return st.targetShare["c.carp"] > 0
	case "ide":
		return st.targetShare["s.orfe"] > 0
	case "s.orfe":
		return st.targetShare["ide"] > 0
	case "m_carp", "l_carp", "r_carp", "n_carp", "common_carp", "g_carp", "b_carp":
		return st.targetShare["carp"] > 0
	}
	return false
}

var ap16FlavorTokens = []struct {
	token string
	match []string
}{
	{"strawberry", []string{"strawberry", "erdbeere", "boils_cb_sb", "boils_hvz_sc", "_sb", "st_"}},
	{"garlic", []string{"garlic", "knoblauch", "dough_garlic"}},
	{"honey", []string{"honey", "honig", "boils_hvz_mh", "_ho"}},
	{"corn", []string{"corn", "mais", "porridge_corn", "sweet_corn"}},
	{"pineapple", []string{"pineapple", "ananas"}},
	{"plum", []string{"plum", "pflaume"}},
	{"mulberry", []string{"mulberry", "maulbeere"}},
	{"krill", []string{"krill"}},
	{"crab", []string{"crab", "krabbe"}},
	{"halibut", []string{"halibut", "heilbutt", "_hb"}},
	{"squid", []string{"squid", "tintenfisch"}},
	{"vanilla", []string{"vanil", "_van"}},
	{"caramel", []string{"caramel", "karamell"}},
	{"chocolate", []string{"choc", "schoko"}},
	{"mussel", []string{"mussel", "muschel", "dreissena", "unio"}},
	{"bloodworm", []string{"bloodworm", "mückenlarve"}},
	{"maggot", []string{"maggot", "made"}},
	{"pea", []string{"pea", "erbse", "porridge_pea"}},
	{"pearlbarley", []string{"pearlbarley", "pearl_barley", "perlgraupe"}},
	{"anise", []string{"anise", "anis"}},
	{"hemp", []string{"hemp", "hanf", "canabis"}},
}

// groundbaitBaitSynergyMatch checks whether active groundbait materials/items
// share a flavor or ingredient token with any equipped hook bait.
func groundbaitBaitSynergyMatch(st groundbaitSpotState, baits []string) bool {
	if len(baits) == 0 || (len(st.materialShare) == 0 && len(st.itemShare) == 0) {
		return false
	}
	var gbHay strings.Builder
	for m, v := range st.materialShare {
		if v > 0 {
			gbHay.WriteByte(' ')
			gbHay.WriteString(strings.ToLower(m))
		}
	}
	for it, v := range st.itemShare {
		if v > 0 {
			gbHay.WriteByte(' ')
			gbHay.WriteString(strings.ToLower(it))
		}
	}
	gbStr := gbHay.String()
	var baitHay strings.Builder
	for _, b := range baits {
		baitHay.WriteByte(' ')
		baitHay.WriteString(strings.ToLower(b))
	}
	baitStr := baitHay.String()
	for _, ft := range ap16FlavorTokens {
		gbHit := strings.Contains(gbStr, ft.token)
		if !gbHit {
			for _, m := range ft.match {
				if strings.Contains(gbStr, m) {
					gbHit = true
					break
				}
			}
		}
		if !gbHit {
			continue
		}
		if strings.Contains(baitStr, ft.token) {
			return true
		}
		for _, m := range ft.match {
			if strings.Contains(baitStr, m) {
				return true
			}
		}
	}
	return false
}

// isGoldBaitID returns true for gold/premium natural & live baits.
func isGoldBaitID(baitID string) bool {
	b := strings.ToLower(strings.TrimSpace(baitID))
	if b == "" {
		return false
	}
	if strings.HasSuffix(b, "_lf") || strings.HasSuffix(b, "_lf_2") {
		return true
	}
	switch b {
	case "maybug_larva", "unibeetle_larva", "gryllotalpa", "black_leech",
		"bait_dreissena", "baitfrog", "unio_crassus", "gammarus_fresh",
		"mayfly_larva", "stonefly_larva", "vypolzok_01", "waterbug",
		"caddisfly", "dragonfly_larva", "beetle_larva", "hornets_larva",
		"crab_meat", "mussel_meat":
		return true
	}
	return false
}

func hasAnyGoldBait(baits []string) bool {
	for _, b := range baits {
		if isGoldBaitID(b) {
			return true
		}
	}
	return false
}

// curatedTopBaitMatch checks verified RF4 top baits per target species.
func curatedTopBaitMatch(fishKey string, baits []string) bool {
	if len(baits) == 0 || fishKey == "" {
		return false
	}
	for _, raw := range baits {
		b := strings.ToLower(strings.TrimSpace(raw))
		switch fishKey {
		case "crucian", "c.carp":
			if b == "porridge_pearl_barley" || b == "dung_worm" || b == "bread_crumbs" || b == "dough_semolina" {
				return true
			}
		case "bream", "s.bream":
			if b == "dough_garlic" || b == "dough_curd" || b == "porridge_pea" || b == "dung_worm" || b == "maggot" {
				return true
			}
		case "c.roach":
			if b == "porridge_pearl_barley" || b == "bark_beetle_larva" || b == "cheese_cube" || b == "maggot" {
				return true
			}
		case "eel":
			if b == "vypolzok_01" || b == "fish_pieces" || b == "c_bleak_lf" {
				return true
			}
		case "ruffe_n":
			if b == "worm_01" || b == "dung_worm" || b == "bloodworm" || b == "mayfly_larva" || b == "stonefly_larva" {
				return true
			}
		case "tench":
			if b == "dough_curd" || b == "dung_worm" || b == "red_worm" || strings.HasPrefix(b, "boils_") {
				return true
			}
		case "riv_brown_trout", "a_grayling", "zs_grayling", "os_grayling", "lenok_o", "lenok_t", "mikizha", "malma":
			if b == "fly" || b == "mayfly" || b == "mayfly_larva" || b == "stonefly_larva" || b == "cricket" || b == "grasshopper" || b == "locust" || b == "maybug" {
				return true
			}
		}
	}
	return false
}

// applyAP16BaitAndGoldModifiers applies realistic Top-Bait (+15%) and
// Gold-Bait (+12%) target species weight boosts.
func (s *Server) applyAP16BaitAndGoldModifiers(c fishRollContext, keys []string, wts []float64) {
	if len(keys) != len(wts) || len(c.baits) == 0 {
		return
	}
	gold := hasAnyGoldBait(c.baits)
	for i, key := range keys {
		if wts[i] <= 0 {
			continue
		}
		mult := 1.0
		if curatedTopBaitMatch(key, c.baits) {
			mult *= 1.16
		}
		if gold {
			mult *= 1.12
		}
		wts[i] *= mult
	}
}

// applyAP16HuntSynergyModifiers applies realistic groundbait (water-tier scaled),
// flavor synergy, and gold-bait trophy/weight boosts during fish size/grade roll.
func (s *Server) applyAP16HuntSynergyModifiers(ctx context.Context, key string, c fishRollContext, w1, w2, w3, w4 *float64) {
	if w1 == nil || w2 == nil || w3 == nil || w4 == nil {
		return
	}
	// Gold-bait Trophy & mid-size boost (+18% relative Trophy, 12% w1->w2 shift on heavy gold baits).
	if hasAnyGoldBait(c.baits) {
		if *w1 > 0 {
			shiftRate := 0.06
			for _, b := range c.baits {
				lb := strings.ToLower(strings.TrimSpace(b))
				if lb == "unibeetle_larva" || lb == "maybug_larva" || lb == "gryllotalpa" || lb == "black_leech" || lb == "bait_dreissena" || lb == "baitfrog" || lb == "unio_crassus" || lb == "vypolzok_01" {
					shiftRate = 0.12
					break
				}
			}
			shift := *w1 * shiftRate
			*w1 -= shift
			*w2 += shift
		}
		*w3 *= 1.18
	}
	// Water-tier scaled groundbait hunt & flavor synergy boost.
	if !s.groundbaitEnabled() || c.uid == 0 || c.loc == "" {
		return
	}
	st := s.groundbaitSpotAt(ctx, c.uid, c.loc, c.x, c.z, c.hasPos, c.spot)
	if st.units <= 0 {
		return
	}
	S := s.groundbaitStrength(st.units)
	P := s.groundbaitOverdoseP(st.units)
	if S <= 0 || P <= 0 {
		return
	}
	statLoc := c.loc
	if c.audit != nil && c.audit.statLoc != "" {
		statLoc = c.audit.statLoc
	} else {
		statLoc = s.cachedResolveStatLoc(ctx, c, c.loc)
	}
	targetHit := groundbaitTargetMatch(st, key)
	flavorHit := groundbaitBaitSynergyMatch(st, c.baits)
	if !targetHit && !flavorHit {
		return
	}
	if isStarterWaterLoc(statLoc) {
		// Starter waters: minimal 1-2% effect, no groundbait dependency.
		*w3 *= 1.015
		return
	}
	// Higher waters (Alter Festungssee L12+): +12-20% weight/trophy boost.
	boost := 0.14 * S * P
	if flavorHit {
		boost += 0.06 * S * P
	}
	if *w1 > 0 {
		shift := *w1 * (boost * 0.55)
		*w1 -= shift
		*w2 += shift
	}
	*w3 *= 1 + boost
}
