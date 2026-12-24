//go:build gpu

package gputest_test

import (
	"image/color"
	"testing"

	eimage "github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/internal/gputest"
	"github.com/hajimehoshi/ebiten/v2"
)

// Drawing 400 bordered nine-slices a frame, at whole pixels as widgets
// place them, as a screen of buttons and panels: the CPU's work and the
// GPU's.
func BenchmarkNineSlices(b *testing.B) {
	n := eimage.NewBorderedNineSliceColor(color.RGBA{40, 52, 80, 255}, color.RGBA{90, 110, 150, 255}, 2)
	frame := func(screen *ebiten.Image) {
		screen.Clear()
		for i := range 400 {
			x, y := float64(10+(i%20)*60), float64(10+(i/20)*30)
			n.Draw(screen, 56, 26, func(o *ebiten.DrawImageOptions) { o.GeoM.Translate(x, y) })
		}
	}
	for range 30 {
		gputest.Frame(frame)
	}
	b.ReportAllocs()
	for b.Loop() {
		gputest.Frame(frame)
	}
}
