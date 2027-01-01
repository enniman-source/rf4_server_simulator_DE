# AP12 – Skillpunkte, Fangbuch & Belohnungshistorie Audit

## 1. Befund zur Skillpunkt-Historie in AP11
- In `ap10_skillpoint_history.csv` wurde bisher nur `SP_Gesamt`, `SP_Delta`, `Meilenstein_SP`, `Investiert` und das grobe Label (`Posenangeln` etc.) dokumentiert.
- Es fehlte der Nachweis, **in welche konkreten `skill_node`-IDs** (`player_skills(uid, skill_id, points)`) investiert wurde und dass diese Knoten tatsächlich in der Fangberechnung (`fishingSkillBonus`: `BiteSpeed`, `TrophyLuck`, `RigTrophyChance`, `RigSuperChance`) wirken.

## 2. Befund zu den nicht besuchten Gewässern in AP11 (9–12 von 18)
- `Lukas_Pose`: 12 Gewässer, `Markus_Grund`: 12 Gewässer, `Jonas_Spin`: 9 Gewässer, `Tim_Allround`: 10 Gewässer.
- **Ursache:** Kein technischer Bug im SpotFinder, sondern die regulären Level-Freischaltungen (`AllWaters`): Mit End-Level `24–26` sind die höherstufigen Gewässer **Bernsteinsee (Lvl 26)**, **Ladoga-Archipel (Lvl 27)**, **Achtuba (Lvl 28)**, **Kupfersee (Lvl 29)**, **Untere Tunguska (Lvl 30)**, **Jama (Lvl 32)** und **Europäisches Nordmeer (Lvl 34)** regulär noch gesperrt!

## 3. Soll-Zustand für Phase 4
- Konkrete `skill_node`-IDs pro Spezialisierung (`player_skills`) in Datenbank & CSV (`uid, level, skill_id, node_name, old_pts, new_pts`) protokollieren.
- Vollständige Verifikation von Fangbuch (`RecentCatchesForUID`), Trophy-Serien, Super-Trophies und Ehrenfischer-Fortschritt gegen die tatsächliche `catch_log`-Tabelle pro UID.
