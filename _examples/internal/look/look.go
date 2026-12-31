// Package look gives the examples one look: the color behind their widgets,
// buttons in shades of a color, a list. The button and the list demos make
// theirs by hand, option by option.
package look

import (
	"image/color"

	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

// The examples' colors.
var (
	Backdrop = color.NRGBA{0x13, 0x1a, 0x22, 0xff} // behind the widgets
	Text     = color.NRGBA{0xdf, 0xf4, 0xff, 0xff} // a button's words
	Gray     = color.NRGBA{170, 170, 180, 255}     // a button, unless it shows a color of its own
	Field    = color.NRGBA{100, 100, 100, 255}     // what holds entries or text
)

// Button returns the images of a button of color c: c itself, darker under
// the pointer, darker still pressed and darkest disabled.
func Button(c color.NRGBA) *widget.ButtonImage {
	return &widget.ButtonImage{
		Idle:         image.NewNineSliceColor(c),
		Hover:        image.NewNineSliceColor(shade(c, 0.77)),
		Pressed:      image.NewNineSliceColor(shade(c, 0.6)),
		PressedHover: image.NewNineSliceColor(shade(c, 0.65)),
		Disabled:     image.NewNineSliceColor(shade(c, 0.47)),
	}
}

// shade returns c as bright as by times itself.
func shade(c color.NRGBA, by float64) color.NRGBA {
	dim := func(v uint8) uint8 { return uint8(float64(v) * by) }
	return color.NRGBA{dim(c.R), dim(c.G), dim(c.B), c.A}
}

// List returns the parameters of a list, its entries in face.
func List(face *text.Face) *widget.ListParams {
	field := image.NewNineSliceColor(Field)
	return &widget.ListParams{
		ScrollContainerImage: &widget.ScrollContainerImage{Idle: field, Disabled: field, Mask: field},
		Slider: &widget.SliderParams{
			TrackImage:    &widget.SliderTrackImage{Idle: field, Hover: field},
			HandleImage:   Button(Gray),
			MinHandleSize: new(5),
			TrackPadding:  widget.NewInsetsSimple(2),
		},
		EntryFace: face,
		EntryColor: &widget.ListEntryColor{
			Selected:                   color.White,
			Unselected:                 color.White,
			SelectedBackground:         color.NRGBA{130, 130, 200, 255},
			SelectedFocusedBackground:  color.NRGBA{130, 130, 170, 255},
			FocusedBackground:          Gray,
			DisabledUnselected:         Field,
			DisabledSelected:           Field,
			DisabledSelectedBackground: Field,
		},
		EntryTextPadding: widget.NewInsetsSimple(5),
	}
}
