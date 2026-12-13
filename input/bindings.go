package input

import (
	"strconv"

	"github.com/hajimehoshi/ebiten/v2"
)

// A Command is something the player does in an interface, named apart
// from the keys and buttons that give it: a direction, Back, a text
// field's Backspace. A UI's Bindings give each command its inputs, and its
// State tells each update which commands are held (CommandPressed). The
// same key may give commands of different widgets, Enter pressing a button
// and submitting a text field: only the widget holding the focus acts on
// its own.
type Command int

// The commands, with their default bindings (DefaultBindings).
const (
	// The directions: the arrow keys, the D-pad and the left stick. The
	// focused widget takes them, a list moving through its entries; left,
	// a gamepad's move the focus.
	CommandUp Command = iota
	CommandDown
	CommandLeft
	CommandRight
	// PageUp and PageDown scroll the pane holding the focus a view's height.
	CommandPageUp
	CommandPageDown
	// The right stick scrolls the pane holding the focus as far as it is
	// pushed; a key bound scrolls it as the stick pushed all the way.
	CommandScrollUp
	CommandScrollDown
	CommandScrollLeft
	CommandScrollRight
	// Tab moves the focus on, Shift+Tab back.
	CommandFocusNext
	CommandFocusPrevious
	// Ctrl+Shift+Tab, Ctrl+PageUp and a gamepad's left shoulder button turn
	// the tab book holding the focus to the tab before; Ctrl+Tab,
	// Ctrl+PageDown and the right shoulder button to the tab after.
	CommandPreviousTab
	CommandNextTab
	// A gamepad's bottom face button clicks, toggles or submits the focused
	// widget.
	CommandActivate
	// Escape and a gamepad's right face button: an open list closes, a drag
	// is canceled, the window holding the focus closes, the UI's
	// BackHandler is called.
	CommandBack
	// The context-menu key, Shift+F10 and a gamepad's Menu button, the
	// right one in its middle, open the focused widget's context menu, or
	// move the window holding the focus by the keys.
	CommandMenu
	// Enter and Space press a focused button and toggle a focused checkbox
	// or entry.
	CommandPress
	// The Down and Up keys open a focused combo button's list or content.
	CommandOpen
	// Shift held as a sortable column's header is clicked, or as Enter or
	// Activate sorts by the header cell the keys chose, adds the column to
	// the sort; a gamepad's left face button, pressed on that cell, adds
	// it too.
	CommandAddSortKey
	// Ctrl held, Left and Right on a table's header narrow and widen the
	// column the keys chose, and the directions resize a window the keys
	// move (ebitenui.UI.MoveWindowByKeys).
	CommandResize
	// A text field's editing: the arrow keys, Home and End move the caret,
	// Backspace and Delete delete, Enter submits, or in a multiline field
	// starts a new line, Escape deselects, and Shift held selects as the
	// caret moves or the pointer places it. Typed text is apart: a field
	// takes the characters typed, but not with Ctrl held.
	CommandTextLeft
	CommandTextRight
	CommandTextUp
	CommandTextDown
	CommandTextStart
	CommandTextEnd
	CommandTextBackspace
	CommandTextDelete
	CommandTextSubmit
	CommandTextDeselect
	CommandTextSelect

	commandCount
)

// commandNames are the commands' names, in the order of the commands.
var commandNames = [commandCount]string{
	"up", "down", "left", "right",
	"page_up", "page_down",
	"scroll_up", "scroll_down", "scroll_left", "scroll_right",
	"focus_next", "focus_previous", "previous_tab", "next_tab",
	"activate", "back", "menu", "press", "open", "add_sort_key", "resize",
	"text_left", "text_right", "text_up", "text_down", "text_start", "text_end",
	"text_backspace", "text_delete", "text_submit", "text_deselect", "text_select",
}

// String returns the command's name, stable, for a game to match its own
// bindings to: "focus_next", "text_backspace".
func (c Command) String() string {
	if c < 0 || c >= commandCount {
		return "command(" + strconv.Itoa(int(c)) + ")"
	}
	return commandNames[c]
}

// Source is the part of a device a binding reads.
type Source int

const (
	// SourceKey is a keyboard key, with modifiers held.
	SourceKey Source = iota + 1
	// SourcePad is a gamepad button.
	SourcePad
	// SourceStick is a gamepad's stick pushed one way: half of its axis.
	SourceStick
)

// Mod is a set of modifier keys held with a key: a combination, such as
// Ctrl+S.
type Mod uint8

// The modifiers, each held by its key on either side.
const (
	ModCtrl Mod = 1 << iota
	ModShift
	ModAlt
	ModMeta // the Windows key, Cmd on macOS
)

// modKeys are the modifiers with the keys that hold them, either side.
var modKeys = [...]struct {
	mod Mod
	key ebiten.Key
}{
	{ModCtrl, ebiten.KeyControl},
	{ModShift, ebiten.KeyShift},
	{ModAlt, ebiten.KeyAlt},
	{ModMeta, ebiten.KeyMeta},
}

// A Binding is one way to give a command: a key, with the modifiers it
// needs held, a gamepad button, or a stick pushed one way.
type Binding struct {
	Source   Source
	Mods     Mod                          // the modifiers held with a key
	Key      ebiten.Key                   // for SourceKey
	Pad      ebiten.StandardGamepadButton // for SourcePad
	Axis     ebiten.StandardGamepadAxis   // for SourceStick
	Negative bool                         // for SourceStick: the axis's negative half, left or up
}

// Key binds a keyboard key.
func Key(k ebiten.Key) Binding { return Binding{Source: SourceKey, Key: k} }

// Pad binds a gamepad button.
func Pad(b ebiten.StandardGamepadButton) Binding { return Binding{Source: SourcePad, Pad: b} }

// Stick binds a stick pushed one way along axis a: its negative half, left
// or up, or its positive one.
func Stick(a ebiten.StandardGamepadAxis, negative bool) Binding {
	return Binding{Source: SourceStick, Axis: a, Negative: negative}
}

// With returns the binding as a combination, with the modifiers mods held.
// A gamepad's buttons and sticks take none: With leaves them as they are.
func (b Binding) With(mods Mod) Binding {
	if b.Source == SourceKey {
		b.Mods |= mods
	}
	return b
}

// Bindings are a UI's inputs for each command, indexed by command
// (ebitenui.UI.Bindings). The UI only reads them: a game that lets the
// player rebind keeps its own bindings, saves them and checks them for
// clashes, and fills this table from them. A binding with
// modifiers needs them held, and more held do no harm, unless a binding on
// the same key with more modifiers, all held, is in the table: that
// longer combination wins, Shift+Tab holding back Tab.
type Bindings [commandCount][]Binding

// DefaultBindings returns the bindings a UI has unless set, as each
// command says, in a table of its own.
func DefaultBindings() Bindings {
	key, pad := Key, Pad
	return Bindings{
		CommandUp:            {key(ebiten.KeyArrowUp), pad(ebiten.StandardGamepadButtonLeftTop), Stick(ebiten.StandardGamepadAxisLeftStickVertical, true)},
		CommandDown:          {key(ebiten.KeyArrowDown), pad(ebiten.StandardGamepadButtonLeftBottom), Stick(ebiten.StandardGamepadAxisLeftStickVertical, false)},
		CommandLeft:          {key(ebiten.KeyArrowLeft), pad(ebiten.StandardGamepadButtonLeftLeft), Stick(ebiten.StandardGamepadAxisLeftStickHorizontal, true)},
		CommandRight:         {key(ebiten.KeyArrowRight), pad(ebiten.StandardGamepadButtonLeftRight), Stick(ebiten.StandardGamepadAxisLeftStickHorizontal, false)},
		CommandPageUp:        {key(ebiten.KeyPageUp)},
		CommandPageDown:      {key(ebiten.KeyPageDown)},
		CommandScrollUp:      {Stick(ebiten.StandardGamepadAxisRightStickVertical, true)},
		CommandScrollDown:    {Stick(ebiten.StandardGamepadAxisRightStickVertical, false)},
		CommandScrollLeft:    {Stick(ebiten.StandardGamepadAxisRightStickHorizontal, true)},
		CommandScrollRight:   {Stick(ebiten.StandardGamepadAxisRightStickHorizontal, false)},
		CommandFocusNext:     {key(ebiten.KeyTab)},
		CommandFocusPrevious: {key(ebiten.KeyTab).With(ModShift)},
		CommandPreviousTab:   {key(ebiten.KeyTab).With(ModCtrl | ModShift), key(ebiten.KeyPageUp).With(ModCtrl), pad(ebiten.StandardGamepadButtonFrontTopLeft)},
		CommandNextTab:       {key(ebiten.KeyTab).With(ModCtrl), key(ebiten.KeyPageDown).With(ModCtrl), pad(ebiten.StandardGamepadButtonFrontTopRight)},
		CommandActivate:      {pad(ebiten.StandardGamepadButtonRightBottom)},
		CommandBack:          {key(ebiten.KeyEscape), pad(ebiten.StandardGamepadButtonRightRight)},
		CommandMenu:          {key(ebiten.KeyContextMenu), key(ebiten.KeyF10).With(ModShift), pad(ebiten.StandardGamepadButtonCenterRight)},
		CommandPress:         {key(ebiten.KeyEnter), key(ebiten.KeySpace)},
		CommandOpen:          {key(ebiten.KeyArrowDown), key(ebiten.KeyArrowUp)},
		CommandAddSortKey:    {key(ebiten.KeyShift), pad(ebiten.StandardGamepadButtonRightLeft)},
		CommandResize:        {key(ebiten.KeyControl)},
		CommandTextLeft:      {key(ebiten.KeyArrowLeft)},
		CommandTextRight:     {key(ebiten.KeyArrowRight)},
		CommandTextUp:        {key(ebiten.KeyArrowUp)},
		CommandTextDown:      {key(ebiten.KeyArrowDown)},
		CommandTextStart:     {key(ebiten.KeyHome)},
		CommandTextEnd:       {key(ebiten.KeyEnd)},
		CommandTextBackspace: {key(ebiten.KeyBackspace)},
		CommandTextDelete:    {key(ebiten.KeyDelete)},
		CommandTextSubmit:    {key(ebiten.KeyEnter), key(ebiten.KeyNumpadEnter)},
		CommandTextDeselect:  {key(ebiten.KeyEscape)},
		CommandTextSelect:    {key(ebiten.KeyShift)},
	}
}

// A stick's binding is held once pushed past stickPress its way, until it
// falls under stickRelease.
const (
	stickPress   = 0.5
	stickRelease = 0.33
)

// commandState is what a command's bindings give in an update.
type commandState struct {
	held, before bool    // this update and the one before
	key, pad     bool    // held by a key, or by a gamepad's button
	stick        float64 // how far its sticks are pushed its way, the furthest
	stickHeld    bool
}

// SetBindings sets the bindings the State reads as each update begins;
// nil, DefaultBindings. It keeps b, so changes to the table take effect
// as the next update begins.
func (st *State) SetBindings(b *Bindings) { st.bindings = b }

// table returns the bindings set, or the defaults, made once.
func (st *State) table() *Bindings {
	if st.bindings != nil {
		return st.bindings
	}
	if st.defaults == nil {
		d := DefaultBindings()
		st.defaults = &d
	}
	return st.defaults
}

// updateCommands works out which commands the keys, buttons and sticks
// hold this update, the gamepads' only with GamepadCommands: none while
// nothing is touched, as for a UI without the key focus.
func (st *State) updateCommands() {
	if !st.anyKey && !st.anyButton && !st.anyAxis {
		if st.commandsSet {
			st.commands = [commandCount]commandState{}
			st.commandsSet = false
		}
		return
	}
	st.commandsSet = true
	b := st.table()
	var mods Mod
	for _, m := range modKeys {
		if st.keys[m.key] {
			mods |= m.mod
		}
	}
	for c := range b {
		st.commands[c] = st.commandOf(b, Command(c), mods)
	}
}

// commandOf works out what command c's bindings in b hold, with mods.
func (st *State) commandOf(b *Bindings, c Command, mods Mod) commandState {
	s := commandState{before: st.commands[c].held}
	for _, in := range b[c] {
		switch in.Source {
		case SourceKey:
			s.key = s.key || st.keyHolds(b, in, mods)
		case SourcePad:
			s.pad = s.pad || st.GamepadCommands && st.GamepadButtonPressed(in.Pad)
		case SourceStick:
			if st.GamepadCommands {
				s.stick = max(s.stick, pushed(st.GamepadAxis(in.Axis), in.Negative))
			}
		}
	}
	s.stickHeld = s.stick >= stickPress || st.commands[c].stickHeld && s.stick >= stickRelease
	s.held = s.key || s.pad || s.stickHeld
	return s
}

// pushed returns how far a stick at v is pushed one way, from 0 to 1.
func pushed(v float64, negative bool) float64 {
	if negative {
		v = -v
	}
	return max(v, 0)
}

// keyHolds reports whether key binding k is held with mods: its key down,
// its modifiers held, and no longer combination on its key in b held.
func (st *State) keyHolds(b *Bindings, k Binding, mods Mod) bool {
	if !st.KeyPressed(k.Key) || k.Mods&^mods != 0 {
		return false
	}
	for _, bs := range b {
		for _, o := range bs {
			if o.Source == SourceKey && o.Key == k.Key && o.Mods != k.Mods && o.Mods&k.Mods == k.Mods && o.Mods&^mods == 0 {
				return false // a longer combination held
			}
		}
	}
	return true
}

// command returns c's state; none for a nil State or a command out of
// range.
func (st *State) command(c Command) commandState {
	if st == nil || st.withheld || c < 0 || c >= commandCount {
		return commandState{}
	}
	return st.commands[c]
}

// CommandPressed reports whether a binding of c is held.
func (st *State) CommandPressed(c Command) bool { return st.command(c).held }

// CommandJustPressed reports whether c went down this update: the first of
// its bindings held.
func (st *State) CommandJustPressed(c Command) bool {
	s := st.command(c)
	return s.held && !s.before
}

// CommandByKey reports whether a key binding of c is held.
func (st *State) CommandByKey(c Command) bool { return st.command(c).key }

// CommandByPad reports whether a gamepad button bound to c is held.
func (st *State) CommandByPad(c Command) bool { return st.command(c).pad }

// CommandStick returns how far the sticks bound to c are pushed its way,
// the furthest, from 0 to 1.
func (st *State) CommandStick(c Command) float64 { return st.command(c).stick }
