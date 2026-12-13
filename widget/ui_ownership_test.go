package widget_test

import (
	img "image"
	"image/color"
	"testing"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/matryer/is"
)

// frame updates and draws ui once on screen.
func frame(ui *ebitenui.UI, screen *ebiten.Image) {
	ui.Update()
	ui.Draw(screen)
}

// A container that headed one UI, moved into another UI's tree, is that
// UI's: what its widgets mark changes the UI it is in now, not the one it
// left.
func TestUIState_MovedTreeTakesItsNewUIs(t *testing.T) {
	is := is.New(t)
	screen := ebiten.NewImage(200, 200)
	canvas := widget.NewCanvas()
	old := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout()))
	old.AddChild(canvas)
	a := &ebitenui.UI{Container: old}
	frame(a, screen)

	b := &ebitenui.UI{Container: widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout()))}
	a.Container = widget.NewContainer()
	b.Container.AddChild(old)
	frame(a, screen)
	frame(b, screen)
	a.Changed()
	b.Changed()
	canvas.MarkChanged()
	is.True(b.Changed())  // the UI it is in
	is.True(!a.Changed()) // not the one it left
}

// A UI given a container that carries another UI's theme gives it its own.
func TestUITheme_NewRootTakesTheUIs(t *testing.T) {
	is := is.New(t)
	screen := ebiten.NewImage(200, 200)
	first := &widget.Theme{TextTheme: &widget.TextParams{Face: loadFont(t), Color: color.White}}
	second := &widget.Theme{TextTheme: &widget.TextParams{Face: loadFont(t), Color: color.Black}}
	root := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout()))
	label := widget.NewText(widget.TextOpts.TextLabel("Hello"))
	root.AddChild(label)
	frame(&ebitenui.UI{Container: root, PrimaryTheme: first}, screen)
	is.Equal(label.GetWidget().GetTheme(), first)

	ui := &ebitenui.UI{Container: widget.NewContainer(), PrimaryTheme: second}
	frame(ui, screen)
	ui.Container = root // the first UI's container, given to this one
	frame(ui, screen)
	is.Equal(label.GetWidget().GetTheme(), second)
	is.Equal(label.ComputedParams().Color, color.Black) // validated with it
}

// A window gone from its UI keeps neither the UI's theme nor its state:
// what its widgets mark changes nothing, and it takes the theme of the UI
// it is added to next.
func TestUIState_ClosedWindowIsInNoUI(t *testing.T) {
	is := is.New(t)
	screen := ebiten.NewImage(200, 200)
	theme := &widget.Theme{TextTheme: &widget.TextParams{Face: loadFont(t), Color: color.White}}
	canvas := widget.NewCanvas()
	contents := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout()))
	contents.AddChild(canvas)
	w := widget.NewWindow(widget.WindowOpts.Contents(contents), widget.WindowOpts.Location(img.Rect(0, 0, 100, 50)))
	ui := &ebitenui.UI{Container: widget.NewContainer(), PrimaryTheme: theme}
	closeWindow := ui.AddWindow(w)
	frame(ui, screen)
	is.Equal(contents.GetWidget().GetTheme(), theme)

	closeWindow()
	frame(ui, screen)
	ui.Changed()
	canvas.MarkChanged()
	is.True(!ui.Changed())                         // in no UI: marks nothing
	is.Equal(contents.GetWidget().GetTheme(), nil) // nor keeps its theme
}

// A cached text moved to another UI takes a slot on that UI's pages and
// gives back the one it had on the first's.
func TestTextCache_MovedTextUsesItsNewUIsPages(t *testing.T) {
	is := is.New(t)
	screen := ebiten.NewImage(200, 200)
	txt := widget.NewText(widget.TextOpts.Text("Hello", loadFont(t), color.White))
	a := &ebitenui.UI{Container: widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout())), TextCache: true}
	a.Container.AddChild(txt)
	frame(a, screen)
	first := txt.Cache().Slot().Page()
	is.Equal(first.Used(), 1)

	b := &ebitenui.UI{Container: widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout())), TextCache: true}
	a.Container.RemoveChild(txt)
	b.Container.AddChild(txt)
	frame(b, screen)
	is.True(txt.Cache().Slot().Page() != first) // on the new UI's pages
	is.Equal(first.Used(), 0)                   // the old slot given back
}

// A theme change reaches a cached text: drawn again in the new color.
func TestTextCache_ThemeChangeRedraws(t *testing.T) {
	is := is.New(t)
	screen := ebiten.NewImage(200, 200)
	light := &widget.Theme{TextTheme: &widget.TextParams{Face: loadFont(t), Color: color.White}}
	dark := &widget.Theme{TextTheme: &widget.TextParams{Face: loadFont(t), Color: color.Black}}
	txt := widget.NewText(widget.TextOpts.TextLabel("Hello"))
	ui := &ebitenui.UI{Container: widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout())), PrimaryTheme: light, TextCache: true}
	ui.Container.AddChild(txt)
	frame(ui, screen)
	renders := txt.Cache().Renders()
	frame(ui, screen)
	is.Equal(txt.Cache().Renders(), renders) // unchanged: not drawn again

	ui.PrimaryTheme = dark
	frame(ui, screen)
	is.Equal(txt.Cache().Renders(), renders+1) // drawn again
	is.Equal(txt.ComputedParams().Color, color.Black)
}

// deferring is a widget that, as it draws, defers a render that defers
// another, recording the order they draw in.
type deferring struct {
	*simpleWidget
	order *[]string
}

func (d *deferring) Render(*ebiten.Image) {
	*d.order = append(*d.order, "widget")
	d.widget.DeferRender(func(*ebiten.Image) {
		*d.order = append(*d.order, "deferred")
		d.widget.DeferRender(func(*ebiten.Image) { *d.order = append(*d.order, "nested") })
	})
}

// What widgets defer draws after the rest of their UI in the order
// deferred, a render deferred by a deferred one after it in the same draw,
// and nothing carries into the next draw: deferred outside a draw, it is
// dropped as the next draw begins.
func TestDeferRender_OrderAndFrames(t *testing.T) {
	is := is.New(t)
	screen := ebiten.NewImage(200, 200)
	var order []string
	d := &deferring{simpleWidget: newSimpleWidget(10, 10, nil), order: &order}
	ui := &ebitenui.UI{Container: widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout()))}
	ui.Container.AddChild(d)
	frame(ui, screen)
	is.Equal(order, []string{"widget", "deferred", "nested"})

	order = nil
	is.True(d.widget.DeferRender(func(*ebiten.Image) { order = append(order, "between draws") }))
	frame(ui, screen)
	is.Equal(order, []string{"widget", "deferred", "nested"}) // nothing carried over
}

// A press on a widget whose window closes as it is held is over, clicking
// nothing: out of its UI the widget reads no button down, which is no
// release on it, even with the pointer it reads there, off the screen's
// corner, on it.
func TestWidget_PressOfAClosedWindowClicksNothing(t *testing.T) {
	is := is.New(t)
	clicks, releases := 0, 0
	closer := &closing{simpleWidget: newSimpleWidget(10, 10, nil)}
	target := widget.NewContainer(widget.ContainerOpts.WidgetOpts(
		widget.WidgetOpts.MouseButtonReleasedHandler(func(*widget.MouseButtonReleasedEventArgs) { releases++ }),
		widget.WidgetOpts.MouseButtonClickedHandler(func(*widget.MouseButtonClickedEventArgs) { clicks++ })))
	contents := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewStackedLayout()))
	contents.AddChild(closer, target)
	w := widget.NewWindow(widget.WindowOpts.Contents(contents), widget.WindowOpts.Location(img.Rect(-20, -20, 60, 60))) // over (-1, -1)
	ui, drv := column(t)
	closeIt := ui.AddWindow(w)
	drv.Frames(1)
	drv.Press(img.Pt(20, 20))
	closer.close = closeIt
	drv.Frames(1) // held as it closes
	is.True(!ui.IsWindowOpen(w))
	is.Equal([]int{clicks, releases}, []int{0, 1})
}
