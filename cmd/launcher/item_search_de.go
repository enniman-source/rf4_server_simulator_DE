package main

import (
	_ "embed"
	"encoding/json"
	"strings"
	"sync"

	"rf4server/internal/i18n"
)

//go:embed de_items.json
var deItemsJSON []byte

type deItemDictEntry struct {
	Name  string `json:"n"`
	Event string `json:"e,omitempty"`
}

var (
	deItemDictOnce sync.Once
	deItemDict     map[string]deItemDictEntry
)

func getDEItemDict() map[string]deItemDictEntry {
	deItemDictOnce.Do(func() {
		m := make(map[string]deItemDictEntry, 17000)
		_ = json.Unmarshal(deItemsJSON, &m)
		deItemDict = m
	})
	return deItemDict
}

type itemAttrsMeta struct {
	RodOrReelType int `json:"fopbhlmkcpe"`
}

func classifyItemTags(id string, cat int, kind, brand, attrsJSON, nameDE string) (categoryTag, eventTag string) {
	var meta itemAttrsMeta
	if strings.TrimSpace(attrsJSON) != "" {
		_ = json.Unmarshal([]byte(attrsJSON), &meta)
	}
	lowID := strings.ToLower(id)
	lowName := strings.ToLower(nameDE)

	switch cat {
	case 3:
		switch meta.RodOrReelType {
		case 3:
			categoryTag = "Stipprute"
		case 4:
			categoryTag = "Bologneserute"
		case 5:
			categoryTag = "Matchrute"
		case 1, 12:
			categoryTag = "Spinnrute"
		case 2:
			categoryTag = "Baitcastrute"
		case 9, 10, 11:
			if strings.Contains(lowID, "feeder") || strings.Contains(lowID, "picker") {
				categoryTag = "Feederrute"
			} else {
				categoryTag = "Grundrute"
			}
		case 15, 16:
			categoryTag = "Meeresrute"
		default:
			categoryTag = "Angelrute"
		}
	case 6:
		switch meta.RodOrReelType {
		case 1:
			categoryTag = "Stationärrolle"
		case 2:
			categoryTag = "Baitcastrolle"
		case 3:
			categoryTag = "Multirolle"
		default:
			categoryTag = "Angelrolle"
		}
	case 55:
		switch {
		case strings.Contains(lowName, "posen") || strings.Contains(lowID, "float") || strings.Contains(lowID, "waggler"):
			categoryTag = "Set · Posen"
		case strings.Contains(lowName, "spinner") || strings.Contains(lowName, "blinker") || strings.Contains(lowName, "kunstköder") || strings.Contains(lowID, "lure") || strings.Contains(lowID, "spinner") || strings.Contains(lowID, "jig"):
			categoryTag = "Set · Kunstköder"
		case strings.Contains(lowName, "schnur") || strings.Contains(lowID, "mono") || strings.Contains(lowID, "line"):
			categoryTag = "Set · Schnur"
		case strings.Contains(lowName, "köder") || strings.Contains(lowID, "bait"):
			categoryTag = "Set · Köder"
		case strings.Contains(lowName, "feeder") || strings.Contains(lowID, "feeder") || strings.Contains(lowID, "spin") || strings.Contains(lowID, "cast"):
			categoryTag = "Set · Angelset"
		default:
			categoryTag = "Set / Geschenk"
		}
	case 11:
		categoryTag = "Angelschnur"
	case 12:
		categoryTag = "Haken"
	case 17:
		categoryTag = "Kunstköder"
	case 27:
		categoryTag = "Naturköder"
	case 28:
		categoryTag = "Pose"
	case 35, 41:
		categoryTag = "Zubehör"
	case 39:
		categoryTag = "Gewässer-Ticket"
	}

	// 1. Explicit anniversary schnur boxes (Pomor-branded anniversary boxes).
	switch lowID {
	case "pom_mono_box":
		eventTag = "Event 7 Jahre"
	case "pom_mono_box_8":
		eventTag = "Event 8 Jahre"
	case "pom_mono_box_g":
		eventTag = "Event 9 Jahre"
	}

	// 2. Two Weihnachtsmarkt stands (Pomor stand + NY Bazaar food/box stand).
	if eventTag == "" && (strings.EqualFold(kind, "ny_bazaar") || strings.EqualFold(kind, "pomor") || strings.Contains(lowID, "ny_bazaar") || strings.HasPrefix(lowID, "pomor_") || strings.HasPrefix(lowID, "pom_")) {
		eventTag = "Weihnachtsmarktstand"
	}

	// 3. Dictionary event tags (Weihnachten/Neujahr vs. 5..9 Jahre Geburtstag).
	if eventTag == "" {
		if d, ok := getDEItemDict()[id]; ok && d.Event != "" {
			if d.Event == "Weihnachten" {
				eventTag = "Event Weihnachten / Neujahr"
			} else {
				eventTag = "Event " + d.Event
			}
		}
	}

	// 4. Fallback pattern matching for unannotated anniversary & NY/Xmas items.
	if eventTag == "" {
		all := strings.ToLower(id + " " + kind + " " + brand + " " + nameDE)
		switch {
		case strings.Contains(all, "9-year") || strings.Contains(all, "9-anniv") || strings.Contains(all, "9ann") || strings.Contains(all, "_9y") || strings.Contains(all, "-9y") || strings.Contains(all, " 9y") || strings.Contains(all, "9year"):
			eventTag = "Event 9 Jahre"
		case strings.Contains(all, "8-year") || strings.Contains(all, "8aniv") || strings.Contains(all, "_8y") || strings.Contains(all, "-8y") || strings.Contains(all, " 8y") || strings.Contains(all, "super 8") || strings.Contains(all, "8year"):
			eventTag = "Event 8 Jahre"
		case strings.Contains(all, "7-year") || strings.Contains(all, "sup7y") || strings.Contains(all, "_7y") || strings.Contains(all, "-7y") || strings.Contains(all, " 7y") || strings.Contains(all, "7yr") || strings.Contains(all, "super 7") || strings.Contains(all, "7year"):
			eventTag = "Event 7 Jahre"
		case strings.Contains(all, "6-year") || strings.Contains(all, "6anni") || strings.Contains(all, "6-anv") || strings.Contains(all, "6-ann") || strings.Contains(all, "_6ann") || strings.Contains(all, "_6y") || strings.Contains(all, "-6y") || strings.Contains(all, " 6y") || strings.Contains(all, "6year"):
			eventTag = "Event 6 Jahre"
		case strings.Contains(all, "5-year") || strings.Contains(all, "5ann") || strings.Contains(all, "_5y") || strings.Contains(all, "-5y") || strings.Contains(all, "5year"):
			eventTag = "Event 5 Jahre"
		case strings.Contains(all, "_ny2") || strings.Contains(all, "_nye") || strings.Contains(all, "christmas") || strings.Contains(all, "hny") || strings.Contains(all, "pryanik") || strings.Contains(all, "lim_ny") || strings.Contains(all, "weihnacht") || strings.Contains(all, "neujahr") || strings.Contains(all, "winter tale") || strings.Contains(all, "snowflake") || strings.Contains(all, "hotbev_set") || strings.Contains(all, "gift_bag_ny") || strings.Contains(all, "ny_202"):
			eventTag = "Event Weihnachten / Neujahr"
		}
	}
	return categoryTag, eventTag
}

func resolveLauncherItemMeta(id string, cat int, kind, brand, attrsJSON string, deNames, enNames map[string]string) (nameDE, categoryTag, eventTag, hay string) {
	dict := getDEItemDict()
	if d, ok := dict[id]; ok && strings.TrimSpace(d.Name) != "" {
		nameDE = strings.TrimSpace(d.Name)
	}
	if nameDE == "" || nameDE == id {
		lbl := rewardItemLabelDE(id)
		if lbl != id {
			nameDE = lbl
		}
	}
	if nameDE == "" || nameDE == id {
		if n := strings.TrimSpace(deNames[id]); n != "" && !containsCJK(n) {
			nameDE = n
		} else if n := strings.TrimSpace(enNames[id]); n != "" && !containsCJK(n) {
			nameDE = n
		} else {
			nameDE = id
		}
	}

	brandDE := ""
	if b, ok := dict[brand]; ok && b.Name != "" {
		brandDE = b.Name
	}
	kindDE := ""
	if k, ok := dict[kind]; ok && k.Name != "" && cat != 6 {
		kindDE = k.Name
	}

	categoryTag, eventTag = classifyItemTags(id, cat, kind, brand, attrsJSON, nameDE)

	var sb strings.Builder
	sb.WriteString(strings.ToLower(id))
	sb.WriteByte(' ')
	sb.WriteString(strings.ToLower(nameDE))
	sb.WriteByte(' ')
	sb.WriteString(strings.ToLower(kind))
	sb.WriteByte(' ')
	sb.WriteString(strings.ToLower(brand))
	if brandDE != "" {
		sb.WriteByte(' ')
		sb.WriteString(strings.ToLower(brandDE))
	}
	if kindDE != "" {
		sb.WriteByte(' ')
		sb.WriteString(strings.ToLower(kindDE))
	}
	if categoryTag != "" {
		sb.WriteByte(' ')
		sb.WriteString(strings.ToLower(categoryTag))
	}
	if eventTag != "" {
		sb.WriteString(" event ")
		sb.WriteString(strings.ToLower(eventTag))
		switch {
		case eventTag == "Weihnachtsmarktstand":
			sb.WriteString(" weihnachtsmarktstand weihnachtsmarkt x-mas xmas weihnachten weihnachtsevent")
		case strings.Contains(eventTag, "Weihnachten"):
			sb.WriteString(" weihnachten weihnachtsevent neujahr neujahrsevent x-mas xmas")
		default:
			sb.WriteString(" geburtstag geburtstagsevent jubiläum jahresevent anniversary")
		}
	}
	if cat == 55 {
		sb.WriteString(" sets set geschenk geschenkpackung paket")
	}
	if cat == 3 && categoryTag == "Stipprute" {
		sb.WriteString(" stippe stipprute stippruten tele")
	}
	if en := strings.TrimSpace(enNames[id]); en != "" && !containsCJK(en) {
		sb.WriteByte(' ')
		sb.WriteString(strings.ToLower(en))
	}
	hay = sb.String()
	_ = i18n.ItemName
	return nameDE, categoryTag, eventTag, hay
}

func expandSearchQueries(raw string) []string {
	q := strings.ToLower(strings.TrimSpace(raw))
	if q == "" {
		return nil
	}
	out := []string{q}
	add := func(s string) {
		for _, ex := range out {
			if ex == s {
				return
			}
		}
		out = append(out, s)
	}
	if strings.Contains(q, "alpha") {
		add(strings.ReplaceAll(q, "alpha", "alfa"))
	}
	if strings.Contains(q, "alfa") {
		add(strings.ReplaceAll(q, "alfa", "alpha"))
	}
	if strings.Contains(q, "v-lara") {
		add(strings.ReplaceAll(q, "v-lara", "velara"))
	}
	if strings.Contains(q, "vlara") {
		add(strings.ReplaceAll(q, "vlara", "velara"))
	}
	if strings.Contains(q, "velara") {
		add(strings.ReplaceAll(q, "velara", "v-lara"))
	}
	if strings.Contains(q, "xmas") {
		add(strings.ReplaceAll(q, "xmas", "x-mas"))
		add(strings.ReplaceAll(q, "xmas", "weihnachtsmarkt"))
	}
	if strings.Contains(q, "x-mas") {
		add(strings.ReplaceAll(q, "x-mas", "weihnachtsmarkt"))
	}
	return out
}

func matchesAnySearchQuery(hay string, queries []string) bool {
	for _, q := range queries {
		if strings.Contains(hay, q) {
			return true
		}
	}
	return false
}

func itemSearchPriority(nameDE, id string, cat int, queries []string) int {
	lowName := strings.ToLower(nameDE)
	lowID := strings.ToLower(id)
	score := 0
	// Prefer primary gear & sets (rods, reels, gift sets) over spare parts (knobs, spools, gears).
	switch cat {
	case 3, 6, 55:
		score += 40
	case 11, 12, 17, 27, 28, 39:
		score += 20
	}
	if strings.HasPrefix(lowID, "knobs_") || strings.HasPrefix(lowID, "rgm_") || strings.HasPrefix(lowID, "blg_spool_") || strings.HasPrefix(lowID, "zmn_spool_") || strings.HasPrefix(lowID, "rodblank_") || strings.HasPrefix(lowID, "handle_") {
		score -= 30
	}
	for _, q := range queries {
		if strings.HasPrefix(lowName, q) || strings.HasPrefix(lowID, q) {
			score += 25
			break
		}
		if strings.Contains(lowName, q) {
			score += 10
			break
		}
	}
	return score
}
