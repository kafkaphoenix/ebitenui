package widget_test

import (
	"image/color"
	"testing"

	"github.com/ebitenui/ebitenui/event"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/matryer/is"
)

// fieldOf returns a picker's field: its square, or its wheel.
func fieldOf(p *widget.ColorPicker) widget.Focuser {
	if sq := p.Square(); sq != nil {
		return sq
	}
	return p.Wheel()
}

// The keys and gamepads reach a picker's parts in order: its wheel or
// square, its slider, each swatch, each telling the picker's FocusEvent as
// it takes the focus. TabOrder(-1) leaves them all out.
func TestColorPicker_TakesTheFocus(t *testing.T) {
	for name, opts := range map[string][]widget.ColorPickerOpt{
		"wheel":  nil,
		"square": {widget.ColorPickerOpts.Square()},
	} {
		t.Run(name, func(t *testing.T) {
			is := is.New(t)
			p, _ := makeColorPicker(t, append(opts, widget.ColorPickerOpts.Swatches(20, color.Black, color.White))...)
			var told []widget.Focuser
			p.GetWidget().FocusEvent.AddHandler(event.WrapHandler(func(a *widget.FocusEventArgs) {
				if a.Focused {
					told = append(told, a.Widget)
				}
			}))
			v := around(t, p, nil, widget.DirectionVertical)
			sw := swatchesOf(p)
			v.ui.SetFocusedWidget(v.before)
			parts := []widget.Focuser{fieldOf(p), p.Slider(), sw[0], sw[1]}
			for _, want := range append(parts, v.after) {
				v.drv.Key(ebiten.KeyTab)
				is.True(v.ui.GetFocusedWidget() == want)
			}
			is.Equal(told, parts)

			none, _ := makeColorPicker(t, append(opts, widget.ColorPickerOpts.Swatches(20, color.Black), widget.ColorPickerOpts.TabOrder(-1))...)
			v = around(t, none, nil, widget.DirectionVertical)
			v.ui.SetFocusedWidget(v.before)
			v.drv.Key(ebiten.KeyTab)
			is.True(v.ui.GetFocusedWidget() == v.after) // none of its parts
		})
	}
}

// On the wheel holding the focus, and only then, a direction moves the
// marker a step, 3 pixels of a 100 pixel wheel, along its row or column,
// told at once, done; held, it repeats to the rim. While dragged, the
// pointer picks. There a direction out
// of the wheel moves nothing and is left: a gamepad's moves the focus on,
// the keys' moves no focus.
func TestColorPicker_DirectionsMoveTheWheelsMarker(t *testing.T) {
	is := is.New(t)
	p, changes := makeColorPicker(t) // white: the marker in the middle
	v := around(t, p, nil, widget.DirectionVertical)
	v.ui.SetFocusedWidget(v.before)
	v.drv.Key(ebiten.KeyArrowRight)
	is.Equal(len(*changes), 0) // the focus elsewhere

	v.ui.SetFocusedWidget(p.Wheel())
	v.drv.Press(fieldAt(p.Wheel().Widget(), 50, 50))
	v.drv.Key(ebiten.KeyArrowRight)
	v.drv.Release()
	is.True(near(p.Color(), color.NRGBA{255, 255, 255, 255})) // dragged, the color under the pointer
	*changes = (*changes)[:0]

	v.drv.Key(ebiten.KeyArrowRight)
	is.True(near(p.Color(), color.NRGBA{255, 240, 240, 255})) // red at 6% saturation
	is.Equal(len(*changes), 1)
	is.True(!(*changes)[0].Dragging) // done
	v.drv.Key(ebiten.KeyArrowUp)
	v.drv.HoldKey(ebiten.KeyArrowRight, 120) // 3 pixels over the middle, to the rim
	is.True(near(p.Color(), color.NRGBA{255, 15, 0, 255}))
	n := len(*changes)
	v.drv.Key(ebiten.KeyArrowRight) // its row ends there: no sliding round the rim
	is.Equal(len(*changes), n)
	is.True(v.ui.GetFocusedWidget() == p.Wheel())

	// 3 pixels right of the middle, down: 16 steps of 3 pixels, the 17th
	// to the rim, the 18th onto the slider.
	p.SetColor(color.White)
	v.drv.Button(ebiten.StandardGamepadButtonLeftRight)
	n = len(*changes)
	presses := 0
	for v.ui.GetFocusedWidget() == p.Wheel() && presses < 30 {
		v.drv.Button(ebiten.StandardGamepadButtonLeftBottom)
		presses++
	}
	is.Equal(presses, 18)
	is.True(v.ui.GetFocusedWidget() == p.Slider())
	is.Equal(len(*changes), n+17)
	is.True(near(p.Color(), color.NRGBA{142, 0, 255, 255})) // near the bottom of the rim: violet
}

// On the square holding the focus, Left and Right move the marker through
// the saturations and Up and Down through the brightnesses, a step each,
// kept in the square.
func TestColorPicker_DirectionsMoveTheSquaresMarker(t *testing.T) {
	is := is.New(t)
	p, changes := makeColorPicker(t, widget.ColorPickerOpts.Square(), widget.ColorPickerOpts.InitialColor(color.NRGBA{0, 0, 255, 255}))
	v := around(t, p, nil, widget.DirectionVertical)
	v.ui.SetFocusedWidget(p.Square())

	v.drv.Key(ebiten.KeyArrowUp)
	v.drv.Key(ebiten.KeyArrowRight)
	is.Equal(len(*changes), 0) // its top right corner: nowhere to go

	v.drv.Key(ebiten.KeyArrowLeft)
	is.True(near(p.Color(), color.NRGBA{8, 8, 255, 255})) // 97% saturated
	v.drv.Key(ebiten.KeyArrowDown)
	is.True(near(p.Color(), color.NRGBA{7, 7, 247, 255})) // 97% bright
	is.Equal(len(*changes), 2)
	is.True(!(*changes)[1].Dragging)

	v.drv.HoldKey(ebiten.KeyArrowLeft, 240)                   // 33 steps: the first, then one each 5 updates after 24
	is.True(near(p.Color(), color.NRGBA{247, 247, 247, 255})) // its left edge: no saturation
}

// A swatch holding the focus picks its color by the Press command or a
// gamepad's Activate, told once; its color picked again, by a key or a
// click, tells nothing.
func TestColorPicker_SwatchesByKeys(t *testing.T) {
	is := is.New(t)
	red, green := color.NRGBA{255, 0, 0, 255}, color.NRGBA{0, 255, 0, 255}
	p, changes := makeColorPicker(t, widget.ColorPickerOpts.InitialColor(red), widget.ColorPickerOpts.Swatches(20, red, green))
	v := around(t, p, nil, widget.DirectionVertical)
	sw := swatchesOf(p)

	v.ui.SetFocusedWidget(sw[1])
	v.drv.Key(ebiten.KeyEnter)
	is.Equal(p.Color(), green)
	is.Equal(len(*changes), 1)
	v.drv.Key(ebiten.KeySpace)
	v.drv.ClickIn(sw[1].Widget().Rect)
	is.Equal(len(*changes), 1) // green already

	v.ui.SetFocusedWidget(sw[0])
	v.drv.Button(ebiten.StandardGamepadButtonRightBottom)
	is.Equal(p.Color(), red)
	is.Equal(len(*changes), 2)
}
