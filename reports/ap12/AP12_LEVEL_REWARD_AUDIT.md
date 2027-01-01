# AP12 – Audit der Levelgeschenke (Level 1–50)

## 1. Historischer Ist-Befund (AP11 & Nutzer-Echttest)
- In der ursprünglichen Tabelle (`Lukas_Pose` in AP11 und Nutzer-Echttest) erhielt der Posenangler bis Level 11 fünf Posen-Sets, `box_float_pro` doppelt (L8 + L11), `box_float_start_plus` doppelt (L3 + L6), auf L11 eine Feederrute (`feeder_10048_FD390`) ohne passende Rolle und auf L2 `box_ff_pearl_barley_10` (Köderbeschaffung erforderlich).
- Inzwischen wurde bereits eine erste Bereinigung (max. 3 Geschenke pro Level, `angler_type`-Vorrang über `effectiveGiftSkillCat`, L2–16 + L29 + L34) durchgeführt, **allerdings fehlt noch die dynamische Inventar-/Duplikat-Prüfung vor der Vergabe**.

## 2. Soll-Konzept für die Levelgeschenk-Logik (Phase 4 nach Freigabe)
Vor der Vergabe jedes Geschenks in `grantLevelUpGift` ([level_gifts.go](file:///D:/DEV_ENNI/rf4_server_simulator/internal/gameserver/level_gifts.go#L403)) soll künftig geprüft werden:
1. **Besitz- & Duplikat-Schutz bei Ausrüstung/Boxen (`category IN (3, 6, 35, 41, 55)` für Ruten/Rollen/Werkzeug/Set-Boxen):**
   - Besitzt der Spieler das Item (oder den Box-Inhalt / ein bereits geöffnetes gleichwertiges Set) bereits im Inventar (`item WHERE uid=? AND item_id=?`), wird es **nicht** doppelt vergeben, sondern durch ein sinnvolles Ersatz-Verbrauchsmaterial (z. B. passende Köder/Vorfächer/Schnur der Spezialisierung) ersetzt.
2. **Spezialisierungs-Treue:**
   - `float` erhält nur Posen-Ausrüstung & Posenköder (keine Feederruten ohne Rolle).
   - `bottom` erhält Grund-/Feeder-Ausrüstung & Grundköder.
   - `spin` erhält Spinn-/Casting-Ausrüstung & Kunstköder.
   - `allrounder` erhält vielseitige Setups.
3. **Level- & Skill-Kompatibilität:** Keine Boxen unterhalb ihres Freischaltlevels (z. B. `box_float_start` erst ab Level 3, `box_float_pro` erst ab Level 8).
4. **Vollständiger Level-Plan (Level 1–50):**
   - Level 1: Startausrüstung (`starter_items.json`)
   - Level 2–16: Spezialisierte Sets & Verbrauchsmaterial (max. 3 Items/Level)
   - Level 18, 20, 22, 24, 26, 28, 29 (Kupfersee), 30, 34 (Nordmeer), 40, 45, 50: Meilenstein-Pakete (Karten-Tickets, Köderboxen, Premium-Gutscheine).
