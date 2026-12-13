package widget

import (
	"image"
	"math"
	"slices"

	"github.com/ebitenui/ebitenui/event"
	"github.com/ebitenui/ebitenui/input"
	"github.com/hajimehoshi/ebiten/v2"
)

// DragAndDrop drags from the widget it is given to
// (Opts.EnableDragAndDrop) contents its ContentsCreator makes, shown
// at the pointer, onto a drop target (Opts.Dropped) that takes them
// (Opts.CanDrop). Back cancels the drag.
type DragAndDrop struct {
	ContentsOriginVertical   Anchor
	ContentsOriginHorizontal Anchor
	Offset                   image.Point

	// AvailableDropTargets are the widgets a drop may go to, bottom to top
	// as their input layers stack. The UI sets them as a drag starts.
	AvailableDropTargets []HasWidget
	contentsCreator      DragContentsCreator
	minDragStartDistance int
	state                dragAndDropState
	dragWidget           *Container
	dragData             any // the data of the drag in progress
	window               *Window
	off                  bool // its widget hidden or disabled, as last updated
	dndTriggered         bool
	dndStopped           bool
	dragDisabled         bool
}

// DragAndDropOpt is an option of NewDragAndDrop: it configures the drag and
// drop.
type DragAndDropOpt func(d *DragAndDrop)

// DragAndDropOptions is the type of DragAndDropOpts, whose methods are the
// options of NewDragAndDrop.
type DragAndDropOptions struct {
}

// DragAndDropOpts holds the options of NewDragAndDrop.
var DragAndDropOpts DragAndDropOptions

// DragContentsCreator makes what a drag shows: Create returns, for the
// widget dragged from, the container shown at the pointer and the drag's
// data, or a nil container for no drag. It may also be a
// DragContentsUpdater and a DragContentsEnder.
type DragContentsCreator interface {
	Create(HasWidget) (*Container, any)
}

// DragContentsUpdater is a DragContentsCreator told of the drag as it goes.
type DragContentsUpdater interface {
	// Update is called as the contents are dragged: droppable is whether
	// they may be dropped where they are, target the widget they would be
	// dropped on, if droppable, and data the drag's data.
	Update(droppable bool, target HasWidget, data any)
}

// DragContentsEnder is a DragContentsCreator told of the drag's end.
type DragContentsEnder interface {
	// EndDrag is called as the drag ends: dropped is whether the drop
	// succeeded, source the widget dragged from and data the drag's data.
	EndDrag(dropped bool, source HasWidget, data any)
}

type dragAndDropState func(HasWidget) (dragAndDropState, bool)

// NewDragAndDrop makes a drag and drop with the given options;
// ContentsCreator is required.
func NewDragAndDrop(opts ...DragAndDropOpt) *DragAndDrop {
	d := &DragAndDrop{
		minDragStartDistance:     15,
		ContentsOriginVertical:   AnchorCenter,
		ContentsOriginHorizontal: AnchorCenter,
		Offset:                   image.Point{0, 0},
	}
	d.state = d.idleState()

	for _, o := range opts {
		o(d)
	}

	d.Validate()

	return d
}

// Validate panics if the drag and drop has no ContentsCreator.
func (d *DragAndDrop) Validate() {
	if d.contentsCreator == nil {
		panic("DragAndDrop: ContentsCreator is required.")
	}
}

// ContentsCreator sets what makes a drag's contents and data; it is
// required.
func (o DragAndDropOptions) ContentsCreator(c DragContentsCreator) DragAndDropOpt {
	return func(d *DragAndDrop) {
		d.contentsCreator = c
	}
}

// MinDragStartDistance sets how far, in pixels, the pointer must move
// pressed before a drag starts; 15 by default.
func (o DragAndDropOptions) MinDragStartDistance(d int) DragAndDropOpt {
	return func(dnd *DragAndDrop) {
		dnd.minDragStartDistance = d
	}
}

// ContentsOriginVertical sets which point of the contents, up and down,
// goes at the pointer; the center by default.
func (o DragAndDropOptions) ContentsOriginVertical(contentsOriginVertical Anchor) DragAndDropOpt {
	return func(t *DragAndDrop) {
		t.ContentsOriginVertical = contentsOriginVertical
	}
}

// ContentsOriginHorizontal sets which point of the contents, across, goes
// at the pointer; the center by default.
func (o DragAndDropOptions) ContentsOriginHorizontal(contentsOriginHorizontal Anchor) DragAndDropOpt {
	return func(t *DragAndDrop) {
		t.ContentsOriginHorizontal = contentsOriginHorizontal
	}
}

// Offset sets how far from the pointer the contents show.
func (o DragAndDropOptions) Offset(off image.Point) DragAndDropOpt {
	return func(t *DragAndDrop) {
		t.Offset = off
	}
}

// DisableDrag keeps a drag of the pointer from starting a drag: StartDrag
// starts one, as to click to pick up and click to drop.
func (o DragAndDropOptions) DisableDrag() DragAndDropOpt {
	return func(t *DragAndDrop) {
		t.dragDisabled = true
	}
}

// StartDrag starts a drag from the widget, without a press moving: started
// on a left click, put it in the button's released event so the press
// doesn't drag too.
func (d *DragAndDrop) StartDrag() {
	d.dndTriggered = true
}

// StopDrag cancels the drag in progress, as Back does: it drops nowhere.
func (d *DragAndDrop) StopDrag() {
	d.dndStopped = true
}

// Update runs the drag of parent, the widget dragged from. A hidden or
// disabled widget drags nothing: a drag of it ends, canceled, as it is
// hidden or disabled, and a drag asked of it meanwhile doesn't start. One
// back in its UI after missing an update ends, canceled, the drag it was
// in.
func (d *DragAndDrop) Update(parent HasWidget) {
	w := parent.GetWidget()
	if !w.IsVisible() || w.IsDisabled() {
		if !d.off {
			d.off = true
			d.cancel(parent)
		}
		d.dndTriggered = false
		return
	}
	d.off = false
	if w.resumed {
		d.cancel(parent)
	}
	if newState, _ := d.state(parent); newState != nil {
		d.state = newState
	}
}

// cancel ends the drag in progress, or armed, canceled, and closes what
// it shows.
func (d *DragAndDrop) cancel(parent HasWidget) {
	if d.dragWidget != nil {
		d.endDrag(false, parent, d.dragData)
	}
	if d.window != nil {
		parent.GetWidget().FireDragAndDropEvent(d.window, false, d)
		d.window = nil
	}
	d.dragWidget, d.dragData = nil, nil
	d.state = d.idleState()
}

// endDrag tells the contents, if they are a DragContentsEnder, that their
// drag from source ended: dropped or not.
func (d *DragAndDrop) endDrag(dropped bool, source HasWidget, data any) {
	if dce, ok := d.contentsCreator.(DragContentsEnder); ok {
		e := &event.Event{}
		event.AddEventHandlerOneShot(e, func(any) {
			dce.EndDrag(dropped, source, data)
		})
		e.Fire(source.GetWidget().Queue(), nil)
	}
}

// targetAt returns the drop target the pointer at x, y reaches that takes
// the drop args tells of, as its CanDropFunc says or always without one:
// the topmost and, of those holding one another, the innermost; shown,
// enabled, in the UI of source, the widget dragged from. Nil if none does.
func (d *DragAndDrop) targetAt(x, y int, source HasWidget, args *DragAndDropDroppedEventArgs) HasWidget {
	ui := source.GetWidget().uiStateOf()
	for _, target := range slices.Backward(d.AvailableDropTargets) { // drawn last first: on top, inside
		w := target.GetWidget()
		if w.IsVisible() && !w.IsDisabled() && w.uiStateOf() == ui && w.reaches(x, y) && (w.canDrop == nil || w.canDrop(args)) {
			return target
		}
	}
	return nil
}

func (d *DragAndDrop) idleState() dragAndDropState {
	return func(parent HasWidget) (dragAndDropState, bool) {
		d.dragWidget, d.dragData = nil, nil
		if (!parent.GetWidget().Input().MouseButtonJustPressed(ebiten.MouseButtonLeft) && !d.dndTriggered) || d.dndStopped {
			d.dndStopped = false
			if d.window != nil {
				parent.GetWidget().FireDragAndDropEvent(d.window, false, d)
				d.window = nil
			}
			return nil, false
		}

		x, y := parent.GetWidget().Input().CursorPosition()
		if !parent.GetWidget().In(x, y) && !d.dndTriggered {
			return nil, false
		}
		if !parent.GetWidget().EffectiveInputLayer().ActiveFor(x, y, input.LayerEventTypeAny) {
			return nil, false
		}

		return d.dragArmedState(x, y), true
	}
}

func (d *DragAndDrop) dragArmedState(srcX int, srcY int) dragAndDropState {
	return func(parent HasWidget) (dragAndDropState, bool) {
		if !parent.GetWidget().Input().MouseButtonPressed(ebiten.MouseButtonLeft) && !d.dndTriggered {
			return d.idleState(), false
		}
		if !d.dndTriggered {
			x, y := parent.GetWidget().Input().CursorPosition()
			dx, dy := math.Abs(float64(x-srcX)), math.Abs(float64(y-srcY))
			dist := math.Sqrt(dx*dx + dy*dy)
			if dist < float64(d.minDragStartDistance) || d.dragDisabled {
				return nil, false
			}
		}
		return d.draggingState(srcX, srcY, nil, nil, !d.dndTriggered), true
	}
}

func (d *DragAndDrop) draggingState(srcX int, srcY int, dragWidget *Container, dragData any, mousePressed bool) dragAndDropState {
	return func(parent HasWidget) (dragAndDropState, bool) {
		x, y := parent.GetWidget().Input().CursorPosition()

		d.dndTriggered = false

		if parent.GetWidget().Input().MouseButtonPressed(ebiten.MouseButtonLeft) != mousePressed {
			return d.droppingState(srcX, srcY, x, y, dragData), true
		}

		starting := dragWidget == nil // the drop targets come as its window shows
		if starting {
			dragWidget, dragData = d.contentsCreator.Create(parent)
			if dragWidget == nil {
				return d.idleState(), false
			}
			d.window = NewWindow(
				WindowOpts.CloseMode(WindowCloseNone),
				WindowOpts.Contents(dragWidget),
				WindowOpts.BlockLower(false),
			)
			// Measured below, before the UI adds the window: with the
			// theme of the widget dragged from, as the UI's would be.
			d.window.GetContainer().GetWidget().SetUITheme(parent.GetWidget().GetTheme())
			parent.GetWidget().FireDragAndDropEvent(d.window, true, d)
		} else if !d.window.inUI() { // closed by its UI as it changed: back, over the drop targets there are now
			parent.GetWidget().FireDragAndDropEvent(d.window, true, d)
		}

		defer func() {
			d.dragWidget, d.dragData = dragWidget, dragData
		}()

		if u, ok := d.contentsCreator.(DragContentsUpdater); ok && !starting {
			droppable := false
			var element HasWidget

			if !parent.GetWidget().Input().CommandPressed(input.CommandBack) && !d.dndStopped {
				args := &DragAndDropDroppedEventArgs{
					Source:  parent,
					SourceX: srcX,
					SourceY: srcY,
					TargetX: x,
					TargetY: y,
					Data:    dragData,
				}
				element = d.targetAt(x, y, parent, args)
				droppable = element != nil
			}
			u.Update(droppable, element, dragData)
		}

		if parent.GetWidget().Input().CommandPressed(input.CommandBack) || d.dndStopped {
			d.endDrag(false, parent, dragData)
			return d.idleState(), false
		}

		sx, sy := dragWidget.PreferredSize()
		r := image.Rect(0, 0, sx, sy)
		r = r.Add(originAt(image.Pt(x, y), image.Pt(sx, sy), d.ContentsOriginHorizontal, d.ContentsOriginVertical))
		r = r.Add(d.Offset)
		d.window.SetLocation(r)
		dragWidget.SetLocation(r)

		return d.draggingState(srcX, srcY, dragWidget, dragData, mousePressed), false
	}
}

func (d *DragAndDrop) droppingState(srcX int, srcY int, x int, y int, dragData any) dragAndDropState {
	return func(parent HasWidget) (dragAndDropState, bool) {
		args := &DragAndDropDroppedEventArgs{
			Source:  parent,
			SourceX: srcX,
			SourceY: srcY,
			TargetX: x,
			TargetY: y,
			Data:    dragData,
		}
		dropSuccessful := false
		if target := d.targetAt(x, y, parent, args); target != nil && target.GetWidget().drop != nil {
			args.Target = target
			e := &event.Event{}
			event.AddEventHandlerOneShot(e, func(any) {
				target.GetWidget().drop(args)
			})
			e.Fire(parent.GetWidget().Queue(), nil)
			dropSuccessful = true
		}
		d.endDrag(dropSuccessful, parent, dragData)

		d.dndStopped = false
		if d.window != nil {
			parent.GetWidget().FireDragAndDropEvent(d.window, false, d)
			d.window = nil
		}

		return d.idleState(), false
	}
}
