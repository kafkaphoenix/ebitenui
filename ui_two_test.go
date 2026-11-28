package ebitenui_test

import (
	"bytes"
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
	"golang.org/x/image/font/gofont/goregular"
)

// twoUIs runs a and b over one 200 by 100 screen a frame at a time, as a
// game with two UIs does: the devices read once for both, each UI updating
// from them, then each drawing.
func twoUIs(t *testing.T, a, b *ebitenui.UI) *uitest.Driver {
	t.Helper()
	var snap input.Snapshot
	return uitest.New(t, 200, 100,
		func() {
			snap.Read()
			a.UpdateFrom(&snap)
			b.UpdateFrom(&snap)
		},
		func(screen *ebiten.Image) {
			a.Draw(screen)
			b.Draw(screen)
		})
}

// buttonUI returns a UI of a button at rect on its screen, counting the
// button's clicks.
func buttonUI(rect image.Rectangle) (*ebitenui.UI, *int) {
	clicks := new(int)
	look := eimage.NewNineSliceColor(color.White)
	b := widget.NewButton(
		widget.ButtonOpts.Image(&widget.ButtonImage{Idle: look, Pressed: look}),
		widget.ButtonOpts.ClickedHandler(func(*widget.ButtonClickedEventArgs) { *clicks++ }),
	)
	b.GetWidget().Rect = rect
	root := widget.NewContainer() // no layout: the button stays where it is placed
	root.AddChild(b)
	return &ebitenui.UI{Container: root}, clicks
}

// Two UIs updated in the same frames are each interactive: one press and
// release over both clicks the button in each, once, and the frames after
// click neither again.
func TestTwoUIs_EachSeesTheClick(t *testing.T) {
	is := is.New(t)
	a, aClicks := buttonUI(image.Rect(0, 0, 200, 100))
	b, bClicks := buttonUI(image.Rect(0, 0, 200, 100))
	drv := twoUIs(t, a, b)
	drv.Frames(1)
	drv.Click(image.Pt(100, 50))
	is.Equal(*aClicks, 1) // the first UI's button
	is.Equal(*bClicks, 1) // and the second's
	drv.Frames(3)
	is.Equal(*aClicks, 1) // no click again
	is.Equal(*bClicks, 1)
}

// Each UI is hovered by its own widgets only: the pointer over the left
// UI's button hovers that UI, not the right one's.
func TestTwoUIs_EachItsHover(t *testing.T) {
	is := is.New(t)
	left, _ := buttonUI(image.Rect(0, 0, 100, 100))
	right, _ := buttonUI(image.Rect(100, 0, 200, 100))
	for _, ui := range []*ebitenui.UI{left, right} {
		ui.Container.Children()[0].GetWidget().TrackHover = true
	}
	drv := twoUIs(t, left, right)
	drv.Cursor = image.Pt(50, 50)
	drv.Frames(2)
	is.True(left.Hovered())   // under the pointer
	is.True(!right.Hovered()) // not
	drv.Cursor = image.Pt(150, 50)
	drv.Frames(2)
	is.True(!left.Hovered())
	is.True(right.Hovered())
}

// inputUI returns a UI of a text input holding text, focused.
func inputUI(t *testing.T, text0 string) (*ebitenui.UI, *widget.TextInput) {
	t.Helper()
	src, err := text.NewGoTextFaceSource(bytes.NewReader(goregular.TTF))
	if err != nil {
		t.Fatal(err)
	}
	var face text.Face = &text.GoTextFace{Source: src, Size: 12}
	in := widget.NewTextInput(
		widget.TextInputOpts.Face(&face),
		widget.TextInputOpts.Color(&widget.TextInputColor{Idle: color.White, Disabled: color.White, Caret: color.White}),
		widget.TextInputOpts.WidgetOpts(widget.WidgetOpts.MinSize(100, 20)),
	)
	in.SetText(text0)
	root := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout()))
	root.AddChild(in)
	ui := &ebitenui.UI{Container: root}
	ui.SetFocusedWidget(in)
	return ui, in
}

// Only the UI with the key focus takes the keys and the text typed: typing
// goes to its input, not to the focused input of the UI beside it, and
// moving the key focus moves where it goes.
func TestTwoUIs_KeyFocus(t *testing.T) {
	is := is.New(t)
	a, aIn := inputUI(t, "")
	b, bIn := inputUI(t, "")
	a.KeyFocus = true
	drv := twoUIs(t, a, b)
	drv.Frames(1)
	drv.Type("ab")
	is.Equal(aIn.GetText(), "ab") // the UI with the keys
	is.Equal(bIn.GetText(), "")   // not the other

	a.KeyFocus, b.KeyFocus = false, true
	drv.Type("c")
	is.Equal(aIn.GetText(), "ab")
	is.Equal(bIn.GetText(), "c")
}

// A key held as the key focus moves to another UI is not a press there:
// the UI given the keys acts on a key only once it goes down while it has
// them.
func TestTwoUIs_NoPhantomPressOnFocus(t *testing.T) {
	is := is.New(t)
	a, _ := inputUI(t, "")
	b, bIn := inputUI(t, "abc")
	a.KeyFocus = true
	drv := twoUIs(t, a, b)
	drv.Frames(1)
	drv.Keys[ebiten.KeyBackspace] = true // held while the first UI has the keys
	drv.Frames(1)
	a.KeyFocus, b.KeyFocus = false, true
	drv.Frames(2)
	is.Equal(bIn.GetText(), "abc") // held from before: nothing taken back
	drv.Keys[ebiten.KeyBackspace] = false
	drv.Frames(1)
	drv.Key(ebiten.KeyBackspace) // pressed while it has the keys
	is.Equal(bIn.GetText(), "ab")
}

// The key focus never holds the pointer back: a UI without it clicks as
// one with it does.
func TestTwoUIs_PointerWithoutKeyFocus(t *testing.T) {
	is := is.New(t)
	a, aClicks := buttonUI(image.Rect(0, 0, 200, 100))
	b, bClicks := buttonUI(image.Rect(0, 0, 200, 100))
	a.KeyFocus = true
	drv := twoUIs(t, a, b)
	drv.Frames(1)
	drv.Tap(image.Pt(100, 50))
	drv.Click(image.Pt(100, 50))
	is.Equal(*aClicks, 2)
	is.Equal(*bClicks, 2) // without the keys, as many
}

// Without the key focus, the gamepads navigate nothing either: neither the
// D-pad nor the left stick moves the focus, and A presses nothing.
func TestTwoUIs_GamepadNeedsTheKeyFocus(t *testing.T) {
	is := is.New(t)
	first := focusButton(image.Rect(10, 10, 60, 30))
	second := focusButton(image.Rect(10, 40, 60, 60))
	ui := focusUI(first, second)
	ui.KeyFocus, ui.GamepadFocus = false, true
	d := uitest.Use(t)
	d.Pads = make([]uitest.Pad, 1)
	ui.SetFocusedWidget(first)
	ui.Update()
	for _, push := range []func(bool){
		func(on bool) { d.Pads[0].Buttons[ebiten.StandardGamepadButtonLeftBottom] = on },
		func(on bool) {
			d.Pads[0].Axes[ebiten.StandardGamepadAxisLeftStickVertical] = 0
			if on {
				d.Pads[0].Axes[ebiten.StandardGamepadAxisLeftStickVertical] = 1
			}
		},
	} {
		push(true)
		for range 30 {
			ui.Update()
		}
		push(false)
		ui.Update()
		is.True(ui.GetFocusedWidget() == first) // not moved
	}
}

// A UI keeps the size of the screen it last drew on.
func TestUI_KeepsItsScreenSize(t *testing.T) {
	is := is.New(t)
	ui := &ebitenui.UI{Container: widget.NewContainer()}
	ui.Update()
	ui.Draw(ebiten.NewImage(320, 240))
	is.Equal(ui.Input().Size(), image.Pt(320, 240))
}

// pointerAt is a cursor updater with the left button held at a point.
type pointerAt struct {
	at   image.Point
	down bool
	last bool
}

func (p *pointerAt) Update()                    {}
func (p *pointerAt) AfterUpdate()               { p.last = p.down }
func (p *pointerAt) Draw(*ebiten.Image)         {}
func (p *pointerAt) AfterDraw(*ebiten.Image)    {}
func (p *pointerAt) CursorPosition() (int, int) { return p.at.X, p.at.Y }
func (p *pointerAt) MouseButtonPressed(b ebiten.MouseButton) bool {
	return b == ebiten.MouseButtonLeft && p.down
}
func (p *pointerAt) MouseButtonJustPressed(b ebiten.MouseButton) bool {
	return b == ebiten.MouseButtonLeft && p.down && !p.last
}
func (p *pointerAt) MouseButtonJustReleased(b ebiten.MouseButton) bool {
	return b == ebiten.MouseButtonLeft && !p.down && p.last
}
func (p *pointerAt) GetCursorImage(string) *ebiten.Image { return nil }
func (p *pointerAt) GetCursorOffset(string) image.Point  { return image.Point{} }

// A UI's cursor updater gives its pointer in place of the devices: its
// press clicks the button under it, the devices holding nothing.
func TestUI_CursorUpdaterGivesThePointer(t *testing.T) {
	is := is.New(t)
	ui, clicks := buttonUI(image.Rect(0, 0, 100, 50))
	p := &pointerAt{at: image.Pt(50, 25)}
	ui.CursorUpdater = p
	drv := uitest.New(t, 200, 100, ui.Update, ui.Draw)
	drv.Frames(1)
	p.down = true
	drv.Frames(1)
	p.down = false
	drv.Frames(1)
	is.Equal(*clicks, 1)
}
