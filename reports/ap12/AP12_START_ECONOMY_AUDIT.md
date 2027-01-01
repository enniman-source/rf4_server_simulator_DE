# AP12 – Startsilber & Wirtschafts-Audit

## 1. Herkunft der „5.000 Silber“ in AP11
- **Fundstelle:** [00001_player.sql](file:///D:/DEV_ENNI/rf4_server_simulator/internal/store/migrations/00001_player.sql#L7)
  ```sql
  silver INTEGER NOT NULL DEFAULT 5000,
  ```
- **Einheit im Gameserver ([shop.go](file:///D:/DEV_ENNI/rf4_server_simulator/internal/gameserver/shop.go#L46-L68), `econ_market.go`):**
  `profile.silver` speichert **Silber-Cents** (`5000` Cents = **`50,00 Silber`**!).
- **Warum AP11 `5.000,00` auswies:** Das Playtest-Script las `SELECT silver FROM profile` direkt als Silber-Einheit (`5000.00`), ohne durch `100.0` zu teilen. Dadurch startete jeder Testcharakter im Script fälschlich mit dem **100-fachen** Startkapital (`5.000,00` statt `50,00` Silber).
- **UID-Trennung & Mehrfachvergabe:** Der Startwert wird genau einmal bei Konto-/Profilerstellung pro `uid` gesetzt; keine Mehrfachvergabe, strikt pro UID getrennt.

## 2. Empfehlung
- Die Datenbank-Einheit (`5000` Cents = `50,00 Silber`) in `00001_player.sql` ist für einen Anfängerstart **fachlich stimmig** und bleibt unverändert.
- Im Playtest und in allen Wirtschaftsberichten muss `profile.silver` konsequent als **Cents ÷ 100 (`50,00 Silber`)** gerechnet werden, damit der wirtschaftliche Druck in Level 1–14 (Köder, Reparaturen, Ruten-Upgrades) realistisch abgebildet wird.
