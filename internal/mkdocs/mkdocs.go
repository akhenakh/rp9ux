// Package mkdocs generates the rp9ux manual: it renders the tutorial app's
// pages to PNG and writes the Markdown pages beside them, pulling each code
// sample from markers in the tutorial source.
//
// The generated doc is a pure function of the code: `Check` regenerates into a
// temporary directory and reports files that differ, so a test fails when a
// widget changes without the manual being refreshed.
package mkdocs

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/doc"
	"go/parser"
	"go/printer"
	"go/token"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"

	"github.com/akhenakh/rp9ux"
	"github.com/akhenakh/rp9ux/custom"
	"github.com/akhenakh/rp9ux/tutorial"
	"github.com/akhenakh/rp9ux/weather"
	"github.com/akhenakh/rp9ux/wifiui"
)

// Zoom scales every screenshot for the manual.
const Zoom = 2

var sourceRoot string

func init() {
	_, file, _, _ := runtime.Caller(0)
	sourceRoot = filepath.Clean(filepath.Join(filepath.Dir(file), "..", ".."))
}

type shot struct {
	name  string
	page  tutorial.Page
	theme int
	w, h  int16
	opts  rp9ux.Options
	setup func(*tutorial.App)
}

var shots = []shot{
	{name: "buttons", page: tutorial.PageButtons},
	{name: "choices", page: tutorial.PageChoices},
	{name: "fields", page: tutorial.PageFields},
	{name: "keyboard", page: tutorial.PageKeyboard},
	{name: "keyboard-symbols", page: tutorial.PageKeyboard, setup: func(a *tutorial.App) {
		a.KB.Sym = true
	}},
	{name: "keyboard-numeric", page: tutorial.PageKeyboard, setup: func(a *tutorial.App) {
		a.KB.Mode = rp9ux.KeyboardNumeric
		a.Text = rp9ux.TextEdit{Text: "1234", Caret: 4}
	}},
	{name: "scroll", page: tutorial.PageScroll},
	{name: "lists", page: tutorial.PageLists, setup: func(a *tutorial.App) {
		a.ListSel = 2
	}},
	{name: "icons", page: tutorial.PageIcons},
	{name: "message", page: tutorial.PageDialogs, setup: func(a *tutorial.App) {
		a.Centered = true
	}},
	{name: "modal", page: tutorial.PageDialogs, setup: func(a *tutorial.App) {
		a.Fullscreen = true
	}},
	{name: "light", page: tutorial.PageButtons},
	{name: "dark", page: tutorial.PageButtons, theme: 1},
	{name: "mono", page: tutorial.PageButtons, theme: 2},
	{name: "swipe", page: tutorial.PageSwipeText},
	{name: "swipe-numeric", page: tutorial.PageSwipeNumeric},
	{name: "scale1", page: tutorial.PageScaling},
	{name: "scale-bold", page: tutorial.PageScaling, opts: rp9ux.Options{Bold: true}},
	{name: "scale2", page: tutorial.PageScaling, w: 800, h: 480},
}

// Generate writes the manual and its screenshots into dir.
func Generate(dir string) error {
	if err := validateMarkers(); err != nil {
		return err
	}
	imgDir := filepath.Join(dir, "img")
	if err := os.MkdirAll(imgDir, 0o755); err != nil {
		return err
	}
	for _, s := range shots {
		if err := render(filepath.Join(imgDir, s.name+".png"), s); err != nil {
			return fmt.Errorf("render %s: %w", s.name, err)
		}
	}
	for _, s := range wifiShots {
		if err := renderWifi(filepath.Join(imgDir, s.name+".png"), s.setup); err != nil {
			return fmt.Errorf("render %s: %w", s.name, err)
		}
	}
	if err := renderCustom(filepath.Join(imgDir, "custom.png")); err != nil {
		return fmt.Errorf("render custom: %w", err)
	}
	for _, s := range []struct {
		name string
		busy bool
	}{
		{"weather", false},
		{"weather-busy", true},
	} {
		if err := renderWeather(filepath.Join(imgDir, s.name+".png"), s.busy); err != nil {
			return fmt.Errorf("render %s: %w", s.name, err)
		}
	}

	pages := []struct {
		name string
		body string
	}{
		{"index.md", indexPage()},
		{"widgets.md", widgetsPage()},
		{"swipe.md", swipePage()},
		{"custom.md", customPage()},
		{"weather.md", weatherPage()},
		{"keyboard.md", keyboardPage()},
		{"dialogs.md", dialogsPage()},
		{"icons.md", iconsPage()},
		{"themes.md", themesPage()},
		{"wifi.md", wifiPage()},
	}
	for _, p := range pages {
		if err := writeFile(filepath.Join(dir, p.name), []byte(p.body)); err != nil {
			return err
		}
	}

	api, err := apiPage()
	if err != nil {
		return err
	}
	return writeFile(filepath.Join(dir, "api.md"), []byte(api))
}

// Check regenerates the manual and returns the files that differ from dir.
func Check(dir string) ([]string, error) {
	tmp, err := os.MkdirTemp("", "rp9ux-docs")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tmp)
	if err := Generate(tmp); err != nil {
		return nil, err
	}

	var stale []string
	err = filepath.Walk(tmp, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(tmp, path)
		want, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		got, err := os.ReadFile(filepath.Join(dir, rel))
		if err != nil || !bytes.Equal(got, want) {
			stale = append(stale, rel)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Strings(stale)
	return stale, nil
}

func render(path string, s shot) error {
	w, h := s.w, s.h
	if w == 0 {
		w, h = 320, 240
	}
	c := rp9ux.NewWith(w, h, s.opts)
	a := tutorial.New(c)
	a.Page = s.page
	a.ThemeIdx = s.theme
	if s.setup != nil {
		s.setup(a)
	}
	a.Frame(1000)
	return encodePNG(c, path)
}

var wifiShots = []struct {
	name  string
	setup func(*wifiui.App)
}{
	{"wifi-networks", nil},
	{"wifi-password", func(a *wifiui.App) {
		a.Step = wifiui.StepPassword
	}},
	{"wifi-connected", func(a *wifiui.App) {
		a.Step = wifiui.StepConnected
		a.IP = "10.0.2.15"
	}},
}

func renderWifi(path string, setup func(*wifiui.App)) error {
	c := rp9ux.New(320, 240)
	a := wifiui.New(c)
	a.SetPassword("password")
	if setup != nil {
		setup(a)
	}
	a.Frame(1000)
	return encodePNG(c, path)
}

func renderCustom(path string) error {
	c := rp9ux.New(320, 240)
	a := custom.New(c)
	a.Frame(1000)
	return encodePNG(c, path)
}

func renderWeather(path string, busy bool) error {
	c := rp9ux.NewWith(320, 240, rp9ux.Options{Bold: true})
	svc := weather.NewService()
	a := weather.New(c, svc)
	if busy {
		svc.Refresh()
	}
	a.Frame(0)
	return encodePNG(c, path)
}

func encodePNG(c *rp9ux.Canvas, path string) error {
	img := image.NewRGBA(image.Rect(0, 0, int(c.W)*Zoom, int(c.H)*Zoom))
	for y := int16(0); y < c.H; y++ {
		for x := int16(0); x < c.W; x++ {
			v := c.Theme().Pal[c.At(x, y)]
			px := color.RGBA{R: uint8(v >> 16), G: uint8(v >> 8), B: uint8(v), A: 0xFF}
			for dy := 0; dy < Zoom; dy++ {
				for dx := 0; dx < Zoom; dx++ {
					img.SetRGBA(int(x)*Zoom+dx, int(y)*Zoom+dy, px)
				}
			}
		}
	}

	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return err
	}
	return writeFile(path, buf.Bytes())
}

func writeFile(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

// snippet returns the code between //doc:begin name and //doc:end name in the
// tutorial source, dedented.
func snippet(name string) (string, error) {
	return snippetIn(filepath.Join("tutorial", "tutorial.go"), name)
}

// snippetIn reads a marker pair from a file relative to the module root.
func snippetIn(file, name string) (string, error) {
	path := filepath.Join(sourceRoot, file)
	src, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	begin := "//doc:begin " + name
	end := "//doc:end " + name
	lines := strings.Split(string(src), "\n")
	start := -1
	for i, ln := range lines {
		t := strings.TrimSpace(ln)
		if t == begin {
			start = i + 1
			continue
		}
		if t == end && start >= 0 {
			return dedent(lines[start:i]), nil
		}
	}
	return "", fmt.Errorf("marker %q not found in %s", name, path)
}

func dedent(lines []string) string {
	indent := -1
	for _, ln := range lines {
		if strings.TrimSpace(ln) == "" {
			continue
		}
		n := len(ln) - len(strings.TrimLeft(ln, "\t"))
		if indent < 0 || n < indent {
			indent = n
		}
	}
	if indent < 0 {
		indent = 0
	}
	out := make([]string, len(lines))
	for i, ln := range lines {
		if len(ln) >= indent {
			out[i] = ln[indent:]
		} else {
			out[i] = strings.TrimLeft(ln, "\t")
		}
	}
	return strings.TrimRight(strings.Join(out, "\n"), " \t\n")
}

func code(name string) string {
	s, err := snippet(name)
	if err != nil {
		return "// missing snippet: " + err.Error()
	}
	return s
}

func codeIn(file, name string) string {
	s, err := snippetIn(file, name)
	if err != nil {
		return "// missing snippet: " + err.Error()
	}
	return s
}

// markers lists every snippet the manual embeds. Generate fails if one goes
// missing, so a refactor cannot silently drop a code sample.
func validateMarkers() error {
	specs := []struct{ file, name string }{
		{"tutorial/tutorial.go", "theme"},
		{"tutorial/tutorial.go", "frame"},
		{"tutorial/tutorial.go", "buttons"},
		{"tutorial/tutorial.go", "gauges"},
		{"tutorial/tutorial.go", "choices"},
		{"tutorial/tutorial.go", "fields"},
		{"tutorial/tutorial.go", "keyboard"},
		{"tutorial/tutorial.go", "scroll"},
		{"tutorial/tutorial.go", "scrollv"},
		{"tutorial/tutorial.go", "lists"},
		{"tutorial/tutorial.go", "icons"},
		{"tutorial/tutorial.go", "glyphs"},
		{"tutorial/tutorial.go", "dialogs"},
		{"tutorial/tutorial.go", "message"},
		{"tutorial/tutorial.go", "fullscreen"},
		{"tutorial/tutorial.go", "scaling"},
		{"tutorial/tutorial.go", "swipe-text"},
		{"tutorial/tutorial.go", "swipe-numeric"},
		{"custom/custom.go", "custom-layout"},
		{"custom/custom.go", "custom-dial"},
		{"weather/weather.go", "weather-frame"},
		{"weather/service.go", "weather-worker"},
		{filepath.Join("examples", "weather", "main.go"), "weather-firmware"},
		{filepath.Join("examples", "tutorial", "main.go"), "repaint"},
		{"wifiui/wifiui.go", "wifi-list"},
		{"wifiui/wifiui.go", "wifi-field"},
		{"wifiui/wifiui.go", "wifi-request"},
		{filepath.Join("examples", "wifisetup", "main.go"), "wifi-firmware"},
	}
	for _, s := range specs {
		if _, err := snippetIn(s.file, s.name); err != nil {
			return err
		}
	}
	return nil
}

const header = "<!-- Code generated by cmd/mkdocs; DO NOT EDIT. Run `task docs`. -->\n\n"

func indexPage() string {
	var b strings.Builder
	b.WriteString(header)
	b.WriteString(`# rp9ux manual

> **Status: WIP and exploratory.** This is not yet a supported library and may
> not be maintained as one. It was used as a fast iteration test to prove the
> usefulness of [rp2350sim](https://github.com/akhenakh/rp2350sim).

The 9/UX control language for a single fullscreen app on a touch panel, from a
2" 320x240 display to a 7" 800x480 one.

![The tutorial app](img/buttons.png)

Every screenshot in this manual is the tutorial app's own output, rendered at
2x. The [tutorial page](widgets.md) pairs each one with the code that draws it,
pulled from the same source by ` + "`cmd/mkdocs`" + `, so the manual cannot drift
from the library.

## Pages

- [Widgets](widgets.md) — buttons, choices, fields, gauges, scroll bars, lists
- [Swipe keyboard](swipe.md) — big keys, taps and directional releases
- [Weather dashboard](weather.md) — background work while the UI stays live
- [Custom widget](custom.md) — drawing an interactive control by hand
- [Keyboard and text](keyboard.md) — the on-screen keyboard and ` + "`TextEdit`" + `
- [Dialogs](dialogs.md) — message boxes and fullscreen modals
- [Icons and glyphs](icons.md) — the shipped art
- [Themes](themes.md) — light, dark and 1-bit
- [Example: Wi-Fi setup](wifi.md) — a complete app flow
- [API reference](api.md) — generated from the package

## Wiring a frame

` + "```go" + `
var (
	fb   [320 * 240 / 2]byte                  // 4 bits per pixel
	band [320 * rp9ux.BandRows * 2]byte       // RGB565 flush band
	c    rp9ux.Canvas
)

func main() {
	c.Init(320, 240, fb[:], band[:])          // no heap

	c.Screen()
	body := c.Header("Settings", "3.9 V")
	l := c.Flow(body.Inset(c.M.DialogMargin), &app.Ptr)

	if l.Button("Apply") {
		app.apply()
	}
	c.Flush(&display)                         // only the dirty rectangle
}
` + "```" + `

A frame is redrawn when a touch edge arrives. Widgets hit-test themselves
while drawing; a tap fires on release and ` + "`Pointer.Tapped`" + ` consumes it.

A widget applies its tap *after* it drew itself, so the firmware draws one more
frame when ` + "`Ptr.TapConsumed()`" + ` is true; that second frame shows the new
check box, key or page. Both example firmwares do this in their loop.

### The frame

` + "```go\n" + code("frame") + "\n```\n\n" + `## Memory

| panel | framebuffer | flush band | UI total |
|---|---|---|---|
| 320x240, 1x | 38.4 KB | 1.3 KB | ~41 KB |
| 800x480, 2x | 192 KB | 3.2 KB | ~196 KB |

The framebuffer and band are caller-owned; fonts, glyphs and icons live in
flash. A redraw allocates nothing.

## Scaling and density

Initialization takes ` + "`rp9ux.Options`" + `: ` + "`Scale`" + ` multiplies the metrics and the fonts
together (touch zones and text grow, the logical screen shrinks), and ` + "`Bold`" + `
thickens the body, small and mono faces at the same size. Both are free at run
time: the glyph table is shared, and bold only changes the advance and the
emboldening flag.

The tutorial's last page is a density card, rendered here three ways.

` + "```go" + `
var c rp9ux.Canvas
c.InitWith(320, 240, fb[:], band[:], rp9ux.Options{})

// The same panel with the text emboldened at no layout cost:
c.InitWith(320, 240, fb[:], band[:], rp9ux.Options{Bold: true})

// A physically larger panel: let the size pick scale 2.
big := rp9ux.NewWith(800, 480, rp9ux.Options{})
` + "```" + `

**Scale 1, regular** — a 2" 320x240 panel:

![Scale 1](img/scale1.png)

**Scale 1, bold** — same layout, heavier text and one more pixel of advance:

![Scale 1, bold](img/scale-bold.png)

**Scale 2** — an 800x480 panel; metrics and fonts double together:

![Scale 2](img/scale2.png)

A small, dense panel is usually better served by ` + "`Bold`" + ` at scale 1 than by
scale 2, which halves the logical screen; a physically larger panel wants
scale 2. Scale may be set explicitly from 1 to 4.

The card itself:

` + "```go" + `
` + code("scaling") + `
` + "```" + `
`)
	return b.String()
}

func section(b *strings.Builder, title, blurb, img, codeName string) {
	b.WriteString("## " + title + "\n\n")
	if blurb != "" {
		b.WriteString(blurb + "\n\n")
	}
	if img != "" {
		b.WriteString("![" + title + "](img/" + img + ")\n\n")
	}
	if codeName != "" {
		b.WriteString("```go\n" + code(codeName) + "\n```\n\n")
	}
}

func widgetsPage() string {
	var b strings.Builder
	b.WriteString(header)
	b.WriteString("# Widgets\n\nEvery widget is a method on `Flow`; it places itself at the cursor,\ndraws, and returns what happened. The screenshots are this tutorial's pages.\n\n")

	section(&b, "Buttons", "Normal, default, pressed and disabled. A finger resting on a button\npaints it pressed (the `Flow` does that with `Pointer.DownIn`).", "buttons.png", "buttons")
	b.WriteString("Level bars sit in the same flow:\n\n```go\n" + code("gauges") + "\n```\n\n")
	section(&b, "Check boxes and radio buttons", "The label is part of the hit target. A disabled control greys its box and label.", "choices.png", "choices")
	section(&b, "Text fields", "Plain, focused (teal ring) with a butter selection, and secret (drawn as\nbullets without building a string).", "fields.png", "fields")
	section(&b, "Scroll bars", "A thumb when there is something to scroll, grey arrows when there is not,\nand a blank bar in an inactive view.", "scroll.png", "scroll")
	section(&b, "", "", "", "scrollv")
	section(&b, "Lists", "`ListHeader` and `ListView` take rectangles; the selection is navy and the\nrow height comes from `Metrics`.", "lists.png", "lists")

	b.WriteString("## Layout\n\n`Flow` places widgets in a column. `Row`/`Col` start a sub-flow and `End`\nreturns to the parent, so nesting needs no closures or allocations.\n\n")
	b.WriteString("```go\nl := c.Flow(body, &ptr)\nl.Caption(\"Name\")\nl.Row(m.ButtonH)\nif l.Button(\"Cancel\") { /* tapped */ }\nif l.Button(\"OK\") { /* tapped */ }\nl.End()\nl.Field(text, rp9ux.FieldOpts{Focused: true, Caret: caret})\n```\n\n")

	b.WriteString("## Redraw\n\n`Canvas.Present` paints one interactive frame and flushes it: it clips the\nfirst pass to the widget under the finger from the previous frame's hit map,\ndraws the damaged rectangle once more when a widget changed or consumed a tap,\nand flushes only that region. A page, theme or modal change calls `DamageFull`\nand the second pass covers the screen. The firmware only decides when a frame\nis due; the widget bookkeeping stays inside the library.\n\n")
	b.WriteString("```go\n" + codeIn(filepath.Join("examples", "tutorial", "main.go"), "repaint") + "\n```\n\n")
	b.WriteString("`Hit`, `SetRepaint`, `Damage`, `TakeDamage` and `Flush` stay public for a firmware that needs its own frame pacing. On the 320x240 tutorial in rp2350sim, a button tap used to add about 650 ms of emulator wall time; it now adds about 50 ms, because only the button is drawn and sent. A page change still repaints the screen once.\n\n")
	return b.String()
}

func swipePage() string {
	var b strings.Builder
	b.WriteString(header)
	b.WriteString(`# Swipe keyboard

A QWERTY key on a 2" 320x240 panel is about 30x20 px, or 3.8x2.5 mm; a
fingertip is roughly 10 mm across. ` + "`SwipeKeyboard`" + ` trades many small keys
for nine large ones (about 12.7x5.8 mm), each holding three or four glyphs.

Tap the centre glyph. Hold for ` + "`SwipeHoldDelay`" + ` (200 ms) and the key fills navy
and shows the glyphs on its right, down and left edges; release towards one of
them to enter it. A movement of ` + "`SwipeDeadZone`" + ` px separates a direction from a
tap, and an ordinary short release always picks the centre. Shift is one-shot
and lower case is the default.

The first key doubles as the mode switch: hold it and release upwards. It is
labelled ` + "`123`" + ` in text mode and ` + "`abc`" + ` in numeric mode, so the gesture is
visible without a mode key. The tutorial pins a starting mode per page, but the
gesture still flips it while that page is up.

![Text swipe keyboard](img/swipe.png)

` + "```go\n" + code("swipe-text") + "\n```\n\n")

	b.WriteString("`SwipeInput` is the reusable field + keyboard pair; use `Field` and `SwipeKeyboard` directly when the field needs a blinking caret or its own `FieldOpts`.\n\n")

	b.WriteString(`## Digits and symbols

` + "`SwipeNumeric`" + ` keeps the same nine keys but fills them with 0..9 and the
punctuation used in numbers, addresses and expressions. The function row adds
0 and ` + "`.`" + `; the other keys reach ` + "`- * / @ # % ( ) = < > ? { } [ ] ! : ; ' \" , _ ~`" + `.
Up on the first key returns to letters. The app still owns the text.

![Numeric swipe keyboard](img/swipe-numeric.png)

` + "```go\n" + code("swipe-numeric") + "\n```\n\n")

	b.WriteString("## Layout\n\n" + "`Flow.SwipeKeyboard`" + " places a block of height `SwipeKeyboardHeight`: three rows of big keys and a function row of shift/space/del/ret (or 0/./del/ret). `Canvas.SwipeKeyArea` and `Canvas.SwipeKeyRect` expose the geometry for apps that draw their own chrome.\n\n")
	b.WriteString("Because the fan appears after a delay, the firmware must keep drawing frames while a finger is held; the [repaint loop](widgets.md#redraw) in the tutorial does this. A key damages its own rectangle on press, when the direction changes and on release, so a clipped repaint never leaves a key highlighted.\n")
	return b.String()
}

func weatherPage() string {
	var b strings.Builder
	b.WriteString(header)
	b.WriteString(`# Weather dashboard

This example is the shape of a real network app: an NTP clock and a Quebec
City forecast update in the background while the screen keeps drawing and
accepting taps. The network is fake on purpose, so the demo builds and runs
without Wi-Fi: the service sleeps to imitate a request and then publishes a
snapshot.

![Weather dashboard](img/weather.png)

## The frame never waits

The UI calls ` + "`Snapshot`" + ` once per frame. That is a short mutex copy, not a
request: the clock and weather workers run on their own goroutines and never
touch the canvas. A slow fetch can therefore change the status line but cannot
stall a frame, and the Refresh button and theme switch keep working while it is
in flight.

` + "```go\n" + codeIn("weather/weather.go", "weather-frame") + "\n```\n\n")

	b.WriteString(`## The fake network workers

` + "`Start`" + ` launches three goroutines: the wall clock, the periodic NTP sync and
the weather fetch. The fetch marks the snapshot busy, sleeps for 1.4 seconds,
then publishes new values. Refresh is a non-blocking channel send, so a tap
returns immediately and the worker wakes on its next loop.

` + "```go\n" + codeIn("weather/service.go", "weather-worker") + "\n```\n\n")

	b.WriteString("The busy frame below was rendered with the Refresh action applied: the clock, buttons and tap counter still render, while `weather: updating` marks the request in flight.\n\n")
	b.WriteString("![Weather while updating](img/weather-busy.png)\n\n")

	b.WriteString(`## Starting it from firmware

The firmware paints the first frame, then starts the workers and enters the
touch loop. It sets ` + "`needFrame`" + ` once a second for the clock and calls
` + "`Canvas.Present`" + ` for the clipped repaint and flush.

` + "```go\n" + codeIn(filepath.Join("examples", "weather", "main.go"), "weather-firmware") + "\n```\n\n")

	b.WriteString("The clock and temperature use `FontTitle.Scaled(3)` and `Scaled(4)` instead of the normal widget text, so the two numbers that matter are readable from across a room on the 2\" panel. `task ui:weather` opens the simulated panel; `task flash APP=weather` uploads the firmware to the real Touch-LCD-2.\n")
	return b.String()
}

func customPage() string {
	var b strings.Builder
	b.WriteString(header)
	b.WriteString(`# Custom widgets

A widget is not a special kind of object: it is a rectangle drawn with Canvas
primitives, a hit rectangle registered with ` + "`Hit`" + `, and a value returned to the
app. The ` + "`custom`" + ` package behind ` + "`examples/custom`" + ` draws a rotary dial this
way, with no state inside the widget.

![A hand-drawn dial](img/custom.png)

## Joining a flow

` + "`Flow.Reserve`" + ` places an arbitrary box and advances the cursor. The app paints
inside it, then assigns the value the widget returns.

` + "```go\n" + codeIn("custom/custom.go", "custom-layout") + "\n```\n\n")

	b.WriteString(`## Drawing and hit testing

The dial is arcs and ticks made from ` + "`FillRect`" + ` and ` + "`Line`" + `, a ` + "`RoundRect`" + ` face, and
text drawn with ` + "`DrawInt`" + ` so the frame allocates nothing. It asks the canvas for
theme roles rather than colours, so it follows the light, dark and mono themes.
While a finger is down it picks the closest point on the arc and records only
its own rectangle with ` + "`Damage`" + `.

` + "```go\n" + codeIn("custom/custom.go", "custom-dial") + "\n```\n\n")

	b.WriteString("Run it on the Touch-LCD-2 board with `task ui:custom`, or headlessly with `task run:custom`. The firmware uses the same repaint loop as the [tutorial](widgets.md#redraw).\n")
	return b.String()
}

func keyboardPage() string {
	var b strings.Builder
	b.WriteString(header)
	b.WriteString(`# Keyboard and text

A touch panel has no keyboard, so the library ships one. ` + "`Keyboard`" + ` draws a
digits + QWERTY layout with a one-shot shift and a symbols page; the numeric
mode is a keypad for PINs and numbers. Keys return ` + "`KeyEvent`" + ` values and the
app owns the text.

## Typing

![The keyboard](img/keyboard.png)

` + "```go\n" + code("keyboard") + "\n```\n\n")

	b.WriteString("When the field does not need a blinking caret, `KeyboardInput` is the whole reusable control and reports whether the text changed:\n\n")
	b.WriteString("```go\nif l.KeyboardInput(&app.Text, &app.KB) {\n\t// app.Text changed this frame\n}\n```\n\n")

	b.WriteString("## Symbols and numbers\n\nThe same widget, switched with the `?123` key or by setting `Mode`.\n\n")
	b.WriteString("![Symbols](img/keyboard-symbols.png)\n\n")
	b.WriteString("![Numeric keypad](img/keyboard-numeric.png)\n\n")

	b.WriteString(`## Editing

` + "`TextEdit`" + ` holds the buffer and the caret and applies events. Edits happen in an
inline 64-byte buffer, so typing allocates nothing; a ` + "`Limit`" + ` above 64 is capped
by the buffer.

` + "```go" + `
var text rp9ux.TextEdit
var kb rp9ux.Keyboard

ev := l.Keyboard(&kb)
text.Apply(ev)
` + "```" + `

| event | meaning |
|---|---|
| ` + "`KeyRune`" + ` | insert ` + "`ev.R`" + ` at the caret |
| ` + "`KeySpace`" + ` | insert a space |
| ` + "`KeyBackspace`" + ` | delete before the caret |
| ` + "`KeyEnter`" + ` | the app decides (submit, next field) |
| ` + "`KeyShift`" + `, ` + "`KeySymbols`" + ` | handled inside ` + "`Keyboard`" + ` |

` + "`TextField`" + ` takes ` + "`FieldOpts`" + ` for focus, selection, the caret and secret
input. Secret fields draw one bullet per rune, never the text.
`)
	return b.String()
}

func dialogsPage() string {
	var b strings.Builder
	b.WriteString(header)
	b.WriteString("# Dialogs\n\nA dialog is a frame, a two pixel teal band and an inner frame; there is no\ntitle bar. `CenteredDialog` is the message box, `Modal` fills the screen for\na wizard step.\n\n")
	section(&b, "Message box", "`CenteredDialog` centres a box of a given size and returns its content\nrectangle for the icon, text and buttons.", "message.png", "message")
	section(&b, "Fullscreen modal", "`Modal` insets the dialog to the screen: the fullscreen pattern for a small\npanel.", "modal.png", "fullscreen")
	b.WriteString("## Opening one\n\n```go\n" + code("dialogs") + "\n```\n\n")
	b.WriteString("Both are drawn over the app, which stops hit-testing the page while they are\nup: the frame draws only the dialog.\n")
	return b.String()
}

func iconsPage() string {
	var b strings.Builder
	b.WriteString(header)
	b.WriteString("# Icons and glyphs\n\nThe art is 9/UX source material stored as one string per sprite in flash and\nread while drawing; no sprite is decoded into RAM.\n\n")
	section(&b, "Icons", "Four 16x16 icons: the system mark and the three alert kinds. `DrawSprite`\nscales with the canvas.", "icons.png", "icons")
	b.WriteString("## Chrome glyphs\n\n`DrawSpriteMap` maps the glyph's K/W pixels to a foreground and background,\nso the same art works on any theme.\n\n")
	b.WriteString("```go\n" + code("glyphs") + "\n```\n\n")
	b.WriteString("| sprite | size | use |\n|---|---|---|\n")
	rows := [][3]string{
		{"GlyphCheck", "10x7", "check boxes, menus"},
		{"GlyphMixed", "6x2", "mixed check box"},
		{"GlyphMod", "9x9", "the Command glyph"},
		{"GlyphSubmenu", "4x7", "submenu arrow"},
		{"GlyphPopup", "7x4", "popup arrow"},
		{"GlyphArrowUp/Right/Down/Left", "9x8", "scroll bar arrows"},
		{"GlyphRadio", "4x4", "radio dot"},
		{"GlyphThumbGrip", "7x5", "scroll thumb"},
		{"IconMark", "16x16", "the 9/UX mark"},
		{"IconAlertNote", "16x16", "modal note"},
		{"IconAlertCaution", "16x16", "modal question"},
		{"IconAlertStop", "16x16", "modal failure"},
	}
	for _, r := range rows {
		b.WriteString("| `" + r[0] + "` | " + r[1] + " | " + r[2] + " |\n")
	}
	return b.String()
}

func themesPage() string {
	var b strings.Builder
	b.WriteString(header)
	b.WriteString("# Themes\n\nA theme is a 16 entry palette plus a role map. Widgets ask for a role\n(`RoleFace`, `RoleSelect`, `RoleFocus`, ...), never a colour, so switching a\ntheme repaints the same code.\n\n")
	b.WriteString("![Light](img/light.png)\n\n![Dark](img/dark.png)\n\n![1-bit](img/mono.png)\n\n")
	b.WriteString("## Switching\n\n```go\n" + code("theme") + "\n```\n\n")
	b.WriteString("`LightTheme`, `DarkTheme` and `MonoTheme` are the shipped tables; a custom\n`Theme` is the same two arrays.\n")
	return b.String()
}

func wifiPage() string {
	var b strings.Builder
	b.WriteString(header)
	b.WriteString(`# Example: Wi-Fi setup

The second example is a real single-app flow on a Pico 2 W: choose a network,
edit its password on the keyboard, connect, and show the address. The screens
are rendered from the same ` + "`wifiui`" + ` package the firmware runs.

## Choosing a network

![Networks](img/wifi-networks.png)

` + "```go\n" + codeIn("wifiui/wifiui.go", "wifi-list") + "\n```\n\n")

	b.WriteString(`## The password

![Password](img/wifi-password.png)

` + "```go\n" + codeIn("wifiui/wifiui.go", "wifi-field") + "\n```\n\n")

	b.WriteString(`## The request

` + "```go\n" + codeIn("wifiui/wifiui.go", "wifi-request") + "\n```\n\n")

	b.WriteString(`## Firmware side

The UI raises a request; the firmware paints the connecting modal, runs the
blocking join, and hands back the result. The panel keeps the last frame while
the radio works.

` + "```go\n" + codeIn(filepath.Join("examples", "wifisetup", "main.go"), "wifi-firmware") + "\n```\n\n")

	b.WriteString("## Connected\n\n![Connected](img/wifi-connected.png)\n\n")
	b.WriteString(`In the simulator the virtual AP is ` + "`rp2350sim`" + ` with password ` + "`password`" + `;
DHCP hands out ` + "`10.0.2.15`" + `.

The example ships ` + "`examples/wifisetup/boards.yaml`" + `, a board file for the
Pico 2 W plus touch panel wiring. ` + "`task ui:wifi`" + ` passes it through
` + "`RP2350SIM_BOARDS`" + `, so a stock rp2350sim shows the board without a patched
build; the headless ` + "`task run:wifi`" + ` uses the equivalent device flags.
`)
	return b.String()
}

// apiPage renders a compact reference from the package's exported API.
func apiPage() (string, error) {
	fset := token.NewFileSet()
	pkgs, err := parser.ParseDir(fset, sourceRoot, func(fi os.FileInfo) bool {
		return !strings.HasSuffix(fi.Name(), "_test.go")
	}, parser.ParseComments)
	if err != nil {
		return "", err
	}
	pkg, ok := pkgs["rp9ux"]
	if !ok {
		return "", fmt.Errorf("package rp9ux not found in %s", sourceRoot)
	}
	d := doc.New(pkg, "rp9ux", 0)

	var b strings.Builder
	b.WriteString(header)
	b.WriteString("# API reference\n\n")
	b.WriteString("Generated from the package source. See [Widgets](widgets.md) for examples.\n\n")

	b.WriteString("## Package\n\n" + d.Doc + "\n\n")

	if len(d.Consts) > 0 || len(d.Vars) > 0 {
		b.WriteString("## Values\n\n")
		for _, v := range append(append([]*doc.Value{}, d.Consts...), d.Vars...) {
			names := make([]string, len(v.Names))
			for i, name := range v.Names {
				names[i] = "`" + name + "`"
			}
			b.WriteString("- " + strings.Join(names, ", "))
			if doc1 := firstLine(v.Doc); doc1 != "" {
				b.WriteString(" — " + doc1)
			}
			b.WriteString("\n")
		}
		b.WriteString("\n")
	}

	b.WriteString("## Functions\n\n")
	for _, f := range d.Funcs {
		b.WriteString("### " + sig(fset, f.Decl) + "\n\n")
		if doc1 := strings.TrimSpace(f.Doc); doc1 != "" {
			b.WriteString(doc1 + "\n\n")
		}
	}

	b.WriteString("## Types\n\n")
	for _, t := range d.Types {
		b.WriteString("### type " + t.Name + "\n\n")
		if t.Doc != "" {
			b.WriteString(strings.TrimSpace(t.Doc) + "\n\n")
		}
		for _, f := range t.Funcs {
			b.WriteString("```go\n" + sig(fset, f.Decl) + "\n```\n\n")
			if doc1 := strings.TrimSpace(f.Doc); doc1 != "" {
				b.WriteString(doc1 + "\n\n")
			}
		}
		for _, m := range t.Methods {
			b.WriteString("```go\n" + sig(fset, m.Decl) + "\n```\n\n")
			if doc1 := strings.TrimSpace(m.Doc); doc1 != "" {
				b.WriteString(doc1 + "\n\n")
			}
		}
	}
	return b.String(), nil
}

func firstLine(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		return strings.TrimSpace(s[:i])
	}
	return s
}

// sig prints a function signature without its body.
func sig(fset *token.FileSet, f *ast.FuncDecl) string {
	var b bytes.Buffer
	b.WriteString("func ")
	if f.Recv != nil && len(f.Recv.List) > 0 {
		b.WriteString("(")
		printer.Fprint(&b, fset, f.Recv.List[0].Type)
		b.WriteString(") ")
	}
	b.WriteString(f.Name.Name)
	var t bytes.Buffer
	printer.Fprint(&t, fset, f.Type)
	// printer renders a FuncType with its "func" keyword; the signature
	// already has one.
	b.WriteString(strings.TrimPrefix(t.String(), "func"))
	return b.String()
}
