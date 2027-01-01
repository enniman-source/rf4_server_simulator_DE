# AP12 – Wunsch-Item-Shop & Kauf-Audit

## 1. Ursache der 0 ausgegebenen Punkte in AP11
- In [points.go](file:///D:/DEV_ENNI/rf4_server_simulator/cmd/launcher/points.go#L49) existieren **exakt diese 5 Bundle-IDs**:
  - `gold_bait_10` (`60` Pkt.)
  - `silver_1000` (`1.000` Pkt.)
  - `event_mystery_box` (`1.500` Pkt.)
  - `premium_30d` (`3.000` Pkt.)
  - `gold_100` (`5.000` Pkt.)
- Der Playtest versuchte `RedeemShopBundle(uid, "happy_hour_1h")` aufzurufen und ignorierte den zurückgegebenen Fehler stillschweigend.
- `RedeemShopItem` (Einzelkauf über `SearchPointShopItems`) wurde im Karriereverlauf überhaupt nicht aufgerufen.

## 2. Verbindlicher End-to-End-Kaufnachweis für Phase 4
Der künftige Test muss für jeden Charakter nachweisbar durchführen und fehlersicher asserten (kein Ignorieren von `err != nil`):
1. `SearchPointShopItems` mit spezialisierungs-passendem Suchbegriff aufrufen (z. B. Posen-/Feeder-/Spinn-Zubehör oder Köder).
2. Kontostand prüfen (`SyncAndGetPoints`), bezahlbaren Artikel passend zum Spielerlevel auswählen.
3. `RedeemShopItem(uid, itemID, qty)` aufrufen und `err == nil` asserten.
4. Abbuchung im `launcher_point_ledger` und Restguthaben nachweisen.
5. Gegenstand direkt in `item` (`WHERE uid=? AND item_id=?`) nachweisen und Verwendbarkeit prüfen.
6. Zusätzlich einen gültigen Bundle-Kauf (z. B. `gold_bait_10`) durchführen und ungültige Bundle-/Item-IDs als erwarteten Fehler verifizieren.
