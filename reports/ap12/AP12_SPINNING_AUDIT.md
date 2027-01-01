# AP12 – Spinnfischen & `rigType 16` Audit

## 1. Reproduktion der 2,7 % Fangquote (`74 / 2.716`) in AP11
- **Beobachtung in `ap10_method_results.csv`:**
  - `Spinner/Blinker/Wobbler (rigType 16)`: `74` Fänge / `2.716` Würfe (`2,7 %`)
  - `Texas-Rig (rigType 22)`: `1.008 / 1.036` (`97,3 %`)
  - `Drop-Shot (rigType 20)`: `980 / 980` (`100,0 %`)
- **Nachgewiesene Ursache:**
  - In `ap10_playtest_career_test.go` wurde für Spinn-Spots ohne Treffer in `companion_bait_fish (category=17)` der Fallback `"spinner_2101"` eingesetzt.
  - Eine Prüfung von `static.sqlite3` (`item_def`) beweist: **`spinner_2101` existiert nicht (`None`)!**
  - Wenn `rollFishFromDBWithRules` einen unbekannten/nicht existierenden `baitID` erhält, schlägt die Köderprüfung in `lure_realism.go` / `applyBaitRules` fehl und gibt `nil` zurück.
  - Bei `Texas-Rig` und `Drop-Shot` wählte der Spinnangler auf denselben Raubfischspots reale Gummiköder (`category=17`) aus `companion_bait_fish`, weshalb diese sofort `97–100 %` fingen.

## 2. Prüfung von `lure_realism.go` (`rigType 16` & `lureAction`)
- In [lure_realism.go](file:///D:/DEV_ENNI/rf4_server_simulator/internal/gameserver/lure_realism.go#L809-L816) wird `lureAction` (`"twitch"`, `"walk_dog"`, `"stop_and_go"`, `"jig_step"`, `"straight"`) nur als sanfter Faktor (`×1.12`) auf passende Kunstköder-Typen (`lureType 4, 5, 7, 10`) angewendet und blockiert `"straight"` bei realen Spinnern/Blinkern **nicht**.
- **Korrekturbedarf (Phase 4):**
  1. Ungültigen Fallback `"spinner_2101"` durch einen **tatsächlich in `item_def` und `companion_bait_fish` existierenden** Spinner/Blinker (z. B. `spinn_...` / realer `item_def`-Eintrag) ersetzen und im Test prüfen, dass `baitID` in `item_def` existiert.
  2. `lureAction` passend zum Ködertyp wählen (`"straight"` für Spinner/Löffelblinker, `"twitch"`/`"stop_and_go"` für Wobbler, `"jig"` für Gummiköder).
