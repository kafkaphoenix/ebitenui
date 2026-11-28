// Package input deals with user input: the devices, the mouse, the keyboard, the gamepads and the
// touch screen, read once a frame (Snapshot), and what each UI makes of them (State): what was just
// pressed or let go, where the pointer is in its pixels, the fingers' gestures, whether it is hovered,
// the cursor's shape it wishes. Each UI owns its State and its stack of input layers (Layers), so two
// UIs side by side each see every press once; the devices are the process's.
//
// Widget implementations should read their UI's input (widget.Widget.Input) rather than Ebitengine's
// functions directly.
package input
