// Package weather is a demo dashboard for a small touch panel: a simulated
// NTP clock and a Quebec City forecast update in background goroutines while
// the UI keeps drawing and accepting taps.
//
// The network is fake on purpose. Service stands in for the HTTP and NTP
// clients: it sleeps to imitate latency and publishes a Snapshot under a
// mutex. The UI never calls those clients, so a slow request cannot block a
// frame. The manual's Weather page uses this package as the concurrency
// tutorial and the firmware in examples/weather runs it on the panel.
package weather

import "github.com/akhenakh/rp9ux"

// App is the dashboard state: the canvas, the pointer and the service to
// read. The UI fields are plain data and the service owns the snapshots.
type App struct {
	C   *rp9ux.Canvas
	Ptr rp9ux.Pointer
	Svc *Service

	ThemeIdx int
	Taps     int

	themeApplied int
	big          rp9ux.Font
	temp         rp9ux.Font
}

// New builds the dashboard on a canvas and a service.
func New(c *rp9ux.Canvas, svc *Service) *App {
	a := new(App)
	Init(a, c, svc)
	return a
}

// Init resets a caller-owned App, so firmware can keep it static.
func Init(a *App, c *rp9ux.Canvas, svc *Service) {
	*a = App{C: c, Svc: svc}
	// The clock and temperature are the two things read from across the
	// room, so they use the title face scaled further up instead of the
	// normal widget text.
	a.big = rp9ux.FontTitle.Scaled(3)
	a.temp = rp9ux.FontTitle.Scaled(4)
}

// Touch feeds one touch sample.
func (a *App) Touch(x, y int16, down bool) { a.Ptr.Update(x, y, down) }

// Frame paints one dashboard frame. The only service call is Snapshot, a
// short copy under the service lock; the weather fetch and NTP sleep happen
// on other goroutines.
func (a *App) Frame(now uint32) {
	c := a.C
	if a.ThemeIdx != a.themeApplied {
		switch a.ThemeIdx {
		case 1:
			c.SetTheme(&rp9ux.DarkTheme)
		case 2:
			c.SetTheme(&rp9ux.MonoTheme)
		default:
			c.SetTheme(&rp9ux.LightTheme)
		}
		a.themeApplied = a.ThemeIdx
	}

	//doc:begin weather-frame
	// The only service call in a frame is Snapshot: a short mutex copy. The
	// fake NTP and weather clients run on their own goroutines, so this
	// function never waits for the network.
	snap := a.Svc.Snapshot()
	c.Screen()
	l := c.Flow(rp9ux.R(8, 8, c.W-16, c.H-16), &a.Ptr)
	l.Gap(2)

	l.Caption("QUEBEC CITY")

	// The clock is drawn with DrawInt and DrawText so a frame allocates
	// nothing: three two-digit fields separated by colons.
	clock := l.Reserve(0, a.big.Height+2)
	a.drawClock(clock, snap)

	date := l.Reserve(0, c.Small.Height)
	a.drawDate(date, snap)

	l.Rule()

	temp := l.Reserve(0, a.temp.Height+2)
	a.drawTemp(temp, snap)

	l.Label(snap.Summary)
	a.drawWind(l.Reserve(0, c.Small.Height), snap)
	a.drawUpdated(l.Reserve(0, c.Small.Height), snap)
	l.Space(2)

	l.Row(c.M.ButtonH)
	if l.Button("Refresh") {
		a.Svc.Refresh() // non-blocking: marks busy, wakes the worker
		a.Taps++
		c.DamageFull()
	}
	if l.Button("Theme") {
		a.ThemeIdx = (a.ThemeIdx + 1) % 3
		a.Taps++
		c.DamageFull()
	}
	l.End()

	a.drawStatus(l.Reserve(0, c.Small.Height), snap)
	a.drawTaps(l.Reserve(0, c.Small.Height))
	//doc:end weather-frame
}

func (a *App) drawClock(r rp9ux.Rect, snap Snapshot) {
	c := a.C
	col := c.Role(rp9ux.RoleText)
	x := r.X + (r.W-8*a.big.Advance)/2
	x = drawTwo(c, &a.big, x, r.Y, snap.Hour, col)
	x = c.DrawText(&a.big, x, r.Y, ":", col)
	x = drawTwo(c, &a.big, x, r.Y, snap.Min, col)
	x = c.DrawText(&a.big, x, r.Y, ":", col)
	drawTwo(c, &a.big, x, r.Y, snap.Sec, col)
}

func (a *App) drawDate(r rp9ux.Rect, snap Snapshot) {
	c := a.C
	col := c.Role(rp9ux.RoleSecondary)
	// Weekday (3) + space + day (2) + space + month (3) + space + year (4).
	x := r.X + (r.W-15*c.Body.Advance)/2
	x = c.DrawText(c.Body, x, r.Y, snap.Weekday, col)
	x = c.DrawText(c.Body, x, r.Y, " ", col)
	x = c.DrawInt(c.Body, x, r.Y, int(snap.Day), col)
	x = c.DrawText(c.Body, x, r.Y, " ", col)
	x = c.DrawText(c.Body, x, r.Y, snap.Month, col)
	x = c.DrawText(c.Body, x, r.Y, " ", col)
	c.DrawInt(c.Body, x, r.Y, int(snap.Year), col)
}

func (a *App) drawTemp(r rp9ux.Rect, snap Snapshot) {
	c := a.C
	col := c.Role(rp9ux.RoleText)
	tenths := int(snap.TempTenths)
	neg := tenths < 0
	if neg {
		tenths = -tenths
	}
	whole := tenths / 10
	frac := tenths % 10
	digits := 1
	for v := whole; v >= 10; v /= 10 {
		digits++
	}
	cells := digits + 3 // digits, '.', fraction, 'C'
	if neg {
		cells++
	}
	width := int16(cells) * a.temp.Advance
	x := r.X + (r.W-width)/2
	if neg {
		x = c.DrawText(&a.temp, x, r.Y, "-", col)
	}
	x = c.DrawInt(&a.temp, x, r.Y, whole, col)
	x = c.DrawText(&a.temp, x, r.Y, ".", col)
	x = c.DrawInt(&a.temp, x, r.Y, frac, col)
	c.DrawText(&a.temp, x, r.Y, "C", col)
}

func (a *App) drawWind(r rp9ux.Rect, snap Snapshot) {
	c := a.C
	col := c.Role(rp9ux.RoleSecondary)
	x := r.X
	x = c.DrawText(c.Small, x, r.Y, "wind ", col)
	x = c.DrawInt(c.Small, x, r.Y, int(snap.WindKPH), col)
	x = c.DrawText(c.Small, x, r.Y, " km/h ", col)
	c.DrawText(c.Small, x, r.Y, snap.WindDir, col)
}

func (a *App) drawUpdated(r rp9ux.Rect, snap Snapshot) {
	c := a.C
	col := c.Role(rp9ux.RoleMuted)
	if snap.Busy {
		c.DrawText(c.Small, r.X, r.Y, "updating...", col)
		return
	}
	age := snap.NowUnix - snap.WeatherAt
	if age < 0 {
		age = 0
	}
	x := c.DrawText(c.Small, r.X, r.Y, "updated ", col)
	x = c.DrawInt(c.Small, x, r.Y, int(age), col)
	c.DrawText(c.Small, x, r.Y, "s ago", col)
}

func (a *App) drawStatus(r rp9ux.Rect, snap Snapshot) {
	c := a.C
	col := c.Role(rp9ux.RoleSecondary)
	x := r.X
	if snap.NTPBusy {
		x = c.DrawText(c.Small, x, r.Y, "NTP: syncing", col)
	} else {
		x = c.DrawText(c.Small, x, r.Y, "NTP: synced", col)
	}
	x = c.DrawText(c.Small, x, r.Y, "  ·  ", col)
	if snap.Busy {
		c.DrawText(c.Small, x, r.Y, "weather: updating", c.Role(rp9ux.RoleFocus))
	} else {
		c.DrawText(c.Small, x, r.Y, "weather: idle", col)
	}
}

func (a *App) drawTaps(r rp9ux.Rect) {
	c := a.C
	col := c.Role(rp9ux.RoleMuted)
	x := c.DrawText(c.Small, r.X, r.Y, "fake actions: ", col)
	x = c.DrawInt(c.Small, x, r.Y, a.Taps, col)
	c.DrawText(c.Small, x, r.Y, "  (UI stays live)", col)
}

// drawTwo draws a zero-padded two digit field with DrawInt, no string
// formatting and no allocation.
func drawTwo(c *rp9ux.Canvas, f *rp9ux.Font, x, y int16, v int16, col rp9ux.Color) int16 {
	if v < 10 {
		x = c.DrawText(f, x, y, "0", col)
	}
	return c.DrawInt(f, x, y, int(v), col)
}
