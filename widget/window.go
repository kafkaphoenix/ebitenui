package widget

import (
	"image"

	"github.com/ebitenui/ebitenui/event"
	"github.com/ebitenui/ebitenui/input"
	"github.com/hajimehoshi/ebiten/v2"
)

type WindowCloseMode int

const (
	// The window will not automatically close.
	WindowCloseNone WindowCloseMode = iota
	// The window will close when you click anywhere.
	WindowCloseClick
	// The window will close when you click outside the window.
	WindowCloseClickOut
)

type RemoveWindowFunc func()

// WindowDraggedEventArgs are the arguments of a window's DragEvent: how
// far the pointer dragging it moved since the last.
type WindowDraggedEventArgs struct {
	Window *Window
	Diff   image.Point
}

type WindowDraggedHandlerFunc func(args *WindowDraggedEventArgs)

type WindowChangedEventArgs struct {
	Window *Window
	Rect   image.Rectangle
}

type WindowChangedHandlerFunc func(args *WindowChangedEventArgs)

type WindowClosedEventArgs struct {
	Window *Window
}

type WindowClosedHandlerFunc func(args *WindowClosedEventArgs)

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
	grip           *windowGrip // the grip ResizeGrip shows, of a resizeable window

	startingPoint  image.Point // where the press dragging or resizing the window began
	draggedTo      image.Point // where the pointer dragging the window last moved it
	dragging       bool
	resizing       bool
	resizingWidth  bool
	resizingHeight bool
	blockLower     bool
	pressRect      image.Rectangle // where the window was placed as the press dragging or resizing it began
	edges          [3]input.Layer  // a resizeable window's right and bottom edges and its corner, over its contents
	init           *MultiOnce

	// The transition in and out, if any (see window_transition.go).
	transition      *WindowTransition
	transitionEnded *event.Event
	progress        int         // updates of the way in run, from 0 to the duration
	closing         bool        // running the way out
	shownAt         image.Point // the offset the window shows at, from its place
	pressSeen       bool        // a press seen shown, by a window closing on a click
	open            bool        // opened by its UI and not closed since: closed, it tells it once
	remove          func()      // removes the window from its UI, once out
}

type WindowOpt func(w *Window)

type WindowOptions struct {
}

var WindowOpts WindowOptions

func NewWindow(opts ...WindowOpt) *Window {
	w := &Window{
		DragEvent:      &event.Event{},
		MoveEvent:      &event.Event{},
		ResizeEvent:    &event.Event{},
		ClosedEvent:    &event.Event{},
		MinimizedEvent: &event.Event{},
		init:           &MultiOnce{},
		blockLower:     true,
	}
	w.init.Append(w.createWidget)
	for _, o := range opts {
		o(w)
	}

	w.Validate()

	w.init.Do()
	return w
}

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

// This is the container with the body of this window.
func (o WindowOptions) Contents(c Containerer) WindowOpt {
	return func(w *Window) {
		w.Contents = c
	}
}

// Sets the container for the TitleBar and its fixed height.
func (o WindowOptions) TitleBar(tb Containerer, height int) WindowOpt {
	return func(w *Window) {
		w.TitleBar = tb
		w.titleBarHeight = height
	}
}

// Sets the window to be modal. Blocking UI interactions on anything else.
func (o WindowOptions) Modal() WindowOpt {
	return func(w *Window) {
		w.Modal = true
	}
}

// Sets the window to be draggable. The handle for this is the titleBar.
// If you haven't provided a titleBar this option is ignored.
func (o WindowOptions) Draggable() WindowOpt {
	return func(w *Window) {
		w.Draggable = true
	}
}

// Sets the window to be resizeable.
func (o WindowOptions) Resizeable() WindowOpt {
	return func(w *Window) {
		w.Resizeable = true
	}
}

// Sets whether the window should block input beneath the window or not.
// Default: true.
func (o WindowOptions) BlockLower(blockLower bool) WindowOpt {
	return func(w *Window) {
		w.blockLower = blockLower
	}
}

// Sets whether the window should move to the top of the draw order when clicked
// Default: false.
func (o WindowOptions) DisableRelayering(disableRelayering bool) WindowOpt {
	return func(w *Window) {
		w.DisableRelayering = disableRelayering
	}
}

// Sets the minimum size that the window can be reszied to.
func (o WindowOptions) MinSize(width int, height int) WindowOpt {
	return func(w *Window) {
		w.MinSize = &image.Point{X: width, Y: height}
	}
}

// Set the maximum size that the window can be resized to.
func (o WindowOptions) MaxSize(width int, height int) WindowOpt {
	return func(w *Window) {
		w.MaxSize = &image.Point{X: width, Y: height}
	}
}

// Dynamic will check to change the default size of the Window
// if the content sizes goes over or below the current one
// Will not work with Resizeable.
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
// again whenever its size or the screen's changes, and is left in place
// otherwise. Dragging it does not move it.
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

// Set the way this window should close.
func (o WindowOptions) CloseMode(mode WindowCloseMode) WindowOpt {
	return func(w *Window) {
		w.closeMode = mode
	}
}

// This handler is triggered when a move event is completed.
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

// This handler is triggered when a resize event is completed.
func (o WindowOptions) ResizeHandler(f WindowChangedHandlerFunc) WindowOpt {
	return func(w *Window) {
		w.ResizeEvent.AddHandler(event.WrapHandler(f))
	}
}

// This handler is triggered when window is closed.
// The window can be closed by either calling [Window.Close] or
// by invoking an [UI.AddWindow] returned close function.
//
// This handler is called after the window is closed.
// The provided Window object is still accessible, but the window
// is already removed from UI.
func (o WindowOptions) ClosedHandler(f WindowClosedHandlerFunc) WindowOpt {
	return func(w *Window) {
		w.ClosedEvent.AddHandler(event.WrapHandler(f))
	}
}

// This option sets the size and location of the window.
// This method will account for specified MinSize and MaxSize values.
func (o WindowOptions) Location(rect image.Rectangle) WindowOpt {
	return func(w *Window) {
		w.init.Append(func() { w.container.SetLocation(rect) })
	}
}

// This option sets order the window will be drawn
//   - &lt; 0 will have the window drawn before the container
//   - &gt;= 0 will have the window drawn after the container
func (o WindowOptions) DrawLayer(layer int) WindowOpt {
	return func(w *Window) {
		w.DrawLayer = layer
	}
}

// This method is used to be able to close the window. A window with a
// transition closes once it has run its way out.
func (w *Window) Close() {
	if w.closeFunc != nil {
		w.closeFunc()
	}
}

// This method will set the size and location of this window.
// This method will account for specified MinSize and MaxSize values.
// During a transition, the window shows off this place by the transition's
// offset.
func (w *Window) SetLocation(rect image.Rectangle) {
	if rect != w.placeRect() {
		if w.MinSize != nil {
			if rect.Dx() < w.MinSize.X {
				rect.Max.X = rect.Min.X + w.MinSize.X
			}
			if rect.Dy() < w.MinSize.Y && !w.minimized { // collapsed to its title: no height kept
				rect.Max.Y = rect.Min.Y + w.MinSize.Y
			}
		}

		if w.MaxSize != nil {
			if rect.Dx() > w.MaxSize.X {
				rect.Max.X = rect.Min.X + w.MaxSize.X
			}
			if rect.Dy() > w.MaxSize.Y {
				rect.Max.Y = rect.Min.Y + w.MaxSize.Y
			}
		}

		w.container.SetLocation(rect.Add(w.shownAt))
	}
}

// Typically used internally.
//
//	Returns the root container that holds the provided titlebar and contents.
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
	w.init.Do()
	if c, ok := w.container.(*Container); ok {
		c.SetOpacity(opacity)
	}
}

// SetShader sets the shader the window, its title bar and contents, is drawn
// through; nil draws it directly.
func (w *Window) SetShader(shader *ContainerShader) {
	w.init.Do()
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
		w.ClosedEvent.Fire(&WindowClosedEventArgs{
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

// Typically used internally.
func (w *Window) GetCloseFunction() RemoveWindowFunc {
	return w.closeFunc
}

// Typically used internally.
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

// Typically used internally.
func (w *Window) Render(screen *ebiten.Image) {
	w.fitContents()
	w.anchor(screen.Bounds())
	w.container.Render(screen)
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
		w.DragEvent.Fire(&WindowDraggedEventArgs{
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
		e.Fire(&WindowChangedEventArgs{Window: w, Rect: w.container.GetWidget().Rect})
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
// there: at its size, or its contents' preferred size when it has none.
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
	at := anchoredIn(area, size, a.Horizontal, a.Vertical)
	if want := (image.Rectangle{Min: at, Max: at.Add(size)}); want != r {
		w.SetLocation(want)
	}
}

// fitContents sizes a dynamic window that can't be resized to its
// contents' preferred size.
func (w *Window) fitContents() {
	if w.Dynamic && !w.Resizeable {
		x, y := w.container.PreferredSize()
		rec := w.placeRect()
		if rec.Dx() != x || rec.Dy() != y {
			newRect := image.Rect(0, 0, x, y)
			newRect = newRect.Add(rec.Min)
			w.SetLocation(newRect)
		}
	}
}

func (w *Window) Update(updObj *UpdateObject) {
	w.init.Do()
	w.container.Update(updObj)
	w.closeOnClick()
	w.followPointer()
	if w.transition != nil {
		w.updateTransition()
	}
}

func (w *Window) createWidget() {
	if w.title != nil {
		w.title.build(w.titleButtons.close, w.titleButtons.minimize)
		w.TitleBar, w.titleBarHeight = w.title, 0 // as tall as it prefers
	}
	if w.TitleBar != nil {
		w.container = NewContainer(
			ContainerOpts.Layout(w.layout(GridLayoutOpts.Stretch([]bool{true}, []bool{false, true}))),
			ContainerOpts.WidgetOpts(WidgetOpts.TrackHover(true)),
		)
		w.TitleBar.GetWidget().LayoutData = GridLayoutData{MaxHeight: w.titleBarHeight}
		w.TitleBar.GetWidget().MinHeight = w.titleBarHeight
		if w.Draggable {
			w.TitleBar.GetWidget().MouseButtonPressedEvent.AddHandler(func(a any) {
				if args, ok := a.(*MouseButtonPressedEventArgs); ok {
					x, y := w.container.GetWidget().Input().CursorPosition()
					if args.Button == ebiten.MouseButtonLeft && (w.title == nil || !w.title.over(x, y)) { // a title button's press drags nothing
						w.startDrag(x, y)
						w.dragging = true
					}
				}
			})
			w.TitleBar.GetWidget().MouseButtonReleasedEvent.AddHandler(func(a any) {
				if args, ok := a.(*MouseButtonReleasedEventArgs); ok {
					if w.dragging && args.Button == ebiten.MouseButtonLeft {
						w.dragging = false
						w.endDrag(w.MoveEvent)
					}
				}
			})
		}
		w.container.AddChild(w.TitleBar)
		w.container.AddChild(w.Contents)
	} else {
		w.container = NewContainer(
			ContainerOpts.Layout(w.layout(GridLayoutOpts.Stretch([]bool{true}, []bool{true}))),
			ContainerOpts.WidgetOpts(WidgetOpts.TrackHover(true)),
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
