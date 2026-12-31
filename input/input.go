package input

import (
	"image"

	"github.com/hajimehoshi/ebiten/v2"
)

// CursorUpdater gives a UI's pointer and its cursor's images in place of
// the devices: a gamepad's virtual pointer, say (UI.CursorUpdater). Its
// Update and Draw run as the UI's do.
type CursorUpdater interface {
	// Update is called as each update of the UI begins, its cursor's shape
	// back at CursorDefault, and AfterUpdate as it ends.
	Update()
	AfterUpdate()
	// Draw is called as each draw of the UI begins, and AfterDraw as it
	// ends.
	Draw(screen *ebiten.Image)
	AfterDraw(screen *ebiten.Image)
	// MouseButtonPressed reports whether mouse button b is held,
	// MouseButtonJustPressed whether it went down this update, and
	// MouseButtonJustReleased whether it was let go.
	MouseButtonPressed(b ebiten.MouseButton) bool
	MouseButtonJustPressed(b ebiten.MouseButton) bool
	MouseButtonJustReleased(b ebiten.MouseButton) bool
	// CursorPosition returns where the pointer is, in the UI's pixels. The
	// system's cursor stays where the mouse is: a pointer elsewhere needs an
	// image for each shape (GetCursorImage) to be seen.
	CursorPosition() (int, int)
	// GetCursorImage returns the image drawn at the pointer for the shape
	// name, one of the Cursor names, or nil for the system's own, and
	// GetCursorOffset how far from the pointer it is drawn.
	GetCursorImage(name string) *ebiten.Image
	GetCursorOffset(name string) image.Point
}

// Device is a kind of device the player plays with (State.LastDevice).
type Device int

const (
	// DeviceKeyboardMouse is the keyboard and the mouse, a touch screen's
	// fingers too: what a UI starts with.
	DeviceKeyboardMouse Device = iota
	// DeviceGamepad is a gamepad.
	DeviceGamepad
)

// The cursor's shapes a UI may wish (State.SetCursorShape). Without an
// image of the UI's for one, the system's shape shows.
const (
	CursorDefault   = "Cursor_Default"
	CursorEWResize  = "Cursor_EWResize"
	CursorNSResize  = "Cursor_NSResize"
	CursorPointer   = "Cursor_Pointer"
	CursorText      = "Cursor_Text"
	CursorCrosshair = "Cursor_Crosshair"
	CursorNone      = "Cursor_None"
	// The diagonal resizes: from the top left and bottom right corners
	// (NWSE), and from the top right and bottom left ones (NESW).
	CursorNWSEResize = "Cursor_NWSEResize"
	CursorNESWResize = "Cursor_NESWResize"
	CursorMove       = "Cursor_Move"
	CursorNotAllowed = "Cursor_NotAllowed"
)
