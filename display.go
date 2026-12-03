package rp9ux

// BitmapSink is the slice of a display driver rp9ux needs to paint: an RGB565
// big-endian bitmap blit. tinygo.org/x/drivers/st7789's Device satisfies it,
// and so does any other driver with the same method.
type BitmapSink interface {
	DrawRGBBitmap8(x, y int16, data []uint8, w, h int16) error
}

// Flush converts the dirty rectangle to RGB565 and sends it to the display in
// bands of a few rows, so a full repaint costs one SPI window per band instead
// of one row per row. It reads the packed framebuffer two pixels at a time.
func (c *Canvas) Flush(s BitmapSink) error {
	d := c.Dirty()
	if d.Empty() {
		return nil
	}
	d = d.Intersect(R(0, 0, c.W, c.H))
	if d.Empty() {
		c.ClearDirty()
		return nil
	}
	rows := c.bandRows
	W := int(c.W)
	x0 := int(d.X)
	x1 := x0 + int(d.W)
	for y := d.Y; y < d.Bottom(); y += rows {
		n := rows
		if y+n > d.Bottom() {
			n = d.Bottom() - y
		}
		buf := c.line[:int(d.W)*int(n)*2]
		p := 0
		base := int(y) * W
		for yy := int16(0); yy < n; yy++ {
			row := base + int(yy)*W
			x := x0
			// Align on the linear pixel index, not on x: a row starts at
			// y*W, so an odd width flips the nibble order from row to row.
			i := row + x0
			if i&1 == 1 {
				v := c.pal[c.pix[i>>1]&0x0F]
				buf[p], buf[p+1] = uint8(v>>8), uint8(v)
				p += 2
				x++
				i++
			}
			for ; x+1 < x1; x += 2 {
				b := c.pix[i>>1]
				v := c.pal[b>>4]
				buf[p], buf[p+1] = uint8(v>>8), uint8(v)
				v = c.pal[b&0x0F]
				buf[p+2], buf[p+3] = uint8(v>>8), uint8(v)
				p += 4
				i += 2
			}
			if x < x1 {
				v := c.pal[c.pix[i>>1]>>4]
				buf[p], buf[p+1] = uint8(v>>8), uint8(v)
				p += 2
			}
		}
		if err := s.DrawRGBBitmap8(d.X, y, buf, d.W, n); err != nil {
			return err
		}
	}
	c.ClearDirty()
	return nil
}

// RGB565 returns the 15-bit colour a palette slot currently maps to.
func (c *Canvas) RGB565(col Color) uint16 { return c.pal[col&0x0F] }

// Role resolves a semantic role to the active theme's palette slot.
func (c *Canvas) Role(r Role) Color { return c.theme.Role[r] }
