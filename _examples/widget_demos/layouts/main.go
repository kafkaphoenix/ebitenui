// The layouts, a tab each: a container laying its children out with an
// AnchorLayout, a GridLayout, a RowLayout or a StackedLayout.
package main

import (
	"log"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/_examples/internal/look"
	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/themes"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
)

func main() {
	book := widget.NewTabBook(
		widget.TabBookOpts.Tabs(
			page("Anchor", anchorPage()),
			page("Grid", gridPage()),
			page("Row", rowPage()),
			page("Stacked", stackedPage()),
		),
		widget.TabBookOpts.ContainerOpts(widget.ContainerOpts.WidgetOpts(widget.Opts.LayoutData(widget.AnchorLayoutData{
			StretchHorizontal: true, StretchVertical: true,
		}))),
	)
	root := widget.NewContainer(
		widget.ContainerOpts.BackgroundImage(image.NewNineSliceColor(look.Backdrop)),
		widget.ContainerOpts.Layout(widget.NewAnchorLayout()),
	)
	root.AddChild(book)

	// construct the UI, its tabs in the theme's look
	g := &game{ui: &ebitenui.UI{
		KeyFocus:     true,
		ManageCursor: true,
		Container:    root,
		PrimaryTheme: themes.GetBasicDarkTheme(),
	}}

	// Ebiten setup
	ebiten.SetWindowSize(640, 520)
	ebiten.SetWindowTitle("Ebiten UI - Layouts")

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

// Game object used by ebiten.
type game struct {
	ui *ebitenui.UI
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
