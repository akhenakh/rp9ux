package rp9ux

// KeyboardInput places a focused text field and the shipped Keyboard, applies
// the key event to text and reports whether the text changed. The app keeps
// the buffer and the keyboard state; this is the reusable assembly shown in
// the tutorial and the examples.
//
// Use Field and Keyboard directly when the field needs a blinking caret, a
// secret mask or its own FieldOpts.
func (f *Flow) KeyboardInput(text *TextEdit, kb *Keyboard) bool {
	f.Field(text.Text, FieldOpts{Focused: true, Sel0: -1, Caret: text.Caret})
	field := f.Last()
	ev := f.Keyboard(kb)
	if ev.Kind == KeyNone {
		return false
	}
	text.Apply(ev)
	f.c.Damage(field) // the field changed after it was drawn
	return true
}

// SwipeInput is KeyboardInput with the big-key SwipeKeyboard: one focused
// field, the nine keys and their function row. Holding the first key and
// releasing up flips between letters and digits inside SwipeKeyboard.
func (f *Flow) SwipeInput(text *TextEdit, kb *SwipeKeyboard, now uint32) bool {
	f.Field(text.Text, FieldOpts{Focused: true, Sel0: -1, Caret: text.Caret})
	field := f.Last()
	ev := f.SwipeKeyboard(kb, now)
	if ev.Kind == KeyNone {
		return false
	}
	text.Apply(ev)
	f.c.Damage(field)
	return true
}
