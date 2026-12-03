package wifiui

import (
	"errors"
	"testing"

	"github.com/akhenakh/rp9ux"
)

func newApp() (*App, *rp9ux.Canvas) {
	c := rp9ux.New(320, 240)
	a := New(c)
	a.Frame(0)
	return a, c
}

// tap injects a press and release, then runs the frame that hit-tests them.
func tap(a *App, x, y int16) {
	a.Touch(x, y, true)
	a.Touch(x, y, false)
	a.Frame(1)
}

func TestConnectRequestUsesSelection(t *testing.T) {
	a, _ := newApp()
	a.SetPassword("password")
	a.Frame(0)
	// Select the second network.
	tap(a, 40, 48+18)
	if a.Sel != 1 {
		t.Fatalf("selection = %d, want 1", a.Sel)
	}
	tap(a, 280, 230) // Connect
	req, ok := a.TakeConnect()
	if !ok {
		t.Fatalf("no connect request")
	}
	if req.SSID != "9front" || req.Password != "password" {
		t.Fatalf("request = %+v", req)
	}
	if !a.Connecting {
		t.Fatalf("not in the connecting state")
	}
	if _, again := a.TakeConnect(); again {
		t.Fatalf("request was not consumed")
	}
}

func TestSecureNetworkWithoutPasswordOpensEditor(t *testing.T) {
	a, _ := newApp()
	tap(a, 280, 230) // Connect with an empty password
	if a.Step != StepPassword {
		t.Fatalf("step = %d, want password", a.Step)
	}
	if _, ok := a.TakeConnect(); ok {
		t.Fatalf("connect should wait for a password")
	}
}

func TestKeyboardEntry(t *testing.T) {
	a, _ := newApp()
	a.Step = StepPassword
	a.Frame(0)
	tap(a, 20, 110) // q
	if a.Text.Text != "q" {
		t.Fatalf("password = %q, want q", a.Text.Text)
	}
	tap(a, 280, 150) // del
	if a.Text.Text != "" {
		t.Fatalf("password = %q, want empty", a.Text.Text)
	}
}

func TestShowPassword(t *testing.T) {
	a, _ := newApp()
	a.Step = StepPassword
	a.Frame(0)
	tap(a, 20, 68) // Show checkbox
	if !a.Show {
		t.Fatalf("password not revealed")
	}
}

func TestResultFlow(t *testing.T) {
	a, _ := newApp()
	a.SetResult("10.0.2.15", nil)
	a.Frame(0)
	if !a.ShowResult || !a.ResultOK {
		t.Fatalf("result modal not shown")
	}
	tap(a, 267, 141) // OK
	if a.ShowResult {
		t.Fatalf("result modal did not close")
	}
	if a.Step != StepConnected || a.IP != "10.0.2.15" {
		t.Fatalf("step = %d ip = %q", a.Step, a.IP)
	}
}

func TestFailureReturnsToPassword(t *testing.T) {
	a, _ := newApp()
	a.Step = StepPassword
	a.SetResult("", errors.New("no AP"))
	a.Frame(0)
	tap(a, 267, 141) // OK
	if a.Step != StepPassword {
		t.Fatalf("step = %d, want password", a.Step)
	}
	if a.ShowResult {
		t.Fatalf("result modal did not close")
	}
}

func TestDisconnect(t *testing.T) {
	a, _ := newApp()
	a.Step = StepConnected
	a.IP = "10.0.2.15"
	a.Frame(0)
	tap(a, 40, 78) // Disconnect
	if a.Step != StepNetworks || a.IP != "" {
		t.Fatalf("step = %d ip = %q", a.Step, a.IP)
	}
}

// step mimics the firmware loop: clip the frame to the widget under the
// finger, draw, then repaint any damage.
func step(a *App, c *rp9ux.Canvas, x, y int16, down bool, now uint32) {
	a.Touch(x, y, down)
	hit, clipped := c.HitAt(a.Ptr.X, a.Ptr.Y)
	if clipped {
		c.SetRepaint(hit)
	}
	a.Frame(now)
	if clipped {
		c.ClearRepaint()
	}
	d, damaged := c.TakeDamage()
	tapped := a.Ptr.TapConsumed()
	if tapped {
		a.Ptr.ClearTapConsumed()
	}
	if damaged || tapped {
		if !damaged {
			c.DamageFull()
			d, _ = c.TakeDamage()
		}
		full := d.W >= c.W && d.H >= c.H
		c.ClearDirty()
		if !full {
			c.SetRepaint(d)
		}
		a.Frame(now + 1)
		if !full {
			c.ClearRepaint()
		}
		c.TakeDamage()
	}
}

// TestFastSelectionRedrawsOldRow taps two rows in a row, the way a finger
// does when it moves quickly down the list: the first row must lose its
// highlight, not stay selected as well.
func TestFastSelectionRedrawsOldRow(t *testing.T) {
	c := rp9ux.New(320, 240)
	a := New(c)
	a.SetPassword("password")
	a.Frame(0)

	step(a, c, 40, 50, true, 10)
	step(a, c, 40, 50, false, 11)
	step(a, c, 40, 68, true, 12)
	step(a, c, 40, 68, false, 13)

	if a.Sel != 1 {
		t.Fatalf("selection = %d, want 1", a.Sel)
	}
	sel := c.Role(rp9ux.RoleSelect)
	if c.At(300, 50) == sel {
		t.Fatal("row 0 still looks selected")
	}
	if c.At(300, 68) != sel {
		t.Fatal("row 1 is not highlighted")
	}
}

// TestSelectionUpwardsClearsOldRow taps a lower row and then a higher one:
// the old highlight below the tap must be repainted too.
func TestSelectionUpwardsClearsOldRow(t *testing.T) {
	c := rp9ux.New(320, 240)
	a := New(c)
	a.SetPassword("password")
	a.Frame(0)

	// Row 2 (y = 41 + 2*18 + 9 = 86), then row 0.
	step(a, c, 40, 86, true, 10)
	step(a, c, 40, 86, false, 11)
	step(a, c, 40, 50, true, 12)
	step(a, c, 40, 50, false, 13)

	if a.Sel != 0 {
		t.Fatalf("selection = %d, want 0", a.Sel)
	}
	sel := c.Role(rp9ux.RoleSelect)
	if c.At(300, 86) == sel {
		t.Fatal("row 2 still looks selected")
	}
	if c.At(300, 50) != sel {
		t.Fatal("row 0 is not highlighted")
	}
}
