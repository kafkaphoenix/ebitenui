package main

import (
	"log"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/_examples/widget_demos/theming/tabs"
	"github.com/ebitenui/ebitenui/themes"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
)

// Game object used by ebiten.
type game struct {
	ui *ebitenui.UI
}

// The widgets in the basic themes, a tab each: dark, or light with the
// switch above the tabs.
func main() {
	lightTheme := themes.GetBasicLightTheme()
	darkTheme := themes.GetBasicDarkTheme()
	var ui *ebitenui.UI

	// construct a new container that serves as the root of the UI hierarchy:
	// the switch, then the tabs filling the rest
	rootContainer := widget.NewPanel(
		widget.ContainerOpts.Layout(widget.NewGridLayout(
			widget.GridLayoutOpts.Columns(1),
			widget.GridLayoutOpts.Stretch([]bool{true}, []bool{false, true}),
			widget.GridLayoutOpts.Padding(&widget.Insets{Top: 8}),
			widget.GridLayoutOpts.Spacing(0, 8),
		)),
	)
	top := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewAnchorLayout()))
	top.AddChild(widget.NewCheckbox(
		widget.CheckboxOpts.TextLabel("Light theme"),
		widget.CheckboxOpts.StateChangedHandler(func(args *widget.CheckboxChangedEventArgs) {
			ui.PrimaryTheme = darkTheme
			if args.State == widget.Checked {
				ui.PrimaryTheme = lightTheme
			}
		}),
		widget.CheckboxOpts.WidgetOpts(widget.Opts.LayoutData(widget.AnchorLayoutData{HorizontalPosition: widget.AnchorCenter})),
	))
	rootContainer.AddChild(top)

	tabList := []*widget.TabBookTab{
		tabs.NewButtonTab(),
		tabs.NewLabelTab(),
		tabs.NewTextInputTab(),
		tabs.NewTextAreaTab(),
		tabs.NewProgressBarTab(),
		tabs.NewSliderTab(),
		tabs.NewListTab(),
		tabs.NewSelectTab(),
		tabs.NewCheckboxTab(),
		tabs.NewKnobTab(),
		tabs.NewPromptTab(),
		tabs.NewTableTab(),
	}

	tabBook := widget.NewTabBook(
		// Set the current Tabs.
		widget.TabBookOpts.Tabs(tabList...),
	)

	rootContainer.AddChild(tabBook)
	// construct the UI
	ui = &ebitenui.UI{
		KeyFocus:     true,
		ManageCursor: true,
		Container:    rootContainer,
		PrimaryTheme: darkTheme,
	}

	// Ebiten setup
	ebiten.SetWindowSize(950, 400) // its tabs scroll in their bar
	ebiten.SetWindowTitle("Ebiten UI - Theming")

	game := game{ui: ui}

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
