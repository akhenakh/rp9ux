package rp9ux

// Pointer is the edge state of a single touch point. Feed it the panel's
// coordinates every poll; ask it what happened.
//
// Many panels report (0,0) on the release sample. Pointer keeps the last
// pressed position, so a tap is tested against where the finger really was.
type Pointer struct {
	X, Y int16

	down     bool
	justDown bool
	justUp   bool
	pressX   int16
	pressY   int16
	moved    bool
	tapped   bool
}

// Update records a new sample. moved becomes true once the point has travelled
// more than a few pixels while down, which distinguishes a drag from a tap.
func (p *Pointer) Update(x, y int16, down bool) {
	p.justDown = false
	p.justUp = false
	p.tapped = false
	if down {
		p.X, p.Y = x, y
		if !p.down {
			p.pressX, p.pressY = x, y
			p.moved = false
			p.justDown = true
		}
		if x-p.pressX > 4 || p.pressX-x > 4 || y-p.pressY > 4 || p.pressY-y > 4 {
			p.moved = true
		}
		p.down = true
		return
	}
	if p.down {
		p.justUp = true
	}
	p.down = false
}

// Down reports whether the point is currently pressed.
func (p *Pointer) Down() bool { return p.down }

// JustPressed reports the sample that began a press.
func (p *Pointer) JustPressed() bool { return p.justDown }

// JustReleased reports the sample that ended a press.
func (p *Pointer) JustReleased() bool { return p.justUp }

// Moved reports whether the point has been dragged past the tap tolerance.
func (p *Pointer) Moved() bool { return p.moved }

// DownIn reports whether the finger is down and the press began inside r.
// Widgets use it to paint a pressed state while the finger rests on them.
func (p *Pointer) DownIn(r Rect) bool {
	return p.down && r.Contains(p.pressX, p.pressY)
}

// Pressed reports whether the press began inside r on this sample.
func (p *Pointer) Pressed(r Rect) bool {
	return p.justDown && r.Contains(p.X, p.Y)
}

// Tapped reports whether a press that began inside r was released inside r
// without a drag. A tap is consumed by the first widget that claims it, so a
// frame redrawn twice does not fire the same tap twice.
func (p *Pointer) Tapped(r Rect) bool {
	if !p.justUp || p.moved {
		return false
	}
	if r.Contains(p.X, p.Y) && r.Contains(p.pressX, p.pressY) {
		p.justUp = false
		p.tapped = true
		return true
	}
	return false
}

// TapConsumed reports whether a widget claimed a tap since the last sample.
// A frame that applied a tap changes state after drawing that widget, so
// firmware draws one more frame when this is true.
func (p *Pointer) TapConsumed() bool { return p.tapped }

// ClearTapConsumed acknowledges the redraw.
func (p *Pointer) ClearTapConsumed() { p.tapped = false }

// PressPoint returns where the current or last press started.
func (p *Pointer) PressPoint() (int16, int16) { return p.pressX, p.pressY }
