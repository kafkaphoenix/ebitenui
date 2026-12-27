// Context menus, a tab each. Context menu: a button whose menu opens on a
// right click, a long press, the context-menu key (or Shift+F10) or a
// gamepad's Menu button. Menu bar: File and Edit open their menus below
// them on a click, a tap, Enter or a gamepad's A, the focus on the first
// entry (ebitenui.UI.OpenContextMenu); the line under the bar tells what
// was chosen. Both take their looks from the theme.
package main

import (
	"fmt"
	"log"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/themes"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
)

// game is what Ebitengine runs.
type game struct {
	ui   *ebitenui.UI
	quit bool
}

func main() {
	g := &game{}

	// the UI first: the menu bar's buttons open their menus in it
	theme := themes.GetBasicDarkTheme()
	g.ui = &ebitenui.UI{
		KeyFocus:     true,
		GamepadFocus: true,
		ManageCursor: true,
		PrimaryTheme: theme,
	}

	book := widget.NewTabBook(
		widget.TabBookOpts.Tabs(
			page("Context menu", contextMenuPage(), widget.AnchorCenter),
			page("Menu bar", menuBarPage(g.ui, theme, func() { g.quit = true }), widget.AnchorStart),
		),
		widget.TabBookOpts.ContainerOpts(widget.ContainerOpts.WidgetOpts(widget.Opts.LayoutData(widget.AnchorLayoutData{
			StretchHorizontal: true, StretchVertical: true,
		}))),
	)
	g.ui.Container = widget.NewContainer(widget.ContainerOpts.Layout(widget.NewAnchorLayout()))
	g.ui.Container.AddChild(book)

	// Ebiten setup
	ebiten.SetWindowSize(480, 400)
	ebiten.SetWindowTitle("Ebiten UI - Context menus")

	// run Ebiten main loop
	if err := ebiten.RunGame(g); err != nil {
		log.Println(err)
	}
}

// page is a tab labeled label showing contents across its width, at its
// top or in its middle.
func page(label string, contents *widget.Container, v widget.Anchor) *widget.TabBookTab {
	tab := widget.NewTabBookTab(widget.TabBookTabOpts.Label(label),
		widget.TabBookTabOpts.ContainerOpts(widget.ContainerOpts.Layout(widget.NewAnchorLayout())))
	contents.GetWidget().LayoutData = widget.AnchorLayoutData{
		HorizontalPosition: widget.AnchorCenter,
		VerticalPosition:   v,
		StretchHorizontal:  v == widget.AnchorStart,
	}
	tab.AddChild(contents)
	return tab
}

// contextMenuPage is a button with a context menu of five options.
func contextMenuPage() *widget.Container {
	contextMenu := widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewRowLayout(widget.RowLayoutOpts.Direction(widget.DirectionVertical))),
	)
	for i := 1; i < 6; i++ {
		contextMenu.AddChild(widget.NewButton(
			widget.ButtonOpts.TextLabel(fmt.Sprintf("Option %d", i)),
			widget.ButtonOpts.TextPadding(widget.NewInsetsSimple(5)),
			widget.ButtonOpts.WidgetOpts(widget.Opts.LayoutData(widget.RowLayoutData{Stretch: true})),

			// add a handler that reacts to clicking the button; the menu
			// closes on the click by itself (Opts.ContextMenuCloseMode), and
			// ui.CloseContextMenu() closes it from code
			widget.ButtonOpts.ClickedHandler(func(*widget.ButtonClickedEventArgs) {
				fmt.Printf("Option %d clicked\n", i)
			}),
		))
	}

	contents := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewAnchorLayout()))
	contents.AddChild(widget.NewButton(
		widget.ButtonOpts.WidgetOpts(
			widget.Opts.LayoutData(widget.AnchorLayoutData{
				HorizontalPosition: widget.AnchorCenter,
				VerticalPosition:   widget.AnchorCenter,
			}),
			// add the context menu to the button
			widget.Opts.ContextMenu(contextMenu),
		),
		widget.ButtonOpts.TextLabel("Right click or hold me"),
		widget.ButtonOpts.TextPadding(&widget.Insets{Left: 30, Right: 30, Top: 5, Bottom: 5}),
		widget.ButtonOpts.ClickedHandler(func(*widget.ButtonClickedEventArgs) {
			fmt.Println("button clicked")
		}),
	))
	return contents
}

// Layout implements Game.
func (g *game) Layout(outsideWidth int, outsideHeight int) (int, int) {
	return outsideWidth, outsideHeight
}

// Update implements Game.
func (g *game) Update() error {
	if g.quit {
		return ebiten.Termination
	}
	// update the UI
	g.ui.Update()
	return nil
}

// Draw implements Ebiten's Draw method.
func (g *game) Draw(screen *ebiten.Image) {
	// draw the UI onto the screen
	g.ui.Draw(screen)
}
