package gameserver

import (
	"crypto/sha256"
	"encoding/hex"
	"log/slog"
	"math"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"rf4server/internal/proto"
	"rf4server/internal/store"
	"rf4server/internal/tunnel"
)

// Session 一条游戏会话（对应网关侧一条客户端连接）。
//
// 所有出站信封经 sendMu 串行化：分配推送 call_id、构造信封和发送在同一锁内完成，
// 保证客户端看到的 call_id 严格递增，并与网关的隧道路由顺序一致。
type Session struct {
	// keepaliveTicks 保活循环计数，用于低频任务（船票清理）。
	keepaliveTicks int64
	// startedAt 本会话登录时刻。客户端世界时钟从登录起按 24 倍速推进，
	// 船票倒计时的"起始游戏时间"就是按它算的。
	startedAt time.Time
	// playFlushedAt 上次把在线时长落库的时刻；Zero 表示本次会话还没落过。
	// 由 playMu 保护：保活循环与 Close 可能并发调用 flushPlaytime。
	playMu        sync.Mutex
	playFlushedAt time.Time
	workshopClock atomic.Pointer[workshopClockAnchor] // 最近下发的档案游戏分钟及发送时刻
	ID            uint64                              // 主服内的会话编号，活跃会话间唯一
	Token         string
	Userid        int64
	Metadata      *tunnel.SessionMetadata // OPEN 携带的只读扩展信息，原版为 nil。
	Srv           *Server

	gatewaySID        uint64 // 仅在所属隧道上有意义的网关编号
	tunnel            *tunnel.Conn
	sendMu            sync.Mutex
	joinedRoom        *chatRoom                // locationMu 保护，切回区域后仍可从列表选择。
	activeRoom        atomic.Pointer[chatRoom] // nil 表示选中区域，推送出队时复核。
	locationPushOnce  sync.Once
	locationPushes    chan locationPush
	locationRefreshes chan locationPush
	locationRefreshMu sync.Mutex
	chatRateMu        sync.Mutex
	chatRateAt        time.Time
	chatRateCount     int
	// call_id 由 Server 按 token 共享分配，见 nextCallID；Session 不单独计数。

	admitted     atomic.Bool // 新连接成功发送 0/1 或重连接入完成后，才可发送在线封禁提示
	openNotified atomic.Bool // 开启回调已经返回，关闭时取走一次。
	closed       atomic.Bool
	awardsSyncMu sync.Mutex    // 奖赏分组同步串行化
	awardsSynced bool          // 奖赏分组 14 已向本会话推送成功
	stopCh       chan struct{} // 关闭信号（保活循环等监听）
	stopOnce     sync.Once
	stopInit     sync.Once // stopCh 惰性创建的守卫

	// fishPushMu / fishPushGUID / fishPushAt 抑制同一尾鱼的重复 14/14 推送：
	// 同一 GUID 短时间内推两次会让客户端重建鱼实体，模型与结算对不上。
	fishPushMu   sync.Mutex
	fishPushGUID string
	fishPushAt   time.Time

	stateMu      sync.Mutex
	state        map[string]any       // 会话级业务状态（选图、抛竿状态等）
	castSupplies map[string][]rigComp // stateMu 保护。按竿保留本杆已扣的小药和 PVA 显示引用。
	weatherMu    sync.RWMutex
	weatherPlans map[string]fishingWeatherPlan
	happyMu      sync.RWMutex
	happyOpMu    sync.Mutex
	happyStatus  store.HappyHourStatus

	// 酒兴播报去重：文本 + 上次推送时刻，避免喝酒当刻与心跳重复刷屏
	drinkReportMu   sync.Mutex
	drinkReportText string
	drinkReportAt   time.Time

	// Per-session nocturnal eel & rare purple-species pacing:
	// prevents 16 eels in 5 min or 19 Golden Tench in 15 min on active rare spots.
	eelCooldownMu sync.Mutex
	lastEelBiteAt time.Time
	rareLastBite  map[string]time.Time

	// Per-session organic bite-wave & heavy-fish pacing:
	// Prevents robotic 1-minute monster chains on carp/big-fish spots while keeping
	// natural 2–3 fish bursts (including double/triple rod hits) followed by calm breathers.
	bitePacingMu     sync.Mutex
	clusterBites     []time.Time
	calmWaveUntil    time.Time
	heavyBiteUntil   time.Time
	heavyBitePenalty float64

	log *slog.Logger
}

func isCarpPacingContext(loc string, rigType int64) bool {
	if hairClipRigTypes[rigType] || rigType == rigTypeBottomMethod {
		return true
	}
	return loc == "铜湖" || loc == "梅德韦杰湖" || loc == "琥珀湖" ||
		strings.HasPrefix(loc, "loc18_") || strings.HasPrefix(loc, "loc_007_") || strings.HasPrefix(loc, "loc14_")
}

// recordSessionBite updates per-session heavy-fish recovery and carp wave clusters.
func (sess *Session) recordSessionBite(now time.Time, loc string, rigType int64, weightG, grade int64, w fishingWeather) {
	if sess == nil || rigTypeLureFamily[rigType] || marineRigType(rigType) {
		return
	}
	sess.bitePacingMu.Lock()
	defer sess.bitePacingMu.Unlock()

	// 1. Heavy / valuable fish breathing window (>= 6 kg, or Trophy >= 5 kg).
	if weightG >= 12000 || (grade >= 3 && weightG >= 5000) {
		dur := 120 * time.Second
		if isRainyFishingWeather(w) {
			dur = 150 * time.Second
		}
		if until := now.Add(dur); until.After(sess.heavyBiteUntil) {
			sess.heavyBiteUntil = until
		}
		sess.heavyBitePenalty = 1.60
	} else if weightG >= 6000 {
		dur := 75 * time.Second
		if until := now.Add(dur); until.After(sess.heavyBiteUntil) {
			sess.heavyBiteUntil = until
		}
		if sess.heavyBitePenalty < 1.35 {
			sess.heavyBitePenalty = 1.35
		}
	}

	// 2. Carp-lake / carp-rig organic wave rhythm:
	//    2–3 quick catches in a 6-min window -> natural calm breather -> next wave.
	//    Copper Lake (high-value Koi/Carp) uses a slightly longer 4.5–7.5 min breather
	//    so hourly Silver stays balanced around ~1,000 Silver/h without monster spam.
	if isCarpPacingContext(loc, rigType) {
		cutoff := now.Add(-6 * time.Minute)
		kept := sess.clusterBites[:0]
		for _, ts := range sess.clusterBites {
			if ts.After(cutoff) {
				kept = append(kept, ts)
			}
		}
		kept = append(kept, now)
		sess.clusterBites = kept

		if len(kept) >= 3 && now.After(sess.calmWaveUntil) {
			isCopper := loc == "铜湖" || strings.HasPrefix(loc, "loc18_") || loc == "level_018_moskitnoe"
			jitter := float64((now.UnixNano()/1000)%120) / 60.0 // 0.0 .. 2.0 min
			baseMin := 2.5 + jitter                             // 2.5 .. 4.5 min (Bear/Amber)
			if isCopper {
				baseMin = 4.5 + jitter*1.5 // 4.5 .. 7.5 min (Copper Lake)
			}
			if isRainyFishingWeather(w) {
				baseMin += 1.5
			} else if w.known && (w.kind == fishingWeatherClear || w.kind == fishingWeatherFewClouds) {
				baseMin -= 0.4
			}
			sess.calmWaveUntil = now.Add(time.Duration(baseMin * float64(time.Minute)))
			sess.clusterBites = sess.clusterBites[:0]
		}
	}
}

// applyBitePacingDelay adjusts a scheduled bottom/float bite delay (seconds) for
// weather activity rotation, heavy-fish cooldown, and carp wave breathers.
func (sess *Session) applyBitePacingDelay(now time.Time, loc string, rigType int64, w fishingWeather, baseDelayS float64) float64 {
	if sess == nil || rigTypeLureFamily[rigType] || marineRigType(rigType) {
		return baseDelayS
	}
	mult := sess.bitePacingDelayMultiplier(now, loc, rigType, w)
	d := baseDelayS * mult

	sess.bitePacingMu.Lock()
	heavyUntil := sess.heavyBiteUntil
	calmUntil := sess.calmWaveUntil
	sess.bitePacingMu.Unlock()

	if !heavyUntil.IsZero() && now.Before(heavyUntil) {
		rem := heavyUntil.Sub(now).Seconds()
		d += math.Min(55.0, rem*0.45)
	}
	if isCarpPacingContext(loc, rigType) && !calmUntil.IsZero() && now.Before(calmUntil) {
		rem := calmUntil.Sub(now).Seconds()
		// 15% chance of an organic stray bite mid-breather so pauses feel natural, not robotic.
		strayRoll := (now.UnixNano() / 997) % 100
		if strayRoll >= 15 && rem > 15 {
			floorCalm := rem * (0.78 + float64(strayRoll%22)/100.0)
			if floorCalm > d {
				d = floorCalm
			}
		}
	}
	return math.Max(0.05, d)
}

// bitePacingDelayMultiplier returns the live-session delay multiplier for bottom/float
// casts combining weather wave modulation, heavy-fish cooldown, and carp wave breathers.
func (sess *Session) bitePacingDelayMultiplier(now time.Time, loc string, rigType int64, w fishingWeather) float64 {
	if sess == nil || rigTypeLureFamily[rigType] || marineRigType(rigType) {
		return 1.0
	}
	mult := 1.0
	// Gentle weather wave rotation (~20-25 fish/20min sunny vs ~10-14 fish/20min rain).
	if w.known {
		switch w.kind {
		case fishingWeatherClear, fishingWeatherFewClouds:
			mult *= 0.90
		case fishingWeatherCloudy:
			mult *= 1.05
		case fishingWeatherRain:
			mult *= 1.28
		case fishingWeatherHeavyRain, fishingWeatherThunderstorm:
			mult *= 1.48
		}
	}

	sess.bitePacingMu.Lock()
	heavyUntil := sess.heavyBiteUntil
	heavyPen := sess.heavyBitePenalty
	calmUntil := sess.calmWaveUntil
	sess.bitePacingMu.Unlock()

	if !heavyUntil.IsZero() && now.Before(heavyUntil) && heavyPen > 1.0 {
		mult *= heavyPen
	}
	if isCarpPacingContext(loc, rigType) && !calmUntil.IsZero() && now.Before(calmUntil) {
		mult *= 2.35
	}
	return clampFloat(mult, 0.75, 4.0)
}

func isRainyFishingWeather(w fishingWeather) bool {
	return w.known && (w.kind == fishingWeatherRain || w.kind == fishingWeatherHeavyRain || w.kind == fishingWeatherThunderstorm)
}

func eelCooldownDuration(w fishingWeather) time.Duration {
	if isRainyFishingWeather(w) {
		return 5 * time.Minute
	}
	return 7 * time.Minute
}

func (sess *Session) eelCooldownActive(now time.Time, w fishingWeather) bool {
	if sess == nil {
		return false
	}
	sess.eelCooldownMu.Lock()
	last := sess.lastEelBiteAt
	sess.eelCooldownMu.Unlock()
	if last.IsZero() {
		return false
	}
	return now.Sub(last) < eelCooldownDuration(w)
}

func (sess *Session) markEelBite(now time.Time) {
	if sess == nil {
		return
	}
	sess.eelCooldownMu.Lock()
	sess.lastEelBiteAt = now
	sess.eelCooldownMu.Unlock()
}

var copperKoiRareSpecies = map[string]bool{
	"hi_utsri": true, "kohaku": true, "m_goshiki": true,
	"n_asagi": true, "o_ogon": true, "s_freaks": true, "yotsushiro": true,
}

// rareFishCooldownDuration returns the per-species pacing cooldown for rare/purple species
// (other than eel, which has its own 5–7 min nocturnal cooldown). Keeps rare spots rewarding
// (~3–5 catches/hour for Golden Tench, Albino Barbel, Sturgeons, Taimen, etc.) while leaving
// companion species free to bite normally.
func rareFishCooldownDuration(species string, w fishingWeather) time.Duration {
	if species == "" || species == "eel" || species == "w_catfish" || species == "a_catfish" {
		return 0
	}
	if !spotRareSpecies[species] {
		return 0
	}
	if copperKoiRareSpecies[species] {
		if isRainyFishingWeather(w) {
			return 3 * time.Minute
		}
		return 4 * time.Minute
	}
	if isRainyFishingWeather(w) {
		return 9 * time.Minute
	}
	return 11 * time.Minute
}

func (sess *Session) markRareFishBite(species string, now time.Time) {
	if sess == nil || rareFishCooldownDuration(species, fishingWeather{}) <= 0 {
		return
	}
	sess.eelCooldownMu.Lock()
	if sess.rareLastBite == nil {
		sess.rareLastBite = make(map[string]time.Time)
	}
	sess.rareLastBite[species] = now
	sess.eelCooldownMu.Unlock()
}

func (sess *Session) activeRareCooldowns(now time.Time, w fishingWeather) map[string]bool {
	if sess == nil {
		return nil
	}
	sess.eelCooldownMu.Lock()
	defer sess.eelCooldownMu.Unlock()
	if len(sess.rareLastBite) == 0 {
		return nil
	}
	var active map[string]bool
	for sp, last := range sess.rareLastBite {
		dur := rareFishCooldownDuration(sp, w)
		if dur <= 0 || last.IsZero() {
			continue
		}
		if now.Sub(last) < dur {
			if active == nil {
				active = make(map[string]bool)
			}
			active[sp] = true
		}
	}
	return active
}

func newSession(srv *Server, id uint64, token string, userid int64, c *tunnel.Conn) *Session {
	return &Session{
		ID:         id,
		gatewaySID: id,
		Token:      token,
		Userid:     userid,
		Srv:        srv,
		tunnel:     c,
		state:      map[string]any{},
		startedAt:  time.Now(),
		stopCh:     make(chan struct{}),
		log:        srv.log.With("userid", userid, "sid", id),
	}
}

// Closed 会话是否已关闭。
func (s *Session) Closed() bool { return s.closed.Load() }

// stopSignal 返回会话的关闭信号通道。
//
// 手工构造的 Session（例如测试里的探针会话）没有初始化 stopCh，这里惰性补一个：
// 否则 Close 会 close(nil) 直接 panic，Done() 也会返回 nil 通道（select 上永不触发）。
func (s *Session) stopSignal() chan struct{} {
	s.stopInit.Do(func() {
		if s.stopCh == nil {
			s.stopCh = make(chan struct{})
		}
	})
	return s.stopCh
}

// Done 会话关闭通知。
func (s *Session) Done() <-chan struct{} { return s.stopSignal() }

// SetState / GetState 会话状态存取（业务系统共享）。
func (s *Session) SetState(key string, v any) {
	s.stateMu.Lock()
	// 手工构造的 Session（例如测试里的探针会话）没有初始化 state，这里懒建，
	// 避免给 nil map 赋值直接 panic。
	if s.state == nil {
		s.state = map[string]any{}
	}
	s.state[key] = v
	s.stateMu.Unlock()
}

func (s *Session) GetState(key string) (any, bool) {
	s.stateMu.Lock()
	defer s.stateMu.Unlock()
	v, ok := s.state[key]
	return v, ok
}

// Table 运行时 ops 表便捷入口。
func (s *Session) Table() *proto.OpsTable { return s.Srv.table }

// SendEnvelope 发送一个完整明文信封（响应已带 call_id；推送由 Push 构造）。
func (s *Session) SendEnvelope(env []byte) {
	if s.closed.Load() {
		return
	}
	s.sendMu.Lock()
	defer s.sendMu.Unlock()
	if err := s.tunnel.WriteRecord(tunnel.TypeData, s.gatewaySID, env); err != nil {
		s.log.Warn("隧道发送失败", "err", err)
		s.Close("tunnel_send_failed")
	}
}

// Push 服务器主动推送（marker -1 信封 + 尾字节 0x01）。
// 返回分配的 call_id；被守卫拒发时返回 0。
//
// 服务端推送 body 的顶层必须是 args，并符合 command_contract 的 push_args 声明。
// 形状不符时只丢弃该推送，避免破坏客户端通道。
func (s *Session) Push(main, sub uint8, body *proto.Value) uint32 {
	if s.closed.Load() || s.tunnel == nil {
		return 0
	}
	bodyBytes := s.encodePush(main, sub, body)
	if bodyBytes == nil {
		return 0
	}
	s.sendMu.Lock()
	defer s.sendMu.Unlock()
	if s.closed.Load() {
		return 0
	}
	callID := uint32(s.Srv.nextCallID(s.Token))
	env := proto.BuildRequestEnvelope(callID, main, sub, append(bodyBytes, 0x01))
	if traceCommand(cmdKey(main, sub)) {
		s.log.Info("TRACE 推", "cmd", cmdKey(main, sub), "len", len(bodyBytes),
			"hex", traceHexHead(bodyBytes, traceHexMax))
	}
	if err := s.tunnel.WriteRecord(tunnel.TypeData, s.gatewaySID, env); err != nil {
		s.log.Warn("推送发送失败", "cmd", cmdKey(main, sub), "err", err)
		s.Close("tunnel_send_failed")
		return 0
	}
	s.Srv.metrics.pushes.Inc()
	return callID
}

func (s *Session) encodePush(main, sub uint8, body *proto.Value) []byte {
	bodyBytes, err := proto.EncodeValue(body, s.Srv.table)
	if err != nil {
		s.log.Error("推送编码失败", "cmd", cmdKey(main, sub), "err", err)
		return nil
	}
	if len(bodyBytes) == 0 || bodyBytes[0] != 0x03 {
		s.Srv.metrics.pushRejected.Inc()
		s.log.Error("拒发推送：body 顶层不是 args(0x03)",
			"cmd", cmdKey(main, sub), "first_byte", firstByte(bodyBytes))
		return nil
	}
	if reason := checkPushArgsStrict(main, sub, body); reason != "" {
		s.Srv.metrics.pushRejected.Inc()
		s.log.Error("拒发推送：形状与合同不符", "cmd", cmdKey(main, sub), "reason", reason)
		return nil
	}
	return bodyBytes
}

// PushRaw 以已编码 body（bytes）推送（跳过 args 守卫的调用方需自证形状合法）。
func (s *Session) PushRaw(main, sub uint8, bodyBytes []byte) uint32 {
	if s.closed.Load() || len(bodyBytes) == 0 || bodyBytes[0] != 0x03 {
		return 0
	}
	s.sendMu.Lock()
	defer s.sendMu.Unlock()
	callID := uint32(s.Srv.nextCallID(s.Token))
	env := proto.BuildRequestEnvelope(callID, main, sub, append(bodyBytes, 0x01))
	if err := s.tunnel.WriteRecord(tunnel.TypeData, s.gatewaySID, env); err != nil {
		return 0
	}
	s.Srv.metrics.pushes.Inc()
	return callID
}

// callSeqKey 按 token 存推送序号；用哈希避免 token 原文落 kv 键名。
func callSeqKey(token string) string {
	sum := sha256.Sum256([]byte(token))
	return "callseq:" + hex.EncodeToString(sum[:])
}

// restoreCallSeq 从 KV 恢复该 token 已持久化的 call_id 峰值。
func (s *Server) restoreCallSeq(token string) {
	if s.DB == nil || token == "" {
		return
	}
	dbCtx, cancelDB := newDBContext()
	v, found, err := s.DB.KVGet(dbCtx, callSeqKey(token))
	cancelDB()
	if err != nil || !found {
		return
	}
	n, err := strconv.ParseUint(v, 10, 64)
	if err != nil {
		return
	}
	s.callMu.Lock()
	if n > s.callSeq[token] {
		s.callSeq[token] = n
	}
	s.callMu.Unlock()
}

// nextCallID 在 Server 级按 token 原子递增并持久化峰值，
// 避免会话接管或进程重启后序号回退。
func (s *Server) nextCallID(token string) uint64 {
	s.callMu.Lock()
	defer s.callMu.Unlock()
	n := s.callSeq[token] + 1
	s.callSeq[token] = n
	if s.DB != nil && token != "" {
		dbCtx, cancelDB := newDBContext()
		_ = s.DB.KVSet(dbCtx, callSeqKey(token), strconv.FormatUint(n, 10))
		cancelDB()
	}
	return n
}

// startKeepalive 启动 2/2 世界时钟保活循环，首包在 0.5 秒后发送。
// 客户端根据 2/2 推算世界日号，长时间无下行会断开连接。
func (s *Session) startKeepalive() {
	if s.Closed() {
		return
	}
	s.updateDrinkBonuses(time.Now())
	s.advanceGroundbaitClock()
	// 状态条在线钟：登录/重连时冻结离线跨度（饱食度停扣、精力停恢复），
	// 会话期间由每拍 pushKeepalive 的读路径按时间差推进。
	pushCtx, cancelPush := s.newPushContext()
	s.Srv.resumePlayerConditionClock(pushCtx, s.Userid)
	cancelPush()
	interval := s.Srv.cfg.KeepaliveInterval()
	go func() {
		timer := time.NewTimer(500 * time.Millisecond)
		defer timer.Stop()
		stop := s.stopSignal()
		for {
			select {
			case <-stop:
				return
			case <-timer.C:
				if s.closed.Load() {
					return
				}
				if s.Srv != nil && s.Srv.DB != nil {
					dbCtx, cancelDB := newDBContext()
					ban, err := s.Srv.DB.PlayerBan(dbCtx, s.Userid)
					cancelDB()
					if err == nil && ban.Active {
						s.disconnectWithBan("banned", ban)
						return
					}
				}
				s.updateHappyHour(time.Now(), false)
				pushKeepalive(s)
				s.updateDrinkBonuses(time.Now())
				s.advanceGroundbaitClock()
				s.tickWorkshop(time.Now())
				// 钓鱼游在线计时：每拍扣减，到期回收 place_access 后推档案，
				// 客户端 f23 徽章随之消失（目的地重新上锁）。
				if s.consumeTripTimes(time.Now()) {
					s.Push2_1()
				}
				// 每 6 拍（约 30 秒）清理一次已到期的租用船票。
				// 注意：只做"到期移除"，不反复重建物品，避免客户端 UI 卡死。
				s.keepaliveTicks++
				if s.keepaliveTicks%6 == 0 {
					// 在线时长每约 30 秒落一次库，崩溃时最多丢半分钟。
					s.flushPlaytime(time.Now())
					s.expireRentalTickets()
					// 酒兴播报刷新：每 6 拍（约 30 秒）推一次逐瓶剩余时间，
					// 让聊天框里的剩余分秒随时间递减。开关默认关，无酒兴不推。
					s.Srv.maybePushDrinkReport(s, time.Now())
					// 有已启表的钓鱼游时同步推档案：客户端徽章的剩余时间
					// 只在档案对象替换时重算，不推就一直显示旧值。
					pushCtx, cancelPush := s.newPushContext()
					ticking := s.hasTickingTrips(pushCtx)
					cancelPush()
					if ticking {
						s.Push2_1()
					}
				}
				timer.Reset(interval)
			}
		}
	}()
}

// flushPlaytime 把「上次落库到现在」的在线秒数累加进 kv 的 play_seconds。
// 每约 30 秒调一次、会话关闭时再调一次，进程被杀最多丢半分钟。
//
// 工坊以同一累计值计算工期，离线期间不增长。
func (s *Session) flushPlaytime(now time.Time) error {
	if s == nil || s.Srv == nil || s.Srv.DB == nil || s.Userid == 0 {
		return nil
	}
	s.playMu.Lock()
	defer s.playMu.Unlock()
	if s.playFlushedAt.IsZero() {
		s.playFlushedAt = s.startedAt
		if s.playFlushedAt.IsZero() {
			s.playFlushedAt = now
		}
	}
	secs := int64(now.Sub(s.playFlushedAt) / time.Second)
	if secs < 1 {
		return nil
	}
	next := s.playFlushedAt.Add(time.Duration(secs) * time.Second)
	dbCtx, cancelDB := newDBContext()
	saveErr := s.Srv.DB.AddPlaySecondsKV(dbCtx, s.Userid, secs)
	cancelDB()
	if saveErr != nil {
		if s.log != nil {
			s.log.Warn("在线时长累计失败", "err", saveErr)
		}
		return saveErr
	}
	// 写成功后才推进水位。数据库短暂失败时保留这段时长，下一次 flush 会把
	// 它和后续区间一起补写，不能因为一次写入失败把玩家在线时间永久吞掉。
	s.playFlushedAt = next
	return nil
}

// Close 仅关闭主服侧会话状态（幂等），不主动向网关下发断开指令。
// 适用于网关已断开（gateway_close）或同 token 会话接管（superseded）等场景。
//
// 手工构造的 Session（例如测试里的探针会话）可能没有 Srv / log / stopCh，
// 这里逐项判空：任何一项缺失都不该让关闭流程 panic。
func (s *Session) Close(reason string) {
	_ = s.closeLocal(reason)
}

func (s *Session) closeLocal(reason string) bool {
	if !s.closed.CompareAndSwap(false, true) {
		return false
	}
	// 先把最后的在线时长落库，再走别的收尾（重连接管也走这里）。
	s.flushPlaytime(time.Now())
	s.updateHappyHour(time.Now(), true)
	s.updateDrinkBonuses(time.Now())
	// 钓鱼游停表：离线暂停计时，把关闭时刻前的在线时长消费完。
	s.consumeTripTimes(time.Now())
	if s.Srv != nil {
		// 下线即离开所有地图：钓鱼游装备包全部回收（重登进图再发放）。
		pushCtx, cancelPush := s.newPushContext()
		s.Srv.recallAllTripEquipment(pushCtx, s.Userid)
		cancelPush()
	}
	if s.log != nil {
		s.log.Info("session closed", "reason", reason)
	}
	s.stopOnce.Do(func() { close(s.stopSignal()) })
	if s.Srv != nil {
		s.Srv.notifySessionClosed(s)
		s.Srv.removeSession(s)
	}
	return true
}

// disconnect 关闭主服会话并通过隧道下发 CLOSE，让网关对客户端执行断开（踢下线/封禁）。
func (s *Session) disconnect(reason string) {
	s.disconnectWithBan(reason, store.Ban{})
}

// 先摘除会话，再由网关写出最后一条本人可见的 24/27。接入阶段不发送游戏内推送。
func (s *Session) disconnectWithBan(reason string, ban store.Ban) {
	// 关闭收尾期间接入协程可能继续推进，按开始断开时的状态决定是否提示。
	notify := reason == "banned" && ban.Active && s.admitted.Load()
	if !s.closeLocal(reason) || s.tunnel == nil {
		return
	}
	s.sendMu.Lock()
	defer s.sendMu.Unlock()
	payload := []byte(reason)
	if notify {
		text := "账户已封禁\n" + ban.Message()
		if body := s.encodePush(24, 27, buildChatEchoPush("", text, uint64(s.Userid), 1)); body != nil {
			callID := uint32(s.Srv.nextCallID(s.Token))
			env := proto.BuildRequestEnvelope(callID, 24, 27, append(body, 0x01))
			payload = append([]byte(tunnel.BanNoticePrefix), env...)
		}
	}
	if err := s.tunnel.WriteRecord(tunnel.TypeClose, s.gatewaySID, payload); err != nil && s.log != nil {
		s.log.Warn("向网关发送断开指令失败", "reason", reason, "err", err)
	}
}

func firstByte(b []byte) int {
	if len(b) == 0 {
		return -1
	}
	return int(b[0])
}
