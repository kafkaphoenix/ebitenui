package main

import (
	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/widget"
)

// menuBarPage is a menu bar across the top: File and Edit open their
// menus below them as they are clicked, tapped, or pressed by Enter or a
// gamepad's A (ui.OpenContextMenu), the focus on the first entry; Help is
// a button of its own. The line under the bar tells what was chosen; Quit
// calls quit. The bar and the menus take their looks from theme.
func menuBarPage(ui *ebitenui.UI, theme *widget.Theme, quit func()) *widget.Container {
	// The line under the bar, across the page, wrapped to it.
	chosen := widget.NewText(widget.TextOpts.TextLabel("Choose from the menus"),
		widget.TextOpts.Position(widget.TextPositionCenter, widget.TextPositionStart),
		widget.TextOpts.Overflow(widget.TextOverflowWrap),
		widget.TextOpts.Padding(&widget.Insets{Left: 20, Right: 20}),
		widget.TextOpts.WidgetOpts(widget.Opts.LayoutData(widget.RowLayoutData{Stretch: true})))
	tell := func(label string) { chosen.SetLabel(label) }

	bar := widget.NewContainer(
		widget.ContainerOpts.BackgroundImage(theme.PanelTheme.BackgroundImage),
		widget.ContainerOpts.Layout(widget.NewRowLayout(widget.RowLayoutOpts.Spacing(2))),
		widget.ContainerOpts.WidgetOpts(widget.Opts.LayoutData(widget.RowLayoutData{Stretch: true})),
	)
	for _, m := range []struct {
		label   string
		entries []string
	}{
		{"File", []string{"Save", "Load", "Quit"}},
		{"Edit", []string{"Undo", "Redo", "Cut", "Copy", "Paste"}},
	} {
		// The menu: its entries one under the other, as wide as the widest
		menu := widget.NewContainer(
			widget.ContainerOpts.BackgroundImage(theme.PanelTheme.BackgroundImage),
			widget.ContainerOpts.Layout(widget.NewRowLayout(
				widget.RowLayoutOpts.Direction(widget.DirectionVertical),
				widget.RowLayoutOpts.Padding(widget.NewInsetsSimple(4)),
				widget.RowLayoutOpts.Spacing(2),
			)),
			widget.ContainerOpts.WidgetOpts(widget.Opts.MinSize(120, 0)),
		)
		for _, e := range m.entries {
			menu.AddChild(widget.NewButton(
				widget.ButtonOpts.TextLabel(e),
				widget.ButtonOpts.TextPosition(widget.TextPositionStart, widget.TextPositionCenter),
				widget.ButtonOpts.TextPadding(&widget.Insets{Left: 12, Right: 24, Top: 4, Bottom: 4}),
				widget.ButtonOpts.WidgetOpts(widget.Opts.LayoutData(widget.RowLayoutData{Stretch: true})),
				widget.ButtonOpts.ClickedHandler(func(*widget.ButtonClickedEventArgs) {
					if e == "Quit" {
						quit()
					}
					tell(m.label + " > " + e)
				}),
			))
		}

		// The bar's button: its menu is its context menu, which a right
		// click opens too, and closes on a choice
		var open *widget.Button
		open = widget.NewButton(
			widget.ButtonOpts.TextLabel(m.label),
			widget.ButtonOpts.TextPadding(&widget.Insets{Left: 12, Right: 12, Top: 4, Bottom: 4}),
			widget.ButtonOpts.WidgetOpts(
				widget.Opts.ContextMenu(menu),
				widget.Opts.ContextMenuCloseMode(widget.WindowCloseClick),
			),
			widget.ButtonOpts.ClickedHandler(func(*widget.ButtonClickedEventArgs) { ui.OpenContextMenu(open) }),
		)
		bar.AddChild(open)
	}
	bar.AddChild(widget.NewButton(
		widget.ButtonOpts.TextLabel("Help"),
		widget.ButtonOpts.TextPadding(&widget.Insets{Left: 12, Right: 12, Top: 4, Bottom: 4}),
		widget.ButtonOpts.ClickedHandler(func(*widget.ButtonClickedEventArgs) {
			tell("Help: Tab or a gamepad moves along the bar, Enter or A opens a menu, Escape or B closes it")
		}),
	))

	contents := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout(
		widget.RowLayoutOpts.Direction(widget.DirectionVertical),
		widget.RowLayoutOpts.Spacing(30),
	)))
	contents.AddChild(bar, chosen)
	return contents
}
