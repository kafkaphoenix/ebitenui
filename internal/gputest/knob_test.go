//go:build gpu

package gputest_test

import (
	"image"
	"image/color"
	"testing"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/internal/gputest"
	"github.com/ebitenui/ebitenui/themes"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
)

// A knob in the dark theme draws its range's arc around its face, a gap
// at the bottom, filled up to its value, and its indicator pointing where
// its value is, drawing allocating nothing a frame.
func TestKnob_Draws(t *testing.T) {
	k := widget.NewKnob(widget.KnobOpts.MinMax(0, 100), widget.KnobOpts.InitialCurrent(50))
	root := widget.NewContainer()
	root.AddChild(k)
	ui := &ebitenui.UI{Container: root, PrimaryTheme: themes.GetBasicDarkTheme()}
	k.SetLocation(image.Rect(20, 20, 68, 68)) // 48 across, its middle at 44, 44
	at := func(points ...image.Point) (got []color.RGBA, allocs float64) {
		allocs = -1
		for i := range 12 {
			gputest.Frame(func(screen *ebiten.Image) {
				screen.Clear()
				ui.Update()
				ui.Draw(screen)
				if a := testing.AllocsPerRun(1, func() { k.Render(screen) }); i >= 2 && (allocs < 0 || a < allocs) {
					allocs = a
				}
				got = got[:0]
				for _, p := range points {
					got = append(got, screen.At(p.X, p.Y).(color.RGBA)) //nolint:forcetypeassert // an ebiten.Image's colors are color.RGBA
				}
			})
		}
		return got, allocs
	}
	white, track, face := color.RGBA{255, 255, 255, 255}, color.RGBA{77, 77, 77, 255}, color.RGBA{51, 51, 51, 255}
	left, right, bottom, up := image.Pt(22, 44), image.Pt(66, 44), image.Pt(44, 66), image.Pt(44, 35)
	got, allocs := at(left, right, bottom, up)
	if want := []color.RGBA{white, track, {}, white}; !equalColors(got, want) {
		t.Errorf("at its middle: %v, want %v", got, want)
	}
	if allocs != 0 {
		t.Errorf("%v allocations a draw", allocs)
	}
	k.Current = 100
	if got, _ := at(right); got[0] != white {
		t.Errorf("at its Max, its arc's right: %v, want filled", got[0])
	}
	k.Current = 0
	if got, _ := at(up, left); got[0] != face || got[1] != track {
		t.Errorf("at its Min, up %v and left %v: want its face and its track", got[0], got[1])
	}
}

func equalColors(a, b []color.RGBA) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
