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

// A picker's part holding the focus is framed white over black, 3 pixels
// wide a pixel off its edge: a ring around the wheel, an edge around the
// square and a swatch; the game's FocusFrame 4 pixels past it in its
// place. Unfocused, nothing is drawn there. The field is focused first, so
// a swatch's frame comes after the field's.
func TestColorPicker_FramesThePartHoldingTheFocus(t *testing.T) {
	uitest.Use(t)
	white, black, none, green := color.RGBA{255, 255, 255, 255}, color.RGBA{0, 0, 0, 255}, color.RGBA{}, color.RGBA{0, 255, 0, 255}
	edged := color.RGBA{64, 64, 64, 255} // white a quarter over black
	frame := eimage.NewBorderedNineSliceColor(color.Transparent, green, 1)
	for _, c := range []struct {
		name string
		opts []widget.ColorPickerOpt
		part int           // which of the picker's focusers
		at   []image.Point // from the part's top left
		want []color.RGBA  // focused there; unfocused, nothing
	}{
		// The wheel's middle at 50, 50: the ring's white 52.5 out, black a
		// pixel either side, smoothed as the marker is (RingPixels), clear
		// beyond.
		{"wheel", nil, 0, []image.Point{{102, 50}, {50, -3}, {103, 50}, {101, 50}, {104, 50}, {100, 50}},
			[]color.RGBA{white, white, edged, edged, none, none}},
		{"square", []widget.ColorPickerOpt{widget.ColorPickerOpts.Square()}, 0,
			[]image.Point{{-3, 50}, {-2, 50}, {-4, 50}, {-1, 50}, {50, 102}}, []color.RGBA{white, black, black, none, white}},
		{"swatch", []widget.ColorPickerOpt{widget.ColorPickerOpts.Swatches(20, color.Black)}, 2,
			[]image.Point{{-3, 10}, {-2, 10}, {10, 22}}, []color.RGBA{white, black, white}},
		// Rounded by 6, its frame by 10 4 pixels out: the frame's corner
		// pixel lies outside it, though the square's was drawn first.
		{"rounded swatch", []widget.ColorPickerOpt{widget.ColorPickerOpts.Square(), widget.ColorPickerOpts.Swatches(24, color.Black),
			widget.ColorPickerOpts.SwatchRadius(6)}, 2,
			[]image.Point{{-3, 12}, {-4, -4}}, []color.RGBA{white, none}},
		{"game's frame", []widget.ColorPickerOpt{widget.ColorPickerOpts.Square(), widget.ColorPickerOpts.FocusFrame(frame)}, 0,
			[]image.Point{{-4, 50}, {-3, 50}}, []color.RGBA{green, none}},
		{"game's frame on the wheel", []widget.ColorPickerOpt{widget.ColorPickerOpts.FocusFrame(frame)}, 0,
			[]image.Point{{-4, 50}, {-3, 50}, {102, 50}}, []color.RGBA{green, none, none}}, // in the ring's place
	} {
		t.Run(c.name, func(t *testing.T) {
			p := widget.NewColorPicker(append([]widget.ColorPickerOpt{widget.ColorPickerOpts.WheelSize(100)}, c.opts...)...)
			root := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout(widget.RowLayoutOpts.Padding(widget.NewInsetsSimple(20)))))
			root.AddChild(p)
			ui := &ebitenui.UI{Container: root, PrimaryTheme: themes.GetBasicDarkTheme()}
			// pixels draws a frame and returns the pixels at c.at.
			pixels := func() []color.RGBA {
				got := make([]color.RGBA, len(c.at))
				gputest.Frame(func(screen *ebiten.Image) {
					screen.Clear()
					ui.Update()
					ui.Draw(screen)
					origin := p.GetFocusers()[c.part].GetWidget().Rect.Min
					for i, at := range c.at {
						got[i] = gputest.RGBA(screen, origin.X+at.X, origin.Y+at.Y)
					}
				})
				return got
			}
			pixels()
			for i, got := range pixels() {
				if !nearRGBA(got, none) {
					t.Errorf("unfocused, at %v: %v, want nothing", c.at[i], got)
				}
			}
			ui.SetFocusedWidget(p.GetFocusers()[0]) // the field's frame drawn first
			pixels()
			ui.SetFocusedWidget(p.GetFocusers()[c.part])
			pixels()
			for i, got := range pixels() {
				if !nearRGBA(got, c.want[i]) {
					t.Errorf("focused, at %v: %v, want %v", c.at[i], got, c.want[i])
				}
			}
		})
	}
}

// nearRGBA reports whether two colors are within 2 levels in each channel,
// as the GPU rounds a blend.
func nearRGBA(a, b color.RGBA) bool {
	d := func(x, y uint8) bool { return int(x)-int(y) <= 2 && int(y)-int(x) <= 2 }
	return d(a.R, b.R) && d(a.G, b.G) && d(a.B, b.B) && d(a.A, b.A)
}
