package widget

import (
	"image"
	"math"
	"slices"

	"github.com/ebitenui/ebitenui/event"
	"github.com/ebitenui/ebitenui/input"
	"github.com/hajimehoshi/ebiten/v2"
)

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

type DragAndDropOpt func(d *DragAndDrop)

type DragAndDropOptions struct {
}

var DragAndDropOpts DragAndDropOptions

type DragContentsCreator interface {
	Create(HasWidget) (*Container, any)
}

type DragContentsUpdater interface {
	// Update is called as the contents are dragged: droppable is whether
	// they may be dropped where they are, target the widget they would be
	// dropped on, if droppable, and data the drag's data.
	Update(droppable bool, target HasWidget, data any)
}

type DragContentsEnder interface {
	// EndDrag is called as the drag ends: dropped is whether the drop
	// succeeded, source the widget dragged from and data the drag's data.
	EndDrag(dropped bool, source HasWidget, data any)
}

type dragAndDropState func(HasWidget) (dragAndDropState, bool)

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

func (d *DragAndDrop) Validate() {
	if d.contentsCreator == nil {
		panic("DragAndDrop: ContentsCreator is required.")
	}
}

func (o DragAndDropOptions) ContentsCreator(c DragContentsCreator) DragAndDropOpt {
	return func(d *DragAndDrop) {
		d.contentsCreator = c
	}
}

// The minimum distance in pixels a user must drag their cursor to display the dragged element.
//
//	Optional - Defaults to 15 pixels
func (o DragAndDropOptions) MinDragStartDistance(d int) DragAndDropOpt {
	return func(dnd *DragAndDrop) {
		dnd.minDragStartDistance = d
	}
}

// The vertical position of the anchor on the tooltip.
//
//	Optional - Defaults to AnchorCenter
func (o DragAndDropOptions) ContentsOriginVertical(contentsOriginVertical Anchor) DragAndDropOpt {
	return func(t *DragAndDrop) {
		t.ContentsOriginVertical = contentsOriginVertical
	}
}

// The horizontal position of the anchor on the tooltip.
//
//	Optional - Defaults to AnchorCenter
func (o DragAndDropOptions) ContentsOriginHorizontal(contentsOriginHorizontal Anchor) DragAndDropOpt {
	return func(t *DragAndDrop) {
		t.ContentsOriginHorizontal = contentsOriginHorizontal
	}
}

// The X/Y offsets from the Tooltip anchor point.
func (o DragAndDropOptions) Offset(off image.Point) DragAndDropOpt {
	return func(t *DragAndDrop) {
		t.Offset = off
	}
}

// Disable Drag to start Drag and Drop.
// You may use the "StartDrag()" method on this object or the
// to begin the drag operation.
//
//	Expected use-case: click to pick up, click to drop.
func (o DragAndDropOptions) DisableDrag() DragAndDropOpt {
	return func(t *DragAndDrop) {
		t.dragDisabled = true
	}
}

// To avoid conflicting with dragging, if you trigger it on left click you should put the trigger in the button released event.
func (d *DragAndDrop) StartDrag() {
	d.dndTriggered = true
}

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
		e.Fire(nil)
	}
}

// targetAt returns the drop target the pointer at x, y reaches that takes
// the drop args tells of, the topmost and, of those holding one another,
// the innermost: shown, enabled, in the UI of source, the widget dragged
// from; nil if none does.
func (d *DragAndDrop) targetAt(x, y int, source HasWidget, args *DragAndDropDroppedEventArgs) HasWidget {
	ui := source.GetWidget().uiStateOf()
	for _, target := range slices.Backward(d.AvailableDropTargets) { // drawn last first: on top, inside
		w := target.GetWidget()
		if w.IsVisible() && !w.IsDisabled() && w.uiStateOf() == ui && w.reaches(x, y) && w.canDrop(args) {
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
			e.Fire(nil)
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
