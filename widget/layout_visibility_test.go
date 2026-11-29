package widget_test

import (
	"fmt"
	"image"
	"testing"

	"github.com/ebitenui/ebitenui/widget"
	"github.com/matryer/is"
)

// layoutCase is a layout and its three children's sizes and layout data.
type layoutCase struct {
	name   string
	layout func() widget.Layouter
	data   [3]any
}

var childSizes = [3]image.Point{{30, 10}, {40, 20}, {20, 30}}

func layoutCases() []layoutCase {
	return []layoutCase{
		{"row", func() widget.Layouter {
			return widget.NewRowLayout(widget.RowLayoutOpts.Direction(widget.DirectionVertical), widget.RowLayoutOpts.Spacing(5))
		}, [3]any{}},
		{"grid", func() widget.Layouter {
			return widget.NewGridLayout(widget.GridLayoutOpts.Columns(2), widget.GridLayoutOpts.Spacing(5, 5))
		}, [3]any{}},
		{"anchor", func() widget.Layouter { return widget.NewAnchorLayout() }, [3]any{
			widget.AnchorLayoutData{},
			widget.AnchorLayoutData{HorizontalPosition: widget.AnchorCenter, VerticalPosition: widget.AnchorCenter},
			widget.AnchorLayoutData{HorizontalPosition: widget.AnchorEnd, VerticalPosition: widget.AnchorEnd},
		}},
		{"stacked", func() widget.Layouter { return widget.NewStackedLayout() }, [3]any{}},
	}
}

// laidOut lays the case's children out in a 200 by 200 rectangle, those
// keep says, with visibility v for child at, and returns their rectangles,
// by child, and the layout's preferred size.
func laidOut(c layoutCase, keep [3]bool, at int, v widget.Visibility) ([3]image.Rectangle, image.Point) {
	var all []widget.PreferredSizeLocateableWidget
	var ws [3]*simpleWidget
	for i, s := range childSizes {
		if keep[i] {
			ws[i] = newSimpleWidget(s.X, s.Y, c.data[i])
			all = append(all, ws[i])
		}
	}
	if ws[at] != nil {
		ws[at].GetWidget().SetVisibility(v)
	}
	l := c.layout()
	w, h := l.PreferredSize(all)
	l.Layout(all, image.Rect(0, 0, 200, 200))
	var rects [3]image.Rectangle
	for i, w := range ws {
		if w != nil {
			rects[i] = w.GetWidget().Rect
		}
	}
	return rects, image.Pt(w, h)
}

// Every layout reads visibility the same way: a child hidden with
// VisibilityHide keeps its room, every child, it too, where it is shown,
// and the layout as big; one with VisibilityNone has none, the others laid
// out, and the layout sized, as without it.
func TestLayouts_Visibility(t *testing.T) {
	for _, c := range layoutCases() {
		for at := range 3 {
			t.Run(fmt.Sprintf("%s/child %d", c.name, at), func(t *testing.T) {
				is := is.New(t)
				all := [3]bool{true, true, true}
				shown, size := laidOut(c, all, at, widget.VisibilityShow)
				hidden, hiddenSize := laidOut(c, all, at, widget.VisibilityHide)
				is.Equal(hidden, shown) // hidden: as shown
				is.Equal(hiddenSize, size)

				without := all
				without[at] = false
				want, wantSize := laidOut(c, without, at, widget.VisibilityShow)
				none, noneSize := laidOut(c, all, at, widget.VisibilityNone)
				is.Equal(none[at], image.Rectangle{}) // not placed
				none[at] = want[at]
				is.Equal(none, want) // the others: as without it
				is.Equal(noneSize, wantSize)
			})
		}
	}
}

// Two children with VisibilityNone: every layout lays the third out, and
// is sized, as it alone.
func TestLayouts_TwoWithNoRoom(t *testing.T) {
	for _, c := range layoutCases() {
		t.Run(c.name, func(t *testing.T) {
			is := is.New(t)
			ws := make([]widget.PreferredSizeLocateableWidget, 0, len(childSizes))
			for i, s := range childSizes {
				w := newSimpleWidget(s.X, s.Y, c.data[i])
				if i != 1 {
					w.GetWidget().SetVisibility(widget.VisibilityNone)
				}
				ws = append(ws, w)
			}
			l := c.layout()
			w, h := l.PreferredSize(ws)
			l.Layout(ws, image.Rect(0, 0, 200, 200))
			want, wantSize := laidOut(c, [3]bool{false, true, false}, 1, widget.VisibilityShow)
			is.Equal(ws[1].GetWidget().Rect, want[1])
			is.Equal(image.Pt(w, h), wantSize)
			is.Equal([]image.Rectangle{ws[0].GetWidget().Rect, ws[2].GetWidget().Rect}, []image.Rectangle{{}, {}}) // not placed
		})
	}
}
