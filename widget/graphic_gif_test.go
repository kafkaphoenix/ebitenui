package widget_test

import (
	"image"
	"image/color"
	"image/gif"
	"slices"
	"testing"

	"github.com/ebitenui/ebitenui/widget"
)

// A GIF's frames follow their delays, in hundredths of a second, counted
// in updates: 50 ms is 3 at 60 a second and 100 ms is 6; after the last
// frame the first comes again.
func TestGraphic_GIFFramesInUpdates(t *testing.T) {
	frame := func() *image.Paletted {
		return image.NewPaletted(image.Rect(0, 0, 2, 2), color.Palette{color.Black, color.White})
	}
	g := newGraphic(t, widget.GraphicOpts.GIF(&gif.GIF{
		Image: []*image.Paletted{frame(), frame(), frame()},
		Delay: []int{5, 10, 5},
	}))
	shown := make([]int, 0, 16)
	for range 16 {
		g.Update(&widget.UpdateObject{})
		shown = append(shown, g.GifCurrentImage())
	}
	want := []int{0, 0, 1, 1, 1, 1, 1, 1, 2, 2, 2, 0, 0, 0, 1, 1}
	if !slices.Equal(shown, want) {
		t.Errorf("frames shown update by update %v, want %v", shown, want)
	}
}

// A GIF's frames show as a browser shows them: on its screen, each over
// what the frames before left, its transparent pixels showing it. A frame
// disposed to the background leaves its place clear; one disposed to the
// previous, what was there before it.
func TestGraphic_GIFFramesComposed(t *testing.T) {
	red, green, blue := color.RGBA{255, 0, 0, 255}, color.RGBA{0, 255, 0, 255}, color.RGBA{0, 0, 255, 255}
	none := color.RGBA{}
	palette := color.Palette{none, red, green, blue}
	frame := func(x0, x1 int, colors ...uint8) *image.Paletted {
		p := image.NewPaletted(image.Rect(x0, 0, x1, 1), palette)
		copy(p.Pix, colors)
		return p
	}
	frames := func() []*image.Paletted { // red across; green at 1, see-through at 2; blue at 3
		return []*image.Paletted{frame(0, 4, 1, 1, 1, 1), frame(1, 3, 2, 0), frame(3, 4, 3)}
	}
	for _, c := range []struct {
		name   string
		gif    *gif.GIF
		screen image.Rectangle
		last   []color.RGBA
	}{
		{"kept", &gif.GIF{Image: frames(), Config: image.Config{Width: 4, Height: 2}}, image.Rect(0, 0, 4, 2), []color.RGBA{red, green, red, blue}},
		{"no screen", &gif.GIF{Image: frames()}, image.Rect(0, 0, 4, 1), []color.RGBA{red, green, red, blue}},
		{"background", &gif.GIF{Image: frames(), Disposal: []byte{0, gif.DisposalBackground, 0}}, image.Rect(0, 0, 4, 1), []color.RGBA{red, none, none, blue}},
		{"previous", &gif.GIF{Image: frames(), Disposal: []byte{0, gif.DisposalPrevious, 0}}, image.Rect(0, 0, 4, 1), []color.RGBA{red, red, red, blue}},
	} {
		var shown [][]color.RGBA
		widget.EachGIFFrame(c.gif, func(i int, f *image.RGBA) {
			if f.Rect != c.screen {
				t.Errorf("%s: frame %d on %v, want the screen %v", c.name, i, f.Rect, c.screen)
			}
			row := make([]color.RGBA, 4)
			for x := range row {
				row[x] = f.RGBAAt(x, 0)
			}
			shown = append(shown, row)
		})
		if want := []color.RGBA{red, green, red, red}; !slices.Equal(shown[1], want) {
			t.Errorf("%s: second frame %v, want %v", c.name, shown[1], want)
		}
		if !slices.Equal(shown[2], c.last) {
			t.Errorf("%s: last frame %v, want %v", c.name, shown[2], c.last)
		}
	}
}
