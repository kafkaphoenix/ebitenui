package uitest

import (
	"image"
	"testing"

	"github.com/ebitenui/ebitenui"
	"github.com/hajimehoshi/ebiten/v2"
)

// A Driver runs an interface frame by frame on a screen of its own, an
// update and then a draw each, as a game's loop does: the draw lays the
// interface out, so after any frame its widgets' rectangles are where they
// show. Its methods play a user through the Devices, which a test may also
// set by hand between frames, to drag for one.
type Driver struct {
	*Devices
	update func()
	draw   func(screen *ebiten.Image)
	screen *ebiten.Image
}

// New drives ui on a screen width by height, giving it the driver's devices.
func New(t testing.TB, width, height int, ui *ebitenui.UI) *Driver {
	t.Helper()
	d := NewGame(t, width, height, ui.Update, ui.Draw)
	ui.Devices = d.Devices
	return d
}

// NewGame drives a game's own loop, or several UIs, on a screen width by
// height: update and draw run one frame of it. The test gives its UIs the
// driver's devices (ebitenui.UI.Devices).
func NewGame(t testing.TB, width, height int, update func(), draw func(screen *ebiten.Image)) *Driver {
	t.Helper()
	d := &Driver{Devices: &Devices{}, update: update, draw: draw, screen: ebiten.NewImage(width, height)}
	t.Cleanup(func() { d.screen.Deallocate() })
	return d
}

// Resize gives the interface a screen width by height from the next
// frame, as a player resizing the game's window does.
func (d *Driver) Resize(width, height int) {
	d.screen.Deallocate()
	d.screen = ebiten.NewImage(width, height)
}

// Frames runs n frames.
func (d *Driver) Frames(n int) {
	for range n {
		d.update()
		d.AfterUpdate()
		d.draw(d.screen)
	}
}

// Click moves the pointer to at, presses the left button for a frame and
// lets go of it for another.
func (d *Driver) Click(at image.Point) { d.stroke(at, at, 0, d.mouse) }

// ClickIn clicks in the middle of r, such as a widget's rectangle.
func (d *Driver) ClickIn(r image.Rectangle) {
	d.Click(image.Pt((r.Min.X+r.Max.X)/2, (r.Min.Y+r.Max.Y)/2))
}

// DoubleClick clicks at at twice in a row, a double click unless the UI's
// settings make none (widget.DoubleClickSettings).
func (d *Driver) DoubleClick(at image.Point) {
	d.Click(at)
	d.Click(at)
}

// notchPixels is how far Ebitengine reckons a notch of a typical mouse
// wheel scrolls: Chromium's 100 pixels, Windows' default.
const notchPixels = 100

// Wheel turns the mouse wheel dx, dy notches where the pointer is, for a
// frame, reported as Ebitengine reports a mouse wheel: the notches
// (WheelX, WheelY) and 100 pixels a notch (ScrollX, ScrollY). A negative dy
// turns it down. For another platform's pixels, or none, set the fields.
func (d *Driver) Wheel(dx, dy float64) {
	d.WheelX, d.WheelY = dx, dy
	d.ScrollX, d.ScrollY = dx*notchPixels, dy*notchPixels
	d.Frames(1)
}

// Press moves the pointer to at and presses the left button for a frame,
// keeping it down: a click's first half.
func (d *Driver) Press(at image.Point) {
	d.mouse(at, true)
	d.Frames(1)
}

// Release lets go of the left button where the pointer is for a frame: a
// click's second half.
func (d *Driver) Release() {
	d.mouse(d.Cursor, false)
	d.Frames(1)
}

// Drag presses the left button at from for a frame, moves the pointer to
// to over steps frames, an even part of the way each, and lets go there
// for another.
func (d *Driver) Drag(from, to image.Point, steps int) { d.stroke(from, to, steps, d.mouse) }

// Tap puts a finger down at at for a frame and lifts it for another.
func (d *Driver) Tap(at image.Point) { d.stroke(at, at, 0, d.finger) }

// Hold puts a finger down at at for frames frames, still, and keeps it
// down: held past a widget's long press (widget.Opts.LongPressDuration),
// a Swipe from at then drags on from it.
func (d *Driver) Hold(at image.Point, frames int) {
	d.finger(at, true)
	d.Frames(frames)
}

// Swipe drags as Drag does with a finger, lifted at to.
func (d *Driver) Swipe(from, to image.Point, steps int) { d.stroke(from, to, steps, d.finger) }

// stroke puts the pointer down at from for a frame, moves it to to over
// steps frames and lifts it there for another, put setting the device.
func (d *Driver) stroke(from, to image.Point, steps int, put func(at image.Point, down bool)) {
	put(from, true)
	d.Frames(1)
	for i := 1; i <= steps; i++ {
		put(from.Add(to.Sub(from).Mul(i).Div(steps)), true)
		d.Frames(1)
	}
	put(to, false)
	d.Frames(1)
}

// mouse puts the pointer at at, the left button down or not.
func (d *Driver) mouse(at image.Point, down bool) {
	d.Cursor, d.Mouse[ebiten.MouseButtonLeft] = at, down
}

// finger puts the first finger down at at, or lifts every finger.
func (d *Driver) finger(at image.Point, down bool) {
	d.Touches = d.Touches[:0]
	if down {
		d.Touches = append(d.Touches, at)
	}
}

// Key presses k for a frame and lets go of it for another, with the keys
// held down through both, such as modifiers: Key(ebiten.KeyTab,
// ebiten.KeyControl) presses Ctrl+Tab.
func (d *Driver) Key(k ebiten.Key, held ...ebiten.Key) { d.HoldKey(k, 1, held...) }

// HoldKey holds k down for frames frames and lets go of it for another,
// with the keys held down through all of them, as Key does.
func (d *Driver) HoldKey(k ebiten.Key, frames int, held ...ebiten.Key) {
	for _, h := range held {
		d.Keys[h] = true
	}
	d.Keys[k] = true
	d.Frames(frames)
	d.Keys[k] = false
	d.Frames(1)
	for _, h := range held {
		d.Keys[h] = false
	}
}

// Button presses b, and with it the buttons with, on the first gamepad for
// a frame and lets go of them for another, connecting a gamepad if none
// is: Button(ebiten.StandardGamepadButtonLeftBottom,
// ebiten.StandardGamepadButtonLeftRight) presses the D-pad's down and
// right at once.
func (d *Driver) Button(b ebiten.StandardGamepadButton, with ...ebiten.StandardGamepadButton) {
	p := d.pad()
	p.Buttons[b] = true
	for _, w := range with {
		p.Buttons[w] = true
	}
	d.Frames(1)
	p.Buttons[b] = false
	for _, w := range with {
		p.Buttons[w] = false
	}
	d.Frames(1)
}

// Stick pushes axis a of the first gamepad to v for frames frames and lets
// it rest for another, connecting a gamepad if none is.
func (d *Driver) Stick(a ebiten.StandardGamepadAxis, v float64, frames int) {
	p := d.pad()
	p.Axes[a] = v
	d.Frames(frames)
	p.Axes[a] = 0
	d.Frames(1)
}

// pad returns the first gamepad, connecting one if none is.
func (d *Driver) pad() *Pad {
	if len(d.Pads) == 0 {
		d.Pads = make([]Pad, 1)
	}
	return &d.Pads[0]
}

// Type types s in one frame, as a fast typist's update can bring.
func (d *Driver) Type(s string) {
	d.Chars = append(d.Chars, []rune(s)...)
	d.Frames(1)
}
