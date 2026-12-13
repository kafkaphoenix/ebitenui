package widget

import (
	"fmt"
	img "image"
	"slices"

	"github.com/ebitenui/ebitenui/event"
	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/input"

	"github.com/hajimehoshi/ebiten/v2"
)

// Container holds widgets, its children, which its layout places within it,
// over its background if it has one; it can draw them at an opacity or
// through a shader. Its children are disabled with it.
type Container struct {
	definedParams  PanelParams
	computedParams PanelParams

	widgetOpts       []Opt
	themedBackground func(*Theme) *image.NineSlice // the theme's background it takes without its own: a panel's, a tab's
	layout           Layouter
	layoutDirty      bool
	validated        bool

	relayoutParent        bool
	closeEphemeralWindows bool

	init     *MultiOnce
	widget   *Widget
	children []PreferredSizeLocateableWidget

	// Drawing at an opacity or through a shader (see container_effect.go).
	// opacity counts once hasOpacity is set, so a Container's zero value,
	// as types that embed one build it, is opaque.
	opacity        float32
	hasOpacity     bool
	shader         *ContainerShader
	effectBuffer   *ebiten.Image
	effectImageOp  ebiten.DrawImageOptions
	effectShaderOp ebiten.DrawRectShaderOptions
	// drawOffset moves where the off-screen image draws, as a toast
	// following a swipe: drawn through it only (hasEffect).
	drawOffset img.Point
}

// ContainerOpt is an option of NewContainer: it configures the container.
type ContainerOpt func(c *Container)

// RemoveChildFunc takes out of a container the children AddChild added, as
// it returns it.
type RemoveChildFunc func()

// ContainerOptions is the type of ContainerOpts, whose methods are the
// options of NewContainer.
type ContainerOptions struct {
}

// ContainerOpts holds the options of NewContainer.
var ContainerOpts ContainerOptions

// PreferredSizeLocateableWidget is a widget a container holds: it tells its
// preferred size, is placed, and is validated.
type PreferredSizeLocateableWidget interface {
	HasWidget
	PreferredSizer
	Locateable
	Validate()
}

// NewContainer makes a container with the given options.
func NewContainer(opts ...ContainerOpt) *Container {
	c := &Container{
		init: &MultiOnce{},
	}

	c.init.Append(c.createWidget)

	for _, o := range opts {
		o(c)
	}

	return c
}

// WidgetOpts sets the options of the container's widget.
func (o ContainerOptions) WidgetOpts(opts ...Opt) ContainerOpt {
	return func(c *Container) {
		c.widgetOpts = append(c.widgetOpts, opts...)
	}
}

// BackgroundImage sets the image drawn behind the container's children. The
// pointer on a container drawing a background counts as on the UI
// (Widget.TrackHover).
func (o ContainerOptions) BackgroundImage(i *image.NineSlice) ContainerOpt {
	return func(c *Container) {
		c.definedParams.BackgroundImage = i
	}
}

// Layout sets the layout placing the container's children; without one,
// each is placed where it is put.
func (o ContainerOptions) Layout(layout Layouter) ContainerOpt {
	return func(c *Container) {
		c.layout = layout
	}
}

func (c *Container) addChildInit(child PreferredSizeLocateableWidget) {
	child.GetWidget().setParent(c.widget)
	child.GetWidget().self = child

	if c.validated {
		child.Validate()
	}

	child.GetWidget().passEventsTo(c.widget)
}

// AddChild adds children to the container, after those it holds, validating
// them if it is validated, and asks for a layout; it panics on a nil child.
// It returns a function taking them out again.
func (c *Container) AddChild(children ...PreferredSizeLocateableWidget) RemoveChildFunc {
	c.init.Do()

	for _, child := range children {
		if child == nil {
			panic("Container: cannot add a nil child.")
		}

		c.addChildInit(child)
		c.children = append(c.children, child)
	}
	c.childrenChanged(false)
	return func() {
		for _, child := range children {
			c.RemoveChild(child)
		}
	}
}

// ReplaceChild puts add in the place of remove among the container's
// children, taking remove out as RemoveChild does; a remove the container
// doesn't hold changes nothing.
func (c *Container) ReplaceChild(remove PreferredSizeLocateableWidget, add PreferredSizeLocateableWidget) {
	for i, ch := range c.children {
		if ch == remove {
			c.addChildInit(add)
			c.children[i] = add
			closeWidget(remove)
			c.childrenChanged(true)
			return
		}
	}
}

// closeWidget detaches child, taken out of the widget holding it: its
// events no longer pass on, and it gives back what it draws through (see
// releaseBuffers).
func closeWidget(child HasWidget) {
	w := child.GetWidget()
	w.leaveParent()
	w.unforward()
	releaseBuffers(child)
}

// passEventsTo passes w's context menu, focus, tooltip and drag events on
// as to's, until it leaves to (unforward): a widget holding others passes
// theirs on so, a container its children's, up to their UI, which shows
// their menus, tooltips and drags and follows their focus.
func (w *Widget) passEventsTo(to *Widget) { w.forward(to, true) }

// passEventsButFocusTo passes w's context menu, tooltip and drag events on
// as to's, as passEventsTo does, but not its focus events: the parts of a
// widget that tells its own focus, as a list combo button does.
func (w *Widget) passEventsButFocusTo(to *Widget) { w.forward(to, false) }

// forward passes w's events on as to's: its focus events too, with focus.
func (w *Widget) forward(to *Widget, focus bool) {
	w.unforward()
	// One handler for the four, told apart by their arguments: a widget
	// held costs one closure, not one each.
	pass := event.HandlerFunc(func(args any) {
		switch a := args.(type) {
		case *ContextMenuEventArgs:
			to.FireContextMenuEvent(a.Widget, a.Location)
		case *FocusEventArgs:
			to.FireFocusEvent(a.Widget, a.Focused, a.Location)
		case *ToolTipEventArgs:
			to.FireToolTipEvent(a.Window, a.Show)
		case *DragAndDropEventArgs:
			to.DragAndDropEvent.Fire(to.Queue(), a) // the same: its Source the widget dragged from
		}
	})
	w.forwards = [4]event.RemoveHandlerFunc{
		w.ContextMenuEvent.AddHandler(pass),
		nil,
		w.ToolTipEvent.AddHandler(pass),
		w.DragAndDropEvent.AddHandler(pass),
	}
	if focus {
		w.forwards[1] = w.FocusEvent.AddHandler(pass)
	}
}

// unforward removes the handlers passing the widget's events on to the
// widget holding it.
func (w *Widget) unforward() {
	for _, remove := range w.forwards {
		if remove != nil {
			remove()
		}
	}
	w.forwards = [4]event.RemoveHandlerFunc{}
}

// RemoveChild takes child out of the container, closing the ephemeral
// windows open, as its tooltips; a child it doesn't hold changes nothing.
func (c *Container) RemoveChild(child PreferredSizeLocateableWidget) {
	index := -1
	for i, ch := range c.children {
		if ch == child {
			index = i
			break
		}
	}

	if index < 0 {
		return
	}

	c.children = append(c.children[:index], c.children[index+1:]...)

	closeWidget(child)
	c.childrenChanged(true)
}

// RemoveChildren takes every child out of the container, closing the
// ephemeral windows open.
func (c *Container) RemoveChildren() {
	for i := range c.children {
		closeWidget(c.children[i])
	}
	c.children = nil
	c.childrenChanged(true)
}

// childrenChanged lays the container out again, its parents too, as its
// children change; with one taken out, the UI also closes the ephemeral
// windows open, a tooltip or a drag that may be the child's.
func (c *Container) childrenChanged(takenOut bool) {
	c.RequestRelayout()
	c.relayoutParent = true
	if takenOut {
		c.closeEphemeralWindows = true
	}
}

// Children returns the container's children, in order; the slice is the
// container's own.
func (c *Container) Children() []PreferredSizeLocateableWidget {
	return c.children
}

// RequestRelayout marks the container and its children to be laid out again
// before they are next drawn.
func (c *Container) RequestRelayout() {
	c.init.Do()

	c.layoutDirty = true

	for _, ch := range c.children {
		if r, ok := ch.(Relayoutable); ok {
			r.RequestRelayout()
		}
	}
}

// GetWidget returns the container's widget.
func (c *Container) GetWidget() *Widget {
	c.init.Do()
	return c.widget
}

// PreferredSize is its layout's preferred size for its children, at least
// its background's least size and its widget's minimum size.
func (c *Container) PreferredSize() (int, int) {
	c.init.Do()
	w, h := 0, 0

	// Start with the background image min size if one is set
	if c.computedParams.BackgroundImage != nil {
		w, h = c.computedParams.BackgroundImage.MinSize()
	}

	// If the preferred layout for the children is greater than the background image
	// min size then use that
	if c.layout != nil {
		pW, pH := c.layout.PreferredSize(c.children)
		if pW > w {
			w = pW
		}
		if pH > h {
			h = pH
		}
	}

	return c.widget.atLeastMin(w, h)
}

// SetLocation places the container in rect, laying it out again as its
// place changes.
func (c *Container) SetLocation(rect img.Rectangle) {
	c.init.Do()
	if c.widget.Rect != rect {
		c.widget.Rect = rect
		c.RequestRelayout()
	}
}

// IsValidated reports whether the container was validated, as a UI does
// with its widgets.
func (c *Container) IsValidated() bool {
	return c.validated
}

// Validate takes the container's background, its own or its theme's, and
// validates its children.
func (c *Container) Validate() {
	c.init.Do()
	c.takeBackground()

	for idx := range c.children {
		c.children[idx].Validate()
	}
	c.validated = true
}

// SetBackgroundImage sets the image drawn behind the container's children;
// nil takes a panel's or a tab's theme's, as Validate does.
func (c *Container) SetBackgroundImage(image *image.NineSlice) {
	c.init.Do()
	c.definedParams.BackgroundImage = image
	c.takeBackground()
	c.widget.markChanged()
}

// takeBackground sets the background drawn: the container's own, else its
// theme's for its kind (themedBackground).
func (c *Container) takeBackground() {
	b := c.definedParams.BackgroundImage
	if theme := c.widget.GetTheme(); b == nil && theme != nil && c.themedBackground != nil {
		b = c.themedBackground(theme)
	}
	c.computedParams.BackgroundImage = b
	c.widget.drawsBox = b != nil
}

// panelBackground is a theme's panel background.
func panelBackground(t *Theme) *image.NineSlice {
	if t.PanelTheme == nil {
		return nil
	}
	return t.PanelTheme.BackgroundImage
}

// tabBackground is a theme's tab background.
func tabBackground(t *Theme) *image.NineSlice {
	if t.TabTheme == nil {
		return nil
	}
	return t.TabTheme.BackgroundImage
}

// Render draws the container's background and its children shown, laid out
// first if asked; a hidden container draws nothing.
func (c *Container) Render(screen *ebiten.Image) {
	c.init.Do()

	if !c.widget.IsVisible() {
		return
	}

	if c.hasEffect() {
		c.renderWithEffect(screen)
		return
	}
	c.renderContent(screen)
}

// renderContent renders the container and its children onto screen.
func (c *Container) renderContent(screen *ebiten.Image) {
	c.widget.Render(screen)

	c.doLayout()

	c.draw(screen)

	for _, ch := range c.children {
		if cr, ok := ch.(Renderer); ok {
			if !ch.GetWidget().IsVisible() {
				continue
			}
			cr.Render(screen)
			if d := ch.GetWidget().DragAndDrop; d != nil {
				d.drawFocus(screen, ch)
			}
		}
	}
}

// Update updates the container's widget and its children, and passes on to
// the UI what they ask of it (a relayout, ephemeral windows closed).
func (c *Container) Update(updObj *UpdateObject) {
	c.init.Do()

	c.widget.Update(updObj)

	for _, ch := range c.children {
		if cu, ok := ch.(Updater); ok {
			cu.Update(updObj)
		}
	}

	if c.relayoutParent {
		updObj.RelayoutRequested = true
		c.relayoutParent = false
	}
	if c.closeEphemeralWindows {
		updObj.CloseEphemeralWindows = true
		c.closeEphemeralWindows = false
	}
}

func (c *Container) doLayout() {
	if c.layout != nil && c.layoutDirty {
		c.layout.Layout(c.children, c.widget.Rect)
		c.layoutDirty = false
	}
}

// SetupInputLayer adds the input layers of the container's children, with a
// layer of its own for a focusable child that raises it
// (Widget.ElevateLayer).
func (c *Container) SetupInputLayer(layers *input.Layers) {
	c.init.Do()

	for idx, ch := range c.children {
		if v, ok := ch.(Focuser); ok {
			if w := v.GetWidget(); w.ElevateLayer {
				if w.raisedLayer.RectFunc == nil { // made once, kept from frame to frame
					w.raisedLayer = input.Layer{
						DebugLabel: fmt.Sprintf("Container %p - Widget %d", c, idx),
						EventTypes: input.LayerEventTypeAll,
						BlockLower: true,
						FullScreen: false,
						RectFunc: func() img.Rectangle {
							return w.Rect
						},
					}
				}
				w.ElevateToNewInputLayer(layers, &w.raisedLayer)
			}
		}
		if il, ok := ch.(input.Layerer); ok {
			il.SetupInputLayer(layers)
		}
	}
}

func (c *Container) draw(screen *ebiten.Image) {
	if c.computedParams.BackgroundImage != nil {
		c.computedParams.BackgroundImage.Draw(screen, c.widget.Rect.Dx(), c.widget.Rect.Dy(), c.widget.drawImageOptions)
	}
}

func (c *Container) createWidget() {
	c.widget = NewWidget(c.widgetOpts...)
	c.widgetOpts = nil
	c.widget.self = c
}

// GetFocusers returns the widgets in c that can take the focus, those in
// its containers included: any child with focusable widgets of its own, as
// a Panel or a caller's type embedding a Container, in order.
func (c *Container) GetFocusers() []Focuser {
	var result []Focuser
	for _, child := range c.children {
		result = appendFocusers(result, child)
	}
	return result
}

// appendFocusers appends what w is or holds that takes the focus now: in
// the tab order, enabled and shown. A widget that gives GetFocusers is
// asked, though it is a Focuser too, as a list whose entries take the
// focus in its place. A drag source giving none is a focus stop of its own
// (DragAndDrop).
func appendFocusers(to []Focuser, w any) []Focuser {
	var fs []Focuser
	switch v := w.(type) {
	case interface{ GetFocusers() []Focuser }:
		fs = v.GetFocusers()
	case Focuser:
		fs = []Focuser{v}
	}
	if h, ok := w.(HasWidget); ok && len(fs) == 0 && h.GetWidget().DragAndDrop != nil {
		fs = []Focuser{h.GetWidget().DragAndDrop.focusStop(h.GetWidget())}
	}
	for _, f := range fs {
		if fw := f.GetWidget(); f.TabOrder() >= 0 && !fw.IsDisabled() && fw.IsVisible() {
			to = append(to, f)
		}
	}
	return to
}

// GetDropTargets returns the drop targets the container and its children
// are and hold.
func (c *Container) GetDropTargets() []HasWidget {
	return c.appendChildDropTargets(appendDropTarget(nil, c))
}

// appendChildDropTargets appends to to the drop targets the container's
// children are and hold. A widget built on a container gives its own drop
// targets so, after itself: the drops on it name it, not its container.
func (c *Container) appendChildDropTargets(to []HasWidget) []HasWidget {
	for _, child := range c.children {
		to = appendDropTargets(to, child)
	}
	return to
}

// appendDropTargets appends to to the drop targets w is and holds: a
// widget holding others first, those it holds after, as they draw over it.
func appendDropTargets(to []HasWidget, w HasWidget) []HasWidget {
	if d, ok := w.(Dropper); ok {
		return append(to, d.GetDropTargets()...)
	}
	return appendDropTarget(to, w)
}

// appendDropTarget appends w to to if it takes drops (Opts.Dropped).
func appendDropTarget(to []HasWidget, w HasWidget) []HasWidget {
	if w.GetWidget().drop != nil {
		to = append(to, w)
	}
	return to
}

// WidgetAt returns the widget shown at x, y: the topmost of its children
// shown there, as deep as they hold widgets, or the container itself; nil
// off it.
func (c *Container) WidgetAt(x int, y int) HasWidget {
	c.init.Do()
	if !c.widget.In(x, y) {
		return nil
	}
	for _, ch := range slices.Backward(c.children) { // the last drawn on top
		switch wl, ok := ch.(Locater); {
		case !ch.GetWidget().IsVisible():
		case ok:
			if w := wl.WidgetAt(x, y); w != nil {
				return w
			}
		case ch.GetWidget().In(x, y):
			return ch
		}
	}
	return c
}
