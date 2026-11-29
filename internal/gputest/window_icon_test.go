//go:build gpu

package gputest_test

import (
	"image"
	"image/color"
	"testing"

	"github.com/ebitenui/ebitenui/internal/gputest"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
)

// Each window icon draws its shape in its color, clear of its edges: the
// close icon a cross, the minimize icon a line at the bottom, the restore
// icon a square's outline, the grip lines across its bottom right corner.
func TestNewWindowIcon_Shapes(t *testing.T) {
	red := color.RGBA{255, 0, 0, 255}
	for _, c := range []struct {
		name    string
		icon    widget.WindowIcon
		on, off []image.Point
	}{
		{"close", widget.WindowIconClose, []image.Point{{7, 7}, {4, 4}, {9, 4}}, []image.Point{{7, 2}, {0, 0}, {13, 13}}},
		{"minimize", widget.WindowIconMinimize, []image.Point{{7, 10}, {4, 10}}, []image.Point{{7, 7}, {7, 4}, {0, 13}}},
		{"restore", widget.WindowIconRestore, []image.Point{{2, 7}, {11, 7}, {7, 2}, {7, 11}}, []image.Point{{7, 7}, {0, 0}, {13, 13}}},
		{"grip", widget.WindowIconGrip, []image.Point{{6, 7}, {2, 11}, {11, 2}}, []image.Point{{3, 3}, {0, 13}, {13, 0}, {13, 13}}},
	} {
		t.Run(c.name, func(t *testing.T) {
			gputest.Frame(func(*ebiten.Image) {
				img := widget.NewWindowIcon(c.icon, 14, red)
				defer img.Deallocate()
				for _, p := range c.on {
					if r, g, b, a := img.At(p.X, p.Y).RGBA(); a < 0x8000 || r != a || g != 0 || b != 0 {
						t.Errorf("at %v: %v, want %v", p, img.At(p.X, p.Y), red)
					}
				}
				for _, p := range c.off {
					if _, _, _, a := img.At(p.X, p.Y).RGBA(); a != 0 {
						t.Errorf("at %v: drawn, want clear", p)
					}
				}
			})
		})
	}
}
