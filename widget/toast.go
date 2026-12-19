package widget

import (
	img "image"
	"math"
	"time"

	"github.com/ebitenui/ebitenui/event"
	"github.com/ebitenui/ebitenui/input"
	"github.com/hajimehoshi/ebiten/v2"
)

// defaultToastDuration is how long a toast shows with no Duration set.
const defaultToastDuration = 3 * time.Second

// Toast shows a short message for a while, then hides: a gamepad plugged
// in, a game saved, a setting applied. Show shows a message in place of
// any showing, ShowContent any widget, as an icon beside a title, for the
// toast's Duration, fading in and out over its Fade when it has one. Its
// time is counted in updates at Ebitengine's TPS, so it pauses with the
// game's ticks, and waits while the game's window is unfocused, as
// minimized, so it shows on for the player once the window is back, while
// a container it is in is hidden, and while the focus is in its content.
// It works only while showing: hidden, it neither counts nor marks
// changes.
// For several messages at once, one after another, see Notifications.
//
// With Dismissible, the player dismisses it before its time is up, with a
// finger or the mouse or by Back (see Dismissible); DismissedEvent tells.
//
// A toast is a container of its message's text or its content, hidden
// until shown. The game places it, as at the bottom of the screen with an
// AnchorLayoutData among its ContainerOpts, and gives it its background
// (ContainerOpts), padding (Padding) and text's look (TextOpts).
type Toast struct {
	// DismissedEvent tells of the player dismissing a message or content
	// (Dismissible).
	DismissedEvent *event.Event

	duration, fade time.Duration
	padding        *Insets
	containerOpts  []ContainerOpt
	textOpts       []TextOpt
	dismissible    bool

	init      *MultiOnce
	container *Container
	text      *Text
	message   string
	content   PreferredSizeLocateableWidget // the content showing; nil for a message
	left      int                           // updates it still shows
	shown     int                           // updates it has shown
	age       int                           // updates since shown, the newest the least
	dismissed bool                          // dismissed, fading out
	swipe     struct {
		down, moving bool
		x, offset    int // where the press began, how far the toast follows it
	}
}

// ToastDismissedEventArgs tell of the player dismissing a toast's message
// or content.
type ToastDismissedEventArgs struct {
	Toast   *Toast
	Message string                        // the message dismissed; "" for content
	Content PreferredSizeLocateableWidget // the content dismissed; nil for a message
}

// ToastOpt is an option of NewToast: it configures the toast.
type ToastOpt func(t *Toast)

// ToastOptions is the type of ToastOpts, whose methods are the options of
// NewToast.
type ToastOptions struct{}

// ToastOpts holds the options of NewToast.
var ToastOpts ToastOptions

// NewToast returns a toast, hidden.
func NewToast(opts ...ToastOpt) *Toast {
	t := &Toast{DismissedEvent: &event.Event{}, duration: defaultToastDuration, init: &MultiOnce{}}
	t.init.Append(t.createWidget)
	for _, o := range opts {
		o(t)
	}
	return t
}

// Duration sets how long a message shows, fades included; by default 3
// seconds.
func (o ToastOptions) Duration(d time.Duration) ToastOpt {
	return func(t *Toast) { t.duration = d }
}

// Fade sets how long a message takes to fade in as it shows, and out as
// its time ends; by default 0, shown and hidden at once.
func (o ToastOptions) Fade(d time.Duration) ToastOpt {
	return func(t *Toast) { t.fade = d }
}

// Padding sets the room around the message.
func (o ToastOptions) Padding(i *Insets) ToastOpt {
	return func(t *Toast) { t.padding = i }
}

// ContainerOpts configures the toast's container: its background, widget
// options and layout data. The toast sets its layout.
func (o ToastOptions) ContainerOpts(opts ...ContainerOpt) ToastOpt {
	return func(t *Toast) { t.containerOpts = append(t.containerOpts, opts...) }
}

// Dismissible lets the player dismiss what the toast shows before its
// time is up: a finger or the mouse swipes it sideways, the toast
// following and fading, and let go past a third of its width it goes;
// Back, from Escape or a gamepad's right face button by default, when no
// widget, on-screen keyboard or context menu takes it, dismisses the
// newest dismissible toast showing in the UI rather than calling its
// BackHandler, fading it out over its Fade. Its time waits while a press
// holds it.
func (o ToastOptions) Dismissible() ToastOpt {
	return func(t *Toast) { t.dismissible = true }
}

// DismissedHandler is told as the player dismisses a message or content.
func (o ToastOptions) DismissedHandler(f func(args *ToastDismissedEventArgs)) ToastOpt {
	return func(t *Toast) { t.DismissedEvent.AddHandler(event.WrapHandler(f)) }
}

// TextOpts configures the message's text: its face, color and position.
// The toast sets its label.
func (o ToastOptions) TextOpts(opts ...TextOpt) ToastOpt {
	return func(t *Toast) { t.textOpts = append(t.textOpts, opts...) }
}

// Show shows message for the toast's duration, in place of any message or
// content showing: a toast hidden fades in, one showing shows the new
// message at once, its time starting over.
func (t *Toast) Show(message string) {
	t.init.Do()
	t.text.Label = message
	t.show(t.text)
	t.message, t.content = message, nil
}

// ShowContent shows content, any widget, as Show shows a message.
func (t *Toast) ShowContent(content PreferredSizeLocateableWidget) {
	t.init.Do()
	t.show(content)
}

// show shows content for the toast's duration, in place of what shows.
func (t *Toast) show(content PreferredSizeLocateableWidget) {
	if c := t.container.Children(); len(c) != 1 || c[0] != content {
		t.container.RemoveChildren()
		t.container.AddChild(content)
	}
	fade := t.fadeUpdates()
	if t.left == 0 || fade == 0 {
		t.shown = 0
	} else {
		t.shown = fade // already in
	}
	t.message, t.content, t.left = "", content, updatesIn(t.duration)
	t.age, t.dismissed = 0, false
	t.look()
	t.container.GetWidget().SetVisibility(VisibilityShow)
}

// Hide hides the toast at once.
func (t *Toast) Hide() {
	t.init.Do()
	t.message, t.content, t.left, t.dismissed = "", nil, 0, false
	t.swipe.down, t.swipe.moving, t.swipe.offset = false, false, 0
	t.look()
	t.container.GetWidget().SetVisibility(VisibilityNone)
}

// Message returns the message showing, or "" while the toast is hidden or
// shows content.
func (t *Toast) Message() string { return t.message }

// Showing reports whether the toast shows a message or content.
func (t *Toast) Showing() bool { return t.left > 0 }

// GetFocusers returns what the content showing holds that takes the focus;
// none while the toast is hidden.
func (t *Toast) GetFocusers() []Focuser {
	t.init.Do()
	return t.container.GetFocusers()
}

// GetDropTargets returns the drop targets the toast is and the content
// showing holds.
func (t *Toast) GetDropTargets() []HasWidget {
	t.init.Do()
	return t.container.appendChildDropTargets(appendDropTarget(nil, t))
}

// Container returns the toast's container.
func (t *Toast) Container() *Container {
	t.init.Do()
	return t.container
}

// Text returns the message's text.
func (t *Toast) Text() *Text {
	t.init.Do()
	return t.text
}

// GetWidget implements HasWidget.
func (t *Toast) GetWidget() *Widget {
	t.init.Do()
	return t.container.GetWidget()
}

// PreferredSize implements PreferredSizer.
func (t *Toast) PreferredSize() (int, int) {
	t.init.Do()
	return t.container.PreferredSize()
}

// SetLocation implements Locateable.
func (t *Toast) SetLocation(rect img.Rectangle) {
	t.init.Do()
	t.container.SetLocation(rect)
}

// Validate validates the toast and what it shows in the UI's theme.
func (t *Toast) Validate() {
	t.init.Do()
	t.container.Validate()
}

// RequestRelayout implements Relayoutable.
func (t *Toast) RequestRelayout() {
	t.init.Do()
	t.container.RequestRelayout()
}

// SetupInputLayer implements input.Layerer.
func (t *Toast) SetupInputLayer(layers *input.Layers) {
	t.init.Do()
	t.container.SetupInputLayer(layers)
}

// Render implements Renderer.
func (t *Toast) Render(screen *ebiten.Image) {
	t.init.Do()
	t.container.Render(screen)
}

// Update counts an update of the message showing, fading it, and hides it
// once its time is up; dismissible, it follows a swipe and offers itself
// to a Back no widget takes. While hidden, while the game's window is
// unfocused, or while a press or the focus is in it, it counts nothing.
func (t *Toast) Update(updObj *UpdateObject) {
	t.init.Do()
	t.container.Update(updObj)
	w := t.container.GetWidget()
	if t.left == 0 || !w.IsVisible() {
		return
	}
	if t.dismissible && !t.dismissed {
		t.updateSwipe()
		if t.left == 0 {
			return // swiped away
		}
		w.uiStateOf().offerToast(t, t.age)
	}
	if t.swipe.down || !w.Input().WindowFocused() || w.holdsFocus() {
		return
	}
	t.left--
	t.shown++
	t.age++
	if t.left == 0 {
		t.Hide()
		w.markChanged() // gone by itself
		return
	}
	if t.look() {
		w.markChanged()
	}
}

// updateSwipe has the toast follow a press dragged sideways on it, the
// press clicking nothing in it once it is a swipe, and on letting go
// dismisses it past a third of its width, else puts it back.
func (t *Toast) updateSwipe() {
	w := t.container.GetWidget()
	in := w.Input()
	x, y := in.CursorPosition()
	s := &t.swipe
	switch {
	case in.MouseButtonJustPressedLayer(ebiten.MouseButtonLeft, w.EffectiveInputLayer()):
		if w.In(x, y) {
			s.down, s.moving, s.x, s.offset = true, false, x, 0
		}
	case s.down && in.MouseButtonPressed(ebiten.MouseButtonLeft):
		s.offset = x - s.x
		if t.look() {
			w.markChanged()
		}
		if !s.moving && abs(s.offset) > w.dragSettings().Start {
			s.moving = true
			w.takePress()
		}
	case s.down:
		off := s.offset
		s.down, s.moving, s.offset = false, false, 0
		if abs(off) > w.Rect.Dx()/3 {
			t.dismiss(true)
		} else if t.look() {
			w.markChanged()
		}
	}
}

// dismiss dismisses what the toast shows for the player and tells of it:
// at once after a swipe, else fading out over its fade from where it is.
func (t *Toast) dismiss(swiped bool) {
	event.FireNew(t.DismissedEvent, t.GetWidget().Queue(), ToastDismissedEventArgs{Toast: t, Message: t.message, Content: t.content})
	if f := t.fadeUpdates(); f > 0 && !swiped {
		t.left = min(t.left, max(1, int(math.Ceil(float64(t.opacity())*float64(f)))))
		t.dismissed = true
	} else {
		t.Hide()
	}
	t.container.GetWidget().markChanged()
}

// look sets the toast's opacity and where it draws, reporting whether
// either changed: faded in and out over its fade, and while swiped, as far
// across as the press and fainter the further.
func (t *Toast) look() bool {
	o, off := t.opacity(), t.swipe.offset
	if off != 0 {
		o *= max(0, 1-float32(abs(off))/float32(max(1, t.container.GetWidget().Rect.Dx())))
	}
	changed := o != t.container.Opacity() || off != t.container.drawOffset.X
	if o != t.container.Opacity() {
		t.container.SetOpacity(o)
	}
	t.container.drawOffset.X = off
	return changed
}

// fadeUpdates returns how many updates a fade lasts, 0 for none.
func (t *Toast) fadeUpdates() int {
	if t.fade <= 0 {
		return 0
	}
	return updatesIn(t.fade)
}

// opacity returns the opacity the message shows at: rising over the fade
// from its start, falling over the fade to its end; 1 without one.
func (t *Toast) opacity() float32 {
	f := float32(t.fadeUpdates())
	if f == 0 {
		return 1
	}
	return min(1, float32(t.shown)/f, float32(t.left)/f)
}

func (t *Toast) createWidget() {
	t.text = NewText(t.textOpts...)
	t.container = NewContainer(append(t.containerOpts, ContainerOpts.Layout(NewRowLayout(RowLayoutOpts.Padding(t.padding))))...)
	t.container.AddChild(t.text)
	t.container.GetWidget().SetVisibility(VisibilityNone)
	t.containerOpts, t.textOpts = nil, nil
}
