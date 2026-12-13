package widget_test

import (
	"image"
	"image/color"
	"testing"

	"github.com/ebitenui/ebitenui/widget"

	"github.com/ebitenui/ebitenui/event"
	"github.com/ebitenui/ebitenui/uitest"
	"github.com/matryer/is"
)

func TestColorPicker_HSVRoundTrip(t *testing.T) {
	is := is.New(t)

	for _, c := range []color.NRGBA{
		{255, 0, 0, 255}, {0, 255, 0, 255}, {0, 0, 255, 255}, {128, 128, 128, 255},
		{255, 255, 255, 255}, {0, 0, 0, 255}, {12, 200, 90, 255}, {255, 128, 0, 255},
	} {
		is.Equal(widget.HsvToRGB(widget.RgbToHSV(c)), c) // the color back from its hue, saturation and value
	}
}

// A click on the wheel picks the hue and saturation under the pointer:
// red at the right of the rim, white in the middle; told once, done.
func TestColorPicker_PickOnWheel(t *testing.T) {
	is := is.New(t)

	p, changes, drv := shownColorPicker(t, widget.ColorPickerOpts.InitialColor(color.Black))
	for i, c := range []struct {
		x, y int
		want color.NRGBA
	}{
		{99, 50, color.NRGBA{255, 0, 0, 255}},
		{50, 50, color.NRGBA{255, 255, 255, 255}},
	} {
		drv.Click(fieldAt(p.Wheel().Widget(), c.x, c.y))
		is.True(near(p.Color(), c.want)) // picked
		is.Equal(len(*changes), i+1)     // told once a click
		is.Equal((*changes)[i].Color, p.Color())
		is.True(!(*changes)[i].Dragging) // done
	}
}

// The slider sets the brightness and keeps the hue and saturation.
func TestColorPicker_Brightness(t *testing.T) {
	is := is.New(t)

	p, changes := newColorPicker(t, widget.ColorPickerOpts.InitialColor(color.NRGBA{255, 128, 0, 255}))
	p.Slider().Current = 128
	p.Update(&widget.UpdateObject{}) // the slider tells of it
	event.ExecuteDeferred()

	is.Equal(p.Color(), color.NRGBA{128, 64, 0, 255}) // half as bright, the same hue
	is.Equal(len(*changes), 1)
	is.Equal((*changes)[0].Color, p.Color()) // reported
}

// SetColor changes the color and the slider, reporting the change once.
func TestColorPicker_SetColor(t *testing.T) {
	is := is.New(t)

	p, changes := newColorPicker(t)
	p.SetColor(color.NRGBA{0, 0, 200, 255})
	render(p, t)

	is.Equal(p.Color(), color.NRGBA{0, 0, 200, 255})
	is.Equal(p.Slider().Current, 200)
	is.Equal(len(*changes), 1)
	is.True(!(*changes)[0].Dragging)
}

// Pressing the wheel picks the color under the pointer and shows it; the
// drag tells each color it moves to, while held, held still nothing, and
// the release the color picked, once, done.
func TestColorPicker_Drag(t *testing.T) {
	is := is.New(t)

	p, changes, drv := shownColorPicker(t, widget.ColorPickerOpts.InitialColor(color.Black))
	wheel := p.Wheel().Widget()
	drv.Press(fieldAt(wheel, 50, 50))
	is.True(near(p.Color(), color.NRGBA{255, 255, 255, 255})) // shown
	is.Equal(len(*changes), 0)                                // not told yet

	drv.Cursor = fieldAt(wheel, 99, 50)
	drv.Frames(1)
	is.True(near(p.Color(), color.NRGBA{255, 0, 0, 255})) // followed to the rim
	is.Equal(len(*changes), 1)
	is.True((*changes)[0].Dragging) // still held

	drv.Frames(3)
	is.Equal(len(*changes), 1) // held still: nothing new
	drv.Cursor = fieldAt(wheel, 120, 50)
	drv.Frames(1)
	n := len(*changes)
	drv.Cursor = fieldAt(wheel, 130, 50)
	drv.Frames(1)
	is.Equal(len(*changes), n) // further past the rim, the same color: nothing new

	drv.Release()
	is.Equal(len(*changes), n+1)
	is.True(!(*changes)[n].Dragging) // released
	is.Equal((*changes)[n].Color, p.Color())
}

// Pressing a swatch picks its color, done at once, and the swatch of the
// color picked is the one framed.
func TestColorPicker_Swatches(t *testing.T) {
	is := is.New(t)

	red, green := color.NRGBA{255, 0, 0, 255}, color.NRGBA{0, 255, 0, 255}
	p, changes, drv := shownColorPicker(t, widget.ColorPickerOpts.InitialColor(red), widget.ColorPickerOpts.Swatches(20, red, green))
	swatches := p.Container().ChildrenForTest()[2].(*widget.Container).ChildrenForTest()
	redSwatch, greenSwatch := swatches[0].(*widget.ColorSwatch), swatches[1].(*widget.ColorSwatch)
	is.True(redSwatch.Chosen())

	drv.ClickIn(greenSwatch.Widget().Rect)

	is.Equal(p.Color(), green)
	is.Equal(len(*changes), 1)       // reported once, the slider's move included
	is.True(!(*changes)[0].Dragging) // done at once
	is.True(greenSwatch.Chosen() && !redSwatch.Chosen())
}

// Spacing sets the gaps between the wheel, the slider and the swatches'
// row, and between the swatches.
func TestColorPicker_Spacing(t *testing.T) {
	is := is.New(t)
	p, _, _ := shownColorPicker(t, widget.ColorPickerOpts.Spacing(14),
		widget.ColorPickerOpts.Swatches(20, color.NRGBA{255, 0, 0, 255}, color.NRGBA{0, 255, 0, 255}))
	parts := p.Container().ChildrenForTest()
	wheel, slider, row := parts[0].GetWidget().Rect, parts[1].GetWidget().Rect, parts[2].GetWidget().Rect
	swatches := parts[2].(*widget.Container).ChildrenForTest()
	is.Equal(slider.Min.Y-wheel.Max.Y, 14)
	is.Equal(row.Min.Y-slider.Max.Y, 14)
	is.Equal(swatches[1].GetWidget().Rect.Min.X-swatches[0].GetWidget().Rect.Max.X, 14)
}

// makeColorPicker makes a picker with a wheel 100 pixels wide, collecting
// what it tells in changes.
func makeColorPicker(t *testing.T, opts ...widget.ColorPickerOpt) (*widget.ColorPicker, *[]widget.ColorPickerChangedEventArgs) {
	t.Helper()
	var changes []widget.ColorPickerChangedEventArgs
	ns := newNineSliceEmpty(t)
	p := widget.NewColorPicker(append([]widget.ColorPickerOpt{
		widget.ColorPickerOpts.WheelSize(100),
		widget.ColorPickerOpts.SliderHandle(&widget.ButtonImage{Idle: ns, Pressed: ns}, 10),
		widget.ColorPickerOpts.ChangedHandler(func(args *widget.ColorPickerChangedEventArgs) { changes = append(changes, *args) }),
	}, opts...)...)
	return p, &changes
}

// newColorPicker makes a picker as makeColorPicker does, validated and
// drawn in no UI.
func newColorPicker(t *testing.T, opts ...widget.ColorPickerOpt) (*widget.ColorPicker, *[]widget.ColorPickerChangedEventArgs) {
	t.Helper()
	p, changes := makeColorPicker(t, opts...)
	p.Validate()
	p.SetLocation(image.Rect(0, 0, 100, 130))
	render(p, t)
	return p, changes
}

// shownColorPicker shows a picker made as makeColorPicker does in a UI,
// worked by the stand-in devices.
func shownColorPicker(t *testing.T, opts ...widget.ColorPickerOpt) (*widget.ColorPicker, *[]widget.ColorPickerChangedEventArgs, *uitest.Driver) {
	t.Helper()
	p, changes := makeColorPicker(t, opts...)
	_, drv := column(t, p)
	return p, changes, drv
}

// fieldAt returns the point x, y from the top left of field, a wheel or a
// square, on the screen.
func fieldAt(field *widget.Widget, x, y int) image.Point {
	return field.Rect.Min.Add(image.Pt(x, y))
}

// near reports whether two colors are within a few levels in each channel.
func near(a, b color.NRGBA) bool {
	d := func(x, y uint8) bool { return int(x)-int(y) <= 6 && int(y)-int(x) <= 6 }
	return d(a.R, b.R) && d(a.G, b.G) && d(a.B, b.B) && a.A == b.A
}

// With a radius, swatches draw rounded layers: the frames the picker
// shares, rounded by the radius and 2 pixels less, and each its color,
// rounded by 4 pixels less; without one, none.
func TestColorPicker_SwatchRadius(t *testing.T) {
	is := is.New(t)

	rounded, _ := newColorPicker(t, widget.ColorPickerOpts.Swatches(24, color.White), widget.ColorPickerOpts.SwatchRadius(6))
	w, _ := rounded.SwatchFrames()[0][0].MinSize()
	is.Equal(w, 12) // the outer frame: radius 6
	w, _ = rounded.SwatchFrames()[1][1].MinSize()
	is.Equal(w, 8) // the inner frame: radius 4
	sw := swatchesOf(rounded)
	w, _ = sw[0].Fill().MinSize()
	is.Equal(w, 4) // the color: radius 2

	square, _ := newColorPicker(t, widget.ColorPickerOpts.Swatches(24, color.White))
	is.True(swatchesOf(square)[0].Fill() == nil)
}

// swatchesOf returns a picker's swatches.
func swatchesOf(p *widget.ColorPicker) []*widget.ColorSwatch {
	var out []*widget.ColorSwatch
	for _, ch := range p.Container().Children() {
		if row, ok := ch.(*widget.Container); ok {
			for _, s := range row.Children() {
				if s, ok := s.(*widget.ColorSwatch); ok {
					out = append(out, s)
				}
			}
		}
	}
	return out
}

// The ring that marks the color is white on its radius, edged in black
// that shows 0.75 px past the white on each side, so the pixels either side
// are opaque and mostly black; it is clear at its middle and beyond.
func TestColorPicker_RingPixels(t *testing.T) {
	is := is.New(t)

	pix, size := widget.RingPixels(6)
	is.Equal(size, 17)          // the ring, 1.5 px of black and a pixel of smoothing each side
	at := func(x int) [4]byte { // along the middle row; the center lies at 8.5, the radius at 14.5
		i := 4 * (8*size + x)
		return [4]byte{pix[i], pix[i+1], pix[i+2], pix[i+3]}
	}
	is.Equal(at(14), [4]byte{255, 255, 255, 255}) // white on the radius
	is.Equal(at(15), [4]byte{64, 64, 64, 255})    // edged in black outside it
	is.Equal(at(13), [4]byte{64, 64, 64, 255})    // and inside it
	is.Equal(at(16), [4]byte{})                   // clear beyond
	is.Equal(at(12), [4]byte{})                   // and towards the middle
	is.Equal(at(8), [4]byte{})
}

// With Square, pressing the square picks the saturation, left to right, and
// the brightness, top to bottom, of the hue on the slider: the hue itself at
// the top right, white at the top left, black along the bottom.
func TestColorPicker_SquarePick(t *testing.T) {
	is := is.New(t)

	p, changes, drv := shownColorPicker(t, widget.ColorPickerOpts.Square(), widget.ColorPickerOpts.InitialColor(color.NRGBA{0, 0, 255, 255}))
	is.True(p.Wheel() == nil) // a square in its place
	square := p.Square().Widget()
	for i, c := range []struct {
		x, y int
		want color.NRGBA
	}{
		{99, 0, color.NRGBA{0, 0, 255, 255}},
		{0, 0, color.NRGBA{255, 255, 255, 255}},
		{50, 99, color.NRGBA{0, 0, 0, 255}},
		{50, 50, color.NRGBA{64, 64, 128, 255}},
	} {
		drv.Click(fieldAt(square, c.x, c.y))
		is.True(near(p.Color(), c.want)) // picked
		is.Equal(len(*changes), i+1)     // told once a click
		is.Equal((*changes)[i].Color, p.Color())
		is.True(!(*changes)[i].Dragging) // done
	}

	drv.Drag(fieldAt(square, 50, 50), fieldAt(square, 99, 0), 2) // to the top right
	is.True(near(p.Color(), color.NRGBA{0, 0, 255, 255}))
	is.True(!(*changes)[len(*changes)-1].Dragging) // released
}

// With Square, the slider under the square sets the hue, keeping the
// saturation and the brightness. SetColor and the swatches move it to their
// color's hue, but a gray, which has none, keeps the hue picked, so the
// square stays on it.
func TestColorPicker_SquareHue(t *testing.T) {
	is := is.New(t)

	p, changes, drv := shownColorPicker(t, widget.ColorPickerOpts.Square(), widget.ColorPickerOpts.InitialColor(color.NRGBA{255, 0, 0, 255}))
	is.Equal(p.Slider().Current, 0) // red
	p.Slider().Current = 120
	drv.Frames(1)
	is.Equal(p.Color(), color.NRGBA{0, 255, 0, 255}) // green, as saturated and bright
	is.Equal(len(*changes), 1)

	p.SetColor(color.NRGBA{0, 0, 255, 255})
	is.Equal(p.Slider().Current, 240) // blue's hue
	p.SetColor(color.NRGBA{128, 128, 128, 255})
	is.Equal(p.Slider().Current, 240) // a gray keeps it
	square := p.Square().Widget()
	drv.Click(fieldAt(square, 99, 0))
	is.True(near(p.Color(), color.NRGBA{0, 0, 255, 255})) // the square still blue's
	drv.Drag(fieldAt(square, 99, 0), fieldAt(square, 150, -20), 1)
	is.Equal(p.Color(), color.NRGBA{0, 0, 255, 255}) // past the corner: the corner's

	magenta := color.NRGBA{255, 0, 255, 255}
	p.SetColor(magenta)
	drv.Frames(1)
	is.Equal(p.Slider().Current, 300) // every degree on the slider
	is.Equal(p.Color(), magenta)
}

// The hue slider's track runs through every hue, a degree a pixel, from
// red at the slider's 0.
func TestColorPicker_HueTrack(t *testing.T) {
	is := is.New(t)

	pix := widget.HueTrack()
	is.Equal(len(pix), 4*360)
	at := func(x int) color.NRGBA { return color.NRGBA{pix[4*x], pix[4*x+1], pix[4*x+2], pix[4*x+3]} }
	is.Equal(at(0), color.NRGBA{255, 0, 0, 255})
	is.Equal(at(120), color.NRGBA{0, 255, 0, 255})
	is.Equal(at(240), color.NRGBA{0, 0, 255, 255})
}

// A disabled wheel or square picks nothing when clicked or dragged across.
func TestColorPicker_DisabledFieldIgnoresPresses(t *testing.T) {
	for name, opts := range map[string][]widget.ColorPickerOpt{
		"wheel":  {widget.ColorPickerOpts.InitialColor(color.Black)},
		"square": {widget.ColorPickerOpts.Square(), widget.ColorPickerOpts.InitialColor(color.Black)},
	} {
		t.Run(name, func(t *testing.T) {
			is := is.New(t)
			p, changes, drv := shownColorPicker(t, opts...)
			var field *widget.Widget
			if sq := p.Square(); sq != nil {
				field = sq.Widget()
			} else {
				field = p.Wheel().Widget()
			}
			field.Disabled = true
			drv.Click(fieldAt(field, 99, 0))
			drv.Drag(fieldAt(field, 50, 50), fieldAt(field, 99, 50), 2)
			is.Equal(p.Color(), color.NRGBA{0, 0, 0, 255})
			is.Equal(len(*changes), 0)
		})
	}
}

// A drag on a picker's field hidden or disabled as it goes picks no more
// as the pointer moves; let go, it tells its end once, the color as it
// was.
func TestColorPicker_DragStopsHiddenOrDisabled(t *testing.T) {
	for name, stop := range map[string]func(p *widget.ColorPicker){
		"hidden":   func(p *widget.ColorPicker) { p.GetWidget().SetVisibility(widget.VisibilityHide) },
		"disabled": func(p *widget.ColorPicker) { p.GetWidget().Disabled = true },
	} {
		t.Run(name, func(t *testing.T) {
			is := is.New(t)
			p, changes, drv := shownColorPicker(t, widget.ColorPickerOpts.InitialColor(color.Black))
			wheel := p.Wheel().Widget()
			drv.Press(fieldAt(wheel, 50, 50))
			drv.Cursor = fieldAt(wheel, 99, 50)
			drv.Frames(1)
			is.Equal(len(*changes), 1) // followed
			picked := p.Color()

			stop(p)
			drv.Cursor = fieldAt(wheel, 50, 1)
			drv.Frames(2)
			is.Equal(p.Color(), picked) // no more
			drv.Release()
			drv.Frames(1)
			is.Equal(len(*changes), 2)
			is.True(!(*changes)[1].Dragging) // its end
			is.Equal((*changes)[1].Color, picked)
		})
	}
}
