package widget_test

import (
	"testing"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/uitest"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/matryer/is"
)

// heldWidget returns a 100 by 40 widget with a tooltip shown at once and a
// context menu.
func heldWidget() (*widget.Container, *widget.ToolTip) {
	tip := textTip("tip")
	menu := widget.NewContainer(widget.ContainerOpts.WidgetOpts(widget.Opts.MinSize(30, 20)))
	return widget.NewContainer(widget.ContainerOpts.WidgetOpts(widget.Opts.MinSize(100, 40),
		widget.Opts.ToolTip(tip), widget.Opts.ContextMenu(menu))), tip
}

// rightClick rests the pointer on w, then clicks its right button there.
func rightClick(drv *uitest.Driver, w widget.HasWidget) {
	drv.Cursor = center(w.GetWidget().Rect)
	drv.Frames(3)
	drv.Mouse[ebiten.MouseButtonRight] = true
	drv.Frames(1)
	drv.Mouse[ebiten.MouseButtonRight] = false
	drv.Frames(2)
}

// menuOpen reports whether w's context menu shows in ui.
func menuOpen(ui *ebitenui.UI, w widget.HasWidget) bool {
	m := w.GetWidget().ContextMenuWindow
	return m != nil && ui.IsWindowOpen(m)
}

// A widget held by another passes its events up to its UI as a
// container's child does: its tooltip shows and a right click opens its
// context menu, on a carousel's page, in a button, a scroll container or
// pane, as a list's entry or row, or in a combo button's open content.
func TestWidget_HeldByAnotherReachesItsUI(t *testing.T) {
	for name, hold := range map[string]func(w widget.PreferredSizeLocateableWidget) widget.PreferredSizeLocateableWidget{
		"container's child": func(w widget.PreferredSizeLocateableWidget) widget.PreferredSizeLocateableWidget {
			c := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewAnchorLayout()))
			c.AddChild(w)
			return c
		},
		"scroll container's content": func(w widget.PreferredSizeLocateableWidget) widget.PreferredSizeLocateableWidget {
			return widget.NewScrollContainer(widget.ScrollContainerOpts.Content(w))
		},
		"scroll pane's content": func(w widget.PreferredSizeLocateableWidget) widget.PreferredSizeLocateableWidget {
			return widget.NewScrollPane(widget.ScrollPaneOpts.Content(w))
		},
		"carousel's page": func(w widget.PreferredSizeLocateableWidget) widget.PreferredSizeLocateableWidget {
			return widget.NewCarousel(widget.CarouselOpts.Pages(w))
		},
		"button's content": func(w widget.PreferredSizeLocateableWidget) widget.PreferredSizeLocateableWidget {
			return widget.NewButton(widget.ButtonOpts.Content(w))
		},
		"list's entry": func(w widget.PreferredSizeLocateableWidget) widget.PreferredSizeLocateableWidget {
			return widget.NewList(widget.ListOpts.Entries([]any{"a"}),
				widget.ListOpts.EntryWidgetFunc(func(any) widget.PreferredSizeLocateableWidget { return w }))
		},
		"list's row": func(w widget.PreferredSizeLocateableWidget) widget.PreferredSizeLocateableWidget {
			return widget.NewList(widget.ListOpts.Entries([]any{"a"}),
				widget.ListOpts.EntryRows(func() widget.PreferredSizeLocateableWidget { return w }, func(widget.PreferredSizeLocateableWidget, any) {}))
		},
		"combo button's content": func(w widget.PreferredSizeLocateableWidget) widget.PreferredSizeLocateableWidget {
			c := widget.NewComboButton(widget.ComboButtonOpts.Content(w), widget.ComboButtonOpts.ButtonOpts(widget.ButtonOpts.Text("combo", nil, nil)))
			c.SetContentVisible(true)
			return c
		},
	} {
		t.Run(name, func(t *testing.T) {
			is := is.New(t)
			w, tip := heldWidget()
			ui, drv := column(t, hold(w))
			drv.Frames(2)
			is.True(!w.GetWidget().Rect.Empty()) // shown
			drv.Cursor = center(w.GetWidget().Rect)
			drv.Frames(3)
			is.True(ui.IsWindowOpen(tip.Window())) // its tooltip
			rightClick(drv, w)
			is.True(menuOpen(ui, w)) // its menu
		})
	}
}

// An entry's widget passes its events on to the list's UI once while the
// list shows it, and no more once the list drops it or makes the entry's
// widget anew; made again as the same widget, it passes them on once.
func TestList_AnEntryWidgetPassesItsEventsOnWhileShown(t *testing.T) {
	for name, tc := range map[string]struct {
		same   bool // the entry's widget func gives the same widget each time
		change func(l *widget.List)
		passed int
	}{
		"made again, the same widget": {true, func(l *widget.List) { l.UpdateEntry("a") }, 1},
		"made again, a new widget":    {false, func(l *widget.List) { l.UpdateEntry("a") }, 0},
		"dropped":                     {true, func(l *widget.List) { l.SetEntries([]any{}) }, 0},
	} {
		t.Run(name, func(t *testing.T) {
			is := is.New(t)
			first, _ := heldWidget()
			list := widget.NewList(widget.ListOpts.Entries([]any{"a"}),
				widget.ListOpts.EntryWidgetFunc(func(any) widget.PreferredSizeLocateableWidget {
					if tc.same || first.GetWidget().Rect.Empty() {
						return first
					}
					w, _ := heldWidget()
					return w
				}))
			ui, drv := column(t, list)
			drv.Frames(2)
			is.True(!first.GetWidget().Rect.Empty()) // shown
			tc.change(list)
			drv.Frames(2)
			passed := 0
			ui.Container.GetWidget().ContextMenuEvent.AddHandler(func(*widget.ContextMenuEventArgs) { passed++ })
			first.GetWidget().FireContextMenuEvent(first.GetWidget(), center(first.GetWidget().Rect))
			drv.Frames(1)
			is.Equal(passed, tc.passed)
		})
	}
}
