package themes_test

import (
	"image/color"
	"math"
	"testing"

	"github.com/ebitenui/ebitenui/themes"
	"github.com/ebitenui/ebitenui/widget"
)

// luminance returns c's relative luminance, as WCAG has it: 0 for black, 1
// for white.
func luminance(c color.Color) float64 {
	r, g, b, _ := c.RGBA()
	lin := func(v uint32) float64 {
		s := float64(v) / 0xffff
		if s <= 0.04045 {
			return s / 12.92
		}
		return math.Pow((s+0.055)/1.055, 2.4)
	}
	return 0.2126*lin(r) + 0.7152*lin(g) + 0.0722*lin(b)
}

// contrast returns the WCAG contrast ratio of a and b, 1 to 21.
func contrast(a, b color.Color) float64 {
	la, lb := luminance(a), luminance(b)
	return (max(la, lb) + 0.05) / (min(la, lb) + 0.05)
}

// The basic themes color a text's and a text area's links, idle and
// hovered, so they read on the theme's panel and in a text area's field:
// a contrast of at least 4.5 to 1, as WCAG asks of text.
func TestThemes_LinksReadOnTheirBackgrounds(t *testing.T) {
	darkBacks, lightBacks := themes.LinkBackgrounds()
	for _, c := range []struct {
		name  string
		theme *widget.Theme
		backs [2]color.Color
	}{
		{"dark", themes.GetBasicDarkTheme(), darkBacks},
		{"light", themes.GetBasicLightTheme(), lightBacks},
	} {
		for _, l := range []struct {
			name  string
			color *widget.TextLinkColor
		}{
			{"text", c.theme.TextTheme.LinkColor},
			{"text area", c.theme.TextAreaTheme.LinkColor},
		} {
			if l.color == nil {
				t.Errorf("%s theme: no %s link color", c.name, l.name)
				continue
			}
			for _, back := range c.backs {
				for state, fg := range map[string]color.Color{"idle": l.color.Idle, "hovered": l.color.Hover} {
					if fg == nil {
						t.Errorf("%s theme: no %s %s link color", c.name, state, l.name)
					} else if r := contrast(fg, back); r < 4.5 {
						t.Errorf("%s theme: the %s link %s, %v on %v, contrasts %.2f to 1", c.name, l.name, state, fg, back, r)
					}
				}
			}
		}
	}
}
