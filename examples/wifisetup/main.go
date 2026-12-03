// wifisetup is the rp9ux example app: a Wi-Fi setup wizard on a Pico 2 W with
// a 320x240 touch panel. The UI is the wifiui package; this file owns the
// hardware and the radio.
//
// It targets the "Pico 2 W + Touch-LCD-2" build: the CYW43439 on GP23/24/25/29
// and the ST7789/CST816D on SPI0/I2C0.
package main

import (
	"machine"
	"time"

	"github.com/akhenakh/rp9ux"
	"github.com/akhenakh/rp9ux/wifiui"
	"github.com/soypat/cyw43439"
	"github.com/soypat/cyw43439/examples/cywnet"
	"github.com/soypat/lneto/ipv4"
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

// logStatus formats the periodic line in place. The firmware runs for days,
// so a line every two seconds must not feed the heap.
func logStatus(now uint32, step int, ip string) {
	var b [96]byte
	n := 0
	n += copy(b[n:], "wifisetup: t=")
	n = putUint(b[:], n, now/1000)
	n += copy(b[n:], "s step=")
	n = putUint(b[:], n, uint32(step))
	n += copy(b[n:], " ip=")
	n += copy(b[n:], ip)
	uart.Write(b[:n])
	uart.Write([]byte("\r\n"))
}

func putUint(b []byte, n int, v uint32) int {
	if v == 0 {
		b[n] = '0'
		return n + 1
	}
	var tmp [10]byte
	i := len(tmp)
	for v > 0 {
		i--
		tmp[i] = byte('0' + v%10)
		v /= 10
	}
	return n + copy(b[n:], tmp[i:])
}

// Static buffers: the UI allocates nothing on the heap.
var (
	fb   [320 * 240 / 2]byte
	band [320 * rp9ux.BandRows * 2]byte
)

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

// connect joins the network and returns the DHCP address. The CYW43439 needs
// its packets pumped while DHCP runs, so a goroutine drives RecvAndSend.
func connect(ssid, pass string) (string, error) {
	stack, err := cywnet.NewConfiguredPicoWithStack(ssid, pass, cyw43439.DefaultWifiConfig(), cywnet.StackConfig{
		Hostname:          "rp9ux-setup",
		MaxActiveUDPPorts: 1,
	})
	if err != nil {
		return "", err
	}
	go func() {
		for {
			stack.RecvAndSend()
			time.Sleep(5 * time.Millisecond)
		}
	}()
	dhcp, err := stack.SetupWithDHCP(cywnet.DHCPConfig{})
	if err != nil {
		return "", err
	}
	return ipv4.String(dhcp.AssignedAddr4), nil
}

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
	if !c.Init(320, 240, fb[:], band[:]) {
		logf("rp9ux: buffers too small")
		for {
			time.Sleep(time.Second)
		}
	}
	var ui wifiui.App
	wifiui.Init(&ui, &c)
	// A build that ships defaults: the emulator's access point. A real product
	// would leave this empty or load it from settings.
	ui.SetPassword("password")
	ui.Frame(0)
	if err := c.Flush(&display); err != nil {
		logf("rp9ux: flush failed")
	}
	c.TakeDamage()
	logf("wifisetup: ready")

	start := time.Now()
	var lastFrame time.Time
	var lastLog = start
	var lastDown bool
	var lastX, lastY int16 = -1, -1
	needFrame := true

	for {
		now := uint32(time.Since(start).Milliseconds())

		rx, ry, pressed := touchRead()
		x, y := ry, 240-rx
		if pressed != lastDown || (pressed && (x != lastX || y != lastY)) {
			ui.Touch(x, y, pressed)
			lastDown, lastX, lastY = pressed, x, y
			needFrame = true
		}

		//doc:begin wifi-firmware
		// A tap on Connect hands the request over here. Paint the connecting
		// modal, then block on the radio; the panel keeps that frame while
		// the join runs.
		if req, ok := ui.TakeConnect(); ok {
			ui.Frame(now)
			_ = c.Flush(&display)
			c.TakeDamage()
			logf("wifisetup: joining " + req.SSID)
			ip, err := connect(req.SSID, req.Password)
			if err != nil {
				logf("wifisetup: failed " + err.Error())
			} else {
				logf("wifisetup: connected " + ip)
			}
			ui.SetResult(ip, err)
			needFrame = true
		}
		//doc:end wifi-firmware

		if needFrame && time.Since(lastFrame) >= 30*time.Millisecond {
			lastFrame = time.Now()
			needFrame = false
			// Clip the first pass to the widget under the finger.
			hit, clipped := c.HitAt(ui.Ptr.X, ui.Ptr.Y)
			if clipped {
				c.SetRepaint(hit)
			}
			ui.Frame(now)
			if clipped {
				c.ClearRepaint()
			}
			// Draw the damaged rectangle again so the tap's new state shows.
			d, damaged := c.TakeDamage()
			tapped := ui.Ptr.TapConsumed()
			if tapped {
				ui.Ptr.ClearTapConsumed()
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
				ui.Frame(now)
				if !full {
					c.ClearRepaint()
				}
				c.TakeDamage()
			}
			if err := c.Flush(&display); err != nil {
				logf("rp9ux: flush failed")
			}
		}

		if time.Since(lastLog) >= 2*time.Second {
			lastLog = time.Now()
			logStatus(now, int(ui.Step), ui.IP)
		}
		time.Sleep(20 * time.Millisecond)
	}
}
