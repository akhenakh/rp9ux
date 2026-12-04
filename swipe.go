package rp9ux

// SwipeMode selects which key clusters a SwipeKeyboard draws.
type SwipeMode uint8

const (
	// SwipeText groups the letters into nine big keys.
	SwipeText SwipeMode = iota
	// SwipeNumeric groups digits and punctuation into nine big keys.
	SwipeNumeric
)

// SwipeHoldDelay is how long a key must be held before its letter fan appears.
// A short release is an ordinary tap of the centre glyph.
const SwipeHoldDelay = 200

// SwipeDeadZone is the movement needed before a held finger picks a direction.
const SwipeDeadZone = 8

const (
	swipeTap = iota
	swipeRight
	swipeDown
	swipeLeft
	swipeUp
)

// swipeTextKeys cover a..z, ',' and '.' in nine clusters. The first glyph is
// the tap; the rest are reached by releasing a held touch right, down or left.
var swipeTextKeys = [...]string{
	"QWE", "RTY", "UIOP", "ASD", "FGH", "JKL", "ZXC", "VBN", "M,.",
}

// swipeNumberKeys cover 0..9 and the punctuation used in numbers, addresses
// and expressions. The bottom row adds 0 and '.'.
var swipeNumberKeys = [...]string{
	"1+-*", "2@#%", "3()=", "4/\\|", "5<>?", "6{}[", "7!:;", "8\"',", "9._~",
}

// SwipeKeyboard is the state of a big-key keyboard: its mode, one-shot shift
// and the transient press. The app owns the text, as with Keyboard.
//
// A tap enters the centre glyph of a key. Holding a key for SwipeHoldDelay
// reveals the glyphs on its right, down and left edges; releasing towards one
// enters that glyph instead. Holding the first key and releasing up flips
// between SwipeText and SwipeNumeric. This trades more keys for much bigger
// touch targets on a small panel.
type SwipeKeyboard struct {
	Mode  SwipeMode
	Shift bool

	// key is the active key index plus one; zero means no key is down, so
	// the zero value is usable before the first frame.
	key    int
	pressX int16
	pressY int16
	downAt uint32
	held   bool
	dir    int
}

func (k *SwipeKeyboard) labels() []string {
	if k.Mode == SwipeNumeric {
		return swipeNumberKeys[:]
	}
	return swipeTextKeys[:]
}

// SwipeKeyboardHeight returns the height the keyboard needs at the canvas
// scale: three rows of big keys, a gap, and the function row.
func (c *Canvas) SwipeKeyboardHeight(mode SwipeMode) int16 {
	gap := 2 * c.Scale
	keyH := 46 * c.Scale
	funcH := c.M.ButtonH + 3*c.Scale
	return 3*keyH + 2*gap + gap + funcH
}

func (c *Canvas) swipeFuncH() int16 { return c.M.ButtonH + 3*c.Scale }

func (c *Canvas) swipeKeyGap() int16 {
	s := c.Scale
	if s < 1 {
		s = 1
	}
	return 2 * s
}

// SwipeKeyArea returns the rectangle of the nine big keys inside r.
func (c *Canvas) SwipeKeyArea(r Rect) Rect {
	return R(r.X, r.Y, r.W, r.H-2*c.swipeKeyGap()-c.swipeFuncH())
}

// SwipeKeyRect returns the rectangle of key i, laid out in three columns.
func (c *Canvas) SwipeKeyRect(r Rect, i int) Rect {
	area := c.SwipeKeyArea(r)
	gap := c.swipeKeyGap()
	rows := 3
	kw := (area.W - 2*gap) / 3
	kh := (area.H - int16(rows-1)*gap) / int16(rows)
	return R(area.X+int16(i%3)*(kw+gap), area.Y+int16(i/3)*(kh+gap), kw, kh)
}

func (c *Canvas) swipeFind(r Rect, k *SwipeKeyboard, x, y int16) int {
	for i := range k.labels() {
		if c.SwipeKeyRect(r, i).Contains(x, y) {
			return i
		}
	}
	return -1
}

func (k *SwipeKeyboard) direction(x, y int16) int {
	dx, dy := int(x)-int(k.pressX), int(y)-int(k.pressY)
	if dx < 0 {
		dx = -dx
	}
	if dy < 0 {
		dy = -dy
	}
	if dx >= dy {
		if dx < SwipeDeadZone {
			return swipeTap
		}
		if x > k.pressX {
			return swipeRight
		}
		return swipeLeft
	}
	if dy < SwipeDeadZone {
		return swipeTap
	}
	if y < k.pressY {
		return swipeUp
	}
	return swipeDown
}

// glyph applies the one-shot shift to letters. Digits and punctuation are
// unchanged, so one helper serves both modes.
func swipeGlyph(ch rune, shift bool) rune {
	if shift {
		if ch >= 'a' && ch <= 'z' {
			return ch - 'a' + 'A'
		}
		return ch
	}
	if ch >= 'A' && ch <= 'Z' {
		return ch - 'A' + 'a'
	}
	return ch
}

// SwipeKeyboard paints a big-key keyboard inside r and returns the key pressed
// on this frame, if any. It draws through clipped repaints so a finger over a
// key still registers the previous frame's hit rectangles.
func (c *Canvas) SwipeKeyboard(r Rect, p *Pointer, k *SwipeKeyboard, now uint32) KeyEvent {
	labels := k.labels()
	// A held finger is redrawn without a new Pointer sample, so JustPressed
	// can still be set on the next frame. Only start a press when no key is
	// already claimed; otherwise the hold clock would restart every frame.
	if p != nil && p.JustPressed() && k.key == 0 {
		if i := c.swipeFind(r, k, p.X, p.Y); i >= 0 {
			k.key, k.pressX, k.pressY, k.downAt = i+1, p.X, p.Y, now
			k.held, k.dir = false, swipeTap
			c.Damage(c.SwipeKeyRect(r, i))
		}
	}
	if p != nil && p.Down() && k.key != 0 {
		if now-k.downAt >= SwipeHoldDelay {
			dir := k.direction(p.X, p.Y)
			if !k.held || dir != k.dir {
				c.Damage(c.SwipeKeyRect(r, k.key-1))
			}
			k.held, k.dir = true, dir
		}
	}

	ev := KeyEvent{}
	if p != nil && p.JustReleased() && k.key != 0 {
		active := k.key - 1
		// Clear the pressed glyph even when the event only changes the
		// field: a clipped repaint may not cover this key again.
		c.Damage(c.SwipeKeyRect(r, active))
		dir := swipeTap
		if k.held {
			dir = k.dir
		}
		switch {
		case dir == swipeUp && active == 0:
			// The first key doubles as the mode switch: up on Q/1
			// flips between letters and digits.
			if k.Mode == SwipeNumeric {
				k.Mode = SwipeText
			} else {
				k.Mode = SwipeNumeric
			}
			k.Shift = false
			c.DamageFull() // every key and the function row change
		case dir < len(labels[active]):
			ev = KeyEvent{Kind: KeyRune, R: swipeGlyph(rune(labels[active][dir]), k.Shift)}
			if k.Shift {
				k.Shift = false
				// Every letter changes case when the one-shot shift is
				// consumed; a clipped field repaint would leave them stale.
				c.Damage(r)
			}
		}
		k.key, k.held, k.dir = 0, false, swipeTap
	}

	for i, g := range labels {
		kr := c.SwipeKeyRect(r, i)
		c.Hit(kr)
		if c.Clipped(kr) {
			continue
		}
		active := p != nil && k.key == i+1 && p.Down()
		fill := c.Role(RoleControl)
		fg := c.Role(RoleText)
		if active {
			fill = c.Role(RoleSelect)
			fg = c.Role(RoleSelectText)
		}
		c.RoundRect(kr.X, kr.Y, kr.W, kr.H, 3*c.Scale, fill, c.Role(RoleLine))
		first := i == 0
		if active && k.held {
			k.drawFan(c, kr, g, k.dir, fg, first)
		} else {
			k.drawFan(c, kr, g, -1, fg, first)
		}
	}
	if ev2 := c.swipeFunctions(r, p, k); ev2.Kind != KeyNone {
		return ev2
	}
	return ev
}

// drawFan shows where each glyph lives, at rest and while held. The centre is
// the tap glyph; the small glyphs sit on the edge you release towards, with an
// arrow so the gesture is learnable before the first long press.
func (k *SwipeKeyboard) drawFan(c *Canvas, kr Rect, g string, dir int, fg Color, first bool) {
	u := c.Scale
	cx, cy := kr.X+kr.W/2, kr.Y+kr.H/2
	ch := swipeGlyph(rune(g[0]), k.Shift)
	c.DrawRune(c.Body, cx-c.Body.Advance/2, cy-c.Body.Height/2, ch, fg)

	if first {
		// The first key is also the mode switch: up on Q/1 flips the
		// keyboard. The label names what the gesture reaches.
		label := "123"
		if k.Mode == SwipeNumeric {
			label = "abc"
		}
		col := c.Role(RoleMuted)
		if dir == swipeUp {
			col = c.Role(RoleFocus)
		} else if dir >= 0 {
			col = c.Role(RoleSecondary)
		}
		tw := c.TextWidth(c.Small, label)
		c.DrawSpriteMap(GlyphArrowUp, cx-tw/2-11*u, kr.Y+2*u, col, NoColor)
		c.DrawText(c.Small, cx-tw/2, kr.Y+2*u, label, col)
	}

	edges := [...]struct {
		x, y, ax, ay int16
		d            int
		arrow        *Sprite
	}{
		{cx + kr.W/2 - 8*u, cy - c.Small.Height/2, cx + kr.W/2 - 19*u, cy - 4*u, swipeRight, GlyphArrowRight},
		{cx - 3*u, cy + kr.H/2 - 9*u, cx - 16*u, cy + kr.H/2 - 10*u, swipeDown, GlyphArrowDown},
		{cx - kr.W/2 + 8*u, cy - c.Small.Height/2, cx - kr.W/2 + 14*u, cy - 4*u, swipeLeft, GlyphArrowLeft},
	}
	for _, e := range edges {
		if e.d >= len(g) {
			continue
		}
		col := c.Role(RoleMuted)
		if dir >= 0 {
			col = c.Role(RoleSecondary)
		}
		if e.d == dir {
			col = c.Role(RoleFocus)
		}
		c.DrawRune(c.Small, e.x, e.y, swipeGlyph(rune(g[e.d]), k.Shift), col)
		c.DrawSpriteMap(e.arrow, e.ax, e.ay, col, NoColor)
	}
}

func (c *Canvas) swipeFunctions(r Rect, p *Pointer, k *SwipeKeyboard) KeyEvent {
	gap := 2 * c.Scale
	y := c.SwipeKeyArea(r).Bottom() + gap
	w := (r.W - 3*gap) / 4
	var labels [4]string
	if k.Mode == SwipeNumeric {
		labels = [4]string{"0", ".", "del", "ret"}
	} else {
		labels = [4]string{"shift", "space", "del", "ret"}
	}
	ev := KeyEvent{}
	for i, label := range labels {
		kr := R(r.X+int16(i)*(w+gap), y, w, c.M.ButtonH)
		c.Hit(kr)
		if c.Clipped(kr) {
			continue
		}
		st := ButtonNormal
		if (i == 0 && k.Shift && k.Mode == SwipeText) || (p != nil && p.DownIn(kr)) {
			st = ButtonPressed
		}
		c.Button(kr, label, st)
		if p == nil || !p.Tapped(kr) {
			continue
		}
		c.Damage(kr)
		switch {
		case k.Mode == SwipeNumeric && i == 0:
			ev = KeyEvent{Kind: KeyRune, R: '0'}
		case k.Mode == SwipeNumeric && i == 1:
			ev = KeyEvent{Kind: KeyRune, R: '.'}
		case k.Mode == SwipeText && i == 0:
			k.Shift = !k.Shift
			// Shift relabels every letter key.
			c.Damage(r)
		case k.Mode == SwipeText && i == 1:
			ev = KeyEvent{Kind: KeySpace, R: ' '}
		case i == 2:
			ev = KeyEvent{Kind: KeyBackspace}
		case i == 3:
			ev = KeyEvent{Kind: KeyEnter}
		}
	}
	return ev
}

// SwipeKeyboard places a SwipeKeyboard at the flow cursor. Pass the frame's
// millisecond clock so a held key can reveal its direction glyphs.
func (f *Flow) SwipeKeyboard(k *SwipeKeyboard, now uint32) KeyEvent {
	r := f.place(0, f.c.SwipeKeyboardHeight(k.Mode))
	return f.c.SwipeKeyboard(r, f.p, k, now)
}
