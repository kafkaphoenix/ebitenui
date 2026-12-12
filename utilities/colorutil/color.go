// Package colorutil reads colors from text.
package colorutil

import (
	"fmt"
	"image/color"
	"strconv"
	"strings"
)

// HexToColor returns the opaque color of h, six hex digits RRGGBB after an
// optional #, as "#ff8800"; an error if h is no hex number.
func HexToColor(h string) (color.Color, error) {
	h, _ = strings.CutPrefix(h, "#")
	u, err := strconv.ParseUint(h, 16, 0)
	if err != nil {
		return nil, fmt.Errorf("colorutil: %q is not a hex color: %w", h, err)
	}

	return color.NRGBA{
		R: uint8(u & 0xff0000 >> 16),
		G: uint8(u & 0xff00 >> 8),
		B: uint8(u & 0xff),
		A: uint8(255),
	}, nil
}
