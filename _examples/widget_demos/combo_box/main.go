// Combo buttons, a tab each. List: list combo buttons, each under a label
// telling how wide its list opens. Content: a combo button opening content
// of the game's own, check boxes. Choice: a select combo button, whose
// content offers choices and whose button shows the one chosen.
package main

import (
	"fmt"
	"image/color"
	"log"

	"github.com/ebitenui/ebitenui/_examples/internal/fonts"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/themes"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

// game is what Ebitengine runs.
type game struct {
	ui *ebitenui.UI
}

func main() {
	// load images for button states: idle, hover, and pressed
	buttonImage := loadButtonImage()

	// load button text font
	face := fonts.Regular(20)

	tabs := []struct {
		label string
		page  func(*widget.ButtonImage, *text.Face) *widget.Container
	}{
		{"List", listPage},
		{"Content", contentPage},
		{"Choice", choicePage},
	}
	pageTabs := make([]*widget.TabBookTab, len(tabs))
	for i, t := range tabs {
		pageTabs[i] = page(t.label, t.page(buttonImage, &face))
	}
	book := widget.NewTabBook(
		widget.TabBookOpts.Tabs(pageTabs...),
		widget.TabBookOpts.ContainerOpts(widget.ContainerOpts.WidgetOpts(widget.Opts.LayoutData(widget.AnchorLayoutData{
			StretchHorizontal: true, StretchVertical: true,
		}))),
	)

	// construct a new container that serves as the root of the UI hierarchy
	rootContainer := widget.NewContainer(
		// the container will use a plain color as its background
		widget.ContainerOpts.BackgroundImage(image.NewNineSliceColor(color.NRGBA{0x13, 0x1a, 0x22, 0xff})),

		// the container will use an anchor layout to layout its single child widget
		widget.ContainerOpts.Layout(widget.NewAnchorLayout()),
	)
	rootContainer.AddChild(book)

	// construct the UI, its tabs and the content's check boxes in the theme's look
	ui := ebitenui.UI{
		KeyFocus:     true,
		ManageCursor: true,
		Container:    rootContainer,
		PrimaryTheme: themes.GetBasicDarkTheme(),
	}

	// Ebiten setup
	ebiten.SetWindowSize(480, 560)
	ebiten.SetWindowTitle("Ebiten UI - Combo buttons")

	g := game{
		ui: &ui,
	}

	// run Ebiten main loop
	err := ebiten.RunGame(&g)
	if err != nil {
		log.Println(err)
	}
}

// page is a tab labeled label showing contents at its top, centered.
func page(label string, contents *widget.Container) *widget.TabBookTab {
	tab := widget.NewTabBookTab(widget.TabBookTabOpts.Label(label),
		widget.TabBookTabOpts.ContainerOpts(widget.ContainerOpts.Layout(widget.NewAnchorLayout())))
	contents.GetWidget().LayoutData = widget.AnchorLayoutData{
		HorizontalPosition: widget.AnchorCenter,
		VerticalPosition:   widget.AnchorStart,
		Padding:            widget.NewInsetsSimple(30),
	}
	tab.AddChild(contents)
	return tab
}

// column is a page's widgets, one under the other.
func column() *widget.Container {
	return widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout(
		widget.RowLayoutOpts.Direction(widget.DirectionVertical),
		widget.RowLayoutOpts.Spacing(8),
	)))
}

// Layout implements Game.
func (g *game) Layout(outsideWidth int, outsideHeight int) (int, int) {
	return outsideWidth, outsideHeight
}

// Update implements Game.
func (g *game) Update() error {
	// update the UI
	g.ui.Update()

	if list, ok := g.ui.GetFocusedWidget().(*widget.ListComboButton); ok {
		// W and S move the focus in the focused list combo button's list,
		// B chooses the focused entry and F prints it, as a game's own keys
		// would.
		switch {
		case inpututil.IsKeyJustPressed(ebiten.KeyW):
			list.FocusPrevious()
		case inpututil.IsKeyJustPressed(ebiten.KeyS):
			list.FocusNext()
		case inpututil.IsKeyJustPressed(ebiten.KeyB):
			list.SelectFocused()
		case inpututil.IsKeyJustPressed(ebiten.KeyF):
			fmt.Println("Keys on:", list.FocusedEntry())
		}
	}
	return nil
}

// Draw implements Ebiten's Draw method.
func (g *game) Draw(screen *ebiten.Image) {
	// draw the UI onto the screen
	g.ui.Draw(screen)
}

func loadButtonImage() *widget.ButtonImage {
	idle := image.NewNineSliceColor(color.NRGBA{R: 170, G: 170, B: 180, A: 255})

	hover := image.NewNineSliceColor(color.NRGBA{R: 130, G: 130, B: 150, A: 255})

	pressed := image.NewNineSliceColor(color.NRGBA{R: 100, G: 100, B: 120, A: 255})

	return &widget.ButtonImage{
		Idle:    idle,
		Hover:   hover,
		Pressed: pressed,
	}
}
