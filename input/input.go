package input

import (
	"image"

	"github.com/hajimehoshi/ebiten/v2"
)

// CursorUpdater gives a UI's pointer and its cursor's images in place of
// the devices: a gamepad's virtual pointer, say (UI.CursorUpdater). Its
// Update and Draw run as the UI's do.
type CursorUpdater interface {
	// Called every Update call from Ebiten
	// Note that before this is called the current cursor shape is reset to DEFAULT every cycle
	Update()
	// Called at the end of every Update call
	AfterUpdate()
	// Called at the beginning of every Draw call.
	Draw(screen *ebiten.Image)
	// Called at the end of every Draw call
	AfterDraw(screen *ebiten.Image)
	// MouseButtonPressed returns whether mouse button b is currently pressed.
	MouseButtonPressed(b ebiten.MouseButton) bool
	// MouseButtonJustPressed returns whether mouse button b has just been pressed.
	// It only returns true during the first frame that the button is pressed.
	MouseButtonJustPressed(b ebiten.MouseButton) bool
	// MouseButtonJustReleased returns whether mouse button b has just been released.
	// It only returns true during the first frame that the button is released.
	MouseButtonJustReleased(b ebiten.MouseButton) bool
	// CursorPosition returns the current cursor position.
	// If you define a CursorPosition that doesn't align with a system cursor you will need to
	// set the CursorDrawMode to Custom. This is because ebiten doesn't have a way to set the
	// cursor location manually
	CursorPosition() (int, int)
	// Returns the image to use as the cursor
	// EbitenUI by default will look for the following cursors:
	//  "EWResize"
	//  "NSResize"
	//  "Default"
	GetCursorImage(name string) *ebiten.Image
	// Returns how far from the CursorPosition to offset the cursor image.
	// This is best used with cursors such as resizing.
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
