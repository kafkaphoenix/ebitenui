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
	d := uitest.Use(t)
	u := newUI()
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
