package widget_test

import (
	"testing"

	"github.com/ebitenui/ebitenui/widget"
	"github.com/matryer/is"
)

// A window with nothing inside that takes the focus, which the player can
// move, resize or close, has a focus stop of its own, the same each time:
// its title bar, or the window without one. Holding a widget that takes
// the focus, fixed, hidden or disabled, it has none.
func TestWindow_FocusStop(t *testing.T) {
	holding := func(widgets ...widget.PreferredSizeLocateableWidget) *widget.Container {
		c := widget.NewContainer()
		c.AddChild(widgets...)
		return c
	}
	hide := func(w *widget.Window) { w.GetContainer().GetWidget().SetVisibility(widget.VisibilityHide) }
	disable := func(w *widget.Window) { w.GetContainer().GetWidget().Disabled = true }
	for _, c := range []struct {
		name     string
		contents *widget.Container
		opts     []widget.WindowOpt
		set      func(w *widget.Window)
		stop     bool
	}{
		{"draggable", holding(), []widget.WindowOpt{widget.WindowOpts.Title("Map"), widget.WindowOpts.Draggable()}, nil, true},
		{"resizeable, untitled", holding(), []widget.WindowOpt{widget.WindowOpts.Resizeable()}, nil, true},
		{"closed by a click out", holding(), []widget.WindowOpt{widget.WindowOpts.CloseMode(widget.WindowCloseClickOut)}, nil, true},
		{"fixed", holding(), []widget.WindowOpt{widget.WindowOpts.Title("Map")}, nil, false},
		{"holding a button", holding(widget.NewButton()), []widget.WindowOpt{widget.WindowOpts.Draggable()}, nil, false},
		{"hidden", holding(), []widget.WindowOpt{widget.WindowOpts.Draggable()}, hide, false},
		{"disabled", holding(), []widget.WindowOpt{widget.WindowOpts.Draggable()}, disable, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			is := is.New(t)
			w := widget.NewWindow(c.contents, c.opts...)
			if c.set != nil {
				c.set(w)
			}
			s := w.FocusStop()
			is.Equal(s != nil, c.stop)
			if s == nil {
				return
			}
			is.True(w.FocusStop() == s)
			want := w.GetContainer().GetWidget()
			if w.TitleBar != nil {
				want = w.TitleBar.GetWidget()
			}
			is.True(s.GetWidget() == want)
		})
	}
}
