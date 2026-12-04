package rp9ux

// Framer is an app that can paint one frame. Both the tutorial and the
// example firmwares satisfy it with their Frame(now uint32) method.
type Framer interface {
	Frame(now uint32)
}

// Present paints one interactive frame and flushes it to the display.
//
// It performs the redraw bookkeeping every firmware would otherwise repeat:
// while a press is active (and for its release sample) the first pass is
// clipped to the widget under the pointer using the previous frame's hit map,
// and when a widget changed or consumed a tap the damaged rectangle is drawn
// once more before only that region is flushed. Idle frames paint the whole
// screen again, so an autonomous clock or monitor keeps updating while no
// finger is down. A page, theme or modal change calls DamageFull and the second
// pass covers the screen.
//
// The caller still owns touch sampling and frame pacing; call Present when a
// frame is due. p may be nil for a display with no pointer.
func (c *Canvas) Present(app Framer, p *Pointer, now uint32, s BitmapSink) error {
	if app == nil {
		return nil
	}
	var hit Rect
	clipped := false
	if p != nil {
		// Clip a press (pressed feedback) and the one release sample that
		// clears it. An idle frame must draw everything: the clock and the
		// rest of the UI keep changing while no finger is down.
		clip := p.Down()
		if p.JustReleased() {
			if !c.presentedUp {
				clip = true
				c.presentedUp = true
			}
		} else {
			c.presentedUp = false
		}
		if clip {
			// Pressed states and drags are anchored to where the press
			// began, so a finger that slides onto another widget or off the
			// panel must still repaint the widget it left.
			if h, ok := c.HitAt(p.X, p.Y); ok {
				hit, clipped = h, true
			}
			if px, py := p.PressPoint(); px != p.X || py != p.Y {
				if h, ok := c.HitAt(px, py); ok {
					if clipped {
						hit = unionRect(hit, h)
					} else {
						hit, clipped = h, true
					}
				}
			}
			if clipped {
				c.SetRepaint(hit)
			}
		}
	}
	app.Frame(now)
	if clipped {
		c.ClearRepaint()
	}

	d, damaged := c.TakeDamage()
	tapped := p != nil && p.TapConsumed()
	if tapped {
		p.ClearTapConsumed()
	}
	if damaged || tapped {
		if !damaged {
			c.DamageFull()
			d, _ = c.TakeDamage()
		}
		if !clipped {
			// The first pass painted the whole screen; the widget changed
			// after drawing, so paint it once more whole.
			app.Frame(now)
			c.TakeDamage()
		} else {
			full := d.W >= c.W && d.H >= c.H
			painted := hit.Intersect(R(0, 0, c.W, c.H))
			covers := d.X <= painted.X && d.Y <= painted.Y &&
				d.Right() >= painted.Right() && d.Bottom() >= painted.Bottom()
			if !full && !covers {
				// The first pass repainted a widget the damage does not
				// cover (a key that cleared its pressed face, for example).
				// Send it now: the next pass is clipped to the damage and
				// would otherwise leave those pixels stale on the panel.
				if err := c.Flush(s); err != nil {
					return err
				}
			} else {
				c.ClearDirty()
			}
			if !full {
				c.SetRepaint(d)
			}
			app.Frame(now)
			if !full {
				c.ClearRepaint()
			}
			c.TakeDamage()
		}
	}
	return c.Flush(s)
}
