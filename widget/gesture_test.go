package widget_test

import (
	img "image"
	"testing"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/uitest"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/matryer/is"
)

// letGo lets go of the left button and runs frames; with lose and back,
// the widget misses updates around it: lose takes it out of them, back
// puts it back.
func letGo(drv *uitest.Driver, lose, back func()) {
	if lose != nil {
		lose()
		drv.Frames(1)
	}
	drv.Mouse[ebiten.MouseButtonLeft] = false
	drv.Frames(2)
	if back != nil {
		back()
	}
	drv.Frames(5)
}

// outOfUI returns the functions taking w out of ui and putting it back, as
// a page swapped out and in; none without lose.
func outOfUI(ui *ebitenui.UI, w widget.PreferredSizeLocateableWidget, lose bool) (out, back func()) {
	if !lose {
		return nil, nil
	}
	root, _ := ui.Container.(*widget.Container)
	return func() { root.RemoveChild(w) }, func() { root.AddChild(w) }
}

// newSwipeCarousel returns a carousel of three 200 by 100 pages sliding at
// once, in a UI, and where a swipe across its page begins.
func newSwipeCarousel(t *testing.T) (*widget.Carousel, *ebitenui.UI, *uitest.Driver, img.Point) {
	t.Helper()
	ws := make([]widget.PreferredSizeLocateableWidget, 3)
	for i := range ws {
		ws[i] = newSimpleWidget(200, 100, nil)
	}
	c := widget.NewCarousel(widget.CarouselOpts.Pages(ws...), widget.CarouselOpts.SlideTime(0))
	ui, drv := column(t, c)
	return c, ui, drv, center(c.GetWidget().Rect)
}

// swipeLeft presses at from and moves 100 pixels left, half the page.
func swipeLeft(drv *uitest.Driver, from img.Point) {
	drv.Cursor, drv.Mouse[ebiten.MouseButtonLeft] = from, true
	drv.Frames(1)
	drv.Cursor = from.Sub(img.Pt(100, 0))
	drv.Frames(1)
}

// A gesture begun on a widget is over once the widget misses an update,
// out of its UI (a page swapped out) or not updated (on a carousel's page
// turned away): back, letting go does nothing. A carousel's swipe turns no
// page, a scroll container's drag flings nothing, a table header's press
// sorts nothing; each does with its widget updated all along.
func TestWidget_AGestureEndsWithAnUpdateItsWidgetMissed(t *testing.T) {
	for name, gesture := range map[string]func(t *testing.T, lose bool) (acted bool){
		"carousel swipe, out of its UI": func(t *testing.T, lose bool) bool {
			c, ui, drv, from := newSwipeCarousel(t)
			swipeLeft(drv, from)
			out, back := outOfUI(ui, c, lose)
			letGo(drv, out, back)
			return c.Page() == 1
		},
		"scroll drag, out of its UI": func(t *testing.T, lose bool) bool {
			content := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout(widget.RowLayoutOpts.Direction(widget.DirectionVertical))))
			for range 10 {
				content.AddChild(newSimpleWidget(50, 20, nil))
			}
			s := widget.NewScrollContainer(widget.ScrollContainerOpts.Content(content), widget.ScrollContainerOpts.Image(emptyView(t)),
				widget.ScrollContainerOpts.DragToScroll(), widget.ScrollContainerOpts.WidgetOpts(widget.WidgetOpts.MinSize(50, 50),
					widget.WidgetOpts.LayoutData(widget.RowLayoutData{MaxHeight: 50})))
			ui, drv := column(t, s)
			p := center(s.GetWidget().Rect)
			drv.Cursor, drv.Mouse[ebiten.MouseButtonLeft] = p, true
			drv.Frames(1)
			for range 3 { // 10 pixels up a frame
				p.Y -= 10
				drv.Cursor = p
				drv.Frames(1)
			}
			top := s.ScrollTop
			out, back := outOfUI(ui, s, lose)
			letGo(drv, out, back)
			return s.ScrollTop > top // flung on
		},
		"table header press, page turned away": func(t *testing.T, lose bool) bool {
			tb := newTable(t, 500, bodies())
			c := widget.NewCarousel(widget.CarouselOpts.Pages(tb, newSimpleWidget(500, 100, nil)), widget.CarouselOpts.SlideTime(0))
			_, drv := column(t, c)
			drv.Cursor, drv.Mouse[ebiten.MouseButtonLeft] = center(tb.Header().CellRect(0)), true
			drv.Frames(1)
			if lose {
				letGo(drv, c.Next, c.Previous)
			} else {
				letGo(drv, nil, nil)
			}
			return tb.SortedBy() != nil
		},
	} {
		t.Run(name, func(t *testing.T) {
			is := is.New(t)
			is.True(gesture(t, false)) // updated all along
			is.True(!gesture(t, true)) // an update missed as it went
		})
	}
}

// A carousel hidden or disabled as it is swiped springs back, turning no
// page, once shown or enabled again; disabled, it takes no swipe.
func TestCarousel_ASwipeSpringsBackHiddenOrDisabled(t *testing.T) {
	for name, tc := range map[string]struct {
		before     bool // out of use before the swipe, not as it goes
		lose, back func(w *widget.Widget)
	}{
		"hidden as it goes":   {false, func(w *widget.Widget) { w.SetVisibility(widget.VisibilityHide) }, func(w *widget.Widget) { w.SetVisibility(widget.VisibilityShow) }},
		"disabled as it goes": {false, func(w *widget.Widget) { w.Disabled = true }, func(w *widget.Widget) { w.Disabled = false }},
		"disabled":            {true, func(w *widget.Widget) { w.Disabled = true }, func(w *widget.Widget) { w.Disabled = false }},
	} {
		t.Run(name, func(t *testing.T) {
			is := is.New(t)
			c, _, drv, from := newSwipeCarousel(t)
			if tc.before {
				tc.lose(c.GetWidget())
			}
			swipeLeft(drv, from)
			if !tc.before {
				tc.lose(c.GetWidget())
			}
			drv.Frames(1)
			drv.Mouse[ebiten.MouseButtonLeft] = false
			drv.Frames(2)
			tc.back(c.GetWidget())
			drv.Frames(2)
			is.Equal(c.Page(), 0)
		})
	}
}

// A swipe dropped as the carousel is disabled marks a change, its page
// springing back on the next frame drawn; hidden, it marks none.
func TestCarousel_ASwipeDroppedMarksAChangeShown(t *testing.T) {
	for name, tc := range map[string]struct {
		lose  func(w *widget.Widget)
		marks bool
	}{
		"disabled": {func(w *widget.Widget) { w.Disabled = true }, true},
		"hidden":   {func(w *widget.Widget) { w.SetVisibility(widget.VisibilityHide) }, false},
	} {
		t.Run(name, func(t *testing.T) {
			is := is.New(t)
			d := uitest.Use(t)
			c, pages := newCarousel(t, 3, widget.CarouselOpts.SlideTime(0))
			rest := pages[0].GetWidget().Rect.Min.X
			d.Cursor, d.Mouse[ebiten.MouseButtonLeft] = img.Pt(200, 100), true
			updateCarousel(c, 1)
			d.Cursor = img.Pt(150, 100)
			updateCarousel(c, 1)
			is.True(pages[0].GetWidget().Rect.Min.X != rest) // following the swipe
			tc.lose(c.GetWidget())
			count := changesOf(c)
			before := count()
			updateCarousel(c, 1)
			is.Equal(count() > before, tc.marks)
		})
	}
}
