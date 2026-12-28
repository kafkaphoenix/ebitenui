package main

import (
	"image/color"

	"github.com/ebitenui/ebitenui/_examples/internal/look"
	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"
)

// The Grid Layout is built to position children in rows and columns.
// For relative sizes that follow the container when it is resized, use:
// widget.GridLayoutOpts.Columns(3),
// widget.GridLayoutOpts.Weights([]float64{20, 50, 30}, nil),
// This allocates 20%, 50%, and 30% of the available width after padding and
// spacing. Row weights can be supplied as the second argument. A zero weight
// keeps the preferred size; unspecified weights use the stretch settings.
func gridPage() *widget.Container {
	// construct a new container that serves as the root of the UI hierarchy
	rootContainer := widget.NewContainer(
		// the container will use a plain color as its background
		widget.ContainerOpts.BackgroundImage(image.NewNineSliceColor(look.Backdrop)),
		// the container will use an anchor layout to layout its single child widget
		widget.ContainerOpts.Layout(widget.NewGridLayout(
			// Define number of columns in the grid
			widget.GridLayoutOpts.Columns(2),
			// Define how much padding to inset the child content
			widget.GridLayoutOpts.Padding(widget.NewInsetsSimple(30)),
			// Define how far apart the rows and columns should be
			widget.GridLayoutOpts.Spacing(20, 10),
			// DefaultStretch values will be used when extra columns/rows are used
			// out of the ones defined on the normal Stretch
			widget.GridLayoutOpts.DefaultStretch(false, true),
			// Define how to stretch the rows and columns.
			widget.GridLayoutOpts.Stretch([]bool{true}, []bool{false}),
		)),
	)

	innerContainer1 := widget.NewContainer(
		widget.ContainerOpts.BackgroundImage(image.NewNineSliceColor(color.NRGBA{255, 0, 0, 255})),
		widget.ContainerOpts.WidgetOpts(
			widget.Opts.MinSize(50, 50),
		),
	)

	innerContainer2 := widget.NewContainer(
		widget.ContainerOpts.BackgroundImage(image.NewNineSliceColor(color.NRGBA{0, 255, 0, 255})),
		widget.ContainerOpts.WidgetOpts(
			widget.Opts.MinSize(50, 50),
		),
	)

	innerContainer3 := widget.NewContainer(
		widget.ContainerOpts.BackgroundImage(image.NewNineSliceColor(color.NRGBA{0, 0, 255, 255})),
		widget.ContainerOpts.WidgetOpts(
			// The widget in this cell has a MaxHeight and MaxWidth less than the
			// Size of the grid cell so it will use the Position fields below to
			// Determine where the widget should be displayed within that grid cell.
			widget.Opts.LayoutData(widget.GridLayoutData{
				HorizontalPosition: widget.GridLayoutPositionCenter,
				VerticalPosition:   widget.GridLayoutPositionCenter,
				MaxWidth:           100,
				MaxHeight:          100,
			}),
			widget.Opts.MinSize(50, 50),
		),
	)

	innerContainer4 := widget.NewContainer(
		widget.ContainerOpts.BackgroundImage(image.NewNineSliceColor(color.NRGBA{0, 255, 255, 255})),
		widget.ContainerOpts.WidgetOpts(
			widget.Opts.MinSize(50, 50),
		),
	)

	rootContainer.AddChild(
		innerContainer1,
		innerContainer2,
		innerContainer3,
		innerContainer4,
	)
	return rootContainer
}
