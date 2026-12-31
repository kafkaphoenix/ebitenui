package widget_test

import (
	"image"
	"testing"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/uitest"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/matryer/is"
)

// A window that closes on a click closes as a press it saw open is
// released: anywhere, or, closing on a click out, off it. It tells of its
// closing once, closed again or not.
func TestWindow_ClosesOnAClick(t *testing.T) {
	in, out := image.Pt(100, 100), image.Pt(400, 400)
	for name, tc := range map[string]struct {
		mode   widget.WindowCloseMode
		at     image.Point
		closes bool
	}{
		"click, in":      {widget.WindowCloseClick, in, true},
		"click, out":     {widget.WindowCloseClick, out, true},
		"click out, in":  {widget.WindowCloseClickOut, in, false},
		"click out, out": {widget.WindowCloseClickOut, out, true},
		"none, out":      {widget.WindowCloseNone, out, false},
	} {
		t.Run(name, func(t *testing.T) {
			is := is.New(t)
			closed := 0
			w, ui, drv := placedWindow(t, widget.NewContainer(), image.Pt(50, 50), image.Pt(200, 100), widget.WindowOpts.CloseMode(tc.mode),
				widget.WindowOpts.ClosedHandler(func(*widget.WindowClosedEventArgs) { closed++ }))
			drv.Press(tc.at)
			is.True(ui.IsWindowOpen(w)) // a press alone
			drv.Release()
			is.Equal(ui.IsWindowOpen(w), !tc.closes)
			w.Close()
			w.Close()
			drv.Frames(1)
			is.Equal(closed, 1) // once, closed by the click or the game
		})
	}
}

// A press from before a window that closes on a click opened, released
// as it is open, does not close it.
func TestWindow_APressFromBeforeItOpenedKeepsItOpen(t *testing.T) {
	is := is.New(t)
	contents := widget.NewContainer(widget.ContainerOpts.WidgetOpts(widget.Opts.MinSize(200, 100)))
	w := widget.NewWindow(contents, widget.WindowOpts.CloseMode(widget.WindowCloseClick))
	ui := &ebitenui.UI{Container: widget.NewContainer()}
	drv := uitest.New(t, 640, 480, ui.Update, ui.Draw)
	drv.Press(image.Pt(400, 400))
	ui.AddWindow(w)
	w.SetLocation(image.Rect(50, 50, 250, 150))
	drv.Frames(1)
	drv.Release()
	drv.Frames(1)
	is.True(ui.IsWindowOpen(w))
}

// A press a window that closes on a click saw, released while the window
// is hidden, closes nothing, then or once it shows again.
func TestWindow_APressReleasedWhileHiddenKeepsItOpen(t *testing.T) {
	is := is.New(t)
	w, ui, drv := placedWindow(t, widget.NewContainer(), image.Pt(50, 50), image.Pt(200, 100), widget.WindowOpts.CloseMode(widget.WindowCloseClick))
	drv.Press(image.Pt(400, 400))
	w.GetContainer().GetWidget().SetVisibility(widget.VisibilityHide)
	drv.Release()
	w.GetContainer().GetWidget().SetVisibility(widget.VisibilityShow)
	drv.Frames(2)
	is.True(ui.IsWindowOpen(w))
}
