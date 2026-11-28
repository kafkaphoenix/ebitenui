package input

import (
	"image"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

type DefaultInternalHandler struct {
	LeftMouseButtonPressed   bool
	MiddleMouseButtonPressed bool
	RightMouseButtonPressed  bool
	CursorX                  int
	CursorY                  int
	WheelX                   float64
	WheelY                   float64
	ScrollX, ScrollY         float64 // the scrolling, in device-independent pixels

	LeftMouseButtonJustPressed   bool
	MiddleMouseButtonJustPressed bool
	RightMouseButtonJustPressed  bool

	LeftMouseButtonJustReleased   bool
	MiddleMouseButtonJustReleased bool
	RightMouseButtonJustReleased  bool

	LastLeftMouseButtonPressed   bool
	LastMiddleMouseButtonPressed bool
	LastRightMouseButtonPressed  bool

	InputChars []rune
	// KeyPressed holds the keys down, KeyJustPressed those that went down
	// since the last update.
	KeyPressed     [ebiten.KeyMax + 1]bool
	KeyJustPressed [ebiten.KeyMax + 1]bool
	AnyKeyPressed  bool

	// GamepadButtonPressed holds the buttons down on any gamepad with the
	// standard layout, GamepadButtonJustPressed those that went down since
	// the last update.
	GamepadButtonPressed     [ebiten.StandardGamepadButtonMax + 1]bool
	GamepadButtonJustPressed [ebiten.StandardGamepadButtonMax + 1]bool
	// GamepadAxis holds each axis as the gamepad pushing it furthest has it,
	// from -1 to 1.
	GamepadAxis [ebiten.StandardGamepadAxisMax + 1]float64

	// Devices is where the keyboard, the gamepads and the touches are read.
	Devices  Devices
	gamepads []ebiten.GamepadID // reused each update

	// TouchCount is the number of fingers on the screen. TouchGesture is
	// whether the touch going on, or the one that just lifted, has had two
	// fingers or more: a gesture, not a tap.
	TouchCount   int
	TouchGesture bool
	// TouchPinch is how much the first two fingers spread apart since the
	// last update, as a ratio (1 without two fingers on the screen in both),
	// TouchPanX and TouchPanY how far their midpoint moved.
	TouchPinch           float64
	TouchPanX, TouchPanY float64
	pair                 [2]image.Point    // where the first two fingers were
	pairIDs              [2]ebiten.TouchID // which fingers they were
	paired               bool              // whether two fingers were down
	// KeepTouchHover, set while a touch is down, keeps the pointer where the
	// touch lifts, as a hover; otherwise on a touch screen it leaves the
	// screen the update after, so a tap leaves nothing hovered. A long press
	// sets it.
	KeepTouchHover bool
	lifted         bool // a touch lifted in the last update

	isTouched bool
	// Focused is whether the game's window had the focus at the last
	// update; true before the first.
	Focused      bool
	cursorImages map[string]*ebiten.Image
	cursorOffset map[string]image.Point

	touchIDs []ebiten.TouchID

	// screen is the transform the interface's image is drawn to the screen
	// with, inverse its inverse, which mapped says positions go through.
	screen, inverse ebiten.GeoM
	mapped          bool
}

var InternalUIHovered = false

var InputHandler = &DefaultInternalHandler{
	Devices:      Ebitengine{},
	TouchPinch:   1,
	Focused:      true,
	cursorImages: make(map[string]*ebiten.Image),
	cursorOffset: make(map[string]image.Point),
}

// Update updates the input system. This is called by the UI.
func (handler *DefaultInternalHandler) Update() {
	handler.Focused = handler.Devices.IsFocused()
	if !handler.updateTouches() && !handler.Devices.IsTouchscreen() {
		// Only on platforms with a mouse pointer: on touch screens
		// ebiten.CursorPosition() reports (0, 0), and the pointer stays
		// where the touches put it.
		//
		// TODO: maybe get rid of this special condition when fireEvents are
		// moved to the Update() tree.
		// See issue #100.
		handler.LeftMouseButtonPressed = handler.Devices.IsMouseButtonPressed(ebiten.MouseButtonLeft)
		handler.MiddleMouseButtonPressed = handler.Devices.IsMouseButtonPressed(ebiten.MouseButtonMiddle)
		handler.RightMouseButtonPressed = handler.Devices.IsMouseButtonPressed(ebiten.MouseButtonRight)
		handler.CursorX, handler.CursorY = handler.toUI(handler.Devices.CursorPosition())
	}

	wx, wy := handler.Devices.Wheel()
	handler.WheelX += wx
	handler.WheelY += wy
	sx, sy := handler.Devices.ScrollDelta()
	handler.ScrollX += sx
	handler.ScrollY += sy

	handler.InputChars = handler.Devices.AppendInputChars(handler.InputChars)
	handler.updateKeys()
	handler.updateGamepads()
	handler.LeftMouseButtonJustPressed = handler.LeftMouseButtonPressed && handler.LeftMouseButtonPressed != handler.LastLeftMouseButtonPressed
	handler.MiddleMouseButtonJustPressed = handler.MiddleMouseButtonPressed && handler.MiddleMouseButtonPressed != handler.LastMiddleMouseButtonPressed
	handler.RightMouseButtonJustPressed = handler.RightMouseButtonPressed && handler.RightMouseButtonPressed != handler.LastRightMouseButtonPressed

	handler.LeftMouseButtonJustReleased = !handler.LeftMouseButtonPressed && handler.LeftMouseButtonPressed != handler.LastLeftMouseButtonPressed
	handler.MiddleMouseButtonJustReleased = !handler.MiddleMouseButtonPressed && handler.MiddleMouseButtonPressed != handler.LastMiddleMouseButtonPressed
	handler.RightMouseButtonJustReleased = !handler.RightMouseButtonPressed && handler.RightMouseButtonPressed != handler.LastRightMouseButtonPressed

	handler.LastLeftMouseButtonPressed = handler.LeftMouseButtonPressed
	handler.LastMiddleMouseButtonPressed = handler.MiddleMouseButtonPressed
	handler.LastRightMouseButtonPressed = handler.RightMouseButtonPressed
}

// SetScreenTransform has the positions read from the devices, in the
// screen's pixels, mapped back through g, the transform the interface's
// image is drawn to the screen with, into the interface's pixels; the
// identity, or a transform that can't be undone, maps nothing.
func (handler *DefaultInternalHandler) SetScreenTransform(g ebiten.GeoM) {
	if g == handler.screen {
		return
	}
	handler.screen, handler.inverse = g, g
	handler.mapped = g != (ebiten.GeoM{}) && g.IsInvertible()
	if handler.mapped {
		handler.inverse.Invert()
	}
}

// toUI maps x, y, a position read from the devices, into the interface's
// pixels.
func (handler *DefaultInternalHandler) toUI(x, y int) (int, int) {
	if !handler.mapped {
		return x, y
	}
	fx, fy := handler.inverse.Apply(float64(x), float64(y))
	return int(math.Floor(fx)), int(math.Floor(fy))
}

func (handler *DefaultInternalHandler) AfterUpdate() {
	handler.InputChars = handler.InputChars[:0]
	handler.WheelX, handler.WheelY = 0, 0
	handler.ScrollX, handler.ScrollY = 0, 0
}

func (handler *DefaultInternalHandler) Draw(_ *ebiten.Image) {}

func (handler *DefaultInternalHandler) AfterDraw(_ *ebiten.Image) {}

func (handler *DefaultInternalHandler) MouseButtonPressed(b ebiten.MouseButton) bool {
	switch b {
	case ebiten.MouseButtonLeft:
		return handler.LeftMouseButtonPressed
	case ebiten.MouseButtonMiddle:
		return handler.MiddleMouseButtonPressed
	case ebiten.MouseButtonRight:
		return handler.RightMouseButtonPressed
	case ebiten.MouseButton3, ebiten.MouseButton4:
		return false
	default:
		return false
	}
}

func (handler *DefaultInternalHandler) MouseButtonJustPressed(b ebiten.MouseButton) bool {
	switch b {
	case ebiten.MouseButtonLeft:
		return handler.LeftMouseButtonJustPressed
	case ebiten.MouseButtonMiddle:
		return handler.MiddleMouseButtonJustPressed
	case ebiten.MouseButtonRight:
		return handler.RightMouseButtonJustPressed
	case ebiten.MouseButton3, ebiten.MouseButton4:
		return false
	default:
		return false
	}
}

func (handler *DefaultInternalHandler) MouseButtonJustReleased(b ebiten.MouseButton) bool {
	switch b {
	case ebiten.MouseButtonLeft:
		return handler.LeftMouseButtonJustReleased
	case ebiten.MouseButtonMiddle:
		return handler.MiddleMouseButtonJustReleased
	case ebiten.MouseButtonRight:
		return handler.RightMouseButtonJustReleased
	case ebiten.MouseButton3, ebiten.MouseButton4:
		return false
	default:
		return false
	}
}

func (handler *DefaultInternalHandler) CursorPosition() (int, int) {
	return handler.CursorX, handler.CursorY
}

func (handler *DefaultInternalHandler) GetCursorImage(name string) *ebiten.Image {
	return handler.cursorImages[name]
}

func (handler *DefaultInternalHandler) GetCursorOffset(name string) image.Point {
	return handler.cursorOffset[name]
}
func (handler *DefaultInternalHandler) SetCursorImage(name string, cursorImage *ebiten.Image, offset image.Point) {
	handler.cursorImages[name] = cursorImage
	handler.cursorOffset[name] = offset
}
