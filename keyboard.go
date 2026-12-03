package rp9ux

import "unicode/utf8"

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
	label string
	units int16 // tenths of a normal key
	kind  KeyKind
	r     rune
	small bool
}

// Rows are static so drawing a keyboard allocates nothing.
var (
	kbRowDigits = [...]keyDef{
		{"1", 10, KeyRune, '1', false}, {"2", 10, KeyRune, '2', false},
		{"3", 10, KeyRune, '3', false}, {"4", 10, KeyRune, '4', false},
		{"5", 10, KeyRune, '5', false}, {"6", 10, KeyRune, '6', false},
		{"7", 10, KeyRune, '7', false}, {"8", 10, KeyRune, '8', false},
		{"9", 10, KeyRune, '9', false}, {"0", 10, KeyRune, '0', false},
	}
	kbRowQWERTY1 = [...]keyDef{
		{"q", 10, KeyRune, 'q', false}, {"w", 10, KeyRune, 'w', false},
		{"e", 10, KeyRune, 'e', false}, {"r", 10, KeyRune, 'r', false},
		{"t", 10, KeyRune, 't', false}, {"y", 10, KeyRune, 'y', false},
		{"u", 10, KeyRune, 'u', false}, {"i", 10, KeyRune, 'i', false},
		{"o", 10, KeyRune, 'o', false}, {"p", 10, KeyRune, 'p', false},
	}
	kbRowQWERTY2 = [...]keyDef{
		{"a", 10, KeyRune, 'a', false}, {"s", 10, KeyRune, 's', false},
		{"d", 10, KeyRune, 'd', false}, {"f", 10, KeyRune, 'f', false},
		{"g", 10, KeyRune, 'g', false}, {"h", 10, KeyRune, 'h', false},
		{"j", 10, KeyRune, 'j', false}, {"k", 10, KeyRune, 'k', false},
		{"l", 10, KeyRune, 'l', false},
	}
	kbRowQWERTY3 = [...]keyDef{
		{"shift", 15, KeyShift, 0, true},
		{"z", 10, KeyRune, 'z', false}, {"x", 10, KeyRune, 'x', false},
		{"c", 10, KeyRune, 'c', false}, {"v", 10, KeyRune, 'v', false},
		{"b", 10, KeyRune, 'b', false}, {"n", 10, KeyRune, 'n', false},
		{"m", 10, KeyRune, 'm', false},
		{"del", 15, KeyBackspace, 0, true},
	}
	kbRowBottom = [...]keyDef{
		{"?123", 15, KeySymbols, 0, true},
		{"space", 50, KeySpace, ' ', true},
		{".", 10, KeyRune, '.', false},
		{"ret", 15, KeyEnter, 0, true},
	}
	kbRowSym1 = [...]keyDef{
		{"!", 10, KeyRune, '!', false}, {"@", 10, KeyRune, '@', false},
		{"#", 10, KeyRune, '#', false}, {"$", 10, KeyRune, '$', false},
		{"%", 10, KeyRune, '%', false}, {"^", 10, KeyRune, '^', false},
		{"&", 10, KeyRune, '&', false}, {"*", 10, KeyRune, '*', false},
		{"(", 10, KeyRune, '(', false}, {")", 10, KeyRune, ')', false},
	}
	kbRowSym2 = [...]keyDef{
		{"-", 10, KeyRune, '-', false}, {"_", 10, KeyRune, '_', false},
		{"=", 10, KeyRune, '=', false}, {"+", 10, KeyRune, '+', false},
		{"[", 10, KeyRune, '[', false}, {"]", 10, KeyRune, ']', false},
		{"{", 10, KeyRune, '{', false}, {"}", 10, KeyRune, '}', false},
		{":", 10, KeyRune, ':', false}, {";", 10, KeyRune, ';', false},
	}
	kbRowSym3 = [...]keyDef{
		{"shift", 15, KeyShift, 0, true},
		{"'", 10, KeyRune, '\'', false}, {"\"", 10, KeyRune, '"', false},
		{",", 10, KeyRune, ',', false}, {"<", 10, KeyRune, '<', false},
		{">", 10, KeyRune, '>', false}, {"/", 10, KeyRune, '/', false},
		{"?", 10, KeyRune, '?', false},
		{"del", 15, KeyBackspace, 0, true},
	}
	kbRowBottomSym = [...]keyDef{
		{"abc", 15, KeySymbols, 0, true},
		{"space", 50, KeySpace, ' ', true},
		{".", 10, KeyRune, '.', false},
		{"ret", 15, KeyEnter, 0, true},
	}
	kbNum1 = [...]keyDef{
		{"1", 10, KeyRune, '1', false}, {"2", 10, KeyRune, '2', false},
		{"3", 10, KeyRune, '3', false},
	}
	kbNum2 = [...]keyDef{
		{"4", 10, KeyRune, '4', false}, {"5", 10, KeyRune, '5', false},
		{"6", 10, KeyRune, '6', false},
	}
	kbNum3 = [...]keyDef{
		{"7", 10, KeyRune, '7', false}, {"8", 10, KeyRune, '8', false},
		{"9", 10, KeyRune, '9', false},
	}
	kbNum4 = [...]keyDef{
		{".", 10, KeyRune, '.', false}, {"0", 10, KeyRune, '0', false},
		{"del", 10, KeyBackspace, 0, true},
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
		total += row[i].units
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
			ch := k.r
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
			c.CenteredText(f, kr, k.label, fg)
		}
		if p != nil && p.Tapped(kr) {
			return c.keyEvent(kb, k)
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
		r := k.r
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

// TextEdit is an editable line of text and its caret, driven by key events.
// It is ASCII-oriented like the built-in face; the caret is a byte index.
type TextEdit struct {
	Text  string
	Caret int
	Limit int // maximum characters, 0 for no limit
}

// Apply updates the text with one key event.
func (e *TextEdit) Apply(ev KeyEvent) {
	switch ev.Kind {
	case KeyRune, KeySpace:
		if e.Limit > 0 && runeCount(e.Text) >= e.Limit {
			return
		}
		if e.Caret < 0 {
			e.Caret = 0
		}
		if e.Caret > len(e.Text) {
			e.Caret = len(e.Text)
		}
		e.Text = InsertRune(e.Text, e.Caret, ev.R)
		e.Caret += runeLen(ev.R)
	case KeyBackspace:
		var pos int
		e.Text, pos = DeleteBefore(e.Text, e.Caret)
		e.Caret = pos
	case KeyLeft:
		if e.Caret > 0 {
			_, size := utf8.DecodeLastRuneInString(e.Text[:e.Caret])
			e.Caret -= size
		}
	case KeyRight:
		if e.Caret < len(e.Text) {
			_, size := utf8.DecodeRuneInString(e.Text[e.Caret:])
			e.Caret += size
		}
	}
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
