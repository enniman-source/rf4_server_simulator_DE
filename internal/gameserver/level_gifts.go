package gameserver

// 升级礼物：对齐官方 2023 更新（前 10 级每级一份，11 级按钓法给套装）。
// 内容表逐项转录自官方礼物展示画面（Rutube《Подарки в РР4. За первые 11
// уровней》，2023-08-02，全服统一；11 级路亚套 = Arrow S60L + Hydra Smart 2
// 25S，来源官方论坛"Подарок за 11 уровень"截图与社区合集，item_id 已核对
// 静态目录）。
//
// 发放方式：钓鱼游装备包同型直发背包（prepareNewItem + grantPreparedItemTx），
// 但不打 f12=16|256 临时标志、不登记 trip_grant、不回收——无使用时间限制，
// 保留物品原生等级锁。kv 按级幂等键与物品发放同事务提交，先到先得。

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"rf4server/internal/i18n"
	"rf4server/internal/proto"
	"rf4server/internal/store"
	"rf4server/internal/wiregen"
)

// levelGift defines a reward item and its quantity; equipment is granted once.
type levelGift struct {
	ItemID string
	Qty    int64
}

// levelGiftTable 2~10 级官方礼物（全服统一，与钓法无关）。
var levelGiftTable = map[int64][]levelGift{
	2:  {{"caddisfly", 30}},
	3:  {{"porridge_pearl_barley", 30}},
	4:  {{"porridge_semolina", 30}},
	5:  {{"clas_20059", 1}},
	6:  {{"worm_01", 30}},
	7:  {{"mono_15094", 1}},
	8:  {{"dough_sweet", 30}},
	9:  {{"clas_20177", 1}},
	10: {{"naiad", 15}},
}

// levelGiftFloatSet11 11 级浮子钓法套（官方画面：竿+线+漂+钩）。
var levelGiftFloatSet11 = []levelGift{
	{"tele_10112_5", 1},
	{"mono_15212", 1},
	{"bob_25164", 1},
	{"clas_20090", 1},
}

// levelGiftSpinSet11 11 级路亚（纺车）套：Arrow S60L + Hydra Smart 2 25S。
var levelGiftSpinSet11 = []levelGift{
	{"spin_10003_S60L", 1},
	{"spin_5826", 1},
}

// levelGiftFor 取某一级的礼物。11 级按升到该级最后一尾鱼的钓法分套：
// 纺车（路亚，skillCat=2）→ 路亚套；浮钓/底钓/海钓 → 浮子套
// （官方口径"float/bottom 的 11 级礼物是低配那套"）。
func levelGiftFor(level, skillCat int64) ([]levelGift, bool) {
	if level == 11 {
		if skillCat == 2 {
			return levelGiftSpinSet11, true
		}
		return levelGiftFloatSet11, true
	}
	g, ok := levelGiftTable[level]
	return g, ok
}

// communityLevelGiftTable 德语社区版分级升级套装与会员券（tunable community_level_sets_enabled>0 启用）：
// Maximal 3 Geschenke pro Level; L2–16 je Angelart, L29 Kupfersee, L34 Nordmeer.
var communityLevelGiftTable = map[int64][]levelGift{
	2:  {{"box_baits_01", 1}, {"muckworm", 100}, {"bloodworm", 100}},
	3:  {{"box_float_start", 1}, {"ef_land_net_3m", 1}, {"maggot", 100}},
	4:  {{"camp_lamp", 1}, {"shovel_ny25", 1}, {"fishing_pliers", 1}},
	5:  {{"premium_7d", 1}, {"porridge_pearl_barley", 100}, {"dough_sweet", 100}},
	6:  {{"box_feeder_start", 1}, {"dough_honey", 100}, {"mayfly", 100}},
	7:  {{"pom_mono_box", 1}, {"f_chair_ny25", 1}, {"dough_sweet", 100}},
	8:  {{"box_spin_start", 1}, {"box_feeder_pro", 1}, {"hook_box_ny25", 1}},
	9:  {{"camp_lamp_ny25", 1}, {"waggler_boxny5", 1}, {"porridge_corn", 100}},
	10: {{"premium_7d", 1}, {"spinner_box_ny25", 1}, {"jig_box_ny25", 1}},
	11: {{"box_spin_pro", 1}, {"scolytinae", 100}, {"christmas_cup", 100}},
	12: {{"premium_7d", 1}, {"hotbev_set_ny25", 1}, {"tool_scoop", 1}},
	13: {{"box_float_start_plus", 1}, {"box_baitfrog_20", 1}, {"lim_ny25_pack_6", 1}},
	14: {{"box_float_pro", 1}, {"var_hny25_box", 1}, {"box_bait_dreissena_20", 1}},
	15: {{"lure_box_ny25", 1}, {"float_set_ny25", 1}, {"dough_sweet", 100}},
	16: {{"box_cast_belaya", 1}, {"binoculars_01", 1}, {"mayfly", 100}},
	18: {{"hotbev_set_ny25", 1}, {"mayfly", 100}},
	20: {{"premium_7d", 1}, {"var_hny25_box", 1}},
	22: {{"box_baitfrog_20", 1}, {"scolytinae", 100}},
	24: {{"box_bait_dreissena_20", 1}, {"porridge_corn", 100}},
	26: {{"premium_7d", 1}, {"lim_ny25_pack_6", 1}},
	28: {{"dough_honey", 100}, {"dough_sweet", 100}},
	29: {{"tour_mednoe_120", 1}, {"papermap_copper", 1}, {"box_bait_dreissena_20", 1}},
	30: {{"premium_7d", 1}, {"christmas_cup", 100}, {"christmas_dish", 100}},
	34: {{"tour_norw_sea_120", 1}, {"box_sea_baits", 1}, {"papermap_north_sea", 1}},
	35: {{"premium_7d", 1}, {"box_sea_baits", 1}},
	40: {{"premium_7d", 1}, {"var_hny25_box", 1}},
	45: {{"premium_7d", 1}, {"tour_norw_sea_120", 1}},
	50: {{"premium_7d", 1}, {"tour_norw_sea_120", 1}, {"box_sea_baits", 1}},
}

// --- Specialized Starter Tables (Lvl 2-16, max 3 items/level, level- & skill-compatible) ---
var communityFloatGiftTable = map[int64][]levelGift{
	2:  {{"box_baits_01", 1}, {"muckworm", 100}, {"porridge_pearl_barley", 100}},
	3:  {{"box_float_start", 1}, {"ef_land_net_3m", 1}, {"bloodworm", 100}},
	4:  {{"binoculars_01", 1}, {"camp_lamp", 1}, {"shovel_ny25", 1}},
	5:  {{"christmas_cup", 100}, {"christmas_dish", 100}, {"premium_7d", 1}},
	6:  {{"box_float_start_plus", 1}, {"maggot", 100}, {"mayfly", 100}},
	7:  {{"fishing_pliers", 1}, {"pom_mono_box", 1}, {"f_chair_ny25", 1}},
	8:  {{"waggler_boxny5", 1}, {"hook_box_ny25", 1}, {"dough_sweet", 100}},
	9:  {{"camp_lamp_ny25", 1}, {"porridge_corn", 100}, {"maggot", 100}},
	10: {{"premium_7d", 1}, {"float_set_ny25", 1}, {"dough_honey", 100}},
	11: {{"scolytinae", 100}, {"mayfly", 100}, {"bloodworm", 100}},
	12: {{"premium_7d", 1}, {"hotbev_set_ny25", 1}, {"tool_scoop", 1}},
	13: {{"var_hny25_box", 1}, {"box_baitfrog_20", 1}, {"lim_ny25_pack_6", 1}},
	14: {{"box_float_pro", 1}, {"box_bait_dreissena_20", 1}, {"porridge_pearl_barley", 100}},
	15: {{"dough_sweet", 100}, {"dough_honey", 100}, {"scolytinae", 100}},
	16: {{"christmas_cup", 100}, {"christmas_dish", 100}, {"mayfly", 100}},
}

var communityBottomGiftTable = map[int64][]levelGift{
	2:  {{"box_baits_01", 1}, {"muckworm", 100}, {"bloodworm", 100}},
	3:  {{"box_feeder_start", 1}, {"ef_land_net_3m", 1}, {"porridge_pearl_barley", 100}},
	4:  {{"camp_lamp", 1}, {"shovel_ny25", 1}, {"fishing_pliers", 1}},
	5:  {{"premium_7d", 1}, {"dough_sweet", 100}, {"dough_honey", 100}},
	6:  {{"porridge_corn", 100}, {"maggot", 100}, {"mayfly", 100}},
	7:  {{"pom_mono_box", 1}, {"f_chair_ny25", 1}, {"dough_sweet", 100}},
	8:  {{"box_feeder_pro", 1}, {"hook_box_ny25", 1}, {"scolytinae", 100}},
	9:  {{"camp_lamp_ny25", 1}, {"porridge_corn", 100}, {"bloodworm", 100}},
	10: {{"premium_7d", 1}, {"christmas_cup", 100}, {"christmas_dish", 100}},
	11: {{"dough_sweet", 100}, {"dough_honey", 100}, {"muckworm", 100}},
	12: {{"premium_7d", 1}, {"hotbev_set_ny25", 1}, {"tool_scoop", 1}},
	13: {{"box_baitfrog_20", 1}, {"box_bait_dreissena_20", 1}, {"lim_ny25_pack_6", 1}},
	14: {{"var_hny25_box", 1}, {"binoculars_01", 1}, {"scolytinae", 100}},
	15: {{"porridge_corn", 100}, {"porridge_pearl_barley", 100}, {"maggot", 100}},
	16: {{"dough_honey", 100}, {"bloodworm", 100}, {"muckworm", 100}},
}

var communitySpinGiftTable = map[int64][]levelGift{
	2:  {{"box_baits_01", 1}, {"muckworm", 100}, {"bloodworm", 100}},
	3:  {{"box_spin_start", 1}, {"ef_land_net_3m", 1}, {"maggot", 100}},
	4:  {{"camp_lamp", 1}, {"shovel_ny25", 1}, {"fishing_pliers", 1}},
	5:  {{"box_spin_l_start", 1}, {"premium_7d", 1}, {"spinner_box_ny25", 1}},
	6:  {{"pom_mono_box", 1}, {"lure_box_ny25", 1}, {"mayfly", 100}},
	7:  {{"f_chair_ny25", 1}, {"camp_lamp_ny25", 1}, {"scolytinae", 100}},
	8:  {{"jig_box_ny25", 1}, {"hook_box_ny25", 1}, {"binoculars_01", 1}},
	9:  {{"scolytinae", 100}, {"hotbev_set_ny25", 1}, {"lim_ny25_pack_6", 1}},
	10: {{"box_spin_pro", 1}, {"premium_7d", 1}, {"var_hny25_box", 1}},
	11: {{"christmas_cup", 100}, {"christmas_dish", 100}, {"spinner_box_ny25", 1}},
	12: {{"premium_7d", 1}, {"lure_box_ny25", 1}, {"tool_scoop", 1}},
	13: {{"box_baitfrog_20", 1}, {"box_bait_dreissena_20", 1}, {"scolytinae", 100}},
	14: {{"box_cast_belaya", 1}, {"hotbev_set_ny25", 1}, {"mayfly", 100}},
	15: {{"christmas_cup", 100}, {"christmas_dish", 100}, {"lim_ny25_pack_6", 1}},
	16: {{"var_hny25_box", 1}, {"scolytinae", 100}, {"muckworm", 100}},
}

func selectCommunityGiftTable(skillCat int64) map[int64][]levelGift {
	switch skillCat {
	case 1:
		return communityFloatGiftTable
	case 2:
		return communitySpinGiftTable
	case 3:
		return communityBottomGiftTable
	default:
		return communityLevelGiftTable
	}
}

// levelGiftForServer ?? tunable community_level_sets_enabled ??????????????
func (s *Server) levelGiftForServer(level, skillCat int64) ([]levelGift, bool) {
	if s != nil && s.tunableF("community_level_sets_enabled", 0) > 0 {
		tbl := selectCommunityGiftTable(skillCat)
		if g, ok := tbl[level]; ok {
			return g, true
		}
		g, ok := communityLevelGiftTable[level]
		return g, ok
	}
	return levelGiftFor(level, skillCat)
}

// levelGiftKey 每级一次的幂等键：先写键再发物品，二者同事务。
func levelGiftKey(uid, level int64) string {
	return fmt.Sprintf("level_gift:%d:%d", uid, level)
}

// levelGiftGrant 一次真实升级中实际发出去的单级礼物。
type levelGiftGrant struct {
	Level int64
	Items []*store.Item
}

// grantLevelUpGifts 在真实升级（from 级升到 to 级）后逐级发放官方礼物，返回
// 实际发放的各级礼物（含并入的既有堆），供调用方挂结算奖励列表与推 4/22；
// 推送时机由调用方按所在路径决定。发放成功的同时对该玩家的全部在线会话
// 聊天播报礼物内容（与官方 k00 升级播报同通道，已验证可渲染）。调用点必须
// 已经拿到非重放的结算结果；这里对每一级独立幂等，跨结算/放生/重连/重放
// 都不会重复发放。skillCat 是触发升级那尾鱼的钓法大类
// （fishingSkillCatForRig 口径），只影响 11 级分套。tunable
// level_gifts_enabled<=0 时整体关闭（旧行为）。
func (s *Server) effectiveGiftSkillCat(ctx context.Context, uid, fallbackSkillCat int64) int64 {
	if s == nil || s.DB == nil || uid <= 0 {
		return fallbackSkillCat
	}
	raw, ok, err := s.DB.KVGet(ctx, fmt.Sprintf("angler_type:%d", uid))
	if err != nil || !ok {
		return fallbackSkillCat
	}
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "float", "stippe", "1":
		return 1
	case "spin", "spinning", "2":
		return 2
	case "bottom", "grund", "3":
		return 3
	case "allrounder", "all", "0":
		return 0
	default:
		return fallbackSkillCat
	}
}

func (s *Server) grantLevelUpGifts(ctx context.Context, uid, fromLevel, toLevel, skillCat int64) []levelGiftGrant {
	if s.DB == nil || toLevel <= fromLevel {
		return nil
	}
	if s.tunableF("level_gifts_enabled", 1) <= 0 {
		return nil
	}
	effSkillCat := s.effectiveGiftSkillCat(ctx, uid, skillCat)
	var grants []levelGiftGrant
	for level := fromLevel + 1; level <= toLevel; level++ {
		rows, err := s.grantLevelUpGift(ctx, uid, level, effSkillCat)
		if err != nil {
			s.log.Warn("升级礼物发放失败", "uid", uid, "level", level, "err", err)
			continue
		}
		if len(rows) == 0 {
			continue
		}
		grants = append(grants, levelGiftGrant{Level: level, Items: rows})
		s.notifyLevelUpGiftChat(uid, level, effSkillCat)
	}
	return grants
}

// notifyLevelUpGiftChat 升级礼物聊天播报："升级礼物：A×30、B×1"。
// 与升级播报（k00）先后出现在玩家当前打开的频道里。
func (s *Server) notifyLevelUpGiftChat(uid, level, skillCat int64) {
	gifts, ok := s.levelGiftForServer(level, skillCat)
	if !ok {
		return
	}
	parts := make([]string, 0, len(gifts))
	for _, g := range gifts {
		parts = append(parts, fmt.Sprintf("%s×%d", levelGiftDisplayName(s.chatLanguage(), g.ItemID), g.Qty))
	}
	text := fmt.Sprintf(s.chatText(msgLevelGift), level, strings.Join(parts, s.chatText(msgRewardListSeparator)))
	for _, sess := range s.sessionsForUID(uid) {
		sess.pushSystemChat(text)
	}
}

// gift811Line 是一条 811 礼物行里的「礼物来源 + 物品」。
//
// source 决定客户端礼物卡片上那句说明，param 是该来源的占位参数（新级别礼物用等级），
// items 是这条礼物包含的物品。
type gift811Line struct {
	source int
	param  int64
	items  []*store.Item
}

// giftSourceNewLevel 是 811.f0 的「新级别礼物」来源码（实机已验证）。
const giftSourceNewLevel = 1

// giftSourceTrophyCountReached 是「捕获了数条稀有鱼」的来源码（结算弹窗上下文）：
// 稀有鱼 / 超级稀有鱼的**鱼种数**跨档时用它把奖座挂进 801.f4 的礼物卡
// （kDlg_Catched_GiftsTrophyCountReached）。
//
// 2026-11-11 反汇编客户端卡片取词函数（GameAssembly 0x180D4BD40）得到硬证据：
//
//	cmp eax, 5 ; ja default        ; eax = source-1，只有 1..6 进表
//	jmp [table + (source-1)*4]     ; 表在 0x180D4C04C，6 项
//	表项：1→0x180D4BDDD  2→0x180D4BE99  3→0x180D4BFA3
//	      4→0x180D4BEEC  5→0x180D4BEF8  6→0x180D4BF48
//
// 其中 3 的落点 **0x180D4BFA3 正是 `ja` 的越界目标**——也就是说 3 在客户端枚举里
// 是空号，没有专属文案分支，画不出卡片。这解释了「十种了结算界面还是不弹」。
// 809 塑封那次「单发 3 一个徽章都不画」也不是「差参数」，而是同样落在这条空号路径。
//
// 有效值只有 1、2、4、5、6 五个，正好对上 Localization 的 5 个 Gifts key。
// 结合既往实机（2 = 游戏活动、4 = 塑封卡牌合集、5/6 = 集齐水域一族），
// 「数条稀有鱼」只有 5 与 6 两个候选。2026-11-11 用 settle_gift_debug_sources 一次
// 把 2/3/5/6 四条行同时挂进 801.f4 实测：2 = 游戏活动、5 = 捕获了数条稀有鱼、
// 6 = 捕获了该水域的所有稀有鱼，3 一条卡都没画 —— 与跳转表的结论吻合。
const giftSourceTrophyCountReached = 5

// giftSourceTrophyTableCollected 是「捕获了该水域的所有稀有鱼」的来源码（水域奖杯）。
//
// 同一张跳转表里 6 号分支就是它，2026-11-11 实机确认：把 6 挂进 801.f4 后，结算界面
// 弹出副标题「捕获了该水域的所有稀有鱼」的礼物卡。文案没有占位符，f1 随便给非 0。
const giftSourceTrophyTableCollected = 6

// debugGiftRowsSourceKey 是实机校准 811 来源码的一次性开关：值是逗号分隔的来源码，
// 非空时每次有鱼的 801 结算都额外挂同样多的礼物行，物品取玩家背包里现成的奖座
// （只进 801.f4 供客户端画卡，**不进 801.f8**，不写库、不发放任何东西）。
// 校准完把 tunable 删掉即恢复。
const debugGiftRowsSourceKey = "settle_gift_debug_sources"

// debugGiftRows 构造校准用的礼物行；无开关或取不到奖座时返回 nil。
func (s *Server) debugGiftRows(ctx context.Context, uid int64) []gift811Line {
	if s.DB == nil {
		return nil
	}
	spec := strings.TrimSpace(s.tunableS(debugGiftRowsSourceKey, ""))
	if spec == "" {
		return nil
	}
	var codes []int
	for _, part := range strings.Split(spec, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		n, err := strconv.Atoi(part)
		if err != nil || n <= 0 || n > 255 {
			continue
		}
		codes = append(codes, n)
	}
	if len(codes) == 0 {
		return nil
	}
	rows, err := s.DB.SQL.QueryContext(ctx,
		`SELECT guid FROM item WHERE uid=? AND item_id LIKE 'statuette_%' ORDER BY item_id LIMIT ?`,
		uid, len(codes))
	if err != nil {
		return nil
	}
	var guids []string
	for rows.Next() {
		var g string
		if serr := rows.Scan(&g); serr == nil && g != "" {
			guids = append(guids, g)
		}
	}
	rows.Close()
	if len(guids) == 0 {
		return nil
	}
	out := make([]gift811Line, 0, len(codes))
	for i, code := range codes {
		row, gerr := s.DB.GetItemByGUID(ctx, guids[i%len(guids)])
		if gerr != nil || row == nil {
			continue
		}
		out = append(out, gift811Line{source: code, param: 10, items: []*store.Item{row}})
	}
	return out
}

// giftRows811 把若干条礼物打包成 811 礼物行数组。外层 args code 173（argcode_table
// by_elem 811→173），单行 {f0=来源, f1=参数, f2=礼物物品树(args 61), f3=空物品数组}。
// 客户端结算弹窗按来源取卡片（`kegidigbokk(source)`，GameAssembly 0x180D4BD40 /
// 收集 0x180D48C90），同一数组里可以同时有升级礼物与「数条稀有鱼」礼物。无礼物回 null。
func (s *Server) giftRows811(ctx context.Context, lines []gift811Line) (*proto.Value, error) {
	rows := proto.Args(proto.S("173"))
	for _, line := range lines {
		if len(line.items) == 0 {
			continue
		}
		items := proto.Args(proto.S("61"))
		for _, row := range line.items {
			if row == nil {
				continue
			}
			tree, err := s.ItemToTree(ctx, row)
			if err != nil {
				return nil, err
			}
			items.Items = append(items.Items, tree)
		}
		if len(items.Items) == 0 {
			continue
		}
		obj, err := wiregen.MakeObj("bkmnmjcfbic", map[int]*proto.Value{
			0: proto.U32(uint32(line.source)), // ehbdkjmbdee=来源码
			1: proto.U32(uint32(max(0, line.param))),
			2: items,
			3: proto.Args(proto.S("61")), // 恒空数组（红线：数组不发 null）
		})
		if err != nil {
			return nil, err
		}
		rows.Items = append(rows.Items, obj)
	}
	if len(rows.Items) == 0 {
		return proto.Null(), nil
	}
	return rows, nil
}

// giftRows811Arg 把本次直发的升级礼物包装成 811 礼物行数组，供 807.f1（放流）与
// 801.f4（收鱼结算）携带。多级连升合并为一行，客户端对同来源行取物品并集渲染
// 单个礼物栈。无礼物时回 null（官服未升级样本该槽位即为 null）。
func (s *Server) giftRows811Arg(ctx context.Context, newLevel int64, rows []*store.Item) (*proto.Value, error) {
	if len(rows) == 0 {
		return proto.Null(), nil
	}
	return s.giftRows811(ctx, []gift811Line{{source: giftSourceNewLevel, param: newLevel, items: rows}})
}

// isUniqueEquipmentGiftCategory marks non-consumable equipment, boxes, and tools
// that must not be granted twice if the player already owns them.
func isUniqueEquipmentGiftCategory(cat int64) bool {
	switch cat {
	case 3, 6, 35, 40, 41, 55:
		return true
	default:
		return false
	}
}

func substituteConsumableForGift(effSkillCat int64, used map[string]bool) levelGift {
	var pool []levelGift
	switch effSkillCat {
	case 1:
		pool = []levelGift{{"bloodworm", 100}, {"maggot", 100}, {"dough_sweet", 100}, {"mayfly", 100}}
	case 2:
		pool = []levelGift{{"scolytinae", 100}, {"mayfly", 100}, {"christmas_cup", 100}, {"christmas_dish", 100}}
	case 3:
		pool = []levelGift{{"porridge_corn", 100}, {"dough_honey", 100}, {"muckworm", 100}, {"bloodworm", 100}}
	default:
		pool = []levelGift{{"muckworm", 100}, {"bloodworm", 100}, {"maggot", 100}, {"dough_sweet", 100}}
	}
	for _, c := range pool {
		if !used[c.ItemID] {
			used[c.ItemID] = true
			return c
		}
	}
	return pool[0]
}

type giftBoxAttrs struct {
	ReqLevel int64 `json:"dlmaaeecbci"`
	RodType  int64 `json:"fopbhlmkcpe"`
	Items    []struct {
		ItemID string `json:"cemjmlpafmc"`
	} `json:"nbkhfhenbag"`
}

func (s *Server) playerOwnsItem(ctx context.Context, uid int64, itemID string, seenUnique map[string]bool) bool {
	if seenUnique[itemID] {
		return true
	}
	var owned int
	_ = s.DB.SQL.QueryRowContext(ctx, `SELECT COUNT(*) FROM item WHERE uid = ? AND item_id = ?`, uid, itemID).Scan(&owned)
	return owned > 0
}

func (s *Server) playerHasBaitcastingSkill(ctx context.Context, uid int64) bool {
	var nodeLvl int64
	if err := s.DB.SQL.QueryRowContext(ctx, `SELECT COALESCE(level, 0) FROM skill_node WHERE uid = ? AND node_id = 716`, uid).Scan(&nodeLvl); err == nil && nodeLvl > 0 {
		return true
	}
	var pts float64
	if err := s.DB.SQL.QueryRowContext(ctx, `SELECT COALESCE(points, 0) FROM skill WHERE uid = ? AND skill_id = 2`, uid).Scan(&pts); err == nil && pts >= 15.0 {
		return true
	}
	return false
}

func (s *Server) playerHasAnyReel(ctx context.Context, uid int64) bool {
	var cnt int
	_ = s.DB.SQL.QueryRowContext(ctx, `SELECT COUNT(*) FROM item WHERE uid = ? AND type_id = 6`, uid).Scan(&cnt)
	return cnt > 0
}

// giftEligibleAndUnique checks level/skill/reel prerequisites and prevents granting
// duplicate equipment sets or sets whose rod/reel parts the player already owns.
func (s *Server) giftEligibleAndUnique(ctx context.Context, uid, level int64, itemID string, def *store.ItemDef, seenUnique map[string]bool, hasReelInBatch bool) bool {
	if def == nil {
		return false
	}
	if isUniqueEquipmentGiftCategory(def.Category) && s.playerOwnsItem(ctx, uid, itemID, seenUnique) {
		return false
	}
	var attrs giftBoxAttrs
	if strings.TrimSpace(def.AttrsJSON) != "" {
		_ = json.Unmarshal([]byte(def.AttrsJSON), &attrs)
	}
	if attrs.ReqLevel > 0 && level < attrs.ReqLevel {
		return false
	}
	if (def.Category == 3 || def.Category == 6) && attrs.RodType == 2 && !s.playerHasBaitcastingSkill(ctx, uid) {
		return false
	}
	// Single non-telescopic rod without a reel in the same batch or inventory is unusable.
	if def.Category == 3 && attrs.RodType != 3 && !hasReelInBatch && !s.playerHasAnyReel(ctx, uid) {
		return false
	}
	// For gift boxes/sets (cat=55), inspect every contained item for level/skill/sub-part duplicates.
	if def.Category == 55 && len(attrs.Items) > 0 {
		hasReelInSet := false
		for _, sub := range attrs.Items {
			subDef, err := s.DB.GetItemDefByItemID(ctx, sub.ItemID)
			if err != nil || subDef == nil {
				continue
			}
			if subDef.Category == 6 {
				hasReelInSet = true
			}
			var subAttrs giftBoxAttrs
			if strings.TrimSpace(subDef.AttrsJSON) != "" {
				_ = json.Unmarshal([]byte(subDef.AttrsJSON), &subAttrs)
			}
			if subAttrs.ReqLevel > 0 && level < subAttrs.ReqLevel {
				return false
			}
			if (subDef.Category == 3 || subDef.Category == 6) && subAttrs.RodType == 2 && !s.playerHasBaitcastingSkill(ctx, uid) {
				return false
			}
			if (subDef.Category == 3 || subDef.Category == 6) && s.playerOwnsItem(ctx, uid, sub.ItemID, seenUnique) {
				return false
			}
		}
		// If a set contains a non-telescopic rod without a reel in the set or inventory, skip it.
		for _, sub := range attrs.Items {
			subDef, err := s.DB.GetItemDefByItemID(ctx, sub.ItemID)
			if err != nil || subDef == nil || subDef.Category != 3 {
				continue
			}
			var subAttrs giftBoxAttrs
			if strings.TrimSpace(subDef.AttrsJSON) != "" {
				_ = json.Unmarshal([]byte(subDef.AttrsJSON), &subAttrs)
			}
			if subAttrs.RodType != 3 && !hasReelInSet && !s.playerHasAnyReel(ctx, uid) {
				return false
			}
		}
	}
	return true
}

// grantLevelUpGift 单级发放：幂等键与全部物品在同一事务内提交，先到先得。
// 计件物品按官方件数精确发放（prepareNewItemWithCount），装备类逐件建行；
// 任一物品构造失败则整体回滚，不留半份。
func (s *Server) grantLevelUpGift(ctx context.Context, uid, level, skillCat int64) ([]*store.Item, error) {
	effSkillCat := s.effectiveGiftSkillCat(ctx, uid, skillCat)
	gifts, ok := s.levelGiftForServer(level, effSkillCat)
	if !ok {
		return nil, nil
	}
	usedInLevel := make(map[string]bool, len(gifts))
	seenUnique := make(map[string]bool, len(gifts))
	hasReelInBatch := false
	for _, g := range gifts {
		usedInLevel[g.ItemID] = true
		if d, derr := s.DB.GetItemDefByItemID(ctx, g.ItemID); derr == nil && d != nil && d.Category == 6 {
			hasReelInBatch = true
		}
	}
	prepared := make([]*store.Item, 0, len(gifts))
	for _, g := range gifts {
		def, err := s.DB.GetItemDefByItemID(ctx, g.ItemID)
		if err != nil || def == nil {
			return nil, fmt.Errorf("礼物物品定义不存在: %s", g.ItemID)
		}
		if !s.giftEligibleAndUnique(ctx, uid, level, g.ItemID, def, seenUnique, hasReelInBatch) {
			g = substituteConsumableForGift(effSkillCat, usedInLevel)
			def, err = s.DB.GetItemDefByItemID(ctx, g.ItemID)
			if err != nil || def == nil {
				return nil, fmt.Errorf("Ersatz-Verbrauchsmaterial fehlt: %s", g.ItemID)
			}
		}
		if isUniqueEquipmentGiftCategory(def.Category) {
			seenUnique[g.ItemID] = true
			var attrs giftBoxAttrs
			if strings.TrimSpace(def.AttrsJSON) != "" {
				_ = json.Unmarshal([]byte(def.AttrsJSON), &attrs)
			}
			for _, sub := range attrs.Items {
				seenUnique[sub.ItemID] = true
			}
		}
		var it *store.Item
		if countableCategories[def.Category] {
			it, err = s.prepareNewItemWithCount(ctx, uid, g.ItemID, "backpack", g.Qty, "")
		} else {
			it, err = s.prepareNewItem(ctx, uid, g.ItemID, "backpack", 1, "")
		}
		if err != nil {
			return nil, fmt.Errorf("礼物物品构造失败: %s: %w", g.ItemID, err)
		}
		prepared = append(prepared, it)
	}

	tx, err := beginEconomyTx(ctx, s.DB)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()
	res, err := store.KVInsertIgnoreTx(ctx, tx, levelGiftKey(uid, level), "granted")
	if err != nil {
		return nil, err
	}
	if n, err := res.RowsAffected(); err != nil {
		return nil, err
	} else if n == 0 {
		return nil, nil // 该等级已发放过，静默跳过
	}
	granted := make([]*store.Item, 0, len(prepared))
	for _, it := range prepared {
		row, _, err := grantPreparedItemTx(ctx, tx, it, true)
		if err != nil {
			return nil, fmt.Errorf("礼物入包失败: %s: %w", it.ItemID, err)
		}
		granted = append(granted, row)
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	s.log.Info("发放升级礼物", "uid", uid, "level", level, "items", len(granted))
	return granted, nil
}

var levelGiftNamesDE = map[string]string{
	"christmas_cup":         "Neujahrs-Tasse (Heißgetränk)",
	"christmas_dish":        "Neujahrs-Suppe",
	"christmas_pancakes":    "Neujahrs-Pfannkuchen",
	"var_hny25_box":         "Neujahrs-Überraschungsbox",
	"hotbev_set_ny25":       "Heißgetränke-Set",
	"lim_ny25_pack_6":       "Festtags-Limonade (6er-Pack)",
	"spinner_box_ny25":      "Spinner-Box",
	"jig_box_ny25":          "Jig-Box",
	"lure_box_ny25":         "Kunstköder-Box",
	"float_set_ny25":        "Posen-Set",
	"waggler_boxny5":        "Waggler-Box",
	"hook_box_ny25":         "Haken-Box",
	"camp_lamp_ny25":        "Lagerfeuer-Lampe",
	"shovel_ny25":           "Neujahrs-Schaufel",
	"f_chair_ny25":          "Anglerstuhl",
	"pom_mono_box":          "Pomor-Schnur-Set",
	"tour_mednoe_120":       "Kupfersee-Tour (5 Tage)",
	"tour_norw_sea_120":     "Nordmeer-Tour (5 Tage)",
	"papermap_copper":       "Karte: Kupfersee",
	"papermap_north_sea":    "Seekarte: Nordmeer",
	"box_sea_baits":         "Meeresköder-Box",
	"box_baitfrog_20":       "Köderfrosch-Box (20×)",
	"box_bait_dreissena_20": "Dreissena-Muschel-Box (20×)",
	"box_spin_pro":          "Spinn-Pro-Set",
	"box_float_start":       "Posen-Startset",
	"box_float_start_plus":  "Posen-Startset Plus",
	"box_float_pro":         "Posen-Pro-Set",
	"box_feeder_start":      "Feeder-Startset",
	"box_feeder_pro":        "Feeder-Pro-Set",
	"box_cast_belaya":       "Belaja-Casting-Set",
	"box_baits_01":          "Köder-Startbox",
	"ef_land_net_3m":        "Kescher (3 m)",
	"binoculars_01":         "Fernglas",
	"camp_lamp":             "Lagerlampe",
	"fishing_pliers":        "Lösezange",
	"tool_scoop":            "Schöpfkelle",
	"premium_7d":            "Premium (7 Tage)",
}

func levelGiftDisplayName(lang, itemID string) string {
	name := strings.TrimSpace(i18n.ItemName(lang, itemID, ""))
	if name != "" && name != itemID {
		return name
	}
	if strings.HasPrefix(strings.ToLower(lang), "de") {
		if de, ok := levelGiftNamesDE[itemID]; ok {
			return de
		}
	}
	return itemID
}
