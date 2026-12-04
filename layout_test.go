package rp9ux

import "testing"

func TestFlowColumnAdvances(t *testing.T) {
	c := New(200, 100)
	l := c.Flow(R(0, 0, 200, 100), nil)
	l.Caption("x") // small height 7 + gap 6
	x, y := l.Cursor()
	if x != 0 || y != 13 {
		t.Fatalf("after caption cursor = %d,%d want 0,13", x, y)
	}
	l.Label("hello") // body height 7 + gap 6
	_, y = l.Cursor()
	if y != 26 {
		t.Fatalf("after label y = %d want 26", y)
	}
}

func TestFlowRowAndEnd(t *testing.T) {
	c := New(200, 100)
	l := c.Flow(R(0, 0, 200, 100), nil)
	l.Row(c.M.ButtonH)
	l.Button("A")
	l.Button("B")
	l.End()
	x, y := l.Cursor()
	if x != 0 {
		t.Fatalf("column cursor x = %d, want 0", x)
	}
	if y != c.M.ButtonH+c.M.ControlGap {
		t.Fatalf("row height advance y = %d, want %d", y, c.M.ButtonH+c.M.ControlGap)
	}
}

func TestFlowNesting(t *testing.T) {
	c := New(200, 100)
	l := c.Flow(R(0, 0, 200, 100), nil)
	l.Row(20)
	l.Col(80)
	l.Label("a")
	l.Label("b")
	l.End()
	l.Label("c")
	l.End()
	r := l.Reserve(10, 10)
	// The row is at least 20 tall and its column content is 20 (two 7 px
	// labels and one gap), so the next widget starts at 26, not 32.
	if r.Y != 26 {
		t.Fatalf("next widget y = %d, want 26", r.Y)
	}
}

func TestFlowEndAvoidsDoubleGap(t *testing.T) {
	c := New(200, 100)
	l := c.Flow(R(0, 0, 200, 100), nil)
	l.Row(10)
	l.Row(10)
	w := c.ButtonWidth("A")
	l.Button("A")
	l.End()
	if x, _ := l.Cursor(); x != w+c.M.ControlGap {
		t.Fatalf("nested row cursor x = %d, want %d", x, w+c.M.ControlGap)
	}
	l.End()
}

func TestFlowHitTesting(t *testing.T) {
	c := New(200, 100)
	p := &Pointer{}
	l := c.Flow(R(0, 0, 200, 100), p)
	l.Row(c.M.ButtonH)
	l.Button("One")
	l.Button("Two")
	l.End()
	// Press and release on the first button in separate frames.
	p.Update(20, 5, true)
	if l.Button("no") { // different flow, no hit
		t.Fatalf("unexpected hit")
	}
	_ = l
	p.Update(20, 5, false)
	l2 := c.Flow(R(0, 0, 200, 100), p)
	l2.Row(c.M.ButtonH)
	if !l2.Button("One") {
		t.Fatalf("tap on the first button not reported")
	}
}

func TestButtonPressFeedback(t *testing.T) {
	c := New(200, 100)
	c.FillRect(0, 0, 200, 100, Paper)
	p := &Pointer{}
	l := c.Flow(R(0, 0, 200, 100), p)
	l.Row(c.M.ButtonH)
	l.Button("OK")
	// With a finger down, the face is navy instead of paper.
	p.Update(4, 4, true)
	l = c.Flow(R(0, 0, 200, 100), p)
	l.Row(c.M.ButtonH)
	l.Button("OK")
	if got := c.At(4, c.M.ButtonH/2); got != c.Role(RoleSelect) {
		t.Fatalf("pressed button face = %d, want select", got)
	}
}
