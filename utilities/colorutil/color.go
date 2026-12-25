// Package colorutil reads colors from text.
package colorutil

import (
	"encoding/hex"
	"fmt"
	"image/color"
	"strings"
)

// HexToColor returns the color h writes as CSS does: an optional # and
// three, four, six or eight hex digits, RGB, RGBA, RRGGBB or RRGGBBAA, as
// "#f80", "#f808", "#ff8800" or "#ff880088". In the short forms a digit
// stands for two, "#f80" for "#ff8800"; a color without alpha is opaque.
// An error if h is none of these.
func HexToColor(h string) (color.Color, error) {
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
		return nil, fmt.Errorf("colorutil: %q is not a hex color: it takes 3, 4, 6 or 8 digits", h)
	}
	var rgba [4]byte
	if _, err := hex.Decode(rgba[:], long[:]); err != nil {
		return nil, fmt.Errorf("colorutil: %q is not a hex color: %w", h, err)
	}

	return color.NRGBA{R: rgba[0], G: rgba[1], B: rgba[2], A: rgba[3]}, nil
}
