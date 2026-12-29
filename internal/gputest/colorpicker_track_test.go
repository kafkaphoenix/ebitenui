//go:build gpu

package gputest_test

import (
	"image"
	"image/color"
	"testing"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/internal/gputest"
	"github.com/ebitenui/ebitenui/themes"
	"github.com/ebitenui/ebitenui/uitest"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
)

// shownPicker returns a UI reading d and showing a color picker made with opts, and a
// function drawing two frames of it that returns its slider's track's
// pixels at its start and in its middle.
func shownPicker(d *uitest.Devices, opts ...widget.ColorPickerOpt) (p *widget.ColorPicker, track func() (start, middle color.RGBA)) {
	p = widget.NewColorPicker(append([]widget.ColorPickerOpt{widget.ColorPickerOpts.WheelSize(100)}, opts...)...)
	root := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout(widget.RowLayoutOpts.Padding(widget.NewInsetsSimple(20)))))
	root.AddChild(p)
	ui := &ebitenui.UI{Container: root, PrimaryTheme: themes.GetBasicDarkTheme(), Devices: d}
	return p, func() (start, middle color.RGBA) {
		for range 2 {
			gputest.Frame(func(screen *ebiten.Image) {
				ui.Update()
				ui.Draw(screen)
				r := p.GetFocusers()[1].GetWidget().Rect
				y := (r.Min.Y + r.Max.Y) / 2
				start, middle = gputest.RGBA(screen, r.Min.X+1, y), gputest.RGBA(screen, (r.Min.X+r.Max.X)/2, y)
			})
		}
		return start, middle
	}
}

// The brightness slider's track shades from black at its start to the
// color at full brightness: in its middle, that color times the same share
// whatever the color, the first or set or picked from the wheel, bright or
// dark.
func TestColorPicker_BrightnessTrackFollowsTheColor(t *testing.T) {
	d := &uitest.Devices{}
	orange, blue := color.NRGBA{255, 128, 0, 255}, color.NRGBA{0, 64, 255, 255}
	p, track := shownPicker(d, widget.ColorPickerOpts.InitialColor(orange))
	_, middle := track()
	share := float64(middle.R) / 255
	if share < 0.3 || share > 0.7 {
		t.Fatalf("orange: %v in the track's middle, want it about half of %v", middle, orange)
	}
	// shaded reports whether got is c times the share.
	shaded := func(got color.RGBA, c color.NRGBA) bool {
		d := func(g, c uint8) bool { w := float64(c) * share; return float64(g) > w-4 && float64(g) < w+4 }
		return d(got.R, c.R) && d(got.G, c.G) && d(got.B, c.B)
	}
	for _, c := range []struct {
		name string
		pick func() color.NRGBA // the color at full brightness
	}{
		{"the first", func() color.NRGBA { return orange }},
		{"blue set", func() color.NRGBA { p.SetColor(blue); return blue }},
		{"dark blue set", func() color.NRGBA { p.SetColor(color.NRGBA{0, 16, 64, 255}); return blue }},
		{"orange set", func() color.NRGBA { p.SetColor(orange); return orange }},
		{"picked from the wheel", func() color.NRGBA { // its right edge's middle, after orange
			wheel := p.GetFocusers()[0].GetWidget().Rect
			d.Cursor = image.Pt(wheel.Max.X-3, (wheel.Min.Y+wheel.Max.Y)/2)
			d.Mouse[ebiten.MouseButtonLeft] = true
			track()
			d.Mouse[ebiten.MouseButtonLeft] = false
			if p.Color() == orange {
				t.Fatal("the wheel picked nothing")
			}
			return p.Color()
		}},
	} {
		full := c.pick()
		start, middle := track()
		if !nearRGBA(start, color.RGBA{0, 0, 0, 255}) || !shaded(middle, full) {
			t.Errorf("%s: %v at the track's start, %v in its middle; want black, and %v times %.2f", c.name, start, middle, full, share)
		}
	}
}

// The hue slider's track of Square shows every hue whatever the color:
// red, the hue 0, at its start, a few degrees of it a pixel.
func TestColorPicker_HueTrackKeepsItsHues(t *testing.T) {
	p, track := shownPicker(&uitest.Devices{}, widget.ColorPickerOpts.Square(), widget.ColorPickerOpts.InitialColor(color.NRGBA{0, 64, 255, 255}))
	for _, name := range []string{"the first", "set"} {
		if name == "set" {
			p.SetColor(color.NRGBA{0, 255, 64, 255})
		}
		if start, _ := track(); start.R < 250 || start.G > 48 || start.B > 4 {
			t.Errorf("%s: %v at the hue track's start, want red", name, start)
		}
	}
}
