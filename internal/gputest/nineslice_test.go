//go:build gpu

package gputest_test

import (
	"image"
	"image/color"
	"testing"

	eimage "github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/internal/gputest"
	"github.com/hajimehoshi/ebiten/v2"
)

// A bordered nine-slice draws its border's color along each side, as wide
// as that side's border, and its body, a color or an image, within; a
// border given less than nothing is none.
func TestNineSlice_BordersEachSide(t *testing.T) {
	edge, body := color.RGBA{255, 0, 0, 255}, color.RGBA{0, 255, 0, 255}
	var bodyImage *ebiten.Image
	gputest.Frame(func(*ebiten.Image) {
		bodyImage = ebiten.NewImage(2, 2)
		bodyImage.Fill(body)
	})
	for _, c := range []struct {
		name                     string
		make                     func() *eimage.NineSlice
		top, right, bottom, left int // the border's widths
	}{
		{"a color, a border on each side", func() *eimage.NineSlice {
			return eimage.NewAdvancedNineSliceColor(body, eimage.NewBorder(1, 2, 3, 4, edge))
		}, 1, 2, 3, 4},
		{"an image, a border on each side", func() *eimage.NineSlice {
			return eimage.NewAdvancedNineSliceImage(bodyImage, eimage.NewBorder(1, 2, 3, 4, edge))
		}, 1, 2, 3, 4},
		{"an image, one border", func() *eimage.NineSlice { return eimage.NewBorderedNineSliceImage(bodyImage, edge, 2) }, 2, 2, 2, 2},
		{"less than nothing", func() *eimage.NineSlice {
			return eimage.NewAdvancedNineSliceColor(body, eimage.NewBorder(-1, 2, 3, 4, edge))
		}, 0, 2, 3, 4},
	} {
		t.Run(c.name, func(t *testing.T) {
			const size = 20
			// Each side's last pixel of border, and its body's first next to it.
			want := map[image.Point]color.RGBA{
				{10, c.top - 1}: edge, {10, c.top}: body,
				{10, size - c.bottom}: edge, {10, size - c.bottom - 1}: body,
				{c.left - 1, 10}: edge, {c.left, 10}: body,
				{size - c.right, 10}: edge, {size - c.right - 1, 10}: body,
			}
			gputest.Frame(func(*ebiten.Image) {
				dst := ebiten.NewImage(size, size)
				defer dst.Deallocate()
				c.make().Draw(dst, size, size, func(*ebiten.DrawImageOptions) {})
				for p, w := range want {
					if !p.In(dst.Bounds()) {
						continue // a side without a border
					}
					if got := dst.At(p.X, p.Y).(color.RGBA); got != w {
						t.Errorf("at %v %v, want %v", p, got, w)
					}
				}
			})
		})
	}
}
