// Combo buttons, a tab each. List: list combo buttons, each under a label
// telling how wide its list opens. Content: a combo button opening content
// of the game's own, check boxes. Choice: a select combo button, whose
// content offers choices and whose button shows the one chosen.
package main

import (
	"fmt"
	"log"

	"github.com/ebitenui/ebitenui/_examples/internal/fonts"
	"github.com/ebitenui/ebitenui/_examples/internal/look"
	"github.com/ebitenui/ebitenui/_examples/internal/page"

	"github.com/ebitenui/ebitenui"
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
	// the images of a button in each state, in shades of gray
	buttonImage := look.Button(look.Gray)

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
	// each page at its tab's top, centered
	pageTabs := make([]*widget.TabBookTab, len(tabs))
	for i, t := range tabs {
		pageTabs[i] = page.At(t.label, t.page(buttonImage, &face), widget.AnchorLayoutData{
			HorizontalPosition: widget.AnchorCenter,
			VerticalPosition:   widget.AnchorStart,
			Padding:            widget.NewInsetsSimple(30),
		})
	}

	// construct the UI, its tabs and the content's check boxes in the theme's look
	ui := ebitenui.UI{
		KeyFocus:     true,
		ManageCursor: true,
		Container:    page.Book(widget.TabBookOpts.Tabs(pageTabs...)),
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
