package widget_test

import (
	"image"
	"strconv"
	"testing"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/uitest"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/matryer/is"
)

// tabsBook returns a tab book of n tabs, at most 300 pixels wide, in the
// dark theme's UI, its tabs 98 pixels wide, drawn a frame.
func tabsBook(t *testing.T, n int) (*widget.TabBook, []*widget.TabBookTab, *ebitenui.UI, *uitest.Driver) {
	t.Helper()
	tabs := labeledTabs(n)
	tb := narrowBook(tabs)
	ui, drv := column(t, tb)
	return tb, tabs, ui, drv
}

// labeledTabs returns n tabs labeled "Tab 1" on.
func labeledTabs(n int) []*widget.TabBookTab {
	tabs := make([]*widget.TabBookTab, n)
	for i := range tabs {
		tabs[i] = widget.NewTabBookTab(widget.TabBookTabOpts.Label("Tab " + strconv.Itoa(i+1)))
	}
	return tabs
}

// narrowBook returns a tab book of tabs at most 300 pixels wide, in a row.
func narrowBook(tabs []*widget.TabBookTab) *widget.TabBook {
	return widget.NewTabBook(widget.TabBookOpts.Tabs(tabs...), widget.TabBookOpts.ContainerOpts(
		widget.ContainerOpts.WidgetOpts(widget.Opts.LayoutData(widget.RowLayoutData{Stretch: true, MaxWidth: 300}))))
}

// Tabs wider than their tab book show the arrows from its first frame, the
// left one faded: fitted as the tab book is placed, before it draws.
func TestTabBook_ArrowsFromTheFirstFrame(t *testing.T) {
	is := is.New(t)
	var (
		tb    *widget.TabBook
		prev  image.Rectangle // the left arrow's, shown, as the tab drew
		faded bool
	)
	tabs := labeledTabs(8)
	tabs[0].AddChild(&recordingWidget{simpleWidget: newSimpleWidget(10, 10, nil), drew: func() {
		if w := tb.Arrows()[0].GetWidget(); w.IsVisible() {
			prev, faded = w.Rect, w.Disabled
		}
	}})
	tb = narrowBook(tabs)
	column(t, tb) // its first frame

	is.True(!prev.Empty() && prev.Max.X <= tb.TabView().ViewRect().Min.X) // at the view's left
	is.True(faded)                                                        // at the start
	is.True(!relayoutAsked(tb)())                                         // for good: the next frame lays nothing out
}

// Tabs wider than their tab book scroll in their bar between two arrows:
// a press on one scrolls them its way, the arrow faded at their end, as
// does the wheel, and a tab chosen or a button focused scrolls into view.
// Tabs that fit show no arrows.
func TestTabBook_TabsOverflow(t *testing.T) {
	is := is.New(t)
	tb, tabs, ui, drv := tabsBook(t, 8)
	prev, next := tb.Arrows()[0].GetWidget(), tb.Arrows()[1].GetWidget()
	view := tb.TabView()
	is.True(prev.IsVisible() && next.IsVisible())
	is.True(view.ViewRect().Dx() < tb.BtnContainer().GetWidget().Rect.Dx())
	is.True(prev.Rect.Max.X <= view.ViewRect().Min.X && next.Rect.Min.X >= view.ViewRect().Max.X) // at either side
	is.True(prev.Disabled && !next.Disabled)                                                      // at the start

	clickUpdating(ui, drv, center(next.Rect))
	drv.Frames(1)
	is.True(view.ScrollLeft > 0)
	is.True(!prev.Disabled)

	tb.SetTab(tabs[7])
	drv.Frames(1)
	r := tb.GetTabButton(tabs[7]).GetWidget().Rect
	is.True(r.Min.X >= view.ViewRect().Min.X && r.Max.X <= view.ViewRect().Max.X) // in view
	is.True(next.Disabled)                                                        // at the end
	tb.SetTab(tabs[0])
	drv.Frames(1)
	is.Equal(view.ScrollLeft, 0.0)

	drv.Cursor = center(view.ViewRect())
	drv.Wheel(0, -1) // down: the tabs further on
	drv.Frames(1)
	is.True(view.ScrollLeft > 0)
	tb.SetTab(tabs[0])
	drv.Frames(1)
	ui.SetFocusedWidget(tb.GetTabButton(tabs[6])) // Tab to a button out of view
	drv.Frames(1)
	r = tb.GetTabButton(tabs[6]).GetWidget().Rect
	is.True(r.Min.X >= view.ViewRect().Min.X && r.Max.X <= view.ViewRect().Max.X)

	few, _, _, _ := tabsBook(t, 2)
	is.True(!few.Arrows()[0].GetWidget().IsVisible() && !few.Arrows()[1].GetWidget().IsVisible())
	is.Equal(few.TabView().GetWidget().Rect.Dx(), 300) // the bar the tabs'
}
