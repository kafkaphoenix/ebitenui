package widget_test

import (
	"strconv"
	"testing"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/uitest"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/matryer/is"
)

// tabsBook returns a tab book of n tabs, at most 300 pixels wide, in the
// dark theme's UI, its tabs 98 pixels wide, drawn three frames.
func tabsBook(t *testing.T, n int) (*widget.TabBook, []*widget.TabBookTab, *ebitenui.UI, *uitest.Driver) {
	t.Helper()
	tabs := make([]*widget.TabBookTab, n)
	for i := range tabs {
		tabs[i] = widget.NewTabBookTab(widget.TabBookTabOpts.Label("Tab " + strconv.Itoa(i+1)))
	}
	tb := widget.NewTabBook(widget.TabBookOpts.Tabs(tabs...), widget.TabBookOpts.ContainerOpts(
		widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.RowLayoutData{Stretch: true, MaxWidth: 300}))))
	ui, drv := updatedUI(t, tb)
	drv.Frames(2)
	return tb, tabs, ui, drv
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
	drv.Frames(2)
	r := tb.GetTabButton(tabs[7]).GetWidget().Rect
	is.True(r.Min.X >= view.ViewRect().Min.X && r.Max.X <= view.ViewRect().Max.X) // in view
	is.True(next.Disabled)                                                        // at the end
	tb.SetTab(tabs[0])
	drv.Frames(2)
	is.Equal(view.ScrollLeft, 0.0)

	drv.Cursor = center(view.ViewRect())
	drv.WheelY = -1 // down: the tabs further on
	drv.Frames(2)
	is.True(view.ScrollLeft > 0)
	drv.WheelY = 0
	tb.SetTab(tabs[0])
	drv.Frames(2)
	ui.SetFocusedWidget(tb.GetTabButton(tabs[6])) // Tab to a button out of view
	drv.Frames(2)
	r = tb.GetTabButton(tabs[6]).GetWidget().Rect
	is.True(r.Min.X >= view.ViewRect().Min.X && r.Max.X <= view.ViewRect().Max.X)

	few, _, _, _ := tabsBook(t, 2)
	is.True(!few.Arrows()[0].GetWidget().IsVisible() && !few.Arrows()[1].GetWidget().IsVisible())
	is.Equal(few.TabView().GetWidget().Rect.Dx(), 300) // the bar the tabs'
}
