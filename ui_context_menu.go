package ebitenui

import (
	"image"

	"github.com/ebitenui/ebitenui/input"
	"github.com/ebitenui/ebitenui/widget"
)

// contextMenu is the context menu open, from a right click, a long press,
// the keys or OpenContextMenu.
type contextMenu struct {
	window *widget.Window
	// focusBack is the widget focused as the menu opened.
	focusBack widget.Focuser
	// closeOnChoice is set for a menu the keys opened that closes on a
	// click: it closes as a key chooses in it, as it would on a click.
	// choosing is whether the Press command is held in it.
	closeOnChoice, choosing bool
}

func (u *UI) handleContextMenu(a *widget.ContextMenuEventArgs) {
	u.openContextMenu(a.Widget, a.Location)
}

// openContextMenu opens owner's context menu in a modal window at location,
// measured with the UI's theme.
func (u *UI) openContextMenu(owner *widget.Widget, location image.Point) *widget.Window {
	owner.ContextMenuWindow = widget.NewWindow(
		widget.WindowOpts.Contents(owner.ContextMenu),
		widget.WindowOpts.CloseMode(owner.ContextMenuCloseMode),
		widget.WindowOpts.Modal(),
	)
	u.ThemeWindow(owner.ContextMenuWindow)
	x, y := owner.ContextMenu.PreferredSize()
	owner.ContextMenuWindow.SetLocation(image.Rect(0, 0, x, y).Add(location))
	u.contextMenu = contextMenu{window: owner.ContextMenuWindow, focusBack: u.focusedWidget}
	u.AddWindow(owner.ContextMenuWindow)
	return owner.ContextMenuWindow
}

// OpenContextMenu opens the context menu of w, or of its nearest parent
// with one, below w, as the context-menu key does for the focused widget:
// the menu's first widget that takes the focus takes it, and as the menu
// closes, the focus goes back to the widget focused before. A context menu
// open closes first. It reports whether a menu opened: none does for a
// nil, hidden or disabled w, one the UI doesn't hold, or one with no
// context menu up its tree.
func (u *UI) OpenContextMenu(w widget.HasWidget) bool {
	if w == nil {
		return false
	}
	at := w.GetWidget()
	if !at.IsVisible() || at.IsDisabled() || !u.holds(at) {
		return false
	}
	owner := at
	for owner != nil && owner.ContextMenu == nil {
		owner = owner.Parent()
	}
	if owner == nil {
		return false
	}
	back := u.focusedWidget
	if u.CloseContextMenu() {
		back = u.contextMenu.focusBack // the focus before the menu closed
	}
	r := at.Rect
	window := u.openContextMenu(owner, image.Pt(r.Min.X, r.Max.Y))
	u.contextMenu.focusBack = back
	u.contextMenu.closeOnChoice = owner.ContextMenuCloseMode == widget.WindowCloseClick
	window.ClosedEvent.AddHandler(func(*widget.WindowClosedEventArgs) {
		if u.contextMenu.window == window { // no other menu opened in its place
			u.SetFocusedWidget(back)
		}
	})
	if f := owner.ContextMenu.GetFocusers(); len(f) > 0 {
		u.SetFocusedWidget(f[0])
	}
	return true
}

// CloseContextMenu closes the context menu open, however it opened, as a
// game does when what the menu was about goes, and reports whether one
// was.
func (u *UI) CloseContextMenu() bool {
	w := u.contextMenu.window
	if w == nil || !u.IsWindowOpen(w) {
		return false
	}
	w.Close()
	return true
}

// closeContextMenuOnChoice closes a menu the keys opened that closes on a
// click, once a key chose in it: the Press command let go, which clicks
// a button as it comes up, or Activate, by which the UI activated the
// focused widget this update.
func (u *UI) closeContextMenuOnChoice(activated bool) {
	c := &u.contextMenu
	if !c.closeOnChoice {
		return
	}
	held := u.Input().CommandPressed(input.CommandPress)
	chose := activated || c.choosing && !held
	c.choosing = held
	if chose {
		u.CloseContextMenu()
	}
}
