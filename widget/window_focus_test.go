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
	button := func() widget.WindowOpt {
		c := widget.NewContainer()
		c.AddChild(widget.NewButton())
		return widget.WindowOpts.Contents(c)
	}
	hide := func(w *widget.Window) { w.GetContainer().GetWidget().SetVisibility(widget.VisibilityHide) }
	disable := func(w *widget.Window) { w.GetContainer().GetWidget().Disabled = true }
	for _, c := range []struct {
		name string
		opts []widget.WindowOpt
		set  func(w *widget.Window)
		stop bool
	}{
		{"draggable", []widget.WindowOpt{widget.WindowOpts.Title("Map"), widget.WindowOpts.Draggable()}, nil, true},
		{"resizeable, untitled", []widget.WindowOpt{widget.WindowOpts.Resizeable()}, nil, true},
		{"closed by a click out", []widget.WindowOpt{widget.WindowOpts.CloseMode(widget.WindowCloseClickOut)}, nil, true},
		{"fixed", []widget.WindowOpt{widget.WindowOpts.Title("Map")}, nil, false},
		{"holding a button", []widget.WindowOpt{widget.WindowOpts.Draggable(), button()}, nil, false},
		{"hidden", []widget.WindowOpt{widget.WindowOpts.Draggable()}, hide, false},
		{"disabled", []widget.WindowOpt{widget.WindowOpts.Draggable()}, disable, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			is := is.New(t)
			w := widget.NewWindow(append([]widget.WindowOpt{widget.WindowOpts.Contents(widget.NewContainer())}, c.opts...)...)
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
