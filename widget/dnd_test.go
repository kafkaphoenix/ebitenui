package widget_test

import (
	img "image"
	"testing"
	"time"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/event"
	"github.com/ebitenui/ebitenui/themes"
	"github.com/ebitenui/ebitenui/uitest"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/matryer/is"
)

// textDrag drags a text that takes its face and color from the theme.
type textDrag struct{ contents *widget.Container }

func (d *textDrag) Create(widget.HasWidget) (*widget.Container, any) {
	d.contents = widget.NewContainer(widget.ContainerOpts.Layout(widget.NewAnchorLayout()))
	d.contents.AddChild(widget.NewText(widget.TextOpts.TextLabel("dragged")))
	return d.contents, "data"
}

// What a drag shows, taking its looks from the theme, is measured with the
// theme of the widget it is dragged from, before the UI shows its window.
func TestDragAndDrop_ContentsTakeTheTheme(t *testing.T) {
	is := is.New(t)

	theme := textTheme(t)
	drag := &textDrag{}
	source := widget.NewContainer(widget.ContainerOpts.WidgetOpts(
		widget.Opts.MinSize(100, 40),
		widget.Opts.EnableDragAndDrop(widget.NewDragAndDrop(widget.DragAndDropOpts.ContentsCreator(drag))),
	))
	root := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout()))
	root.AddChild(source)
	ui := &ebitenui.UI{Container: root, PrimaryTheme: theme}
	drv := uitest.New(t, 640, 480, ui.Update, ui.Draw)
	drv.Frames(1)

	drv.Cursor, drv.Mouse[0] = img.Pt(20, 20), true
	drv.Frames(1)
	drv.Cursor = img.Pt(80, 60)
	drv.Frames(2)
	is.True(drag.contents != nil)                         // dragging
	is.Equal(drag.contents.GetWidget().GetTheme(), theme) // the source's theme
	is.True(drag.contents.GetWidget().Rect.Dx() > 0)      // measured with it

	drv.Mouse[0] = false // dropped
	drv.Frames(2)
}

// recordDrag is a drag's contents telling what they were told: whether
// they may drop where they are, and on what, as they go; and how each drag
// ended, dropped or not.
type recordDrag struct {
	textDrag
	told   []bool // droppable, each time
	target widget.HasWidget
	ended  []bool
}

func (d *recordDrag) Update(droppable bool, target widget.HasWidget, _ any) {
	d.told, d.target = append(d.told, droppable), target
}

// droppable is what the contents were last told.
func (d *recordDrag) droppable() bool { return len(d.told) > 0 && d.told[len(d.told)-1] }

func (d *recordDrag) EndDrag(dropped bool, _ widget.HasWidget, _ any) {
	d.ended = append(d.ended, dropped)
}

// dragScene is a 100 by 40 widget to drag from above a 100 by 40 drop
// target counting the drops it takes, above a 100 by 40 widget that takes
// none, at the top left of a UI.
type dragScene struct {
	root, source, target, spare *widget.Container
	dnd                         *widget.DragAndDrop
	drops                       int
	dropped                     *widget.DragAndDropDroppedEventArgs // the last drop's
	window                      *widget.Window                      // the drag's, as it last showed
	ui                          *ebitenui.UI
	drv                         *uitest.Driver
}

// newDragScene makes a drag scene dragging contents, as opts have it, and
// draws a frame.
func newDragScene(t *testing.T, contents widget.DragContentsCreator, opts ...widget.DragAndDropOpt) *dragScene {
	t.Helper()
	s := &dragScene{dnd: widget.NewDragAndDrop(append([]widget.DragAndDropOpt{widget.DragAndDropOpts.ContentsCreator(contents)}, opts...)...)}
	size := widget.Opts.MinSize(100, 40)
	s.source = widget.NewContainer(widget.ContainerOpts.WidgetOpts(size, widget.Opts.EnableDragAndDrop(s.dnd)))
	s.source.GetWidget().DragAndDropEvent.AddHandler(event.WrapHandler(func(a *widget.DragAndDropEventArgs) { s.window = a.Window }))
	s.target = widget.NewContainer(widget.ContainerOpts.WidgetOpts(size,
		widget.Opts.CanDrop(func(*widget.DragAndDropDroppedEventArgs) bool { return true }),
		widget.Opts.Dropped(func(a *widget.DragAndDropDroppedEventArgs) { s.drops, s.dropped = s.drops+1, a })))
	s.spare = widget.NewContainer(widget.ContainerOpts.WidgetOpts(size))
	s.root = widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout(widget.RowLayoutOpts.Direction(widget.DirectionVertical))))
	s.root.AddChild(s.source, s.target, s.spare)
	theme := textTheme(t)
	s.ui = &ebitenui.UI{Container: s.root, PrimaryTheme: theme, KeyFocus: true}
	s.drv = uitest.New(t, 640, 480, s.ui.Update, s.ui.Draw)
	s.drv.Frames(1)
	return s
}

// grab presses on the source and drags over the target: the drag starts,
// then goes over it.
func (s *dragScene) grab() {
	s.drv.Cursor, s.drv.Mouse[0] = img.Pt(20, 20), true
	s.drv.Frames(1)
	s.drv.Cursor = img.Pt(50, 60)
	s.drv.Frames(3)
}

// dropAt drags from the source and lets go at p.
func (s *dragScene) dropAt(p img.Point) { s.dropFrom(img.Pt(20, 20), p) }

// dropFrom presses at from, drags to p and lets go.
func (s *dragScene) dropFrom(from, p img.Point) {
	s.drv.Cursor, s.drv.Mouse[0] = from, true
	s.drv.Frames(1)
	s.drv.Cursor = p
	s.drv.Frames(3)
	s.release()
}

// takesDrops returns the options of a widget taking every drop, adding name
// to dropped for each.
func takesDrops(dropped *[]string, name string) []widget.Opt {
	return []widget.Opt{
		widget.Opts.CanDrop(func(*widget.DragAndDropDroppedEventArgs) bool { return true }),
		widget.Opts.Dropped(func(*widget.DragAndDropDroppedEventArgs) { *dropped = append(*dropped, name) }),
	}
}

// release lets go.
func (s *dragScene) release() {
	s.drv.Mouse[0] = false
	s.drv.Frames(2)
}

// dragShown reports whether the drag's window is open.
func (s *dragScene) dragShown() bool { return s.window != nil && s.ui.IsWindowOpen(s.window) }

// putBack puts the widgets back in the root in their order.
func (s *dragScene) putBack() {
	s.root.RemoveChildren()
	s.root.AddChild(s.source, s.target, s.spare)
}

// hide, disable and remove take a widget of the scene out of use, and give
// the function putting it back; remove is from the UI.
func hide(_ *dragScene, c *widget.Container) func() {
	c.GetWidget().SetVisibility(widget.VisibilityHide)
	return func() { c.GetWidget().SetVisibility(widget.VisibilityShow) }
}

func disable(_ *dragScene, c *widget.Container) func() {
	c.GetWidget().Disabled = true
	return func() { c.GetWidget().Disabled = false }
}

func remove(s *dragScene, c *widget.Container) func() {
	s.root.RemoveChild(c)
	return s.putBack
}

// A drop target hidden, disabled or taken out of its UI as the drag goes,
// let go over at once, takes no drop, one keeping its room too; shown,
// enabled or back, it does.
func TestDragAndDrop_ATargetHiddenDisabledOrOutOfItsUITakesNoDrop(t *testing.T) {
	for name, lose := range map[string]func(*dragScene, *widget.Container) func(){
		"hidden": hide, "disabled": disable, "out of its UI": remove,
	} {
		t.Run(name, func(t *testing.T) {
			is := is.New(t)
			s := newDragScene(t, &textDrag{})
			s.grab()
			back := lose(s, s.target)
			s.release()
			is.Equal(s.drops, 0)
			back()
			s.drv.Frames(1)
			s.grab()
			s.release()
			is.Equal(s.drops, 1)
		})
	}
}

// A press on a hidden or disabled widget starts no drag of it, nor does a
// drag asked of it as it is so, the pointer's or the keys', once it is
// shown or enabled; then a press does.
func TestDragAndDrop_AHiddenOrDisabledSourceStartsNoDrag(t *testing.T) {
	for name, lose := range map[string]func(*dragScene, *widget.Container) func(){
		"hidden": hide, "disabled": disable,
	} {
		t.Run(name, func(t *testing.T) {
			is := is.New(t)
			drag := &textDrag{}
			s := newDragScene(t, drag)
			back := lose(s, s.source)
			s.grab()
			s.release()
			s.dnd.StartDrag()
			s.drv.Frames(2)
			s.dnd.StartDragByKeys()
			s.drv.Frames(2)
			back()
			s.drv.Frames(2)
			is.True(drag.contents == nil) // no drag
			s.grab()
			s.release()
			is.Equal(s.drops, 1)
		})
	}
}

// A drag ends, canceled, as the widget dragged from is hidden or
// disabled, its contents told once and their window closed; one taken out
// of its UI ends its drag, canceled, as it is back. Let go, nothing
// drops, then or once it is back.
func TestDragAndDrop_ADragEndsCanceledWithItsSource(t *testing.T) {
	for name, lose := range map[string]func(*dragScene, *widget.Container) func(){
		"hidden": hide, "disabled": disable, "out of its UI": remove,
	} {
		t.Run(name, func(t *testing.T) {
			is := is.New(t)
			drag := &recordDrag{}
			s := newDragScene(t, drag)
			s.grab()
			is.True(s.dragShown())
			back := lose(s, s.source)
			s.drv.Frames(2)
			is.True(!s.dragShown())
			s.release()
			back()
			s.drv.Frames(3)
			is.Equal(drag.ended, []bool{false}) // once
			is.Equal(s.drops, 0)
		})
	}
}

// The drag's event tells the widget dragged from, as it reaches the
// widgets holding it too.
func TestDragAndDrop_TheEventTellsTheWidgetDraggedFrom(t *testing.T) {
	is := is.New(t)
	s := newDragScene(t, &textDrag{})
	var told []*widget.Widget
	s.root.GetWidget().DragAndDropEvent.AddHandler(event.WrapHandler(func(a *widget.DragAndDropEventArgs) { told = append(told, a.Source) }))
	s.grab()
	s.release()
	is.Equal(told, []*widget.Widget{s.source.GetWidget(), s.source.GetWidget()}) // shown, then hidden
}

// A drag ended, dropped or canceled by Back, tells its contents of its end
// once, its source hidden as it ends.
func TestDragAndDrop_AnEndIsToldOnce(t *testing.T) {
	for _, c := range []struct {
		name   string
		end    func(s *dragScene)
		frames int // to its end: a drop goes an update after the release
	}{
		{"dropped", func(s *dragScene) { s.drv.Mouse[ebiten.MouseButtonLeft] = false }, 2},
		{"canceled", func(s *dragScene) { s.drv.Keys[ebiten.KeyEscape] = true }, 1},
	} {
		t.Run(c.name, func(t *testing.T) {
			is := is.New(t)
			drag := &recordDrag{}
			s := newDragScene(t, drag)
			s.grab()
			c.end(s)
			s.drv.Frames(c.frames)
			s.drv.Keys[ebiten.KeyEscape] = false
			hide(s, s.source)
			s.drv.Frames(2)
			is.Equal(len(drag.ended), 1)
		})
	}
}

// A drag tells its contents whether they may drop where they are, and on
// what, as they go, and how it ended: dropped on a target that takes them,
// not on nothing, nor with Back.
func TestDragAndDrop_TellsItsContentsWhereTheyMayDropAndHowItEnded(t *testing.T) {
	is := is.New(t)
	drag := &recordDrag{}
	s := newDragScene(t, drag)
	s.grab()
	is.Equal(drag.told, []bool{true}) // over the target from the first time
	is.True(drag.target == s.target)
	s.drv.Cursor = img.Pt(50, 100) // over the spare
	s.drv.Frames(1)
	is.True(!drag.droppable() && drag.target == nil)
	s.drv.Cursor = img.Pt(50, 60)
	s.drv.Frames(1)
	s.release()
	is.Equal(drag.ended, []bool{true})
	is.Equal(s.drops, 1)

	s.grab()
	s.drv.Cursor = img.Pt(50, 100) // let go on nothing
	s.drv.Frames(1)
	s.release()
	is.Equal(drag.ended, []bool{true, false})

	s.grab()
	s.drv.Keys[ebiten.KeyEscape] = true // Back
	s.drv.Frames(2)
	s.drv.Keys[ebiten.KeyEscape] = false
	is.True(!drag.droppable())
	is.True(!s.dragShown())
	s.release()
	is.Equal(drag.ended, []bool{true, false, false})
	is.Equal(s.drops, 1)
}

// A drag's window that its UI closes as the UI changes, a widget taken out,
// shows again by the next frame, and the drag drops.
func TestDragAndDrop_AWindowClosedByAChangeShowsAgain(t *testing.T) {
	is := is.New(t)
	s := newDragScene(t, &textDrag{})
	s.grab()
	s.root.RemoveChild(s.spare)
	s.drv.Frames(2)
	is.True(s.dragShown())
	s.release()
	is.Equal(s.drops, 1)
}

// A drag's contents show with their origin at the pointer, moved by the
// drag's offset; in the middle of them by default.
func TestDragAndDrop_ContentsPlacedAtThePointer(t *testing.T) {
	start, center, end := widget.AnchorStart, widget.AnchorCenter, widget.AnchorEnd
	for name, tc := range map[string]struct {
		opts   []widget.DragAndDropOpt
		h, v   widget.Anchor
		offset img.Point
	}{
		"by default": {nil, center, center, img.Point{}},
		"top left":   {[]widget.DragAndDropOpt{widget.DragAndDropOpts.ContentsOriginHorizontal(start), widget.DragAndDropOpts.ContentsOriginVertical(start)}, start, start, img.Point{}},
		"bottom right, moved": {[]widget.DragAndDropOpt{
			widget.DragAndDropOpts.ContentsOriginHorizontal(end), widget.DragAndDropOpts.ContentsOriginVertical(end),
			widget.DragAndDropOpts.Offset(img.Pt(5, 7)),
		}, end, end, img.Pt(5, 7)},
		"top middle": {[]widget.DragAndDropOpt{widget.DragAndDropOpts.ContentsOriginHorizontal(center), widget.DragAndDropOpts.ContentsOriginVertical(start)}, center, start, img.Point{}},
	} {
		t.Run(name, func(t *testing.T) {
			is := is.New(t)
			drag := &textDrag{}
			s := newDragScene(t, drag, tc.opts...)
			s.grab()
			r := drag.contents.GetWidget().Rect
			is.True(!r.Empty())
			share := func(size int, a widget.Anchor) int { return size * int(a) / 2 } // start, middle, end
			want := s.drv.Cursor.Add(tc.offset).Sub(img.Pt(share(r.Dx(), tc.h), share(r.Dy(), tc.v)))
			is.Equal(r.Min, want)
			s.release()
		})
	}
}

// A press starts a drag once the pointer moves its start distance from
// where it was pressed, not before; a drag disabled for the pointer starts
// only as asked, and drops with the next press.
func TestDragAndDrop_StartsPastItsDistanceOrAsked(t *testing.T) {
	is := is.New(t)
	s := newDragScene(t, &textDrag{}, widget.DragAndDropOpts.MinDragStartDistance(60))
	s.grab() // 50 pixels
	is.True(!s.dragShown())
	s.drv.Cursor = img.Pt(20, 90) // 70 pixels
	s.drv.Frames(2)
	is.True(s.dragShown())
	s.release()

	s = newDragScene(t, &textDrag{}, widget.DragAndDropOpts.DisableDrag())
	s.grab()
	is.True(!s.dragShown())
	s.release()
	s.dnd.StartDrag()
	s.drv.Frames(3)        // armed, started, shown
	is.True(s.dragShown()) // picked up
	s.drv.Cursor = img.Pt(50, 60)
	s.drv.Frames(1)
	s.drv.Mouse[0] = true
	s.drv.Frames(2)
	is.Equal(s.drops, 1) // put down on the target
	is.True(!s.dragShown())
}

// noDrag makes no widget to drag.
type noDrag struct{}

func (noDrag) Create(widget.HasWidget) (*widget.Container, any) { return nil, nil }

// A drag starts only from a press on its source, where the source takes
// the pointer: not from a press beside it, nor on it under a window; and
// contents that make no widget start none.
func TestDragAndDrop_StartsOnlyOnItsSource(t *testing.T) {
	is := is.New(t)
	s := newDragScene(t, &textDrag{})
	press := func(at img.Point) {
		s.drv.Cursor, s.drv.Mouse[0] = at, true
		s.drv.Frames(1)
		s.drv.Cursor = at.Add(img.Pt(0, 40))
		s.drv.Frames(3)
	}
	press(img.Pt(20, 100)) // on the spare
	is.True(!s.dragShown())
	s.release()

	cover := widget.NewWindow(widget.WindowOpts.Contents(widget.NewContainer()), widget.WindowOpts.Location(img.Rect(0, 0, 200, 50)))
	s.ui.AddWindow(cover)
	s.drv.Frames(1)       // shown
	press(img.Pt(20, 20)) // on the source, under the window
	is.True(!s.dragShown())
	s.release()
	cover.Close()
	s.drv.Frames(1)
	s.grab()
	is.True(s.dragShown()) // from the source again
	s.release()

	none := newDragScene(t, noDrag{})
	none.grab()
	is.True(none.window == nil)
	none.release()
}

// Any widget with a drop handler takes drops: a button, a scroll view
// itself, as a container does.
func TestDragAndDrop_DropsOnAnyWidget(t *testing.T) {
	is := is.New(t)
	s := newDragScene(t, &textDrag{})
	var dropped []string
	button := widget.NewButton(widget.ButtonOpts.Image(&widget.ButtonImage{Idle: newNineSliceEmpty(t), Pressed: newNineSliceEmpty(t)}),
		widget.ButtonOpts.WidgetOpts(append(takesDrops(&dropped, "button"), widget.Opts.MinSize(100, 40))...))
	view := scrollView(t, append(takesDrops(&dropped, "view"), widget.Opts.MinSize(100, 40))...)
	s.root.RemoveChildren()
	s.root.AddChild(s.source, button, view)
	s.drv.Frames(1)
	s.dropAt(center(button.GetWidget().Rect))
	s.dropAt(center(view.GetWidget().Rect))
	is.Equal(dropped, []string{"button", "view"})
}

// A drop target without CanDrop takes every drag.
func TestDragAndDrop_ATargetWithoutCanDropTakesEveryDrag(t *testing.T) {
	is := is.New(t)
	s := newDragScene(t, &textDrag{})
	var dropped []string
	target := widget.NewContainer(widget.ContainerOpts.WidgetOpts(widget.Opts.MinSize(100, 40),
		widget.Opts.Dropped(func(*widget.DragAndDropDroppedEventArgs) { dropped = append(dropped, "target") })))
	s.root.RemoveChildren()
	s.root.AddChild(s.source, target)
	s.drv.Frames(1)
	s.dropAt(center(target.GetWidget().Rect))
	is.Equal(dropped, []string{"target"})
}

// A target whose CanDrop refuses the drag takes no drop: the target under
// it that takes it does.
func TestDragAndDrop_ATargetRefusingTheDragTakesNoDrop(t *testing.T) {
	is := is.New(t)
	s := newDragScene(t, &textDrag{})
	var dropped []string
	child := widget.NewContainer(widget.ContainerOpts.WidgetOpts(widget.Opts.MinSize(100, 40),
		widget.Opts.CanDrop(func(*widget.DragAndDropDroppedEventArgs) bool { return false }),
		widget.Opts.Dropped(func(*widget.DragAndDropDroppedEventArgs) { dropped = append(dropped, "child") })))
	parent := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout(widget.RowLayoutOpts.Padding(widget.NewInsetsSimple(10)))),
		widget.ContainerOpts.WidgetOpts(takesDrops(&dropped, "parent")...))
	parent.AddChild(child)
	s.root.RemoveChildren()
	s.root.AddChild(s.source, parent)
	s.drv.Frames(1)
	s.dropAt(center(child.GetWidget().Rect))
	is.Equal(dropped, []string{"parent"})
}

// Of the targets under the pointer the topmost takes the drop, and of
// those holding one another the innermost: a child before its parent, the
// parent beside it, of two stacked the one drawn last.
func TestDragAndDrop_TopmostInnermostTargetTakesIt(t *testing.T) {
	is := is.New(t)
	s := newDragScene(t, &textDrag{})
	var dropped []string
	size := widget.Opts.MinSize(100, 40)
	child := widget.NewContainer(widget.ContainerOpts.WidgetOpts(append(takesDrops(&dropped, "child"), size)...))
	parent := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout(widget.RowLayoutOpts.Padding(widget.NewInsetsSimple(10)))),
		widget.ContainerOpts.WidgetOpts(takesDrops(&dropped, "parent")...))
	parent.AddChild(child)
	stack := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewStackedLayout()))
	stack.AddChild(widget.NewContainer(widget.ContainerOpts.WidgetOpts(append(takesDrops(&dropped, "under"), size)...)),
		widget.NewContainer(widget.ContainerOpts.WidgetOpts(append(takesDrops(&dropped, "over"), size)...)))
	s.root.RemoveChildren()
	s.root.AddChild(s.source, parent, stack)
	s.drv.Frames(1)
	s.dropAt(center(child.GetWidget().Rect))
	s.dropAt(parent.GetWidget().Rect.Min.Add(img.Pt(3, 3)))
	s.dropAt(center(stack.GetWidget().Rect))
	is.Equal(dropped, []string{"child", "parent", "over"})
}

// The pointer reaches a target through what it holds on input layers of
// their own: a list over its entries, a panel over the scroll view in it,
// a resizeable window's contents over its edges; not through a scroll view
// it doesn't hold, over it.
func TestDragAndDrop_DropsThroughWhatATargetHolds(t *testing.T) {
	is := is.New(t)
	s := newDragScene(t, &textDrag{})
	var dropped []string
	list := widget.NewList(widget.ListOpts.ScrollContainerImage(emptyView(t)), widget.ListOpts.SliderParams(emptySlider(t)),
		widget.ListOpts.EntryFontFace(loadFont(t)), widget.ListOpts.EntryColor(clearColors()),
		widget.ListOpts.Entries([]any{"a", "b", "c"}), widget.ListOpts.EntryLabelFunc(label),
		widget.ListOpts.ContainerOpts(widget.ContainerOpts.WidgetOpts(append(takesDrops(&dropped, "list"), widget.Opts.MinSize(100, 80))...)))
	view := scrollView(t, widget.Opts.MinSize(100, 40))
	panel := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout(widget.RowLayoutOpts.Padding(widget.NewInsetsSimple(10)))),
		widget.ContainerOpts.WidgetOpts(takesDrops(&dropped, "panel")...))
	panel.AddChild(view)
	stack := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewStackedLayout()))
	stack.AddChild(widget.NewContainer(widget.ContainerOpts.WidgetOpts(append(takesDrops(&dropped, "under"), widget.Opts.MinSize(100, 40))...)),
		scrollView(t, widget.Opts.MinSize(100, 40)))
	window := widget.NewWindow(widget.WindowOpts.Resizeable(), widget.WindowOpts.Location(img.Rect(300, 0, 400, 40)),
		widget.WindowOpts.Contents(widget.NewContainer(widget.ContainerOpts.WidgetOpts(takesDrops(&dropped, "window")...))))
	s.ui.AddWindow(window)
	s.root.RemoveChildren()
	s.root.AddChild(s.source, list, panel, stack)
	s.drv.Frames(1)
	s.dropAt(center(list.GetWidget().Rect))
	s.dropAt(center(view.GetWidget().Rect))
	s.dropAt(center(stack.GetWidget().Rect))
	s.dropAt(img.Pt(398, 20)) // on the window's right edge
	is.Equal(dropped, []string{"list", "panel", "window"})
}

// Over a modal window, drops reach it and the windows over it; not those
// under it, nor the UI's container, also where the modal window lets
// presses through (BlockLower). Hidden, it holds no drops back.
func TestDragAndDrop_DropsOverAModalWindow(t *testing.T) {
	for _, blocks := range []bool{true, false} {
		is := is.New(t)
		var dropped []string
		window := func(x int, opts ...widget.WindowOpt) func(...widget.Opt) *widget.Window {
			return func(wopts ...widget.Opt) *widget.Window {
				box := widget.NewContainer(widget.ContainerOpts.WidgetOpts(append(wopts, widget.Opts.MinSize(100, 40))...))
				return widget.NewWindow(append(opts, widget.WindowOpts.Contents(box), widget.WindowOpts.Location(img.Rect(x, 0, x+100, 40)))...)
			}
		}
		dnd := widget.NewDragAndDrop(widget.DragAndDropOpts.ContentsCreator(&textDrag{}))
		root := widget.NewContainer(widget.ContainerOpts.WidgetOpts(takesDrops(&dropped, "root")...))
		ui := &ebitenui.UI{Container: root, PrimaryTheme: textTheme(t)}
		drv := uitest.New(t, 640, 480, ui.Update, ui.Draw)
		ui.AddWindow(window(300)(takesDrops(&dropped, "under")...))
		modal := window(450, widget.WindowOpts.Modal(), widget.WindowOpts.BlockLower(blocks))(takesDrops(&dropped, "modal")...)
		ui.AddWindow(modal)
		ui.AddWindow(window(0)(widget.Opts.EnableDragAndDrop(dnd)))
		ui.AddWindow(window(150)(takesDrops(&dropped, "over")...))
		drv.Frames(1)
		dropAt := func(at ...img.Point) {
			for _, p := range at {
				drv.Cursor, drv.Mouse[0] = img.Pt(20, 20), true
				drv.Frames(1)
				drv.Cursor = p
				drv.Frames(3)
				drv.Mouse[0] = false
				drv.Frames(2)
			}
		}
		dropAt(img.Pt(200, 20), img.Pt(350, 20), img.Pt(500, 20), img.Pt(500, 300))
		is.Equal(dropped, []string{"over", "modal"})

		modal.GetContainer().GetWidget().SetVisibility(widget.VisibilityHide)
		dropped = nil
		dropAt(img.Pt(350, 20), img.Pt(500, 300))
		is.Equal(dropped, []string{"under", "root"})
	}
}

// heldTarget is a widget to drop on, without widgets of its own.
func heldTarget(dropped *[]string) *simpleWidget {
	return &simpleWidget{widget: widget.NewWidget(takesDrops(dropped, "held")...), preferredWidth: 80, preferredHeight: 30}
}

// withSource returns a column of the scene's source and target, for a
// combo button's content: a press outside it closes it.
func withSource(s *dragScene, target widget.PreferredSizeLocateableWidget) *widget.Container {
	c := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout(widget.RowLayoutOpts.Direction(widget.DirectionVertical))))
	c.AddChild(s.source, target)
	return c
}

// A widget held in another takes the drops on it: in a scroll view, in a
// button, in a combo button's content shown, on a carousel's page shown, in
// a toast or a notice showing, and as a list's entry or row.
func TestDragAndDrop_DropsOnWhatAWidgetHolds(t *testing.T) {
	size := widget.Opts.MinSize(100, 80)
	comboButton := func(t *testing.T) widget.ComboButtonOpt {
		return widget.ComboButtonOpts.ButtonOpts(widget.ButtonOpts.Image(&widget.ButtonImage{Idle: newNineSliceEmpty(t), Pressed: newNineSliceEmpty(t)}),
			widget.ButtonOpts.WidgetOpts(widget.Opts.MinSize(100, 20)))
	}
	for name, hold := range map[string]func(*testing.T, *dragScene, *simpleWidget) (holder widget.PreferredSizeLocateableWidget, show func()){
		"scroll view": func(t *testing.T, _ *dragScene, target *simpleWidget) (widget.PreferredSizeLocateableWidget, func()) {
			return widget.NewScrollContainer(widget.ScrollContainerOpts.Content(target), widget.ScrollContainerOpts.Image(emptyView(t)),
				widget.ScrollContainerOpts.WidgetOpts(size)), nil
		},
		"button": func(t *testing.T, _ *dragScene, target *simpleWidget) (widget.PreferredSizeLocateableWidget, func()) {
			return newButton(t, widget.ButtonOpts.Content(target), widget.ButtonOpts.WidgetOpts(size)), nil
		},
		"combo button": func(t *testing.T, s *dragScene, target *simpleWidget) (widget.PreferredSizeLocateableWidget, func()) {
			c := widget.NewComboButton(comboButton(t), widget.ComboButtonOpts.Content(withSource(s, target)))
			return c, func() { c.SetContentVisible(true) }
		},
		"combo button's button": func(t *testing.T, _ *dragScene, target *simpleWidget) (widget.PreferredSizeLocateableWidget, func()) {
			return newComboButton(t, widget.ComboButtonOpts.ButtonOpts(widget.ButtonOpts.Content(target), widget.ButtonOpts.WidgetOpts(size))), nil
		},
		"select combo button": func(t *testing.T, s *dragScene, target *simpleWidget) (widget.PreferredSizeLocateableWidget, func()) {
			c := widget.NewSelectComboButton(widget.SelectComboButtonOpts.ComboButtonOpts(comboButton(t), widget.ComboButtonOpts.Content(withSource(s, target))),
				widget.SelectComboButtonOpts.EntryLabelFunc(func(any) string { return "" }))
			return c, func() { c.SetContentVisible(true) }
		},
		"list combo button": func(t *testing.T, s *dragScene, target *simpleWidget) (widget.PreferredSizeLocateableWidget, func()) {
			c := newListComboButton(t, widget.ListComboButtonOpts.Entries([]any{0, 1}),
				widget.ListComboButtonOpts.EntryLabelFunc(func(any) string { return "" }, nil),
				widget.ListComboButtonOpts.EntryWidgetFunc(func(e any) widget.PreferredSizeLocateableWidget {
					if e == 0 {
						return s.source
					}
					return target
				}))
			return c, func() { c.SetContentVisible(true) }
		},
		"carousel": func(_ *testing.T, _ *dragScene, target *simpleWidget) (widget.PreferredSizeLocateableWidget, func()) {
			return widget.NewCarousel(widget.CarouselOpts.Pages(target), widget.CarouselOpts.NoArrows(), widget.CarouselOpts.NoDots(),
				widget.CarouselOpts.WidgetOpts(size)), nil
		},
		"toast": func(_ *testing.T, _ *dragScene, target *simpleWidget) (widget.PreferredSizeLocateableWidget, func()) {
			toast := widget.NewToast(widget.ToastOpts.Duration(time.Second))
			return toast, func() { toast.ShowContent(target) }
		},
		"notifications": func(_ *testing.T, _ *dragScene, target *simpleWidget) (widget.PreferredSizeLocateableWidget, func()) {
			n := widget.NewNotifications(widget.NotificationsOpts.ToastOpts(widget.ToastOpts.Duration(time.Second)))
			return n, func() { n.Push(target) }
		},
		"list entry": func(t *testing.T, _ *dragScene, target *simpleWidget) (widget.PreferredSizeLocateableWidget, func()) {
			return listOf(t, widget.ListOpts.EntryWidgetFunc(func(any) widget.PreferredSizeLocateableWidget { return target })), nil
		},
		"list row": func(t *testing.T, _ *dragScene, target *simpleWidget) (widget.PreferredSizeLocateableWidget, func()) {
			made := 0
			return listOf(t, widget.ListOpts.EntryRows(func() widget.PreferredSizeLocateableWidget {
				made++
				if made == 1 {
					return target
				}
				return newSimpleWidget(80, 30, nil)
			}, func(widget.PreferredSizeLocateableWidget, any) {})), nil
		},
	} {
		t.Run(name, func(t *testing.T) {
			is := is.New(t)
			s := newDragScene(t, &textDrag{})
			var dropped []string
			target := heldTarget(&dropped)
			s.root.RemoveChildren()
			holder, show := hold(t, s, target)
			if s.source.GetWidget().Parent() == nil { // not in the holder
				s.root.AddChild(s.source)
			}
			s.root.AddChild(holder)
			s.drv.Frames(1)
			if show != nil {
				show()
			}
			s.drv.Frames(2)
			s.dropFrom(s.source.GetWidget().Rect.Min.Add(img.Pt(20, 20)), center(target.GetWidget().Rect))
			is.Equal(dropped, []string{"held"})
		})
	}
}

// A widget holding others that takes drops itself is their target, not
// a part of it.
func TestDragAndDrop_AHolderTakingDropsIsTheirTarget(t *testing.T) {
	page := func() widget.PreferredSizeLocateableWidget { return newSimpleWidget(80, 30, nil) }
	for name, hold := range map[string]func(*testing.T, ...widget.Opt) (holder widget.PreferredSizeLocateableWidget, show func()){
		"flip book": func(_ *testing.T, opts ...widget.Opt) (widget.PreferredSizeLocateableWidget, func()) {
			return widget.NewFlipBook(widget.FlipBookOpts.ContainerOpts(widget.ContainerOpts.WidgetOpts(opts...))), nil
		},
		"tab book": func(_ *testing.T, opts ...widget.Opt) (widget.PreferredSizeLocateableWidget, func()) {
			return widget.NewTabBook(widget.TabBookOpts.Tabs(widget.NewTabBookTab(widget.TabBookTabOpts.Label("tab"))),
				widget.TabBookOpts.ContainerOpts(widget.ContainerOpts.WidgetOpts(opts...))), nil
		},
		"scroll pane": func(_ *testing.T, opts ...widget.Opt) (widget.PreferredSizeLocateableWidget, func()) {
			return widget.NewScrollPane(widget.ScrollPaneOpts.Content(page()), widget.ScrollPaneOpts.ContainerOpts(widget.ContainerOpts.WidgetOpts(opts...))), nil
		},
		"button": func(t *testing.T, opts ...widget.Opt) (widget.PreferredSizeLocateableWidget, func()) {
			return newButton(t, widget.ButtonOpts.Content(page()), widget.ButtonOpts.WidgetOpts(opts...)), nil
		},
		"combo button": func(t *testing.T, opts ...widget.Opt) (widget.PreferredSizeLocateableWidget, func()) {
			return newComboButton(t, widget.ComboButtonOpts.ButtonOpts(widget.ButtonOpts.WidgetOpts(opts...))), nil
		},
		"select combo button": func(t *testing.T, opts ...widget.Opt) (widget.PreferredSizeLocateableWidget, func()) {
			return newSelectComboButton(t, widget.SelectComboButtonOpts.ComboButtonOpts(widget.ComboButtonOpts.ButtonOpts(widget.ButtonOpts.WidgetOpts(opts...)))), nil
		},
		"list combo button": func(t *testing.T, opts ...widget.Opt) (widget.PreferredSizeLocateableWidget, func()) {
			return newListComboButton(t, widget.ListComboButtonOpts.Entries([]any{"a"}),
				widget.ListComboButtonOpts.EntryLabelFunc(func(any) string { return "a" }, func(any) string { return "a" }),
				widget.ListComboButtonOpts.WidgetOpts(opts...)), nil
		},
		"carousel": func(_ *testing.T, opts ...widget.Opt) (widget.PreferredSizeLocateableWidget, func()) {
			return widget.NewCarousel(widget.CarouselOpts.Pages(page()), widget.CarouselOpts.NoArrows(), widget.CarouselOpts.NoDots(),
				widget.CarouselOpts.WidgetOpts(opts...)), nil
		},
		"toast": func(_ *testing.T, opts ...widget.Opt) (widget.PreferredSizeLocateableWidget, func()) {
			toast := widget.NewToast(widget.ToastOpts.Duration(time.Second), widget.ToastOpts.ContainerOpts(widget.ContainerOpts.WidgetOpts(opts...)))
			return toast, func() { toast.ShowContent(page()) }
		},
		"notifications": func(_ *testing.T, opts ...widget.Opt) (widget.PreferredSizeLocateableWidget, func()) {
			n := widget.NewNotifications(widget.NotificationsOpts.ToastOpts(widget.ToastOpts.Duration(time.Second)),
				widget.NotificationsOpts.ContainerOpts(widget.ContainerOpts.WidgetOpts(opts...)))
			return n, func() { n.Push(page()) }
		},
		"list": func(t *testing.T, opts ...widget.Opt) (widget.PreferredSizeLocateableWidget, func()) {
			return listOf(t, widget.ListOpts.EntryWidgetFunc(func(any) widget.PreferredSizeLocateableWidget { return page() }),
				widget.ListOpts.ContainerOpts(widget.ContainerOpts.WidgetOpts(opts...))), nil
		},
	} {
		t.Run(name, func(t *testing.T) {
			is := is.New(t)
			s := newDragScene(t, &textDrag{})
			s.ui.PrimaryTheme = themes.GetBasicDarkTheme() // a tab book's buttons take it
			s.drv.Frames(1)
			var target widget.HasWidget
			holder, show := hold(t, widget.Opts.MinSize(100, 80),
				widget.Opts.Dropped(func(a *widget.DragAndDropDroppedEventArgs) { target = a.Target }))
			s.root.RemoveChildren()
			s.root.AddChild(s.source, holder)
			s.drv.Frames(1)
			if show != nil {
				show()
			}
			s.drv.Frames(2)
			s.dropAt(holder.GetWidget().Rect.Min.Add(img.Pt(2, 2)))
			is.True(target != nil)
			is.True(target == widget.HasWidget(holder))
		})
	}
}

// A widget held but no longer shown takes no drop where it last showed: a
// combo button's content closed, a carousel's page turned from, a list's
// entry scrolled out of view.
func TestDragAndDrop_WhatAWidgetHoldsOutOfViewTakesNoDrop(t *testing.T) {
	for name, hold := range map[string]func(t *testing.T, gone widget.PreferredSizeLocateableWidget) (holder widget.PreferredSizeLocateableWidget, hide func()){
		"combo button": func(t *testing.T, gone widget.PreferredSizeLocateableWidget) (widget.PreferredSizeLocateableWidget, func()) {
			c := newComboButton(t, widget.ComboButtonOpts.Content(gone))
			c.SetContentVisible(true)
			return c, func() { c.SetContentVisible(false) }
		},
		"carousel": func(_ *testing.T, gone widget.PreferredSizeLocateableWidget) (widget.PreferredSizeLocateableWidget, func()) {
			c := widget.NewCarousel(widget.CarouselOpts.Pages(newSimpleWidget(80, 30, nil), gone), widget.CarouselOpts.NoArrows(),
				widget.CarouselOpts.NoDots(), widget.CarouselOpts.SlideTime(0), widget.CarouselOpts.WidgetOpts(widget.Opts.MinSize(100, 80)))
			c.SetPage(1)
			return c, func() { c.SetPage(0) }
		},
		"list": func(t *testing.T, gone widget.PreferredSizeLocateableWidget) (widget.PreferredSizeLocateableWidget, func()) {
			entries := make([]any, 10)
			for i := range entries {
				entries[i] = i
			}
			l := listOf(t, widget.ListOpts.Entries(entries), widget.ListOpts.EntryWidgetFunc(func(e any) widget.PreferredSizeLocateableWidget {
				if e == 0 {
					return gone
				}
				return newSimpleWidget(80, 30, nil)
			}), widget.ListOpts.ContainerOpts(widget.ContainerOpts.WidgetOpts(widget.Opts.LayoutData(widget.RowLayoutData{MaxHeight: 80}))))
			return l, func() { l.ScrollToIndex(len(entries) - 1) }
		},
	} {
		t.Run(name, func(t *testing.T) {
			is := is.New(t)
			s := newDragScene(t, &textDrag{})
			var dropped []string
			gone := heldTarget(&dropped)
			holder, hide := hold(t, gone)
			s.root.RemoveChildren()
			s.root.AddChild(s.source, holder)
			s.drv.Frames(2)
			at := center(gone.GetWidget().Rect)
			is.True(!at.Eq(img.Point{})) // shown first
			hide()
			s.drv.Frames(2)
			s.dropAt(at)
			is.Equal(dropped, nil)
		})
	}
}

// listOf returns a 100 by 80 list, of one entry unless opts give others,
// as opts make it.
func listOf(t *testing.T, opts ...widget.ListOpt) *widget.List {
	t.Helper()
	return widget.NewList(append([]widget.ListOpt{widget.ListOpts.Entries([]any{"a"})}, append(opts,
		widget.ListOpts.ScrollContainerImage(emptyView(t)), widget.ListOpts.SliderParams(emptySlider(t)),
		widget.ListOpts.EntryFontFace(loadFont(t)), widget.ListOpts.EntryColor(clearColors()),
		widget.ListOpts.ContainerOpts(widget.ContainerOpts.WidgetOpts(widget.Opts.MinSize(100, 80))))...)...)
}
