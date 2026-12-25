# 🎣 RF4 Server Simulator — German Community Edition

[![CI](https://github.com/enniman-source/rf4_server_simulator_DE/actions/workflows/ci.yml/badge.svg)](https://github.com/enniman-source/rf4_server_simulator_DE/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/enniman-source/rf4_server_simulator_DE?label=Release&color=d9b980)](https://github.com/enniman-source/rf4_server_simulator_DE/releases/latest)
[![Downloads](https://img.shields.io/github/downloads/enniman-source/rf4_server_simulator_DE/total?label=Downloads&color=7db9c2)](https://github.com/enniman-source/rf4_server_simulator_DE/releases)
[![Discord](https://img.shields.io/badge/Discord-German%20Community-5865F2?logo=discord&logoColor=white)](https://discord.gg/a8HkUHWxYp)
[![RF4 Client](https://img.shields.io/badge/RF4%20Client-4.0.25034-25363d)](README.md)
[![License](https://img.shields.io/github/license/enniman-source/rf4_server_simulator_DE?color=2e7d5b)](LICENSE)

[Deutsch](README.md) · **English** · [💬 Discord Community](https://discord.gg/a8HkUHWxYp) · [Upstream Project (OpenFisherCommunity)](https://github.com/OpenFisherCommunity/rf4_server_simulator)

A **German-localized**, biologically rebalanced community edition of the local server simulator for **Russian Fishing 4 (RF4)** — complete with a native **All-in-One Windows Desktop Launcher (`RF4_Launcher.exe`)**, based on [OpenFisherCommunity/rf4_server_simulator](https://github.com/OpenFisherCommunity/rf4_server_simulator) (MIT License).

Play solo on your own PC or host a private LAN session with friends — all progress stays locally in your own SQLite database.

![RF4 Lokal Launcher — Home & Live Top Spots](docs/screenshots/01-startseite-top-spots.jpg)

> [!IMPORTANT]
> **Version, Legal & Support Notice:**
> - **Required client:** Bring your own **RF4 Client `4.0.25034`**. This repository does **not** include game binaries, client paper maps, or copyrighted game assets.
> - **No official support:** Free community edition provided as-is. Feel free to open a **GitHub Issue or Discussion** for setup help or bug reports.
> - **Local / trusted LAN only:** Always click **„Offiziell Online wiederherstellen“** in the launcher before launching the official online RF4 client.

---

## ✨ Key Improvements Over Stock Upstream

1. **Real 30/60-Day RF4 Data Across All 18 Waterbodies**
   - Built from real community catch heatmaps & bait rankings ([de.rf4-stat.com](https://de.rf4-stat.com/)) and **500+ mapped spots** with substrates & depths ([rf4-spots.de](https://www.rf4-spots.de/)) across all 17 freshwater lakes + 10 European North Sea sonar banks (`34–215 m`).
   - All **252 German RF4 in-game fish names** verified 1:1 against official RF4 German localization.
2. **Staggered 5-Hour 3-Zone Spot Rotation**
   - **Core Hotspot (`0–12 m`)**: Full activity + full Trophy / Super-Trophy odds.
   - **Edge / Mixed Zone (`12–25 m`)**: Mixed catch profile with small residual Trophy odds.
   - **Cold Zone (`> 25 m`)**: Realistic lake-specific background fish (chat-size for café orders & silver, `0%` Trophy leak off-spot).
   - Includes a live **18-Water Spot-Finder** inside the launcher for players who want instant active coordinates, clips, depths & top baits.
3. **Realistic Trophies, Biologically Strict Baits & Specialized Rigs**
   - Realistic Trophy pacing (~0.8–1.2% unbaited, ~2.5–3.8% baited at active spots), 33% spit bait-loss on bottom rigs, subtle 2-bait float/match sandwich bonus, strict diet & boilie-size laws (e.g. cabbage selectively targets Grass/Black Carp, no pike on dough, no dace on spoons).
   - **Real Rig Mechanics:** **Fixed Zig-Rig** (true suspended mid-water presentation for carp & amur, rejecting bottom-huggers), **Maggot-Rig** (+14% bite pace & coarse/carp boost), **Chod & Hinged Stiff** (mud/weed substrate advantage), **Pop-Up / Snowman / Hair / Method / Loop / Inline / Paternoster**.
   - **Active-Rig Skill Point & Rod Bonuses:** Player's own invested skill points (`0–3`) in the active rig grant **+0.5% Trophy** & **+0.1% Super-Trophy** per point (at hotspots), while rod/reel bonuses (`+1/+2` rig or `+7%` category) add **+0.01% Trophy** per unit and **never** Super-Trophy.
4. **Native All-in-One Desktop Launcher (`RF4_Launcher.exe`)**
   - 1-Click Server Start/Stop, RF4 launch (`-region DE`), Live Top-Spots, 18-Water Spot-Finder, Catch Log, **Exclusive Event Switcher** (all 6 New Year & Anniversary events including **MMXXIV 2024** with full visible reward paths & trophies), built-in **Game & Player Control Center** (no browser admin panel needed), hot DB backups, live logs, and 1-click Local ↔ Official Online switch.

![Live Spot-Finder](docs/screenshots/02-spot-finder-belaja.jpg)

| Catch Log & Trophies | Exclusive Event Switcher & Reward Paths |
| --- | --- |
| ![Catch Log](docs/screenshots/03-fangbuch.jpg) | ![Events & Rewards](docs/screenshots/04-events-und-preise.jpg) |

---

## 🚀 Quick Start (Windows)

### 1. Obtain RF4 Client `4.0.25034` via Steam Console
If Steam has already updated RF4, download `4.0.25034` into a separate folder:
1. Press `Win + R`, run `steam://open/console`.
2. Look up the `4.0.25034` manifest ID for App `766570` / Depot `766571` on [SteamDB](https://steamdb.info/app/766570/depot/766571/).
3. Run `download_depot 766570 766571 <MANIFEST_ID>` in the Steam console.
4. Copy the downloaded folder from `steamapps\content\app_766570\depot_766571\` to e.g. `C:\Games\RF4_Lokal\`.

### 2. Run via Release ZIP or Build from Source
- **Release ZIP:** Download `RF4_Lokal_DE_v1.0.zip` from **Releases**, extract, and double-click **`RF4_Launcher.exe`**.
- **From Source (Go 1.27+):**
  ```powershell
  .\build.ps1
  go build -ldflags "-H=windowsgui" -o RF4_Launcher.exe .\cmd\launcher
  .\RF4_Launcher.exe
  ```
- In **System & Logs**, point the launcher to your `rf4_x64.exe`, switch to **Local Mode**, click **Start Server**, then **Start RF4**.

---

## 📜 License & Attribution
- **License:** [MIT License](LICENSE)
- **Upstream:** [OpenFisherCommunity/rf4_server_simulator](https://github.com/OpenFisherCommunity/rf4_server_simulator)
