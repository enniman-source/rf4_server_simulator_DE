# AP12-F2 – Vollständiger Belohnungsplan Level 1 bis 50 (alle 4 Spezialisierungen)

**Stand:** 2026-12-30 (`internal/gameserver/level_gifts.go`)  
**Regeln:** Maximal 3 Geschenke pro Level; strikte Level-Prüfung (`dlmaaeecbci <= Level`), Skill-Prüfung (Baitcasting `skill_id=2 >= 15%` bzw. `node_id=716`), keine Einzelrute ohne Rolle (außer Stippruten `fop=3`), und **Prüfung auf bereits vorhandene Sets sowie enthaltene Einzelteile (`cat=3` Ruten, `cat=6` Rollen in `nbkhfhenbag`)** mit passendem Verbrauchsmaterial-Ersatz.

---

## 1. Posenangler (`float`, `skillCat=1`) – L2 bis L16

| Level | Geschenk 1 | Geschenk 2 | Geschenk 3 |
|---:|---|---|---|
| **2** | `box_baits_01` (Köder-Set) | `muckworm` ×100 | `porridge_pearl_barley` ×100 |
| **3** | `box_float_start` (`tele_10112_5`, Lvl 3) | `ef_land_net_3m` (Kescher) | `bloodworm` ×100 |
| **4** | `binoculars_01` (Fernglas) | `camp_lamp` (Lampe) | `shovel_ny25` (Schaufel) |
| **5** | `christmas_cup` ×100 | `christmas_dish` ×100 | `premium_7d` (7 Tage Premium) |
| **6** | `box_float_start_plus` (`tele_10049_WS20`, Lvl 6) | `maggot` ×100 | `mayfly` ×100 |
| **7** | `fishing_pliers` (Zange) | `hook_box_ny25` (Hakenset) | `pom_mono_box` (Schnurset) |
| **8** | `waggler_boxny5` (Waggler-Box) | `f_chair_ny25` (Stuhl) | `dough_sweet` ×100 |
| **9** | `camp_lamp_ny25` (Lampe) | `tool_scoop` (Schöpfer) | `porridge_corn` ×100 |
| **10** | `premium_7d` (7 Tage Premium) | `float_set_ny25` (Posen-Set) | `dough_honey` ×100 |
| **11** | `scolytinae` ×100 | `mayfly` ×100 | `bloodworm` ×100 |
| **12** | `premium_7d` (7 Tage Premium) | `hotbev_set_ny25` | `lim_ny25_pack_6` |
| **13** | `var_hny25_box` | `box_baitfrog_20` | `maggot` ×100 |
| **14** | `box_float_pro` (`tele_10039_t700`, Lvl 14) | `box_bait_dreissena_20` | `porridge_pearl_barley` ×100 |
| **15** | `dough_sweet` ×100 | `dough_honey` ×100 | `scolytinae` ×100 |
| **16** | `christmas_cup` ×100 | `christmas_dish` ×100 | `mayfly` ×100 |

---

## 2. Grundangler (`bottom`, `skillCat=3`) – L2 bis L16

| Level | Geschenk 1 | Geschenk 2 | Geschenk 3 |
|---:|---|---|---|
| **2** | `box_baits_01` | `muckworm` ×100 | `bloodworm` ×100 |
| **3** | `box_feeder_start` (`feeder_10125_FD360` L1 + `spin_5020` L3) | `ef_land_net_3m` | `porridge_pearl_barley` ×100 |
| **4** | `camp_lamp` | `shovel_ny25` | `fishing_pliers` |
| **5** | `premium_7d` | `dough_sweet` ×100 | `dough_honey` ×100 |
| **6** | `porridge_corn` ×100 | `maggot` ×100 | `mayfly` ×100 |
| **7** | `hook_box_ny25` | `pom_mono_box` | `f_chair_ny25` |
| **8** | `box_feeder_pro` (`feeder_10126_FD390` L8 + `spin_5184` L8) | `scolytinae` ×100 | `bloodworm` ×100 |
| **9** | `camp_lamp_ny25` | `tool_scoop` | `porridge_corn` ×100 |
| **10** | `premium_7d` | `christmas_cup` ×100 | `christmas_dish` ×100 |
| **11** | `dough_sweet` ×100 | `dough_honey` ×100 | `muckworm` ×100 |
| **12** | `premium_7d` | `hotbev_set_ny25` | `lim_ny25_pack_6` |
| **13** | `box_baitfrog_20` | `box_bait_dreissena_20` | `mayfly` ×100 |
| **14** | `var_hny25_box` | `binoculars_01` | `scolytinae` ×100 |
| **15** | `porridge_corn` ×100 | `porridge_pearl_barley` ×100 | `maggot` ×100 |
| **16** | `dough_honey` ×100 | `bloodworm` ×100 | `muckworm` ×100 |

---

## 3. Spinnangler (`spin`, `skillCat=2`) – L2 bis L16

| Level | Geschenk 1 | Geschenk 2 | Geschenk 3 |
|---:|---|---|---|
| **2** | `box_baits_01` | `muckworm` ×100 | `bloodworm` ×100 |
| **3** | `box_spin_start` (`spin_10002_S70MH` L3 + `spin_5020` L3) | `ef_land_net_3m` | `maggot` ×100 |
| **4** | `camp_lamp` | `shovel_ny25` | `fishing_pliers` |
| **5** | `box_spin_l_start` (`spin_10003_S60L` L5 + `spin_5822` L1) | `premium_7d` | `spinner_box_ny25` |
| **6** | `hook_box_ny25` | `pom_mono_box` | `lure_box_ny25` |
| **7** | `f_chair_ny25` | `camp_lamp_ny25` | `tool_scoop` |
| **8** | `jig_box_ny25` | `binoculars_01` | `mayfly` ×100 |
| **9** | `scolytinae` ×100 | `hotbev_set_ny25` | `lim_ny25_pack_6` |
| **10** | `box_spin_pro` (`spin_10032_S78MH` L10 + `spin_5063` L8) | `premium_7d` | `var_hny25_box` |
| **11** | `christmas_cup` ×100 | `christmas_dish` ×100 | `spinner_box_ny25` |
| **12** | `premium_7d` | `lure_box_ny25` | `jig_box_ny25` |
| **13** | `box_baitfrog_20` | `box_bait_dreissena_20` | `scolytinae` ×100 |
| **14** | `box_cast_belaya` (`cast_10159_F66L_be` + `bclp_5089_be`, nur mit Baitcasting-Skill!) | `hotbev_set_ny25` | `mayfly` ×100 |
| **15** | `christmas_cup` ×100 | `christmas_dish` ×100 | `lim_ny25_pack_6` |
| **16** | `var_hny25_box` | `scolytinae` ×100 | `muckworm` ×100 |

---

## 4. Allrounder (`allrounder`, `skillCat=0`) – L2 bis L16 & Meilensteine L18 bis L50 (alle Spezialisierungen)

- **Allrounder L2–L16:** `box_float_start` (L3), `box_feeder_start` (L6), `box_spin_start` & `box_feeder_pro` (L8), `box_spin_pro` (L11), `box_float_start_plus` (L13), `box_float_pro` (L14), `box_cast_belaya` (L16, nur mit Baitcasting-Skill), plus Zubehör & Verbrauchsgüter.
- **Gemeinsame Meilensteine L18–L50 (alle 4 Spezialisierungen):**
  - **L18:** `hotbev_set_ny25`, `mayfly` ×100
  - **L20:** `premium_7d`, `var_hny25_box`
  - **L22:** `box_baitfrog_20`, `scolytinae` ×100
  - **L24:** `box_bait_dreissena_20`, `porridge_corn` ×100
  - **L26:** `premium_7d`, `lim_ny25_pack_6`
  - **L28:** `dough_honey` ×100, `dough_sweet` ×100
  - **L29 (Kupfersee):** `tour_mednoe_120`, `papermap_copper`, `box_bait_dreissena_20`
  - **L30:** `premium_7d`, `christmas_cup` ×100, `christmas_dish` ×100
  - **L34 (Nordmeer):** `tour_norw_sea_120`, `box_sea_baits`, `papermap_north_sea`
  - **L35:** `premium_7d`, `box_sea_baits`
  - **L40:** `premium_7d`, `var_hny25_box`
  - **L45:** `premium_7d`, `tour_norw_sea_120`
  - **L50:** `premium_7d`, `tour_norw_sea_120`, `box_sea_baits`
