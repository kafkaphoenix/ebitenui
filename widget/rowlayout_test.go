package widget_test

import (
	"image"
	"testing"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/widget"

	"github.com/matryer/is"
)

func TestRowLayout_PreferredSize(t *testing.T) {
	is := is.New(t)

	spacing := 7

	padding := &widget.Insets{
		Top:    10,
		Left:   20,
		Right:  30,
		Bottom: 40,
	}

	l := widget.NewRowLayout(
		widget.RowLayoutOpts.Padding(padding),
		widget.RowLayoutOpts.Spacing(spacing))

	widgets := []widget.PreferredSizeLocateableWidget{
		newSimpleWidget(10, 10, nil),
		newSimpleWidget(20, 20, widget.RowLayoutData{
			Position: widget.RowLayoutPositionCenter,
		}),
		newSimpleWidget(30, 30, widget.RowLayoutData{
			Position: widget.RowLayoutPositionEnd,
		}),
		newSimpleWidget(40, 40, widget.RowLayoutData{
			Stretch: true,
		}),
		newSimpleWidget(200, 200, widget.RowLayoutData{
			MaxHeight: 45,
		}),
		newSimpleWidget(200, 200, widget.RowLayoutData{
			Position:  widget.RowLayoutPositionCenter,
			MaxHeight: 45,
		}),
		newSimpleWidget(200, 200, widget.RowLayoutData{
			Position:  widget.RowLayoutPositionEnd,
			MaxHeight: 45,
		}),
	}

	expectedWidth, expectedHeight := 0, 0
	for i, wi := range widgets {
		s, _ := wi.(*simpleWidget)
		w, h := s.preferredWidth, s.preferredHeight

		expectedWidth += w

		if i > 0 {
			expectedWidth += spacing
		}

		if rld, ok := s.GetWidget().LayoutData.(widget.RowLayoutData); ok {
			if rld.MaxHeight > 0 && h > rld.MaxHeight {
				h = rld.MaxHeight
			}
		}

		if h > expectedHeight {
			expectedHeight = h
		}
	}
	expectedWidth += padding.Dx()
	expectedHeight += padding.Dy()

	w, h := l.PreferredSize(widgets)

	is.Equal(w, expectedWidth)
	is.Equal(h, expectedHeight)
}

func TestRowLayout_Layout(t *testing.T) {
	is := is.New(t)

	l := widget.NewRowLayout(
		widget.RowLayoutOpts.Padding(&widget.Insets{
			Top:    10,
			Left:   20,
			Right:  30,
			Bottom: 40,
		}),
		widget.RowLayoutOpts.Spacing(7))

	widgets := []widget.PreferredSizeLocateableWidget{
		newSimpleWidget(10, 10, nil),
		newSimpleWidget(20, 20, widget.RowLayoutData{
			Position: widget.RowLayoutPositionCenter,
		}),
		newSimpleWidget(30, 30, widget.RowLayoutData{
			Position: widget.RowLayoutPositionEnd,
		}),
		newSimpleWidget(40, 40, widget.RowLayoutData{
			Stretch: true,
		}),
		newSimpleWidget(200, 200, widget.RowLayoutData{
			MaxHeight: 45,
		}),
		newSimpleWidget(200, 200, widget.RowLayoutData{
			Position:  widget.RowLayoutPositionCenter,
			MaxHeight: 45,
		}),
		newSimpleWidget(200, 200, widget.RowLayoutData{
			Position:  widget.RowLayoutPositionEnd,
			MaxHeight: 45,
		}),
	}

	l.Layout(widgets, image.Rect(25, 25, 200, 200))

	expected := []image.Rectangle{
		image.Rect(45, 35, 55, 45),
		image.Rect(62, 87, 82, 107),
		image.Rect(89, 130, 119, 160),
		image.Rect(126, 35, 166, 160),
		image.Rect(173, 35, 373, 80),
		image.Rect(380, 75, 580, 120),
		image.Rect(587, 115, 787, 160),
	}

	for i, r := range expected {
		is.Equal(widgets[i].GetWidget().Rect, r)
	}
}

// A row's preferred size holds every widget as it lays them out, empty ones
// too: each takes its spacing, and a widget with no height still its width.
// For ebitenui/ebitenui#215.
func TestRowLayout_PreferredSizeHoldsEmptyWidgets(t *testing.T) {
	for name, tc := range map[string]struct {
		widgets      []widget.PreferredSizeLocateableWidget
		wantW, wantH int
	}{
		"empty first": {[]widget.PreferredSizeLocateableWidget{newSimpleWidget(0, 0, nil), newSimpleWidget(40, 20, nil)}, 40, 30},
		"empty last":  {[]widget.PreferredSizeLocateableWidget{newSimpleWidget(40, 20, nil), newSimpleWidget(0, 0, nil)}, 40, 30},
		"no height":   {[]widget.PreferredSizeLocateableWidget{newSimpleWidget(50, 0, nil), newSimpleWidget(40, 20, nil)}, 50, 30},
		"all empty":   {[]widget.PreferredSizeLocateableWidget{newSimpleWidget(0, 0, nil), newSimpleWidget(0, 0, nil)}, 0, 10},
	} {
		t.Run(name, func(t *testing.T) {
			is := is.New(t)
			l := widget.NewRowLayout(widget.RowLayoutOpts.Direction(widget.DirectionVertical), widget.RowLayoutOpts.Spacing(10))
			w, h := l.PreferredSize(tc.widgets)
			is.Equal([2]int{w, h}, [2]int{tc.wantW, tc.wantH})
			l.Layout(tc.widgets, image.Rect(0, 0, w, h))
			for _, x := range tc.widgets {
				r := x.GetWidget().Rect
				is.True(r.Max.X <= w && r.Max.Y <= h) // laid out in the size measured
			}
		})
	}
}

// Widgets that fill take the room the others leave in the row's direction:
// less than they prefer, or more, shared as a grid's stretched rows share
// theirs, and capped by their maximum sizes, without allocating once
// measured. The row's preferred size is the widgets' own.
func TestRowLayout_FillTakesTheRoomLeft(t *testing.T) {
	fill := widget.RowLayoutData{Fill: true}
	for name, tc := range map[string]struct {
		dir     widget.Direction
		widgets []widget.PreferredSizeLocateableWidget
		want    []image.Rectangle
		wantW   int
		wantH   int
	}{
		"less than preferred": {widget.DirectionVertical,
			[]widget.PreferredSizeLocateableWidget{newSimpleWidget(40, 20, nil), newSimpleWidget(40, 300, fill)},
			[]image.Rectangle{image.Rect(5, 5, 45, 25), image.Rect(5, 35, 45, 95)}, 50, 340},
		"more than preferred": {widget.DirectionVertical,
			[]widget.PreferredSizeLocateableWidget{newSimpleWidget(40, 20, nil), newSimpleWidget(40, 10, fill)},
			[]image.Rectangle{image.Rect(5, 5, 45, 25), image.Rect(5, 35, 45, 95)}, 50, 50},
		"shared": {widget.DirectionVertical,
			[]widget.PreferredSizeLocateableWidget{newSimpleWidget(40, 10, fill), newSimpleWidget(40, 40, fill), newSimpleWidget(40, 10, fill)},
			[]image.Rectangle{image.Rect(5, 5, 45, 20), image.Rect(5, 30, 45, 70), image.Rect(5, 80, 45, 95)}, 50, 90},
		"capped": {widget.DirectionVertical,
			[]widget.PreferredSizeLocateableWidget{newSimpleWidget(40, 10, widget.RowLayoutData{Fill: true, MaxHeight: 30}), newSimpleWidget(40, 10, nil)},
			[]image.Rectangle{image.Rect(5, 5, 45, 35), image.Rect(5, 45, 45, 55)}, 50, 40},
		"the others capped": {widget.DirectionVertical,
			[]widget.PreferredSizeLocateableWidget{newSimpleWidget(40, 50, widget.RowLayoutData{MaxHeight: 20}), newSimpleWidget(40, 10, fill)},
			[]image.Rectangle{image.Rect(5, 5, 45, 25), image.Rect(5, 35, 45, 95)}, 50, 50},
		"one gone": {widget.DirectionVertical,
			[]widget.PreferredSizeLocateableWidget{newSimpleWidget(40, 20, nil), gone(newSimpleWidget(40, 10, fill)), newSimpleWidget(40, 10, fill)},
			[]image.Rectangle{image.Rect(5, 5, 45, 25), {}, image.Rect(5, 35, 45, 95)}, 50, 50},
		"across": {widget.DirectionHorizontal,
			[]widget.PreferredSizeLocateableWidget{newSimpleWidget(300, 20, fill), newSimpleWidget(20, 20, nil)},
			[]image.Rectangle{image.Rect(5, 5, 175, 25), image.Rect(185, 5, 205, 25)}, 340, 30},
	} {
		t.Run(name, func(t *testing.T) {
			is := is.New(t)
			l := widget.NewRowLayout(widget.RowLayoutOpts.Direction(tc.dir), widget.RowLayoutOpts.Spacing(10), widget.RowLayoutOpts.Padding(widget.NewInsetsSimple(5)))
			room := image.Rect(0, 0, 50, 100)
			if tc.dir == widget.DirectionHorizontal {
				room = image.Rect(0, 0, 210, 30)
			}
			l.Layout(tc.widgets, room)
			for i, w := range tc.widgets {
				is.Equal(w.GetWidget().Rect, tc.want[i])
			}
			plain := []widget.PreferredSizeLocateableWidget{newSimpleWidget(10, 10, nil)}
			is.Equal(testing.AllocsPerRun(10, func() { l.Layout(tc.widgets, room); l.Layout(plain, room) }), 0.0) // once measured
			w, h := l.PreferredSize(tc.widgets)
			is.Equal([2]int{w, h}, [2]int{tc.wantW, tc.wantH})
		})
	}
}

// A scroll container on a flip book's page, the book filling a column below
// a title, ends with the column, its content scrolling. For
// ebitenui/ebitenui#346.
func TestRowLayout_FillsWithAScrollContainer(t *testing.T) {
	is := is.New(t)
	content := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout(widget.RowLayoutOpts.Direction(widget.DirectionVertical))))
	for range 20 {
		content.AddChild(newSimpleWidget(40, 20, nil))
	}
	scroll := widget.NewScrollContainer(widget.ScrollContainerOpts.Content(content), widget.ScrollContainerOpts.Image(emptyView(t)), widget.ScrollContainerOpts.WidgetOpts(
		widget.WidgetOpts.LayoutData(widget.AnchorLayoutData{StretchHorizontal: true, StretchVertical: true})))
	book := widget.NewFlipBook(widget.FlipBookOpts.ContainerOpts(widget.ContainerOpts.WidgetOpts(
		widget.WidgetOpts.LayoutData(widget.RowLayoutData{Stretch: true, Fill: true}))))
	book.SetPage(scroll)
	column := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout(widget.RowLayoutOpts.Direction(widget.DirectionVertical), widget.RowLayoutOpts.Spacing(10))))
	column.AddChild(newSimpleWidget(100, 20, nil), book)

	ui := &ebitenui.UI{Container: column}
	ui.Layout(100, 150)
	is.Equal(scroll.GetWidget().Rect, image.Rect(0, 30, 100, 150))
	is.Equal(scroll.ViewRect().Dy(), 120) // of the content's 400
}

// In a vertical row, Center and End place a widget across: in the middle
// of the row's width, or at its end.
func TestRowLayout_VerticalPositions(t *testing.T) {
	is := is.New(t)
	l := widget.NewRowLayout(widget.RowLayoutOpts.Direction(widget.DirectionVertical))
	center := newSimpleWidget(20, 10, widget.RowLayoutData{Position: widget.RowLayoutPositionCenter})
	end := newSimpleWidget(30, 10, widget.RowLayoutData{Position: widget.RowLayoutPositionEnd})
	l.Layout([]widget.PreferredSizeLocateableWidget{center, end}, image.Rect(0, 0, 100, 50))
	is.Equal(center.GetWidget().Rect, image.Rect(40, 0, 60, 10))
	is.Equal(end.GetWidget().Rect, image.Rect(70, 10, 100, 20))
}
