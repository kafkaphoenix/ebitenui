package widget

import (
	"image"

	"github.com/ebitenui/ebitenui/event"
	"github.com/ebitenui/ebitenui/input"
	"github.com/ebitenui/ebitenui/internal/uistate"
	"github.com/hajimehoshi/ebiten/v2"
)

// ebitenui.UI makes its state through internal/uistate, and uses it by an
// interface of its own: an exported function would show in this package's
// API.
func init() {
	uistate.New = func() any { return &uiState{} }
}

// uiState is what a UI's widgets share and the UI reads:
// the events they fire (Queue), the changes they make to its picture by
// themselves (UI.Changed), the presses they take over, as a scroll container
// dragging its content, the widget holding the focus, the toast a Back no
// widget takes dismisses, whether its texts draw from images of themselves,
// on the pages they share, how far the wheel scrolls, when a press drags,
// and the screen it lays out on. The UI puts each of its trees in it,
// its container's and each window's (Attach), and a widget finds it through
// its parents. A widget in no UI shares none: what it marks goes nowhere, and
// its events go to a UI (Widget.Queue). Its exported methods are the
// UI's.
type uiState struct {
	queue        event.Queue
	changes      uint64
	pressCancels uint64
	takeovers    uint64 // the presses a motion took over (Widget.takePress)
	updates      uint64 // updates begun: a widget that missed one holding a press lost it
	textCache    bool
	wheel        *WheelSettings // set (SetWheel); nil for the defaults
	drag         *DragSettings  // set (SetDrag); nil for the defaults
	textPages    textPagePool
	// deferredRenders draw after the rest of the UI, on top (DeferRender).
	deferredRenders []RenderFunc
	layers          input.Layers
	raised          []raisedLayer // the layers its widgets raised this frame, bottom to top (Widget.reaches)
	input           input.State
	arcs            *ebiten.Shader // its arcs' shader: prompts' rings, knobs' arcs; made as first drawn
	focused         Focuser        // the widget holding the focus, as the update began
	// toast is the newest dismissible toast showing, as offered this update
	// (offerToast, BeginUpdate), shown toastAge updates ago: what a Back no
	// widget takes dismisses.
	toast    *Toast
	toastAge int
	// relayouts are the tops of its trees to lay out again (RelayoutTree).
	relayouts []*Widget
	screen    image.Rectangle // the screen the UI last laid out on (SetScreen)
}

// Attach puts the tree under top, the UI's container or a window's, in the
// UI: its widgets share the state.
func (s *uiState) Attach(top *Widget) {
	if top.ownQueue {
		top.queue.MoveTo(&s.queue) // what its tree fired in none
	}
	top.queue, top.ownQueue = nil, false
	top.uiState = s
}

// Detach takes the tree under top out of the UI, unless another UI took it
// since: what its widgets draw through goes back, and the UI handles what it
// fired and fires until it is in another (Widget.Queue).
func (s *uiState) Detach(top *Widget) {
	if top.uiState != s {
		return
	}
	top.uiState = nil
	if top.parent != nil { // under another top since, whose UI it fires and draws in
		return
	}
	top.queue, top.ownQueue = &s.queue, false
	releaseBuffers(top.self)
}

// SetTheme gives the tree under top the UI's theme, which its widgets take
// when they have none of their own (Widget.GetTheme). It keeps it out of the
// UI.
func (s *uiState) SetTheme(top *Widget, theme *Theme) { top.uiTheme = theme }

// OpenWindow has w closed by remove, which takes it out of the UI, as the UI
// opens it.
func (s *uiState) OpenWindow(w *Window, remove RemoveWindowFunc) { w.setCloseFunction(remove) }

// ReopenWindow turns w, open and maybe on its way out, back toward its place.
func (s *uiState) ReopenWindow(w *Window) { w.reopen() }

// WindowPressed reports whether w was pressed since it was last asked.
func (s *uiState) WindowPressed(w *Window) bool {
	was := w.pressed
	w.pressed = false
	return was
}

// SetDropTargets gives a drag the widgets it may drop on, bottom to top as
// their input layers stack; none as it ends.
func (s *uiState) SetDropTargets(d *DragAndDrop, targets []HasWidget) { d.dropTargets = targets }

// Relayouts returns the tops of the UI's trees, its container's or a
// window's, a widget changed what its parents lay it out by in since
// ForgetRelayouts, for the UI to lay out again; the slice is the state's
// own.
func (s *uiState) Relayouts() []*Widget { return s.relayouts }

// ForgetRelayouts forgets the tops Relayouts returns, laid out again.
func (s *uiState) ForgetRelayouts() {
	clear(s.relayouts)
	s.relayouts = s.relayouts[:0]
}

// offerToast offers t, showing and dismissible, shown age updates ago, to
// a Back no widget takes this update: the newest offered takes it, of two
// as new the last.
func (s *uiState) offerToast(t *Toast, age int) {
	if s != nil && (s.toast == nil || age <= s.toastAge) {
		s.toast, s.toastAge = t, age
	}
}

// TakeBack dismisses the newest dismissible toast showing in the UI this
// update, for a Back no widget took, reporting whether there was one.
func (s *uiState) TakeBack() bool {
	if s.toast == nil {
		return false
	}
	s.toast.dismiss(false)
	return true
}

// raisedLayer is an input layer raised for a widget, by: the pointer on it
// reaches by and the widgets holding it.
type raisedLayer struct {
	layer *input.Layer
	by    *Widget
}

// SetupInputLayers rebuilds the UI's input layers from roots, its container
// and its windows, bottom to top.
func (s *uiState) SetupInputLayers(roots []input.Layerer) {
	clear(s.raised) // holds no widget the UI dropped
	s.raised = s.raised[:0]
	s.layers.Setup(roots)
}

// raise records that l, added to the widget's UI's input layers, is raised
// for it: the pointer on l reaches the widgets holding it (Widget.reaches).
func (w *Widget) raise(l *input.Layer) {
	if s := w.uiStateOf(); s != nil {
		s.raised = append(s.raised, raisedLayer{l, w})
	}
}

// reaches reports whether the pointer at x, y is on the widget and reaches
// it: the input layer taking it there is the widget's, or one raised for a
// widget it holds, as a scroll container's content or a slider's handle. A
// window over it, or a layer raised for a widget it doesn't hold, keeps it.
func (w *Widget) reaches(x, y int) bool {
	return w.In(x, y) && (w.EffectiveInputLayer().ActiveFor(x, y, input.LayerEventTypeAny) || w.reachedInside(x, y))
}

// reachedInside reports whether the pointer at x, y reaches a layer raised
// for a widget the widget holds.
func (w *Widget) reachedInside(x, y int) bool {
	s := w.uiStateOf()
	if s == nil {
		return false
	}
	for _, r := range s.raised {
		if r.by.within(w) && r.layer.ActiveFor(x, y, input.LayerEventTypeAny) {
			return true
		}
	}
	return false
}

// within reports whether the widget is a or one a holds.
func (w *Widget) within(a *Widget) bool {
	for p := w; p != nil; p = p.parent {
		if p == a {
			return true
		}
	}
	return false
}

// Input returns the UI's input; nil for a nil state, a widget's in no UI,
// on which nothing reads as pressed.
func (s *uiState) Input() *input.State {
	if s == nil {
		return nil
	}
	return &s.input
}

// Input returns the input of the UI the widget is in, found at the top of
// its tree: what it reads the pointer, the keys and the fingers from. In
// no UI it is nil, and nothing reads as pressed.
func (w *Widget) Input() *input.State { return w.uiStateOf().Input() }

// Changes returns how many changes the UI's widgets have marked.
func (s *uiState) Changes() uint64 { return s.changes }

// SetTextCache sets whether the UI's texts draw from images of themselves
// (ebitenui.UI.TextCache).
func (s *uiState) SetTextCache(on bool) { s.textCache = on }

// SetScreen sets the screen the UI lays out on, where its anchored windows
// are placed as it lays them out.
func (s *uiState) SetScreen(screen image.Rectangle) { s.screen = screen }

// BeginUpdate begins an update of the UI's widgets: focused holds the
// focus as it begins, and no toast has offered itself to a Back yet.
func (s *uiState) BeginUpdate(focused Focuser) {
	s.focused, s.toast = focused, nil
	s.updates++
}

// holdsFocus reports whether the focus of the widget's UI is on it or on a
// widget inside it.
func (w *Widget) holdsFocus() bool {
	s := w.uiStateOf()
	return s != nil && s.focused != nil && s.focused.GetWidget().within(w)
}

// Queue returns the UI's events fired and not yet handled, which it runs at
// the end of its update (Widget.Queue).
func (s *uiState) Queue() *event.Queue { return &s.queue }

// uiStateOf returns the state of the UI the widget is in: the one given to
// the top of its tree; nil in no UI. A widget that headed a tree once and
// is now under another takes the state of the tree it is in, as with the
// theme.
func (w *Widget) uiStateOf() *uiState { return w.root().uiState }

// root returns the top of the widget's tree.
func (w *Widget) root() *Widget {
	for w.parent != nil {
		w = w.parent
	}
	return w
}

// Queue returns the queue the widget's events fire into: its UI's, run at
// the end of the UI's update. Out of every UI, it is that of the UI its
// tree was last in, so what a widget fires as or after it leaves, as a
// menu's button chosen as the menu closes, is handled there, once. A tree
// never in a UI has its own, made as first asked, which goes to the end of
// the queue of the tree it joins; a test of a widget in no UI runs it to
// handle what the widget fired.
func (w *Widget) Queue() *event.Queue {
	r := w.root()
	if r.uiState != nil {
		return &r.uiState.queue
	}
	if r.queue == nil {
		r.queue, r.ownQueue = &event.Queue{}, true
	}
	return r.queue
}

// uiQueue returns the queue of the UI the widget's tree is in, or was last
// in; nil if it has been in none.
func (w *Widget) uiQueue() *event.Queue {
	switch r := w.root(); {
	case r.uiState != nil:
		return &r.uiState.queue
	case r.ownQueue:
		return nil
	default:
		return r.queue
	}
}

// setParent puts the widget under parent. What its tree fired in no UI
// goes to the queue of parent's tree.
func (w *Widget) setParent(parent *Widget) {
	w.parent = parent
	if w.ownQueue && w.queue.Len() > 0 {
		w.queue.MoveTo(parent.Queue())
	}
	w.queue, w.ownQueue = nil, false
}

// leaveParent takes the widget from under its parent, to the top of a tree
// of its own, which fires into the queue of the UI it was in or was last
// in (Queue) and keeps the theme it took there (GetTheme).
func (w *Widget) leaveParent() {
	w.queue, w.ownQueue = w.uiQueue(), false
	if w.parent != nil {
		w.uiTheme = w.parent.GetTheme()
	}
	w.parent = nil
}

// markChanged marks a change of its UI's picture the widget made by itself.
func (w *Widget) markChanged() {
	if s := w.uiStateOf(); s != nil {
		s.changes++
	}
}

// DropDeferred forgets what was deferred outside a draw, so it doesn't
// carry into the next.
func (s *uiState) DropDeferred() {
	clear(s.deferredRenders)
	s.deferredRenders = s.deferredRenders[:0]
}

// RenderDeferred draws what the UI's widgets deferred as they drew this
// frame, in the order they deferred it, a render deferred by a deferred
// one after those before it, and forgets it.
func (s *uiState) RenderDeferred(screen *ebiten.Image) {
	for i := 0; i < len(s.deferredRenders); i++ { // a render may defer another
		s.deferredRenders[i](screen)
	}
	clear(s.deferredRenders)
	s.deferredRenders = s.deferredRenders[:0]
}
