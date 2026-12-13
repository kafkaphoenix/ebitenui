package main

import (
	"bytes"
	"fmt"
	"image/color"
	"log"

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
	// construct a new container that serves as the root of the UI hierarchy
	rootContainer := widget.NewContainer(
		// the container will use a plain color as its background
		widget.ContainerOpts.BackgroundImage(image.NewNineSliceColor(color.NRGBA{0x13, 0x1a, 0x22, 0xff})),

		// the container will lay out its sliders in a row, in its middle
		widget.ContainerOpts.Layout(widget.NewRowLayout(
			widget.RowLayoutOpts.Spacing(40),
			widget.RowLayoutOpts.Padding(widget.NewInsetsSimple(60)),
		)),
	)

	// construct a slider
	slider := widget.NewSlider(
		// Set the slider orientation - n/s vs e/w
		widget.SliderOpts.Orientation(widget.DirectionVertical),
		// Set the minimum and maximum value for the slider
		widget.SliderOpts.MinMax(0, 10),
		// Its largest value at the top, as a volume control's
		widget.SliderOpts.Inverted(),
		// Set the current value of the slider, without triggering a change event
		widget.SliderOpts.InitialCurrent(8),
		widget.SliderOpts.WidgetOpts(
			// Set the widget's dimensions
			widget.WidgetOpts.MinSize(6, 200),
		),
		widget.SliderOpts.Images(
			// Set the track images
			&widget.SliderTrackImage{
				Idle:  image.NewNineSliceColor(color.NRGBA{100, 100, 100, 255}),
				Hover: image.NewNineSliceColor(color.NRGBA{100, 100, 100, 255}),
			},
			// Set the handle images
			&widget.ButtonImage{
				Idle:    image.NewNineSliceColor(color.NRGBA{255, 100, 100, 255}),
				Hover:   image.NewNineSliceColor(color.NRGBA{255, 125, 125, 255}),
				Pressed: image.NewNineSliceColor(color.NRGBA{255, 160, 160, 255}),
			},
		),
		// Set the size of the handle
		widget.SliderOpts.FixedHandleSize(6),
		// Set the offset to display the track
		widget.SliderOpts.TrackOffset(0),
		// Set the size to move the handle
		widget.SliderOpts.PageSizeFunc(func() int {
			return 1
		}),
		// Set the callback to call when the slider value is changed
		widget.SliderOpts.ChangedHandler(func(args *widget.SliderChangedEventArgs) {
			fmt.Println(args.Current, "dragging", args.Dragging)
		}),
	)
	// add the slider as a child of the container
	rootContainer.AddChild(slider)

	// A slider with marks at some of its values, labeled or not, that
	// keeps to them: dragged, it takes the nearest, and its keys, a click
	// on its track and the wheel move it to the next.
	face := loadFont(14)
	marked := widget.NewSlider(
		widget.SliderOpts.MinMax(0, 100),
		widget.SliderOpts.InitialCurrent(50),
		widget.SliderOpts.WidgetOpts(widget.WidgetOpts.MinSize(200, 16),
			widget.WidgetOpts.LayoutData(widget.RowLayoutData{Position: widget.RowLayoutPositionCenter})),
		widget.SliderOpts.Images(
			&widget.SliderTrackImage{Idle: image.NewNineSliceColor(color.NRGBA{100, 100, 100, 255})},
			&widget.ButtonImage{
				Idle:    image.NewNineSliceColor(color.NRGBA{255, 100, 100, 255}),
				Hover:   image.NewNineSliceColor(color.NRGBA{255, 125, 125, 255}),
				Pressed: image.NewNineSliceColor(color.NRGBA{255, 160, 160, 255}),
			},
		),
		widget.SliderOpts.FixedHandleSize(8),
		widget.SliderOpts.Marks(
			widget.SliderMark{Value: 0, Label: "Off"},
			widget.SliderMark{Value: 25},
			widget.SliderMark{Value: 50, Label: "Half"},
			widget.SliderMark{Value: 75},
			widget.SliderMark{Value: 100, Label: "Full"},
		),
		widget.SliderOpts.MarkImage(image.NewNineSliceColor(color.NRGBA{180, 180, 180, 255})),
		widget.SliderOpts.MarkLabel(&face, color.White),
		widget.SliderOpts.SnapToMarks(),
		widget.SliderOpts.ChangedHandler(func(args *widget.SliderChangedEventArgs) {
			fmt.Println("marked", args.Current)
		}),
	)
	rootContainer.AddChild(marked)

	// construct the UI
	ui := ebitenui.UI{
		KeyFocus:     true,
		ManageCursor: true,
		Container:    rootContainer,
	}

	// Ebiten setup
	ebiten.SetWindowSize(400, 400)
	ebiten.SetWindowTitle("Ebiten UI - Slider")

	game := game{
		ui: &ui,
	}

	// run Ebiten main loop
	err := ebiten.RunGame(&game)
	if err != nil {
		log.Println(err)
	}
}

// loadFont loads the Go font at size.
func loadFont(size float64) text.Face {
	s, err := text.NewGoTextFaceSource(bytes.NewReader(goregular.TTF))
	if err != nil {
		log.Fatal(err)
	}
	return &text.GoTextFace{Source: s, Size: size}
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
