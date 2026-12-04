package rp9ux

import "testing"

func swipeArea(c *Canvas) Rect { return R(0, 0, c.W, c.H) }

func tapSwipe(c *Canvas, k *SwipeKeyboard, p *Pointer, x, y int16) KeyEvent {
	p.Update(x, y, true)
	ev := c.SwipeKeyboard(swipeArea(c), p, k, 10)
	p.Update(x, y, false)
	if ev.Kind != KeyNone {
		return ev
	}
	return c.SwipeKeyboard(swipeArea(c), p, k, 11)
}

func swipeKeyPoint(c *Canvas, k *SwipeKeyboard, i int) (int16, int16) {
	r := c.SwipeKeyRect(swipeArea(c), i)
	return r.X + r.W/2, r.Y + r.H/2
}

func swipeFuncPoint(c *Canvas, k *SwipeKeyboard, i int) (int16, int16) {
	a := c.SwipeKeyArea(swipeArea(c))
	gap := 2 * c.Scale
	w := (a.W - 3*gap) / 4
	return a.X + int16(i)*(w+gap) + w/2, a.Bottom() + gap + c.M.ButtonH/2
}

func TestSwipeTextLowercaseAndShift(t *testing.T) {
	c := New(320, 240)
	var k SwipeKeyboard
	var p Pointer
	c.SwipeKeyboard(swipeArea(c), &p, &k, 0)

	x, y := swipeKeyPoint(c, &k, 0)
	if ev := tapSwipe(c, &k, &p, x, y); ev != (KeyEvent{Kind: KeyRune, R: 'q'}) {
		t.Fatalf("tap = %+v, want q", ev)
	}
	sx, sy := swipeFuncPoint(c, &k, 0)
	tapSwipe(c, &k, &p, sx, sy)
	if !k.Shift {
		t.Fatal("shift did not latch")
	}
	if ev := tapSwipe(c, &k, &p, x, y); ev != (KeyEvent{Kind: KeyRune, R: 'Q'}) {
		t.Fatalf("shifted tap = %+v, want Q", ev)
	}
	if k.Shift {
		t.Fatal("shift was not consumed")
	}
}

// TestSwipeShiftConsumptionDamagesKeyboard checks that the one-shot shift
// clears the case of every key, not only the tapped one.
func TestSwipeShiftConsumptionDamagesKeyboard(t *testing.T) {
	c := New(320, 240)
	var k SwipeKeyboard
	var p Pointer
	k.Shift = true
	area := swipeArea(c)
	c.SwipeKeyboard(area, &p, &k, 0)
	c.TakeDamage()

	x, y := swipeKeyPoint(c, &k, 0)
	p.Update(x, y, true)
	c.SwipeKeyboard(area, &p, &k, 10)
	c.TakeDamage()
	p.Update(x, y, false)
	if ev := c.SwipeKeyboard(area, &p, &k, 11); ev != (KeyEvent{Kind: KeyRune, R: 'Q'}) {
		t.Fatalf("shifted tap = %+v, want Q", ev)
	}
	if k.Shift {
		t.Fatal("shift was not consumed")
	}
	if d, ok := c.TakeDamage(); !ok || d != area {
		t.Fatalf("damage = %+v (ok=%v), want the whole keyboard %+v", d, ok, area)
	}
}

func TestSwipeNumericDirections(t *testing.T) {
	c := New(320, 240)
	var k SwipeKeyboard
	var p Pointer
	k.Mode = SwipeNumeric
	c.SwipeKeyboard(swipeArea(c), &p, &k, 0)

	x, y := swipeKeyPoint(c, &k, 0)
	if ev := tapSwipe(c, &k, &p, x, y); ev != (KeyEvent{Kind: KeyRune, R: '1'}) {
		t.Fatalf("tap = %+v, want 1", ev)
	}

	// Hold past the delay, lean right, then release: the right glyph of the
	// first key is '+'.
	p.Update(x, y, true)
	c.SwipeKeyboard(swipeArea(c), &p, &k, 1000)
	c.SwipeKeyboard(swipeArea(c), &p, &k, 1250)
	p.Update(x+20, y, true)
	c.SwipeKeyboard(swipeArea(c), &p, &k, 1260)
	p.Update(x+20, y, false)
	if ev := c.SwipeKeyboard(swipeArea(c), &p, &k, 1270); ev != (KeyEvent{Kind: KeyRune, R: '+'}) {
		t.Fatalf("right swipe = %+v, want +", ev)
	}

	// The function row adds 0 and a decimal point.
	zx, zy := swipeFuncPoint(c, &k, 0)
	if ev := tapSwipe(c, &k, &p, zx, zy); ev != (KeyEvent{Kind: KeyRune, R: '0'}) {
		t.Fatalf("zero key = %+v, want 0", ev)
	}
	dx, dy := swipeFuncPoint(c, &k, 1)
	if ev := tapSwipe(c, &k, &p, dx, dy); ev != (KeyEvent{Kind: KeyRune, R: '.'}) {
		t.Fatalf("point key = %+v, want .", ev)
	}
}

func holdUp(c *Canvas, k *SwipeKeyboard, p *Pointer, x, y int16, now uint32) KeyEvent {
	p.Update(x, y, true)
	c.SwipeKeyboard(swipeArea(c), p, k, now)
	c.SwipeKeyboard(swipeArea(c), p, k, now+250)
	p.Update(x, y-20, true)
	c.SwipeKeyboard(swipeArea(c), p, k, now+260)
	p.Update(x, y-20, false)
	return c.SwipeKeyboard(swipeArea(c), p, k, now+270)
}

func TestSwipeFirstKeySwitchesModes(t *testing.T) {
	c := New(320, 240)
	var k SwipeKeyboard
	var p Pointer
	c.SwipeKeyboard(swipeArea(c), &p, &k, 0)

	x, y := swipeKeyPoint(c, &k, 0)
	if ev := holdUp(c, &k, &p, x, y, 1000); ev != (KeyEvent{}) {
		t.Fatalf("mode switch returned %+v, want no key", ev)
	}
	if k.Mode != SwipeNumeric {
		t.Fatalf("mode = %d, want numeric", k.Mode)
	}
	if ev := tapSwipe(c, &k, &p, x, y); ev != (KeyEvent{Kind: KeyRune, R: '1'}) {
		t.Fatalf("numeric tap = %+v, want 1", ev)
	}

	if ev := holdUp(c, &k, &p, x, y, 2000); ev != (KeyEvent{}) {
		t.Fatalf("switch back returned %+v, want no key", ev)
	}
	if k.Mode != SwipeText {
		t.Fatalf("mode = %d, want text", k.Mode)
	}
	// The key point is unchanged by the mode; the first text key is Q.
	if ev := tapSwipe(c, &k, &p, x, y); ev != (KeyEvent{Kind: KeyRune, R: 'q'}) {
		t.Fatalf("text tap = %+v, want q", ev)
	}
}

func TestSwipeHeldKeyIsClearedOnRelease(t *testing.T) {
	c := New(320, 240)
	var k SwipeKeyboard
	var p Pointer
	c.SwipeKeyboard(swipeArea(c), &p, &k, 0)
	c.TakeDamage()

	for i := 0; i < 4; i++ {
		r := c.SwipeKeyRect(swipeArea(c), i)
		x, y := r.X+r.W/2, r.Y+r.H/2
		p.Update(x, y, true)
		c.SwipeKeyboard(swipeArea(c), &p, &k, 1000)
		c.SwipeKeyboard(swipeArea(c), &p, &k, 1300)
		to := c.SwipeKeyRect(swipeArea(c), (i+1)%9)
		tx, ty := to.X+to.W/2, to.Y+to.H/2
		p.Update(tx, ty, true)
		c.SwipeKeyboard(swipeArea(c), &p, &k, 1310)
		p.Update(tx, ty, false)
		c.SwipeKeyboard(swipeArea(c), &p, &k, 1320)

		// A clipped repaint must not leave the pressed key navy.
		c.SetRepaint(to)
		c.SwipeKeyboard(swipeArea(c), &p, &k, 1330)
		c.ClearRepaint()
		face := c.Role(RoleControl)
		if got := c.At(r.X+5, r.Y+5); got != face {
			t.Fatalf("key %d after press %d = %d, want face %d", i, i, got, face)
		}
	}
}
