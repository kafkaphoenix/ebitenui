package ebitenui_test

import (
	"image"
	"image/color"
	"math"
	"testing"
	"time"

	"github.com/ebitenui/ebitenui"
	eimage "github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/input"
	"github.com/ebitenui/ebitenui/themes"
	"github.com/ebitenui/ebitenui/uitest"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/matryer/is"
)

// focusSlider returns a slider placed at rect, from 0 to 100 at 50, moving
// 10 a page, horizontal unless opts say.
func focusSlider(rect image.Rectangle, opts ...widget.SliderOpt) *widget.Slider {
	img := eimage.NewNineSliceColor(color.White)
	s := widget.NewSlider(append([]widget.SliderOpt{
		widget.SliderOpts.Images(&widget.SliderTrackImage{Idle: img}, &widget.ButtonImage{Idle: img, Pressed: img}),
		widget.SliderOpts.MinMax(0, 100), widget.SliderOpts.InitialCurrent(50),
		widget.SliderOpts.PageSizeFunc(func() int { return 10 }),
	}, opts...)...)
	s.GetWidget().Rect = rect
	return s
}

// navigationUI returns a UI with GamepadFocus on over widgets, drawn once so
// they are laid out, with its devices (useDevices).
func navigationUI(t *testing.T, widgets ...widget.PreferredSizeLocateableWidget) (ui *ebitenui.UI, d *uitest.Devices, press func(any)) {
	t.Helper()
	ui = focusUI(widgets...)
	ui.GamepadFocus = true
	d, press = useDevices(t, ui)
	return ui, d, press
}

// useDevices draws ui once, so its widgets are laid out, and returns
// devices with one gamepad. press holds a key or a gamepad button for two
// updates of ui, then lets go for one.
func useDevices(t *testing.T, ui *ebitenui.UI) (d *uitest.Devices, press func(any)) {
	t.Helper()
	ui.Draw(ebiten.NewImage(200, 200))
	d = uitest.Use(t)
	d.Pads = make([]uitest.Pad, 1)
	press = func(k any) {
		for _, down := range []bool{true, true, false} {
			switch k := k.(type) {
			case ebiten.Key:
				d.Keys[k] = down
			case ebiten.StandardGamepadButton:
				d.Pads[0].Buttons[k] = down
			}
			ui.Update()
		}
	}
	return d, press
}

// The focused widget takes the actions it acts on, and the UI acts on those
// left: a gamepad's Right moves a focused slider, and its Down, which the
// slider leaves, moves the focus. The arrow keys move the slider too, but
// by default never the focus.
func TestUI_FocusedWidgetTakesActions(t *testing.T) {
	is := is.New(t)

	s := focusSlider(image.Rect(0, 0, 100, 20))
	right := focusButton(image.Rect(120, 0, 160, 20))
	below := focusButton(image.Rect(0, 40, 100, 60))
	ui, _, press := navigationUI(t, s, right, below)
	ui.SetFocusedWidget(s)

	press(ebiten.StandardGamepadButtonLeftRight)
	is.Equal(s.Current, 60)             // the slider took Right
	is.True(ui.GetFocusedWidget() == s) // so the focus stays

	press(ebiten.KeyArrowRight)
	is.Equal(s.Current, 70) // and the arrow key's
	press(ebiten.KeyArrowDown)
	is.True(ui.GetFocusedWidget() == s) // a key's Down left: the focus stays

	press(ebiten.StandardGamepadButtonLeftBottom)
	is.True(ui.GetFocusedWidget() == below) // a gamepad's: the focus moves
}

// With DirectionKeysFocus on, an arrow key the focused widget leaves moves
// the focus, as a gamepad's direction does; not while a text input has it,
// the keys moving its caret.
func TestUI_DirectionKeysFocus(t *testing.T) {
	is := is.New(t)

	s := focusSlider(image.Rect(0, 0, 100, 20))
	below := focusButton(image.Rect(0, 40, 100, 60))
	ti := widget.NewTextInput()
	ti.GetWidget().Rect = image.Rect(0, 80, 100, 100)
	ui := focusUI(s, below, ti)
	ui.PrimaryTheme = themes.GetBasicDarkTheme() // the input's images and face
	_, press := useDevices(t, ui)
	ui.SetFocusedWidget(s)

	press(ebiten.KeyArrowDown)
	is.True(ui.GetFocusedWidget() == s) // off by default

	ui.DirectionKeysFocus = true
	press(ebiten.KeyArrowRight)
	is.Equal(s.Current, 60)             // the slider took Right
	is.True(ui.GetFocusedWidget() == s) // so the focus stays
	press(ebiten.KeyArrowDown)
	is.True(ui.GetFocusedWidget() == below) // Down left: the focus moves

	ui.SetFocusedWidget(ti)
	press(ebiten.KeyArrowUp)
	is.True(ui.GetFocusedWidget() == ti) // typing: the focus stays
}

// A direction held repeats, from a key as from the D-pad: once as it goes
// down, then after the delay once every interval, counted in updates at
// Ebitengine's TPS (60 when the TPS follows the display); let go, it stops.
// Unset, the delay is 0.4 s and the interval 0.08 s.
func TestUI_DirectionsRepeatWhileHeld(t *testing.T) {
	is := is.New(t)

	s := focusSlider(image.Rect(0, 0, 100, 20))
	s.Max = 1000
	ui, d, _ := navigationUI(t, s)
	ui.SetFocusedWidget(s)
	// steps holds a direction for some updates, lets go, and returns how
	// many steps the slider took.
	steps := func(hold func(bool), updates int) int {
		start := s.Current
		hold(true)
		for range updates {
			ui.Update()
		}
		hold(false)
		ui.Update()
		return (s.Current - start) / 10
	}
	key := func(down bool) { d.Keys[ebiten.KeyArrowRight] = down }
	pad := func(down bool) { d.Pads[0].Buttons[ebiten.StandardGamepadButtonLeftRight] = down }

	ui.Repeat = &widget.RepeatSettings{Delay: 100 * time.Millisecond, Interval: 50 * time.Millisecond} // 6 updates, then 3

	is.Equal(steps(key, 6), 1)  // within the delay
	is.Equal(steps(key, 7), 2)  // past it
	is.Equal(steps(pad, 13), 4) // and twice the interval more

	ui.Repeat.Interval = time.Millisecond // under an update: every update
	is.Equal(steps(key, 9), 4)

	ui.Repeat = nil // the defaults: 24 updates, then 5
	is.Equal(steps(key, 24), 1)
	is.Equal(steps(key, 25), 2)
	is.Equal(steps(key, 30), 3)

	ebiten.SetTPS(ebiten.SyncWithFPS)
	t.Cleanup(func() { ebiten.SetTPS(ebiten.DefaultTPS) })
	is.Equal(steps(key, 24), 1)
}

// With GamepadFocus on, the left stick is a D-pad: it points the way it is
// pushed furthest, once past half its travel, and keeps pointing until it
// falls under a third, so a stick resting near half doesn't press again and
// again.
func TestUI_LeftStickNavigates(t *testing.T) {
	is := is.New(t)

	above := focusButton(image.Rect(0, 0, 100, 20))
	s := focusSlider(image.Rect(0, 40, 100, 60))
	s.Max = 1000
	below := focusButton(image.Rect(0, 80, 100, 100))
	ui, d, _ := navigationUI(t, above, s, below)
	ui.SetFocusedWidget(s)
	// stick holds the stick at x, y for an update and returns the steps
	// the slider took.
	stick := func(x, y float64) int {
		start := s.Current
		d.Pads[0].Axes[ebiten.StandardGamepadAxisLeftStickHorizontal] = x
		d.Pads[0].Axes[ebiten.StandardGamepadAxisLeftStickVertical] = y
		ui.Update()
		return (s.Current - start) / 10
	}

	for i, c := range []struct {
		x     float64
		steps int
	}{
		{0.45, 0}, // under half
		{0.55, 1}, // past it: Right
		{0.4, 0},  // back over a third: held
		{0.55, 0}, // so no new press
		{0.3, 0},  // under a third: let go
		{0.55, 1},
		{0, 0},
		{-0.9, -1}, // Left
		{0, 0},
	} {
		is.Equal([]any{i, stick(c.x, 0)}, []any{i, c.steps})
	}

	is.Equal(stick(0.8, 0.6), 1) // a diagonal: the way it is pushed furthest
	stick(0, 0)
	stick(0.6, 0.8) // Down, which the slider leaves
	is.True(ui.GetFocusedWidget() == below)

	ui.SetFocusedWidget(s)
	stick(0, 0)
	stick(0, -0.9)
	is.True(ui.GetFocusedWidget() == above) // Up

	ui.SetFocusedWidget(s)
	ui.GamepadFocus = false
	stick(0, 0)
	is.Equal(stick(0.9, 0), 0) // GamepadFocus off: nothing
}

// Back, from Escape or, with GamepadFocus on, a gamepad's right face
// button, calls BackHandler once a press, unless the focused widget takes
// it: an open list combo button closes instead.
func TestUI_Back(t *testing.T) {
	is := is.New(t)

	label := func(e any) string {
		s, _ := e.(string)
		return s
	}
	combo := widget.NewListComboButton(
		widget.ListComboButtonOpts.Entries([]any{"a", "b"}),
		widget.ListComboButtonOpts.EntryLabelFunc(label, label),
	)
	combo.GetWidget().Rect = image.Rect(0, 0, 100, 20)
	ui := focusUI(combo)
	ui.PrimaryTheme = themes.GetBasicDarkTheme() // the combo's images and faces
	backs := 0
	ui.BackHandler = func() { backs++ }
	_, press := useDevices(t, ui)

	press(ebiten.KeyEscape)
	is.Equal(backs, 1) // once, though held
	press(ebiten.StandardGamepadButtonRightRight)
	is.Equal(backs, 1) // GamepadFocus off
	ui.GamepadFocus = true
	press(ebiten.StandardGamepadButtonRightRight)
	is.Equal(backs, 2)

	ui.SetFocusedWidget(combo)
	combo.SetContentVisible(true)
	press(ebiten.KeyEscape)
	is.True(!combo.ContentVisible()) // the open combo took it
	is.Equal(backs, 2)
}

// Without an OnScreenKeyboard, a gamepad's A submits a focused text input.
// With one, A opens it in a window across the bottom of the screen,
// focused on its first key; the D-pad moves between its keys and A types
// the focused one; Back closes it, rather than calling BackHandler, and
// gives the focus back to the input, unsubmitted.
func TestUI_OnScreenKeyboard(t *testing.T) {
	is := is.New(t)

	ti := widget.NewTextInput()
	ti.GetWidget().Rect = image.Rect(0, 0, 100, 20)
	submits, backs := 0, 0
	ti.SubmitEvent.AddHandler(func(*widget.TextInputChangedEventArgs) { submits++ })
	ui := focusUI(ti)
	ui.PrimaryTheme = themes.GetBasicDarkTheme() // the keys' and the input's images and faces
	ui.GamepadFocus = true
	ui.BackHandler = func() { backs++ }
	_, press := useDevices(t, ui)
	ui.Draw(ebiten.NewImage(800, 600)) // the screen's size
	ui.SetFocusedWidget(ti)

	press(ebiten.StandardGamepadButtonRightBottom)
	is.Equal(submits, 1) // no keyboard: A submits

	k := widget.NewOnScreenKeyboard()
	ui.OnScreenKeyboard = k
	press(ebiten.StandardGamepadButtonRightBottom)
	is.True(ui.GetFocusedWidget() == k.FirstKey()) // opened, on "1"
	ui.Draw(ebiten.NewImage(800, 600))             // laid out
	r := k.GetContainer().GetWidget().Rect
	is.True(r.Max.Y == 600 && r.Min.X == 0 && r.Max.X == 800) // across the bottom
	rows := k.GetContainer().Children()
	is.True(rows[len(rows)-1].GetWidget().Rect.Max.Y <= r.Max.Y) // every key inside it
	ui.Draw(ebiten.NewImage(1000, 700))
	resized := k.GetContainer().GetWidget().Rect
	is.True(resized.Max.Y == 700 && resized.Min.X == 0 && resized.Max.X == 1000) // still, on a larger screen
	is.Equal(resized.Dy(), r.Dy())                                               // as tall

	press(ebiten.StandardGamepadButtonLeftRight) // to "2"
	press(ebiten.StandardGamepadButtonRightBottom)
	is.Equal(ti.GetText(), "2")

	press(ebiten.StandardGamepadButtonRightRight)
	is.True(ui.GetFocusedWidget() == ti) // closed, the focus back
	is.True(!k.IsOpen() && !ui.IsWindowOpen(ui.KeyboardWindow()))
	is.Equal(submits, 1)
	is.Equal(backs, 0)

	ti.GetWidget().Disabled = true // still focused, nothing else to take it
	press(ebiten.StandardGamepadButtonRightBottom)
	is.True(!k.IsOpen()) // a disabled input opens nothing
}

// navBindings returns the default bindings with the navigation on keys of
// its own: the directions on WASD and the D-pad, the focus on F and G,
// Back on Backspace, Menu on M, and Activate on a gamepad's left face
// button, X on an Xbox pad.
func navBindings() *input.Bindings {
	b := input.DefaultBindings()
	for c, k := range map[input.Command]ebiten.Key{
		input.CommandUp: ebiten.KeyW, input.CommandLeft: ebiten.KeyA, input.CommandDown: ebiten.KeyS, input.CommandRight: ebiten.KeyD,
		input.CommandFocusNext: ebiten.KeyF, input.CommandFocusPrevious: ebiten.KeyG,
		input.CommandBack: ebiten.KeyBackspace, input.CommandMenu: ebiten.KeyM,
	} {
		b[c] = []input.Binding{input.Key(k)}
	}
	b[input.CommandDown] = append(b[input.CommandDown], input.Pad(ebiten.StandardGamepadButtonLeftBottom))
	b[input.CommandActivate] = []input.Binding{input.Pad(ebiten.StandardGamepadButtonRightLeft)}
	return &b
}

// The UI navigates by its bindings: a focused slider moves by A and D and
// no more by Left and Right, a vertical one by W and S and no more by Up
// and Down, F and G move the focus and Tab no more, Backspace calls
// BackHandler and Escape no more, a gamepad's X activates and its A no
// more, M opens the context menu and the context-menu key no more.
func TestUI_NavigatesByItsBindings(t *testing.T) {
	is := is.New(t)
	clicks := 0
	s := focusSlider(image.Rect(0, 0, 100, 20))
	menu, _, _ := newMenu()
	right := focusButton(image.Rect(120, 0, 160, 20), widget.ButtonOpts.ClickedHandler(func(*widget.ButtonClickedEventArgs) { clicks++ }),
		widget.ButtonOpts.WidgetOpts(widget.Opts.ContextMenu(menu)))
	below := focusButton(image.Rect(0, 40, 100, 60))
	v := focusSlider(image.Rect(200, 0, 220, 100), widget.SliderOpts.Orientation(widget.DirectionVertical))
	ui, _, press := navigationUI(t, s, right, below, v)
	ui.Bindings = navBindings()
	backs := 0
	ui.BackHandler = func() { backs++ }
	ui.SetFocusedWidget(s)

	press(ebiten.KeyArrowRight)
	press(ebiten.KeyArrowLeft)
	is.Equal(s.Current, 50)
	press(ebiten.KeyD)
	is.Equal(s.Current, 60)
	press(ebiten.KeyA)
	press(ebiten.KeyA)
	is.Equal(s.Current, 40)

	ui.SetFocusedWidget(v)
	press(ebiten.KeyArrowDown)
	press(ebiten.KeyArrowUp)
	is.Equal(v.Current, 50)
	press(ebiten.KeyS)
	is.Equal(v.Current, 60)
	press(ebiten.KeyW)
	press(ebiten.KeyW)
	is.Equal(v.Current, 40)
	ui.SetFocusedWidget(s)

	press(ebiten.KeyTab)
	is.True(ui.GetFocusedWidget() == s)
	press(ebiten.KeyF)
	is.True(ui.GetFocusedWidget() == right)
	press(ebiten.KeyG)
	is.True(ui.GetFocusedWidget() == s)

	press(ebiten.KeyEscape)
	is.Equal(backs, 0)
	press(ebiten.KeyBackspace)
	is.Equal(backs, 1)

	ui.SetFocusedWidget(right)
	press(ebiten.StandardGamepadButtonRightBottom)
	is.Equal(clicks, 0)
	press(ebiten.StandardGamepadButtonRightLeft)
	is.Equal(clicks, 1)

	press(ebiten.KeyContextMenu)
	is.True(!ui.IsWindowOpen(right.GetWidget().ContextMenuWindow))
	press(ebiten.KeyM)
	is.True(ui.IsWindowOpen(right.GetWidget().ContextMenuWindow))
	press(ebiten.KeyBackspace) // closes it
	is.True(!ui.IsWindowOpen(right.GetWidget().ContextMenuWindow))

	ui.SetFocusedWidget(s)
	press(ebiten.StandardGamepadButtonLeftBottom) // a gamepad's Down, bound with S: moves the focus
	is.True(ui.GetFocusedWidget() == below)
	press(ebiten.KeyW) // a key's Up: the focus stays
	is.True(ui.GetFocusedWidget() == below)
}

// A gamepad navigates the UI by its bindings, rebound: Down on the right
// stick, and the left stick and the D-pad's Down no more; Right on the top
// face button, Y on an Xbox pad, and the D-pad's Right no more; Activate
// on the left face button, X, and A no more. Without GamepadFocus, none
// does.
func TestUI_GamepadNavigatesByItsBindings(t *testing.T) {
	is := is.New(t)
	clicks := 0
	start := focusButton(image.Rect(0, 0, 40, 20), widget.ButtonOpts.ClickedHandler(func(*widget.ButtonClickedEventArgs) { clicks++ }))
	right, below := focusButton(image.Rect(60, 0, 100, 20)), focusButton(image.Rect(0, 40, 40, 60))
	ui, d, press := navigationUI(t, start, right, below)
	b := input.DefaultBindings()
	b[input.CommandDown] = []input.Binding{input.Stick(ebiten.StandardGamepadAxisRightStickVertical, false)}
	b[input.CommandRight] = []input.Binding{input.Pad(ebiten.StandardGamepadButtonRightTop)}
	b[input.CommandActivate] = []input.Binding{input.Pad(ebiten.StandardGamepadButtonRightLeft)}
	ui.Bindings = &b
	push := func(a ebiten.StandardGamepadAxis) { // all the way, for two updates, then let go for one
		for _, v := range []float64{1, 1, 0} {
			d.Pads[0].Axes[a] = v
			ui.Update()
		}
	}
	moves := func(do func(), to widget.Focuser) bool {
		ui.SetFocusedWidget(start)
		do()
		return ui.GetFocusedWidget() == to
	}
	for _, gamepad := range []bool{true, false} {
		ui.GamepadFocus = gamepad
		is.Equal(moves(func() { push(ebiten.StandardGamepadAxisRightStickVertical) }, below), gamepad)
		is.Equal(moves(func() { press(ebiten.StandardGamepadButtonRightTop) }, right), gamepad)
		is.True(!moves(func() { push(ebiten.StandardGamepadAxisLeftStickVertical) }, below)) // the old ones no more
		is.True(!moves(func() { press(ebiten.StandardGamepadButtonLeftBottom) }, below))
		is.True(!moves(func() { press(ebiten.StandardGamepadButtonLeftRight) }, right))
		before := clicks
		press(ebiten.StandardGamepadButtonRightBottom)
		is.Equal(clicks, before)
		press(ebiten.StandardGamepadButtonRightLeft)
		is.Equal(clicks > before, gamepad) // X activates
	}
}

// The page and scroll commands scroll the pane holding the focus by their
// bindings, rebound to keys: N and U a view's height and PageDown and
// PageUp no more, K, I, L and H each held as the right stick pushed all the
// way its way, 12 pixels an update, and the right stick no more.
func TestUI_ScrollsByItsBindings(t *testing.T) {
	is := is.New(t)
	column := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout(widget.RowLayoutOpts.Direction(widget.DirectionVertical))))
	var first *widget.Button
	for range 30 {
		b := widget.NewButton(widget.ButtonOpts.WidgetOpts(widget.Opts.MinSize(1000, 20)))
		if first == nil {
			first = b
		}
		column.AddChild(b)
	}
	pane := widget.NewScrollPane(widget.ScrollPaneOpts.Content(column), widget.ScrollPaneOpts.MaxHeight(100),
		widget.ScrollPaneOpts.ContainerOpts(widget.ContainerOpts.WidgetOpts(widget.Opts.LayoutData(widget.RowLayoutData{MaxWidth: 200}))))
	root := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout()))
	root.AddChild(pane)
	b := input.DefaultBindings()
	for c, k := range map[input.Command]ebiten.Key{
		input.CommandPageDown: ebiten.KeyN, input.CommandPageUp: ebiten.KeyU,
		input.CommandScrollDown: ebiten.KeyK, input.CommandScrollUp: ebiten.KeyI,
		input.CommandScrollRight: ebiten.KeyL, input.CommandScrollLeft: ebiten.KeyH,
	} {
		b[c] = []input.Binding{input.Key(k)}
	}
	ui := &ebitenui.UI{Container: root, PrimaryTheme: themes.GetBasicDarkTheme(), KeyFocus: true, GamepadFocus: true, Bindings: &b}
	drv := uitest.New(t, 320, 240, ui.Update, ui.Draw)
	drv.Pads = make([]uitest.Pad, 1)
	drv.Frames(1)
	ui.SetFocusedWidget(first)
	drv.Frames(1)
	view := pane.View()
	at := func() [2]float64 {
		return [2]float64{math.Round(view.ScrollLeft * float64(view.ContentRect().Dx()-view.ViewRect().Dx())),
			math.Round(view.ScrollTop * float64(view.ContentRect().Dy()-view.ViewRect().Dy()))}
	}
	page := float64(view.ViewRect().Dy())
	drv.HoldKey(ebiten.KeyPageDown, 1)
	is.Equal(at(), [2]float64{0, 0})
	drv.HoldKey(ebiten.KeyN, 1)
	is.Equal(at(), [2]float64{0, page})
	drv.HoldKey(ebiten.KeyPageUp, 1)
	is.Equal(at(), [2]float64{0, page})
	drv.HoldKey(ebiten.KeyU, 1)
	is.Equal(at(), [2]float64{0, 0})

	drv.HoldKey(ebiten.KeyK, 2)
	drv.HoldKey(ebiten.KeyI, 1)
	drv.HoldKey(ebiten.KeyL, 2)
	drv.HoldKey(ebiten.KeyH, 1)
	is.Equal(at(), [2]float64{12, 12})

	for _, a := range []ebiten.StandardGamepadAxis{ebiten.StandardGamepadAxisRightStickVertical, ebiten.StandardGamepadAxisRightStickHorizontal} {
		drv.Stick(a, 1, 2)
	}
	is.Equal(at(), [2]float64{12, 12}) // the stick no more
}

// A menu keys opened that closes on a click closes as the Press command's
// key chooses in it, let go.
func TestUI_AMenuClosesOnTheBoundPress(t *testing.T) {
	is := is.New(t)
	menu, _, clicks := newMenu()
	b := focusButton(image.Rect(10, 10, 60, 30), widget.ButtonOpts.WidgetOpts(
		widget.Opts.ContextMenu(menu), widget.Opts.ContextMenuCloseMode(widget.WindowCloseClick)))
	ui := focusUI(b)
	bindings := input.DefaultBindings()
	bindings[input.CommandPress] = []input.Binding{input.Key(ebiten.KeyE)}
	ui.Bindings = &bindings
	_, press := useDevices(t, ui)
	ui.SetFocusedWidget(b)
	press(ebiten.KeyContextMenu)
	press(ebiten.KeyE)
	is.Equal(*clicks, 1)
	is.True(!ui.IsWindowOpen(b.GetWidget().ContextMenuWindow))
}

// Each UI has its own bindings: Tab moves the focus in one, F in the
// other, both reading the same keyboard.
func TestUI_EachUIHasItsBindings(t *testing.T) {
	is := is.New(t)
	pair := func() (*ebitenui.UI, *widget.Button, *widget.Button) {
		a, b := focusButton(image.Rect(0, 0, 40, 20)), focusButton(image.Rect(50, 0, 90, 20))
		ui := focusUI(a, b)
		ui.SetFocusedWidget(a)
		return ui, a, b
	}
	one, _, oneB := pair()
	two, twoA, _ := pair()
	f := input.DefaultBindings()
	f[input.CommandFocusNext] = []input.Binding{input.Key(ebiten.KeyF)}
	two.Bindings = &f
	d, _ := useDevices(t, one)
	two.Draw(ebiten.NewImage(200, 200))
	d.Keys[ebiten.KeyTab] = true
	one.Update()
	two.Update()
	is.True(one.GetFocusedWidget() == oneB) // Tab moves it
	is.True(two.GetFocusedWidget() == twoA) // not here
}

// Ctrl+PageDown and Ctrl+PageUp turn tabs, longer than PageDown and
// PageUp: they scroll no pane.
func TestUI_CtrlPageKeysScrollNoPane(t *testing.T) {
	is := is.New(t)
	_, pane, _, drv := paneUI(t, false)
	drv.Key(ebiten.KeyPageDown, ebiten.KeyControl)
	is.Equal(scrolled(pane), 0.0)
	drv.Key(ebiten.KeyPageDown)
	is.Equal(scrolled(pane), 100.0)
}

// As Tab, the arrows or a gamepad move through the interface, the
// pointer's hover goes, so only the focus shows, until the mouse moves.
func TestUI_NavigationHidesTheHover(t *testing.T) {
	is := is.New(t)
	buttons := make([]*widget.Button, 0, 2)
	hovered := map[*widget.Button]bool{}
	root := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout()))
	for range 2 {
		var b *widget.Button
		b = widget.NewButton(widget.ButtonOpts.WidgetOpts(widget.Opts.MinSize(60, 30),
			widget.Opts.CursorEnterHandler(func(*widget.CursorEnterEventArgs) { hovered[b] = true }),
			widget.Opts.CursorExitHandler(func(*widget.CursorExitEventArgs) { hovered[b] = false })))
		buttons = append(buttons, b)
		root.AddChild(b)
	}
	ui := &ebitenui.UI{Container: root, PrimaryTheme: themes.GetBasicDarkTheme(), KeyFocus: true, GamepadFocus: true}
	drv := uitest.New(t, 320, 240, ui.Update, ui.Draw)
	drv.Pads = make([]uitest.Pad, 1)
	drv.Cursor = image.Pt(10, 10) // over the first
	drv.Frames(2)
	is.True(hovered[buttons[0]])

	for i, nav := range []struct {
		press, release func()
	}{
		{func() { drv.Keys[ebiten.KeyTab] = true }, func() { drv.Keys[ebiten.KeyTab] = false }},
		{func() { drv.Keys[ebiten.KeyArrowRight] = true }, func() { drv.Keys[ebiten.KeyArrowRight] = false }},
		{func() { drv.Pads[0].Buttons[ebiten.StandardGamepadButtonLeftRight] = true }, func() { drv.Pads[0].Buttons[ebiten.StandardGamepadButtonLeftRight] = false }},
	} {
		nav.press()
		drv.Frames(1)
		nav.release()
		drv.Frames(1)
		is.Equal([2]any{i, hovered[buttons[0]]}, [2]any{i, false})
		drv.Cursor = drv.Cursor.Add(image.Pt(1, 0)) // the mouse moves
		drv.Frames(1)
		is.Equal([2]any{i, hovered[buttons[0]]}, [2]any{i, true})
	}
}

// paneUI returns a UI, GamepadFocus on or not, with a scroll pane, its view
// 100 pixels tall, over 30 buttons 20 pixels tall (500 to scroll), the
// first focused, drawn once.
func paneUI(t *testing.T, gamepad bool) (*ebitenui.UI, *widget.ScrollPane, *widget.Button, *uitest.Driver) {
	t.Helper()
	column := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout(widget.RowLayoutOpts.Direction(widget.DirectionVertical))))
	var first *widget.Button
	for range 30 {
		b := widget.NewButton(widget.ButtonOpts.WidgetOpts(widget.Opts.MinSize(100, 20)))
		if first == nil {
			first = b
		}
		column.AddChild(b)
	}
	pane := widget.NewScrollPane(widget.ScrollPaneOpts.Content(column), widget.ScrollPaneOpts.MaxHeight(100))
	root := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout()))
	root.AddChild(pane)
	ui := &ebitenui.UI{Container: root, PrimaryTheme: themes.GetBasicDarkTheme(), KeyFocus: true, GamepadFocus: gamepad}
	drv := uitest.New(t, 320, 240, ui.Update, ui.Draw)
	drv.Pads = make([]uitest.Pad, 1)
	drv.Frames(1)
	ui.SetFocusedWidget(first)
	drv.Frames(1)
	return ui, pane, first, drv
}

// scrolled is how far a pane's view is scrolled down, in pixels.
func scrolled(p *widget.ScrollPane) float64 {
	v := p.View()
	return v.ScrollTop * float64(v.ContentRect().Dy()-v.ViewRect().Dy())
}

// PageDown and PageUp, left by the focused widget, scroll the pane that
// holds it a view's height, the focus staying where it is; held, they
// repeat as the arrows do.
func TestUI_PageKeysScrollThePane(t *testing.T) {
	is := is.New(t)
	ui, pane, first, drv := paneUI(t, false)
	drv.Key(ebiten.KeyPageDown)
	is.Equal(scrolled(pane), 100.0)
	drv.Key(ebiten.KeyPageDown)
	is.Equal(scrolled(pane), 200.0)
	drv.Key(ebiten.KeyPageUp)
	is.Equal(scrolled(pane), 100.0)
	is.True(ui.GetFocusedWidget() == first)
	drv.Keys[ebiten.KeyPageDown] = true // held: a page, then more as it repeats
	drv.Frames(3)
	is.Equal(scrolled(pane), 200.0)
	drv.Frames(60)
	drv.Keys[ebiten.KeyPageDown] = false
	is.True(scrolled(pane) > 300)
}

// With GamepadFocus on, the right stick scrolls the pane holding the focus
// as far as it is pushed, nothing within its dead zone; without, nothing.
func TestUI_RightStickScrollsThePane(t *testing.T) {
	is := is.New(t)
	_, pane, _, drv := paneUI(t, true)
	stick := ebiten.StandardGamepadAxisRightStickVertical
	drv.Stick(stick, 0.1, 5) // drift
	is.Equal(scrolled(pane), 0.0)
	drv.Stick(stick, 1, 5)
	full := scrolled(pane)
	is.True(full > 0)
	drv.Stick(stick, -1, 5)
	is.True(scrolled(pane) < 1e-9) // back up as far
	drv.Stick(stick, 0.5, 5)
	is.True(scrolled(pane) > 0 && scrolled(pane) < full) // slower

	_, off, _, d := paneUI(t, false)
	d.Stick(stick, 1, 5)
	is.Equal(scrolled(off), 0.0)
}

// The UI's Stick settings have the left stick point a way past their
// Press, until under their Release: past 0.7 here, until under 0.6, where
// the defaults would point at half.
func TestUI_StickSettingsNavigate(t *testing.T) {
	is := is.New(t)
	s := focusSlider(image.Rect(0, 0, 100, 20))
	s.Max = 1000
	ui, d, _ := navigationUI(t, s)
	ui.SetFocusedWidget(s)
	settings := input.DefaultStick()
	settings.Press, settings.Release = 0.7, 0.6
	ui.Stick = &settings
	stick := func(x float64) int {
		start := s.Current
		d.Pads[0].Axes[ebiten.StandardGamepadAxisLeftStickHorizontal] = x
		ui.Update()
		return (s.Current - start) / 10
	}
	for i, c := range []struct {
		x     float64
		steps int
	}{
		{0.65, 0}, // under Press
		{0.75, 1}, // past it: Right
		{0.62, 0}, // over Release: held
		{0.75, 0}, // so no new press
		{0.55, 0}, // under Release: let go
		{0.75, 1},
	} {
		is.Equal([]any{i, stick(c.x)}, []any{i, c.steps})
	}
}

// The UI's Stick settings have the right stick scroll the focused pane
// nothing within their dead zone, and as fast as their Scroll: twice the
// defaults' 12 pixels an update here.
func TestUI_StickSettingsScroll(t *testing.T) {
	is := is.New(t)
	stick := ebiten.StandardGamepadAxisRightStickVertical
	_, pane, _, drv := paneUI(t, true)
	drv.Stick(stick, 1, 5)
	full := scrolled(pane)
	is.True(math.Abs(full-60) < 1e-9) // 12 an update, the defaults

	ui, fast, _, d := paneUI(t, true)
	settings := input.DefaultStick()
	settings.DeadZone, settings.Scroll = 0.6, 24
	ui.Stick = &settings
	d.Stick(stick, 0.5, 5)
	is.Equal(scrolled(fast), 0.0) // within the dead zone
	d.Stick(stick, 1, 5)
	is.True(math.Abs(scrolled(fast)-2*full) < 1e-9)
}
