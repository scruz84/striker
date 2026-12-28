package common

import (
	"testing"
	"time"
)

// The state in memory counts down by itself and, if reads stop working, does not keep the players
// out after the time is up - unless a task was already keeping it open.
func TestMaintenanceWatcher_State(t *testing.T) {
	var none *MaintenanceWatcher
	if none.State().Active || none.Started() != nil {
		t.Error("a nil watcher reports maintenance")
	}
	w := NewMaintenanceWatcher()
	started := w.Started()
	w.set(MaintenanceState{Active: true, SecondsLeft: 100})
	select {
	case <-started:
	default:
		t.Error("Started() is not closed once maintenance starts")
	}
	for _, tc := range []struct {
		age     time.Duration
		overdue bool
		active  bool
		left    int
	}{
		{0, false, true, 100},
		{40 * time.Second, false, true, 60},
		{101 * time.Second, false, true, 0},
		{110 * time.Second, false, false, 0},
		{time.Hour, true, true, 0},
	} {
		state := MaintenanceState{Active: true, SecondsLeft: 100, Overdue: tc.overdue}
		if tc.overdue {
			state.SecondsLeft = 0
		}
		w.set(state)
		w.readAt = time.Now().Add(-tc.age)
		if got := w.State(); got.Active != tc.active || got.SecondsLeft != tc.left {
			t.Errorf("read %s ago (overdue %v): %+v, want active %v with %d left", tc.age, tc.overdue, got, tc.active, tc.left)
		}
	}
	w.set(MaintenanceState{})
	select {
	case <-w.Started():
		t.Error("Started() is still closed after maintenance")
	default:
	}
}

func TestRecoverableLargeBytes(t *testing.T) {
	// 3882 chunks fit in 971 pages, what compacting a season's instants gave.
	for _, tc := range []struct {
		pages  int64
		chunks float64
		want   int64
	}{{4688, 3882, 3717}, {971, 3882, 0}, {900, 3882, 0}, {4688, -1, 0}, {0, 0, 0}, {10, 0, 10}} {
		if got := recoverableLargeBytes(tc.pages*pageBytes, tc.chunks); got != tc.want*pageBytes {
			t.Errorf("%d pages with %g chunks: %d bytes recoverable, want %d pages", tc.pages, tc.chunks, got, tc.want)
		}
	}
}

func TestRecoverableBytes(t *testing.T) {
	const mb = 1 << 20
	for name, tc := range map[string]struct {
		heap     int64
		rows     float64
		width    float64
		min, max int64
	}{
		"never analyzed": {100 * mb, -1, 0, 0, 0},
		"no statistics":  {100 * mb, 5000, 0, 0, 0},
		"all rows gone":  {100 * mb, 0, 0, 100 * mb, 100 * mb},
		"full":           {100 * mb, 100_000, 1014, 0, mb},
		"half the rows":  {100 * mb, 50_000, 1014, 49 * mb, 51 * mb},
		"more than fits": {mb, 100_000, 1014, 0, 0},
	} {
		if got := recoverableBytes(tc.heap, tc.rows, tc.width); got < tc.min || got > tc.max {
			t.Errorf("%s: %d, want between %d and %d", name, got, tc.min, tc.max)
		}
	}
}

func TestCompactPercent(t *testing.T) {
	for _, c := range []struct {
		done, current, total int64
		share                float64
		want                 int
	}{{0, 0, 0, 0, 0}, {0, 80, 100, 0, 0}, {0, 80, 100, 0.5, 40}, {80, 20, 100, 0.9, 98}, {100, 0, 100, 0, 100}} {
		if got := compactPercent(c.done, c.current, c.total, c.share); got != c.want {
			t.Errorf("compactPercent(%d, %d, %d, %v) = %d, want %d", c.done, c.current, c.total, c.share, got, c.want)
		}
	}
}
