// rp9ux weather dashboard example on the Waveshare RP2350-Touch-LCD-2.
//
// The fake NTP and weather workers run in background goroutines while the
// main loop keeps polling touch and redrawing. The UI is the pure weather
// package; the firmware only owns the hardware, the clock tick and Present.
package main

import (
	"machine"
	"time"

	"github.com/akhenakh/rp9ux"
	"github.com/akhenakh/rp9ux/weather"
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
	if !c.InitWith(320, 240, fb[:], band[:], rp9ux.Options{Bold: true}) {
		logf("rp9ux: buffers too small")
		for {
			time.Sleep(time.Second)
		}
	}

	//doc:begin weather-firmware
	svc := weather.NewService()
	var app weather.App
	weather.Init(&app, &c, svc)
	app.Frame(0)
	_ = c.Flush(&display)
	c.TakeDamage()

	// The workers sleep on their own goroutines. From here on the main loop
	// is free to accept taps and paint frames.
	svc.Start()
	//doc:end weather-firmware
	logf("weather: ready")

	start := time.Now()
	var lastFrame time.Time
	var lastTick time.Time
	var lastDown bool
	var lastX, lastY int16 = -1, -1
	needFrame := true

	for {
		now := uint32(time.Since(start).Milliseconds())

		rx, ry, pressed := touchRead()
		x, y := ry, 240-rx
		if pressed != lastDown || (pressed && (x != lastX || y != lastY)) {
			app.Touch(x, y, pressed)
			lastDown, lastX, lastY = pressed, x, y
			needFrame = true
		}

		// The clock changes once a second, so the viewer sees the dashboard
		// live even while the weather worker is sleeping.
		if time.Since(lastTick) >= time.Second {
			lastTick = time.Now()
			needFrame = true
		}

		if needFrame && time.Since(lastFrame) >= 30*time.Millisecond {
			lastFrame = time.Now()
			needFrame = false
			if err := c.Present(&app, &app.Ptr, now, &display); err != nil {
				logf("rp9ux: flush failed")
			}
		}
		time.Sleep(20 * time.Millisecond)
	}
}
