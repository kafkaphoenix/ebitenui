package input

import (
	"runtime"

	"github.com/ebitenui/ebitenui/internal/browser"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/exp/textinput"
)

// Devices is where a UI's mouse, keyboard, gamepads and touches are read, and
// its text composed: Ebitengine's, unless the UI is given others
// (ebitenui.UI.Devices). A game's own embeds Ebitengine and gives what
// differs, as the gamepad of one player; package uitest has a test's.
type Devices interface {
	IsMouseButtonPressed(b ebiten.MouseButton) bool
	CursorPosition() (int, int)
	// Wheel, ScrollDelta and AppendInputChars report what happened since the
	// last update: the wheel in its own units, which vary among platforms
	// and devices, and the scrolling in device-independent pixels, as the
	// platform's settings have it.
	Wheel() (float64, float64)
	ScrollDelta() (float64, float64)
	AppendInputChars(chars []rune) []rune
	IsKeyPressed(k ebiten.Key) bool
	AppendGamepadIDs(ids []ebiten.GamepadID) []ebiten.GamepadID
	// IsStandardGamepadLayoutAvailable reports whether a gamepad has the
	// standard layout, the only ones a UI reads.
	IsStandardGamepadLayoutAvailable(id ebiten.GamepadID) bool
	// IsStandardGamepadButtonPressed and StandardGamepadAxisValue report
	// nothing for a gamepad without the standard layout, as Ebitengine does.
	IsStandardGamepadButtonPressed(id ebiten.GamepadID, b ebiten.StandardGamepadButton) bool
	StandardGamepadAxisValue(id ebiten.GamepadID, a ebiten.StandardGamepadAxis) float64
	AppendTouchIDs(ids []ebiten.TouchID) []ebiten.TouchID
	TouchPosition(id ebiten.TouchID) (int, int)
	// IsTouchscreen reports whether the platform has a touch screen and no
	// mouse pointer: Android, iOS, or a browser on one of them.
	IsTouchscreen() bool
	// IsFocused reports whether the game's window has the focus: not while
	// it is minimized or another window is in front.
	IsFocused() bool
	// UpdateComposer runs the platform's text input for c for a tick, and
	// reports whether it took the tick's keys; EndComposer ends its session,
	// committing what is composed or not (widget.TextInputOpts.IME).
	UpdateComposer(c *textinput.Composer) (handled bool)
	EndComposer(c *textinput.Composer, commit bool)
}

// touchscreen is whether the platform has a touch screen and no mouse
// pointer. Ebitengine reports no cursor position on Android and iOS.
var touchscreen = browser.IsMobile() || runtime.GOOS == "android" || runtime.GOOS == "ios"

// Ebitengine is Ebitengine's devices: the process's one mouse, keyboard and
// screen, and every gamepad.
type Ebitengine struct{}

// UpdateComposer runs the platform's text input for c. As the platform fails
// it has dropped the session: the next tick starts another.
func (Ebitengine) UpdateComposer(c *textinput.Composer) (handled bool) {
	handled, _ = c.Update()
	return handled
}

// EndComposer ends c's session, committing what is composed or not.
func (Ebitengine) EndComposer(c *textinput.Composer, commit bool) {
	if commit {
		c.Confirm()
	} else {
		c.Cancel()
	}
}

// AppendTouchIDs appends the IDs of the touches on the screen to ids.
func (Ebitengine) AppendTouchIDs(ids []ebiten.TouchID) []ebiten.TouchID {
	return ebiten.AppendTouchIDs(ids)
}

// TouchPosition returns where touch id is.
func (Ebitengine) TouchPosition(id ebiten.TouchID) (int, int) { return ebiten.TouchPosition(id) }

// IsTouchscreen reports whether the platform has a touch screen and no
// mouse pointer.
func (Ebitengine) IsTouchscreen() bool { return touchscreen }

// IsFocused reports whether the game's window has the focus.
func (Ebitengine) IsFocused() bool { return ebiten.IsFocused() }

// IsMouseButtonPressed reports whether mouse button b is held.
func (Ebitengine) IsMouseButtonPressed(b ebiten.MouseButton) bool {
	return ebiten.IsMouseButtonPressed(b)
}

// CursorPosition returns where the mouse pointer is.
func (Ebitengine) CursorPosition() (int, int) { return ebiten.CursorPosition() }

// Wheel returns how far the wheel turned since the last update, in its own
// units.
func (Ebitengine) Wheel() (float64, float64) { return ebiten.Wheel() }

// ScrollDelta returns how far the platform scrolled since the last update,
// in device-independent pixels.
func (Ebitengine) ScrollDelta() (float64, float64) { return ebiten.ScrollDelta() }

// AppendInputChars appends the characters typed since the last update to
// chars.
func (Ebitengine) AppendInputChars(chars []rune) []rune { return ebiten.AppendInputChars(chars) }

// IsKeyPressed reports whether key k is held.
func (Ebitengine) IsKeyPressed(k ebiten.Key) bool { return ebiten.IsKeyPressed(k) }

// AppendGamepadIDs appends the IDs of the gamepads connected to ids.
func (Ebitengine) AppendGamepadIDs(ids []ebiten.GamepadID) []ebiten.GamepadID {
	return ebiten.AppendGamepadIDs(ids)
}

// IsStandardGamepadLayoutAvailable reports whether gamepad id has the
// standard layout.
func (Ebitengine) IsStandardGamepadLayoutAvailable(id ebiten.GamepadID) bool {
	return ebiten.IsStandardGamepadLayoutAvailable(id)
}

// IsStandardGamepadButtonPressed reports whether gamepad id's button b is
// held.
func (Ebitengine) IsStandardGamepadButtonPressed(id ebiten.GamepadID, b ebiten.StandardGamepadButton) bool {
	return ebiten.IsStandardGamepadButtonPressed(id, b)
}

// StandardGamepadButtonValue returns how far down gamepad id's button b is,
// from 0 to 1. A UI asks only whether one is held: this is for a game that
// reads its own input from the same devices.
func (Ebitengine) StandardGamepadButtonValue(id ebiten.GamepadID, b ebiten.StandardGamepadButton) float64 {
	return ebiten.StandardGamepadButtonValue(id, b)
}

// StandardGamepadAxisValue returns where gamepad id's axis a is, from -1 to
// 1.
func (Ebitengine) StandardGamepadAxisValue(id ebiten.GamepadID, a ebiten.StandardGamepadAxis) float64 {
	return ebiten.StandardGamepadAxisValue(id, a)
}
