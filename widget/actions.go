package widget

// An Action is a navigation command, the same from keys and from gamepads.
// The UI gives the actions of each update (UpdateObject.Actions) from the
// commands its bindings hold (ebitenui.UI.Bindings, input.Command); the
// focused widget takes those it acts on, a list moving through its entries
// or a slider its handle, and the UI acts on those left. The keys and
// buttons each action comes from below are the defaults.
type Action int

// The actions.
const (
	// ActionUp to ActionRight are the directions (input.CommandUp...):
	// arrow keys, and a gamepad's D-pad and left stick with
	// ebitenui.UI.GamepadFocus on. Left by the focused widget, a gamepad's
	// move the focus, and the keys' with ebitenui.UI.DirectionKeysFocus on.
	// A drag by the keys takes them to choose its drop
	// target (DragAndDrop.StartDragByKeys).
	ActionUp Action = iota
	ActionDown
	ActionLeft
	ActionRight
	// ActionActivate comes from input.CommandActivate, a gamepad's bottom
	// face button. Left by the focused widget, it picks the widget up if it
	// is a drag source, else clicks, toggles or submits it
	// (ebitenui.UI.ActivateFocused), else picks up the drag source holding
	// it (DragAndDrop.StartDragByKeys); a drag by the keys takes it to drop.
	// The Press command, Enter and Space, activates widgets themselves.
	ActionActivate
	// ActionBack comes from input.CommandBack, Escape and a gamepad's right
	// face button. A drag takes it and cancels; an open list combo button
	// takes it and closes; left, the UI closes the open context menu,
	// dismisses the newest dismissible toast showing (ToastOpts.Dismissible),
	// closes the window holding the focus if the player can
	// (Window.Closable), or calls its BackHandler.
	ActionBack
	// ActionMenu comes from input.CommandMenu, the context-menu key, Shift+F10 and a
	// gamepad's Menu button, the right one in its middle. Left by the
	// focused widget, the UI opens the context menu of that widget, or of
	// its nearest parent with one, below it; with none, it has the keys
	// move the window holding the focus (ebitenui.UI.MoveWindowByKeys).
	ActionMenu
	// ActionPageUp and ActionPageDown come from input.CommandPageUp and
	// input.CommandPageDown, PageUp and PageDown,
	// repeating while held. Left by the focused widget, the UI scrolls the
	// scroll container holding it a view's height (ScrollContainerHolding).
	ActionPageUp
	ActionPageDown
	// ActionPreviousTab and ActionNextTab come from input.CommandPreviousTab
	// and input.CommandNextTab, a gamepad's left and right shoulder buttons,
	// Ctrl+Shift+Tab and Ctrl+Tab, Ctrl+PageUp and Ctrl+PageDown, once a
	// press. The tab book holding the focus takes them and shows the tab
	// before or after.
	ActionPreviousTab
	ActionNextTab

	actionCount
)

// Actions are the navigation actions of one update, each taken by one
// widget at most. A nil *Actions gives none.
type Actions struct {
	given, taken [actionCount]bool
}

// Reset forgets the actions given and taken.
func (a *Actions) Reset() { *a = Actions{} }

// Give gives action act.
func (a *Actions) Give(act Action) { a.given[act] = true }

// Take reports whether act is given and not taken yet, and takes it.
func (a *Actions) Take(act Action) bool {
	if a == nil || !a.given[act] || a.taken[act] {
		return false
	}
	a.taken[act] = true
	return true
}

// Any reports whether any action is given.
func (a *Actions) Any() bool {
	if a == nil {
		return false
	}
	for _, g := range a.given {
		if g {
			return true
		}
	}
	return false
}

// Left reports whether act is given and no widget took it.
func (a *Actions) Left(act Action) bool {
	return a != nil && a.given[act] && !a.taken[act]
}
