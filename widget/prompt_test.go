package widget_test

import (
	"image/color"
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
	p, ui, _ := promptUI(t, widget.PromptOpts.Key(ebiten.KeyF, ""), widget.PromptOpts.WidgetOpts(widget.WidgetOpts.MinSize(0, 80)))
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
