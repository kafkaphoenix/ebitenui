// Package input deals with user input: the devices, the mouse, the keyboard, the gamepads and the
// touch screen, read once a frame (Snapshot), and what each UI makes of them (State): what was just
// pressed or let go, where the pointer is in its pixels, the fingers' gestures, whether it is hovered,
// the cursor's shape it wishes. Each UI owns its State and its stack of input layers (Layers), so two
// UIs side by side each see every press once; the devices are the process's.
//
// The keys, gamepad buttons and sticks a UI and its widgets act on are its Bindings: each Command, such
// as Back or a text field's Backspace, with the inputs that give it, DefaultBindings unless the game sets
// its own (SetBindings, ebitenui.UI.Bindings), filled from the game's own bindings, which the game saves
// and checks for clashes. A binding's modifiers must be held, and more held do no harm, unless a longer
// combination on the same key is held: Shift+Tab holds back Tab. How far a stick is pushed to point a
// way, and how fast it scrolls, are its StickSettings, DefaultStick unless the game sets its own
// (SetStick, ebitenui.UI.Stick).
//
// Widget implementations should read their UI's input (widget.Widget.Input) rather than Ebitengine's
// functions directly, and act on commands (State.CommandPressed) rather than on keys. See docs/input.md.
package input
