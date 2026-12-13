package widget_test

import (
	img "image"
	"runtime"
	"testing"
	"weak"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/input"
	"github.com/ebitenui/ebitenui/themes"
	"github.com/ebitenui/ebitenui/uitest"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/matryer/is"
)

// Setting a UI's input layers up, which it does every frame, allocates
// nothing: a list's scroll container and slider, a slider, a
// focusable child raised to a layer of its own, a resizeable window and an
// open combo button keep their layers from frame to frame, and the UI what
// they raise.
func TestInputLayers_SetUpWithoutAllocating(t *testing.T) {
	is := is.New(t)
	list := newList(t, widget.ListOpts.Entries([]any{"a", "b"}), widget.ListOpts.EntryLabelFunc(func(e any) string { return e.(string) }))
	raised := widget.NewContainer()
	raised.AddChild(newButton(t, widget.ButtonOpts.WidgetOpts(widget.WidgetOpts.ElevateLayer(true))))
	window := widget.NewWindow(widget.WindowOpts.Contents(widget.NewContainer()), widget.WindowOpts.Resizeable())
	window.SetLocation(img.Rect(0, 0, 100, 100))
	combo := newComboButton(t)
	combo.ContentVisible = true
	var state widget.UIState
	layerers := []input.Layerer{list, newSlider(t), raised, window, combo}
	for _, l := range []widget.HasWidget{list, layerers[1].(widget.HasWidget), raised, window.GetContainer(), combo} {
		l.GetWidget().SetUIState(&state)
	}

	state.SetupInputLayers(layerers)
	raisedInAFrame := state.Raised()
	is.Equal(testing.AllocsPerRun(100, func() { state.SetupInputLayers(layerers) }), 0.0)
	is.Equal(state.Raised(), raisedInAFrame) // the last frame's, not every frame's
}

// A window's layer follows the window from frame to frame: it covers the
// screen while the window is modal, and blocks the widgets under it unless
// the window is ephemeral.
func TestWindow_LayerFollowsTheWindow(t *testing.T) {
	is := is.New(t)

	w := widget.NewWindow(widget.WindowOpts.Contents(widget.NewContainer()))
	w.SetLocation(img.Rect(0, 0, 100, 100))
	var layers input.Layers
	setUp := func() { layers.Setup([]input.Layerer{w}) }
	setUp()
	is.True(!w.Layer().FullScreen && w.Layer().BlockLower)
	w.Modal = true
	setUp()
	is.True(w.Layer().FullScreen)
	w.Ephemeral = true
	setUp()
	is.True(!w.Layer().BlockLower)
}

// A widget raised to a layer of its own takes the pointer within its rect
// from the widgets under it, and leaves it to them outside.
func TestElevateLayer_BlocksWhatIsUnderWithinItsRect(t *testing.T) {
	is := is.New(t)
	var clicks []string
	button := func(name string, opts ...widget.WidgetOpt) *widget.Button {
		return widget.NewButton(widget.ButtonOpts.TextLabel(name), widget.ButtonOpts.WidgetOpts(opts...),
			widget.ButtonOpts.ClickedHandler(func(*widget.ButtonClickedEventArgs) { clicks = append(clicks, name) }))
	}
	under, over := button("under"), button("over", widget.WidgetOpts.ElevateLayer(true))
	root := widget.NewContainer() // no layout: each where it is put
	root.AddChild(under, over)
	under.SetLocation(img.Rect(0, 0, 200, 60))
	over.SetLocation(img.Rect(0, 0, 100, 60))
	ui := &ebitenui.UI{Container: root, PrimaryTheme: themes.GetBasicDarkTheme()}
	drv := uitest.New(t, 640, 480, ui.Update, ui.Draw)
	drv.Frames(1)

	drv.ClickIn(img.Rect(40, 20, 60, 40))
	is.Equal(clicks, []string{"over"})
	clicks = nil
	drv.ClickIn(img.Rect(140, 20, 160, 40))
	is.Equal(clicks, []string{"under"})
}

// The pointer on a widget raised to an input layer of its own, as a scroll
// view's content, is still on the widgets holding it: moving onto a scroll
// view, a panel holding it keeps the pointer, telling of no exit, and its
// tooltip shows. A scroll view over a widget that doesn't hold it takes the
// pointer from that widget.
func TestElevateLayer_PointerStaysOnTheWidgetsHoldingIt(t *testing.T) {
	is := is.New(t)
	exits, entered := 0, 0
	tip := textTip("Tip")
	view := scrollView(t, widget.WidgetOpts.MinSize(100, 40))
	panel := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout(widget.RowLayoutOpts.Padding(widget.NewInsetsSimple(10)))),
		widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.ToolTip(tip), widget.WidgetOpts.CursorExitHandler(func(*widget.CursorExitEventArgs) { exits++ })))
	panel.AddChild(view)
	under := widget.NewContainer(widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.MinSize(100, 40),
		widget.WidgetOpts.CursorEnterHandler(func(*widget.CursorEnterEventArgs) { entered++ })))
	stack := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewStackedLayout()))
	stack.AddChild(under, scrollView(t, widget.WidgetOpts.MinSize(100, 40)))
	ui, drv := column(t, panel, stack)
	drv.Cursor = panel.GetWidget().Rect.Min.Add(img.Pt(3, 3))
	drv.Frames(2)
	is.True(ui.IsWindowOpen(tip.Window()))
	drv.Cursor = center(view.GetWidget().Rect)
	drv.Frames(2)
	is.True(ui.IsWindowOpen(tip.Window())) // still on the panel
	is.Equal(exits, 0)
	drv.Cursor = center(stack.GetWidget().Rect)
	drv.Frames(2)
	is.Equal([]int{exits, entered}, []int{1, 0}) // off the panel, and not on the widget under the view
}

// A UI keeps no widget it dropped: a closed window, with a scroll view in it
// raised to an input layer of its own, is freed once the UI draws again.
func TestInputLayers_KeepNothingDropped(t *testing.T) {
	is := is.New(t)
	ui, drv := column(t)
	gone := func() weak.Pointer[widget.ScrollContainer] {
		view := scrollView(t, widget.WidgetOpts.MinSize(100, 40))
		w := widget.NewWindow(filledBy(view), widget.WindowOpts.Location(img.Rect(0, 0, 100, 40)))
		ui.AddWindow(w)
		drv.Frames(2)
		w.Close()
		return weak.Make(view)
	}()
	drv.Frames(2)
	runtime.GC()
	is.True(gone.Value() == nil)
	runtime.KeepAlive(ui) // the UI lives on: only what it dropped goes
}

// closing is a widget that closes its window as it updates, as a handler
// of a widget before others in the window may.
type closing struct {
	*simpleWidget
	close func()
}

func (c *closing) Update(*widget.UpdateObject) {
	if c.close != nil {
		c.close()
	}
}

// A window closing as it updates leaves the widgets after it in no UI for
// the rest of the update: one with a tooltip, over the corner a pointer in
// no UI reads as, under another window there, finds the pointer not on it.
func TestInputLayers_WidgetOfAClosingWindowUnderAnother(t *testing.T) {
	is := is.New(t)
	tip := textTip("Tip")
	closer := &closing{simpleWidget: newSimpleWidget(10, 10, nil)}
	tipped := widget.NewContainer(widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.ToolTip(tip)))
	contents := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewStackedLayout()))
	contents.AddChild(closer, tipped)
	corner := img.Rect(-20, -20, 60, 60) // over (-1, -1)
	under := widget.NewWindow(widget.WindowOpts.Contents(contents), widget.WindowOpts.Location(corner))
	over := widget.NewWindow(filledBy(widget.NewContainer()), widget.WindowOpts.Location(corner), widget.WindowOpts.DrawLayer(1))
	ui, drv := column(t)
	closeUnder := ui.AddWindow(under)
	ui.AddWindow(over)
	drv.Frames(1) // the windows' layers drawn
	closer.close = closeUnder
	drv.Frames(1)
	is.True(!ui.IsWindowOpen(under))
	is.True(!ui.IsWindowOpen(tip.Window()))
}
