package widget

import (
	"image"
	"math"
	"slices"

	"github.com/ebitenui/ebitenui/event"
	eimage "github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/input"
	"github.com/hajimehoshi/ebiten/v2"
)

// DragAndDrop drags from the widget it is given to
// (Opts.EnableDragAndDrop) contents its ContentsCreator makes, shown
// at the pointer, onto a drop target (Opts.Dropped) that takes them
// (Opts.CanDrop). A finger drags once held for the widget's long press
// (Opts.LongPressDuration), so a swipe still scrolls. The keys and the
// gamepads drag too (StartDragByKeys). Back cancels the drag.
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
	keysAsked            bool // StartDragByKeys asked for a drag
	byKeys               bool // the keys move the drag in progress
	longPressed          bool // the finger arming a drag held for its widget's long press
	keys                 dragKeys
	asked                DragAndDropDroppedEventArgs // the drop targets are asked with as the drag goes (ask)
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

// dragAndDropState runs a step of the drag of parent with the update's
// actions, and returns the state after, or nil to stay.
type dragAndDropState func(parent HasWidget, actions *Actions) dragAndDropState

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

// FocusFrame sets the frame drawn over the widget dragged from while its
// own focus stop holds the focus: the stop of a widget holding nothing that
// takes the focus, by which the keys and the gamepads reach it to pick it
// up; white over black, 3 pixels wide, by default.
func (o DragAndDropOptions) FocusFrame(frame *eimage.NineSlice) DragAndDropOpt {
	return func(d *DragAndDrop) {
		d.keys.frame = frame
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

// update runs the drag of parent, the widget dragged from, with the
// update's actions. A hidden or disabled widget drags nothing: a drag of
// it ends, canceled, as it is hidden or disabled, and a drag asked of it
// meanwhile doesn't start. One back in its UI after missing an update ends,
// canceled, the drag it was in.
func (d *DragAndDrop) update(parent HasWidget, actions *Actions) {
	w := parent.GetWidget()
	if !w.IsVisible() || w.IsDisabled() {
		if !d.off {
			d.off = true
			d.cancel(parent)
		}
		d.dndTriggered, d.keysAsked = false, false
		return
	}
	d.off = false
	if w.resumed {
		d.cancel(parent)
	}
	if newState := d.state(parent, actions); newState != nil {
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

// dropArgs returns the arguments of a drop from source, from srcX, srcY,
// at x, y, of the drag's data.
func dropArgs(source HasWidget, srcX, srcY, x, y int, data any) *DragAndDropDroppedEventArgs {
	return &DragAndDropDroppedEventArgs{
		Source:  source,
		SourceX: srcX,
		SourceY: srcY,
		TargetX: x,
		TargetY: y,
		Data:    data,
	}
}

// ask returns the arguments the drop targets are asked with, as the drag
// from source, from srcX, srcY, is at x, y: the same each update.
func (d *DragAndDrop) ask(source HasWidget, srcX, srcY, x, y int) *DragAndDropDroppedEventArgs {
	d.asked = DragAndDropDroppedEventArgs{Source: source, SourceX: srcX, SourceY: srcY, TargetX: x, TargetY: y, Data: d.dragData}
	return &d.asked
}

// takes reports whether target takes the drop args tells of from source:
// shown, enabled, in source's UI, reached at the drop's point, and taking
// it as its CanDropFunc says, or always without one.
func takes(target, source HasWidget, args *DragAndDropDroppedEventArgs) bool {
	w := target.GetWidget()
	return w.IsVisible() && !w.IsDisabled() && w.uiStateOf() == source.GetWidget().uiStateOf() &&
		w.reaches(args.TargetX, args.TargetY) && (w.canDrop == nil || w.canDrop(args))
}

// dropTarget returns the drop target the drop args tells of goes to from
// source, or nil: the one the keys chose, while it takes the drop, or the
// one the pointer at the drop's point reaches that takes it, the topmost
// and, of those holding one another, the innermost.
func (d *DragAndDrop) dropTarget(source HasWidget, args *DragAndDropDroppedEventArgs) HasWidget {
	if d.byKeys {
		if t := d.keys.target; t != nil && takes(t, source, args) {
			return t
		}
		return nil
	}
	for _, target := range slices.Backward(d.AvailableDropTargets) { // drawn last first: on top, inside
		if takes(target, source, args) {
			return target
		}
	}
	return nil
}

func (d *DragAndDrop) idleState() dragAndDropState {
	return func(parent HasWidget, _ *Actions) dragAndDropState {
		d.dragWidget, d.dragData = nil, nil
		d.byKeys, d.keys.target = false, nil
		w := parent.GetWidget()
		if s := d.keys.stop; s != nil && s.focused && w.Input().CommandJustPressed(input.CommandPress) {
			d.keysAsked = true // its own focus stop picked up
		}
		if d.keysAsked && !d.dndStopped {
			d.keysAsked, d.dndTriggered, d.byKeys = false, false, true
			c := rectCenter(w.Rect)
			return d.draggingState(c.X, c.Y, false)
		}
		d.keysAsked = false
		if (!w.Input().MouseButtonJustPressed(ebiten.MouseButtonLeft) && !d.dndTriggered) || d.dndStopped {
			d.dndStopped = false
			if d.window != nil {
				w.FireDragAndDropEvent(d.window, false, d)
				d.window = nil
			}
			return nil
		}

		x, y := w.Input().CursorPosition()
		if !w.In(x, y) && !d.dndTriggered {
			return nil
		}
		if !w.EffectiveInputLayer().ActiveFor(x, y, input.LayerEventTypeAny) {
			return nil
		}

		d.longPressed = false
		return d.dragArmedState(x, y, w.Input().TouchCount() > 0)
	}
}

// dragArmedState waits, a press down at srcX, srcY, for the pointer to go
// the start distance; a finger first for its long press.
func (d *DragAndDrop) dragArmedState(srcX int, srcY int, finger bool) dragAndDropState {
	return func(parent HasWidget, _ *Actions) dragAndDropState {
		in := parent.GetWidget().Input()
		if !in.MouseButtonPressed(ebiten.MouseButtonLeft) && !d.dndTriggered {
			return d.idleState()
		}
		if !d.dndTriggered {
			if finger && !d.longPressed {
				return nil
			}
			x, y := in.CursorPosition()
			dx, dy := math.Abs(float64(x-srcX)), math.Abs(float64(y-srcY))
			dist := math.Sqrt(dx*dx + dy*dy)
			if dist < float64(d.minDragStartDistance) || d.dragDisabled {
				return nil
			}
		}
		return d.draggingState(srcX, srcY, !d.dndTriggered)
	}
}

// draggingState drags from srcX, srcY the contents it makes as it starts:
// the pointer drops them as its left button changes from mousePressed, the
// keys by Activate.
func (d *DragAndDrop) draggingState(srcX int, srcY int, mousePressed bool) dragAndDropState {
	return func(parent HasWidget, actions *Actions) dragAndDropState {
		in := parent.GetWidget().Input()
		x, y := in.CursorPosition()

		d.dndTriggered = false

		if d.byKeys {
			at := d.moveByKeys(parent, actions, srcX, srcY)
			x, y = at.X, at.Y
			if actions.Take(ActionActivate) || in.CommandJustPressed(input.CommandPress) {
				return d.droppingState(srcX, srcY, x, y)
			}
		} else if in.MouseButtonPressed(ebiten.MouseButtonLeft) != mousePressed {
			return d.droppingState(srcX, srcY, x, y)
		}

		starting, shown := d.show(parent)
		if !shown {
			return d.idleState()
		}

		back := in.CommandPressed(input.CommandBack) || d.dndStopped
		if u, ok := d.contentsCreator.(DragContentsUpdater); ok && !starting {
			var element HasWidget
			if !back {
				element = d.dropTarget(parent, d.ask(parent, srcX, srcY, x, y))
			}
			u.Update(element != nil, element, d.dragData)
		}

		if back {
			actions.Take(ActionBack) // the drag's: the UI doesn't act on it too
			d.endDrag(false, parent, d.dragData)
			d.dragWidget, d.dragData = nil, nil
			return d.idleState()
		}

		d.place(x, y)
		return nil
	}
}

// show shows the drag's contents from parent, made as the drag starts:
// it asks the UI to show their window, which gives the drop targets, and
// asks again if the UI closed it as it changed. It reports whether the
// drag starts this update, and whether it shows: not when the contents
// creator makes none.
func (d *DragAndDrop) show(parent HasWidget) (starting, shown bool) {
	w := parent.GetWidget()
	if d.dragWidget != nil {
		if !d.window.inUI() {
			w.FireDragAndDropEvent(d.window, true, d)
		}
		return false, true
	}
	contents, data := d.contentsCreator.Create(parent)
	if contents == nil {
		return true, false
	}
	d.dragWidget, d.dragData = contents, data
	d.window = NewWindow(
		WindowOpts.CloseMode(WindowCloseNone),
		WindowOpts.Contents(contents),
		WindowOpts.BlockLower(false),
	)
	// Measured as placed, before the UI adds the window: with the theme of
	// the widget dragged from, as the UI's would be.
	d.window.GetContainer().GetWidget().SetUITheme(w.GetTheme())
	w.FireDragAndDropEvent(d.window, true, d)
	return true, true
}

// place places the drag's contents at x, y, as their origin and offset
// say.
func (d *DragAndDrop) place(x, y int) {
	sx, sy := d.dragWidget.PreferredSize()
	r := image.Rect(0, 0, sx, sy)
	r = r.Add(originAt(image.Pt(x, y), image.Pt(sx, sy), d.ContentsOriginHorizontal, d.ContentsOriginVertical))
	r = r.Add(d.Offset)
	d.window.SetLocation(r)
	d.dragWidget.SetLocation(r)
}

// droppingState drops the drag's contents, from srcX, srcY, at x, y: on
// the drop target there (dropTarget), or nowhere.
func (d *DragAndDrop) droppingState(srcX int, srcY int, x int, y int) dragAndDropState {
	return func(parent HasWidget, _ *Actions) dragAndDropState {
		args := dropArgs(parent, srcX, srcY, x, y, d.dragData)
		dropSuccessful := false
		if target := d.dropTarget(parent, args); target != nil && target.GetWidget().drop != nil {
			args.Target = target
			e := &event.Event{}
			event.AddEventHandlerOneShot(e, func(any) {
				target.GetWidget().drop(args)
			})
			e.Fire(parent.GetWidget().Queue(), nil)
			dropSuccessful = true
		}
		d.endDrag(dropSuccessful, parent, d.dragData)
		d.dragWidget, d.dragData = nil, nil

		d.dndStopped = false
		if d.window != nil {
			parent.GetWidget().FireDragAndDropEvent(d.window, false, d)
			d.window = nil
		}

		return d.idleState()
	}
}
