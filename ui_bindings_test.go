package ebitenui_test

import (
	"image"
	"image/color"
	"math"
	"testing"

	"github.com/ebitenui/ebitenui"
	eimage "github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/input"
	"github.com/ebitenui/ebitenui/themes"
	"github.com/ebitenui/ebitenui/uitest"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/matryer/is"
)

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
		widget.ButtonOpts.WidgetOpts(widget.WidgetOpts.ContextMenu(menu)))
	below := focusButton(image.Rect(0, 40, 100, 60))
	img := eimage.NewNineSliceColor(color.White)
	v := widget.NewSlider(widget.SliderOpts.Orientation(widget.DirectionVertical),
		widget.SliderOpts.Images(&widget.SliderTrackImage{Idle: img}, &widget.ButtonImage{Idle: img, Pressed: img}),
		widget.SliderOpts.MinMax(0, 100), widget.SliderOpts.InitialCurrent(50),
		widget.SliderOpts.PageSizeFunc(func() int { return 10 }))
	v.GetWidget().Rect = image.Rect(200, 0, 220, 100)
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
		b := widget.NewButton(widget.ButtonOpts.WidgetOpts(widget.WidgetOpts.MinSize(1000, 20)))
		if first == nil {
			first = b
		}
		column.AddChild(b)
	}
	pane := widget.NewScrollPane(widget.ScrollPaneOpts.Content(column), widget.ScrollPaneOpts.MaxHeight(100),
		widget.ScrollPaneOpts.ContainerOpts(widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.RowLayoutData{MaxWidth: 200}))))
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
	hold := func(k ebiten.Key, frames int) {
		drv.Keys[k] = true
		drv.Frames(frames)
		drv.Keys[k] = false
		drv.Frames(1)
	}

	hold(ebiten.KeyPageDown, 1)
	is.Equal(at(), [2]float64{0, 0})
	hold(ebiten.KeyN, 1)
	is.Equal(at(), [2]float64{0, page})
	hold(ebiten.KeyPageUp, 1)
	is.Equal(at(), [2]float64{0, page})
	hold(ebiten.KeyU, 1)
	is.Equal(at(), [2]float64{0, 0})

	hold(ebiten.KeyK, 2)
	hold(ebiten.KeyI, 1)
	hold(ebiten.KeyL, 2)
	hold(ebiten.KeyH, 1)
	is.Equal(at(), [2]float64{12, 12})

	for _, a := range []ebiten.StandardGamepadAxis{ebiten.StandardGamepadAxisRightStickVertical, ebiten.StandardGamepadAxisRightStickHorizontal} {
		drv.Pads[0].Axes[a] = 1
		drv.Frames(2)
		drv.Pads[0].Axes[a] = 0
	}
	is.Equal(at(), [2]float64{12, 12}) // the stick no more
}

// A menu keys opened that closes on a click closes as the Press command's
// key chooses in it, let go.
func TestUI_AMenuClosesOnTheBoundPress(t *testing.T) {
	is := is.New(t)
	menu, _, clicks := newMenu()
	b := focusButton(image.Rect(10, 10, 60, 30), widget.ButtonOpts.WidgetOpts(
		widget.WidgetOpts.ContextMenu(menu), widget.WidgetOpts.ContextMenuCloseMode(widget.WindowCloseClick)))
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
	drv.Keys[ebiten.KeyControl] = true
	drv.Key(ebiten.KeyPageDown)
	drv.Keys[ebiten.KeyControl] = false
	is.Equal(scrolled(pane), 0.0)
	drv.Key(ebiten.KeyPageDown)
	is.Equal(scrolled(pane), 100.0)
}
