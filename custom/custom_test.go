package custom

import (
	"testing"

	"github.com/akhenakh/rp9ux"
)

func newApp() (*App, *rp9ux.Canvas) {
	c := rp9ux.New(320, 240)
	a := New(c)
	a.Frame(0)
	return a, c
}

// Press and release at a point, drawing a frame for each sample like the
// firmware does, then draw the frame that shows what the touch changed.
func tap(a *App, x, y int16) {
	a.Touch(x, y, true)
	a.Frame(10)
	a.Touch(x, y, false)
	a.Frame(11)
}

func TestFramePaints(t *testing.T) {
	a, c := newApp()
	c.ClearDirty()
	a.Frame(1000)
	if c.Dirty().Empty() {
		t.Fatal("frame painted nothing")
	}
	if a.Volume != 0.35 || a.Tone != 0.7 {
		t.Fatalf("state = %v, %v; want the initial dial values", a.Volume, a.Tone)
	}
}

// The first dial is reserved at (8,68); its centre is (68,128) and a point on
// the upper-left ring is (27,87), step 16 of the 48 step sweep.
func TestDialDragSetsValue(t *testing.T) {
	a, c := newApp()
	a.Touch(27, 87, true)
	a.Frame(10)
	a.Touch(27, 87, false)
	a.Frame(11)

	want := float32(16) / dialSteps
	if a.Volume != want {
		t.Fatalf("volume = %v, want %v", a.Volume, want)
	}
	if a.Tone != 0.7 {
		t.Fatalf("tone moved to %v", a.Tone)
	}
	d, ok := c.TakeDamage()
	if !ok || d != rp9ux.R(8, 68, 120, 128) {
		t.Fatalf("damage = %+v, want the volume dial only", d)
	}
}

func TestDialIgnoresHub(t *testing.T) {
	a, _ := newApp()
	a.Touch(68, 128, true) // the hub is inside the hit box
	a.Frame(10)
	if a.Volume != 0.35 {
		t.Fatalf("hub tap moved volume to %v", a.Volume)
	}
}

func TestResetRestoresBothDials(t *testing.T) {
	a, _ := newApp()
	a.Volume, a.Tone = 0.9, 0.1
	tap(a, 33, 223) // Reset
	if a.Volume != 0.35 || a.Tone != 0.7 {
		t.Fatalf("reset left %v, %v", a.Volume, a.Tone)
	}
}

func TestThemeButton(t *testing.T) {
	a, _ := newApp()
	tap(a, 90, 223) // Theme
	a.Frame(12)     // a tap changes state after the frame that drew it
	if a.ThemeIdx != 1 || a.C.Theme().Name != "dark" {
		t.Fatalf("theme = %q, want dark", a.C.Theme().Name)
	}
}
