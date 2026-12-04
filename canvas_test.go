package rp9ux

import (
	"bytes"
	"strings"
	"testing"
)

func TestGlyphCoverage(t *testing.T) {
	for i := 0; i < glyphCount; i++ {
		if i == 0 {
			continue // space
		}
		empty := true
		for _, row := range glyphRows[i] {
			if row != 0 {
				empty = false
				break
			}
		}
		if empty {
			t.Errorf("glyph %q is empty", rune(glyphFirst+i))
		}
	}
}

func TestSpriteGeometry(t *testing.T) {
	sprites := map[string]*Sprite{
		"mark": IconMark, "alert-stop": IconAlertStop, "alert-note": IconAlertNote,
		"alert-caution": IconAlertCaution, "check": GlyphCheck, "mixed": GlyphMixed,
		"mod": GlyphMod, "submenu": GlyphSubmenu, "popup": GlyphPopup,
		"arrow-up": GlyphArrowUp, "arrow-right": GlyphArrowRight,
		"arrow-down": GlyphArrowDown, "arrow-left": GlyphArrowLeft,
		"radio": GlyphRadio, "thumbgrip": GlyphThumbGrip,
	}
	for name, s := range sprites {
		rows := strings.Split(s.Art(), "\n")
		if int16(len(rows)) != s.H {
			t.Errorf("%s: %d rows, H=%d", name, len(rows), s.H)
		}
		for y, row := range rows {
			if int16(len(row)) != s.W {
				t.Errorf("%s row %d: %d wide, W=%d", name, y, len(row), s.W)
			}
		}
	}
}

func TestSpritesAreSquare16(t *testing.T) {
	icons := map[string]*Sprite{
		"mark":          IconMark,
		"alert-stop":    IconAlertStop,
		"alert-note":    IconAlertNote,
		"alert-caution": IconAlertCaution,
	}
	for name, s := range icons {
		if s.W != 16 || s.H != 16 {
			t.Errorf("%s: %dx%d, want 16x16", name, s.W, s.H)
		}
		opaque := 0
		for y := int16(0); y < s.H; y++ {
			for x := int16(0); x < s.W; x++ {
				if _, ok := s.At(x, y); ok {
					opaque++
				}
			}
		}
		if opaque < 20 {
			t.Errorf("%s: only %d opaque pixels", name, opaque)
		}
	}
}

func TestFillRectNibbleEdges(t *testing.T) {
	c := New(24, 4)
	for start := int16(0); start < 4; start++ {
		for w := int16(1); w <= 6; w++ {
			c.Clear(Paper)
			c.FillRect(start, 0, w, 2, Ink)
			for y := int16(0); y < 2; y++ {
				for x := int16(0); x < 24; x++ {
					want := Paper
					if x >= start && x < start+w {
						want = Ink
					}
					if got := c.At(x, y); got != want {
						t.Fatalf("start=%d w=%d at %d,%d = %d, want %d", start, w, x, y, got, want)
					}
				}
			}
			c.FillRect(start, 0, w, 2, Paper)
			for y := int16(0); y < 2; y++ {
				for x := int16(0); x < 24; x++ {
					if c.At(x, y) != Paper {
						t.Fatalf("erase start=%d w=%d left %d at %d,%d", start, w, c.At(x, y), x, y)
					}
				}
			}
		}
	}
}

// TestRoundRectMatchesRoundInside pins the span-based fast path to the same
// shape the per-pixel corner test defines.
func TestRoundRectMatchesRoundInside(t *testing.T) {
	sizes := [][2]int16{{1, 1}, {7, 9}, {12, 12}, {17, 17}, {20, 10}, {30, 15}}
	radii := []int16{0, 1, 2, 3, 5, 7, 20}
	for _, sz := range sizes {
		wi, hi := int(sz[0]), int(sz[1])
		for _, radius := range radii {
			r := int(radius)
			if r > wi/2 {
				r = wi / 2
			}
			if r > hi/2 {
				r = hi / 2
			}
			for _, border := range []bool{false, true} {
				c := New(sz[0], sz[1])
				c.Clear(Paper)
				if border {
					c.RoundRect(0, 0, sz[0], sz[1], radius, NoColor, Ink)
				} else {
					c.RoundRect(0, 0, sz[0], sz[1], radius, Ink, NoColor)
				}
				for y := 0; y < hi; y++ {
					for x := 0; x < wi; x++ {
						want := roundInside(x, y, wi, hi, r)
						if border {
							want = want && (!roundInside(x-1, y, wi, hi, r) ||
								!roundInside(x+1, y, wi, hi, r) ||
								!roundInside(x, y-1, wi, hi, r) ||
								!roundInside(x, y+1, wi, hi, r))
						}
						if got := c.At(int16(x), int16(y)) == Ink; got != want {
							t.Fatalf("%dx%d r=%d border=%v: pixel %d,%d = %v, want %v",
								sz[0], sz[1], radius, border, x, y, got, want)
						}
					}
				}
			}
		}
	}
}

func TestFillRectOddWidth(t *testing.T) {
	c := New(19, 4)
	for start := int16(0); start < 4; start++ {
		for w := int16(1); w <= 6; w++ {
			c.Clear(Paper)
			c.FillRect(start, 0, w, 4, Ink)
			for y := int16(0); y < 4; y++ {
				for x := int16(0); x < 19; x++ {
					want := Paper
					if x >= start && x < start+w {
						want = Ink
					}
					if got := c.At(x, y); got != want {
						t.Fatalf("start=%d w=%d at %d,%d = %d, want %d", start, w, x, y, got, want)
					}
				}
			}
		}
	}
}

func TestInitResetsPresentationState(t *testing.T) {
	c := New(20, 20)
	c.presentedUp = true
	c.repainting = true
	c.savedClip = R(1, 2, 3, 4)
	pix := make([]uint8, (20*20+1)/2)
	band := make([]uint8, 20*BandRows*2)
	if !c.InitWith(20, 20, pix, band, Options{}) {
		t.Fatal("re-init failed")
	}
	if c.presentedUp || c.repainting || c.savedClip != (Rect{}) {
		t.Fatalf("presentation state survived re-init: up=%v repainting=%v saved=%+v",
			c.presentedUp, c.repainting, c.savedClip)
	}
}

func TestDirtyRectTracksPaint(t *testing.T) {
	c := New(64, 32)
	c.ClearDirty()
	if !c.Dirty().Empty() {
		t.Fatalf("fresh canvas not clean")
	}
	c.Set(5, 3, Ink)
	c.Set(10, 9, Paper)
	d := c.Dirty()
	if d.X != 5 || d.Y != 3 || d.W != 6 || d.H != 7 {
		t.Fatalf("dirty = %+v, want 5,3 6x7", d)
	}
	c.ClearDirty()
	if !c.Dirty().Empty() {
		t.Fatalf("clear did not reset")
	}
}

func TestClipping(t *testing.T) {
	c := New(16, 16)
	c.Clear(Paper)
	c.PushClip(R(4, 4, 4, 4))
	c.FillRect(0, 0, 16, 16, Ink)
	c.PopClip()
	if c.At(3, 3) != Paper || c.At(4, 4) != Ink || c.At(7, 7) != Ink || c.At(8, 8) != Paper {
		t.Fatalf("clip failed: %v %v %v %v", c.At(3, 3), c.At(4, 4), c.At(7, 7), c.At(8, 8))
	}
}

type fakeSink struct {
	calls int
	bytes int
	last  Rect
}

func (f *fakeSink) DrawRGBBitmap8(x, y int16, data []uint8, w, h int16) error {
	f.calls++
	f.bytes += len(data)
	f.last = R(x, y, w, h)
	return nil
}

func TestFlushMatchesDirtyRect(t *testing.T) {
	c := New(320, 240)
	c.Clear(Paper)
	c.ClearDirty()
	c.FillRect(10, 20, 30, 10, Ink)
	var s fakeSink
	if err := c.Flush(&s); err != nil {
		t.Fatal(err)
	}
	if s.last != R(10, 28, 30, 2) {
		t.Fatalf("last band %+v", s.last)
	}
	if s.bytes != 30*10*2 {
		t.Fatalf("sent %d bytes, want %d", s.bytes, 30*10*2)
	}
	wantCalls := (10 + int(BandRows) - 1) / int(BandRows)
	if s.calls != wantCalls {
		t.Fatalf("calls = %d, want %d", s.calls, wantCalls)
	}
	if !c.Dirty().Empty() {
		t.Fatalf("dirty after flush")
	}
}

func TestThemesSwapPalette(t *testing.T) {
	c := New(8, 8)
	c.SetTheme(&DarkTheme)
	if c.RGB565(Paper) == hexRGB(LightPalette[Paper]) {
		t.Fatalf("dark theme kept the light paper")
	}
}

func TestBoldOption(t *testing.T) {
	c := NewWith(320, 240, Options{Bold: true})
	if !c.Body.Bold || !c.Small.Bold || !c.Mono.Bold {
		t.Fatal("bold option did not embolden the text faces")
	}
	if c.Body.Advance != FontBody.Advance+1 {
		t.Fatalf("body advance = %d, want %d", c.Body.Advance, FontBody.Advance+1)
	}
}

func TestScaleOption(t *testing.T) {
	c := NewWith(320, 240, Options{Scale: 3})
	if c.Scale != 3 {
		t.Fatalf("scale = %d, want 3", c.Scale)
	}
	if c.M.ButtonH != DefaultMetrics().ButtonH*3 {
		t.Fatalf("button height = %d, want 3x", c.M.ButtonH)
	}
	if c.Body.Scale != 3 {
		t.Fatalf("body scale = %d, want 3", c.Body.Scale)
	}
}

func TestParagraphWraps(t *testing.T) {
	c := New(140, 100)
	l := c.Flow(R(0, 0, 140, 100), nil)
	l.Paragraph("one two three four five six seven eight nine ten")
	_, y := l.Cursor()
	if y < c.Body.LineHeight*2 {
		t.Fatalf("paragraph height = %d, want at least two lines", y)
	}

	short := c.Flow(R(0, 0, 140, 100), nil)
	short.Paragraph("short text")
	if _, y2 := short.Cursor(); y2 != c.Body.LineHeight+c.M.ControlGap {
		t.Fatalf("short paragraph height = %d, want one line", y2)
	}
}

type captureSink struct {
	data []byte
}

func (s *captureSink) DrawRGBBitmap8(x, y int16, data []uint8, w, h int16) error {
	s.data = append(s.data, data...)
	return nil
}

// TestFlushOddEdges flushes rectangles that start and end mid-byte: the
// packed framebuffer path must emit the same RGB565 words as reading pixels.
func TestFlushPackedEdges(t *testing.T) {
	for start := int16(0); start < 4; start++ {
		for width := int16(1); width <= 7; width++ {
			c := New(19, 6)
			for y := int16(0); y < 6; y++ {
				for x := int16(0); x < 19; x++ {
					c.Set(x, y, Color((int(x)+int(y))%NumColors))
				}
			}
			c.ClearDirty()
			c.Damage(R(start, 1, width, 3))
			d, _ := c.TakeDamage()
			c.touch(d.X, d.Y, d.W, d.H)
			var s captureSink
			if err := c.Flush(&s); err != nil {
				t.Fatal(err)
			}
			var want []byte
			for y := int16(1); y < 4; y++ {
				for x := start; x < start+width; x++ {
					v := c.pal[c.At(x, y)]
					want = append(want, uint8(v>>8), uint8(v))
				}
			}
			if !bytes.Equal(s.data, want) {
				t.Fatalf("start=%d width=%d: flushed %d bytes %v, want %d %v", start, width, len(s.data), s.data, len(want), want)
			}
		}
	}
}
