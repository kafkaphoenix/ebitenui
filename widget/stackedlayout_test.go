package widget_test

import (
	img "image"
	"testing"

	"github.com/ebitenui/ebitenui/widget"
	"github.com/matryer/is"
)

// A stacked layout gives each child the container's whole area inside its
// padding, and prefers its largest child's size and the padding; a child
// left out takes no room and is not placed; with no children it prefers
// the padding alone.
func TestStackedLayout_StacksInsideItsPadding(t *testing.T) {
	is := is.New(t)
	sized := func(w, h int) *widget.Container {
		return widget.NewContainer(widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.MinSize(w, h)))
	}
	pad := &widget.Insets{Left: 5, Top: 6, Right: 7, Bottom: 8}
	stacked := func() *widget.Container {
		return widget.NewContainer(widget.ContainerOpts.Layout(widget.NewStackedLayout(widget.StackedLayoutOpts.Padding(pad))))
	}

	wide, tall, out := sized(40, 10), sized(20, 30), sized(100, 100)
	out.GetWidget().SetVisibility(widget.VisibilityNone)
	c := stacked()
	c.AddChild(wide, tall, out)
	w, h := c.PreferredSize()
	is.Equal([]int{w, h}, []int{40 + 12, 30 + 14})

	c.SetLocation(img.Rect(100, 50, 200, 120))
	render(c, t)
	inside := img.Rect(105, 56, 193, 112)
	is.Equal(wide.GetWidget().Rect, inside)
	is.Equal(tall.GetWidget().Rect, inside)
	is.Equal(out.GetWidget().Rect, img.Rectangle{}) // not placed

	empty := stacked()
	w, h = empty.PreferredSize()
	is.Equal([]int{w, h}, []int{12, 14})
	empty.SetLocation(img.Rect(0, 0, 50, 50))
	render(empty, t) // nothing to place
}
