// rp9ux big-key keyboard example on the Waveshare RP2350-Touch-LCD-2.
//
// SwipeKeyboard replaces the dense QWERTY with nine large letter keys: tap for
// the centre glyph, or hold and release right, down or left for the glyph on
// that edge. The firmware owns the hardware and the frame pacing; the UI is
// the library component, so the manual renders the same pixels.
package main

import (
	"machine"
	"time"

	"github.com/akhenakh/rp9ux"
	"tinygo.org/x/drivers"
	"tinygo.org/x/drivers/st7789"
)

const (
	lcdRST    = machine.GPIO20
	lcdDC     = machine.GPIO16
	lcdCS     = machine.GPIO17
	lcdBL     = machine.GPIO15
	touchAddr = 0x15
)

var (
	uart = machine.UART0
	i2c  = machine.I2C0
)

func logf(s string) {
	uart.Write([]byte(s))
	uart.Write([]byte("\r\n"))
}

// touchRead returns the CST816D point in native panel coordinates (240x320).
func touchRead() (x, y int16, pressed bool) {
	var buf [5]byte
	if err := i2c.Tx(touchAddr, []byte{0x02}, buf[:]); err != nil {
		return 0, 0, false
	}
	if buf[0] == 0 {
		return 0, 0, false
	}
	x = int16(uint16(buf[1]&0x0F)<<8 | uint16(buf[2]))
	y = int16(uint16(buf[3]&0x0F)<<8 | uint16(buf[4]))
	return x, y, true
}

func touchInit() {
	lcdRST.Configure(machine.PinConfig{Mode: machine.PinOutput})
	lcdRST.Low()
	time.Sleep(10 * time.Millisecond)
	lcdRST.High()
	time.Sleep(50 * time.Millisecond)
	_ = i2c.Tx(touchAddr, []byte{0xFE, 0x01}, nil) // auto sleep off
	_ = i2c.Tx(touchAddr, []byte{0xFA, 0x41}, nil) // irq on point
	_ = i2c.Tx(touchAddr, []byte{0xED, 0x01}, nil)
	_ = i2c.Tx(touchAddr, []byte{0xEE, 0x01}, nil)
}

// app is the example's small state: one field and the keyboard.
type app struct {
	C    *rp9ux.Canvas
	Ptr  rp9ux.Pointer
	Text rp9ux.TextEdit
	KB   rp9ux.SwipeKeyboard
}

func (a *app) Touch(x, y int16, down bool) { a.Ptr.Update(x, y, down) }

func (a *app) Frame(now uint32) {
	c := a.C
	c.Screen()
	status := "Q up = 123"
	if a.KB.Mode == rp9ux.SwipeNumeric {
		status = "1 up = letters"
	}
	content := c.Header("big keys", status)
	l := c.Flow(content.Inset(c.M.DialogMargin), &a.Ptr)
	l.Caption("Type here")
	l.Field(a.Text.Text, rp9ux.FieldOpts{Focused: true, Sel0: -1, Caret: -1})
	field := l.Last()
	if ev := l.SwipeKeyboard(&a.KB, now); ev.Kind != rp9ux.KeyNone {
		a.Text.Apply(ev)
		c.Damage(field) // the field changed after it was drawn
	}
}

// Static buffers: the UI allocates nothing on the heap.
var (
	fb   [320 * 240 / 2]byte
	band [320 * rp9ux.BandRows * 2]byte
)

func main() {
	uart.Configure(machine.UARTConfig{BaudRate: 115200, TX: machine.UART0_TX_PIN})
	i2c.Configure(machine.I2CConfig{Frequency: 400e3, SDA: machine.GPIO12, SCL: machine.GPIO13})
	touchInit()

	machine.SPI0.Configure(machine.SPIConfig{Frequency: 40 * machine.MHz, Mode: 0})
	display := st7789.New(machine.SPI0, lcdRST, lcdDC, lcdCS, lcdBL)
	display.Configure(st7789.Config{Width: 240, Height: 320, Rotation: drivers.Rotation90})
	lcdBL.Configure(machine.PinConfig{Mode: machine.PinOutput})
	lcdBL.High()

	var c rp9ux.Canvas
	// Bold body text keeps the small edge glyphs readable on a 2" panel.
	if !c.InitWith(320, 240, fb[:], band[:], rp9ux.Options{Bold: true}) {
		logf("rp9ux: buffers too small")
		for {
			time.Sleep(time.Second)
		}
	}
	var a app
	a.C = &c
	a.Frame(0)
	_ = c.Flush(&display)
	c.TakeDamage() // the first frame is fully flushed; no repaint pending
	logf("rp9ux: big keys ready")

	start := time.Now()
	var lastFrame time.Time
	var lastDown bool
	var lastX, lastY int16 = -1, -1
	needFrame := true

	for {
		now := uint32(time.Since(start).Milliseconds())

		rx, ry, pressed := touchRead()
		x, y := ry, 240-rx
		if pressed {
			// The letter fan appears after a hold delay even when the
			// finger does not move, so a held touch still needs frames.
			needFrame = true
		}
		if pressed != lastDown || (pressed && (x != lastX || y != lastY)) {
			a.Touch(x, y, pressed)
			lastDown, lastX, lastY = pressed, x, y
			needFrame = true
		}

		// Redraw only when something changed; between taps the panel bus
		// stays idle.
		if needFrame && time.Since(lastFrame) >= 30*time.Millisecond {
			lastFrame = time.Now()
			needFrame = false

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
				a.Frame(now)
				if !full {
					c.ClearRepaint()
				}
				c.TakeDamage()
			}
			if err := c.Flush(&display); err != nil {
				logf("rp9ux: flush failed")
			}
		}
		time.Sleep(20 * time.Millisecond)
	}
}
