package ebitenui

import (
	"image"
	"math"

	"github.com/ebitenui/ebitenui/event"
	"github.com/ebitenui/ebitenui/input"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
)

// windowKeyStep is how far, in pixels, a direction moves or resizes a
// window the keys move.
const windowKeyStep = 16

// keyMove is a window moved by the keys (UI.MoveWindowByKeys).
type keyMove struct {
	window *widget.Window
	focus  widget.Focuser  // the widget holding the focus as it began
	from   image.Rectangle // where the window was as it began
	moved  image.Point     // how far the directions moved it since
	grow   [2]float64      // the stick's resize, in pixels, not made yet: under half a pixel either way
}

// MoveWindowByKeys has the keys and the gamepads move and resize w, open
// and Movable or Resizeable, until the player is done: the directions
// and the left stick move it a step, or resize it while the Resize command
// is held (input.CommandResize, Ctrl by default), as they do a window that
// can't be dragged; the right stick resizes it as far as it is pushed.
// Activate, Press or Menu keeps the place, Back puts the window back where
// it was; the left button or a finger pressed, or the focus moved, keeps it
// too. Moving,
// it tells of each step (DragEvent); kept, of the move and the resize
// (MoveEvent, ResizeEvent). The keys do nothing else meanwhile. Menu with
// the focus inside a window, when no context menu opens, starts it. It
// reports whether it started.
func (u *UI) MoveWindowByKeys(w *widget.Window) bool {
	if w == nil || !u.IsWindowOpen(w) || !w.Movable() && !w.Resizeable {
		return false
	}
	u.endKeyMove(true)
	u.keyMove = keyMove{window: w, focus: u.focusedWidget, from: w.Location()}
	return true
}

// MovingWindow returns the window the keys move (MoveWindowByKeys), or
// nil: a game shows the keys' hints for it.
func (u *UI) MovingWindow() *widget.Window { return u.keyMove.window }

// stepKeyMove moves and resizes the window the keys move, as the update's
// actions and the sticks say, or ends the move, and takes the update's
// actions and withholds the keys from the widgets.
func (u *UI) stepKeyMove() {
	m := &u.keyMove
	w := m.window
	if w == nil {
		return
	}
	n := &u.navigation
	in := u.state().Input()
	switch {
	case !u.IsWindowOpen(w) || u.focusedWidget != m.focus || in.MouseButtonJustPressed(ebiten.MouseButtonLeft):
		u.endKeyMove(true)
	case n.actions.Left(widget.ActionBack):
		u.endKeyMove(false)
	case n.actions.Left(widget.ActionActivate) || n.actions.Left(widget.ActionMenu) || in.CommandJustPressed(input.CommandPress):
		u.endKeyMove(true)
	default:
		u.moveByKeys(in)
	}
	n.actions.Reset()
	in.WithholdKeys()
}

// moveByKeys moves the window the keys move a step for each direction
// given, or resizes it, and resizes it as the right stick pushes.
func (u *UI) moveByKeys(in *input.State) {
	m := &u.keyMove
	w := m.window
	resizes := w.Resizeable && !w.Minimized()
	resize := resizes && (!w.Movable() || in.CommandPressed(input.CommandResize))
	var step image.Point
	for _, d := range directions {
		if u.navigation.actions.Left(d.action) {
			step = step.Add(d.way)
		}
	}
	switch {
	case step == image.Point{}:
	case resize:
		resizeWindow(w, step.Mul(windowKeyStep))
	case w.Movable():
		m.moved = m.moved.Add(step.Mul(windowKeyStep))
		r := w.Location()
		w.SetLocation(r.Add(m.from.Min.Add(m.moved).Sub(r.Min)))
		fireDragged(w, step.Mul(windowKeyStep))
	}
	if !resizes {
		return
	}
	stick := u.state().Input().Stick()
	m.grow[0] += stick.Speed(u.scrollPush(input.CommandScrollRight) - u.scrollPush(input.CommandScrollLeft))
	m.grow[1] += stick.Speed(u.scrollPush(input.CommandScrollDown) - u.scrollPush(input.CommandScrollUp))
	by := image.Pt(int(math.Round(m.grow[0])), int(math.Round(m.grow[1])))
	m.grow[0] -= float64(by.X)
	m.grow[1] -= float64(by.Y)
	resizeWindow(w, by)
}

// resizeWindow moves w's right and bottom edges by by, unless that leaves
// it no width or height.
func resizeWindow(w *widget.Window, by image.Point) {
	if by == (image.Point{}) {
		return
	}
	r := w.Location()
	r.Max = r.Max.Add(by)
	if !r.Empty() {
		w.SetLocation(r)
	}
}

// fireDragged tells w's DragEvent of a move by diff.
func fireDragged(w *widget.Window, diff image.Point) {
	event.FireNew(w.DragEvent, w.GetContainer().GetWidget().Queue(), widget.WindowDraggedEventArgs{Window: w, Diff: diff})
}

// endKeyMove ends the keys' move of a window, if any: keep, it tells of the
// window moved and resized; else it puts the window back where it was.
func (u *UI) endKeyMove(keep bool) {
	m := u.keyMove
	w := m.window
	if w == nil {
		return
	}
	u.keyMove = keyMove{}
	if !keep {
		w.SetLocation(m.from)
		if m.moved != (image.Point{}) {
			fireDragged(w, m.moved.Mul(-1))
		}
		return
	}
	r := w.Location()
	q := w.GetContainer().GetWidget().Queue()
	if r.Min != m.from.Min {
		event.FireNew(w.MoveEvent, q, widget.WindowChangedEventArgs{Window: w, Rect: w.GetContainer().GetWidget().Rect})
	}
	if r.Size() != m.from.Size() {
		event.FireNew(w.ResizeEvent, q, widget.WindowChangedEventArgs{Window: w, Rect: w.GetContainer().GetWidget().Rect})
	}
}

// closeFocusedWindow closes the window holding the focus, if the player can
// close it (widget.Window.Closable), and reports whether it did.
func (u *UI) closeFocusedWindow() bool {
	if u.focusedWidget == nil {
		return false
	}
	w := u.windowHolding(u.focusedWidget.GetWidget())
	if w == nil || !w.Closable() {
		return false
	}
	w.Close()
	return true
}

// moveFromStop has the keys move the window whose own focus stop holds the
// focus (widget.Window.FocusStop), and reports whether they do.
func (u *UI) moveFromStop() bool {
	f := u.focusedWidget
	if f == nil {
		return false
	}
	w := u.windowHolding(f.GetWidget())
	return w != nil && f == w.FocusStop() && u.MoveWindowByKeys(w)
}

// moveFocusedWindow has the keys move the window holding the focus
// (MoveWindowByKeys), and reports whether they do.
func (u *UI) moveFocusedWindow() bool {
	if u.focusedWidget == nil {
		return false
	}
	return u.MoveWindowByKeys(u.windowHolding(u.focusedWidget.GetWidget()))
}
