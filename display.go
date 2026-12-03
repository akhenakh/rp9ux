package rp9ux

// BitmapSink is the slice of a display driver rp9ux needs to paint: an RGB565
// big-endian bitmap blit. tinygo.org/x/drivers/st7789's Device satisfies it,
// and so does any other driver with the same method.
type BitmapSink interface {
	DrawRGBBitmap8(x, y int16, data []uint8, w, h int16) error
}

// Flush converts the dirty rectangle to RGB565 and sends it to the display in
// bands of a few rows, so a full repaint costs one SPI window per band instead
// of one per row.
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
	for y := d.Y; y < d.Bottom(); y += rows {
		n := rows
		if y+n > d.Bottom() {
			n = d.Bottom() - y
		}
		w := d.W
		buf := c.line[:int(w)*int(n)*2]
		p := 0
		for yy := int16(0); yy < n; yy++ {
			for xx := int16(0); xx < w; xx++ {
				v := c.pal[c.At(d.X+xx, y+yy)]
				buf[p] = uint8(v >> 8)
				buf[p+1] = uint8(v)
				p += 2
			}
		}
		if err := s.DrawRGBBitmap8(d.X, y, buf, w, n); err != nil {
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
