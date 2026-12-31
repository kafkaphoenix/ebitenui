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

// A slider draws its marks across its track and its labels under it.
func TestSlider_DrawsMarks(t *testing.T) {
	red := color.RGBA{255, 0, 0, 255}
	s := widget.NewSlider(widget.SliderOpts.MinMax(0, 100), widget.SliderOpts.InitialCurrent(0), widget.SliderOpts.FixedHandleSize(16),
		widget.SliderOpts.Marks(widget.SliderMark{Value: 50, Label: "Mid"}),
		widget.SliderOpts.TrackImage(&widget.SliderTrackImage{Idle: eimage.NewNineSliceColor(color.Black)}),
		widget.SliderOpts.MarkImage(eimage.NewNineSliceColor(red)),
		widget.SliderOpts.WidgetOpts(widget.Opts.MinSize(216, 20)))
	root := widget.NewContainer()
	root.AddChild(s)
	ui := &ebitenui.UI{Container: root, PrimaryTheme: themes.GetBasicDarkTheme(), Devices: &uitest.Devices{}}
	s.SetLocation(image.Rect(0, 0, 216, 50))
	var mark color.Color
	label := false
	for range 2 {
		gputest.Frame(func(screen *ebiten.Image) {
			ui.Update()
			ui.Draw(screen)
			mark = screen.At(108, 10) // the middle of the track: 8 + 100
			label = false
			for y := 22; y < 50; y++ {
				for x := 90; x < 126; x++ {
					if _, g, _, _ := screen.At(x, y).RGBA(); g > 0x8000 { // the theme's white text: not the black track nor the red mark
						label = true
					}
				}
			}
		})
	}
	if mark != red {
		t.Errorf("the mark: %v, want %v", mark, red)
	}
	if !label {
		t.Error("no label under the mark")
	}
}
