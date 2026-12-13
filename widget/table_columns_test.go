package widget_test

import (
	"image"
	"testing"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/uitest"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/matryer/is"
)

// rankedTable returns a table of bodies with a rank column, at most 200
// pixels tall, with more options.
func rankedTable(opts ...widget.TableOpt) *widget.Table {
	return widget.NewTable(append([]widget.TableOpt{
		widget.TableOpts.RankColumn("#"),
		widget.TableOpts.Columns(bodyColumns...),
		widget.TableOpts.Rows(bodies()),
		widget.TableOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.RowLayoutData{MaxHeight: 200})),
	}, opts...)...)
}

// themedTable puts a rankedTable in the dark theme's UI on a 640 by 480
// screen, and draws a frame.
func themedTable(t *testing.T, opts ...widget.TableOpt) (*widget.Table, *ebitenui.UI, *uitest.Driver) {
	t.Helper()
	tb := rankedTable(opts...)
	ui, drv := column(t, tb)
	drv.Frames(1)
	return tb, ui, drv
}

// edgeOf is where column i's right edge is in the header, at its middle.
func edgeOf(tb *widget.Table, i int) image.Point {
	r := tb.Header().CellRect(i)
	return image.Pt(r.Max.X-1, (r.Min.Y+r.Max.Y)/2)
}

// Only a sortable column's header lights up as hovered and is pressed: the
// rank column's doesn't.
func TestTable_OnlySortableHeadersHover(t *testing.T) {
	is := is.New(t)
	tb, _, drv := themedTable(t)
	rank, name := tb.Header().CellRect(0), tb.Header().CellRect(1)
	drv.Cursor = center(rank)
	drv.Frames(1)
	is.Equal(tb.Header().Hover(), -1)
	drv.Mouse[ebiten.MouseButtonLeft] = true
	drv.Frames(1)
	is.Equal(tb.Header().Pressed(), -1)
	drv.Mouse[ebiten.MouseButtonLeft] = false
	drv.Cursor = center(name)
	drv.Frames(1)
	is.Equal(tb.Header().Hover(), 1)
}

// While a column's edge is dragged, no header lights up as hovered, the
// pointer on a cell or on the edge as it follows.
func TestTable_NoHoverWhileResizing(t *testing.T) {
	is := is.New(t)
	tb, _, drv := themedTable(t)
	at := edgeOf(tb, 1)
	drv.Cursor = at
	drv.Frames(1)
	drv.Mouse[ebiten.MouseButtonLeft] = true
	drv.Frames(1)
	for _, dx := range []int{-10, -20, 15, 30} {
		drv.Cursor = at.Add(image.Pt(dx, 0))
		drv.Frames(1)
		is.Equal([2]int{dx, tb.Header().Hover()}, [2]int{dx, -1})
	}
}

// A table keeps the width it was laid out at as a column is resized:
// narrower, its rows follow; wider than its room, its rows scroll
// sideways, its horizontal scrollbar shown.
func TestTable_KeepsItsWidth(t *testing.T) {
	is := is.New(t)
	tb, _, drv := themedTable(t)
	width := tb.GetWidget().Rect.Dx()
	columns := func() int {
		w := 0
		for i := range len(bodyColumns) + 1 {
			w += tb.ColumnWidth(i)
		}
		return w
	}
	tb.SetColumnWidth(1, 40)
	drv.Frames(2)
	is.Equal(tb.GetWidget().Rect.Dx(), width)
	is.Equal(tb.List().Rows().RowRect(0).Dx(), max(columns(), tb.List().ScrollContainer().ViewRect().Dx())) // laid out at the new widths
	is.True(!tb.List().HSlider().GetWidget().IsVisible())
	tb.SetColumnWidth(1, 600)
	drv.Frames(2)
	is.Equal(tb.GetWidget().Rect.Dx(), width)
	is.True(tb.List().HSlider().GetWidget().IsVisible())
	tb.SetColumnWidth(1, 40) // back: they fit again
	drv.Frames(2)
	is.True(!tb.List().HSlider().GetWidget().IsVisible())
}

// A header or a cell whose text is cut short shows it whole in a tooltip
// as the pointer rests on it; a whole one shows none, nor a hidden table.
func TestTable_CutTextTooltip(t *testing.T) {
	is := is.New(t)
	tb, ui, drv := themedTable(t)
	tb.SetColumnWidth(1, 40) // the names and their header cut short
	drv.Frames(1)
	drv.Cursor = center(tb.Header().CellRect(1))
	drv.Frames(40)
	tip := tb.CutTip() // made as it first shows
	is.True(tip != nil && ui.IsWindowOpen(tip.Window()))
	is.Equal(tipLabel(tip), bodyColumns[0].Header)
	drv.Cursor = image.Pt(center(tb.Header().CellRect(1)).X, center(tb.List().Rows().RowRect(0)).Y) // the first row's name
	drv.Frames(40)
	is.True(ui.IsWindowOpen(tip.Window()))
	is.Equal(tipLabel(tip), "Mars")
	drv.Cursor = center(tb.Header().CellRect(0)) // the rank's, whole
	drv.Frames(40)
	is.True(!ui.IsWindowOpen(tip.Window()))
	drv.Cursor = center(tb.Header().CellRect(1))
	drv.Frames(40)
	is.True(ui.IsWindowOpen(tip.Window()))
	tb.GetWidget().SetVisibility(widget.VisibilityHide) // hidden, it shows none
	drv.Frames(1)
	is.True(!ui.IsWindowOpen(tip.Window()))
}

func tipLabel(tip *widget.ToolTip) string {
	return entryOf[*widget.Text](tip.Content().Children()[0]).Label
}

// The header is as wide as the body under it: its view, and its vertical
// scrollbar while shown.
func TestTable_HeaderSpansTheBody(t *testing.T) {
	is := is.New(t)
	tb, _, _ := themedTable(t) // its rows fit: no scrollbar
	view := tb.List().ScrollContainer().GetWidget().Rect
	is.True(!tb.List().VSlider().GetWidget().IsVisible())
	is.Equal([2]int{tb.Header().Span().Min.X, tb.Header().Span().Max.X}, [2]int{view.Min.X, view.Max.X})
	rows := make([]any, 0, 40)
	for range 10 {
		rows = append(rows, bodies()...)
	}
	tb, _, _ = themedTable(t, widget.TableOpts.Rows(rows))
	bar := tb.List().VSlider().GetWidget()
	is.True(bar.IsVisible())
	is.Equal(tb.Header().Span().Max.X, bar.Rect.Max.X)
}

// A table's column widths are there as soon as it is made, a column's own
// or one the game set; the first validation fits the others and keeps
// those.
func TestTable_ColumnWidthsBeforeTheFirstFrame(t *testing.T) {
	is := is.New(t)
	tb := widget.NewTable(widget.TableOpts.Columns(bodyColumns...))
	is.Equal(tb.ColumnWidth(2), 70) // its own
	is.Equal(tb.ColumnWidth(0), 0)  // to fit
	tb.SetColumnWidth(1, 120)
	column(t, tb)
	is.Equal(tb.ColumnWidth(1), 120)
	is.Equal(tb.ColumnWidth(2), 70)
	is.True(tb.ColumnWidth(0) >= 24) // fitted
}
