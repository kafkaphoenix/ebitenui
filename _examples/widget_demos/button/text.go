package main

import (
	"fmt"
	"image/color"

	"github.com/ebitenui/ebitenui/_examples/internal/fonts"

	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"
)

func textPage() (*widget.Container, *widget.Button) {
	// load images for button states: idle, hover, and pressed.
	buttonImage := loadButtonImage()

	// load button text font.
	face := fonts.Regular(20)

	// construct a new container that serves as the root of the UI hierarchy.
	rootContainer := widget.NewContainer(
		// the container will use a plain color as its background.
		widget.ContainerOpts.BackgroundImage(image.NewNineSliceColor(color.NRGBA{0x13, 0x1a, 0x22, 0xff})),

		// the container will use an anchor layout to layout its single child widget.
		widget.ContainerOpts.Layout(widget.NewAnchorLayout()),
	)

	var button *widget.Button
	// construct a button.
	button = widget.NewButton(
		// set general widget options
		widget.ButtonOpts.WidgetOpts(
			// instruct the container's anchor layout to center the button both horizontally and vertically.
			widget.Opts.LayoutData(widget.AnchorLayoutData{
				HorizontalPosition: widget.AnchorCenter,
				VerticalPosition:   widget.AnchorCenter,
			}),
			widget.Opts.MouseButtonLongPressedHandler(func(args *widget.MouseButtonLongPressedEventArgs) {
				fmt.Println("Long Press button ", args)
			}),
		),
		// specify the images to use.
		widget.ButtonOpts.Image(buttonImage),

		// specify the button's text, the font face, and the color.
		widget.ButtonOpts.Text("Hello, World!", &face, &widget.ButtonTextColor{
			Idle: color.NRGBA{0xdf, 0xf4, 0xff, 0xff},
		}),
		widget.ButtonOpts.TextProcessBBCode(false),
		// specify that the button's text needs some padding for correct display.
		widget.ButtonOpts.TextPadding(&widget.Insets{
			Left:   30,
			Right:  30,
			Top:    5,
			Bottom: 5,
		}),
		// Move the text down and right on press
		widget.ButtonOpts.PressedHandler(func(_ *widget.ButtonPressedEventArgs) {
			button.Text().SetPadding(&widget.Insets{Top: 1, Bottom: -1})
			button.GetWidget().CustomData = true
		}),
		// Move the text back to start on press released
		widget.ButtonOpts.ReleasedHandler(func(_ *widget.ButtonReleasedEventArgs) {
			button.Text().SetPadding(&widget.Insets{})
			button.GetWidget().CustomData = false
		}),

		// add a handler that reacts to clicking the button.
		widget.ButtonOpts.ClickedHandler(func(_ *widget.ButtonClickedEventArgs) {
			fmt.Println("button clicked")
		}),

		// add a handler that reacts to entering the button with the cursor
		widget.ButtonOpts.CursorEnteredHandler(func(args *widget.ButtonHoverEventArgs) {
			fmt.Println("cursor entered button: entered =", args.Entered, "offsetX =", args.OffsetX, "offsetY =", args.OffsetY)
			// If we moved the Text because we clicked on this button previously, move the text down and right
			if button.GetWidget().CustomData == true {
				button.Text().SetPadding(&widget.Insets{Top: 1, Bottom: -1})
			}
		}),

		// add a handler that reacts to entering the button with the cursor.
		widget.ButtonOpts.CursorEnteredHandler(func(args *widget.ButtonHoverEventArgs) {
			fmt.Println("cursor entered button: entered =", args.Entered, "offsetX =", args.OffsetX, "offsetY =", args.OffsetY)
		}),

		// add a handler that reacts to moving the cursor on the button.
		widget.ButtonOpts.CursorMovedHandler(func(args *widget.ButtonHoverEventArgs) {
			fmt.Println("cursor moved on button: entered =", args.Entered, "offsetX =", args.OffsetX, "offsetY =", args.OffsetY, "diffX =", args.DiffX, "diffY =", args.DiffY)
		}),

		// add a handler that reacts to exiting the button with the cursor.
		widget.ButtonOpts.CursorExitedHandler(func(args *widget.ButtonHoverEventArgs) {
			fmt.Println("cursor exited button: entered =", args.Entered, "offsetX =", args.OffsetX, "offsetY =", args.OffsetY)
			// Reset the Text inset if the cursor is no longer over the button
			button.Text().SetPadding(&widget.Insets{})
		}),

		// Indicate that this button should not be submitted when enter or space are pressed
		// widget.ButtonOpts.DisableDefaultKeys(),
	)

	// add the button as a child of the container.
	rootContainer.AddChild(button)

	// A switch, as a setting's: a click turns it on, shown pressed, and the
	// next off.
	rootContainer.AddChild(widget.NewButton(
		widget.ButtonOpts.Image(buttonImage),
		widget.ButtonOpts.Text("Music: off", &face, &widget.ButtonTextColor{Idle: color.NRGBA{0xdf, 0xf4, 0xff, 0xff}}),
		widget.ButtonOpts.TextPadding(&widget.Insets{Left: 30, Right: 30, Top: 5, Bottom: 5}),
		widget.ButtonOpts.ToggleMode(),
		widget.ButtonOpts.StateChangedHandler(func(args *widget.ButtonChangedEventArgs) {
			if args.State == widget.Checked {
				args.Button.SetText("Music: on")
			} else {
				args.Button.SetText("Music: off")
			}
		}),
		widget.ButtonOpts.WidgetOpts(widget.Opts.MinSize(160, 0), widget.Opts.LayoutData(widget.AnchorLayoutData{
			HorizontalPosition: widget.AnchorCenter, Padding: widget.NewInsetsSimple(30),
		})),
	))

	// Buttons calling the player's eye, one in each attention style: a
	// pulsing border, the text's color turning gold and back, a band of
	// light sweeping across. A click on one gives it up, as a reward
	// claimed would, saying so; another click calls again.
	calling := widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewRowLayout(
			widget.RowLayoutOpts.Direction(widget.DirectionVertical), widget.RowLayoutOpts.Spacing(12))),
		widget.ContainerOpts.WidgetOpts(widget.Opts.LayoutData(widget.AnchorLayoutData{
			HorizontalPosition: widget.AnchorCenter, VerticalPosition: widget.AnchorEnd,
			Padding: widget.NewInsetsSimple(30),
		})),
	)
	for _, a := range []struct {
		label string
		style widget.ButtonAttention
	}{
		{"Pulse", widget.ButtonAttentionPulse},
		{"Color", widget.ButtonAttentionColor},
		{"Sweep", widget.ButtonAttentionSweep},
	} {
		calling.AddChild(widget.NewButton(
			widget.ButtonOpts.Image(buttonImage),
			widget.ButtonOpts.Text(a.label, &face, &widget.ButtonTextColor{Idle: color.NRGBA{0xdf, 0xf4, 0xff, 0xff}}),
			widget.ButtonOpts.TextPadding(&widget.Insets{Left: 30, Right: 30, Top: 5, Bottom: 5}),
			widget.ButtonOpts.Attention(a.style),
			widget.ButtonOpts.WidgetOpts(widget.Opts.MinSize(160, 0)),
			widget.ButtonOpts.ClickedHandler(func(args *widget.ButtonClickedEventArgs) {
				if args.Button.Attention() == widget.ButtonAttentionNone {
					args.Button.SetAttention(a.style)
					args.Button.SetText(a.label)
					return
				}
				args.Button.SetAttention(widget.ButtonAttentionNone)
				args.Button.SetText(a.label + ": claimed")
			}),
		))
	}
	rootContainer.AddChild(calling)

	// construct the UI.
	return rootContainer, button
}
