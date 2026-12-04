package rp9ux

import "testing"

// TestTextEditEdits covers insert, backspace and the caret moves over the
// in-place buffer.
func TestTextEditEdits(t *testing.T) {
	e := TextEdit{Text: "glenda", Caret: 6, Limit: 24}
	e.Apply(KeyEvent{Kind: KeyRune, R: 'q'})
	if e.Text != "glendaq" || e.Caret != 7 {
		t.Fatalf("insert: %q caret %d", e.Text, e.Caret)
	}
	e.Apply(KeyEvent{Kind: KeyBackspace})
	if e.Text != "glenda" || e.Caret != 6 {
		t.Fatalf("backspace: %q caret %d", e.Text, e.Caret)
	}
	e.Apply(KeyEvent{Kind: KeyLeft})
	e.Apply(KeyEvent{Kind: KeyLeft})
	e.Apply(KeyEvent{Kind: KeyRune, R: 'X'})
	if e.Text != "glenXda" || e.Caret != 5 {
		t.Fatalf("mid insert: %q caret %d", e.Text, e.Caret)
	}
	e.Apply(KeyEvent{Kind: KeyRight})
	if e.Caret != 6 {
		t.Fatalf("right: caret %d", e.Caret)
	}
}

// TestTextEditLimit stops at Limit characters.
func TestTextEditLimit(t *testing.T) {
	e := TextEdit{Limit: 3}
	for _, r := range "abcd" {
		e.Apply(KeyEvent{Kind: KeyRune, R: r})
	}
	if e.Text != "abc" {
		t.Fatalf("text = %q, want abc", e.Text)
	}
}

// TestTextEditNoAlloc checks that typing after the first bind is allocation
// free on the host heap as well as in the firmware.
func TestTextEditNoAlloc(t *testing.T) {
	e := TextEdit{Text: "seed", Caret: 4, Limit: 64}
	e.Apply(KeyEvent{Kind: KeyRune, R: 'x'}) // binds the buffer
	n := testing.AllocsPerRun(100, func() {
		e.Apply(KeyEvent{Kind: KeyRune, R: 'a'})
		e.Apply(KeyEvent{Kind: KeyBackspace})
	})
	if n != 0 {
		t.Fatalf("Apply allocates %.1f objects per edit", n)
	}
}

// TestTextEditAfterExternalSet checks that assigning Text after an edit is
// picked up rather than ignored in favour of the old buffer contents.
func TestTextEditAfterExternalSet(t *testing.T) {
	e := TextEdit{Text: "a", Caret: 1, Limit: 8}
	e.Apply(KeyEvent{Kind: KeyRune, R: 'b'})
	e.Text = "xy"
	e.Caret = 2
	e.Apply(KeyEvent{Kind: KeyRune, R: 'z'})
	if e.Text != "xyz" || e.Caret != 3 {
		t.Fatalf("text = %q caret = %d, want xyz/3", e.Text, e.Caret)
	}
}

// TestKeyboardShiftConsumptionDamagesKeyboard checks that consuming the
// one-shot shift relabels every key on the next repaint, not just the letter.
func TestKeyboardShiftConsumptionDamagesKeyboard(t *testing.T) {
	c := New(320, 240)
	c.TakeDamage()
	c.ClearDirty()
	var p Pointer
	var kb Keyboard
	kb.Shift = true
	r := R(0, 0, 320, c.KeyboardHeight(KeyboardText))
	c.Keyboard(r, &p, &kb)
	c.TakeDamage()

	p.Update(15, 32, true) // q, in the second row
	c.Keyboard(r, &p, &kb)
	c.TakeDamage()
	p.Update(15, 32, false)
	if ev := c.Keyboard(r, &p, &kb); ev != (KeyEvent{Kind: KeyRune, R: 'Q'}) {
		t.Fatalf("shifted tap = %+v, want Q", ev)
	}
	if kb.Shift {
		t.Fatal("shift was not consumed")
	}
	if d, ok := c.TakeDamage(); !ok || d != r {
		t.Fatalf("damage = %+v (ok=%v), want the whole keyboard %+v", d, ok, r)
	}
}
