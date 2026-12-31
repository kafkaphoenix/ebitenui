package widget

import (
	"image"

	"github.com/ebitenui/ebitenui/input"

	"github.com/hajimehoshi/ebiten/v2"
)

// ComboButton is a button that opens its content, any widget, under it and
// over the UI's other widgets: a click opens and closes it, and so do the
// Open command and Back while the focus is on it, and SetContentVisible.
type ComboButton struct {
	contentVisible bool

	buttonOpts       []ButtonOpt
	maxContentHeight int
	contentWidth     ComboWidth

	init    *multiOnce
	button  *Button
	content HasWidget

	// The open content's input layer, and the function that sets it up,
	// kept from frame to frame.
	contentLayer      input.Layer
	setupContentLayer input.SetupInputLayerFunc
}

// ComboButtonOpt is an option of NewComboButton: it configures the combo
// button.
type ComboButtonOpt func(c *ComboButton)

// ComboWidth is how wide a combo button's open content is: a width in
// pixels, or one of the widths below.
type ComboWidth int

const (
	// ComboWidthButton is the content's own width, or the button's when the
	// button is wider: the default.
	ComboWidthButton ComboWidth = 0
	// ComboWidthContent is the content's own width, narrower than the
	// button if so.
	ComboWidthContent ComboWidth = -1
)

// ComboButtonOptions is the type of ComboButtonOpts, whose methods are the
// options of NewComboButton.
type ComboButtonOptions struct {
}

// ComboButtonOpts holds the options of NewComboButton.
var ComboButtonOpts ComboButtonOptions

// NewComboButton makes a combo button with the given options; Content and
// ButtonOpts are required.
func NewComboButton(opts ...ComboButtonOpt) *ComboButton {
	c := &ComboButton{
		init: &multiOnce{},
	}

	c.init.Append(c.createWidget)

	for _, o := range opts {
		o(c)
	}

	return c
}

// SetContentVisible opens or closes the content.
func (c *ComboButton) SetContentVisible(v bool) {
	c.contentVisible = v
}

// ContentVisible reports whether the content is open.
func (c *ComboButton) ContentVisible() bool {
	return c.contentVisible
}

// Validate validates the button and the content; it panics without content
// or without the button's options.
func (c *ComboButton) Validate() {
	c.init.Do()
	if c.content == nil {
		panic("ComboButton: Content is required.")
	}
	if len(c.buttonOpts) == 0 {
		panic("ComboButton: ButtonOpts are required.")
	}
	c.button.Validate()
	if v, ok := c.content.(interface{ Validate() }); ok {
		v.Validate() // in the UI's theme, as a container validates its children
	}
}

// ButtonOpts sets the options of the combo button's button; they are
// required.
func (o ComboButtonOptions) ButtonOpts(opts ...ButtonOpt) ComboButtonOpt {
	return func(c *ComboButton) {
		c.buttonOpts = append(c.buttonOpts, opts...)
	}
}

// Content sets the widget the combo button opens; it is required.
func (o ComboButtonOptions) Content(c HasWidget) ComboButtonOpt {
	return func(cb *ComboButton) {
		cb.content = c
	}
}

// MaxContentHeight sets the greatest height of the open content, in pixels;
// 0 for none.
func (o ComboButtonOptions) MaxContentHeight(h int) ComboButtonOpt {
	return func(c *ComboButton) {
		c.maxContentHeight = h
	}
}

// ContentWidth sets how wide the open content is: ComboWidthButton, the
// default, ComboWidthContent, or a width in pixels.
func (o ComboButtonOptions) ContentWidth(w ComboWidth) ComboButtonOpt {
	return func(c *ComboButton) {
		c.contentWidth = w
	}
}

// GetWidget returns the widget of the combo button's button.
func (c *ComboButton) GetWidget() *Widget {
	c.init.Do()
	return c.button.GetWidget()
}

// SetLocation places the combo button's button in rect.
func (c *ComboButton) SetLocation(rect image.Rectangle) {
	c.init.Do()
	c.button.GetWidget().Rect = rect
}

// PreferredSize is the button's preferred size.
func (c *ComboButton) PreferredSize() (int, int) {
	c.init.Do()
	return c.button.PreferredSize()
}

// SetLabel sets the button's label, which it keeps as its theme changes;
// before its first frame too.
func (c *ComboButton) SetLabel(l string) {
	c.init.Do()
	c.button.SetText(l)
}

// Label returns the button's label.
func (c *ComboButton) Label() string {
	c.init.Do()
	return c.button.textLabel
}

// SetupInputLayer adds the button's input layers and, while open, the
// content's, over the widgets it covers.
func (c *ComboButton) SetupInputLayer(layers *input.Layers) {
	c.init.Do()

	c.button.SetupInputLayer(layers)

	if c.content != nil && c.contentVisible {
		if c.setupContentLayer == nil { // made once, kept from frame to frame
			c.contentLayer = input.Layer{
				DebugLabel: "combo button content visible",
				EventTypes: input.LayerEventTypeAll,
				BlockLower: true,
				FullScreen: false,
				RectFunc: func() image.Rectangle {
					return c.content.GetWidget().Rect
				},
			}
			c.setupContentLayer = c.setupContentInputLayer
		}
		layers.Defer(c.setupContentLayer)
	}
}

// setupContentInputLayer raises the open content to its own input layer,
// above the widgets it covers.
func (c *ComboButton) setupContentInputLayer(layers *input.Layers) {
	c.content.GetWidget().ElevateToNewInputLayer(layers, &c.contentLayer)
	if il, ok := c.content.(input.Layerer); ok {
		il.SetupInputLayer(layers)
	}
}

// Render draws the button and, while open, the content, over the UI's other
// widgets.
func (c *ComboButton) Render(screen *ebiten.Image) {
	c.init.Do()

	c.button.Render(screen)

	if c.content != nil && c.contentVisible {
		c.PlaceChildren() // opening it asks the UI for no layout

		r, ok := c.content.(Renderer)
		if !ok {
			return
		}
		if !c.GetWidget().DeferRender(r.Render) {
			r.Render(screen) // in no UI: now
		}
	}
}

// Update updates the button and the open content, and opens and closes the
// content by a click and by the keys and a gamepad.
func (c *ComboButton) Update(updObj *UpdateObject) {
	c.init.Do()

	c.button.Update(updObj)
	c.handleClick()

	if c.content != nil && c.contentVisible {
		if cu, ok := c.content.(Updater); ok {
			cu.Update(updObj)
		}
	}
	c.handleKeys(updObj.Actions)
}

// GetFocusers returns the button and, while the content shows, what the
// content holds that takes the focus, after it.
func (c *ComboButton) GetFocusers() []Focuser {
	c.init.Do()
	fs := []Focuser{c.button}
	if c.content != nil && c.contentVisible {
		fs = appendFocusers(fs, c.content)
	}
	return fs
}

// GetDropTargets returns the drop targets the combo button is and its
// button's content and, while it shows, its content hold.
func (c *ComboButton) GetDropTargets() []HasWidget {
	return c.appendHeldDropTargets(appendDropTarget(nil, c))
}

// appendHeldDropTargets appends to to the drop targets the button's content
// and, while it shows, the content are and hold.
func (c *ComboButton) appendHeldDropTargets(to []HasWidget) []HasWidget {
	c.init.Do()
	to = c.button.appendContentDropTargets(to)
	if c.content != nil && c.contentVisible {
		to = appendDropTargets(to, c.content)
	}
	return to
}

// handleKeys opens the content with the Open command while the button has
// the focus, and closes it with Back, which the content's widgets leave,
// while the focus is on the button or in the content. The focus in content
// that closes, by Back, a choice made in it or the game, goes back to the
// button.
func (c *ComboButton) handleKeys(actions *Actions) {
	if c.content == nil || !c.button.GetWidget().holdsFocus() {
		return
	}
	if !c.button.DisableDefaultKeys {
		switch {
		case !c.contentVisible && c.button.focused && c.button.GetWidget().Input().CommandJustPressed(input.CommandOpen):
			c.contentVisible = true
		case c.contentVisible && actions.Take(ActionBack):
			c.contentVisible = false
		}
	}
	if !c.contentVisible && c.content.GetWidget().holdsFocus() {
		c.button.Focus(true)
	}
}

func (c *ComboButton) handleClick() {
	if c.button.GetWidget().Input().MouseButtonJustPressed(ebiten.MouseButtonLeft) {
		x, y := c.button.GetWidget().Input().CursorPosition()
		if !c.button.GetWidget().In(x, y) && !c.content.GetWidget().In(x, y) {
			c.contentVisible = false
		}
	}
}

func (c *ComboButton) relayoutContent() {
	l, ok := c.content.(Locateable)
	if !ok {
		return
	}
	cr := c.contentRect()
	if cr == c.content.GetWidget().Rect {
		return
	}
	l.SetLocation(cr)
	if c.contentWidth == ComboWidthContent {
		// Laid out, a content that measures only what it shows, as a list
		// does its labels, learns its width.
		PlaceChildren(c.content)
		if cr = c.contentRect(); cr != c.content.GetWidget().Rect {
			l.SetLocation(cr)
		}
	}

	r, ok := c.content.(Relayoutable)
	if !ok {
		return
	}

	r.RequestRelayout()
}

// contentRect is where the open content goes: under the button, as big as
// it prefers, no taller than MaxContentHeight, and as wide as ContentWidth
// has it.
func (c *ComboButton) contentRect() image.Rectangle {
	rect := c.button.GetWidget().Rect
	w, h := 50, 50
	if p, sized := c.content.(PreferredSizer); sized {
		w, h = p.PreferredSize()
	}
	if c.maxContentHeight > 0 && h > c.maxContentHeight {
		h = c.maxContentHeight
	}
	switch {
	case c.contentWidth > 0:
		w = int(c.contentWidth)
	case c.contentWidth == ComboWidthButton:
		w = max(w, rect.Dx())
	}
	return image.Rect(0, 0, w, h).Add(image.Pt(rect.Min.X, rect.Max.Y+2))
}

func (c *ComboButton) createWidget() {
	c.button = NewButton(append(c.buttonOpts, ButtonOpts.ClickedHandler(func(_ *ButtonClickedEventArgs) {
		c.contentVisible = !c.contentVisible
	}))...)
	// The content is in the button's UI, under it: it takes the UI's theme
	// and input.
	if c.content != nil {
		c.content.GetWidget().setParent(c.button.GetWidget())
		c.content.GetWidget().passEventsTo(c.button.GetWidget()) // its menus, tooltips, drags and focus reach the UI
	}
}
