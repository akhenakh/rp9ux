package rp9ux

// FrameRectT paints an outline t pixels thick.
func (c *Canvas) FrameRectT(x, y, w, h, t int16, col Color) {
	if t <= 0 || w <= 0 || h <= 0 {
		return
	}
	c.FillRect(x, y, w, t, col)
	c.FillRect(x, y+h-t, w, t, col)
	c.FillRect(x, y, t, h, col)
	c.FillRect(x+w-t, y, t, h, col)
}

// Screen fills the display with the theme's face colour and returns the whole
// screen as the app's content rectangle.
//
// This is the root of a single-app interface: no desktop, no pattern, no
// window chrome. A 7" panel gets the same layout as a 2" one because New
// scales the metrics and fonts with the panel.
func (c *Canvas) Screen() Rect {
	c.nHits = 0
	c.FillRect(0, 0, c.W, c.H, c.Role(RoleFace))
	return R(0, 0, c.W, c.H)
}

// Header paints an app header band on the face colour: the title in the system
// face, an optional status right aligned, and a rule under it. It returns the
// content rectangle below the band.
func (c *Canvas) Header(title, status string) Rect {
	h := c.M.HeaderH
	// The content rectangle is known before drawing, so a clipped repaint of
	// a control below the header skips the title and status entirely.
	content := R(0, h, c.W, c.H-h)
	if c.Clipped(R(0, 0, c.W, h)) {
		return content
	}
	c.FillRect(0, 0, c.W, h, c.Role(RoleFace))
	c.DrawText(c.Sys, c.M.DialogMargin, (h-c.Sys.Height)/2, title, c.Role(RoleText))
	if status != "" {
		tw := c.TextWidth(c.Small, status)
		c.DrawText(c.Small, c.W-c.M.DialogMargin-tw, (h-c.Small.Height)/2, status, c.Role(RoleSecondary))
	}
	c.HLine(0, h-1, c.W, c.Role(RoleLine))
	return content
}

// Caption paints a section label in the small face and returns the height it
// took, including the gap after it.
func (c *Canvas) Caption(x, y int16, s string) int16 {
	c.DrawText(c.Small, x, y, s, c.Role(RoleSecondary))
	return c.Small.Height + c.M.CaptionGap
}

// Dialog paints a 9/UX modal: a frame, a teal band and an inner frame, with no
// title bar. It returns the content rectangle inside the frames.
func (c *Canvas) Dialog(r Rect) Rect {
	k := c.Scale
	t := k
	c.FillRect(r.X, r.Y, r.W, r.H, c.Role(RoleFace))
	c.FrameRectT(r.X, r.Y, r.W, r.H, t, c.Role(RoleLine))
	c.FrameRectT(r.X+2*k, r.Y+2*k, r.W-4*k, r.H-4*k, 2*k, c.Role(RoleDialogBand))
	c.FrameRectT(r.X+4*k, r.Y+4*k, r.W-8*k, r.H-8*k, t, c.Role(RoleLine))
	in := 5 * k
	return R(r.X+in, r.Y+in, r.W-2*in, r.H-2*in)
}

// Modal fills the screen with a dialog frame and returns its content
// rectangle: the fullscreen modal pattern a small panel uses instead of
// floating windows.
func (c *Canvas) Modal() Rect {
	m := c.M.DialogMargin / 2
	return c.Dialog(R(m, m, c.W-2*m, c.H-2*m))
}

// CenteredDialog paints a dialog of w by h centred on the screen and returns
// its content rectangle. It is the modal a message box uses; a wizard step
// uses Modal instead.
func (c *Canvas) CenteredDialog(w, h int16) Rect {
	if w > c.W-4*c.Scale {
		w = c.W - 4*c.Scale
	}
	if h > c.H-4*c.Scale {
		h = c.H - 4*c.Scale
	}
	return c.Dialog(R((c.W-w)/2, (c.H-h)/2, w, h))
}

// Rule paints a one pixel horizontal rule.
func (c *Canvas) Rule(x, y, w int16) {
	c.HLine(x, y, w, c.Role(RoleLine))
}
