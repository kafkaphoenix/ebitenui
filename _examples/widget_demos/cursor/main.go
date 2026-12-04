package main

import (
	"bytes"
	"embed"
	"image"
	"image/color"
	"log"

	"github.com/ebitenui/ebitenui"
	e_image "github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/input"
	"github.com/ebitenui/ebitenui/themes"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"

	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"golang.org/x/image/font/gofont/goregular"
)

//go:embed assets
var embeddedAssets embed.FS

// Game object used by ebiten
type game struct {
	ui *ebitenui.UI
}

// Cursors, a tab each. Shapes: a button showing the game's own cursors
// as it is hovered and pressed, opening a window whose edges show resize
// cursors, its text wrapped or cut as it is resized narrower. Updater: a
// cursor updater gives the pointer, the mouse and the arrow keys moving
// it and Space clicking, while that tab shows.
func main() {
	// load images for button states: idle, hover, and pressed
	buttonImage, _ := loadButtonImage()

	// load button text font
	face, _ := loadFont(20)

	ui := ebitenui.UI{KeyFocus: true, ManageCursor: true}
	// construct a new container that serves as the root of the UI hierarchy
	rootContainer := widget.NewContainer(
		// the container will use a plain color as its background
		widget.ContainerOpts.BackgroundImage(e_image.NewNineSliceColor(color.NRGBA{0x13, 0x1a, 0x22, 0xff})),

		// the container will use an anchor layout to layout its single child widget
		widget.ContainerOpts.Layout(widget.NewAnchorLayout()),
	)

	winContainer := widget.NewContainer(
		// the container will use a plain color as its background
		widget.ContainerOpts.BackgroundImage(e_image.NewNineSliceColor(color.NRGBA{155, 155, 0, 255})),

		// the container lays its texts out one under the other, as wide as the window
		widget.ContainerOpts.Layout(widget.NewRowLayout(
			widget.RowLayoutOpts.Direction(widget.DirectionVertical),
			widget.RowLayoutOpts.Spacing(10),
			widget.RowLayoutOpts.Padding(widget.NewInsetsSimple(6)),
		)),
	)
	// The same text twice, as wide as the window: resized narrower, the
	// first wraps its lines (TextOverflowWrap), the second cuts them short
	// with "…" (TextOverflowEllipsis), showing a line whole as it is
	// hovered.
	const help = "Click outside to close.\nResizable.\nUses the system cursor for E/W.\nUses a custom cursor for N/S."
	for _, o := range []widget.TextOverflow{widget.TextOverflowWrap, widget.TextOverflowEllipsis} {
		winContainer.AddChild(widget.NewText(
			widget.TextOpts.Text(help, &face, color.White),
			widget.TextOpts.Overflow(o),
			widget.TextOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.RowLayoutData{Stretch: true})),
		))
	}

	win := widget.NewWindow(widget.WindowOpts.CloseMode(widget.WindowCloseClickOut), widget.WindowOpts.Contents(winContainer), widget.WindowOpts.Resizeable())

	// construct a button
	button := widget.NewButton(
		// set general widget options
		widget.ButtonOpts.WidgetOpts(
			// instruct the container's anchor layout to center the button both horizontally and vertically
			widget.WidgetOpts.LayoutData(widget.AnchorLayoutData{
				HorizontalPosition: widget.AnchorCenter,
				VerticalPosition:   widget.AnchorCenter,
			}),
			widget.WidgetOpts.CursorHovered("buttonHover"),
			widget.WidgetOpts.CursorPressed("buttonPressed"),
		),

		// specify the images to use
		widget.ButtonOpts.Image(buttonImage),

		// specify the button's text, the font face, and the color
		widget.ButtonOpts.Text("Hello, World!", &face, &widget.ButtonTextColor{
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
			win.SetLocation(image.Rect(50, 50, 350, 290))
			ui.AddWindow(win)
		}),
	)

	// add the button as a child of the container
	rootContainer.AddChild(button)

	// construct the UI
	// The shapes as a tab, the updater's another, in the theme's look: the
	// updater gives the pointer only while its tab shows.
	updater, updated := CreateUpdater(), page("Updater", updaterPage())
	book := widget.NewTabBook(
		widget.TabBookOpts.Tabs(page("Shapes", rootContainer), updated),
		widget.TabBookOpts.TabSelectedHandler(func(args *widget.TabBookTabSelectedEventArgs) {
			ui.CursorUpdater = nil
			if args.Tab == updated {
				ui.CursorUpdater = updater
			}
		}),
		widget.TabBookOpts.ContainerOpts(widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.AnchorLayoutData{
			StretchHorizontal: true, StretchVertical: true,
		}))),
	)
	tabs := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewAnchorLayout()))
	tabs.AddChild(book)
	ui.Container = tabs
	ui.PrimaryTheme = themes.GetBasicDarkTheme()

	// Ebiten setup
	ebiten.SetWindowSize(440, 440)
	ebiten.SetWindowTitle("Ebiten UI - Cursor Shape")

	game := game{
		ui: &ui,
	}

	// Set the main cursor used within the application
	ui.Input().SetCursorImage(input.CursorDefault, loadNormalCursorImage(), image.Point{})

	// Set the custom hover image
	ui.Input().SetCursorImage("buttonHover", loadHoverCursorImage(), image.Point{})

	ui.Input().SetCursorImage("buttonPressed", loadPressedCursorImage(), image.Point{})

	// Set the NS resize cursor with an offset so that it shows up a little above the cursor point
	ui.Input().SetCursorImage(input.CursorNSResize, loadNSCursorImage(), image.Point{0, -6})

	// The UI sets the cursor (ManageCursor); without it, the game would.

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
	idle := e_image.NewNineSliceColor(color.NRGBA{R: 170, G: 170, B: 180, A: 255})

	hover := e_image.NewNineSliceColor(color.NRGBA{R: 130, G: 130, B: 150, A: 255})

	pressed := e_image.NewNineSliceColor(color.NRGBA{R: 100, G: 100, B: 120, A: 255})

	return &widget.ButtonImage{
		Idle:    idle,
		Hover:   hover,
		Pressed: pressed,
	}, nil
}

func loadFont(size float64) (text.Face, error) {
	s, err := text.NewGoTextFaceSource(bytes.NewReader(goregular.TTF))
	if err != nil {
		log.Fatal(err)
		return nil, err
	}

	return &text.GoTextFace{
		Source: s,
		Size:   size,
	}, nil
}

func loadNormalCursorImage() *ebiten.Image {
	f, err := embeddedAssets.Open("assets/cursor.png")
	if err != nil {
		return nil
	}
	defer f.Close()
	i, _, _ := ebitenutil.NewImageFromReader(f)
	return ebiten.NewImageFromImage(i.SubImage(image.Rect(0, 0, 16, 16)))
}

func loadNSCursorImage() *ebiten.Image {
	f, err := embeddedAssets.Open("assets/cursor.png")
	if err != nil {
		return nil
	}
	defer f.Close()
	i, _, _ := ebitenutil.NewImageFromReader(f)
	return ebiten.NewImageFromImage(i.SubImage(image.Rect(0, 16, 16, 32)))
}

func loadHoverCursorImage() *ebiten.Image {
	f, err := embeddedAssets.Open("assets/cursor.png")
	if err != nil {
		return nil
	}
	defer f.Close()
	i, _, _ := ebitenutil.NewImageFromReader(f)
	return ebiten.NewImageFromImage(i.SubImage(image.Rect(16, 0, 32, 16)))
}

func loadPressedCursorImage() *ebiten.Image {
	f, err := embeddedAssets.Open("assets/cursor.png")
	if err != nil {
		return nil
	}
	defer f.Close()
	i, _, _ := ebitenutil.NewImageFromReader(f)
	return ebiten.NewImageFromImage(i.SubImage(image.Rect(32, 0, 48, 16)))
}

// page is a tab labeled label showing contents, stretched over it.
func page(label string, contents *widget.Container) *widget.TabBookTab {
	tab := widget.NewTabBookTab(widget.TabBookTabOpts.Label(label),
		widget.TabBookTabOpts.ContainerOpts(widget.ContainerOpts.Layout(widget.NewAnchorLayout())))
	contents.GetWidget().LayoutData = widget.AnchorLayoutData{StretchHorizontal: true, StretchVertical: true}
	tab.AddChild(contents)
	return tab
}
