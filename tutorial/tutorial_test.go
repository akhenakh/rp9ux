package tutorial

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

// tap injects a press and release, then runs the frame that hit-tests them.
func tap(a *App, x, y int16) {
	a.Touch(x, y, true)
	a.Touch(x, y, false)
	a.Frame(1)
}

func TestEveryPageRenders(t *testing.T) {
	a, c := newApp()
	for p := Page(0); p < NumPages; p++ {
		a.Page = p
		c.ClearDirty()
		a.Frame(uint32(p) * 1000)
		if c.Dirty().Empty() {
			t.Errorf("page %d painted nothing", p)
		}
	}
}

func TestFooterNavigation(t *testing.T) {
	a, _ := newApp()
	tap(a, 290, 230) // Next
	if a.Page != PageChoices {
		t.Fatalf("page = %d, want choices", a.Page)
	}
	a.Frame(16)
	tap(a, 25, 230) // Prev
	if a.Page != PageButtons {
		t.Fatalf("page = %d, want buttons", a.Page)
	}
}

func TestThemeButton(t *testing.T) {
	a, _ := newApp()
	tap(a, 160, 230)
	if a.ThemeIdx != 1 {
		t.Fatalf("theme = %d, want dark", a.ThemeIdx)
	}
	tap(a, 160, 230)
	tap(a, 160, 230)
	if a.ThemeIdx != 0 {
		t.Fatalf("theme = %d, want light", a.ThemeIdx)
	}
}

func TestCheckboxToggles(t *testing.T) {
	a, _ := newApp()
	a.Page = PageChoices
	a.Frame(0)
	tap(a, 20, 47)
	if !a.CheckOff {
		t.Fatalf("check box did not toggle")
	}
}

func TestKeyboardTypes(t *testing.T) {
	a, _ := newApp()
	a.Page = PageKeyboard
	a.Frame(0)
	tap(a, 20, 94) // q
	if a.Text.Text != "glendaq" {
		t.Fatalf("text = %q, want glendaq", a.Text.Text)
	}
	tap(a, 280, 138) // del
	if a.Text.Text != "glenda" {
		t.Fatalf("text = %q after del", a.Text.Text)
	}
}

func TestMessageBox(t *testing.T) {
	a, _ := newApp()
	a.Page = PageDialogs
	a.Frame(0)
	tap(a, 60, 74) // Message box
	if !a.Centered {
		t.Fatalf("message box did not open")
	}
	a.Frame(16)
	tap(a, 267, 141) // OK
	if a.Centered {
		t.Fatalf("message box did not close")
	}
}

func TestFullscreenModal(t *testing.T) {
	a, _ := newApp()
	a.Page = PageDialogs
	a.Frame(0)
	tap(a, 60, 95) // Fullscreen modal
	if !a.Fullscreen {
		t.Fatalf("fullscreen modal did not open")
	}
	a.Frame(16)
	tap(a, 288, 215) // OK
	if a.Fullscreen {
		t.Fatalf("fullscreen modal did not close")
	}
}

type countingSink struct {
	bytes int
	calls int
}

func (s *countingSink) DrawRGBBitmap8(x, y int16, data []uint8, w, h int16) error {
	s.bytes += len(data)
	s.calls++
	return nil
}

// TestTapFlushIsSmall checks the redraw optimisation end to end: a check box
// tap damages its own rectangle, and flushing that repaint sends a few
// hundred bytes, not a full screen (320*240*2 = 153,600).
func TestTapFlushIsSmall(t *testing.T) {
	a, c := newApp()
	a.Page = PageChoices
	a.Frame(0)

	tap(a, 20, 47) // the "Off" check box
	if !a.CheckOff {
		t.Fatalf("check box did not toggle")
	}
	d, ok := c.TakeDamage()
	if !ok {
		t.Fatalf("tap recorded no damage")
	}
	if d.W > 120 || d.H > 40 {
		t.Fatalf("damage = %+v, want the check box", d)
	}

	c.ClearDirty()
	c.SetRepaint(d)
	a.Frame(2000)
	c.ClearRepaint()
	c.TakeDamage()

	var sink countingSink
	if err := c.Flush(&sink); err != nil {
		t.Fatal(err)
	}
	if sink.bytes > 4000 {
		t.Fatalf("flush = %d bytes, want a small repaint", sink.bytes)
	}
}

func TestListSelection(t *testing.T) {
	a, _ := newApp()
	a.Page = PageLists
	a.Frame(0)
	tap(a, 40, 59+16*2+8)
	if a.ListSel != 2 {
		t.Fatalf("list selection = %d, want 2", a.ListSel)
	}
}

// step mimics the firmware loop: clip the frame to the widget under the
// finger, draw, then repaint any damage.
func step(a *App, c *rp9ux.Canvas, x, y int16, down bool, now uint32) {
	a.Touch(x, y, down)
	hit, clipped := c.HitAt(a.Ptr.X, a.Ptr.Y)
	if clipped {
		c.SetRepaint(hit)
	}
	a.Frame(now)
	if clipped {
		c.ClearRepaint()
	}
	d, damaged := c.TakeDamage()
	tapped := a.Ptr.TapConsumed()
	if tapped {
		a.Ptr.ClearTapConsumed()
	}
	if damaged || tapped {
		if !damaged {
			c.DamageFull()
			d, _ = c.TakeDamage()
		}
		full := d.W >= c.W && d.H >= c.H
		c.ClearDirty()
		if !full {
			c.SetRepaint(d)
		}
		a.Frame(now + 1)
		if !full {
			c.ClearRepaint()
		}
		c.TakeDamage()
	}
}

// TestRadioGroupRedrawsBoth taps the unselected radio and checks both dots:
// the new one appears and the old one is repainted away.
func TestRadioGroupRedrawsBoth(t *testing.T) {
	a, c := newApp()
	a.Page = PageChoices
	a.Frame(0)
	if a.Radio != 1 {
		t.Fatalf("initial radio = %d, want 1", a.Radio)
	}

	step(a, c, 14, 78, true, 10)  // press Off
	step(a, c, 14, 78, false, 11) // release Off
	if a.Radio != 0 {
		t.Fatalf("radio = %d, want 0", a.Radio)
	}

	ink := c.Role(rp9ux.RoleText)
	if c.At(14, 78) != ink {
		t.Fatal("Off radio has no dot after selection")
	}
	if c.At(54, 78) == ink {
		t.Fatal("On radio still shows its dot")
	}
}

// TestScrollBarArrows taps the right arrow of the first scroll bar: the
// position steps by 1/8 and the bar repaints.
func TestScrollBarArrows(t *testing.T) {
	a, c := newApp()
	a.Page = PageScroll
	a.Frame(0)
	start := a.ScrollA
	if start != 0.3 {
		t.Fatalf("start = %v", start)
	}
	step(a, c, 288, 47, true, 10)  // right arrow of bar A
	step(a, c, 288, 47, false, 11) // release
	want := float32(0.425)
	if a.ScrollA != want {
		t.Fatalf("pos = %v, want %v", a.ScrollA, want)
	}
	// The still-inactive bar must not move.
	inactive := a.ScrollC
	step(a, c, 288, 83, true, 12)
	step(a, c, 288, 83, false, 13)
	if a.ScrollC != inactive {
		t.Fatalf("inactive bar moved to %v", a.ScrollC)
	}
}

// TestScrollBarTrackPages taps the track past the thumb: a page step.
func TestScrollBarTrackPages(t *testing.T) {
	a, c := newApp()
	a.Page = PageScroll
	a.Frame(0)
	// Bar A: thumb covers x 58..190 at pos 0.3; tap the track after it.
	step(a, c, 250, 47, true, 10)
	step(a, c, 250, 47, false, 11)
	if a.ScrollA != 0.55 {
		t.Fatalf("pos = %v, want 0.55", a.ScrollA)
	}
}

// TestScrollBarDrag moves a finger along the bar: the thumb follows.
func TestScrollBarDrag(t *testing.T) {
	a, _ := newApp()
	a.Page = PageScroll
	a.Frame(0)
	a.Touch(100, 47, true)
	a.Frame(10)
	a.Touch(200, 47, true)
	a.Frame(11)
	a.Touch(200, 47, false)
	a.Frame(12)
	if a.ScrollA < 0.8 || a.ScrollA > 0.95 {
		t.Fatalf("pos = %v, want about 0.87", a.ScrollA)
	}
}

// TestScrollBarArrowDragDoesNotJump presses an arrow, then drags off it. The
// press began in an arrow, so it must not grab the thumb and jump it.
func TestScrollBarArrowDragDoesNotJump(t *testing.T) {
	a, _ := newApp()
	a.Page = PageScroll
	a.Frame(0)
	start := a.ScrollA
	a.Touch(288, 47, true) // right arrow of bar A
	a.Frame(10)
	a.Touch(250, 47, true) // dragged onto the track
	a.Frame(11)
	a.Touch(250, 47, false)
	a.Frame(12)
	if a.ScrollA != start {
		t.Fatalf("pos = %v, want %v", a.ScrollA, start)
	}
}

// TestVerticalScrollArrow taps the bottom arrow of the vertical bar.
func TestVerticalScrollArrow(t *testing.T) {
	a, c := newApp()
	a.Page = PageScroll
	a.Frame(0)
	step(a, c, 306, 153, true, 10)
	step(a, c, 306, 153, false, 11)
	if a.ScrollV != 0.375 {
		t.Fatalf("vertical pos = %v, want 0.375", a.ScrollV)
	}
}
