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
// 120 at 100, 100, in the dark theme's UI on a 640 by 480 screen, and draws
// two frames.
func gripWindow(t *testing.T, opts ...widget.WindowOpt) (*widget.Window, *ebitenui.UI, *uitest.Driver) {
	t.Helper()
	contents := widget.NewContainer(widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.MinSize(200, 120)))
	w := widget.NewWindow(append([]widget.WindowOpt{
		widget.WindowOpts.Contents(contents), widget.WindowOpts.Resizeable(), widget.WindowOpts.ResizeGrip(),
	}, opts...)...)
	ui := &ebitenui.UI{Container: widget.NewContainer(), PrimaryTheme: themes.GetBasicDarkTheme()}
	ui.AddWindow(w)
	_, h := w.GetContainer().PreferredSize()
	w.SetLocation(image.Rect(100, 100, 300, 100+h))
	drv := uitest.New(t, 640, 480, ui.Update, ui.Draw)
	drv.Frames(2)
	return w, ui, drv
}

// pressAndDrag presses at from, moves by by, and releases.
func pressAndDrag(drv *uitest.Driver, from, by image.Point) {
	drv.Cursor = from
	drv.Frames(1)
	drv.Mouse[ebiten.MouseButtonLeft] = true
	drv.Frames(1)
	drv.Cursor = from.Add(by)
	drv.Frames(2)
	drv.Mouse[ebiten.MouseButtonLeft] = false
	drv.Frames(1)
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
	pressAndDrag(drv, at, image.Pt(30, 20))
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
