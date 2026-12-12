package themes

import (
	"image/color"

	"github.com/ebitenui/ebitenui/widget"
)

// GetBasicDarkTheme returns the basic dark theme: square boxes, its own
// borders.
func GetBasicDarkTheme() *widget.Theme { return basicTheme(darkPalette(), shape{}) }

// GetBasicDarkThemeWith returns the basic dark theme shaped by opts: Rounded
// corners, Borders of another width.
func GetBasicDarkThemeWith(opts ...ThemeOpt) *widget.Theme {
	return basicTheme(darkPalette(), newShape(opts))
}

// darkPalette is the basic dark theme's: light text on dark greys.
func darkPalette() palette {
	grey := func(v uint8) color.NRGBA { return color.NRGBA{v, v, v, 255} }
	dim := color.NRGBA{127, 122, 126, 255}
	return palette{
		text:          color.White,
		link:          widget.TextLinkColor{Idle: color.NRGBA{140, 195, 255, 255}, Hover: color.NRGBA{190, 220, 255, 255}},
		labelDisabled: grey(122),
		inputDisabled: dim,
		entry: widget.ListEntryColor{
			Unselected: color.White, Selected: color.White, DisabledUnselected: dim, DisabledSelected: dim,
			SelectedBackground: grey(40), SelectedFocusedBackground: grey(50),
			SelectingBackground: grey(99), FocusedBackground: grey(99), SelectingFocusedBackground: grey(99), DisabledSelectedBackground: grey(99),
		},
		button: stateLooks{
			idle:    boxLook{grey(51), grey(81), 2},
			hover:   boxLook{grey(77), grey(51), 2},
			pressed: boxLook{grey(119), grey(77), 2},
		},
		field:         boxLook{grey(77), grey(177), 1},
		fieldDisabled: boxLook{grey(47), grey(177), 1},
		fieldFocused:  boxLook{grey(77), grey(235), 2},
		track:         boxLook{grey(77), grey(177), 1},
		trackDisabled: boxLook{grey(47), grey(177), 1},
		trackPadding:  0,
		sliderHandle: stateLooks{
			idle:    boxLook{color.White, grey(177), 1},
			hover:   boxLook{grey(235), grey(177), 2},
			pressed: boxLook{grey(210), grey(177), 2},
		},
		scrollHandle: stateLooks{
			idle:    boxLook{grey(77), grey(51), 2},
			hover:   boxLook{grey(99), grey(77), 2},
			pressed: boxLook{grey(99), grey(77), 2},
		},
		panel:            color.Black,
		tab:              grey(32),
		title:            grey(40),
		progressFill:     grey(119),
		markPending:      grey(122),
		markReached:      grey(32),
		loadingFill:      grey(177),
		arrows:           [4]color.Color{color.NRGBA{0, 0, 0, 96}, color.NRGBA{0, 0, 0, 128}, color.NRGBA{0, 0, 0, 160}, color.NRGBA{}},
		arrowColor:       color.White,
		dotColor:         color.White,
		highlight:        color.NRGBA{255, 255, 255, 40},
		checklistHover:   color.NRGBA{255, 255, 255, 24},
		checklistCurrent: color.NRGBA{255, 255, 255, 40},
		done:             color.NRGBA{110, 200, 120, 255},
		failed:           color.NRGBA{230, 90, 80, 255},
		checkFill:        grey(119),
		checkEdge:        color.White,
		checkHover:       grey(140),
		checkInk:         color.White,
	}
}
