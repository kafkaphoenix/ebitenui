package widget_test

import (
	"image"
	"testing"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/input"
	"github.com/ebitenui/ebitenui/themes"
	"github.com/ebitenui/ebitenui/uitest"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/matryer/is"
)

// gripWindow opens a resizeable window with a grip over contents 200 by
// 120 at 100, 100, as placedWindow does.
func gripWindow(t *testing.T, opts ...widget.WindowOpt) (*widget.Window, *ebitenui.UI, *uitest.Driver) {
	t.Helper()
	return placedWindow(t, image.Pt(100, 100), image.Pt(200, 120), append([]widget.WindowOpt{
		widget.WindowOpts.Resizeable(), widget.WindowOpts.ResizeGrip(),
	}, opts...)...)
}

// A resizeable window's ResizeGrip shows its theme's grip at its bottom
// right corner, over its contents, taking no room: over it the pointer
// shows the diagonal resize, also beyond the edges' reach, and dragged by
// it the window resizes its width and its height together, telling of it
// once.
func TestWindow_ResizeGrip(t *testing.T) {
	is := is.New(t)
	resized := 0
	w, ui, drv := gripWindow(t, widget.WindowOpts.ResizeHandler(func(*widget.WindowChangedEventArgs) { resized++ }))
	icon := ui.PrimaryTheme.WindowTheme.GripIcon
	is.True(w.GripIcon() == icon)
	r := rectOf(w)
	is.Equal(w.Grip().Rect, image.Rectangle{Min: r.Max.Sub(icon.Bounds().Size()), Max: r.Max})
	plain := resizeable(0, 0)
	pw, ph := plain.GetContainer().PreferredSize()
	gw, gh := w.GetContainer().PreferredSize()
	is.Equal([2]int{gw, gh}, [2]int{pw, ph}) // no room of its own

	at := w.Grip().Rect.Min.Add(image.Pt(1, 1)) // beyond the edges' 6 pixels
	drv.Cursor = at
	drv.Frames(1)
	is.Equal(ui.Input().CursorShape(), input.CursorNWSEResize)
	drv.Drag(at, at.Add(image.Pt(30, 20)), 2)
	is.Equal(rectOf(w).Size(), r.Size().Add(image.Pt(30, 20)))
	is.Equal(w.Grip().Rect.Max, rectOf(w).Max) // at the corner still
	is.Equal(resized, 1)
}

// A drag begun inside a resizeable window's contents resizes nothing as it
// crosses an edge, nor asks for a resize cursor there.
func TestWindow_DragInsideResizesNothing(t *testing.T) {
	is := is.New(t)
	w, ui, drv := gripWindow(t)
	r := rectOf(w)
	from := r.Min.Add(image.Pt(100, 60))
	drv.Cursor = from
	drv.Frames(1)
	drv.Mouse[ebiten.MouseButtonLeft] = true
	drv.Frames(1)
	drv.Cursor = image.Pt(r.Max.X-2, from.Y) // over the right edge, held
	drv.Frames(1)
	is.Equal(ui.Input().CursorShape(), input.CursorDefault)
	drv.Cursor = drv.Cursor.Add(image.Pt(40, 0))
	drv.Frames(2)
	drv.Mouse[ebiten.MouseButtonLeft] = false
	drv.Frames(1)
	is.Equal(rectOf(w), r)
}

// A minimized window shows no grip; shown again, its grip is back at its
// corner.
func TestWindow_GripWhileMinimized(t *testing.T) {
	is := is.New(t)
	w, _, drv := gripWindow(t, widget.WindowOpts.Title("Map"), widget.WindowOpts.MinimizeButton())
	w.SetMinimized(true)
	drv.Frames(2)
	is.True(!w.Grip().IsVisible())
	w.SetMinimized(false)
	drv.Frames(2)
	is.True(w.Grip().IsVisible())
	is.Equal(w.Grip().Rect.Max, rectOf(w).Max)
}

// Without a grip icon in its look a window draws its own once, kept as it
// is validated again.
func TestWindow_GripDrawn(t *testing.T) {
	is := is.New(t)
	theme := themes.GetBasicDarkTheme()
	theme.WindowTheme.GripIcon = nil
	w := widget.NewWindow(widget.WindowOpts.Contents(widget.NewContainer()), widget.WindowOpts.Resizeable(), widget.WindowOpts.ResizeGrip())
	ui := &ebitenui.UI{Container: widget.NewContainer(), PrimaryTheme: theme}
	ui.AddWindow(w)
	drawn := w.GripIcon()
	is.True(drawn != nil)
	w.GetContainer().Validate() // as on a change of theme
	is.True(w.GripIcon() == drawn)
}

// A window that can't be resized shows no grip.
func TestWindow_GripOnlyResizeable(t *testing.T) {
	is := is.New(t)
	w := widget.NewWindow(widget.WindowOpts.Contents(widget.NewContainer()), widget.WindowOpts.ResizeGrip())
	is.True(w.Grip() == nil)
}

// filledBy returns the option of contents child fills, stretched over them.
func filledBy(child widget.PreferredSizeLocateableWidget) widget.WindowOpt {
	c := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewAnchorLayout()))
	child.GetWidget().LayoutData = widget.AnchorLayoutData{StretchHorizontal: true, StretchVertical: true}
	c.AddChild(child)
	return widget.WindowOpts.Contents(c)
}

// Filled by a scroll view, whose content takes the presses over the view,
// a resizeable window still resizes by its edges and its grip, by a mouse
// and by a finger: where the cursor shows a resize, a press makes it, and
// it tells of each.
func TestWindow_ResizesOverWhatItHolds(t *testing.T) {
	is := is.New(t)
	resized := 0
	w, ui, drv := gripWindow(t, filledBy(scrollView(t, widget.WidgetOpts.MinSize(200, 120))),
		widget.WindowOpts.ResizeHandler(func(*widget.WindowChangedEventArgs) { resized++ }))
	for _, c := range []struct {
		at     func(r image.Rectangle) image.Point
		cursor string
		grows  image.Point
	}{
		{func(r image.Rectangle) image.Point { return image.Pt(r.Max.X-2, r.Min.Y+50) }, input.CursorEWResize, image.Pt(30, 0)},
		{func(r image.Rectangle) image.Point { return image.Pt(r.Min.X+50, r.Max.Y-2) }, input.CursorNSResize, image.Pt(0, 20)},
		{func(image.Rectangle) image.Point { return w.Grip().Rect.Min.Add(image.Pt(1, 1)) }, input.CursorNWSEResize, image.Pt(30, 20)},
	} {
		r := rectOf(w)
		at := c.at(r)
		drv.Cursor = at
		drv.Frames(1)
		is.Equal(ui.Input().CursorShape(), c.cursor)
		drv.Drag(at, at.Add(image.Pt(30, 20)), 2)
		is.Equal(rectOf(w).Size(), r.Size().Add(c.grows))
	}
	r := rectOf(w)
	at := image.Pt(r.Max.X-2, r.Min.Y+50)
	drv.Swipe(at, at.Add(image.Pt(-20, 0)), 2)
	is.Equal(rectOf(w).Size(), r.Size().Sub(image.Pt(20, 0)))
	is.Equal(resized, 4)
}

// A press on a resizeable window's edge is the window's alone: a button
// under it takes no click, as it does a press further in, though the wheel
// there still reaches it; and a click changes nothing, so the window tells
// of no resize.
func TestWindow_EdgeTakesThePressAlone(t *testing.T) {
	is := is.New(t)
	clicks, wheeled, resized := 0, 0, 0
	b := widget.NewButton(widget.ButtonOpts.ClickedHandler(func(*widget.ButtonClickedEventArgs) { clicks++ }),
		widget.ButtonOpts.WidgetOpts(widget.WidgetOpts.MinSize(200, 120),
			widget.WidgetOpts.ScrolledHandler(func(*widget.ScrolledEventArgs) { wheeled++ })))
	w, _, drv := gripWindow(t, filledBy(b), widget.WindowOpts.ResizeHandler(func(*widget.WindowChangedEventArgs) { resized++ }))
	r := rectOf(w)
	drv.Click(image.Pt(r.Max.X-20, r.Min.Y+50))
	is.Equal(clicks, 1)
	edge := image.Pt(r.Max.X-2, r.Min.Y+50)
	drv.Click(edge)
	is.Equal(clicks, 1)
	drv.WheelY = -1
	drv.Frames(1)
	is.Equal(wheeled, 1)
	is.Equal(rectOf(w), r)
	is.Equal(resized, 0)
}

// A minimized resizeable window has no edges to resize it by: its title
// bar takes a press to its very corner, and drags the window.
func TestWindow_MinimizedHasNoEdges(t *testing.T) {
	is := is.New(t)
	w, ui, drv := gripWindow(t, widget.WindowOpts.Title("Map"), widget.WindowOpts.MinimizeButton(), widget.WindowOpts.Draggable())
	w.SetMinimized(true)
	drv.Frames(2)
	r := rectOf(w)
	at := image.Pt(r.Min.X+40, r.Max.Y-2) // on the bar's bottom edge
	drv.Cursor = at
	drv.Frames(1)
	is.Equal(ui.Input().CursorShape(), input.CursorDefault)
	drv.Drag(at, at.Add(image.Pt(30, 20)), 2)
	is.Equal(rectOf(w), r.Add(image.Pt(30, 20)))
}

// Resized, a window keeps within its MinSize and MaxSize, its corner where
// it was.
func TestWindow_ResizesWithinItsMinAndMaxSize(t *testing.T) {
	is := is.New(t)
	w, _, drv := gripWindow(t, widget.WindowOpts.MinSize(150, 100), widget.WindowOpts.MaxSize(260, 180))
	at := rectOf(w).Min
	grip := func() image.Point { return w.Grip().Rect.Min.Add(image.Pt(1, 1)) }
	drv.Drag(grip(), grip().Add(image.Pt(200, 200)), 2)
	is.Equal(rectOf(w), image.Rectangle{Min: at, Max: at.Add(image.Pt(260, 180))})
	drv.Drag(grip(), grip().Sub(image.Pt(300, 300)), 2)
	is.Equal(rectOf(w), image.Rectangle{Min: at, Max: at.Add(image.Pt(150, 100))})
}

// In a theme with neither a grip nor a title look, a ResizeGrip shows
// nothing and takes no room.
func TestWindow_GripWithoutALook(t *testing.T) {
	is := is.New(t)
	contents := widget.NewContainer(widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.MinSize(200, 120)))
	w := widget.NewWindow(widget.WindowOpts.Contents(contents), widget.WindowOpts.Resizeable(), widget.WindowOpts.ResizeGrip(),
		widget.WindowOpts.Location(image.Rect(100, 100, 300, 220)))
	ui := &ebitenui.UI{Container: widget.NewContainer(), PrimaryTheme: &widget.Theme{}}
	drv := uitest.New(t, 640, 480, ui.Update, ui.Draw)
	ui.AddWindow(w)
	drv.Frames(2)
	is.True(w.GripIcon() == nil)
	is.True(w.Grip().Rect.Empty())
	is.Equal(contents.GetWidget().Rect, rectOf(w)) // all the window's room
}
