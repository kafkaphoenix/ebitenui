package widget_test

import (
	"fmt"
	"image"
	"testing"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/input"
	"github.com/ebitenui/ebitenui/themes"
	"github.com/ebitenui/ebitenui/uitest"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/matryer/is"
)

// inBox puts w in a container of the dark theme's UI on a 640 by 480
// screen, drawn once; hide hides the container, keeping its room, so w
// stays under the pointer, or shows it again.
func inBox(t *testing.T, w widget.PreferredSizeLocateableWidget) (*ebitenui.UI, *uitest.Driver, func(bool)) {
	t.Helper()
	box := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout(
		widget.RowLayoutOpts.Direction(widget.DirectionVertical))))
	box.AddChild(w)
	root := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout()))
	root.AddChild(box)
	ui := &ebitenui.UI{Container: root, PrimaryTheme: themes.GetBasicDarkTheme(), KeyFocus: true}
	drv := uitest.New(t, 640, 480, ui.Update, ui.Draw)
	drv.Frames(1)
	return ui, drv, func(hidden bool) {
		v := widget.VisibilityShow
		if hidden {
			v = widget.VisibilityHideBlocking
		}
		box.GetWidget().SetVisibility(v)
		drv.Frames(1)
	}
}

// dragAcross presses at from, moves to to over 10 updates and lets go there.
func dragAcross(drv *uitest.Driver, from, to image.Point) {
	drv.Cursor = from
	drv.Mouse[ebiten.MouseButtonLeft] = true
	drv.Frames(1)
	for i := 1; i <= 10; i++ {
		drv.Cursor = from.Add(to.Sub(from).Mul(i).Div(10))
		drv.Frames(1)
	}
	drv.Mouse[ebiten.MouseButtonLeft] = false
	drv.Frames(1)
}

// pointerAct is what the pointer does on a widget, reporting whether the
// widget acted.
type pointerAct func(*ebitenui.UI, *uitest.Driver) bool

// A hidden widget takes no pointer: a click on a hidden table's header
// sorts nothing, its column's edge sets no cursor, a hidden text's link
// is not hovered or clicked, and a hidden scroll container doesn't scroll
// by a drag. Shown again, the same pointer acts on each.
func TestHiddenWidgets_TakeNoPointer(t *testing.T) {
	for _, c := range []struct {
		name string
		// build returns the widget and what the pointer does on it.
		build func() (widget.PreferredSizeLocateableWidget, pointerAct)
	}{
		{"table sorts", func() (widget.PreferredSizeLocateableWidget, pointerAct) {
			tb := widget.NewTable(widget.TableOpts.Columns(bodyColumns...), widget.TableOpts.Rows(bodies()),
				widget.TableOpts.WidgetOpts(widget.WidgetOpts.MinSize(400, 150)))
			return tb, func(_ *ebitenui.UI, drv *uitest.Driver) bool {
				drv.ClickIn(tb.Header().CellRect(0))
				return len(tb.SortedBy()) > 0
			}
		}},
		{"table edge cursor", func() (widget.PreferredSizeLocateableWidget, pointerAct) {
			tb := widget.NewTable(widget.TableOpts.Columns(bodyColumns...), widget.TableOpts.Rows(bodies()),
				widget.TableOpts.WidgetOpts(widget.WidgetOpts.MinSize(400, 150)))
			return tb, func(ui *ebitenui.UI, drv *uitest.Driver) bool {
				r := tb.Header().CellRect(0)
				drv.Cursor = image.Pt(r.Max.X-1, r.Min.Y+r.Dy()/2)
				drv.Frames(1)
				return ui.Input().CursorShape() != input.CursorDefault
			}
		}},
		{"text link", func() (widget.PreferredSizeLocateableWidget, pointerAct) {
			clicked := 0
			tw := widget.NewText(widget.TextOpts.Text("[link=home]there and back again[/link]", nil, nil),
				widget.TextOpts.ProcessBBCode(true),
				widget.TextOpts.LinkClickedHandler(func(*widget.LinkEventArgs) { clicked++ }))
			return tw, func(ui *ebitenui.UI, drv *uitest.Driver) bool {
				r := tw.GetWidget().Rect
				at := image.Pt(r.Min.X+10, r.Min.Y+r.Dy()/2)
				drv.Cursor = at
				drv.Frames(1)
				pointer := ui.Input().CursorShape() == input.CursorPointer
				drv.Click(at)
				return pointer || clicked > 0
			}
		}},
		{"scroll container drag", func() (widget.PreferredSizeLocateableWidget, pointerAct) {
			content := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout(
				widget.RowLayoutOpts.Direction(widget.DirectionVertical))))
			for i := range 20 {
				content.AddChild(widget.NewText(widget.TextOpts.Text(fmt.Sprint("Row ", i), nil, nil)))
			}
			sc := widget.NewScrollContainer(widget.ScrollContainerOpts.Content(content), widget.ScrollContainerOpts.DragToScroll(),
				widget.ScrollContainerOpts.WidgetOpts(widget.WidgetOpts.MinSize(200, 100),
					widget.WidgetOpts.LayoutData(widget.RowLayoutData{MaxHeight: 100})))
			return sc, func(_ *ebitenui.UI, drv *uitest.Driver) bool {
				sc.ScrollTop = 0
				r := sc.ViewRect()
				c := image.Pt(r.Min.X+r.Dx()/2, r.Max.Y-10)
				dragAcross(drv, c, c.Sub(image.Pt(0, 60)))
				return sc.ScrollTop > 0
			}
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			is := is.New(t)
			w, act := c.build()
			ui, drv, hide := inBox(t, w)
			hide(true)
			is.True(!act(ui, drv)) // hidden: nothing
			hide(false)
			is.True(act(ui, drv)) // shown: the same pointer acts
		})
	}
}

// A scroll container hidden as it glides on after a drag stops there.
func TestScrollContainer_HiddenStopsGliding(t *testing.T) {
	is := is.New(t)
	content := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout(
		widget.RowLayoutOpts.Direction(widget.DirectionVertical))))
	for i := range 40 {
		content.AddChild(widget.NewText(widget.TextOpts.Text(fmt.Sprint("Row ", i), nil, nil)))
	}
	sc := widget.NewScrollContainer(widget.ScrollContainerOpts.Content(content), widget.ScrollContainerOpts.DragToScroll(),
		widget.ScrollContainerOpts.WidgetOpts(widget.WidgetOpts.MinSize(200, 100),
			widget.WidgetOpts.LayoutData(widget.RowLayoutData{MaxHeight: 100})))
	ui, drv, hide := inBox(t, sc)
	r := sc.ViewRect()
	c := image.Pt(r.Min.X+r.Dx()/2, r.Max.Y-10)
	dragAcross(drv, c, c.Sub(image.Pt(0, 60))) // let go moving: it glides on
	hide(true)
	ui.Changed()
	at := sc.ScrollTop
	drv.Frames(30)
	is.Equal(sc.ScrollTop, at) // stopped
	is.True(!ui.Changed())     // nothing to draw
	hide(false)
	drv.Frames(30)
	is.Equal(sc.ScrollTop, at) // and doesn't go on once shown
}

// A press on a table's header that the table is hidden before letting go
// of sorts nothing, as it is let go or once the table shows again.
func TestTable_HiddenForgetsAPress(t *testing.T) {
	is := is.New(t)
	tb := widget.NewTable(widget.TableOpts.Columns(bodyColumns...), widget.TableOpts.Rows(bodies()),
		widget.TableOpts.WidgetOpts(widget.WidgetOpts.MinSize(400, 150)))
	_, drv, hide := inBox(t, tb)
	r := tb.Header().CellRect(0)
	drv.Cursor = image.Pt(r.Min.X+r.Dx()/2, r.Min.Y+r.Dy()/2)
	drv.Mouse[ebiten.MouseButtonLeft] = true
	drv.Frames(1)
	hide(true)
	drv.Mouse[ebiten.MouseButtonLeft] = false
	hide(false)
	drv.Frames(2)
	is.Equal(len(tb.SortedBy()), 0)
}
