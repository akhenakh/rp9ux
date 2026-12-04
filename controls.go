package rp9ux

// ButtonState is how a push button is drawn.
type ButtonState uint8

const (
	ButtonNormal ButtonState = iota
	ButtonDefault
	ButtonPressed
	ButtonDisabled
)

// Button paints a 9/UX push button: paper face, 1 px ink outline, rounded
// corners. The default button gets a ring outside it, a pressed button is navy
// with paper text, and a disabled button is grey3.
func (c *Canvas) Button(r Rect, label string, state ButtonState) {
	m := c.M
	radius := m.ButtonRadius
	fill := c.Role(RoleControl)
	line := c.Role(RoleLine)
	fg := c.Role(RoleText)

	if state == ButtonDefault {
		// Draw d adjacent outlines: the ring is 2 px at scale 1, and scales
		// with ButtonDefaultRing instead of leaving a gap at 2x.
		d := m.ButtonDefaultRing
		for k := int16(0); k < d; k++ {
			c.RoundRect(r.X-d+k, r.Y-d+k, r.W+2*(d-k), r.H+2*(d-k),
				radius+d-k, NoColor, line)
		}
	}

	switch state {
	case ButtonPressed:
		fill = c.Role(RoleSelect)
		fg = c.Role(RoleSelectText)
	case ButtonDisabled:
		line = c.Role(RoleDisabled)
		fg = c.Role(RoleDisabled)
	}
	c.RoundRect(r.X, r.Y, r.W, r.H, radius, fill, line)

	maxW := r.W - 2
	w := c.TextWidth(c.Sys, label)
	if w > maxW {
		w = maxW
	}
	ty := r.Y + (r.H-c.Sys.Height)/2
	if state == ButtonPressed {
		ty += c.Scale
	}
	c.DrawTextClipped(c.Sys, r.X+(r.W-w)/2, ty, label, maxW, fg)
}

// ButtonWidth returns the width a button needs for a label.
func (c *Canvas) ButtonWidth(label string) int16 {
	w := c.TextWidth(c.Sys, label) + 2*c.M.ButtonPad
	if w < c.M.ButtonMinW {
		w = c.M.ButtonMinW
	}
	return w
}

// Checkbox paints a check box and its label. It returns the full clickable
// rectangle, box and label included.
func (c *Canvas) Checkbox(x, y int16, label string, on, disabled bool) Rect {
	return c.CheckboxState(x, y, label, on, disabled, false)
}

// CheckboxState paints a check box in an explicit state. pressed draws the
// grey2 face and double outline touch uses while a finger rests on it.
func (c *Canvas) CheckboxState(x, y int16, label string, on, disabled, pressed bool) Rect {
	m := c.M
	s := m.CheckSize
	line := c.Role(RoleLine)
	fg := c.Role(RoleText)
	if disabled {
		line = c.Role(RoleDisabled)
		fg = c.Role(RoleDisabled)
	}
	fill := c.Role(RoleControl)
	if pressed {
		fill = c.Role(RoleTrack)
	}
	c.FillRect(x, y, s, s, fill)
	c.FrameRect(x, y, s, s, line)
	if pressed {
		c.FrameRect(x+1, y+1, s-2, s-2, line)
	}
	if on {
		g := GlyphCheck
		gw, gh := int16(g.W)*c.Scale, int16(g.H)*c.Scale
		c.DrawSpriteMap(g, x+(s-gw)/2, y+(s-gh)/2, fg, NoColor)
	}
	lw := c.TextWidth(c.Body, label)
	c.DrawText(c.Body, x+s+m.CheckGap, y+(s-c.Body.Height)/2, label, fg)
	return R(x, y, s+m.CheckGap+lw, s)
}

// Radio paints a radio button and its label and returns the clickable
// rectangle.
func (c *Canvas) Radio(x, y int16, label string, on, disabled bool) Rect {
	return c.RadioState(x, y, label, on, disabled, false)
}

// RadioState paints a radio button in an explicit state. pressed draws the
// grey face touch uses while a finger rests on it.
func (c *Canvas) RadioState(x, y int16, label string, on, disabled, pressed bool) Rect {
	m := c.M
	s := m.RadioSize
	line := c.Role(RoleLine)
	fg := c.Role(RoleText)
	if disabled {
		line = c.Role(RoleDisabled)
		fg = c.Role(RoleDisabled)
	}
	fill := c.Role(RoleControl)
	if pressed {
		fill = c.Role(RoleTrack)
	}
	c.RoundRect(x, y, s, s, s/2, fill, line)
	if on {
		g := GlyphRadio
		gw, gh := int16(g.W)*c.Scale, int16(g.H)*c.Scale
		c.DrawSpriteMap(g, x+(s-gw)/2, y+(s-gh)/2, fg, NoColor)
	}
	lw := c.TextWidth(c.Body, label)
	c.DrawText(c.Body, x+s+m.CheckGap, y+(s-c.Body.Height)/2, label, fg)
	return R(x, y, s+m.CheckGap+lw, s)
}

// FieldOpts is the state of a text field beyond its text. The indices are
// byte offsets into text, matching TextEdit.Caret.
type FieldOpts struct {
	Focused bool
	Secret  bool
	Sel0    int // selection start byte offset, -1 for none
	Sel1    int // selection end byte offset
	Caret   int // caret byte offset, -1 for none
}

// TextField paints a 9/UX text field: cream, 1 px ink outline, a teal focus
// ring, butter selection and an ink caret. It draws secret text as bullets
// without building a string, so a redraw allocates nothing.
func (c *Canvas) TextField(r Rect, text string, o FieldOpts) {
	m := c.M
	if o.Focused {
		fr := m.FieldFocusRing
		c.FrameRectT(r.X-fr, r.Y-fr, r.W+2*fr, r.H+2*fr, fr, c.Role(RoleFocus))
	}
	c.FillRect(r.X, r.Y, r.W, r.H, c.Role(RoleField))
	c.FrameRect(r.X, r.Y, r.W, r.H, c.Role(RoleLine))

	tx := r.X + m.FieldPad
	ty := r.Y + (r.H-c.Body.Height)/2
	inset := 2 * c.Scale

	n := len(text)
	if o.Sel0 >= 0 && o.Sel1 > o.Sel0 && o.Sel0 < n {
		e := o.Sel1
		if e > n {
			e = n
		}
		sx := tx + c.TextWidth(c.Body, text[:o.Sel0])
		sw := c.TextWidth(c.Body, text[o.Sel0:e])
		if max := r.Right() - m.FieldPad - sx; sw > max {
			sw = max
		}
		if sw > 0 {
			c.FillRect(sx, r.Y+inset, sw, r.H-2*inset, c.Role(RoleTextSelect))
		}
	}
	if o.Secret {
		x := tx
		for range text {
			c.FillRect(x+1*c.Scale, ty+2*c.Scale, 3*c.Scale, 3*c.Scale, c.Role(RoleText))
			x += c.Body.Advance
		}
	} else {
		c.DrawTextClipped(c.Body, tx, ty, text, r.W-2*m.FieldPad, c.Role(RoleText))
	}
	if o.Caret >= 0 && o.Caret <= n {
		cx := tx + c.TextWidth(c.Body, text[:o.Caret])
		if cx <= r.Right()-m.FieldPad {
			c.VLine(cx, r.Y+inset, r.H-2*inset, c.Role(RoleText))
		}
	}
}

// ListRow is one row of a list view.
type ListRow struct {
	Text   string
	Detail string
	Icon   *Sprite
}

// ListHeader paints the small-font header above a list.
func (c *Canvas) ListHeader(r Rect, left, right string) {
	m := c.M
	c.FillRect(r.X, r.Y, r.W, r.H, c.Role(RoleFace))
	ty := r.Y + (r.H-c.Small.Height)/2
	c.DrawText(c.Small, r.X+m.ListPad, ty, left, c.Role(RoleSecondary))
	if right != "" {
		tw := c.TextWidth(c.Small, right)
		c.DrawText(c.Small, r.Right()-m.ListPad-tw, ty, right, c.Role(RoleSecondary))
	}
	c.HLine(r.X, r.Bottom()-1, r.W, c.Role(RoleDisabled))
}

// ListView paints rows, a selected row in navy, and returns the visible row
// count. first is the index of the row drawn at the top.
func (c *Canvas) ListView(r Rect, rows []ListRow, selected, first int, active bool) int {
	m := c.M
	rh := m.ListRowH
	n := int(r.H / rh)
	if first < 0 {
		first = 0
	}
	for i := 0; i < n; i++ {
		idx := first + i
		if idx >= len(rows) {
			break
		}
		row := rows[idx]
		yy := r.Y + int16(i)*rh
		on := idx == selected
		fg := c.Role(RoleText)
		if on {
			sel := c.Role(RoleSelect)
			if !active {
				sel = c.Role(RoleDisabled)
			}
			c.FillRect(r.X, yy, r.W, rh, sel)
			fg = c.Role(RoleSelectText)
		}
		tx := r.X + m.ListPad
		if row.Icon != nil {
			c.DrawSprite(row.Icon, tx, yy+(rh-m.IconSize)/2)
			tx += m.IconSize + m.ListPad
		}
		ty := yy + (rh-c.Body.Height)/2
		detailW := int16(0)
		if row.Detail != "" {
			dw := c.TextWidth(c.Body, row.Detail)
			detailW = dw + m.ListPad
			dfg := c.Role(RoleSecondary)
			if on {
				dfg = fg
			}
			c.DrawText(c.Body, r.Right()-m.ListPad-dw, ty, row.Detail, dfg)
		}
		c.DrawTextClipped(c.Body, tx, ty, row.Text, r.Right()-tx-detailW-m.ListPad, fg)
	}
	return n
}

// ListRowAt returns the row index under a point, or -1. It only knows the
// rectangle and the first visible row, so the caller must discard an index
// past the end of its row slice.
func (c *Canvas) ListRowAt(r Rect, first int, px, py int16) int {
	if !r.Contains(px, py) {
		return -1
	}
	return first + int((py-r.Y)/c.M.ListRowH)
}

// LevelBar paints a framed bar filled to frac (0..1), for telemetry.
func (c *Canvas) LevelBar(r Rect, frac float32, fill Color) {
	if frac < 0 {
		frac = 0
	}
	if frac > 1 {
		frac = 1
	}
	c.FillRect(r.X, r.Y, r.W, r.H, c.Role(RoleTrack))
	if fill != NoColor && r.W > 2 {
		c.FillRect(r.X+1, r.Y+1, int16(float32(r.W-2)*frac), r.H-2, fill)
	}
	c.FrameRect(r.X, r.Y, r.W, r.H, c.Role(RoleLine))
}

// ScrollBar paints a 9/UX scroll bar. pos is the thumb position in 0..1; a
// negative pos means there is nothing to scroll, and an inactive bar is blank.
func (c *Canvas) ScrollBar(x, y, length int16, vertical bool, pos float32, active bool) {
	m := c.M
	thick := m.ScrollW
	if length < 3*thick {
		return
	}
	w, h := length, thick
	if vertical {
		w, h = thick, length
	}

	if !active || pos < 0 {
		c.FillRect(x, y, w, h, c.Role(RoleFace))
		c.FrameRect(x, y, w, h, c.Role(RoleLine))
		if !active {
			return
		}
		a1, a2 := GlyphArrowUp, GlyphArrowDown
		if !vertical {
			a1, a2 = GlyphArrowLeft, GlyphArrowRight
		}
		for i, g := range [2]*Sprite{a1, a2} {
			bx, by := x, y
			if vertical {
				if i == 1 {
					by = y + h - thick
				}
			} else if i == 1 {
				bx = x + w - thick
			}
			c.FrameRect(bx, by, thick, thick, c.Role(RoleLine))
			gw, gh := int16(g.W)*c.Scale, int16(g.H)*c.Scale
			c.DrawSpriteMap(g, bx+(thick-gw)/2, by+(thick-gh)/2, c.Role(RoleDisabled), NoColor)
		}
		return
	}

	c.FillRect(x, y, w, h, c.Role(RoleTrack))
	c.FrameRect(x, y, w, h, c.Role(RoleLine))

	a1, a2 := GlyphArrowUp, GlyphArrowDown
	if !vertical {
		a1, a2 = GlyphArrowLeft, GlyphArrowRight
	}
	for i, g := range [2]*Sprite{a1, a2} {
		var bx, by int16
		if vertical {
			bx = x
			by = y
			if i == 1 {
				by = y + h - thick
			}
		} else {
			by = y
			bx = x
			if i == 1 {
				bx = x + w - thick
			}
		}
		c.FillRect(bx+1, by+1, thick-2, thick-2, c.Role(RoleControl))
		c.FrameRect(bx, by, thick, thick, c.Role(RoleLine))
		gw, gh := int16(g.W)*c.Scale, int16(g.H)*c.Scale
		c.DrawSpriteMap(g, bx+(thick-gw)/2, by+(thick-gh)/2, c.Role(RoleText), NoColor)
	}
	if pos > 1 {
		pos = 1
	}
	trackLen := length - 2*thick + 2
	thumb := m.ScrollThumbMin
	if trackLen/2 > thumb {
		thumb = trackLen / 2
	}
	if thumb > trackLen {
		thumb = trackLen
	}
	off := int16(float32(trackLen-thumb) * pos)
	var tx, ty, tw, thh int16
	if vertical {
		tx, ty, tw, thh = x, y+thick-1+off, thick, thumb
	} else {
		tx, ty, tw, thh = x+thick-1+off, y, thumb, thick
	}
	c.FillRect(tx, ty, tw, thh, c.Role(RoleControl))
	c.FrameRect(tx, ty, tw, thh, c.Role(RoleLine))
	if vertical {
		g := GlyphThumbGrip
		gw, gh := int16(g.W)*c.Scale, int16(g.H)*c.Scale
		c.DrawSpriteMap(g, tx+(tw-gw)/2, ty+(thh-gh)/2, c.Role(RoleMuted), NoColor)
	} else {
		for k := int16(0); k < 3; k++ {
			c.VLine(tx+tw/2-2*c.Scale+2*k*c.Scale, ty+3*c.Scale, thick-6*c.Scale, c.Role(RoleMuted))
		}
	}
}

// ScrollBarTouch paints a 9/UX scroll bar and lets the finger work it: an
// arrow tap steps by 1/8, a tap on the track pages by 1/4, and a drag moves
// the thumb to follow the finger. It returns the new thumb position; a
// negative pos (nothing to scroll) and an inactive bar are not interactive.
func (c *Canvas) ScrollBarTouch(r Rect, vertical bool, pos float32, active bool, p *Pointer) float32 {
	length := r.W
	if vertical {
		length = r.H
	}
	thick := c.M.ScrollW
	if !active || pos < 0 || length < 3*thick || p == nil {
		c.ScrollBar(r.X, r.Y, length, vertical, pos, active)
		return pos
	}
	if pos > 1 {
		pos = 1
	}

	// Arrows at both ends.
	first := R(r.X, r.Y, thick, thick)
	last := first
	if vertical {
		last.Y = r.Y + r.H - thick
	} else {
		last.X = r.X + r.W - thick
	}
	if p.Tapped(first) {
		pos -= 0.125
	}
	if p.Tapped(last) {
		pos += 0.125
	}

	// The track either side of the thumb pages.
	thumb, trackLen := c.scrollThumb(r, length, vertical, pos)
	before, after := thumb, thumb
	if vertical {
		before.H = thumb.Y - (r.Y + thick - 1)
		before.Y = r.Y + thick - 1
		after.Y = thumb.Bottom()
		after.H = r.Y + r.H - thick - after.Y
	} else {
		before.W = thumb.X - (r.X + thick - 1)
		before.X = r.X + thick - 1
		after.X = thumb.Right()
		after.W = r.Right() - thick - after.X
	}
	if before.W > 0 && before.H > 0 && p.Tapped(before) {
		pos -= 0.25
	}
	if after.W > 0 && after.H > 0 && p.Tapped(after) {
		pos += 0.25
	}

	// A drag on the track maps the finger onto it. The arrows are excluded:
	// a press that began on an arrow must not jump the thumb when the finger
	// jitters past the tap tolerance.
	var track Rect
	if vertical {
		track = R(r.X, r.Y+thick, thick, length-2*thick)
	} else {
		track = R(r.X+thick, r.Y, length-2*thick, thick)
	}
	if p.Down() && p.DownIn(track) && p.Moved() && trackLen > thumb.H && trackLen > thumb.W {
		var f, start, span, size int16
		if vertical {
			f, start, span, size = p.Y, r.Y+thick-1, trackLen, thumb.H
		} else {
			f, start, span, size = p.X, r.X+thick-1, trackLen, thumb.W
		}
		if span > size {
			pos = float32(f-start-size/2) / float32(span-size)
		}
	}

	if pos < 0 {
		pos = 0
	}
	if pos > 1 {
		pos = 1
	}
	c.ScrollBar(r.X, r.Y, length, vertical, pos, active)
	return pos
}

// scrollThumb returns the thumb rectangle for a bar and the length of its
// track, so drawing and hit-testing agree.
func (c *Canvas) scrollThumb(r Rect, length int16, vertical bool, pos float32) (Rect, int16) {
	thick := c.M.ScrollW
	trackLen := length - 2*thick + 2
	size := c.M.ScrollThumbMin
	if trackLen/2 > size {
		size = trackLen / 2
	}
	if size > trackLen {
		size = trackLen
	}
	off := int16(float32(trackLen-size) * pos)
	if vertical {
		return R(r.X, r.Y+thick-1+off, thick, size), trackLen
	}
	return R(r.X+thick-1+off, r.Y, size, thick), trackLen
}

// Separator paints a dotted grey rule.
func (c *Canvas) Separator(x, y, w int16) {
	for xx := x; xx < x+w; xx += 2 {
		c.Set(xx, y, c.Role(RoleDisabled))
	}
}
