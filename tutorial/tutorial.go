// Package tutorial is the rp9ux tutorial app: every widget, every field state
// and every icon on numbered pages.
//
// The app is also the source of the manual. Code between a
// `//doc:begin NAME` and a `//doc:end NAME` comment is extracted verbatim by
// cmd/mkdocs and placed beside the screenshot of the page it draws, so the
// comments you read here are the comments that ship in docs/. Name a block
// once, keep it short enough to read on a page, and do not nest markers.
//
// The drawing model is immediate mode: Frame paints the whole interface into
// the 4-bit canvas, widgets place themselves in a Flow, and a widget's return
// value reports what the finger did. Nothing is retained between frames except
// the plain state in App. The firmware draws one frame when a touch edge
// arrives, and one more when a widget consumed a tap, because the state a tap
// changes is applied after the widget drew itself.
package tutorial

import (
	"unsafe"

	"github.com/akhenakh/rp9ux"
)

// Page is one tutorial page.
type Page int

const (
	PageButtons Page = iota
	PageChoices
	PageFields
	PageKeyboard
	PageScroll
	PageLists
	PageIcons
	PageDialogs
	PageScaling
	PageSwipeText
	PageSwipeNumeric
	NumPages
)

// ThemeName names a theme index.
func ThemeName(i int) string {
	return [...]string{"light", "dark", "mono"}[i]
}

// App is the tutorial state and its last layout.
//
// All of it is plain data: the frame rebuilds the interface from these fields,
// and a widget can only change them through a value it returns. That is what
// keeps an immediate-mode UI testable and small.
type App struct {
	C   *rp9ux.Canvas
	Ptr rp9ux.Pointer

	Page     Page
	ThemeIdx int

	// Choices page: the state the check boxes and radios show.
	CheckOff bool
	CheckOn  bool
	Radio    int

	// Fields and keyboard pages: the text being edited and the keyboard's
	// own state (shift, symbols page, numeric mode).
	Text rp9ux.TextEdit
	KB   rp9ux.Keyboard

	// Lists page: the selected row and the first visible row.
	ListSel   int
	ListFirst int

	// Scroll page: thumb positions, owned by the app.
	ScrollA float32
	ScrollB float32
	ScrollC float32
	ScrollV float32

	// Scaling page.
	Remember bool

	// Dialogs page: which modal is up.
	Centered   bool
	Fullscreen bool

	// Swipe keyboard pages: the text being edited and its keyboard state.
	SwipeText rp9ux.TextEdit
	SwipeNum  rp9ux.TextEdit
	SwipeKB   rp9ux.SwipeKeyboard

	themeApplied  int
	swipeModePage Page
	content       rp9ux.Rect
	modalOK       rp9ux.Rect

	// The header string is cached because building it every frame would
	// allocate; it changes only when the page or the theme does. It points
	// into statusBuf, so the page change allocates nothing either.
	status      string
	statusBuf   [32]byte
	statusPage  Page
	statusTheme int
}

// New builds the tutorial on a canvas.
func New(c *rp9ux.Canvas) *App {
	a := new(App)
	Init(a, c)
	return a
}

// Init sets up a caller-owned App, so firmware can keep it static.
func Init(a *App, c *rp9ux.Canvas) {
	*a = App{
		C:             c,
		CheckOn:       true,
		Radio:         1,
		Text:          rp9ux.TextEdit{Text: "glenda", Caret: 6, Limit: 24},
		SwipeText:     rp9ux.TextEdit{Text: "", Caret: 0, Limit: 24},
		SwipeNum:      rp9ux.TextEdit{Text: "42", Caret: 2, Limit: 24},
		ScrollA:       0.3,
		ScrollB:       0.3,
		ScrollC:       0.3,
		ScrollV:       0.25,
		themeApplied:  0,
		swipeModePage: -1,
		statusPage:    -1,
		statusTheme:   -1,
	}
}

func (a *App) theme() *rp9ux.Theme {
	switch a.ThemeIdx {
	case 1:
		return &rp9ux.DarkTheme
	case 2:
		return &rp9ux.MonoTheme
	}
	return &rp9ux.LightTheme
}

// statusText is the header's right hand side, cached so a redraw does not
// build a new string. It is formatted into a fixed buffer, so a page or theme
// change allocates nothing.
func (a *App) statusText() string {
	if a.statusPage != a.Page || a.statusTheme != a.ThemeIdx || a.status == "" {
		a.statusPage = a.Page
		a.statusTheme = a.ThemeIdx
		var tmp [32]byte
		n := 0
		n += copy(tmp[n:], ThemeName(a.ThemeIdx))
		n += copy(tmp[n:], " · ")
		n = putInt(tmp[:], n, int(a.Page)+1)
		tmp[n] = '/'
		n++
		n = putInt(tmp[:], n, int(NumPages))
		n += copy(tmp[n:], " · ")
		n = putInt(tmp[:], n, int(a.C.Scale))
		tmp[n] = 'x'
		n++
		if a.C.Bold {
			n += copy(tmp[n:], " bold")
		}
		copy(a.statusBuf[:], tmp[:n])
		a.status = unsafe.String(unsafe.SliceData(a.statusBuf[:]), n)
	}
	return a.status
}

// putInt writes a decimal at buf[n:] without building a string.
func putInt(buf []byte, n, v int) int {
	if v == 0 {
		buf[n] = '0'
		return n + 1
	}
	var digits [12]byte
	i := len(digits)
	for v > 0 {
		i--
		digits[i] = byte('0' + v%10)
		v /= 10
	}
	return n + copy(buf[n:], digits[i:])
}

// Frame paints one complete frame.
func (a *App) Frame(now uint32) {
	c := a.C
	//doc:begin theme
	// A theme is a 16 colour table plus a role map. SetTheme swaps both and
	// invalidates the canvas; widgets keep asking for roles, never colours.
	if a.ThemeIdx != a.themeApplied {
		c.SetTheme(a.theme())
		a.themeApplied = a.ThemeIdx
	}
	//doc:end theme

	//doc:begin frame
	// Screen fills the panel with the theme's face colour: there is no
	// desktop behind the app. Header draws an optional title band and
	// returns the content rectangle below it.
	c.Screen()
	a.content = c.Header("rp9ux tutorial", a.statusText())
	//doc:end frame

	// A modal replaces the whole frame: the page is not drawn, so its
	// widgets cannot be hit while the modal is up.
	if a.Fullscreen {
		a.drawFullscreen()
		return
	}
	if a.Centered {
		a.drawMessage()
		return
	}

	// The footer is app chrome, not a widget area: reserve its height before
	// laying out the page, then draw it over the last row.
	footer := a.footerHeight()
	a.content.H -= footer
	a.drawFooter()

	// Each swipe page starts in its own mode, but a long-press up on the
	// first key can still flip the keyboard while the page is up.
	if a.swipeModePage != a.Page {
		switch a.Page {
		case PageSwipeText:
			a.SwipeKB.Mode = rp9ux.SwipeText
		case PageSwipeNumeric:
			a.SwipeKB.Mode = rp9ux.SwipeNumeric
		}
		a.swipeModePage = a.Page
	}

	switch a.Page {
	case PageButtons:
		a.pageButtons()
	case PageChoices:
		a.pageChoices()
	case PageFields:
		a.pageFields()
	case PageKeyboard:
		a.pageKeyboard(now)
	case PageScroll:
		a.pageScroll()
	case PageLists:
		a.pageLists()
	case PageIcons:
		a.pageIcons()
	case PageDialogs:
		a.pageDialogs()
	case PageScaling:
		a.pageScaling()
	case PageSwipeText:
		a.pageSwipeText(now)
	case PageSwipeNumeric:
		a.pageSwipeNumeric(now)
	}
}

// body is the page rectangle inside the margins. Each page starts a Flow here.
func (a *App) body() rp9ux.Rect {
	return a.content.Inset(a.C.M.DialogMargin)
}

func (a *App) footerHeight() int16 {
	return a.C.M.ButtonH + 4*a.C.Scale
}

// buttonState paints a button pressed while a finger rests on it. Touch has no
// hover, so this is the only feedback before the release.
func (a *App) buttonState(r rp9ux.Rect, st rp9ux.ButtonState) rp9ux.ButtonState {
	if a.Ptr.DownIn(r) {
		return rp9ux.ButtonPressed
	}
	return st
}

// drawFooter draws previous / theme / next. The rects come from the metrics
// so the buttons scale with the panel.
func (a *App) drawFooter() {
	c := a.C
	m := c.M
	u := c.Scale
	y := c.H - a.footerHeight()
	c.Rule(0, y, c.W)

	prev := rp9ux.R(m.DialogMargin, y+2*u, c.ButtonWidth("Prev"), m.ButtonH)
	nextW := c.ButtonWidth("Next")
	next := rp9ux.R(c.W-m.DialogMargin-nextW, y+2*u, nextW, m.ButtonH)
	themeW := c.ButtonWidth("Light")
	theme := rp9ux.R((c.W-themeW)/2, y+2*u, themeW, m.ButtonH)
	c.Hit(prev)
	c.Hit(next)
	c.Hit(theme)

	// Tapped consumes the tap: the same release cannot press two buttons,
	// and a redrawn frame cannot fire it twice.
	if a.Ptr.Tapped(prev) {
		a.Page = (a.Page + NumPages - 1) % NumPages
		c.DamageFull()
	}
	if a.Ptr.Tapped(next) {
		a.Page = (a.Page + 1) % NumPages
		c.DamageFull()
	}
	if a.Ptr.Tapped(theme) {
		a.ThemeIdx = (a.ThemeIdx + 1) % 3
		c.DamageFull()
	}

	if !c.Clipped(prev) {
		c.Button(prev, "Prev", a.buttonState(prev, rp9ux.ButtonNormal))
	}
	if !c.Clipped(next) {
		c.Button(next, "Next", a.buttonState(next, rp9ux.ButtonNormal))
	}
	if !c.Clipped(theme) {
		c.Button(theme, ThemeName(a.ThemeIdx), a.buttonState(theme, rp9ux.ButtonNormal))
	}
}

// pageButtons shows the four push button states, the level bars and the
// palette. It is also the index screenshot.
func (a *App) pageButtons() {
	c := a.C
	m := c.M
	u := c.Scale
	l := c.Flow(a.body(), &a.Ptr)

	//doc:begin buttons
	// Caption is small grey text; it names the section that follows.
	l.Caption("Button states")

	// Row starts a horizontal strip at the cursor. The argument is a height
	// hint; Controls are as tall as Metrics.ButtonH, so pass that.
	l.Row(m.ButtonH)
	l.ButtonState("Cancel", rp9ux.ButtonNormal)   // paper face, ink outline
	l.ButtonState("OK", rp9ux.ButtonDefault)      // a second ring outside it
	l.ButtonState("Open", rp9ux.ButtonPressed)    // navy face, paper label
	l.ButtonState("Revert", rp9ux.ButtonDisabled) // grey3 outline and label
	l.End()                                       // return to the column
	//doc:end buttons

	//doc:begin gauges
	// Bar is a framed track filled to a fraction. The colour is a palette
	// slot (or a theme role) picked by the app, not by the widget.
	l.Caption("Level bars")
	l.Row(8 * u)
	l.Bar(120*u, 0.72, c.Role(rp9ux.RoleFocus))
	l.Bar(90*u, 0.35, rp9ux.Butter)
	l.Bar(40*u, 0.9, rp9ux.Red)
	l.End()
	//doc:end gauges

	// The touch readout is drawn by hand: DrawInt formats without building a
	// string, so the frame stays allocation free.
	l.Space(4 * u)
	r := l.Reserve(0, c.Body.Height)
	tx := c.DrawText(c.Body, r.X, r.Y, "touch ", c.Role(rp9ux.RoleMuted))
	if a.Ptr.Down() {
		tx = c.DrawInt(c.Body, tx, r.Y, int(a.Ptr.X), c.Role(rp9ux.RoleMuted))
		tx = c.DrawText(c.Body, tx, r.Y, ",", c.Role(rp9ux.RoleMuted))
		c.DrawInt(c.Body, tx, r.Y, int(a.Ptr.Y), c.Role(rp9ux.RoleMuted))
	} else {
		c.DrawText(c.Body, tx, r.Y, "idle", c.Role(rp9ux.RoleMuted))
	}

	// A swatch row makes the 16 colour table visible; the theme swaps it.
	l.Space(2 * u)
	l.Caption("Palette")
	sw := 9 * u
	pr := l.Reserve(16*(sw+u), 7*u)
	for i := int16(0); i < 16; i++ {
		sx := pr.X + i*(sw+u)
		c.FillRect(sx, pr.Y, sw, pr.H, rp9ux.Color(i))
		c.FrameRect(sx, pr.Y, sw, pr.H, c.Role(rp9ux.RoleLine))
	}
}

// pageChoices shows check boxes and radio buttons in every state.
func (a *App) pageChoices() {
	c := a.C
	m := c.M
	l := c.Flow(a.body(), &a.Ptr)

	//doc:begin choices
	// A check box reports its own tap. Check boxes are independent, so only
	// the tapped one changes and only it needs a repaint.
	l.Caption("Check boxes")
	l.Row(m.CheckSize)
	if l.Checkbox("Off", a.CheckOff, false) {
		a.CheckOff = !a.CheckOff
	}
	if l.Checkbox("On", a.CheckOn, false) {
		a.CheckOn = !a.CheckOn
	}
	l.Checkbox("Disabled", true, true)
	l.End()

	// Radios are one group: choosing one clears the previously selected
	// button, so a tap must repaint the whole group, not just the new dot.
	l.Caption("Radio buttons")
	radioTop := l.CursorY()
	changed := false
	l.Row(m.RadioSize)
	if l.Radio("Off", a.Radio == 0, false) {
		a.Radio = 0
		changed = true
	}
	if l.Radio("On", a.Radio == 1, false) {
		a.Radio = 1
		changed = true
	}
	l.Radio("Disabled", false, true)
	l.End()
	if changed {
		c.Damage(rp9ux.R(m.DialogMargin, radioTop,
			c.W-2*m.DialogMargin, l.CursorY()-radioTop))
	}
	//doc:end choices

	// A caption, a label and a rule show the three text weights.
	l.Space(2 * c.Scale)
	l.Caption("A caption, a label and a rule")
	l.Label("Labels are body text; captions are small and grey.")
	l.Rule()
}

// pageFields shows the three text field states. The keyboard is on its own
// page so each stays readable on a 320x240 panel.
func (a *App) pageFields() {
	c := a.C
	l := c.Flow(a.body(), &a.Ptr)

	//doc:begin fields
	// FieldOpts carries the state a field cannot own: focus, the selection
	// (in runes), the caret index, and secret input. Pass Sel0 -1 for no
	// selection and Caret -1 for a hidden caret.
	l.Caption("Plain")
	l.Field("glenda", rp9ux.FieldOpts{Sel0: -1, Caret: -1})

	// Focus adds a teal ring; the selection is butter under the text.
	l.Caption("Focused, with a selection")
	l.Field("9front rules", rp9ux.FieldOpts{Focused: true, Sel0: 7, Sel1: 12, Caret: 12})

	// Secret fields draw a bullet per rune and never the text itself.
	l.Caption("Secret")
	l.Field("hunter22", rp9ux.FieldOpts{Secret: true, Sel0: -1, Caret: -1})
	//doc:end fields
}

// pageKeyboard is the only text input on a touch device: a field on top and
// the on-screen keyboard below it.
func (a *App) pageKeyboard(now uint32) {
	c := a.C
	l := c.Flow(a.body(), &a.Ptr)

	//doc:begin keyboard
	// The field shows the buffer; the caret blinks, so it is hidden on odd
	// half seconds.
	l.Caption("Type here")
	l.Field(a.Text.Text, rp9ux.FieldOpts{Focused: true, Sel0: -1, Caret: a.caret(now)})
	field := l.Last()

	// Keyboard returns at most one event per frame. TextEdit applies it to
	// the buffer and the caret; the app never builds strings for the keys
	// themselves. The key repaints itself and the field repaints its text.
	key := l.Keyboard(&a.KB)
	if key.Kind != rp9ux.KeyNone {
		a.Text.Apply(key)
		c.Damage(field)
	}
	//doc:end keyboard
}

// caret hides the caret on odd half seconds to blink it.
func (a *App) caret(now uint32) int {
	if (now/500)%2 == 1 {
		return -1
	}
	return a.Text.Caret
}

// pageScroll shows horizontal and vertical scroll bars in every state,
// followed by the three gauge colours.
func (a *App) pageScroll() {
	c := a.C
	m := c.M
	u := c.Scale
	l := c.Flow(a.body(), &a.Ptr)

	//doc:begin scroll
	// pos is the thumb position 0..1, or negative when there is nothing to
	// scroll. The call works the bar and returns the position the finger
	// chose: arrows step by 1/8, a track tap pages by 1/4, a drag follows.
	bw := a.content.W - 2*m.DialogMargin - m.ScrollW - m.ControlGap
	l.Caption("Scroll bars")
	a.ScrollA, _ = l.ScrollBarH(bw, a.ScrollA, true)
	a.ScrollB, _ = l.ScrollBarH(bw, -1, true)
	a.ScrollC, _ = l.ScrollBarH(bw, a.ScrollC, false)
	//doc:end scroll

	//doc:begin scrollv
	// The same interaction, placed by hand at the right edge.
	vh := a.content.H - 2*m.DialogMargin - 3*(m.ScrollW+m.ControlGap)
	vr := rp9ux.R(c.W-m.DialogMargin-m.ScrollW, a.content.Y+m.DialogMargin, m.ScrollW, vh)
	c.Hit(vr)
	if !c.Clipped(vr) {
		if np := c.ScrollBarTouch(vr, true, a.ScrollV, true, &a.Ptr); np != a.ScrollV {
			a.ScrollV = np
			c.Damage(vr)
		}
	}
	//doc:end scrollv

	// Gauges: a fixed label column keeps the bars aligned.
	l.Caption("Gauges")
	l.Row(8 * u)
	l.Col(40 * u)
	l.Label("focus")
	l.End()
	l.Bar(150*u, 0.66, c.Role(rp9ux.RoleFocus))
	l.End()

	l.Row(8 * u)
	l.Col(40 * u)
	l.Label("warn")
	l.End()
	l.Bar(150*u, 0.42, rp9ux.Butter)
	l.End()

	l.Row(8 * u)
	l.Col(40 * u)
	l.Label("stop")
	l.End()
	l.Bar(150*u, 0.88, rp9ux.Red)
	l.End()
}

// listRows is the list's plain data. The widget never stores it.
var listRows = [...]rp9ux.ListRow{
	{Text: "boot.py", Detail: "1 K"},
	{Text: "config.ndb", Detail: "2 K"},
	{Text: "glenda.icon", Detail: "4 K"},
	{Text: "readme.txt", Detail: "1 K"},
	{Text: "notes.txt", Detail: "3 K"},
	{Text: "startux", Detail: "1 K"},
}

// pageLists shows a list with a header, a selected row and a tap target.
func (a *App) pageLists() {
	c := a.C
	m := c.M
	l := c.Flow(a.body(), &a.Ptr)

	//doc:begin lists
	// Lists take rectangles rather than flowing: a virtual list may be
	// taller than the screen. ListHeader is the small grey title row.
	l.Caption("Lists")
	head := l.Reserve(0, 18*c.Scale)
	c.Hit(head)
	if !c.Clipped(head) {
		c.ListHeader(head, "Name", "Size")
	}

	// ListView draws the visible rows, the selection in navy, and returns
	// the row count. ListRowAt maps a touch point back to a row index.
	rows := l.Reserve(0, 6*m.ListRowH)
	c.Hit(rows)
	if !c.Clipped(rows) {
		c.ListView(rows, listRows[:], a.ListSel, a.ListFirst, true)
	}
	if row := c.ListRowAt(rows, a.ListFirst, a.Ptr.X, a.Ptr.Y); row >= 0 {
		if a.Ptr.Tapped(rows) {
			a.ListSel = row
			c.Damage(rows)
		}
	}
	//doc:end lists
}

// pageIcons shows every shipped icon and chrome glyph with its name.
func (a *App) pageIcons() {
	c := a.C
	u := c.Scale
	l := c.Flow(a.body(), &a.Ptr)

	//doc:begin icons
	// Icons are 16x16 grids of palette letters in flash. DrawSprite reads
	// the art while drawing and scales it with the canvas (2x on a large
	// panel), so nothing is decoded into RAM.
	l.Caption("Icons")
	row := l.Reserve(0, 16*u+10*u)
	icons := [...]struct {
		icon *rp9ux.Sprite
		name string
	}{
		{rp9ux.IconMark, "mark"},
		{rp9ux.IconAlertNote, "note"},
		{rp9ux.IconAlertCaution, "caution"},
		{rp9ux.IconAlertStop, "stop"},
	}
	for i := range icons {
		x := row.X + int16(i)*74*u
		c.DrawSprite(icons[i].icon, x, row.Y)
		c.DrawText(c.Small, x, row.Y+19*u, icons[i].name, c.Role(rp9ux.RoleSecondary))
	}
	//doc:end icons

	//doc:begin glyphs
	// Chrome glyphs are K/W grids. DrawSpriteMap maps K to the foreground
	// and W to the background, so the same art works on any theme.
	l.Caption("Chrome glyphs")
	glyphs := [...]struct {
		g    *rp9ux.Sprite
		name string
	}{
		{rp9ux.GlyphCheck, "check"},
		{rp9ux.GlyphMixed, "mixed"},
		{rp9ux.GlyphMod, "mod"},
		{rp9ux.GlyphSubmenu, "submenu"},
		{rp9ux.GlyphPopup, "popup"},
		{rp9ux.GlyphArrowUp, "arrow-up"},
		{rp9ux.GlyphArrowRight, "arrow-right"},
		{rp9ux.GlyphArrowDown, "arrow-down"},
		{rp9ux.GlyphArrowLeft, "arrow-left"},
		{rp9ux.GlyphRadio, "radio"},
		{rp9ux.GlyphThumbGrip, "grip"},
	}
	for i := range glyphs {
		col := int16(i % 2)
		lin := int16(i / 2)
		x := l.CursorX() + col*160*u
		y := l.CursorY() + lin*13*u
		name := glyphs[i].name
		c.DrawText(c.Small, x, y, name, c.Role(rp9ux.RoleSecondary))
		c.DrawSpriteMap(glyphs[i].g, x+72*u, y-2*u, c.Role(rp9ux.RoleText), rp9ux.NoColor)
	}
	l.Space(2 * u)
	l.Space(6 * 13 * u)
	//doc:end glyphs
}

// pageDialogs offers the two modal shapes.
func (a *App) pageDialogs() {
	c := a.C
	u := c.Scale
	l := c.Flow(a.body(), &a.Ptr)

	//doc:begin dialogs
	// Modals are app state like anything else: a tap sets a flag, the next
	// frame draws only the modal, and the page underneath stops hit-testing.
	l.Caption("Modals")
	l.Paragraph("A message box for a question; a fullscreen modal for a step.")
	l.Space(2 * u)

	if l.ButtonState("Message box", rp9ux.ButtonDefault) {
		a.Centered = true
		c.DamageFull()
	}
	if l.Button("Fullscreen modal") {
		a.Fullscreen = true
		c.DamageFull()
	}
	//doc:end dialogs
}

// drawMessage is the centred message box.
func (a *App) drawMessage() {
	c := a.C
	m := c.M
	u := c.Scale

	//doc:begin message
	// CenteredDialog insets a box, paints the frame and the 2 px teal band,
	// and returns the content rectangle inside them. The app places the
	// icon, text and buttons.
	dc := c.CenteredDialog(270*c.Scale, 84*c.Scale)
	c.DrawSprite(rp9ux.IconAlertCaution, dc.X+2*m.DialogMargin, dc.Y+m.DialogMargin)
	tx := dc.X + m.DialogTextX + m.DialogMargin
	c.DrawText(c.Sys, tx, dc.Y+m.DialogMargin, "Apply settings?", c.Role(rp9ux.RoleText))
	c.DrawText(c.Small, tx, dc.Y+m.DialogMargin+c.Sys.Height+6*u, "The board restarts.", c.Role(rp9ux.RoleSecondary))

	bw := c.ButtonWidth("OK")
	a.modalOK = rp9ux.R(dc.Right()-m.DialogMargin-bw, dc.Bottom()-m.DialogMargin-m.ButtonH, bw, m.ButtonH)
	c.Hit(a.modalOK)
	c.Button(a.modalOK, "OK", rp9ux.ButtonDefault)
	if a.Ptr.Tapped(a.modalOK) {
		a.Centered = false
		c.DamageFull()
	}
	//doc:end message
}

// drawFullscreen is the fullscreen modal used for a wizard step.
func (a *App) drawFullscreen() {
	c := a.C
	m := c.M
	u := c.Scale

	//doc:begin fullscreen
	// Modal fills the screen with the same frame: the content rectangle is
	// the whole usable area, and the page behind is not drawn at all.
	dc := c.Modal()
	c.DrawSprite(rp9ux.IconAlertNote, dc.X+2*m.DialogMargin, dc.Y+m.DialogMargin)
	tx := dc.X + m.DialogTextX + m.DialogMargin
	ty := dc.Y + m.DialogMargin
	c.DrawText(c.Sys, tx, ty, "About rp9ux", c.Role(rp9ux.RoleText))

	lines := []string{
		"One app, fullscreen, modals on top.",
		"16 colours, one 5x7 face.",
		"No desktop, windows or file manager.",
		"9/UX by Jeff Lindsay; rp9ux by akhenakh.",
	}
	ly := ty + c.Sys.Height + 6*u
	for _, s := range lines {
		c.DrawText(c.Small, tx, ly, s, c.Role(rp9ux.RoleSecondary))
		ly += c.Small.LineHeight
	}

	bw := c.ButtonWidth("OK")
	a.modalOK = rp9ux.R(dc.Right()-m.DialogMargin-bw, dc.Bottom()-m.DialogMargin-m.ButtonH, bw, m.ButtonH)
	c.Hit(a.modalOK)
	c.Button(a.modalOK, "OK", rp9ux.ButtonDefault)
	if a.Ptr.Tapped(a.modalOK) {
		a.Fullscreen = false
		c.DamageFull()
	}
	//doc:end fullscreen
}

// Touch feeds one touch sample.
func (a *App) Touch(x, y int16, down bool) { a.Ptr.Update(x, y, down) }

// pageScaling is a density check: the same card rendered at 1x, 1x bold and
// 2x by the docs generator, so a panel can be judged before a product build.
func (a *App) pageScaling() {
	c := a.C
	m := c.M
	l := c.Flow(a.body(), &a.Ptr)

	//doc:begin scaling
	// If this text is hard to read on the panel, initialize the canvas with
	// Options{Bold: true} or a larger Scale. Bold thickens body text and
	// widens its advance by one pixel, with no extra font table; Scale grows
	// metrics and fonts together, for a physically larger panel.
	l.Caption("Density check")
	l.Paragraph("If this text is hard to read, initialize the canvas with Options{Bold: true} or a larger Scale. Bold thickens the text without shrinking the layout.")
	l.Field("glenda", rp9ux.FieldOpts{Sel0: -1, Caret: -1})
	l.Row(m.CheckSize)
	if l.Checkbox("Remember", a.Remember, false) {
		a.Remember = !a.Remember
	}
	l.End()
	l.Row(m.ButtonH)
	l.ButtonState("Cancel", rp9ux.ButtonNormal)
	l.ButtonState("OK", rp9ux.ButtonDefault)
	l.End()
	//doc:end scaling
}

// pageSwipeText shows the big-key text keyboard: nine letter keys and a
// function row, with a lower-case tap and upper-case one-shot shift.
func (a *App) pageSwipeText(now uint32) {
	c := a.C
	l := c.Flow(a.body(), &a.Ptr)

	//doc:begin swipe-text
	// SwipeKeyboard trades a dense QWERTY for nine large keys. A tap enters
	// the centre glyph; hold a key and release towards the right, down or
	// left edge for the small glyph drawn there. Up on the first key flips
	// between letters and digits; shift is one-shot.
	l.Field(a.SwipeText.Text, rp9ux.FieldOpts{Focused: true, Sel0: -1, Caret: -1})
	field := l.Last()
	key := l.SwipeKeyboard(&a.SwipeKB, now)
	if key.Kind != rp9ux.KeyNone {
		a.SwipeText.Apply(key)
		c.Damage(field) // the field changed after it was drawn
	}
	//doc:end swipe-text
}

// pageSwipeNumeric shows the same interaction with digits and symbols, plus
// 0 and a decimal point in the function row.
func (a *App) pageSwipeNumeric(now uint32) {
	c := a.C
	l := c.Flow(a.body(), &a.Ptr)

	//doc:begin swipe-numeric
	// SwipeNumeric keeps the nine big keys but fills them with digits and
	// the symbols used in numbers, addresses and expressions. The app owns
	// the text; the keyboard only reports KeyEvent values.
	l.Field(a.SwipeNum.Text, rp9ux.FieldOpts{Focused: true, Sel0: -1, Caret: -1})
	field := l.Last()
	key := l.SwipeKeyboard(&a.SwipeKB, now)
	if key.Kind != rp9ux.KeyNone {
		a.SwipeNum.Apply(key)
		c.Damage(field)
	}
	//doc:end swipe-numeric
}
