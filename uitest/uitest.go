// Package uitest plays a user on an interface in tests: Devices stands in
// for the mouse, the keyboard, the gamepads and the touch screen, and a
// Driver runs the interface frame by frame while it clicks, drags, taps,
// swipes, types, presses or holds keys, and presses gamepad buttons and
// tilts sticks, so a test presses where a player would instead of firing
// widget events.
//
// A test gives its UI the devices (ebitenui.UI.Devices), as New does; a UI's
// cursor updater still takes the pointer's place, as it does in a game, and
// Pointer stands in for one. See docs/uitest.md.
package uitest

import (
	"image"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/exp/textinput"
)

// Devices is a mouse, a keyboard, gamepads and a screen a test sets, which
// report in each update what Ebitengine's would, to every UI given them and
// to a game's own input.
type Devices struct {
	// Cursor is where the mouse pointer is; Mouse is each button held.
	Cursor image.Point
	Mouse  [ebiten.MouseButtonMax + 1]bool
	// WheelX and WheelY are how far the wheel turns, in its units,
	// ScrollX and ScrollY how far that scrolls, in pixels, and Chars the
	// text typed, all by the next update only: AfterUpdate clears them.
	WheelX, WheelY   float64
	ScrollX, ScrollY float64
	Chars            []rune

	Keys [ebiten.KeyMax + 1]bool
	// Pads are the gamepads connected, with the standard layout unless a
	// pad says otherwise; pad i has the ID i. Changing how many connects or
	// disconnects them.
	Pads []Pad
	// Touches are the fingers on the screen, where each is; their IDs count
	// up from FirstTouchID, so changing it puts down other fingers.
	// Touchscreen makes the platform one without a mouse pointer.
	Touches      []image.Point
	FirstTouchID ebiten.TouchID
	Touchscreen  bool
	// Unfocused makes the game's window one without the focus, as while it
	// is minimized.
	Unfocused bool

	// ComposerHandles is whether the platform's text input takes a tick's
	// keys, ComposerUpdates how many ticks it ran for, and OnEndComposer is
	// called as its session ends, committing what is composed or not.
	ComposerHandles bool
	ComposerUpdates int
	OnEndComposer   func(commit bool)
}

// Pad is a gamepad, with the standard layout unless Nonstandard: one
// without it a UI counts out and reads nothing from.
type Pad struct {
	Buttons     [ebiten.StandardGamepadButtonMax + 1]bool
	Axes        [ebiten.StandardGamepadAxisMax + 1]float64
	Nonstandard bool
}

// AfterUpdate ends an update: the wheel is still and nothing is typed until
// the test turns it or types again. A Driver calls it after each; a test
// that updates its UI by itself does once everything has read them.
func (d *Devices) AfterUpdate() {
	d.WheelX, d.WheelY, d.ScrollX, d.ScrollY = 0, 0, 0, 0
	d.Chars = d.Chars[:0]
}

// UpdateComposer counts the tick and reports ComposerHandles.
func (d *Devices) UpdateComposer(*textinput.Composer) (handled bool) {
	d.ComposerUpdates++
	return d.ComposerHandles
}

// EndComposer calls OnEndComposer, if set.
func (d *Devices) EndComposer(_ *textinput.Composer, commit bool) {
	if d.OnEndComposer != nil {
		d.OnEndComposer(commit)
	}
}

// IsMouseButtonPressed reports whether Mouse holds button b.
func (d *Devices) IsMouseButtonPressed(b ebiten.MouseButton) bool { return d.Mouse[b] }

// CursorPosition returns Cursor.
func (d *Devices) CursorPosition() (int, int) { return d.Cursor.X, d.Cursor.Y }

// Wheel returns WheelX and WheelY.
func (d *Devices) Wheel() (float64, float64) { return d.WheelX, d.WheelY }

// ScrollDelta returns ScrollX and ScrollY.
func (d *Devices) ScrollDelta() (float64, float64) { return d.ScrollX, d.ScrollY }

// AppendInputChars appends Chars to chars.
func (d *Devices) AppendInputChars(chars []rune) []rune { return append(chars, d.Chars...) }

// IsKeyPressed reports whether Keys holds key k.
func (d *Devices) IsKeyPressed(k ebiten.Key) bool { return d.Keys[k] }

// AppendGamepadIDs appends the IDs of Pads to ids: pad i's is i.
func (d *Devices) AppendGamepadIDs(ids []ebiten.GamepadID) []ebiten.GamepadID {
	for i := range d.Pads {
		ids = append(ids, ebiten.GamepadID(i))
	}
	return ids
}

// IsStandardGamepadLayoutAvailable reports whether pad id is connected and
// not Nonstandard.
func (d *Devices) IsStandardGamepadLayoutAvailable(id ebiten.GamepadID) bool {
	return int(id) < len(d.Pads) && !d.Pads[id].Nonstandard
}

// IsStandardGamepadButtonPressed reports whether pad id holds button b;
// false for a pad not connected or Nonstandard, as Ebitengine has it.
func (d *Devices) IsStandardGamepadButtonPressed(id ebiten.GamepadID, b ebiten.StandardGamepadButton) bool {
	return d.IsStandardGamepadLayoutAvailable(id) && d.Pads[id].Buttons[b]
}

// StandardGamepadButtonValue returns how far down pad id's button b is: 1
// held, 0 not, as for a pad not connected or Nonstandard.
func (d *Devices) StandardGamepadButtonValue(id ebiten.GamepadID, b ebiten.StandardGamepadButton) float64 {
	if d.IsStandardGamepadButtonPressed(id, b) {
		return 1
	}
	return 0
}

// StandardGamepadAxisValue returns where pad id's axis a is; 0 for a pad
// not connected or Nonstandard, as Ebitengine has it.
func (d *Devices) StandardGamepadAxisValue(id ebiten.GamepadID, a ebiten.StandardGamepadAxis) float64 {
	if !d.IsStandardGamepadLayoutAvailable(id) {
		return 0
	}
	return d.Pads[id].Axes[a]
}

// AppendTouchIDs appends the IDs of Touches to ids, counting up from
// FirstTouchID.
func (d *Devices) AppendTouchIDs(ids []ebiten.TouchID) []ebiten.TouchID {
	for i := range d.Touches {
		ids = append(ids, d.FirstTouchID+ebiten.TouchID(i))
	}
	return ids
}

// TouchPosition returns where touch id is; 0, 0 for one not on the screen.
func (d *Devices) TouchPosition(id ebiten.TouchID) (int, int) {
	i := int(id - d.FirstTouchID)
	if i < 0 || i >= len(d.Touches) {
		return 0, 0
	}
	return d.Touches[i].X, d.Touches[i].Y
}

// IsTouchscreen returns Touchscreen.
func (d *Devices) IsTouchscreen() bool { return d.Touchscreen }

// IsFocused reports whether the game's window has the focus: unless
// Unfocused.
func (d *Devices) IsFocused() bool { return !d.Unfocused }
