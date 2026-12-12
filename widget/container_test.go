package widget_test

import (
	"image"
	"runtime"
	"testing"
	"weak"

	"github.com/ebitenui/ebitenui/event"
	"github.com/ebitenui/ebitenui/widget"

	"github.com/ebitenui/ebitenui/input"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/matryer/is"
)

// control is a widget 50 pixels square that counts how often it is drawn
// and sets its input layers up, and runs onRender as it is drawn.
type control struct {
	widget   *widget.Widget
	renders  int
	setups   int
	onRender func()
}

func newControl() *control { return &control{widget: widget.NewWidget()} }

func (c *control) GetWidget() *widget.Widget     { return c.widget }
func (c *control) PreferredSize() (int, int)     { return 50, 50 }
func (c *control) SetLocation(_ image.Rectangle) {}
func (c *control) Validate()                     {}

func (c *control) Render(_ *ebiten.Image) {
	c.renders++
	if c.onRender != nil {
		c.onRender()
	}
}

func (c *control) SetupInputLayer(_ *input.Layers) { c.setups++ }

// A container passes its draw and its input layers' setup on to each
// child, once.
func TestContainer_PassesOnToItsChildren(t *testing.T) {
	is := is.New(t)

	m := newControl()
	c := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout()))
	c.AddChild(m)

	render(c, t)
	var layers input.Layers
	c.SetupInputLayer(&layers)

	is.Equal([]int{m.renders, m.setups}, []int{1, 1})
}

func TestContainer_Replace(t *testing.T) {
	c := widget.NewContainer()
	m1, m2, m3 := newControl(), newControl(), newControl()

	c.AddChild(m1, m2, m3)

	if len(c.ChildrenForTest()) != 3 {
		t.Fatalf("expected 3 children, got %d", len(c.ChildrenForTest()))
	}

	replaced := newControl()

	c.ReplaceChild(m2, replaced)

	if len(c.ChildrenForTest()) != 3 {
		t.Fatalf("expected 3 children, got %d", len(c.ChildrenForTest()))
	}

	if c.ChildrenForTest()[0] != m1 {
		t.Fatalf("expected original child at index 0")
	}

	if c.ChildrenForTest()[1] != replaced {
		t.Fatalf("expected replaced child at index 1")
	}

	if c.ChildrenForTest()[2] != m3 {
		t.Fatalf("expected original child at index 2")
	}
}

// A widget taken out of its container passes its events on to it no more,
// nor keeps it: the container goes once nothing else holds it.
func TestContainer_AChildTakenOutKeepsNothingOfIt(t *testing.T) {
	is := is.New(t)
	child := widget.NewContainer()
	told := 0
	gone := func() weak.Pointer[widget.Container] { // the container's last reference the child's, if any
		c := widget.NewContainer()
		c.AddChild(child)
		c.GetWidget().FocusEvent.AddHandler(func(any) { told++ })
		event.ExecuteDeferred()
		c.RemoveChild(child)
		return weak.Make(c)
	}()
	child.GetWidget().FireFocusEvent(nil, false, image.Point{})
	event.ExecuteDeferred()
	is.Equal(told, 0)

	runtime.GC()
	is.True(gone.Value() == nil)
	runtime.KeepAlive(child)
}
