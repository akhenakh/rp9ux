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
