package widget

import (
	img "image"
	"math"

	"github.com/ebitenui/ebitenui/event"
	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/input"

	"github.com/hajimehoshi/ebiten/v2"
)

// ScrollContainer shows its content through a view, scrolled to ScrollLeft
// and ScrollTop, each from 0 at the start to 1 at the end. ScrollBy, a
// drag, the keys and a gamepad while the view holds the focus, and the
// focus moving to a widget in it scroll it; a ScrollPane adds scrollbars
// and the wheel.
type ScrollContainer struct {
	ScrollLeft float64
	ScrollTop  float64

	// ScrollMovedEvent fires when a drag, the motion left after one,
	// ScrollBy, as the keys and a gamepad's do, or ScrollIntoView, as the
	// focus moving does, scrolls the content, with
	// ScrollContainerScrollMovedEventArgs.
	ScrollMovedEvent *event.Event

	widgetOpts          []Opt
	definedImage        *ScrollContainerImage // given; image is it or the theme's
	image               *ScrollContainerImage
	content             PreferredSizeLocateableWidget
	forwarding          PreferredSizeLocateableWidget // the content whose events it forwards
	contentLayer        input.Layer                   // the content's input layer, kept from frame to frame
	padding             *Insets
	stretchContentWidth bool
	dragToScroll        bool
	drag                scrollDrag
	placed              placedScroll // the scroll and the spans as the content was last placed
	told                img.Point    // the content's size PreferredSize last told, as its parents laid it out
	tabOrder            int
	focus               scrollFocus // the view as a focus stop, while nothing in its content takes the focus
	wheelStep           func() int  // the pixels a notch of the wheel scrolls; nil for a third of the view
	focusAt             float64     // where a widget the focus moves to goes down the view, as ScrollVisible's p; below 0, as little a scroll as shows it

	init      *MultiOnce
	widget    *Widget
	renderBuf *image.MaskedRenderBuffer
}

// ScrollContainerOpt is an option of NewScrollContainer: it configures the
// scroll container.
type ScrollContainerOpt func(s *ScrollContainer)

// ScrollContainerScrollMovedEventArgs are the arguments of ScrollMovedEvent:
// where the content is scrolled to, as ScrollLeft and ScrollTop hold it.
type ScrollContainerScrollMovedEventArgs struct {
	ScrollContainer *ScrollContainer
	Left, Top       float64
}

// placedScroll is a scroll container's scroll and the pixels its content
// scrolled each way as it was last placed.
type placedScroll struct {
	left, top    float64
	spanX, spanY int
}

// keepPixels returns the scroll that keeps the pixels scrolled as the span
// goes from before to now: a content resized keeps what shows at the
// view's start in place. A scroll set since it was placed, or at either
// end, stays as it is: content scrolled to its end stays at its end, as a
// log does.
func keepPixels(scroll, placed float64, before, now int) float64 {
	if scroll != placed || scroll <= 0 || scroll >= 1 || before == now || before <= 0 || now <= 0 {
		return scroll
	}
	return min(1, scroll*float64(before)/float64(now))
}

const (
	dragThreshold = 8    // pixels a press moves before it drags the content
	dragFriction  = 0.95 // the share of its speed the content keeps each update after a drag
	dragStop      = 0.5  // pixels an update below which the content stops
)

// scrollDrag is a drag of the content in progress, or the motion left
// after one.
type scrollDrag struct {
	pressed, dragging   bool
	finger              bool    // whether a finger pressed: it drags without DragToScroll
	startX, startY      int     // where the press began
	startLeft, startTop float64 // the scroll then, in pixels
	cancels             uint64  // the UI's press cancels then: the press is another's once they change
	lastX, lastY        int     // the pointer on the last update
	vx, vy              float64 // the scroll's speed, in pixels an update
}

// ScrollContainerImage is a scroll container's images: Idle behind the
// view, and Disabled in its place while disabled; Mask, the shape the
// content shows through; Focused while the view holds the focus. Idle and
// Mask are required.
type ScrollContainerImage struct {
	Idle     *image.NineSlice
	Disabled *image.NineSlice
	Mask     *image.NineSlice
	// Focused draws while the view itself holds the focus (Focus); nil
	// draws Idle.
	Focused *image.NineSlice
}

// ScrollContainerOptions is the type of ScrollContainerOpts, whose methods
// are the options of NewScrollContainer.
type ScrollContainerOptions struct {
}

// ScrollContainerOpts holds the options of NewScrollContainer.
var ScrollContainerOpts ScrollContainerOptions

// NewScrollContainer makes a scroll container with the given options;
// Content is required.
func NewScrollContainer(opts ...ScrollContainerOpt) *ScrollContainer {
	s := &ScrollContainer{
		ScrollMovedEvent: &event.Event{},
		focusAt:          -1,

		init: &MultiOnce{},

		renderBuf: image.NewMaskedRenderBuffer(),
	}
	s.focus.s = s

	s.init.Append(s.createWidget)

	for _, o := range opts {
		o(s)
	}

	if s.padding == nil {
		s.padding = &Insets{}
	}

	return s
}

// Validate takes the scroll container's images, its own or its theme's
// lists', and validates its content. It panics without content, or without
// an Idle or Mask image.
func (s *ScrollContainer) Validate() {
	if s.content == nil {
		panic("ScrollContainer: Content is required.")
	}
	s.init.Do()
	// Without images of its own, a scroll container looks like its
	// theme's lists.
	s.image = s.definedImage
	if s.image == nil {
		if theme := s.GetWidget().GetTheme(); theme != nil && theme.ListTheme != nil {
			s.image = theme.ListTheme.ScrollContainerImage
		}
	}
	if s.image == nil {
		panic("ScrollContainer: Image is required, given or in the theme's lists.")
	}
	if s.image.Idle == nil {
		panic("ScrollContainer: Image.Idle is required.")
	}
	if s.image.Mask == nil {
		panic("ScrollContainer: Image.Mask is required.")
	}

	s.content.GetWidget().setParent(s.widget)
	s.content.GetWidget().self = s.content
	if s.forwarding != s.content { // once per content: validated again, it makes no handlers again
		s.forwarding = s.content
		s.content.GetWidget().passEventsTo(s.widget)
	}

	s.content.Validate()
}

// WidgetOpts sets the options of the scroll container's widget.
func (o ScrollContainerOptions) WidgetOpts(opts ...Opt) ScrollContainerOpt {
	return func(s *ScrollContainer) {
		s.widgetOpts = append(s.widgetOpts, opts...)
	}
}

// Image sets the scroll container's images; without them, it takes its
// theme's list images.
func (o ScrollContainerOptions) Image(i *ScrollContainerImage) ScrollContainerOpt {
	return func(s *ScrollContainer) {
		s.definedImage = i
	}
}

// Content sets the widget the scroll container shows; it is required.
func (o ScrollContainerOptions) Content(c PreferredSizeLocateableWidget) ScrollContainerOpt {
	return func(s *ScrollContainer) {
		s.content = c
	}
}

// Padding sets the room between the scroll container's edges and its view.
func (o ScrollContainerOptions) Padding(p *Insets) ScrollContainerOpt {
	return func(s *ScrollContainer) {
		s.padding = p
	}
}

// DragToScroll lets the mouse scroll by dragging the content, as a finger
// always does: a press in the view that moves more than a few pixels drags
// the content along and clicks nothing when released. Let go while moving,
// the content keeps going and slows to a stop; a press catches it.
func (o ScrollContainerOptions) DragToScroll() ScrollContainerOpt {
	return func(s *ScrollContainer) {
		s.dragToScroll = true
	}
}

// TabOrder sets where the view comes in the focus order while it takes the
// focus itself (GetFocusers); below 0, it never does.
func (o ScrollContainerOptions) TabOrder(tabOrder int) ScrollContainerOpt {
	return func(s *ScrollContainer) {
		s.tabOrder = tabOrder
	}
}

// StretchContentWidth makes the content as wide as the view, scrolling up
// and down only.
func (o ScrollContainerOptions) StretchContentWidth() ScrollContainerOpt {
	return func(s *ScrollContainer) {
		s.stretchContentWidth = true
	}
}

// GetWidget returns the scroll container's widget.
func (s *ScrollContainer) GetWidget() *Widget {
	s.init.Do()
	return s.widget
}

// SetLocation places the scroll container in rect.
func (s *ScrollContainer) SetLocation(rect img.Rectangle) {
	s.init.Do()
	s.widget.Rect = rect
}

// PreferredSize is the content's preferred size with the padding, at least
// its widget's minimum size.
func (s *ScrollContainer) PreferredSize() (int, int) {
	s.init.Do()
	w, h := s.content.PreferredSize()
	s.told = img.Pt(w, h)
	return s.widget.atLeastMin(w+s.padding.Dx(), h+s.padding.Dy())
}

// SetupInputLayer adds an input layer over the view for the content, and
// the content's own; a hidden scroll container adds none.
func (s *ScrollContainer) SetupInputLayer(layers *input.Layers) {
	s.init.Do()

	if s.widget.IsVisible() {
		if s.contentLayer.RectFunc == nil { // made once, kept from frame to frame
			s.contentLayer = input.Layer{
				DebugLabel: "scroll container content",
				EventTypes: input.LayerEventTypeAll ^ input.LayerEventTypeWheel,
				BlockLower: true,
				FullScreen: false,
				RectFunc:   s.ViewRect,
			}
		}
		s.content.GetWidget().ElevateToNewInputLayer(layers, &s.contentLayer)

		if il, ok := s.content.(input.Layerer); ok {
			il.SetupInputLayer(layers)
		}
	}
}

// Render draws the scroll container's image and its content, scrolled,
// within the view.
func (s *ScrollContainer) Render(screen *ebiten.Image) {
	s.init.Do()

	s.clampScroll()

	s.widget.Render(screen)

	s.draw(screen)

	s.renderContent(screen)
}

// Update updates the scroll container's drag and its content, and scrolls
// by the keys and a gamepad while the view holds the focus.
func (s *ScrollContainer) Update(updObj *UpdateObject) {
	s.init.Do()

	s.widget.Update(updObj)

	s.updateDrag()
	if s.focus.focused {
		s.takeDirections(updObj.Actions)
	}

	r, ok := s.content.(Updater)
	if !ok {
		return
	}
	r.Update(updObj)
}

// GetFocusers returns the widgets in the content that take the focus; with
// none, the view itself while the content overflows it (Focus).
func (s *ScrollContainer) GetFocusers() []Focuser {
	s.init.Do()
	result := appendFocusers(nil, s.content)
	if len(result) == 0 && s.overflows() {
		result = appendFocusers(result, &s.focus) // as any focuser: shown, enabled, in the focus order
	}
	return result
}

// GetDropTargets returns the drop targets the scroll container is and its
// content holds.
func (s *ScrollContainer) GetDropTargets() []HasWidget {
	result := appendDropTarget(nil, s)
	if s.content != nil {
		result = appendDropTargets(result, s.content)
	}
	return result
}

func (s *ScrollContainer) draw(screen *ebiten.Image) {
	i := s.image.Idle
	switch {
	case s.widget.IsDisabled():
		if s.image.Disabled != nil {
			i = s.image.Disabled
		}
	case s.focus.focused && s.image.Focused != nil:
		i = s.image.Focused
	}

	if i != nil {
		i.Draw(screen, s.widget.Rect.Dx(), s.widget.Rect.Dy(), func(opts *ebiten.DrawImageOptions) {
			s.widget.drawImageOptions(opts)
			s.drawImageOptions(opts)
		})
	}
}

func (s *ScrollContainer) drawImageOptions(opts *ebiten.DrawImageOptions) {
	if s.widget.IsDisabled() && s.image.Disabled == nil {
		opts.ColorScale.ScaleAlpha(0.35)
	}
}

// renderContent places the content, and draws it if it draws.
func (s *ScrollContainer) renderContent(screen *ebiten.Image) {
	s.placeContent()
	r, ok := s.content.(Renderer)
	if !ok {
		return
	}

	s.renderBuf.DrawIn(screen, s.ViewRect(),
		func(buf *ebiten.Image) {
			r.Render(buf)
		},
		func(buf *ebiten.Image) {
			s.image.Mask.Draw(buf, s.widget.Rect.Dx()-s.padding.Dx(), s.widget.Rect.Dy()-s.padding.Dy(), func(opts *ebiten.DrawImageOptions) {
				opts.GeoM.Translate(float64(s.widget.Rect.Min.X+s.padding.Left), float64(s.widget.Rect.Min.Y+s.padding.Top))
				opts.Blend = ebiten.BlendCopy
			})
		})
}

// placeContent places the content where it is scrolled to, as big as it
// prefers, or as wide as the view with StretchContentWidth, asking it to
// lay out again when that moves it, and the container's parents when it
// prefers another size than PreferredSize last told them, as a text
// wrapping at the view's new width. A content resized since it was last
// placed keeps the pixels scrolled (keepPixels).
func (s *ScrollContainer) placeContent() {
	cw, ch := s.content.PreferredSize()
	if s.told != img.Pt(cw, ch) {
		s.told = img.Pt(cw, ch)
		s.widget.relayoutTree()
	}

	vrect := s.ViewRect()
	if s.stretchContentWidth && cw < vrect.Dx() {
		cw = vrect.Dx()
	}
	spanX, spanY := max(0, cw-vrect.Dx()), max(0, ch-vrect.Dy())
	s.ScrollLeft = keepPixels(s.ScrollLeft, s.placed.left, s.placed.spanX, spanX)
	s.ScrollTop = keepPixels(s.ScrollTop, s.placed.top, s.placed.spanY, spanY)
	s.placed = placedScroll{left: s.ScrollLeft, top: s.ScrollTop, spanX: spanX, spanY: spanY}

	rect := img.Rect(0, 0, cw, ch)
	rect = rect.Add(s.widget.Rect.Min)
	rect = rect.Add(img.Point{s.padding.Left, s.padding.Top})

	rect = rect.Sub(img.Point{int(math.Round(float64(spanX) * s.ScrollLeft)), int(math.Round(float64(spanY) * s.ScrollTop))})

	if rect != s.content.GetWidget().Rect {
		s.content.SetLocation(rect)

		if r, ok := s.content.(Relayoutable); ok {
			r.RequestRelayout()
		}
	}
}

// ViewRect returns the view's rectangle on the screen: the scroll
// container's, less its padding.
func (s *ScrollContainer) ViewRect() img.Rectangle {
	s.init.Do()
	return s.padding.Apply(s.widget.Rect)
}

// ContentRect returns the content's rectangle on the screen, as scrolled.
func (s *ScrollContainer) ContentRect() img.Rectangle {
	return s.content.GetWidget().Rect
}

// ScrollVisible scrolls so w, a widget inside the content, shows: down to
// a fraction p of the way down the view, at its top for 0, in its middle
// for 0.5, at its bottom for 1, and sideways as little as shows it, or to
// its start if it is wider than the view. Content that fits the view one
// way doesn't scroll that way, and near the content's ends the scroll
// stops at them. It lays the content out first, changed just before too;
// a w outside the content changes nothing.
func (s *ScrollContainer) ScrollVisible(w HasWidget, p float64) {
	s.init.Do()
	if !s.contains(w.GetWidget()) {
		return
	}
	PlaceChildren(s)
	s.ScrollLeft, s.ScrollTop = s.scrollFor(w.GetWidget().Rect, p)
}

// scrollFor returns the scroll, each way from 0 to 1, that shows rect,
// laid out in the content: sideways as little as shows it, or its start
// where it is wider than the view; down to a fraction p of the way down
// the view, or for p below 0 as little as shows it, or its start where it
// is taller. Content that fits the view one way doesn't scroll that way.
func (s *ScrollContainer) scrollFor(rect img.Rectangle, p float64) (left, top float64) {
	view, content := s.ViewRect(), s.content.GetWidget().Rect
	spanX, spanY := s.scrollSpan()
	left = scrollTarget(rect.Min.X, rect.Max.X, view.Min.X, view.Max.X, content.Min.X, spanX, s.ScrollLeft)
	switch {
	case spanY == 0:
	case p < 0:
		top = scrollTarget(rect.Min.Y, rect.Max.Y, view.Min.Y, view.Max.Y, content.Min.Y, spanY, s.ScrollTop)
	default:
		top = min(1, max(0, (float64(rect.Min.Y-content.Min.Y)-p*float64(view.Dy()-rect.Dy()))/float64(spanY)))
	}
	return left, top
}

// showRows scrolls as little as shows the content's rows top to bottom,
// in its pixels from its top, the content as tall as it prefers now; the
// top wins where they don't both fit. Not laid out yet, it scrolls nothing
// and reports so.
func (s *ScrollContainer) showRows(top, bottom int) bool {
	s.init.Do()
	view := s.ViewRect().Dy()
	if view <= 0 {
		return false
	}
	_, ch := s.content.PreferredSize()
	span := max(0, ch-view)
	at := s.ScrollTop * float64(span) // set since it was placed
	if s.ScrollTop == s.placed.top {
		at = s.ScrollTop * float64(s.placed.spanY) // the pixels as placed
	}
	at = max(at, float64(bottom-view))
	at = min(at, float64(top))
	at = min(max(at, 0), float64(span))
	s.ScrollTop = 0
	if span > 0 {
		s.ScrollTop = at / float64(span)
	}
	s.placed.top, s.placed.spanY = s.ScrollTop, span // at these pixels, not kept from before
	return true
}

// contains reports whether w is the content or lies inside it.
func (s *ScrollContainer) contains(w *Widget) bool {
	for ; w != nil; w = w.parent {
		if w == s.content.GetWidget() {
			return true
		}
	}
	return false
}

// updateDrag follows a drag of the content, by a finger or, with
// DragToScroll, the mouse, or moves it on after one; a press another took
// before it dragged, as a long press, it lets go. Hidden, it takes no
// pointer, and stops where it is.
func (s *ScrollContainer) updateDrag() {
	d := &s.drag
	in := s.widget.Input()
	if !s.dragToScroll && !d.finger && in.TouchCount() == 0 {
		return
	}
	if !s.widget.IsVisible() {
		*d = scrollDrag{}
		return
	}
	if s.widget.resumed { // a drag from before an update it missed is over
		*d = scrollDrag{}
	}
	x, y := in.CursorPosition()
	spanX, spanY := s.scrollSpan()
	if in.MouseButtonJustPressedLayer(ebiten.MouseButtonLeft, s.content.GetWidget().EffectiveInputLayer()) &&
		img.Pt(x, y).In(s.ViewRect()) {
		*d = scrollDrag{pressed: true, finger: in.TouchCount() > 0, startX: x, startY: y, lastX: x, lastY: y,
			startLeft: s.ScrollLeft * float64(spanX), startTop: s.ScrollTop * float64(spanY), cancels: s.widget.pressCancelCount()}
		return
	}
	if d.pressed && !d.dragging && s.widget.pressCancelCount() != d.cancels { // another took the press first, as a long press
		*d = scrollDrag{}
		return
	}
	if d.pressed && s.widget.Input().MouseButtonPressed(ebiten.MouseButtonLeft) {
		s.followDrag(x, y, spanX, spanY)
		return
	}
	if d.pressed {
		if !d.dragging {
			d.vx, d.vy = 0, 0
		}
		d.pressed, d.dragging = false, false
	}
	s.fling(spanX, spanY)
}

// followDrag scrolls the content with the pointer, held at x, y since the
// press: once it has gone dragThreshold along a way the content scrolls,
// the drag takes the press over, so it clicks nothing.
func (s *ScrollContainer) followDrag(x, y, spanX, spanY int) {
	d := &s.drag
	dx, dy := x-d.startX, y-d.startY
	if !d.dragging && (spanX > 0 && abs(dx) > dragThreshold || spanY > 0 && abs(dy) > dragThreshold) {
		d.dragging = true
		s.widget.takePress()
	}
	if d.dragging {
		d.vx, d.vy = float64(d.lastX-x), float64(d.lastY-y)
		s.scrollTo(d.startLeft-float64(dx), d.startTop-float64(dy), spanX, spanY)
	}
	d.lastX, d.lastY = x, y
}

// fling moves the content on after a drag lets go, at the speed it was
// dragged, slowing by dragFriction each update until it stops or reaches
// an end.
func (s *ScrollContainer) fling(spanX, spanY int) {
	d := &s.drag
	if d.vx == 0 && d.vy == 0 {
		d.finger = false
		return
	}
	left, top := s.ScrollLeft*float64(spanX)+d.vx, s.ScrollTop*float64(spanY)+d.vy
	if !s.scrollTo(left, top, spanX, spanY) {
		d.vx, d.vy = 0, 0 // stopped at an end
		return
	}
	s.widget.markChanged()
	d.vx, d.vy = d.vx*dragFriction, d.vy*dragFriction
	if math.Abs(d.vx) < dragStop {
		d.vx = 0
	}
	if math.Abs(d.vy) < dragStop {
		d.vy = 0
	}
}

// ScrollBy scrolls the view dx pixels right and dy down, within the
// content, as a page key or a gamepad's stick does.
func (s *ScrollContainer) ScrollBy(dx, dy float64) {
	s.init.Do()
	spanX, spanY := s.scrollSpan()
	if s.scrollTo(s.ScrollLeft*float64(spanX)+dx, s.ScrollTop*float64(spanY)+dy, spanX, spanY) {
		s.widget.markChanged()
	}
}

// ScrollContainerHolding returns the nearest scroll container w is in, or,
// for a view holding the focus itself (Focus), that view; nil for none:
// the one page keys and a gamepad's right stick scroll for the focused
// widget.
func ScrollContainerHolding(w HasWidget) *ScrollContainer {
	if w == nil {
		return nil
	}
	if f, ok := w.(*scrollFocus); ok {
		return f.s
	}
	for p := w.GetWidget().parent; p != nil; p = p.parent {
		if s, ok := p.self.(*ScrollContainer); ok {
			return s
		}
	}
	return nil
}

// ScrollIntoView scrolls the scroll containers w is in, the nearest first,
// each as little as shows w whole, or its start where it is larger than
// the view, or down to where a scroll pane puts a widget given the focus
// (ScrollPaneOpts.FocusAt): the UI does so for a widget the keys or a
// gamepad focus. A view holding the focus itself scrolls only the views it
// is in.
func ScrollIntoView(w HasWidget) {
	if w == nil {
		return
	}
	s := ScrollContainerHolding(w)
	if f, ok := w.(*scrollFocus); ok {
		s = ScrollContainerHolding(f.s)
	}
	for rect := w.GetWidget().Rect; s != nil; s = ScrollContainerHolding(s) {
		rect = s.show(rect)
	}
}

// show scrolls the view at once as little as shows rect, laid out in the
// content, whole, or its start where it is larger than the view, and
// returns where rect shows within the view once the content is laid out
// again.
func (s *ScrollContainer) show(rect img.Rectangle) img.Rectangle {
	s.init.Do()
	spanX, spanY := s.scrollSpan()
	left, top := s.ScrollLeft, s.ScrollTop
	toLeft, toTop := s.scrollFor(rect, s.focusAt)
	if s.scrollTo(toLeft*float64(spanX), toTop*float64(spanY), spanX, spanY) {
		s.widget.markChanged()
	}
	moved := img.Pt(int(math.Round((s.ScrollLeft-left)*float64(spanX))), int(math.Round((s.ScrollTop-top)*float64(spanY))))
	return rect.Sub(moved).Intersect(s.ViewRect())
}

// scrollSpan returns how far the content scrolls each way, in pixels.
func (s *ScrollContainer) scrollSpan() (int, int) {
	view, content := s.ViewRect(), s.content.GetWidget().Rect
	return max(0, content.Dx()-view.Dx()), max(0, content.Dy()-view.Dy())
}

// scrollTo scrolls left and top pixels into the content, as far as it
// goes, firing ScrollMovedEvent; it reports whether the scroll moved.
func (s *ScrollContainer) scrollTo(left, top float64, spanX, spanY int) bool {
	l, t := s.ScrollLeft, s.ScrollTop
	if spanX > 0 {
		s.ScrollLeft = min(1, max(0, left/float64(spanX)))
	}
	if spanY > 0 {
		s.ScrollTop = min(1, max(0, top/float64(spanY)))
	}
	if s.ScrollLeft == l && s.ScrollTop == t {
		return false
	}
	event.FireNew(s.ScrollMovedEvent, s.GetWidget().Queue(), ScrollContainerScrollMovedEventArgs{ScrollContainer: s, Left: s.ScrollLeft, Top: s.ScrollTop})
	return true
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func (s *ScrollContainer) clampScroll() {
	if s.ScrollTop < 0 {
		s.ScrollTop = 0
	} else if s.ScrollTop > 1 {
		s.ScrollTop = 1
	}

	if s.ScrollLeft < 0 {
		s.ScrollLeft = 0
	} else if s.ScrollLeft > 1 {
		s.ScrollLeft = 1
	}
}

func (s *ScrollContainer) createWidget() {
	s.widget = NewWidget(append([]Opt{Opts.TrackHover(true)}, s.widgetOpts...)...)
	s.widgetOpts = nil
	s.widget.self = s
	if s.content == nil { // required: Validate says so
		return
	}
	s.content.GetWidget().setParent(s.widget) // in the container's UI before it is first validated
	s.content.GetWidget().self = s.content
}
