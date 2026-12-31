package main

import (
	"fmt"
	"image/color"

	"github.com/ebitenui/ebitenui/_examples/internal/fonts"
	"github.com/ebitenui/ebitenui/_examples/internal/look"

	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"
)

func imagePage() (*widget.Container, *widget.Button) {
	// load images for button states: idle, hover, and pressed
	buttonImage := flatButtonImage()
	buttonIcon := loadButtonIcon()
	buttonDisabledIcon := loadDisabledButtonIcon()

	face := fonts.Regular(20)

	// construct a new container that serves as the root of the UI hierarchy
	rootContainer := widget.NewContainer(
		// the container will use a plain color as its background
		widget.ContainerOpts.BackgroundImage(image.NewNineSliceColor(look.Backdrop)),

		// the container will use an anchor layout to layout its single child widget
		widget.ContainerOpts.Layout(widget.NewAnchorLayout()),
	)

	// We can achieve a button with image instead of text by using a combination of
	// normal button (without text) and graphics widget.
	// We bundle them together using a stacked layout container.
	buttonStackedLayout := widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewStackedLayout()),
		// instruct the container's anchor layout to center the button both horizontally and vertically;
		// since our button is a 2-widget object, we add the anchor info to the wrapping container
		// instead of the button
		widget.ContainerOpts.WidgetOpts(widget.Opts.LayoutData(widget.AnchorLayoutData{
			HorizontalPosition: widget.AnchorCenter,
			VerticalPosition:   widget.AnchorCenter,
		})),
	)
	btnRL := widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewRowLayout(
			widget.RowLayoutOpts.Direction(widget.DirectionHorizontal),
		)),
	)

	btnIconG := widget.NewGraphic(
		widget.GraphicOpts.Images(&widget.GraphicImage{
			Idle:     buttonIcon,
			Disabled: buttonDisabledIcon,
		},
		),
	)
	btnTxt := widget.NewText(
		widget.TextOpts.Text("TXT", &face, color.White),
		widget.TextOpts.Position(widget.TextPositionCenter, widget.TextPositionCenter),
	)

	// construct a pressable button
	button := widget.NewButton(
		// specify the images to use
		widget.ButtonOpts.Image(buttonImage),

		// add a handler that reacts to clicking the button
		widget.ButtonOpts.ClickedHandler(func(_ *widget.ButtonClickedEventArgs) {
			fmt.Println("button clicked")
			btnIconG.GetWidget().Disabled = !btnIconG.GetWidget().Disabled
			if btnTxt.GetWidget().GetVisibility() == widget.VisibilityShow {
				btnTxt.GetWidget().SetVisibility(widget.VisibilityNone)
			} else {
				btnTxt.GetWidget().SetVisibility(widget.VisibilityShow)
			}
		}),
	)

	buttonStackedLayout.AddChild(button)

	// Put an image on top of the button, it will be centered.
	// If your image doesn't fit the button and there is no Y stretching support,
	// you may see a transparent rectangle inside the button.
	// To fix that, either use a separate button image (that can fit the image)
	// or add an appropriate stretching.
	btnRL.AddChild(
		btnIconG,
		btnTxt,
	)
	buttonStackedLayout.AddChild(
		btnRL,
	)

	// since our button is a multi-widget object, add its wrapping container
	rootContainer.AddChild(buttonStackedLayout)
	return rootContainer, nil
}

func flatButtonImage() *widget.ButtonImage {
	idle := image.NewNineSliceColor(color.RGBA{R: 170, G: 170, B: 180, A: 255})
	hover := image.NewNineSliceColor(color.RGBA{R: 130, G: 130, B: 150, A: 255})
	pressed := image.NewNineSliceColor(color.RGBA{R: 100, G: 100, B: 120, A: 255})

	return &widget.ButtonImage{
		Idle:    idle,
		Hover:   hover,
		Pressed: pressed,
	}
}
