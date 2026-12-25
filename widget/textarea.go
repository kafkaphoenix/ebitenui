package widget

import (
	img "image"
	"image/color"
	"strings"

	eimage "github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/input"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

// TextAreaParams are a text area's look: its face, text color, padding and
// placing, the spacing to its scrollbars, BBCode stripped, link colors, its
// scrollbars and its view's image and padding. A field left nil takes its
// theme's (Theme.TextAreaTheme), then the default.
type TextAreaParams struct {
	Face                   *text.Face
	ForegroundColor        color.Color
	TextPadding            *Insets
	TextPosition           *TextPositioning
	ControlWidgetSpacing   *int
	StripBBCode            *bool
	LinkColor              *TextLinkColor
	Slider                 *SliderParams
	ScrollContainerImage   *ScrollContainerImage
	ScrollContainerPadding *Insets
}

// TextArea shows a text wrapped at its width in a view that scrolls, with
// scrollbars as the text overflows it; it can take BBCode, keep a log's
// last lines, and scroll itself to the start or end of its text as it
// changes.
type TextArea struct {
	definedParams  TextAreaParams
	computedParams TextAreaParams

	containerOpts []ContainerOpt

	processBBCode        bool
	initialText          string
	maxLines             int // the most lines kept, 0 for all
	verticalScrollMode   ScrollMode
	horizontalScrollMode ScrollMode
	scrollbars           [2]ScrollbarPolicy // vertical, horizontal
	dragToScroll         bool
	tabOrder             int
	focusFrame           *eimage.NineSlice // over the link holding the focus

	linkClickedFunc       LinkHandlerFunc
	linkCursorEnteredFunc LinkHandlerFunc
	linkCursorExitedFunc  LinkHandlerFunc

	init      *multiOnce
	container *Container
	pane      *ScrollPane // the text's view and scrollbars
	text      *Text
}

// ScrollMode is how a text area scrolls as its text changes
// (TextAreaOpts.VerticalScrollMode, TextAreaOpts.HorizontalScrollMode).
type ScrollMode int

const (
	// ScrollNone leaves the scroll where it is; the default.
	ScrollNone ScrollMode = iota

	// ScrollBeginning scrolls to the start of the text at each change.
	ScrollBeginning

	// ScrollEnd scrolls to the end of the text as the area is made and at
	// each change.
	ScrollEnd

	// PositionAtEnd scrolls to the end of the text as the area is made, and
	// leaves the scroll where it is at each change.
	PositionAtEnd
)

// TextAreaOpt is an option of NewTextArea: it configures the text area.
type TextAreaOpt func(l *TextArea)

// TextAreaOptions is the type of TextAreaOpts, whose methods are the
// options of NewTextArea.
type TextAreaOptions struct {
}

// TextAreaOpts holds the options of NewTextArea.
var TextAreaOpts TextAreaOptions

// NewTextArea makes a text area with the given options. Its look comes from
// its options, then its UI's theme; Validate panics if it has no face or
// text color.
func NewTextArea(opts ...TextAreaOpt) *TextArea {
	l := &TextArea{
		init: &multiOnce{},
	}

	l.init.Append(l.createWidget)

	for _, o := range opts {
		o(l)
	}

	return l
}

// Validate takes the text area's look from its options, its theme and the
// defaults, and builds its view and text, keeping the scroll; it panics if
// it has no face or text color.
func (t *TextArea) Validate() {
	t.init.Do()
	t.populateComputedParams()
	if t.computedParams.ForegroundColor == nil {
		panic("TextArea: FontColor is required.")
	}
	if t.computedParams.Face == nil {
		panic("TextArea: FontFace is required.")
	}
	t.initWidget()
	t.container.Validate()
}

func (t *TextArea) populateComputedParams() {
	var themed TextAreaParams
	var face *text.Face
	var ink color.Color
	if theme := t.GetWidget().GetTheme(); theme != nil {
		face, ink = theme.DefaultFace, theme.DefaultTextColor
		if theme.TextAreaTheme != nil {
			themed = *theme.TextAreaTheme
		}
	}
	d := t.definedParams
	t.computedParams = TextAreaParams{
		Face:                   first(d.Face, themed.Face, face),
		ForegroundColor:        first(d.ForegroundColor, themed.ForegroundColor, ink),
		TextPadding:            first(d.TextPadding, themed.TextPadding, &Insets{}),
		TextPosition:           first(d.TextPosition, themed.TextPosition, &TextPositioning{}),
		ControlWidgetSpacing:   first(d.ControlWidgetSpacing, themed.ControlWidgetSpacing, new(0)),
		StripBBCode:            first(d.StripBBCode, themed.StripBBCode, new(false)),
		LinkColor:              d.LinkColor.over(themed.LinkColor),
		Slider:                 d.Slider.over(themed.Slider),
		ScrollContainerImage:   d.ScrollContainerImage.over(themed.ScrollContainerImage),
		ScrollContainerPadding: first(d.ScrollContainerPadding, themed.ScrollContainerPadding, &Insets{}),
	}
}

// ContainerOpts sets the options of the container holding the text area's
// view.
func (o TextAreaOptions) ContainerOpts(opts ...ContainerOpt) TextAreaOpt {
	return func(l *TextArea) {
		l.containerOpts = append(l.containerOpts, opts...)
	}
}

// ScrollContainerImage sets the images of the text area's view.
func (o TextAreaOptions) ScrollContainerImage(image *ScrollContainerImage) TextAreaOpt {
	return func(l *TextArea) {
		l.definedParams.ScrollContainerImage = image
	}
}

// ScrollContainerPadding sets the room between the text area's view and its
// text.
func (o TextAreaOptions) ScrollContainerPadding(padding *Insets) TextAreaOpt {
	return func(l *TextArea) {
		l.definedParams.ScrollContainerPadding = padding
	}
}

// SliderParams sets the look of the text area's scrollbars.
func (o TextAreaOptions) SliderParams(sliderParams *SliderParams) TextAreaOpt {
	return func(l *TextArea) {
		l.definedParams.Slider = sliderParams
	}
}

// ControlWidgetSpacing sets the room between the text area's view and its
// scrollbars.
func (o TextAreaOptions) ControlWidgetSpacing(s int) TextAreaOpt {
	return func(l *TextArea) {
		l.definedParams.ControlWidgetSpacing = &s
	}
}

// VerticalScrollbar sets when the vertical scrollbar shows; by default
// ScrollbarAuto, while the text is taller than the area. The text scrolls
// whether it shows or not.
func (o TextAreaOptions) VerticalScrollbar(policy ScrollbarPolicy) TextAreaOpt {
	return func(l *TextArea) {
		l.scrollbars[axisY] = policy
	}
}

// HorizontalScrollbar sets when the horizontal scrollbar shows; by default
// ScrollbarAuto. The text wraps at the area's width, so it is as wide only
// with a word too long for a line.
func (o TextAreaOptions) HorizontalScrollbar(policy ScrollbarPolicy) TextAreaOpt {
	return func(l *TextArea) {
		l.scrollbars[axisX] = policy
	}
}

// DragToScroll lets the pointer scroll the text by dragging it, as
// ScrollContainerOpts.DragToScroll does; the scrollbars follow.
func (o TextAreaOptions) DragToScroll() TextAreaOpt {
	return func(l *TextArea) {
		l.dragToScroll = true
	}
}

// TabOrder sets where the text area's links come in the focus order, with
// ProcessBBCode, or with none the text area itself while its text
// overflows it (GetFocusers); below 0, neither takes the focus, and its
// scrollbars do.
func (o TextAreaOptions) TabOrder(tabOrder int) TextAreaOpt {
	return func(l *TextArea) {
		l.tabOrder = tabOrder
	}
}

// FocusFrame sets the frame drawn over each piece of the link holding the
// focus, as TextOpts.FocusFrame does.
func (o TextAreaOptions) FocusFrame(frame *eimage.NineSlice) TextAreaOpt {
	return func(l *TextArea) {
		l.focusFrame = frame
	}
}

// VerticalScrollMode sets how the text area scrolls up and down as its text
// changes; by default it doesn't.
func (o TextAreaOptions) VerticalScrollMode(scrollMode ScrollMode) TextAreaOpt {
	return func(l *TextArea) {
		l.verticalScrollMode = scrollMode
	}
}

// HorizontalScrollMode sets how the text area scrolls sideways as its text
// changes; by default it doesn't.
func (o TextAreaOptions) HorizontalScrollMode(scrollMode ScrollMode) TextAreaOpt {
	return func(l *TextArea) {
		l.horizontalScrollMode = scrollMode
	}
}

// FontFace sets the face of the text area's text; it is required, here or
// by the theme.
func (o TextAreaOptions) FontFace(f *text.Face) TextAreaOpt {
	return func(l *TextArea) {
		l.definedParams.Face = f
	}
}

// FontColor sets the color of the text area's text; it is required, here or
// by the theme.
func (o TextAreaOptions) FontColor(color color.Color) TextAreaOpt {
	return func(l *TextArea) {
		l.definedParams.ForegroundColor = color
	}
}

// TextPadding sets the room between the text area's edges and its text.
func (o TextAreaOptions) TextPadding(i Insets) TextAreaOpt {
	return func(l *TextArea) {
		l.definedParams.TextPadding = &i
	}
}

// TextPosition sets where the text sits within the text area.
func (o TextAreaOptions) TextPosition(textPosition TextPositioning) TextAreaOpt {
	return func(l *TextArea) {
		l.definedParams.TextPosition = &textPosition
	}
}

// Text sets the text area's text as it is made.
func (o TextAreaOptions) Text(initialText string) TextAreaOpt {
	return func(l *TextArea) {
		l.initialText = initialText
	}
}

// MaxLines keeps at most n lines of text, as a log or a console does:
// setting or appending text drops the oldest lines, at the start;
// prepending, newest first, drops those at the end. A newline at the end
// closes the last line rather than starting another. A text area keeps
// its whole text otherwise, measured again at every change, which a log
// growing for a whole game would pay more for each line. With BBCode, a
// tag opened on a dropped line no longer reaches the lines kept.
func (o TextAreaOptions) MaxLines(n int) TextAreaOpt {
	return func(t *TextArea) {
		t.maxLines = n
	}
}

// ProcessBBCode sets whether the text area takes the BBCode tags a text
// takes (TextOptions.ProcessBBCode): colors and links.
func (o TextAreaOptions) ProcessBBCode(processBBCode bool) TextAreaOpt {
	return func(l *TextArea) {
		l.processBBCode = processBBCode
	}
}

// StripBBCode sets whether the text area leaves out the BBCode tags it
// would show as written, as a text does (TextOptions.StripBBCode).
func (o TextAreaOptions) StripBBCode(stripBBCode bool) TextAreaOpt {
	return func(l *TextArea) {
		l.definedParams.StripBBCode = &stripBBCode
	}
}

// LinkColor sets the colors of the text's links, [link]...[/link] in
// BBCode, idle and hovered; with ProcessBBCode only.
func (o TextAreaOptions) LinkColor(linkColor *TextLinkColor) TextAreaOpt {
	return func(t *TextArea) {
		t.definedParams.LinkColor = linkColor
	}
}

// LinkClickedEvent sets a function told of a link in the text clicked; with
// ProcessBBCode only.
func (o TextAreaOptions) LinkClickedEvent(linkClickedFunc LinkHandlerFunc) TextAreaOpt {
	return func(l *TextArea) {
		l.linkClickedFunc = linkClickedFunc
	}
}

// LinkCursorEnteredEvent sets a function told of the pointer entering a
// link in the text; with ProcessBBCode only.
func (o TextAreaOptions) LinkCursorEnteredEvent(linkCursorEnteredFunc LinkHandlerFunc) TextAreaOpt {
	return func(l *TextArea) {
		l.linkCursorEnteredFunc = linkCursorEnteredFunc
	}
}

// LinkCursorExitedEvent sets a function told of the pointer leaving a link
// in the text; with ProcessBBCode only.
func (o TextAreaOptions) LinkCursorExitedEvent(linkCursorExitedFunc LinkHandlerFunc) TextAreaOpt {
	return func(l *TextArea) {
		l.linkCursorExitedFunc = linkCursorExitedFunc
	}
}

// GetWidget returns the widget of the text area's container.
func (t *TextArea) GetWidget() *Widget {
	t.init.Do()
	return t.container.GetWidget()
}

// PreferredSize is the preferred size of the text area's container: its
// view and scrollbars.
func (t *TextArea) PreferredSize() (int, int) {
	t.init.Do()
	return t.container.PreferredSize()
}

// SetLocation places the text area in rect.
func (t *TextArea) SetLocation(rect img.Rectangle) {
	t.init.Do()
	t.container.SetLocation(rect)
}

// RequestRelayout marks the text area to be laid out again.
func (t *TextArea) RequestRelayout() {
	t.init.Do()
	t.container.RequestRelayout()
}

// SetupInputLayer adds the input layers of the text area's view and
// scrollbars.
func (t *TextArea) SetupInputLayer(layers *input.Layers) {
	t.init.Do()
	t.container.SetupInputLayer(layers)
}

// GetFocusers returns the text's links, with ProcessBBCode, and the
// scrollbars; with no link, the text's view while the text overflows it:
// it takes the focus itself, and the keys and a gamepad scroll it
// (ScrollPane.GetFocusers).
func (t *TextArea) GetFocusers() []Focuser {
	t.init.Do()
	if t.pane == nil {
		return nil
	}
	return t.pane.GetFocusers()
}

// Render draws the text area: its view, the text in it, and its scrollbars.
func (t *TextArea) Render(screen *ebiten.Image) {
	t.init.Do()
	t.container.Render(screen)
}

// Update updates the text area's view, text and scrollbars.
func (t *TextArea) Update(updObj *UpdateObject) {
	t.init.Do()
	t.container.Update(updObj)
}

func (t *TextArea) createWidget() {
	t.container = NewContainer(
		append([]ContainerOpt{
			ContainerOpts.WidgetOpts(Opts.TrackHover(true)),
			ContainerOpts.Layout(NewGridLayout(GridLayoutOpts.Columns(1), GridLayoutOpts.Stretch([]bool{true}, []bool{true}))),
		}, t.containerOpts...,
		)...)
	t.containerOpts = nil

	t.text = NewText(TextOpts.TextLabel(lastLines(t.initialText, t.maxLines)))
}

func (t *TextArea) initWidget() {
	currentText := t.GetText()
	t.container.RemoveChildren()

	t.text = NewText(
		TextOpts.Text(currentText, t.computedParams.Face, t.computedParams.ForegroundColor),
		TextOpts.Padding(t.computedParams.TextPadding),
		TextOpts.Position(t.computedParams.TextPosition.HTextPosition, t.computedParams.TextPosition.VTextPosition),
		TextOpts.ProcessBBCode(t.processBBCode),
		TextOpts.StripBBCode(*t.computedParams.StripBBCode),
		TextOpts.LinkColor(t.computedParams.LinkColor),
		TextOpts.TabOrder(t.tabOrder),
		TextOpts.FocusFrame(t.focusFrame),
		TextOpts.LinkClickedHandler(t.linkClickedFunc),
		TextOpts.LinkCursorEnteredHandler(t.linkCursorEnteredFunc),
		TextOpts.LinkCursorExitedHandler(t.linkCursorExitedFunc),
	)

	viewOpts := []ScrollContainerOpt{
		ScrollContainerOpts.Image(t.computedParams.ScrollContainerImage),
		ScrollContainerOpts.Padding(t.computedParams.ScrollContainerPadding),
		ScrollContainerOpts.TabOrder(t.tabOrder),
	}
	if t.dragToScroll {
		viewOpts = append(viewOpts, ScrollContainerOpts.DragToScroll())
	}
	old := t.pane
	t.pane = NewScrollPane(
		ScrollPaneOpts.Content(&wrappedText{Text: t.text, area: t}),
		ScrollPaneOpts.ScrollContainerOpts(viewOpts...),
		ScrollPaneOpts.SliderOpts(scrollbarOpts(t.computedParams.Slider)...),
		ScrollPaneOpts.Spacing(*t.computedParams.ControlWidgetSpacing),
		ScrollPaneOpts.VerticalScrollbar(t.scrollbars[axisY]),
		ScrollPaneOpts.HorizontalScrollbar(t.scrollbars[axisX]),
	)
	t.container.AddChild(t.pane)
	if old != nil { // validated again, as on a change of theme
		t.pane.keepScroll(old)
		return
	}
	view := t.pane.View()
	if t.verticalScrollMode == ScrollEnd || t.verticalScrollMode == PositionAtEnd {
		view.ScrollTop = 1
	}
	if t.horizontalScrollMode == ScrollEnd || t.horizontalScrollMode == PositionAtEnd {
		view.ScrollLeft = 1
	}
}

// wrappedText is a text area's text, wrapping at the width of the view it
// shows in as it is measured, so it is laid out at the view's width the
// frame the view changes size.
type wrappedText struct {
	*Text
	area *TextArea
}

// PreferredSize implements PreferredSizer.
func (w *wrappedText) PreferredSize() (int, int) {
	if v := w.area.pane.View().ViewRect().Dx(); v > 0 {
		v -= w.computedParams.Padding.Dx()
		w.MaxWidth = float64(max(1, v))
	}
	return w.Text.PreferredSize()
}

// PrependText puts value before the text, keeping at most MaxLines, the
// first.
func (t *TextArea) PrependText(value string) {
	t.init.Do()
	t.SetText(firstLines(value+t.text.Label, t.maxLines))
}

// AppendText puts value after the text, keeping at most MaxLines, the last.
func (t *TextArea) AppendText(value string) {
	t.init.Do()
	t.SetText(t.text.Label + value)
}

// SetText sets the text, keeping at most MaxLines, the last, and scrolls as
// the scroll modes say.
func (t *TextArea) SetText(value string) {
	t.init.Do()
	t.text.SetLabel(lastLines(value, t.maxLines))
	if t.pane != nil {
		scrollTo(&t.pane.View().ScrollLeft, t.horizontalScrollMode)
		scrollTo(&t.pane.View().ScrollTop, t.verticalScrollMode)
	}
}

// lastLines returns s's last n lines, or all of s for n 0; a newline at
// the end closes the last line.
func lastLines(s string, n int) string {
	if n <= 0 {
		return s
	}
	extra := strings.Count(strings.TrimSuffix(s, "\n"), "\n") + 1 - n
	i := 0
	for range extra {
		i += strings.IndexByte(s[i:], '\n') + 1
	}
	return s[i:]
}

// firstLines returns s's first n lines, each with its newline, or all of
// s for n 0.
func firstLines(s string, n int) string {
	if n <= 0 {
		return s
	}
	i := 0
	for range n {
		j := strings.IndexByte(s[i:], '\n')
		if j < 0 {
			return s
		}
		i += j + 1
	}
	return s[:i]
}

// scrollTo scrolls one way to the text's start or end as the mode asks on
// a change of text, or leaves the scroll where it is: PositionAtEnd places
// the text only as the area is made. The scrollbar follows.
func scrollTo(scroll *float64, mode ScrollMode) {
	switch mode {
	case ScrollBeginning:
		*scroll = 0
	case ScrollEnd:
		*scroll = 1
	case ScrollNone, PositionAtEnd:
	}
}

// GetText returns the text area's text.
func (t *TextArea) GetText() string {
	t.init.Do()
	return t.text.Label
}
