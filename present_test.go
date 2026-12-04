package rp9ux

import "testing"

type presentSink struct {
	bytes  int
	calls  int
	x0, y0 int16
	x1, y1 int16
}

func (s *presentSink) DrawRGBBitmap8(x, y int16, data []uint8, w, h int16) error {
	if s.calls == 0 {
		s.x0, s.y0, s.x1, s.y1 = x, y, x+w, y+h
	} else {
		if x < s.x0 {
			s.x0 = x
		}
		if y < s.y0 {
			s.y0 = y
		}
		if x+w > s.x1 {
			s.x1 = x + w
		}
		if y+h > s.y1 {
			s.y1 = y + h
		}
	}
	s.bytes += len(data)
	s.calls++
	return nil
}

func (s *presentSink) covers(r Rect) bool {
	return s.calls > 0 && s.x0 <= r.X && s.y0 <= r.Y && s.x1 >= r.Right() && s.y1 >= r.Bottom()
}

type presentApp struct {
	c      *Canvas
	frames int
	damage bool
}

func (a *presentApp) Frame(now uint32) {
	a.frames++
	a.c.FillRect(10, 10, 20, 20, Paper)
	if a.damage && a.frames == 1 {
		a.c.Damage(R(10, 10, 20, 20))
	}
}

func TestPresentFlushesOneFrame(t *testing.T) {
	c := New(320, 240)
	c.TakeDamage() // clear the theme's initial full damage
	c.ClearDirty() // and the initial full dirty rectangle
	a := &presentApp{c: c}
	var p Pointer
	var s presentSink
	if err := c.Present(a, &p, 0, &s); err != nil {
		t.Fatal(err)
	}
	if a.frames != 1 {
		t.Fatalf("frames = %d, want 1", a.frames)
	}
	if s.bytes != 20*20*2 {
		t.Fatalf("flush = %d bytes, want one 20x20 rectangle", s.bytes)
	}
}

type tickingApp struct {
	c     *Canvas
	frame int
}

func (a *tickingApp) Frame(now uint32) {
	a.frame++
	a.c.Hit(R(0, 0, 10, 10))
	a.c.Set(50, 50, Color(a.frame%16))
}

// TestPresentDoesNotClipIdleFrames checks the release bug: Pointer retains
// JustReleased until the next Update, but the frame after the release is idle
// and must paint the whole screen again.
func TestPresentDoesNotClipIdleFrames(t *testing.T) {
	c := New(100, 100)
	c.TakeDamage()
	c.ClearDirty()
	a := &tickingApp{c: c}
	var p Pointer
	var s presentSink

	if err := c.Present(a, nil, 0, &s); err != nil {
		t.Fatal(err)
	}
	p.Update(5, 5, true)
	if err := c.Present(a, &p, 1, &s); err != nil {
		t.Fatal(err)
	}
	p.Update(5, 5, false)
	if err := c.Present(a, &p, 2, &s); err != nil {
		t.Fatal(err)
	}
	afterRelease := c.At(50, 50)

	// No new touch sample: JustReleased is still true. The pixel outside the
	// hit rectangle must still update on this idle frame.
	if err := c.Present(a, &p, 3, &s); err != nil {
		t.Fatal(err)
	}
	if got := c.At(50, 50); got == afterRelease {
		t.Fatalf("idle frame did not repaint the screen (pixel stayed %d)", got)
	}
}

func TestPresentDrawsDamageAgain(t *testing.T) {
	c := New(320, 240)
	c.TakeDamage()
	a := &presentApp{c: c, damage: true}
	var p Pointer
	var s presentSink
	if err := c.Present(a, &p, 0, &s); err != nil {
		t.Fatal(err)
	}
	if a.frames != 2 {
		t.Fatalf("frames = %d, want the damage pass", a.frames)
	}
}

// pressApp paints a widget pressed while the finger is down and, on release,
// damages a second widget elsewhere.
type pressApp struct {
	c      *Canvas
	p      *Pointer
	a, b   Rect
	tapped bool
}

func (a *pressApp) Frame(now uint32) {
	col := Paper
	if a.p.DownIn(a.a) {
		col = Ink
	}
	a.c.FillRect(a.a.X, a.a.Y, a.a.W, a.a.H, col)
	a.c.Hit(a.a)
	a.c.Hit(a.b)
	if a.p.Tapped(a.a) {
		a.tapped = true
		a.c.Damage(a.b)
	}
}

func TestPresentFlushesPressAndDamage(t *testing.T) {
	c := New(100, 100)
	c.TakeDamage()
	c.ClearDirty()
	var p Pointer
	a := &pressApp{c: c, p: &p, a: R(10, 10, 20, 20), b: R(60, 60, 10, 10)}
	var s presentSink
	p.Update(15, 15, true)
	if err := c.Present(a, &p, 0, &s); err != nil {
		t.Fatal(err)
	}
	s = presentSink{}
	p.Update(15, 15, false)
	if err := c.Present(a, &p, 1, &s); err != nil {
		t.Fatal(err)
	}
	if !a.tapped {
		t.Fatal("app did not receive the tap")
	}
	if !s.covers(a.a) {
		t.Fatalf("release flush %d,%d..%d,%d does not cover the cleared widget %+v",
			s.x0, s.y0, s.x1, s.y1, a.a)
	}
}

func TestPresentClearsWidgetLeftByDrag(t *testing.T) {
	c := New(100, 100)
	c.TakeDamage()
	c.ClearDirty()
	var p Pointer
	a := &pressApp{c: c, p: &p, a: R(10, 10, 20, 20), b: R(60, 60, 10, 10)}
	var s presentSink
	p.Update(15, 15, true)
	if err := c.Present(a, &p, 0, &s); err != nil {
		t.Fatal(err)
	}
	// Slide onto the other widget and release there.
	p.Update(65, 65, true)
	if err := c.Present(a, &p, 1, &s); err != nil {
		t.Fatal(err)
	}
	s = presentSink{}
	p.Update(65, 65, false)
	if err := c.Present(a, &p, 2, &s); err != nil {
		t.Fatal(err)
	}
	if !s.covers(a.a) {
		t.Fatalf("release flush %d,%d..%d,%d does not cover the widget the press began in %+v",
			s.x0, s.y0, s.x1, s.y1, a.a)
	}
}
