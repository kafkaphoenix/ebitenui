// Package input reads the devices a UI takes its input from: Ebitengine's,
// or the stand-in of a test (package uitest).
package input

import (
	"runtime"

	"github.com/ebitenui/ebitenui/internal/jsUtil"
	"github.com/hajimehoshi/ebiten/v2"
)

// Devices is where the mouse, the keyboard, the gamepads and the touches
// are read: Ebitengine, or a stand-in in tests (package uitest).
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
}

// touchscreen is whether the platform has a touch screen and no mouse
// pointer. Ebitengine reports no cursor position on Android and iOS.
var touchscreen = jsUtil.IsMobileBrowser() || runtime.GOOS == "android" || runtime.GOOS == "ios"

// Ebitengine reads the devices from Ebitengine.
type Ebitengine struct{}

// Process is the process's devices, which every UI's input reads: one
// mouse, keyboard and screen, Ebitengine's, or the stand-in a test puts in
// their place (uitest.Use). It is the process's, as the devices are; set it
// on the game's goroutine.
var Process Devices = Ebitengine{}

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

// StandardGamepadAxisValue returns where gamepad id's axis a is, from -1 to
// 1.
func (Ebitengine) StandardGamepadAxisValue(id ebiten.GamepadID, a ebiten.StandardGamepadAxis) float64 {
	return ebiten.StandardGamepadAxisValue(id, a)
}
