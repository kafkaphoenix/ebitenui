package widget_test

import (
	"image"
	"runtime"
	"testing"
	"weak"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/themes"
	"github.com/ebitenui/ebitenui/uitest"
	"github.com/ebitenui/ebitenui/widget"

	"github.com/ebitenui/ebitenui/input"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/matryer/is"
)

// control is a widget 50 pixels square that counts how often it is
// validated, is drawn and sets its input layers up, and runs onRender as it
// is drawn.
type control struct {
	widget    *widget.Widget
	validates int
	renders   int
	setups    int
	onRender  func()
}

func newControl() *control { return &control{widget: widget.NewWidget()} }

func (c *control) GetWidget() *widget.Widget     { return c.widget }
func (c *control) PreferredSize() (int, int)     { return 50, 50 }
func (c *control) SetLocation(_ image.Rectangle) {}
func (c *control) Validate()                     { c.validates++ }

func (c *control) Render(_ *ebiten.Image) {
	c.renders++
	if c.onRender != nil {
		c.onRender()
	}
}

func (c *control) SetupInputLayer(_ *input.Layers) { c.setups++ }

// A container validates its children as it is validated, which its UI does
// before laying it out, and a child added after as it joins.
func TestContainer_ValidatesItsChildren(t *testing.T) {
	is := is.New(t)
	c, before, after := widget.NewContainer(), newControl(), newControl()
	c.AddChild(before)
	is.Equal(before.validates, 0)
	c.Validate()
	is.Equal(before.validates, 1)
	c.AddChild(after)
	is.Equal(after.validates, 1)
}

// A container keeps no child taken out of it, the last one too.
func TestContainer_KeepsNoChildTakenOut(t *testing.T) {
	is := is.New(t)
	c := widget.NewContainer()
	c.AddChild(newControl())
	gone := func() weak.Pointer[control] {
		last := newControl()
		c.AddChild(last)
		c.RemoveChild(last)
		return weak.Make(last)
	}()
	runtime.GC()
	is.True(gone.Value() == nil)
	runtime.KeepAlive(c)
}

// A container passes its draw and its input layers' setup on to each
// child, once.
func TestContainer_PassesOnToItsChildren(t *testing.T) {
	is := is.New(t)

	m := newControl()
	c := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout()))
	c.AddChild(m)

	render(c)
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
		c.GetWidget().FocusEvent.AddHandler(func(*widget.FocusEventArgs) { told++ })
		c.GetWidget().Queue().Run()
		c.RemoveChild(child)
		return weak.Make(c)
	}()
	child.GetWidget().FireFocusEvent(nil, false, image.Point{})
	child.GetWidget().Queue().Run()
	is.Equal(told, 0)

	runtime.GC()
	is.True(gone.Value() == nil)
	runtime.KeepAlive(child)
}

// A child's LayoutData set in place takes effect as its container is laid
// out again, which the container's RequestRelayout has in the frame it
// comes.
func TestContainer_LayoutDataSetInPlace(t *testing.T) {
	is := is.New(t)
	txt := widget.NewText(widget.TextOpts.TextLabel("short"), widget.TextOpts.WidgetOpts(widget.Opts.LayoutData(widget.RowLayoutData{})))
	holder := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout(widget.RowLayoutOpts.Direction(widget.DirectionVertical))),
		widget.ContainerOpts.WidgetOpts(widget.Opts.MinSize(300, 0)))
	holder.AddChild(txt)
	ui, _ := column(t, holder)
	_, change := changer(t, ui)
	change(func() {
		txt.GetWidget().LayoutData = widget.RowLayoutData{Stretch: true}
		holder.RequestRelayout()
	})
	is.Equal(txt.GetWidget().Rect.Dx(), 300) // stretched across it
}

// A child a handler adds, as a click's, is laid out with its parents in
// the frame it comes: the column centered on the screen grows around it,
// both where they will stay.
func TestContainer_ChildAddedByAHandlerLaidOutAtOnce(t *testing.T) {
	is := is.New(t)
	box := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout(widget.RowLayoutOpts.Direction(widget.DirectionVertical))),
		widget.ContainerOpts.WidgetOpts(widget.Opts.LayoutData(widget.AnchorLayoutData{
			HorizontalPosition: widget.AnchorCenter, VerticalPosition: widget.AnchorCenter})))
	added := newSimpleWidget(100, 40, nil)
	add := widget.NewButton(widget.ButtonOpts.WidgetOpts(widget.Opts.MinSize(100, 40)),
		widget.ButtonOpts.ClickedHandler(func(*widget.ButtonClickedEventArgs) { box.AddChild(added) }))
	box.AddChild(add)
	root := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewAnchorLayout()))
	root.AddChild(box)
	ui := &ebitenui.UI{Container: root, PrimaryTheme: themes.GetBasicDarkTheme()}
	drv := uitest.New(t, 640, 480, ui.Update, ui.Draw)
	drv.Frames(1)

	drv.ClickIn(add.GetWidget().Rect)
	is.Equal(box.GetWidget().Rect, image.Rect(270, 200, 370, 280))   // grown, centered
	is.Equal(added.GetWidget().Rect, image.Rect(270, 240, 370, 280)) // under the button
}

// Widgets of one tree each asking for its layout again name its top once:
// the UI lays it out once, not once for each.
func TestContainer_ATreeAskedTwiceNamedOnce(t *testing.T) {
	is := is.New(t)
	a, b := newSimpleWidget(10, 10, nil), newSimpleWidget(10, 10, nil)
	tree := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout()))
	tree.AddChild(a, b)
	s := stateOf(tree)
	a.GetWidget().SetVisibility(widget.VisibilityNone)
	b.GetWidget().SetVisibility(widget.VisibilityNone)
	is.Equal(s.Relayouts(), []*widget.Widget{tree.GetWidget()})
}
