//go:build gpu

package gputest_test

import (
	"image"
	"image/color"
	"testing"

	eimage "github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/internal/gputest"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
)

// A graphic's nine-slice stretches over the graphic's rect, and only it.
func TestGraphic_NineSliceFillsItsRect(t *testing.T) {
	red := color.RGBA{255, 0, 0, 255}
	g := widget.NewGraphic(widget.GraphicOpts.ImageNineSlice(eimage.NewNineSliceColor(red)))
	g.Validate()
	g.SetLocation(image.Rect(10, 10, 40, 30))
	points := []image.Point{{10, 10}, {39, 29}, {9, 9}, {40, 30}}
	want := []color.RGBA{red, red, {}, {}}
	gputest.Frame(func(*ebiten.Image) {
		dst := ebiten.NewImage(50, 40)
		defer dst.Deallocate()
		g.Render(dst)
		for i, p := range points {
			if got := dst.At(p.X, p.Y).(color.RGBA); got != want[i] {
				t.Errorf("at %v %v, want %v", p, got, want[i])
			}
		}
	})
}
