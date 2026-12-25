// Moving the focus, a tab each. Gamepad: the arrow keys and a gamepad
// navigate the same way: the D-pad or the left stick moves through the
// list and the slider while they have the focus, and a gamepad moves the
// focus on past them; A activates, B or Escape goes back. A direction held
// repeats. On the name, A opens a keyboard to type with the gamepad. A
// checkbox has the arrow keys move the focus as the D-pad does
// (UI.DirectionKeysFocus), and one adds I, J, K and L to the directions, as
// a game's controls menu would rebind them (UI.Bindings).
// Manual links: buttons each told by hand where the focus goes from them,
// W, A, S, D, Q, E, Z and C moving it.
package main

import (
	"fmt"
	"log"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/input"
	"github.com/ebitenui/ebitenui/themes"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

func main() {
	g := &game{}
	stretch := widget.Opts.LayoutData(widget.RowLayoutData{Stretch: true})
	// A panel: the theme's background.
	root := widget.NewPanel(
		widget.ContainerOpts.Layout(widget.NewRowLayout(
			widget.RowLayoutOpts.Direction(widget.DirectionVertical),
			widget.RowLayoutOpts.Padding(widget.NewInsetsSimple(20)),
			widget.RowLayoutOpts.Spacing(12))))

	help := widget.NewText(widget.TextOpts.WidgetOpts(stretch), widget.TextOpts.MaxWidth(460))
	help.SetLabel("Arrow keys, or a gamepad's D-pad or left stick. A activates, B or Escape goes back.")
	status := widget.NewText(widget.TextOpts.WidgetOpts(stretch))
	label := func(e any) string { return e.(string) } // the entries are strings

	entries := make([]any, 30)
	for i := range entries {
		entries[i] = fmt.Sprintf("Save %d", i+1)
	}
	list := widget.NewList(
		widget.ListOpts.ContainerOpts(widget.ContainerOpts.WidgetOpts(
			widget.Opts.LayoutData(widget.RowLayoutData{Stretch: true, MaxHeight: 160}))),
		widget.ListOpts.Entries(entries),
		widget.ListOpts.HorizontalScrollbar(widget.ScrollbarNever),
		widget.ListOpts.EntryLabelFunc(label),
		widget.ListOpts.EntrySelectedHandler(func(args *widget.ListEntrySelectedEventArgs) {
			status.SetLabel("Loaded " + label(args.Entry))
		}),
	)
	slider := widget.NewSlider(
		widget.SliderOpts.WidgetOpts(stretch, widget.Opts.MinSize(0, 24)),
		widget.SliderOpts.MinMax(0, 100),
		widget.SliderOpts.InitialCurrent(50),
		widget.SliderOpts.PageSizeFunc(func() int { return 5 }),
		widget.SliderOpts.ChangedHandler(func(args *widget.SliderChangedEventArgs) {
			status.SetLabel(fmt.Sprintf("Volume %d", args.Current))
		}),
	)
	combo := widget.NewListComboButton(
		widget.ListComboButtonOpts.WidgetOpts(stretch),
		widget.ListComboButtonOpts.Entries([]any{"Easy", "Normal", "Hard"}),
		widget.ListComboButtonOpts.EntryLabelFunc(label, label),
		widget.ListComboButtonOpts.EntrySelectedHandler(func(args *widget.ListComboButtonEntrySelectedEventArgs) {
			status.SetLabel("Difficulty " + label(args.Entry))
		}),
	)
	// A gamepad's A on the name opens the on-screen keyboard.
	name := widget.NewTextInput(
		widget.TextInputOpts.WidgetOpts(stretch),
		widget.TextInputOpts.Placeholder("Name"),
		widget.TextInputOpts.SubmitHandler(func(args *widget.TextInputChangedEventArgs) {
			status.SetLabel("Hello, " + args.InputText)
		}),
	)
	subtitles := widget.NewCheckbox(
		widget.CheckboxOpts.TextLabel("Subtitles"),
		widget.CheckboxOpts.StateChangedHandler(func(args *widget.CheckboxChangedEventArgs) {
			status.SetLabel(fmt.Sprintf("Subtitles %v", args.State == widget.Checked))
		}),
	)
	var ui *ebitenui.UI
	arrows := widget.NewCheckbox(
		widget.CheckboxOpts.TextLabel("Arrow keys move the focus"),
		widget.CheckboxOpts.StateChangedHandler(func(args *widget.CheckboxChangedEventArgs) {
			ui.DirectionKeysFocus = args.State == widget.Checked
			status.SetLabel(fmt.Sprintf("Arrow keys move the focus %v", ui.DirectionKeysFocus))
		}),
	)
	// The directions on I, J, K and L too, by the UI's bindings; unticked,
	// the defaults again.
	rebind := widget.NewCheckbox(
		widget.CheckboxOpts.TextLabel("I, J, K and L as arrow keys"),
		widget.CheckboxOpts.StateChangedHandler(func(args *widget.CheckboxChangedEventArgs) {
			if args.State != widget.Checked {
				ui.Bindings = nil
				status.SetLabel("The arrow keys only")
				return
			}
			b := input.DefaultBindings()
			for c, k := range map[input.Command]ebiten.Key{
				input.CommandUp: ebiten.KeyI, input.CommandLeft: ebiten.KeyJ, input.CommandDown: ebiten.KeyK, input.CommandRight: ebiten.KeyL,
			} {
				b[c] = append(b[c], input.Key(k))
			}
			ui.Bindings = &b
			status.SetLabel("I, J, K and L as arrow keys too")
		}),
	)
	buttons := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout(widget.RowLayoutOpts.Spacing(12))))
	for _, name := range []string{"Play", "Quit"} {
		buttons.AddChild(widget.NewButton(
			widget.ButtonOpts.TextLabel(name),
			widget.ButtonOpts.ClickedHandler(func(*widget.ButtonClickedEventArgs) { status.SetLabel(name) }),
		))
	}
	root.AddChild(help, list, slider, combo, name, subtitles, arrows, rebind, buttons, status)

	backs := 0
	ui = &ebitenui.UI{
		KeyFocus:         true,
		ManageCursor:     true,
		Container:        tabsFor(g, root),
		PrimaryTheme:     themes.GetBasicDarkTheme(),
		GamepadFocus:     true,
		OnScreenKeyboard: widget.NewOnScreenKeyboard(), // the theme's keys and panel
		// Back no widget takes: a game closes its menu here.
		BackHandler: func() {
			backs++
			status.SetLabel(fmt.Sprintf("Back pressed: %d", backs))
		},
	}
	ui.SetFocusedWidget(list)

	ebiten.SetWindowSize(500, 640)
	ebiten.SetWindowTitle("Ebiten UI - Focus")
	g.ui = ui
	if err := ebiten.RunGame(g); err != nil {
		log.Println(err)
	}
}

type game struct {
	ui          *ebitenui.UI
	manualShown bool // the manual links tab shows: its keys move the focus
}

func (g *game) Update() error {
	g.ui.Update()
	if !g.manualShown {
		return nil
	}

	if inpututil.IsKeyJustPressed(ebiten.KeyW) {
		g.ui.ChangeFocus(widget.FocusNorth)
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyA) {
		g.ui.ChangeFocus(widget.FocusWest)
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyS) {
		g.ui.ChangeFocus(widget.FocusSouth)
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyD) {
		g.ui.ChangeFocus(widget.FocusEast)
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyQ) {
		g.ui.ChangeFocus(widget.FocusNorthwest)
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyE) {
		g.ui.ChangeFocus(widget.FocusNortheast)
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyZ) {
		g.ui.ChangeFocus(widget.FocusSouthwest)
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyC) {
		g.ui.ChangeFocus(widget.FocusSoutheast)
	}
	return nil
}

func (g *game) Draw(screen *ebiten.Image) { g.ui.Draw(screen) }

func (g *game) Layout(w, h int) (int, int) { return w, h }

// tabsFor puts the gamepad page and the manual links page in tabs, telling
// g which shows.
func tabsFor(g *game, gamepad widget.PreferredSizeLocateableWidget) *widget.Container {
	manual := page("Manual links", manualPage())
	book := widget.NewTabBook(
		widget.TabBookOpts.Tabs(page("Gamepad", gamepad), manual),
		widget.TabBookOpts.TabSelectedHandler(func(args *widget.TabBookTabSelectedEventArgs) {
			g.manualShown = args.Tab == manual
		}),
		widget.TabBookOpts.ContainerOpts(widget.ContainerOpts.WidgetOpts(widget.Opts.LayoutData(widget.AnchorLayoutData{
			StretchHorizontal: true, StretchVertical: true,
		}))),
	)
	root := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewAnchorLayout()))
	root.AddChild(book)
	return root
}

// page is a tab labeled label showing contents, stretched over it.
func page(label string, contents widget.PreferredSizeLocateableWidget) *widget.TabBookTab {
	tab := widget.NewTabBookTab(widget.TabBookTabOpts.Label(label),
		widget.TabBookTabOpts.ContainerOpts(widget.ContainerOpts.Layout(widget.NewAnchorLayout())))
	contents.GetWidget().LayoutData = widget.AnchorLayoutData{StretchHorizontal: true, StretchVertical: true}
	tab.AddChild(contents)
	return tab
}
