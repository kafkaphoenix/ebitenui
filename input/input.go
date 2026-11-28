package input

import (
	"image"

	internalinput "github.com/ebitenui/ebitenui/internal/input"
	"github.com/hajimehoshi/ebiten/v2"
)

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

// This flag allows you to disable ebitenui's cursor management.
var CursorManagementEnabled = true

// This variable indicates if the UI has currently being hovered over.
var UIHovered = false

var currentCursorUpdater CursorUpdater = internalinput.InputHandler
var windowSize image.Point

// If the system cannot find a cursor image, it will revert to the system defaults.
// If cursorUpdater is nil the system will revert to the standard InputHandler system
//
// EbitenUI by default will look for the following cursors:
//
//	CursorEWResize  : "Cursor_EWResize"
//	CursorNSResize  : "Cursor_NSResize"
//	CursorDefault   : "Cursor_Default"
//	CursorPointer   : "Cursor_Pointer"
//	CursorText      : "Cursor_Text"
//	CursorCrosshair : "Cursor_Crosshair"
func SetCursorUpdater(cursorUpdater CursorUpdater) {
	if cursorUpdater == nil {
		cursorUpdater = internalinput.InputHandler
	}
	currentCursorUpdater = cursorUpdater
}

const (
	CursorDefault   = "Cursor_Default"
	CursorEWResize  = "Cursor_EWResize"
	CursorNSResize  = "Cursor_NSResize"
	CursorPointer   = "Cursor_Pointer"
	CursorText      = "Cursor_Text"
	CursorCrosshair = "Cursor_Crosshair"
	CursorNone      = "Cursor_None"
)

var currentCursor = CursorDefault

func SetCursorShape(name string) {
	currentCursor = name
}

func SetCursorImage(name string, cursorImage *ebiten.Image) {
	internalinput.InputHandler.SetCursorImage(name, cursorImage, image.Point{})
}

func SetCursorImageWithOffset(name string, cursorImage *ebiten.Image, offset image.Point) {
	internalinput.InputHandler.SetCursorImage(name, cursorImage, offset)
}

// MouseButtonPressed returns whether mouse button b is currently pressed.
func MouseButtonPressed(b ebiten.MouseButton) bool {
	return currentCursorUpdater.MouseButtonPressed(b)
}

// MouseButtonJustPressed returns whether mouse button b has just been pressed.
// It only returns true during the first frame that the button is pressed.
func MouseButtonJustPressed(b ebiten.MouseButton) bool {
	return currentCursorUpdater.MouseButtonJustPressed(b)
}

// MouseButtonJustPressed returns whether mouse button b has just been pressed.
// It only returns true during the first frame that the button is pressed.
func MouseButtonJustReleased(b ebiten.MouseButton) bool {
	return currentCursorUpdater.MouseButtonJustReleased(b)
}

// MouseButtonPressedLayer returns whether mouse button b is currently pressed if input layer l is
// eligible to handle it.
func MouseButtonPressedLayer(b ebiten.MouseButton, l *Layer) bool {
	if !MouseButtonPressed(b) {
		return false
	}

	x, y := CursorPosition()
	return l.ActiveFor(x, y, LayerEventTypeMouseButton)
}

// MouseButtonJustPressedLayer returns whether mouse button b has just been pressed if input layer l
// is eligible to handle it. It only returns true during the first frame that the button is pressed.
func MouseButtonJustPressedLayer(b ebiten.MouseButton, l *Layer) bool {
	if !MouseButtonJustPressed(b) {
		return false
	}

	x, y := CursorPosition()
	return l.ActiveFor(x, y, LayerEventTypeMouseButton)
}

// MouseButtonJustPressedLayer returns whether mouse button b has just been pressed if input layer l
// is eligible to handle it. It only returns true during the first frame that the button is pressed.
func MouseButtonJustReleasedLayer(b ebiten.MouseButton, l *Layer) bool {
	if !MouseButtonJustReleased(b) {
		return false
	}

	x, y := CursorPosition()
	return l.ActiveFor(x, y, LayerEventTypeMouseButton)
}

// CursorPosition returns the current cursor position.
func CursorPosition() (int, int) {
	return currentCursorUpdater.CursorPosition()
}

// Wheel returns current mouse wheel movement.
func Wheel() (float64, float64) {
	return internalinput.InputHandler.WheelX, internalinput.InputHandler.WheelY
}

// ScrollDelta returns how far the mouse wheel, a touchpad or another
// scroll device scrolls this update, in device-independent pixels, as the
// platform's settings have it (ebiten.ScrollDelta). Wheel's units vary
// among platforms and devices; these don't.
func ScrollDelta() (float64, float64) {
	return internalinput.InputHandler.ScrollX, internalinput.InputHandler.ScrollY
}

// WheelLayer returns current mouse wheel movement if input layer l is eligible to handle it.
// If l is not eligible, it returns 0, 0.
func WheelLayer(l *Layer) (float64, float64) {
	x, y := Wheel()
	if x == 0 && y == 0 {
		return 0, 0
	}

	cx, cy := CursorPosition()
	if !l.ActiveFor(cx, cy, LayerEventTypeWheel) {
		return 0, 0
	}

	return x, y
}

// Chars returns the characters typed this update.
func Chars() []rune {
	return internalinput.InputHandler.InputChars
}

// KeyPressed returns whether key k is currently pressed.
func KeyPressed(k ebiten.Key) bool {
	return k >= 0 && k <= ebiten.KeyMax && internalinput.InputHandler.KeyPressed[k]
}

// KeyJustPressed returns whether key k went down since the last update.
func KeyJustPressed(k ebiten.Key) bool {
	return k >= 0 && k <= ebiten.KeyMax && internalinput.InputHandler.KeyJustPressed[k]
}

// GamepadButtonPressed returns whether button b is down on any gamepad with
// the standard layout.
func GamepadButtonPressed(b ebiten.StandardGamepadButton) bool {
	return b >= 0 && b <= ebiten.StandardGamepadButtonMax && internalinput.InputHandler.GamepadButtonPressed[b]
}

// GamepadButtonJustPressed returns whether button b went down since the last
// update. A button is down while any gamepad with the standard layout holds
// it, so two gamepads pressing it together press it once.
func GamepadButtonJustPressed(b ebiten.StandardGamepadButton) bool {
	return b >= 0 && b <= ebiten.StandardGamepadButtonMax && internalinput.InputHandler.GamepadButtonJustPressed[b]
}

// GamepadAxis returns axis a, from -1 to 1, as the gamepad with the
// standard layout pushing it furthest has it, so a gamepad at rest doesn't
// hide one in use.
func GamepadAxis(a ebiten.StandardGamepadAxis) float64 {
	if a < 0 || a > ebiten.StandardGamepadAxisMax {
		return 0
	}
	return internalinput.InputHandler.GamepadAxis[a]
}

// AnyKeyPressed returns whether any key is currently pressed.
func AnyKeyPressed() bool {
	return internalinput.InputHandler.AnyKeyPressed
}

// TouchCount returns the number of fingers on the screen. The first one is
// the pointer, its left button down while the finger is.
func TouchCount() int {
	return internalinput.InputHandler.TouchCount
}

// TouchPinch returns how much the first two fingers on the screen spread
// apart since the last update, as a ratio: above 1 they spread, below 1
// they pinch; 1 unless the same two fingers were down then too.
func TouchPinch() float64 {
	return internalinput.InputHandler.TouchPinch
}

// TouchCenter returns the midpoint of the first two fingers on the screen,
// in pixels, which a pinch zooms about, and whether two fingers are down.
func TouchCenter() (x, y float64, ok bool) {
	return internalinput.InputHandler.TouchCenter()
}

// WindowFocused reports whether the game's window had the focus at the
// last update: not while it is minimized or another window is in front.
// What the interface times by itself, as a notice's time on screen, waits
// while it hasn't.
func WindowFocused() bool {
	return internalinput.InputHandler.Focused
}

// TouchPan returns how far the midpoint of the first two fingers on the
// screen moved since the last update, in pixels; nothing unless the same
// two fingers were down then too.
func TouchPan() (float64, float64) {
	return internalinput.InputHandler.TouchPanX, internalinput.InputHandler.TouchPanY
}

// TouchGesture returns whether the touch going on, or the one that just
// lifted, has had two fingers or more: a gesture, which clicks nothing.
func TouchGesture() bool {
	return internalinput.InputHandler.TouchGesture
}

// This method returns the drawable screen size whether it is fullscreen or not.
func GetWindowSize() image.Point {
	return windowSize
}

func Update() {
	SetCursorShape(CursorDefault)
	currentCursorUpdater.Update()
	if currentCursorUpdater != internalinput.InputHandler {
		internalinput.InputHandler.Update()
	}
	internalinput.InternalUIHovered = false
}

func AfterUpdate() {
	currentCursorUpdater.AfterUpdate()
	if currentCursorUpdater != internalinput.InputHandler {
		internalinput.InputHandler.AfterUpdate()
	}
}

func Draw(screen *ebiten.Image) {
	windowSize = screen.Bounds().Max
	currentCursorUpdater.Draw(screen)
}

func AfterDraw(screen *ebiten.Image) {
	currentCursorUpdater.AfterDraw(screen)
	UIHovered = internalinput.InternalUIHovered
	if CursorManagementEnabled {
		// Process Cursor
		posX, posY := currentCursorUpdater.CursorPosition()
		// If the cursor is outside the window, do nothing.
		if posX < 0 || posY < 0 || posX > windowSize.X || posY > windowSize.Y {
			return
		}
		cursorImage := currentCursorUpdater.GetCursorImage(currentCursor)
		// If we have a cursor image hide current cursor and use it
		if cursorImage != nil {
			if ebiten.CursorMode() != ebiten.CursorModeHidden {
				ebiten.SetCursorMode(ebiten.CursorModeHidden)
			}
			cursorOffset := currentCursorUpdater.GetCursorOffset(currentCursor)
			op := &ebiten.DrawImageOptions{}
			op.GeoM.Translate(float64(posX+cursorOffset.X), float64(posY+cursorOffset.Y))
			screen.DrawImage(cursorImage, op)
			// If we don't have an image use the system shapes.
		} else {
			cursorMode := ebiten.CursorModeVisible
			switch currentCursor {
			case CursorDefault:
				ebiten.SetCursorShape(ebiten.CursorShapeDefault)
			case CursorEWResize:
				ebiten.SetCursorShape(ebiten.CursorShapeEWResize)
			case CursorNSResize:
				ebiten.SetCursorShape(ebiten.CursorShapeNSResize)
			case CursorText:
				ebiten.SetCursorShape(ebiten.CursorShapeText)
			case CursorCrosshair:
				ebiten.SetCursorShape(ebiten.CursorShapeCrosshair)
			case CursorPointer:
				ebiten.SetCursorShape(ebiten.CursorShapePointer)
			case CursorNone:
				cursorMode = ebiten.CursorModeHidden
			default:
				ebiten.SetCursorShape(ebiten.CursorShapeDefault)
			}
			if ebiten.CursorMode() != cursorMode {
				ebiten.SetCursorMode(cursorMode)
			}
		}
	}
}
