package rp9ux

import "testing"

func TestKeyboardInputIsReusable(t *testing.T) {
	c := New(320, 240)
	var p Pointer
	body := R(0, 20, 320, 220)
	var text TextEdit
	var kb Keyboard

	area := R(body.X, body.Y+c.M.FieldH+c.M.ControlGap,
		body.W, c.KeyboardHeight(KeyboardText))
	frame := func() bool {
		l := c.Flow(body, &p)
		return l.KeyboardInput(&text, &kb)
	}
	frame()

	keyH := 20 * c.Scale
	gap := 2 * c.Scale
	avail := area.W - gap*9 // ten keys in the first row
	w := int16(int(avail) * 10 / 100)
	x := area.X + w/2
	y := area.Y + keyH + gap + keyH/2 // the first letter row
	p.Update(x, y, true)
	frame()
	p.Update(x, y, false)
	if !frame() {
		t.Fatal("KeyboardInput did not report the change")
	}
	if text.Text != "q" {
		t.Fatalf("text = %q, want q", text.Text)
	}
}

func TestSwipeInputIsReusable(t *testing.T) {
	c := New(320, 240)
	var p Pointer
	body := R(0, 20, 320, 220)
	var text TextEdit
	var kb SwipeKeyboard

	area := R(body.X, body.Y+c.M.FieldH+c.M.ControlGap,
		body.W, c.SwipeKeyboardHeight(SwipeText))
	frame := func(now uint32) bool {
		l := c.Flow(body, &p)
		return l.SwipeInput(&text, &kb, now)
	}
	frame(0)

	kr := c.SwipeKeyRect(area, 0)
	x, y := kr.X+kr.W/2, kr.Y+kr.H/2
	p.Update(x, y, true)
	frame(10)
	p.Update(x, y, false)
	if !frame(11) {
		t.Fatal("SwipeInput did not report the change")
	}
	if text.Text != "q" {
		t.Fatalf("text = %q, want q", text.Text)
	}
}
