package input_test

import (
	"testing"

	"github.com/ebitenui/ebitenui/input"
	"github.com/ebitenui/ebitenui/uitest"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/matryer/is"
)

// A UI's sticks point past half their travel, until under a third, and
// scroll past a fifth, up to 12 pixels an update, unless given settings of
// its own; so does a State in no UI.
func TestDefaultStick(t *testing.T) {
	is := is.New(t)
	is.Equal(input.DefaultStick(), input.StickSettings{Press: 0.5, Release: 0.33, DeadZone: 0.2, Scroll: 12})
	var none *input.State
	is.Equal(none.Stick(), input.DefaultStick())
	is.Equal(newUI(&uitest.Devices{}).Stick(), input.DefaultStick())
}

// A stick points a way from Press, and keeps pointing it down to Release;
// a Release over Press acts as Press.
func TestStickSettings_Points(t *testing.T) {
	is := is.New(t)
	s := input.StickSettings{Press: 0.7, Release: 0.4}
	over := input.StickSettings{Press: 0.4, Release: 0.7}
	for i, c := range []struct {
		v                 float64
		before            bool
		points, overPoint bool
	}{
		{0.69, false, false, true},
		{0.7, false, true, true},
		{0.5, true, true, true},
		{0.4, true, true, true},
		{0.39, true, false, false},
		{0.5, false, false, true},
		{0.3, false, false, false},
	} {
		is.Equal([]any{i, s.Points(c.v, c.before), over.Points(c.v, c.before)}, []any{i, c.points, c.overPoint})
	}
	none := input.StickSettings{}                            // as a sensitivity turned all the way
	is.True(!none.Points(0, false) && !none.Points(0, true)) // at its middle, nowhere
	is.True(none.Points(0.01, false))
}

// A stick scrolls nothing within its dead zone, then faster, as far as
// Scroll pushed all the way, either way; with a dead zone of 1, nothing.
func TestStickSettings_Speed(t *testing.T) {
	is := is.New(t)
	s := input.StickSettings{DeadZone: 0.25, Scroll: 20}
	for i, c := range []struct{ v, speed float64 }{
		{0, 0}, {0.1, 0}, {0.25, 0}, {-0.25, 0},
		{0.625, 10}, {1, 20}, {-1, -20}, {-0.625, -10},
	} {
		is.Equal([]any{i, s.Speed(c.v)}, []any{i, c.speed})
	}
	stiff := input.StickSettings{DeadZone: 1, Scroll: 20}
	is.Equal(stiff.Speed(1), 0.0)
}

// The settings set have a stick's command held and the gamepad taken as
// the device in hand by them: past 0.8 here, until under 0.6, where the
// defaults would at half; set back to nil, the defaults. Settings of 0
// leave a stick at its middle out: the keyboard and mouse stay in hand.
func TestState_StickSettings(t *testing.T) {
	is := is.New(t)
	d := &uitest.Devices{}
	d.Pads = make([]uitest.Pad, 1)
	u := newUI(d)
	u.GamepadCommands = true
	u.SetStick(&input.StickSettings{})
	u.update()
	is.Equal(u.LastDevice(), input.DeviceKeyboardMouse)
	is.True(!u.CommandPressed(input.CommandUp))
	u.AfterUpdate()
	s := input.DefaultStick()
	s.Press, s.Release = 0.8, 0.6
	u.SetStick(&s)
	up := input.CommandUp // the left stick pushed up, negative
	for i, s := range []struct {
		axis    float64
		pressed bool
		device  input.Device
	}{
		{-0.7, false, input.DeviceKeyboardMouse},
		{-0.85, true, input.DeviceGamepad},
		{-0.65, true, input.DeviceGamepad},
		{-0.55, false, input.DeviceGamepad},
	} {
		d.Pads[0].Axes[ebiten.StandardGamepadAxisLeftStickVertical] = s.axis
		u.update()
		is.Equal([]any{i, u.CommandPressed(up), u.LastDevice()}, []any{i, s.pressed, s.device})
		u.AfterUpdate()
	}
	u.SetStick(nil)
	d.Pads[0].Axes[ebiten.StandardGamepadAxisLeftStickVertical] = -0.55
	u.update()
	is.True(u.CommandPressed(up)) // past half
	is.Equal(u.Stick(), input.DefaultStick())
}
