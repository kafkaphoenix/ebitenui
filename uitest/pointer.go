package uitest

import (
	"image"

	"github.com/ebitenui/ebitenui/input"
	"github.com/hajimehoshi/ebiten/v2"
)

var _ input.CursorUpdater = (*Pointer)(nil)

// Pointer is a cursor updater a test sets (UI.CursorUpdater), as a
// gamepad's virtual pointer: At is where it points and Down whether its
// left button is held, just pressed or just let go as against the update
// before; Image is its cursor's image for the shape Shape, put at the
// pointer by Offset, with none for other shapes.
type Pointer struct {
	At     image.Point
	Down   bool
	Shape  string
	Image  *ebiten.Image
	Offset image.Point

	last bool // Down as the last update ended
}

// Update implements input.CursorUpdater.
func (p *Pointer) Update() {}

// AfterUpdate implements input.CursorUpdater.
func (p *Pointer) AfterUpdate() { p.last = p.Down }

// Draw implements input.CursorUpdater.
func (p *Pointer) Draw(*ebiten.Image) {}

// AfterDraw implements input.CursorUpdater.
func (p *Pointer) AfterDraw(*ebiten.Image) {}

// CursorPosition implements input.CursorUpdater.
func (p *Pointer) CursorPosition() (int, int) { return p.At.X, p.At.Y }

// MouseButtonPressed implements input.CursorUpdater: the left button.
func (p *Pointer) MouseButtonPressed(b ebiten.MouseButton) bool {
	return b == ebiten.MouseButtonLeft && p.Down
}

// MouseButtonJustPressed implements input.CursorUpdater.
func (p *Pointer) MouseButtonJustPressed(b ebiten.MouseButton) bool {
	return p.MouseButtonPressed(b) && !p.last
}

// MouseButtonJustReleased implements input.CursorUpdater.
func (p *Pointer) MouseButtonJustReleased(b ebiten.MouseButton) bool {
	return b == ebiten.MouseButtonLeft && !p.Down && p.last
}

// GetCursorImage implements input.CursorUpdater.
func (p *Pointer) GetCursorImage(shape string) *ebiten.Image {
	if shape == p.Shape {
		return p.Image
	}
	return nil
}

// GetCursorOffset implements input.CursorUpdater.
func (p *Pointer) GetCursorOffset(shape string) image.Point {
	if shape == p.Shape {
		return p.Offset
	}
	return image.Point{}
}
