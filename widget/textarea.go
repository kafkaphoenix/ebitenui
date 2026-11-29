package widget

import (
	img "image"
	"image/color"
	"strings"

	"github.com/ebitenui/ebitenui/input"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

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

	linkClickedFunc       LinkHandlerFunc
	linkCursorEnteredFunc LinkHandlerFunc
	linkCursorExitedFunc  LinkHandlerFunc

	init      *MultiOnce
	container *Container
	pane      *ScrollPane // the text's view and scrollbars
	text      *Text
}

type ScrollMode int

const (
	// Default. Scrolling is not automatically handled.
	None ScrollMode = iota

	// The TextArea is automatically scrolled to the beginning on change.
	ScrollBeginning

	// The TextArea is automatically scrolled to the end on change.
	ScrollEnd

	// The TextArea will initially position the text at the end of the scroll area.
	PositionAtEnd
)

type TextAreaOpt func(l *TextArea)

type TextAreaEntrySelectedEventArgs struct {
	TextArea      *TextArea
	Entry         any
	PreviousEntry any
}

type TextAreaEntrySelectedHandlerFunc func(args *TextAreaEntrySelectedEventArgs)

type TextAreaOptions struct {
}

var TextAreaOpts TextAreaOptions

func NewTextArea(opts ...TextAreaOpt) *TextArea {
	l := &TextArea{
		init: &MultiOnce{},
	}

	l.init.Append(l.createWidget)

	for _, o := range opts {
		o(l)
	}

	return l
}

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
}

func (t *TextArea) populateComputedParams() {
	params := TextAreaParams{}

	theme := t.GetWidget().GetTheme()

	// Set theme values
	if theme != nil {
		if theme.TextAreaTheme != nil {
			params.ControlWidgetSpacing = theme.TextAreaTheme.ControlWidgetSpacing
			if theme.TextAreaTheme.Face != nil {
				params.Face = theme.TextAreaTheme.Face
			} else {
				params.Face = theme.DefaultFace
			}
			if theme.TextAreaTheme.ForegroundColor != nil {
				params.ForegroundColor = theme.TextAreaTheme.ForegroundColor
			} else {
				params.ForegroundColor = theme.DefaultTextColor
			}
			params.LinkColor = theme.TextAreaTheme.LinkColor
			params.ScrollContainerImage = theme.TextAreaTheme.ScrollContainerImage
			params.ScrollContainerPadding = theme.TextAreaTheme.ScrollContainerPadding
			if theme.TextAreaTheme.Slider != nil {
				params.Slider = &SliderParams{
					TrackImage:      theme.TextAreaTheme.Slider.TrackImage,
					Orientation:     theme.TextAreaTheme.Slider.Orientation,
					TrackPadding:    theme.TextAreaTheme.Slider.TrackPadding,
					MinHandleSize:   theme.TextAreaTheme.Slider.MinHandleSize,
					FixedHandleSize: theme.TextAreaTheme.Slider.FixedHandleSize,
					TrackOffset:     theme.TextAreaTheme.Slider.TrackOffset,
					HandleImage:     theme.TextAreaTheme.Slider.HandleImage,
					PageSizeFunc:    theme.TextAreaTheme.Slider.PageSizeFunc,
				}
			}
			params.StripBBCode = theme.TextAreaTheme.StripBBCode
			params.TextPadding = theme.TextAreaTheme.TextPadding
			params.TextPosition = theme.TextAreaTheme.TextPosition
		}
	}

	// Set definedParam values
	if t.definedParams.ControlWidgetSpacing != nil {
		params.ControlWidgetSpacing = t.definedParams.ControlWidgetSpacing
	}
	if t.definedParams.Face != nil {
		params.Face = t.definedParams.Face
	}
	if t.definedParams.ForegroundColor != nil {
		params.ForegroundColor = t.definedParams.ForegroundColor
	}
	if t.definedParams.LinkColor != nil {
		params.LinkColor = t.definedParams.LinkColor
	}
	if t.definedParams.ScrollContainerImage != nil {
		params.ScrollContainerImage = t.definedParams.ScrollContainerImage
	}
	if t.definedParams.ScrollContainerPadding != nil {
		params.ScrollContainerPadding = t.definedParams.ScrollContainerPadding
	}
	if t.definedParams.Slider != nil {
		if params.Slider == nil {
			params.Slider = &SliderParams{}
		}
		if t.definedParams.Slider.FixedHandleSize != nil {
			params.Slider.FixedHandleSize = t.definedParams.Slider.FixedHandleSize
		}
		if t.definedParams.Slider.HandleImage != nil {
			params.Slider.HandleImage = t.definedParams.Slider.HandleImage
		}
		if t.definedParams.Slider.MinHandleSize != nil {
			params.Slider.MinHandleSize = t.definedParams.Slider.MinHandleSize
		}
		if t.definedParams.Slider.TrackImage != nil {
			params.Slider.TrackImage = t.definedParams.Slider.TrackImage
		}
		if t.definedParams.Slider.TrackOffset != nil {
			params.Slider.TrackOffset = t.definedParams.Slider.TrackOffset
		}
		if t.definedParams.Slider.TrackPadding != nil {
			params.Slider.TrackPadding = t.definedParams.Slider.TrackPadding
		}
		if t.definedParams.Slider.PageSizeFunc != nil {
			params.Slider.PageSizeFunc = t.definedParams.Slider.PageSizeFunc
		}
	}
	if t.definedParams.StripBBCode != nil {
		params.StripBBCode = t.definedParams.StripBBCode
	}
	if t.definedParams.TextPadding != nil {
		params.TextPadding = t.definedParams.TextPadding
	}
	if t.definedParams.TextPosition != nil {
		params.TextPosition = t.definedParams.TextPosition
	}
	// Set defaults

	if params.TextPadding == nil {
		params.TextPadding = &Insets{}
	}
	if params.TextPosition == nil {
		params.TextPosition = &TextPositioning{}
	}
	if params.ControlWidgetSpacing == nil {
		params.ControlWidgetSpacing = new(0)
	}
	if params.StripBBCode == nil {
		params.StripBBCode = new(false)
	}
	if params.ScrollContainerPadding == nil {
		params.ScrollContainerPadding = &Insets{}
	}

	t.computedParams = params
}

// Specify the Container options for the text area.
func (o TextAreaOptions) ContainerOpts(opts ...ContainerOpt) TextAreaOpt {
	return func(l *TextArea) {
		l.containerOpts = append(l.containerOpts, opts...)
	}
}

// Specify the images for the scroll container.
func (o TextAreaOptions) ScrollContainerImage(image *ScrollContainerImage) TextAreaOpt {
	return func(l *TextArea) {
		l.definedParams.ScrollContainerImage = image
	}
}

// Specify the padding for the scroll container.
func (o TextAreaOptions) ScrollContainerPadding(padding *Insets) TextAreaOpt {
	return func(l *TextArea) {
		l.definedParams.ScrollContainerPadding = padding
	}
}

// Specify the options for the scroll bars.
func (o TextAreaOptions) SliderParams(sliderParams *SliderParams) TextAreaOpt {
	return func(l *TextArea) {
		l.definedParams.Slider = sliderParams
	}
}

// Specify spacing between the text container and scrollbars.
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

// Set how vertical scrolling should be handled.
func (o TextAreaOptions) VerticalScrollMode(scrollMode ScrollMode) TextAreaOpt {
	return func(l *TextArea) {
		l.verticalScrollMode = scrollMode
	}
}

// Set how horizontal scrolling should be handled.
func (o TextAreaOptions) HorizontalScrollMode(scrollMode ScrollMode) TextAreaOpt {
	return func(l *TextArea) {
		l.horizontalScrollMode = scrollMode
	}
}

// Set the font face for this text area.
func (o TextAreaOptions) FontFace(f *text.Face) TextAreaOpt {
	return func(l *TextArea) {
		l.definedParams.Face = f
	}
}

// Set the default color for the text area.
func (o TextAreaOptions) FontColor(color color.Color) TextAreaOpt {
	return func(l *TextArea) {
		l.definedParams.ForegroundColor = color
	}
}

// Set how far from the edges of the textarea the text should be set.
func (o TextAreaOptions) TextPadding(i Insets) TextAreaOpt {
	return func(l *TextArea) {
		l.definedParams.TextPadding = &i
	}
}

// Set the positioning of the text within the text area.
func (o TextAreaOptions) TextPosition(textPosition TextPositioning) TextAreaOpt {
	return func(l *TextArea) {
		l.definedParams.TextPosition = &textPosition
	}
}

// Set the initial Text for the text area.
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

// This option tells the textarea object to process BBCodes.
//
// Currently the system supports the following BBCodes:
//   - color - [color=#FFFFFF] text [/color] - defines a color code for the enclosed text
//   - link - [link=id arg1:value1 ... argX:valueX] text [/link] - defines a clickable section of text,
//     that will trigger a callback.
func (o TextAreaOptions) ProcessBBCode(processBBCode bool) TextAreaOpt {
	return func(l *TextArea) {
		l.processBBCode = processBBCode
	}
}

// Set whether or not the text area should automatically strip out BBCodes from being displayed.
func (o TextAreaOptions) StripBBCode(stripBBCode bool) TextAreaOpt {
	return func(l *TextArea) {
		l.definedParams.StripBBCode = &stripBBCode
	}
}

// This option sets the idle and hover color for text that is wrapped in a
// [link][/link] bbcode.
//
// Note: this is only used if ProcessBBCode is true.
func (o TextAreaOptions) LinkColor(linkColor *TextLinkColor) TextAreaOpt {
	return func(t *TextArea) {
		t.definedParams.LinkColor = linkColor
	}
}

// Defines the handler to be called when a BBCode defined link is clicked.
//
// Note: this is only used if ProcessBBCode is true.
func (o TextAreaOptions) LinkClickedEvent(linkClickedFunc LinkHandlerFunc) TextAreaOpt {
	return func(l *TextArea) {
		l.linkClickedFunc = linkClickedFunc
	}
}

// Defines the handler to be called when the cursor enters a BBCode defined link.
//
// Note: this is only used if ProcessBBCode is true.
func (o TextAreaOptions) LinkCursorEnteredEvent(linkCursorEnteredFunc LinkHandlerFunc) TextAreaOpt {
	return func(l *TextArea) {
		l.linkCursorEnteredFunc = linkCursorEnteredFunc
	}
}

// Defines the handler to be called when the cursor enters a BBCode defined link.
//
// Note: this is only used if ProcessBBCode is true.
func (o TextAreaOptions) LinkCursorExitedEvent(linkCursorExitedFunc LinkHandlerFunc) TextAreaOpt {
	return func(l *TextArea) {
		l.linkCursorExitedFunc = linkCursorExitedFunc
	}
}

func (t *TextArea) GetWidget() *Widget {
	t.init.Do()
	return t.container.GetWidget()
}

func (t *TextArea) PreferredSize() (int, int) {
	t.init.Do()
	w, h := t.container.PreferredSize()

	if t.container.widget != nil && h < t.container.widget.MinHeight {
		h = t.container.widget.MinHeight
	}
	if t.container.widget != nil && w < t.container.widget.MinWidth {
		w = t.container.widget.MinWidth
	}
	return w, h
}

func (t *TextArea) SetLocation(rect img.Rectangle) {
	t.init.Do()
	t.container.SetLocation(rect)
}

func (t *TextArea) RequestRelayout() {
	t.init.Do()
	t.container.RequestRelayout()
}

func (t *TextArea) SetupInputLayer(layers *input.Layers) {
	t.init.Do()
	t.container.SetupInputLayer(layers)
}

// GetFocusers returns the scrollbars that take the focus.
func (t *TextArea) GetFocusers() []Focuser {
	t.init.Do()
	if t.pane == nil {
		return nil
	}
	return t.pane.GetFocusers()
}

func (t *TextArea) Render(screen *ebiten.Image) {
	t.init.Do()
	t.container.Render(screen)
}

func (t *TextArea) Update(updObj *UpdateObject) {
	t.init.Do()
	if t.pane != nil {
		t.pane.GetWidget().Disabled = t.container.GetWidget().Disabled
	}
	t.container.Update(updObj)
}

func (t *TextArea) createWidget() {
	t.container = NewContainer(
		append([]ContainerOpt{
			ContainerOpts.WidgetOpts(WidgetOpts.TrackHover(true)),
			ContainerOpts.Layout(NewGridLayout(GridLayoutOpts.Columns(1), GridLayoutOpts.Stretch([]bool{true}, []bool{true}))),
		}, t.containerOpts...,
		)...)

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
		TextOpts.LinkClickedHandler(t.linkClickedFunc),
		TextOpts.LinkCursorEnteredHandler(t.linkCursorEnteredFunc),
		TextOpts.LinkCursorExitedHandler(t.linkCursorExitedFunc),
	)

	viewOpts := []ScrollContainerOpt{
		ScrollContainerOpts.Image(t.computedParams.ScrollContainerImage),
		ScrollContainerOpts.Padding(t.computedParams.ScrollContainerPadding),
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

func (t *TextArea) PrependText(value string) {
	t.init.Do()
	t.SetText(firstLines(value+t.text.Label, t.maxLines))
}

func (t *TextArea) AppendText(value string) {
	t.init.Do()
	t.SetText(t.text.Label + value)
}

func (t *TextArea) SetText(value string) {
	t.init.Do()
	t.text.Label = lastLines(value, t.maxLines)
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
	case None, PositionAtEnd:
	}
}

func (t *TextArea) GetText() string {
	t.init.Do()
	return t.text.Label
}
