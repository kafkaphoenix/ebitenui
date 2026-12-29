package ebitenui_test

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
	"github.com/matryer/is"
)

// buttonOf returns the button of a UI buttonUI made.
func buttonOf(ui *ebitenui.UI) *widget.Button {
	b, _ := ui.Container.Children()[0].(*widget.Button)
	return b
}

// Each UI handles the events of its own widgets: the game's click on a
// button in one is handled by that UI's update, not the other's.
func TestTwoUIs_EachItsEvents(t *testing.T) {
	is := is.New(t)
	a, aClicks := buttonUI(image.Rect(0, 0, 200, 100))
	b, bClicks := buttonUI(image.Rect(0, 0, 200, 100))
	a.Update()
	b.Update()
	buttonOf(b).Click()
	a.Update()
	is.Equal([]int{*aClicks, *bClicks}, []int{0, 0}) // the other UI's
	b.Update()
	is.Equal([]int{*aClicks, *bClicks}, []int{0, 1})
}

// A widget never in a UI keeps what it fires until its tree joins one,
// under its container, as a window or as its container, whose update
// handles it, once: no other UI's update does.
func TestUI_AWidgetNeverInAUIFiresIntoTheUIItJoins(t *testing.T) {
	for name, join := range map[string]func(top widget.Containerer) *ebitenui.UI{
		"under its container": func(top widget.Containerer) *ebitenui.UI {
			ui, _ := buttonUI(image.Rect(0, 0, 10, 10))
			ui.Update()
			ui.Container.AddChild(top)
			return ui
		},
		"as a window": func(top widget.Containerer) *ebitenui.UI {
			ui, _ := buttonUI(image.Rect(0, 0, 10, 10))
			ui.Update()
			ui.AddWindow(widget.NewWindow(top))
			return ui
		},
		"as its container": func(top widget.Containerer) *ebitenui.UI { return &ebitenui.UI{Container: top} },
	} {
		t.Run(name, func(t *testing.T) {
			is := is.New(t)
			other, _ := buttonUI(image.Rect(0, 0, 10, 10))
			away, clicks := buttonUI(image.Rect(0, 0, 10, 10)) // never updated: its container in no UI
			buttonOf(away).Click()
			other.Update()
			is.Equal(*clicks, 0)

			ui := join(away.Container)
			other.Update()
			is.Equal(*clicks, 0) // another UI's
			ui.Update()
			ui.Update()
			is.Equal(*clicks, 1)
		})
	}
}

// A widget taken out of a tree never in a UI fires into a queue of its
// own, which goes with it: the UI it joins handles what it fired since,
// and what it fired before once the tree joins.
func TestUI_AWidgetTakenOutOfATreeInNoUIKeepsWhatItFires(t *testing.T) {
	is := is.New(t)
	ui, _ := buttonUI(image.Rect(0, 0, 10, 10))
	ui.Update()
	away, clicks := buttonUI(image.Rect(0, 0, 10, 10)) // never updated: its container in no UI
	b := buttonOf(away)
	b.Click() // its tree's
	away.Container.RemoveChild(b)
	b.Click() // its own
	ui.Container.AddChild(b)
	ui.Update()
	is.Equal(*clicks, 1)
	ui.Container.AddChild(away.Container)
	ui.Update()
	is.Equal(*clicks, 2)
}

// A widget taken out of its UI fires into it still: the UI's next update
// handles the game's click on it, once, and nothing again once it is back.
func TestUI_AWidgetTakenOutFiresIntoItsUI(t *testing.T) {
	is := is.New(t)
	ui, clicks := buttonUI(image.Rect(0, 0, 10, 10))
	ui.Update()
	b := buttonOf(ui)
	ui.Container.RemoveChild(b)
	b.Click()
	ui.Update()
	is.Equal(*clicks, 1)
	ui.Container.AddChild(b)
	ui.Update()
	is.Equal(*clicks, 1)
}

// twoUIs runs a and b over one 200 by 100 screen a frame at a time, as a
// game with two UIs does: the devices read once for both, each UI updating
// from them, then each drawing.
func twoUIs(t *testing.T, a, b *ebitenui.UI) *uitest.Driver {
	t.Helper()
	var snap input.Snapshot
	var d *uitest.Driver
	d = uitest.NewGame(t, 200, 100,
		func() {
			snap.Read(d.Devices)
			a.UpdateFrom(&snap)
			b.UpdateFrom(&snap)
		},
		func(screen *ebiten.Image) {
			a.Draw(screen)
			b.Draw(screen)
		})
	return d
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
func inputUI(text0 string) (*ebitenui.UI, *widget.TextInput) {
	in := widget.NewTextInput(
		widget.TextInputOpts.Face(uitest.Face(12)),
		widget.TextInputOpts.Color(&widget.TextInputColor{Idle: color.White, Disabled: color.White, Caret: color.White}),
		widget.TextInputOpts.WidgetOpts(widget.Opts.MinSize(100, 20)),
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
	a, aIn := inputUI("")
	b, bIn := inputUI("")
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
	a, _ := inputUI("")
	b, bIn := inputUI("abc")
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
	d := &uitest.Devices{}
	d.Pads = make([]uitest.Pad, 1)
	ui.SetFocusedWidget(first)
	ui.Devices = d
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

// player is one player's devices: Ebitengine's, but for the keys, which a
// test holds.
type player struct {
	input.Ebitengine
	held ebiten.Key
}

func (p *player) IsKeyPressed(k ebiten.Key) bool { return k == p.held }

// Two UIs given devices of their own each read theirs, here of a type
// embedding Ebitengine's for the rest: a player's key moves the focus in
// that player's UI alone.
func TestTwoUIs_EachItsDevices(t *testing.T) {
	is := is.New(t)
	var uis [2]*ebitenui.UI
	var buttons [2][2]*widget.Button
	players := [2]*player{{held: -1}, {held: -1}}
	for i := range uis {
		buttons[i] = [2]*widget.Button{focusButton(image.Rect(0, 0, 40, 20)), focusButton(image.Rect(0, 30, 40, 50))}
		uis[i] = focusUI(buttons[i][0], buttons[i][1])
		uis[i].Devices = players[i]
		uis[i].SetFocusedWidget(buttons[i][0])
		uis[i].Update()
	}
	players[1].held = ebiten.KeyTab
	for _, ui := range uis {
		ui.Update()
	}
	is.True(uis[0].GetFocusedWidget() == buttons[0][0])
	is.True(uis[1].GetFocusedWidget() == buttons[1][1])
}
