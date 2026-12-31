package schedule

import (
	"testing"
	"time"
)

func at(day, h, m, s int) time.Time {
	return time.Date(2026, 12, day, h, m, s, 0, time.FixedZone("PKT", 5*3600))
}
func TestWindow(t *testing.T) {
	for _, v := range []struct {
		h, m, s int
		q       bool
	}{{17, 59, 59, false}, {18, 0, 0, true}, {23, 59, 59, true}, {0, 0, 0, true}, {0, 59, 59, true}, {1, 0, 0, false}} {
		if Quiet(at(11, v.h, v.m, v.s)) != v.q {
			t.Fatal(v)
		}
	}
}
func TestDailyTransitions(t *testing.T) {
	var p Pause
	on := true
	var calls []bool
	turn := func(v bool) bool { calls = append(calls, v); on = v; return true }
	for _, now := range []time.Time{at(11, 17, 59, 59), at(11, 18, 0, 0), at(12, 0, 59, 59), at(12, 1, 0, 0), at(12, 1, 0, 1)} {
		p.Check(now, on, true, turn)
	}
	if len(calls) != 2 || calls[0] || !calls[1] || !on {
		t.Fatal(calls)
	}
}
func TestLaunchInPauseWakeRetryAndManualOff(t *testing.T) {
	var p Pause
	attempts := 0
	turn := func(on bool) bool {
		if !on {
			t.Fatal("already off")
		}
		attempts++
		return attempts == 2
	}
	p.Check(at(11, 21, 10, 0), false, true, turn)
	p.Check(at(12, 7, 0, 0), false, true, turn)
	p.Check(at(12, 7, 0, 1), false, true, turn)
	p.Check(at(12, 7, 0, 15), false, true, turn)
	if attempts != 2 || p.Waiting {
		t.Fatal(attempts, p)
	}
	p.Check(at(12, 22, 0, 0), false, true, turn)
	p.Check(at(12, 22, 1, 0), false, false, turn)
	p.Check(at(13, 1, 0, 0), false, false, turn)
	if attempts != 2 {
		t.Fatal("manual off overridden")
	}
}
