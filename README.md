<p align="center">
  <img src="logo.png" alt="rp9ux logo" width="180">
</p>

# rp9ux

> **Status: WIP and exploratory.** This is not yet a supported library and may
> not be maintained as one. It was used as a fast iteration test to prove the
> usefulness of [rp2350sim](https://github.com/akhenakh/rp2350sim).

**A small homage to [9/UX](https://github.com/progrium/9ux/blob/main/assets/README.md).**
Its palette, metrics, chrome, glyphs and icon art are Jeff Lindsay's design,
and the style guide itself — Macintosh structure in Plan 9 colour — is a
delight to read and to follow. rp9ux is that design, cut down to fit a
microcontroller and a finger.

The API is **heavily inspired by [Shirei](https://judi.systems/shirei)**: an
immediate-mode frame function, content flow, plain app state, and widgets that
return what happened instead of calling back. Shirei's desktop-sized layout
engine is replaced by a fixed frame stack that allocates nothing, which is what
makes the model work on a 150 MHz part.

The 9/UX look, for a **single fullscreen app on a touch panel**, sized from a
2" 320x240 display up to a 7" 800x480 one.

There is no desktop, no window manager, no file browser and no mouse pointer
on purpose: one app owns the screen, modal dialogs cover it, and all text is
typed on an on-screen keyboard. The interface is the 9/UX control language —
butter and teal, ink outlines, grey1 face, navy selection — drawn into a 4-bit
framebuffer that flushes only what changed.

![The tutorial app](docs/img/buttons.png)

See it live in your browser using the [rp2350sim wasm](https://akhenakh.github.io/rp2350sim/demo/?board=touch-lcd2&fw=firmware/rp9ux-tutorial.elf&tab=lcd).

## Why it fits a microcontroller

- **4 bits per pixel.** 38,400 bytes for 320x240, and the theme is a 16-entry
  colour table rather than 16-bit pixels.
- **Caller-owned buffers.** `Canvas.Init` takes static arrays, so firmware
  allocates nothing: no framebuffer on the heap, no font objects, no decoded
  icons.
- **Static assets.** The font is one 760 byte glyph table in flash, spelled
  out rather than decoded at boot; icons and glyphs are string art read in
  place.
- **A two-row flush band** (1,280 bytes at 320 wide), converted to RGB565 only
  for the dirty rectangle.
- **No allocations in the UI path.** Text, layout, hit-testing, flushing and
  editing are allocation-free: `TextEdit` edits an inline 64 byte buffer and
  the tutorial formats its status line into fixed storage. `tinygo build
  -print-allocs` reports nothing for the library or the tutorial.

| panel | framebuffer | band | UI total (approx.) |
|---|---|---|---|
| 320x240, scale 1 | 38.4 KB | 1.3 KB | ~41 KB |
| 480x320, scale 1 | 76.8 KB | 1.9 KB | ~80 KB |
| 800x480, scale 2 | 192 KB | 3.2 KB | ~196 KB |

## Touch first

There is no hover, no cursor and no physical keyboard; every interaction comes
from the panel.

- A tap fires on **release inside the widget that received the press**;
  `Pointer.Tapped` consumes it, so a frame redrawn twice never fires twice.
- A widget applies its tap after drawing, so firmware draws one more frame
  when `Pointer.TapConsumed()` is true and the new state appears immediately.
- **Touch redraws are clipped to the control under the finger.** Each frame
  records its widget rectangles; firmware looks one up, calls `SetRepaint`,
  and widgets outside skip drawing. Only the tap's damage is flushed, so a
  button press costs a few hundred bytes instead of a whole screen.
- While a finger rests on a button, check box or key, the widget draws its
  **pressed** state (`Pointer.DownIn`), so touch has feedback without hover.
- **`TextEdit` + `Keyboard`** are the only text input. `Keyboard` draws a
  lower/upper-case QWERTY with digits, a symbols page and a numeric keypad;
  keys return `KeyEvent` values and the app applies them to its own buffer.
- Taps are the interaction model: no drag gestures are required for any stock
  widget. A scroll bar can be dragged, but every value has a tap path too.

![The on-screen keyboard](docs/img/keyboard.png)

## Shirei's model, without its weight

The API follows [Shirei](https://judi.systems/shirei)'s immediate-mode,
content-flow shape: a frame describes the interface top to bottom, state is
plain Go data in the app, and widgets return what happened instead of calling
back.

Shirei's own layout engine measures and arranges with dynamic slices, styles
and animations; that is right for a desktop and wrong for a 150 MHz part.
rp9ux keeps the shape and drops the engine:

```go
l := c.Flow(body.Inset(c.M.DialogMargin), &app.Ptr)
l.Caption("Network")
if l.Button("Connect") {
	app.connect()
}
if l.Checkbox("Remember", app.Remember, false) {
	app.Remember = !app.Remember
}
l.Field(app.Text.Text, rp9ux.FieldOpts{Focused: true, Caret: app.Text.Caret})
key := l.Keyboard(&app.KB)
app.Text.Apply(key)
```

- a `Flow` is a small value with a fixed stack of eight frames, not a tree;
- widgets are placed in one pass, with no measure pass (heights are known);
- no closures, no options slices, no per-widget allocation: a frame is O(n)
  over the widgets and costs a few hundred bytes of stack.

Text is a single 5x7 face in a constant table; there is no shaping. The
result is a predictable frame: a full 320x240 conversion is 153,600 bytes of
SPI, about 31 ms at 40 MHz, and the tutorial only redraws when something changes.

## Quick start

```go
var (
	fb   [320 * 240 / 2]byte
	band [320 * rp9ux.BandRows * 2]byte
	c    rp9ux.Canvas
)

func main() {
	c.Init(320, 240, fb[:], band[:])   // static buffers, zero heap

	var app App                        // your state
	c.Screen()
	body := c.Header("Settings", "3.9 V")
	l := c.Flow(body.Inset(c.M.DialogMargin), &app.Ptr)

	if l.Button("Apply") {
		app.apply()
	}

	c.Flush(&display)                  // st7789.Device satisfies BitmapSink
}
```

The frame loop is the firmware's: poll touch, call `app.Touch`, redraw when an
edge arrives, and let `Present` paint and flush the changed region.

```go
for {
	x, y, down := touchRead()          // CST816D, rotated into screen space
	app.Touch(x, y, down)
	if changed {
		c.Present(&app, &app.Ptr, now, &display)
	}
	time.Sleep(20 * time.Millisecond)
}
```

## API

| layer | what |
|---|---|
| `Canvas` | 4-bit buffer, `Init`/`New`, clip stack, dirty rect, `Flush` |
| `Canvas.Present` | clipped repaint, damaged second pass and flush in one call |
| `Options`, `InitWith`, `NewWith` | scale 1..4 and bold text chosen at init |
| `Screen`, `Header`, `Caption`, `Rule` | the app surface, no window chrome |
| `Dialog`, `Modal`, `CenteredDialog` | modals: framed, teal band, content rect |
| `Flow` | `Row`/`Col`/`End`, `Space`, `Button`, `Checkbox`, `Radio`, `Field`, `Paragraph`, `Bar`, `ScrollBarH/V`, `Keyboard` |
| `Keyboard`, `TextEdit` | on-screen QWERTY/numeric input and a caret buffer |
| `SwipeKeyboard` | nine big keys with tap and right/down/left gestures |
| `KeyboardInput`, `SwipeInput` | a focused field and its keyboard in one widget call |
| `Pointer` | tap/drag edges, press point, `DownIn` for pressed states |
| `Metrics`, `Font.Scaled`, `AutoScale` | 1x..3x sizing from 2" to 7" |
| `Theme` | light, dark and 1-bit role tables, swappable at runtime |

`AutoScale` picks 1 for a 320x240 panel, 2 for 800x480, 3 for 1280x800;
`Metrics` and the fonts scale with it, so the same layout code fills either
screen. Widgets return their rectangles when you need to customise a hit test.

## Manual

The manual in [`docs/`](docs/index.md) is generated from the tutorial app: each
widget has a real screenshot and the code that draws it, pulled from the same
source. It is published as a Hugo site at
<https://akhenakh.github.io/rp9ux/>.

| page | contents |
|---|---|
| [Widgets](https://akhenakh.github.io/rp9ux/docs/widgets/) | buttons, choices, fields, gauges, scroll bars, lists |
| [Swipe keyboard](https://akhenakh.github.io/rp9ux/docs/swipe/) | big keys, taps and directional releases |
| [Weather dashboard](https://akhenakh.github.io/rp9ux/docs/weather/) | background NTP/weather work with a live UI |
| [Custom widget](https://akhenakh.github.io/rp9ux/docs/custom/) | drawing an interactive control by hand |
| [Keyboard](https://akhenakh.github.io/rp9ux/docs/keyboard/) | the on-screen keyboard and text editing |
| [Dialogs](https://akhenakh.github.io/rp9ux/docs/dialogs/) | message boxes and fullscreen modals |
| [Icons](https://akhenakh.github.io/rp9ux/docs/icons/) | the shipped art |
| [Themes](https://akhenakh.github.io/rp9ux/docs/themes/) | light, dark, 1-bit |
| [Wi-Fi example](https://akhenakh.github.io/rp9ux/docs/wifi/) | a complete app flow |
| [API](https://akhenakh.github.io/rp9ux/docs/api/) | generated reference |

```sh
task docs        # regenerate docs/ after a change
task docs:check  # fail when docs/ is stale (also part of go test)
task docs:serve  # preview the Hugo site at http://localhost:1313
task docs:build  # build the Hugo site into site/public
```

## Examples

### Flashing the board

Put the Waveshare RP2350-Touch-LCD-2 in BOOTSEL mode (hold **BOOT**, tap
**RESET**) so its `RP2350` volume mounts, then:

```sh
task flash                 # the big-key keyboard
task flash APP=weather
task flash APP=tutorial
task flash APP=custom
task flash APP=wifisetup
```

`task flash` runs TinyGo's MSD upload; no debug probe is needed.

### Tutorial — `examples/tutorial`

The library's own sheet, one page per topic: buttons, choices, fields, the
keyboard, scroll bars, lists, icons and dialogs. The docs generator renders
these pages, and the same firmware runs on the Waveshare RP2350-Touch-LCD-2.

```sh
task run                     # headless, exports build/tutorial.png
task ui                      # desktop UI on the touch-lcd2 board
```

### Big-key keyboard — `examples/bigkeys`

`SwipeKeyboard` on the Touch-LCD-2: nine large keys replace the dense QWERTY.
A tap enters the centre glyph; hold a key and release right, down or left for
the glyph on that edge. Hold the first key and release up to flip between
letters and digits; `SwipeNumeric` uses the same interaction for digits and
punctuation.

```sh
task run:keyboard         # headless, exports build/bigkeys.png
task ui:keyboard          # desktop UI on the touch-lcd2 board
```

### Weather dashboard — `examples/weather`

A simulated NTP clock and Quebec City weather fetch run in background
goroutines while the dashboard keeps drawing and accepting taps. The UI reads
one mutex-protected snapshot per frame; the fake network sleeps instead of
blocking the display. The clock and temperature are drawn with the title face
scaled up for readability from across a room.

![Weather dashboard](docs/img/weather.png)

```sh
task run:weather          # headless, exports build/weather.png
task ui:weather           # desktop UI on the touch-lcd2 board
task flash APP=weather    # upload to a real board in BOOTSEL
```

### Custom widget — `examples/custom`

A rotary dial drawn with the Canvas primitives instead of a shipped widget:
ticks, an arc, a needle and a value readout, dragged by touch. It stays inside a
`Flow` through `Reserve`, registers its own hit rectangle and reports a value
the app owns, so it follows the same theme and repaint rules as the built-ins.

![A hand-drawn dial](docs/img/custom.png)

```sh
task run:custom           # headless, exports build/custom.png
task ui:custom            # desktop UI on the touch-lcd2 board
```

### Wi-Fi setup — `examples/wifisetup`

A real single-app flow on a Pico 2 W: pick a network, edit its password on the
keyboard, connect, and see the DHCP address. The radio join runs after the
connecting modal is painted, so the frozen UI still says what is happening.

![Connected](docs/img/wifi-connected.png)

```sh
task run:wifi                # joins the virtual AP, exports the result
task ui:wifi                 # desktop UI on the example's own board file
```

The example ships the simulator's AP (`rp2350sim` / `password`) as a default;
a product build starts empty or loads credentials from settings. It targets a
Pico 2 W wired to a Touch-LCD-2 panel (CYW43439 on GP23/24/25/29, ST7789 and
CST816D on SPI0/I2C0). `examples/wifisetup/boards.yaml` describes that board,
and `task ui:wifi` passes it through `RP2350SIM_BOARDS`, so a stock rp2350sim
shows it without a patched build.

The firmware is 716 KB of flash and 77 KB of static RAM, most of it the
CYW43439 driver and its TCP/IP stack; the rp9ux UI is the same ~41 KB as the
tutorial.

## Manual and screenshots

`task docs` renders the tutorial app, extracts the marked code, and rewrites
`docs/`; `task docs:check` (and `go test ./...`) fails when the manual is
stale. `go run ./cmd/mkdocs -out /tmp/manual` writes a copy anywhere.

## Attribution

The visual design, palette, metrics, glyphs and icon art come from
[9/UX](https://github.com/progrium/9ux) by Jeff Lindsay and contributors, MIT
licensed. The 9/UX mark is a pixel Glenda by Dan Fessler; Glenda is Renee
French's character. The 5x7 font, the compact metrics, the flow layout and the
4-bit renderer are original to this project. The API shape is inspired by
Hasen Judi's [Shirei](https://judi.systems/shirei).
