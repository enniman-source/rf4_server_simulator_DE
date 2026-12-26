# 🎣 RF4 Server Simulator (German Community Edition)

[![CI](https://github.com/enniman-source/rf4_server_simulator_DE/actions/workflows/ci.yml/badge.svg)](https://github.com/enniman-source/rf4_server_simulator_DE/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/enniman-source/rf4_server_simulator_DE?label=Release&color=d9b980)](https://github.com/enniman-source/rf4_server_simulator_DE/releases/latest)
[![Downloads](https://img.shields.io/github/downloads/enniman-source/rf4_server_simulator_DE/total?label=Downloads&color=7db9c2)](https://github.com/enniman-source/rf4_server_simulator_DE/releases)
[![Discord](https://img.shields.io/badge/Discord-German%20Community-5865F2?logo=discord&logoColor=white)](https://discord.gg/a8HkUHWxYp)
[![RF4 Client](https://img.shields.io/badge/RF4%20Client-4.0.25034-25363d)](README.md)
[![License](https://img.shields.io/github/license/enniman-source/rf4_server_simulator_DE?color=2e7d5b)](LICENSE)

[Deutsch](README.md) · **English** · [💬 Discord Community](https://discord.gg/a8HkUHWxYp) · [Upstream Project (OpenFisherCommunity)](https://github.com/OpenFisherCommunity/rf4_server_simulator)

A **German-localized**, rebalanced community edition of the local server simulator for **Russian Fishing 4 (RF4)** with a native **Windows Desktop Launcher (`RF4_Launcher.exe`)**, based on [OpenFisherCommunity/rf4_server_simulator](https://github.com/OpenFisherCommunity/rf4_server_simulator) (MIT License).

Play solo on your own PC or host a private LAN session with friends. All progress is stored locally in your own SQLite database.

![RF4 Lokal Launcher: Home & Live Top Spots](docs/screenshots/01-startseite-top-spots.jpg)

> [!IMPORTANT]
> **Version, Legal & Support Notice:**
> - **Required client:** Bring your own **RF4 Client `4.0.25034`**. This repository does **not** include game binaries, client paper maps, or copyrighted game assets.
> - **No official support:** Free community edition provided as-is. Feel free to use **GitHub Issues**, **Discussions**, or our [Discord server](https://discord.gg/a8HkUHWxYp).
> - **Local / trusted LAN only:** Always click **„Offiziell Online wiederherstellen“** in the launcher before launching the official online RF4 client.

---

## ✨ Key Improvements Over Stock Upstream

1. **Community-Verified Data Across All 18 Waterbodies**
   - Built by matching full catch data, heatmaps, bait rankings, North Sea banks, and all official German RF4 fish names from [de.rf4-stat.com](https://de.rf4-stat.com/) with over 500 known spots and bottom substrates (sand, gravel, mud, weed, mussel beds) from [rf4-spots.de](https://www.rf4-spots.de/).
   - Every waterbody was reviewed individually so each species appears in its natural habitat, depth, and bottom type.
2. **Active Hotspots, Quieter Zones, and Spot Rotation**
   - Each waterbody features active top spots, transitional zones, and quieter off-spot areas, with active spots rotating regularly.
   - Includes a live **18-Water Spot-Finder** inside the launcher for players who want quick coordinates, clips, depths, and matching baits.
3. **Realistic Baits, Rigs, and Trophy Mechanics**
   - Bait preferences were thoroughly reworked so fish respond to their proper baits and ignore unsuitable ones, including natural day/night behavior.
   - Realistic trophy odds, specialized rigs (including Zig-Rig, Maggot-Rig, Chod-Rig, Hinged Stiff, Pop-Up, Snowman, Method, and classic float/bottom rigs), as well as active-rig skill points and rod/reel bonuses are built directly into the fishing mechanics.
4. **Native Windows Desktop Launcher (`RF4_Launcher.exe`)**
   - One-click Server Start/Stop, RF4 launch (`-region DE`), **3 Free Farm Spots on Home** (Mosquito Lake, Winding Rivulet, Old Burg Lake for relaxed Silver & XP farming), **Full 18-Water Spot-Finder Pass** (unlock all 18 waters for 30 points per 5-hour rotation with compass directions & night hints), **3-Stage Casual Weekly Quest Chain & 30-Day Login Bonus** (live catch tracking with Silver, Gold, 3-day Premium, +60/+120 min Happy Hour, real Gold Baits, shop consumables, and holiday consumable gifts), **Balanced Point Shop** (10× Gold Baits, +1,000 Silver, Event Rods & Reels Mystery Box, 1 Month Premium, +100 Gold, or wish items), **Catch Book & Personal Bests** (8 highlight stats + table of the last 30 catches), database backups, live logs, and one-click Local / Official Online switching.

![Live Spot-Finder](docs/screenshots/02-spot-finder-belaja.jpg)

| Catch Log & Trophies | Event Switcher & Reward Paths |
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
- **Release ZIP:** Download `RF4_Lokal_DE_v1.1.1.zip` from **Releases**, extract it, and double-click **`RF4_Launcher.exe`**.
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
- **Community Data Sources:** [de.rf4-stat.com](https://de.rf4-stat.com/) & [rf4-spots.de](https://www.rf4-spots.de/).

<details>
<summary>🔧 Notes for Testers & Sandbox Mode (optional)</summary>

By default, the launcher runs in normal Fishing Points mode to keep progression and spot discovery rewarding.

If you want access to the extended **Game Control** tab (comfort rules, player profile, Silver/Gold, direct item grants, and all spots unlocked without spending points) for testing or LAN play, open the **🎁 Punkte-Shop** tab, enter **`rf4SuperAdmin`** into the wish-item search box, and click **Suchen**. This unlocks the **🎛️ Spiel-Steuerung** tab for the current session and can be hidden again at any time.

Entering **`rf4TopEvent`** in the same search box unlocks the **🎄 Events & Preise** tab for all 6 classic Christmas, New Year, and Anniversary events (including reward paths and trophies) for the current session.

</details>
