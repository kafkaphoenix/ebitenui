package ebitenui_test

import (
	"image"
	"image/color"
	"testing"

	"github.com/ebitenui/ebitenui"
	eimage "github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/uitest"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/matryer/is"
)

// A window with a transition stays in the UI on its way out and leaves at
// the end; added again on its way out, it comes back instead.
func TestUI_WindowTransition(t *testing.T) {
	is := is.New(t)

	ui := newThemedUI(textTheme(color.White))
	w := widget.NewWindow(
		widget.WindowOpts.Contents(widget.NewContainer()),
		widget.WindowOpts.Transition(widget.WindowTransition{Duration: 4, In: widget.WindowMotion{Offset: image.Pt(0, 40)}}),
	)
	w.SetLocation(image.Rect(0, 0, 100, 50))
	update := func(n int) {
		for range n {
			ui.Update()
		}
	}

	closeWindow := ui.AddWindow(w)
	update(4)
	closeWindow()
	update(2)
	is.True(ui.IsWindowOpen(w)) // on its way out

	ui.AddWindow(w)
	update(4)
	is.True(ui.IsWindowOpen(w)) // came back
	is.True(!w.Closing())

	w.Close()
	update(4)
	is.True(!ui.IsWindowOpen(w)) // out
}

// A modal window takes the pointer from the widgets under it: a click on
// a button behind it clicks nothing.
func TestUI_ModalWindowBlocksTheWidgetsUnder(t *testing.T) {
	is := is.New(t)
	clicks := 0
	look := eimage.NewNineSliceColor(color.White)
	b := widget.NewButton(widget.ButtonOpts.Image(&widget.ButtonImage{Idle: look, Pressed: look}),
		widget.ButtonOpts.WidgetOpts(widget.Opts.MinSize(100, 50)),
		widget.ButtonOpts.ClickedHandler(func(*widget.ButtonClickedEventArgs) { clicks++ }))
	root := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout()))
	root.AddChild(b)
	ui := &ebitenui.UI{KeyFocus: true, Container: root}
	drv := uitest.New(t, 200, 100, ui.Update, ui.Draw)
	drv.Frames(1)
	drv.Click(image.Pt(50, 25))
	is.Equal(clicks, 1) // clickable

	w := widget.NewWindow(widget.WindowOpts.Contents(widget.NewContainer()), widget.WindowOpts.Modal(),
		widget.WindowOpts.Location(image.Rect(150, 0, 200, 50)))
	ui.AddWindow(w)
	drv.Frames(1)
	drv.Click(image.Pt(50, 25))
	is.Equal(clicks, 1) // behind the modal window: no click
}

// The UI keeps nothing of a window once it closes: neither its handlers
// nor, for one that took the focus, the widget focused before.
func TestUI_KeepsNothingOfAWindowClosed(t *testing.T) {
	is := is.New(t)

	took, first := newFocusWindow(image.Rect(0, 40, 60, 80))
	took.FocusOnOpen = first
	plain, _ := newFocusWindow(image.Rect(0, 100, 60, 140))
	ui := focusUI(focusButton(image.Rect(10, 10, 60, 30)))
	useDevices(t, ui)
	ui.AddWindow(took)
	ui.AddWindow(plain)
	ui.Update()
	is.Equal(ui.WindowsKept(), 2)

	took.Close()
	plain.Close()
	ui.Update()
	is.Equal(ui.WindowsKept(), 0)
}
