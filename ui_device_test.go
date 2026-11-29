package ebitenui_test

import (
	"testing"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/input"
	"github.com/ebitenui/ebitenui/uitest"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/matryer/is"
)

// A UI tells its DeviceHandler as the player switches device, once a
// switch, and its GamepadsHandler as a gamepad connects or disconnects,
// with how many are connected; the last gone, the device is the keyboard
// and mouse again.
func TestUI_DeviceHandlers(t *testing.T) {
	is := is.New(t)
	d := uitest.Use(t)
	var devices []input.Device
	type pads struct {
		n         int
		connected bool
	}
	var told []pads
	ui := &ebitenui.UI{Container: widget.NewContainer(), KeyFocus: true,
		DeviceHandler:   func(dv input.Device) { devices = append(devices, dv) },
		GamepadsHandler: func(n int, connected bool) { told = append(told, pads{n, connected}) },
	}
	ui.Update()
	is.Equal(len(devices)+len(told), 0) // nothing yet
	d.Pads = make([]uitest.Pad, 1)
	ui.Update()
	is.Equal(told, []pads{{1, true}})
	d.Pads[0].Buttons[ebiten.StandardGamepadButtonRightBottom] = true
	ui.Update()
	ui.Update()
	is.Equal(devices, []input.Device{input.DeviceGamepad}) // once
	d.Pads = nil
	ui.Update()
	is.Equal(told, []pads{{1, true}, {0, false}})
	is.Equal(devices, []input.Device{input.DeviceGamepad, input.DeviceKeyboardMouse})
}
