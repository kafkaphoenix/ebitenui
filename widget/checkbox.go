package widget

import (
	img "image"

	"github.com/ebitenui/ebitenui/event"
	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/input"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

// LabelOrder is which comes first in a labeled checkbox, its box or its
// label (CheckboxOpts.LabelFirst).
type LabelOrder int

const (
	// CheckboxFirst puts the box before the label; the default.
	CheckboxFirst LabelOrder = iota
	// LabelFirst puts the label before the box.
	LabelFirst
)

// CheckboxParams are a checkbox's look: its images and its label's. A field
// left nil takes its theme's (Theme.CheckboxTheme), then for the label the
// theme's labels'.
type CheckboxParams struct {
	Image *CheckboxImage
	Label *LabelParams
}

// Checkbox is checked and unchecked by a click on its box or label, or by
// the Press command while it has the focus; a tri-state checkbox is also
// greyed, between checked and unchecked.
type Checkbox struct {
	definedParams  CheckboxParams
	computedParams CheckboxParams

	init              *MultiOnce
	widget            *Widget
	widgetOpts        []WidgetOpt
	triState          bool
	StateChangedEvent *event.Event

	state    CheckState
	hovering bool

	labelString string
	label       *Label
	spacing     int
	order       LabelOrder
	box         img.Rectangle // where a labeled checkbox draws its box (place)

	// Allows the user to disable space bar and enter automatically triggering a focused checkbox.
	DisableDefaultKeys bool

	tabOrder int
	focused  bool
	focusMap map[FocusDirection]Focuser
}

// CheckboxOpt is an option of NewCheckbox: it configures the checkbox.
type CheckboxOpt func(c *Checkbox)

// CheckboxImage is a checkbox's image in each state; Unchecked and Checked
// are required, and Greyed for a tri-state checkbox. A hovered, focused or
// disabled state with no image of its own shows its state's plain one.
type CheckboxImage struct {
	Unchecked         *image.NineSlice
	UncheckedHovered  *image.NineSlice
	UncheckedDisabled *image.NineSlice
	Checked           *image.NineSlice
	CheckedHovered    *image.NineSlice
	CheckedDisabled   *image.NineSlice
	Greyed            *image.NineSlice
	GreyedHovered     *image.NineSlice
	GreyedDisabled    *image.NineSlice
}

// CheckboxChangedEventArgs are the arguments of a checkbox's
// StateChangedEvent: the checkbox and its new state.
type CheckboxChangedEventArgs struct {
	Active *Checkbox
	State  CheckState
}

// CheckboxChangedHandlerFunc is a function told of a checkbox's state
// changed (CheckboxOpts.StateChangedHandler).
type CheckboxChangedHandlerFunc func(args *CheckboxChangedEventArgs)

// CheckboxOptions is the type of CheckboxOpts, whose methods are the
// options of NewCheckbox.
type CheckboxOptions struct {
}

// CheckboxOpts holds the options of NewCheckbox.
var CheckboxOpts CheckboxOptions

// NewCheckbox makes a checkbox with the given options. Its look comes from
// its options, then its UI's theme; Validate panics if an image it needs is
// missing.
func NewCheckbox(opts ...CheckboxOpt) *Checkbox {
	c := &Checkbox{
		StateChangedEvent: &event.Event{},
		spacing:           8,
		order:             CheckboxFirst,
		init:              &MultiOnce{},

		focusMap: make(map[FocusDirection]Focuser),
	}

	for _, o := range opts {
		o(c)
	}

	c.createWidget()

	return c
}

// Validate takes the checkbox's look from its options, its theme and the
// defaults. It panics without an Unchecked or Checked image, or a Greyed
// one for a tri-state checkbox, or if a checkbox not tri-state is greyed.
func (c *Checkbox) Validate() {
	c.init.Do()
	c.populateComputedParams()

	if c.computedParams.Image.Checked == nil {
		panic("Checkbox: Image.Checked is required.")
	}

	if c.computedParams.Image.Unchecked == nil {
		panic("Checkbox: Image.Unchecked is required.")
	}

	if c.triState && c.computedParams.Image.Greyed == nil {
		panic("Checkbox: Image.Greyed is required if this is a tristate checkbox.")
	}
	if c.state == Greyed && !c.triState {
		panic("Checkbox: non-tri state Checkbox cannot be in greyed state.")
	}
	if c.label != nil {
		c.setChildComputedParams()
		c.place() // the label measured again, in its face
	}
}

func (c *Checkbox) populateComputedParams() {
	defaults := &CheckboxParams{Image: &CheckboxImage{}, Label: &LabelParams{}}
	var themed *CheckboxParams
	if theme := c.GetWidget().GetTheme(); theme != nil {
		defaults.Label = theme.LabelTheme.over(defaults.Label) // a checkbox's label as other labels, unless its theme says
		themed = theme.CheckboxTheme
	}
	d, t := c.definedParams, &CheckboxParams{}
	if themed != nil {
		t = themed
	}
	c.computedParams = CheckboxParams{
		Image: d.Image.over(t.Image.over(defaults.Image)),
		Label: d.Label.over(t.Label.over(defaults.Label)),
	}
}

// WidgetOpts sets the options of the checkbox's widget.
func (o CheckboxOptions) WidgetOpts(opts ...WidgetOpt) CheckboxOpt {
	return func(c *Checkbox) {
		c.widgetOpts = append(c.widgetOpts, opts...)
	}
}

// Text sets the checkbox's label, its face and its color: shown beside the
// box, after it unless LabelFirst.
func (o CheckboxOptions) Text(labelString string, face *text.Face, color *LabelColor) CheckboxOpt {
	return func(l *Checkbox) {
		if l.definedParams.Label == nil {
			l.definedParams.Label = &LabelParams{}
		}
		l.definedParams.Label.Color = color
		l.definedParams.Label.Face = face
		l.labelString = labelString
	}
}

// TextLabel sets the checkbox's label, shown beside the box.
func (o CheckboxOptions) TextLabel(label string) CheckboxOpt {
	return func(l *Checkbox) {
		if l.definedParams.Label == nil {
			l.definedParams.Label = &LabelParams{}
		}
		l.labelString = label
	}
}

// TextFace sets the face of the checkbox's label.
func (o CheckboxOptions) TextFace(face *text.Face) CheckboxOpt {
	return func(l *Checkbox) {
		if l.definedParams.Label == nil {
			l.definedParams.Label = &LabelParams{}
		}
		l.definedParams.Label.Face = face
	}
}

// TextColor sets the color of the checkbox's label.
func (o CheckboxOptions) TextColor(color *LabelColor) CheckboxOpt {
	return func(l *Checkbox) {
		if l.definedParams.Label == nil {
			l.definedParams.Label = &LabelParams{}
		}
		l.definedParams.Label.Color = color
	}
}

// Spacing sets the room between the box and the label, in pixels; 8 by
// default.
func (o CheckboxOptions) Spacing(s int) CheckboxOpt {
	return func(l *Checkbox) {
		l.spacing = s
	}
}

// LabelFirst puts the label before the box.
func (o CheckboxOptions) LabelFirst() CheckboxOpt {
	return func(l *Checkbox) {
		l.order = LabelFirst
	}
}

// Image sets the checkbox's images; Checked and Unchecked are required,
// here or by the theme.
func (o CheckboxOptions) Image(i *CheckboxImage) CheckboxOpt {
	return func(c *Checkbox) {
		c.definedParams.Image = i
	}
}

// TriState makes the checkbox tri-state: a click goes from unchecked to
// checked, to greyed, to unchecked. It needs a Greyed image.
func (o CheckboxOptions) TriState() CheckboxOpt {
	return func(c *Checkbox) {
		c.triState = true
	}
}

// TabOrder sets the checkbox's place in the focus order; below 0 it takes
// no focus.
func (o CheckboxOptions) TabOrder(tabOrder int) CheckboxOpt {
	return func(c *Checkbox) {
		c.tabOrder = tabOrder
	}
}

// StateChangedHandler sets a function told of the checkbox's state changed,
// by a click or by SetState (StateChangedEvent).
func (o CheckboxOptions) StateChangedHandler(f CheckboxChangedHandlerFunc) CheckboxOpt {
	return func(c *Checkbox) {
		c.StateChangedEvent.AddHandler(event.WrapHandler(f))
	}
}

// InitialState sets the checkbox's state as it is made; only a tri-state
// one may be greyed.
func (o CheckboxOptions) InitialState(state CheckState) CheckboxOpt {
	return func(c *Checkbox) {
		c.state = state
	}
}

// DisableDefaultKeys keeps the Press command, Enter or Space by default,
// from clicking the checkbox while it has the focus.
func (o CheckboxOptions) DisableDefaultKeys() CheckboxOpt {
	return func(c *Checkbox) {
		c.DisableDefaultKeys = true
	}
}

// Text returns the widget showing the checkbox's label, or nil for a
// checkbox without one.
func (c *Checkbox) Text() *Text {
	if c.label == nil {
		return nil
	}
	return c.label.text
}

// State returns the checkbox's state.
func (c *Checkbox) State() CheckState {
	return c.state
}

// SetState sets the checkbox's state, telling of a change
// (StateChangedEvent); it panics if a checkbox not tri-state is set greyed.
func (c *Checkbox) SetState(state CheckState) {
	if state == Greyed && !c.triState {
		panic("Checkbox: only a tri-state checkbox can be Greyed.")
	}

	if state != c.state {
		c.state = state

		c.StateChangedEvent.Fire(&CheckboxChangedEventArgs{
			Active: c,
			State:  c.state,
		})
	}
}

// This method is required for this to be part of a radio button group.
func (c *Checkbox) getStateChangedEvent() *event.Event {
	return c.StateChangedEvent
}

// GetWidget returns the checkbox's widget.
func (c *Checkbox) GetWidget() *Widget {
	c.init.Do()
	return c.widget
}

// PreferredSize is the size of the box, and with a label the label's beside
// it, Spacing apart: at least its widget's minimum size.
func (c *Checkbox) PreferredSize() (int, int) {
	c.init.Do()
	if c.computedParams.Image == nil { // not validated yet, as before it joins a UI
		c.populateComputedParams()
	}

	w, h := c.boxSize()
	if c.label != nil {
		labelX, labelY := c.label.PreferredSize()
		w = w + labelX + c.spacing
		h = max(h, labelY)
	}

	return c.widget.atLeastMin(w, h)
}

// boxSize returns the size of a labeled checkbox's box: its Unchecked
// image's.
func (c *Checkbox) boxSize() (int, int) {
	if i := c.computedParams.Image.Unchecked; i != nil {
		return i.MinSize()
	}
	return 0, 0
}

// SetLocation places the checkbox in rect: without a label its box fills
// it; with one, the box keeps its size, centered on the height, the label
// beside it, Spacing apart, before it with LabelFirst.
func (c *Checkbox) SetLocation(rect img.Rectangle) {
	c.init.Do()
	c.widget.Rect = rect
	c.place()
}

// place places a labeled checkbox's box and label in its rectangle.
func (c *Checkbox) place() {
	if c.label == nil {
		return
	}
	if c.computedParams.Image == nil { // not validated yet, as before it joins a UI
		c.populateComputedParams()
	}
	r := c.widget.Rect
	lw, _ := c.label.PreferredSize()
	bw, bh := c.boxSize()
	bx, lx := r.Min.X, r.Min.X+bw+c.spacing
	if c.order == LabelFirst {
		lx, bx = r.Min.X, r.Min.X+lw+c.spacing
	}
	y := r.Min.Y + max(0, r.Dy()-bh)/2
	c.box = img.Rect(bx, y, bx+bw, y+bh)
	c.label.SetLocation(img.Rect(lx, r.Min.Y, lx+lw, r.Max.Y))
}

// SetupInputLayer adds no input layer: the checkbox has none of its own.
func (c *Checkbox) SetupInputLayer(_ *input.Layers) {
	c.init.Do()
}

// RequestRelayout does nothing: the checkbox places its box and label as it
// is placed (SetLocation).
func (c *Checkbox) RequestRelayout() {
	c.init.Do()
}

// Render draws the checkbox's image for its state, and its label.
func (c *Checkbox) Render(screen *ebiten.Image) {
	c.init.Do()

	c.widget.Render(screen)
	box := c.widget.Rect
	if c.label != nil {
		box = c.box
		c.label.Render(screen)
	}
	c.currentImage().Draw(screen, box.Dx(), box.Dy(), func(opts *ebiten.DrawImageOptions) {
		opts.GeoM.Translate(float64(box.Min.X), float64(box.Min.Y))
	})
}

// Update updates the checkbox's widget, and clicks it by the Press command
// while it has the focus.
func (c *Checkbox) Update(updObj *UpdateObject) {
	c.init.Do()

	c.widget.Update(updObj)
	c.handleDefaultInput()
}

func (c *Checkbox) handleDefaultInput() {
	if !c.DisableDefaultKeys && c.focused &&
		c.widget.Input().CommandJustPressed(input.CommandPress) {
		c.Click()
	}
}

/** Focuser Interface - Start **/

// Focus gives the checkbox the focus, or takes it away.
func (c *Checkbox) Focus(focused bool) {
	c.init.Do()
	if focused != c.focused { // a change of the focus only
		c.GetWidget().FireFocusEvent(c, focused, img.Point{-1, -1})
	}
	c.focused = focused
}

// IsFocused reports whether the checkbox has the focus.
func (c *Checkbox) IsFocused() bool {
	return c.focused
}

// TabOrder returns the checkbox's place in the focus order.
func (c *Checkbox) TabOrder() int {
	return c.tabOrder
}

// GetFocus returns the widget the focus moves to from the checkbox in
// direction, as AddFocus set it, or nil.
func (c *Checkbox) GetFocus(direction FocusDirection) Focuser {
	return c.focusMap[direction]
}

// AddFocus sets the widget the focus moves to from the checkbox in
// direction.
func (c *Checkbox) AddFocus(direction FocusDirection, focus Focuser) {
	c.focusMap[direction] = focus
}

/** Focuser Interface - End **/

// Click moves the checkbox on to its next state, as a click does: unchecked
// to checked, then to greyed if tri-state, then to unchecked. A disabled
// checkbox doesn't change.
func (c *Checkbox) Click() {
	c.init.Do()
	if !c.widget.IsDisabled() {
		c.SetState(c.state.Advance(c.triState))
	}
}

func (c *Checkbox) createWidget() {
	c.widget = NewWidget(append([]WidgetOpt{
		WidgetOpts.TrackHover(true),
		WidgetOpts.CursorEnterHandler(func(*CursorEnterEventArgs) { c.hovering = true }), // shown while enabled

		WidgetOpts.CursorExitHandler(func(_ *CursorExitEventArgs) {
			c.hovering = false
		}),

		WidgetOpts.MouseButtonClickedHandler(func(args *MouseButtonClickedEventArgs) {
			if args.Button == ebiten.MouseButtonLeft { // on the box or its label
				c.Click()
			}
		}),
	}, c.widgetOpts...)...)
	c.widgetOpts = nil

	if len(c.labelString) > 0 {
		c.label = NewLabel(
			LabelOpts.TextOpts(TextOpts.Position(TextPositionStart, TextPositionCenter)),
			LabelOpts.LabelText(c.labelString),
		)
		c.label.GetWidget().parent = c.widget // in the checkbox's UI, disabled with it
	}
}

// Advance returns the state after s, as a click moves a checkbox on:
// unchecked to checked, checked to greyed if triState or else to unchecked,
// greyed to unchecked.
func (s CheckState) Advance(triState bool) CheckState {
	if s == Unchecked {
		return Checked
	}

	if s == Checked {
		if triState {
			return Greyed
		}

		return Unchecked
	}

	return Unchecked
}

// currentImage returns the image for the checkbox's state: the disabled one
// when disabled, the hovered one when hovered or focused, and the normal one
// otherwise or when that image is not set.
func (c *Checkbox) currentImage() *image.NineSlice {
	i := c.computedParams.Image
	switch c.state {
	case Checked:
		return c.imageOf(i.Checked, i.CheckedDisabled, i.CheckedHovered)
	case Greyed:
		return c.imageOf(i.Greyed, i.GreyedDisabled, i.GreyedHovered)
	case Unchecked:
	}
	return c.imageOf(i.Unchecked, i.UncheckedDisabled, i.UncheckedHovered)
}

func (c *Checkbox) imageOf(normal, disabled, hovered *image.NineSlice) *image.NineSlice {
	switch {
	case c.widget.IsDisabled():
		if disabled != nil {
			return disabled
		}
	case c.hovering || c.focused:
		if hovered != nil {
			return hovered
		}
	}
	return normal
}

func (c *Checkbox) setChildComputedParams() {
	c.label.definedParams.Color = c.computedParams.Label.Color
	c.label.definedParams.Face = c.computedParams.Label.Face
	c.label.definedParams.Padding = c.computedParams.Label.Padding
	c.label.Validate()
}
