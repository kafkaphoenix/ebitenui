package main

import (
	"image/color"

	"github.com/ebitenui/ebitenui/_examples/internal/look"
	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"
)

// The Anchor layout is used to specify where to draw the elements within the container.
// This layout does not account for overlap as seen in this example where we have two widgets set to be centered in the parent.
// This is often used to align a widget or another container to the center of the parent container.
func anchorPage() *widget.Container {
	// construct a new container that serves as the root of the UI hierarchy
	rootContainer := widget.NewContainer(
		// the container will use a plain color as its background
		widget.ContainerOpts.BackgroundImage(image.NewNineSliceColor(look.Backdrop)),
		// the container will use an anchor layout to layout its single child widget
		widget.ContainerOpts.Layout(widget.NewAnchorLayout(
			// Set how much padding before displaying content
			widget.AnchorLayoutOpts.Padding(widget.NewInsetsSimple(30)),
		)),
	)

	innerContainer := widget.NewContainer(
		widget.ContainerOpts.BackgroundImage(image.NewNineSliceColor(color.NRGBA{255, 0, 0, 255})),
		widget.ContainerOpts.WidgetOpts(
			widget.Opts.LayoutData(widget.AnchorLayoutData{
				HorizontalPosition: widget.AnchorCenter,
				VerticalPosition:   widget.AnchorCenter,
				StretchHorizontal:  true,
				StretchVertical:    false,
				// How wide it can stretch
				MaxWidth: 400,
			}),
			widget.Opts.MinSize(100, 100),
		),
	)
	rootContainer.AddChild(innerContainer)

	innerContainer2 := widget.NewContainer(
		widget.ContainerOpts.BackgroundImage(image.NewNineSliceColor(color.NRGBA{0, 200, 255, 255})),
		widget.ContainerOpts.WidgetOpts(
			widget.Opts.LayoutData(widget.AnchorLayoutData{
				HorizontalPosition: widget.AnchorCenter,
				VerticalPosition:   widget.AnchorCenter,
				StretchHorizontal:  false,
				StretchVertical:    true,
			}),
			widget.Opts.MinSize(100, 100),
		),
	)
	rootContainer.AddChild(innerContainer2)
	return rootContainer
}
