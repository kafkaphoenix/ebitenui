package widget

import (
	img "image"
	"image/color"

	"github.com/ebitenui/ebitenui/event"
	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/input"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

// ButtonParams are a button's look: its images, graphic, text color, face
// and placing, padding, least size and attention color. A field left nil
// takes its theme's (Theme.ButtonTheme), then the default.
type ButtonParams struct {
	Image        *ButtonImage
	GraphicImage *GraphicImage
	TextColor    *ButtonTextColor

	TextPosition   *TextPositioning
	TextPadding    *Insets
	TextFace       *text.Face
	GraphicPadding *Insets
	// MinSize is the least size the button prefers; its widget's MinWidth
	// and MinHeight, if larger, count over it.
	MinSize *img.Point
	// AttentionColor is the color the button calls attention in
	// (ButtonAttention): gold without one.
	AttentionColor color.Color
}

// Button is pressed and clicked by the pointer, or by a key or gamepad
// while it has the focus. It shows an image for its state, with a text, a
// graphic or both, or any content. In ToggleMode a click checks and
// unchecks it.
type Button struct {
	definedParams           ButtonParams
	computedParams          ButtonParams
	IgnoreTransparentPixels bool
	KeepPressedOnExit       bool
	ToggleMode              bool
	// Allows the user to disable space bar and enter automatically triggering a focused button.
	DisableDefaultKeys bool

	PressedEvent       *event.Event
	ReleasedEvent      *event.Event
	ClickedEvent       *event.Event
	CursorEnteredEvent *event.Event
	CursorMovedEvent   *event.Event
	CursorExitedEvent  *event.Event
	StateChangedEvent  *event.Event

	widgetOpts   []Opt
	graphicFirst bool // the graphic before the text, not after it
	validated    bool

	init              *multiOnce
	widget            *Widget
	container         *Container
	graphic           *Graphic
	text              *Text
	textLabel         string
	content           PreferredSizeLocateableWidget
	textProcessBBCode bool
	textOverflow      TextOverflow
	hover             hoverState
	pressing          bool
	state             CheckState
	attention         ButtonAttention
	attentionState    buttonAttention

	tabOrder      int
	focused       bool
	justSubmitted bool
	keysAway      bool // the keys on what the button opened, a list combo's open list: Press presses nothing
	codePress     bool // pressed by Press, not the pointer: shown pressed wherever the pointer is

	maskOf   *image.NineSlice // the image the widget's mask was read from
	maskSize img.Point        // and the size it was drawn at

	focusMap map[FocusDirection]Focuser
}

// ButtonOpt is an option of NewButton: it configures the button.
type ButtonOpt func(b *Button)

// ButtonImage is a button's image in each state; Idle and Pressed are
// required. A state with none of its own shows another: hovered or focused,
// the idle one; pressed and hovered, the pressed one; disabled, the idle
// one, faded.
type ButtonImage struct {
	Idle            *image.NineSlice
	Hover           *image.NineSlice
	Pressed         *image.NineSlice
	PressedHover    *image.NineSlice
	Disabled        *image.NineSlice
	PressedDisabled *image.NineSlice
}

// ButtonTextColor is a button's text's color in each of its states: Idle,
// and in place of it the others given. Disabled colors all the text, its
// BBCode's colors too.
type ButtonTextColor struct {
	Idle     color.Color
	Disabled color.Color
	Hover    color.Color
	Pressed  color.Color
}

// ButtonPressedEventArgs are the arguments of a button's PressedEvent: the
// button and where it was pressed, off its top left corner.
type ButtonPressedEventArgs struct {
	Button  *Button
	OffsetX int
	OffsetY int
}

// ButtonReleasedEventArgs are the arguments of a button's ReleasedEvent:
// the button, whether it was let go over it, and where, off its top left
// corner.
type ButtonReleasedEventArgs struct {
	Button  *Button
	Inside  bool
	OffsetX int
	OffsetY int
}

// ButtonClickedEventArgs are the arguments of a button's ClickedEvent: the
// button and where it was clicked, off its top left corner, or -1, -1 by
// Click.
type ButtonClickedEventArgs struct {
	Button  *Button
	OffsetX int
	OffsetY int
}

// ButtonHoverEventArgs are the arguments of a button's CursorEnteredEvent,
// CursorMovedEvent and CursorExitedEvent: the button, whether the pointer
// entered, where it is off the button's top left corner and, as it moves,
// how far since the last.
type ButtonHoverEventArgs struct {
	Button  *Button
	Entered bool
	OffsetX int
	OffsetY int
	DiffX   int
	DiffY   int
}

// ButtonChangedEventArgs are the arguments of a button's StateChangedEvent:
// the button, its new state, and where it was clicked to change it, off its
// top left corner, or -1, -1 by SetState.
type ButtonChangedEventArgs struct {
	Button  *Button
	State   CheckState
	OffsetX int
	OffsetY int
}

// ButtonPressedHandlerFunc is a function told of a button pressed
// (ButtonOpts.PressedHandler).
type ButtonPressedHandlerFunc func(args *ButtonPressedEventArgs)

// ButtonReleasedHandlerFunc is a function told of a button let go
// (ButtonOpts.ReleasedHandler).
type ButtonReleasedHandlerFunc func(args *ButtonReleasedEventArgs)

// ButtonClickedHandlerFunc is a function told of a button clicked
// (ButtonOpts.ClickedHandler).
type ButtonClickedHandlerFunc func(args *ButtonClickedEventArgs)

// ButtonCursorHoverHandlerFunc is a function told of the pointer entering,
// moving over or leaving a button (ButtonOpts.CursorEnteredHandler,
// ButtonOpts.CursorMovedHandler, ButtonOpts.CursorExitedHandler).
type ButtonCursorHoverHandlerFunc func(args *ButtonHoverEventArgs)

// ButtonChangedHandlerFunc is a function told of a button's state changed
// (ButtonOpts.StateChangedHandler).
type ButtonChangedHandlerFunc func(args *ButtonChangedEventArgs)

// ButtonOptions is the type of ButtonOpts, whose methods are the options of
// NewButton.
type ButtonOptions struct {
}

// ButtonOpts holds the options of NewButton.
var ButtonOpts ButtonOptions

// NewButton makes a button with the given options. Its look comes from its
// options, then its UI's theme; Validate panics if one it needs is missing.
func NewButton(opts ...ButtonOpt) *Button {
	b := &Button{
		PressedEvent:       &event.Event{},
		ReleasedEvent:      &event.Event{},
		ClickedEvent:       &event.Event{},
		CursorEnteredEvent: &event.Event{},
		CursorMovedEvent:   &event.Event{},
		CursorExitedEvent:  &event.Event{},
		StateChangedEvent:  &event.Event{},

		init: &multiOnce{},

		focusMap: make(map[FocusDirection]Focuser),
	}

	b.init.Append(b.createWidget)

	for _, o := range opts {
		o(b)
	}

	return b
}

// Validate takes the button's look from its options, its theme and the
// defaults, and builds its contents. It panics if the look lacks Image, its
// Idle or Pressed, or, with a text label, a face or an idle text color.
func (b *Button) Validate() {
	b.init.Do()
	b.populateComputedParams()
	if m := b.missing(); m != "" {
		panic("Button: " + m)
	}

	b.initWidget()
	b.validated = true
}

// missing returns what the button lacks to be drawn, from its options and
// its theme, or "" for nothing.
func (b *Button) missing() string {
	p := b.computedParams
	switch {
	case p.Image == nil:
		return "Image is required."
	case p.Image.Idle == nil:
		return "Image.Idle is required."
	case p.Image.Pressed == nil:
		return "Image.Pressed is required."
	case p.GraphicImage != nil && p.GraphicImage.Idle == nil:
		return "GraphicImage.Idle is required if GraphicImage is set."
	case len(b.textLabel) == 0:
		return ""
	case p.TextFace == nil:
		return "TextFace is required if TextLabel is set."
	case p.TextColor == nil:
		return "TextColor is required if TextLabel is set."
	case p.TextColor.Idle == nil:
		return "TextColor.Idle is required if TextLabel is set."
	}
	return ""
}

func (b *Button) populateComputedParams() {
	defaults := &ButtonParams{
		TextPosition:   &TextPositioning{HTextPosition: TextPositionCenter, VTextPosition: TextPositionCenter},
		GraphicPadding: &Insets{},
		TextPadding:    &Insets{},
		AttentionColor: color.NRGBA{255, 210, 80, 255}, // gold
	}
	var themed *ButtonParams
	if theme := b.widget.GetTheme(); theme != nil {
		defaults.TextFace = theme.DefaultFace
		if c := theme.DefaultTextColor; c != nil {
			defaults.TextColor = &ButtonTextColor{Idle: c, Disabled: c, Hover: c, Pressed: c}
		}
		themed = theme.ButtonTheme
	}
	b.computedParams = *b.definedParams.over(themed.over(defaults))
}

// WidgetOpts sets the options of the button's widget.
func (o ButtonOptions) WidgetOpts(opts ...Opt) ButtonOpt {
	return func(b *Button) {
		b.widgetOpts = append(b.widgetOpts, opts...)
	}
}

// Image sets the button's images; Idle and Pressed are required, here or by
// the theme.
func (o ButtonOptions) Image(i *ButtonImage) ButtonOpt {
	return func(b *Button) {
		b.definedParams.Image = i
	}
}

// IgnoreTransparentPixels has the pointer miss the button on a pixel its
// Image.Idle leaves transparent (alpha 0): no presses, clicks or hover
// there. It suits a button of no rectangular shape. The pixels are read
// as the button draws, and again as its image or size changes.
func (o ButtonOptions) IgnoreTransparentPixels(ignoreTransparentPixels bool) ButtonOpt {
	return func(b *Button) {
		b.IgnoreTransparentPixels = ignoreTransparentPixels
	}
}

// Text combines three options: TextLabel, TextFace and TextColor.
// It can be used for the inline configurations of Text object while
// separate functions are useful for a multi-step configuration.
func (o ButtonOptions) Text(label string, face *text.Face, color *ButtonTextColor) ButtonOpt {
	return func(b *Button) {
		b.textLabel = label
		b.definedParams.TextFace = face
		b.definedParams.TextColor = color
	}
}

// Content puts w in the button in place of a text and a graphic: the button
// draws its images behind w and is pressed over it. TextPadding pads it, and
// w is stretched to the button unless it has layout data of its own.
func (o ButtonOptions) Content(w PreferredSizeLocateableWidget) ButtonOpt {
	return func(b *Button) {
		b.content = w
	}
}

// TextLabel sets the button's text.
func (o ButtonOptions) TextLabel(label string) ButtonOpt {
	return func(b *Button) {
		b.textLabel = label
	}
}

// TextFace sets the face of the button's text.
func (o ButtonOptions) TextFace(face *text.Face) ButtonOpt {
	return func(b *Button) {
		b.definedParams.TextFace = face
	}
}

// TextColor sets the color of the button's text in each of its states.
func (o ButtonOptions) TextColor(color *ButtonTextColor) ButtonOpt {
	return func(b *Button) {
		b.definedParams.TextColor = color
	}
}

// TextOverflow sets what the button's text does with a line longer than
// the button's room for it (TextOpts.Overflow).
func (o ButtonOptions) TextOverflow(overflow TextOverflow) ButtonOpt {
	return func(b *Button) { b.textOverflow = overflow }
}

// TextProcessBBCode sets whether the button's text takes BBCode's colors
// and links (TextOpts.ProcessBBCode). Disabled, the button shows its text
// all in its disabled color, its BBCode's colors too.
func (o ButtonOptions) TextProcessBBCode(enabled bool) ButtonOpt {
	return func(b *Button) {
		b.textProcessBBCode = enabled
	}
}

// TextAndImage sets the button's text and a graphic beside it, after the
// text unless GraphicBeforeText puts it before.
func (o ButtonOptions) TextAndImage(label string, face *text.Face, image *GraphicImage, color *ButtonTextColor) ButtonOpt {
	return func(b *Button) {
		b.textLabel = label
		b.definedParams.TextFace = face
		b.definedParams.TextColor = color
		b.definedParams.GraphicImage = image
	}
}

// TextPosition sets the horizontal and vertical position of the text within the button.
// Default is TextPositionCenter for both.
func (o ButtonOptions) TextPosition(h TextPosition, v TextPosition) ButtonOpt {
	return func(b *Button) {
		b.definedParams.TextPosition = &TextPositioning{
			VTextPosition: v,
			HTextPosition: h,
		}
	}
}

// TextPadding sets the room between the button's edges and its text, or its
// content.
func (o ButtonOptions) TextPadding(p *Insets) ButtonOpt {
	return func(b *Button) {
		b.definedParams.TextPadding = p
	}
}

// Graphic sets the button's graphic: an image in each of its states, alone
// or beside its text.
func (o ButtonOptions) Graphic(image *GraphicImage) ButtonOpt {
	return func(b *Button) {
		b.definedParams.GraphicImage = image
	}
}

// GraphicBeforeText puts the button's graphic before its text, as an icon
// leading its label; by default it comes after the text.
func (o ButtonOptions) GraphicBeforeText() ButtonOpt {
	return func(b *Button) {
		b.graphicFirst = true
	}
}

// GraphicPadding sets the room around the button's graphic.
func (o ButtonOptions) GraphicPadding(i Insets) ButtonOpt {
	return func(b *Button) {
		b.definedParams.GraphicPadding = &i
	}
}

// KeepPressedOnExit keeps the button shown pressed when the pointer
// pressing it leaves it.
func (o ButtonOptions) KeepPressedOnExit() ButtonOpt {
	return func(b *Button) {
		b.KeepPressedOnExit = true
	}
}

// ToggleMode makes a click check the button and the next uncheck it; it
// shows pressed while checked, and StateChangedEvent tells of each change.
func (o ButtonOptions) ToggleMode() ButtonOpt {
	return func(b *Button) {
		b.ToggleMode = true
	}
}

// DisableDefaultKeys keeps the Press command, Enter or Space by default,
// from pressing the button while it has the focus.
func (o ButtonOptions) DisableDefaultKeys() ButtonOpt {
	return func(b *Button) {
		b.DisableDefaultKeys = true
	}
}

// PressedHandler sets a function told of the button pressed (PressedEvent).
func (o ButtonOptions) PressedHandler(f ButtonPressedHandlerFunc) ButtonOpt {
	return func(b *Button) {
		b.PressedEvent.AddHandler(event.WrapHandler(f))
	}
}

// ReleasedHandler sets a function told of the button let go after a press
// (ReleasedEvent).
func (o ButtonOptions) ReleasedHandler(f ButtonReleasedHandlerFunc) ButtonOpt {
	return func(b *Button) {
		b.ReleasedEvent.AddHandler(event.WrapHandler(f))
	}
}

// ClickedHandler sets a function told of the button clicked: pressed and
// let go over it (ClickedEvent).
func (o ButtonOptions) ClickedHandler(f ButtonClickedHandlerFunc) ButtonOpt {
	return func(b *Button) {
		b.ClickedEvent.AddHandler(event.WrapHandler(f))
	}
}

// CursorEnteredHandler sets a function told of the pointer entering the
// button, or of the button enabled under it (CursorEnteredEvent).
func (o ButtonOptions) CursorEnteredHandler(f ButtonCursorHoverHandlerFunc) ButtonOpt {
	return func(b *Button) {
		b.CursorEnteredEvent.AddHandler(event.WrapHandler(f))
	}
}

// CursorMovedHandler sets a function told of the pointer moving over the
// button (CursorMovedEvent).
func (o ButtonOptions) CursorMovedHandler(f ButtonCursorHoverHandlerFunc) ButtonOpt {
	return func(b *Button) {
		b.CursorMovedEvent.AddHandler(event.WrapHandler(f))
	}
}

// CursorExitedHandler sets a function told of the pointer leaving the
// button, or of the button disabled under it (CursorExitedEvent).
func (o ButtonOptions) CursorExitedHandler(f ButtonCursorHoverHandlerFunc) ButtonOpt {
	return func(b *Button) {
		b.CursorExitedEvent.AddHandler(event.WrapHandler(f))
	}
}

// StateChangedHandler sets a function told of the button's state changed,
// by a click in ToggleMode or by SetState (StateChangedEvent).
func (o ButtonOptions) StateChangedHandler(f ButtonChangedHandlerFunc) ButtonOpt {
	return func(b *Button) {
		b.StateChangedEvent.AddHandler(event.WrapHandler(f))
	}
}

// TabOrder sets the button's place in the focus order; below 0 it takes no
// focus.
func (o ButtonOptions) TabOrder(tabOrder int) ButtonOpt {
	return func(b *Button) {
		b.tabOrder = tabOrder
	}
}

// State returns the button's state: checked or unchecked, as ToggleMode
// sets it.
func (b *Button) State() CheckState {
	return b.state
}

// SetState sets the button's state, telling of a change
// (StateChangedEvent).
func (b *Button) SetState(state CheckState) {
	if state != b.state {
		b.state = state

		event.FireNew(b.StateChangedEvent, b.GetWidget().Queue(), ButtonChangedEventArgs{
			Button:  b,
			State:   b.state,
			OffsetX: -1,
			OffsetY: -1,
		})
	}
}

func (b *Button) getStateChangedEvent() *event.Event {
	return b.StateChangedEvent
}

/** Focuser Interface - Start **/

// Focus gives the button the focus, or takes it away.
func (b *Button) Focus(focused bool) {
	b.init.Do()
	if focused != b.focused { // a change of the focus only
		b.GetWidget().FireFocusEvent(b, focused, img.Point{-1, -1})
	}
	b.focused = focused
}

// IsFocused reports whether the button has the focus.
func (b *Button) IsFocused() bool {
	return b.focused
}

// TabOrder returns the button's place in the focus order.
func (b *Button) TabOrder() int {
	return b.tabOrder
}

// GetFocus returns the widget the focus moves to from the button in
// direction, as AddFocus set it, or nil.
func (b *Button) GetFocus(direction FocusDirection) Focuser {
	return b.focusMap[direction]
}

// AddFocus sets the widget the focus moves to from the button in direction.
func (b *Button) AddFocus(direction FocusDirection, focus Focuser) {
	b.focusMap[direction] = focus
}

/** Focuser Interface - End **/

// GetWidget returns the button's widget.
func (b *Button) GetWidget() *Widget {
	b.init.Do()
	return b.widget
}

// GetDropTargets returns the drop targets the button is and its content
// holds.
func (b *Button) GetDropTargets() []HasWidget {
	b.init.Do()
	return b.appendContentDropTargets(appendDropTarget(nil, b))
}

// appendContentDropTargets appends to to the drop targets the button's
// content is and holds.
func (b *Button) appendContentDropTargets(to []HasWidget) []HasWidget {
	if b.content != nil {
		to = appendDropTargets(to, b.content)
	}
	return to
}

// PreferredSize is the size of the button's text and graphic, or content,
// 50 by 50 with none: at least its widget's minimum size and its idle
// image's.
func (b *Button) PreferredSize() (int, int) {
	b.init.Do()
	if !b.validated {
		// Sized before it is validated, as before it joins a UI: validated now
		// if its options and its theme give all it needs, or else sized
		// without its look until they do.
		b.populateComputedParams()
		if b.missing() == "" {
			b.initWidget()
			b.validated = true
		}
	}

	w, h := 50, 50

	if b.container != nil && len(b.container.children) > 0 {
		w, h = b.container.PreferredSize()
	}

	w, h = b.widget.atLeastMin(w, h)

	if i := b.computedParams.Image; i != nil && i.Idle != nil {
		iw, ih := i.Idle.MinSize()
		w, h = max(w, iw), max(h, ih)
	}

	return w, h
}

// SetLocation places the button in rect.
func (b *Button) SetLocation(rect img.Rectangle) {
	b.init.Do()
	b.widget.Rect = rect
}

// RequestRelayout marks the button's content to be laid out again.
func (b *Button) RequestRelayout() {
	b.init.Do()

	if b.container != nil {
		b.container.RequestRelayout()
	}
}

// SetupInputLayer adds the input layers of the button's content.
func (b *Button) SetupInputLayer(layers *input.Layers) {
	b.init.Do()

	if b.container != nil {
		b.container.SetupInputLayer(layers)
	}
}

// Render draws the button's image for its state, its attention, and its
// text and graphic, or its content.
func (b *Button) Render(screen *ebiten.Image) {
	b.init.Do()

	b.textRoom()
	if b.container != nil {
		w := b.container.GetWidget()
		if w.Rect != b.widget.Rect {
			w.Rect = b.widget.Rect
			b.container.RequestRelayout()
		}
	}

	b.widget.Render(screen)
	b.fitMask()
	b.draw(screen)
	b.drawAttention(screen)

	b.showState()

	if b.container != nil {
		b.container.Render(screen)
	}
}

// Update tells of the pointer entering or leaving the button, runs its
// attention, updates its content, and presses and lets go of it by the
// Press command while it has the focus.
func (b *Button) Update(updObj *UpdateObject) {
	b.init.Do()
	b.widget.Update(updObj)
	b.tellHover(b.widget.cursorOffset()) // enabled or disabled under the pointer
	b.updateAttention()
	if b.container != nil {
		b.container.Update(updObj)
	}

	b.handleSubmit()
}

func (b *Button) draw(screen *ebiten.Image) {
	if i := b.imageShown(); i != nil {
		i.Draw(screen, b.widget.Rect.Dx(), b.widget.Rect.Dy(), func(opts *ebiten.DrawImageOptions) {
			b.widget.drawImageOptions(opts)
			b.drawImageOptions(opts)
		})
	}
}

// Click clicks the button as the pointer does: unless it is disabled, it
// tells of the click and a toggle button changes its state.
func (b *Button) Click() {
	b.init.Do()

	event.FireNew(b.widget.MouseButtonClickedEvent, b.GetWidget().Queue(), MouseButtonClickedEventArgs{
		Widget:  b.widget,
		Button:  ebiten.MouseButtonLeft,
		OffsetX: -1,
		OffsetY: -1,
	})
}

// imageShown returns the image the button shows for its state: disabled,
// pressed while focused or hovered, pressed, focused or hovered, or idle;
// a state's image missing, the next one's.
func (b *Button) imageShown() *image.NineSlice {
	im, pressed := b.computedParams.Image, b.shownPressed()
	switch {
	case b.widget.IsDisabled() && pressed && im.PressedDisabled != nil:
		return im.PressedDisabled
	case b.widget.IsDisabled():
		return first(im.Disabled, im.Idle)
	case pressed && (b.focused || b.hover.on):
		return first(im.PressedHover, im.Pressed)
	case pressed:
		return im.Pressed
	case b.focused || b.hover.on:
		return first(im.Hover, im.Idle)
	default:
		return im.Idle
	}
}

// shownPressed reports whether the button shows pressed: pressed by the
// pointer still on it (anywhere, with KeepPressedOnExit), by a key or by
// Press, or checked.
func (b *Button) shownPressed() bool {
	return b.pressing && (b.hover.on || b.KeepPressedOnExit || b.codePress) || b.ToggleMode && b.state == Checked
}

// Press presses the button as the left mouse button does, at its middle;
// it shows pressed until Release, wherever the pointer is.
func (b *Button) Press() {
	b.init.Do()

	b.pressing, b.codePress = true, true
	event.FireNew(b.widget.MouseButtonPressedEvent, b.GetWidget().Queue(), MouseButtonPressedEventArgs{
		Widget:  b.widget,
		Button:  ebiten.MouseButtonLeft,
		OffsetX: b.widget.Rect.Dx() / 2,
		OffsetY: b.widget.Rect.Dy() / 2,
	})
}

// Release lets go of the button as the left mouse button does, at its
// middle, clicking it if it was pressed.
func (b *Button) Release() {
	b.init.Do()

	offx, offy := b.widget.Rect.Dx()/2, b.widget.Rect.Dy()/2
	b.codePress = false
	event.FireNew(b.widget.MouseButtonReleasedEvent, b.GetWidget().Queue(), MouseButtonReleasedEventArgs{
		Widget:  b.widget,
		Inside:  true,
		Button:  ebiten.MouseButtonLeft,
		OffsetX: offx,
		OffsetY: offy,
	})
	if b.pressing {
		event.FireNew(b.widget.MouseButtonClickedEvent, b.GetWidget().Queue(), MouseButtonClickedEventArgs{
			Widget:  b.widget,
			Button:  ebiten.MouseButtonLeft,
			OffsetX: offx,
			OffsetY: offy,
		})
		b.pressing = false
	}
}

// handleSubmit presses the focused button as the Press command goes down,
// Enter or Space by default, unless its default keys are off, and lets go
// of it, clicking it, as the command comes up: one held from before the
// button had the focus presses nothing.
func (b *Button) handleSubmit() {
	in := b.widget.Input()
	switch {
	case !b.justSubmitted && !b.DisableDefaultKeys && !b.keysAway && b.focused && in.CommandJustPressed(input.CommandPress):
		b.justSubmitted = true
		b.Press()
	case b.justSubmitted && !in.CommandPressed(input.CommandPress):
		b.Release()
		b.justSubmitted = false
	}
}

// tellHover tells of the pointer entering or leaving the button, off from
// its corner, as it comes on or goes, or as the button is enabled or
// disabled under it: its hover events tell of it only while it is enabled.
func (b *Button) tellHover(off img.Point) {
	changed, entered := b.hover.change(!b.widget.IsDisabled())
	if !changed {
		return
	}
	e := b.CursorExitedEvent
	if entered {
		e = b.CursorEnteredEvent
	}
	event.FireNew(e, b.GetWidget().Queue(), ButtonHoverEventArgs{Button: b, Entered: entered, OffsetX: off.X, OffsetY: off.Y})
}

// showState colors the text and picks the graphic of the button's state:
// disabled, pressed, hovered or focused, or idle; a state given none shows
// the idle one.
func (b *Button) showState() {
	var tc ButtonTextColor
	var gi GraphicImage
	if p := b.computedParams.TextColor; p != nil {
		tc = *p
	}
	if p := b.computedParams.GraphicImage; p != nil {
		gi = *p
	}
	c, g := tc.Idle, gi.Idle
	switch {
	case b.widget.IsDisabled():
		c, g = first(tc.Disabled, c), first(gi.Disabled, g)
	case b.shownPressed():
		c, g = first(tc.Pressed, c), first(gi.Pressed, g)
	case b.hover.on || b.focused:
		c, g = first(tc.Hover, c), first(gi.Hover, g)
	}
	if b.text != nil {
		if b.attention == ButtonAttentionColor && !b.widget.IsDisabled() {
			c = b.attentionTextColor(c)
		}
		b.text.SetColor(c)
		b.text.oneColor = b.widget.IsDisabled() // its BBCode's colors too
	}
	if b.graphic != nil {
		b.graphic.Image = g
	}
}

func (b *Button) drawImageOptions(opts *ebiten.DrawImageOptions) {
	if b.widget.IsDisabled() && b.computedParams.Image.Disabled == nil {
		opts.ColorScale.ScaleAlpha(0.35)
	}
}

// Text returns the widget showing the button's text, or nil when it has
// none: it shows content, has no text color, or isn't validated yet.
func (b *Button) Text() *Text {
	b.init.Do()
	return b.text
}

// SetText sets the button's text, laid out as Text.SetLabel lays out its
// label.
func (b *Button) SetText(text string) {
	b.init.Do()
	b.textLabel = text
	if b.text != nil {
		b.text.SetLabel(text)
	}
}

// GraphicImage returns the button's graphic images, its own over its
// theme's, or nil. Changes to them show on the button until it is validated
// again.
func (b *Button) GraphicImage() *GraphicImage {
	b.init.Do()
	return b.computedParams.GraphicImage
}

// SetGraphicImage sets the button's graphic, the images it leaves nil its
// theme's, as Validate would: given to a button of none, it adds one beside
// its text; nil takes away one it gave.
func (b *Button) SetGraphicImage(graphicImage *GraphicImage) {
	b.init.Do()
	had := b.computedParams.GraphicImage != nil
	b.definedParams.GraphicImage = graphicImage
	b.revalidate()
	if b.validated && had != (b.computedParams.GraphicImage != nil) {
		b.initWidget() // its content made again, with or without the graphic
	}
}

// Image returns the button's images, its own over its theme's. Changes to
// them show on the button until it is validated again.
func (b *Button) Image() *ButtonImage {
	b.init.Do()
	return b.computedParams.Image
}

// SetImage sets the button's images, those it leaves nil its theme's, as
// Validate would; a validated button lacking one it needs panics, as
// Validate does.
func (b *Button) SetImage(image *ButtonImage) {
	b.init.Do()
	b.definedParams.Image = image
	b.revalidate()
}

// revalidate merges the button's params again after a setter changed
// them, and, once it is validated, checks it has all it needs.
func (b *Button) revalidate() {
	b.populateComputedParams()
	if !b.validated {
		return
	}
	if m := b.missing(); m != "" {
		panic("Button: " + m)
	}
}

func (b *Button) initWidget() {
	b.widget.setLookMin(b.computedParams.MinSize)

	b.container = NewContainer(
		ContainerOpts.Layout(NewAnchorLayout(AnchorLayoutOpts.Padding(b.computedParams.TextPadding))),
	)
	// What the button holds is under the button: it takes the button's
	// input layer and theme, so a widget in its content takes input where
	// the button does, inside a scroll container or a window.
	b.container.GetWidget().setParent(b.widget)
	if b.content != nil || b.textOverflow == TextOverflowEllipsis {
		// Its content's menus, tooltips, drags and focus, or its cut
		// label's tooltip, reach its UI; its own text and graphic have none.
		b.container.GetWidget().passEventsTo(b.widget)
	}
	if b.content != nil {
		if b.content.GetWidget().LayoutData == nil {
			b.content.GetWidget().LayoutData = AnchorLayoutData{StretchHorizontal: true, StretchVertical: true}
		}
		b.container.AddChild(b.content)
		b.container.Validate()
		return
	}
	var textLayoutData any = AnchorLayoutData{
		StretchHorizontal: true,
		StretchVertical:   true,
	}
	if b.computedParams.GraphicImage != nil {
		textLayoutData = RowLayoutData{Stretch: true}
	}
	if b.computedParams.TextColor != nil {
		if b.text != nil {
			b.text.SetFace(b.computedParams.TextFace)
			b.text.SetColor(b.computedParams.TextColor.Idle)
			b.text.SetPosition(b.computedParams.TextPosition)
			b.text.widget.LayoutData = textLayoutData
		} else {
			b.text = NewText(
				TextOpts.WidgetOpts(Opts.LayoutData(textLayoutData)),
				TextOpts.Text(b.textLabel, b.computedParams.TextFace, b.computedParams.TextColor.Idle),
				TextOpts.ProcessBBCode(b.textProcessBBCode),
				TextOpts.Position(b.computedParams.TextPosition.HTextPosition, b.computedParams.TextPosition.VTextPosition),
				TextOpts.Overflow(b.textOverflow),
			)
		}
	}
	b.graphic = nil
	if b.computedParams.GraphicImage != nil {
		c := NewContainer(
			ContainerOpts.WidgetOpts(Opts.LayoutData(AnchorLayoutData{
				HorizontalPosition: AnchorCenter,
				VerticalPosition:   AnchorCenter,
			})),
			ContainerOpts.Layout(NewRowLayout(
				RowLayoutOpts.Spacing(10),
				RowLayoutOpts.Padding(b.computedParams.GraphicPadding),
				RowLayoutOpts.Direction(DirectionHorizontal),
			)),
		)
		b.container.AddChild(c)
		b.graphic = NewGraphic(
			GraphicOpts.WidgetOpts(Opts.LayoutData(RowLayoutData{
				Stretch:  false,
				Position: RowLayoutPositionCenter,
			})),
			GraphicOpts.Image(b.computedParams.GraphicImage.Idle),
		)
		switch {
		case b.text == nil:
			c.AddChild(b.graphic)
		case b.graphicFirst:
			c.AddChild(b.graphic, b.text)
		default:
			c.AddChild(b.text, b.graphic)
		}
		b.textRoom()
	} else if b.text != nil {
		b.container.AddChild(b.text)
	}
	b.container.Validate()
}

func (b *Button) createWidget() {
	b.widget = NewWidget(append([]Opt{
		Opts.TrackHover(true),
		Opts.CursorEnterHandler(func(args *CursorEnterEventArgs) {
			b.hover.on = true
			b.tellHover(img.Pt(args.OffsetX, args.OffsetY))
		}),
		Opts.CursorMoveHandler(func(args *CursorMoveEventArgs) {
			if b.hover.told {
				event.FireNew(b.CursorMovedEvent, b.GetWidget().Queue(), ButtonHoverEventArgs{Button: b, OffsetX: args.OffsetX, OffsetY: args.OffsetY, DiffX: args.DiffX, DiffY: args.DiffY})
			}
		}),
		Opts.CursorExitHandler(func(args *CursorExitEventArgs) {
			b.hover.on = false
			b.tellHover(img.Pt(args.OffsetX, args.OffsetY))
		}),

		Opts.MouseButtonPressedHandler(func(args *MouseButtonPressedEventArgs) {
			if !b.widget.IsDisabled() && args.Button == ebiten.MouseButtonLeft {
				b.pressing = true
				event.FireNew(b.PressedEvent, b.GetWidget().Queue(), ButtonPressedEventArgs{
					Button:  b,
					OffsetX: args.OffsetX,
					OffsetY: args.OffsetY,
				})
			}
		}),

		Opts.MouseButtonReleasedHandler(func(args *MouseButtonReleasedEventArgs) {
			if b.pressing && !b.widget.IsDisabled() && args.Button == ebiten.MouseButtonLeft {
				event.FireNew(b.ReleasedEvent, b.GetWidget().Queue(), ButtonReleasedEventArgs{
					Button:  b,
					Inside:  args.Inside,
					OffsetX: args.OffsetX,
					OffsetY: args.OffsetY,
				})
			}

			b.pressing = false
		}),

		Opts.MouseButtonClickedHandler(func(args *MouseButtonClickedEventArgs) {
			if !b.widget.IsDisabled() && args.Button == ebiten.MouseButtonLeft {
				event.FireNew(b.ClickedEvent, b.GetWidget().Queue(), ButtonClickedEventArgs{
					Button:  b,
					OffsetX: args.OffsetX,
					OffsetY: args.OffsetY,
				})
				if b.ToggleMode {
					if b.state == Unchecked {
						b.state = Checked
					} else {
						b.state = Unchecked
					}
					event.FireNew(b.StateChangedEvent, b.GetWidget().Queue(), ButtonChangedEventArgs{
						Button:  b,
						State:   b.state,
						OffsetX: args.OffsetX,
						OffsetY: args.OffsetY,
					})
				}
			}
		}),
	}, b.widgetOpts...)...)
	b.widgetOpts = nil
}

// textRoom gives a button's text its room beside its icon only while it
// has a label: an icon alone sits in the middle of the button.
func (b *Button) textRoom() {
	if b.text == nil || b.graphic == nil {
		return
	}
	v := VisibilityShow
	if b.text.Label == "" {
		v = VisibilityNone
	}
	if b.text.GetWidget().GetVisibility() != v {
		b.text.GetWidget().SetVisibility(v)
	}
}
