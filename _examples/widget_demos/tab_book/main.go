// A tab book of four tabs, one disabled. Tab reaches its tabs' buttons;
// while it holds the focus, Ctrl+Tab and Ctrl+PageDown, or a gamepad's
// right shoulder button, show the tab after, and Ctrl+Shift+Tab and
// Ctrl+PageUp, or the left shoulder button, the one before, past the
// disabled one. R, G and B show a tab as the game would.
package main

import (
	"flag"
	"image"
	"image/color"
	"log"

	"github.com/ebitenui/ebitenui/_examples/internal/fonts"

	"github.com/ebitenui/ebitenui"
	e_image "github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

// game is what Ebitengine runs.
type game struct {
	UI       ebitenui.UI
	TabRed   *widget.TabBookTab
	TabGreen *widget.TabBookTab
	TabBlue  *widget.TabBookTab
	TabBook  *widget.TabBook
}

// Where the tab buttons run: go run . -tabs left.
var tabs = flag.String("tabs", "top", "where the tab buttons run: top, bottom, left or right")

func main() {
	flag.Parse()
	position := map[string]widget.TabPosition{
		"top": widget.TabPositionTop, "bottom": widget.TabPositionBottom,
		"left": widget.TabPositionLeft, "right": widget.TabPositionRight,
	}[*tabs]
	g := game{}

	// load images for button states: idle, hover, and pressed
	buttonImage := loadButtonImage()

	// load text font
	face := fonts.Regular(16)

	// construct a new container that serves as the root of the UI hierarchy
	rootContainer := widget.NewContainer(
		// the container will use a plain color as its background
		widget.ContainerOpts.BackgroundImage(e_image.NewNineSliceColor(color.NRGBA{0x13, 0x1a, 0x22, 0xff})),

		// the container will use an anchor layout to layout its single child widget
		widget.ContainerOpts.Layout(widget.NewAnchorLayout()),
	)

	// Create the first tab
	// A TabBookTab is a labeled container. The text here is what will show up in the tab button
	g.TabRed = widget.NewTabBookTab(
		widget.TabBookTabOpts.Label("Red Tab"),
		widget.TabBookTabOpts.ContainerOpts(
			widget.ContainerOpts.BackgroundImage(e_image.NewNineSliceColor(color.NRGBA{255, 0, 0, 255})),
			widget.ContainerOpts.Layout(widget.NewAnchorLayout()),
		),
	)

	redBtn := widget.NewText(
		widget.TextOpts.Text("Red Tab Button\nPress 'R' to select this tab.", &face, color.White),
		widget.TextOpts.WidgetOpts(widget.Opts.LayoutData(widget.AnchorLayoutData{
			HorizontalPosition: widget.AnchorCenter,
			VerticalPosition:   widget.AnchorCenter,
		})),
	)
	g.TabRed.AddChild(redBtn)

	g.TabGreen = widget.NewTabBookTab(
		widget.TabBookTabOpts.Label("Green Tab"),
		widget.TabBookTabOpts.ContainerOpts(
			widget.ContainerOpts.BackgroundImage(e_image.NewNineSliceColor(color.NRGBA{0, 255, 0, 0xff})),
			widget.ContainerOpts.Layout(widget.NewAnchorLayout()),
		),
	)
	greenBtn := widget.NewText(
		widget.TextOpts.Text("Green Tab Button\nThis is configured as the initial tab.\nPress 'G' to select this tab.", &face, color.Black),
		widget.TextOpts.Position(widget.TextPositionCenter, widget.TextPositionCenter),
		widget.TextOpts.WidgetOpts(widget.Opts.LayoutData(widget.AnchorLayoutData{
			HorizontalPosition: widget.AnchorCenter,
			VerticalPosition:   widget.AnchorCenter,
		})),
	)
	g.TabGreen.AddChild(greenBtn)

	blueImage := ebiten.NewImage(10, 10)
	blueImage.Fill(color.NRGBA{0, 0, 255, 255})

	g.TabBlue = widget.NewTabBookTab(
		widget.TabBookTabOpts.Label("Blue Tab, with an icon"),
		widget.TabBookTabOpts.Image(&widget.GraphicImage{
			Idle:     blueImage,
			Disabled: blueImage,
			Pressed:  blueImage,
			Hover:    blueImage,
		}),
		widget.TabBookTabOpts.ContainerOpts(
			widget.ContainerOpts.BackgroundImage(e_image.NewNineSliceColor(color.NRGBA{0, 0, 255, 0xff})),
			widget.ContainerOpts.Layout(widget.NewRowLayout(
				widget.RowLayoutOpts.Direction(widget.DirectionVertical),
				widget.RowLayoutOpts.Spacing(5),
			)),
		),
	)
	blueBtn1 := widget.NewText(
		widget.TextOpts.Text("Blue Tab Button 1", &face, color.White),
		widget.TextOpts.WidgetOpts(widget.Opts.LayoutData(widget.RowLayoutData{
			Position: widget.RowLayoutPositionCenter,
		})),
	)
	g.TabBlue.AddChild(blueBtn1)
	blueBtn2 := widget.NewText(
		widget.TextOpts.Text("Press 'B' to select this tab.", &face, color.White),
		widget.TextOpts.WidgetOpts(widget.Opts.LayoutData(widget.RowLayoutData{
			Position: widget.RowLayoutPositionCenter,
		})),
	)
	g.TabBlue.AddChild(blueBtn2)

	tabDisabled := widget.NewTabBookTab(
		widget.TabBookTabOpts.Label("Disabled Tab"),
		widget.TabBookTabOpts.ContainerOpts(
			widget.ContainerOpts.BackgroundImage(e_image.NewNineSliceColor(color.NRGBA{R: 80, G: 80, B: 140, A: 255})),
		),
	)
	tabDisabled.Disabled = true
	g.TabBook = widget.NewTabBook(
		widget.TabBookOpts.TabButtonImage(buttonImage),
		widget.TabBookOpts.TabButtonText(&face, &widget.ButtonTextColor{Idle: color.White, Disabled: color.White}),
		widget.TabBookOpts.TabButtonSpacing(5),
		widget.TabBookOpts.ContentPadding(widget.NewInsetsSimple(5)),
		widget.TabBookOpts.ContentSpacing(10),
		widget.TabBookOpts.TabButtonMinSize(&image.Point{98, 40}),
		widget.TabBookOpts.TabPosition(position),
		widget.TabBookOpts.ContainerOpts(
			widget.ContainerOpts.WidgetOpts(widget.Opts.LayoutData(widget.AnchorLayoutData{
				StretchHorizontal:  true,
				StretchVertical:    true,
				HorizontalPosition: widget.AnchorCenter,
				VerticalPosition:   widget.AnchorCenter,
			}),
			),
		),

		widget.TabBookOpts.Tabs(tabDisabled, g.TabRed, g.TabGreen, g.TabBlue),

		// Set the Initial Tab
		widget.TabBookOpts.InitialTab(g.TabGreen),
	)
	// add the tabBook as a child of the container
	rootContainer.AddChild(g.TabBook)

	// construct the UI
	g.UI = ebitenui.UI{
		KeyFocus:     true,
		GamepadFocus: true,
		ManageCursor: true,
		Container:    rootContainer,
	}

	// Ebiten setup
	ebiten.SetWindowSize(400, 400)
	ebiten.SetWindowTitle("Ebiten UI - Tabbook")

	// run Ebiten main loop
	err := ebiten.RunGame(&g)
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
	g.UI.Update()
	if inpututil.IsKeyJustPressed(ebiten.KeyR) {
		g.TabBook.SetTab(g.TabRed)
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyG) {
		g.TabBook.SetTab(g.TabGreen)
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyB) {
		g.TabBook.SetTab(g.TabBlue)
	}

	// Test that you can call Click on the focused widget.
	if inpututil.IsKeyJustPressed(ebiten.KeyC) {
		if btn, ok := g.UI.GetFocusedWidget().(*widget.Button); ok {
			btn.Click()
		}
	}
	return nil
}

// Draw implements Ebiten's Draw method.
func (g *game) Draw(screen *ebiten.Image) {
	// draw the UI onto the screen
	g.UI.Draw(screen)
}

func loadButtonImage() *widget.ButtonImage {
	idle := e_image.NewNineSliceColor(color.NRGBA{R: 170, G: 170, B: 180, A: 255})

	hover := e_image.NewNineSliceColor(color.NRGBA{R: 130, G: 130, B: 150, A: 255})

	pressed := e_image.NewNineSliceColor(color.NRGBA{R: 100, G: 100, B: 120, A: 255})

	pressedHover := e_image.NewNineSliceColor(color.NRGBA{R: 110, G: 110, B: 110, A: 255})

	disabled := e_image.NewNineSliceColor(color.NRGBA{R: 80, G: 80, B: 140, A: 255})

	return &widget.ButtonImage{
		Idle:         idle,
		Hover:        hover,
		Pressed:      pressed,
		PressedHover: pressedHover,
		Disabled:     disabled,
	}
}
