package rp9ux

// Rect is a rectangle in framebuffer pixels.
type Rect struct {
	X, Y, W, H int16
}

// R builds a Rect.
func R(x, y, w, h int16) Rect { return Rect{X: x, Y: y, W: w, H: h} }

// Empty reports whether the rectangle covers no pixels.
func (r Rect) Empty() bool { return r.W <= 0 || r.H <= 0 }

// Right is the first x past the rectangle.
func (r Rect) Right() int16 { return r.X + r.W }

// Bottom is the first y past the rectangle.
func (r Rect) Bottom() int16 { return r.Y + r.H }

// Contains reports whether a point is inside the rectangle.
func (r Rect) Contains(px, py int16) bool {
	return px >= r.X && py >= r.Y && px < r.Right() && py < r.Bottom()
}

// Inset shrinks the rectangle by n on every side.
func (r Rect) Inset(n int16) Rect {
	return Rect{X: r.X + n, Y: r.Y + n, W: r.W - 2*n, H: r.H - 2*n}
}

// Intersect returns the overlap of two rectangles, which may be empty.
func (r Rect) Intersect(o Rect) Rect {
	x0, y0 := r.X, r.Y
	if o.X > x0 {
		x0 = o.X
	}
	if o.Y > y0 {
		y0 = o.Y
	}
	x1, y1 := r.Right(), r.Bottom()
	if o.Right() < x1 {
		x1 = o.Right()
	}
	if o.Bottom() < y1 {
		y1 = o.Bottom()
	}
	return Rect{X: x0, Y: y0, W: x1 - x0, H: y1 - y0}
}

// unionRect returns the smallest rectangle covering both a and b.
func unionRect(a, b Rect) Rect {
	x0, y0 := a.X, a.Y
	if b.X < x0 {
		x0 = b.X
	}
	if b.Y < y0 {
		y0 = b.Y
	}
	x1, y1 := a.Right(), a.Bottom()
	if b.Right() > x1 {
		x1 = b.Right()
	}
	if b.Bottom() > y1 {
		y1 = b.Bottom()
	}
	return Rect{X: x0, Y: y0, W: x1 - x0, H: y1 - y0}
}

// dirtyRect tracks the bounding box of everything painted since the last
// flush. x1/y1 are exclusive.
type dirtyRect struct {
	x0, y0, x1, y1 int16
	empty          bool
}

// Canvas is a 4-bit indexed framebuffer with two pixels per byte.
//
// Painting marks a dirty rectangle; Flush sends only that rectangle to the
// panel. A Canvas can own its buffers (New) or use caller-owned ones (Init),
// which is what a firmware with a static framebuffer wants.
type Canvas struct {
	W, H int16

	// Scale is the UI scale chosen at construction: 1 for a 320x240 panel,
	// 2 for an 800x480 one. Metrics and fonts are already scaled by it.
	Scale int16

	// Bold reports whether the body, small and mono faces are emboldened.
	Bold bool

	// M holds the pixel sizes the widgets draw with.
	M Metrics

	// The scaled faces widgets use. They point into fs, so no font is
	// allocated per canvas.
	Sys, Body, Small, Mono, Title *Font
	fs                            fontSet

	pix  []uint8
	clip Rect
	dirt dirtyRect

	// damage is the region widgets marked as changed (a tapped control, a
	// pressed button). The firmware repaints the frame clipped to it, so a
	// tap pushes a few hundred bytes instead of a whole screen.
	damage     Rect
	damageFull bool

	// hits are the interactive rectangles of the frame being drawn. The
	// firmware reads the previous frame's map to clip a touch redraw to the
	// widget under the finger.
	hits  [128]Rect
	nHits int

	savedClip  Rect
	repaint    Rect
	repainting bool

	// presentedUp tracks the release sample a Present has already clipped
	// for. Pointer keeps JustReleased set until the next Update, and a
	// firmware only feeds Update on edges, so idle frames must not keep
	// clipping to the released widget.
	presentedUp bool

	theme *Theme
	pal   [NumColors]uint16
	// palBE is pal split into the big-endian bytes Flush writes, so the
	// inner pixel loop does not shift and mask every pixel.
	palBE [NumColors][2]uint8
	// Flush converts rows through this buffer, bandRows rows at a time.
	line     []uint8
	bandRows int16

	clipStack [8]Rect
	clipDepth int
}

// BandRows is how many rows Flush converts per SPI window. Two rows keep the
// flush buffer at 4 bytes per pixel, well under a kilobyte on a 320 wide panel.
const BandRows = 2

// MaxScale is the largest Options.Scale InitWith accepts.
const MaxScale = 4

// AutoScale returns the UI scale New picks for a panel.
func AutoScale(w, h int16) int16 {
	k := w / 400
	if h/240 < k {
		k = h / 240
	}
	if k < 1 {
		k = 1
	}
	if k > 3 {
		k = 3
	}
	return k
}

// Options selects how the interface is scaled and drawn. The zero value picks
// a scale from the panel size and keeps the regular face.
type Options struct {
	// Scale multiplies metrics and fonts together: 1 for a 320x240 panel,
	// 2 for 800x480. Zero picks one from the panel size. Values are 1..4.
	Scale int16

	// Bold emboldens the body, small and mono faces without growing the
	// layout. On a small, dense panel (a 2" 320x240) this is often more
	// readable than a 2x scale, which halves the logical screen.
	Bold bool
}

// Init sets the canvas up on caller-owned buffers: pix holds w*h/2 bytes and
// band holds w*BandRows*2 bytes. It returns false when either is too small,
// so a firmware can keep both as static arrays and allocate nothing.
func (c *Canvas) Init(w, h int16, pix, band []uint8) bool {
	return c.InitWith(w, h, pix, band, Options{})
}

// InitWith is Init with an explicit scale and weight.
func (c *Canvas) InitWith(w, h int16, pix, band []uint8, o Options) bool {
	if w <= 0 || h <= 0 {
		return false
	}
	need := (int(w)*int(h) + 1) / 2
	if len(pix) < need {
		return false
	}
	rows := int16(BandRows)
	if h < rows {
		rows = h
	}
	bandNeed := int(w) * int(rows) * 2
	if len(band) < bandNeed {
		return false
	}
	k := o.Scale
	if k <= 0 {
		k = AutoScale(w, h)
	}
	if k > MaxScale {
		k = MaxScale
	}
	if k < 1 {
		k = 1
	}
	c.W, c.H, c.Scale = w, h, k
	c.Bold = o.Bold
	c.M = DefaultMetrics().Scaled(k)
	// Build the scaled faces in the canvas: no static font table and no init
	// pass, so a canvas allocates nothing and costs nothing until it exists.
	c.fs = fontSet{
		Sys:   FontSystem.Scaled(k),
		Body:  FontBody.Scaled(k),
		Small: FontSmall.Scaled(k),
		Mono:  FontMono.Scaled(k),
		Title: FontTitle.Scaled(k),
	}
	if o.Bold {
		bolden(&c.fs)
	}
	c.Sys, c.Body, c.Small, c.Mono, c.Title = &c.fs.Sys, &c.fs.Body, &c.fs.Small, &c.fs.Mono, &c.fs.Title
	c.pix = pix[:need]
	c.line = band[:bandNeed]
	c.bandRows = rows
	c.clip = R(0, 0, w, h)
	c.clipDepth = 0
	c.dirt.empty = true
	c.nHits = 0
	c.repainting = false
	c.savedClip = Rect{}
	c.presentedUp = false
	c.SetTheme(&LightTheme)
	c.damage = Rect{}
	c.damageFull = false
	return true
}

// New allocates the framebuffer and the flush band for a panel. Firmware with
// a fixed static buffer should call Init instead.
func New(w, h int16) *Canvas {
	return NewWith(w, h, Options{})
}

// NewWith is New with an explicit scale and weight.
func NewWith(w, h int16, o Options) *Canvas {
	rows := int16(BandRows)
	if h < rows {
		rows = h
	}
	c := new(Canvas)
	if !c.InitWith(w, h,
		make([]uint8, (int(w)*int(h)+1)/2),
		make([]uint8, int(w)*int(rows)*2), o) {
		panic("rp9ux: bad canvas size")
	}
	return c
}

// SetTheme swaps the palette and role assignments and repaints everything on
// the next flush.
func (c *Canvas) SetTheme(t *Theme) {
	if t == nil {
		return
	}
	c.theme = t
	for i := 0; i < NumColors; i++ {
		v := hexRGB(t.Pal[i])
		c.pal[i] = v
		c.palBE[i] = [2]uint8{uint8(v >> 8), uint8(v)}
	}
	c.Invalidate()
	c.DamageFull()
}

// Theme returns the active theme.
func (c *Canvas) Theme() *Theme { return c.theme }

// Invalidate marks the whole canvas for the next flush.
func (c *Canvas) Invalidate() {
	c.dirt = dirtyRect{x0: 0, y0: 0, x1: c.W, y1: c.H, empty: false}
}

// Clear fills the whole canvas.
func (c *Canvas) Clear(col Color) {
	c.FillRect(0, 0, c.W, c.H, col)
}

// PushClip intersects the current clip with r.
func (c *Canvas) PushClip(r Rect) {
	if c.clipDepth >= len(c.clipStack) {
		return
	}
	c.clipStack[c.clipDepth] = c.clip
	c.clipDepth++
	c.clip = c.clip.Intersect(r)
}

// PopClip restores the previous clip rectangle.
func (c *Canvas) PopClip() {
	if c.clipDepth == 0 {
		return
	}
	c.clipDepth--
	c.clip = c.clipStack[c.clipDepth]
}

// Clip returns the current clip rectangle.
func (c *Canvas) Clip() Rect { return c.clip }

func (c *Canvas) touch(x, y, w, h int16) {
	if w <= 0 || h <= 0 {
		return
	}
	x1, y1 := x+w, y+h
	if c.dirt.empty {
		c.dirt = dirtyRect{x, y, x1, y1, false}
		return
	}
	if x < c.dirt.x0 {
		c.dirt.x0 = x
	}
	if y < c.dirt.y0 {
		c.dirt.y0 = y
	}
	if x1 > c.dirt.x1 {
		c.dirt.x1 = x1
	}
	if y1 > c.dirt.y1 {
		c.dirt.y1 = y1
	}
}

// Dirty returns the rectangle painted since the last flush.
func (c *Canvas) Dirty() Rect {
	if c.dirt.empty {
		return Rect{}
	}
	return R(c.dirt.x0, c.dirt.y0, c.dirt.x1-c.dirt.x0, c.dirt.y1-c.dirt.y0)
}

// ClearDirty forgets the pending rectangle.
func (c *Canvas) ClearDirty() { c.dirt.empty = true }

// Damage records that r changed and must be repainted. Widgets call it when a
// tap changes them; an app calls it for anything it draws itself.
func (c *Canvas) Damage(r Rect) {
	if c.damageFull {
		return
	}
	r = r.Intersect(R(0, 0, c.W, c.H))
	if r.Empty() {
		return
	}
	if c.damage.Empty() {
		c.damage = r
		return
	}
	x0, y0 := c.damage.X, c.damage.Y
	x1, y1 := c.damage.Right(), c.damage.Bottom()
	if r.X < x0 {
		x0 = r.X
	}
	if r.Y < y0 {
		y0 = r.Y
	}
	if r.Right() > x1 {
		x1 = r.Right()
	}
	if r.Bottom() > y1 {
		y1 = r.Bottom()
	}
	c.damage = R(x0, y0, x1-x0, y1-y0)
}

// DamageFull marks the whole screen for the next repaint, for a page or theme
// change.
func (c *Canvas) DamageFull() {
	c.damageFull = true
	c.damage = R(0, 0, c.W, c.H)
}

// HasDamage reports whether a partial repaint is pending.
func (c *Canvas) HasDamage() bool { return c.damageFull || !c.damage.Empty() }

// TakeDamage returns and clears the pending damage. A firmware draws the
// frame, then if damage exists, clears the dirty rectangle, calls SetRepaint
// and draws again: only the damaged region reaches the panel.
func (c *Canvas) TakeDamage() (Rect, bool) {
	if !c.HasDamage() {
		return Rect{}, false
	}
	r := c.damage
	c.damage = Rect{}
	c.damageFull = false
	return r, true
}

// SetRepaint clips all drawing to r, so a frame can be rebuilt while only the
// damaged rectangle is touched. Pair it with ClearRepaint.
func (c *Canvas) SetRepaint(r Rect) {
	if c.repainting {
		c.ClearRepaint()
	}
	c.savedClip = c.clip
	c.clip = c.clip.Intersect(r)
	c.repaint = c.clip
	c.repainting = true
}

// ClearRepaint restores the clip saved by SetRepaint.
func (c *Canvas) ClearRepaint() {
	if !c.repainting {
		return
	}
	c.clip = c.savedClip
	c.repainting = false
}

// Hit registers an interactive rectangle for the frame being drawn. Widgets
// and hand-drawn controls call it; the firmware looks one up to clip a touch
// redraw.
func (c *Canvas) Hit(r Rect) {
	if c.nHits < len(c.hits) {
		c.hits[c.nHits] = r
		c.nHits++
	}
}

// HitAt returns the topmost registered widget under a point.
func (c *Canvas) HitAt(x, y int16) (Rect, bool) {
	for i := c.nHits - 1; i >= 0; i-- {
		if c.hits[i].Contains(x, y) {
			return c.hits[i], true
		}
	}
	return Rect{}, false
}

// Clipped reports whether r lies completely outside the current repaint
// region, so a widget can skip drawing (and its glyph loops) entirely.
func (c *Canvas) Clipped(r Rect) bool {
	return c.repainting && r.Intersect(c.repaint).Empty()
}

// Set paints one pixel.
func (c *Canvas) Set(x, y int16, col Color) {
	if !c.clip.Contains(x, y) {
		return
	}
	c.setUnclipped(x, y, col)
	c.touch(x, y, 1, 1)
}

func (c *Canvas) setUnclipped(x, y int16, col Color) {
	c.setIndex(int(y)*int(c.W)+int(x), col)
}

// setIndex writes a pixel by linear index, with no clip test. Drawing loops
// that have already proved the pixel is inside the clip use it to avoid a
// bounds check and a multiply per pixel.
func (c *Canvas) setIndex(i int, col Color) {
	if i&1 == 0 {
		c.pix[i>>1] = c.pix[i>>1]&0x0F | uint8(col)<<4
	} else {
		c.pix[i>>1] = c.pix[i>>1]&0xF0 | uint8(col)&0x0F
	}
}

// At reads one pixel.
func (c *Canvas) At(x, y int16) Color {
	if x < 0 || y < 0 || x >= c.W || y >= c.H {
		return Ink
	}
	i := int(y)*int(c.W) + int(x)
	if i&1 == 0 {
		return Color(c.pix[i>>1] >> 4)
	}
	return Color(c.pix[i>>1] & 0x0F)
}

// FillRect paints a solid rectangle, clipped to the current clip.
func (c *Canvas) FillRect(x, y, w, h int16, col Color) {
	if w <= 0 || h <= 0 {
		return
	}
	x0, y0 := int(x), int(y)
	x1, y1 := x0+int(w), y0+int(h)
	cx0, cy0 := int(c.clip.X), int(c.clip.Y)
	cx1, cy1 := cx0+int(c.clip.W), cy0+int(c.clip.H)
	if x0 < cx0 {
		x0 = cx0
	}
	if y0 < cy0 {
		y0 = cy0
	}
	if x1 > cx1 {
		x1 = cx1
	}
	if y1 > cy1 {
		y1 = cy1
	}
	if x0 >= x1 || y0 >= y1 {
		return
	}
	hi := uint8(col) << 4
	lo := uint8(col) & 0x0F
	full := hi | lo
	W := int(c.W)
	for yy := y0; yy < y1; yy++ {
		base := yy * W
		i := base + x0
		end := base + x1
		// Align on the linear pixel index, not on x: an odd width flips the
		// nibble order from row to row.
		if i&1 == 1 {
			c.pix[i>>1] = c.pix[i>>1]&0xF0 | lo
			i++
		}
		n := (end - i) >> 1
		if n > 0 {
			p := i >> 1
			row := c.pix[p : p+n]
			for k := range row {
				row[k] = full
			}
			i += n << 1
		}
		if i < end {
			c.pix[i>>1] = c.pix[i>>1]&0x0F | hi
		}
	}
	c.touch(int16(x0), int16(y0), int16(x1-x0), int16(y1-y0))
}

// HLine paints a horizontal run.
func (c *Canvas) HLine(x, y, w int16, col Color) { c.FillRect(x, y, w, 1, col) }

// VLine paints a vertical run.
func (c *Canvas) VLine(x, y, h int16, col Color) { c.FillRect(x, y, 1, h, col) }

// FrameRect paints a one pixel outline.
func (c *Canvas) FrameRect(x, y, w, h int16, col Color) {
	if w <= 0 || h <= 0 {
		return
	}
	c.FillRect(x, y, w, 1, col)
	c.FillRect(x, y+h-1, w, 1, col)
	c.FillRect(x, y, 1, h, col)
	c.FillRect(x+w-1, y, 1, h, col)
}

// Line paints a Bresenham line, clipped per pixel.
func (c *Canvas) Line(x0, y0, x1, y1 int16, col Color) {
	dx := x1 - x0
	if dx < 0 {
		dx = -dx
	}
	dy := y1 - y0
	if dy < 0 {
		dy = -dy
	}
	sx, sy := int16(1), int16(1)
	if x0 > x1 {
		sx = -1
	}
	if y0 > y1 {
		sy = -1
	}
	err := dx - dy
	for {
		c.Set(x0, y0, col)
		if x0 == x1 && y0 == y1 {
			return
		}
		e2 := 2 * err
		if e2 > -dy {
			err -= dy
			x0 += sx
		}
		if e2 < dx {
			err += dx
			y0 += sy
		}
	}
}

// roundInside reports whether (px, py) is inside a w*h rounded rectangle of
// radius r, and whether it sits on the border.
func roundInside(px, py, w, h, r int) bool {
	if px < 0 || py < 0 || px >= w || py >= h {
		return false
	}
	if r > w/2 {
		r = w / 2
	}
	if r > h/2 {
		r = h / 2
	}
	// Clamp the point to the corner-circle centre: the distance to the
	// rounded corner only matters outside the straight edges.
	cx := px
	if cx < r {
		cx = r
	}
	if cx > w-1-r {
		cx = w - 1 - r
	}
	cy := py
	if cy < r {
		cy = r
	}
	if cy > h-1-r {
		cy = h - 1 - r
	}
	dx, dy := px-cx, py-cy
	return dx*dx+dy*dy <= r*r+r*3/5
}

// roundSpan returns the inclusive horizontal span of a rounded rectangle row.
func roundSpan(y, w, h, r int) (int, int) {
	a := 0
	for a < w && !roundInside(a, y, w, h, r) {
		a++
	}
	if a >= w {
		return 0, -1
	}
	if w >= 2*r+1 {
		// The centre clamp is a real interval, so the shape is symmetric.
		return a, w - 1 - a
	}
	b := w - 1
	for b > a && !roundInside(b, y, w, h, r) {
		b--
	}
	return a, b
}

// roundRectSpan is roundSpan with the straight middle band short-circuited.
func roundRectSpan(y, w, h, r int) (int, int) {
	if y < 0 || y >= h {
		return 0, -1
	}
	if y >= r && y < h-r {
		return 0, w - 1
	}
	return roundSpan(y, w, h, r)
}

// RoundRect paints a filled rounded rectangle with an optional 1 px border.
// Pass NoColor for fill or border to skip that layer.
//
// Each row is one span: a rounded rect is row-convex, so a button or a circle
// costs a fill per row instead of a distance test and a clipped pixel write
// per pixel. The border is the set of inside pixels with an outside neighbour,
// which the row spans answer directly.
func (c *Canvas) RoundRect(x, y, w, h, radius int16, fill, border Color) {
	if w <= 0 || h <= 0 {
		return
	}
	rr := R(x, y, w, h)
	if c.Clipped(rr) {
		return
	}
	if fill == NoColor && border == NoColor {
		return
	}
	wi, hi := int(w), int(h)
	r := int(radius)
	if r > wi/2 {
		r = wi / 2
	}
	if r > hi/2 {
		r = hi / 2
	}
	if r < 0 {
		r = 0
	}

	if r == 0 {
		if fill != NoColor {
			c.FillRect(x, y, w, h, fill)
		}
		if border != NoColor {
			c.FrameRect(x, y, w, h, border)
		}
		return
	}

	// The rows between the corner arcs are one full-width band.
	mid := r < hi-r
	if mid && fill != NoColor {
		c.FillRect(x, y+int16(r), w, int16(hi-2*r), fill)
	}

	aPrev, bPrev := 0, -1
	aCur, bCur := roundRectSpan(0, wi, hi, r)
	for yy := 0; yy < hi; yy++ {
		aNext, bNext := roundRectSpan(yy+1, wi, hi, r)
		if aCur <= bCur {
			yy16 := y + int16(yy)
			if fill != NoColor && !(mid && yy >= r && yy < hi-r) {
				c.FillRect(x+int16(aCur), yy16, int16(bCur-aCur+1), 1, fill)
			}
			if border != NoColor {
				c.Set(x+int16(aCur), yy16, border)
				if bCur != aCur {
					c.Set(x+int16(bCur), yy16, border)
				}
				// A pixel whose neighbour above or below is outside the
				// shape is on the border. Row spans make that an HLine.
				if aPrev > bPrev {
					c.HLine(x+int16(aCur), yy16, int16(bCur-aCur+1), border)
				} else {
					if aCur < aPrev {
						c.HLine(x+int16(aCur), yy16, int16(aPrev-aCur), border)
					}
					if bCur > bPrev {
						c.HLine(x+int16(bPrev+1), yy16, int16(bCur-bPrev), border)
					}
				}
				if aNext > bNext {
					c.HLine(x+int16(aCur), yy16, int16(bCur-aCur+1), border)
				} else {
					if aCur < aNext {
						c.HLine(x+int16(aCur), yy16, int16(aNext-aCur), border)
					}
					if bCur > bNext {
						c.HLine(x+int16(bNext+1), yy16, int16(bCur-bNext), border)
					}
				}
			}
		}
		aPrev, bPrev = aCur, bCur
		aCur, bCur = aNext, bNext
	}

	// Touch only the part of the rect inside the clip; an unclipped touch
	// would mark the whole widget dirty even when it was not repainted.
	if cr := rr.Intersect(c.clip); !cr.Empty() {
		c.touch(cr.X, cr.Y, cr.W, cr.H)
	}
}

// Sprite is an asset grid: W*H palette letters stored as one string constant,
// one row per line (stride W+1). It is a size and a slice of spriteArt, so it
// lives in flash and holds no pointer of its own.
type Sprite struct {
	W, H int16
	off  uint16
	n    uint16
}

// Art returns the sprite's source grid.
func (s *Sprite) Art() string { return spriteArt[s.off : s.off+s.n] }

// At returns the colour at (x, y) and whether the pixel is opaque.
func (s *Sprite) At(x, y int16) (Color, bool) {
	if x < 0 || y < 0 || x >= s.W || y >= s.H {
		return NoColor, false
	}
	i := int(y)*int(s.W+1) + int(x)
	if i >= int(s.n) {
		return NoColor, false
	}
	ch := spriteArt[int(s.off)+i]
	if ch == '.' || ch == '\n' {
		return NoColor, false
	}
	return paletteLetters[ch], true
}

// DrawSprite blits an icon at the canvas scale, leaving transparent pixels
// alone.
func (c *Canvas) DrawSprite(s *Sprite, x, y int16) {
	if s == nil {
		return
	}
	k := c.Scale
	if k < 1 {
		k = 1
	}
	if c.Clipped(R(x, y, s.W*k, s.H*k)) {
		return
	}
	art := s.Art()
	stride := int(s.W) + 1
	for yy := int16(0); yy < s.H; yy++ {
		row := int(yy) * stride
		for xx := int16(0); xx < s.W; xx++ {
			i := row + int(xx)
			if i >= len(art) {
				continue
			}
			ch := art[i]
			if ch == '.' || ch == '\n' {
				continue
			}
			col := paletteLetters[ch]
			if k == 1 {
				c.Set(x+xx, y+yy, col)
			} else {
				c.FillRect(x+xx*k, y+yy*k, k, k, col)
			}
		}
	}
}

// DrawSpriteMap blits a glyph at the canvas scale, giving its K pixels fg and
// its W pixels bg. Pass NoColor for bg to keep the background.
func (c *Canvas) DrawSpriteMap(s *Sprite, x, y int16, fg, bg Color) {
	if s == nil {
		return
	}
	k := c.Scale
	if k < 1 {
		k = 1
	}
	if c.Clipped(R(x, y, s.W*k, s.H*k)) {
		return
	}
	art := s.Art()
	stride := int(s.W) + 1
	for yy := int16(0); yy < s.H; yy++ {
		row := int(yy) * stride
		for xx := int16(0); xx < s.W; xx++ {
			i := row + int(xx)
			if i >= len(art) {
				continue
			}
			ch := art[i]
			if ch == '.' || ch == '\n' {
				continue
			}
			out := paletteLetters[ch]
			switch out {
			case Ink:
				out = fg
			case Paper:
				if bg == NoColor {
					continue
				}
				out = bg
			}
			if k == 1 {
				c.Set(x+xx, y+yy, out)
			} else {
				c.FillRect(x+xx*k, y+yy*k, k, k, out)
			}
		}
	}
}
