package engine

import (
	"sort"
	"sync/atomic"

	"Ammar-net/internal/owner"
)

type usage struct {
	down, up    atomic.Int64
	connections int64
}
type RouteStats struct {
	App                   string
	Adapter               string
	Wired                 bool
	Connections, Down, Up int64
}

// Track successful dials separately from scheduling attempts. Only aggregate
// counts are kept. No destination, URL or payload is recorded.
func (s *Scheduler) recordRoute(sl *Slot, app owner.App) *usage {
	s.mu.Lock()
	defer s.mu.Unlock()
	if sl.routes == nil {
		sl.routes = make(map[owner.App]*usage)
	}
	if sl.routes[app] == nil && len(sl.routes) >= 256 {
		app.Name = "other"
	}
	if sl.routes[app] == nil {
		sl.routes[app] = &usage{}
	}
	u := sl.routes[app]
	u.connections++
	return u
}
func (s *Scheduler) Routes() []RouteStats {
	s.mu.Lock()
	defer s.mu.Unlock()
	var result []RouteStats
	for _, sl := range s.slots {
		for app, u := range sl.routes {
			result = append(result, RouteStats{App: app.Name, Adapter: sl.Name, Wired: app.Wired, Connections: u.connections, Down: u.down.Load(), Up: u.up.Load()})
		}
	}
	sort.Slice(result, func(i, j int) bool {
		if result[i].App == result[j].App {
			return result[i].Adapter < result[j].Adapter
		}
		return result[i].App < result[j].App
	})
	return result
}
