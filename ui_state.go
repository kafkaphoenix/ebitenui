package ebitenui

import (
	"image"

	"github.com/ebitenui/ebitenui/event"
	"github.com/ebitenui/ebitenui/input"
	"github.com/ebitenui/ebitenui/internal/uistate"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
)

// sharedState is what the UI's widgets share, as the UI uses it. The
// widget package makes it, of a type it keeps to itself, which documents its
// methods (widget's uiState).
type sharedState interface {
	// Its trees, the container's and each window's, by the widget at their top.
	Attach(top *widget.Widget)
	Detach(top *widget.Widget)
	SetTheme(top *widget.Widget, theme *widget.Theme)
	Relayouts() []*widget.Widget
	ForgetRelayouts()

	// Its windows.
	OpenWindow(w *widget.Window, remove widget.RemoveWindowFunc)
	ReopenWindow(w *widget.Window)
	WindowPressed(w *widget.Window) bool

	// An update.
	SetTextCache(on bool)
	SetWheel(w *widget.WheelSettings)
	SetDrag(d *widget.DragSettings)
	Input() *input.State
	BeginUpdate(focused widget.Focuser)
	SetDropTargets(d *widget.DragAndDrop, targets []widget.HasWidget)
	TakeBack() bool
	Queue() *event.Queue

	// A layout and a draw.
	SetScreen(screen image.Rectangle)
	SetupInputLayers(roots []input.Layerer)
	DropDeferred()
	RenderDeferred(screen *ebiten.Image)
	Changes() uint64
}

// state returns what the UI's widgets share, made as first asked: a UI has
// no constructor to make it in.
func (u *UI) state() sharedState {
	if u.shared == nil {
		u.share()
	}
	return u.shared
}

// share makes what the UI's widgets share: apart from state, which each
// update asks many times, so that it is inlined.
func (u *UI) share() {
	s, ok := uistate.New().(sharedState)
	if !ok {
		panic("ebitenui: the widget package's state of a UI lacks what the UI calls")
	}
	u.shared, u.input = s, s.Input()
}

// Input returns the UI's input: what it made of the devices this frame,
// whether it is hovered, the cursor's shape it wishes.
func (u *UI) Input() *input.State {
	if u.input == nil {
		u.share()
	}
	return u.input
}
