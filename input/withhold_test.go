package input_test

import (
	"testing"

	"github.com/ebitenui/ebitenui/input"
	"github.com/ebitenui/ebitenui/uitest"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/matryer/is"
)

// keysRead is what the keys and the gamepads read: a key, a pad button and
// an axis, the text typed, the commands they give.
type keysRead struct {
	key, keyJust, anyKey, button, buttonJust bool
	axis                                     float64
	chars                                    int
	activate, activateJust, back, scroll     bool
	stick                                    float64
}

func readKeys(u *ui) keysRead {
	return keysRead{
		key: u.KeyPressed(ebiten.KeyA), keyJust: u.KeyJustPressed(ebiten.KeyA), anyKey: u.AnyKeyPressed(),
		button:     u.GamepadButtonPressed(ebiten.StandardGamepadButtonRightBottom),
		buttonJust: u.GamepadButtonJustPressed(ebiten.StandardGamepadButtonRightBottom),
		axis:       u.GamepadAxis(ebiten.StandardGamepadAxisRightStickVertical),
		chars:      len(u.Chars()),
		activate:   u.CommandPressed(input.CommandActivate), activateJust: u.CommandJustPressed(input.CommandActivate),
		back:   u.CommandByKey(input.CommandBack),
		scroll: u.CommandByPad(input.CommandScrollUp),
		stick:  u.CommandStick(input.CommandScrollDown),
	}
}

// The text typed is given as a copy: kept, it is as it was once more is
// typed.
func TestState_CharsAreACopy(t *testing.T) {
	is := is.New(t)
	d := &uitest.Devices{}
	u := newUI(d)
	d.Chars = []rune("ab")
	u.update()
	kept := u.Chars()
	u.AfterUpdate()
	d.Chars = []rune("cd")
	u.update()
	is.Equal([]string{string(kept), string(u.Chars())}, []string{"ab", "cd"})
	u.AfterUpdate()
}

// Keys withheld read as untouched for the rest of the update, as without
// the key focus: the keys, the gamepads, the text typed and the commands;
// the mouse still reads. The next update gives them back, a key held on
// reading as held, not as pressed anew.
func TestState_WithholdKeys(t *testing.T) {
	is := is.New(t)
	d := &uitest.Devices{}
	d.Pads = make([]uitest.Pad, 1)
	u := newUI(d)
	u.GamepadCommands = true
	d.Keys[ebiten.KeyA], d.Keys[ebiten.KeyEscape] = true, true
	d.Pads[0].Buttons[ebiten.StandardGamepadButtonRightBottom] = true
	d.Pads[0].Buttons[ebiten.StandardGamepadButtonLeftTop] = true // a scroll up bound to the pad, for CommandByPad
	d.Pads[0].Axes[ebiten.StandardGamepadAxisRightStickVertical] = 0.5
	d.Chars = []rune("a")
	d.Mouse[ebiten.MouseButtonLeft] = true

	b := input.DefaultBindings()
	b[input.CommandScrollUp] = append(b[input.CommandScrollUp], input.Pad(ebiten.StandardGamepadButtonLeftTop))
	u.SetBindings(&b)
	u.update()
	all := keysRead{true, true, true, true, true, 0.5, 1, true, true, true, true, 0.5}
	is.Equal(readKeys(u), all)
	u.WithholdKeys()
	is.Equal(readKeys(u), keysRead{})
	is.True(u.MouseButtonPressed(ebiten.MouseButtonLeft) && u.MouseButtonJustPressed(ebiten.MouseButtonLeft))
	u.AfterUpdate()

	d.Chars = nil
	u.update()
	held := all
	held.keyJust, held.buttonJust, held.activateJust, held.chars = false, false, false, 0
	is.Equal(readKeys(u), held)
	u.AfterUpdate()
}
