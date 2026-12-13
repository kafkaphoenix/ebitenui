package themes

import (
	"image/color"

	"github.com/ebitenui/ebitenui/widget"
)

// GetBasicLightTheme returns the basic light theme: square boxes, its own
// borders.
func GetBasicLightTheme() *widget.Theme { return basicTheme(lightPalette(), shape{}) }

// GetBasicLightThemeWith returns the basic light theme shaped by opts: Rounded
// corners, Borders of another width.
func GetBasicLightThemeWith(opts ...ThemeOpt) *widget.Theme {
	return basicTheme(lightPalette(), newShape(opts))
}

// lightPalette is the basic light theme's: dark text on light greys.
func lightPalette() palette {
	grey := func(v uint8) color.NRGBA { return color.NRGBA{v, v, v, 255} }
	dim := color.NRGBA{127, 122, 126, 255}
	blue := func(r, g uint8) color.NRGBA { return color.NRGBA{r, g, 255, 255} }
	return palette{
		text:          color.Black,
		link:          widget.TextLinkColor{Idle: color.NRGBA{0, 85, 190, 255}, Hover: color.NRGBA{0, 55, 140, 255}},
		labelDisabled: grey(122),
		inputDisabled: grey(122),
		entry: widget.ListEntryColor{
			Unselected: color.Black, Selected: color.Black, DisabledUnselected: dim, DisabledSelected: dim,
			SelectedBackground: blue(204, 232), SelectedFocusedBackground: blue(214, 242),
			SelectingBackground: blue(229, 243), FocusedBackground: blue(229, 243), SelectingFocusedBackground: blue(229, 243), DisabledSelectedBackground: blue(229, 243),
		},
		button: stateLooks{
			idle:    boxLook{color.NRGBA{233, 231, 231, 255}, color.NRGBA{223, 220, 220, 255}, 2},
			hover:   boxLook{color.NRGBA{223, 220, 220, 255}, color.NRGBA{197, 192, 196, 255}, 2},
			pressed: boxLook{color.NRGBA{197, 192, 196, 255}, color.NRGBA{177, 172, 176, 255}, 2},
		},
		field:         boxLook{color.White, grey(177), 1},
		fieldDisabled: boxLook{color.NRGBA{223, 220, 220, 255}, grey(177), 1},
		fieldFocused:  boxLook{color.White, grey(77), 2},
		track:         boxLook{color.NRGBA{233, 231, 231, 255}, color.NRGBA{223, 220, 220, 255}, 2},
		trackDisabled: boxLook{color.NRGBA{223, 220, 220, 255}, grey(177), 1},
		trackPadding:  2,
		sliderHandle: stateLooks{
			idle:    boxLook{grey(77), grey(51), 2},
			hover:   boxLook{grey(99), grey(77), 2},
			pressed: boxLook{grey(99), grey(77), 2},
		},
		scrollHandle: stateLooks{
			idle:    boxLook{color.White, grey(177), 1},
			hover:   boxLook{grey(235), grey(177), 2},
			pressed: boxLook{grey(210), grey(177), 2},
		},
		panel:            color.NRGBA{245, 246, 247, 255},
		tab:              grey(197),
		title:            grey(220),
		progressFill:     grey(180),
		markPending:      grey(177),
		markReached:      grey(245),
		loadingFill:      grey(77),
		arrows:           [4]color.Color{color.NRGBA{255, 255, 255, 128}, color.NRGBA{255, 255, 255, 176}, color.NRGBA{255, 255, 255, 224}, color.NRGBA{}},
		arrowColor:       grey(51),
		dotColor:         grey(77),
		highlight:        color.NRGBA{0, 0, 0, 30},
		checklistHover:   color.NRGBA{0, 0, 0, 18},
		checklistCurrent: color.NRGBA{0, 0, 0, 30},
		done:             color.NRGBA{40, 140, 60, 255},
		failed:           color.NRGBA{200, 50, 40, 255},
		checkFill:        color.White,
		checkEdge:        color.Black,
		checkHover:       blue(214, 242),
		checkInk:         color.Black,
	}
}
