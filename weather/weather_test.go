package weather

import (
	"testing"

	"github.com/akhenakh/rp9ux"
)

func tap(a *App, x, y int16) {
	a.Touch(x, y, true)
	a.Frame(10)
	a.Touch(x, y, false)
	a.Frame(11)
}

func TestRefreshKeepsTheUIResponsive(t *testing.T) {
	c := rp9ux.New(320, 240)
	a := New(c, NewService())
	a.Frame(0)

	// The button row is at y=164 on the 320x240 layout.
	tap(a, 33, 171) // Refresh
	if !a.Svc.Snapshot().Busy {
		t.Fatal("Refresh did not mark the weather busy")
	}
	if a.Taps != 1 {
		t.Fatalf("taps = %d, want 1", a.Taps)
	}

	// The worker has not run (no Start), so the request is still in flight;
	// the theme button must still respond.
	tap(a, 90, 171) // Theme
	if a.ThemeIdx != 1 {
		t.Fatalf("theme = %d, want dark", a.ThemeIdx)
	}
	if a.Taps != 2 {
		t.Fatalf("taps = %d, want 2", a.Taps)
	}
}

func TestInitialSnapshotIsComplete(t *testing.T) {
	s := NewService().Snapshot()
	if s.Weekday == "" || s.Month == "" || s.Summary == "" {
		t.Fatalf("initial snapshot is missing text: %+v", s)
	}
	if s.WeatherAt != s.NowUnix || s.NTPSynced != true || s.Busy {
		t.Fatalf("unexpected initial state: %+v", s)
	}
}
