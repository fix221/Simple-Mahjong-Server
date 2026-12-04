package main

// Server-side bots. A bot is a normal Player entry with IsBot=true, Online=true
// and no websocket connection. A single background loop inspects rooms and
// drives whichever bot is expected to act next, reusing the same handlers as
// human players so all rule checks and broadcasts stay in one place.

import (
	"encoding/json"
	"math/rand"
	"sort"
	"time"

	"mahjong/internal/game/rules"
	"mahjong/internal/game/universal"
)

type botMove struct {
	bot     *Player
	msgType string
	payload any
}

func isBot(p *Player) bool { return p != nil && p.IsBot }

func roomHasHuman(r *Room) bool {
	if r == nil {
		return false
	}
	for _, p := range r.Players {
		if p != nil && !p.IsBot {
			return true
		}
	}
	return false
}

func firstHumanID(r *Room) string {
	if r == nil {
		return ""
	}
	for _, p := range r.Players {
		if p != nil && !p.IsBot {
			return p.ID
		}
	}
	return ""
}

func startBotLoop() {
	go func() {
		// Small initial delay so the HTTP listener is up before the first tick.
		time.Sleep(800 * time.Millisecond)
		for {
			acted := botTick()
			if acted {
				time.Sleep(420 * time.Millisecond)
			} else {
				time.Sleep(260 * time.Millisecond)
			}
		}
	}()
}

// botTick picks at most one pending bot action, releases the hub lock and then
// runs the matching public handler. Returns true when an action was performed.
func botTick() bool {
	hub.mu.Lock()
	roomIDs := make([]string, 0, len(hub.rooms))
	for id := range hub.rooms {
		roomIDs = append(roomIDs, id)
	}
	sort.Strings(roomIDs)
	var mv *botMove
	for _, id := range roomIDs {
		r := hub.rooms[id]
		if r == nil || !r.InGame || r.State == nil {
			continue
		}
		if m := pickBotMoveLocked(r); m != nil {
			mv = m
			break
		}
	}
	hub.mu.Unlock()
	if mv == nil || mv.bot == nil {
		return false
	}
	raw, _ := json.Marshal(mv.payload)
	switch mv.msgType {
	case "discard":
		doDiscard(mv.bot, raw)
	case "action":
		doAction(mv.bot, raw)
	case "self_win":
		doSelfWin(mv.bot)
	case "kong":
		doKong(mv.bot, raw)
	case "exchange":
		doExchange(mv.bot, raw)
	case "dingque":
		doDingQue(mv.bot, raw)
	default:
		return false
	}
	return true
}

func pickBotMoveLocked(r *Room) *botMove {
	st := r.State
	if st == nil || !r.InGame {
		return nil
	}
	n := len(r.Players)
	switch st.Phase {
	case "exchange":
		for i, pl := range r.Players {
			if !isBot(pl) || i >= len(st.Exchanged) || st.Exchanged[i] {
				continue
			}
			tiles := botExchangeTiles(st.Hands[i])
			if len(tiles) == 3 {
				return &botMove{bot: pl, msgType: "exchange", payload: map[string]any{"tiles": tiles}}
			}
		}
	case "dingque":
		for i, pl := range r.Players {
			if !isBot(pl) || i >= len(st.QueDone) || st.QueDone[i] {
				continue
			}
			suit := botChooseQue(st.Hands[i])
			return &botMove{bot: pl, msgType: "dingque", payload: map[string]any{"suit": suit}}
		}
	case "discard":
		i := st.Current
		if i < 0 || i >= n || !isBot(r.Players[i]) {
			return nil
		}
		if i < len(st.Won) && st.Won[i] {
			return nil
		}
		pl := r.Players[i]
		ctx := rules.WinContext{
			SelfDraw:   true,
			GangFlower: st.LastDrawWasKong,
			LastTile:   wallAvail(st) == 0,
			Que:        -1,
		}
		if st.Rule == "sichuan" && i < len(st.Que) {
			ctx.Que = st.Que[i]
		}
		if _, ok := rules.Evaluate(st.Rule, st.Hands[i], st.Melds[i], ctx); ok {
			return &botMove{bot: pl, msgType: "self_win"}
		}
		// 杠牌：简单难度不主动杠，普通/困难按概率杠。
		if botWantsKong(pl.BotLevel) {
			if t, ok := botAnKongChoice(st, i); ok {
				return &botMove{bot: pl, msgType: "kong", payload: map[string]any{"kind": "an", "tile": t}}
			}
			if t, ok := botJiaKongChoice(st, i); ok {
				return &botMove{bot: pl, msgType: "kong", payload: map[string]any{"kind": "jia", "tile": t}}
			}
		}
		t := botChooseDiscard(st, i, pl.BotLevel)
		return &botMove{bot: pl, msgType: "discard", payload: map[string]any{"tile": t}}
	case "wait_action":
		for i, pl := range r.Players {
			if !isBot(pl) || i >= len(st.NeedAct) || !st.NeedAct[i] {
				continue
			}
			if st.Passed != nil && i < len(st.Passed) && st.Passed[i] {
				continue
			}
			if i < len(st.Won) && st.Won[i] {
				continue
			}
			canPung, canKong, canWin := botDiscardOptions(st, i)
			if canWin {
				return &botMove{bot: pl, msgType: "action", payload: map[string]any{"action": "win"}}
			}
			if canKong && botWantsKong(pl.BotLevel) {
				return &botMove{bot: pl, msgType: "action", payload: map[string]any{"action": "kong"}}
			}
			if canPung && botWantsPung(pl.BotLevel) {
				return &botMove{bot: pl, msgType: "action", payload: map[string]any{"action": "pung"}}
			}
			return &botMove{bot: pl, msgType: "action", payload: map[string]any{"action": "pass"}}
		}
	}
	return nil
}

func botDiscardOptions(st *State, seat int) (canPung, canKong, canWin bool) {
	tile := st.LastTile
	if seat < 0 || seat >= len(st.Hands) {
		return
	}
	canPung = universal.CanPung(st.Hands[seat], tile)
	canKong = universal.CanMingKong(st.Hands[seat], tile)
	cand := append(append([]universal.Tile{}, st.Hands[seat]...), tile)
	ctx := rules.WinContext{SelfDraw: false, RobKong: st.PendingJiaKong, LastTile: wallAvail(st) == 0, Que: -1}
	if st.Rule == "sichuan" {
		if seat < len(st.Que) {
			ctx.Que = st.Que[seat]
		}
		if seat < len(st.Que) && st.Que[seat] >= 0 && int(tile.Suit) == st.Que[seat] {
			canPung = false
			canKong = false
		}
	}
	if st.Rule != "tuidaohu" || st.PendingJiaKong {
		_, canWin = rules.Evaluate(st.Rule, cand, st.Melds[seat], ctx)
	}
	return
}

// ---------------------------------------------------------------------------
// Bot choices
// ---------------------------------------------------------------------------

func botWantsKong(level int) bool {
	switch level {
	case 0:
		return false
	case 1:
		return rand.Intn(100) < 70
	default:
		return true
	}
}

func botWantsPung(level int) bool {
	switch level {
	case 0:
		return rand.Intn(100) < 25
	case 1:
		return rand.Intn(100) < 65
	default:
		return rand.Intn(100) < 85
	}
}

func botAnKongChoice(st *State, seat int) (universal.Tile, bool) {
	choices := universal.CanAnKong(st.Hands[seat])
	if st.Rule == "sichuan" && seat < len(st.Que) && st.Que[seat] >= 0 {
		out := choices[:0]
		for _, t := range choices {
			if int(t.Suit) != st.Que[seat] {
				out = append(out, t)
			}
		}
		choices = out
	}
	if len(choices) == 0 {
		return universal.Tile{}, false
	}
	return choices[rand.Intn(len(choices))], true
}

func botJiaKongChoice(st *State, seat int) (universal.Tile, bool) {
	choices := universal.CanJiaKong(st.Hands[seat], st.Melds[seat])
	if st.Rule == "sichuan" && seat < len(st.Que) && st.Que[seat] >= 0 {
		out := choices[:0]
		for _, t := range choices {
			if int(t.Suit) != st.Que[seat] {
				out = append(out, t)
			}
		}
		choices = out
	}
	if len(choices) == 0 {
		return universal.Tile{}, false
	}
	return choices[rand.Intn(len(choices))], true
}

func botChooseQue(hand []universal.Tile) int {
	counts := [3]int{}
	scores := [3]int{}
	for _, t := range hand {
		if t.Suit > universal.Tiao {
			continue
		}
		counts[int(t.Suit)]++
		scores[int(t.Suit)] += botKeepScore(hand, t)
	}
	best := 0
	for s := 1; s < 3; s++ {
		if counts[s] < counts[best] || (counts[s] == counts[best] && scores[s] < scores[best]) {
			best = s
		}
	}
	return best
}

func botExchangeTiles(hand []universal.Tile) []universal.Tile {
	bySuit := map[universal.Suit][]universal.Tile{}
	for _, t := range hand {
		bySuit[t.Suit] = append(bySuit[t.Suit], t)
	}
	bestSuit := universal.Wan
	bestScore := 1 << 30
	bestLen := 0
	for s := universal.Wan; s <= universal.Tiao; s++ {
		ts := bySuit[s]
		if len(ts) < 3 {
			continue
		}
		score := 0
		for _, t := range ts {
			score += botKeepScore(hand, t)
		}
		if score < bestScore || (score == bestScore && len(ts) < bestLen) {
			bestSuit, bestScore, bestLen = s, score, len(ts)
		}
	}
	ts := append([]universal.Tile{}, bySuit[bestSuit]...)
	sort.SliceStable(ts, func(i, j int) bool {
		return botKeepScore(hand, ts[i]) < botKeepScore(hand, ts[j])
	})
	if len(ts) < 3 {
		return nil
	}
	return ts[:3]
}

// botKeepScore approximates how useful a tile is. Higher means more worth
// keeping. It rewards pairs/triplets and neighbouring tiles in the same suit.
func botKeepScore(hand []universal.Tile, t universal.Tile) int {
	same := universal.CountID(hand, t.ID())
	score := same
	if same >= 2 {
		score += 6 + same*2
	}
	if t.Suit <= universal.Tiao {
		for d := -2; d <= 2; d++ {
			if d == 0 {
				continue
			}
			n := t.Num + d
			if n < 1 || n > 9 {
				continue
			}
			c := universal.CountID(hand, int(t.Suit)*10+n)
			if c == 0 {
				continue
			}
			if d == -1 || d == 1 {
				score += 3
			} else {
				score += 1
			}
		}
	}
	return score
}

func botChooseDiscard(st *State, seat int, level int) universal.Tile {
	hand := st.Hands[seat]
	if len(hand) == 0 {
		return universal.Tile{}
	}
	candidates := hand
	if st.Rule == "sichuan" && seat < len(st.Que) && st.Que[seat] >= 0 {
		var queTiles []universal.Tile
		for _, t := range hand {
			if int(t.Suit) == st.Que[seat] {
				queTiles = append(queTiles, t)
			}
		}
		if len(queTiles) > 0 {
			candidates = queTiles
		}
	}
	if level == 0 {
		return candidates[rand.Intn(len(candidates))]
	}
	// 困难：优先打别人已经打过的牌（更安全），但先保证弃牌价值最低。
	seen := map[int]int{}
	if level >= 2 {
		for i := range st.Discards {
			if i == seat {
				continue
			}
			for _, t := range st.Discards[i] {
				seen[t.ID()]++
			}
		}
	}
	best := candidates[0]
	bestScore := 1 << 30
	for _, t := range candidates {
		s := botKeepScore(hand, t) * 10
		if level >= 2 {
			s -= seen[t.ID()]
		}
		if s < bestScore {
			best, bestScore = t, s
		}
	}
	return best
}
