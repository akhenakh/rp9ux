package rp9ux

import (
	"unicode/utf8"
	"unsafe"
)

// KeyboardMode selects the on-screen keyboard layout.
type KeyboardMode uint8

const (
	KeyboardText KeyboardMode = iota
	KeyboardNumeric
)

// KeyKind is what a key press asks the app to do.
type KeyKind uint8

const (
	KeyNone KeyKind = iota
	KeyRune
	KeyBackspace
	KeyEnter
	KeySpace
	KeyShift
	KeySymbols
	KeyLeft
	KeyRight
)

// KeyEvent is one key press.
type KeyEvent struct {
	Kind KeyKind
	R    rune
}

// Keyboard is the state of an on-screen keyboard: its mode, one-shot shift and
// the symbols page. The zero value is a text keyboard in lowercase.
type Keyboard struct {
	Mode  KeyboardMode
	Shift bool
	Sym   bool
}

// KeyboardHeight returns the height a keyboard needs at the canvas scale.
func (c *Canvas) KeyboardHeight(mode KeyboardMode) int16 {
	rows := int16(5)
	if mode == KeyboardNumeric {
		rows = 4
	}
	keyH := 20 * c.Scale
	gap := 2 * c.Scale
	return rows*keyH + (rows-1)*gap
}

type keyDef struct {
	r     byte  // rune a KeyRune key inserts
	units uint8 // tenths of a normal key
	kind  KeyKind
	label uint8 // multi-character label, see keyLabel
	small bool
}

// The multi-character key labels. Keeping them out of the table means a
// keyDef holds no string, so the layout tables need no relocations and live
// in flash.
const (
	labelNone uint8 = iota
	labelShift
	labelDel
	labelSym
	labelABC
	labelSpace
	labelRet
)

func keyLabel(id uint8) string {
	switch id {
	case labelShift:
		return "shift"
	case labelDel:
		return "del"
	case labelSym:
		return "?123"
	case labelABC:
		return "abc"
	case labelSpace:
		return "space"
	case labelRet:
		return "ret"
	}
	return ""
}

// Rows are static so drawing a keyboard allocates nothing.
var (
	kbRowDigits = [...]keyDef{
		{r: '1', units: 10, kind: KeyRune}, {r: '2', units: 10, kind: KeyRune},
		{r: '3', units: 10, kind: KeyRune}, {r: '4', units: 10, kind: KeyRune},
		{r: '5', units: 10, kind: KeyRune}, {r: '6', units: 10, kind: KeyRune},
		{r: '7', units: 10, kind: KeyRune}, {r: '8', units: 10, kind: KeyRune},
		{r: '9', units: 10, kind: KeyRune}, {r: '0', units: 10, kind: KeyRune},
	}
	kbRowQWERTY1 = [...]keyDef{
		{r: 'q', units: 10, kind: KeyRune}, {r: 'w', units: 10, kind: KeyRune},
		{r: 'e', units: 10, kind: KeyRune}, {r: 'r', units: 10, kind: KeyRune},
		{r: 't', units: 10, kind: KeyRune}, {r: 'y', units: 10, kind: KeyRune},
		{r: 'u', units: 10, kind: KeyRune}, {r: 'i', units: 10, kind: KeyRune},
		{r: 'o', units: 10, kind: KeyRune}, {r: 'p', units: 10, kind: KeyRune},
	}
	kbRowQWERTY2 = [...]keyDef{
		{r: 'a', units: 10, kind: KeyRune}, {r: 's', units: 10, kind: KeyRune},
		{r: 'd', units: 10, kind: KeyRune}, {r: 'f', units: 10, kind: KeyRune},
		{r: 'g', units: 10, kind: KeyRune}, {r: 'h', units: 10, kind: KeyRune},
		{r: 'j', units: 10, kind: KeyRune}, {r: 'k', units: 10, kind: KeyRune},
		{r: 'l', units: 10, kind: KeyRune},
	}
	kbRowQWERTY3 = [...]keyDef{
		{units: 15, kind: KeyShift, label: labelShift, small: true},
		{r: 'z', units: 10, kind: KeyRune}, {r: 'x', units: 10, kind: KeyRune},
		{r: 'c', units: 10, kind: KeyRune}, {r: 'v', units: 10, kind: KeyRune},
		{r: 'b', units: 10, kind: KeyRune}, {r: 'n', units: 10, kind: KeyRune},
		{r: 'm', units: 10, kind: KeyRune},
		{units: 15, kind: KeyBackspace, label: labelDel, small: true},
	}
	kbRowBottom = [...]keyDef{
		{units: 15, kind: KeySymbols, label: labelSym, small: true},
		{units: 50, kind: KeySpace, label: labelSpace, small: true},
		{r: '.', units: 10, kind: KeyRune},
		{units: 15, kind: KeyEnter, label: labelRet, small: true},
	}
	kbRowSym1 = [...]keyDef{
		{r: '!', units: 10, kind: KeyRune}, {r: '@', units: 10, kind: KeyRune},
		{r: '#', units: 10, kind: KeyRune}, {r: '$', units: 10, kind: KeyRune},
		{r: '%', units: 10, kind: KeyRune}, {r: '^', units: 10, kind: KeyRune},
		{r: '&', units: 10, kind: KeyRune}, {r: '*', units: 10, kind: KeyRune},
		{r: '(', units: 10, kind: KeyRune}, {r: ')', units: 10, kind: KeyRune},
	}
	kbRowSym2 = [...]keyDef{
		{r: '-', units: 10, kind: KeyRune}, {r: '_', units: 10, kind: KeyRune},
		{r: '=', units: 10, kind: KeyRune}, {r: '+', units: 10, kind: KeyRune},
		{r: '[', units: 10, kind: KeyRune}, {r: ']', units: 10, kind: KeyRune},
		{r: '{', units: 10, kind: KeyRune}, {r: '}', units: 10, kind: KeyRune},
		{r: ':', units: 10, kind: KeyRune}, {r: ';', units: 10, kind: KeyRune},
	}
	kbRowSym3 = [...]keyDef{
		{units: 15, kind: KeyShift, label: labelShift, small: true},
		{r: '\'', units: 10, kind: KeyRune}, {r: '"', units: 10, kind: KeyRune},
		{r: ',', units: 10, kind: KeyRune}, {r: '<', units: 10, kind: KeyRune},
		{r: '>', units: 10, kind: KeyRune}, {r: '/', units: 10, kind: KeyRune},
		{r: '?', units: 10, kind: KeyRune},
		{units: 15, kind: KeyBackspace, label: labelDel, small: true},
	}
	kbRowBottomSym = [...]keyDef{
		{units: 15, kind: KeySymbols, label: labelABC, small: true},
		{units: 50, kind: KeySpace, label: labelSpace, small: true},
		{r: '.', units: 10, kind: KeyRune},
		{units: 15, kind: KeyEnter, label: labelRet, small: true},
	}
	kbNum1 = [...]keyDef{
		{r: '1', units: 10, kind: KeyRune}, {r: '2', units: 10, kind: KeyRune},
		{r: '3', units: 10, kind: KeyRune},
	}
	kbNum2 = [...]keyDef{
		{r: '4', units: 10, kind: KeyRune}, {r: '5', units: 10, kind: KeyRune},
		{r: '6', units: 10, kind: KeyRune},
	}
	kbNum3 = [...]keyDef{
		{r: '7', units: 10, kind: KeyRune}, {r: '8', units: 10, kind: KeyRune},
		{r: '9', units: 10, kind: KeyRune},
	}
	kbNum4 = [...]keyDef{
		{r: '.', units: 10, kind: KeyRune}, {r: '0', units: 10, kind: KeyRune},
		{units: 10, kind: KeyBackspace, label: labelDel, small: true},
	}
)

// Keyboard paints an on-screen keyboard inside r and returns the key pressed
// on this frame, if any. There is no pointer or physical keyboard on the
// target devices: this is the only text input.
func (c *Canvas) Keyboard(r Rect, p *Pointer, kb *Keyboard) KeyEvent {
	keyH := 20 * c.Scale
	gap := 2 * c.Scale
	y := r.Y

	if kb.Mode == KeyboardNumeric {
		for _, row := range [...][]keyDef{
			kbNum1[:], kbNum2[:], kbNum3[:], kbNum4[:],
		} {
			if ev := c.keyRow(r, p, kb, row, y, keyH, gap); ev.Kind != KeyNone {
				return ev
			}
			y += keyH + gap
		}
		return KeyEvent{}
	}

	rows := [...][]keyDef{
		kbRowDigits[:], kbRowQWERTY1[:], kbRowQWERTY2[:], kbRowQWERTY3[:], kbRowBottom[:],
	}
	if kb.Sym {
		rows[0] = kbRowDigits[:]
		rows[1] = kbRowSym1[:]
		rows[2] = kbRowSym2[:]
		rows[3] = kbRowSym3[:]
		rows[4] = kbRowBottomSym[:]
	}
	for _, row := range rows {
		if ev := c.keyRow(r, p, kb, row, y, keyH, gap); ev.Kind != KeyNone {
			return ev
		}
		y += keyH + gap
	}
	return KeyEvent{}
}

func (c *Canvas) keyRow(r Rect, p *Pointer, kb *Keyboard, row []keyDef, y, keyH, gap int16) KeyEvent {
	total := int16(0)
	for i := range row {
		total += int16(row[i].units)
	}
	avail := r.W - gap*int16(len(row)-1)
	x := r.X
	for i := range row {
		k := &row[i]
		// Total units can reach 100 and avail a few hundred, so widen
		// before multiplying: int16 would overflow on a large panel.
		w := int16(int(avail) * int(k.units) / int(total))
		kr := R(x, y, w, keyH)
		c.Hit(kr)
		if c.Clipped(kr) {
			x += w + gap
			continue
		}
		down := p != nil && p.DownIn(kr)
		active := down || (k.kind == KeyShift && kb.Shift) || (k.kind == KeySymbols && kb.Sym)
		fill := c.Role(RoleControl)
		fg := c.Role(RoleText)
		if active {
			fill = c.Role(RoleSelect)
			fg = c.Role(RoleSelectText)
		}
		c.RoundRect(kr.X, kr.Y, kr.W, kr.H, 2*c.Scale, fill, c.Role(RoleLine))
		if k.kind == KeyRune {
			ch := rune(k.r)
			if kb.Shift && ch >= 'a' && ch <= 'z' {
				ch -= 'a' - 'A'
			}
			// Centre the single glyph without building a string.
			cx := kr.X + (kr.W-c.Body.Advance)/2
			cy := kr.Y + (kr.H-c.Body.Height)/2
			c.drawRune(c.Body, cx, cy, ch, fg)
		} else {
			f := c.Body
			if k.small {
				f = c.Small
			}
			c.CenteredText(f, kr, keyLabel(k.label), fg)
		}
		if p != nil && p.Tapped(kr) {
			shift, sym := kb.Shift, kb.Sym
			ev := c.keyEvent(kb, k)
			if kb.Shift != shift || kb.Sym != sym {
				// Shift and the symbols page relabel every key. Damage the
				// whole keyboard so a clipped repaint cannot leave the old
				// case or layout on the panel.
				c.Damage(r)
			}
			return ev
		}
		x += w + gap
	}
	return KeyEvent{}
}

func (c *Canvas) keyEvent(kb *Keyboard, k *keyDef) KeyEvent {
	switch k.kind {
	case KeyShift:
		kb.Shift = !kb.Shift
		return KeyEvent{}
	case KeySymbols:
		kb.Sym = !kb.Sym
		return KeyEvent{}
	case KeyRune:
		r := rune(k.r)
		if kb.Shift {
			if r >= 'a' && r <= 'z' {
				r -= 'a' - 'A'
			}
			kb.Shift = false
		}
		return KeyEvent{Kind: KeyRune, R: r}
	case KeySpace:
		return KeyEvent{Kind: KeySpace, R: ' '}
	default:
		return KeyEvent{Kind: k.kind}
	}
}

// textEditCap is how many bytes a TextEdit holds without allocating.
const textEditCap = 64

// TextEdit is an editable line of text and its caret, driven by key events.
// It is ASCII-oriented like the built-in face; the caret is a byte index.
//
// Edits happen in an internal buffer of 64 bytes, so typing allocates nothing
// on the heap; a Limit above that is capped by the buffer. After the first
// edit Text aliases that buffer: a string saved before an edit reads the
// edited text afterwards, so copy it if you need a snapshot.
type TextEdit struct {
	Text  string
	Caret int
	Limit int // maximum characters, 0 for no limit

	buf   [textEditCap]byte
	n     int
	bound bool
}

func unsafeStr(b []byte) string {
	if len(b) == 0 {
		return ""
	}
	return unsafe.String(unsafe.SliceData(b), len(b))
}

// bind copies Text into the internal buffer the first time an edit needs it,
// and again if the app assigned a new Text after an edit.
func (e *TextEdit) bind() {
	if e.bound && e.Text == unsafeStr(e.buf[:e.n]) {
		return
	}
	n := len(e.Text)
	if n > len(e.buf) {
		n = len(e.buf)
	}
	copy(e.buf[:n], e.Text)
	e.n = n
	e.bound = true
	e.Text = unsafeStr(e.buf[:e.n])
}

// textLen returns the number of runes, from the buffer once bound.
func (e *TextEdit) textLen() int {
	if e.bound {
		return utf8.RuneCount(e.buf[:e.n])
	}
	return runeCount(e.Text)
}

// Apply updates the text with one key event.
func (e *TextEdit) Apply(ev KeyEvent) {
	switch ev.Kind {
	case KeyRune, KeySpace:
		e.bind()
		if e.Limit > 0 && e.textLen() >= e.Limit {
			return
		}
		if e.Caret < 0 {
			e.Caret = 0
		}
		if e.Caret > e.n {
			e.Caret = e.n
		}
		size := runeLen(ev.R)
		if e.n+size > len(e.buf) {
			return
		}
		copy(e.buf[e.Caret+size:e.n+size], e.buf[e.Caret:e.n])
		utf8.EncodeRune(e.buf[e.Caret:e.Caret+size], ev.R)
		e.n += size
		e.Caret += size
		e.Text = unsafeStr(e.buf[:e.n])
	case KeyBackspace:
		e.bind()
		if e.Caret <= 0 || e.n == 0 {
			e.Caret = 0
			e.Text = unsafeStr(e.buf[:e.n])
			return
		}
		if e.Caret > e.n {
			e.Caret = e.n
		}
		_, size := utf8.DecodeLastRuneInString(unsafeStr(e.buf[:e.Caret]))
		copy(e.buf[e.Caret-size:], e.buf[e.Caret:e.n])
		e.n -= size
		e.Caret -= size
		e.Text = unsafeStr(e.buf[:e.n])
	case KeyLeft:
		if e.Caret > 0 {
			_, size := utf8.DecodeLastRuneInString(e.current()[:e.Caret])
			e.Caret -= size
		}
	case KeyRight:
		s := e.current()
		if e.Caret < len(s) {
			_, size := utf8.DecodeRuneInString(s[e.Caret:])
			e.Caret += size
		}
	}
}

// current returns the text Apply is editing, whether or not the buffer is
// bound yet.
func (e *TextEdit) current() string {
	if e.bound {
		return unsafeStr(e.buf[:e.n])
	}
	return e.Text
}

func runeCount(s string) int {
	n := 0
	for range s {
		n++
	}
	return n
}

func runeLen(r rune) int {
	if r < utf8.RuneSelf {
		return 1
	}
	return utf8.RuneLen(r)
}
