// Package rp9ux is a UI library for a single fullscreen embedded app.
//
// It draws the visual language of 9/UX (see
// https://github.com/progrium/9ux/tree/main/assets) on a 4-bit indexed
// framebuffer: controls, fields, an on-screen keyboard, scroll bars, lists,
// captions and modal dialogs, sized for panels from about 2" (320x240) to 7"
// (800x480).
//
// The library is touch first and has no desktop, window manager or file
// browser on purpose: the firmware owns the screen and shows one app at a
// time, with modal dialogs on top. There is no mouse pointer and no physical
// keyboard; text comes from the built-in Keyboard and is applied through
// TextEdit. Metrics and fonts scale together so the same layout fills a small
// or a large panel, and a Flow places widgets without allocating.
package rp9ux

// Color is a 4-bit index into the active theme palette.
//
// Asset grids and icons use the 9/UX palette letters (K, W, Y, y, o, c, C, T,
// D, B, R, 1..5); decodeGrid maps them to these slots.
type Color uint8

// The sixteen 9/UX palette slots. Names follow palette.ndb; the slot keeps its
// meaning when a theme changes the RGB value behind it.
const (
	Ink Color = iota
	Paper
	Cream
	Butter
	Olive
	Mist
	Sea
	Teal
	Deep
	Navy
	Red
	Grey1
	Grey2
	Grey3
	Grey4
	Grey5

	// NumColors is the size of the palette.
	NumColors = 16

	// NoColor marks a transparent pixel in a decoded grid.
	NoColor Color = 0xFF
)

// paletteLetters maps the 9/UX source letters to palette slots.
var paletteLetters = [128]Color{
	'K': Ink, 'W': Paper, 'Y': Cream, 'y': Butter, 'o': Olive, 'c': Mist,
	'C': Sea, 'T': Teal, 'D': Deep, 'B': Navy, 'R': Red,
	'1': Grey1, '2': Grey2, '3': Grey3, '4': Grey4, '5': Grey5,
}

// hexRGB converts a 0xRRGGBB value to the 15-bit RGB565 word an ST7789 wants.
func hexRGB(v uint32) uint16 {
	r := uint16(v>>16) & 0xFF
	g := uint16(v>>8) & 0xFF
	b := uint16(v) & 0xFF
	return (r&0xF8)<<8 | (g&0xFC)<<3 | b>>3
}

// LightPalette is 9/UX's light palette, in palette.ndb order. It is the
// Pal table of LightTheme; a custom theme is the same two arrays.
var LightPalette = [NumColors]uint32{
	0x000000, // ink
	0xFFFFFF, // paper
	0xFFFFEA, // cream
	0xEEEE9E, // butter
	0x99994C, // olive
	0xEAFFFF, // mist
	0x9EEEEE, // sea
	0x55AAAA, // teal
	0x226666, // deep
	0x000099, // navy
	0xCC3333, // red
	0xEEEEEE, // grey1
	0xCCCCCC, // grey2
	0xAAAAAA, // grey3
	0x777777, // grey4
	0x444444, // grey5
}

// DarkPalette keeps each slot's role but takes the dark values from
// palette.ndb's role table.
var DarkPalette = [NumColors]uint32{
	0xE4E4DA, // ink: text
	0x292929, // paper: control faces
	0x212119, // cream: fields
	0x9A9A60, // butter: text selection in the light theme
	0x6A6A3C, // olive: dark text selection
	0xB0B07E, // mist: used by icon art
	0x234747, // sea: used by icon art
	0x4A9C9C, // teal: focus, dialog band
	0x45453F, // deep: outlines
	0x3249B8, // navy: selection
	0xCC3333, // red
	0x353535, // grey1: face
	0x434343, // grey2: track
	0x626262, // grey3: disabled
	0x8E8E8E, // grey4: muted
	0xABABAB, // grey5: secondary text
}

// MonoPalette is the 1-bit rendering every 9/UX colour defines (bit=0 black,
// bit=1 white, bit=50 mid grey).
var MonoPalette = [NumColors]uint32{
	0x000000, 0xFFFFFF, 0xFFFFFF, 0xFFFFFF, 0x000000, 0xFFFFFF, 0xFFFFFF,
	0x000000, 0x000000, 0x000000, 0x000000, 0xFFFFFF, 0xFFFFFF, 0xFFFFFF,
	0x808080, 0x000000,
}

// Role names the part of the interface being drawn. Widgets ask for a role,
// never a palette colour, so a theme can change a role without touching a
// widget.
type Role uint8

const (
	RoleFace    Role = iota // the app background and dialog bodies
	RoleControl             // button and check box faces
	RoleText
	RoleSecondary
	RoleMuted
	RoleLine
	RoleSelect
	RoleSelectText
	RoleTextSelect
	RoleField
	RoleFocus
	RoleDialogBand
	RoleDisabled
	RoleTrack

	NumRoles
)

// Theme is a palette plus the role assignments that use it.
type Theme struct {
	Name string
	Pal  [NumColors]uint32
	Role [NumRoles]Color
}

// LightTheme is 9/UX's light look.
var LightTheme = Theme{
	Name: "light",
	Pal:  LightPalette,
	Role: [NumRoles]Color{
		RoleFace:       Grey1,
		RoleControl:    Paper,
		RoleText:       Ink,
		RoleSecondary:  Grey5,
		RoleMuted:      Grey4,
		RoleLine:       Ink,
		RoleSelect:     Navy,
		RoleSelectText: Paper,
		RoleTextSelect: Butter,
		RoleField:      Cream,
		RoleFocus:      Teal,
		RoleDialogBand: Teal,
		RoleDisabled:   Grey3,
		RoleTrack:      Grey2,
	},
}

// DarkTheme is 9/UX's dark look.
var DarkTheme = Theme{
	Name: "dark",
	Pal:  DarkPalette,
	Role: [NumRoles]Color{
		RoleFace:       Grey1,
		RoleControl:    Paper,
		RoleText:       Ink,
		RoleSecondary:  Grey5,
		RoleMuted:      Grey4,
		RoleLine:       Deep,
		RoleSelect:     Navy,
		RoleSelectText: Ink,
		RoleTextSelect: Olive,
		RoleField:      Cream,
		RoleFocus:      Teal,
		RoleDialogBand: Teal,
		RoleDisabled:   Grey3,
		RoleTrack:      Grey2,
	},
}

// MonoTheme renders the whole interface in the 1-bit values the palette
// defines. It keeps the light assignments: every slot is already black, white
// or grey.
var MonoTheme = Theme{
	Name: "mono",
	Pal:  MonoPalette,
	Role: LightTheme.Role,
}
