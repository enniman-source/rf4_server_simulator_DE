package main

import (
"context"
"crypto/sha1"
"encoding/hex"
"encoding/json"
"errors"
"fmt"
"math"
"sort"
"strconv"
"strings"
"time"
"unicode/utf8"

"rf4server/internal/gameserver"
"rf4server/internal/i18n"
"rf4server/internal/store"
)

// TuningState holds safe player-facing server comfort & gameplay settings
// (deliberately excluding ecology/fish weights & bait rules so the calibrated 18 waters stay protected).
type TuningState struct {
WorkshopInstantRepair  bool    `json:"workshop_instant_repair"`
ConditionHealthOn      bool    `json:"condition_health_enabled"`
ConditionFishingPause  bool    `json:"condition_fishing_pause_enabled"`
HappyHourEnabled       bool    `json:"happy_hour_enabled"`
HappyHourDailyMinutes  int     `json:"happy_hour_daily_minutes"`
BiteOffEnabled         bool    `json:"bite_off_enabled"`
BiteDelayScale         float64 `json:"bite_delay_scale"`
SonarEcho              bool    `json:"sonar_echo"`
SkillGainMode          string  `json:"skill_gain_mode"` // native, fixed100
CommunityLevelSets     bool    `json:"community_level_sets_enabled"`
EarlyDoubleSkillPoints bool    `json:"early_double_skill_points"`
}

// CharacterAccount represents a player login account + linked character summary (never exposes password hash).
type CharacterAccount struct {
UID       int64   `json:"uid"`
Username  string  `json:"username"`
Nickname  string  `json:"nickname"`
Level     int64   `json:"level"`
Silver    float64 `json:"silver"`
Status    string  `json:"status"`
HasLogin  bool    `json:"has_login"`
CreatedAt string  `json:"created_at"`
}

type PlayerSummary struct {
UID            int64   `json:"uid"`
Name           string  `json:"name"`
Level          int64   `json:"level"`
XP             int64   `json:"xp"`
Silver         float64 `json:"silver"`
Gold           float64 `json:"gold"`
Membership     int64   `json:"membership"` // 0=Kein, 1=Zeitbegrenzt, 2=Dauerhaft
MembershipExp  int64   `json:"membership_exp"`
MembershipText string  `json:"membership_text"`
LastWaterDE    string  `json:"last_water_de"`
EnergyPct      int     `json:"energy_pct"`
HealthPct      int     `json:"health_pct"`
ComfortPct     int     `json:"comfort_pct"`
}

type PlayerUpdateRequest struct {
UID        int64    `json:"uid"`
Name       *string  `json:"name"`
Level      *int64   `json:"level"`
Silver     *float64 `json:"silver"` // human silver, converted to *100 cents
Gold       *float64 `json:"gold"`   // human gold, converted to *100 cents
Membership *int64   `json:"membership"`
PremDays   *int64   `json:"prem_days"`
}

type ItemSearchResult struct {
ItemID      string `json:"item_id"`
NameDE      string `json:"name_de"`
Kind        string `json:"kind"`
CategoryTag string `json:"category_tag,omitempty"`
EventTag    string `json:"event_tag,omitempty"`
}

var skillGainKeys = []string{
"skill_gain_pct_float",
"skill_gain_pct_spin",
"skill_gain_pct_bottom",
"skill_gain_pct_sea",
"skill_gain_pct_baits",
"skill_gain_pct_groundbait",
"skill_gain_pct_lures",
"skill_gain_pct_cooking",
}

func (m *Manager) GetTuningState() (TuningState, error) {
st := TuningState{
WorkshopInstantRepair:  true,
ConditionHealthOn:      false,
ConditionFishingPause:  false,
HappyHourEnabled:       true,
HappyHourDailyMinutes:  60,
BiteOffEnabled:         false,
BiteDelayScale:         0.90,
SonarEcho:              true,
SkillGainMode:          "native",
CommunityLevelSets:     true,
EarlyDoubleSkillPoints: true,
}
if !fileExists(m.dbPath) {
return st, nil
}
db, err := openReadOnlyDB(m.dbPath)
if err != nil {
return st, err
}
defer db.Close()

vals := map[string]string{}
rows, err := db.Query(`SELECT key, value FROM tunables`)
if err != nil {
return st, err
}
defer rows.Close()
for rows.Next() {
var k, v string
if err := rows.Scan(&k, &v); err == nil {
vals[k] = strings.TrimSpace(v)
}
}

if v, ok := vals["workshop_instant_repair"]; ok {
st.WorkshopInstantRepair = v == "1"
}
if v, ok := vals["condition_health_enabled"]; ok {
st.ConditionHealthOn = v == "1"
}
if v, ok := vals["condition_fishing_pause_enabled"]; ok {
st.ConditionFishingPause = v == "1"
}
if v, ok := vals["happy_hour_enabled"]; ok {
st.HappyHourEnabled = v == "1"
}
if v, ok := vals["happy_hour_daily_minutes"]; ok {
if n, err := strconv.Atoi(v); err == nil && n >= 15 {
st.HappyHourDailyMinutes = n
}
}
if v, ok := vals["bite_off_enabled"]; ok {
st.BiteOffEnabled = v == "1"
}
if v, ok := vals["bite_delay_scale"]; ok {
if f, err := strconv.ParseFloat(v, 64); err == nil && f >= 0.3 && f <= 2.0 {
st.BiteDelayScale = round2(f)
}
}
if v, ok := vals["sonar_echo"]; ok {
st.SonarEcho = v == "1"
}
if v, ok := vals["community_level_sets_enabled"]; ok {
st.CommunityLevelSets = v == "1"
}
if v, ok := vals["early_double_skill_points"]; ok {
st.EarlyDoubleSkillPoints = v == "1"
}
all100 := true
for _, k := range skillGainKeys {
if vals[k] != "100" && vals[k] != "100.0" {
all100 = false
break
}
}
if all100 {
st.SkillGainMode = "fixed100"
}
return st, nil
}

func (m *Manager) SaveTuningState(req TuningState) (TuningState, error) {
if !fileExists(m.dbPath) {
return TuningState{}, errors.New("Datenbank data/rf4server.db nicht gefunden")
}
if req.HappyHourDailyMinutes < 15 {
req.HappyHourDailyMinutes = 15
}
if req.HappyHourDailyMinutes > 1440 {
req.HappyHourDailyMinutes = 1440
}
if req.BiteDelayScale < 0.40 {
req.BiteDelayScale = 0.40
}
if req.BiteDelayScale > 1.60 {
req.BiteDelayScale = 1.60
}
boolStr := func(b bool) string {
if b {
return "1"
}
return "0"
}

db, err := openReadWriteDB(m.dbPath)
if err != nil {
return TuningState{}, err
}
defer db.Close()

tx, err := db.Begin()
if err != nil {
return TuningState{}, err
}
defer tx.Rollback()

nowTs := float64(time.Now().Unix())
upsert := func(k, v string) error {
_, err := tx.Exec(`
INSERT INTO tunables(key, value, updated_by, updated_ts)
VALUES (?, ?, 'rf4_launcher', ?)
ON CONFLICT(key) DO UPDATE SET
value = excluded.value,
updated_by = excluded.updated_by,
updated_ts = excluded.updated_ts
`, k, v, nowTs)
return err
}

updates := [][2]string{
{"workshop_instant_repair", boolStr(req.WorkshopInstantRepair)},
{"condition_health_enabled", boolStr(req.ConditionHealthOn)},
{"condition_fishing_pause_enabled", boolStr(req.ConditionFishingPause)},
{"happy_hour_enabled", boolStr(req.HappyHourEnabled)},
{"happy_hour_daily_minutes", strconv.Itoa(req.HappyHourDailyMinutes)},
{"bite_off_enabled", boolStr(req.BiteOffEnabled)},
{"bite_delay_scale", fmt.Sprintf("%.2f", req.BiteDelayScale)},
{"sonar_echo", boolStr(req.SonarEcho)},
{"community_level_sets_enabled", boolStr(req.CommunityLevelSets)},
{"early_double_skill_points", boolStr(req.EarlyDoubleSkillPoints)},
}
for _, kv := range updates {
if err := upsert(kv[0], kv[1]); err != nil {
return TuningState{}, err
}
}

// Apply skill gain mode across all 8 skill categories.
if req.SkillGainMode == "fixed100" {
for _, k := range skillGainKeys {
if err := upsert(k, "100"); err != nil {
return TuningState{}, err
}
}
} else {
for _, k := range skillGainKeys {
if _, err := tx.Exec(`DELETE FROM tunables WHERE key = ?`, k); err != nil {
return TuningState{}, err
}
}
}

if _, err := tx.Exec(`INSERT INTO admin_queue(payload, created_ts) VALUES (?, ?)`, `{"op":"reload_tunables"}`, nowTs); err != nil {
return TuningState{}, err
}
if err := tx.Commit(); err != nil {
return TuningState{}, err
}
return m.GetTuningState()
}

func (m *Manager) ListPlayers() ([]PlayerSummary, error) {
if !fileExists(m.dbPath) {
return []PlayerSummary{}, nil
}
db, err := openReadOnlyDB(m.dbPath)
if err != nil {
return nil, err
}
defer db.Close()

levelToWater := map[string]string{}
for _, w := range AllWaters {
levelToWater[w.LevelKey] = w.NameDE
}

rows, err := db.Query(`
SELECT p.uid, p.name, p.level, p.xp, p.silver, p.gold,
       p.membership, p.membership_exp, COALESCE(p.last_level_key, ''),
       COALESCE(c.primary_value, 1.0), COALESCE(c.secondary_value, 1.0), COALESCE(c.comfort_value, 1.0)
FROM profile p
LEFT JOIN player_condition c ON c.uid = p.uid
ORDER BY p.uid ASC
`)
if err != nil {
return nil, err
}
defer rows.Close()

out := []PlayerSummary{}
for rows.Next() {
var ps PlayerSummary
var silverCents, goldCents int64
var lastLvl string
var pri, sec, comf float64
if err := rows.Scan(&ps.UID, &ps.Name, &ps.Level, &ps.XP, &silverCents, &goldCents,
&ps.Membership, &ps.MembershipExp, &lastLvl, &pri, &sec, &comf); err != nil {
continue
}
ps.Silver = round2(float64(silverCents) / 100.0)
ps.Gold = round2(float64(goldCents) / 100.0)
if wName, ok := levelToWater[lastLvl]; ok {
ps.LastWaterDE = wName
} else if lastLvl != "" {
ps.LastWaterDE = lastLvl
} else {
ps.LastWaterDE = "—"
}
ps.EnergyPct = clampPct(pri)
ps.HealthPct = clampPct(sec)
ps.ComfortPct = clampPct(comf)
switch ps.Membership {
case 2:
ps.MembershipText = "Dauerhaft Premium"
case 1:
if ps.MembershipExp > time.Now().Unix() {
days := int((ps.MembershipExp - time.Now().Unix() + 86399) / 86400)
ps.MembershipText = fmt.Sprintf("Premium (%d Tage)", days)
} else {
ps.MembershipText = "Abgelaufen"
}
default:
ps.MembershipText = "Kein Premium"
}
out = append(out, ps)
}
return out, nil
}

func clampPct(v float64) int {
p := int(math.Round(v * 100.0))
if p < 0 {
return 0
}
if p > 100 {
return 100
}
return p
}

func (m *Manager) UpdatePlayer(req PlayerUpdateRequest) error {
if req.UID <= 0 {
return errors.New("Ungültige Spieler-UID")
}
if !fileExists(m.dbPath) {
return errors.New("Datenbank data/rf4server.db nicht gefunden")
}
db, err := openReadWriteDB(m.dbPath)
if err != nil {
return err
}
defer db.Close()

var curName string
var curLvl, curXP, curSilver, curGold, curMem, curMemExp int64
if err := db.QueryRow(`SELECT name, level, xp, silver, gold, membership, membership_exp FROM profile WHERE uid=?`, req.UID).
Scan(&curName, &curLvl, &curXP, &curSilver, &curGold, &curMem, &curMemExp); err != nil {
return errors.New("Spielerprofil nicht gefunden")
}

name := curName
if req.Name != nil && strings.TrimSpace(*req.Name) != "" {
name = strings.TrimSpace(*req.Name)
}
var reqLvl *int64
if req.Level != nil {
v := *req.Level
if v < 1 {
v = 1
}
if v > 60 {
v = 60
}
reqLvl = &v
}
lvl, xpAfter := gameserver.AdminResolveLevelXP(reqLvl, nil, curLvl, curXP)

silver := curSilver
if req.Silver != nil && *req.Silver >= 0 {
silver = int64(math.Round(*req.Silver * 100.0))
}
gold := curGold
if req.Gold != nil && *req.Gold >= 0 {
gold = int64(math.Round(*req.Gold * 100.0))
}

mem, memExp := curMem, curMemExp
if req.Membership != nil {
mem = *req.Membership
switch mem {
case 0:
memExp = 0
case 1:
days := int64(30)
if req.PremDays != nil && *req.PremDays > 0 {
days = *req.PremDays
}
memExp = time.Now().Add(time.Duration(days) * 24 * time.Hour).Unix()
case 2:
memExp = 0
default:
return errors.New("Ungültiger Premium-Status")
}
}

tx, err := db.Begin()
if err != nil {
return err
}
defer tx.Rollback()

nowTs := float64(time.Now().Unix())
if _, err := tx.Exec(`
UPDATE profile SET name=?, level=?, xp=?, silver=?, gold=?, membership=?, membership_exp=?, updated_ts=?
WHERE uid=?
`, name, lvl, xpAfter, silver, gold, mem, memExp, nowTs, req.UID); err != nil {
return err
}
payload, _ := json.Marshal(map[string]any{"op": "refresh_player", "uid": req.UID})
if _, err := tx.Exec(`INSERT INTO admin_queue(payload, created_ts) VALUES (?, ?)`, string(payload), nowTs); err != nil {
return err
}
return tx.Commit()
}

func (m *Manager) RestorePlayerCondition(uid int64) error {
if uid <= 0 {
return errors.New("Ungültige Spieler-UID")
}
db, err := openReadWriteDB(m.dbPath)
if err != nil {
return err
}
defer db.Close()

tx, err := db.Begin()
if err != nil {
return err
}
defer tx.Rollback()

nowTs := float64(time.Now().Unix())
if _, err := tx.Exec(`
INSERT INTO player_condition(uid, primary_value, secondary_value, comfort_value, luck_penalty, updated_ts)
VALUES (?, 1.0, 1.0, 1.0, 0.0, ?)
ON CONFLICT(uid) DO UPDATE SET
primary_value = 1.0, secondary_value = 1.0, comfort_value = 1.0, luck_penalty = 0.0, updated_ts = excluded.updated_ts
`, uid, nowTs); err != nil {
return err
}
payload, _ := json.Marshal(map[string]any{"op": "refresh_player", "uid": uid})
if _, err := tx.Exec(`INSERT INTO admin_queue(payload, created_ts) VALUES (?, ?)`, string(payload), nowTs); err != nil {
return err
}
return tx.Commit()
}

func (m *Manager) ResetPlayerHappyHour(uid int64) error {
if uid <= 0 {
return errors.New("Ungültige Spieler-UID")
}
db, err := openReadWriteDB(m.dbPath)
if err != nil {
return err
}
defer db.Close()

nowTs := float64(time.Now().Unix())
payload, _ := json.Marshal(map[string]any{"op": "reset_happy_hour", "uid": uid})
_, err = db.Exec(`INSERT INTO admin_queue(payload, created_ts) VALUES (?, ?)`, string(payload), nowTs)
return err
}

func (m *Manager) SearchItems(query string, limit int) ([]ItemSearchResult, error) {
queries := expandSearchQueries(query)
if len(queries) == 0 || len(queries[0]) < 2 {
return []ItemSearchResult{}, nil
}
if limit <= 0 || limit > 250 {
limit = 200
}
if !fileExists(m.dbPath) {
return []ItemSearchResult{}, nil
}
db, err := openReadOnlyDB(m.dbPath)
if err != nil {
return nil, err
}
defer db.Close()

deNames := i18n.ItemNames("de")
enNames := i18n.ItemNames("en")

rows, err := db.Query(`SELECT item_id, COALESCE(category, 0), COALESCE(kind, ''), COALESCE(brand, ''), COALESCE(attrs_json, '{}') FROM item_def ORDER BY item_id ASC`)
if err != nil {
return nil, err
}
defer rows.Close()

type scoredMatch struct {
res   ItemSearchResult
score int
}
matches := []scoredMatch{}
for rows.Next() {
var id, kind, brand, attrs string
var cat int
if err := rows.Scan(&id, &cat, &kind, &brand, &attrs); err != nil {
continue
}
name, catTag, evTag, hay := resolveLauncherItemMeta(id, cat, kind, brand, attrs, deNames, enNames)
if matchesAnySearchQuery(hay, queries) {
matches = append(matches, scoredMatch{
res:   ItemSearchResult{ItemID: id, NameDE: name, Kind: kind, CategoryTag: catTag, EventTag: evTag},
score: itemSearchPriority(name, id, cat, queries),
})
}
}
sort.Slice(matches, func(i, j int) bool {
if matches[i].score != matches[j].score {
return matches[i].score > matches[j].score
}
return matches[i].res.NameDE < matches[j].res.NameDE
})
if len(matches) > limit {
matches = matches[:limit]
}
out := make([]ItemSearchResult, len(matches))
for i := range matches {
out[i] = matches[i].res
}
return out, nil
}

func (m *Manager) GrantItem(uid int64, itemID string, qty int64) error {
itemID = strings.TrimSpace(itemID)
if uid <= 0 || itemID == "" {
return errors.New("Spieler und Item-ID erforderlich")
}
if qty < 1 {
qty = 1
}
if qty > 999 {
qty = 999
}
db, err := openReadWriteDB(m.dbPath)
if err != nil {
return err
}
defer db.Close()

var exists int
if err := db.QueryRow(`SELECT COUNT(*) FROM item_def WHERE item_id = ?`, itemID).Scan(&exists); err != nil || exists == 0 {
return fmt.Errorf("Item '%s' existiert nicht im Katalog", itemID)
}
nowTs := float64(time.Now().Unix())
payload, _ := json.Marshal(map[string]any{
"op": "grant_item", "uid": uid, "item_id": itemID, "qty": qty,
})
_, err = db.Exec(`INSERT INTO admin_queue(payload, created_ts) VALUES (?, ?)`, string(payload), nowTs)
return err
}

func (m *Manager) EnsureCommunityDefaults() {
if m == nil || !fileExists(m.dbPath) {
return
}
db, err := openReadWriteDB(m.dbPath)
if err != nil {
return
}
defer db.Close()

nowTs := float64(time.Now().Unix())
inserted := false
for _, kv := range [][2]string{
{"community_level_sets_enabled", "1"},
{"early_double_skill_points", "1"},
} {
res, err := db.Exec(`
INSERT OR IGNORE INTO tunables(key, value, updated_by, updated_ts)
VALUES (?, ?, 'rf4_launcher_default', ?)
`, kv[0], kv[1], nowTs)
if err == nil {
if n, _ := res.RowsAffected(); n > 0 {
inserted = true
}
}
}
if inserted {
_, _ = db.Exec(`INSERT INTO admin_queue(payload, created_ts) VALUES ('{"op":"reload_tunables"}', ?)`, nowTs)
}
}

func (m *Manager) ListCharacters() ([]CharacterAccount, error) {
if !fileExists(m.dbPath) {
return []CharacterAccount{}, nil
}
db, err := openReadOnlyDB(m.dbPath)
if err != nil {
return nil, err
}
defer db.Close()

rows, err := db.Query(`
SELECT a.userid, a.username, COALESCE(NULLIF(TRIM(p.name), ''), a.username), COALESCE(p.level, 1),
       COALESCE(p.silver, 0), COALESCE(a.status, 'active'), 1 AS has_login, COALESCE(a.created_ts, 0)
FROM gw_account a
LEFT JOIN profile p ON p.uid = a.userid
UNION ALL
SELECT p.uid, COALESCE(NULLIF(TRIM(p.name), ''), printf('uid_%d', p.uid)),
       COALESCE(NULLIF(TRIM(p.name), ''), printf('uid_%d', p.uid)),
       COALESCE(p.level, 1), COALESCE(p.silver, 0), 'profile_only', 0 AS has_login, COALESCE(p.created_ts, 0)
FROM profile p
WHERE NOT EXISTS (SELECT 1 FROM gw_account a WHERE a.userid = p.uid)
ORDER BY 1 ASC
`)
if err != nil {
return nil, err
}
defer rows.Close()

out := []CharacterAccount{}
for rows.Next() {
var c CharacterAccount
var silverCents int64
var hasLoginInt int64
var createdTS float64
if err := rows.Scan(&c.UID, &c.Username, &c.Nickname, &c.Level, &silverCents, &c.Status, &hasLoginInt, &createdTS); err != nil {
continue
}
c.HasLogin = hasLoginInt != 0
c.Silver = round2(float64(silverCents) / 100.0)
if createdTS > 0 {
c.CreatedAt = time.Unix(int64(createdTS), 0).Format("02.01.2006")
} else {
c.CreatedAt = "—"
}
out = append(out, c)
}
return out, nil
}

func (m *Manager) CreateCharacter(username, password, nickname, anglerType string) (CharacterAccount, error) {
if !fileExists(m.dbPath) {
return CharacterAccount{}, errors.New("Datenbank data/rf4server.db nicht gefunden")
}
username = strings.TrimSpace(username)
nickname = strings.TrimSpace(nickname)
if len(username) < 3 || len(username) > 24 {
return CharacterAccount{}, errors.New("Benutzername muss zwischen 3 und 24 Zeichen lang sein")
}
for _, r := range username {
if !((r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_' || r == '-' || r == '.') {
return CharacterAccount{}, errors.New("Benutzername darf nur Buchstaben, Zahlen sowie _ - . enthalten")
}
}
if len(password) < 4 || len(password) > 64 {
return CharacterAccount{}, errors.New("Passwort muss mindestens 4 Zeichen lang sein")
}
if utf8.RuneCountInString(nickname) > 24 {
return CharacterAccount{}, errors.New("Spielername darf maximal 24 Zeichen lang sein")
}
if nickname == "" {
nickname = username
}

st, err := store.Open(m.dbPath)
if err != nil {
return CharacterAccount{}, fmt.Errorf("Datenbank öffnen fehlgeschlagen: %w", err)
}
defer st.Close()

ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()

useridStart := int64(1000001)
if v, ok, err := st.KVGet(ctx, "userid_start"); err == nil && ok {
if n, perr := strconv.ParseInt(strings.TrimSpace(v), 10, 64); perr == nil && n > 0 {
useridStart = n
}
}

sum := sha1.Sum([]byte(password))
acc, err := st.CreateAccount(ctx, store.AccountInput{
Username:     username,
PasswordSHA1: hex.EncodeToString(sum[:]),
Nickname:     nickname,
CreatedBy:    "rf4_launcher",
Note:         "Im RF4 Launcher erstellt (Level 1)",
}, useridStart)
if err != nil {
if errors.Is(err, store.ErrAccountExists) {
return CharacterAccount{}, errors.New("Dieser Benutzername ist bereits vergeben")
}
return CharacterAccount{}, fmt.Errorf("Charakter konnte nicht erstellt werden: %w", err)
}

if anglerType == "" {
anglerType = "allrounder"
}
if db, err := openReadWriteDB(m.dbPath); err == nil {
_, _ = db.Exec(`INSERT INTO kv(k, v) VALUES(?, ?) ON CONFLICT(k) DO UPDATE SET v=excluded.v`,
fmt.Sprintf("angler_type:%d", acc.Userid), anglerType)
_ = db.Close()
}

return CharacterAccount{
UID:       acc.Userid,
Username:  acc.Username,
Nickname:  acc.ProfileName,
Level:     max(int64(1), acc.ProfileLevel),
Silver:    0,
Status:    acc.Status,
CreatedAt: time.Now().Format("02.01.2006"),
}, nil
}

func (m *Manager) DeleteCharacter(uid int64) error {
if uid <= 0 {
return errors.New("ungültige UID")
}
if !fileExists(m.dbPath) {
return errors.New("Datenbank data/rf4server.db nicht gefunden")
}

if _, err := m.BackupDB(); err != nil {
return fmt.Errorf("Backup vor dem Löschen fehlgeschlagen, nichts gelöscht: %w", err)
}

db, err := openReadWriteDB(m.dbPath)
if err != nil {
return err
}
defer db.Close()

var exists int
if err := db.QueryRow(`SELECT (SELECT COUNT(*) FROM gw_account WHERE userid = ?) + (SELECT COUNT(*) FROM profile WHERE uid = ?)`, uid, uid).Scan(&exists); err != nil {
return err
}
if exists == 0 {
return errors.New("Charakter nicht gefunden")
}

tx, err := db.Begin()
if err != nil {
return err
}
defer func() { _ = tx.Rollback() }()

rows, err := tx.Query(`SELECT name FROM sqlite_master WHERE type='table' AND name NOT LIKE 'sqlite_%'`)
if err != nil {
return err
}
var tables []string
for rows.Next() {
var name string
if err := rows.Scan(&name); err != nil {
_ = rows.Close()
return err
}
tables = append(tables, name)
}
if err := rows.Err(); err != nil {
_ = rows.Close()
return err
}
_ = rows.Close()

for _, tbl := range tables {
colRows, err := tx.Query(`SELECT name FROM pragma_table_info(?)`, tbl)
if err != nil {
return err
}
hasUID, hasUserID := false, false
for colRows.Next() {
var cname string
if err := colRows.Scan(&cname); err != nil {
_ = colRows.Close()
return err
}
switch cname {
case "uid":
hasUID = true
case "userid":
hasUserID = true
}
}
_ = colRows.Close()

quoted := `"` + strings.ReplaceAll(tbl, `"`, `""`) + `"`
if hasUID {
if _, err := tx.Exec(`DELETE FROM `+quoted+` WHERE uid = ?`, uid); err != nil {
return fmt.Errorf("Tabelle %s: %w", tbl, err)
}
}
if hasUserID {
if _, err := tx.Exec(`DELETE FROM `+quoted+` WHERE userid = ?`, uid); err != nil {
return fmt.Errorf("Tabelle %s: %w", tbl, err)
}
}
}

suffix := fmt.Sprintf("%%:%d", uid)
middle := fmt.Sprintf("%%:%d:%%", uid)
if _, err := tx.Exec(`DELETE FROM kv WHERE k LIKE ? OR k LIKE ?`, suffix, middle); err != nil {
return fmt.Errorf("kv: %w", err)
}
return tx.Commit()
}

// PlayerSkillEntry repräsentiert eine einzelne Fähigkeit (skill_id 1..11) in Prozent (0..100).
type PlayerSkillEntry struct {
SkillID int     `json:"skill_id"`
Label   string  `json:"label"`
Points  float64 `json:"points"`
}

var defaultSkillLabels = []struct {
ID    int
Label string
}{
{1, "Posenfischen"},
{2, "Spinnfischen"},
{3, "Grundangeln"},
{10, "Meeresangeln"},
{4, "Grundfutter mischen"},
{5, "Kunstköder bauen"},
{6, "Kochen"},
{11, "Köderherstellung"},
{7, "Spezialisierung 7"},
{8, "Spezialisierung 8"},
{9, "Spezialisierung 9"},
}

func (m *Manager) GetPlayerSkills(uid int64) ([]PlayerSkillEntry, error) {
if uid <= 0 || !fileExists(m.dbPath) {
return []PlayerSkillEntry{}, nil
}
db, err := openReadOnlyDB(m.dbPath)
if err != nil {
return nil, err
}
defer db.Close()

existing := map[int]float64{}
rows, err := db.Query(`SELECT skill_id, points FROM skill WHERE uid = ?`, uid)
if err == nil {
defer rows.Close()
for rows.Next() {
var id int
var pts float64
if rows.Scan(&id, &pts) == nil {
existing[id] = pts
}
}
}

out := make([]PlayerSkillEntry, 0, len(defaultSkillLabels))
for _, def := range defaultSkillLabels {
out = append(out, PlayerSkillEntry{
SkillID: def.ID,
Label:   def.Label,
Points:  existing[def.ID],
})
}
return out, nil
}

func (m *Manager) SavePlayerSkills(uid int64, skills []PlayerSkillEntry) error {
if uid <= 0 {
return errors.New("Ungültige Spieler-UID")
}
if !fileExists(m.dbPath) {
return errors.New("Datenbank data/rf4server.db nicht gefunden")
}
db, err := openReadWriteDB(m.dbPath)
if err != nil {
return err
}
defer db.Close()

tx, err := db.Begin()
if err != nil {
return err
}
defer tx.Rollback()

for _, s := range skills {
pts := s.Points
if pts < 0 {
pts = 0
}
if pts > 100 {
pts = 100
}
if _, err := tx.Exec(`
INSERT INTO skill(uid, skill_id, points) VALUES (?, ?, ?)
ON CONFLICT(uid, skill_id) DO UPDATE SET points = excluded.points
`, uid, s.SkillID, pts); err != nil {
return err
}
}

nowTs := float64(time.Now().Unix())
payload, _ := json.Marshal(map[string]any{"op": "refresh_player", "uid": uid})
_, _ = tx.Exec(`INSERT INTO admin_queue(payload, created_ts) VALUES (?, ?)`, string(payload), nowTs)
return tx.Commit()
}

const skillPointsOffset int64 = 140

func (m *Manager) GetPlayerSkillBonus(uid int64) (int64, error) {
	if uid <= 0 || !fileExists(m.dbPath) {
		return 0, nil
	}
	db, err := openReadOnlyDB(m.dbPath)
	if err != nil {
		return 0, err
	}
	defer db.Close()

	var raw string
	err = db.QueryRow(`SELECT v FROM kv WHERE k = ?`, fmt.Sprintf("skill_bonus:%d", uid)).Scan(&raw)
	if err != nil {
		return 0, nil
	}
	n, _ := strconv.ParseInt(strings.TrimSpace(raw), 10, 64)
	free := n - skillPointsOffset
	if free < 0 {
		free = 0
	}
	return free, nil
}

func (m *Manager) SavePlayerSkillBonus(uid int64, freePoints int64) error {
	if uid <= 0 {
		return errors.New("Ung?ltige Spieler-UID")
	}
	if freePoints < 0 {
		freePoints = 0
	}
	if !fileExists(m.dbPath) {
		return errors.New("Datenbank data/rf4server.db nicht gefunden")
	}
	db, err := openReadWriteDB(m.dbPath)
	if err != nil {
		return err
	}
	defer db.Close()

	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	totalBonus := freePoints + skillPointsOffset
	key := fmt.Sprintf("skill_bonus:%d", uid)
	if _, err := tx.Exec(`
		INSERT INTO kv(k, v) VALUES(?, ?)
		ON CONFLICT(k) DO UPDATE SET v = excluded.v
	`, key, strconv.FormatInt(totalBonus, 10)); err != nil {
		return err
	}

	nowTs := float64(time.Now().Unix())
	payload, _ := json.Marshal(map[string]any{"op": "refresh_player", "uid": uid})
	_, _ = tx.Exec(`INSERT INTO admin_queue(payload, created_ts) VALUES (?, ?)`, string(payload), nowTs)
	return tx.Commit()
}
