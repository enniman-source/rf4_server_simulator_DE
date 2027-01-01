package gameserver

import (
	"context"
	"encoding/json"
	"time"

	"rf4server/internal/store"
)

// PlaytestCastInput carries real cast parameters for end-to-end career playtesting.
type PlaytestCastInput struct {
	LocAlias         string
	Now              time.Time
	UID              int64
	BaitID           string
	MaxDistM         float64
	X                float64
	Z                float64
	HasPos           bool
	DepthCM          int64
	RigType          int64
	LureBait         bool
	LureAction       string
	OnBoat           bool
	MarineLayer      float64
	MarineLayerKnown bool
	GuideSpot        int
	BiteSpeedSkill   float64
	TrophyLuckSkill  float64
	FightTolSkill    float64
	MethodBoost      float64
}

// PlaytestCatchResult exposes the real rolled fish attributes for career accounting.
type PlaytestCatchResult struct {
	Species string
	WeightG int64
	LengthM float64
	Grade   int64
	XP      int64
}

// PlaytestRollFish invokes the exact production rollFishFromDBWithRules path
// (post-bite species selection once a bite has occurred).
func (s *Server) PlaytestRollFish(in PlaytestCastInput) *PlaytestCatchResult {
	fctx := fishRollContext{
		loc:              in.LocAlias,
		now:              in.Now,
		uid:              in.UID,
		baits:            []string{in.BaitID},
		x:                in.X,
		z:                in.Z,
		hasPos:           in.HasPos,
		depthCM:          in.DepthCM,
		rigType:          in.RigType,
		lureBait:         in.LureBait,
		lureAction:       in.LureAction,
		onBoat:           in.OnBoat,
		boatKnown:        true,
		marineLayer:      in.MarineLayer,
		marineLayerKnown: in.MarineLayerKnown,
	}
	if in.GuideSpot > 0 {
		fctx.runtime = &fishRollRuntime{guideSpot: in.GuideSpot}
	}
	bonus := fishingSkillBonus{
		BiteSpeed:      in.BiteSpeedSkill,
		TrophyLuck:     in.TrophyLuckSkill,
		FightTolerance: in.FightTolSkill,
	}
	if bottomRigTypes[in.RigType] {
		bonus.BottomBoost = in.MethodBoost
	} else if in.LureBait {
		bonus.PredatorBoost = in.MethodBoost
	}
	res := s.rollFishFromDBWithRules(in.LocAlias, in.BaitID, in.MaxDistM, bonus, fctx)
	if res == nil || res.Species == "" || res.WeightG <= 0 {
		return nil
	}
	return &PlaytestCatchResult{
		Species: res.Species,
		WeightG: res.WeightG,
		LengthM: res.LengthM,
		Grade:   res.Grade,
		XP:      res.XP,
	}
}

// PlaytestCastAttemptResult separates every stage from cast to landing.
type PlaytestCastAttemptResult struct {
	Cast      bool
	Bite      bool
	NoBite    bool
	MissBite  bool
	Hooked    bool
	Escaped   bool
	LineBreak bool
	Landed    bool
	Catch     *PlaytestCatchResult
}

// PlaytestSimulateCastAttempt models cast -> wait/bite -> strike/miss -> fight -> land
// using PlaytestRollFish for post-bite fish selection without modifying productive odds.
func (s *Server) PlaytestSimulateCastAttempt(in PlaytestCastInput, tackleCapG float64, seq int) PlaytestCastAttemptResult {
	out := PlaytestCastAttemptResult{Cast: true}
	catch := s.PlaytestRollFish(in)
	if catch == nil {
		out.NoBite = true
		return out
	}
	// Realistic bite & strike gate (deterministic from cast sequence + time so no artificial 100% per cast)
	h := uint64(in.UID*31 + int64(seq)*131 + in.Now.Unix())
	h ^= h >> 13
	h *= 0x9e3779b97f4a7c15
	roll := float64(h%1000) / 1000.0
	biteProb := 0.72
	if in.LureBait {
		biteProb = 0.58
	}
	if roll > biteProb {
		out.NoBite = true
		return out
	}
	out.Bite = true
	if (h/1000)%12 == 0 {
		out.MissBite = true
		return out
	}
	out.Hooked = true
	if tackleCapG > 0 && float64(catch.WeightG) > tackleCapG*1.9 {
		out.LineBreak = true
		return out
	}
	if tackleCapG > 0 && float64(catch.WeightG) > tackleCapG*1.45 && seq%4 == 0 {
		out.Escaped = true
		return out
	}
	out.Landed = true
	out.Catch = catch
	return out
}

// PlaytestMarketPriceCents computes the exact market sell price in silver cents for a catch.
func PlaytestMarketPriceCents(species string, grade, weightG int64, tsCaught, now float64, mapKey string) int64 {
	return marketPriceCentsForMap(&store.KeepnetEntry{
		Species: species,
		Cat:     grade,
		WeightG: weightG,
		TS:      tsCaught,
	}, now, mapKey)
}

// PlaytestRepairCost computes the exact silver-cent repair cost for given wear and map.
func PlaytestRepairCost(parts int, wear float64, mapKey string) int64 {
	return repairCost(parts, false, wear, repairMultiplierForLocation("", mapKey))
}

// PlaytestLevelForXP returns the exact player level for cumulative XP.
func PlaytestLevelForXP(xp int64) int64 {
	return levelForXp(xp)
}

// PlaytestBaseXP returns the cumulative XP required to reach a given level.
func PlaytestBaseXP(level int64) int64 {
	return baseXp(level)
}

// PlaytestGrantLevelGifts grants real level-up gifts via grantLevelUpGifts and returns item IDs.
func (s *Server) PlaytestGrantLevelGifts(ctx context.Context, uid, fromLevel, toLevel, rigType int64) []string {
	grants := s.grantLevelUpGifts(ctx, uid, fromLevel, toLevel, fishingSkillCatForRig(rigType))
	var out []string
	for _, g := range grants {
		for _, it := range g.Items {
			out = append(out, it.ItemID)
		}
	}
	return out
}

// PlaytestSkillAvailable returns available unspent skill points for uid.
func (s *Server) PlaytestSkillAvailable(ctx context.Context, uid int64) int64 {
	return s.skillAvailablePoints(ctx, uid)
}

// PlaytestStorePrice returns the server silver price (in cents) for an item.
func (s *Server) PlaytestStorePrice(ctx context.Context, itemID string) (uint64, error) {
	return s.storePrice(ctx, "", itemID, 0, false)
}

// PlaytestDrainAdminQueue synchronously processes pending admin_queue commands (e.g. launcher shop grants).
func (s *Server) PlaytestDrainAdminQueue(ctx context.Context) int {
	if s.DB == nil {
		return 0
	}
	processed := 0
	for {
		raw, ok, err := s.DB.QueuePop(ctx)
		if err != nil || !ok {
			break
		}
		var cmd AdminCommand
		if err := json.Unmarshal([]byte(raw), &cmd); err == nil {
			s.execAdminCmd(&cmd)
			processed++
		}
	}
	return processed
}
