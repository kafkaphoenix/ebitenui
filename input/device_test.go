package input_test

import (
	"image"
	"testing"

	"github.com/ebitenui/ebitenui/input"
	"github.com/ebitenui/ebitenui/uitest"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/matryer/is"
)

// The device the player last used is the keyboard and mouse until a
// gamepad's button goes down or its stick is pushed past half, and the
// keyboard and mouse again once a key or a mouse button goes down, the
// wheel turns or the pointer moves; held, nothing changes it.
func TestState_LastDevice(t *testing.T) {
	is := is.New(t)
	d := &uitest.Devices{}
	u := newUI(d)
	d.Pads = make([]uitest.Pad, 1)
	u.update()
	is.Equal(u.LastDevice(), input.DeviceKeyboardMouse) // until a gamepad's used
	for i, step := range []struct {
		do   func()
		want input.Device
	}{
		{func() { d.Pads[0].Buttons[ebiten.StandardGamepadButtonRightBottom] = true }, input.DeviceGamepad},
		{func() { d.Keys[ebiten.KeyF] = true }, input.DeviceKeyboardMouse},
		{func() {}, input.DeviceKeyboardMouse}, // both held: as last
		{func() {
			d.Keys[ebiten.KeyF] = false
			d.Pads[0].Buttons[ebiten.StandardGamepadButtonRightBottom] = false
		}, input.DeviceKeyboardMouse},
		{func() { d.Pads[0].Axes[ebiten.StandardGamepadAxisLeftStickHorizontal] = 0.3 }, input.DeviceKeyboardMouse}, // drift
		{func() { d.Pads[0].Axes[ebiten.StandardGamepadAxisLeftStickHorizontal] = -0.8 }, input.DeviceGamepad},
		{func() { d.Cursor = image.Pt(5, 5) }, input.DeviceKeyboardMouse},
		{func() {}, input.DeviceKeyboardMouse}, // the pointer still, the stick pushed: as last
		{func() { d.Pads[0].Axes[ebiten.StandardGamepadAxisLeftStickHorizontal] = 0 }, input.DeviceKeyboardMouse},
		{func() { d.Pads[0].Buttons[ebiten.StandardGamepadButtonLeftTop] = true }, input.DeviceGamepad},
		{func() { d.Mouse[ebiten.MouseButtonLeft] = true }, input.DeviceKeyboardMouse},
		{func() {
			d.Mouse[ebiten.MouseButtonLeft] = false
			d.Pads[0].Buttons[ebiten.StandardGamepadButtonLeftTop] = false
		}, input.DeviceKeyboardMouse},
		{func() { d.Pads[0].Buttons[ebiten.StandardGamepadButtonLeftTop] = true }, input.DeviceGamepad},
		{func() { d.WheelY = 1 }, input.DeviceKeyboardMouse},
		{func() { d.Keys[ebiten.KeyF] = true }, input.DeviceKeyboardMouse},
		{func() { d.Pads[0].Buttons[ebiten.StandardGamepadButtonRightRight] = true }, input.DeviceGamepad}, // a key held: the gamepad's new press
	} {
		step.do()
		u.update()
		is.Equal([2]any{i, u.LastDevice()}, [2]any{i, step.want})
		u.AfterUpdate()
	}
	var none *input.State
	is.Equal(none.LastDevice(), input.DeviceKeyboardMouse)
}

// A device set by the game stands until an update works the device out
// again from its input: a key or the pointer, a button or a stick.
func TestState_SetLastDevice(t *testing.T) {
	is := is.New(t)
	d := &uitest.Devices{}
	u := newUI(d)
	d.Pads = make([]uitest.Pad, 1)
	u.update()
	u.SetLastDevice(input.DeviceGamepad)
	is.Equal(u.LastDevice(), input.DeviceGamepad)
	u.AfterUpdate()
	u.update()
	is.Equal(u.LastDevice(), input.DeviceGamepad) // nothing used: it stands
	u.AfterUpdate()
	d.Cursor = image.Pt(9, 9)
	u.update()
	is.Equal(u.LastDevice(), input.DeviceKeyboardMouse)
	var none *input.State
	none.SetLastDevice(input.DeviceGamepad) // no state, no panic
}

// The gamepads connected are those with the standard layout, others
// counted out; one connecting or disconnecting is told for the update it
// happens in. The last one gone, the device is the keyboard and mouse.
func TestState_Pads(t *testing.T) {
	is := is.New(t)
	d := &uitest.Devices{}
	u := newUI(d)
	for i, step := range []struct {
		do                      func()
		pads                    int
		connected, disconnected bool
		last                    input.Device
	}{
		{func() {}, 0, false, false, input.DeviceKeyboardMouse},
		{func() { d.Pads = make([]uitest.Pad, 1) }, 1, true, false, input.DeviceKeyboardMouse},
		{func() {}, 1, false, false, input.DeviceKeyboardMouse},
		{func() { d.Pads[0].Buttons[ebiten.StandardGamepadButtonRightBottom] = true }, 1, false, false, input.DeviceGamepad},
		{func() { d.Pads = append(d.Pads, uitest.Pad{Nonstandard: true}) }, 1, false, false, input.DeviceGamepad}, // not counted
		{func() { d.Pads = append(d.Pads, uitest.Pad{}) }, 2, true, false, input.DeviceGamepad},
		{func() { d.Pads = d.Pads[:1] }, 1, false, true, input.DeviceGamepad}, // one left
		{func() { d.Pads = nil }, 0, false, true, input.DeviceKeyboardMouse},  // the last gone
	} {
		step.do()
		u.update()
		is.Equal([5]any{i, u.Pads(), u.PadConnected(), u.PadDisconnected(), u.LastDevice()},
			[5]any{i, step.pads, step.connected, step.disconnected, step.last})
		u.AfterUpdate()
	}
	var none *input.State
	is.True(none.Pads() == 0 && !none.PadConnected() && !none.PadDisconnected())
}

// Sent away, as the UI does as keys or a gamepad navigate, the pointer
// reads off the screen, hovering nothing, until the mouse moves, a button
// of it goes down or the wheel turns; a finger puts it back too. With a
// button held, as in a drag, it stays.
func TestState_PointerAway(t *testing.T) {
	is := is.New(t)
	d := &uitest.Devices{}
	u := newUI(d)
	d.Cursor = image.Pt(40, 30)
	u.update()
	u.AfterUpdate()
	at := func() image.Point {
		x, y := u.CursorPosition()
		return image.Pt(x, y)
	}
	for i, back := range []func(){
		func() { d.Cursor = image.Pt(41, 30) },
		func() { d.Mouse[ebiten.MouseButtonLeft] = true },
		func() { d.WheelY = 1 },
		func() { d.Touches = []image.Point{{41, 30}} },
	} {
		u.PointerAway()
		is.Equal([2]any{i, at()}, [2]any{i, image.Pt(-1, -1)})
		u.update() // the mouse still: still away
		u.AfterUpdate()
		is.Equal([2]any{i, at()}, [2]any{i, image.Pt(-1, -1)})
		back()
		u.update()
		u.AfterUpdate()
		is.True(at() != image.Pt(-1, -1))
		d.Mouse[ebiten.MouseButtonLeft], d.WheelY, d.Touches = false, 0, nil
		u.update()
		u.AfterUpdate()
	}
	is.Equal(u.LastDevice(), input.DeviceKeyboardMouse)
	d.Mouse[ebiten.MouseButtonLeft] = true // dragging: it stays
	u.update()
	u.PointerAway()
	is.True(at() != image.Pt(-1, -1))
}
