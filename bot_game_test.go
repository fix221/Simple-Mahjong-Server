package main

import (
	"testing"
)

// TestBotGamesComplete drives full all-bot games for each rule through the
// same handlers humans use. It catches deadlocks / stalled phases (for example
// a bot that never answers a pung prompt) and settlement panics.
func TestBotGamesComplete(t *testing.T) {
	for _, rule := range []string{"tuidaohu", "sichuan", "guiyang", "guangdong"} {
		rule := rule
		t.Run(rule, func(t *testing.T) {
			hub = &Hub{rooms: map[string]*Room{}, sessions: map[string]*Player{}}
			owner := &Player{ID: "BOT-OWNER", Name: "机器人1", Gold: defaultGold, Online: true, IsBot: true, BotLevel: 2}
			r := &Room{ID: "TEST", Rule: rule, Owner: owner.ID, Players: []*Player{owner}}
			for i := 0; i < 3; i++ {
				addBotToRoomLocked(r, 2)
			}
			hub.rooms[r.ID] = r
			hub.sessions[owner.ID] = owner
			startGame(owner)
			if !r.InGame || r.State == nil {
				t.Fatalf("%s: game did not start", rule)
			}
			steps := 0
			for r.InGame && steps < 5000 {
				if !botTick() {
					t.Fatalf("%s: bot loop stalled at phase=%s current=%d", rule, r.State.Phase, r.State.Current)
				}
				steps++
			}
			if r.InGame {
				t.Fatalf("%s: game did not finish after %d steps", rule, steps)
			}
			t.Logf("%s finished in %d bot actions", rule, steps)
		})
	}
}
