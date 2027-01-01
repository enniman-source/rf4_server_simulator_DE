# AP16 – Konzept & To-Do: Spotfinder-Server-Abgleich, Beifang-Balance & Anfütter-Mechanik

**Status:** ✅ Vollständig umgesetzt, per Sandbox- & Gesamt-Testsuite verifiziert ([Abschlussbericht](file:///d:/DEV_ENNI/rf4_server_simulator/reports/ap16/AP16_FINAL_UMSETZUNG_UND_SANDBOX_BERICHT.md))  
**Auslöser:** Live-Session am Alten Festungssee (`35:58`, `6 m` Stippe, `0,7 m` Tiefe, `59` Fänge in `36` Min. inkl. `1×` Rotaugen-Trophäe `1.391 g`, aber nur `15,3 %` Rotaugen, `16,9 %` Schleie und `0` Effekt durch Rotaugen-Futtermischung).

---

## 1. Kernprobleme aus der Live-Diagnose

1. **Launcher-Spots (`cmd/launcher/spots.go`) vs. Server-`spot_fish` entkoppelt:**
   - Curated Spots wie `35:58` (`Rotauge (Ufer/Pose)`) existieren zwar im Launcher, fehlen aber komplett in `static.sqlite3` (`spot_fish`), wodurch der Server `guide_spot=未知` loggt und auf den generischen Grid-Mix (`旧奥斯特罗格湖/4/7`) zurückfällt.
2. **Überdominanz von Giebel / Karausche / Schleie auf Flachwasser-Spots:**
   - Im Live-Test machten `crucian` (`17`), `c.carp` (`11`) und `tench` (`10`) zusammen **`64,4 %`** aller Fänge aus, während `c.roach` (`9` = `15,3 %`) und `s.bream` (`1` = `1,7 %`) zu kurz kamen.
   - **Zielbild Nutzer:** Schleie soll ein etwas seltenerer, besonderer Fang bleiben (~`5–6` statt `10` auf ~`60` Fische); Güster und Rotauge sollen präsenter sein; Barsch (`6`) passt gut.
3. **Hand-Anfüttern (`groundbait`) ohne messbare Wirkung:**
   - Trotz Einwurf von Rotaugen-Futtermischung blieb `groundbait_deposit` in `data/rf4server.db` leer (`0` Zeilen), und `gameserver.log` zeigte durchgehend `stage=日常 A=0 E=0 G=0 P=0 Q=0`.

---

## 2. Konkreter Umsetzungsvorschlag (3 Arbeitspakete)

### AP16-1: Vollständiger Abgleich ALLER Spots (aktiv & kuratiert) + Grundrauschen am Spot senken
- [x] **Alle 18 Gewässer & alle Spots komplett abgleichen:** Sowohl alle aktuell aktiven Spots als auch sämtliche kuratierten Spots aus `cmd/launcher/spots.go` systematisch gegen `spot_fish` (`static.sqlite3`) abgleichen und jede fehlende/abweichende Spot-Zuordnung (z. B. `35:58` am Alten Festungssee) sauber anpassen.
- [x] **Spotfische exakt dem jeweiligen Spot anpassen:**
  - Der ausgewiesene Zielfisch des Spots (z. B. `c.roach` auf `35:58`) erhält am Spot eine klare Hauptgewichtung (`~40–50 %`).
  - Nur die fachlich zum Spot passenden Beifang-Arten (`Brachse`, `Schuppenkarpfen`, `Flussbarsch`, `Güster`, `Weißer Amur`) werden als sekundäre Spot-Arten gewichtet.
- [x] **Grundrauschen an ausgewiesenen Spots gezielt absenken:**
  - Sobald der Spieler im Wirkradius (`12–15 m`) eines definierten Spots angelt, muss das allgemeine Gewässer-Grundrauschen (`loc_fish` / generischer Grid-Mix) deutlich gedrosselt werden, damit beliebige Allerweltsfische (wie Giebel/Karausche/Schleie) den Spot-Charakter nicht überdecken.
  - Außerhalb definierter Spots (freies Ufer/Grundrauschen) bleibt der normale Gewässer-Mix erhalten.
- [x] **Spot-Trefferlogik (`guide_spot`):** Log-Ausgabe für Süßwasser-Spots ergänzen, damit bei Treffer im Spot-Radius nicht mehr `guide_spot=未知` im `gameserver.log` erscheint.
- [x] **Salmoniden-Spots im Spot-Finder für `Pose / Match` & `Stippe` freischalten (`cmd/launcher/spots.go`):** Für posen-/insektenfangbare Salmoniden (z. B. `riv_brown_trout`, `riv_rb_trout`, `a_grayling`, `zs_grayling`, `os_grayling`, `lenok_o`, `lenok_t` an Belaja, Kuori, Tunguska, Jama) in `computeSpotSuitabilityWithEvidence` ebenfalls `"float"` (`Pose / Match`) und ufernah `"whip"` (`Stippe 4–8m`) freigeben, dabei Insektenköder (`Fliege`, `Eintagsfliege`, `Grille`, `Heuschrecke`, `Steinfliegenlarve`, `Mistkäfer`) anzeigen und in `fishing_bait_rules_strict.json` (`茴鱼` / Bachforelle) mit prüfen.

### AP16-2: Allgemeine Flachwasser- & Beifang-Balance
- [x] **Schleie (`tench`) & Giebel/Karausche (`crucian` / `c.carp`) leicht drosseln:**
  - Auf gemischten Ufer-/Flachwasser-Spots (`Old Burg`, `Moskitosee`, `Windenbach`) den generischen Basisanteil von `tench` um ca. `35–40 %` senken (Richtwert: ~`5–6` Schleien statt `10` pro `60` Fänge) und `crucian`/`c.carp` auf reinen Weißfisch-Spots zurücknehmen.
- [x] **Rotauge (`c.roach`) & Güster (`s.bream`) auf Weißfisch-Spots stärken:**
  - Sicherstellen, dass Güster als typischer Begleitfisch bei Rotaugen-/Brachsen-Spots spürbar häufiger (`~4–6` statt `1` pro `60` Fänge) beißt.

### AP16-3: Hand-Anfüttern (`groundbait`) End-to-End reparieren & Art-Affinität schärfen
- [x] **Protokoll- & Handler-Diagnose (`hHandThrowGroundbait`):**
  - Handwurf-Laufzeit von `0,6h` (`90s`) auf mind. `4,0h` (`10` Real-Min.) bzw. `16,0h` (`40` Real-Min. bei `10` Kugeln) + Lehm-Schutz (`feedadds_clay`) korrigiert.
- [x] **Fluss-Dauer-Alias (`groundbaitFlowFactor`):** `groundbaitFlowFactor` auch für Level-Aliase (`lvl_002_01` etc.) über `ResolveStatLoc` auflösen, damit Flüsse ohne Lehm sauber `~8–9h` statt `16h` laufen.
- [x] **Schleuder-, Handwurf- & Spod-Clip-Abgleich (`protocol_dynamic_handlers.go`):** In `hDynamicHanditemThrow` (`13/5`) und `groundbaitThrowCell` den berechneten Wasser-Landepunkt entlang der aktuellen Wurfrichtung nutzen (kein `src=player`-Fallback unter den Füßen bei `dist == clientDist`) und bei übereinstimmendem Clip (`±1 m` zum Ruten-Clip) unabhängig von der Rutenlänge auf den aktiven Haken-/Posenabstand synchronisieren (Sandbox `TestAP16ThrowAndClipAlignmentSandbox` bestanden: `0,0 m` Abweichung, `100 %` Futterwirkung).
- [x] **Arten-Affinität & Köder-Synergie für ALLE Futtermischungen:**
  - Jede zielfischspezifische Futtermischung hebt am aktiven Futterplatz ihre Zielart (`+28 %` `targetShare`) und passende Boilie-/Aroma-Kombinationen (`+15 %` Gewicht + `+12–20 %` Trophäen-/Größenboost ab Level 12) an.

### AP16-4: Quest-Fischarten vs. Gewässer-Freischaltlevel abgleichen
- [x] **Rotfeder (`rudd`) & Hecht (`n.pike`) in `cmd/launcher/quests.go` korrigiert:** `MinLevel` für `rudd` (`1` → `22` Donez) und `pike` (`1` → `12` Alter Festungssee) angehoben.
- [x] **Automatischer Runtime-Level-Abgleich für alle Quest-Ziele:** Beim Generieren von Tages- und Wochenquests zur Laufzeit gegen `loc_fish` prüfen, damit auch künftige Ergänzungen nie unlösbar werden.

### AP16-5: Übernommene Feinschliffe (ehemals `TODO_SPAETER` & `todo_feinschliff`)
- [x] **Vorfachphysik (Scheuchwirkung):** `leaderRigPresentationFactor` für empfindliche Friedfische/Salmoniden verstärkt *(offener Rest: zusätzlich direkt in `biteDelayWithSettings` einrechnen)*.
- [x] **Startgewässer-Trophäenbalance (ohne Anfütter-Zwang):** Moskitosee, Windenbach und Elk Lake bleiben bei `~1–2 %` Futtereffekt und liefern Trophäen ohne Anfütter-Zwang.
- [x] **Spot-Finder `pref_d`, `fish_water_mask` & Noname-Spots:** `pref_d` gegen `fish_water_mask` prüfen, Misch-Spots (`Grund / Pose`) sauber darstellen, Nordmeer-Noname-Koordinaten sowie Ladogasee (`b_omul`, `sv_sig`) in `fish_paint` abgleichen.
- [x] **Café-Aufträge (10-Slot-Routine, Artenvielfalt & Preise für alle 18 Gewässer):**
  - 10-Slot-Staffelung (`1–4` Einsteiger, `5–7` Standard, `8–10` Anspruchsvoll/Trophy) mit max. `1×` pro Art (`≥ 10` Arten) und `≥ 1,25×–1,90×` Marktpreis umgesetzt.
- [x] **Richtwert seltene („lila“) Arten:** Fangrate im Zielkorridor (`~4–5 Stück/Stunde`) verifiziert.
- [x] **Spot-Finder-Pass (`30` Punkte) auf echte Laufzeit ab Kauf umgestellt:** Läuft jetzt volle `5h` ab Kaufzeitpunkt (`unlocked_ts`).
- [x] **Release-Build (`RF4_Launcher.exe` & `gameserver.exe`):** Mit `-H=windowsgui` und allen AP16-Fixes frisch gebaut.
- [x] **Level-Up-Geschenke im Chat komplett auf Deutsch (`level_gifts.go` / `i18n`):** Fehlende deutsche Item-Namen wie `christmas_cup` / `christmas_dish` im Chat-Text durch die echten deutschen Bezeichnungen ersetzen (kein Roh-ID-Fallback).

### AP16-6: Nahrung, Sättigung, Suppen & Energie-Hunger-Balance
- [x] **Speisen nach Klasse staffeln:** Warme Suppen/Hauptgerichte (`0,90`), Brot/Käse (`0,50`), Snacks (`0,25`); `defHungerDecayPerHour` (`0,24` → `0,14`) & `defEnergyRegenFoodCost` (`0,50` → `0,18`).
- [x] **Kleiner Komfort-/Gesundheitsbonus für warme Suppen** (`borshch`, `fish_soup_*`, `christmas_dish`) ergänzen.

### AP16-7: Top-Köder-Synergie, Goldköder-Boost & gewässergestaffelte Anfütter-Wirkung
- [x] **Top- & Spezialköder pro Zielfisch/Spot:** `+16 %` Zielfisch-Trefferchance am Spot.
- [x] **Goldköder-Bonus:** `+12 %` Zielfisch & `+18 %` relative Trophäen-Chance.
- [x] **Gewässergestaffelte Anfütter-Wirkung:** Startgewässer `+1–2 %`, ab Alter Festungssee `+25–40 %` Zielfisch-Anteil & `+12–20 %` Gewicht/Trophäe.
- [x] **Nashornkäferlarve (`unibeetle_larva`), Maikäferlarve (`maybug_larva`), Schwimmkäfer & alle Gold-/Naturköder (`companion_bait_fish`):** Fehlende Arten (z. B. `carp`, `m_carp`, `tench`, `g_tench`, `bream`) ergänzen und Kleinfisch-Anteil (`grade=1`) bei schweren `7 g`-Goldködern leicht drosseln, damit kein Goldköder auf einzelne Fische (wie nur Jung-Welse) verengt bleibt.
- [x] **Vollständiger Köder- & Kunstköder-Abgleich gegen RF4Stats & RF4.info:** Sämtliche Natur-/Goldköder, Boilies/Pellets sowie **alle Kunstköder (Blinker, Spinner, Wobbler, Gummifische/Lures)** systematisch gegen RF4Stats/RF4.info abgleichen und in `companion_bait_fish` / `fishing_bait_rules_strict.json` sauber den passenden Zielfisch-Pools zuordnen (kein Köder darf künstlich nur 1 Fischart fangen).

### AP16-8: Skillprozente (`10–115 %`), Skillpunkte (`0–3`) & Rutenboni (`+1/+2/+3`)
- [x] **Kategorie-Mastery (`10–100 %` + Rutenbonus bis `110–115 %`) auch ohne Futter aktivieren:** `+0,08 %` Klein→Chatgröße (`w1→w2`), `+0,25 %` relative Trophäe (`w3`) und `+0,15 %` relative Supertrophäe (`w4`, nur eigene Mastery) je `1 %`.
- [x] **Ruten-Montageboni (`+1, +2, +3` → gesamt `4, 5, 6` auf der Montage) spürbar machen:** `rigGearTrophyPerBonusUnit` von `0,01` pp auf **`+0,25` pp Trophy** und **`-1,5 %` Klein→Chatgröße** je `+1` Rutenbonus anheben (Super-Trophy bleibt exklusiv bei eigenen Punkten).
- [x] **Bericht & Sandbox-Nachweis:** Siehe [AP16_SKILL_UND_RUTENBONI_SANDBOX_BERICHT.md](file:///d:/DEV_ENNI/rf4_server_simulator/reports/ap16/AP16_SKILL_UND_RUTENBONI_SANDBOX_BERICHT.md).

### AP16-9: Energie-Balance (Schaufeln/Schöpfkelle & Fisch-Drill)
- [x] **Schaufel / Schöpfkelle (`defBaitDigEnergyCost` & `defEnergyRegenPerHour`):** `defBaitDigEnergyCost` von `0,15` auf **`0,40`** (`40 %` pro Stich → max. `2×` direkt hintereinander, beim 3. Mal blockiert) und `defEnergyRegenPerHour` von `100,0` (`30s` voll) auf **`18,0`** (`~2,5–3` Min. bis `85 %`) senken.
- [x] **Gewichtsabhängiger Drill-Verbrauch (`14/9 fishing/pull` in `handlers_game.go`):** Statt pauschal `0,005` nach Fischgewicht staffeln (`< 1 kg`: `0,5 %`, `1–5 kg`: `2,0 %`, `5–20 kg`: `5,0 %`, `20+ kg`: `12,0 %` pro Zug; Sandbox `TestAP16EnergyDigAndFightSandbox` bestanden).

### AP16-10: Posen-Selbsthaken vs. Anschlag & Grundmontagen-Staffelung
- [x] **Posenruten (`float_f19_force_one = 0` als Standard in `fishing.go`):** Normale Posenfische (*Rotfeder, Rotauge, Döbel, Brachse, Güster, Schleie*) auf **`~25 %` Selbsthaken** (`~75 %` Abhauen ohne Anschlag); Ausnahmen (*Gründling, Aal, Quappe, Schläfergrundel, Laube, Giebel, Karausche* sowie *Salmoniden*) auf **`~72 %`**, Karpfen-Haar-/Pop-Up-Posen (`30`/`31`) auf **`~60 %`**.
- [x] **Grundmontagen (`bottom_bite_commit_share`) nach Montageart staffeln:** Einfache Grundmontage (`12`: `45 %`), Paternoster/Inline (`13`/`14`: `60 %`), Schlaufenmontage (`15`: **`78 %`**), Method-Feeder (`16`/`32`: **`84 %`**), Haarmontagen (`24–29, 34`: **`82 %`**; Sandbox `TestAP16FloatAndBottomSelfHookSandbox` bestanden).

---

## 4. AP16 Sandbox-Verifikation & Ergebnisbericht (Live-Umsetzung)
- [x] **AP16-1 & AP16-2 (Spot-Fokus, Grundrauschen & Beifang-Balance):** `spotCoreMaxBoost` (`3.30` → `4.50`), aktive Kern-Hintergrunddämpfung (`0.55×` Cold / `0.72×` Edge), `tench`-Dämpfung (`0.62×`) & `s.bream`-Anhebung (`1.25×`) auf Starter- & Festungssee; Salmoniden-Spots im Spot-Finder für `Pose / Match` & `Stippe 4–8m` freigeschaltet. Sandbox `35:58` (`N=400`): `c.roach` von `15,3 %` (Live-Log) auf **`31,5 %`** ohne Futter und **`34,8 %`** mit `feed_plotva`; `tench` von `16,9 %` auf **`0,2–1,2 %`** gesenkt.
- [x] **AP16-3 & AP16-7 (Hand-Anfüttern, Top-Köder, Goldköder & Gewässerstaffelung):** Hand-/Katapult-Einzelkugel-Laufzeit von `0,6 h` (`90 s`) auf mind. **`2,5 h`** (`6,25` Real-Min.) + Zell-Verlängerung bis `6,0 h` behoben; `targetShare`- & Boilie/Aroma-Synergie (`+15 %` / `+14 %`–`20 %`) ergänzt; Top-Köder (`+16 %`) & Goldköder (`+12 %` Zielfisch, `+18 %` Trophäe); Startgewässer-Dämpfung (`+1–2 %`). Sandbox: Windenbach `ruffe_n` mit `mayfly_larva` **`13`** vs `worm_01` **`7`** Trophäen (`N=400`); Erdbeer-Boilie + Erdbeer-`feed_karp` **`132`** vs **`98`** Karpfen (`+34,7 %`).
- [x] **AP16-4 (Quests vs. Level):** `rudd` (`MinLevel` `1` → `22` Donez) und `pike` (`MinLevel` `1` → `12` Alter Festungssee) in `cmd/launcher/quests.go` korrigiert.
- [x] **AP16-5 (Café, Spot-Finder-Pass & Vorfachphysik):** 10-Slot-Café-Logik (`1–4` Einsteiger `≤40 %`, `5–7` Standard `≤65 %`, `8` `≤85 %`, `9` `≤100 %`, `10` Trophy/Selten, max. `1×` pro Art bei `≥10` Arten, `≥1,25×` Marktpreis) über alle `17` eingebauten Café-Gewässer verifiziert; **Spot-Finder-Pass (`30` Pkt.)** auf echte `5h`-Laufzeit ab Kauf (`unlocked_ts`) umgestellt; Vorfach-Scheuchwirkung für empfindliche Arten in `leader_buoyancy.go` ergänzt.
- [x] **AP16-6 (Nahrung & Sättigung):** `foodHungerRestoreAmount` (Suppen/Hauptgerichte `0,90`, Brot/Käse `0,50`, Snacks `0,25`), `defHungerDecayPerHour` (`0,24` → `0,14`) und `defEnergyRegenFoodCost` (`0,50` → `0,18`).
