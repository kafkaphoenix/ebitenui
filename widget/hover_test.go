package widget_test

import (
	"image"
	"image/color"
	"testing"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/input"
	"github.com/ebitenui/ebitenui/uitest"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/matryer/is"
)

// bare puts w in a UI whose theme gives only a face, so w shows only the
// looks its options give, on a 640 by 480 screen drawn once, with the
// focus nowhere.
func bare(t *testing.T, w widget.PreferredSizeLocateableWidget) *uitest.Driver {
	t.Helper()
	root := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout()))
	root.AddChild(w)
	ui := &ebitenui.UI{Container: root, PrimaryTheme: &widget.Theme{DefaultFace: loadFont(t)}}
	drv := uitest.New(t, 640, 480, ui.Update, ui.Draw)
	drv.Frames(1)
	return drv
}

// A widget shows its hover look only while enabled: disabled, with no
// disabled look of its own, it shows its idle one under the pointer; then
// enabled there, its hover look, without the pointer moving.
func TestWidgets_HoverLookOnlyWhileEnabled(t *testing.T) {
	idle, hover := newNineSliceEmpty(t), newNineSliceEmpty(t)
	idleFace, hoverFace := ebiten.NewImage(40, 40), ebiten.NewImage(40, 40)
	size := widget.WidgetOpts.MinSize(60, 40)
	for _, c := range []struct {
		name        string
		make        func() (w widget.PreferredSizeLocateableWidget, look func() any)
		idle, hover any
	}{
		{"button", func() (widget.PreferredSizeLocateableWidget, func() any) {
			b := widget.NewButton(widget.ButtonOpts.Image(&widget.ButtonImage{Idle: idle, Hover: hover, Pressed: idle}), widget.ButtonOpts.WidgetOpts(size))
			return b, func() any { return b.ImageShown() }
		}, idle, hover},
		{"checkbox", func() (widget.PreferredSizeLocateableWidget, func() any) {
			c := widget.NewCheckbox(widget.CheckboxOpts.Image(&widget.CheckboxImage{Unchecked: idle, UncheckedHovered: hover, Checked: idle}),
				widget.CheckboxOpts.WidgetOpts(size))
			return c, func() any { return c.CurrentImage() }
		}, idle, hover},
		{"slider", func() (widget.PreferredSizeLocateableWidget, func() any) {
			s := widget.NewSlider(widget.SliderOpts.Images(&widget.SliderTrackImage{Idle: idle, Hover: hover},
				&widget.ButtonImage{Idle: newNineSliceEmpty(t), Pressed: newNineSliceEmpty(t)}), widget.SliderOpts.WidgetOpts(size))
			return s, func() any { return s.TrackShown() }
		}, idle, hover},
		{"knob", func() (widget.PreferredSizeLocateableWidget, func() any) {
			k := widget.NewKnob(widget.KnobOpts.Params(&widget.KnobParams{Face: &widget.KnobImage{Idle: idleFace, Hover: hoverFace}}),
				widget.KnobOpts.WidgetOpts(size))
			return k, func() any { face, _ := k.Drawn(); return face }
		}, idleFace, hoverFace},
		{"text input", func() (widget.PreferredSizeLocateableWidget, func() any) {
			ti := widget.NewTextInput(widget.TextInputOpts.Image(&widget.TextInputImage{Idle: idle, Hover: hover}),
				widget.TextInputOpts.Color(&widget.TextInputColor{Idle: color.White, Hover: color.Black}), widget.TextInputOpts.WidgetOpts(size))
			return ti, func() any { return ti.StateImage() }
		}, idle, hover},
	} {
		t.Run(c.name, func(t *testing.T) {
			is := is.New(t)
			w, look := c.make()
			w.GetWidget().Disabled = true
			drv := bare(t, w)
			drv.Cursor = center(w.GetWidget().Rect)
			drv.Frames(2)
			is.True(look() == c.idle) // disabled: idle, not hovered
			w.GetWidget().Disabled = false
			drv.Frames(2)
			is.True(look() == c.hover) // enabled under the pointer
		})
	}
}

// A disabled text input with no disabled color shows its idle one, not its
// hover one, under the pointer.
func TestTextInput_DisabledColorUnderThePointer(t *testing.T) {
	is := is.New(t)
	ti := widget.NewTextInput(widget.TextInputOpts.Color(&widget.TextInputColor{Idle: color.White, Hover: color.Black}),
		widget.TextInputOpts.WidgetOpts(widget.WidgetOpts.MinSize(100, 30)))
	ti.SetText("a")
	drv := bare(t, ti)
	drv.Cursor = center(ti.GetWidget().Rect)
	drv.Frames(2)
	is.Equal(ti.Text().ComputedParams().Color, color.Black) // hovered
	ti.GetWidget().Disabled = true
	drv.Frames(2)
	is.Equal(ti.Text().ComputedParams().Color, color.White)
}

// A button's and a text input's own hover events tell of the pointer on
// them while they are enabled: entering, as the pointer comes on or as it
// is enabled under it; moving; leaving, as the pointer goes or as it is
// disabled under it. Nothing while disabled.
func TestWidgets_HoverEventsOnlyWhileEnabled(t *testing.T) {
	for _, c := range []struct {
		name string
		make func(tell func(string)) widget.PreferredSizeLocateableWidget
	}{
		{"button", func(tell func(string)) widget.PreferredSizeLocateableWidget {
			n := newNineSliceEmpty(t)
			on := func(what string) widget.ButtonCursorHoverHandlerFunc {
				return func(*widget.ButtonHoverEventArgs) { tell(what) }
			}
			return widget.NewButton(widget.ButtonOpts.Image(&widget.ButtonImage{Idle: n, Pressed: n}),
				widget.ButtonOpts.WidgetOpts(widget.WidgetOpts.MinSize(60, 40)),
				widget.ButtonOpts.CursorEnteredHandler(on("entered")), widget.ButtonOpts.CursorMovedHandler(on("moved")),
				widget.ButtonOpts.CursorExitedHandler(on("exited")))
		}},
		{"text input", func(tell func(string)) widget.PreferredSizeLocateableWidget {
			on := func(what string) widget.TextInputCursorHoverHandlerFunc {
				return func(*widget.TextInputHoverEventArgs) { tell(what) }
			}
			return widget.NewTextInput(widget.TextInputOpts.Color(&widget.TextInputColor{Idle: color.White}),
				widget.TextInputOpts.WidgetOpts(widget.WidgetOpts.MinSize(60, 40)),
				widget.TextInputOpts.CursorEnteredHandler(on("entered")), widget.TextInputOpts.CursorMovedHandler(on("moved")),
				widget.TextInputOpts.CursorExitedHandler(on("exited")))
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			is := is.New(t)
			var told []string
			w := c.make(func(what string) { told = append(told, what) })
			w.GetWidget().Disabled = true
			drv := bare(t, w)
			at := func(dx int) image.Point { return center(w.GetWidget().Rect).Add(image.Pt(dx, 0)) }
			off := image.Pt(600, 400)
			step := func(p image.Point, disabled bool) []string {
				told = nil
				drv.Cursor = p
				w.GetWidget().Disabled = disabled
				drv.Frames(1)
				return told
			}
			is.Equal(step(at(0), true), nil)                  // on it, disabled
			is.Equal(step(at(1), true), nil)                  // moving on it, disabled
			is.Equal(step(at(1), false), []string{"entered"}) // enabled under it
			is.Equal(step(at(2), false), []string{"moved"})
			is.Equal(step(at(2), true), []string{"exited"}) // disabled under it
			is.Equal(step(at(3), true), nil)
			is.Equal(step(off, true), nil) // off it, told of already
			is.Equal(step(off, false), nil)
			is.Equal(step(at(0), false), []string{"entered"})
			is.Equal(step(off, false), []string{"exited"})
		})
	}
}

// Held, the pointer pressed on a widget shows its CursorPressed shape only
// while over it, and moving over it is no CursorMoveEvent and shows no
// CursorHovered: a press's drag is no hover. Let go, a move is one.
func TestWidget_HeldPointerIsNoHover(t *testing.T) {
	is := is.New(t)
	moves := 0
	b := widget.NewButton(widget.ButtonOpts.TextLabel("Play"), widget.ButtonOpts.WidgetOpts(
		widget.WidgetOpts.CursorHovered(input.CursorPointer), widget.WidgetOpts.CursorPressed(input.CursorMove),
		widget.WidgetOpts.CursorMoveHandler(func(*widget.CursorMoveEventArgs) { moves++ })))
	ui, drv := column(t, b)
	on := b.GetWidget().Rect.Min.Add(image.Pt(5, 5))
	drv.Cursor = on
	drv.Frames(1)
	drv.Mouse[ebiten.MouseButtonLeft] = true
	drv.Frames(1)
	is.Equal(ui.Input().CursorShape(), input.CursorMove)
	drv.Cursor = on.Add(image.Pt(3, 0))
	drv.Frames(1)
	is.Equal(moves, 0)
	is.Equal(ui.Input().CursorShape(), input.CursorMove)
	drv.Cursor = image.Pt(630, 470) // off it, still held
	drv.Frames(1)
	is.Equal(ui.Input().CursorShape(), input.CursorDefault)

	drv.Cursor, drv.Mouse[ebiten.MouseButtonLeft] = on, false
	drv.Frames(1)
	drv.Cursor = on.Add(image.Pt(3, 0))
	drv.Frames(1)
	is.Equal(moves, 1)
	is.Equal(ui.Input().CursorShape(), input.CursorPointer)
}
