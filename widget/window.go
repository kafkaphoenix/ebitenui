package widget

import (
	"image"

	"github.com/ebitenui/ebitenui/event"
	"github.com/ebitenui/ebitenui/input"
	"github.com/hajimehoshi/ebiten/v2"
)

// WindowCloseMode is whether a click closes a window
// (WindowOpts.CloseMode).
type WindowCloseMode int

const (
	// WindowCloseNone closes the window on no click: only as told, by
	// Window.Close or its close button.
	WindowCloseNone WindowCloseMode = iota
	// WindowCloseClick closes the window on a click anywhere: a press it
	// saw shown, released.
	WindowCloseClick
	// WindowCloseClickOut closes the window on a click outside it: a press
	// it saw shown, released out of it.
	WindowCloseClickOut
)

// RemoveWindowFunc closes a window, as UI.AddWindow returns it.
type RemoveWindowFunc func()

// WindowDraggedEventArgs are the arguments of a window's DragEvent: how
// far the pointer dragging it moved since the last.
type WindowDraggedEventArgs struct {
	Window *Window
	Diff   image.Point
}

// WindowDraggedHandlerFunc is a function told of each move of a window's
// drag (WindowOpts.DragHandler).
type WindowDraggedHandlerFunc func(args *WindowDraggedEventArgs)

// WindowChangedEventArgs are the arguments of a window's MoveEvent and
// ResizeEvent: the window and its rectangle on the screen.
type WindowChangedEventArgs struct {
	Window *Window
	Rect   image.Rectangle
}

// WindowChangedHandlerFunc is a function told of a window moved or resized
// (WindowOpts.MoveHandler, WindowOpts.ResizeHandler).
type WindowChangedHandlerFunc func(args *WindowChangedEventArgs)

// WindowClosedEventArgs are the arguments of a window's ClosedEvent: the
// window closed.
type WindowClosedEventArgs struct {
	Window *Window
}

// WindowClosedHandlerFunc is a function told of a window closed
// (WindowOpts.ClosedHandler).
type WindowClosedHandlerFunc func(args *WindowClosedEventArgs)

// Window shows its contents over the UI's container, under a title bar if
// it has one; UI.AddWindow opens it. It can be dragged by its title bar,
// resized by its edges, modal, kept at a place on the screen, and eased in
// and out.
type Window struct {
	layer input.Layer // the window's input layer, kept from frame to frame

	ResizeEvent *event.Event
	// DragEvent tells of each move of a drag by the title bar, as the
	// window moves, with WindowDraggedEventArgs; MoveEvent tells of the
	// drag once it ends. A handler may place the window anew, as on a
	// grid: the drag places it from where it was pressed, as far as the
	// pointer moved since.
	DragEvent   *event.Event
	MoveEvent   *event.Event
	ClosedEvent *event.Event
	// MinimizedEvent tells of the window minimized or shown again
	// (SetMinimized), with WindowMinimizedEventArgs.
	MinimizedEvent *event.Event

	Modal      bool
	Contents   Containerer
	TitleBar   Containerer
	Draggable  bool
	Resizeable bool
	MinSize    *image.Point
	MaxSize    *image.Point
	Dynamic    bool
	// Anchor, when set, keeps the window at a place on the screen (see
	// WindowOpts.Anchor).
	Anchor    *WindowAnchor
	DrawLayer int
	// Used to indicate this window should close if other windows close.
	Ephemeral bool
	// FocusOnOpen, when set, takes the focus as the window opens in a UI;
	// as the window closes, the focus goes back to the widget focused
	// before, unless it moved out of the window meanwhile.
	FocusOnOpen Focuser

	// INTERNAL USE ONLY: Used to indicate that this window is the currently focused window.
	FocusedWindow bool
	// Sets whether the window should move to the top of the draw order when clicked
	// Default: false.
	DisableRelayering bool

	closeMode WindowCloseMode
	closeFunc RemoveWindowFunc
	container Containerer

	titleBarHeight int
	title          *windowTitle // the title bar Title builds
	titleButtons   struct{ close, minimize bool }
	definedParams  *WindowParams
	minimized      bool
	restoreHeight  int // the height to show again at, once minimized
	showGrip       bool
	grip           *windowGrip  // the grip ResizeGrip shows, of a resizeable window
	stop           *windowFocus // the window's own focus stop (FocusStop), once given

	startingPoint  image.Point // where the press dragging or resizing the window began
	draggedTo      image.Point // where the pointer dragging the window last moved it
	dragging       bool
	resizing       bool
	resizingWidth  bool
	resizingHeight bool
	blockLower     bool
	pressRect      image.Rectangle // where the window was placed as the press dragging or resizing it began
	edges          [3]input.Layer  // a resizeable window's right and bottom edges and its corner, over its contents

	// The transition in and out, if any (see window_transition.go).
	transition      *WindowTransition
	transitionEnded *event.Event
	progress        int         // updates of the way in run, from 0 to the duration
	closing         bool        // running the way out
	shownAt         image.Point // the offset the window shows at, from its place
	pressSeen       bool        // a press seen shown, by a window closing on a click
	open            bool        // opened by its UI and not closed since: closed, it tells it once
	remove          func()      // removes the window from its UI, once out

	placing []func() // Location's and Size's, run once the window is built, after MinSize's and MaxSize's
}

// WindowOpt is an option of NewWindow: it configures the window.
type WindowOpt func(w *Window)

// WindowOptions is the type of WindowOpts, whose methods are the options of
// NewWindow.
type WindowOptions struct {
}

// WindowOpts holds the options of NewWindow.
var WindowOpts WindowOptions

// NewWindow makes a window with the given options; Contents is required.
// UI.AddWindow opens it.
func NewWindow(opts ...WindowOpt) *Window {
	w := &Window{
		DragEvent:      &event.Event{},
		MoveEvent:      &event.Event{},
		ResizeEvent:    &event.Event{},
		ClosedEvent:    &event.Event{},
		MinimizedEvent: &event.Event{},
		blockLower:     true,
	}
	for _, o := range opts {
		o(w)
	}

	w.Validate()

	w.createWidget()
	for _, place := range w.placing {
		place()
	}
	w.placing = nil
	return w
}

// Validate panics if the window has no contents.
func (w *Window) Validate() {
	if w.Contents == nil {
		panic("Window: Contents is required.")
	}
}

// closeOnClick closes a window that closes on a click, anywhere or out of
// it, as a press it saw shown is released: anywhere, or out of it.
func (w *Window) closeOnClick() {
	if w.closeMode != WindowCloseClick && w.closeMode != WindowCloseClickOut {
		return
	}
	cw := w.container.GetWidget()
	in := cw.Input()
	if !cw.IsVisible() {
		w.pressSeen = false
		return
	}
	if in.MouseButtonJustPressed(ebiten.MouseButtonLeft) {
		w.pressSeen = true
	}
	if !w.pressSeen || in.MouseButtonPressed(ebiten.MouseButtonLeft) {
		return
	}
	w.pressSeen = false
	if x, y := in.CursorPosition(); (w.closeMode == WindowCloseClick || !cw.In(x, y)) && w.closeFunc != nil {
		w.closeFunc()
	}
}

// Contents sets the container of the window's body; it is required.
func (o WindowOptions) Contents(c Containerer) WindowOpt {
	return func(w *Window) {
		w.Contents = c
	}
}

// TitleBar sets the container of the window's title bar, height pixels
// tall.
func (o WindowOptions) TitleBar(tb Containerer, height int) WindowOpt {
	return func(w *Window) {
		w.TitleBar = tb
		w.titleBarHeight = height
	}
}

// Modal makes the window modal: while it is open, nothing under it takes
// input.
func (o WindowOptions) Modal() WindowOpt {
	return func(w *Window) {
		w.Modal = true
	}
}

// FocusOnOpen has f take the focus as the window opens in a UI, and the
// focus go back to the widget focused before as the window closes, unless
// it moved out of the window meanwhile (Window.FocusOnOpen).
func (o WindowOptions) FocusOnOpen(f Focuser) WindowOpt {
	return func(w *Window) {
		w.FocusOnOpen = f
	}
}

// Draggable lets the window be dragged by its title bar; a window with no
// title bar, or kept at an Anchor, can't be.
func (o WindowOptions) Draggable() WindowOpt {
	return func(w *Window) {
		w.Draggable = true
	}
}

// Movable reports whether the player can move the window, by its title
// bar or the keys: Draggable, and not kept at an Anchor.
func (w *Window) Movable() bool {
	return w.Draggable && w.Anchor == nil
}

// Resizeable lets the window be resized by dragging its right or bottom
// edge, or its corner.
func (o WindowOptions) Resizeable() WindowOpt {
	return func(w *Window) {
		w.Resizeable = true
	}
}

// BlockLower sets whether the window keeps input from what is under it; it
// does by default.
func (o WindowOptions) BlockLower(blockLower bool) WindowOpt {
	return func(w *Window) {
		w.blockLower = blockLower
	}
}

// DisableRelayering keeps the window in its place in the draw order when
// clicked; by default it moves to the top.
func (o WindowOptions) DisableRelayering(disableRelayering bool) WindowOpt {
	return func(w *Window) {
		w.DisableRelayering = disableRelayering
	}
}

// MinSize sets the smallest size the window can be resized or placed at.
func (o WindowOptions) MinSize(width int, height int) WindowOpt {
	return func(w *Window) {
		w.MinSize = &image.Point{X: width, Y: height}
	}
}

// MaxSize sets the largest size the window can be resized or placed at.
func (o WindowOptions) MaxSize(width int, height int) WindowOpt {
	return func(w *Window) {
		w.MaxSize = &image.Point{X: width, Y: height}
	}
}

// Dynamic sizes the window to its contents' preferred size, again as they
// change; a Resizeable one keeps the size the player gives it, never
// smaller than its contents.
func (o WindowOptions) Dynamic() WindowOpt {
	return func(w *Window) {
		w.Dynamic = true
	}
}

// WindowAnchor is where on the screen a window is kept: at Horizontal and
// Vertical, each the start, center or end of the area the screen leaves
// within Margin, the room kept from each of its edges. Stretched along an
// axis, the window spans that area along it, whatever its own size there;
// MinSize and MaxSize still bound it.
type WindowAnchor struct {
	Horizontal, Vertical               Anchor
	StretchHorizontal, StretchVertical bool
	Margin                             Insets
}

// Anchor keeps the window at a place on the screen it is drawn on: at
// horizontal and vertical, each the start, center or end of the screen less
// margin, the room kept from each of its edges; top right, for one, is
// AnchorEnd and AnchorStart. The window is
// placed at its size, or its contents' preferred size when it has none,
// at most the screen less margin, again whenever its size or the screen's
// changes, and is left in place otherwise. It can't be moved (Movable).
func (o WindowOptions) Anchor(horizontal, vertical Anchor, margin Insets) WindowOpt {
	return func(w *Window) {
		w.Anchor = &WindowAnchor{Horizontal: horizontal, Vertical: vertical, Margin: margin}
	}
}

// AnchorAt keeps the window at a place on the screen as Anchor does, given
// as a WindowAnchor, which can also stretch it along an axis: a window
// across the bottom of the screen, for one.
func (o WindowOptions) AnchorAt(a WindowAnchor) WindowOpt {
	return func(w *Window) {
		w.Anchor = &a
	}
}

// Centered keeps the window in the middle of the screen: Anchor at the
// center on both axes, with no margin.
func (o WindowOptions) Centered() WindowOpt {
	return o.Anchor(AnchorCenter, AnchorCenter, Insets{})
}

// CloseMode sets whether a click closes the window: anywhere, outside it,
// or none (the default).
func (o WindowOptions) CloseMode(mode WindowCloseMode) WindowOpt {
	return func(w *Window) {
		w.closeMode = mode
	}
}

// MoveHandler sets a function told of the window moved by a drag of its
// title bar, once the drag ends (MoveEvent).
func (o WindowOptions) MoveHandler(f WindowChangedHandlerFunc) WindowOpt {
	return func(w *Window) {
		w.MoveEvent.AddHandler(event.WrapHandler(f))
	}
}

// DragHandler sets a function told of each move of a drag by the title
// bar (DragEvent).
func (o WindowOptions) DragHandler(f WindowDraggedHandlerFunc) WindowOpt {
	return func(w *Window) {
		w.DragEvent.AddHandler(event.WrapHandler(f))
	}
}

// ResizeHandler sets a function told of the window resized by a drag of an
// edge, once the drag ends (ResizeEvent).
func (o WindowOptions) ResizeHandler(f WindowChangedHandlerFunc) WindowOpt {
	return func(w *Window) {
		w.ResizeEvent.AddHandler(event.WrapHandler(f))
	}
}

// ClosedHandler sets a function told of the window closed (ClosedEvent), by
// Window.Close or the function UI.AddWindow returns. It runs once the
// window is out of the UI; the window is still at hand.
func (o WindowOptions) ClosedHandler(f WindowClosedHandlerFunc) WindowOpt {
	return func(w *Window) {
		w.ClosedEvent.AddHandler(event.WrapHandler(f))
	}
}

// Location sets the window's size and place on the screen, kept within
// MinSize and MaxSize.
func (o WindowOptions) Location(rect image.Rectangle) WindowOpt {
	return func(w *Window) {
		w.placing = append(w.placing, func() { w.SetLocation(rect) })
	}
}

// Size sets the window's size at its place, kept within MinSize and
// MaxSize: a window kept at a place on the screen (Anchor, Centered) needs
// its size alone.
func (o WindowOptions) Size(width, height int) WindowOpt {
	return func(w *Window) {
		w.placing = append(w.placing, func() {
			at := w.placeRect().Min
			w.SetLocation(image.Rectangle{Min: at, Max: at.Add(image.Pt(width, height))})
		})
	}
}

// DrawLayer sets where the window draws among the UI's windows, in order of
// their layers: those below 0 before the UI's container, those at 0 and
// above (the default) after it.
func (o WindowOptions) DrawLayer(layer int) WindowOpt {
	return func(w *Window) {
		w.DrawLayer = layer
	}
}

// Close closes the window; one with a transition closes once it has run its
// way out.
func (w *Window) Close() {
	if w.closeFunc != nil {
		w.closeFunc()
	}
}

// SetLocation sets the window's size and place on the screen, kept within
// MinSize and MaxSize. During a transition the window shows off this place
// by the transition's offset.
func (w *Window) SetLocation(rect image.Rectangle) {
	if rect != w.placeRect() {
		rect.Max = rect.Min.Add(w.bounded(rect.Size()))
		w.container.SetLocation(rect.Add(w.shownAt))
	}
}

// PreferredSize returns the size the window prefers: its title bar's and
// its contents' together, within MinSize and MaxSize. Measured in its
// theme, in a UI or after UI.ThemeWindow, the window placed at that size
// shows its contents whole.
func (w *Window) PreferredSize() (int, int) {
	s := w.bounded(image.Pt(w.container.PreferredSize()))
	return s.X, s.Y
}

// bounded is size within MinSize and MaxSize; minimized, collapsed to its
// title, the window keeps no height.
func (w *Window) bounded(size image.Point) image.Point {
	if w.MinSize != nil {
		size.X = max(size.X, w.MinSize.X)
		if !w.minimized {
			size.Y = max(size.Y, w.MinSize.Y)
		}
	}
	if w.MaxSize != nil {
		size = image.Pt(min(size.X, w.MaxSize.X), min(size.Y, w.MaxSize.Y))
	}
	return size
}

// Location returns the window's size and place on the screen, as
// SetLocation set it: during a transition, where it shows less the
// transition's offset.
func (w *Window) Location() image.Rectangle { return w.placeRect() }

// Closable reports whether the player can close the window: by its title's
// close button (CloseButton) or by a click (CloseMode). The UI closes such
// a window holding the focus on Back.
func (w *Window) Closable() bool {
	return w.titleButtons.close || w.closeMode == WindowCloseClick || w.closeMode == WindowCloseClickOut
}

// GetContainer returns the container holding the window's title bar and
// contents.
func (w *Window) GetContainer() Containerer {
	return w.container
}

// inUI reports whether the window has a UI's state: added to the UI, or
// themed by it (UI.ThemeWindow), and not taken out since.
func (w *Window) inUI() bool {
	return w.container != nil && w.container.GetWidget().uiState != nil
}

// SetOpacity sets the opacity the window, its title bar and contents, is
// drawn at, from 0, invisible, to 1, opaque.
func (w *Window) SetOpacity(opacity float32) {
	if c, ok := w.container.(*Container); ok {
		c.SetOpacity(opacity)
	}
}

// SetShader sets the shader the window, its title bar and contents, is drawn
// through; nil draws it directly.
func (w *Window) SetShader(shader *ContainerShader) {
	if c, ok := w.container.(*Container); ok {
		c.SetShader(shader)
	}
}

// SetCloseFunction sets what closes the window, as its UI opens it: closed,
// it tells it once; closed again, nothing.
func (w *Window) SetCloseFunction(removeWindowFunc RemoveWindowFunc) {
	w.open = true
	remove := func() {
		if !w.open {
			return
		}
		w.open = false
		removeWindowFunc()
		event.FireNew(w.ClosedEvent, w.container.GetWidget().Queue(), WindowClosedEventArgs{
			Window: w,
		})
	}
	w.closeFunc = remove
	if w.transition != nil {
		w.closeFunc = func() {
			if !w.closing {
				w.closing = true
				w.applyTransition()
			}
		}
		w.startTransition(remove)
	}
}

// GetCloseFunction returns the function closing the window, set as its UI
// opens it (SetCloseFunction); nil before.
func (w *Window) GetCloseFunction() RemoveWindowFunc {
	return w.closeFunc
}

// RequestRelayout marks the window to be laid out again before it is next
// drawn.
func (w *Window) RequestRelayout() {
	w.container.RequestRelayout()
}

// SetupInputLayer adds the window's input layers, its own over its
// contents' and its edges'; a hidden window adds none. Typically used
// internally.
func (w *Window) SetupInputLayer(layers *input.Layers) {
	if !w.container.GetWidget().IsVisible() { // hidden, it keeps no input from what is under it
		return
	}
	if w.layer.RectFunc == nil { // made once, kept from frame to frame
		w.layer = input.Layer{
			DebugLabel: "window",
			EventTypes: input.LayerEventTypeAll,
			RectFunc: func() image.Rectangle {
				return w.container.GetWidget().Rect
			},
		}
	}
	w.layer.BlockLower = w.blockLower && !w.Ephemeral
	w.layer.FullScreen = w.Modal
	w.container.GetWidget().ElevateToNewInputLayer(layers, &w.layer)
	w.container.SetupInputLayer(layers)
	if w.Resizeable && !w.minimized {
		w.raiseEdges(layers)
	}
}

// raiseEdges adds the window's edges' input layers over its contents: a
// press on an edge resizes the window, and reaches nothing under it; the
// pointer there is on the contents and the window, not on the widgets the
// contents hold.
func (w *Window) raiseEdges(layers *input.Layers) {
	if w.edges[0].RectFunc == nil { // made once, kept from frame to frame
		rect := func() image.Rectangle { return w.container.GetWidget().Rect }
		w.edges = [3]input.Layer{
			{DebugLabel: "window right edge", RectFunc: func() image.Rectangle {
				r := rect()
				r.Min.X = r.Max.X - windowEdge
				return r
			}},
			{DebugLabel: "window bottom edge", RectFunc: func() image.Rectangle {
				r := rect()
				r.Min.Y = r.Max.Y - windowEdge
				return r
			}},
			{DebugLabel: "window corner", RectFunc: func() image.Rectangle { return w.corner(rect()) }},
		}
		for i := range w.edges {
			w.edges[i].EventTypes, w.edges[i].BlockLower = input.LayerEventTypeMouseButton, true
		}
	}
	for i := range w.edges {
		layers.Add(&w.edges[i])
		w.Contents.GetWidget().raise(&w.edges[i]) // the pointer there is on the contents, not on what they hold
	}
}

// Render draws the window: sized to its contents first when Dynamic, and
// placed at its anchor when it has one, its own focus stop framed while it
// holds the focus (FocusStop).
func (w *Window) Render(screen *ebiten.Image) {
	w.fitContents()
	w.anchor(screen.Bounds())
	w.container.Render(screen)
	w.drawFocus(screen)
}

// followPointer moves the window dragged by its title bar and resizes it
// dragged by an edge, and asks for the resize cursor over an edge of a
// resizeable window.
func (w *Window) followPointer() {
	x, y := w.container.GetWidget().Input().CursorPosition()
	w.moveWithPointer(x, y)
	if w.Resizeable && !w.minimized {
		w.followEdges(x, y)
	}
}

// moveWithPointer moves the window dragged to x, y, or resizes it dragged
// by an edge or its corner.
func (w *Window) moveWithPointer(x, y int) {
	at := image.Pt(x, y)
	if w.dragging && at != w.draggedTo {
		// From where it was placed as pressed: a drag handler placing the
		// window, as on a grid, leaves the drag where the pointer puts it.
		w.SetLocation(w.pressRect.Add(at.Sub(w.startingPoint)))
		event.FireNew(w.DragEvent, w.container.GetWidget().Queue(), WindowDraggedEventArgs{
			Window: w,
			Diff:   at.Sub(w.draggedTo),
		})
		w.draggedTo = at
	}
	if w.resizing && w.startingPoint != at {
		newRect := w.placeRect()
		if w.resizingWidth {
			newRect.Max.X = w.pressRect.Max.X - (w.startingPoint.X - x)
		}
		if w.resizingHeight {
			newRect.Max.Y = w.pressRect.Max.Y - (w.startingPoint.Y - y)
		}
		w.SetLocation(newRect)
	}
}

// startDrag begins a press dragging or resizing the window at x, y.
func (w *Window) startDrag(x, y int) {
	w.startingPoint, w.draggedTo, w.pressRect = image.Pt(x, y), image.Pt(x, y), w.placeRect()
}

// endDrag ends a press dragging or resizing the window, telling e of it if
// the window moved or changed size.
func (w *Window) endDrag(e *event.Event) {
	if w.placeRect() != w.pressRect {
		event.FireNew(e, w.container.GetWidget().Queue(), WindowChangedEventArgs{Window: w, Rect: w.container.GetWidget().Rect})
	}
}

// windowEdge is how far in from a resizeable window's right and bottom
// edges, in pixels, a press resizes it.
const windowEdge = 6

// followEdges resizes the window by the edge the left button goes down on,
// with the pointer at x, y, until it goes up, telling of the resize; and
// asks for the resize cursor over an edge and while resizing by it.
func (w *Window) followEdges(x, y int) {
	in := w.container.GetWidget().Input()
	switch left := ebiten.MouseButtonLeft; {
	case in.MouseButtonJustPressed(left):
		w.resizingWidth, w.resizingHeight = w.edgesAt(x, y)
		if w.resizing = w.resizingWidth || w.resizingHeight; w.resizing {
			w.startDrag(x, y)
		}
	case !in.MouseButtonPressed(left):
		if w.resizing {
			w.resizing = false
			w.endDrag(w.ResizeEvent)
		}
		w.resizingWidth, w.resizingHeight = w.edgesAt(x, y)
	}
	switch {
	case w.resizingWidth && w.resizingHeight:
		in.SetCursorShape(input.CursorNWSEResize)
	case w.resizingWidth:
		in.SetCursorShape(input.CursorEWResize)
	case w.resizingHeight:
		in.SetCursorShape(input.CursorNSResize)
	}
}

// edgesAt reports whether a press at x, y resizes the window's width and
// its height: its right edge its width, its bottom edge its height, and its
// corner, its grip, both; nothing where a window or a widget raised over
// it takes the press.
func (w *Window) edgesAt(x, y int) (width, height bool) {
	active := func(i int) bool { return w.edges[i].ActiveFor(x, y, input.LayerEventTypeMouseButton) }
	corner := active(2)
	return corner || active(0), corner || active(1)
}

// corner is where in r, the window's rect, a press resizes both its width
// and its height: its grip, or where its edges meet.
func (w *Window) corner(r image.Rectangle) image.Rectangle {
	n := windowEdge
	if w.grip != nil {
		gw, gh := w.grip.PreferredSize()
		n = max(n, gw, gh)
	}
	return image.Rect(r.Max.X-n, r.Max.Y-n, r.Max.X, r.Max.Y)
}

// layout is the window's layout: a column of its title bar, if any, and its
// contents, stretched as stretch says, and a resizeable window's grip, if
// shown, over its contents' corner.
func (w *Window) layout(stretch GridLayoutOpt) Layouter {
	grid := NewGridLayout(GridLayoutOpts.Columns(1), stretch)
	if !w.Resizeable || !w.showGrip {
		return grid
	}
	w.grip = newWindowGrip(w)
	return &gripLayout{GridLayout: grid, grip: w.grip}
}

// anchor places an anchored window at its anchor on screen when it isn't
// there: at its size, or its contents' preferred size when it has none, at
// most the area the margin leaves.
func (w *Window) anchor(screen image.Rectangle) {
	a := w.Anchor
	if a == nil {
		return
	}
	r := w.placeRect()
	if r.Empty() {
		x, y := w.container.PreferredSize()
		r = image.Rect(0, 0, x, y)
	}
	area := a.Margin.Apply(screen)
	size := r.Size()
	if a.StretchHorizontal {
		size.X = area.Dx()
	}
	if a.StretchVertical {
		size.Y = area.Dy()
	}
	size.X, size.Y = min(size.X, area.Dx()), min(size.Y, area.Dy())
	at := anchoredIn(area, size, a.Horizontal, a.Vertical)
	if want := (image.Rectangle{Min: at, Max: at.Add(size)}); want != r {
		w.SetLocation(want)
	}
}

// fitContents sizes a dynamic window to its contents' preferred size: one
// that can be resized only up to it, when smaller.
func (w *Window) fitContents() {
	if !w.Dynamic {
		return
	}
	x, y := w.container.PreferredSize()
	rec := w.placeRect()
	if w.Resizeable {
		x, y = max(x, rec.Dx()), max(y, rec.Dy())
	}
	if rec.Dx() != x || rec.Dy() != y {
		w.SetLocation(image.Rect(0, 0, x, y).Add(rec.Min))
	}
}

// Update updates the window's contents, moves or resizes it as dragged,
// closes it on a click as its CloseMode says, and runs its transition.
func (w *Window) Update(updObj *UpdateObject) {
	w.container.Update(updObj)
	w.closeOnClick()
	w.followPointer()
	if w.transition != nil {
		w.updateTransition()
	}
}

// createWidget builds the window's container: its title bar, if it has
// one, over its contents, and its grip over them.
func (w *Window) createWidget() {
	if w.title != nil {
		w.title.build(w.titleButtons.close, w.titleButtons.minimize)
		w.TitleBar, w.titleBarHeight = w.title, 0 // as tall as it prefers
	}
	if w.TitleBar != nil {
		w.container = NewContainer(
			ContainerOpts.Layout(w.layout(GridLayoutOpts.Stretch([]bool{true}, []bool{false, true}))),
			ContainerOpts.WidgetOpts(Opts.TrackHover(true)),
		)
		w.TitleBar.GetWidget().LayoutData = GridLayoutData{MaxHeight: w.titleBarHeight}
		w.TitleBar.GetWidget().MinHeight = w.titleBarHeight
		if w.Draggable {
			w.dragByTitleBar()
		}
		w.container.AddChild(w.TitleBar)
		w.container.AddChild(w.Contents)
	} else {
		w.container = NewContainer(
			ContainerOpts.Layout(w.layout(GridLayoutOpts.Stretch([]bool{true}, []bool{true}))),
			ContainerOpts.WidgetOpts(Opts.TrackHover(true)),
		)

		w.container.AddChild(w.Contents)
	}
	if w.grip != nil {
		w.container.AddChild(w.grip) // last: drawn over the contents
	}

	if w.closeMode == WindowCloseClick || w.closeMode == WindowCloseClickOut {
		w.container.GetWidget().CustomData = "Window"
	}

	w.container.GetWidget().MouseButtonPressedEvent.AddHandler(func(_ any) {
		if !w.DisableRelayering {
			w.FocusedWindow = true
		}
	})
}

// dragByTitleBar has the left button's press on the title bar, off its
// buttons, start dragging the window, and its release end the drag.
func (w *Window) dragByTitleBar() {
	bar := w.TitleBar.GetWidget()
	bar.MouseButtonPressedEvent.AddHandler(func(a any) {
		if args, ok := a.(*MouseButtonPressedEventArgs); ok {
			x, y := w.container.GetWidget().Input().CursorPosition()
			if args.Button == ebiten.MouseButtonLeft && w.Movable() && (w.title == nil || !w.title.over(x, y)) { // a title button's press drags nothing
				w.startDrag(x, y)
				w.dragging = true
			}
		}
	})
	bar.MouseButtonReleasedEvent.AddHandler(func(a any) {
		if args, ok := a.(*MouseButtonReleasedEventArgs); ok {
			if w.dragging && args.Button == ebiten.MouseButtonLeft {
				w.dragging = false
				w.endDrag(w.MoveEvent)
			}
		}
	})
}
