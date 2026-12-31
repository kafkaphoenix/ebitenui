package uitest_test

import (
	"image"
	"image/color"
	"testing"

	"github.com/ebitenui/ebitenui"
	eimage "github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/input"
	"github.com/ebitenui/ebitenui/uitest"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/matryer/is"
	"golang.org/x/image/font/basicfont"
)

// ui is a UI's input over the devices, with the key focus.
type ui struct {
	input.State
	snap    input.Snapshot
	devices *uitest.Devices
}

func newInput(d *uitest.Devices) *ui {
	u := &ui{devices: d}
	u.KeyFocus = true
	return u
}

// update starts a frame of the UI's input, reading the devices.
func (u *ui) update() {
	u.snap.Read(u.devices)
	u.Update(&u.snap)
}

// The mouse reads as the test sets it: where the cursor is, and each
// button pressed, just pressed in the update it goes down and just
// released in the update it comes up.
func TestMouse(t *testing.T) {
	is := is.New(t)

	d := &uitest.Devices{}
	u := newInput(d)
	d.Cursor = image.Pt(5, 6)
	b := ebiten.MouseButtonRight
	for i, s := range []struct{ down, pressed, just, released bool }{
		{false, false, false, false},
		{true, true, true, false},  // goes down
		{true, true, false, false}, // held
		{false, false, false, true},
	} {
		d.Mouse[b] = s.down
		u.update()
		x, y := u.CursorPosition()
		is.Equal([]any{i, x, y, u.MouseButtonPressed(b), u.MouseButtonJustPressed(b), u.MouseButtonJustReleased(b)},
			[]any{i, 5, 6, s.pressed, s.just, s.released})
		u.AfterUpdate()
	}
}

// The devices read nothing of a gamepad or a finger they don't have, nor
// the standard buttons and axes of a gamepad without the standard layout,
// as Ebitengine reads none.
func TestNothingOfWhatIsNotThere(t *testing.T) {
	is := is.New(t)

	d := &uitest.Devices{}
	d.Pads = make([]uitest.Pad, 1)
	d.Pads[0].Buttons[ebiten.StandardGamepadButtonRightBottom] = true
	d.Pads[0].Axes[ebiten.StandardGamepadAxisLeftStickHorizontal] = 1
	d.Touches, d.FirstTouchID = []image.Point{{5, 6}}, 10
	x, y := d.TouchPosition(10)
	is.Equal([]any{d.IsStandardGamepadButtonPressed(0, ebiten.StandardGamepadButtonRightBottom), d.StandardGamepadAxisValue(0, ebiten.StandardGamepadAxisLeftStickHorizontal), x, y},
		[]any{true, 1.0, 5, 6}) // the ones there
	for _, id := range []ebiten.TouchID{9, 11} {
		x, y = d.TouchPosition(id)
		is.Equal([]int{x, y}, []int{0, 0})
	}
	is.True(!d.IsStandardGamepadButtonPressed(1, ebiten.StandardGamepadButtonRightBottom))
	is.Equal(d.StandardGamepadAxisValue(1, ebiten.StandardGamepadAxisLeftStickHorizontal), 0.0)

	d.Pads[0].Nonstandard = true
	is.True(!d.IsStandardGamepadButtonPressed(0, ebiten.StandardGamepadButtonRightBottom))
	is.Equal(d.StandardGamepadAxisValue(0, ebiten.StandardGamepadAxisLeftStickHorizontal), 0.0)
}

// The wheel's turn, the pixels it scrolls and the text typed count for one
// update, in which whatever reads them is told, as Ebitengine tells it.
func TestWheelAndTextOnce(t *testing.T) {
	is := is.New(t)

	d := &uitest.Devices{}
	first, second := newInput(d), newInput(d)
	d.WheelX, d.WheelY = 1, -2
	d.ScrollX, d.ScrollY = 3, -4.5
	d.Chars = []rune("hé")
	for _, want := range [][]any{{1.0, -2.0, 3.0, -4.5, "hé"}, {0.0, 0.0, 0.0, 0.0, ""}} {
		for _, u := range []*ui{first, second} {
			u.update()
			wx, wy := u.Wheel()
			sx, sy := u.ScrollDelta()
			is.Equal([]any{wx, wy, sx, sy, string(u.Chars())}, want)
			u.AfterUpdate()
		}
		d.AfterUpdate()
	}
}

// Of two UIs of a game, the wheel scrolls the one under the pointer and the
// text goes to the one with the key focus, whichever updates first.
func TestDriverOfTwoUIs(t *testing.T) {
	is := is.New(t)
	look := eimage.NewNineSliceColor(color.White)
	var uis [2]*ebitenui.UI
	var turns [2]int
	var fields [2]*widget.TextInput
	for i := range uis {
		fields[i] = widget.NewTextInput(
			widget.TextInputOpts.WidgetOpts(widget.Opts.MinSize(40, 30), widget.Opts.ScrolledHandler(func(*widget.ScrolledEventArgs) { turns[i]++ })),
			widget.TextInputOpts.Image(&widget.TextInputImage{Idle: look}),
			widget.TextInputOpts.Face(text.NewGoXFace(basicfont.Face7x13)),
			widget.TextInputOpts.Color(&widget.TextInputColor{Idle: color.Black, Caret: color.Black}),
		)
		root := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout(widget.RowLayoutOpts.Padding(&widget.Insets{Left: 50 * i}))))
		root.AddChild(fields[i])
		uis[i] = &ebitenui.UI{Container: root}
		fields[i].Focus(true)
	}
	drv := uitest.NewGame(t, 100, 40, func() { uis[0].Update(); uis[1].Update() }, func(screen *ebiten.Image) { uis[0].Draw(screen); uis[1].Draw(screen) })
	uis[0].Devices, uis[1].Devices = drv.Devices, drv.Devices
	drv.Frames(1)
	var got [2][2]any
	for i := range uis {
		turns = [2]int{}
		drv.Cursor = image.Pt(20+50*i, 15)
		drv.Wheel(0, -1)
		uis[i].KeyFocus, uis[1-i].KeyFocus = true, false
		drv.Frames(1)
		drv.Type("a")
		got[i] = [2]any{turns, fields[i].GetText()}
	}
	is.Equal(got, [2][2]any{{[2]int{1, 0}, "a"}, {[2]int{0, 1}, "a"}})
}

// The window reads as focused unless the test says it isn't, as when it
// is minimized.
func TestWindowFocus(t *testing.T) {
	d := &uitest.Devices{}
	u := newInput(d)
	u.update()
	if !u.WindowFocused() {
		t.Error("unfocused before the test says so")
	}
	d.Unfocused = true
	u.update()
	if u.WindowFocused() {
		t.Error("focused though the test unfocused it")
	}
}

// newUI is a window of a button and a text input, one above the other,
// with the key focus.
func newUI(t *testing.T) (*uitest.Driver, *widget.Button, *widget.TextInput, *int) {
	t.Helper()
	clicks := new(int)
	look := eimage.NewNineSliceColor(color.White)
	button := widget.NewButton(
		widget.ButtonOpts.WidgetOpts(widget.Opts.MinSize(80, 30)),
		widget.ButtonOpts.Image(&widget.ButtonImage{Idle: look, Pressed: look}),
		widget.ButtonOpts.ClickedHandler(func(*widget.ButtonClickedEventArgs) { *clicks++ }),
	)
	face := text.Face(text.NewGoXFace(basicfont.Face7x13))
	field := widget.NewTextInput(
		widget.TextInputOpts.WidgetOpts(widget.Opts.MinSize(80, 30)),
		widget.TextInputOpts.Image(&widget.TextInputImage{Idle: look}),
		widget.TextInputOpts.Face(face),
		widget.TextInputOpts.Color(&widget.TextInputColor{Idle: color.Black, Caret: color.Black}),
	)
	root := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout(widget.RowLayoutOpts.Direction(widget.DirectionVertical))))
	root.AddChild(button, field)
	ui := &ebitenui.UI{Container: root, KeyFocus: true}
	drv := uitest.New(t, 200, 100, ui)
	drv.Frames(1)
	return drv, button, field, clicks
}

// A click in a button clicks it, once; a click beside it does not.
func TestDriverClick(t *testing.T) {
	is := is.New(t)

	drv, button, _, clicks := newUI(t)
	r := button.GetWidget().Rect
	drv.Click(image.Pt(r.Max.X+20, r.Min.Y+5))
	is.Equal(*clicks, 0)
	drv.ClickIn(r)
	is.Equal(*clicks, 1)
	is.True(!drv.Mouse[ebiten.MouseButtonLeft]) // let go
}

// A double click is two clicks of the button under it and a double click
// of it.
func TestDriverDoubleClick(t *testing.T) {
	is := is.New(t)

	drv, button, _, clicks := newUI(t)
	doubles := 0
	button.GetWidget().MouseButtonDoubleClickedEvent.AddHandler(func(*widget.MouseButtonDoubleClickedEventArgs) { doubles++ })
	r := button.GetWidget().Rect
	drv.DoubleClick(r.Min.Add(image.Pt(5, 5)))
	is.Equal(*clicks, 2)
	is.Equal(doubles, 1)
}

// The wheel turns for a frame, read in notches and in pixels as Ebitengine
// reports a mouse wheel, 100 a notch; the next frame reads none.
func TestDriverWheel(t *testing.T) {
	is := is.New(t)

	u := newInput(nil)
	var read [][4]float64
	drv := uitest.NewGame(t, 10, 10, func() {
		u.update()
		wx, wy := u.Wheel()
		sx, sy := u.ScrollDelta()
		read = append(read, [4]float64{wx, wy, sx, sy})
		u.AfterUpdate()
	}, func(*ebiten.Image) {})
	u.devices = drv.Devices
	drv.Wheel(1, -0.5)
	drv.Frames(1)
	is.Equal(read, [][4]float64{{1, -0.5, 100, -50}, {}})
}

// Faces are Go Regular at the sizes asked, sharing one source.
func TestFace(t *testing.T) {
	is := is.New(t)

	small, large := uitest.Face(12), uitest.Face(20)
	is.Equal([]float64{small.Size, large.Size}, []float64{12, 20})
	is.True(small.Source == large.Source)
	is.Equal(small.Source.Metadata().Family, "Go")
}

// A tap on a touch screen clicks the button under it.
func TestDriverTap(t *testing.T) {
	is := is.New(t)

	drv, button, _, clicks := newUI(t)
	drv.Touchscreen = true
	r := button.GetWidget().Rect
	drv.Tap(image.Pt(r.Min.X+5, r.Min.Y+5))
	is.Equal(*clicks, 1)
	is.Equal(len(drv.Touches), 0) // lifted
}

// Text typed into a focused input lands in it, and a key pressed acts on
// it: Backspace takes the last letter back; Left with Shift held selects
// the letter before the caret, which Backspace takes.
func TestDriverTypeAndKey(t *testing.T) {
	is := is.New(t)

	drv, _, field, _ := newUI(t)
	drv.ClickIn(field.GetWidget().Rect)
	drv.Type("abc")
	is.Equal(field.GetText(), "abc")
	drv.Key(ebiten.KeyBackspace)
	is.Equal(field.GetText(), "ab")
	is.True(!drv.Keys[ebiten.KeyBackspace]) // let go
	drv.Key(ebiten.KeyArrowLeft, ebiten.KeyShift)
	is.True(!drv.Keys[ebiten.KeyShift]) // let go
	drv.Key(ebiten.KeyBackspace)
	is.Equal(field.GetText(), "a")
}

// A gamepad's button pressed acts as the player's: A clicks the focused
// button, on a gamepad connected for it, and is let go after.
func TestDriverButton(t *testing.T) {
	is := is.New(t)

	clicks := 0
	look := eimage.NewNineSliceColor(color.White)
	button := widget.NewButton(widget.ButtonOpts.WidgetOpts(widget.Opts.MinSize(80, 30)),
		widget.ButtonOpts.Image(&widget.ButtonImage{Idle: look, Pressed: look}),
		widget.ButtonOpts.ClickedHandler(func(*widget.ButtonClickedEventArgs) { clicks++ }))
	root := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout()))
	root.AddChild(button)
	ui := &ebitenui.UI{Container: root, KeyFocus: true, GamepadFocus: true}
	drv := uitest.New(t, 200, 100, ui)
	drv.Frames(1)
	ui.SetFocusedWidget(button)
	drv.Button(ebiten.StandardGamepadButtonRightBottom)
	is.Equal(clicks, 1)
	is.Equal(len(drv.Pads), 1)
	is.True(!drv.Pads[0].Buttons[ebiten.StandardGamepadButtonRightBottom]) // let go
}

// recording returns a driver whose frames record what f reads of its
// devices, one entry a frame.
func recording[T any](t *testing.T, f func(d *uitest.Devices) T) (*uitest.Driver, *[]T) {
	t.Helper()
	var got []T
	var drv *uitest.Driver
	drv = uitest.NewGame(t, 10, 10, func() { got = append(got, f(drv.Devices)) }, func(*ebiten.Image) {})
	return drv, &got
}

// pointer is where the pointer is and whether it is down.
type pointer struct {
	at   image.Point
	down bool
}

// A drag presses at its start for a frame, moves an even part of the way
// each frame and lets go at its end for another; a swipe does the same
// with a finger, lifted at the end; Press and Release are a click's halves.
func TestDriverDragAndSwipe(t *testing.T) {
	is := is.New(t)

	drv, got := recording(t, func(d *uitest.Devices) pointer { return pointer{d.Cursor, d.Mouse[ebiten.MouseButtonLeft]} })
	drv.Drag(image.Pt(0, 0), image.Pt(30, 6), 3)
	is.Equal(*got, []pointer{{image.Pt(0, 0), true}, {image.Pt(10, 2), true}, {image.Pt(20, 4), true}, {image.Pt(30, 6), true}, {image.Pt(30, 6), false}})
	*got = nil
	drv.Press(image.Pt(5, 5))
	drv.Release()
	is.Equal(*got, []pointer{{image.Pt(5, 5), true}, {image.Pt(5, 5), false}})

	drv, fingers := recording(t, func(d *uitest.Devices) []image.Point { return append([]image.Point{}, d.Touches...) })
	drv.Swipe(image.Pt(40, 0), image.Pt(0, 0), 2)
	is.Equal(*fingers, [][]image.Point{{image.Pt(40, 0)}, {image.Pt(20, 0)}, {image.Pt(0, 0)}, {}})
}

// A key held stays down for the frames asked, with the held keys down
// through all of them and the frame it is let go in, then all let go; a
// stick pushed stays pushed for its frames, on a gamepad connected for it,
// then rests for a frame.
func TestDriverHoldKeyAndStick(t *testing.T) {
	is := is.New(t)

	drv, keys := recording(t, func(d *uitest.Devices) [2]bool { return [2]bool{d.Keys[ebiten.KeyA], d.Keys[ebiten.KeyShift]} })
	drv.HoldKey(ebiten.KeyA, 3, ebiten.KeyShift)
	is.Equal(*keys, [][2]bool{{true, true}, {true, true}, {true, true}, {false, true}})
	is.True(!drv.Keys[ebiten.KeyShift])

	a := ebiten.StandardGamepadAxisRightStickVertical
	drv, axis := recording(t, func(d *uitest.Devices) float64 {
		if len(d.Pads) == 0 {
			return -9
		}
		return d.Pads[0].Axes[a]
	})
	drv.Stick(a, 0.5, 2)
	is.Equal(*axis, []float64{0.5, 0.5, 0})
	is.Equal(len(drv.Pads), 1)
}

// Frames runs the interface's update and draw, as many times as asked.
func TestDriverFrames(t *testing.T) {
	is := is.New(t)

	var updates, draws int
	drv := uitest.NewGame(t, 10, 10, func() { updates++ }, func(screen *ebiten.Image) {
		is.Equal(screen.Bounds().Size(), image.Pt(10, 10))
		draws++
	})
	drv.Frames(3)
	is.Equal([]int{updates, draws}, []int{3, 3})
}

// Resize draws the frames after it on a screen of the new size.
func TestDriverResize(t *testing.T) {
	is := is.New(t)
	var sizes []image.Point
	drv := uitest.NewGame(t, 10, 10, func() {}, func(screen *ebiten.Image) { sizes = append(sizes, screen.Bounds().Size()) })
	drv.Frames(1)
	drv.Resize(30, 20)
	drv.Frames(1)
	is.Equal(sizes, []image.Point{image.Pt(10, 10), image.Pt(30, 20)})
}

// Two fingers' pan is in the interface's pixels too: half the screen's
// on an interface drawn twice its size.
func TestScreenTransformScalesThePan(t *testing.T) {
	is := is.New(t)

	d := &uitest.Devices{}
	u := newInput(d)
	var g ebiten.GeoM
	g.Scale(2, 2)
	u.SetScreenTransform(g)
	for _, dx := range []int{0, 20} {
		d.Touches = append(d.Touches[:0], image.Pt(100+dx, 100), image.Pt(200+dx, 100))
		u.update()
		u.AfterUpdate()
	}
	x, _ := u.TouchPan()
	is.Equal(x, 10.0)
}
