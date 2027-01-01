package gameserver

import (
	"fmt"
	"math"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// proposedSkillAndRigModifier models AP16-8 (Sandbox-only evaluation, no live code modified yet):
//   - Effective category mastery (10..115%):
//       * Chat-size shift (w1->w2): +0.08% per 1% effective mastery (100% -> +8.0%, 110% -> +8.8%)
//       * Trophy (w3) relative mult: +0.25% per 1% effective mastery (100% -> +25.0%, 110% -> +27.5%)
//       * Super-Trophy (w4) rel mult: +0.15% per 1% own mastery (0..100% -> up to +15.0%)
//   - Own invested rig skill points (0..3):
//       * -2.5% G1->G2 per pt (3/3 -> -7.5%)
//       * +0.50 pp Trophy (w3) per pt (3/3 -> +1.50 pp)
//       * +0.02 pp Super-Trophy (w4) per pt (3/3 -> +0.06 pp)
//   - Rod/reel rig skill bonuses (+1..+3 -> total 4, 5, 6):
//       * -1.5% G1->G2 per +1 bonus (+3 -> -4.5%)
//       * +0.25 pp Trophy (w3) per +1 bonus (+1 -> +0.25 pp, +2 -> +0.50 pp, +3 -> +0.75 pp)
//       * +0.00 pp Super-Trophy (strictly reserved for own invested skill points)
func applyProposedAP168SkillAndRod(ownMasteryPct, gearMasteryPct float64, ownRigPts, gearRigPts int64, w1, w2, w3, w4 *float64) {
	effMastery := clampFloat(ownMasteryPct+gearMasteryPct, 0, 120)
	ownMastery := clampFloat(ownMasteryPct, 0, 100)

	// 1. Category mastery progression (active even in Daily mode)
	if *w1 > 0 && effMastery > 0 {
		shift := *w1 * (0.0008 * effMastery)
		*w1 -= shift
		*w2 += shift
	}
	*w3 *= 1.0 + 0.0025*effMastery
	*w4 *= 1.0 + 0.0015*ownMastery

	// 2. Own rig points (0..3) + rod rig bonus (+1..+3 -> 4..6)
	if ownRigPts > 3 {
		ownRigPts = 3
	}
	if gearRigPts > 3 {
		gearRigPts = 3
	}
	total := *w1 + *w2 + *w3 + *w4
	if ownRigPts > 0 {
		fp := float64(ownRigPts)
		if *w1 > 0 {
			shift := *w1 * (0.025 * fp)
			*w1 -= shift
			*w2 += shift
		}
		tAdd := total * (0.0050 * fp)
		sAdd := total * (0.0002 * fp)
		deduct := math.Min(*w1, tAdd+sAdd)
		*w1 -= deduct
		*w3 += tAdd
		*w4 += sAdd
	}
	if gearRigPts > 0 {
		fg := float64(gearRigPts)
		if *w1 > 0 {
			shift := *w1 * (0.015 * fg)
			*w1 -= shift
			*w2 += shift
		}
		tAdd := total * (0.0025 * fg)
		deduct := math.Min(*w1, tAdd)
		*w1 -= deduct
		*w3 += tAdd
	}
}

func TestAP16SkillAndRodBonusSandbox(t *testing.T) {
	const N = 2500
	rng := rand.New(rand.NewSource(168))

	simulate := func(ownM, gearM float64, ownPts, gearPts int64) (smallPct, chatPct, trophPct, superPct float64) {
		var c1, c2, c3, c4 int
		for i := 0; i < N; i++ {
			// Realistic active-spot freshwater base distribution (Daily/Active mix)
			w1, w2, w3, w4 := 25.0, 71.5, 3.2, 0.30
			applyProposedAP168SkillAndRod(ownM, gearM, ownPts, gearPts, &w1, &w2, &w3, &w4)
			tot := w1 + w2 + w3 + w4
			p := rng.Float64() * tot
			switch {
			case p < w1:
				c1++
			case p < w1+w2:
				c2++
			case p < w1+w2+w3:
				c3++
			default:
				c4++
			}
		}
		fn := float64(N)
		return float64(c1) * 100 / fn, float64(c2) * 100 / fn, float64(c3) * 100 / fn, float64(c4) * 100 / fn
	}

	type row struct {
		Label string
		OwnM  float64
		GearM float64
		OwnP  int64
		GearP int64
	}
	bologRows := []row{
		{"10% Posenfischen · 0 Pkt.", 10, 0, 0, 0},
		{"30% Posenfischen · 0 Pkt.", 30, 0, 0, 0},
		{"50% Posenfischen · 0 Pkt.", 50, 0, 0, 0},
		{"70% Posenfischen · 0 Pkt.", 70, 0, 0, 0},
		{"90% Posenfischen · 0 Pkt.", 90, 0, 0, 0},
		{"100% Posenfischen · 0 Pkt.", 100, 0, 0, 0},
		{"100% Posenfischen · 1 Pkt. Bolo", 100, 0, 1, 0},
		{"100% Posenfischen · 2 Pkt. Bolo", 100, 0, 2, 0},
		{"100% Posenfischen · 3 Pkt. Bolo (Max eigen)", 100, 0, 3, 0},
		{"100% +10% Rute (110%) · 3 Pkt. +1 Bolo (4 Pkt.)", 100, 10, 3, 1},
		{"100% +10% Rute (110%) · 3 Pkt. +2 Bolo (5 Pkt.)", 100, 10, 3, 2},
		{"100% +10% Rute (110%) · 3 Pkt. +3 Bolo (6 Pkt.)", 100, 10, 3, 3},
	}

	methodRows := []row{
		{"Stipprute (Einfache Pose) · 50% / 0 Pkt.", 50, 0, 0, 0},
		{"Stipprute (Einfache Pose) · 100% / 3+2 Pkt.", 100, 0, 3, 2},
		{"Grundrute (Schlaufenmontage) · 50% / 0 Pkt.", 50, 0, 0, 0},
		{"Grundrute (Schlaufenmontage) · 100% +10% / 3+2 Pkt.", 100, 10, 3, 2},
		{"Karpfenrute (Haar/Chod) · 50% / 0 Pkt.", 50, 0, 0, 0},
		{"Karpfenrute (Haar/Chod) · 100% +10% / 3+3 Pkt.", 100, 10, 3, 3},
		{"Spinnrute (Jig-Montage) · 50% / 0 Pkt.", 50, 0, 0, 0},
		{"Spinnrute (Jig-Montage) · 100% +10% / 3+2 Pkt.", 100, 10, 3, 2},
		{"Meeresrute (Pilker/Jig) · 50% / 0 Pkt.", 50, 0, 0, 0},
		{"Meeresrute (Pilker/Jig) · 100% +10% / 3+2 Pkt.", 100, 10, 3, 2},
	}

	var sb strings.Builder
	sb.WriteString("# AP16-8 – Konzept & Sandbox-Auswertung: Skillprozente, Skillpunkte & Rutenboni\n\n")
	sb.WriteString(fmt.Sprintf("**Stichprobe:** `N = %d` Würfe je Konfiguration · **Status:** 📋 Sandbox-Vorschlag (vorgemerkt in AP16-8)\n\n", N))
	sb.WriteString("---\n\n## 1. Vorgeschlagene Bemessungs-Formel (AP16-8)\n\n")
	sb.WriteString("- **Kategorie-Mastery (`10 % – 100 %` + Rutenbonus bis `110–115 %`, greift immer):**\n")
	sb.WriteString("  - **Klein → Chatgröße (`w1 → w2`):** `+0,08 %` je `1 %` effektiver Mastery (`100 %` = `+8,0 %`, `110 %` = `+8,8 %`).\n")
	sb.WriteString("  - **Trophäe (`w3`):** `+0,25 %` *relativ* je `1 %` effektiver Mastery (`100 %` = `+25,0 %`, `110 %` = `+27,5 %`).\n")
	sb.WriteString("  - **Supertrophäe (`w4`):** `+0,15 %` *relativ* je `1 %` eigener Mastery (`100 %` = `+15,0 %`).\n")
	sb.WriteString("- **Eigene Montage-Skillpunkte (`0..3`):** Je Punkt `-2,5 %` Klein→Chat, **`+0,50` pp Trophy**, **`+0,02` pp Super-Trophy**.\n")
	sb.WriteString("- **Ruten-Montageboni (`+1..+3` → Gesamtstufe `4, 5, 6`):** Je `+1` Bonus `-1,5 %` Klein→Chat und **`+0,25` pp Trophy** (`+3`-Bolognese-Rute = `+0,75` pp Trophy extra; `0,00` pp Super-Trophy).\n\n")

	sb.WriteString("---\n\n## 2. Sandbox-Tabelle: Posenfischen & Bolognese-Montage (`10 %` bis `110 %` + `0–6` Punkte)\n\n")
	sb.WriteString("| Konfiguration | Kleinfisch (`w1`) | Chatgröße (`w2`) | Trophäe (`w3`) | Supertrophäe (`w4`) |\n")
	sb.WriteString("| :--- | ---: | ---: | ---: | ---: |\n")
	for _, r := range bologRows {
		s1, s2, s3, s4 := simulate(r.OwnM, r.GearM, r.OwnP, r.GearP)
		sb.WriteString(fmt.Sprintf("| %s | %.1f%% | %.1f%% | **%.2f%%** | %.2f%% |\n", r.Label, s1, s2, s3, s4))
	}

	sb.WriteString("\n---\n\n## 3. Sandbox-Vergleich über alle Rutenarten & Angelmethoden\n\n")
	sb.WriteString("| Rutenart & Methode | Kleinfisch (`w1`) | Chatgröße (`w2`) | Trophäe (`w3`) | Supertrophäe (`w4`) |\n")
	sb.WriteString("| :--- | ---: | ---: | ---: | ---: |\n")
	for _, r := range methodRows {
		s1, s2, s3, s4 := simulate(r.OwnM, r.GearM, r.OwnP, r.GearP)
		sb.WriteString(fmt.Sprintf("| %s | %.1f%% | %.1f%% | **%.2f%%** | %.2f%% |\n", r.Label, s1, s2, s3, s4))
	}

	outPath := filepath.Join("..", "..", "reports", "ap16", "AP16_SKILL_UND_RUTENBONI_SANDBOX_BERICHT.md")
	if err := os.WriteFile(outPath, []byte(sb.String()), 0o644); err != nil {
		t.Fatalf("write report: %v", err)
	}
	t.Logf("Wrote %s (%d bytes)", outPath, sb.Len())
}
