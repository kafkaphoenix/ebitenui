package widget

import (
	"image"

	eimage "github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/internal/nav"
	"github.com/hajimehoshi/ebiten/v2"
)

// The keys and the gamepads drag as the pointer does: Activate picks up the
// drag source holding the focus (ebitenui.UI), the directions take the
// contents from drop target to drop target, Activate drops them and Back
// cancels the drag. A drag source holding nothing that takes the focus is
// a focus stop of its own, framed while it holds the focus, where Press
// picks it up too; Press also drops.

// dragKeys is what a drag keeps for the keys: the drop target they chose,
// and the source's own focus stop and how it is framed.
type dragKeys struct {
	target HasWidget  // nil for none: the contents show over the source
	stop   *dragFocus // made as first given (focusStop)
	frame  *eimage.NineSlice
	edge   *eimage.NineSlice // the frame without one, made as first drawn
}

// dragWays are the direction actions and the ways they take a drag.
var dragWays = [...]struct {
	action Action
	way    image.Point
}{
	{ActionUp, image.Pt(0, -1)},
	{ActionDown, image.Pt(0, 1)},
	{ActionLeft, image.Pt(-1, 0)},
	{ActionRight, image.Pt(1, 0)},
}

// StartDragByKeys starts a drag from the widget that the keys and the
// gamepads move, as Activate on the widget holding the focus does
// (ebitenui.UI), and Press on the widget's own focus stop: the contents
// show over the widget, each direction takes them to the nearest drop
// target that way that takes them, Activate or Press drops them there, or
// nowhere over the widget, and Back cancels the drag. The pointer moves
// nothing meanwhile.
func (d *DragAndDrop) StartDragByKeys() {
	d.keysAsked = true
}

// moveByKeys takes the update's direction actions and moves the keys'
// choice the way they point together, to the nearest drop target there
// that takes the drop from source, from srcX, srcY, at its center: from
// the target chosen, or from source; with none that way the choice stays.
// It returns where the drag is: the center of the target chosen, while it
// takes the drop, or else of source, which then has none chosen.
func (d *DragAndDrop) moveByKeys(source HasWidget, actions *Actions, srcX, srcY int) image.Point {
	k := &d.keys
	var way image.Point
	for _, w := range dragWays {
		if actions.Take(w.action) {
			way = way.Add(w.way)
		}
	}
	args := d.ask(source, srcX, srcY, 0, 0)
	if way != (image.Point{}) {
		from := source.GetWidget().Rect
		if k.target != nil {
			from = k.target.GetWidget().Rect
		}
		next, ok := nav.Nearest(from, way, d.AvailableDropTargets, func(t HasWidget) (image.Rectangle, bool) {
			at := rectCenter(t.GetWidget().Rect)
			args.TargetX, args.TargetY = at.X, at.Y
			return t.GetWidget().Rect, takes(t, source, args)
		})
		if ok {
			k.target = next
		}
	}
	if k.target != nil {
		at := rectCenter(k.target.GetWidget().Rect)
		args.TargetX, args.TargetY = at.X, at.Y
		if takes(k.target, source, args) {
			return at
		}
		k.target = nil
	}
	return rectCenter(source.GetWidget().Rect)
}

// dragFocus is a drag source's own focus stop, for a source holding
// nothing that takes the focus (appendFocusers): Activate or Press on it
// picks the source up.
type dragFocus struct {
	w *Widget
	stopState
}

func (f *dragFocus) GetWidget() *Widget { return f.w }

func (f *dragFocus) Focus(focused bool) { f.setFocus(f, f.w, focused) }

func (f *dragFocus) TabOrder() int { return 0 }

// focusStop returns the own focus stop of w, the drag's source, made as
// first asked.
func (d *DragAndDrop) focusStop(w *Widget) *dragFocus {
	if d.keys.stop == nil {
		d.keys.stop = &dragFocus{w: w}
	}
	return d.keys.stop
}

// drawFocus frames source, the drag's, while its own focus stop holds the
// focus, faded as a container source is: with the drag's FocusFrame, else
// white over black, 3 pixels wide.
func (d *DragAndDrop) drawFocus(screen *ebiten.Image, source HasWidget) {
	k := &d.keys
	if k.stop == nil || !k.stop.focused {
		return
	}
	frame := k.frame
	if frame == nil {
		if k.edge == nil {
			k.edge = focusEdge(0)
		}
		frame = k.edge
	}
	alpha := float32(1)
	if c, ok := source.(*Container); ok {
		alpha = c.Opacity()
	}
	drawFaded(screen, frame, k.stop.w.Rect, alpha)
}

// rectCenter returns the center of r.
func rectCenter(r image.Rectangle) image.Point {
	return image.Pt((r.Min.X+r.Max.X)/2, (r.Min.Y+r.Max.Y)/2)
}
