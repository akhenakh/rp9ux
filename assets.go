package rp9ux

// Asset grids. Each grid is written with the 9/UX palette letters ('K' ink,
// 'W' paper, 'Y' cream, 'y' butter, 'o' olive, 'c' mist, 'C' sea, 'T' teal,
// 'D' deep, 'B' navy, 'R' red, '1'..'5' greys; '.' is transparent), exactly
// as the style guide writes them, so the art stays readable in source.
//
// A Sprite stores its art as one string constant with W+1 stride (a newline
// after each row). It lives in flash and is read while drawing: no sprite is
// decoded into RAM, and no row table is copied at startup.

// Chrome glyphs, from 9/UX glyphs.txt. K is the foreground, W the background;
// draw them with DrawSpriteMap.
var (
	GlyphCheck = &Sprite{W: 10, H: 7, Art: `........KK
.......KK.
K.....KK..
KK...KK...
.KK.KK....
..KKK.....
...K......`}
	GlyphMixed = &Sprite{W: 6, H: 2, Art: `KKKKKK
KKKKKK`}
	GlyphMod = &Sprite{W: 9, H: 9, Art: `....K....
...K.K...
..K...K..
.K.....K.
K...K...K
.K.....K.
..K...K..
...K.K...
....K....`}
	GlyphSubmenu = &Sprite{W: 4, H: 7, Art: `K...
KK..
KKK.
KKKK
KKK.
KK..
K...`}
	GlyphPopup = &Sprite{W: 7, H: 4, Art: `KKKKKKK
.KKKKK.
..KKK..
...K...`}
	GlyphArrowUp = &Sprite{W: 9, H: 8, Art: `....K....
...KWK...
..KWWWK..
.KWWWWWK.
KKKWWWKKK
..KWWWK..
..KWWWK..
..KKKKK..`}
	GlyphArrowRight = &Sprite{W: 8, H: 9, Art: `...K....
...KK...
KKKKWK..
KWWWWWK.
KWWWWWWK
KWWWWWK.
KKKKWK..
...KK...
...K....`}
	GlyphArrowDown = &Sprite{W: 9, H: 8, Art: `..KKKKK..
..KWWWK..
..KWWWK..
KKKWWWKKK
.KWWWWWK.
..KWWWK..
...KWK...
....K....`}
	GlyphArrowLeft = &Sprite{W: 8, H: 9, Art: `....K...
...KK...
..KWKKKK
.KWWWWWK
KWWWWWWK
.KWWWWWK
..KWKKKK
...KK...
....K...`}
	GlyphRadio = &Sprite{W: 4, H: 4, Art: `.KK.
KKKK
KKKK
.KK.`}
	GlyphThumbGrip = &Sprite{W: 7, H: 5, Art: `KKKKKKK
.......
KKKKKKK
.......
KKKKKKK`}
)

// Icons. The mark is the 9/UX system logo; the alerts are what a modal needs.
var (
	IconMark = &Sprite{W: 16, H: 16, Art: `.....444........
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
...KK54WW4WW5K..`}
	IconAlertStop = &Sprite{W: 16, H: 16, Art: `....KKKKKKKK....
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
....KKKKKKKK....`}
	IconAlertNote = &Sprite{W: 16, H: 16, Art: `.....KKKKK......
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
................`}
	IconAlertCaution = &Sprite{W: 16, H: 16, Art: `.......KK.......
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
................`}
)
