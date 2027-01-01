# AP12 – Audit der Fangquoten & Bisskette

## 1. Technische Einordnung der „99–100 %“-Werte
- `PlaytestRollFish` ruft direkt `rollFishFromDBWithRules` auf ([playtest_bridge.go](file:///D:/DEV_ENNI/rf4_server_simulator/internal/gameserver/playtest_bridge.go#L41)).
- Diese Funktion bildet **ausschließlich die Fischauswahl nach bereits ausgelöstem Biss** ab (Stage 1–5: `applyFishPaint`, `applyBiteGates`, `applyFishHotspot`, `applyBaitRules`, `applyEnvironment`), **nicht** die vollständige Wurf-zu-Fang-Schleife!
- Deshalb bedeuten `99–100 %` bei Pose/Grund in AP11 nicht „jeder Wurf fängt sofort“, sondern „sobald ein gültiger Köder auf einem aktiven Spot liegt und ein Biss ausgelöst wird, findet der Server zu ~100 % eine passende Fischart“.

## 2. Vollständige Fang-Kette für den künftigen End-to-End-Test
Für eine realistische Fangquote pro Auswurf muss der Ablauf künftig alle Phasen getrennt ausweisen:
1. **Auswurf** (Reichweite, Clip, Spot-Zone `Core` / `Edge` / `Cold`)
2. **Wartezeit & Bisswahrscheinlichkeit** (`biteDelay` / `bitePace` inkl. Köderaktivität, Uhrzeit und Wetter)
3. **Fehlbiss / Leerwurf** (realistischer Anteil ohne gehakten Fisch)
4. **Anhieb & Drill** (Fisch gehakt → Drillbelastung gegen Rute/Schnur/Bremse → Landung vs. Aussteiger `escapes` vs. Schnurbruch `line_breaks` vs. Rutenbruch `rod_breaks`)
5. **Ergebnisverbuchung** (`catch_log`, XP, Marktverkauf / Kescher).
