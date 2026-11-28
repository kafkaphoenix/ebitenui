package widget

import (
	"image"
	"math"

	"github.com/ebitenui/ebitenui/event"
	"github.com/ebitenui/ebitenui/input"
	"github.com/hajimehoshi/ebiten/v2"
)

type DragAndDrop struct {
	dragLayer input.Layer // the dragged widget's input layer, kept from frame to frame

	ContentsOriginVertical   Anchor
	ContentsOriginHorizontal Anchor
	Offset                   image.Point

	AvailableDropTargets []HasWidget
	contentsCreator      DragContentsCreator
	minDragStartDistance int
	state                dragAndDropState
	dragWidget           *Container
	window               *Window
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

func (d *DragAndDrop) SetupInputLayer(layers *input.Layers) {
	if d.dragWidget != nil {
		d.dragLayer = input.Layer{ // kept, not made each frame
			DebugLabel: "drag widget",
			EventTypes: input.LayerEventTypeAll,
			BlockLower: true,
			FullScreen: true,
		}
		d.dragWidget.GetWidget().ElevateToNewInputLayer(layers, &d.dragLayer)
	}
}

func (d *DragAndDrop) Update(parent HasWidget) {
	newState, _ := d.state(parent)
	if newState != nil {
		d.state = newState
	}
}

func (d *DragAndDrop) idleState() dragAndDropState {
	return func(parent HasWidget) (dragAndDropState, bool) {
		d.dragWidget = nil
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

		if dragWidget == nil {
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
		}

		defer func() {
			d.dragWidget = dragWidget
		}()

		if u, ok := d.contentsCreator.(DragContentsUpdater); ok {
			droppable := false
			var element HasWidget

			if !parent.GetWidget().Input().KeyPressed(ebiten.KeyEscape) && !d.dndStopped {
				args := &DragAndDropDroppedEventArgs{
					Source:  parent,
					SourceX: srcX,
					SourceY: srcY,
					TargetX: x,
					TargetY: y,
					Data:    dragData,
				}
				for _, target := range d.AvailableDropTargets {
					if target.GetWidget().GetVisibility() == VisibilityHide {
						continue
					}
					if !target.GetWidget().In(x, y) {
						continue
					}
					if !target.GetWidget().EffectiveInputLayer().ActiveFor(x, y, input.LayerEventTypeAny) {
						continue
					}
					if target.GetWidget().canDrop(args) {
						droppable = true
						element = target
						break
					}
				}
			}
			u.Update(droppable, element, dragData)
		}

		if parent.GetWidget().Input().KeyPressed(ebiten.KeyEscape) || d.dndStopped {
			if dce, ok := d.contentsCreator.(DragContentsEnder); ok {
				e := &event.Event{}
				event.AddEventHandlerOneShot(e, func(_ any) {
					dce.EndDrag(false, parent, dragData)
				})
				e.Fire(nil)
			}

			return d.idleState(), false
		}

		sx, sy := dragWidget.PreferredSize()
		r := image.Rect(0, 0, sx, sy)
		r = r.Add(d.processContentsPosition(image.Point{x, y}, sx, sy))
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
		for _, target := range d.AvailableDropTargets {
			if target.GetWidget().GetVisibility() == VisibilityHide {
				continue
			}
			if !target.GetWidget().In(x, y) {
				continue
			}
			if !target.GetWidget().EffectiveInputLayer().ActiveFor(x, y, input.LayerEventTypeAny) {
				continue
			}
			if target.GetWidget().canDrop(args) {
				if target.GetWidget().drop != nil {
					args.Target = target
					e := &event.Event{}
					event.AddEventHandlerOneShot(e, func(_ any) {
						target.GetWidget().drop(args)
					})
					e.Fire(nil)
					dropSuccessful = true
				}
				break
			}
		}

		if dce, ok := d.contentsCreator.(DragContentsEnder); ok {
			e := &event.Event{}
			event.AddEventHandlerOneShot(e, func(_ any) {
				dce.EndDrag(dropSuccessful, parent, dragData)
			})
			e.Fire(nil)
		}

		d.dndStopped = false
		if d.window != nil {
			parent.GetWidget().FireDragAndDropEvent(d.window, false, d)
			d.window = nil
		}

		return d.idleState(), false
	}
}
func (d *DragAndDrop) processContentsPosition(p image.Point, sx int, sy int) image.Point {
	switch d.ContentsOriginVertical {
	case AnchorStart:
		switch d.ContentsOriginHorizontal {
		case AnchorStart:
			// Do nothing
		case AnchorCenter:
			p.X -= (sx / 2)
		case AnchorEnd:
			p.X -= sx
		}
	case AnchorCenter:
		switch d.ContentsOriginHorizontal {
		case AnchorStart:
			p.Y -= (sy / 2)
		case AnchorCenter:
			p.X -= (sx / 2)
			p.Y -= (sy / 2)
		case AnchorEnd:
			p.X -= sx
			p.Y -= (sy / 2)
		}
	case AnchorEnd:
		switch d.ContentsOriginHorizontal {
		case AnchorStart:
			p.Y -= sy
		case AnchorCenter:
			p.X -= (sx / 2)
			p.Y -= sy
		case AnchorEnd:
			p.X -= sx
			p.Y -= sy
		}
	}
	return p
}
