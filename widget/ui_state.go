package widget

import "github.com/hajimehoshi/ebiten/v2"

// UIState is what a UI's widgets share and the UI reads: the changes they
// make to its picture by themselves (UI.Changed), the presses they take
// over, as a scroll container dragging its content, and whether its texts
// draw from images of themselves, on the pages they share. A UI holds one
// and hands it to the top of its trees, its container and each window,
// with SetUIState, as it hands them its theme; a widget finds it through
// its parents. A widget in no UI shares none: what it marks goes nowhere.
type UIState struct {
	changes      uint64
	pressCancels uint64
	textCache    bool
	textPages    textPagePool
	// deferredRenders draw after the rest of the UI, on top (DeferRender).
	deferredRenders []RenderFunc
}

// Changes returns how many changes the UI's widgets have marked.
func (s *UIState) Changes() uint64 { return s.changes }

// SetTextCache sets whether the UI's texts draw from images of themselves
// (see ebitenui.UI.TextCache). The UI calls it; applications don't need to.
func (s *UIState) SetTextCache(on bool) { s.textCache = on }

// SetUIState gives a widget at the top of a UI's tree, the UI's container
// or a window's, the UI's state, which it and the widgets under it share.
// The UI calls it; applications don't need to.
func (w *Widget) SetUIState(s *UIState) {
	w.uiState = s
}

// uiStateOf returns the state of the UI the widget is in, found at the top
// of its tree; nil in no UI.
func (w *Widget) uiStateOf() *UIState {
	for ; w != nil; w = w.parent {
		if w.uiState != nil {
			return w.uiState
		}
	}
	return nil
}

// markChanged marks a change of its UI's picture the widget made by itself.
func (w *Widget) markChanged() {
	if s := w.uiStateOf(); s != nil {
		s.changes++
	}
}

// RenderDeferred draws what the UI's widgets deferred this frame, in the
// order they deferred it, and forgets it. The UI calls it as it draws.
func (s *UIState) RenderDeferred(screen *ebiten.Image) {
	for i := 0; i < len(s.deferredRenders); i++ { // a render may defer another
		s.deferredRenders[i](screen)
	}
	clear(s.deferredRenders)
	s.deferredRenders = s.deferredRenders[:0]
}
