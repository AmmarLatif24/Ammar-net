package schedule

import (
	"encoding/json"
	"testing"
	"time"
)

func TestWeeklyAndOverride(t *testing.T) {
	defer Activate(Default())
	w := Default()
	for i := range w.Days {
		w.Days[i].Enabled = false
	}
	w.Days[6] = Day{true, 18*60 + 15, 65}
	w.Days[1] = Day{true, 600, 620}
	data, _ := json.Marshal(w)
	var loaded Week
	if json.Unmarshal(data, &loaded) != nil || !loaded.Valid() || loaded != w {
		t.Fatal("persistence")
	}
	Activate(loaded)
	sat := time.Date(2026, 12, 19, 0, 0, 0, 0, time.FixedZone("PKT", 18000))
	for _, x := range []struct {
		minute int
		want   bool
	}{{1094, false}, {1095, true}, {1440, true}, {1504, true}, {1505, false}, {1800, false}, {3480, true}, {3500, false}} {
		if Quiet(sat.Add(time.Duration(x.minute)*time.Minute)) != x.want {
			t.Fatalf("minute %d", x.minute)
		}
	}
	now := sat.Add(19 * time.Hour)
	if Reason(now) != "Scheduled pause until Sun 1:05 AM" {
		t.Fatal(Reason(now))
	}
	OverrideUntil(now.Add(time.Hour))
	if Quiet(now) || !Quiet(now.Add(time.Hour)) {
		t.Fatal("override expiry")
	}
	OverrideUntil(time.Time{})
	if !Quiet(now) {
		t.Fatal("cancel")
	}
	w.Enabled = false
	Activate(w)
	if Quiet(now) {
		t.Fatal("disabled")
	}
}
func TestScheduleClock(t *testing.T) {
	for i := 0; i < 1440; i++ {
		m, e := Parse(Clock(i))
		if m != i || e != nil {
			t.Fatal(i)
		}
	}
	for _, s := range []string{"24:00", "9:00", "18:60", "", "-1:10", "00:00:00"} {
		if _, e := Parse(s); e == nil {
			t.Fatal(s)
		}
	}
	w := Default()
	w.Days[1].Start = w.Days[1].Stop
	if w.Valid() {
		t.Fatal("equal times")
	}
}
