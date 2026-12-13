package widget

import (
	"github.com/ebitenui/ebitenui/input"
	"github.com/hajimehoshi/ebiten/v2"
)

// UIState is what a UI's widgets share and the UI reads: the changes they
// make to its picture by themselves (UI.Changed), the presses they take
// over, as a scroll container dragging its content, the widget holding the
// focus, the toast a Back no widget takes dismisses, and whether its texts
// draw from images of themselves, on the pages they share. A UI holds one
// and hands it to the top of its trees, its container and each window,
// with SetUIState, as it hands them its theme; a widget finds it through
// its parents. A widget in no UI shares none: what it marks goes nowhere.
type UIState struct {
	changes      uint64
	pressCancels uint64
	updates      uint64 // updates begun: a widget that missed one holding a press lost it
	textCache    bool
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
}

// offerToast offers t, showing and dismissible, shown age updates ago, to
// a Back no widget takes this update: the newest offered takes it, of two
// as new the last.
func (s *UIState) offerToast(t *Toast, age int) {
	if s != nil && (s.toast == nil || age <= s.toastAge) {
		s.toast, s.toastAge = t, age
	}
}

// TakeBack dismisses the newest dismissible toast showing in the UI this
// update, for a Back no widget took, reporting whether there was one. The
// UI calls it; applications don't need to.
func (s *UIState) TakeBack() bool {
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
// and its windows, bottom to top. The UI calls it as it draws; applications
// don't need to.
func (s *UIState) SetupInputLayers(roots []input.Layerer) {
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
func (s *UIState) Input() *input.State {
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
func (s *UIState) Changes() uint64 { return s.changes }

// SetTextCache sets whether the UI's texts draw from images of themselves
// (see ebitenui.UI.TextCache). The UI calls it; applications don't need to.
func (s *UIState) SetTextCache(on bool) { s.textCache = on }

// BeginUpdate begins an update of the UI's widgets: focused holds the
// focus as it begins, and no toast has offered itself to a Back yet. The
// UI calls it; applications don't need to.
func (s *UIState) BeginUpdate(focused Focuser) {
	s.focused, s.toast = focused, nil
	s.updates++
}

// holdsFocus reports whether the focus of the widget's UI is on it or on a
// widget inside it.
func (w *Widget) holdsFocus() bool {
	s := w.uiStateOf()
	return s != nil && s.focused != nil && s.focused.GetWidget().within(w)
}

// SetUIState gives a widget at the top of a UI's tree, the UI's container
// or a window's, the UI's state, which it and the widgets under it share.
// The UI calls it; applications don't need to.
func (w *Widget) SetUIState(s *UIState) {
	w.uiState = s
}

// uiStateOf returns the state of the UI the widget is in: the one given to
// the top of its tree; nil in no UI. A widget that headed a tree once and
// is now under another takes the state of the tree it is in, as with the
// theme.
func (w *Widget) uiStateOf() *UIState {
	for w.parent != nil {
		w = w.parent
	}
	return w.uiState
}

// markChanged marks a change of its UI's picture the widget made by itself.
func (w *Widget) markChanged() {
	if s := w.uiStateOf(); s != nil {
		s.changes++
	}
}

// DropDeferred forgets what was deferred outside a draw, so it doesn't
// carry into the next. The UI calls it as each draw begins.
func (s *UIState) DropDeferred() {
	clear(s.deferredRenders)
	s.deferredRenders = s.deferredRenders[:0]
}

// RenderDeferred draws what the UI's widgets deferred as they drew this
// frame, in the order they deferred it, a render deferred by a deferred
// one after those before it, and forgets it. The UI calls it as its draw
// ends.
func (s *UIState) RenderDeferred(screen *ebiten.Image) {
	for i := 0; i < len(s.deferredRenders); i++ { // a render may defer another
		s.deferredRenders[i](screen)
	}
	clear(s.deferredRenders)
	s.deferredRenders = s.deferredRenders[:0]
}
