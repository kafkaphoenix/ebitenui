package ebitenui_test

import (
	"image"
	"testing"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/themes"
	"github.com/ebitenui/ebitenui/uitest"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/matryer/is"
)

// As Tab, the arrows or a gamepad move through the interface, the
// pointer's hover goes, so only the focus shows, until the mouse moves.
func TestUI_NavigationHidesTheHover(t *testing.T) {
	is := is.New(t)
	buttons := make([]*widget.Button, 0, 2)
	hovered := map[*widget.Button]bool{}
	root := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout()))
	for range 2 {
		var b *widget.Button
		b = widget.NewButton(widget.ButtonOpts.WidgetOpts(widget.WidgetOpts.MinSize(60, 30),
			widget.WidgetOpts.CursorEnterHandler(func(*widget.CursorEnterEventArgs) { hovered[b] = true }),
			widget.WidgetOpts.CursorExitHandler(func(*widget.CursorExitEventArgs) { hovered[b] = false })))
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
