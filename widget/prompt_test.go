package widget_test

import (
	img "image"
	"image/color"
	"math"
	"reflect"
	"testing"
	"time"

	"github.com/ebitenui/ebitenui"
	eimage "github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/input"
	"github.com/ebitenui/ebitenui/uitest"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/matryer/is"
)

const xButton = ebiten.StandardGamepadButtonRightLeft

// promptUI puts a prompt with opts in the dark theme's UI, taking the
// keys, with a gamepad plugged in, and draws a frame.
func promptUI(t *testing.T, opts ...widget.PromptOpt) (*widget.Prompt, *ebitenui.UI, *uitest.Driver) {
	t.Helper()
	p := widget.NewPrompt(append([]widget.PromptOpt{widget.PromptOpts.Text("Pay respects")}, opts...)...)
	ui, drv := column(t, p)
	drv.Pads = make([]uitest.Pad, 1)
	drv.Frames(1)
	return p, ui, drv
}

// A prompt shows its key's name in its cap before its text while the
// player last used the keyboard, its button's while a gamepad, in the
// same room either way, and tells of the change; with one of them only,
// that one.
func TestPrompt_ShowsTheDeviceLastUsed(t *testing.T) {
	is := is.New(t)
	p, ui, drv := promptUI(t, widget.PromptOpts.Key(ebiten.KeyF, ""), widget.PromptOpts.Button(xButton, "X"))
	is.Equal(p.CapText().Label, "F")
	is.Equal(p.ActionText().Label, "Pay respects")
	w, h := p.PreferredSize()
	ui.Changed()
	drv.Pads[0].Buttons[ebiten.StandardGamepadButtonRightBottom] = true
	drv.Frames(1)
	is.Equal(p.CapText().Label, "X")
	is.True(ui.Changed())
	pw, ph := p.PreferredSize()
	is.Equal([2]int{pw, ph}, [2]int{w, h}) // the room it had
	drv.Keys[ebiten.KeyA] = true
	drv.Frames(1)
	is.Equal(p.CapText().Label, "F")

	keyOnly, _, kdrv := promptUI(t, widget.PromptOpts.Key(ebiten.KeySpace, ""))
	kdrv.Pads[0].Buttons[ebiten.StandardGamepadButtonRightBottom] = true
	kdrv.Frames(1)
	is.Equal(keyOnly.CapText().Label, "Space")
	buttonOnly, _, _ := promptUI(t, widget.PromptOpts.Button(xButton, "X"))
	is.Equal(buttonOnly.CapText().Label, "X")
	digit, _, _ := promptUI(t, widget.PromptOpts.Key(ebiten.KeyDigit1, ""))
	is.Equal(digit.CapText().Label, "1")
	named, _, _ := promptUI(t, widget.PromptOpts.Key(ebiten.KeyArrowUp, "↑"))
	is.Equal(named.CapText().Label, "↑")
}

// gameDevice is a game's own device rule, as a game with bindings of its
// own follows the device: the gamepad from its one bound button, X, or a
// stick past its dead zone, 0.2; the keyboard and mouse from its one bound
// key, F, or the pointer moving. Other keys and buttons switch nothing.
type gameDevice struct {
	drv    *uitest.Driver
	device input.Device
	cursor img.Point
}

func (g *gameDevice) follow() input.Device {
	pad := g.drv.Pads[0]
	switch {
	case g.drv.Keys[ebiten.KeyF] || g.drv.Cursor != g.cursor:
		g.device = input.DeviceKeyboardMouse
	case pad.Buttons[xButton] || math.Abs(pad.Axes[ebiten.StandardGamepadAxisLeftStickHorizontal]) > 0.2:
		g.device = input.DeviceGamepad
	}
	g.cursor = g.drv.Cursor
	return g.device
}

// A UI's prompts and its DeviceHandler agree on the device at every step,
// each update: with the game's device given (UI.Device), the game's, where
// the UI's own rule says otherwise: a gamepad button or a key the game
// doesn't bind, a stick past the game's dead zone but under the UI's Press,
// a stick under the game's dead zone past a Press lowered under it; without
// it, the UI's own.
func TestPrompt_AndDeviceHandlerAgree(t *testing.T) {
	k, g := input.DeviceKeyboardMouse, input.DeviceGamepad
	low := input.DefaultStick()
	low.Press, low.Release = 0.05, 0.04
	stick := ebiten.StandardGamepadAxisLeftStickHorizontal
	unbound := ebiten.StandardGamepadButtonLeftTop
	steps := []struct {
		name      string
		do        func(ui *ebitenui.UI, drv *uitest.Driver)
		game, own input.Device
	}{
		{"an unbound button", func(_ *ebitenui.UI, d *uitest.Driver) { d.Pads[0].Buttons[unbound] = true }, k, g},
		{"the pointer", func(_ *ebitenui.UI, d *uitest.Driver) {
			d.Pads[0].Buttons[unbound] = false
			d.Cursor = d.Cursor.Add(img.Pt(5, 0))
		}, k, k},
		{"a stick past the game's dead zone, under the UI's Press", func(_ *ebitenui.UI, d *uitest.Driver) { d.Pads[0].Axes[stick] = 0.3 }, g, k},
		{"the pointer again", func(_ *ebitenui.UI, d *uitest.Driver) {
			d.Pads[0].Axes[stick] = 0
			d.Cursor = d.Cursor.Add(img.Pt(5, 0))
		}, k, k},
		{"a stick under the game's dead zone, past the UI's Press", func(ui *ebitenui.UI, d *uitest.Driver) {
			ui.Stick = &low
			d.Pads[0].Axes[stick] = 0.1
		}, k, g},
		{"the bound button", func(_ *ebitenui.UI, d *uitest.Driver) {
			d.Pads[0].Axes[stick] = 0
			d.Pads[0].Buttons[xButton] = true
		}, g, g},
		{"an unbound key", func(_ *ebitenui.UI, d *uitest.Driver) {
			d.Pads[0].Buttons[xButton] = false
			d.Keys[ebiten.KeyA] = true
		}, g, k},
		{"the bound key", func(_ *ebitenui.UI, d *uitest.Driver) {
			d.Keys[ebiten.KeyA] = false
			d.Keys[ebiten.KeyF] = true
		}, k, k},
	}
	for _, fromGame := range []bool{true, false} {
		p, ui, drv := promptUI(t, widget.PromptOpts.Key(ebiten.KeyF, ""), widget.PromptOpts.Button(xButton, "X"))
		told := input.DeviceKeyboardMouse
		switches := 0
		ui.DeviceHandler = func(d input.Device) { told, switches = d, switches+1 }
		if fromGame {
			game := &gameDevice{drv: drv, cursor: drv.Cursor}
			ui.Device = game.follow
		}
		want, wantSwitches := k, 0
		for _, step := range steps {
			step.do(ui, drv)
			drv.Frames(1)
			next := step.own
			if fromGame {
				next = step.game
			}
			if next != want {
				wantSwitches++
			}
			want = next
			got := []any{ui.Input().LastDevice(), told, p.CapText().Label, switches}
			if wantAll := []any{want, want, [2]string{"F", "X"}[want], wantSwitches}; !reflect.DeepEqual(got, wantAll) {
				t.Errorf("from the game %v, %s: the device, told, the prompt's cap and the switches told are %v, want %v",
					fromGame, step.name, got, wantAll)
			}
		}
	}
}

// A hidden prompt does nothing as the device changes, telling nothing;
// shown again, it follows at once. Disabled, it follows but takes nothing.
func TestPrompt_HiddenFollowsOnceShown(t *testing.T) {
	is := is.New(t)
	told := 0
	p, ui, drv := promptUI(t, widget.PromptOpts.Key(ebiten.KeyF, ""), widget.PromptOpts.Button(xButton, "X"),
		widget.PromptOpts.ActivatedHandler(func(*widget.PromptActivatedEventArgs) { told++ }))
	p.GetWidget().SetVisibility(widget.VisibilityHide)
	drv.Frames(1)
	ui.Changed()
	drv.Pads[0].Buttons[ebiten.StandardGamepadButtonRightBottom] = true
	drv.Frames(2)
	is.Equal(p.CapText().Label, "F")
	is.True(!ui.Changed())
	p.GetWidget().SetVisibility(widget.VisibilityShow)
	drv.Frames(1)
	is.Equal(p.CapText().Label, "X")

	p.GetWidget().Disabled = true
	drv.Keys[ebiten.KeyA] = true
	drv.Frames(1)
	is.Equal(p.CapText().Label, "F") // follows
	drv.Keys[ebiten.KeyF] = true
	drv.Frames(2)
	is.Equal(told, 0) // takes nothing
}

// A prompt hidden while held lets go, its ring empty, telling nothing.
func TestPrompt_HiddenWhileHeld(t *testing.T) {
	is := is.New(t)
	p, ui, drv := promptUI(t, widget.PromptOpts.Key(ebiten.KeyF, ""), widget.PromptOpts.Hold(time.Second))
	drv.Keys[ebiten.KeyF] = true
	drv.Frames(3)
	ui.Changed()
	p.GetWidget().SetVisibility(widget.VisibilityHide)
	drv.Frames(2)
	is.Equal(p.HoldProgress(), 0.0)
	is.True(!ui.Changed())
}

// A prompt's cap comes first, its name centered in it, then its text
// after the spacing, both level with the prompt's middle; a key's cap is
// at least as wide as it is tall, wider for a longer name.
func TestPrompt_Layout(t *testing.T) {
	is := is.New(t)
	p, ui, _ := promptUI(t, widget.PromptOpts.Key(ebiten.KeyF, ""), widget.PromptOpts.WidgetOpts(widget.Opts.MinSize(0, 80)))
	r, capRect, text := p.GetWidget().Rect, p.CapRect(), p.ActionText().GetWidget().Rect
	is.True(capRect.Min.X >= r.Min.X && capRect.Max.X <= text.Min.X)
	is.True(text.Min.X-capRect.Max.X >= *ui.PrimaryTheme.PromptTheme.Spacing)
	is.Equal(p.CapText().GetWidget().Rect, capRect)
	mid := (r.Min.Y + r.Max.Y) / 2
	is.True(abs(center(capRect).Y-mid) <= 1)
	is.True(abs(center(text).Y-mid) <= 1)
	is.True(capRect.Dx() >= capRect.Dy())
	space, _, _ := promptUI(t, widget.PromptOpts.Key(ebiten.KeySpace, ""))
	is.True(space.CapRect().Dx() > capRect.Dx())
}

// A prompt with a key and a button of names of different widths shows
// each one's cap, centered in the room the wider takes, before its text.
func TestPrompt_CapsOfTwoWidths(t *testing.T) {
	is := is.New(t)
	p, _, drv := promptUI(t, widget.PromptOpts.Key(ebiten.KeySpace, ""), widget.PromptOpts.Button(xButton, "X"))
	key := p.CapRect()
	drv.Pads[0].Buttons[xButton] = true
	drv.Frames(1)
	button := p.CapRect()
	is.True(button.Dx() < key.Dx())
	is.True(abs(center(button).X-center(key).X) <= 1) // centered in the same room
	is.True(key.Max.X <= p.ActionText().GetWidget().Rect.Min.X)
}

// A prompt with a background draws its cap and text within its padding,
// the background behind them; its preferred size takes the padding in.
func TestPrompt_Background(t *testing.T) {
	is := is.New(t)
	bare, _, _ := promptUI(t, widget.PromptOpts.Key(ebiten.KeyF, ""))
	pad := &widget.Insets{Left: 10, Right: 12, Top: 4, Bottom: 6}
	p, _, _ := promptUI(t, widget.PromptOpts.Key(ebiten.KeyF, ""),
		widget.PromptOpts.Params(&widget.PromptParams{Background: eimage.NewNineSliceColor(color.Black), Padding: pad}))
	bw, bh := bare.PreferredSize()
	w, h := p.PreferredSize()
	is.Equal([2]int{w, h}, [2]int{bw + 22, bh + 10})
	r := p.GetWidget().Rect
	is.Equal(p.CapRect().Min.X-r.Min.X, bare.CapRect().Min.X-bare.GetWidget().Rect.Min.X+10)
	is.True(p.ActionText().GetWidget().Rect.Max.X <= r.Max.X-12)
}

// A prompt with a hold leaves room around its cap for the ring.
func TestPrompt_RingRoom(t *testing.T) {
	is := is.New(t)
	p, ui, _ := promptUI(t, widget.PromptOpts.Key(ebiten.KeyF, ""), widget.PromptOpts.Hold(time.Second))
	room := *ui.PrimaryTheme.PromptTheme.RingWidth + 2
	is.True(p.CapRect().Min.X-p.GetWidget().Rect.Min.X >= room)
	is.True(p.ActionText().GetWidget().Rect.Min.X-p.CapRect().Max.X >= room+*ui.PrimaryTheme.PromptTheme.Spacing)
}

func abs(v int) int { return max(v, -v) }

// A prompt without a hold tells of its key or button as it goes down,
// once until let go or another goes down; one held as the prompt shows
// tells nothing.
func TestPrompt_ActivatesOnPress(t *testing.T) {
	is := is.New(t)
	var told []input.Device
	p, _, drv := promptUI(t, widget.PromptOpts.Key(ebiten.KeyF, ""), widget.PromptOpts.Button(xButton, "X"),
		widget.PromptOpts.ActivatedHandler(func(a *widget.PromptActivatedEventArgs) { told = append(told, a.Device) }))
	drv.Keys[ebiten.KeyF] = true
	drv.Frames(3)
	is.Equal(told, []input.Device{input.DeviceKeyboardMouse})
	drv.Keys[ebiten.KeyF] = false
	drv.Pads[0].Buttons[xButton] = true
	drv.Frames(2)
	is.Equal(told, []input.Device{input.DeviceKeyboardMouse, input.DeviceGamepad})
	drv.Pads[0].Buttons[xButton] = false
	drv.Frames(1)

	p.GetWidget().SetVisibility(widget.VisibilityHide)
	drv.Keys[ebiten.KeyF] = true
	drv.Frames(2)
	p.GetWidget().SetVisibility(widget.VisibilityShow)
	drv.Frames(2) // held from before it showed
	is.Equal(len(told), 2)
}

// A prompt with a hold tells of its key or button held for it, once, its
// ring filling as it is held, each update told to UI.Changed; let go
// early, the ring empties and nothing is told.
func TestPrompt_Hold(t *testing.T) {
	is := is.New(t)
	told := 0
	p, ui, drv := promptUI(t, widget.PromptOpts.Key(ebiten.KeyF, ""), widget.PromptOpts.Hold(100*time.Millisecond), // 6 updates
		widget.PromptOpts.ActivatedHandler(func(*widget.PromptActivatedEventArgs) { told++ }))
	ui.Changed()
	drv.Frames(3)
	is.True(!ui.Changed()) // idle

	drv.Keys[ebiten.KeyF] = true
	drv.Frames(3)
	is.Equal(p.HoldProgress(), 0.5)
	is.True(ui.Changed())
	drv.Keys[ebiten.KeyF] = false
	drv.Frames(1)
	is.Equal(p.HoldProgress(), 0.0)
	is.Equal(told, 0)

	drv.Keys[ebiten.KeyF] = true
	drv.Frames(5)
	is.Equal(told, 0)
	drv.Frames(1)
	is.Equal(told, 1)
	is.Equal(p.HoldProgress(), 1.0)
	drv.Frames(10)
	is.Equal(told, 1) // once
	is.Equal(p.HoldProgress(), 1.0)
	drv.Keys[ebiten.KeyF] = false
	drv.Frames(1)
	is.Equal(p.HoldProgress(), 0.0)
}

// A prompt without a hold tells of a click or a tap on it as of its key;
// a right click, a press let go off it, or a click on it disabled or
// hidden, tells nothing.
func TestPrompt_ActivatesOnAClickOrATap(t *testing.T) {
	is := is.New(t)
	var told []input.Device
	p, _, drv := promptUI(t, widget.PromptOpts.Key(ebiten.KeyF, ""), widget.PromptOpts.Button(xButton, "X"),
		widget.PromptOpts.ActivatedHandler(func(a *widget.PromptActivatedEventArgs) { told = append(told, a.Device) }))
	r := p.GetWidget().Rect
	drv.ClickIn(r)
	is.Equal(told, []input.Device{input.DeviceKeyboardMouse})
	drv.Tap(center(r))
	drv.Frames(1)
	is.Equal(len(told), 2)
	for _, down := range []bool{true, false} {
		drv.Cursor, drv.Mouse[ebiten.MouseButtonRight] = center(r), down
		drv.Frames(1)
	}
	is.Equal(len(told), 2) // the right button

	drv.Press(center(r))
	drv.Cursor = r.Max.Add(img.Pt(40, 40))
	drv.Release() // off it
	is.Equal(len(told), 2)

	p.GetWidget().Disabled = true
	drv.ClickIn(r)
	p.GetWidget().Disabled = false
	p.GetWidget().SetVisibility(widget.VisibilityHide)
	drv.ClickIn(r)
	is.Equal(len(told), 2)
}

// A prompt with a hold fills its ring as the pointer, or a finger, holds
// it, and tells once held for the hold, as of its key; let go early, or
// moved off it, the ring empties and the press tells nothing more until
// pressed again; let go after, it tells nothing more.
func TestPrompt_HeldByThePointer(t *testing.T) {
	is := is.New(t)
	var told []input.Device
	p, _, drv := promptUI(t, widget.PromptOpts.Key(ebiten.KeyF, ""), widget.PromptOpts.Hold(100*time.Millisecond), // 6 updates
		widget.PromptOpts.ActivatedHandler(func(a *widget.PromptActivatedEventArgs) { told = append(told, a.Device) }))
	at := center(p.GetWidget().Rect)
	off := p.GetWidget().Rect.Max.Add(img.Pt(40, 40))

	drv.Press(at)
	drv.Frames(2)
	is.Equal(p.HoldProgress(), 0.5)
	drv.Release()
	is.Equal(p.HoldProgress(), 0.0)
	is.Equal(len(told), 0)

	drv.Press(at)
	drv.Frames(4)
	is.Equal(len(told), 0)
	drv.Frames(1)
	is.Equal(told, []input.Device{input.DeviceKeyboardMouse})
	drv.Frames(5)
	drv.Release()
	is.Equal(len(told), 1) // once, and no click after

	drv.Press(at)
	drv.Frames(2)
	drv.Cursor = off
	drv.Frames(1)
	is.Equal(p.HoldProgress(), 0.0)
	drv.Cursor = at // back on it, still held
	drv.Frames(8)
	is.Equal(len(told), 1)
	drv.Release()

	drv.Hold(at, 6) // a finger
	is.Equal(len(told), 2)
}

// A prompt with a hold held by a finger in a view the finger then
// scrolls lets go, its ring empty, telling nothing: the motion took the
// press.
func TestPrompt_HeldInAViewScrolled(t *testing.T) {
	is := is.New(t)
	told := 0
	p := widget.NewPrompt(widget.PromptOpts.Text("Pay respects"), widget.PromptOpts.Key(ebiten.KeyF, ""),
		widget.PromptOpts.Hold(100*time.Millisecond), // 6 updates
		widget.PromptOpts.ActivatedHandler(func(*widget.PromptActivatedEventArgs) { told++ }))
	content := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout(widget.RowLayoutOpts.Direction(widget.DirectionVertical))))
	content.AddChild(p, newSimpleWidget(100, 200, nil))
	_, drv := column(t, widget.NewScrollContainer(widget.ScrollContainerOpts.Content(content),
		widget.ScrollContainerOpts.WidgetOpts(widget.Opts.LayoutData(widget.RowLayoutData{MaxHeight: 80}))))
	at := middle(p)
	drv.Hold(at, 2)
	is.True(p.HoldProgress() > 0)
	drv.Hold(at.Add(img.Pt(0, -12)), 10) // the view follows the finger, the prompt under it
	is.Equal(p.HoldProgress(), 0.0)
	is.Equal(told, 0)
}

// Without a theme, a prompt takes its defaults, its faces given: it lays
// out its cap and its text after it, and draws.
func TestPrompt_WithoutATheme(t *testing.T) {
	is := is.New(t)
	face := loadFont(t)
	p := widget.NewPrompt(widget.PromptOpts.Text("Rest"), widget.PromptOpts.Key(ebiten.KeyR, ""),
		widget.PromptOpts.Params(&widget.PromptParams{CapFace: face, TextFace: face}))
	ui := &ebitenui.UI{Container: widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout()))}
	ui.Container.AddChild(p)
	uitest.New(t, 640, 480, ui.Update, ui.Draw).Frames(1)
	is.True(!p.CapRect().Empty())
	is.True(p.ActionText().GetWidget().Rect.Min.X > p.CapRect().Max.X)
}

// Bound anew, a prompt shows its new key or button in a cap drawn for the
// name, the device it showed kept, its text after the cap; it takes the
// new ones, not the old. A prompt made without either shows the one bound.
func TestPrompt_BoundAnew(t *testing.T) {
	is := is.New(t)
	told := 0
	p, _, drv := promptUI(t, widget.PromptOpts.Key(ebiten.KeyF, ""), widget.PromptOpts.Button(xButton, "X"),
		widget.PromptOpts.ActivatedHandler(func(*widget.PromptActivatedEventArgs) { told++ }))
	press := func(set func(down bool)) {
		set(true)
		drv.Frames(2)
		set(false)
		drv.Frames(1)
	}
	key := func(k ebiten.Key) func(bool) { return func(down bool) { drv.Keys[k] = down } }
	button := func(b ebiten.StandardGamepadButton) func(bool) {
		return func(down bool) { drv.Pads[0].Buttons[b] = down }
	}

	narrow := p.CapRect()
	p.SetKey(ebiten.KeySpace, "")
	is.Equal(p.CapText().Label, "Space")
	drv.Frames(1)
	is.True(p.CapRect().Dx() > narrow.Dx()) // drawn for the longer name
	is.True(p.ActionText().GetWidget().Rect.Min.X > p.CapRect().Max.X)
	press(key(ebiten.KeyF))
	is.Equal(told, 0)
	press(key(ebiten.KeySpace))
	is.Equal(told, 1)

	const yButton = ebiten.StandardGamepadButtonRightTop
	press(button(xButton)) // the gamepad used last
	is.Equal(told, 2)
	p.SetButton(yButton, "Y")
	is.Equal(p.CapText().Label, "Y")
	press(button(xButton))
	is.Equal(told, 2)
	press(button(yButton))
	is.Equal(told, 3)
	p.SetKey(ebiten.KeyG, "")
	is.Equal(p.CapText().Label, "Y") // the gamepad's still

	unbound, _, _ := promptUI(t)
	unbound.SetButton(yButton, "Y")
	is.Equal(unbound.CapText().Label, "Y") // at once, its one device
	is.True(!unbound.CapRect().Empty())
}

// A prompt given a new text shows it after its cap, placed at its width;
// given its key and text before its first frame, it shows them from it.
func TestPrompt_SetText(t *testing.T) {
	is := is.New(t)
	p, _, drv := promptUI(t, widget.PromptOpts.Key(ebiten.KeyF, ""))
	p.SetText("Mourn")
	drv.Frames(1)
	is.Equal(p.ActionText().DrawnLines(), []string{"Mourn"})
	w, _ := p.ActionText().PreferredSize()
	is.Equal(p.ActionText().GetWidget().Rect.Dx(), w)

	early := widget.NewPrompt(widget.PromptOpts.Text("Pay respects"), widget.PromptOpts.Key(ebiten.KeyF, ""))
	early.SetKey(ebiten.KeySpace, "")
	early.SetText("Mourn")
	_, edrv := column(t, early)
	edrv.Frames(1)
	is.Equal(early.CapText().Label, "Space")
	is.Equal(early.ActionText().DrawnLines(), []string{"Mourn"})
	is.True(early.CapRect().Dx() > p.CapRect().Dx())
}

// A prompt's text set with SetText, or its key bound anew to a wider cap,
// after the UI's update is laid out for its size as that frame draws.
func TestPrompt_LaidOutInItsFrame(t *testing.T) {
	is := is.New(t)
	p := widget.NewPrompt(widget.PromptOpts.Text("Go"), widget.PromptOpts.Key(ebiten.KeyF, ""))
	ui, _ := column(t, p)
	_, change := changer(t, ui)
	for _, set := range []func(){
		func() { p.SetText("Pay respects to the fallen") },
		func() { p.SetKey(ebiten.KeySpace, "") },
	} {
		change(set)
		w, _ := p.PreferredSize()
		is.Equal(p.GetWidget().Rect.Dx(), w)
	}
}

// A prompt draws its caps once, keeping them as it is validated again.
func TestPrompt_CapsDrawnOnce(t *testing.T) {
	is := is.New(t)
	p, _, _ := promptUI(t, widget.PromptOpts.Key(ebiten.KeyF, ""), widget.PromptOpts.Button(xButton, "X"))
	caps := p.Caps()
	is.True(caps[input.DeviceKeyboardMouse] != nil && caps[input.DeviceGamepad] != nil)
	p.Validate()
	is.Equal(p.Caps(), caps)
}

// With RingRoom, a prompt without a hold keeps the ring's room around its
// cap too, so its text lines up with a holding one's; a theme's says so
// for every prompt; a theme's wider ring widens the room.
func TestPrompt_RingRoomWithoutAHold(t *testing.T) {
	is := is.New(t)
	textAt := func(opts ...widget.PromptOpt) int {
		p, _, _ := promptUI(t, append(opts, widget.PromptOpts.Key(ebiten.KeyF, ""))...)
		return p.ActionText().GetWidget().Rect.Min.X
	}
	held := textAt(widget.PromptOpts.Hold(time.Second))
	plain := textAt()
	is.True(plain < held)
	is.Equal(textAt(widget.PromptOpts.Params(&widget.PromptParams{RingRoom: new(true)})), held)

	p, ui, drv := promptUI(t, widget.PromptOpts.Key(ebiten.KeyF, ""))
	look := *ui.PrimaryTheme.PromptTheme
	look.RingRoom = new(true)
	theme := *ui.PrimaryTheme
	theme.PromptTheme = &look
	ui.PrimaryTheme = &theme
	drv.Frames(2)
	is.Equal(p.ActionText().GetWidget().Rect.Min.X, held)
	wider := look
	wider.RingWidth = new(*look.RingWidth + 3)
	again := theme
	again.PromptTheme = &wider
	ui.PrimaryTheme = &again
	drv.Frames(2)
	is.Equal(p.ActionText().GetWidget().Rect.Min.X, held+6) // 3 more on each side
}

// HoldProgress is 0 for a prompt without a hold, its key held too.
func TestPrompt_HoldProgressWithoutAHold(t *testing.T) {
	p, _, drv := promptUI(t, widget.PromptOpts.Key(ebiten.KeyF, ""))
	drv.Keys[ebiten.KeyF] = true
	drv.Frames(2)
	if got := p.HoldProgress(); got != 0 {
		t.Errorf("HoldProgress %v, want 0", got)
	}
}
