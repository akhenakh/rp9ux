package rp9ux

import "unicode/utf8"

// Itoa formats an int without pulling fmt into a firmware image.
func Itoa(v int) string {
	if v == 0 {
		return "0"
	}
	neg := v < 0
	if neg {
		v = -v
	}
	var buf [20]byte
	i := len(buf)
	for v > 0 {
		i--
		buf[i] = byte('0' + v%10)
		v /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}

// Fixed formats a scaled integer with two decimals: Fixed(2450, 100) is
// "24.50".
func Fixed(v, scale int) string {
	if scale == 0 {
		return Itoa(v)
	}
	neg := v < 0
	if neg {
		v = -v
	}
	frac := v % scale
	whole := v / scale
	// Scale is expected to be a power of ten.
	digits := 0
	for s := scale; s > 1; s /= 10 {
		digits++
	}
	fs := Itoa(frac)
	for len(fs) < digits {
		fs = "0" + fs
	}
	if neg {
		return "-" + Itoa(whole) + "." + fs
	}
	return Itoa(whole) + "." + fs
}

// InsertRune inserts r into s at byte index pos.
func InsertRune(s string, pos int, r rune) string {
	if pos < 0 {
		pos = 0
	}
	if pos > len(s) {
		pos = len(s)
	}
	return s[:pos] + string(r) + s[pos:]
}

// DeleteBefore removes the rune before byte index pos and returns the new
// string and the new caret offset.
func DeleteBefore(s string, pos int) (string, int) {
	if pos <= 0 || len(s) == 0 {
		return s, 0
	}
	if pos > len(s) {
		pos = len(s)
	}
	_, size := utf8.DecodeLastRuneInString(s[:pos])
	return s[:pos-size] + s[pos:], pos - size
}
