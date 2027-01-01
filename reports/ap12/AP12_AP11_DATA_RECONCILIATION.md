# AP12 – Datenabgleich & Rekonstruktion von AP11 (`reports/ap10/`)

> [!NOTE]
> **Grundsatz:** Die historischen AP11-Dateien unter `reports/ap10/` bleiben vollständig unverändert. Jeder zukünftige Testlauf erhält eine eindeutige `Run-ID` (`AP12-<YYYYMMDD-HHMMSS>`), die in allen CSVs und Berichten mitgeführt wird.

## 1. Tatsächlich ermittelte Werte aus den AP11-CSV-Dateien

| Spieler | UID | End-Level | XP | Fänge (`catch_log` / CSV-Summary) | Arten | Trophies | Super-Trophies | Login-Claims | Tagesquests | Wochenquests | Launcher-Punkte (Verdient / Ausgegeben) |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|---|
| **Lukas_Pose** | `11000` | `26` | `6.129.679` | `7.305` | `72` | `522` | `27` | `261` | `153` | `2` | `26.868 / 0` |
| **Markus_Grund** | `11100` | `26` | `6.950.800` | `7.303` | `79` | `487` | `39` | `261` | `154` | `2` | `26.642 / 0` |
| **Jonas_Spin** | `11200` | `22` *(CSV)* / `24` *(MD)* | `3.551.477` | `4.026` | `24` | `335` | `12` | `261` | `8` | `0` | `10.012 / 0` |
| **Tim_Allround** | `11300` | `24` | `4.213.691` | `5.007` | `67` | `358` | `19` | `261` | `88` | `3` | `18.747 / 0` |

## 2. Nachgewiesene Widersprüche & Datenlücken
1. **Stichproben-Kappung in `ap10_catches.csv`:** Enthält nur `2.000` Zeilen (ausschließlich `Lukas_Pose`), weil `len(catchRows) < 2000` hart gekappt war; die vollen `23.641` Fänge lagen nur in der SQLite-DB (`ap10_playtest_4players.sqlite3`).
2. **Timeline-Stichprobe in `ap10_daily_timeline.csv`:** Enthält nur jeden 15. Tag (`day % 15 == 0 || day == 1` = `19` Zeilen je Charakter).
3. **Launcher-Punkte (`Punkte_Ausgegeben = 0`):** `RedeemShopItem` wurde nicht aufgerufen; `RedeemShopBundle("happy_hour_1h")` scheiterte still an einer nicht existierenden Bundle-ID.
4. **Café-Aufträge (`ap10_cafe_orders.csv`):** Prüfungen riefen nur `CafeDefaultTemplates` ab (`98` Einträge „Verfuegbar & geprueft“), ohne einen Auftrag tatsächlich anzunehmen und abzuschließen.
5. **Skillpunkte (`ap10_skillpoint_history.csv`):** Dokumentierte nur aggregierte Summen unter groben Labels (`Posenangeln` etc.), keine konkreten `skill_node`-IDs und Stufen.
6. **Startsilber (`5.000,00` Silber):** `profile.silver DEFAULT 5000` in `00001_player.sql` steht für **5.000 Silber-Cents (= 50,00 Silber)**, wurde im Playtest-Script aber als `5.000,00` Silber interpretiert (`Faktor 100`).
7. **Jonas_Spin End-Level (`22` vs `24`):** Zwischen zwei Testläufen (`task-1985` vs `task-1995`) variierte das erreichte Level aufgrund stochastischer Würfe ohne feste Run-ID.
