package rp9ux

// One 5x7 bitmap face, drawn from static data. There is no map and no
// per-glyph allocation: the art lives in a single string constant in flash,
// the 95 decoded glyphs in a fixed 760 byte array, and every font is a small
// value that indexes the table.

const (
	glyphFirst   = 32 // space
	glyphCount   = 95 // printable ASCII, space to '~'
	glyphRowsN   = 8  // seven rows plus a descender row
	glyphDefault = '?'
)

// glyphRows holds the decoded face: 95 glyphs, 8 rows, 5 bits per row.
var glyphRows [glyphCount][glyphRowsN]uint8

// glyphArt is the source of the face: the 95 printable ASCII runes in order,
// each with 8 rows of 5 pixels separated by '/', and glyphs separated by '|'.
// Adjacent string literals are folded at compile time, so this is one string
// in flash and copies nothing into RAM.
var glyphArt = "" +
	"...../...../...../...../...../...../...../.....|" + // space
	"..#../..#../..#../..#../..#../...../..#../.....|" + // !
	".#.#./.#.#./...../...../...../...../...../.....|" + // "
	".#.#./.#.#./#####/.#.#./#####/.#.#./.#.#./.....|" + // #
	"..#../.####/#.#../.###./..#.#/####./..#../.....|" + // $
	"##..#/##..#/...#./..#../.#.../#..##/#..##/.....|" + // %
	".##../#..#./#.#../.#.../#.#.#/#..#./.##.#/.....|" + // &
	"..#../..#../...../...../...../...../...../.....|" + // '
	"...#./..#../.#.../.#.../.#.../..#../...#./.....|" + // (
	".#.../..#../...#./...#./...#./..#../.#.../.....|" + // )
	"...../..#../#.#.#/.###./#.#.#/..#../...../.....|" + // *
	"...../..#../..#../#####/..#../..#../...../.....|" + // +
	"...../...../...../...../...../..#../.#.../.....|" + // ,
	"...../...../...../#####/...../...../...../.....|" + // -
	"...../...../...../...../...../...../..#../.....|" + // .
	"....#/....#/...#./..#../.#.../#..../#..../.....|" + // /
	".###./#...#/#..##/#.#.#/##..#/#...#/.###./.....|" + // 0
	"..#../.##../..#../..#../..#../..#../.###./.....|" + // 1
	".###./#...#/....#/...#./..#../.#.../#####/.....|" + // 2
	"#####/...#./..#../...#./....#/#...#/.###./.....|" + // 3
	"...#./..##./.#.#./#..#./#####/...#./...#./.....|" + // 4
	"#####/#..../####./....#/....#/#...#/.###./.....|" + // 5
	"..##./.#.../#..../####./#...#/#...#/.###./.....|" + // 6
	"#####/....#/...#./..#../.#.../.#.../.#.../.....|" + // 7
	".###./#...#/#...#/.###./#...#/#...#/.###./.....|" + // 8
	".###./#...#/#...#/.####/....#/...#./.##../.....|" + // 9
	"...../..#../..#../...../..#../..#../...../.....|" + // :
	"...../..#../..#../...../..#../.#.../...../.....|" + // ;
	"...#./..#../.#.../#..../.#.../..#../...#./.....|" + // <
	"...../...../#####/...../#####/...../...../.....|" + // =
	".#.../..#../...#./....#/...#./..#../.#.../.....|" + // >
	".###./#...#/....#/...#./..#../...../..#../.....|" + // ?
	".###./#...#/#.###/#.#.#/#.###/#..../.###./.....|" + // @
	"..#../.#.#./#...#/#...#/#####/#...#/#...#/.....|" + // A
	"####./#...#/#...#/####./#...#/#...#/####./.....|" + // B
	".###./#...#/#..../#..../#..../#...#/.###./.....|" + // C
	"####./#...#/#...#/#...#/#...#/#...#/####./.....|" + // D
	"#####/#..../#..../####./#..../#..../#####/.....|" + // E
	"#####/#..../#..../####./#..../#..../#..../.....|" + // F
	".###./#...#/#..../#.###/#...#/#...#/.####/.....|" + // G
	"#...#/#...#/#...#/#####/#...#/#...#/#...#/.....|" + // H
	".###./..#../..#../..#../..#../..#../.###./.....|" + // I
	"..###/...#./...#./...#./...#./#..#./.##../.....|" + // J
	"#...#/#..#./#.#../##.../#.#../#..#./#...#/.....|" + // K
	"#..../#..../#..../#..../#..../#..../#####/.....|" + // L
	"#...#/##.##/#.#.#/#.#.#/#...#/#...#/#...#/.....|" + // M
	"#...#/#...#/##..#/#.#.#/#..##/#...#/#...#/.....|" + // N
	".###./#...#/#...#/#...#/#...#/#...#/.###./.....|" + // O
	"####./#...#/#...#/####./#..../#..../#..../.....|" + // P
	".###./#...#/#...#/#...#/#.#.#/#..#./.##.#/.....|" + // Q
	"####./#...#/#...#/####./#.#../#..#./#...#/.....|" + // R
	".####/#..../#..../.###./....#/....#/####./.....|" + // S
	"#####/..#../..#../..#../..#../..#../..#../.....|" + // T
	"#...#/#...#/#...#/#...#/#...#/#...#/.###./.....|" + // U
	"#...#/#...#/#...#/#...#/#...#/.#.#./..#../.....|" + // V
	"#...#/#...#/#...#/#.#.#/#.#.#/##.##/#...#/.....|" + // W
	"#...#/#...#/.#.#./..#../.#.#./#...#/#...#/.....|" + // X
	"#...#/#...#/.#.#./..#../..#../..#../..#../.....|" + // Y
	"#####/....#/...#./..#../.#.../#..../#####/.....|" + // Z
	".###./.#.../.#.../.#.../.#.../.#.../.###./.....|" + // [
	"#..../#..../.#.../..#../...#./....#/....#/.....|" + // backslash
	".###./...#./...#./...#./...#./...#./.###./.....|" + // ]
	"..#../.#.#./#...#/...../...../...../...../.....|" + // ^
	"...../...../...../...../...../...../#####/.....|" + // _
	".#.../..#../...../...../...../...../...../.....|" + // `
	"...../...../.###./....#/.####/#...#/.####/.....|" + // a
	"#..../#..../####./#...#/#...#/#...#/####./.....|" + // b
	"...../...../.###./#..../#..../#...#/.###./.....|" + // c
	"....#/....#/.####/#...#/#...#/#...#/.####/.....|" + // d
	"...../...../.###./#...#/#####/#..../.###./.....|" + // e
	"..##./.#.../.#.../####./.#.../.#.../.#.../.....|" + // f
	"...../...../.####/#...#/.####/....#/....#/.###.|" + // g
	"#..../#..../####./#...#/#...#/#...#/#...#/.....|" + // h
	"..#../...../.##../..#../..#../..#../.###./.....|" + // i
	"...#./...../..##./...#./...#./...#./...#./.##..|" + // j
	"#..../#..../#..#./#.#../##.../#.#../#..#./.....|" + // k
	".##../..#../..#../..#../..#../..#../.###./.....|" + // l
	"...../...../##.#./#.#.#/#.#.#/#...#/#...#/.....|" + // m
	"...../...../####./#...#/#...#/#...#/#...#/.....|" + // n
	"...../...../.###./#...#/#...#/#...#/.###./.....|" + // o
	"...../...../####./#...#/####./#..../#..../#....|" + // p
	"...../...../.####/#...#/.####/....#/....#/....#|" + // q
	"...../...../#.##./##.../#..../#..../#..../.....|" + // r
	"...../...../.####/#..../.###./....#/####./.....|" + // s
	".#.../.#.../####./.#.../.#.../.#..#/..##./.....|" + // t
	"...../...../#...#/#...#/#...#/#..##/.##.#/.....|" + // u
	"...../...../#...#/#...#/#...#/.#.#./..#../.....|" + // v
	"...../...../#...#/#...#/#.#.#/#.#.#/.#.#./.....|" + // w
	"...../...../#...#/.#.#./..#../.#.#./#...#/.....|" + // x
	"...../...../#...#/#...#/#...#/.####/....#/.###.|" + // y
	"...../...../#####/...#./..#../.#.../#####/.....|" + // z
	"...#./..#../..#../.#.../..#../..#../...#./.....|" + // {
	"..#../..#../..#../..#../..#../..#../..#../.....|" + // |
	".#.../..#../..#../...#./..#../..#../.#.../.....|" + // }
	"...../...../.#.../#.#.#/...#./...../...../....." // ~

// decodeArt fills glyphRows without allocating: '/' ends a row, '|' ends a
// glyph.
func decodeArt() {
	gi, y, x := 0, 0, 0
	for i := 0; i < len(glyphArt); i++ {
		ch := glyphArt[i]
		switch ch {
		case '|':
			gi++
			y, x = 0, 0
			continue
		case '/':
			y++
			x = 0
			continue
		}
		if gi < glyphCount && y < glyphRowsN && x < 5 && ch != '.' {
			glyphRows[gi][y] |= 1 << uint(x)
		}
		x++
	}
}

// Font is a small value that describes how to draw the face. All fonts index
// the same glyph table.
type Font struct {
	Height     int16 // line box height used for centring
	Advance    int16 // cell advance
	LineHeight int16
	Scale      uint8
	Bold       bool
}

// TextWidth returns the width of s in pixels.
func (c *Canvas) TextWidth(f *Font, s string) int16 {
	n := int16(0)
	for range s {
		n += f.Advance
	}
	return n
}

// DrawText paints s with its top-left corner at (x, y). It returns the x
// position just past the text. It allocates nothing.
func (c *Canvas) DrawText(f *Font, x, y int16, s string, col Color) int16 {
	cx := x
	for _, r := range s {
		cx = c.drawRune(f, cx, y, r, col)
	}
	return cx
}

func (c *Canvas) drawRune(f *Font, x, y int16, r rune, col Color) int16 {
	gi := glyphIndex(r)
	rows := &glyphRows[gi]
	sc := int16(f.Scale)
	if sc < 1 {
		sc = 1
	}
	// The ellipsis is three 1 px dots; emboldening it would fill the gaps and
	// turn it into a dash.
	bold := f.Bold && r != '…'
	for gy := int16(0); gy < glyphRowsN; gy++ {
		row := rows[gy]
		if row == 0 {
			continue
		}
		for gx := int16(0); gx < 5; gx++ {
			if row&(1<<uint(gx)) == 0 {
				continue
			}
			if sc == 1 {
				c.Set(x+gx, y+gy, col)
				if bold {
					c.Set(x+gx+1, y+gy, col)
				}
			} else {
				for sy := int16(0); sy < sc; sy++ {
					for sx := int16(0); sx < sc; sx++ {
						c.Set(x+gx*sc+sx, y+gy*sc+sy, col)
					}
				}
			}
		}
	}
	return x + f.Advance
}

func glyphIndex(r rune) int {
	if r >= glyphFirst && r < glyphFirst+glyphCount {
		return int(r - glyphFirst)
	}
	switch r {
	case '…':
		return int('.' - glyphFirst) // fallback: the dot cell
	case '°', '•':
		return int('o' - glyphFirst)
	case '–', '—':
		return int('-' - glyphFirst)
	case '‘', '’':
		return int('\'' - glyphFirst)
	case '“', '”':
		return int('"' - glyphFirst)
	case '×':
		return int('x' - glyphFirst)
	case '·':
		return int('.' - glyphFirst)
	}
	return int(glyphDefault - glyphFirst)
}

// DrawTextClipped paints s, eliding the middle with "…" when it does not fit
// maxW. It walks runes and draws them directly, so it never allocates.
func (c *Canvas) DrawTextClipped(f *Font, x, y int16, s string, maxW int16, col Color) int16 {
	cx := x
	if int16(len(s))*f.Advance <= maxW {
		for _, r := range s {
			cx = c.drawRune(f, cx, y, r, col)
		}
		return cx
	}
	room := int(maxW / f.Advance)
	if room < 2 {
		return c.drawRune(f, cx, y, '…', col)
	}
	keep := room - 1
	head := (keep + 1) / 2
	tail := keep - head
	n := 0
	for range s {
		n++
	}
	i := 0
	for _, r := range s {
		if i < head {
			cx = c.drawRune(f, cx, y, r, col)
		}
		if i == head {
			cx = c.drawRune(f, cx, y, '…', col)
		}
		if i >= n-tail && i >= head {
			cx = c.drawRune(f, cx, y, r, col)
		}
		i++
	}
	return cx
}

// CenteredText draws s centred in r, vertically centred in the line box.
func (c *Canvas) CenteredText(f *Font, r Rect, s string, col Color) {
	tw := c.TextWidth(f, s)
	tx := r.X + (r.W-tw)/2
	ty := r.Y + (r.H-f.Height)/2
	c.DrawText(f, tx, ty, s, col)
}

// DrawInt draws a signed decimal without building a string.
func (c *Canvas) DrawInt(f *Font, x, y int16, v int, col Color) int16 {
	if v == 0 {
		return c.drawDigit(f, x, y, 0, col)
	}
	if v < 0 {
		c.DrawText(f, x, y, "-", col)
		x += f.Advance
		v = -v
	}
	var buf [12]byte
	i := len(buf)
	for v > 0 {
		i--
		buf[i] = byte(v % 10)
		v /= 10
	}
	for ; i < len(buf); i++ {
		x = c.drawDigit(f, x, y, buf[i], col)
	}
	return x
}

func (c *Canvas) drawDigit(f *Font, x, y int16, d byte, col Color) int16 {
	row := &glyphRows['0'-glyphFirst+d]
	sc := int16(f.Scale)
	if sc < 1 {
		sc = 1
	}
	for gy := int16(0); gy < glyphRowsN; gy++ {
		bits := row[gy]
		if bits == 0 {
			continue
		}
		for gx := int16(0); gx < 5; gx++ {
			if bits&(1<<uint(gx)) == 0 {
				continue
			}
			for sy := int16(0); sy < sc; sy++ {
				for sx := int16(0); sx < sc; sx++ {
					c.Set(x+gx*sc+sx, y+gy*sc+sy, col)
				}
			}
		}
	}
	return x + f.Advance
}

func newFont(lineHeight int16, scale uint8, bold bool) Font {
	adv := 1 + 5*int16(scale)
	if bold && scale == 1 {
		// One column for the emboldening, one for the letter gap.
		adv++
	}
	return Font{
		Height:     7 * int16(scale),
		Advance:    adv,
		LineHeight: lineHeight,
		Scale:      scale,
		Bold:       bold,
	}
}

// Scaled returns the font k times larger. Pair it with Metrics.Scaled so a 7"
// panel gets the same layout as a 2" one, twice the size.
func (f Font) Scaled(k int16) Font {
	if k <= 1 {
		return f
	}
	f.Scale = uint8(int16(f.Scale) * k)
	f.Height *= k
	f.Advance *= k
	f.LineHeight *= k
	return f
}

// The shipped faces. The body face is the plain 5x7; the system face is the
// same design emboldened by one column, which is what makes a label read as
// chrome rather than body text.
var (
	FontSmall  = newFont(8, 1, false)
	FontBody   = newFont(9, 1, false)
	FontSystem = newFont(9, 1, true)
	FontMono   = newFont(9, 1, false)
	FontTitle  = newFont(16, 2, true)
)

// fontSet is one scale's fonts, kept in a static table so a Canvas never
// allocates a font.
type fontSet struct {
	Sys, Body, Small, Mono, Title Font
}

var fontSets [4]fontSet

func init() {
	decodeArt()
	for k := int16(1); k <= int16(len(fontSets)); k++ {
		fontSets[k-1] = fontSet{
			Sys:   FontSystem.Scaled(k),
			Body:  FontBody.Scaled(k),
			Small: FontSmall.Scaled(k),
			Mono:  FontMono.Scaled(k),
			Title: FontTitle.Scaled(k),
		}
	}
}

// bolden thickens the text faces in place: the same glyph table drawn with the
// emboldening column and one more pixel of advance. It costs no memory, which
// is why a dense small panel can use it instead of a 2x scale.
func bolden(fs *fontSet) {
	for _, f := range []*Font{&fs.Body, &fs.Small, &fs.Mono} {
		if !f.Bold {
			f.Bold = true
			f.Advance++
		}
	}
}
