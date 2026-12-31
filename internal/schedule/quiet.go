// Package schedule implements the daily local-time merging pause.
package schedule

import "time"

// Quiet uses the caller's wall clock. Checking the hour also handles sleep,
// date rollover and clock changes without relying on a missed timer event.
func Quiet(now time.Time) bool { return !Overridden(now) && Current().Quiet(now) }

// Pause enforces quiet hours and remembers a pending restart. The caller
// decides whether the user still wants merging when the pause ends.
type Pause struct {
	Waiting bool
	retry   time.Time
}

func (p *Pause) Check(now time.Time, on, wanted bool, turn func(bool) bool) bool {
	if Quiet(now) {
		p.Waiting = wanted
		p.retry = time.Time{}
		if on {
			turn(false)
		}
		return true
	}
	if !wanted || on {
		p.Waiting = false
	}
	if !p.Waiting {
		return false
	}
	if p.retry.IsZero() || !now.Before(p.retry) || p.retry.Sub(now) > 15*time.Second {
		if turn(true) {
			p.Waiting = false
		} else {
			p.retry = now.Add(15 * time.Second)
		}
	}
	return true
}
