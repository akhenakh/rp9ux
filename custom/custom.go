// Package custom is a small example app that draws a widget rp9ux does not
// ship: a rotary dial built from Canvas primitives. It shows how hand-drawn
// UI joins a Flow, registers a hit rectangle, asks for a repaint when its value
// changes, and keeps its state in the app like every other widget.
package custom

import "github.com/akhenakh/rp9ux"

// App is the example's whole state. The dials own nothing; the frame rebuilds
// the interface from these two floats and the pointer.
type App struct {
	C   *rp9ux.Canvas
	Ptr rp9ux.Pointer

	Volume float32
	Tone   float32

	ThemeIdx int

	themeApplied int
}

// New builds the example on a canvas.
func New(c *rp9ux.Canvas) *App {
	a := new(App)
	Init(a, c)
	return a
}

// Init resets the app on a caller-owned App, so firmware can keep it static.
func Init(a *App, c *rp9ux.Canvas) {
	// The canvas starts on the light theme, so no theme switch is pending on
	// the first frame and a touch repaint stays partial.
	*a = App{C: c, Volume: 0.35, Tone: 0.7}
}

// Touch feeds one touch sample.
func (a *App) Touch(x, y int16, down bool) { a.Ptr.Update(x, y, down) }

// Frame paints one complete frame.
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

	c.Screen()
	content := c.Header("Custom widget", "drag a dial")
	l := c.Flow(content.Inset(c.M.DialogMargin), &a.Ptr)
	u := c.Scale

	//doc:begin custom-layout
	// Reserve is the bridge between a Flow and hand-drawn UI: it places the
	// box and advances the cursor, then the app paints inside it.
	l.Caption("A hand-drawn control")
	l.Paragraph("Touch a dial and drag around its ring to set the value.")
	l.Space(3 * u)
	l.Row(120 * u)
	a.Volume = Dial(c, l.Reserve(120*u, 128*u), "volume", a.Volume, &a.Ptr)
	a.Tone = Dial(c, l.Reserve(120*u, 128*u), "tone", a.Tone, &a.Ptr)
	l.End()
	l.Space(4 * u)
	l.Rule()
	l.Space(3 * u)
	l.Row(c.M.ButtonH)
	if l.Button("Reset") {
		a.Volume, a.Tone = 0.35, 0.7
		c.DamageFull() // a tap resets both dials, not just the button
	}
	if l.Button("Theme") {
		a.ThemeIdx = (a.ThemeIdx + 1) % 3
		c.DamageFull()
	}
	l.End()
	//doc:end custom-layout
}

// circleStep is 64 points of the unit circle in Q8: x = 256*cos(a),
// y = 256*sin(a), with y growing downwards like the panel. A point is indexed
// by (step+64)%64, so a dial can sweep through 360 degrees without trigonometry.
type circleStep struct{ x, y int16 }

var unitCircle = [65]circleStep{
	{256, 0}, {255, 25}, {251, 50}, {245, 74}, {237, 98},
	{226, 121}, {213, 142}, {198, 162}, {181, 181}, {162, 198},
	{142, 213}, {121, 226}, {98, 237}, {74, 245}, {50, 251},
	{25, 255}, {0, 256}, {-25, 255}, {-50, 251}, {-74, 245},
	{-98, 237}, {-121, 226}, {-142, 213}, {-162, 198}, {-181, 181},
	{-198, 162}, {-213, 142}, {-226, 121}, {-237, 98}, {-245, 74},
	{-251, 50}, {-255, 25}, {-256, 0}, {-255, -25}, {-251, -50},
	{-245, -74}, {-237, -98}, {-226, -121}, {-213, -142}, {-198, -162},
	{-181, -181}, {-162, -198}, {-142, -213}, {-121, -226}, {-98, -237},
	{-74, -245}, {-50, -251}, {-25, -255}, {0, -256}, {25, -255},
	{50, -251}, {74, -245}, {98, -237}, {121, -226}, {142, -213},
	{162, -198}, {181, -181}, {198, -162}, {213, -142}, {226, -121},
	{237, -98}, {245, -74}, {251, -50}, {255, -25}, {256, 0},
}

const (
	dialStart = 24 // 135 degrees: the lower left
	dialSteps = 48 // a 270 degree sweep to the lower right
)

// circlePoint returns the point radius pixels from (cx, cy) at step.
func circlePoint(cx, cy int16, step int, radius int16) (int16, int16) {
	q := unitCircle[(dialStart+step)%64]
	return cx + int16(int32(q.x)*int32(radius)>>8),
		cy + int16(int32(q.y)*int32(radius)>>8)
}

// Dial paints a rotary control in r and returns the value the finger chose.
// Like a Flow widget it draws the value it was given and reports a new one;
// the app assigns it and the firmware's second frame shows the change.
//
//doc:begin custom-dial
func Dial(c *rp9ux.Canvas, r rp9ux.Rect, label string, value float32, p *rp9ux.Pointer) float32 {
	c.Hit(r)
	if c.Clipped(r) {
		return value
	}
	u := c.Scale
	size := r.W
	if r.H < size {
		size = r.H
	}
	cx, cy := r.X+r.W/2, r.Y+size/2
	radius := size/2 - 2*u

	// The pressed state is the only feedback touch has, and a role keeps it
	// readable in every theme.
	border := c.Role(rp9ux.RoleLine)
	if p != nil && p.DownIn(r) {
		border = c.Role(rp9ux.RoleFocus)
	}
	c.RoundRect(cx-radius-u, cy-radius-u, 2*(radius+u), 2*(radius+u),
		radius+u, c.Role(rp9ux.RoleControl), border)

	// Track and filled arc: one square per step, major ticks every 45 degrees.
	for i := 0; i <= dialSteps; i++ {
		x, y := circlePoint(cx, cy, i, radius)
		col := c.Role(rp9ux.RoleTrack)
		if float32(i) <= value*dialSteps {
			col = c.Role(rp9ux.RoleFocus)
		}
		w := 2 * u
		c.FillRect(x-w/2, y-w/2, w, w, col)
		if i%6 == 0 {
			ix, iy := circlePoint(cx, cy, i, radius-5*u)
			ox, oy := circlePoint(cx, cy, i, radius+2*u)
			c.Line(ix, iy, ox, oy, c.Role(rp9ux.RoleMuted))
		}
	}

	// Needle and hub.
	nx, ny := circlePoint(cx, cy, int(value*dialSteps), radius-7*u)
	c.Line(cx, cy, nx, ny, c.Role(rp9ux.RoleText))
	c.RoundRect(cx-3*u, cy-3*u, 6*u, 6*u, 3*u, c.Role(rp9ux.RoleText), rp9ux.NoColor)

	// Caption and a numeric readout, drawn without formatting a string.
	ty := r.Y + size
	lw := c.TextWidth(c.Small, label)
	c.DrawText(c.Small, cx-lw/2, ty, label, c.Role(rp9ux.RoleSecondary))
	pct := int(value*100 + 0.5)
	digits := 1
	for v := pct; v >= 10; v /= 10 {
		digits++
	}
	vw := int16(digits)*c.Body.Advance + c.TextWidth(c.Body, "%")
	vx := cx - vw/2
	vy := ty + c.Small.LineHeight + u
	vx = c.DrawInt(c.Body, vx, vy, pct, c.Role(rp9ux.RoleText))
	c.DrawText(c.Body, vx, vy, "%", c.Role(rp9ux.RoleText))

	// Hit test by direction: the closest point on the arc is the chosen step.
	// Ignore the hub so a tap there cannot jump the value to one end.
	if p == nil || !p.DownIn(r) {
		return value
	}
	dx, dy := p.X-cx, p.Y-cy
	if dx*dx+dy*dy < radius*radius/4 {
		return value
	}
	best, bestDot := 0, int32(-1<<30)
	for i := 0; i <= dialSteps; i++ {
		q := unitCircle[(dialStart+i)%64]
		dot := int32(dx)*int32(q.x) + int32(dy)*int32(q.y)
		if dot > bestDot {
			bestDot, best = dot, i
		}
	}
	next := float32(best) / dialSteps
	if next != value {
		c.Damage(r) // only this dial needs the transition repaint
	}
	return next
}

//doc:end custom-dial
