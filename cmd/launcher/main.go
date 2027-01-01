package main

import (
	"context"
	"embed"
	"encoding/json"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
)

//go:embed ui/index.html
var uiFS embed.FS

func currentExeTag() string {
	exe, err := os.Executable()
	if err != nil {
		return ""
	}
	if st, err := os.Stat(exe); err == nil {
		return strconv.FormatInt(st.ModTime().UnixNano(), 10)
	}
	return ""
}

func main() {
	addr := flag.String("addr", "127.0.0.1:8089", "HTTP listen address for launcher UI")
	noBrowser := flag.Bool("no-browser", false, "Do not open desktop app window automatically")
	flag.Parse()

	mgr, err := NewManager()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Launcher init failed: %v\n", err)
		os.Exit(1)
	}
	mgr.EnsureCommunityDefaults()
	spots := NewSpotEngine(mgr.dbPath)
	myTag := currentExeTag()

	// If another launcher instance is already listening on the default address:
	// - same binary -> just reopen its window
	// - older/stale binary -> ask it to shut down cleanly and take over
	if !*noBrowser {
		if running, remoteTag := checkRunningLauncher(*addr); running {
			if myTag != "" && remoteTag == myTag {
				_ = OpenAppWindow("http://"+*addr+"/", filepath.Join(mgr.root, "data"))
				return
			}
			requestRemoteShutdown(*addr)
			for i := 0; i < 15; i++ {
				time.Sleep(100 * time.Millisecond)
				if still, _ := checkRunningLauncher(*addr); !still {
					break
				}
			}
		}
	}

	ln, err := net.Listen("tcp", *addr)
	if err != nil {
		// Fallback to random localhost port if 8089 is taken by something else.
		ln, err = net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			fmt.Fprintf(os.Stderr, "Failed to bind launcher port: %v\n", err)
			os.Exit(1)
		}
	}
	actualURL := "http://" + ln.Addr().String() + "/"

	shutdownCh := make(chan struct{}, 1)
	triggerShutdown := func() {
		select {
		case shutdownCh <- struct{}{}:
		default:
		}
	}

	var lastActivity atomic.Int64
	lastActivity.Store(time.Now().UnixNano())

	mux := http.NewServeMux()
	registerRoutes(mux, mgr, spots, triggerShutdown)

	// Auto-exit cleanly when the desktop window is closed (without triggering on F5 reload).
	mux.HandleFunc("/api/window_closed", func(w http.ResponseWriter, r *http.Request) {
		closedAt := time.Now().UnixNano()
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
		if *noBrowser {
			return
		}
		go func() {
			time.Sleep(1800 * time.Millisecond)
			if lastActivity.Load() <= closedAt {
				triggerShutdown()
			}
		}()
	})

	wrappedHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/window_closed" && r.URL.Path != "/api/shutdown" {
			lastActivity.Store(time.Now().UnixNano())
		}
		if r.URL.Path == "/api/ping" && myTag != "" {
			w.Header().Set("X-RF4-ExeMTime", myTag)
		}
		mux.ServeHTTP(w, r)
	})

	srv := &http.Server{
		Handler:           wrappedHandler,
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		<-shutdownCh
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = srv.Shutdown(ctx)
	}()

	if !*noBrowser {
		go func() {
			time.Sleep(150 * time.Millisecond)
			_ = OpenAppWindow(actualURL, filepath.Join(mgr.root, "data"))
		}()
	}

	if err := srv.Serve(ln); err != nil && err != http.ErrServerClosed {
		fmt.Fprintf(os.Stderr, "Launcher server error: %v\n", err)
		os.Exit(1)
	}
}

func checkRunningLauncher(addr string) (bool, string) {
	client := &http.Client{Timeout: 350 * time.Millisecond}
	resp, err := client.Get("http://" + addr + "/api/ping")
	if err != nil {
		return false, ""
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusOK && resp.Header.Get("X-RF4-Launcher") == "1" {
		return true, resp.Header.Get("X-RF4-ExeMTime")
	}
	return false, ""
}

func requestRemoteShutdown(addr string) {
	client := &http.Client{Timeout: 500 * time.Millisecond}
	resp, err := client.Post("http://"+addr+"/api/shutdown", "application/json", nil)
	if err == nil {
		_ = resp.Body.Close()
	}
}

func registerRoutes(mux *http.ServeMux, mgr *Manager, spots *SpotEngine, triggerShutdown func()) {
	sub, err := fs.Sub(uiFS, "ui")
	if err != nil {
		panic(err)
	}
	fileServer := http.FileServer(http.FS(sub))

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" && r.URL.Path != "/index.html" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		fileServer.ServeHTTP(w, r)
	})

	mux.HandleFunc("/api/ping", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-RF4-Launcher", "1")
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "app": "rf4-lokal-launcher"})
	})

	mux.HandleFunc("/api/status", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, mgr.Status())
	})

	mux.HandleFunc("/api/waters", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{"waters": AllWaters})
	})

	mux.HandleFunc("/api/spots/featured", func(w http.ResponseWriter, r *http.Request) {
		shuffle, _ := strconv.Atoi(r.URL.Query().Get("shuffle"))
		reqUID, _ := strconv.ParseInt(r.URL.Query().Get("uid"), 10, 64)
		now := time.Now()
		cards, err := spots.FeaturedSpots(shuffle, now)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
			return
		}
		pts, _ := mgr.SyncAndGetPoints(reqUID)
		log.Printf("spot-finder featured uid=%d shuffle=%d spots=%d", pts.UID, shuffle, len(cards))
		writeJSON(w, http.StatusOK, map[string]any{
			"updated_at":     now.Format("15:04:05"),
			"shuffle":        shuffle,
			"spots":          cards,
			"points":         pts,
			"admin_unlocked": mgr.IsAdminUnlocked(),
		})
	})

	mux.HandleFunc("/api/spots/water", func(w http.ResponseWriter, r *http.Request) {
		loc := strings.TrimSpace(r.URL.Query().Get("loc"))
		reqUID, _ := strconv.ParseInt(r.URL.Query().Get("uid"), 10, 64)
		now := time.Now()
		res, err := spots.WaterSpots(loc, now)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
			return
		}
		pts, _ := mgr.SyncAndGetPoints(reqUID)
		passActive, remTxt := mgr.HasSpotFinderPass(pts.UID, now)
		res.SpotFinderUnlocked = passActive
		res.SpotFinderPassCost = spotFinderPassCost
		res.SpotFinderRemainingTxt = remTxt
		res.Spots = applySpotFinderPassLock(res.Spots, passActive)
		log.Printf("spot-finder water uid=%d loc=%q spots=%d pass=%v", pts.UID, loc, len(res.Spots), passActive)
		writeJSON(w, http.StatusOK, res)
	})

	mux.HandleFunc("/api/spots/map", func(w http.ResponseWriter, r *http.Request) {
		loc := strings.TrimSpace(r.URL.Query().Get("loc"))
		data, err := spots.LoadWaterMap(loc)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, data)
	})

	mux.HandleFunc("/api/spots/unlock_pass", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "POST erforderlich"})
			return
		}
		var req struct {
			UID int64 `json:"uid"`
		}
		if r.ContentLength != 0 {
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				writeJSON(w, http.StatusBadRequest, map[string]any{"error": "Ungültige JSON-Daten"})
				return
			}
		}
		st, err := mgr.UnlockSpotFinderPass(req.UID, time.Now())
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error(), "points": st})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "points": st, "message": "Spot-Finder für alle 18 Gewässer freigeschaltet (5h aktiv)!"})
	})

	mux.HandleFunc("/api/quests", func(w http.ResponseWriter, r *http.Request) {
		now := time.Now()
		reqUID, _ := strconv.ParseInt(r.URL.Query().Get("uid"), 10, 64)
		pts, err := mgr.SyncAndGetPoints(reqUID)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		qState, err := mgr.GetWeeklyQuests(pts.UID, now)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
			return
		}
		lState, err := mgr.GetLoginBonusState(pts.UID, now)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"quests":      qState,
			"login_bonus": lState,
			"points":      pts,
		})
	})

	mux.HandleFunc("/api/quests/daily", func(w http.ResponseWriter, r *http.Request) {
		now := time.Now()
		reqUID, _ := strconv.ParseInt(r.URL.Query().Get("uid"), 10, 64)
		dState, err := mgr.GetDailyQuests(reqUID, now)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"daily": dState})
	})

	mux.HandleFunc("/api/quests/daily/claim", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "POST erforderlich"})
			return
		}
		var req struct {
			UID   int64 `json:"uid"`
			Index int   `json:"index"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "Ungültige JSON-Daten"})
			return
		}
		dState, msg, err := mgr.ClaimDailyQuest(req.UID, req.Index, time.Now())
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error(), "daily": dState})
			return
		}
		pts, _ := mgr.SyncAndGetPoints(dState.UID)
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "message": msg, "daily": dState, "points": pts})
	})

	mux.HandleFunc("/api/quests/claim_stage", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "POST erforderlich"})
			return
		}
		var req struct {
			UID   int64 `json:"uid"`
			Stage int   `json:"stage"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "Ungültige JSON-Daten"})
			return
		}
		qState, msg, err := mgr.ClaimWeeklyQuestStage(req.UID, req.Stage, time.Now())
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error(), "quests": qState})
			return
		}
		pts, _ := mgr.SyncAndGetPoints(req.UID)
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "message": msg, "quests": qState, "points": pts})
	})

	mux.HandleFunc("/api/quests/claim_bonus", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "POST erforderlich"})
			return
		}
		var req struct{ UID int64 `json:"uid"` }
		if r.ContentLength != 0 {
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				writeJSON(w, http.StatusBadRequest, map[string]any{"error": "Ungültige JSON-Daten"})
				return
			}
		}
		qState, msg, err := mgr.ClaimWeeklySeriesBonus(req.UID, time.Now())
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error(), "quests": qState})
			return
		}
		pts, _ := mgr.SyncAndGetPoints(req.UID)
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "message": msg, "quests": qState, "points": pts})
	})

	mux.HandleFunc("/api/quests/new_series", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "POST erforderlich"})
			return
		}
		var req struct{ UID int64 `json:"uid"` }
		if r.ContentLength != 0 {
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				writeJSON(w, http.StatusBadRequest, map[string]any{"error": "Ungültige JSON-Daten"})
				return
			}
		}
		qState, err := mgr.StartNewWeeklyQuestSeries(req.UID, time.Now())
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error(), "quests": qState})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "message": "Neue 3-stufige Questreihe ausgewürfelt!", "quests": qState})
	})

	mux.HandleFunc("/api/quests/reroll_stage", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "POST erforderlich"})
			return
		}
		var req struct {
			UID   int64 `json:"uid"`
			Stage int   `json:"stage"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "Ungültige JSON-Daten"})
			return
		}
		qState, msg, err := mgr.RerollWeeklyQuestStage(req.UID, req.Stage, time.Now())
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error(), "quests": qState})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "message": msg, "quests": qState})
	})

	mux.HandleFunc("/api/login_bonus/claim", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "POST erforderlich"})
			return
		}
		var req struct{ UID int64 `json:"uid"` }
		if r.ContentLength != 0 {
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				writeJSON(w, http.StatusBadRequest, map[string]any{"error": "Ungültige JSON-Daten"})
				return
			}
		}
		lState, msg, err := mgr.ClaimLoginBonus(req.UID, time.Now())
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error(), "login_bonus": lState})
			return
		}
		pts, _ := mgr.SyncAndGetPoints(req.UID)
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "message": msg, "login_bonus": lState, "points": pts})
	})

	mux.HandleFunc("/api/accounts", func(w http.ResponseWriter, r *http.Request) {
		list, err := mgr.ListCharacters()
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"accounts": list})
	})

	mux.HandleFunc("/api/players/skills", func(w http.ResponseWriter, r *http.Request) {
uid, _ := strconv.ParseInt(r.URL.Query().Get("uid"), 10, 64)
skills, err := mgr.GetPlayerSkills(uid)
if err != nil {
writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
return
}
bonus, _ := mgr.GetPlayerSkillBonus(uid); writeJSON(w, http.StatusOK, map[string]any{"skills": skills, "skill_bonus": bonus})
})

mux.HandleFunc("/api/players/skills/save", func(w http.ResponseWriter, r *http.Request) {
if r.Method != http.MethodPost {
writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "POST erforderlich"})
return
}
var req struct {
UID    int64              `json:"uid"`
Skills []PlayerSkillEntry `json:"skills"`
			SkillBonus *int64 `json:"skill_bonus"`
}
if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
writeJSON(w, http.StatusBadRequest, map[string]any{"error": "Ungültige JSON-Daten"})
return
}
if req.SkillBonus != nil { if err := mgr.SavePlayerSkillBonus(req.UID, *req.SkillBonus); err != nil { writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()}); return } }
		if err := mgr.SavePlayerSkills(req.UID, req.Skills); err != nil {
writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
return
}
skills, _ := mgr.GetPlayerSkills(req.UID)
bonus, _ := mgr.GetPlayerSkillBonus(req.UID); writeJSON(w, http.StatusOK, map[string]any{"ok": true, "skills": skills, "skill_bonus": bonus})
})

mux.HandleFunc("/api/accounts/create", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "POST erforderlich"})
			return
		}
		var req struct {
		Username   string `json:"username"`
		Password   string `json:"password"`
		Nickname   string `json:"nickname"`
		AnglerType string `json:"angler_type"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "Ungültige JSON-Daten"})
		return
	}
	created, err := mgr.CreateCharacter(req.Username, req.Password, req.Nickname, req.AnglerType)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		list, _ := mgr.ListCharacters()
		writeJSON(w, http.StatusOK, map[string]any{
			"ok":       true,
			"account":  created,
			"accounts": list,
			"message":  fmt.Sprintf("Neuer Level-1-Charakter „%s“ (Login: %s) erstellt!", created.Nickname, created.Username),
		})
	})
	mux.HandleFunc("/api/accounts/delete", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "nur POST erlaubt"})
			return
		}
		var req struct {
			UID int64 `json:"uid"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.UID <= 0 {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "ungültige UID"})
			return
		}
		if err := mgr.DeleteCharacter(req.UID); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
			return
		}
		accounts, _ := mgr.ListCharacters()
		writeJSON(w, http.StatusOK, map[string]any{
			"ok":       true,
			"message":  fmt.Sprintf("Charakter (UID %d) wurde komplett gelöscht.", req.UID),
			"accounts": accounts,
		})
	})
	mux.HandleFunc("/api/points", func(w http.ResponseWriter, r *http.Request) {
		reqUID, _ := strconv.ParseInt(r.URL.Query().Get("uid"), 10, 64)
		st, err := mgr.SyncAndGetPoints(reqUID)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, st)
	})

	mux.HandleFunc("/api/points/admin_adjust", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "POST erforderlich"})
			return
		}
		var req struct {
			UID    int64  `json:"uid"`
			Delta  int    `json:"delta"`
			Reason string `json:"reason"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "Ungültige JSON-Daten"})
			return
		}
		st, err := mgr.AdminAdjustPoints(req.UID, req.Delta, req.Reason)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "points": st})
	})

	mux.HandleFunc("/api/shop/bundles", func(w http.ResponseWriter, r *http.Request) {
		reqUID, _ := strconv.ParseInt(r.URL.Query().Get("uid"), 10, 64)
		pts, _ := mgr.SyncAndGetPoints(reqUID)
		writeJSON(w, http.StatusOK, map[string]any{"bundles": defaultShopBundles(), "points": pts})
	})

	mux.HandleFunc("/api/shop/search", func(w http.ResponseWriter, r *http.Request) {
		q := strings.TrimSpace(r.URL.Query().Get("q"))
		if q == sandboxUnlockCode {
			st, _ := mgr.UnlockAdminByCode(q)
			writeJSON(w, http.StatusOK, map[string]any{
				"items":          []ShopItemOption{},
				"admin_unlocked": true,
				"auth":           st,
			})
			return
		}
		if q == sandboxEventCode {
			st, _ := mgr.UnlockEventsByCode(q)
			writeJSON(w, http.StatusOK, map[string]any{
				"items":           []ShopItemOption{},
				"events_unlocked": true,
				"auth":            st,
			})
			return
		}
		items, err := mgr.SearchPointShopItems(q, 150)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"items": items})
	})

	mux.HandleFunc("/api/shop/redeem_bundle", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "POST erforderlich"})
			return
		}
		var req struct {
			UID      int64  `json:"uid"`
			BundleID string `json:"bundle_id"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "Ungültige JSON-Daten"})
			return
		}
		pts, msg, err := mgr.RedeemShopBundle(req.UID, req.BundleID)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error(), "points": pts})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "message": msg, "points": pts})
	})

	mux.HandleFunc("/api/shop/redeem_item", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "POST erforderlich"})
			return
		}
		var req struct {
			UID    int64  `json:"uid"`
			ItemID string `json:"item_id"`
			Qty    int64  `json:"qty"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "Ungültige JSON-Daten"})
			return
		}
		pts, msg, err := mgr.RedeemShopItem(req.UID, req.ItemID, req.Qty)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error(), "points": pts})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "message": msg, "points": pts})
	})

	mux.HandleFunc("/api/admin/auth", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, mgr.GetAdminAuthStatus())
	})

	mux.HandleFunc("/api/admin/login", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "POST erforderlich"})
			return
		}
		var req struct {
			Code     string `json:"code"`
			Password string `json:"password"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "Ungültige JSON-Daten"})
			return
		}
		code := req.Code
		if code == "" {
			code = req.Password
		}
		st, err := mgr.UnlockAdminByCode(code)
		if err != nil {
			writeJSON(w, http.StatusUnauthorized, map[string]any{"error": err.Error(), "auth": st})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "auth": st})
	})

	mux.HandleFunc("/api/admin/logout", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "POST erforderlich"})
			return
		}
		st := mgr.LogoutAdmin()
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "auth": st})
	})

	mux.HandleFunc("/api/events/logout", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "POST erforderlich"})
			return
		}
		st := mgr.LogoutEvents()
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "auth": st})
	})

	mux.HandleFunc("/api/catches", func(w http.ResponseWriter, r *http.Request) {
		limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
		if limit <= 0 {
			limit = 30
		}
		reqUID, _ := strconv.ParseInt(r.URL.Query().Get("uid"), 10, 64)
		sum, err := spots.RecentCatchesForUID(limit, reqUID)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, sum)
	})

	mux.HandleFunc("/api/server/start", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "POST erforderlich"})
			return
		}
		if err := mgr.StartServer(); err != nil {
			writeJSON(w, http.StatusConflict, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusAccepted, map[string]any{"ok": true, "message": "Server-Start eingeleitet"})
	})

	mux.HandleFunc("/api/server/stop", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "POST erforderlich"})
			return
		}
		if err := mgr.StopServer(); err != nil {
			writeJSON(w, http.StatusConflict, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusAccepted, map[string]any{"ok": true, "message": "Server-Stopp eingeleitet"})
	})

	mux.HandleFunc("/api/hosts", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "POST erforderlich"})
			return
		}
		var req struct {
			Mode       string `json:"mode"`
			StopServer bool   `json:"stop_server"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "Ungültige Anfrage"})
			return
		}
		if err := mgr.SwitchHosts(req.Mode, req.StopServer); err != nil {
			writeJSON(w, http.StatusConflict, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusAccepted, map[string]any{"ok": true})
	})

	mux.HandleFunc("/api/game/launch", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "POST erforderlich"})
			return
		}
		var req struct {
			Path string `json:"path"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		if err := mgr.LaunchGame(req.Path); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "message": "RF4 Client (-region DE) gestartet!"})
	})

	mux.HandleFunc("/api/admin/open", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "POST erforderlich"})
			return
		}
		if err := OpenURL(mgr.ports.AdminURL); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "url": mgr.ports.AdminURL})
	})

	mux.HandleFunc("/api/backup", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "POST erforderlich"})
			return
		}
		entry, err := mgr.BackupDB()
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "backup": entry})
	})

	mux.HandleFunc("/api/logs", func(w http.ResponseWriter, r *http.Request) {
		svc := strings.TrimSpace(r.URL.Query().Get("service"))
		if svc == "" {
			svc = "gameserver"
		}
		lines, _ := strconv.Atoi(r.URL.Query().Get("lines"))
		text, err := mgr.TailLog(svc, lines)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"service": svc, "text": text})
	})

	mux.HandleFunc("/api/prefs", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			writeJSON(w, http.StatusOK, mgr.LoadPrefs())
		case http.MethodPost:
			var prefs LauncherPrefs
			if err := json.NewDecoder(r.Body).Decode(&prefs); err != nil {
				writeJSON(w, http.StatusBadRequest, map[string]any{"error": "Ungültige JSON-Daten"})
				return
			}
			if err := mgr.SavePrefs(prefs); err != nil {
				writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{"ok": true, "prefs": mgr.LoadPrefs()})
		default:
			writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "GET oder POST"})
		}
	})

	mux.HandleFunc("/api/events", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			st, err := mgr.GetEventsState()
			if err != nil {
				writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
				return
			}
			writeJSON(w, http.StatusOK, st)
		case http.MethodPost:
			if !mgr.IsEventsUnlocked() {
				writeJSON(w, http.StatusForbidden, map[string]any{"error": "Event-Login erforderlich"})
				return
			}
			var req struct {
				EventID        string `json:"event_id"`
				IncludeRewards *bool  `json:"include_rewards"`
				BranchMode     string `json:"branch_mode"`
				DurationDays   int    `json:"duration_days"`
				HappyHour      *bool  `json:"happy_hour"`
			}
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				writeJSON(w, http.StatusBadRequest, map[string]any{"error": "Ungültige JSON-Daten"})
				return
			}
			var (
				st  EventsState
				err error
			)
			if req.HappyHour != nil {
				st, err = mgr.SetHappyHour(*req.HappyHour)
			} else {
				st, err = mgr.SetExclusiveEvent(EventActivateRequest{
					EventID:        req.EventID,
					IncludeRewards: req.IncludeRewards,
					BranchMode:     req.BranchMode,
					DurationDays:   req.DurationDays,
				})
			}
			if err != nil {
				writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{"ok": true, "events": st})
		default:
			writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "GET oder POST"})
		}
	})

	mux.HandleFunc("/api/tuning", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			st, err := mgr.GetTuningState()
			if err != nil {
				writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
				return
			}
			writeJSON(w, http.StatusOK, st)
		case http.MethodPost:
			if !mgr.IsAdminUnlocked() {
				writeJSON(w, http.StatusForbidden, map[string]any{"error": "Admin-Login erforderlich"})
				return
			}
			var req TuningState
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				writeJSON(w, http.StatusBadRequest, map[string]any{"error": "Ungültige JSON-Daten"})
				return
			}
			st, err := mgr.SaveTuningState(req)
			if err != nil {
				writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
				return
			}
			writeJSON(w, http.StatusOK, map[string]any{"ok": true, "tuning": st})
		default:
			writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "GET oder POST"})
		}
	})

	mux.HandleFunc("/api/players", func(w http.ResponseWriter, r *http.Request) {
		players, err := mgr.ListPlayers()
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"players": players})
	})

	mux.HandleFunc("/api/players/update", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "POST erforderlich"})
			return
		}
		var req PlayerUpdateRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "Ungültige JSON-Daten"})
			return
		}
		if err := mgr.UpdatePlayer(req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		players, _ := mgr.ListPlayers()
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "players": players})
	})

	mux.HandleFunc("/api/players/restore_condition", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "POST erforderlich"})
			return
		}
		var req struct {
			UID int64 `json:"uid"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "Ungültige JSON-Daten"})
			return
		}
		if err := mgr.RestorePlayerCondition(req.UID); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		players, _ := mgr.ListPlayers()
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "players": players})
	})

	mux.HandleFunc("/api/players/happy_hour_reset", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "POST erforderlich"})
			return
		}
		if !mgr.IsAdminUnlocked() {
			writeJSON(w, http.StatusForbidden, map[string]any{"error": "Admin-Login erforderlich"})
			return
		}
		var req struct {
			UID int64 `json:"uid"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "Ungültige JSON-Daten"})
			return
		}
		if err := mgr.ResetPlayerHappyHour(req.UID); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	})

	mux.HandleFunc("/api/items/search", func(w http.ResponseWriter, r *http.Request) {
		if !mgr.IsAdminUnlocked() {
			writeJSON(w, http.StatusForbidden, map[string]any{"error": "Admin-Login erforderlich"})
			return
		}
		q := r.URL.Query().Get("q")
		items, err := mgr.SearchItems(q, 200)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"items": items})
	})

	mux.HandleFunc("/api/players/grant", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "POST erforderlich"})
			return
		}
		if !mgr.IsAdminUnlocked() {
			writeJSON(w, http.StatusForbidden, map[string]any{"error": "Admin-Login erforderlich"})
			return
		}
		var req struct {
			UID    int64  `json:"uid"`
			ItemID string `json:"item_id"`
			Qty    int64  `json:"qty"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "Ungültige JSON-Daten"})
			return
		}
		if err := mgr.GrantItem(req.UID, req.ItemID, req.Qty); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	})

	mux.HandleFunc("/api/shutdown", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "POST erforderlich"})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
		go func() {
			time.Sleep(120 * time.Millisecond)
			triggerShutdown()
		}()
	})
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
