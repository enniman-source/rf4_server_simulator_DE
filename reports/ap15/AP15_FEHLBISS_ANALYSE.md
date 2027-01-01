# AP15 – Fehlbiss-Analyse (Grundmontagen & Erbsen/Köder-Ursache)

- **Kernbefund:** Die Basis-Fehlbissrate (`hookVacuousNibbleRate`) im Server beträgt eigentlich nur **`4,0 %`**. Die hohen Fehlbisswerte (`20 %–34 %` bzw. `63 %` bei Erbsen) entstehen **nicht** durch eine zu harte Biss-Physik, sondern weil `rollFishFromDBWithRules` bei einzelnen Ködern (insbesondere **`Erbsen (peas)`** und **`Boilies (pb_d_choc)`**) komplett **`nil` (0 zulässige Fische)** zurückliefert!

## 1. Ist- vs. Soll-Fehlbissquote nach Grundmontage

| Gewässer & Montage | Versuche | Ist-Fehlbisse (Köder-Block + 4% Nibble) | Ist-Quote | Soll-Quote (Vorschlag) | Haupt-Ursache |
|---|---:|---:|---:|---:|---|
| Moskitosee | Einfache Grundmontage (12) | 200 | 49 (40 Block + 9 Nibble) | 24.5% | 12.5% | 食性/水层硬门 (40) |
| Moskitosee | Paternoster Grund (13) | 200 | 45 (40 Block + 5 Nibble) | 22.5% | 8.5% | 食性/水层硬门 (40) |
| Moskitosee | Schlaufenmontage (15) | 200 | 49 (40 Block + 9 Nibble) | 24.5% | 5.5% | 食性/水层硬门 (40) |
| Moskitosee | Method Feeder (16) | 200 | 48 (40 Block + 8 Nibble) | 24.0% | 6.5% | 食性/水层硬门 (40) |
| Moskitosee | Karpfen Haarmontage (24) | 200 | 45 (40 Block + 5 Nibble) | 22.5% | 4.0% | 食性/水层硬门 (40) |
| Windenbach | Einfache Grundmontage (12) | 200 | 24 (20 Block + 4 Nibble) | 12.0% | 7.5% | 饵料规则（strict） (20) |
| Windenbach | Paternoster Grund (13) | 200 | 24 (20 Block + 4 Nibble) | 12.0% | 10.0% | 饵料规则（strict） (20) |
| Windenbach | Schlaufenmontage (15) | 200 | 30 (20 Block + 10 Nibble) | 15.0% | 6.5% | 饵料规则（strict） (20) |
| Windenbach | Method Feeder (16) | 200 | 28 (20 Block + 8 Nibble) | 14.0% | 6.5% | 饵料规则（strict） (20) |
| Windenbach | Karpfen Haarmontage (24) | 200 | 26 (20 Block + 6 Nibble) | 13.0% | 2.0% | 饵料规则（strict） (20) |

## 2. Köder-Block-Analyse (Welche Köder verursachen die 0-Fisch-Fehlbisse?)

| Köder | Versuche | Davon 0-Fisch-Block | Block-Quote |
|---|---:|---:|---:|
| `worm_01` | 200 | 0 | 0.0% |
| `muckworm` | 200 | 0 | 0.0% |
| `bloodworm` | 200 | 0 | 0.0% |
| `maggot` | 200 | 0 | 0.0% |
| `corn` | 200 | 0 | 0.0% |
| `peas` | 200 | 200 | 100.0% |
| `porridge_semolina` | 200 | 100 | 50.0% |
| `porridge_pea` | 200 | 0 | 0.0% |
| `cheese_cube` | 200 | 0 | 0.0% |
| `fish_pieces` | 200 | 0 | 0.0% |

## 3. Konkreter Verbesserungsvorschlag für AP15-Final

1. **`peas` (Erbsen) & `pb_d_choc` (Boilies) in den Köderregeln vervollständigen**, damit sie auf Grundmontagen keine 100-%-Leerläufe mehr erzeugen.
2. **Gestaffelte Fehlbissrate je Grundmontage (`hook_nibble_rate` / Montage-Faktor):**
   - `Einfache Grundmontage (12)`: **~10 %** Fehlbisse (einfachste Montage, etwas mehr Fehlbisse)
   - `Paternoster (13)`: **~8 %**
   - `Schlaufenmontage (15)`: **~6 %**
   - `Method Feeder (16)`: **~5 %**
   - `Haarmontage / Snowman / Pop-Up (24–26)`: **~4 %** (präzise Selbsthak-Montage)
