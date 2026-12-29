package ebitenui

import (
	"cmp"
	"image"
	"slices"

	"github.com/ebitenui/ebitenui/event"
	"github.com/ebitenui/ebitenui/input"
	"github.com/ebitenui/ebitenui/widget"
)

// updateWindows updates windows in turn and returns the last of them
// clicked, or clicked if none was.
func (u *UI) updateWindows(windows []*widget.Window, clicked *widget.Window) *widget.Window {
	for _, w := range windows {
		if u.updateWindow(w) {
			clicked = w
		}
	}
	return clicked
}

// raise moves w, clicked, over the other windows of its draw layer, unless
// the UI keeps their order, w is nil or w closed.
func (u *UI) raise(w *widget.Window) {
	if w == nil || u.DisableWindowRelayering {
		return
	}
	if i := slices.Index(u.windows, w); i >= 0 {
		// Last, the others keeping their order: on top of its draw layer
		// once sorted, under any window of a higher one.
		u.windows = append(slices.Delete(u.windows, i, i+1), w)
		u.SortWindows()
	}
}

// updateWindow updates w, reporting whether it was clicked, to be drawn
// above the others.
func (u *UI) updateWindow(w *widget.Window) bool {
	u.resetUpdateObject()
	w.Update(u.updObj)
	if !w.FocusedWindow {
		return false
	}
	w.FocusedWindow = false
	return true
}

func (u *UI) setupInputLayers() {
	num := 1
	if len(u.windows) > 0 {
		num += len(u.windows)
	}

	if cap(u.inputLayerers) < num {
		u.inputLayerers = make([]input.Layerer, num)
	}

	clear(u.inputLayerers) // holds no window closed
	u.inputLayerers = u.inputLayerers[:0]
	under := u.windowsUnder()
	for _, w := range u.windows[:under] {
		u.inputLayerers = append(u.inputLayerers, w)
	}
	u.over.u, u.over.under = u, under > 0
	u.inputLayerers = append(u.inputLayerers, &u.over)
	for _, w := range u.windows[under:] {
		u.inputLayerers = append(u.inputLayerers, w)
	}

	u.state.SetupInputLayers(u.inputLayerers)
}

// windowsUnder returns how many windows draw under the container, first in
// the UI's windows: those with a DrawLayer below 0.
func (u *UI) windowsUnder() int {
	n := 0
	for n < len(u.windows) && u.windows[n].DrawLayer < 0 {
		n++
	}
	return n
}

// overWindows sets up the input layers of a UI's container, which draws
// over the windows with a DrawLayer below 0: where one of its widgets
// takes the pointer over such a window, it takes the input there, not the
// window.
type overWindows struct {
	u     *UI
	under bool // windows draw under the container
	layer input.Layer
	// covers' last answer and where, until the next draw sets the layers
	// up again: every widget asks it at the pointer.
	at                 image.Point
	known, coversKnown bool
}

func (o *overWindows) SetupInputLayer(layers *input.Layers) {
	o.known = false
	if o.under {
		if o.layer.ContainsFunc == nil { // made once, kept from frame to frame
			o.layer = input.Layer{DebugLabel: "container over windows", EventTypes: input.LayerEventTypeAll, BlockLower: true, ContainsFunc: o.covers}
		}
		o.u.Container.GetWidget().ElevateToNewInputLayer(layers, &o.layer)
	}
	o.u.Container.SetupInputLayer(layers)
}

// covers reports whether the container is over x, y: off the windows
// drawn under it, or on a widget of its that takes the pointer there.
func (o *overWindows) covers(x, y int) bool {
	if p := image.Pt(x, y); !o.known || p != o.at {
		o.at, o.known, o.coversKnown = p, true, o.coversAt(x, y)
	}
	return o.coversKnown
}

func (o *overWindows) coversAt(x, y int) bool {
	for _, w := range o.u.windows[:o.u.windowsUnder()] {
		if c := w.GetContainer().GetWidget(); c.IsVisible() && c.In(x, y) {
			return widget.TakesPointerAt(o.u.Container, x, y)
		}
	}
	return true
}

func (u *UI) handleToolTipEvent(a *widget.ToolTipEventArgs) {
	a.Window.Ephemeral = true
	if a.Show {
		u.addWindow(a.Window)
	} else {
		u.removeWindow(a.Window)
	}
}

func (u *UI) handleDragAndDropEvent(a *widget.DragAndDropEventArgs) {
	if a.Show {
		if m := u.contextMenu.window; m != nil && !within(a.Source, m.GetContainer().GetWidget()) {
			u.CloseContextMenu() // a finger's long press opened it, then dragged
		}
		a.Window.Ephemeral = true
		a.DnD.AvailableDropTargets = u.getDropTargets()
		u.addWindow(a.Window)
	} else {
		a.DnD.AvailableDropTargets = nil
		u.removeWindow(a.Window)
	}
}

// getDropTargets returns the UI's drop targets: the container's, then each
// window's, bottom to top as their input layers stack, but for windows
// drawn under the container, whose targets the pointer never reaches where
// the container's targets are; below a modal window, none.
func (u *UI) getDropTargets() []widget.HasWidget {
	modal := u.topmostModal()
	var targets []widget.HasWidget
	if modal < 0 {
		targets = u.Container.GetDropTargets()
	}
	for _, w := range u.windows[max(modal, 0):] {
		targets = append(targets, w.GetContainer().GetDropTargets()...)
	}
	return targets
}

// topmostModal returns the index of the topmost modal window shown in the
// UI's windows, -1 for none: a hidden one holds nothing back.
func (u *UI) topmostModal() int {
	for i, w := range slices.Backward(u.windows) {
		if w.Modal && w.GetContainer().GetWidget().IsVisible() {
			return i
		}
	}
	return -1
}

// AddWindow adds window w to ui for rendering. It returns a function to remove w from ui.
func (u *UI) AddWindow(w *widget.Window) widget.RemoveWindowFunc {
	return u.AddWindowQuietly(w, true)
}

// AddWindowQuietly adds window w to ui for rendering. It returns a function to remove w from ui.
// This function allows you to specify if you would like it to close any open ephemeralWindows (tooltip/dnd/etc).
func (u *UI) AddWindowQuietly(w *widget.Window, closeEphemeralWindows bool) widget.RemoveWindowFunc {
	if u.addWindow(w) {
		c := w.GetContainer().GetWidget()
		o := openWindow{handlers: []event.RemoveHandlerFunc{
			c.ContextMenuEvent.AddHandler(event.WrapHandler(u.handleContextMenu)),
			c.FocusEvent.AddHandler(event.WrapHandler(u.handleFocusEvent)),
			c.ToolTipEvent.AddHandler(event.WrapHandler(u.handleToolTipEvent)),
			c.DragAndDropEvent.AddHandler(event.WrapHandler(u.handleDragAndDropEvent)),
		}}
		if w.FocusOnOpen != nil {
			o.tookFocus, o.focusBack = true, u.focusedWidget
		}
		if u.opened == nil {
			u.opened = map[*widget.Window]openWindow{}
		}
		u.opened[w] = o

		if w.Modal && u.focusedWidget != nil {
			u.focusedWidget.Focus(false)
		}
		if o.tookFocus {
			u.SetFocusedWidget(w.FocusOnOpen)
		}
		if closeEphemeralWindows {
			// Close all Ephemeral Windows (tooltip/dnd/etc)
			u.closeEphemeralWindows(0)
		}
	}

	return w.GetCloseFunction()
}

// ThemeWindow gives a window the UI's theme, which it takes when it has
// none of its own, and the state the UI's widgets share (widget.UIState),
// and validates its contents with the theme, without opening it: a window
// can be measured so, to place it before it is added. AddWindow does it
// too.
func (u *UI) ThemeWindow(w *widget.Window) {
	if u.PrimaryTheme == nil {
		u.followColorMode() // before the first update: the system's mode's
	}
	w.GetContainer().GetWidget().SetUITheme(u.PrimaryTheme)
	w.GetContainer().GetWidget().SetUIState(&u.state)
	w.GetContainer().Validate()
}

func (u *UI) addWindow(w *widget.Window) bool {
	if u.IsWindowOpen(w) {
		w.Reopen() // a window still on its way out comes back
		return false
	}

	// A window without a theme of its own takes the UI's, and follows it
	// when it changes. The UI hands its theme out here too, for windows
	// added before its first update.
	u.ThemeWindow(w)
	w.RequestRelayout() // changed while closed, maybe

	closeFunc := func() {
		u.removeWindow(w)
	}
	w.SetCloseFunction(closeFunc)

	u.windows = append(u.windows, w)

	u.SortWindows()

	return true
}

// holds reports whether w is in the UI: under its container or an open
// window's.
func (u *UI) holds(w *widget.Widget) bool {
	return u.Container != nil && rootOf(w) == u.Container.GetWidget() || u.windowHolding(w) != nil
}

// windowHolding returns the open window holding w, or nil.
func (u *UI) windowHolding(w *widget.Widget) *widget.Window {
	r := rootOf(w)
	for _, win := range u.windows {
		if win.GetContainer().GetWidget() == r {
			return win
		}
	}
	return nil
}

// rootOf returns the widget at the top of w's tree.
func rootOf(w *widget.Widget) *widget.Widget {
	for w.Parent() != nil {
		w = w.Parent()
	}
	return w
}

func (u *UI) removeWindow(w *widget.Window) {
	i := slices.Index(u.windows, w)
	if i < 0 {
		return
	}
	u.dropWindow(i)
	if !w.Ephemeral {
		u.closeEphemeralWindows(i)
	}
}

// dropWindow takes the window at i out of the UI: what its widgets draw
// through goes back, and it keeps neither the UI's theme, state nor
// handlers, until added again.
func (u *UI) dropWindow(i int) {
	w := u.windows[i]
	u.windows = slices.Delete(u.windows, i, i+1)
	o := u.opened[w]
	delete(u.opened, w)
	if o.tookFocus {
		u.giveFocusBack(w, o.focusBack)
	}
	w.ReleaseBuffers()
	w.GetContainer().GetWidget().SetUITheme(nil)
	w.GetContainer().GetWidget().SetUIState(nil)
	for _, remove := range o.handlers {
		remove()
	}
}

// openWindow is what the UI keeps of a window AddWindow added, while the
// window is in it: its handlers on the window's events and, for a window
// that took the focus as it opened (Window.FocusOnOpen), the widget
// focused before.
type openWindow struct {
	handlers  []event.RemoveHandlerFunc
	tookFocus bool
	focusBack widget.Focuser
}

// giveFocusBack gives the focus back from w, a window going that took it
// as it opened, to back, the widget focused before, unless the focus went
// out of w; a window opened from w gives the focus back there too as it
// goes.
func (u *UI) giveFocusBack(w *widget.Window, back widget.Focuser) {
	root := w.GetContainer().GetWidget()
	in := func(f widget.Focuser) bool { return f != nil && rootOf(f.GetWidget()) == root }
	for other, o := range u.opened {
		if in(o.focusBack) {
			o.focusBack = back
			u.opened[other] = o
		}
	}
	if f := u.focusedWidget; f == nil || in(f) {
		u.SetFocusedWidget(back)
	}
}

// closeEphemeralWindows closes the ephemeral windows (tooltips, drags) from
// index windowIdx up.
func (u *UI) closeEphemeralWindows(windowIdx int) {
	for i := len(u.windows) - 1; i >= windowIdx; i-- {
		if u.windows[i].Ephemeral {
			u.dropWindow(i)
		}
	}
}

// IsWindowOpen reports whether w is open in the UI.
func (u *UI) IsWindowOpen(w *widget.Window) bool {
	return slices.Contains(u.windows, w)
}

// SortWindows orders the UI's windows by DrawLayer again, those on one
// layer keeping their order: for an open window whose DrawLayer changed.
func (u *UI) SortWindows() {
	slices.SortStableFunc(u.windows, func(a, b *widget.Window) int {
		return cmp.Compare(a.DrawLayer, b.DrawLayer)
	})
}
