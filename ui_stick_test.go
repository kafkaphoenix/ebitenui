package ebitenui_test

import (
	"image"
	"math"
	"testing"

	"github.com/ebitenui/ebitenui/input"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/matryer/is"
)

// The UI's Stick settings have the left stick point a way past their
// Press, until under their Release: past 0.7 here, until under 0.6, where
// the defaults would point at half.
func TestUI_StickSettingsNavigate(t *testing.T) {
	is := is.New(t)
	s := focusSlider(image.Rect(0, 0, 100, 20))
	s.Max = 1000
	ui, d, _ := navigationUI(t, s)
	ui.SetFocusedWidget(s)
	settings := input.DefaultStick()
	settings.Press, settings.Release = 0.7, 0.6
	ui.Stick = &settings
	stick := func(x float64) int {
		start := s.Current
		d.Pads[0].Axes[ebiten.StandardGamepadAxisLeftStickHorizontal] = x
		ui.Update()
		return (s.Current - start) / 10
	}
	for i, c := range []struct {
		x     float64
		steps int
	}{
		{0.65, 0}, // under Press
		{0.75, 1}, // past it: Right
		{0.62, 0}, // over Release: held
		{0.75, 0}, // so no new press
		{0.55, 0}, // under Release: let go
		{0.75, 1},
	} {
		is.Equal([]any{i, stick(c.x)}, []any{i, c.steps})
	}
}

// The UI's Stick settings have the right stick scroll the focused pane
// nothing within their dead zone, and as fast as their Scroll: twice the
// defaults' 12 pixels an update here.
func TestUI_StickSettingsScroll(t *testing.T) {
	is := is.New(t)
	stick := ebiten.StandardGamepadAxisRightStickVertical
	_, pane, _, drv := paneUI(t, true)
	drv.Stick(stick, 1, 5)
	full := scrolled(pane)
	is.True(math.Abs(full-60) < 1e-9) // 12 an update, the defaults

	ui, fast, _, d := paneUI(t, true)
	settings := input.DefaultStick()
	settings.DeadZone, settings.Scroll = 0.6, 24
	ui.Stick = &settings
	d.Stick(stick, 0.5, 5)
	is.Equal(scrolled(fast), 0.0) // within the dead zone
	d.Stick(stick, 1, 5)
	is.True(math.Abs(scrolled(fast)-2*full) < 1e-9)
}

// A window the right stick resizes grows as fast as the UI's Stick
// settings scroll: 6 pixels an update here, half the defaults.
func TestUI_StickSettingsResizeTheWindow(t *testing.T) {
	is := is.New(t)
	grown := func(stick *input.StickSettings) int {
		k := newKeyWindow(t, widget.WindowOpts.Draggable(), widget.WindowOpts.Resizeable())
		k.ui.Stick = stick
		r := k.rect()
		k.drv.Button(ebiten.StandardGamepadButtonCenterRight)
		k.drv.Stick(ebiten.StandardGamepadAxisRightStickVertical, 1, 10)
		k.drv.Button(ebiten.StandardGamepadButtonRightBottom)
		return k.rect().Dy() - r.Dy()
	}
	full := grown(nil)
	is.True(full > 0)
	slow := input.DefaultStick()
	slow.Scroll = 6
	is.Equal(grown(&slow), full/2)
}
