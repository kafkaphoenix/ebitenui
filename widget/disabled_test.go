package widget_test

import (
	img "image"
	"testing"

	"github.com/ebitenui/ebitenui/input"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/matryer/is"
)

// A widget in a disabled one is disabled with it, at once: a container's
// children, a list's and a text area's views and scrollbars, a button's
// text, a scroll container's content. Enabled again, each is as it was:
// one the game disabled itself stays disabled, through the updates.
func TestWidget_DisabledWithWhatHoldsIt(t *testing.T) {
	is := is.New(t)
	m := newControl()
	c := widget.NewContainer()
	c.AddChild(m)
	l := widget.NewList(widget.ListOpts.Entries([]any{"a"}), widget.ListOpts.EntryLabelFunc(func(e any) string { return e.(string) }))
	ta := widget.NewTextArea(widget.TextAreaOpts.Text("text"), widget.TextAreaOpts.VerticalScrollbar(widget.ScrollbarAlways),
		widget.TextAreaOpts.HorizontalScrollbar(widget.ScrollbarAlways))
	b := widget.NewButton(widget.ButtonOpts.Text("OK", nil, nil))
	inside := widget.NewContainer()
	sc := widget.NewScrollContainer(widget.ScrollContainerOpts.Content(inside))
	ui, _ := column(t, c, l, ta, b, sc)
	for _, p := range []struct {
		name         string
		holder, part *widget.Widget
	}{
		{"a container's child", c.GetWidget(), m.widget},
		{"a list's view", l.GetWidget(), l.ScrollContainer().GetWidget()},
		{"a list's scrollbar", l.GetWidget(), l.VSlider().GetWidget()},
		{"a text area's view", ta.GetWidget(), ta.ScrollContainer().GetWidget()},
		{"a text area's scrollbar", ta.GetWidget(), ta.HSlider().GetWidget()},
		{"a button's text", b.GetWidget(), b.Text().GetWidget()},
		{"a scroll container's content", sc.GetWidget(), inside.GetWidget()},
	} {
		p.holder.Disabled = true
		is.True(p.part.IsDisabled()) // disabled with what holds it
		p.holder.Disabled = false
		is.True(!p.part.IsDisabled()) // enabled with it
		p.part.Disabled = true
		p.holder.Disabled = true
		ui.Update()
		p.holder.Disabled = false
		ui.Update()
		is.True(p.part.IsDisabled()) // the game's own stays
		p.part.Disabled = false
	}
}

// A disabled widget shows no cursor shape of its own, hovered or pressed;
// enabled, it does.
func TestWidget_DisabledShowsNoCursorShape(t *testing.T) {
	is := is.New(t)
	b := widget.NewButton(widget.ButtonOpts.TextLabel("Play"), widget.ButtonOpts.WidgetOpts(
		widget.WidgetOpts.CursorHovered(input.CursorPointer), widget.WidgetOpts.CursorPressed(input.CursorPointer)))
	ui, drv := column(t, b)
	shapes := func() (hovered, pressed string) {
		drv.Cursor = center(b.GetWidget().Rect)
		drv.Frames(1)
		hovered = ui.Input().CursorShape()
		drv.Mouse[ebiten.MouseButtonLeft] = true
		drv.Frames(1)
		pressed = ui.Input().CursorShape()
		drv.Mouse[ebiten.MouseButtonLeft] = false
		drv.Cursor = img.Pt(630, 470)
		drv.Frames(2)
		return hovered, pressed
	}
	h, p := shapes()
	is.Equal([]string{h, p}, []string{input.CursorPointer, input.CursorPointer})
	b.GetWidget().Disabled = true
	h, p = shapes()
	is.Equal([]string{h, p}, []string{input.CursorDefault, input.CursorDefault})

	b.GetWidget().Disabled = false // disabled as it is pressed
	drv.Press(center(b.GetWidget().Rect))
	b.GetWidget().Disabled = true
	drv.Frames(1)
	is.Equal(ui.Input().CursorShape(), input.CursorDefault)
}

// A disabled text's links take no pointer: no cursor shape, link events or
// clicks; enabled, they do.
func TestText_DisabledLinksTakeNoPointer(t *testing.T) {
	is := is.New(t)
	var told []string
	note := func(what string) widget.LinkHandlerFunc {
		return func(*widget.LinkEventArgs) { told = append(told, what) }
	}
	tw := widget.NewText(widget.TextOpts.TextLabel("[link=home]there[/link]"), widget.TextOpts.ProcessBBCode(true),
		widget.TextOpts.LinkCursorEnteredHandler(note("entered")), widget.TextOpts.LinkCursorExitedHandler(note("exited")),
		widget.TextOpts.LinkClickedHandler(note("clicked")))
	ui, drv := column(t, tw)
	use := func() (shape string) {
		r := tw.GetWidget().Rect
		on := img.Pt(r.Min.X+5, r.Min.Y+r.Dy()/2)
		drv.Cursor = on
		drv.Frames(1)
		shape = ui.Input().CursorShape()
		drv.Click(on)
		drv.Cursor = img.Pt(630, 470)
		drv.Frames(1)
		return shape
	}
	is.Equal(use(), input.CursorPointer)
	is.Equal(told, []string{"entered", "clicked", "exited"})
	told = nil
	tw.GetWidget().Disabled = true
	is.Equal(use(), input.CursorDefault)
	is.Equal(told, []string(nil))
}
