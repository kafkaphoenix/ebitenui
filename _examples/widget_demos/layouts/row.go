package main

import (
	"image/color"

	"github.com/ebitenui/ebitenui/_examples/internal/look"
	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"
)

// The Row Layout is built to position children in a row or column based on their preferred size.
func rowPage() *widget.Container {
	// construct a new container that serves as the root of the UI hierarchy
	rootContainer := widget.NewContainer(
		// the container will use a plain color as its background
		widget.ContainerOpts.BackgroundImage(image.NewNineSliceColor(look.Backdrop)),
		// the container will use an anchor layout to layout its single child widget
		widget.ContainerOpts.Layout(widget.NewRowLayout(
			// Which direction to layout children
			widget.RowLayoutOpts.Direction(widget.DirectionVertical),
			// Set how much padding before displaying content
			widget.RowLayoutOpts.Padding(widget.NewInsetsSimple(30)),
			// Set how far apart to space the children
			widget.RowLayoutOpts.Spacing(15),
		)),
	)

	innerContainer1 := widget.NewContainer(
		widget.ContainerOpts.BackgroundImage(image.NewNineSliceColor(color.NRGBA{255, 0, 0, 255})),
		widget.ContainerOpts.WidgetOpts(
			widget.Opts.LayoutData(widget.RowLayoutData{
				// Specify where within the row or column this element should be positioned.
				Position: widget.RowLayoutPositionStart,
				// Should this widget be stretched across the row or column
				Stretch: false,
				// How wide can this element grow to (override preferred widget size)
				MaxWidth: 100,
				// How tall can this element grow to (override preferred widget size)
				MaxHeight: 100,
			}),
			widget.Opts.MinSize(50, 50),
		),
	)
	rootContainer.AddChild(innerContainer1)

	innerContainer2 := widget.NewContainer(
		widget.ContainerOpts.BackgroundImage(image.NewNineSliceColor(color.NRGBA{0, 255, 0, 255})),
		widget.ContainerOpts.WidgetOpts(
			widget.Opts.LayoutData(widget.RowLayoutData{
				// Specify where within the row or column this element should be positioned.
				Position: widget.RowLayoutPositionCenter,
				// Should this widget be stretched across the row or column
				Stretch: true,
				// How wide can this element grow to (override preferred widget size)
				MaxWidth: 200,
				// How tall can this element grow to (override preferred widget size)
				MaxHeight: 100,
			}),
			widget.Opts.MinSize(50, 50),
		),
	)
	rootContainer.AddChild(innerContainer2)

	innerContainer3 := widget.NewContainer(
		widget.ContainerOpts.BackgroundImage(image.NewNineSliceColor(color.NRGBA{0, 0, 255, 255})),
		widget.ContainerOpts.WidgetOpts(
			widget.Opts.LayoutData(widget.RowLayoutData{
				// Specify where within the row or column this element should be positioned.
				Position: widget.RowLayoutPositionEnd,
				// Should this widget be stretched across the row or column
				Stretch: true,
				// How wide can this element grow to (override preferred widget size)
				MaxWidth: 400,
				// How tall can this element grow to (override preferred widget size)
				MaxHeight: 100,
			}),
			widget.Opts.MinSize(50, 50),
		),
	)
	rootContainer.AddChild(innerContainer3)

	innerContainer4 := widget.NewContainer(
		widget.ContainerOpts.BackgroundImage(image.NewNineSliceColor(color.NRGBA{255, 200, 0, 255})),
		widget.ContainerOpts.WidgetOpts(
			widget.Opts.LayoutData(widget.RowLayoutData{
				Stretch: true,
				// Take the room the others leave in the column, less than the preferred size or more
				Fill: true,
			}),
			widget.Opts.MinSize(50, 50),
		),
	)
	rootContainer.AddChild(innerContainer4)
	return rootContainer
}
