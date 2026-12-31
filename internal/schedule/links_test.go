package schedule

import (
	"Ammar-net/internal/engine"
	"testing"
	"time"
)

func TestSingleLinkAtOneAndReconnect(t *testing.T) {
	lan := engine.SlotStats{Present: true, State: "up", Wired: true}
	wifi := engine.SlotStats{Present: true, State: "up"}
	both := []engine.SlotStats{wifi, lan}
	for name, single := range map[string][]engine.SlotStats{
		"wifi": {wifi}, "ethernet": {lan}, "offline": nil, "no Ethernet": {wifi, wifi},
		"unreachable Ethernet": {wifi, {Present: true, Wired: true, State: "down", State6: "up"}},
		"disconnected WiFi":    {lan, {State: "up"}},
	} {
		t.Run(name, func(t *testing.T) {
			var g Links
			now := time.Date(2026, 12, 17, 1, 0, 0, 0, time.Local)
			on := false
			starts := 0
			turn := func(want bool) bool {
				on = want
				if want {
					starts++
				}
				return true
			}
			step := func(sec int, slots []engine.SlotStats, wanted, expect bool) {
				t.Helper()
				g.Check(now.Add(time.Duration(sec)*time.Second), on, wanted, slots, turn)
				if on != expect {
					t.Fatalf("at %d got on=%t, status %s", sec, on, g.Status)
				}
			}
			step(-1, both, true, false)
			step(0, single, true, false)
			step(60, single, true, false)
			step(61, both, true, false)
			step(63, both, true, false)
			step(64, both, true, true)
			step(65, single, true, false)
			step(66, both, true, false)
			step(67, single, true, false)
			step(69, both, true, false)
			step(72, both, true, true)
			step(73, both, false, false)
			step(90, both, false, false)
			if starts != 2 {
				t.Fatal(starts)
			}
			step(94, both, true, false)
			step(97, both, true, true)
			step(17*3600, both, true, false)
		})
	}
}
