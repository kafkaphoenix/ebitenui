package widget

import (
	img "image"
	"slices"

	"github.com/ebitenui/ebitenui/input"
	"github.com/hajimehoshi/ebiten/v2"
)

// Notifications shows notices for a while each, one under another: an
// achievement, a game saved, a friend online. Push adds a notice of any
// widget, as an icon beside a title and a line, PushText one of text. As
// many show at once as the Limit, 1 by default, so one after another; the
// rest wait in the order pushed, so none is lost however many come at
// once, as after a jump in time. A notice's time starts when it shows,
// and waits while the game's window is unfocused, as minimized, or the
// notifications are hidden, so notices wait for the player.
//
// Each notice shows in a Toast of the notifications' ToastOpts: its
// duration, fade, padding and looks, and whether the player may dismiss it
// (ToastOpts.Dismissible), Back taking the newest notice. A notice taking
// the place of one gone shows at the bottom. The game places the
// notifications, as at a corner of the screen with an AnchorLayoutData
// among its ContainerOpts; the notices line up on the side it anchors
// them to, so one wider than the rest moves none of them.
type Notifications struct {
	limit         int
	spacing       int
	toastOpts     []ToastOpt
	containerOpts []ContainerOpt

	init      *multiOnce
	container *Container
	toasts    []*Toast // made as needed, up to the limit, and reused
	waiting   []notice
}

// notice is a notice waiting to show: content, or a message for a toast's
// text.
type notice struct {
	content PreferredSizeLocateableWidget
	message string
}

// NotificationsOpt is an option of NewNotifications: it configures the
// notifications.
type NotificationsOpt func(n *Notifications)

// NotificationsOptions is the type of NotificationsOpts, whose methods are
// the options of NewNotifications.
type NotificationsOptions struct{}

// NotificationsOpts holds the options of NewNotifications.
var NotificationsOpts NotificationsOptions

// NewNotifications returns notifications showing nothing.
func NewNotifications(opts ...NotificationsOpt) *Notifications {
	n := &Notifications{limit: 1, init: &multiOnce{}}
	n.init.Append(n.createWidget)
	for _, o := range opts {
		o(n)
	}
	return n
}

// Limit sets how many notices show at once; by default 1.
func (o NotificationsOptions) Limit(l int) NotificationsOpt {
	return func(n *Notifications) { n.limit = max(1, l) }
}

// Spacing sets the gap between notices, in pixels.
func (o NotificationsOptions) Spacing(s int) NotificationsOpt {
	return func(n *Notifications) { n.spacing = s }
}

// ToastOpts configures the toast each notice shows in: its duration, fade,
// padding and looks.
func (o NotificationsOptions) ToastOpts(opts ...ToastOpt) NotificationsOpt {
	return func(n *Notifications) { n.toastOpts = append(n.toastOpts, opts...) }
}

// ContainerOpts configures the notifications' own container, as its widget
// options and layout data. The notifications set its layout.
func (o NotificationsOptions) ContainerOpts(opts ...ContainerOpt) NotificationsOpt {
	return func(n *Notifications) { n.containerOpts = append(n.containerOpts, opts...) }
}

// Push adds a notice of content, which shows as soon as there is room.
func (n *Notifications) Push(content PreferredSizeLocateableWidget) {
	n.init.Do()
	n.waiting = append(n.waiting, notice{content: content})
	n.fill()
}

// PushText adds a notice of a message, shown in the toast's text.
func (n *Notifications) PushText(message string) {
	n.init.Do()
	n.waiting = append(n.waiting, notice{message: message})
	n.fill()
}

// Waiting returns how many notices wait for room to show.
func (n *Notifications) Waiting() int { return len(n.waiting) }

// Clear takes every notice away, those showing and those waiting.
func (n *Notifications) Clear() {
	n.init.Do()
	clear(n.waiting)
	n.waiting = n.waiting[:0]
	for _, t := range n.toasts {
		t.Hide()
	}
	n.container.RemoveChildren()
}

// Container returns the notifications' container, its children the toasts
// showing, top to bottom.
func (n *Notifications) Container() *Container {
	n.init.Do()
	return n.container
}

// GetFocusers returns what the toasts showing hold that takes the focus.
func (n *Notifications) GetFocusers() []Focuser {
	n.init.Do()
	return n.container.GetFocusers()
}

// GetDropTargets returns the drop targets the notices are and the toasts
// showing hold.
func (n *Notifications) GetDropTargets() []HasWidget {
	n.init.Do()
	return n.container.appendChildDropTargets(appendDropTarget(nil, n))
}

// GetWidget implements HasWidget.
func (n *Notifications) GetWidget() *Widget {
	n.init.Do()
	return n.container.GetWidget()
}

// PreferredSize implements PreferredSizer.
func (n *Notifications) PreferredSize() (int, int) {
	n.init.Do()
	return n.container.PreferredSize()
}

// SetLocation implements Locateable.
func (n *Notifications) SetLocation(rect img.Rectangle) {
	n.init.Do()
	n.container.SetLocation(rect)
}

// Validate validates the notifications and the notices they show in the
// UI's theme.
func (n *Notifications) Validate() {
	n.init.Do()
	n.container.Validate()
}

// RequestRelayout implements Relayoutable.
func (n *Notifications) RequestRelayout() {
	n.init.Do()
	n.container.RequestRelayout()
}

// SetupInputLayer implements input.Layerer.
func (n *Notifications) SetupInputLayer(layers *input.Layers) {
	n.init.Do()
	n.container.SetupInputLayer(layers)
}

// Render implements Renderer.
func (n *Notifications) Render(screen *ebiten.Image) {
	n.init.Do()
	n.container.Render(screen)
}

// Update counts an update of the notices showing, and shows those waiting
// in the place of those gone; while hidden it does nothing.
func (n *Notifications) Update(updObj *UpdateObject) {
	n.init.Do()
	if !n.container.GetWidget().IsVisible() {
		return
	}
	n.container.Update(updObj)
	n.fill()
}

// fill takes the toasts gone out of the column, and shows waiting notices
// in toasts free, up to the limit, at the bottom.
func (n *Notifications) fill() {
	for _, c := range slices.Backward(n.container.children) { // from the last: those after one taken out move up
		if t, ok := c.(*Toast); ok && !t.Showing() {
			n.container.RemoveChild(t)
		}
	}
	for len(n.waiting) > 0 && len(n.container.children) < n.limit {
		t := n.freeToast()
		next := n.waiting[0]
		n.waiting[0] = notice{}
		n.waiting = slices.Delete(n.waiting, 0, 1)
		if next.content != nil {
			t.ShowContent(next.content)
		} else {
			t.Show(next.message)
		}
		t.GetWidget().LayoutData = RowLayoutData{Position: n.lineUp()}
		n.container.AddChild(t)
	}
}

// lineUp returns where a notice lines up in the column: on the side the
// notifications are anchored to (AnchorLayoutData), at the start in any
// other layout.
func (n *Notifications) lineUp() RowLayoutPosition {
	ld, _ := n.container.GetWidget().LayoutData.(AnchorLayoutData)
	switch ld.HorizontalPosition {
	case AnchorCenter:
		return RowLayoutPositionCenter
	case AnchorEnd:
		return RowLayoutPositionEnd
	case AnchorStart:
	}
	return RowLayoutPositionStart
}

// freeToast returns a toast showing nothing, made if none is free.
func (n *Notifications) freeToast() *Toast {
	for _, t := range n.toasts {
		if !t.Showing() {
			return t
		}
	}
	t := NewToast(n.toastOpts...)
	n.toasts = append(n.toasts, t)
	return t
}

func (n *Notifications) createWidget() {
	n.container = NewContainer(append(n.containerOpts, ContainerOpts.Layout(NewRowLayout(
		RowLayoutOpts.Direction(DirectionVertical),
		RowLayoutOpts.Spacing(n.spacing),
	)))...)
	n.containerOpts = nil
}
