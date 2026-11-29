package input_test

import (
	"testing"

	"github.com/ebitenui/ebitenui/input"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/matryer/is"
)

// Each cursor shape a UI may wish shows as the system's own, and one the
// system has none for as its default.
func TestSystemShape(t *testing.T) {
	is := is.New(t)
	for shape, want := range map[string]ebiten.CursorShapeType{
		input.CursorDefault: ebiten.CursorShapeDefault, input.CursorPointer: ebiten.CursorShapePointer,
		input.CursorText: ebiten.CursorShapeText, input.CursorCrosshair: ebiten.CursorShapeCrosshair,
		input.CursorEWResize: ebiten.CursorShapeEWResize, input.CursorNSResize: ebiten.CursorShapeNSResize,
		input.CursorNWSEResize: ebiten.CursorShapeNWSEResize, input.CursorNESWResize: ebiten.CursorShapeNESWResize,
		input.CursorMove: ebiten.CursorShapeMove, input.CursorNotAllowed: ebiten.CursorShapeNotAllowed,
		"Cursor_Own": ebiten.CursorShapeDefault, // a UI's own, drawn by its image
	} {
		is.Equal(input.SystemShape(shape), want) // shape
	}
}
