package ebitenui_test

import (
	"image"
	"image/color"
	"slices"
	"testing"

	"github.com/ebitenui/ebitenui"

	"github.com/ebitenui/ebitenui/event"
	eimage "github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/uitest"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/matryer/is"
)

// focusButton returns a button placed at rect.
func focusButton(rect image.Rectangle, opts ...widget.ButtonOpt) *widget.Button {
	img := eimage.NewNineSliceColor(color.White)
	b := widget.NewButton(append(opts, widget.ButtonOpts.Image(&widget.ButtonImage{Idle: img, Pressed: img}))...)
	b.GetWidget().Rect = rect
	return b
}

// focusUI returns a UI holding widgets where they are placed; its container
// has no layout, so they stay there.
func focusUI(widgets ...widget.PreferredSizeLocateableWidget) *ebitenui.UI {
	ui := &ebitenui.UI{KeyFocus: true, Container: widget.NewContainer()}
	ui.Container.AddChild(widgets...)
	return ui
}

// focusGrid lays out three rows of three buttons, 40 by 20, 10 apart, and
// returns them by row and column.
func focusGrid() (*ebitenui.UI, [3][3]*widget.Button) {
	var g [3][3]*widget.Button
	all := make([]widget.PreferredSizeLocateableWidget, 0, 9)
	for r := range 3 {
		for c := range 3 {
			g[r][c] = focusButton(image.Rect(c*50, r*30, c*50+40, r*30+20))
			all = append(all, g[r][c])
		}
	}
	return focusUI(all...), g
}

// Without links of its own, a widget passes the focus to the nearest one in
// the direction asked, diagonals included; at an edge it keeps it.
func TestUI_ChangeFocusToTheNearestInADirection(t *testing.T) {
	is := is.New(t)

	ui, g := focusGrid()
	for _, step := range []struct {
		from *widget.Button
		dir  widget.FocusDirection
		want *widget.Button
	}{
		{g[1][1], widget.FocusEast, g[1][2]},
		{g[1][0], widget.FocusEast, g[1][1]}, // the nearer of two in the row
		{g[1][1], widget.FocusWest, g[1][0]},
		{g[1][1], widget.FocusNorth, g[0][1]},
		{g[1][1], widget.FocusSouth, g[2][1]},
		{g[1][1], widget.FocusNortheast, g[0][2]},
		{g[1][1], widget.FocusSoutheast, g[2][2]},
		{g[1][1], widget.FocusSouthwest, g[2][0]},
		{g[1][2], widget.FocusEast, g[1][2]}, // nothing further east
		{g[0][0], widget.FocusNorthwest, g[0][0]},
	} {
		ui.SetFocusedWidget(step.from)
		ui.ChangeFocus(step.dir)
		is.Equal(ui.GetFocusedWidget(), step.want)
		is.True(step.want.IsFocused())
	}
}

// A widget in the same row, or column, wins over a nearer one beside it.
func TestUI_ChangeFocusKeepsToTheRow(t *testing.T) {
	is := is.New(t)

	from := focusButton(image.Rect(0, 0, 40, 20))
	far := focusButton(image.Rect(300, 0, 340, 20))
	beside := focusButton(image.Rect(50, 30, 90, 50)) // nearer, one row down
	ui := focusUI(from, far, beside)

	ui.SetFocusedWidget(from)
	ui.ChangeFocus(widget.FocusEast)
	is.Equal(ui.GetFocusedWidget(), far)

	bottom := focusButton(image.Rect(0, 300, 40, 320))
	above := focusButton(image.Rect(0, 0, 40, 20))
	aside := focusButton(image.Rect(50, 250, 90, 270)) // nearer, one column across
	ui = focusUI(bottom, above, aside)
	ui.SetFocusedWidget(bottom)
	ui.ChangeFocus(widget.FocusNorth)
	is.Equal(ui.GetFocusedWidget(), above)
}

// A link set for a direction wins; a disabled widget is passed over.
func TestUI_ChangeFocusFollowsLinksAndSkipsDisabled(t *testing.T) {
	is := is.New(t)

	ui, g := focusGrid()
	g[1][1].AddFocus(widget.FocusEast, g[2][0])
	ui.SetFocusedWidget(g[1][1])
	ui.ChangeFocus(widget.FocusEast)
	is.Equal(ui.GetFocusedWidget(), g[2][0]) // the link

	g[1][0].GetWidget().Disabled = true
	g[1][1].AddFocus(widget.FocusWest, g[1][0])
	ui.SetFocusedWidget(g[1][1])
	ui.ChangeFocus(widget.FocusWest)
	is.True(ui.GetFocusedWidget() != g[1][0]) // a link to a disabled widget gives way to the search

	g[0][1].GetWidget().Disabled = true
	ui.SetFocusedWidget(g[1][1])
	ui.ChangeFocus(widget.FocusNorth)
	is.True(ui.GetFocusedWidget() != g[0][1])                                     // not the disabled one
	is.True(ui.GetFocusedWidget() == g[0][0] || ui.GetFocusedWidget() == g[0][2]) // the row above
}

// Shift-Tab from the first widget wraps to the last and keeps track of it.
func TestUI_ChangeFocusPreviousWraps(t *testing.T) {
	is := is.New(t)

	ui, g := focusGrid()
	ui.SetFocusedWidget(g[0][0])
	ui.ChangeFocus(widget.FocusPrevious)
	is.Equal(ui.GetFocusedWidget(), g[2][2])
	is.True(!g[0][0].IsFocused())
}

// ActivateFocused clicks the focused button, as Enter does; it does nothing
// without a focused widget, for a disabled one, or for one that neither
// clicks nor submits, as a slider.
func TestUI_ActivateFocused(t *testing.T) {
	is := is.New(t)

	clicks := 0
	b := focusButton(image.Rect(0, 0, 40, 20), widget.ButtonOpts.ClickedHandler(func(*widget.ButtonClickedEventArgs) { clicks++ }))
	ui := focusUI(b)

	is.True(!ui.ActivateFocused()) // nothing focused
	ui.SetFocusedWidget(b)
	is.True(ui.ActivateFocused())
	event.ExecuteDeferred()
	is.Equal(clicks, 1)

	b.GetWidget().Disabled = true
	is.True(!ui.ActivateFocused())
	event.ExecuteDeferred()
	is.Equal(clicks, 1)

	ui.SetFocusedWidget(widget.NewSlider())
	is.True(!ui.ActivateFocused())
}

// With GamepadFocus on, the gamepads' D-pad moves the focus and their bottom
// face button activates the focused widget; off, gamepads do nothing. Two
// gamepads pressing together act once.
func TestUI_GamepadFocus(t *testing.T) {
	is := is.New(t)

	clicks := 0
	left := focusButton(image.Rect(0, 0, 40, 20))
	middle := focusButton(image.Rect(50, 0, 90, 20), widget.ButtonOpts.ClickedHandler(func(*widget.ButtonClickedEventArgs) { clicks++ }))
	right := focusButton(image.Rect(100, 0, 140, 20))
	ui := focusUI(left, middle, right)
	ui.SetFocusedWidget(left)
	d := uitest.Use(t)
	d.Pads = make([]uitest.Pad, 2)
	// tap holds b on the pads given for two updates, then lets go.
	tap := func(b ebiten.StandardGamepadButton, pads ...int) {
		for _, down := range []bool{true, true, false} {
			for _, p := range pads {
				d.Pads[p].Buttons[b] = down
			}
			ui.Update()
			event.ExecuteDeferred()
		}
	}

	tap(ebiten.StandardGamepadButtonLeftRight, 0)
	is.True(ui.GetFocusedWidget() == left) // off by default
	ui.SetFocusedWidget(middle)
	tap(ebiten.StandardGamepadButtonRightBottom, 0)
	is.Equal(clicks, 0) // nor activates
	ui.SetFocusedWidget(left)

	ui.GamepadFocus = true
	tap(ebiten.StandardGamepadButtonLeftRight, 0, 1)
	is.True(ui.GetFocusedWidget() == middle) // both pads at once: one step

	tap(ebiten.StandardGamepadButtonRightBottom, 1)
	is.Equal(clicks, 1) // the bottom face button, on either pad
}

// The focus leaves a widget that can no longer take it as the UI next
// updates, for the next one: one disabled, hidden, taken out of the UI, or
// in a window closed.
func TestUI_FocusLeavesAWidgetThatCannotTakeIt(t *testing.T) {
	for name, lose := range map[string]func(ui *ebitenui.UI, b *widget.Button, w *widget.Window){
		"disabled": func(_ *ebitenui.UI, b *widget.Button, _ *widget.Window) { b.GetWidget().Disabled = true },
		"hidden": func(_ *ebitenui.UI, b *widget.Button, _ *widget.Window) {
			b.GetWidget().SetVisibility(widget.VisibilityHide)
		},
		"removed": func(ui *ebitenui.UI, b *widget.Button, _ *widget.Window) { ui.Container.RemoveChild(b) },
		"in a window closed": func(_ *ebitenui.UI, _ *widget.Button, w *widget.Window) {
			w.Close()
		},
	} {
		t.Run(name, func(t *testing.T) {
			is := is.New(t)
			other := focusButton(image.Rect(10, 10, 60, 30))
			b := focusButton(image.Rect(10, 40, 60, 60))
			ui := focusUI(other)
			var w *widget.Window
			if name == "in a window closed" {
				contents := widget.NewContainer()
				contents.AddChild(b)
				w = widget.NewWindow(widget.WindowOpts.Contents(contents))
				ui.AddWindow(w)
				w.SetLocation(image.Rect(100, 100, 200, 200))
				b.GetWidget().Rect = image.Rect(110, 110, 160, 130)
			} else {
				ui.Container.AddChild(b)
			}
			useDevices(t, ui)
			ui.SetFocusedWidget(b)
			ui.Update()
			is.True(ui.GetFocusedWidget() == b)

			lose(ui, b, w)
			ui.Update()
			is.True(ui.GetFocusedWidget() == other)
			is.True(!b.IsFocused())
		})
	}
}

// A press on a disabled widget takes the focus away, as a press on
// nothing that takes it does.
func TestUI_APressOnADisabledWidgetTakesTheFocusAway(t *testing.T) {
	is := is.New(t)
	focused := focusButton(image.Rect(10, 10, 60, 30))
	disabled := focusButton(image.Rect(10, 40, 60, 60))
	disabled.GetWidget().Disabled = true
	ui := focusUI(focused, disabled)
	d, _ := useDevices(t, ui)
	ui.SetFocusedWidget(focused)
	ui.Update()
	for _, down := range []bool{true, false} {
		d.Cursor, d.Mouse[ebiten.MouseButtonLeft] = image.Pt(30, 50), down
		ui.Update()
		event.ExecuteDeferred()
	}
	is.True(ui.GetFocusedWidget() == nil)
	is.True(!focused.IsFocused())
}

// The UI has the focus while a widget holds it or a modal window is open;
// clearing it takes it off the widget, which is told.
func TestUI_HasFocusAndClearFocus(t *testing.T) {
	is := is.New(t)

	b := focusButton(image.Rect(0, 0, 40, 20))
	ui := focusUI(b)
	drv := uitest.New(t, 320, 240, ui.Update, ui.Draw)
	drv.Frames(1)
	is.True(!ui.HasFocus())
	ui.SetFocusedWidget(b)
	is.True(ui.HasFocus() && b.IsFocused())
	ui.ClearFocus()
	is.True(!ui.HasFocus() && !b.IsFocused())
	is.True(ui.GetFocusedWidget() == nil)

	ui.AddWindow(widget.NewWindow(widget.WindowOpts.Contents(widget.NewContainer()), widget.WindowOpts.Modal(),
		widget.WindowOpts.Location(image.Rect(100, 100, 140, 140))))
	is.True(ui.HasFocus()) // a modal window open
}

// focusWindow opens a window in ui at rect holding a button, 40 by 20, at
// its top left, and returns the window and the button.
func focusWindow(ui *ebitenui.UI, rect image.Rectangle, opts ...widget.WindowOpt) (*widget.Window, *widget.Button) {
	b := focusButton(image.Rect(rect.Min.X+5, rect.Min.Y+5, rect.Min.X+45, rect.Min.Y+25))
	contents := widget.NewContainer()
	contents.AddChild(b)
	w := widget.NewWindow(append(opts, widget.WindowOpts.Contents(contents), widget.WindowOpts.Location(rect))...)
	ui.AddWindow(w)
	return w, b
}

// tabRound returns the widgets FocusNext moves the focus to n times, from
// nothing focused.
func tabRound(ui *ebitenui.UI, n int) []widget.Focuser {
	ui.ClearFocus()
	got := make([]widget.Focuser, n)
	for i := range got {
		ui.ChangeFocus(widget.FocusNext)
		got[i] = ui.GetFocusedWidget()
	}
	return got
}

// The focus order is the order the UI draws in: the windows under the
// container, the container, the windows over it. With a modal window open,
// it is that window's and those opened over it, as a menu opened in a
// dialog; a hidden modal window holds no focus back.
func TestUI_ChangeFocusFollowsTheDrawOrder(t *testing.T) {
	is := is.New(t)
	b := focusButton(image.Rect(0, 0, 40, 20))
	ui := focusUI(b)
	_, under := focusWindow(ui, image.Rect(100, 0, 160, 40), widget.WindowOpts.DrawLayer(-1))
	_, over := focusWindow(ui, image.Rect(200, 0, 260, 40))
	is.True(slices.Equal(tabRound(ui, 3), []widget.Focuser{under, b, over}))

	modal, inModal := focusWindow(ui, image.Rect(0, 100, 60, 140), widget.WindowOpts.Modal())
	_, menu := focusWindow(ui, image.Rect(100, 100, 160, 140))
	is.True(slices.Equal(tabRound(ui, 3), []widget.Focuser{inModal, menu, inModal}))

	modal.GetContainer().GetWidget().SetVisibility(widget.VisibilityHide)
	is.True(slices.Equal(tabRound(ui, 4), []widget.Focuser{under, b, over, menu}))
}

// With DisableDefaultFocus the focus keys move no focus, the game moving
// it; without, they do.
func TestUI_DisableDefaultFocus(t *testing.T) {
	is := is.New(t)

	b := focusButton(image.Rect(0, 0, 40, 20))
	ui := focusUI(b)
	ui.DisableDefaultFocus = true
	drv := uitest.New(t, 320, 240, ui.Update, ui.Draw)
	drv.Frames(1)
	drv.Key(ebiten.KeyTab)
	is.True(ui.GetFocusedWidget() == nil)
	ui.DisableDefaultFocus = false
	drv.Key(ebiten.KeyTab)
	is.True(ui.GetFocusedWidget() == b)
}
