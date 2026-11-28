package uitest_test

import (
	"image"
	"image/color"
	"testing"

	"github.com/ebitenui/ebitenui"
	eimage "github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/input"
	internalinput "github.com/ebitenui/ebitenui/internal/input"
	"github.com/ebitenui/ebitenui/uitest"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/matryer/is"
	"golang.org/x/image/font/basicfont"
)

// The mouse reads as the test sets it: where the cursor is, and each
// button pressed, just pressed in the update it goes down and just
// released in the update it comes up.
func TestMouse(t *testing.T) {
	is := is.New(t)

	d := uitest.Use(t)
	d.Cursor = image.Pt(5, 6)
	b := ebiten.MouseButtonRight
	for i, s := range []struct{ down, pressed, just, released bool }{
		{false, false, false, false},
		{true, true, true, false},  // goes down
		{true, true, false, false}, // held
		{false, false, false, true},
	} {
		d.Mouse[b] = s.down
		input.Update()
		x, y := input.CursorPosition()
		is.Equal([]any{i, x, y, input.MouseButtonPressed(b), input.MouseButtonJustPressed(b), input.MouseButtonJustReleased(b)},
			[]any{i, 5, 6, s.pressed, s.just, s.released})
		input.AfterUpdate()
	}
}

// The wheel turns, the pixels they scroll and the text typed count in the
// next update only, as Ebitengine reports each update's.
func TestWheelAndTextOnce(t *testing.T) {
	is := is.New(t)

	d := uitest.Use(t)
	d.WheelX, d.WheelY = 1, -2
	d.ScrollX, d.ScrollY = 3, -4.5
	d.Chars = []rune("hé")
	input.Update()
	wx, wy := input.Wheel()
	sx, sy := input.ScrollDelta()
	is.Equal([]any{wx, wy, sx, sy, string(input.Chars())}, []any{1.0, -2.0, 3.0, -4.5, "hé"})
	input.AfterUpdate()

	input.Update()
	wx, wy = input.Wheel()
	sx, sy = input.ScrollDelta()
	is.Equal([]any{wx, wy, sx, sy, len(input.Chars())}, []any{0.0, 0.0, 0.0, 0.0, 0})
	input.AfterUpdate()
}

// When the test ends, the input reads Ebitengine again, and nothing the
// test held stays pressed.
func TestUseEnds(t *testing.T) {
	t.Run("holding", func(t *testing.T) {
		d := uitest.Use(t)
		d.Mouse[ebiten.MouseButtonLeft], d.Keys[ebiten.KeyA] = true, true
		input.Update()
		input.AfterUpdate()
	})
	if input.MouseButtonJustReleased(ebiten.MouseButtonLeft) {
		t.Error("the button the test held reads as just let go") // as to a test that doesn't update the input
	}
	input.Update()
	defer input.AfterUpdate()
	if input.MouseButtonPressed(ebiten.MouseButtonLeft) || input.KeyPressed(ebiten.KeyA) {
		t.Error("the button or key the test held is still pressed")
	}
}

// The window reads as focused unless the test says it isn't, as when it
// is minimized; the next test starts focused again.
func TestWindowFocus(t *testing.T) {
	t.Run("unfocused", func(t *testing.T) {
		d := uitest.Use(t)
		input.Update()
		input.AfterUpdate()
		if !input.WindowFocused() {
			t.Error("unfocused before the test says so")
		}
		d.Unfocused = true
		input.Update()
		input.AfterUpdate()
		if input.WindowFocused() {
			t.Error("focused though the test unfocused it")
		}
	})
	uitest.Use(t)
	if !input.WindowFocused() {
		t.Error("the next test starts unfocused")
	}

	internalinput.InputHandler.Focused = false // as after an update reading the real devices, with no game running
	uitest.Use(t)
	if !input.WindowFocused() {
		t.Error("a test starts unfocused after one that read the real devices")
	}
}

// newUI is a window of a button and a text input, one above the other.
func newUI(t *testing.T) (*uitest.Driver, *widget.Button, *widget.TextInput, *int) {
	t.Helper()
	clicks := new(int)
	look := eimage.NewNineSliceColor(color.White)
	button := widget.NewButton(
		widget.ButtonOpts.WidgetOpts(widget.WidgetOpts.MinSize(80, 30)),
		widget.ButtonOpts.Image(&widget.ButtonImage{Idle: look, Pressed: look}),
		widget.ButtonOpts.ClickedHandler(func(*widget.ButtonClickedEventArgs) { *clicks++ }),
	)
	face := text.Face(text.NewGoXFace(basicfont.Face7x13))
	field := widget.NewTextInput(
		widget.TextInputOpts.WidgetOpts(widget.WidgetOpts.MinSize(80, 30)),
		widget.TextInputOpts.Image(&widget.TextInputImage{Idle: look}),
		widget.TextInputOpts.Face(&face),
		widget.TextInputOpts.Color(&widget.TextInputColor{Idle: color.Black, Caret: color.Black}),
	)
	root := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout(widget.RowLayoutOpts.Direction(widget.DirectionVertical))))
	root.AddChild(button, field)
	ui := &ebitenui.UI{Container: root}
	drv := uitest.New(t, 200, 100, ui.Update, ui.Draw)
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
// it: Backspace takes the last letter back.
func TestDriverTypeAndKey(t *testing.T) {
	is := is.New(t)

	drv, _, field, _ := newUI(t)
	drv.ClickIn(field.GetWidget().Rect)
	drv.Type("abc")
	is.Equal(field.GetText(), "abc")
	drv.Key(ebiten.KeyBackspace)
	is.Equal(field.GetText(), "ab")
	is.True(!drv.Keys[ebiten.KeyBackspace]) // let go
}

// Frames runs the interface's update and draw, as many times as asked.
func TestDriverFrames(t *testing.T) {
	is := is.New(t)

	var updates, draws int
	drv := uitest.New(t, 10, 10, func() { updates++ }, func(screen *ebiten.Image) {
		is.Equal(screen.Bounds().Size(), image.Pt(10, 10))
		draws++
	})
	drv.Frames(3)
	is.Equal([]int{updates, draws}, []int{3, 3})
}

// Each test starts with the input as a new window does, nothing hovered
// and no input layers, whatever the test before it left, and leaves it so.
func TestUseStartsOver(t *testing.T) {
	left := &input.Layer{EventTypes: input.LayerEventTypeAll, FullScreen: true}
	t.Run("a test that leaves state", func(t *testing.T) {
		uitest.Use(t)
		input.UIHovered = true
		input.AddLayer(left)
	})
	if input.UIHovered || left.Valid() {
		t.Errorf("after a test, hovered %v and its layer valid %v, want neither", input.UIHovered, left.Valid())
	}

	input.UIHovered = true
	input.AddLayer(left)
	uitest.Use(t)
	if input.UIHovered || left.Valid() {
		t.Errorf("as a test starts, hovered %v and an earlier layer valid %v, want neither", input.UIHovered, left.Valid())
	}

	t.Run("a test that ends in a gesture", func(t *testing.T) {
		d := uitest.Use(t)
		d.Touches = []image.Point{{10, 10}, {50, 10}}
		input.Update()
		input.AfterUpdate()
	})
	if input.TouchGesture() {
		t.Error("after a test, its two fingers' gesture goes on")
	}
}

// Use starts over the transform an interface is drawn to the screen with,
// so a test's scaled interface leaves the next one's pointer as it is.
func TestUseStartsTheScreenTransformOver(t *testing.T) {
	is := is.New(t)

	t.Run("scaled", func(t *testing.T) {
		uitest.Use(t)
		var g ebiten.GeoM
		g.Scale(2, 2)
		internalinput.InputHandler.SetScreenTransform(g)
	})
	d := uitest.Use(t)
	d.Cursor = image.Pt(10, 10)
	input.Update()
	x, y := input.CursorPosition()
	input.AfterUpdate()
	is.Equal([]int{x, y}, []int{10, 10})
}

// Two fingers' pan is in the interface's pixels too: half the screen's
// on an interface drawn twice its size.
func TestScreenTransformScalesThePan(t *testing.T) {
	is := is.New(t)

	d := uitest.Use(t)
	var g ebiten.GeoM
	g.Scale(2, 2)
	internalinput.InputHandler.SetScreenTransform(g)
	for _, dx := range []int{0, 20} {
		d.Touches = append(d.Touches[:0], image.Pt(100+dx, 100), image.Pt(200+dx, 100))
		input.Update()
		input.AfterUpdate()
	}
	x, _ := input.TouchPan()
	is.Equal(x, 10.0)
}
