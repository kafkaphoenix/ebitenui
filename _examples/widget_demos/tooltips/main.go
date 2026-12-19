package main

import (
	"bytes"
	"fmt"
	img "image"
	"image/color"
	"log"
	"time"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"golang.org/x/image/font/gofont/goregular"
)

// Game object used by ebiten
type game struct {
	ui *ebitenui.UI
}

func main() {
	// load images for button states: idle, hover, and pressed
	buttonImage, _ := loadButtonImage()

	// load button text font
	face, _ := loadFont(20)

	tooltipContainer := widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewRowLayout(widget.RowLayoutOpts.Direction(widget.DirectionVertical))),
		widget.ContainerOpts.BackgroundImage(image.NewNineSliceColor(color.NRGBA{R: 170, G: 170, B: 230, A: 255})),
	)

	var button *widget.Button

	for i := 1; i < 6; i++ {
		iter := i
		Option1 := widget.NewText(
			widget.TextOpts.Position(widget.TextPositionCenter, widget.TextPositionCenter),
			widget.TextOpts.Text(fmt.Sprint("Label: ", iter), &face, color.White),
			widget.TextOpts.WidgetOpts(widget.Opts.MinSize(100, 0)),
		)
		tooltipContainer.AddChild(Option1)
	}

	// construct a new container that serves as the root of the UI hierarchy
	rootContainer := widget.NewContainer(
		// the container will use a plain color as its background
		widget.ContainerOpts.BackgroundImage(image.NewNineSliceColor(color.NRGBA{0x13, 0x1a, 0x22, 0xff})),

		widget.ContainerOpts.Layout(widget.NewRowLayout(
			widget.RowLayoutOpts.Direction(widget.DirectionVertical),
			widget.RowLayoutOpts.Spacing(30),
			widget.RowLayoutOpts.Padding(widget.NewInsetsSimple(30)),
		)),
	)

	// construct a button
	button = widget.NewButton(
		// set general widget options
		widget.ButtonOpts.WidgetOpts(
			// instruct the container's anchor layout to center the button both horizontally and vertically
			widget.Opts.LayoutData(widget.RowLayoutData{
				Position: widget.RowLayoutPositionCenter,
			}),
			widget.Opts.ToolTip(widget.NewToolTip(
				widget.ToolTipOpts.Content(tooltipContainer),
				// Shown once the pointer rests on the button half a second.
				widget.ToolTipOpts.Delay(500*time.Millisecond),
				widget.ToolTipOpts.Offset(img.Point{-5, 5}),
				widget.ToolTipOpts.Position(widget.ToolTipPositionWidget),
				// When the Position is set to ToolTipPositionWidget, you can configure where it opens with the optional parameters below
				// They will default to what you see below if you do not provide them
				widget.ToolTipOpts.AnchorOriginHorizontal(widget.AnchorEnd),
				widget.ToolTipOpts.AnchorOriginVertical(widget.AnchorEnd),
				widget.ToolTipOpts.ContentOriginHorizontal(widget.AnchorEnd),
				widget.ToolTipOpts.ContentOriginVertical(widget.AnchorStart),
			)),
		),

		// specify the images to use
		widget.ButtonOpts.Image(buttonImage),

		// specify the button's text, the font face, and the color
		widget.ButtonOpts.Text("Hover for tooltip #1 (after 0.5 s)", &face, &widget.ButtonTextColor{
			Idle: color.NRGBA{0xdf, 0xf4, 0xff, 0xff},
		}),

		// specify that the button's text needs some padding for correct display
		widget.ButtonOpts.TextPadding(&widget.Insets{
			Left:   30,
			Right:  30,
			Top:    5,
			Bottom: 5,
		}),

		// add a handler that reacts to clicking the button
		widget.ButtonOpts.ClickedHandler(func(args *widget.ButtonClickedEventArgs) {
			println("button clicked")
		}),
	)
	// How to show a tooltip: by the pointer, a finger or the focus.
	hintFace, _ := loadFont(14)
	rootContainer.AddChild(widget.NewText(
		widget.TextOpts.Text("Rest the pointer on a button or press it long with a finger. "+
			"Tab, the arrow keys or a gamepad's D-pad move the focus: the focused button shows its tooltip by itself.",
			&hintFace, color.White),
		widget.TextOpts.MaxWidth(340),
	))

	// add the button as a child of the container
	rootContainer.AddChild(button)

	// Use the NewTextToolTip convenience method to create the tooltip
	btn2ToolTip := widget.NewTextToolTip("Label: 1\nLabel: 2\nLabel: 3\nLabel: 4\nLabel: 5",
		&face, color.White,
		image.NewNineSliceColor(color.NRGBA{R: 170, G: 170, B: 230, A: 255}))

	// The NewTextToolTip defaults to follow the cursor
	// But every parameter is available to update after it has been created
	btn2ToolTip.Position = widget.ToolTipPositionCursorSticky

	// construct a button
	button2 := widget.NewButton(
		// set general widget options
		widget.ButtonOpts.WidgetOpts(
			// instruct the container's anchor layout to center the button both horizontally and vertically
			widget.Opts.LayoutData(widget.RowLayoutData{
				Position: widget.RowLayoutPositionCenter,
			}),
			widget.Opts.ToolTip(btn2ToolTip),
		),

		// specify the images to use
		widget.ButtonOpts.Image(buttonImage),

		// specify the button's text, the font face, and the color
		widget.ButtonOpts.Text("Hover for tooltip #2 (after 0.8 s)", &face, &widget.ButtonTextColor{
			Idle: color.NRGBA{0xdf, 0xf4, 0xff, 0xff},
		}),

		// specify that the button's text needs some padding for correct display
		widget.ButtonOpts.TextPadding(&widget.Insets{
			Left:   30,
			Right:  30,
			Top:    5,
			Bottom: 5,
		}),

		// add a handler that reacts to clicking the button
		widget.ButtonOpts.ClickedHandler(func(args *widget.ButtonClickedEventArgs) {
			println("button2 clicked")
		}),
	)
	// add the button2 as a child of the container
	rootContainer.AddChild(button2)

	// Use the NewTextToolTip convenience method to create the tooltip
	btn3ToolTip := widget.NewTextToolTip("This Tooltip uses\n'widget.ToolTipPositionAbsolute'\nto always appear at X: 200 / Y: 100!",
		&face, color.White,
		image.NewNineSliceColor(color.NRGBA{R: 170, G: 170, B: 230, A: 255}))

	// The NewTextToolTip defaults to follow the cursor
	// But every parameter is available to update after it has been created
	btn3ToolTip.Position = widget.ToolTipPositionAbsolute
	btn3ToolTip.Offset.X = 200
	btn3ToolTip.Offset.Y = 100
	btn3ToolTip.ContentOriginHorizontal = widget.AnchorCenter
	btn3ToolTip.ContentOriginVertical = widget.AnchorCenter
	btn3ToolTip.Delay = 0

	// construct a button
	button3 := widget.NewButton(
		// set general widget options
		widget.ButtonOpts.WidgetOpts(
			// instruct the container's anchor layout to center the button both horizontally and vertically
			widget.Opts.LayoutData(widget.RowLayoutData{
				Position: widget.RowLayoutPositionCenter,
			}),
			widget.Opts.ToolTip(btn3ToolTip),
		),

		// specify the images to use
		widget.ButtonOpts.Image(buttonImage),

		// specify the button's text, the font face, and the color
		widget.ButtonOpts.Text("Hover for tooltip #3 (at once)", &face, &widget.ButtonTextColor{
			Idle: color.NRGBA{0xdf, 0xf4, 0xff, 0xff},
		}),

		// specify that the button's text needs some padding for correct display
		widget.ButtonOpts.TextPadding(&widget.Insets{
			Left:   30,
			Right:  30,
			Top:    5,
			Bottom: 5,
		}),

		// add a handler that reacts to clicking the button
		widget.ButtonOpts.ClickedHandler(func(args *widget.ButtonClickedEventArgs) {
			println("button3 clicked")
		}),
	)
	// add the button2 as a child of the container
	rootContainer.AddChild(button3)

	// Use the NewTextToolTip convenience method to create the tooltip
	btn4ToolTip := widget.NewTextToolTip("This Tooltip uses\n'widget.ToolTipPositionScreen'\nto always appear center screen!",
		&face, color.White,
		image.NewNineSliceColor(color.NRGBA{R: 170, G: 170, B: 230, A: 255}))

	// The NewTextToolTip defaults to follow the cursor
	// But every parameter is available to update after it has been created
	btn4ToolTip.Position = widget.ToolTipPositionScreen
	btn4ToolTip.Offset.X = 0
	btn4ToolTip.Offset.Y = 0
	btn4ToolTip.ContentOriginHorizontal = widget.AnchorCenter
	btn4ToolTip.ContentOriginVertical = widget.AnchorCenter
	btn4ToolTip.AnchorOriginHorizontal = widget.AnchorCenter
	btn4ToolTip.AnchorOriginVertical = widget.AnchorCenter
	btn4ToolTip.Delay = 0

	// construct a button
	button4 := widget.NewButton(
		// set general widget options
		widget.ButtonOpts.WidgetOpts(
			// instruct the container's anchor layout to center the button both horizontally and vertically
			widget.Opts.LayoutData(widget.RowLayoutData{
				Position: widget.RowLayoutPositionCenter,
			}),
			widget.Opts.ToolTip(btn4ToolTip),
		),

		// specify the images to use
		widget.ButtonOpts.Image(buttonImage),

		// specify the button's text, the font face, and the color
		widget.ButtonOpts.Text("Hover for tooltip #4 (at once)", &face, &widget.ButtonTextColor{
			Idle: color.NRGBA{0xdf, 0xf4, 0xff, 0xff},
		}),

		// specify that the button's text needs some padding for correct display
		widget.ButtonOpts.TextPadding(&widget.Insets{
			Left:   30,
			Right:  30,
			Top:    5,
			Bottom: 5,
		}),

		// add a handler that reacts to clicking the button
		widget.ButtonOpts.ClickedHandler(func(args *widget.ButtonClickedEventArgs) {
			println("button4 clicked")
		}),
	)

	btn5_1ToolTip := widget.NewTextToolTip("Multiple ToolTip(1)!",
		&face, color.White,
		image.NewNineSliceColor(color.NRGBA{R: 170, G: 170, B: 230, A: 255}))

	// The NewTextToolTip defaults to follow the cursor
	// But every parameter is available to update after it has been created
	btn5_1ToolTip.Position = widget.ToolTipPositionWidget
	btn5_1ToolTip.Offset = img.Point{15, -45}
	btn5_1ToolTip.ContentOriginHorizontal = widget.AnchorEnd
	btn5_1ToolTip.ContentOriginVertical = widget.AnchorStart
	btn5_1ToolTip.AnchorOriginHorizontal = widget.AnchorCenter
	btn5_1ToolTip.AnchorOriginVertical = widget.AnchorCenter
	btn5_1ToolTip.Delay = 0

	btn5_2ToolTip := widget.NewTextToolTip("M(2)-Hover me!",
		&face, color.White,
		image.NewNineSliceColor(color.NRGBA{R: 170, G: 170, B: 230, A: 255}))

	// The NewTextToolTip defaults to follow the cursor
	// But every parameter is available to update after it has been created
	btn5_2ToolTip.Position = widget.ToolTipPositionWidget
	btn5_2ToolTip.Offset = img.Point{15, 15}
	btn5_2ToolTip.ContentOriginHorizontal = widget.AnchorEnd
	btn5_2ToolTip.ContentOriginVertical = widget.AnchorStart
	btn5_2ToolTip.AnchorOriginHorizontal = widget.AnchorCenter
	btn5_2ToolTip.AnchorOriginVertical = widget.AnchorCenter
	btn5_2ToolTip.Delay = 0
	btn5_2ToolTip.KeepOnHover = true

	button5 := widget.NewButton(
		// set general widget options
		widget.ButtonOpts.WidgetOpts(
			// instruct the container's anchor layout to center the button both horizontally and vertically
			widget.Opts.LayoutData(widget.RowLayoutData{
				Position: widget.RowLayoutPositionCenter,
			}),
			widget.Opts.ToolTip(btn5_1ToolTip, btn5_2ToolTip),
			//widget.Opts.ToolTip(btn5_1ToolTip),
		),

		// specify the images to use
		widget.ButtonOpts.Image(buttonImage),

		// specify the button's text, the font face, and the color
		widget.ButtonOpts.Text("Hover for tooltip #5 (at once)", &face, &widget.ButtonTextColor{
			Idle: color.NRGBA{0xdf, 0xf4, 0xff, 0xff},
		}),

		// specify that the button's text needs some padding for correct display
		widget.ButtonOpts.TextPadding(&widget.Insets{
			Left:   30,
			Right:  30,
			Top:    5,
			Bottom: 5,
		}),

		// add a handler that reacts to clicking the button
		widget.ButtonOpts.ClickedHandler(func(args *widget.ButtonClickedEventArgs) {
			println("button5 clicked")
		}),
	)

	// A disabled button shows no tooltip; this one's, with ShowOnDisabled,
	// tells why it is disabled.
	lockedToolTip := widget.NewTextToolTip("Unlocked at level 5",
		&face, color.White,
		image.NewNineSliceColor(color.NRGBA{R: 170, G: 170, B: 230, A: 255}))
	lockedToolTip.ShowOnDisabled = true
	locked := widget.NewButton(
		widget.ButtonOpts.WidgetOpts(
			widget.Opts.LayoutData(widget.RowLayoutData{
				Position: widget.RowLayoutPositionCenter,
			}),
			widget.Opts.ToolTip(lockedToolTip),
		),
		widget.ButtonOpts.Image(buttonImage),
		widget.ButtonOpts.Text("Locked: hover for why", &face, &widget.ButtonTextColor{
			Idle:     color.NRGBA{0xdf, 0xf4, 0xff, 0xff},
			Disabled: color.NRGBA{0x8a, 0x93, 0x9b, 0xff},
		}),
		widget.ButtonOpts.TextPadding(&widget.Insets{
			Left:   30,
			Right:  30,
			Top:    5,
			Bottom: 5,
		}),
	)
	locked.GetWidget().Disabled = true

	// add the button2 as a child of the container
	rootContainer.AddChild(
		button4,
		button5,
		locked,
	)

	// construct the UI
	ui := ebitenui.UI{
		KeyFocus:     true,
		GamepadFocus: true,
		ManageCursor: true,
		Container:    rootContainer,
	}

	// Ebiten setup
	ebiten.SetWindowSize(400, 590)
	ebiten.SetWindowTitle("Ebiten UI - Tooltips")

	game := game{
		ui: &ui,
	}

	// run Ebiten main loop
	err := ebiten.RunGame(&game)
	if err != nil {
		log.Println(err)
	}
}

// Layout implements Game.
func (g *game) Layout(outsideWidth int, outsideHeight int) (int, int) {
	return outsideWidth, outsideHeight
}

// Update implements Game.
func (g *game) Update() error {
	// update the UI
	g.ui.Update()
	return nil
}

// Draw implements Ebiten's Draw method.
func (g *game) Draw(screen *ebiten.Image) {
	// draw the UI onto the screen
	g.ui.Draw(screen)
}

func loadButtonImage() (*widget.ButtonImage, error) {
	idle := image.NewNineSliceColor(color.NRGBA{R: 170, G: 170, B: 180, A: 255})

	hover := image.NewNineSliceColor(color.NRGBA{R: 130, G: 130, B: 150, A: 255})

	pressed := image.NewNineSliceColor(color.NRGBA{R: 100, G: 100, B: 120, A: 255})

	disabled := image.NewNineSliceColor(color.NRGBA{R: 80, G: 80, B: 90, A: 255})

	return &widget.ButtonImage{
		Idle:     idle,
		Hover:    hover,
		Pressed:  pressed,
		Disabled: disabled,
	}, nil
}

func loadFont(size float64) (text.Face, error) {
	s, err := text.NewGoTextFaceSource(bytes.NewReader(goregular.TTF))
	if err != nil {
		log.Fatal(err)
		return nil, fmt.Errorf("loadFont: %w", err)
	}

	return &text.GoTextFace{
		Source: s,
		Size:   size,
	}, nil
}
