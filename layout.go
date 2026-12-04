package rp9ux

// Flow is a small content-based layout cursor, in the spirit of Shirei
// (https://judi.systems/shirei): the frame function describes the interface
// top to bottom, widgets return what happened, and the app keeps all state.
//
// Unlike Shirei there is no measure/arrange pass, no style resolution and no
// closures: a Flow is a small value with a fixed stack of frames, so a frame
// costs a walk over the widgets and allocates nothing. That is what makes the
// model viable on a 150 MHz microcontroller.
//
//	l := c.Flow(content, &app.Ptr)
//	l.Caption("Buttons")
//	l.Row(m.ButtonH)
//	if l.Button("Cancel") { ... }
//	if l.Button("OK") { ... }
//	l.End()
type Flow struct {
	c      *Canvas
	p      *Pointer
	frames [8]frame
	depth  int
	last   Rect
}

type frame struct {
	x, y   int16
	w, h   int16
	cx, cy int16
	end    int16 // content end along the flow axis, without the trailing gap
	row    bool
	used   int16 // tallest child of a row
	maxW   int16 // widest child of a column
	gap    int16
}

// Flow starts a vertical flow inside r. Pass a nil pointer to make the widgets
// inert (useful for rendering scenes in tests).
func (c *Canvas) Flow(r Rect, p *Pointer) Flow {
	f := Flow{c: c, p: p, depth: 1}
	f.frames[0] = frame{x: r.X, y: r.Y, w: r.W, h: r.H, cx: r.X, cy: r.Y, end: r.Y, gap: c.M.ControlGap}
	return f
}

func (f *Flow) cur() *frame { return &f.frames[f.depth-1] }

// Row starts a horizontal flow at the cursor. h is the row height; pass 0 to
// let the tallest child decide.
func (f *Flow) Row(h int16) { f.push(true, h) }

// Col starts a vertical flow at the cursor with a fixed width.
func (f *Flow) Col(w int16) { f.push(false, w) }

func (f *Flow) push(row bool, ext int16) {
	if f.depth >= len(f.frames) {
		return
	}
	par := f.cur()
	fr := frame{x: par.cx, y: par.cy, cx: par.cx, cy: par.cy, end: par.cy, row: row, gap: par.gap}
	if row {
		fr.h = ext
		fr.w = par.x + par.w - par.cx
		fr.end = par.cx
	} else {
		fr.w = ext
		fr.h = par.y + par.h - par.cy
	}
	f.frames[f.depth] = fr
	f.depth++
}

// End closes the current row or column and advances its parent.
func (f *Flow) End() {
	if f.depth <= 1 {
		return
	}
	fr := *f.cur()
	ww := fr.cx - fr.x
	hh := fr.cy - fr.y
	if fr.row {
		ww = fr.end - fr.x
		hh = fr.used
		if fr.h > hh {
			hh = fr.h
		}
	} else {
		hh = fr.end - fr.y
		ww = fr.maxW
		if fr.w > ww {
			ww = fr.w
		}
	}
	f.depth--
	par := f.cur()
	if par.row {
		par.cx += ww + par.gap
		par.end = par.cx - par.gap
		if hh > par.used {
			par.used = hh
		}
	} else {
		par.cy += hh + par.gap
		par.end = par.cy - par.gap
		if ww > par.maxW {
			par.maxW = ww
		}
	}
}

// Gap changes the spacing between the next widgets.
func (f *Flow) Gap(n int16) { f.cur().gap = n }

// Space advances the cursor by n pixels without drawing.
func (f *Flow) Space(n int16) {
	fr := f.cur()
	if fr.row {
		fr.cx += n
		fr.end = fr.cx
	} else {
		fr.cy += n
		fr.end = fr.cy
	}
}

// Cursor returns the current placement point.
func (f *Flow) Cursor() (int16, int16) {
	fr := f.cur()
	return fr.cx, fr.cy
}

// CursorX returns the x where the next widget starts.
func (f *Flow) CursorX() int16 {
	fr := f.cur()
	if fr.row {
		return fr.cx
	}
	return fr.x
}

// CursorY returns the y where the next widget starts.
func (f *Flow) CursorY() int16 {
	fr := f.cur()
	if fr.row {
		return fr.y
	}
	return fr.cy
}

// Width returns the width available to a widget in the current frame.
func (f *Flow) Width() int16 { return f.cur().w }

// place reserves a w*h box at the cursor. A zero width fills a column.
func (f *Flow) place(w, h int16) Rect {
	fr := f.cur()
	if fr.row {
		r := R(fr.cx, fr.y, w, h)
		fr.end = fr.cx + w
		fr.cx += w + fr.gap
		if h > fr.used {
			fr.used = h
		}
		f.last = r
		return r
	}
	if w <= 0 {
		w = fr.w
	}
	r := R(fr.x, fr.cy, w, h)
	fr.end = fr.cy + h
	fr.cy += h + fr.gap
	if w > fr.maxW {
		fr.maxW = w
	}
	f.last = r
	return r
}

// Last returns the rectangle of the last placed widget. Use it to damage a
// region the app changes itself, such as the field a key edited.
func (f *Flow) Last() Rect { return f.last }

func (f *Flow) tapped(r Rect) bool {
	if f.p == nil || !f.p.Tapped(r) {
		return false
	}
	// The widget's tap is applied after it drew, so the next repaint only
	// needs this rectangle.
	f.c.Damage(r)
	return true
}

// Caption places a section label in the small face, elided to the flow width.
func (f *Flow) Caption(s string) Rect {
	r := f.place(f.c.TextWidth(f.c.Small, s), f.c.Small.Height)
	if !f.c.Clipped(r) {
		f.c.DrawTextClipped(f.c.Small, r.X, r.Y, s, f.Width(), f.c.Role(RoleSecondary))
	}
	return r
}

// Label places a line of body text, elided to the flow width.
func (f *Flow) Label(s string) Rect {
	r := f.place(f.c.TextWidth(f.c.Body, s), f.c.Body.Height)
	if !f.c.Clipped(r) {
		f.c.DrawTextClipped(f.c.Body, r.X, r.Y, s, f.Width(), f.c.Role(RoleText))
	}
	return r
}

// Paragraph wraps s at word boundaries to the flow width and draws it. The
// whole block is reserved before drawing, so the cursor stays correct, and
// wrapping works on substrings: no line buffer and no allocation.
func (f *Flow) Paragraph(s string) {
	c := f.c
	body := c.Body
	maxW := f.Width()
	if maxW <= 0 || s == "" {
		return
	}

	// First pass: count the lines. Width accumulates one word at a time; the
	// old loop re-measured the whole line before every word, which made
	// wrapping quadratic in the number of words.
	lines := int16(1)
	start, end := 0, 0
	lineW := 0
	adv := int(body.Advance)
	max := int(maxW)
	for i := 0; i < len(s); {
		for i < len(s) && s[i] == ' ' {
			i++
		}
		word := i
		for i < len(s) && s[i] != ' ' {
			i++
		}
		if word == i {
			break
		}
		segW := (word - end) * adv
		wordW := runeCount(s[word:i]) * adv
		if lineW+segW+wordW > max && end > start {
			lines++
			start = word
			lineW = wordW
		} else {
			lineW += segW + wordW
		}
		end = i
	}

	r := f.place(0, lines*body.LineHeight)
	if c.Clipped(r) {
		return
	}

	// Second pass: draw the same breaks.
	y := r.Y
	start, end = 0, 0
	lineW = 0
	for i := 0; i < len(s); {
		for i < len(s) && s[i] == ' ' {
			i++
		}
		word := i
		for i < len(s) && s[i] != ' ' {
			i++
		}
		if word == i {
			break
		}
		segW := (word - end) * adv
		wordW := runeCount(s[word:i]) * adv
		if lineW+segW+wordW > max && end > start {
			c.DrawText(body, r.X, y, s[start:end], c.Role(RoleText))
			y += body.LineHeight
			start = word
			lineW = wordW
		} else {
			lineW += segW + wordW
		}
		end = i
	}
	c.DrawTextClipped(body, r.X, y, s[start:end], maxW, c.Role(RoleText))
}

// Rule places a one pixel horizontal rule.
func (f *Flow) Rule() {
	r := f.place(0, 1)
	if !f.c.Clipped(r) {
		f.c.HLine(r.X, r.Y, r.W, f.c.Role(RoleLine))
	}
}

// Button places a button and reports whether it was tapped.
func (f *Flow) Button(label string) bool {
	return f.ButtonState(label, ButtonNormal)
}

// ButtonState places a button in an explicit state and reports a tap. A
// finger resting on the button draws it pressed, so touch has feedback with
// no hover.
func (f *Flow) ButtonState(label string, st ButtonState) bool {
	w := f.c.ButtonWidth(label)
	r := f.place(w, f.c.M.ButtonH)
	// The default button draws a ring outside r; register and damage the
	// ring too, or a clipped repaint leaves the old ring on the panel when
	// the button turns pressed and back.
	hit := r
	if st == ButtonDefault {
		d := f.c.M.ButtonDefaultRing
		hit = R(r.X-d, r.Y-d, r.W+2*d, r.H+2*d)
	}
	f.c.Hit(hit)
	if f.c.Clipped(hit) {
		return false
	}
	if st != ButtonDisabled && f.p != nil && f.p.DownIn(r) {
		st = ButtonPressed
	}
	f.c.Button(r, label, st)
	if st != ButtonDisabled && f.tapped(r) {
		if hit != r {
			f.c.Damage(hit)
		}
		return true
	}
	return false
}

// Checkbox places a check box and reports whether it was toggled.
func (f *Flow) Checkbox(label string, on, disabled bool) bool {
	w := f.c.M.CheckSize + f.c.M.CheckGap + f.c.TextWidth(f.c.Body, label)
	r := f.place(w, f.c.M.CheckSize)
	f.c.Hit(r)
	if f.c.Clipped(r) {
		return false
	}
	down := f.p != nil && f.p.DownIn(r)
	f.c.CheckboxState(r.X, r.Y, label, on, disabled, down)
	return !disabled && f.tapped(r)
}

// Radio places a radio button and reports whether it was tapped.
func (f *Flow) Radio(label string, on, disabled bool) bool {
	w := f.c.M.RadioSize + f.c.M.CheckGap + f.c.TextWidth(f.c.Body, label)
	r := f.place(w, f.c.M.RadioSize)
	f.c.Hit(r)
	if f.c.Clipped(r) {
		return false
	}
	down := f.p != nil && f.p.DownIn(r)
	f.c.RadioState(r.X, r.Y, label, on, disabled, down)
	return !disabled && f.tapped(r)
}

// Field places a full width text field and reports whether it was tapped.
func (f *Flow) Field(text string, o FieldOpts) bool {
	return f.FieldW(0, text, o)
}

// FieldW places a text field of a given width (0 fills a column).
func (f *Flow) FieldW(w int16, text string, o FieldOpts) bool {
	r := f.place(w, f.c.M.FieldH)
	f.c.Hit(r)
	if f.c.Clipped(r) {
		return false
	}
	f.c.TextField(r, text, o)
	return f.tapped(r)
}

// Keyboard places the on-screen keyboard and returns the key pressed on this
// frame. The keyboard is the only text input on a touch-only device.
func (f *Flow) Keyboard(kb *Keyboard) KeyEvent {
	r := f.place(0, f.c.KeyboardHeight(kb.Mode))
	// Draw through even when the keyboard is outside the repaint clip: each
	// key registers its hit rectangle before it skips its pixels, so the next
	// frame still knows where every key is.
	return f.c.Keyboard(r, f.p, kb)
}

// Bar places a level bar.
func (f *Flow) Bar(w int16, frac float32, col Color) {
	r := f.place(w, 8*f.c.Scale)
	if !f.c.Clipped(r) {
		f.c.LevelBar(r, frac, col)
	}
}

// ScrollBarH places a horizontal scroll bar and lets the finger work it. It
// returns the new position and whether it changed.
func (f *Flow) ScrollBarH(w int16, pos float32, active bool) (float32, bool) {
	r := f.place(w, f.c.M.ScrollW)
	f.c.Hit(r)
	if f.c.Clipped(r) {
		return pos, false
	}
	np := f.c.ScrollBarTouch(r, false, pos, active, f.p)
	if np != pos {
		f.c.Damage(r)
	}
	return np, np != pos
}

// ScrollBarV places a vertical scroll bar and lets the finger work it. It
// returns the new position and whether it changed.
func (f *Flow) ScrollBarV(h int16, pos float32, active bool) (float32, bool) {
	r := f.place(f.c.M.ScrollW, h)
	f.c.Hit(r)
	if f.c.Clipped(r) {
		return pos, false
	}
	np := f.c.ScrollBarTouch(r, true, pos, active, f.p)
	if np != pos {
		f.c.Damage(r)
	}
	return np, np != pos
}

// Reserve places an arbitrary w*h box at the cursor and returns it, for custom
// painting inside a flow.
func (f *Flow) Reserve(w, h int16) Rect { return f.place(w, h) }

// Canvas returns the canvas, for ad-hoc painting inside a flow.
func (f *Flow) Canvas() *Canvas { return f.c }

// Pointer returns the pointer the flow hit-tests with, or nil.
func (f *Flow) Pointer() *Pointer { return f.p }
