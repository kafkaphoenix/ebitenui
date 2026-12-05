package widget_test

import (
	"slices"
	"testing"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/input"
	"github.com/ebitenui/ebitenui/uitest"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/matryer/is"
)

// A keyBook is a tab book of three tabs, A and B each a page holding a
// button, C one holding nothing that takes the focus, after a button of
// its own, in a UI that takes keys and gamepads, laid out.
type keyBook struct {
	*widget.TabBook
	tabs   []*widget.TabBookTab
	inside []*widget.Button // A's and B's buttons
	before *widget.Button
	ui     *ebitenui.UI
	drv    *uitest.Driver
}

// keyTab returns a tab labeled name whose page holds w.
func keyTab(name string, w widget.PreferredSizeLocateableWidget) *widget.TabBookTab {
	tab := widget.NewTabBookTab(widget.TabBookTabOpts.Label(name),
		widget.TabBookTabOpts.ContainerOpts(widget.ContainerOpts.Layout(widget.NewRowLayout())))
	tab.AddChild(w)
	return tab
}

// smallButton returns a button labeled label, 60 by 20.
func smallButton(label string) *widget.Button {
	return widget.NewButton(widget.ButtonOpts.TextLabel(label), widget.ButtonOpts.WidgetOpts(widget.WidgetOpts.MinSize(60, 20)))
}

func newKeyBook(t *testing.T) *keyBook {
	t.Helper()
	k := &keyBook{inside: []*widget.Button{smallButton("in A"), smallButton("in B")}, before: smallButton("before")}
	k.tabs = []*widget.TabBookTab{keyTab("A", k.inside[0]), keyTab("B", k.inside[1]),
		keyTab("C", widget.NewText(widget.TextOpts.TextLabel("nothing to focus")))}
	k.TabBook = widget.NewTabBook(widget.TabBookOpts.Tabs(k.tabs...))
	k.ui, k.drv = column(t, k.before, k.TabBook)
	k.ui.GamepadFocus = true
	k.drv.Pads = make([]uitest.Pad, 1)
	return k
}

// focus gives f the focus, as the UI's next update begins.
func (k *keyBook) focus(f widget.Focuser) {
	k.ui.SetFocusedWidget(f)
	k.drv.Frames(1)
}

// shoulder presses a gamepad's button b for a frame and lets go for another.
func (k *keyBook) shoulder(b ebiten.StandardGamepadButton) {
	k.drv.Pads[0].Buttons[b] = true
	k.drv.Frames(1)
	k.drv.Pads[0].Buttons[b] = false
	k.drv.Frames(1)
}

// chord presses key with mods held.
func (k *keyBook) chord(key ebiten.Key, mods ...ebiten.Key) {
	for _, m := range mods {
		k.drv.Keys[m] = true
	}
	k.drv.Key(key)
	for _, m := range mods {
		k.drv.Keys[m] = false
	}
}

// shown is the index of the tab shown.
func (k *keyBook) shown() int { return slices.Index(k.tabs, k.Tab()) }

// focused reports whether f holds the UI's focus.
func (k *keyBook) focused(f widget.Focuser) bool { return k.ui.GetFocusedWidget() == f }

// A gamepad's shoulder buttons turn the tab book holding the focus to the
// tab before or after, round, the focus staying in it: from a page's
// widget on the new page's first, or its tab's button when it has none;
// from a tab's button on the new tab's.
func TestTabBook_ShouldersTurnTabs(t *testing.T) {
	is := is.New(t)
	k := newKeyBook(t)
	k.focus(k.inside[0])
	lb, rb := ebiten.StandardGamepadButtonFrontTopLeft, ebiten.StandardGamepadButtonFrontTopRight

	k.shoulder(rb)
	is.Equal(k.shown(), 1)
	is.True(k.focused(k.inside[1]))
	k.shoulder(lb)
	is.Equal(k.shown(), 0)
	is.True(k.focused(k.inside[0]))
	k.shoulder(lb) // round to C, nothing in it to focus
	is.Equal(k.shown(), 2)
	is.True(k.focused(k.GetTabButton(k.tabs[2])))
	k.shoulder(rb) // round to A, from a tab's button
	is.Equal(k.shown(), 0)
	is.True(k.focused(k.GetTabButton(k.tabs[0])))
}

// Ctrl+Tab and Ctrl+PageDown turn to the tab after, Ctrl+Shift+Tab and
// Ctrl+PageUp to the one before; none moves the focus out, as Tab would.
func TestTabBook_KeysTurnTabs(t *testing.T) {
	is := is.New(t)
	k := newKeyBook(t)
	k.focus(k.inside[0])
	for i, s := range []struct {
		key   ebiten.Key
		mods  []ebiten.Key
		shown int
	}{
		{ebiten.KeyTab, []ebiten.Key{ebiten.KeyControl}, 1},
		{ebiten.KeyTab, []ebiten.Key{ebiten.KeyControl, ebiten.KeyShift}, 0},
		{ebiten.KeyPageDown, []ebiten.Key{ebiten.KeyControl}, 1},
		{ebiten.KeyPageUp, []ebiten.Key{ebiten.KeyControl}, 0},
	} {
		k.chord(s.key, s.mods...)
		is.Equal([]any{i, k.shown(), k.focused(k.inside[s.shown])}, []any{i, s.shown, true})
	}
}

// Only the tab book holding the focus turns: with the focus before it,
// Ctrl+Tab and a shoulder turn nothing, and the focus stays. Without
// GamepadFocus the shoulders turn nothing, the keys still do.
func TestTabBook_TurnsOnlyHoldingTheFocus(t *testing.T) {
	is := is.New(t)
	k := newKeyBook(t)
	k.focus(k.before)
	k.chord(ebiten.KeyTab, ebiten.KeyControl)
	k.shoulder(ebiten.StandardGamepadButtonFrontTopRight)
	is.Equal(k.shown(), 0)
	is.True(k.focused(k.before))

	k.ui.GamepadFocus = false
	k.focus(k.inside[0])
	k.shoulder(ebiten.StandardGamepadButtonFrontTopRight)
	is.Equal(k.shown(), 0)
	k.chord(ebiten.KeyTab, ebiten.KeyControl)
	is.Equal(k.shown(), 1)
}

// A turn passes over disabled tabs.
func TestTabBook_TurnSkipsDisabledTabs(t *testing.T) {
	is := is.New(t)
	k := newKeyBook(t)
	k.tabs[1].Disabled = true
	k.focus(k.inside[0])
	k.shoulder(ebiten.StandardGamepadButtonFrontTopRight)
	is.Equal(k.shown(), 2)
	k.shoulder(ebiten.StandardGamepadButtonFrontTopRight)
	is.Equal(k.shown(), 0)
}

// Of two tab books, one in the other's page, the inner one holding the
// focus turns, the outer one not.
func TestTabBook_InnerTabBookTurns(t *testing.T) {
	is := is.New(t)
	inner := []*widget.Button{smallButton("x"), smallButton("y")}
	innerTabs := []*widget.TabBookTab{keyTab("X", inner[0]), keyTab("Y", inner[1])}
	in := widget.NewTabBook(widget.TabBookOpts.Tabs(innerTabs...))
	outer := widget.NewTabBook(widget.TabBookOpts.Tabs(keyTab("Outer 1", in), keyTab("Outer 2", smallButton("z"))))
	ui, drv := column(t, outer)
	ui.SetFocusedWidget(inner[0])
	drv.Frames(1)
	drv.Keys[ebiten.KeyControl] = true
	drv.Key(ebiten.KeyTab)
	is.Equal(in.Tab(), innerTabs[1])
	is.Equal(outer.Tab(), outer.Tabs()[0])
	is.True(ui.GetFocusedWidget() == inner[1])
}

// Rebound, the tabs turn by their commands' keys, and Ctrl+Tab and the
// shoulders turn them no more (Ctrl+Tab moves the focus on, as Tab).
func TestTabBook_TabsRebound(t *testing.T) {
	is := is.New(t)
	k := newKeyBook(t)
	b := input.DefaultBindings()
	b[input.CommandNextTab] = []input.Binding{input.Key(ebiten.KeyN)}
	b[input.CommandPreviousTab] = []input.Binding{input.Key(ebiten.KeyP).With(input.ModCtrl)}
	k.ui.Bindings = &b
	k.focus(k.inside[0])
	k.chord(ebiten.KeyTab, ebiten.KeyControl)
	k.focus(k.inside[0])
	k.shoulder(ebiten.StandardGamepadButtonFrontTopRight)
	is.Equal(k.shown(), 0)
	k.chord(ebiten.KeyN)
	is.Equal(k.shown(), 1)
	k.focus(k.inside[1])
	k.chord(ebiten.KeyP)
	is.Equal(k.shown(), 1) // its modifier needed
	k.chord(ebiten.KeyP, ebiten.KeyControl)
	is.Equal(k.shown(), 0)
}
