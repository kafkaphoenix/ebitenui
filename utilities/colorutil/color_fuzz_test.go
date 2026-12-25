package colorutil_test

import (
	"fmt"
	"image/color"
	"strings"
	"testing"

	"github.com/ebitenui/ebitenui/utilities/colorutil"
)

// Any text parses or reports an error, never panics: a hex color as CSS
// writes it parses to its own color, opaque without alpha, and any other
// text reports an error.
func FuzzHexToColor(f *testing.F) {
	for _, s := range []string{"#ff8800", "00FF00", "#fff", "#F808", "#ff880088", "", "#", "#zz0000", "#12345", "#1234567", "-1", "+ff", "#+ff", "##fff"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		c, err := colorutil.HexToColor(s)
		want, ok := longForm(s)
		if !ok {
			if err == nil {
				t.Errorf("%q gave %#v, want an error", s, c)
			}
			return
		}
		if err != nil {
			t.Fatalf("%q: %v", s, err)
		}
		n, isNRGBA := c.(color.NRGBA)
		if got := fmt.Sprintf("%02x%02x%02x%02x", n.R, n.G, n.B, n.A); !isNRGBA || got != want {
			t.Errorf("%q gave %#v, want %s", s, c, want)
		}
	})
}

// longForm returns the color s writes as CSS does, an optional # and RGB,
// RGBA, RRGGBB or RRGGBBAA, in its long form: RRGGBBAA in lower case, a
// short form's digits doubled and alpha ff if s gives none. False if s is
// no such color.
func longForm(s string) (string, bool) {
	digits := strings.TrimPrefix(s, "#")
	if strings.ContainsFunc(digits, func(r rune) bool { return !strings.ContainsRune("0123456789abcdefABCDEF", r) }) {
		return "", false
	}
	digits = strings.ToLower(digits)
	switch len(digits) {
	case 3, 4:
		var long strings.Builder
		for _, d := range digits {
			long.WriteString(strings.Repeat(string(d), 2))
		}
		digits = long.String()
	case 6, 8:
	default:
		return "", false
	}
	if len(digits) == 6 {
		digits += "ff"
	}
	return digits, true
}
