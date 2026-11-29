package widget_test

import (
	"image"
	"testing"
	"time"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/input"
	"github.com/ebitenui/ebitenui/themes"
	"github.com/ebitenui/ebitenui/uitest"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/matryer/is"
)

// These tests run updates without draws between them, as Ebitengine does
// when a frame runs late and as a game drawing only frames that show
// something new does: what widgets do with the player's input, and the
// events they fire, happen in updates.

// updatedUI puts widgets one above the other in the dark theme's UI, with
// the key focus, on a 640 by 480 screen, drawn once to lay them out.
func updatedUI(t *testing.T, widgets ...widget.PreferredSizeLocateableWidget) (*ebitenui.UI, *uitest.Driver) {
	t.Helper()
	root := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout(
		widget.RowLayoutOpts.Direction(widget.DirectionVertical), widget.RowLayoutOpts.Spacing(10))))
	root.AddChild(widgets...)
	ui := &ebitenui.UI{Container: root, PrimaryTheme: themes.GetBasicDarkTheme(), KeyFocus: true}
	drv := uitest.New(t, 640, 480, ui.Update, ui.Draw)
	drv.Frames(1)
	return ui, drv
}

// clickUpdating presses at p and lets go, an update each.
func clickUpdating(ui *ebitenui.UI, drv *uitest.Driver, p image.Point) {
	drv.Cursor = p
	drv.Mouse[ebiten.MouseButtonLeft] = true
	ui.Update()
	drv.Mouse[ebiten.MouseButtonLeft] = false
	ui.Update()
}

// A slider tells of a value the game sets in the next update, clamped to
// its range, and a drag of its handle moves it update by update.
func TestSlider_ChangesInUpdates(t *testing.T) {
	is := is.New(t)
	var told []int
	s := widget.NewSlider(widget.SliderOpts.MinMax(0, 100),
		widget.SliderOpts.WidgetOpts(widget.WidgetOpts.MinSize(206, 20)),
		widget.SliderOpts.ChangedHandler(func(a *widget.SliderChangedEventArgs) {
			if !a.Dragging {
				told = append(told, a.Current)
			}
		}))
	ui, drv := updatedUI(t, s)
	told = nil
	s.Current = 140
	ui.Update()
	is.Equal(s.Current, 100)   // clamped
	is.Equal(told, []int{100}) // told, without a draw
	drv.Frames(2)              // the handle drawn at the end, its input layer with it
	drv.Cursor = center(s.Handle().GetWidget().Rect)
	ui.Update() // over the handle
	drv.Mouse[ebiten.MouseButtonLeft] = true
	ui.Update()
	drv.Cursor = drv.Cursor.Sub(image.Pt(95, 0)) // half the track
	ui.Update()
	ui.Update()
	is.Equal(s.Current, 50) // followed the pointer
	drv.Mouse[ebiten.MouseButtonLeft] = false
	ui.Update()
	ui.Update()
	is.Equal(told[len(told)-1], 50)
}

// A window dragged by its title bar moves update by update, telling of
// the move once let go; over its edge, a resizeable window asks for the
// resize cursor in the update.
func TestWindow_DragsInUpdates(t *testing.T) {
	is := is.New(t)
	moves := 0
	title := widget.NewContainer(widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.MinSize(200, 20)))
	w := widget.NewWindow(widget.WindowOpts.Contents(widget.NewContainer(
		widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.MinSize(200, 100)))),
		widget.WindowOpts.TitleBar(title, 20), widget.WindowOpts.Draggable(), widget.WindowOpts.Resizeable(),
		widget.WindowOpts.Location(image.Rect(100, 100, 300, 220)),
		widget.WindowOpts.MoveHandler(func(*widget.WindowChangedEventArgs) { moves++ }))
	ui, drv := updatedUI(t)
	ui.AddWindow(w)
	drv.Frames(1)
	from := center(title.GetWidget().Rect)
	drv.Cursor = from
	drv.Mouse[ebiten.MouseButtonLeft] = true
	ui.Update()
	drv.Cursor = from.Add(image.Pt(40, 30))
	ui.Update()
	ui.Update()
	is.Equal(w.GetContainer().GetWidget().Rect.Min, image.Pt(140, 130)) // moved, without a draw
	drv.Mouse[ebiten.MouseButtonLeft] = false
	ui.Update()
	ui.Update()
	is.Equal(moves, 1)
	r := w.GetContainer().GetWidget().Rect
	drv.Cursor = image.Pt(r.Max.X-2, r.Min.Y+60)
	ui.Update()
	is.Equal(ui.Input().CursorShape(), input.CursorEWResize)
}

// A widget disabled takes no click in the next update, nor do the widgets
// it holds: a container disabling its children, a tab book's tabs, a
// scroll container's content.
func TestDisabled_HandedDownInTheUpdate(t *testing.T) {
	for _, c := range []struct {
		name string
		// build returns the widget, where to click in it once laid out,
		// and whether the click acted.
		build func() (widget.PreferredSizeLocateableWidget, func() image.Point, func() bool)
	}{
		{"container", func() (widget.PreferredSizeLocateableWidget, func() image.Point, func() bool) {
			clicks := 0
			b := widget.NewButton(widget.ButtonOpts.WidgetOpts(widget.WidgetOpts.MinSize(80, 30)),
				widget.ButtonOpts.ClickedHandler(func(*widget.ButtonClickedEventArgs) { clicks++ }))
			c := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout()), widget.ContainerOpts.AutoDisableChildren())
			c.AddChild(b)
			return c, func() image.Point { return center(b.GetWidget().Rect) }, func() bool { return clicks > 0 }
		}},
		{"tab book", func() (widget.PreferredSizeLocateableWidget, func() image.Point, func() bool) {
			one := widget.NewTabBookTab(widget.TabBookTabOpts.Label("One"))
			two := widget.NewTabBookTab(widget.TabBookTabOpts.Label("Two"))
			tb := widget.NewTabBook(widget.TabBookOpts.Tabs(one, two))
			return tb, func() image.Point { return center(tb.TabToButton()[two].GetWidget().Rect) },
				func() bool { return tb.Tab() == two }
		}},
		{"scroll container", func() (widget.PreferredSizeLocateableWidget, func() image.Point, func() bool) {
			clicks := 0
			b := widget.NewButton(widget.ButtonOpts.WidgetOpts(widget.WidgetOpts.MinSize(80, 30)),
				widget.ButtonOpts.ClickedHandler(func(*widget.ButtonClickedEventArgs) { clicks++ }))
			sc := widget.NewScrollContainer(widget.ScrollContainerOpts.Content(b),
				widget.ScrollContainerOpts.WidgetOpts(widget.WidgetOpts.MinSize(100, 50)))
			return sc, func() image.Point { return center(b.GetWidget().Rect) }, func() bool { return clicks > 0 }
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			is := is.New(t)
			w, at, acted := c.build()
			ui, drv := updatedUI(t, w)
			p := at()
			w.GetWidget().Disabled = true
			clickUpdating(ui, drv, p)
			is.True(!acted()) // disabled: nothing
			w.GetWidget().Disabled = false
			clickUpdating(ui, drv, p)
			is.True(acted()) // enabled: the same click acts
		})
	}
}

// A list that selects the entry it focuses tells of it in the update the
// focus moves in.
func TestList_SelectFocusInTheUpdate(t *testing.T) {
	is := is.New(t)
	var chosen []any
	l := widget.NewList(widget.ListOpts.Entries([]any{"a", "b", "c"}),
		widget.ListOpts.EntryLabelFunc(func(e any) string { return e.(string) }),
		widget.ListOpts.SelectFocus(),
		widget.ListOpts.ContainerOpts(widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.MinSize(200, 120))),
		widget.ListOpts.EntrySelectedHandler(func(a *widget.ListEntrySelectedEventArgs) { chosen = append(chosen, a.Entry) }))
	ui, drv := updatedUI(t, l)
	ui.SetFocusedWidget(l)
	drv.Frames(1)
	chosen = nil
	drv.Keys[ebiten.KeyArrowDown] = true
	ui.Update()
	drv.Keys[ebiten.KeyArrowDown] = false
	ui.Update()
	is.Equal(chosen, []any{"b"})
}

// A list and a text area disabled hand it to their scroll container in
// the update, for its content to draw disabled.
func TestScrolling_DisabledHandedDownInTheUpdate(t *testing.T) {
	is := is.New(t)
	l := widget.NewList(widget.ListOpts.Entries([]any{"a"}), widget.ListOpts.EntryLabelFunc(func(e any) string { return e.(string) }))
	ta := widget.NewTextArea(widget.TextAreaOpts.Text("text"), widget.TextAreaOpts.VerticalScrollbar(widget.ScrollbarAlways),
		widget.TextAreaOpts.HorizontalScrollbar(widget.ScrollbarAlways))
	ui, _ := updatedUI(t, l, ta)
	l.GetWidget().Disabled, ta.GetWidget().Disabled = true, true
	ui.Update()
	is.True(l.ScrollContainer().GetWidget().Disabled)
	is.True(ta.ScrollContainer().GetWidget().Disabled)
	is.True(l.VSlider().DrawTrackDisabled && l.HSlider().DrawTrackDisabled)   // their tracks drawn disabled
	is.True(ta.VSlider().DrawTrackDisabled && ta.HSlider().DrawTrackDisabled) // too
}

// A button disabled hands it to its text in the update.
func TestButton_DisabledTextInTheUpdate(t *testing.T) {
	is := is.New(t)
	b := widget.NewButton(widget.ButtonOpts.Text("OK", nil, nil))
	ui, _ := updatedUI(t, b)
	b.GetWidget().Disabled = true
	ui.Update()
	is.True(b.Text().GetWidget().Disabled)
}

// dragHandle presses on s's handle, moves the pointer by dx and keeps the
// button held, an update each, with the handle drawn where it is first.
func dragHandle(ui *ebitenui.UI, drv *uitest.Driver, s *widget.Slider, dx int) {
	drv.Frames(2) // the handle drawn, its input layer with it
	drv.Cursor = center(s.Handle().GetWidget().Rect)
	ui.Update()
	drv.Mouse[ebiten.MouseButtonLeft] = true
	ui.Update()
	drv.Cursor = drv.Cursor.Add(image.Pt(dx, 0))
	ui.Update()
	ui.Update()
}

// A slider's handle follows a drag between values, as dragged, not
// jumping from value to value.
func TestSlider_HandleFollowsTheDragBetweenValues(t *testing.T) {
	is := is.New(t)
	s := widget.NewSlider(widget.SliderOpts.MinMax(0, 2), widget.SliderOpts.FixedHandleSize(16),
		widget.SliderOpts.WidgetOpts(widget.WidgetOpts.MinSize(216, 20)))
	ui, drv := updatedUI(t, s)
	dragHandle(ui, drv, s, 50) // a quarter of the track
	ui.Draw(ebiten.NewImage(640, 480))
	is.Equal(s.Handle().GetWidget().Rect.Min.X, 50) // where dragged
	is.Equal(s.Current, 1)                          // the nearest value
}

// A disabled slider's handle takes no drag in the next update.
func TestSlider_DisabledHandleInTheUpdate(t *testing.T) {
	is := is.New(t)
	s := widget.NewSlider(widget.SliderOpts.MinMax(0, 100), widget.SliderOpts.WidgetOpts(widget.WidgetOpts.MinSize(206, 20)))
	ui, drv := updatedUI(t, s)
	s.GetWidget().Disabled = true
	dragHandle(ui, drv, s, 100)
	is.Equal(s.Current, 0)
}

// A slider's handle at the end of its track ends where the track does:
// the handle is placed at the size it is drawn, its minimum size too.
func TestSlider_HandleEndsWithTheTrack(t *testing.T) {
	is := is.New(t)
	s := widget.NewSlider(widget.SliderOpts.MinMax(0, 100), widget.SliderOpts.InitialCurrent(100),
		widget.SliderOpts.FixedHandleSize(6), widget.SliderOpts.MinHandleSize(16),
		widget.SliderOpts.WidgetOpts(widget.WidgetOpts.MinSize(206, 20)))
	_, drv := updatedUI(t, s)
	drv.Frames(1)
	h := s.Handle().GetWidget().Rect
	is.Equal([]int{h.Max.X, h.Dx()}, []int{s.GetWidget().Rect.Max.X, 16})
}

// A slider's handle pressed stays where it is in the draw after the press,
// before the pointer moves.
func TestSlider_HandleStaysAsPressed(t *testing.T) {
	is := is.New(t)
	s := widget.NewSlider(widget.SliderOpts.MinMax(0, 100), widget.SliderOpts.InitialCurrent(100),
		widget.SliderOpts.WidgetOpts(widget.WidgetOpts.MinSize(206, 20)))
	ui, drv := updatedUI(t, s)
	drv.Frames(2)
	at := s.Handle().GetWidget().Rect
	drv.Cursor = center(at)
	ui.Update()
	drv.Mouse[ebiten.MouseButtonLeft] = true
	drv.Frames(1) // the press, and a draw
	is.Equal(s.Handle().GetWidget().Rect, at)
}

// resizeable returns a resizeable window of 200 by 120 at x, y.
func resizeable(x, y int) *widget.Window {
	return widget.NewWindow(widget.WindowOpts.Contents(widget.NewContainer(
		widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.MinSize(200, 120)))),
		widget.WindowOpts.Resizeable(), widget.WindowOpts.Location(image.Rect(x, y, x+200, y+120)))
}

// A resizeable window dragged by its right edge grows wider, by its bottom
// edge taller, by its corner both, each asking for its resize cursor over
// it; an edge under another window is that window's.
func TestWindow_ResizesByItsEdges(t *testing.T) {
	is := is.New(t)
	w := resizeable(100, 100)
	ui, drv := updatedUI(t)
	ui.AddWindow(w)
	drv.Frames(2)
	for _, c := range []struct {
		at     image.Point
		cursor string
		size   image.Point
	}{
		{image.Pt(297, 160), input.CursorEWResize, image.Pt(230, 120)},   // the right edge
		{image.Pt(200, 217), input.CursorNSResize, image.Pt(230, 150)},   // the bottom one
		{image.Pt(327, 247), input.CursorNWSEResize, image.Pt(260, 180)}, // their corner
	} {
		drv.Cursor = c.at
		ui.Update()
		is.Equal(ui.Input().CursorShape(), c.cursor)
		drv.Mouse[ebiten.MouseButtonLeft] = true
		ui.Update()
		drv.Cursor = c.at.Add(image.Pt(30, 30))
		ui.Update()
		ui.Update()
		drv.Mouse[ebiten.MouseButtonLeft] = false
		drv.Frames(2)
		is.Equal(w.GetContainer().GetWidget().Rect.Size(), c.size)
	}

	drv.Cursor = image.Pt(362, 160) // beside the right edge, now at 360
	ui.Update()
	is.Equal(ui.Input().CursorShape(), input.CursorDefault)
	above := resizeable(350, 100) // over that edge
	ui.AddWindow(above)
	drv.Frames(2)
	drv.Cursor = image.Pt(357, 160)
	ui.Update()
	is.Equal(ui.Input().CursorShape(), input.CursorDefault)
}

// A press held on a slider's track pages once as it goes down, then, as
// the UI's repeat goes, again and again until the handle reaches the
// pointer; let go, it stops.
func TestSlider_HeldTrackPagesToThePointer(t *testing.T) {
	is := is.New(t)
	s := widget.NewSlider(widget.SliderOpts.MinMax(0, 100), widget.SliderOpts.FixedHandleSize(16),
		widget.SliderOpts.PageSizeFunc(func() int { return 10 }),
		widget.SliderOpts.WidgetOpts(widget.WidgetOpts.MinSize(216, 20))) // 2 pixels a value
	ui, drv := updatedUI(t, s)
	ui.Repeat = &widget.RepeatSettings{Delay: 100 * time.Millisecond, Interval: 50 * time.Millisecond} // 6 updates, then 3
	drv.Frames(2)
	drv.Cursor = image.Pt(150, 10) // the value 71, right of the handle
	drv.Frames(1)
	drv.Mouse[ebiten.MouseButtonLeft] = true
	drv.Frames(1)
	is.Equal(s.Current, 10) // as it goes down
	drv.Frames(6)
	is.Equal(s.Current, 20) // once the delay is past
	drv.Frames(3)
	is.Equal(s.Current, 30) // and an interval more
	drv.Frames(60)
	is.Equal(s.Current, 70) // the handle, 140 to 156, under the pointer
	drv.Mouse[ebiten.MouseButtonLeft] = false
	drv.Frames(1)

	drv.Cursor = image.Pt(10, 10) // left of the handle
	drv.Frames(1)
	drv.Mouse[ebiten.MouseButtonLeft] = true
	drv.Frames(7)
	is.Equal(s.Current, 50) // a page down as it went down, and another
	drv.Mouse[ebiten.MouseButtonLeft] = false
	drv.Frames(30)
	is.Equal(s.Current, 50) // let go: no more
}

// A press held on a slider's track stops paging as the pointer leaves the
// slider, and as the slider is disabled.
func TestSlider_HeldTrackStops(t *testing.T) {
	for _, stop := range []func(*widget.Slider, *uitest.Driver){
		func(_ *widget.Slider, drv *uitest.Driver) { drv.Cursor = image.Pt(150, 60) }, // off the slider
		func(s *widget.Slider, _ *uitest.Driver) { s.GetWidget().Disabled = true },
	} {
		is := is.New(t)
		s := widget.NewSlider(widget.SliderOpts.MinMax(0, 100), widget.SliderOpts.FixedHandleSize(16),
			widget.SliderOpts.PageSizeFunc(func() int { return 10 }),
			widget.SliderOpts.WidgetOpts(widget.WidgetOpts.MinSize(216, 20)))
		ui, drv := updatedUI(t, s)
		ui.Repeat = &widget.RepeatSettings{Delay: 100 * time.Millisecond, Interval: 50 * time.Millisecond}
		drv.Frames(2)
		drv.Cursor = image.Pt(150, 10)
		drv.Frames(1)
		drv.Mouse[ebiten.MouseButtonLeft] = true
		drv.Frames(7)
		is.Equal(s.Current, 20)
		stop(s, drv)
		drv.Frames(30)
		is.Equal(s.Current, 20) // no more
	}
}
