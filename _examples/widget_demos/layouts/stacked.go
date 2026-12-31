package main

import (
	"fmt"
	"image/color"

	"github.com/ebitenui/ebitenui/_examples/internal/fonts"
	"github.com/ebitenui/ebitenui/_examples/internal/look"

	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"
)

// stackedPage is a StackedLayout: its children one over the other, a
// button hidden under another on top, which alone takes the clicks.
func stackedPage() *widget.Container {
	// the images of each button in each state, in shades of a color
	topImage := look.Button(look.Gray)
	underneathImage := look.Button(color.NRGBA{10, 170, 180, 255})

	// load button text font
	face := fonts.Regular(20)

	// construct a new container that serves as the root of the UI hierarchy
	underneathContainer := widget.NewContainer(
		// the container will use an anchor layout to layout its single child widget
		widget.ContainerOpts.Layout(widget.NewAnchorLayout()),
	)

	// construct a underneathButton
	underneathButton := widget.NewButton(
		// set general widget options
		widget.ButtonOpts.WidgetOpts(
			// instruct the container's anchor layout to center the button both horizontally and vertically
			widget.Opts.LayoutData(widget.AnchorLayoutData{
				HorizontalPosition: widget.AnchorCenter,
				VerticalPosition:   widget.AnchorCenter,
			}),
		),

		// specify the images to use
		widget.ButtonOpts.Image(underneathImage),

		// specify the button's text, the font face, and the color
		widget.ButtonOpts.Text("Hidden", &face, &widget.ButtonTextColor{
			Idle: look.Text,
		}),

		// specify that the button's text needs some padding for correct display
		widget.ButtonOpts.TextPadding(&widget.Insets{
			Left:   50,
			Right:  50,
			Top:    5,
			Bottom: 5,
		}),

		// add a handler that reacts to clicking the button
		widget.ButtonOpts.ClickedHandler(func(_ *widget.ButtonClickedEventArgs) {
			fmt.Println("Bottom button clicked")
		}),
	)

	// add the button as a child of the container
	underneathContainer.AddChild(underneathButton)

	// construct a new container that serves as the root of the UI hierarchy
	onTopContainer := widget.NewContainer(
		// the container will use an anchor layout to layout its single child widget
		widget.ContainerOpts.Layout(widget.NewAnchorLayout()),
	)

	// construct a button
	onTopButton := widget.NewButton(
		// set general widget options
		widget.ButtonOpts.WidgetOpts(
			// instruct the container's anchor layout to center the button both horizontally and vertically
			widget.Opts.LayoutData(widget.AnchorLayoutData{
				HorizontalPosition: widget.AnchorCenter,
				VerticalPosition:   widget.AnchorCenter,
			}),
			widget.Opts.ElevateLayer(true),
		),

		// specify the images to use
		widget.ButtonOpts.Image(topImage),

		// specify the button's text, the font face, and the color
		widget.ButtonOpts.Text("Top Button", &face, &widget.ButtonTextColor{
			Idle: look.Text,
		}),

		// specify that the button's text needs some padding for correct display
		widget.ButtonOpts.TextPadding(&widget.Insets{
			Left:   5,
			Right:  5,
			Top:    5,
			Bottom: 5,
		}),

		// add a handler that reacts to clicking the button
		widget.ButtonOpts.ClickedHandler(func(_ *widget.ButtonClickedEventArgs) {
			fmt.Println("Top button clicked")
		}),
	)
	onTopContainer.AddChild(onTopButton)

	rootContainer := widget.NewContainer(
		// the container will use a plain color as its background
		widget.ContainerOpts.BackgroundImage(image.NewNineSliceColor(look.Backdrop)),
		widget.ContainerOpts.Layout(widget.NewStackedLayout(widget.StackedLayoutOpts.Padding(widget.NewInsetsSimple(25)))),
	)

	rootContainer.AddChild(underneathContainer)
	rootContainer.AddChild(onTopContainer)
	return rootContainer
}
