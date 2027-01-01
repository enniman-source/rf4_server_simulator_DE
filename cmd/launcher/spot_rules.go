package main

import (
	"database/sql"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	"rf4server/internal/i18n"
)

type fishBaitRule struct {
	NoLure      bool
	NoSpoon     bool
	NoFishChunk bool
	FloatOnly   bool
	BottomAllow []string
}

func loadFishingBaitRules(dbPath string) map[string]fishBaitRule {
	out := map[string]fishBaitRule{}
	candidates := []string{
		filepath.Join(filepath.Dir(dbPath), "..", "internal", "gameserver", "fishing_bait_rules.txt"),
		filepath.Join("internal", "gameserver", "fishing_bait_rules.txt"),
		filepath.Join("..", "..", "internal", "gameserver", "fishing_bait_rules.txt"),
	}
	var raw []byte
	for _, p := range candidates {
		if b, err := os.ReadFile(p); err == nil {
			raw = b
			break
		}
	}
	if len(raw) == 0 {
		return out
	}

	zhToKey := map[string]string{}
	for k, zh := range i18n.FishNames("zh") {
		if z := strings.TrimSpace(zh); z != "" {
			zhToKey[z] = k
		}
	}

	for _, line := range strings.Split(string(raw), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.SplitN(line, "吃", 2)
		if len(fields) != 2 {
			continue
		}
		fishZH := strings.TrimSpace(fields[0])
		fk, ok := zhToKey[fishZH]
		if !ok {
			continue
		}
		var r fishBaitRule
		body := fields[1]
		if strings.Contains(body, "不吃拟饵") {
			r.NoLure = true
		}
		if strings.Contains(body, "不吃亮片") {
			r.NoSpoon = true
		}
		if strings.Contains(body, "不吃鱼块") {
			r.NoFishChunk = true
		}
		if (strings.Contains(body, "仅手竿或博洛尼亚竿") || strings.Contains(body, "浮漂钓法")) && !strings.Contains(body, "底钓只吃") {
			r.FloatOnly = true
		}
		if idx := strings.Index(body, "底钓只吃"); idx >= 0 {
			rest := body[idx+len("底钓只吃"):]
			if end := strings.IndexAny(rest, "）；;("); end >= 0 {
				rest = rest[:end]
			}
			for _, tok := range strings.Split(rest, "/") {
				if t := strings.TrimSpace(tok); t != "" {
					r.BottomAllow = append(r.BottomAllow, t)
				}
			}
		}
		out[fk] = r
	}
	return out
}

func baitMatchesTokenList(baitID, baitZH string, tokens []string) bool {
	if len(tokens) == 0 {
		return true
	}
	for _, tok := range tokens {
		if tok == "" {
			continue
		}
		if baitZH != "" && (strings.Contains(baitZH, tok) || strings.Contains(tok, baitZH)) {
			return true
		}
		if strings.Contains(tok, "蠕虫") && (strings.Contains(baitID, "worm") || strings.Contains(baitID, "maggot")) {
			return true
		}
		if strings.Contains(tok, "蚯蚓") && strings.Contains(baitID, "worm") {
			return true
		}
		if strings.Contains(tok, "玉米") && strings.Contains(baitID, "corn") {
			return true
		}
		if strings.Contains(tok, "鱼块") && strings.Contains(baitID, "fish_piece") {
			return true
		}
		if strings.Contains(tok, "饵鱼") && (strings.Contains(baitID, "livefish") || strings.Contains(baitID, "baitfish")) {
			return true
		}
	}
	return false
}

func baitAllowedByRule(baitID, baitZH string, cat, lureForm int, rule fishBaitRule, hasRule bool) bool {
	if !hasRule {
		return true
	}
	lowID := strings.ToLower(baitID)
	if rule.NoLure && cat == 17 {
		return false
	}
	if rule.NoSpoon && (lureForm == 2 || strings.Contains(lowID, "spoon") || strings.Contains(lowID, "pilker") || strings.Contains(baitZH, "亮片")) {
		return false
	}
	if rule.NoFishChunk && (strings.Contains(lowID, "fish_piece") || strings.Contains(baitZH, "鱼块")) {
		return false
	}
	return true
}

func baitSupportedMethods(baitID, baitZH, kind string, cat, lureForm int, rule fishBaitRule, hasRule bool) []string {
	if !baitAllowedByRule(baitID, baitZH, cat, lureForm, rule, hasRule) {
		return nil
	}
	lowID := strings.ToLower(baitID)
	lowKind := strings.ToLower(kind)
	var methods []string

	switch cat {
	case 17: // Artificial lures
		methods = append(methods, "spin", "trolling")
		if lureForm == 1 || lureForm == 2 || strings.Contains(lowID, "spin") || strings.Contains(lowID, "soturi") || strings.Contains(lowKind, "spinner") {
			methods = append(methods, "sbirolino")
		}
		if lureForm >= 5 || strings.Contains(lowID, "soft") || strings.Contains(lowID, "grub") ||
			strings.Contains(lowID, "shad") || strings.Contains(lowID, "twister") ||
			strings.Contains(lowID, "worm") || strings.Contains(lowID, "wacky") ||
			strings.Contains(lowID, "quicker") || strings.Contains(lowID, "maggot") ||
			strings.Contains(lowKind, "soft") {
			methods = append(methods, "jig", "texas", "wacky")
		}
	case 19: // Boilies, pellets, corn, foam
		isFoam := strings.Contains(lowID, "foam") || strings.Contains(lowID, "zig")
		isPopUp := strings.Contains(lowID, "pu") || strings.Contains(lowID, "pop") || strings.Contains(lowID, "float")
		if isFoam {
			methods = append(methods, "zig")
		} else if isPopUp {
			methods = append(methods, "popup", "hair", "method", "zig")
		} else {
			methods = append(methods, "hair", "method", "bottom", "loop")
		}
	case 27: // Natural baits, boilies, pellets, pop-ups, corn, foam
		isFoam := strings.Contains(lowID, "foam") || strings.Contains(lowID, "zig")
		isPopUp := strings.Contains(lowID, "_pu") || strings.Contains(lowID, "pu1") ||
			strings.Contains(lowID, "pu2") || strings.Contains(lowID, "popup") ||
			strings.Contains(lowID, "pop_up") || strings.Contains(baitZH, "浮")
		isCarpRigBait := strings.Contains(lowID, "boil") || strings.Contains(lowID, "plt_") ||
			strings.Contains(lowID, "pellet") || strings.Contains(lowID, "corn") ||
			strings.Contains(lowID, "tigernut") || strings.Contains(lowID, "potato")

		if isFoam {
			methods = append(methods, "zig")
		} else if isPopUp {
			methods = append(methods, "popup", "zig", "hair", "method")
		} else if isCarpRigBait {
			methods = append(methods, "hair", "method", "maggot")
		}

		methods = append(methods, "float")
		isHeavyLive := strings.Contains(lowID, "livefish") || strings.Contains(lowID, "baitfish") ||
			strings.Contains(lowID, "frog") || strings.Contains(lowID, "crab") ||
			strings.Contains(lowID, "fish_piece") || strings.Contains(lowID, "mussel")
		if !isHeavyLive && !isFoam && !isPopUp {
			methods = append(methods, "whip")
		}
		if strings.Contains(lowID, "maggot") || strings.Contains(lowID, "caster") ||
			strings.Contains(lowID, "worm") || strings.Contains(lowID, "corn") {
			methods = append(methods, "maggot")
		}
		if !hasRule || (!rule.FloatOnly && (len(rule.BottomAllow) == 0 || baitMatchesTokenList(lowID, baitZH, rule.BottomAllow))) {
			methods = append(methods, "bottom", "loop")
		}
	}
	return methods
}

func (e *SpotEngine) loadBaitAndMethodEvidence(db *sql.DB) (map[string][]string, map[string]map[string]bool) {
	baitsOut := map[string][]string{}
	methodsOut := map[string]map[string]bool{}
	rules := loadFishingBaitRules(e.dbPath)

	rows, err := db.Query(`
		SELECT p.fish_key, p.bait_id, COALESCE(ic.name, ''), COALESCE(ic.name_zh, ''), COALESCE(ic.kind, ''), COALESCE(d.category, 0), COALESCE(d.attrs_json, '{}')
		FROM companion_bait_fish p
		LEFT JOIN item_catalog ic ON ic.item_id = p.bait_id
		LEFT JOIN item_def d ON d.item_id = p.bait_id
		WHERE p.tier >= 1
		ORDER BY p.fish_key, p.tier DESC, p.evidence DESC
	`)
	if err != nil {
		return baitsOut, methodsOut
	}
	defer rows.Close()

	for rows.Next() {
		var fk, bid, catName, catZH, kind, attrs string
		var cat int
		if err := rows.Scan(&fk, &bid, &catName, &catZH, &kind, &cat, &attrs); err != nil {
			continue
		}
		lureForm := 0
		if attrs != "" && attrs != "{}" {
			var raw map[string]json.RawMessage
			if json.Unmarshal([]byte(attrs), &raw) == nil {
				if fRaw, ok := raw["fopbhlmkcpe"]; ok {
					var f float64
					if json.Unmarshal(fRaw, &f) == nil {
						lureForm = int(f)
					}
				}
			}
		}
		rule, hasRule := rules[fk]
		supported := baitSupportedMethods(bid, catZH, kind, cat, lureForm, rule, hasRule)
		if len(supported) == 0 && hasRule && !baitAllowedByRule(bid, catZH, cat, lureForm, rule, hasRule) {
			continue
		}
		if methodsOut[fk] == nil {
			methodsOut[fk] = map[string]bool{}
		}
		for _, m := range supported {
			methodsOut[fk][m] = true
		}

		if len(baitsOut[fk]) < 3 {
			label := baitNameDE(bid)
			if looksLikeRawID(label) {
				if strings.TrimSpace(catName) != "" && !looksLikeRawID(catName) {
					label = strings.TrimSpace(catName)
				} else {
					continue
				}
			}
			dup := false
			for _, ex := range baitsOut[fk] {
				if ex == label {
					dup = true
					break
				}
			}
			if !dup {
				baitsOut[fk] = append(baitsOut[fk], label)
			}
		}
	}
	return baitsOut, methodsOut
}
