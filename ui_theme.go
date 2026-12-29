package ebitenui

import (
	"github.com/ebitenui/ebitenui/event"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
)

// followColorMode sets PrimaryTheme to DarkTheme or LightTheme by the
// system's color mode, read every half second, when either is set.
func (u *UI) followColorMode() {
	if u.DarkTheme == nil && u.LightTheme == nil {
		return
	}
	if u.modeIn > 0 {
		u.modeIn--
		return
	}
	u.modeIn = max(1, ebiten.TPS()/2) - 1
	mode := ebiten.SystemColorMode
	if u.colorMode != nil {
		mode = u.colorMode
	}
	th := u.LightTheme
	if th == nil || u.DarkTheme != nil && mode() == ebiten.ColorModeDark {
		th = u.DarkTheme
	}
	u.PrimaryTheme = th
}

// join puts the container in the UI once set, and gives it and the open
// windows a theme set since. An update, a draw and a layout each begin with
// it, so what they do is the same whichever comes first.
func (u *UI) join() {
	if u.Container == nil {
		return
	}
	top := u.Container.GetWidget()
	u.state().Attach(top) // each time: another UI may have had it since
	if u.PrimaryTheme == nil {
		u.followColorMode() // before the first update: the system's mode's
	}
	joins, themed := u.Container != u.joined, u.PrimaryTheme != u.previousTheme
	if !joins && !themed {
		return
	}
	if joins {
		if u.joined != nil {
			u.leave(u.joined.GetWidget(), u.stopListening)
		}
		u.joined, u.stopListening = u.Container, u.listen(top)
		u.closeEphemeralWindows(0) // the tooltips and drags of the one before
	}
	u.previousTheme = u.PrimaryTheme
	u.takeTheme(u.Container)
	if themed {
		for _, w := range u.windows {
			u.takeTheme(w.GetContainer())
		}
	}
	u.retheme = true
}

// leave takes the tree under top, the container's the game replaced or a
// closed window's, out of the UI, which listened to it.
func (u *UI) leave(top *widget.Widget, stopListening []event.RemoveHandlerFunc) {
	for _, stop := range stopListening {
		stop()
	}
	u.state().Detach(top)
}

// takeTheme gives a tree of the UI's, under c, the UI's theme and validates
// it with it: it is laid out again before it next draws, its sizes changed
// with the theme, or its widgets while it was out of the UI.
func (u *UI) takeTheme(c widget.Containerer) {
	u.state().SetTheme(c.GetWidget(), u.PrimaryTheme)
	c.Validate()
	c.RequestRelayout()
}

// listen has the UI handle what the widgets under top ask of it, and returns
// what ends it.
func (u *UI) listen(top *widget.Widget) []event.RemoveHandlerFunc {
	return []event.RemoveHandlerFunc{
		top.ContextMenuEvent.AddHandler(event.WrapHandler(u.handleContextMenu)),
		top.FocusEvent.AddHandler(event.WrapHandler(u.handleFocusEvent)),
		top.ToolTipEvent.AddHandler(event.WrapHandler(u.handleToolTipEvent)),
		top.DragAndDropEvent.AddHandler(event.WrapHandler(u.handleDragAndDropEvent)),
	}
}
