//go:build gpu

package gputest_test

import (
	"image"
	"image/color"
	"testing"

	"github.com/ebitenui/ebitenui"
	eimage "github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/internal/gputest"
	"github.com/ebitenui/ebitenui/themes"
	"github.com/ebitenui/ebitenui/uitest"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
)

// A window's grip draws over its contents at its bottom right corner: its
// lines over them, the contents between.
func TestWindow_GripOverContents(t *testing.T) {
	red := color.RGBA{255, 0, 0, 255}
	contents := widget.NewContainer(widget.ContainerOpts.BackgroundImage(eimage.NewNineSliceColor(red)))
	w := widget.NewWindow(contents, widget.WindowOpts.Resizeable(), widget.WindowOpts.ResizeGrip(),
		widget.WindowOpts.Location(image.Rect(50, 50, 250, 170)))
	ui := &ebitenui.UI{Container: widget.NewContainer(), PrimaryTheme: themes.GetBasicDarkTheme(), Devices: &uitest.Devices{}}
	ui.AddWindow(w)
	var line, between color.Color
	for range 2 {
		gputest.Frame(func(screen *ebiten.Image) {
			ui.Update()
			ui.Draw(screen)
			at := image.Pt(250-12, 170-12) // the theme's grip, 12 pixels square
			line, between = screen.At(at.X+5, at.Y+6), screen.At(at.X+2, at.Y+2)
		})
	}
	if line == red {
		t.Errorf("the grip's line: the contents' red")
	}
	if between != red {
		t.Errorf("beside the grip's lines: %v, want the contents' red", between)
	}
}
