# AP12 – Quests & Café-Aufträge Audit

## 1. Warum der Spinnangler nur 8 Tagesquests & 0 Wochenquests abschloss
- Eine Prüfung von [daily_quests.go](file:///D:/DEV_ENNI/rf4_server_simulator/cmd/launcher/daily_quests.go) zeigt: Es gibt **keine einzige** reine Spinn-Tagesquest (`SkillCat: 2` / `TackleCat: 2`). Fast alle Vorlagen verlangen Posen-/Grundangeln (`SkillCat: 1` / `3`) oder Friedfische (`c.roach`, `crucian`, `bream`).
- In [quests.go](file:///D:/DEV_ENNI/rf4_server_simulator/cmd/launcher/quests.go) existieren zwar einzelne Spinn-Ziele (`method_spin`, `Belaja-Felsufer`), aber in den 3-stufigen Wochenserien sind oft Stufen ohne reine Spinn-Alternative enthalten, sodass `Jonas_Spin` in Stufe 1 oder 2 hängenblieb.
- **Lösungsvorschlag (Phase 4):**
  - In `daily_quests.go` ausgewogene Spinn-Tagesquests für Anfänger und Fortgeschrittene ergänzen (z. B. *Leichtes Spinnangeln auf Barsch/Döbel*, *Jig-Runde auf Zander/Barsch*, *Raubfisch-Runde am Windenbach/Belaja*, alle auf regulär freigeschalteten Gewässern).
  - In `quests.go` bei Wochenquests sicherstellen, dass auch spezialisierte Spinnangler erfüllbare Stufen erhalten.

## 2. Café-Aufträge (`ap10_cafe_orders.csv`)
- **Befund:** In AP11 wurde lediglich `CafeDefaultTemplates` abgefragt, ohne dass ein einziger Auftrag angenommen, durch Fänge erfüllt und gegen Silber in `cafe_order_completion` abgegeben wurde.
- **Lösungsvorschlag (Phase 4):** Echte Café-Abgabe im Karriere-Test implementieren (aus dem aktuellen `Keepnet` / den Tagesfängen passende Fische für aktive Café-Aufträge abgeben, `cafe_order_completion` prüfen und die tatsächliche Silber-Belohnung verbuchen).
