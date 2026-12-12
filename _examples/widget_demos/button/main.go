package main

import (
	"bytes"
	"fmt"
	"image/color"
	"log"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/themes"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"golang.org/x/image/font/gofont/goregular"
)

// Buttons, a tab each. Text: a button with a text, which B clicks and G
// holds, F clicking the focused button, a switch each click turns on or
// off, and three calling attention, a click giving it up. Graphic: buttons
// with an icon after or before their text.
// Mask: round buttons that take only presses on their shape. Image:
// buttons with an image for a label.
func main() {
	g := &game{}
	tabs := []struct {
		label string
		page  func() (*widget.Container, *widget.Button)
	}{
		{"Text", textPage},
		{"Graphic", graphicPage},
		{"Mask", maskPage},
		{"Image", imagePage},
	}
	pageTabs := make([]*widget.TabBookTab, len(tabs))
	buttons := map[*widget.TabBookTab]*widget.Button{}
	for i, t := range tabs {
		contents, button := t.page()
		pageTabs[i] = page(t.label, contents)
		buttons[pageTabs[i]] = button
	}
	g.btn = buttons[pageTabs[0]]
	book := widget.NewTabBook(
		widget.TabBookOpts.Tabs(pageTabs...),
		widget.TabBookOpts.TabSelectedHandler(func(args *widget.TabBookTabSelectedEventArgs) {
			g.btn = buttons[args.Tab] // the keys act on the shown tab's button
		}),
		widget.TabBookOpts.ContainerOpts(widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.AnchorLayoutData{
			StretchHorizontal: true, StretchVertical: true,
		}))),
	)
	root := widget.NewContainer(
		widget.ContainerOpts.BackgroundImage(image.NewNineSliceColor(color.NRGBA{0x13, 0x1a, 0x22, 0xff})),
		widget.ContainerOpts.Layout(widget.NewAnchorLayout()),
	)
	root.AddChild(book)

	// construct the UI, its tabs in the theme's look
	g.ui = &ebitenui.UI{
		KeyFocus:     true,
		ManageCursor: true,
		Container:    root,
		PrimaryTheme: themes.GetBasicDarkTheme(),
	}

	// Ebiten setup
	ebiten.SetWindowSize(440, 560)
	ebiten.SetWindowTitle("Ebiten UI - Buttons")

	// run Ebiten main loop
	if err := ebiten.RunGame(g); err != nil {
		log.Println(err)
	}
}

// page is a tab labeled label showing contents, stretched over it.
func page(label string, contents *widget.Container) *widget.TabBookTab {
	tab := widget.NewTabBookTab(widget.TabBookTabOpts.Label(label),
		widget.TabBookTabOpts.ContainerOpts(widget.ContainerOpts.Layout(widget.NewAnchorLayout())))
	contents.GetWidget().LayoutData = widget.AnchorLayoutData{StretchHorizontal: true, StretchVertical: true}
	tab.AddChild(contents)
	return tab
}

// Game object used by ebiten: the UI, and the shown tab's button the keys
// act on, nil for none.
type game struct {
	ui  *ebitenui.UI
	btn *widget.Button
}

// Layout implements Game.
func (g *game) Layout(outsideWidth int, outsideHeight int) (int, int) {
	return outsideWidth, outsideHeight
}

// Update implements Game.
func (g *game) Update() error {
	// update the UI
	g.ui.Update()
	if g.btn != nil && inpututil.IsKeyJustPressed(ebiten.KeyB) {
		g.btn.Click()
	}

	// Test that you can call Click on the focused widget.
	if inpututil.IsKeyJustPressed(ebiten.KeyF) {
		if btn, ok := g.ui.GetFocusedWidget().(*widget.Button); ok {
			btn.Click()
		}
	}

	if g.btn != nil && inpututil.IsKeyJustPressed(ebiten.KeyG) {
		g.btn.Press()
	} else if g.btn != nil && inpututil.IsKeyJustReleased(ebiten.KeyG) {
		g.btn.Release()
	}

	return nil
}

// Draw implements Ebiten's Draw method.
func (g *game) Draw(screen *ebiten.Image) {
	// draw the UI onto the screen
	g.ui.Draw(screen)
}

func loadButtonImage() (*widget.ButtonImage, error) {

	idle := image.NewBorderedNineSliceColor(color.NRGBA{R: 170, G: 170, B: 180, A: 255}, color.NRGBA{90, 90, 90, 255}, 3)

	hover := image.NewBorderedNineSliceColor(color.NRGBA{R: 130, G: 130, B: 150, A: 255}, color.NRGBA{70, 70, 70, 255}, 3)

	pressed := image.NewAdvancedNineSliceColor(color.NRGBA{R: 130, G: 130, B: 150, A: 255}, image.NewBorder(3, 2, 2, 2, color.NRGBA{70, 70, 70, 255}))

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
		return nil, fmt.Errorf("Error loading font: %w", err)
	}

	return &text.GoTextFace{
		Source: s,
		Size:   size,
	}, nil
}
