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

	widgetOpts   []WidgetOpt
	graphicFirst bool // the graphic before the text, not after it
	validated    bool

	init              *MultiOnce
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
	codePress     bool // pressed by Press, not the pointer: shown pressed wherever the pointer is

	maskOf   *image.NineSlice // the image the widget's mask was read from
	maskSize img.Point        // and the size it was drawn at

	focusMap map[FocusDirection]Focuser
}

type ButtonOpt func(b *Button)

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

type ButtonPressedEventArgs struct {
	Button  *Button
	OffsetX int
	OffsetY int
}

type ButtonReleasedEventArgs struct {
	Button  *Button
	Inside  bool
	OffsetX int
	OffsetY int
}

type ButtonClickedEventArgs struct {
	Button  *Button
	OffsetX int
	OffsetY int
}

type ButtonHoverEventArgs struct {
	Button  *Button
	Entered bool
	OffsetX int
	OffsetY int
	DiffX   int
	DiffY   int
}

type ButtonChangedEventArgs struct {
	Button  *Button
	State   CheckState
	OffsetX int
	OffsetY int
}

type ButtonPressedHandlerFunc func(args *ButtonPressedEventArgs)

type ButtonReleasedHandlerFunc func(args *ButtonReleasedEventArgs)

type ButtonClickedHandlerFunc func(args *ButtonClickedEventArgs)

type ButtonCursorHoverHandlerFunc func(args *ButtonHoverEventArgs)

type ButtonChangedHandlerFunc func(args *ButtonChangedEventArgs)

type ButtonOptions struct {
}

var ButtonOpts ButtonOptions

func NewButton(opts ...ButtonOpt) *Button {
	b := &Button{
		PressedEvent:       &event.Event{},
		ReleasedEvent:      &event.Event{},
		ClickedEvent:       &event.Event{},
		CursorEnteredEvent: &event.Event{},
		CursorMovedEvent:   &event.Event{},
		CursorExitedEvent:  &event.Event{},
		StateChangedEvent:  &event.Event{},

		init: &MultiOnce{},

		focusMap: make(map[FocusDirection]Focuser),
	}

	b.init.Append(b.createWidget)

	for _, o := range opts {
		o(b)
	}

	return b
}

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

func (o ButtonOptions) WidgetOpts(opts ...WidgetOpt) ButtonOpt {
	return func(b *Button) {
		b.widgetOpts = append(b.widgetOpts, opts...)
	}
}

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

func (o ButtonOptions) TextLabel(label string) ButtonOpt {
	return func(b *Button) {
		b.textLabel = label
	}
}

func (o ButtonOptions) TextFace(face *text.Face) ButtonOpt {
	return func(b *Button) {
		b.definedParams.TextFace = face
	}
}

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

func (o ButtonOptions) TextPadding(p *Insets) ButtonOpt {
	return func(b *Button) {
		b.definedParams.TextPadding = p
	}
}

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

func (o ButtonOptions) GraphicPadding(i Insets) ButtonOpt {
	return func(b *Button) {
		b.definedParams.GraphicPadding = &i
	}
}

func (o ButtonOptions) KeepPressedOnExit() ButtonOpt {
	return func(b *Button) {
		b.KeepPressedOnExit = true
	}
}

func (o ButtonOptions) ToggleMode() ButtonOpt {
	return func(b *Button) {
		b.ToggleMode = true
	}
}

// This option will disable enter and space from submitting a focused button.
func (o ButtonOptions) DisableDefaultKeys() ButtonOpt {
	return func(b *Button) {
		b.DisableDefaultKeys = true
	}
}

func (o ButtonOptions) PressedHandler(f ButtonPressedHandlerFunc) ButtonOpt {
	return func(b *Button) {
		b.PressedEvent.AddHandler(event.WrapHandler(f))
	}
}

func (o ButtonOptions) ReleasedHandler(f ButtonReleasedHandlerFunc) ButtonOpt {
	return func(b *Button) {
		b.ReleasedEvent.AddHandler(event.WrapHandler(f))
	}
}

func (o ButtonOptions) ClickedHandler(f ButtonClickedHandlerFunc) ButtonOpt {
	return func(b *Button) {
		b.ClickedEvent.AddHandler(event.WrapHandler(f))
	}
}

func (o ButtonOptions) CursorEnteredHandler(f ButtonCursorHoverHandlerFunc) ButtonOpt {
	return func(b *Button) {
		b.CursorEnteredEvent.AddHandler(event.WrapHandler(f))
	}
}

func (o ButtonOptions) CursorMovedHandler(f ButtonCursorHoverHandlerFunc) ButtonOpt {
	return func(b *Button) {
		b.CursorMovedEvent.AddHandler(event.WrapHandler(f))
	}
}

func (o ButtonOptions) CursorExitedHandler(f ButtonCursorHoverHandlerFunc) ButtonOpt {
	return func(b *Button) {
		b.CursorExitedEvent.AddHandler(event.WrapHandler(f))
	}
}

func (o ButtonOptions) StateChangedHandler(f ButtonChangedHandlerFunc) ButtonOpt {
	return func(b *Button) {
		b.StateChangedEvent.AddHandler(event.WrapHandler(f))
	}
}

func (o ButtonOptions) TabOrder(tabOrder int) ButtonOpt {
	return func(b *Button) {
		b.tabOrder = tabOrder
	}
}

func (b *Button) State() CheckState {
	return b.state
}

func (b *Button) SetState(state CheckState) {
	if state != b.state {
		b.state = state

		b.StateChangedEvent.Fire(&ButtonChangedEventArgs{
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

func (b *Button) Focus(focused bool) {
	b.init.Do()
	if focused != b.focused { // a change of the focus only
		b.GetWidget().FireFocusEvent(b, focused, img.Point{-1, -1})
	}
	b.focused = focused
}

func (b *Button) IsFocused() bool {
	return b.focused
}

func (b *Button) TabOrder() int {
	return b.tabOrder
}

func (b *Button) GetFocus(direction FocusDirection) Focuser {
	return b.focusMap[direction]
}

func (b *Button) AddFocus(direction FocusDirection, focus Focuser) {
	b.focusMap[direction] = focus
}

/** Focuser Interface - End **/

func (b *Button) GetWidget() *Widget {
	b.init.Do()
	return b.widget
}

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

func (b *Button) SetLocation(rect img.Rectangle) {
	b.init.Do()
	b.widget.Rect = rect
}

func (b *Button) RequestRelayout() {
	b.init.Do()

	if b.container != nil {
		b.container.RequestRelayout()
	}
}

func (b *Button) SetupInputLayer(layers *input.Layers) {
	b.init.Do()

	if b.container != nil {
		b.container.SetupInputLayer(layers)
	}
}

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

	b.widget.MouseButtonClickedEvent.Fire(&MouseButtonClickedEventArgs{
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
	b.widget.MouseButtonPressedEvent.Fire(&MouseButtonPressedEventArgs{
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
	b.widget.MouseButtonReleasedEvent.Fire(&MouseButtonReleasedEventArgs{
		Widget:  b.widget,
		Inside:  true,
		Button:  ebiten.MouseButtonLeft,
		OffsetX: offx,
		OffsetY: offy,
	})
	if b.pressing {
		b.widget.MouseButtonClickedEvent.Fire(&MouseButtonClickedEventArgs{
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
	case !b.justSubmitted && !b.DisableDefaultKeys && b.focused && in.CommandJustPressed(input.CommandPress):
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
	e.Fire(&ButtonHoverEventArgs{Button: b, Entered: entered, OffsetX: off.X, OffsetY: off.Y})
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

func (b *Button) Text() *Text {
	b.init.Do()
	return b.text
}

func (b *Button) SetText(text string) {
	b.init.Do()
	b.textLabel = text
	if b.text != nil {
		b.text.Label = text
	}
}

// This returns the currently defined GraphicImage object.
// This may be nil. Any changes to this reference will be reflected by the button
// but may be overwritten if the button is re-validated.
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

// This returns the currently defined Image object.
// This may be nil. Any changes to this reference will be reflected by the button
// but may be overwritten if the button is re-validated.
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
	b.container.GetWidget().parent = b.widget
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
				TextOpts.WidgetOpts(WidgetOpts.LayoutData(textLayoutData)),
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
			ContainerOpts.WidgetOpts(WidgetOpts.LayoutData(AnchorLayoutData{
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
			GraphicOpts.WidgetOpts(WidgetOpts.LayoutData(RowLayoutData{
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
	b.widget = NewWidget(append([]WidgetOpt{
		WidgetOpts.TrackHover(true),
		WidgetOpts.CursorEnterHandler(func(args *CursorEnterEventArgs) {
			b.hover.on = true
			b.tellHover(img.Pt(args.OffsetX, args.OffsetY))
		}),
		WidgetOpts.CursorMoveHandler(func(args *CursorMoveEventArgs) {
			if b.hover.told {
				b.CursorMovedEvent.Fire(&ButtonHoverEventArgs{Button: b, OffsetX: args.OffsetX, OffsetY: args.OffsetY, DiffX: args.DiffX, DiffY: args.DiffY})
			}
		}),
		WidgetOpts.CursorExitHandler(func(args *CursorExitEventArgs) {
			b.hover.on = false
			b.tellHover(img.Pt(args.OffsetX, args.OffsetY))
		}),

		WidgetOpts.MouseButtonPressedHandler(func(args *MouseButtonPressedEventArgs) {
			if !b.widget.IsDisabled() && args.Button == ebiten.MouseButtonLeft {
				b.pressing = true
				b.PressedEvent.Fire(&ButtonPressedEventArgs{
					Button:  b,
					OffsetX: args.OffsetX,
					OffsetY: args.OffsetY,
				})
			}
		}),

		WidgetOpts.MouseButtonReleasedHandler(func(args *MouseButtonReleasedEventArgs) {
			if b.pressing && !b.widget.IsDisabled() && args.Button == ebiten.MouseButtonLeft {
				b.ReleasedEvent.Fire(&ButtonReleasedEventArgs{
					Button:  b,
					Inside:  args.Inside,
					OffsetX: args.OffsetX,
					OffsetY: args.OffsetY,
				})
			}

			b.pressing = false
		}),

		WidgetOpts.MouseButtonClickedHandler(func(args *MouseButtonClickedEventArgs) {
			if !b.widget.IsDisabled() && args.Button == ebiten.MouseButtonLeft {
				b.ClickedEvent.Fire(&ButtonClickedEventArgs{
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
					b.StateChangedEvent.Fire(&ButtonChangedEventArgs{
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
