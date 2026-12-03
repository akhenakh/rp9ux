package rp9ux

// Asset grids. Each grid is written with the 9/UX palette letters ('K' ink,
// 'W' paper, 'Y' cream, 'y' butter, 'o' olive, 'c' mist, 'C' sea, 'T' teal,
// 'D' deep, 'B' navy, 'R' red, '1'..'5' greys; '.' is transparent), exactly
// as the style guide writes them, so the art stays readable in source.
//
// The grids are one string constant in flash. A Sprite stores its size and a
// slice of that constant, so no sprite is decoded into RAM and the sprite
// values themselves hold no pointers.

const (
	artCheck = `........KK
.......KK.
K.....KK..
KK...KK...
.KK.KK....
..KKK.....
...K......`
	artMixed = `KKKKKK
KKKKKK`
	artMod = `....K....
...K.K...
..K...K..
.K.....K.
K...K...K
.K.....K.
..K...K..
...K.K...
....K....`
	artSubmenu = `K...
KK..
KKK.
KKKK
KKK.
KK..
K...`
	artPopup = `KKKKKKK
.KKKKK.
..KKK..
...K...`
	artArrowUp = `....K....
...KWK...
..KWWWK..
.KWWWWWK.
KKKWWWKKK
..KWWWK..
..KWWWK..
..KKKKK..`
	artArrowRight = `...K....
...KK...
KKKKWK..
KWWWWWK.
KWWWWWWK
KWWWWWK.
KKKKWK..
...KK...
...K....`
	artArrowDown = `..KKKKK..
..KWWWK..
..KWWWK..
KKKWWWKKK
.KWWWWWK.
..KWWWK..
...KWK...
....K....`
	artArrowLeft = `....K...
...KK...
..KWKKKK
.KWWWWWK
KWWWWWWK
.KWWWWWK
..KWKKKK
...KK...
....K...`
	artRadio = `.KK.
KKKK
KKKK
.KK.`
	artThumbGrip = `KKKKKKK
.......
KKKKKKK
.......
KKKKKKK`
	artMark = `.....444........
..44.5234.......
.5WW45225.......
.5WWW4522544....
..KW3WWWWWW24...
...KWWWWWWWW24..
...5WWWWWWW4W4..
...5WWWWW5W4W5..
...KWWWWW5W34K..
...K2WWWW2335K..
....KWWWWW552K..
....KWWWWWWWWK..
...55WWWWWWW2K..
..534WWWWWWWK5..
..K342WW243535..
...KK54WW4WW5K..`
	artAlertStop = `....KKKKKKKK....
..RKRRRRRRRRK...
..KRRRRRRRRRRK..
RKRRRRRWWRRRRRK.
KRRRRRRWWRRRRRRK
KRRRRRRWWRRRRRRK
KRRRRRRWWRRRRRRK
KRRRRRRWWRRRRRRK
KRRRRRRWWRRRRRRK
KRRRRRRWWRRRRRRK
KRRRRRRRRRRRRRRK
KRRRRRRWWRRRRRRK
.KRRRRRWWRRRR.K.
..KRRRRRRRRRRK..
...KRRRRRRR.K...
....KKKKKKKK....`
	artAlertNote = `.....KKKKK......
...KKTTTTTKK....
..KTTTTTTTTTK...
.KTTTTTWWTTTTK..
.KTTTTTWWTTTTK..
KTTTTTTTTTTTTTK.
KTTTTTTWWTTTTTK.
KTTTTTTWWTTTTTK.
KTTTTTTWWTTTTTK.
KTTTTTTWWTTTTTK.
.KTTTTTWWTTTTK..
.KTTTTWWWWTTTK..
..KTTTTTTTTTK...
...KKTTTTTKK....
.....KKKKK......
................`
	artAlertCaution = `.......KK.......
......yKyK......
......KyyK......
.....yKyyyK.....
.....KyKKyK.....
....yKyKKyyK....
....KyyKKyyK....
...yKyyKKyyyK...
...KyyyKKyyyK...
..yKyyyKKyyyyK..
..KyyyyyyyyyyK..
.yKyyyyKKyyyyyK.
.KyyyyyKKyyyyyK.
yKyyyyyyyyyyyyyK
KKKKKKKKKKKKKKKK
................`
)

// spriteArt is every grid, concatenated at compile time.
const spriteArt = artCheck +
	artMixed +
	artMod +
	artSubmenu +
	artPopup +
	artArrowUp +
	artArrowRight +
	artArrowDown +
	artArrowLeft +
	artRadio +
	artThumbGrip +
	artMark +
	artAlertStop +
	artAlertNote +
	artAlertCaution

// Offsets are constant expressions of the art lengths, so editing one grid
// cannot desynchronise the ones after it.
const (
	offCheck        = 0
	offMixed        = offCheck + len(artCheck)
	offMod          = offMixed + len(artMixed)
	offSubmenu      = offMod + len(artMod)
	offPopup        = offSubmenu + len(artSubmenu)
	offArrowUp      = offPopup + len(artPopup)
	offArrowRight   = offArrowUp + len(artArrowUp)
	offArrowDown    = offArrowRight + len(artArrowRight)
	offArrowLeft    = offArrowDown + len(artArrowDown)
	offRadio        = offArrowLeft + len(artArrowLeft)
	offThumbGrip    = offRadio + len(artRadio)
	offMark         = offThumbGrip + len(artThumbGrip)
	offAlertStop    = offMark + len(artMark)
	offAlertNote    = offAlertStop + len(artAlertStop)
	offAlertCaution = offAlertNote + len(artAlertNote)
)

// The chrome glyphs come from 9/UX glyphs.txt. K is the foreground and W the
// background; draw them with DrawSpriteMap.
var (
	GlyphCheck      = &Sprite{W: 10, H: 7, off: uint16(offCheck), n: uint16(len(artCheck))}
	GlyphMixed      = &Sprite{W: 6, H: 2, off: uint16(offMixed), n: uint16(len(artMixed))}
	GlyphMod        = &Sprite{W: 9, H: 9, off: uint16(offMod), n: uint16(len(artMod))}
	GlyphSubmenu    = &Sprite{W: 4, H: 7, off: uint16(offSubmenu), n: uint16(len(artSubmenu))}
	GlyphPopup      = &Sprite{W: 7, H: 4, off: uint16(offPopup), n: uint16(len(artPopup))}
	GlyphArrowUp    = &Sprite{W: 9, H: 8, off: uint16(offArrowUp), n: uint16(len(artArrowUp))}
	GlyphArrowRight = &Sprite{W: 8, H: 9, off: uint16(offArrowRight), n: uint16(len(artArrowRight))}
	GlyphArrowDown  = &Sprite{W: 9, H: 8, off: uint16(offArrowDown), n: uint16(len(artArrowDown))}
	GlyphArrowLeft  = &Sprite{W: 8, H: 9, off: uint16(offArrowLeft), n: uint16(len(artArrowLeft))}
	GlyphRadio      = &Sprite{W: 4, H: 4, off: uint16(offRadio), n: uint16(len(artRadio))}
	GlyphThumbGrip  = &Sprite{W: 7, H: 5, off: uint16(offThumbGrip), n: uint16(len(artThumbGrip))}
)

// Icons. The mark is the 9/UX system logo; the alerts are what a modal needs.
var (
	IconMark         = &Sprite{W: 16, H: 16, off: uint16(offMark), n: uint16(len(artMark))}
	IconAlertStop    = &Sprite{W: 16, H: 16, off: uint16(offAlertStop), n: uint16(len(artAlertStop))}
	IconAlertNote    = &Sprite{W: 16, H: 16, off: uint16(offAlertNote), n: uint16(len(artAlertNote))}
	IconAlertCaution = &Sprite{W: 16, H: 16, off: uint16(offAlertCaution), n: uint16(len(artAlertCaution))}
)
