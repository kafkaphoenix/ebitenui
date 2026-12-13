package widget_test

import (
	img "image"
	"testing"
	"time"

	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/matryer/is"
)

// A finger drags from a source only once held for its long press: moved
// at once, it drags nothing, so a swipe over a source scrolls the view it
// is in, even after another press's long press; held, then moved, it
// drags, dropping where it lifts.
func TestDragAndDrop_AFingerDragsAfterItsLongPress(t *testing.T) {
	is := is.New(t)
	s := newDragScene(t, &textDrag{})
	from, to := middle(s.source), middle(s.target)
	s.drv.Swipe(from, to, 5)
	s.drv.Frames(2)
	is.Equal(s.drops, 0)
	s.drv.Hold(from, s.source.GetWidget().LongPressDuration())
	s.drv.Tap(from) // lifted where it was held
	s.drv.Swipe(from, to, 5)
	s.drv.Frames(2)
	is.Equal(s.drops, 0)

	s.drv.Hold(from, s.source.GetWidget().LongPressDuration())
	s.drv.Swipe(from, to, 5)
	s.drv.Frames(2)
	is.Equal(s.drops, 1)
}

// The context menu a finger's long press opens on a drag source closes as
// the finger then drags from it, over the drop targets below the menu.
func TestDragAndDrop_AFingersDragClosesTheMenuItsLongPressOpened(t *testing.T) {
	is := is.New(t)
	s := newDragScene(t, &textDrag{})
	s.source.GetWidget().ContextMenu = widget.NewContainer(widget.ContainerOpts.WidgetOpts(widget.Opts.MinSize(60, 20)))
	from := middle(s.source)
	s.drv.Hold(from, s.source.GetWidget().LongPressDuration()+1)
	menu := s.source.GetWidget().ContextMenuWindow
	is.True(s.ui.IsWindowOpen(menu))

	s.drv.Swipe(from, middle(s.target), 5)
	s.drv.Frames(2)
	is.True(!s.ui.IsWindowOpen(menu))
	is.Equal(s.drops, 1)
}

// A drag from a context menu leaves the menu open.
func TestDragAndDrop_ADragFromAContextMenuLeavesItOpen(t *testing.T) {
	is := is.New(t)
	s := newDragScene(t, &textDrag{})
	s.root.RemoveChild(s.source)
	owner := widget.NewContainer(widget.ContainerOpts.WidgetOpts(widget.Opts.MinSize(100, 40)))
	s.root.AddChild(owner)
	held := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout()))
	held.AddChild(s.source)
	owner.GetWidget().ContextMenu = widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout()))
	owner.GetWidget().ContextMenu.AddChild(held) // the source inside
	s.drv.Frames(1)
	s.drv.Cursor, s.drv.Mouse[ebiten.MouseButtonRight] = middle(owner), true // a right click
	s.drv.Frames(1)
	s.drv.Mouse[ebiten.MouseButtonRight] = false
	s.drv.Frames(1)
	menu := owner.GetWidget().ContextMenuWindow
	is.True(s.ui.IsWindowOpen(menu))

	s.dnd.StartDragByKeys()
	s.drv.Frames(2)
	is.True(s.dragShown())
	is.True(s.ui.IsWindowOpen(menu))
}

// A press a motion took over, a view scrolling with a finger, a carousel's
// page or a toast swiped, long-presses nothing, held still after.
func TestWidget_APressAMotionTookLongPressesNothing(t *testing.T) {
	for _, c := range []struct {
		name string
		hold func(held widget.PreferredSizeLocateableWidget) widget.PreferredSizeLocateableWidget
		way  img.Point
	}{
		{name: "a view scrolled", way: img.Pt(0, -12), hold: func(held widget.PreferredSizeLocateableWidget) widget.PreferredSizeLocateableWidget {
			content := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout(widget.RowLayoutOpts.Direction(widget.DirectionVertical))))
			content.AddChild(held, newSimpleWidget(100, 200, nil))
			return widget.NewScrollContainer(widget.ScrollContainerOpts.Content(content),
				widget.ScrollContainerOpts.WidgetOpts(widget.Opts.LayoutData(widget.RowLayoutData{MaxHeight: 80})))
		}},
		{name: "a carousel's page swiped", way: img.Pt(-12, 0), hold: func(held widget.PreferredSizeLocateableWidget) widget.PreferredSizeLocateableWidget {
			return widget.NewCarousel(widget.CarouselOpts.Pages(held, newSimpleWidget(100, 40, nil)), widget.CarouselOpts.NoArrows(),
				widget.CarouselOpts.NoDots(), widget.CarouselOpts.SlideTime(0), widget.CarouselOpts.WidgetOpts(widget.Opts.MinSize(200, 60)))
		}},
		{name: "a toast swiped", way: img.Pt(12, 0), hold: func(held widget.PreferredSizeLocateableWidget) widget.PreferredSizeLocateableWidget {
			toast := widget.NewToast(widget.ToastOpts.Dismissible(), widget.ToastOpts.Duration(time.Hour),
				widget.ToastOpts.ContainerOpts(widget.ContainerOpts.WidgetOpts(widget.Opts.MinSize(200, 60))))
			toast.ShowContent(held)
			return toast
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			is := is.New(t)
			long := 0
			held := widget.NewContainer(widget.ContainerOpts.WidgetOpts(widget.Opts.MinSize(100, 40),
				widget.Opts.LongPressDuration(time.Second/6), // 10 updates
				widget.Opts.MouseButtonLongPressedHandler(func(*widget.MouseButtonLongPressedEventArgs) { long++ })))
			_, drv := column(t, c.hold(held))
			from := middle(held)
			drv.Hold(from, 1)
			drv.Hold(from.Add(c.way), 20) // the motion takes the press, then it is held still
			is.Equal(long, 0)
			drv.Touches = drv.Touches[:0]
			drv.Frames(2)
			drv.Cursor, drv.Mouse[ebiten.MouseButtonRight] = middle(held), true
			drv.Frames(20) // a press held still long-presses, the right button's
			is.Equal(long, 1)
			drv.Mouse[ebiten.MouseButtonRight] = false
			drv.Frames(1)
			drv.Hold(middle(held), 20) // and a finger's
			is.Equal(long, 2)
		})
	}
}

// A long press takes the finger from the view it is in: moved after it,
// the finger scrolls nothing.
func TestScrollContainer_ALongPressTakesTheFinger(t *testing.T) {
	is := is.New(t)
	content := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout(widget.RowLayoutOpts.Direction(widget.DirectionVertical))))
	held := widget.NewContainer(widget.ContainerOpts.WidgetOpts(widget.Opts.MinSize(100, 40)))
	content.AddChild(held, newSimpleWidget(100, 200, nil))
	view := widget.NewScrollContainer(widget.ScrollContainerOpts.Content(content),
		widget.ScrollContainerOpts.WidgetOpts(widget.Opts.LayoutData(widget.RowLayoutData{MaxHeight: 80})))
	_, drv := column(t, view)
	from := middle(held)
	drv.Hold(from, held.GetWidget().LongPressDuration())
	drv.Swipe(from, from.Add(img.Pt(0, -30)), 3)
	is.Equal(view.ScrollTop, 0.0)

	drv.Swipe(from, from.Add(img.Pt(0, -30)), 3) // at once, it scrolls
	is.True(view.ScrollTop > 0)
}
