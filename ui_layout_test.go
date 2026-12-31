package ebitenui_test

import (
	"fmt"
	"image"
	"image/color"
	"testing"

	"github.com/ebitenui/ebitenui"
	eimage "github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/themes"
	"github.com/ebitenui/ebitenui/uitest"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/matryer/is"
)

// box is a leaf w by h pixels.
func box(w, h int) *widget.Container {
	return widget.NewContainer(widget.ContainerOpts.WidgetOpts(widget.Opts.MinSize(w, h)))
}

// column returns a container laying widgets out one under the other.
func column(widgets ...widget.PreferredSizeLocateableWidget) *widget.Container {
	c := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout(
		widget.RowLayoutOpts.Direction(widget.DirectionVertical), widget.RowLayoutOpts.Spacing(5))))
	c.AddChild(widgets...)
	return c
}

// placed is a widget of a game's that places a child of its own.
type placed struct {
	*widget.Container
	child  *widget.Container
	placed int
}

func (p *placed) PlaceChildren() {
	p.placed++
	r := p.GetWidget().Rect
	p.child.SetLocation(image.Rect(r.Min.X+1, r.Min.Y+1, r.Min.X+11, r.Min.Y+11))
}

// UI.Layout lays the interface out without drawing: every widget in its
// containers, scroll containers, lists, tab books, flip books, text areas
// and windows, and in a game's widgets placing children (ChildPlacer), is
// where Draw then puts it.
func TestUI_Layout(t *testing.T) {
	is := is.New(t)

	inScroll := box(50, 30)
	scroll := widget.NewScrollContainer(
		widget.ScrollContainerOpts.Content(column(box(50, 30), inScroll)),
		widget.ScrollContainerOpts.Image(&widget.ScrollContainerImage{Idle: eimage.NewNineSliceColor(color.Black), Mask: eimage.NewNineSliceColor(color.White)}),
		widget.ScrollContainerOpts.WidgetOpts(widget.Opts.MinSize(200, 40)),
	)
	inTab := box(40, 20)
	tab := widget.NewTabBookTab(widget.TabBookTabOpts.Label("Tab"),
		widget.TabBookTabOpts.ContainerOpts(widget.ContainerOpts.Layout(widget.NewRowLayout())))
	tab.AddChild(inTab)
	tabs := widget.NewTabBook(widget.TabBookOpts.Tabs(tab))
	inFlip := box(30, 30)
	flip := widget.NewFlipBook()
	flip.SetPage(column(inFlip))
	entryWidget := box(80, 12)
	list := widget.NewList(widget.ListOpts.Entries([]any{"a"}),
		widget.ListOpts.EntryWidgetFunc(func(any) widget.PreferredSizeLocateableWidget { return entryWidget }),
		widget.ListOpts.ContainerOpts(widget.ContainerOpts.WidgetOpts(widget.Opts.MinSize(150, 60))))
	area := widget.NewTextArea(widget.TextAreaOpts.Text("some text"), widget.TextAreaOpts.VerticalScrollbar(widget.ScrollbarAlways),
		widget.TextAreaOpts.ContainerOpts(widget.ContainerOpts.WidgetOpts(widget.Opts.MinSize(150, 40))))
	own := &placed{Container: box(20, 20), child: box(10, 10)}

	ui := &ebitenui.UI{KeyFocus: true, Container: column(box(60, 20), scroll, tabs, flip, list, area, own), PrimaryTheme: themes.GetBasicDarkTheme()}
	inWindow := box(25, 25)
	window := widget.NewWindow(widget.WindowOpts.Contents(column(inWindow)), widget.WindowOpts.Location(image.Rect(300, 200, 360, 260)))
	ui.AddWindow(window)

	ui.Layout(400, 600)
	widgets := []widget.PreferredSizeLocateableWidget{inScroll, inTab, inFlip, entryWidget, area, own, own.child, inWindow}
	laidOut := make([]image.Rectangle, len(widgets))
	for i, w := range widgets {
		laidOut[i] = w.GetWidget().Rect
		if laidOut[i].Empty() {
			t.Errorf("widget %d not placed: %v", i, laidOut[i])
		}
	}
	is.Equal(own.placed, 1)
	is.Equal(ui.Container.GetWidget().Rect, image.Rect(0, 0, 400, 600)) // on the screen given
	is.True(inWindow.GetWidget().Rect.In(image.Rect(300, 200, 360, 260)))

	ui.Draw(ebiten.NewImage(400, 600))
	for i, w := range widgets {
		is.Equal(w.GetWidget().Rect, laidOut[i]) // where Draw puts it
	}
}

// UI.Layout places an anchored window too, at its anchor on the screen
// given, and its contents in it: a centered one, sized to them, in the
// middle, and again on another screen.
func TestUI_LayoutPlacesAnchoredWindows(t *testing.T) {
	is := is.New(t)

	inside := box(60, 40)
	window := widget.NewWindow(widget.WindowOpts.Contents(column(inside)), widget.WindowOpts.Centered(), widget.WindowOpts.Dynamic())
	ui := &ebitenui.UI{Container: widget.NewContainer()}
	ui.AddWindow(window)

	ui.Layout(400, 600)
	is.Equal(window.GetContainer().GetWidget().Rect, image.Rect(170, 280, 230, 320)) // in the middle
	is.Equal(inside.GetWidget().Rect, image.Rect(170, 280, 230, 320))
	ui.Draw(ebiten.NewImage(400, 600))
	is.Equal(inside.GetWidget().Rect, image.Rect(170, 280, 230, 320)) // where Draw puts it

	ui.Layout(800, 600)
	is.Equal(inside.GetWidget().Rect, image.Rect(370, 280, 430, 320)) // on another screen
	ui.Draw(ebiten.NewImage(400, 600))
	is.Equal(inside.GetWidget().Rect, image.Rect(170, 280, 230, 320)) // drawn on the first again
}

// Whichever comes first, a layout, a draw or an update, as the UI starts or
// as the game sets another container, the interface is laid out as in every
// frame after: a text wraps at its width, asking to be laid out again for
// its lines, and what is under it comes after the last.
func TestUI_LaidOutWhicheverComesFirst(t *testing.T) {
	screen := ebiten.NewImage(100, 200)
	frames := func(ui *ebitenui.UI, n int) {
		for range n {
			ui.Update()
			ui.Draw(screen)
		}
	}
	for _, c := range []struct {
		name  string
		first func(ui *ebitenui.UI)
	}{
		{"Layout", func(ui *ebitenui.UI) { ui.Layout(100, 200) }},
		{"Draw", func(ui *ebitenui.UI) { ui.Draw(screen) }},
		{"Update", func(ui *ebitenui.UI) { frames(ui, 1) }},
	} {
		for _, another := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/another container=%t", c.name, another), func(t *testing.T) {
				is := is.New(t)
				words := widget.NewText(widget.TextOpts.TextLabel("words enough to wrap at the width they are given"),
					widget.TextOpts.Overflow(widget.TextOverflowWrap),
					widget.TextOpts.WidgetOpts(widget.Opts.LayoutData(widget.RowLayoutData{Stretch: true})))
				under := box(10, 10)
				ui := &ebitenui.UI{Container: column(), PrimaryTheme: themes.GetBasicDarkTheme()}
				if another {
					frames(ui, 2)
				}
				ui.Container = column(words, under)
				c.first(ui)
				at := under.GetWidget().Rect
				frames(ui, 3)
				is.Equal(at, under.GetWidget().Rect)
				_, line := widget.NewText(widget.TextOpts.Text("words", uitest.Face(16), color.White)).PreferredSize()
				is.True(at.Min.Y > 3*line) // under several lines
			})
		}
	}
}

// UI.Layout keeps a hidden container's children where they are, as Draw
// does.
func TestUI_LayoutKeepsHiddenChildren(t *testing.T) {
	is := is.New(t)
	inHidden := box(30, 30)
	hidden := column(inHidden)
	hidden.GetWidget().SetVisibility(widget.VisibilityHide)
	ui := &ebitenui.UI{Container: column(hidden, box(10, 10)), PrimaryTheme: themes.GetBasicDarkTheme()}
	ui.Layout(400, 600)
	is.True(inHidden.GetWidget().Rect.Empty())
}

// A child replaced with one of another size lays the containers above it
// out again, as one added or taken out does: the widget after its
// container moves.
func TestUI_AReplacedChildLaysItsParentsOut(t *testing.T) {
	is := is.New(t)
	small := box(40, 20)
	inner := column(small)
	after := box(10, 10)
	ui := &ebitenui.UI{Container: column(inner, after), PrimaryTheme: themes.GetBasicDarkTheme()}
	drv := uitest.New(t, 200, 200, ui.Update, ui.Draw)
	drv.Frames(1)
	is.Equal(after.GetWidget().Rect.Min.Y, 25) // 20 and the spacing
	inner.ReplaceChild(small, box(40, 50))
	drv.Frames(1)
	is.Equal(after.GetWidget().Rect.Min.Y, 55)
}

// countedLayout is a layout counting the layouts it does.
type countedLayout struct {
	widget.Layouter
	layouts int
}

func (c *countedLayout) Layout(widgets []widget.PreferredSizeLocateableWidget, rect image.Rectangle) {
	c.layouts++
	c.Layouter.Layout(widgets, rect)
}

// Layout right after a change lays the containers above it out too, as
// the next draw would: the widget after the grown container moves.
func TestUI_LayoutRightAfterAChange(t *testing.T) {
	is := is.New(t)
	inner := column(box(40, 20))
	after := box(10, 10)
	ui := &ebitenui.UI{Container: column(inner, after), PrimaryTheme: themes.GetBasicDarkTheme()}
	drv := uitest.New(t, 200, 200, ui.Update, ui.Draw)
	drv.Frames(1)
	inner.AddChild(box(40, 30))
	ui.Layout(200, 200)
	is.Equal(after.GetWidget().Rect.Min.Y, 60) // 20, 30 and the spacings
}

// A change lays its tree out once: the frames after it lay out nothing.
func TestUI_AChangeLaysOutOnce(t *testing.T) {
	is := is.New(t)
	layout := &countedLayout{Layouter: widget.NewRowLayout(widget.RowLayoutOpts.Direction(widget.DirectionVertical))}
	inner := column(box(40, 20))
	root := widget.NewContainer(widget.ContainerOpts.Layout(layout))
	root.AddChild(inner)
	ui := &ebitenui.UI{Container: root, PrimaryTheme: themes.GetBasicDarkTheme()}
	drv := uitest.New(t, 200, 200, ui.Update, ui.Draw)
	drv.Frames(2)
	before := layout.layouts
	inner.AddChild(box(40, 30))
	drv.Frames(3)
	is.Equal(layout.layouts, before+1)
}

// grower is a widget of a game's own, 40 wide and high tall, that grows
// to grows in an update when that is set, asking for a layout.
type grower struct {
	*widget.Container
	high, grows int
}

func (g *grower) PreferredSize() (int, int) { return 40, g.high }

func (g *grower) Update(updObj *widget.UpdateObject) {
	if g.grows > 0 {
		g.grow(g.grows)
		g.grows = 0
	}
	g.Container.Update(updObj)
}

func (g *grower) grow(high int) {
	g.high = high
	g.GetWidget().RelayoutTree()
}

// A widget of a game's own that asks for a layout as its preferred size
// changes is laid out for it in the frame that draws next, in an update or
// between frames, in the UI's container or a window: the container holding
// it grows, and the widget after that moves. The other tree stays as it is.
func TestUI_RelayoutTree(t *testing.T) {
	is := is.New(t)
	inUI, inWindow := &grower{Container: box(0, 0), high: 20}, &grower{Container: box(0, 0), high: 20}
	afterUI, afterWindow := box(10, 10), box(10, 10)
	other := &countedLayout{Layouter: widget.NewRowLayout()}
	ui := &ebitenui.UI{Container: column(column(inUI), afterUI), PrimaryTheme: themes.GetBasicDarkTheme()}
	ui.AddWindow(windowOf(column(column(inWindow), afterWindow, widget.NewContainer(widget.ContainerOpts.Layout(other)))))
	drv := uitest.New(t, 200, 200, ui.Update, ui.Draw)
	drv.Frames(1)
	is.Equal(afterUI.GetWidget().Rect.Min.Y, 25) // 20 and the spacing
	is.Equal(afterWindow.GetWidget().Rect.Min.Y, 35)

	before := other.layouts
	inUI.grows = 50 // in the update
	drv.Frames(1)
	is.Equal(afterUI.GetWidget().Rect.Min.Y, 55)
	inUI.grow(30) // between frames
	drv.Frames(1)
	is.Equal(afterUI.GetWidget().Rect.Min.Y, 35)
	is.Equal(other.layouts, before) // the window as it was

	inWindow.grows = 50
	drv.Frames(1)
	is.Equal(afterWindow.GetWidget().Rect.Min.Y, 65)
	inWindow.grow(30)
	drv.Frames(1)
	is.Equal(afterWindow.GetWidget().Rect.Min.Y, 45)
	is.True(other.layouts > before)
}

// A widget a handler hides, as a click's, gives its room up in the frame it
// goes: the widget after it moves up.
func TestUI_AWidgetAHandlerHidesGivesItsRoomAtOnce(t *testing.T) {
	is := is.New(t)
	gone := box(40, 30)
	hide := widget.NewButton(widget.ButtonOpts.WidgetOpts(widget.Opts.MinSize(40, 20)),
		widget.ButtonOpts.ClickedHandler(func(*widget.ButtonClickedEventArgs) {
			gone.GetWidget().SetVisibility(widget.VisibilityNone)
		}))
	after := box(10, 10)
	ui := &ebitenui.UI{Container: column(hide, gone, after), PrimaryTheme: themes.GetBasicDarkTheme()}
	drv := uitest.New(t, 200, 200, ui.Update, ui.Draw)
	drv.Frames(1)
	drv.ClickIn(hide.GetWidget().Rect)
	is.Equal(after.GetWidget().Rect.Min.Y, 25) // under the button, at once
}

// walked counts the walks laying the interface out that reach it.
type walked struct {
	*widget.Container
	walks int
}

func (w *walked) PlaceChildren() {
	w.walks++
	w.Container.PlaceChildren()
}

// Idle frames lay nothing out; a change, laid out as the frame draws, is
// placed once when nothing placed asks for its parents again.
func TestUI_PlacesOnlyWhatChanged(t *testing.T) {
	is := is.New(t)
	w := &walked{Container: column(box(40, 20))}
	ui := &ebitenui.UI{Container: column(w), PrimaryTheme: themes.GetBasicDarkTheme()}
	drv := uitest.New(t, 200, 200, ui.Update, ui.Draw)
	drv.Frames(2)
	before := w.walks
	drv.Frames(3)
	is.Equal(w.walks, before)
	w.AddChild(box(40, 30))
	drv.Frames(3)
	is.Equal(w.walks, before+1)
}

// fill places each widget over all its container, asking none its size.
type fill struct{}

func (fill) PreferredSize([]widget.PreferredSizeLocateableWidget) (int, int) { return 0, 0 }

func (fill) Layout(widgets []widget.PreferredSizeLocateableWidget, rect image.Rectangle) {
	for _, w := range widgets {
		w.SetLocation(rect)
	}
}

// A view's content grown lays the view's parents out once as they go by
// its size, and once more by a layout that asks it none, as the view finds
// its content grown, as with a text there; not on each frame after.
func TestUI_AViewsContentGrown(t *testing.T) {
	for _, c := range []struct {
		name    string
		layout  widget.Layouter
		layouts int
	}{{"sized", widget.NewRowLayout(), 1}, {"unsized", fill{}, 2}} {
		t.Run(c.name, func(t *testing.T) {
			is := is.New(t)
			layout := &countedLayout{Layouter: c.layout}
			content := column(box(40, 20))
			view := widget.NewScrollContainer(widget.ScrollContainerOpts.Content(content),
				widget.ScrollContainerOpts.Image(&widget.ScrollContainerImage{Idle: eimage.NewNineSliceColor(color.Black), Mask: eimage.NewNineSliceColor(color.White)}))
			root := widget.NewContainer(widget.ContainerOpts.Layout(layout))
			root.AddChild(view, widget.NewText(widget.TextOpts.TextLabel("two\nlines")))
			ui := &ebitenui.UI{Container: root, PrimaryTheme: themes.GetBasicDarkTheme()}
			drv := uitest.New(t, 200, 200, ui.Update, ui.Draw)
			drv.Frames(2)
			before := layout.layouts
			content.AddChild(box(40, 30))
			drv.Frames(3)
			is.Equal(layout.layouts, before+c.layouts)
		})
	}
}

// windowOf returns a window of contents at 10, 10, 100 by 180 pixels.
func windowOf(contents *widget.Container) *widget.Window {
	w := widget.NewWindow(widget.WindowOpts.Contents(contents))
	w.SetLocation(image.Rect(10, 10, 110, 190))
	return w
}

// A child a handler adds in a window, as a click's, lays the window's
// containers out in the frame it comes: the widget after its container
// moves.
func TestUI_AWindowLaysOutAChildAHandlerAdds(t *testing.T) {
	is := is.New(t)
	var inner *widget.Container
	add := widget.NewButton(widget.ButtonOpts.WidgetOpts(widget.Opts.MinSize(40, 20)),
		widget.ButtonOpts.ClickedHandler(func(*widget.ButtonClickedEventArgs) { inner.AddChild(box(40, 30)) }))
	inner = column(add)
	after := box(10, 10)
	ui := &ebitenui.UI{Container: column(), PrimaryTheme: themes.GetBasicDarkTheme()}
	ui.AddWindow(windowOf(column(inner, after)))
	drv := uitest.New(t, 200, 200, ui.Update, ui.Draw)
	drv.Frames(1)
	drv.ClickIn(add.GetWidget().Rect)
	is.Equal(after.GetWidget().Rect.Min.Y, 70) // 10, 20, 30 and the spacings
}

// A window changed while closed is laid out anew as it opens again: the
// widget after the container grown meanwhile moves.
func TestUI_AWindowChangedWhileClosed(t *testing.T) {
	is := is.New(t)
	inner := column(box(40, 20))
	after := box(10, 10)
	win := windowOf(column(inner, after))
	ui := &ebitenui.UI{Container: column(), PrimaryTheme: themes.GetBasicDarkTheme()}
	ui.AddWindow(win)
	drv := uitest.New(t, 200, 200, ui.Update, ui.Draw)
	drv.Frames(1)
	win.Close()
	drv.Frames(1)
	inner.AddChild(box(40, 30))
	ui.AddWindow(win)
	drv.Frames(1)
	is.Equal(after.GetWidget().Rect.Min.Y, 70) // 10, 20, 30 and the spacings
}

// A container changed while another was the UI's is laid out anew as it
// comes back: the widget after the container grown meanwhile moves.
func TestUI_AContainerChangedWhileAway(t *testing.T) {
	is := is.New(t)
	inner := column(box(40, 20))
	after := box(10, 10)
	first := column(inner, after)
	ui := &ebitenui.UI{Container: first, PrimaryTheme: themes.GetBasicDarkTheme()}
	drv := uitest.New(t, 200, 200, ui.Update, ui.Draw)
	drv.Frames(1)
	ui.Container = column()
	drv.Frames(1)
	inner.AddChild(box(40, 30))
	drv.Frames(1)
	ui.Container = first
	drv.Frames(1)
	is.Equal(after.GetWidget().Rect.Min.Y, 60) // 20, 30 and the spacings
}
