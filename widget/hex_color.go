package widget

import (
	"encoding/hex"
	"image/color"
	"strings"
)

// hexColor returns the color h writes as CSS does: an optional # and three,
// four, six or eight hex digits, RGB, RGBA, RRGGBB or RRGGBBAA, as "#f80",
// "#f808", "#ff8800" or "#ff880088". In the short forms a digit stands for
// two, "#f80" for "#ff8800"; a color without alpha is opaque. False if h is
// none of these.
func hexColor(h string) (color.Color, bool) {
	digits, _ := strings.CutPrefix(h, "#")
	long := [8]byte{6: 'f', 7: 'f'} // RRGGBBAA, opaque unless h gives alpha
	switch len(digits) {
	case 3, 4:
		for i := range len(digits) {
			long[2*i], long[2*i+1] = digits[i], digits[i]
		}
	case 6, 8:
		copy(long[:], digits)
	default:
		return nil, false
	}
	var rgba [4]byte
	if _, err := hex.Decode(rgba[:], long[:]); err != nil {
		return nil, false
	}
	return color.NRGBA{R: rgba[0], G: rgba[1], B: rgba[2], A: rgba[3]}, true
}
