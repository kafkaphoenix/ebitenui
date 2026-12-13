//go:build gpu

package gputest_test

import (
	"image"
	"image/color"
	"testing"
	"time"

	"github.com/ebitenui/ebitenui/internal/gputest"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
)

// A spinner image fills the spinner and turns with it: at the start as it
// is, its white left half on the left; half a turn on, upside down, on the
// right.
func TestLoading_SpinnerImageTurns(t *testing.T) {
	var icon *ebiten.Image
	gputest.Frame(func(*ebiten.Image) {
		icon = ebiten.NewImage(2, 1)
		icon.Set(0, 0, color.White)
	})
	l := widget.NewLoading(widget.LoadingOpts.Spinner(), widget.LoadingOpts.SpinnerImage(icon),
		widget.LoadingOpts.SpinnerSize(32), widget.LoadingOpts.Period(time.Second))
	l.Validate()
	l.SetLocation(image.Rect(0, 0, 32, 32))
	for _, c := range []struct {
		name        string
		updates     int  // run before it draws
		left, right bool // shown there, white
	}{
		{"at the start", 0, true, false},
		{"half a turn on", ebiten.DefaultTPS / 2, false, true}, // the runner syncs updates to frames: TPS() is no rate
	} {
		t.Run(c.name, func(t *testing.T) {
			for range c.updates {
				l.Update(&widget.UpdateObject{})
			}
			gputest.Frame(func(*ebiten.Image) {
				dst := ebiten.NewImage(32, 32)
				defer dst.Deallocate()
				l.Render(dst)
				shown := func(x int) bool { return dst.At(x, 16).(color.RGBA).A > 200 } // filtered: its edges blend
				if got := shown(6); got != c.left {
					t.Errorf("left shown %v, want %v", got, c.left)
				}
				if got := shown(25); got != c.right {
					t.Errorf("right shown %v, want %v", got, c.right)
				}
			})
		})
	}
}
