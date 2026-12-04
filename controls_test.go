package rp9ux

import "testing"

// TestTextFieldCaretStaysInsideTextArea pins the caret to the field's inner
// text area: it used to be allowed one pixel into the right padding.
func TestTextFieldCaretStaysInsideTextArea(t *testing.T) {
	c := New(101, 40)
	r := R(0, 0, 101, c.M.FieldH)
	// 16 body cells place the caret at x=99; the text area ends at 98.
	c.TextField(r, "0123456789abcdef", FieldOpts{Sel0: -1, Caret: 16})
	if got := c.At(99, r.Y+r.H/2); got == c.Role(RoleText) {
		t.Fatalf("caret drew into the right padding at x=99")
	}
}

// TestTextFieldInsetScales checks the selection and caret vertical inset
// follows the canvas scale instead of staying at 2 px.
func TestTextFieldInsetScales(t *testing.T) {
	c := NewWith(200, 100, Options{Scale: 2})
	r := R(0, 0, 200, c.M.FieldH)
	c.TextField(r, "hello", FieldOpts{Sel0: 0, Sel1: 5, Caret: -1})
	sel := c.Role(RoleTextSelect)
	if got := c.At(10, 3); got == sel {
		t.Fatalf("selection reaches above the scaled inset")
	}
	if got := c.At(10, 4); got != sel {
		t.Fatalf("selection at y=4 = %d, want the select colour %d", got, sel)
	}
}
