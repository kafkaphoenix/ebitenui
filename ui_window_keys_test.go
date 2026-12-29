package ebitenui_test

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

// keyPlace is where a keyWindow opens.
var keyPlace = image.Rect(100, 100, 300, 236)

// keyWindow is a window at keyPlace titled "Notes" in a UI with the keys'
// and the gamepads' focus over a button of the UI's own at 0, 0: what the
// window tells, the clicks of its button, if any, and the calls of
// BackHandler.
type keyWindow struct {
	w              *widget.Window
	button, other  *widget.Button
	ui             *ebitenui.UI
	drv            *uitest.Driver
	diffs          []image.Point
	moves, resizes []image.Rectangle
	clicks, backs  int
}

// keyUI returns a keyWindow's UI and driver, its window still to open.
func keyUI(t *testing.T) *keyWindow {
	t.Helper()
	k := &keyWindow{other: focusButton(image.Rect(0, 0, 40, 20))}
	k.ui = focusUI(k.other)
	k.ui.GamepadFocus, k.ui.PrimaryTheme = true, themes.GetBasicDarkTheme()
	k.ui.BackHandler = func() { k.backs++ }
	k.drv = uitest.New(t, 640, 480, k.ui.Update, k.ui.Draw)
	return k
}

// windowOpts are the window's title, the handlers keeping what it tells,
// then opts.
func (k *keyWindow) windowOpts(opts []widget.WindowOpt) []widget.WindowOpt {
	return append([]widget.WindowOpt{widget.WindowOpts.Title("Notes"),
		widget.WindowOpts.DragHandler(func(a *widget.WindowDraggedEventArgs) { k.diffs = append(k.diffs, a.Diff) }),
		widget.WindowOpts.MoveHandler(func(a *widget.WindowChangedEventArgs) { k.moves = append(k.moves, a.Rect) }),
		widget.WindowOpts.ResizeHandler(func(a *widget.WindowChangedEventArgs) { k.resizes = append(k.resizes, a.Rect) }),
	}, opts...)
}

// newKeyWindow opens a keyWindow from opts holding a button (focusWindow),
// focused.
func newKeyWindow(t *testing.T, opts ...widget.WindowOpt) *keyWindow {
	t.Helper()
	k := keyUI(t)
	k.w, k.button = focusWindow(k.ui, keyPlace, k.windowOpts(opts)...)
	k.button.ClickedEvent.AddHandler(func(*widget.ButtonClickedEventArgs) { k.clicks++ })
	k.ui.SetFocusedWidget(k.button)
	k.drv.Frames(1)
	return k
}

// newStopWindow opens a keyWindow from opts with nothing inside that takes
// the focus, and focuses nothing.
func newStopWindow(t *testing.T, opts ...widget.WindowOpt) *keyWindow {
	t.Helper()
	k := keyUI(t)
	k.w = widget.NewWindow(append(k.windowOpts(opts), widget.WindowOpts.Contents(widget.NewContainer()),
		widget.WindowOpts.Location(keyPlace))...)
	k.ui.AddWindow(k.w)
	k.drv.Frames(1)
	return k
}

func (k *keyWindow) rect() image.Rectangle { return k.w.GetContainer().GetWidget().Rect }

// The Menu key, with the focus in a window and no context menu to open,
// has the keys move the window: each direction a step, told as it moves,
// Ctrl and a direction resizing it; Enter keeps it there, telling of the
// move and the resize once. The keys meanwhile reach no widget: Enter
// clicks nothing until the move is done.
func TestUI_MenuMovesTheFocusedWindowByKeys(t *testing.T) {
	is := is.New(t)
	k := newKeyWindow(t, widget.WindowOpts.Draggable(), widget.WindowOpts.Resizeable())
	r := k.rect()
	k.drv.Key(ebiten.KeyContextMenu)
	is.True(k.ui.MovingWindow() == k.w)
	k.drv.Key(ebiten.KeyRight)
	k.drv.Key(ebiten.KeyDown)
	is.Equal(k.rect(), r.Add(image.Pt(16, 16)))
	is.Equal(k.diffs, []image.Point{{16, 0}, {0, 16}})
	k.drv.Key(ebiten.KeyRight, ebiten.KeyControl)
	k.drv.Key(ebiten.KeyUp, ebiten.KeyControl)
	moved := image.Rectangle{Min: r.Min.Add(image.Pt(16, 16)), Max: r.Max.Add(image.Pt(32, 0))}
	is.Equal(k.rect(), moved)
	is.Equal(len(k.diffs), 2)                // resizing tells of no drag
	is.Equal(len(k.moves)+len(k.resizes), 0) // told once done
	k.drv.Key(ebiten.KeyEnter)
	is.True(k.ui.MovingWindow() == nil)
	is.Equal(k.clicks, 0)
	is.Equal(k.moves, []image.Rectangle{moved})
	is.Equal(k.resizes, []image.Rectangle{moved})
	k.drv.Key(ebiten.KeyEnter)
	is.Equal(k.clicks, 1) // the keys the widgets' again
	is.True(k.ui.MovingWindow() == nil)
}

// Back puts the window the keys move back where it was, telling of the
// drag back, and of no move; the window stays open, and BackHandler is not
// called.
func TestUI_BackPutsTheWindowBack(t *testing.T) {
	is := is.New(t)
	k := newKeyWindow(t, widget.WindowOpts.Draggable(), widget.WindowOpts.CloseButton())
	r := k.rect()
	k.drv.Key(ebiten.KeyContextMenu)
	k.drv.Key(ebiten.KeyRight)
	k.drv.Key(ebiten.KeyRight)
	k.drv.Key(ebiten.KeyEscape)
	is.True(k.ui.MovingWindow() == nil)
	is.Equal(k.rect(), r)
	is.Equal(k.diffs, []image.Point{{16, 0}, {16, 0}, {-32, 0}})
	is.Equal(len(k.moves), 0)
	is.True(k.ui.IsWindowOpen(k.w))
	is.Equal(k.backs, 0)
}

// A gamepad's Menu button starts the move; the left stick moves the window
// a step a push, the right stick resizes it as far as it is pushed, 12
// pixels an update all the way; A keeps it, activating nothing.
func TestUI_AGamepadMovesTheFocusedWindow(t *testing.T) {
	is := is.New(t)
	k := newKeyWindow(t, widget.WindowOpts.Draggable(), widget.WindowOpts.Resizeable())
	r := k.rect()
	k.drv.Button(ebiten.StandardGamepadButtonCenterRight)
	is.True(k.ui.MovingWindow() == k.w)
	k.drv.Stick(ebiten.StandardGamepadAxisLeftStickHorizontal, 1, 1)
	k.drv.Stick(ebiten.StandardGamepadAxisRightStickVertical, 1, 10)
	k.drv.Stick(ebiten.StandardGamepadAxisRightStickHorizontal, -0.6, 2)
	k.drv.Button(ebiten.StandardGamepadButtonRightBottom)
	is.True(k.ui.MovingWindow() == nil)
	want := image.Rectangle{Min: r.Min.Add(image.Pt(16, 0)), Max: r.Max.Add(image.Pt(16-12, 120))} // 6 an update to the left
	is.Equal(k.rect(), want)
	is.Equal(k.clicks, 0)
	is.Equal(k.moves, []image.Rectangle{want})
}

// The move ends, the window kept where the keys moved it, by Menu, or as
// the left button is pressed, here on the focused button, which takes the
// click, as the focus moves, or as the window closes. Moved only, the
// window tells of no resize.
func TestUI_TheKeysMoveEnds(t *testing.T) {
	for _, c := range []struct {
		name   string
		end    func(k *keyWindow)
		clicks int
	}{
		{"Menu", func(k *keyWindow) { k.drv.Key(ebiten.KeyContextMenu) }, 0},
		{"a click", func(k *keyWindow) { k.drv.ClickIn(k.button.GetWidget().Rect) }, 1},
		{"the focus moved", func(k *keyWindow) { k.drv.Key(ebiten.KeyTab) }, 0},
		{"closed", func(k *keyWindow) { k.w.Close(); k.drv.Frames(1) }, 0},
	} {
		t.Run(c.name, func(t *testing.T) {
			is := is.New(t)
			k := newKeyWindow(t, widget.WindowOpts.Draggable())
			r := k.rect()
			k.drv.Key(ebiten.KeyContextMenu)
			k.drv.Key(ebiten.KeyLeft)
			c.end(k)
			is.True(k.ui.MovingWindow() == nil)
			is.Equal(k.moves, []image.Rectangle{r.Sub(image.Pt(16, 0))})
			is.Equal(len(k.resizes), 0)
			is.Equal(k.clicks, c.clicks)
		})
	}
}

// The keys moving another window end the move of the first, kept.
func TestUI_TheKeysMoveOneWindowAtATime(t *testing.T) {
	is := is.New(t)
	k := newKeyWindow(t, widget.WindowOpts.Draggable())
	r := k.rect()
	other, _ := focusWindow(k.ui, image.Rect(400, 100, 500, 200), widget.WindowOpts.Draggable())
	k.drv.Key(ebiten.KeyContextMenu)
	k.drv.Key(ebiten.KeyDown)
	is.True(k.ui.MoveWindowByKeys(other))
	is.True(k.ui.MovingWindow() == other)
	k.drv.Frames(1) // the events run
	is.Equal(k.moves, []image.Rectangle{r.Add(image.Pt(0, 16))})
}

// Each step places the window from where the move began, as far as the
// keys moved it since, not from where a drag handler left it: snapped to
// a grid of 40 pixels, three steps of 16 to the right take it from 100 to
// 160, though the first two each leave it at 120.
func TestUI_TheKeysMoveFromWhereTheyBegan(t *testing.T) {
	is := is.New(t)
	k := newKeyWindow(t, widget.WindowOpts.Draggable(), widget.WindowOpts.DragHandler(func(a *widget.WindowDraggedEventArgs) {
		r := a.Window.GetContainer().GetWidget().Rect
		a.Window.SetLocation(r.Add(image.Pt((r.Min.X+20)/40*40-r.Min.X, 0)))
	}))
	k.drv.Key(ebiten.KeyContextMenu)
	for range 3 {
		k.drv.Key(ebiten.KeyRight)
	}
	is.Equal(k.rect().Min.X, 160)
}

// A window that only resizes resizes by the directions alone, keeping a
// pixel at least, and tells of no move; a minimized one, its size kept
// while minimized, moves by them even with Ctrl held; one that only moves
// doesn't resize by the right stick; one that neither moves nor resizes,
// or isn't open, isn't moved by the keys, and Menu leaves it be.
func TestUI_WhatTheKeysMove(t *testing.T) {
	is := is.New(t)
	k := newKeyWindow(t, widget.WindowOpts.Resizeable())
	r := k.rect()
	k.drv.Key(ebiten.KeyContextMenu)
	k.drv.Key(ebiten.KeyRight)
	is.Equal(k.rect(), image.Rectangle{Min: r.Min, Max: r.Max.Add(image.Pt(16, 0))})
	for range 14 {
		k.drv.Key(ebiten.KeyLeft)
	}
	is.Equal(k.rect().Dx(), 200+16-13*16) // the 14th step would leave it none
	k.drv.Key(ebiten.KeyEnter)
	is.Equal(len(k.diffs)+len(k.moves), 0)
	is.Equal(len(k.resizes), 1)

	k = newKeyWindow(t, widget.WindowOpts.Draggable(), widget.WindowOpts.Resizeable())
	k.w.SetMinimized(true)
	k.drv.Frames(1) // its button hidden, the focus leaves it: the game starts the move
	r = k.rect()
	is.True(k.ui.MoveWindowByKeys(k.w))
	k.drv.Key(ebiten.KeyRight, ebiten.KeyControl)
	is.Equal(k.rect(), r.Add(image.Pt(16, 0)))

	k = newKeyWindow(t, widget.WindowOpts.Draggable())
	r = k.rect()
	k.drv.Key(ebiten.KeyContextMenu)
	k.drv.Stick(ebiten.StandardGamepadAxisRightStickVertical, 1, 4)
	is.Equal(k.rect(), r)

	k = newKeyWindow(t)
	k.drv.Key(ebiten.KeyContextMenu)
	is.True(k.ui.MovingWindow() == nil)
	is.True(!k.ui.MoveWindowByKeys(k.w))
	closed := widget.NewWindow(widget.WindowOpts.Contents(widget.NewContainer()), widget.WindowOpts.Draggable())
	is.True(!k.ui.MoveWindowByKeys(closed))
	is.True(!k.ui.MoveWindowByKeys(nil))
}

// Menu on a widget in a window with a context menu opens the menu, and the
// keys move no window: Escape, pressed as Menu is let go, closes the menu,
// though nothing in it takes the focus.
func TestUI_AContextMenuTakesMenuFirst(t *testing.T) {
	is := is.New(t)
	k := newKeyWindow(t, widget.WindowOpts.Draggable())
	k.button.GetWidget().ContextMenu = widget.NewContainer(widget.ContainerOpts.WidgetOpts(widget.Opts.MinSize(60, 40)))
	k.drv.Keys[ebiten.KeyContextMenu] = true
	k.drv.Frames(1)
	menu := k.button.GetWidget().ContextMenuWindow
	is.True(k.ui.IsWindowOpen(menu))
	k.drv.Keys[ebiten.KeyContextMenu], k.drv.Keys[ebiten.KeyEscape] = false, true
	k.drv.Frames(1)
	k.drv.Keys[ebiten.KeyEscape] = false
	k.drv.Frames(1)
	is.True(!k.ui.IsWindowOpen(menu))
	is.True(k.ui.MovingWindow() == nil)
}

// Back closes the window holding the focus when the player can close it, by
// its close button or a click, rather than calling BackHandler, which it
// calls for any other window.
func TestUI_BackClosesTheFocusedWindow(t *testing.T) {
	for _, c := range []struct {
		name   string
		opt    widget.WindowOpt
		closes bool
	}{
		{"a close button", widget.WindowOpts.CloseButton(), true},
		{"closed by a click out", widget.WindowOpts.CloseMode(widget.WindowCloseClickOut), true},
		{"closed by a click", widget.WindowOpts.CloseMode(widget.WindowCloseClick), true},
		{"not closable", widget.WindowOpts.MinimizeButton(), false},
	} {
		t.Run(c.name, func(t *testing.T) {
			is := is.New(t)
			k := newKeyWindow(t, c.opt)
			k.drv.Key(ebiten.KeyEscape)
			is.Equal(k.ui.IsWindowOpen(k.w), !c.closes)
			is.Equal(k.backs == 1, !c.closes)
		})
	}
}

// A window the player can move with nothing inside that takes the focus is
// reached by Tab at its title bar, after the UI's own button, telling of
// it as a widget does: Enter there, or a gamepad's A, has the keys move it.
// One the player can close, Back there closes.
func TestUI_AWindowsOwnFocusStop(t *testing.T) {
	is := is.New(t)
	k := newStopWindow(t, widget.WindowOpts.Draggable())
	var told []bool
	k.w.GetContainer().GetWidget().FocusEvent.AddHandler(func(a *widget.FocusEventArgs) {
		if a.Widget != nil && a.Widget.GetWidget() == k.w.TitleBar.GetWidget() {
			told = append(told, a.Focused)
		}
	})
	r := k.rect()
	k.drv.Key(ebiten.KeyTab)
	is.True(k.ui.GetFocusedWidget() == widget.Focuser(k.other))
	k.drv.Key(ebiten.KeyTab)
	is.True(k.ui.GetFocusedWidget().GetWidget() == k.w.TitleBar.GetWidget())
	is.Equal(told, []bool{true})
	k.drv.Key(ebiten.KeyEnter)
	is.True(k.ui.MovingWindow() == k.w)
	k.drv.Key(ebiten.KeyRight)
	k.drv.Key(ebiten.KeyEnter)
	is.True(k.ui.MovingWindow() == nil)
	is.Equal(k.rect(), r.Add(image.Pt(16, 0)))
	k.drv.Button(ebiten.StandardGamepadButtonRightBottom)
	is.True(k.ui.MovingWindow() == k.w)

	k = newStopWindow(t, widget.WindowOpts.CloseMode(widget.WindowCloseClickOut))
	k.drv.Key(ebiten.KeyTab)
	k.drv.Key(ebiten.KeyTab)
	k.drv.Key(ebiten.KeyEnter)
	is.True(k.ui.MovingWindow() == nil) // closable only: nothing to move
	k.drv.Key(ebiten.KeyEscape)
	is.True(!k.ui.IsWindowOpen(k.w))
	is.Equal(k.backs, 0)
}

// The keys don't move an anchored window either: one only Draggable
// starts no move and has no focus stop of its own; one Resizeable too is
// resized by the directions, as one that can't be dragged.
func TestUI_AnchoredWindowNotMovedByKeys(t *testing.T) {
	is := is.New(t)
	anchored := widget.WindowOpts.Anchor(widget.AnchorEnd, widget.AnchorStart, widget.Insets{})
	k := newStopWindow(t, widget.WindowOpts.Draggable(), anchored)
	is.True(!k.ui.MoveWindowByKeys(k.w))
	is.True(k.w.FocusStop() == nil)

	k = newKeyWindow(t, widget.WindowOpts.Draggable(), widget.WindowOpts.Resizeable(), anchored)
	before := k.w.Location()
	is.True(k.ui.MoveWindowByKeys(k.w))
	k.drv.Key(ebiten.KeyArrowRight)
	is.True(k.w.Location().Dx() > before.Dx()) // resized
	is.Equal(len(k.diffs), 0)                  // not dragged

	k = newStopWindow(t, widget.WindowOpts.Draggable(), widget.WindowOpts.Resizeable(), anchored)
	k.w.SetMinimized(true)
	k.drv.Frames(1)
	is.True(k.ui.MoveWindowByKeys(k.w))
	k.drv.Key(ebiten.KeyArrowRight)
	is.Equal(len(k.diffs), 0) // minimized, not resized, nor dragged
}

// A window the right stick resizes grows as fast as the UI's Stick
// settings scroll: 6 pixels an update here, half the defaults.
func TestUI_StickSettingsResizeTheWindow(t *testing.T) {
	is := is.New(t)
	grown := func(stick *input.StickSettings) int {
		k := newKeyWindow(t, widget.WindowOpts.Draggable(), widget.WindowOpts.Resizeable())
		k.ui.Stick = stick
		r := k.rect()
		k.drv.Button(ebiten.StandardGamepadButtonCenterRight)
		k.drv.Stick(ebiten.StandardGamepadAxisRightStickVertical, 1, 10)
		k.drv.Button(ebiten.StandardGamepadButtonRightBottom)
		return k.rect().Dy() - r.Dy()
	}
	full := grown(nil)
	is.True(full > 0)
	slow := input.DefaultStick()
	slow.Scroll = 6
	is.Equal(grown(&slow), full/2)
}
