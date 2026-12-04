// Package rules contains the shared win/shape/scoring logic for all four
// mahjong variants supported by the server and the Flutter client:
// tuidaohu, sichuan, guiyang (捉鸡) and guangdong (大和).
package rules

import (
	"sort"

	"mahjong/internal/game/tuidaohu"
	"mahjong/internal/game/universal"
)

// WinContext mirrors the Dart client's WinContext.
type WinContext struct {
	SelfDraw   bool
	GangFlower bool
	RobKong    bool
	LastTile   bool
	Que        int // -1 when the rule has no dingque
}

// FanScore is the result of evaluating a winning hand.
type FanScore struct {
	Fan   int
	Names []string
}

// CanSevenPairs reports whether hand is a standard seven-pairs hand.
func CanSevenPairs(hand []universal.Tile) bool { return tuidaohu.CanSevenPairs(hand) }

// CanLuxurySevenPairs reports seven pairs containing at least one quad.
func CanLuxurySevenPairs(hand []universal.Tile) bool {
	if !CanSevenPairs(hand) {
		return false
	}
	for _, n := range universal.CountTiles(hand) {
		if n >= 4 {
			return true
		}
	}
	return false
}

// CanThirteenOrphans reports a thirteen-orphans hand (国士无双).
func CanThirteenOrphans(hand []universal.Tile) bool {
	if len(hand) != 14 {
		return false
	}
	c := universal.CountTiles(hand)
	for _, n := range c {
		if n > 2 {
			return false
		}
	}
	required := []int{1, 9, 11, 19, 21, 29, 31, 32, 33, 34, 41, 42, 43}
	hasPair := false
	for _, id := range required {
		n := c[id]
		if n == 0 {
			return false
		}
		if n == 2 {
			if hasPair {
				return false
			}
			hasPair = true
		}
	}
	return hasPair && len(c) == len(required)
}

// CanAllPungs reports whether the hand is four pungs/kongs plus a pair.
func CanAllPungs(hand []universal.Tile, melds []universal.Meld) bool {
	// The server never creates chow melds, but keep the check for safety.
	for _, m := range melds {
		if m.Type == universal.MeldPung || m.Type == universal.MeldAnKong ||
			m.Type == universal.MeldMingKong || m.Type == universal.MeldJiaKong {
			continue
		}
		return false
	}
	if len(hand)%3 != 2 {
		return false
	}
	c := universal.CountTiles(hand)
	for _, id := range universal.SortedIDs(c) {
		if c[id] < 2 {
			continue
		}
		c[id] -= 2
		ok := true
		for _, n := range c {
			if n%3 != 0 {
				ok = false
				break
			}
		}
		c[id] += 2
		if ok {
			return true
		}
	}
	return false
}

// IsQingYiSe reports a single-suit hand (no honors).
func IsQingYiSe(hand []universal.Tile, melds []universal.Meld) bool {
	return tuidaohu.IsQingYiSe(hand, melds)
}

// IsHonorOnly reports a hand made only of winds/dragons.
func IsHonorOnly(hand []universal.Tile, melds []universal.Meld) bool {
	for _, t := range hand {
		if t.Suit < universal.Feng {
			return false
		}
	}
	for _, m := range melds {
		for _, t := range m.Tiles {
			if t.Suit < universal.Feng {
				return false
			}
		}
	}
	return true
}

// IsHunYiSe reports one suit plus at least one honor.
func IsHunYiSe(hand []universal.Tile, melds []universal.Meld) bool {
	if IsQingYiSe(hand, melds) || IsHonorOnly(hand, melds) {
		return false
	}
	suits := map[universal.Suit]bool{}
	hasHonor := false
	visit := func(t universal.Tile) {
		if t.Suit >= universal.Feng {
			hasHonor = true
			return
		}
		suits[t.Suit] = true
	}
	for _, t := range hand {
		visit(t)
	}
	for _, m := range melds {
		for _, t := range m.Tiles {
			visit(t)
		}
	}
	return hasHonor && len(suits) == 1
}

func countPungLike(hand []universal.Tile, melds []universal.Meld, match func(universal.Tile) bool) int {
	ids := map[int]bool{}
	for _, t := range hand {
		if match(t) && universal.CountID(hand, t.ID()) >= 3 {
			ids[t.ID()] = true
		}
	}
	for _, m := range melds {
		if len(m.Tiles) == 0 {
			continue
		}
		if match(m.Tiles[0]) {
			ids[m.Tiles[0].ID()] = true
		}
	}
	return len(ids)
}

// CountDragonPungs counts dragon pungs/kongs in hand and melds.
func CountDragonPungs(hand []universal.Tile, melds []universal.Meld) int {
	return countPungLike(hand, melds, func(t universal.Tile) bool { return t.Suit == universal.Jian })
}

// CountWindPungs counts wind pungs/kongs in hand and melds.
func CountWindPungs(hand []universal.Tile, melds []universal.Meld) int {
	return countPungLike(hand, melds, func(t universal.Tile) bool { return t.Suit == universal.Feng })
}

// HasPairOf reports a pair matching match in the concealed hand.
func HasPairOf(hand []universal.Tile, match func(universal.Tile) bool) bool {
	for id, n := range universal.CountTiles(hand) {
		if n != 2 {
			continue
		}
		t := universal.Tile{Suit: universal.Suit(id / 10), Num: id % 10}
		if match(t) {
			return true
		}
	}
	return false
}

func queCleared(hand []universal.Tile, melds []universal.Meld, que int) bool {
	if que < 0 || que > 2 {
		return false
	}
	for _, t := range hand {
		if int(t.Suit) == que {
			return false
		}
	}
	for _, m := range melds {
		for _, t := range m.Tiles {
			if int(t.Suit) == que {
				return false
			}
		}
	}
	return true
}

// CanWin reports whether the hand is a legal winning shape for the rule.
// It does not enforce the guiyang/guangdong minimum fan.
func CanWin(rule string, hand []universal.Tile, melds []universal.Meld, que int) bool {
	switch rule {
	case "sichuan":
		if que < 0 || que > 2 {
			return false
		}
		if !universal.CanWinStandard(hand) && !CanSevenPairs(hand) {
			return false
		}
		return queCleared(hand, melds, que)
	case "guiyang":
		return universal.CanWinStandard(hand) || CanSevenPairs(hand)
	case "guangdong":
		return CanThirteenOrphans(hand) || universal.CanWinStandard(hand) || CanSevenPairs(hand)
	default: // tuidaohu
		return tuidaohu.CanWin(hand)
	}
}

// Evaluate returns the fan score and whether the hand may win. For
// guiyang/guangdong the minimum fan threshold is enforced here.
func Evaluate(rule string, hand []universal.Tile, melds []universal.Meld, ctx WinContext) (FanScore, bool) {
	if !CanWin(rule, hand, melds, ctx.Que) {
		return FanScore{}, false
	}
	switch rule {
	case "sichuan":
		return evaluateSichuan(hand, melds, ctx), true
	case "guiyang":
		fs := evaluateGuiyang(hand, melds, ctx)
		if fs.Fan < 3 {
			return FanScore{}, false
		}
		return fs, true
	case "guangdong":
		fs := evaluateGuangdong(hand, melds, ctx)
		if fs.Fan < 3 {
			return FanScore{}, false
		}
		return fs, true
	default:
		return FanScore{Fan: 1, Names: []string{"胡"}}, true
	}
}

func evaluateSichuan(hand []universal.Tile, melds []universal.Meld, ctx WinContext) FanScore {
	fan := 1
	names := []string{}
	seven := CanSevenPairs(hand)
	if seven {
		if CanLuxurySevenPairs(hand) {
			fan += 12
			names = append(names, "龙七对")
		} else {
			fan += 6
			names = append(names, "七对")
		}
	}
	if IsQingYiSe(hand, melds) {
		fan += 6
		names = append(names, "清一色")
	}
	if !seven && CanAllPungs(hand, melds) {
		fan += 5
		names = append(names, "对对胡")
	}
	if ctx.SelfDraw {
		fan++
		names = append(names, "自摸")
	}
	if ctx.GangFlower {
		fan += 2
		names = append(names, "杠上花")
	}
	if ctx.RobKong {
		fan += 2
		names = append(names, "抢杠胡")
	}
	if ctx.LastTile {
		fan += 2
		names = append(names, "海底捞月")
	}
	return FanScore{Fan: fan, Names: names}
}

func evaluateGuiyang(hand []universal.Tile, melds []universal.Meld, ctx WinContext) FanScore {
	fan := 1
	names := []string{"平胡"}
	if CanSevenPairs(hand) {
		fan += 2
		names = []string{}
		if CanLuxurySevenPairs(hand) {
			fan += 3
			names = append(names, "龙七对")
		} else {
			names = append(names, "七对")
		}
	}
	if IsQingYiSe(hand, melds) {
		fan += 3
		names = append(names, "清一色")
	}
	if CanAllPungs(hand, melds) {
		fan += 2
		names = append(names, "对对胡")
	}
	if len(melds) == 0 && !CanSevenPairs(hand) {
		fan++
		names = append(names, "门清")
	}
	if ctx.SelfDraw {
		fan++
		names = append(names, "自摸")
	}
	if ctx.GangFlower {
		fan++
		names = append(names, "杠上花")
	}
	if ctx.RobKong {
		fan++
		names = append(names, "抢杠胡")
	}
	if ctx.LastTile {
		fan++
		names = append(names, "海底捞月")
	}
	return FanScore{Fan: fan, Names: names}
}

func evaluateGuangdong(hand []universal.Tile, melds []universal.Meld, ctx WinContext) FanScore {
	fan := 0
	names := []string{}

	if CanThirteenOrphans(hand) {
		fan += 13
		names = append(names, "十三么")
	} else if CanSevenPairs(hand) {
		if CanLuxurySevenPairs(hand) {
			fan += 6
			names = append(names, "豪华七对")
		} else {
			fan += 4
			names = append(names, "七对")
		}
	} else {
		if CanAllPungs(hand, melds) {
			fan += 3
			names = append(names, "碰碰胡")
		}
		if IsQingYiSe(hand, melds) {
			fan += 6
			names = append(names, "清一色")
		} else if IsHunYiSe(hand, melds) {
			fan += 3
			names = append(names, "混一色")
		} else if IsHonorOnly(hand, melds) {
			fan += 10
			names = append(names, "字一色")
		}
		dragons := CountDragonPungs(hand, melds)
		if dragons >= 3 {
			fan += 8
			names = append(names, "大三元")
		} else if dragons == 2 && HasPairOf(hand, func(t universal.Tile) bool { return t.Suit == universal.Jian }) {
			fan += 5
			names = append(names, "小三元")
		}
		winds := CountWindPungs(hand, melds)
		if winds >= 4 {
			fan += 13
			names = append(names, "大四喜")
		} else if winds == 3 && HasPairOf(hand, func(t universal.Tile) bool { return t.Suit == universal.Feng }) {
			fan += 6
			names = append(names, "小四喜")
		}
	}

	if ctx.SelfDraw {
		fan++
		names = append(names, "自摸")
	}
	if ctx.GangFlower {
		fan++
		names = append(names, "杠上花")
	}
	if ctx.RobKong {
		fan++
		names = append(names, "抢杠胡")
	}
	if ctx.LastTile {
		fan++
		names = append(names, "海底捞月")
	}
	return FanScore{Fan: fan, Names: names}
}

// Pay returns the per-payer amount for sichuan (clamped like the client).
func Pay(fan int) int {
	if fan < 0 {
		return 0
	}
	if fan > 12 {
		return 12
	}
	return fan
}

// SortedNames returns a stable copy, useful for JSON output.
func SortedNames(names []string) []string {
	out := append([]string{}, names...)
	sort.Strings(out)
	return out
}
