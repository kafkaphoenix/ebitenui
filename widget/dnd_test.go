package widget_test

import (
	img "image"
	"image/color"
	"testing"

	"github.com/ebitenui/ebitenui"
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

	theme := &widget.Theme{TextTheme: &widget.TextParams{Face: loadFont(t), Color: color.White}}
	drag := &textDrag{}
	source := widget.NewContainer(widget.ContainerOpts.WidgetOpts(
		widget.WidgetOpts.MinSize(100, 40),
		widget.WidgetOpts.EnableDragAndDrop(widget.NewDragAndDrop(widget.DragAndDropOpts.ContentsCreator(drag))),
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
	window                      *widget.Window // the drag's, as it last showed
	ui                          *ebitenui.UI
	drv                         *uitest.Driver
}

// newDragScene makes a drag scene dragging contents, as opts have it, and
// draws a frame.
func newDragScene(t *testing.T, contents widget.DragContentsCreator, opts ...widget.DragAndDropOpt) *dragScene {
	t.Helper()
	s := &dragScene{dnd: widget.NewDragAndDrop(append([]widget.DragAndDropOpt{widget.DragAndDropOpts.ContentsCreator(contents)}, opts...)...)}
	size := widget.WidgetOpts.MinSize(100, 40)
	s.source = widget.NewContainer(widget.ContainerOpts.WidgetOpts(size, widget.WidgetOpts.EnableDragAndDrop(s.dnd)))
	s.source.GetWidget().DragAndDropEvent.AddHandler(func(a any) { s.window = a.(*widget.DragAndDropEventArgs).Window })
	s.target = widget.NewContainer(widget.ContainerOpts.WidgetOpts(size,
		widget.WidgetOpts.CanDrop(func(*widget.DragAndDropDroppedEventArgs) bool { return true }),
		widget.WidgetOpts.Dropped(func(*widget.DragAndDropDroppedEventArgs) { s.drops++ })))
	s.spare = widget.NewContainer(widget.ContainerOpts.WidgetOpts(size))
	s.root = widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout(widget.RowLayoutOpts.Direction(widget.DirectionVertical))))
	s.root.AddChild(s.source, s.target, s.spare)
	theme := &widget.Theme{TextTheme: &widget.TextParams{Face: loadFont(t), Color: color.White}}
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
func (s *dragScene) dropAt(p img.Point) {
	s.drv.Cursor, s.drv.Mouse[0] = img.Pt(20, 20), true
	s.drv.Frames(1)
	s.drv.Cursor = p
	s.drv.Frames(3)
	s.release()
}

// takesDrops returns the options of a widget taking every drop, adding name
// to dropped for each.
func takesDrops(dropped *[]string, name string) []widget.WidgetOpt {
	return []widget.WidgetOpt{
		widget.WidgetOpts.CanDrop(func(*widget.DragAndDropDroppedEventArgs) bool { return true }),
		widget.WidgetOpts.Dropped(func(*widget.DragAndDropDroppedEventArgs) { *dropped = append(*dropped, name) }),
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
// drag asked of it as it is so, once it is shown or enabled; then a press
// does.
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
		widget.ButtonOpts.WidgetOpts(append(takesDrops(&dropped, "button"), widget.WidgetOpts.MinSize(100, 40))...))
	view := scrollView(t, append(takesDrops(&dropped, "view"), widget.WidgetOpts.MinSize(100, 40))...)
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
	target := widget.NewContainer(widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.MinSize(100, 40),
		widget.WidgetOpts.Dropped(func(*widget.DragAndDropDroppedEventArgs) { dropped = append(dropped, "target") })))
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
	child := widget.NewContainer(widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.MinSize(100, 40),
		widget.WidgetOpts.CanDrop(func(*widget.DragAndDropDroppedEventArgs) bool { return false }),
		widget.WidgetOpts.Dropped(func(*widget.DragAndDropDroppedEventArgs) { dropped = append(dropped, "child") })))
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
	size := widget.WidgetOpts.MinSize(100, 40)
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
		widget.ListOpts.Entries([]any{"a", "b", "c"}), widget.ListOpts.EntryLabelFunc(func(e any) string { return e.(string) }),
		widget.ListOpts.ContainerOpts(widget.ContainerOpts.WidgetOpts(append(takesDrops(&dropped, "list"), widget.WidgetOpts.MinSize(100, 80))...)))
	view := scrollView(t, widget.WidgetOpts.MinSize(100, 40))
	panel := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout(widget.RowLayoutOpts.Padding(widget.NewInsetsSimple(10)))),
		widget.ContainerOpts.WidgetOpts(takesDrops(&dropped, "panel")...))
	panel.AddChild(view)
	stack := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewStackedLayout()))
	stack.AddChild(widget.NewContainer(widget.ContainerOpts.WidgetOpts(append(takesDrops(&dropped, "under"), widget.WidgetOpts.MinSize(100, 40))...)),
		scrollView(t, widget.WidgetOpts.MinSize(100, 40)))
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
		window := func(x int, opts ...widget.WindowOpt) func(...widget.WidgetOpt) *widget.Window {
			return func(wopts ...widget.WidgetOpt) *widget.Window {
				box := widget.NewContainer(widget.ContainerOpts.WidgetOpts(append(wopts, widget.WidgetOpts.MinSize(100, 40))...))
				return widget.NewWindow(append(opts, widget.WindowOpts.Contents(box), widget.WindowOpts.Location(img.Rect(x, 0, x+100, 40)))...)
			}
		}
		dnd := widget.NewDragAndDrop(widget.DragAndDropOpts.ContentsCreator(&textDrag{}))
		root := widget.NewContainer(widget.ContainerOpts.WidgetOpts(takesDrops(&dropped, "root")...))
		ui := &ebitenui.UI{Container: root, PrimaryTheme: &widget.Theme{TextTheme: &widget.TextParams{Face: loadFont(t), Color: color.White}}}
		drv := uitest.New(t, 640, 480, ui.Update, ui.Draw)
		ui.AddWindow(window(300)(takesDrops(&dropped, "under")...))
		modal := window(450, widget.WindowOpts.Modal(), widget.WindowOpts.BlockLower(blocks))(takesDrops(&dropped, "modal")...)
		ui.AddWindow(modal)
		ui.AddWindow(window(0)(widget.WidgetOpts.EnableDragAndDrop(dnd)))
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
