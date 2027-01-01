# AP12 – Spot-Finder & Stippe-Filter Audit (alle 5 Ebenen)

## 1. Reproduktion des gemeldeten Fehlers („Stippe“ zeigt 0 blaue Kartenpunkte)
Beim Vergleich von `SpotEngine.WaterSpots` (Ebene A), `/api/fish/water` (Ebene B) und der Launcher-Oberfläche ([index.html](file:///D:/DEV_ENNI/rf4_server_simulator/cmd/launcher/ui/index.html)) zeigt sich exakt, wo die Spots verloren gehen:

- **Ebene A (`spots.go:942-944`):** `computeSpotSuitabilityWithEvidence` setzt für kurze, flache Ufer-Spots (`clipM > 0 && clipM <= 14 && depthM <= 2.5`) korrekt `floatFriendly = true` und ergänzt `"whip"` (`"Stippe 4–8m"`) im Array `SuitableMethods`. Der primäre `MethodCode` bleibt jedoch `"float"`.
- **Ebene B (`/api/fish/water`):** Liefert `spots` unverändert inkl. `suitable_methods: ["float", "whip"]` und `method_code: "float"`.
- **Ebene C – Spot-Liste ([index.html#L2396-L2398](file:///D:/DEV_ENNI/rf4_server_simulator/cmd/launcher/ui/index.html#L2396-L2398)):** Prüft `mList.includes(state.methodFilter)` → **funktioniert**, listet Stippe-Spots auf.
- **Ebene D – Karten-Canvas `getFilteredSpotsForMap()` ([index.html#L2602](file:///D:/DEV_ENNI/rf4_server_simulator/cmd/launcher/ui/index.html#L2602)):**
  ```js
  if (state.methodFilter !== 'all' && s.method_code !== state.methodFilter) return false;
  ```
  **Hier verschwinden die Punkte!** Weil `s.method_code` immer `"float"`, `"bottom"`, `"spin"` oder `"marine"` ist (und **nie** `"whip"`, `"jig"`, `"texas"`, `"hair"`, `"popup"`, `"method"`, `"maggot"` oder `"trolling"`), filtert `getFilteredSpotsForMap()` bei **allen** Untermethoden-Chips sämtliche blauen Punkte auf der Karte heraus!

## 2. Lösungsvorschlag (Phase 4)
In `getFilteredSpotsForMap()` ([index.html#L2602](file:///D:/DEV_ENNI/rf4_server_simulator/cmd/launcher/ui/index.html#L2602)) exakt dieselbe `suitable_methods`-Logik wie in der Spot-Liste verwenden:
```js
if (state.methodFilter !== 'all') {
  const mList = s.suitable_methods && s.suitable_methods.length ? s.suitable_methods : [s.method_code];
  if (!mList.includes(state.methodFilter) && s.method_code !== state.methodFilter) return false;
}
```
Damit werden auf der Karte bei „Stippe (4–8m, ≤12m)“ (und Jig, Texas, Method, Haar, Schleppen) **ausschließlich** die tatsächlich für diese Methode geeigneten Spots angezeigt, ohne den Filter künstlich aufzuweichen.
