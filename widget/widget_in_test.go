package widget_test

import (
	img "image"
	"testing"

	"github.com/ebitenui/ebitenui/widget"
	"github.com/matryer/is"
)

// rightHalf is the mask of a widget w by h pixels leaving in its right
// half only.
func rightHalf(w, h int) []byte {
	m := make([]byte, w*h)
	for y := range h {
		for x := w / 2; x < w; x++ {
			m[y*w+x] = 255
		}
	}
	return m
}

// The pointer on a pixel a widget's mask leaves out is off the widget: no
// tooltip shows for it there, and a press there takes the focus from it.
func TestWidget_MaskedOutIsOff(t *testing.T) {
	t.Run("tooltip", func(t *testing.T) {
		is := is.New(t)
		tip := textTip("Tip")
		ui, drv := tipUI(t, tip, img.Rect(20, 20, 120, 60))
		ui.Container.Children()[0].GetWidget().SetMask(rightHalf(100, 40))
		drv.Cursor = img.Pt(40, 40) // left: masked out
		drv.Frames(2)
		is.True(!ui.IsWindowOpen(tip.Window()))
		drv.Cursor = img.Pt(100, 40)
		drv.Frames(2)
		is.True(ui.IsWindowOpen(tip.Window()))
	})
	t.Run("focus", func(t *testing.T) {
		is := is.New(t)
		cb := widget.NewCheckbox(widget.CheckboxOpts.WidgetOpts(widget.WidgetOpts.MinSize(100, 40)))
		ui, drv := inTheme(t, cb)
		r := cb.GetWidget().Rect
		cb.GetWidget().SetMask(rightHalf(r.Dx(), r.Dy()))
		drv.Cursor = img.Pt(600, 400)
		for _, c := range []struct {
			at      img.Point
			focused bool
		}{{img.Pt(r.Min.X+5, r.Min.Y+5), false}, {img.Pt(r.Max.X-5, r.Min.Y+5), true}} {
			ui.SetFocusedWidget(cb)
			drv.Frames(1)
			drv.Press(c.at)
			drv.Release()
			is.Equal(ui.GetFocusedWidget() == cb, c.focused)
		}
	})
}

// A container's WidgetAt is the widget shown at a point: the topmost of
// its children shown there, past pixels a mask leaves out, or within a
// child container or flip book the one shown there, or the container
// itself; nil off it.
func TestContainer_WidgetAt(t *testing.T) {
	text := func(r img.Rectangle) *widget.Text {
		x := widget.NewText(widget.TextOpts.TextLabel("x"))
		x.SetLocation(r)
		return x
	}
	root, inner, book := widget.NewContainer(), widget.NewContainer(), widget.NewFlipBook()
	under, over := text(img.Rect(0, 0, 40, 40)), text(img.Rect(20, 0, 60, 40))
	hidden, masked := text(img.Rect(60, 0, 100, 40)), text(img.Rect(100, 0, 140, 40))
	hidden.GetWidget().SetVisibility(widget.VisibilityHide)
	masked.GetWidget().SetMask(rightHalf(40, 40))
	deep, page := text(img.Rect(150, 0, 170, 40)), text(img.Rect(210, 0, 230, 40))
	inner.AddChild(deep)
	book.SetPage(page)
	root.AddChild(under, over, hidden, masked, inner, book)
	root.SetLocation(img.Rect(0, 0, 300, 100))
	inner.SetLocation(img.Rect(140, 0, 200, 40))
	book.SetLocation(img.Rect(200, 0, 260, 40))
	page.SetLocation(img.Rect(210, 0, 230, 40)) // as its layout would
	for _, c := range []struct {
		name string
		at   img.Point
		want widget.HasWidget
	}{
		{"off it", img.Pt(400, 10), nil},
		{"one alone", img.Pt(10, 10), under},
		{"overlapping: the top", img.Pt(30, 10), over},
		{"hidden", img.Pt(80, 10), root},
		{"masked out", img.Pt(110, 10), root},
		{"masked in", img.Pt(130, 10), masked},
		{"in a container", img.Pt(160, 10), deep},
		{"a container, off its children", img.Pt(145, 10), inner},
		{"on a page", img.Pt(220, 10), page},
		{"a flip book, off its page", img.Pt(250, 10), book},
	} {
		if got := root.WidgetAt(c.at.X, c.at.Y); got != c.want {
			t.Errorf("%s: %T, want %T", c.name, got, c.want)
		}
	}
}
