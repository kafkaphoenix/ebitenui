package widget_test

import (
	"image"
	"image/color"
	"math"
	"strconv"
	"testing"

	"github.com/ebitenui/ebitenui"
	eimage "github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/themes"
	"github.com/ebitenui/ebitenui/uitest"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/matryer/is"
)

// paneRows returns a column of n buttons 100 by 20 pixels, which take the
// focus, and the column.
func paneRows(n int) (*widget.Container, []*widget.Button) {
	column := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout(widget.RowLayoutOpts.Direction(widget.DirectionVertical))))
	rows := make([]*widget.Button, n)
	for i := range rows {
		rows[i] = widget.NewButton(widget.ButtonOpts.WidgetOpts(widget.Opts.MinSize(100, 20)))
		column.AddChild(rows[i])
	}
	return column, rows
}

// showPane shows a pane over content, its view at most 200 pixels tall, in
// the dark theme on a 640 by 480 screen, with more options, and draws a
// frame of it.
func showPane(t *testing.T, content widget.PreferredSizeLocateableWidget, opts ...widget.ScrollPaneOpt) (*widget.ScrollPane, *uitest.Driver) {
	t.Helper()
	pane, drv := paneUI(t, content, opts...)
	drv.Frames(1)
	return pane, drv
}

// paneUI returns showPane's pane and its driver, no frame drawn yet.
func paneUI(t *testing.T, content widget.PreferredSizeLocateableWidget, opts ...widget.ScrollPaneOpt) (*widget.ScrollPane, *uitest.Driver) {
	t.Helper()
	pane := widget.NewScrollPane(append([]widget.ScrollPaneOpt{
		widget.ScrollPaneOpts.Content(content),
		widget.ScrollPaneOpts.MaxHeight(200),
		widget.ScrollPaneOpts.Spacing(6),
		widget.ScrollPaneOpts.ScrollContainerOpts(widget.ScrollContainerOpts.Image(&widget.ScrollContainerImage{
			Idle: eimage.NewNineSliceColor(color.Transparent),
			Mask: eimage.NewNineSliceColor(color.White),
		})),
	}, opts...)...)
	root := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout(widget.RowLayoutOpts.Direction(widget.DirectionVertical))))
	root.AddChild(pane)
	ui := &ebitenui.UI{Container: root, PrimaryTheme: themes.GetBasicDarkTheme()}
	return pane, uitest.New(t, 640, 480, ui.Update, ui.Draw)
}

// A pane shows its scrollbar beside the view from its first frame while
// the content overflows it: fitted as the pane is placed, before it draws.
func TestScrollPane_BarFromTheFirstFrame(t *testing.T) {
	is := is.New(t)
	var (
		pane *widget.ScrollPane
		bar  image.Rectangle // the scrollbar's, shown, as the content drew
	)
	content := &recordingWidget{simpleWidget: newSimpleWidget(100, 500, nil), drew: func() {
		if w := pane.VerticalScrollbar().GetWidget(); w.IsVisible() {
			bar = w.Rect
		}
	}}
	pane, drv := paneUI(t, content)
	drv.Frames(1)
	is.True(!bar.Empty() && bar.Min.X >= pane.View().ViewRect().Max.X) // beside the view
	is.True(!relayoutAsked(pane)())                                    // for good: the next frame lays nothing out
}

// Content taller than the cap shows in a view the cap's height, with the
// scrollbar beside it; content that fits shows whole, the scrollbar hidden
// but keeping its room, so the pane is as wide either way.
func TestScrollPane_ShowsTheScrollbarWhileNeeded(t *testing.T) {
	is := is.New(t)
	long, _ := paneRows(30)
	tall, _ := showPane(t, long)
	short, _ := paneRows(5)
	fits, _ := showPane(t, short)

	is.Equal(tall.View().ViewRect().Dy(), 200)                                                 // the view at the cap
	is.True(tall.VerticalScrollbar().GetWidget().IsVisible())                                  // the scrollbar shown
	is.Equal(fits.View().ViewRect().Dy(), 100)                                                 // the content whole
	is.True(!fits.VerticalScrollbar().GetWidget().IsVisible())                                 // the scrollbar hidden
	is.Equal(fits.GetWidget().Rect.Dx(), tall.GetWidget().Rect.Dx())                           // as wide
	is.Equal(tall.GetWidget().Rect.Dx(), 100+6+tall.VerticalScrollbar().GetWidget().Rect.Dx()) // the view, the gap and the bar
}

// In a pane wider than its content, the content is as wide as the view.
func TestScrollPane_StretchesTheContent(t *testing.T) {
	is := is.New(t)
	long, _ := paneRows(30)
	pane, _ := showPane(t, long, widget.ScrollPaneOpts.ContainerOpts(widget.ContainerOpts.WidgetOpts(
		widget.Opts.LayoutData(widget.RowLayoutData{Stretch: true}),
	)))
	view := pane.View().ViewRect()
	is.Equal(pane.GetWidget().Rect.Dx(), 640) // stretched
	is.Equal(long.GetWidget().Rect.Dx(), view.Dx())
}

// The wheel over the view scrolls it the pixels the platform gives, and
// the scrollbar follows; a click on the track scrolls a view's height, and
// moving the scrollbar scrolls the view, to the content's end at the
// bar's.
func TestScrollPane_WheelAndScrollbar(t *testing.T) {
	is := is.New(t)
	long, rows := paneRows(30)
	pane, drv := showPane(t, long)
	view := pane.View().ViewRect()

	drv.Cursor = center(view)
	drv.WheelY, drv.ScrollY = -1, -40 // a notch down, 40 pixels
	drv.Frames(1)
	is.Equal(pane.View().ScrollTop, 40.0/400)      // 40 of the 400 pixels below the view
	is.Equal(pane.VerticalScrollbar().Current, 40) // the bar with it

	drv.WheelY = -1 // a notch from a wheel that gives no pixels
	drv.Frames(1)
	is.Equal(pane.VerticalScrollbar().Current, 40+66) // a third of the view, the rest of a pixel waiting

	bar, handle := pane.VerticalScrollbar().GetWidget().Rect, pane.VerticalScrollbar().Handle().GetWidget().Rect
	drv.Click(image.Pt(bar.Min.X+bar.Dx()/2, (handle.Max.Y+bar.Max.Y)/2)) // on the track, under the handle
	drv.Frames(1)
	is.Equal(pane.VerticalScrollbar().Current, 40+66+200) // a view down

	pane.VerticalScrollbar().Current = pane.VerticalScrollbar().Max
	drv.Frames(1)
	is.Equal(pane.View().ScrollTop, 1.0)                                    // at the end
	is.Equal(rows[29].GetWidget().Rect.Max.Y, pane.View().ViewRect().Max.Y) // the last row at the view's bottom
}

// A scrollbar's handle not of a fixed size is to its track what the view
// is to the content, for content barely taller than the view too; one of
// a fixed size keeps it.
func TestScrollPane_HandleShowsTheView(t *testing.T) {
	for _, n := range []int{30, 11} { // 600 and 220 pixels in a 200-pixel view
		t.Run(strconv.Itoa(n), func(t *testing.T) {
			is := is.New(t)
			content, _ := paneRows(n)
			pane, _ := showPane(t, content, widget.ScrollPaneOpts.SliderOpts(widget.SliderOpts.FixedHandleSize(0))) // the theme's is fixed
			bar := pane.VerticalScrollbar()
			pad := bar.ComputedParams().TrackPadding
			track := float64(bar.GetWidget().Rect.Dy() - pad.Top - pad.Bottom)
			share := float64(pane.View().ViewRect().Dy()) / float64(content.GetWidget().Rect.Dy())
			is.True(share < 1)
			is.True(math.Abs(float64(bar.Handle().GetWidget().Rect.Dy())-share*track) <= 1)

			content, _ = paneRows(n)
			pane, _ = showPane(t, content, widget.ScrollPaneOpts.SliderOpts(widget.SliderOpts.FixedHandleSize(30)))
			is.Equal(pane.VerticalScrollbar().Handle().GetWidget().Rect.Dy(), 30)
		})
	}
}

// A widget inside given the focus is scrolled into view, halfway down it
// or where FocusAt says, and the scrollbar follows; one losing the focus
// leaves the view where it is.
func TestScrollPane_FollowsTheFocus(t *testing.T) {
	is := is.New(t)
	long, rows := paneRows(30)
	pane, drv := showPane(t, long)

	rows[20].Focus(true)
	drv.Frames(1)
	view, row := pane.View().ViewRect(), rows[20].GetWidget().Rect
	is.Equal(row.Min.Y-view.Min.Y, (view.Dy()-row.Dy())/2)                         // halfway down
	is.Equal(pane.VerticalScrollbar().Current, int(pane.View().ScrollTop*400+0.5)) // the bar with it

	pane.VerticalScrollbar().Current = 0
	drv.Frames(1)
	rows[20].Focus(false)
	drv.Frames(1)
	is.Equal(pane.View().ScrollTop, 0.0) // left at the top

	other, others := paneRows(30)
	atTop, drv := showPane(t, other, widget.ScrollPaneOpts.FocusAt(0))
	others[20].Focus(true)
	drv.Frames(1)
	is.Equal(others[20].GetWidget().Rect.Min.Y, atTop.View().ViewRect().Min.Y) // at the top
}

// A new cap takes effect at the next layout, the same cap again asking for
// none; content that shrinks to fit is scrolled back to its top, the
// scrollbar hidden, and growing again shows it.
func TestScrollPane_FitsAgain(t *testing.T) {
	is := is.New(t)
	long, rows := paneRows(30)
	pane, drv := showPane(t, long)
	pane.SetMaxHeight(300)
	drv.Frames(1)
	is.Equal(pane.View().ViewRect().Dy(), 300)  // the new cap
	is.Equal(pane.VerticalScrollbar().Max, 300) // the 600 pixels' 300 below the view
	s := stateOf(pane)
	pane.SetMaxHeight(300)
	is.Equal(len(s.Relayouts()), 0) // the same

	pane.VerticalScrollbar().Current = 200
	drv.Frames(1)
	is.True(pane.View().ScrollTop > 0) // scrolled

	for _, r := range rows[5:] {
		long.RemoveChild(r)
	}
	drv.Frames(1)
	is.Equal(pane.View().ScrollTop, 0.0)                       // back at the top
	is.True(!pane.VerticalScrollbar().GetWidget().IsVisible()) // the bar hidden
	pane.VerticalScrollbar().Current = 5
	pane.Render(ebiten.NewImage(640, 480))
	is.Equal(pane.View().ScrollTop, 0.0)                                   // moved with nothing to scroll, it scrolls nothing
	is.Equal(rows[0].GetWidget().Rect.Min.Y, pane.View().ViewRect().Min.Y) // the first row at the top

	for _, r := range rows[5:] {
		long.AddChild(r)
	}
	drv.Frames(1)
	is.True(pane.VerticalScrollbar().GetWidget().IsVisible()) // the bar back
}

// With ScrollbarAutoReflow, the view takes the hidden scrollbar's room,
// the horizontal scrollbar staying under it, gives it back as the content
// comes to overflow, and takes it again as it comes to fit.
func TestScrollPane_ReflowTakesTheRoom(t *testing.T) {
	is := is.New(t)
	column, _ := paneRows(5)
	pane, drv := showPane(t, column,
		widget.ScrollPaneOpts.VerticalScrollbar(widget.ScrollbarAutoReflow),
		widget.ScrollPaneOpts.HorizontalScrollbar(widget.ScrollbarAlways),
		widget.ScrollPaneOpts.ContainerOpts(widget.ContainerOpts.WidgetOpts(widget.Opts.LayoutData(widget.RowLayoutData{Stretch: true}))),
	)
	view, bar, under := pane.View().GetWidget(), pane.VerticalScrollbar().GetWidget(), pane.HorizontalScrollbar().GetWidget()
	is.True(!bar.IsVisible())
	is.Equal(view.Rect.Dx(), 640) // the bar's room taken
	is.Equal([3]int{under.Rect.Min.X, under.Rect.Dx(), under.Rect.Min.Y}, [3]int{0, 640, view.Rect.Max.Y + 6})
	more := make([]*widget.Button, 25)
	for i := range more { // overflowing
		more[i] = widget.NewButton(widget.ButtonOpts.WidgetOpts(widget.Opts.MinSize(100, 20)))
		column.AddChild(more[i])
	}
	drv.Frames(1)
	is.True(bar.IsVisible())
	is.Equal(view.Rect.Dx(), 640-6-bar.Rect.Dx()) // given back
	is.Equal(under.Rect.Min.Y, view.Rect.Max.Y+6)
	for _, b := range more { // fitting again
		column.RemoveChild(b)
	}
	drv.Frames(1)
	is.True(!bar.IsVisible())
	is.Equal(view.Rect.Dx(), 640)
	is.Equal([3]int{under.Rect.Min.X, under.Rect.Dx(), under.Rect.Min.Y}, [3]int{0, 640, view.Rect.Max.Y + 6})
}

// A pane not stretched grows to give its view the content's width as its
// ScrollbarAutoReflow scrollbar shows, laid out again before it draws.
func TestScrollPane_ReflowGrowsAtOnce(t *testing.T) {
	is := is.New(t)
	column, _ := paneRows(30)
	pane, _ := showPane(t, column, widget.ScrollPaneOpts.VerticalScrollbar(widget.ScrollbarAutoReflow))
	bar := pane.VerticalScrollbar().GetWidget()
	is.True(bar.IsVisible())
	is.Equal(pane.View().ViewRect().Dx(), 100) // the content's width
	is.Equal(pane.GetWidget().Rect.Dx(), 100+6+bar.Rect.Dx())
}
