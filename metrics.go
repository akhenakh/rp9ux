package rp9ux

// Metrics holds the pixel sizes the widgets draw with. The defaults suit a
// 320x240 panel; for a larger panel, scale them (and the fonts) together so
// the interface keeps the same proportions.
//
// A Canvas takes a Metrics by value, so an app can copy DefaultMetrics and
// adjust it before building its interface.
type Metrics struct {
	// Header is the optional app title band.
	HeaderH int16

	// Scroll bars.
	ScrollW        int16
	ScrollThumbMin int16

	// Controls.
	ButtonH           int16
	ButtonRadius      int16
	ButtonPad         int16
	ButtonMinW        int16
	ButtonDefaultRing int16
	CheckSize         int16
	CheckGap          int16
	RadioSize         int16
	FieldH            int16
	FieldPad          int16
	FieldFocusRing    int16
	ListRowH          int16
	ListPad           int16
	ControlGap        int16

	// Dialogs.
	DialogMargin int16
	DialogTextX  int16

	// Icons and captions.
	IconSize   int16
	CaptionGap int16
}

// DefaultMetrics returns the compact metrics the library ships with.
func DefaultMetrics() Metrics {
	return Metrics{
		HeaderH: 20,

		ScrollW:        12,
		ScrollThumbMin: 12,

		ButtonH:           15,
		ButtonRadius:      3,
		ButtonPad:         8,
		ButtonMinW:        38,
		ButtonDefaultRing: 2,
		CheckSize:         12,
		CheckGap:          4,
		RadioSize:         12,
		FieldH:            15,
		FieldPad:          3,
		FieldFocusRing:    1,
		ListRowH:          16,
		ListPad:           4,
		ControlGap:        6,

		DialogMargin: 8,
		DialogTextX:  28,

		IconSize:   16,
		CaptionGap: 3,
	}
}

// Scaled returns the metrics multiplied by k, for a panel k times as wide and
// tall as the 320x240 reference.
func (m Metrics) Scaled(k int16) Metrics {
	if k < 1 {
		return m
	}
	m.HeaderH *= k
	m.ScrollW *= k
	m.ScrollThumbMin *= k
	m.ButtonH *= k
	m.ButtonRadius *= k
	m.ButtonPad *= k
	m.ButtonMinW *= k
	m.ButtonDefaultRing *= k
	m.CheckSize *= k
	m.CheckGap *= k
	m.RadioSize *= k
	m.FieldH *= k
	m.FieldPad *= k
	m.FieldFocusRing *= k
	m.ListRowH *= k
	m.ListPad *= k
	m.ControlGap *= k
	m.DialogMargin *= k
	m.DialogTextX *= k
	m.IconSize *= k
	m.CaptionGap *= k
	return m
}
