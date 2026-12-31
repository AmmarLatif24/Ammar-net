package schedule

import (
	"fmt"
	"sync/atomic"
	"time"
)

type Day struct {
	Enabled     bool
	Stop, Start int
}
type Week struct {
	Enabled bool
	Days    [7]Day
}

func Default() Week {
	w := Week{Enabled: true}
	for i := range w.Days {
		w.Days[i] = Day{true, 1080, 60}
	}
	return w
}
func (w Week) Valid() bool {
	for _, d := range w.Days {
		if d.Start < 0 || d.Stop < 0 || d.Start >= 1440 || d.Stop >= 1440 || d.Start == d.Stop {
			return false
		}
	}
	return true
}
func Clock(m int) string { return fmt.Sprintf("%02d:%02d", m/60, m%60) }
func Parse(s string) (int, error) {
	t, e := time.Parse("15:04", s)
	if e != nil || len(s) != 5 {
		return 0, fmt.Errorf("Use 24-hour HH:MM times, for example 18:00.")
	}
	return t.Hour()*60 + t.Minute(), nil
}

// Each row owns the interval beginning on that day. A crossing interval
// continues into the following day even when that day's row is disabled.
func (w Week) Quiet(t time.Time) bool {
	if !w.Enabled {
		return false
	}
	i := int(t.Weekday())
	a, b := w.Days[i], w.Days[(i+6)%7]
	m := t.Hour()*60 + t.Minute()
	return (a.Enabled && m >= a.Stop && (a.Start < a.Stop || m < a.Start)) || (b.Enabled && b.Start < b.Stop && m < b.Start)
}

var saved atomic.Pointer[Week]
var override atomic.Int64

func Activate(w Week) { saved.Store(&w); override.Store(0) }
func Current() Week {
	if w := saved.Load(); w != nil {
		return *w
	}
	return Default()
}
func OverrideUntil(t time.Time) {
	if t.IsZero() {
		override.Store(0)
	} else {
		override.Store(t.Unix())
	}
}
func Overridden(t time.Time) bool { return override.Load() > t.Unix() }
func Reason(now time.Time) string {
	w := Current()
	if !Quiet(now) {
		return ""
	}
	t := now.Truncate(time.Minute)
	for i := 0; i <= 8*1440; i++ {
		t = t.Add(time.Minute)
		if !w.Quiet(t) {
			return "Scheduled pause until " + t.Format("Mon 3:04 PM")
		}
	}
	return "Scheduled pause"
}
