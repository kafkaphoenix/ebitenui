package widget_test

import (
	img "image"
	"image/color"
	"testing"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/themes"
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
	first := textTheme(t)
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

// A window closed and a container replaced are out of their UI: what their
// widgets mark changes nothing, and they have no input.
func TestUIState_GoneFromTheUI(t *testing.T) {
	screen := ebiten.NewImage(200, 200)
	for name, put := range map[string]func(ui *ebitenui.UI, c *widget.Container) (out func()){
		"a window closed": func(ui *ebitenui.UI, c *widget.Container) (out func()) {
			return ui.AddWindow(widget.NewWindow(widget.WindowOpts.Contents(c), widget.WindowOpts.Location(img.Rect(0, 0, 100, 50))))
		},
		"a container replaced": func(ui *ebitenui.UI, c *widget.Container) (out func()) {
			ui.Container = c
			return func() { ui.Container = widget.NewContainer() }
		},
	} {
		t.Run(name, func(t *testing.T) {
			is := is.New(t)
			canvas := widget.NewCanvas()
			held := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout()))
			held.AddChild(canvas)
			ui := &ebitenui.UI{Container: widget.NewContainer()}
			out := put(ui, held)
			frame(ui, screen)
			ui.Changed()
			canvas.MarkChanged()
			is.True(ui.Changed())

			out()
			frame(ui, screen)
			ui.Changed()
			canvas.MarkChanged()
			is.True(!ui.Changed())
			is.Equal(canvas.GetWidget().Input(), nil)
		})
	}
}

// A container given to another UI is that one's from its first update or
// draw, whichever of the two UIs updates first; one that both hold is the
// one's that updated last.
func TestUIState_GivenToAnotherUI(t *testing.T) {
	is := is.New(t)
	screen := ebiten.NewImage(200, 200)
	canvas := widget.NewCanvas()
	held := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout()))
	held.AddChild(canvas)
	a, b := &ebitenui.UI{Container: held}, &ebitenui.UI{Container: widget.NewContainer()}
	frame(a, screen)
	frame(b, screen)

	a.Container, b.Container = widget.NewContainer(), held
	frame(b, screen) // b has it before a lets it go
	frame(a, screen)
	is.True(canvas.GetWidget().Input() == b.Input())
	a.Changed()
	b.Changed()
	canvas.MarkChanged()
	is.True(b.Changed() && !a.Changed())

	a.Container = held
	frame(a, screen)
	is.True(canvas.GetWidget().Input() == a.Input())
	frame(b, screen)
	is.True(canvas.GetWidget().Input() == b.Input())
}

// A container out of its UI, whatever took it out, keeps the theme it had
// there: a widget added to it meanwhile, with no look of its own, is
// validated with it. Back in the UI, both take the theme the UI has by then.
func TestUITheme_FilledOutOfTheUI(t *testing.T) {
	screen := ebiten.NewImage(300, 300)
	first, second := themes.GetBasicDarkTheme(), themes.GetBasicLightTheme()
	row := func() *widget.Container {
		return widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout()))
	}
	for _, c := range []struct {
		name string
		// put puts filled in ui, and returns what takes it out and puts it
		// back.
		put func(ui *ebitenui.UI, filled *widget.Container) (out, back func())
	}{
		{"a window closed", func(ui *ebitenui.UI, filled *widget.Container) (out, back func()) {
			w := widget.NewWindow(widget.WindowOpts.Contents(filled), widget.WindowOpts.Location(img.Rect(0, 0, 100, 50)))
			ui.AddWindow(w)
			return func() { w.Close() }, func() { ui.AddWindow(w) }
		}},
		{"a child taken out", func(ui *ebitenui.UI, filled *widget.Container) (out, back func()) {
			ui.Container.AddChild(filled)
			return func() { ui.Container.RemoveChild(filled) }, func() { ui.Container.AddChild(filled) }
		}},
		{"a flip book's page before", func(ui *ebitenui.UI, filled *widget.Container) (out, back func()) {
			book := widget.NewFlipBook()
			ui.Container.AddChild(book)
			book.SetPage(filled)
			return func() { book.SetPage(row()) }, func() { book.SetPage(filled) }
		}},
		{"a tab shown before", func(ui *ebitenui.UI, filled *widget.Container) (out, back func()) {
			with, other := widget.NewTabBookTab(widget.TabBookTabOpts.Label("a")), widget.NewTabBookTab(widget.TabBookTabOpts.Label("b"))
			with.AddChild(filled)
			book := widget.NewTabBook(widget.TabBookOpts.Tabs(with, other))
			ui.Container.AddChild(book)
			return func() { book.SetTab(other) }, func() { book.SetTab(with) }
		}},
		{"the UI's container replaced", func(ui *ebitenui.UI, filled *widget.Container) (out, back func()) {
			ui.Container = filled
			return func() { ui.Container = row() }, func() { ui.Container = filled }
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			is := is.New(t)
			ui := &ebitenui.UI{Container: row(), PrimaryTheme: first}
			filled := row()
			out, back := c.put(ui, filled)
			frame(ui, screen)
			out()
			frame(ui, screen)

			added := widget.NewText(widget.TextOpts.TextLabel("added"))
			filled.AddChild(added)
			is.Equal(added.ComputedParams().Color, first.TextTheme.Color)

			ui.PrimaryTheme = second
			back()
			frame(ui, screen)
			is.Equal(filled.GetWidget().GetTheme(), second)
			is.Equal(added.ComputedParams().Color, second.TextTheme.Color)
		})
	}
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
	light := textTheme(t)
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
		widget.Opts.MouseButtonReleasedHandler(func(*widget.MouseButtonReleasedEventArgs) { releases++ }),
		widget.Opts.MouseButtonClickedHandler(func(*widget.MouseButtonClickedEventArgs) { clicks++ })))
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
