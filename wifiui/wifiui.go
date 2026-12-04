// Package wifiui is the Wi-Fi setup example: choose a network, edit its
// password on an on-screen keyboard, connect, and see the address. It is pure
// drawing code, so the host preview and the tests drive the same UI the
// firmware shows.
package wifiui

import (
	"github.com/akhenakh/rp9ux"
)

// Network is one entry in the setup list.
type Network struct {
	Name   string
	Secure bool
	Signal int // 0..4 bars
}

// DefaultNetworks is the list the example starts with. A real firmware would
// fill it from a scan; the simulator's AP is first and preselected.
var defaultNetworks = [...]Network{
	{Name: "rp2350sim", Secure: true, Signal: 4},
	{Name: "9front", Secure: true, Signal: 3},
	{Name: "glenda.net", Secure: true, Signal: 2},
	{Name: "io.lan", Secure: false, Signal: 1},
}

// DefaultNetworks returns the built-in list without allocating.
func DefaultNetworks() []Network { return defaultNetworks[:] }

// Step is the wizard page.
type Step int

const (
	StepNetworks Step = iota
	StepPassword
	StepConnected
)

// Request is what the UI asks the firmware to do.
type Request struct {
	SSID     string
	Password string
}

// App is the setup wizard state and its last layout.
type App struct {
	C   *rp9ux.Canvas
	Ptr rp9ux.Pointer

	Step Step
	Nets []Network
	Sel  int

	Text rp9ux.TextEdit // the password being typed
	KB   rp9ux.Keyboard
	Show bool
	IP   string

	Connecting bool
	ShowResult bool
	ResultOK   bool
	ResultMsg  string

	req     Request
	haveReq bool

	modalOK rp9ux.Rect
}

// New builds the wizard on a canvas.
func New(c *rp9ux.Canvas) *App {
	a := new(App)
	Init(a, c)
	return a
}

// Init sets up a caller-owned App, so firmware can keep it static.
func Init(a *App, c *rp9ux.Canvas) {
	*a = App{C: c, Nets: DefaultNetworks(), Text: rp9ux.TextEdit{Limit: 32}}
}

// SetPassword fills the password field, for a build that ships defaults.
func (a *App) SetPassword(s string) {
	a.Text.Text = s
	a.Text.Caret = len(s)
}

// TakeConnect returns the pending connection request once.
func (a *App) TakeConnect() (Request, bool) {
	if !a.haveReq {
		return Request{}, false
	}
	a.haveReq = false
	return a.req, true
}

// SetResult reports the outcome of a connection attempt. An empty err means
// success; ip is the assigned address.
func (a *App) SetResult(ip string, err error) {
	a.Connecting = false
	a.ShowResult = true
	a.C.DamageFull()
	a.ResultOK = err == nil
	if err != nil {
		a.ResultMsg = err.Error()
	} else {
		a.IP = ip
		a.ResultMsg = ip
	}
}

// Touch feeds one sample. Widgets hit-test themselves while drawing.
func (a *App) Touch(x, y int16, down bool) { a.Ptr.Update(x, y, down) }

// Frame paints one complete frame.
func (a *App) Frame(now uint32) {
	c := a.C
	c.Screen()

	if a.Connecting {
		a.drawConnecting(now)
		return
	}
	if a.ShowResult {
		a.drawResult()
		return
	}

	switch a.Step {
	case StepNetworks:
		a.drawNetworks()
	case StepPassword:
		a.drawPassword(now)
	case StepConnected:
		a.drawConnected()
	}
}

func (a *App) footerH() int16 {
	return a.C.M.ButtonH + 4*a.C.Scale
}

func (a *App) selected() Network {
	if a.Sel >= 0 && a.Sel < len(a.Nets) {
		return a.Nets[a.Sel]
	}
	return Network{Name: "unknown"}
}

// footer draws a rule and two buttons and returns their hit results.
func (a *App) footer(left, right string) (leftHit, rightHit bool) {
	c := a.C
	m := c.M
	u := c.Scale
	y := c.H - a.footerH()
	c.Rule(0, y, c.W)

	lw := c.ButtonWidth(left)
	rw := c.ButtonWidth(right)
	lr := rp9ux.R(m.DialogMargin, y+2*u, lw, m.ButtonH)
	rr := rp9ux.R(c.W-m.DialogMargin-rw, y+2*u, rw, m.ButtonH)
	c.Hit(lr)
	c.Hit(rr)
	leftHit = a.Ptr.Tapped(lr)
	rightHit = a.Ptr.Tapped(rr)
	lst, rst := rp9ux.ButtonNormal, rp9ux.ButtonNormal
	if a.Ptr.DownIn(lr) {
		lst = rp9ux.ButtonPressed
	}
	if a.Ptr.DownIn(rr) {
		rst = rp9ux.ButtonPressed
	}
	if !c.Clipped(lr) {
		c.Button(lr, left, lst)
	}
	if !c.Clipped(rr) {
		c.Button(rr, right, rst)
	}
	return
}

func (a *App) content() rp9ux.Rect {
	return rp9ux.R(0, a.C.M.HeaderH, a.C.W, a.C.H-a.C.M.HeaderH-a.footerH())
}

func (a *App) drawNetworks() {
	c := a.C
	m := c.M
	u := c.Scale
	status := "not connected"
	if a.IP != "" {
		status = "connected"
	}
	_ = c.Header("Wi-Fi", status)
	l := c.Flow(a.content().Inset(m.DialogMargin), &a.Ptr)

	l.Caption("Choose a network")
	rowsTop := l.CursorY()
	tapped := -1
	//doc:begin wifi-list
	rowH := 18 * u
	for i := range a.Nets {
		r := l.Reserve(0, rowH)
		c.Hit(r)
		if !c.Clipped(r) {
			a.drawNetRow(r, i)
		}
		if a.Ptr.Tapped(r) {
			a.Sel = i
			tapped = i
		}
	}
	//doc:end wifi-list
	if tapped >= 0 {
		// The old and the new row both change, and the old one can be below
		// the tapped row: repaint the whole block, not the rows above it.
		c.Damage(rp9ux.R(m.DialogMargin, rowsTop, c.W-2*m.DialogMargin, l.CursorY()-rowsTop))
	}
	l.Space(2 * u)
	l.Label("Tap a network, then Connect.")
	if a.IP != "" {
		// Prefix and value separately: concatenating here would allocate on
		// every frame this screen is up.
		r := l.Reserve(0, c.Body.Height)
		col := c.Role(rp9ux.RoleText)
		tx := c.DrawText(c.Body, r.X, r.Y, "Last address: ", col)
		c.DrawText(c.Body, tx, r.Y, a.IP, col)
	}

	left, right := a.footer("Password", "Connect")
	if left {
		a.Step = StepPassword
		a.C.DamageFull()
	}
	if right {
		a.connect()
	}
}

func (a *App) drawNetRow(r rp9ux.Rect, i int) {
	c := a.C
	n := a.Nets[i]
	on := i == a.Sel
	fg := c.Role(rp9ux.RoleText)
	if on {
		c.FillRect(r.X, r.Y, r.W, r.H, c.Role(rp9ux.RoleSelect))
		fg = c.Role(rp9ux.RoleSelectText)
	}
	ty := r.Y + (r.H-c.Body.Height)/2
	c.DrawText(c.Body, r.X+c.M.ListPad, ty, n.Name, fg)

	// Signal bars, right aligned after the security label.
	barsX := r.Right() - c.M.ListPad - 22*c.Scale
	base := r.Y + r.H - 4*c.Scale
	for b := 0; b < 4; b++ {
		bh := int16(2+b*2) * c.Scale
		bx := barsX + int16(b)*4*c.Scale
		col := fg
		if b >= n.Signal {
			col = c.Role(rp9ux.RoleDisabled)
			if on {
				col = c.Role(rp9ux.RoleMuted)
			}
		}
		c.FillRect(bx, base-bh, 2*c.Scale, bh, col)
	}
	label := "open"
	if n.Secure {
		label = "WPA2"
	}
	tw := c.TextWidth(c.Small, label)
	c.DrawText(c.Small, barsX-6*c.Scale-tw, r.Y+(r.H-c.Small.Height)/2, label, fg)
}

func (a *App) drawPassword(now uint32) {
	c := a.C
	m := c.M
	u := c.Scale
	_ = c.Header(a.selected().Name, "password")
	l := c.Flow(a.content().Inset(m.DialogMargin), &a.Ptr)

	l.Caption("Password")
	caret := a.Text.Caret
	if (now/500)%2 == 1 {
		caret = -1
	}
	l.Field(a.Text.Text, rp9ux.FieldOpts{
		Focused: true, Secret: !a.Show, Sel0: -1, Sel1: -1, Caret: caret,
	})
	field := l.Last()
	if l.Checkbox("Show", a.Show, false) {
		a.Show = !a.Show
	}
	l.Space(1 * u)

	//doc:begin wifi-field
	ev := l.Keyboard(&a.KB)
	if ev.Kind == rp9ux.KeyEnter {
		a.Step = StepNetworks
		a.C.DamageFull()
		return
	}
	if ev.Kind != rp9ux.KeyNone {
		a.Text.Apply(ev)
		a.C.Damage(field)
	}
	//doc:end wifi-field

	left, right := a.footer("Back", "Save")
	if left || right {
		a.Step = StepNetworks
		a.C.DamageFull()
	}
}

func (a *App) connect() {
	if a.Text.Text == "" && a.selected().Secure {
		a.Step = StepPassword
		a.C.DamageFull()
		return
	}
	//doc:begin wifi-request
	a.req = Request{SSID: a.selected().Name, Password: a.Text.Text}
	a.haveReq = true
	a.Connecting = true
	a.C.DamageFull()
	//doc:end wifi-request
}

func (a *App) drawConnecting(now uint32) {
	c := a.C
	m := c.M
	u := c.Scale
	dc := c.CenteredDialog(270*c.Scale, 84*c.Scale)
	tx := dc.X + m.DialogTextX + m.DialogMargin
	c.DrawText(c.Sys, tx, dc.Y+m.DialogMargin, "Connecting", c.Role(rp9ux.RoleText))
	c.DrawText(c.Small, tx, dc.Y+m.DialogMargin+c.Sys.Height+6*u, a.selected().Name, c.Role(rp9ux.RoleSecondary))
	// A little progress pulse, so the frozen loop still looks alive.
	dots := int((now / 300) % 4)
	for i := 0; i < dots; i++ {
		c.FillRect(tx+int16(i)*6*u, dc.Y+dc.H/2+2*u, 3*u, 3*u, c.Role(rp9ux.RoleFocus))
	}
}

func (a *App) drawResult() {
	c := a.C
	m := c.M
	u := c.Scale
	dc := c.CenteredDialog(270*c.Scale, 84*c.Scale)
	icon := rp9ux.IconAlertNote
	title := "Connected"
	if !a.ResultOK {
		icon = rp9ux.IconAlertStop
		title = "Connection failed"
	}
	c.DrawSprite(icon, dc.X+2*m.DialogMargin, dc.Y+m.DialogMargin)
	tx := dc.X + m.DialogTextX + m.DialogMargin
	c.DrawText(c.Sys, tx, dc.Y+m.DialogMargin, title, c.Role(rp9ux.RoleText))
	c.DrawText(c.Small, tx, dc.Y+m.DialogMargin+c.Sys.Height+6*u, a.selected().Name, c.Role(rp9ux.RoleSecondary))
	c.DrawTextClipped(c.Small, tx, dc.Y+m.DialogMargin+c.Sys.Height+6*u+c.Small.LineHeight,
		a.ResultMsg, dc.Right()-tx-m.DialogMargin, c.Role(rp9ux.RoleText))

	bw := c.ButtonWidth("OK")
	a.modalOK = rp9ux.R(dc.Right()-m.DialogMargin-bw, dc.Bottom()-m.DialogMargin-m.ButtonH, bw, m.ButtonH)
	c.Hit(a.modalOK)
	c.Button(a.modalOK, "OK", rp9ux.ButtonDefault)
	if a.Ptr.Tapped(a.modalOK) {
		a.ShowResult = false
		if a.ResultOK {
			a.Step = StepConnected
		} else {
			a.Step = StepPassword
		}
		a.C.DamageFull()
	}
}

func (a *App) drawConnected() {
	c := a.C
	m := c.M
	u := c.Scale
	_ = c.Header("Wi-Fi", "connected")
	l := c.Flow(a.content().Inset(m.DialogMargin), &a.Ptr)

	l.Caption("Connected")
	col := c.Role(rp9ux.RoleText)
	r := l.Reserve(0, c.Body.Height)
	tx := c.DrawText(c.Body, r.X, r.Y, "Network  ", col)
	c.DrawText(c.Body, tx, r.Y, a.selected().Name, col)
	r = l.Reserve(0, c.Body.Height)
	tx = c.DrawText(c.Body, r.X, r.Y, "Address  ", col)
	c.DrawText(c.Body, tx, r.Y, a.IP, col)
	l.Space(4 * u)
	if l.Button("Disconnect") {
		a.Step = StepNetworks
		a.IP = ""
		a.C.DamageFull()
	}
}
