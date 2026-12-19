package ebitenui

import (
	"image"
	"math"

	"github.com/ebitenui/ebitenui/input"
	"github.com/ebitenui/ebitenui/widget"
)

// directions are the direction actions: the command that gives each, where
// a gamepad's moves the focus when the focused widget leaves it, and the
// way it points on the screen, a pixel long.
var directions = [...]struct {
	action  widget.Action
	command input.Command
	focus   widget.FocusDirection
	way     image.Point
}{
	{widget.ActionUp, input.CommandUp, widget.FocusNorth, image.Pt(0, -1)},
	{widget.ActionDown, input.CommandDown, widget.FocusSouth, image.Pt(0, 1)},
	{widget.ActionLeft, input.CommandLeft, widget.FocusWest, image.Pt(-1, 0)},
	{widget.ActionRight, input.CommandRight, widget.FocusEast, image.Pt(1, 0)},
}

// pages are the page actions and the commands that give them.
var pages = [...]struct {
	action  widget.Action
	command input.Command
}{
	{widget.ActionPageUp, input.CommandPageUp},
	{widget.ActionPageDown, input.CommandPageDown},
}

// presses are the actions given as their command goes down.
var presses = [...]struct {
	action  widget.Action
	command input.Command
}{
	{widget.ActionActivate, input.CommandActivate},
	{widget.ActionBack, input.CommandBack},
	{widget.ActionMenu, input.CommandMenu},
	{widget.ActionPreviousTab, input.CommandPreviousTab},
	{widget.ActionNextTab, input.CommandNextTab},
}

// A stick bound to the directions points a way once pushed past stickPress
// along it, and keeps pointing it until it falls under stickRelease. One
// bound to scrolling scrolls past stickDeadZone, up to stickScroll pixels
// an update.
const (
	stickPress    = 0.5
	stickRelease  = 0.33
	stickDeadZone = 0.2
	stickScroll   = 12.0
)

// navigation turns the keys and the gamepads into each update's actions.
type navigation struct {
	actions widget.Actions
	held    [len(directions)]int  // the updates each direction has been held
	paged   [len(pages)]int       // the updates each page key has been held
	byPad   [len(directions)]bool // whether a gamepad gave each direction when last given
	stick   int                   // the direction the left stick points, its index plus one; 0 for none
	tabbed  bool                  // whether FocusNext or FocusPrevious moved the focus this update
	moved   bool                  // whether keys or a gamepad navigated this update: the focus moved on or back, or an action given
}

// giveActions gives the update's actions from the commands the UI's
// bindings hold (Bindings), a gamepad's with GamepadFocus on only: the
// directions, a stick's the way it is pushed furthest, and the pages,
// repeating while held, and Activate, Back, Menu and the tabs as they go
// down.
// The input package merges the gamepads, so a button pressed on two at once
// gives one action.
func (u *UI) giveActions() {
	n := &u.navigation
	in := u.state.Input()
	defer func() {
		n.moved = n.tabbed || n.actions.Any()
		n.tabbed = false
	}()
	n.actions.Reset()
	var pushed [len(directions)]float64
	for i, d := range directions {
		pushed[i] = in.CommandStick(d.command)
	}
	n.stick = stickDirection(pushed, n.stick)
	repeat := widget.DefaultRepeat()
	if u.Repeat != nil {
		repeat = *u.Repeat
	}
	for i, d := range directions {
		byPad := in.CommandByPad(d.command) || n.stick == i+1
		if !byPad && !in.CommandByKey(d.command) {
			n.held[i] = 0
			continue
		}
		n.held[i]++
		if repeat.Acts(n.held[i]) {
			n.actions.Give(d.action)
			n.byPad[i] = byPad
		}
	}
	u.givePages(repeat)
	for _, p := range presses {
		if in.CommandJustPressed(p.command) {
			n.actions.Give(p.action)
		}
	}
}

// givePages gives the page actions of the page commands held, repeating as
// repeat says.
func (u *UI) givePages(repeat widget.RepeatSettings) {
	n := &u.navigation
	for i, p := range pages {
		if !u.state.Input().CommandPressed(p.command) {
			n.paged[i] = 0
			continue
		}
		n.paged[i]++
		if repeat.Acts(n.paged[i]) {
			n.actions.Give(p.action)
		}
	}
}

// stickDirection returns the direction the sticks pushed each direction's
// way point, as an index into directions plus one, or 0 for none: the way
// they are pushed furthest, past stickPress, or past stickRelease for the
// way they pointed (last).
func stickDirection(pushed [len(directions)]float64, last int) int {
	pointed, along := 0, 0.0
	for i, v := range pushed {
		threshold := stickPress
		if i+1 == last {
			threshold = stickRelease
		}
		if v >= threshold && v > along {
			pointed, along = i+1, v
		}
	}
	return pointed
}

// actOnActionsLeft acts on the actions no widget took: a direction from a
// gamepad, or from the keys with DirectionKeysFocus on, moves the focus, Activate, or Press, on a window's own focus stop
// has the keys move the window, Activate opens the on-screen keyboard for a
// text input or activates the focused widget, or picks up a drag source
// (activate), Back closes the open keyboard or
// context menu, dismisses the newest dismissible toast, closes the window
// holding the focus if the player can, or calls BackHandler, Menu opens the
// focused widget's context menu, or else has the keys move the window
// holding the focus.
func (u *UI) actOnActionsLeft() {
	n := &u.navigation
	keys := u.DirectionKeysFocus && !u.Typing()
	for i, d := range directions {
		if (n.byPad[i] || keys) && n.actions.Left(d.action) {
			u.ChangeFocus(d.focus)
		}
	}
	if n.actions.Left(widget.ActionActivate) || u.state.Input().CommandJustPressed(input.CommandPress) {
		u.moveFromStop()
	}
	activated := n.actions.Left(widget.ActionActivate) && !u.openKeyboard() && u.activate()
	u.closeContextMenuOnChoice(activated)
	if n.actions.Left(widget.ActionBack) {
		if k := u.OnScreenKeyboard; k != nil && k.IsOpen() {
			k.Close()
		} else if !u.CloseContextMenu() && !u.state.TakeBack() && !u.closeFocusedWindow() && u.BackHandler != nil {
			u.BackHandler()
		}
	}
	if n.actions.Left(widget.ActionMenu) && !u.OpenContextMenu(u.focusedWidget) {
		u.moveFocusedWindow()
	}
	u.scrollFocusedPane()
}

// scrollFocusedPane scrolls the scroll container holding the focused
// widget: a view's height for each page action left, and as far as the
// scroll commands push it, a stick past its dead zone.
func (u *UI) scrollFocusedPane() {
	n := &u.navigation
	dx := stickSpeed(u.scrollPush(input.CommandScrollRight) - u.scrollPush(input.CommandScrollLeft))
	dy := stickSpeed(u.scrollPush(input.CommandScrollDown) - u.scrollPush(input.CommandScrollUp))
	up, down := n.actions.Left(widget.ActionPageUp), n.actions.Left(widget.ActionPageDown)
	if dx == 0 && dy == 0 && !up && !down {
		return
	}
	s := widget.ScrollContainerHolding(u.focusedWidget)
	if s == nil {
		return
	}
	page := float64(s.ViewRect().Dy())
	if up {
		dy -= page
	}
	if down {
		dy += page
	}
	s.ScrollBy(dx, dy)
}

// scrollPush is how far scroll command c is pushed, from 0 to 1: its
// sticks', or all the way by a key or a button.
func (u *UI) scrollPush(c input.Command) float64 {
	in := u.state.Input()
	if in.CommandByKey(c) || in.CommandByPad(c) {
		return 1
	}
	return in.CommandStick(c)
}

// stickSpeed is the pixels a stick pushed v along an axis scrolls an
// update: none within its dead zone, then up to stickScroll.
func stickSpeed(v float64) float64 {
	a := math.Abs(v)
	if a <= stickDeadZone {
		return 0
	}
	return math.Copysign(stickScroll*(a-stickDeadZone)/(1-stickDeadZone), v)
}

// openKeyboard opens the OnScreenKeyboard for the focused text input, in a
// modal window across the bottom of the screen, and focuses its first
// key; closing it gives the focus back to the input. It reports whether it
// opened.
func (u *UI) openKeyboard() bool {
	k := u.OnScreenKeyboard
	t, ok := u.focusedWidget.(*widget.TextInput)
	if k == nil || !ok || t.GetWidget().IsDisabled() {
		return false
	}
	if u.keyboardWindow == nil || u.keyboardWindow.Contents != k.GetContainer() {
		u.keyboardWindow = widget.NewWindow(widget.WindowOpts.Contents(k.GetContainer()), widget.WindowOpts.Modal(),
			// Across the bottom of the screen, as tall as its keys.
			widget.WindowOpts.AnchorAt(widget.WindowAnchor{Vertical: widget.AnchorEnd, StretchHorizontal: true}))
	}
	u.keyboardWindow.FocusOnOpen = k.FirstKey()
	k.Open(t, u.AddWindow(u.keyboardWindow))
	return true
}
