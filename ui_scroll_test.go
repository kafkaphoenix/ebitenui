package ebitenui_test

import (
	"testing"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/themes"
	"github.com/ebitenui/ebitenui/uitest"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/matryer/is"
)

// paneUI returns a UI, GamepadFocus on or not, with a scroll pane, its view
// 100 pixels tall, over 30 buttons 20 pixels tall (500 to scroll), the
// first focused, drawn once.
func paneUI(t *testing.T, gamepad bool) (*ebitenui.UI, *widget.ScrollPane, *widget.Button, *uitest.Driver) {
	t.Helper()
	column := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout(widget.RowLayoutOpts.Direction(widget.DirectionVertical))))
	var first *widget.Button
	for range 30 {
		b := widget.NewButton(widget.ButtonOpts.WidgetOpts(widget.WidgetOpts.MinSize(100, 20)))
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
	page := func(k ebiten.Key) {
		drv.Keys[k] = true
		drv.Frames(1)
		drv.Keys[k] = false
		drv.Frames(1)
	}
	page(ebiten.KeyPageDown)
	is.Equal(scrolled(pane), 100.0)
	page(ebiten.KeyPageDown)
	is.Equal(scrolled(pane), 200.0)
	page(ebiten.KeyPageUp)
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
	stick := &drv.Pads[0].Axes[ebiten.StandardGamepadAxisRightStickVertical]
	*stick = 0.1 // drift
	drv.Frames(5)
	is.Equal(scrolled(pane), 0.0)
	*stick = 1
	drv.Frames(5)
	full := scrolled(pane)
	is.True(full > 0)
	*stick = -1
	drv.Frames(5)
	is.True(scrolled(pane) < 1e-9) // back up as far
	*stick = 0.5
	drv.Frames(5)
	is.True(scrolled(pane) > 0 && scrolled(pane) < full) // slower

	_, off, _, d := paneUI(t, false)
	d.Pads[0].Axes[ebiten.StandardGamepadAxisRightStickVertical] = 1
	d.Frames(5)
	is.Equal(scrolled(off), 0.0)
}
