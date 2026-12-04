package rp9ux

import "testing"

type presentSink struct {
	bytes int
	calls int
}

func (s *presentSink) DrawRGBBitmap8(x, y int16, data []uint8, w, h int16) error {
	s.bytes += len(data)
	s.calls++
	return nil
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
