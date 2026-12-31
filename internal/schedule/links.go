package schedule

import (
	"Ammar-net/internal/engine"
	"time"
)

// Links controls Windows capture. Without working Ethernet the browser
// policy has no eligible path. Leave routing entirely to Windows then.
type Links struct {
	readySince, retry time.Time
	Status            string
}

func (g *Links) Check(now time.Time, on, wanted bool, slots []engine.SlotStats, turn func(bool) bool) {
	count, wired := 0, false
	for _, s := range slots {
		if s.Present && s.State == "up" {
			count++
			wired = wired || s.Wired
		}
	}
	g.Status = ""
	switch {
	case !wanted:
		g.Status = "Paused"
	case Quiet(now):
		g.Status = Reason(now)
	case count < 2:
		g.Status = "Windows routing • Waiting for two links"
	case !wired:
		g.Status = "Windows routing • Waiting for Ethernet"
	}
	if g.Status != "" {
		g.readySince, g.retry = time.Time{}, time.Time{}
		if on {
			turn(false)
		}
		return
	}
	if on {
		return
	}
	g.Status = "Checking connections"
	if g.readySince.IsZero() || now.Before(g.readySince) {
		g.readySince = now
	}
	if now.Sub(g.readySince) < 3*time.Second {
		return
	}
	if now.Before(g.retry) && g.retry.Sub(now) <= 15*time.Second {
		return
	}
	if turn(true) {
		g.retry = time.Time{}
		g.Status = ""
	} else {
		g.retry = now.Add(15 * time.Second)
	}
}
