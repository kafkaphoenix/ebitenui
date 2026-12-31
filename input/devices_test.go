package input_test

import (
	"image"
	"testing"

	"github.com/ebitenui/ebitenui/input"
	"github.com/ebitenui/ebitenui/uitest"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/matryer/is"
)

// A key reads as just pressed in the update it goes down only, and as
// pressed while it is held; keys out of range read as up.
func TestKeyJustPressed(t *testing.T) {
	is := is.New(t)

	d := &uitest.Devices{}
	u := newUI(d)
	for i, s := range []struct{ down, pressed, just bool }{
		{false, false, false},
		{true, true, true},  // goes down
		{true, true, false}, // held
		{false, false, false},
		{true, true, true}, // down again
	} {
		d.Keys[ebiten.KeyEnter] = s.down
		u.update()
		is.Equal([]any{i, u.KeyPressed(ebiten.KeyEnter), u.KeyJustPressed(ebiten.KeyEnter), u.AnyKeyPressed()}, []any{i, s.pressed, s.just, s.down})
		u.AfterUpdate()
	}
	for _, k := range []ebiten.Key{-1, ebiten.KeyMax + 1} {
		is.True(!u.KeyPressed(k) && !u.KeyJustPressed(k))
	}
}

// A gamepad button is down while any gamepad holds it, so two gamepads
// pressing it together press it once; a gamepad unplugged lets go of its
// buttons.
func TestGamepadButtons(t *testing.T) {
	is := is.New(t)

	d := &uitest.Devices{}
	u := newUI(d)
	d.Pads = make([]uitest.Pad, 2)
	b := ebiten.StandardGamepadButtonRightBottom
	for i, s := range []struct{ first, second, pressed, just bool }{
		{false, false, false, false},
		{true, true, true, true},   // both at once: one press
		{false, true, true, false}, // still held by the second
		{false, false, false, false},
		{false, true, true, true}, // the second alone
	} {
		d.Pads[0].Buttons[b], d.Pads[1].Buttons[b] = s.first, s.second
		u.update()
		is.Equal([]any{i, u.GamepadButtonPressed(b), u.GamepadButtonJustPressed(b)}, []any{i, s.pressed, s.just})
		u.AfterUpdate()
	}

	d.Pads = d.Pads[:1] // the second, holding b, unplugged
	u.update()
	is.True(!u.GamepadButtonPressed(b))
	for _, b := range []ebiten.StandardGamepadButton{-1, ebiten.StandardGamepadButtonMax + 1} {
		is.True(!u.GamepadButtonPressed(b) && !u.GamepadButtonJustPressed(b))
	}
}

// An axis reads as the gamepad pushing it furthest, either way, so a pad
// at rest or drifting a little doesn't hide another one in use; a gamepad
// unplugged leaves its axes.
func TestGamepadAxes(t *testing.T) {
	is := is.New(t)

	d := &uitest.Devices{}
	u := newUI(d)
	d.Pads = make([]uitest.Pad, 2)
	a := ebiten.StandardGamepadAxisLeftStickHorizontal
	for _, v := range [][2]float64{{0.2, -0.9}, {-0.9, 0.2}} {
		d.Pads[0].Axes[a], d.Pads[1].Axes[a] = v[0], v[1]
		u.update()
		is.Equal(u.GamepadAxis(a), -0.9)
	}
	is.Equal(u.GamepadAxis(ebiten.StandardGamepadAxisLeftStickVertical), 0.0)

	d.Pads = d.Pads[1:] // the first, at -0.9, unplugged
	u.update()
	is.Equal(u.GamepadAxis(a), 0.2)
	for _, a := range []ebiten.StandardGamepadAxis{-1, ebiten.StandardGamepadAxisMax + 1} {
		is.Equal(u.GamepadAxis(a), 0.0)
	}
}

// Taking the keyboard and the gamepads allocates nothing, however many
// updates run (a list growing by a little each update would only show over
// many).
func TestUpdate_DoesNotAllocate(t *testing.T) {
	is := is.New(t)

	d := &uitest.Devices{}
	u := newUI(d)
	d.Pads = make([]uitest.Pad, 2)
	d.Keys[ebiten.KeyA] = true
	is.Equal(testing.AllocsPerRun(1, func() {
		for range 10_000 {
			u.update()
			u.AfterUpdate()
		}
	}), 0.0)
}

// Two fingers pinch and pan: each update reports how much they spread
// apart, as a ratio, and how far their midpoint moved, from the update
// before; with one finger, two that just landed, or other fingers than in
// the update before, nothing.
func TestTouchPinchAndPan(t *testing.T) {
	is := is.New(t)

	d := &uitest.Devices{}
	u := newUI(d)
	for i, s := range []struct {
		first   ebiten.TouchID
		fingers []image.Point
		pinch   float64
		panX    float64
		panY    float64
	}{
		{0, []image.Point{{0, 0}}, 1, 0, 0},
		{0, []image.Point{{0, 0}, {100, 0}}, 1, 0, 0}, // just landed
		{0, []image.Point{{-50, 0}, {150, 0}}, 2, 0, 0},
		{0, []image.Point{{-40, 20}, {160, 20}}, 1, 10, 20},
		{0, []image.Point{{0, 0}, {100, 0}}, 0.5, -10, -20},
		{0, []image.Point{{0, 0}}, 1, 0, 0},           // one lifts
		{0, []image.Point{{0, 0}, {0, 100}}, 1, 0, 0}, // two again, just landed
		{0, []image.Point{{0, -50}, {0, 150}}, 2, 0, 0},
		{5, []image.Point{{0, 0}, {0, 100}}, 1, 0, 0}, // other fingers
	} {
		d.FirstTouchID, d.Touches = s.first, s.fingers
		u.update()
		x, y := u.TouchPan()
		is.Equal([]any{i, u.TouchPinch(), x, y}, []any{i, s.pinch, s.panX, s.panY})
		u.AfterUpdate()
	}
}

// The center of a pinch is the midpoint of the first two fingers, in the
// interface's pixels, while two are down; with one finger or none there is
// no center.
func TestTouchCenter(t *testing.T) {
	is := is.New(t)

	d := &uitest.Devices{}
	u := newUI(d)
	for i, s := range []struct {
		fingers []image.Point
		x, y    float64
		ok      bool
	}{
		{nil, 0, 0, false},
		{[]image.Point{{10, 20}}, 0, 0, false},
		{[]image.Point{{10, 20}, {110, 60}}, 60, 40, true},
		{[]image.Point{{0, 0}, {31, 0}}, 15.5, 0, true},
		{[]image.Point{{31, 0}}, 0, 0, false}, // one lifts
	} {
		d.Touches = s.fingers
		u.update()
		x, y, ok := u.TouchCenter()
		is.Equal([]any{i, x, y, ok}, []any{i, s.x, s.y, s.ok})
		u.AfterUpdate()
	}
}

// ui is a UI's input over the stand-in devices, with the key focus.
type ui struct {
	input.State
	snap    input.Snapshot
	devices *uitest.Devices
}

func newUI(d *uitest.Devices) *ui {
	u := &ui{devices: d}
	u.KeyFocus = true
	return u
}

// update starts a frame of the UI's input, the one reader of the devices.
func (u *ui) update() {
	u.snap.Read(u.devices)
	u.devices.AfterUpdate()
	u.Update(&u.snap)
}

// The input of a widget in no UI, a nil State, reads nothing: no button
// down or let go, the pointer off the screen, no scroll, no text, the
// window focused, no pinch or pan, no screen; what is set on it goes
// nowhere.
func TestState_Nil(t *testing.T) {
	is := is.New(t)
	var st *input.State
	x, y := st.CursorPosition()
	is.True(!st.MouseButtonPressed(ebiten.MouseButtonLeft) && !st.MouseButtonJustReleased(ebiten.MouseButtonLeft) && !st.KeyPressed(ebiten.KeyA))
	is.Equal([]int{x, y}, []int{-1, -1})
	sx, sy := st.ScrollDelta()
	px, py := st.TouchPan()
	is.Equal([]float64{sx, sy, px, py}, []float64{0, 0, 0, 0})
	is.Equal(len(st.Chars()), 0)
	is.True(st.WindowFocused())
	is.Equal(st.TouchPinch(), 1.0)
	is.Equal(st.Size(), image.Point{})
	st.SetCursorShape(input.CursorPointer) // nothing to set: no panic
	st.SetCursorImage(input.CursorPointer, nil, image.Point{})
	st.SetTouchGesture()
	st.WithholdKeys()
	is.Equal(st.CursorShape(), input.CursorDefault)
	is.True(!st.TouchGesture())
}

// A cursor updater's button is the input's, the mouse's ignored: let go
// as the updater lets go, while the mouse holds its own.
func TestState_CursorUpdaterLetsGo(t *testing.T) {
	is := is.New(t)

	d := &uitest.Devices{}
	u := newUI(d)
	p := &uitest.Pointer{At: image.Pt(5, 5), Down: true}
	u.SetCursorUpdater(p)
	d.Mouse[ebiten.MouseButtonLeft] = true
	left := ebiten.MouseButtonLeft
	for i, down := range []bool{true, false, false} {
		p.Down = down
		u.update()
		is.Equal([]any{i, u.MouseButtonJustReleased(left)}, []any{i, i == 1})
		u.AfterUpdate()
	}
}
