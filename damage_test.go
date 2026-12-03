package rp9ux

import "testing"

func TestDamageUnion(t *testing.T) {
	c := New(100, 100)
	c.Damage(R(10, 10, 5, 5))
	c.Damage(R(30, 20, 5, 5))
	d, ok := c.TakeDamage()
	if !ok {
		t.Fatal("no damage")
	}
	if d != R(10, 10, 25, 15) {
		t.Fatalf("damage = %+v, want 10,10 25x15", d)
	}
	if c.HasDamage() {
		t.Fatal("damage not cleared")
	}
}

func TestRepaintClips(t *testing.T) {
	c := New(40, 20)
	c.Clear(Paper)
	c.ClearDirty()
	c.SetRepaint(R(5, 5, 4, 4))
	c.FillRect(0, 0, 40, 20, Ink)
	c.ClearRepaint()
	if c.At(4, 4) != Paper || c.At(5, 5) != Ink || c.At(8, 8) != Ink || c.At(9, 9) != Paper {
		t.Fatalf("repaint clip failed")
	}
	d := c.Dirty()
	if d != R(5, 5, 4, 4) {
		t.Fatalf("dirty = %+v, want the repaint rect", d)
	}
}

func TestFlowRecordsTapDamage(t *testing.T) {
	c := New(200, 100)
	p := &Pointer{}
	l := c.Flow(R(0, 0, 200, 100), p)
	l.Row(c.M.ButtonH)
	w := c.ButtonWidth("Go")
	l.Button("Go")
	l.End()
	_ = w

	// Press and release on the button; the release frame consumes the tap
	// and records the button rectangle, not the whole screen.
	p.Update(4, 4, true)
	l = c.Flow(R(0, 0, 200, 100), p)
	l.Row(c.M.ButtonH)
	l.Button("Go")
	l.End()
	p.Update(4, 4, false)
	l = c.Flow(R(0, 0, 200, 100), p)
	l.Row(c.M.ButtonH)
	if !l.Button("Go") {
		t.Fatal("tap not reported")
	}
	d, ok := c.TakeDamage()
	if !ok {
		t.Fatal("tap recorded no damage")
	}
	if d.W != w || d.H != c.M.ButtonH {
		t.Fatalf("damage = %+v, want the button %dx%d", d, w, c.M.ButtonH)
	}
}

func TestFlowHitMap(t *testing.T) {
	c := New(200, 100)
	p := &Pointer{}
	l := c.Flow(R(0, 0, 200, 100), p)
	l.Row(c.M.ButtonH)
	w := c.ButtonWidth("Go")
	l.Button("Go")
	l.End()

	r, ok := c.HitAt(4, 4)
	if !ok || r.W != w || r.H != c.M.ButtonH {
		t.Fatalf("hit = %+v ok=%v, want the button %dx%d", r, ok, w, c.M.ButtonH)
	}
	if _, ok := c.HitAt(150, 4); ok {
		t.Fatal("hit outside the button")
	}
}
