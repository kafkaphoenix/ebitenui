package widget

import (
	img "image"
	"image/color"
	"math"
	"runtime"
	"slices"
	"sort"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/ebitenui/ebitenui/event"
	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/input"
	"github.com/ebitenui/ebitenui/internal/jsUtil"
	"github.com/ebitenui/ebitenui/utilities/mobile"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/exp/textinput"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

// TextInputParams are a text input's look and behavior: its images, colors,
// padding, face, the repeat of held keys, secure text, how it submits, its
// scroll and caret, multiline and its scrollbar. A field left nil takes its
// theme's (Theme.TextInputTheme), then the default.
type TextInputParams struct {
	Image                *TextInputImage
	Color                *TextInputColor
	Padding              *Insets
	Face                 *text.Face
	RepeatDelay          *time.Duration
	RepeatInterval       *time.Duration
	Secure               *bool
	ClearOnSubmit        *bool
	IgnoreEmptySubmit    *bool
	AllowDuplicateSubmit *bool
	SubmitOnEnter        *bool
	ScrollSensitivity    *int
	CaretWidth           *int
	Multiline            *bool
	// Scrollbar is a multiline input's scrollbar, shown while its lines
	// overflow it: by default faint, in white.
	Scrollbar *SliderParams
}

// TextInput is a field of text typed while it has the focus: a line, or
// with Multiline several, edited by the keyboard and the editing commands,
// selected by the pointer, and submitted by Enter.
type TextInput struct {
	definedParams  TextInputParams
	computedParams TextInputParams

	ChangedEvent *event.Event
	SubmitEvent  *event.Event

	// The pointer and the left button on the input, as a button's
	// (textinput_states.go).
	PressedEvent       *event.Event
	ReleasedEvent      *event.Event
	ClickedEvent       *event.Event
	CursorEnteredEvent *event.Event
	CursorMovedEvent   *event.Event
	CursorExitedEvent  *event.Event

	inputText       string
	validationFunc  TextInputValidationFunc
	placeholderText string
	mobileInputMode mobile.InputMode

	widgetOpts     []Opt
	init           *MultiOnce
	commandToFunc  map[textInputControlCommand]textInputCommandFunc
	widget         *Widget
	caret          *Caret
	text           *Text
	renderBuf      *image.MaskedRenderBuffer
	mask           *image.NineSlice
	cursorPosition int
	// The editing command held, what it runs, and the updates since it last
	// ran; repeating once the repeat delay is over.
	heldInput    input.Command
	heldCommand  textInputControlCommand
	heldUpdates  int
	repeating    bool
	scrollOffset int
	wrap         wrap // a multiline input's text in lines
	// A multiline input's lines, in a scroll pane over its text area; the
	// caret and the text it last scrolled to; a press begun on its
	// scrollbar, which places no caret.
	pane                  *ScrollPane
	lines                 *textInputLines
	followed              textInputFollow
	barPress              bool
	lastInputText         string
	previousSubmittedText *string
	dragStartIndex        int
	wordSelected          bool // a double click's word, kept while the button is held
	hover                 hoverState
	pressing              bool // the left button pressed on the input

	tabOrder int
	focused  bool
	focusMap map[FocusDirection]Focuser

	ime              bool // text through the platform's text input; see TextInputOptions.IME
	composer         textinput.Composer
	composition      string        // the IME's text being composed, shown at the caret
	compositionCaret int           // the IME's caret within composition, in bytes
	caretRect        img.Rectangle // the caret as last drawn, where the IME puts its window
	shownFor         shownKey      // what shownText was made from
	shownText        string        // the text as drawn
}

// TextInputOpt is an option of NewTextInput: it configures the input.
type TextInputOpt func(t *TextInput)

// TextInputOptions is the type of TextInputOpts, whose methods are the
// options of NewTextInput.
type TextInputOptions struct {
}

// TextInputChangedEventArgs are the arguments of a text input's
// ChangedEvent and SubmitEvent: the input and its text.
type TextInputChangedEventArgs struct {
	TextInput *TextInput
	InputText string
}

// TextInputChangedHandlerFunc is a function told of a text input's text
// changed or submitted (TextInputOpts.ChangedHandler,
// TextInputOpts.SubmitHandler).
type TextInputChangedHandlerFunc func(args *TextInputChangedEventArgs)

// TextInputImage is a text input's image for each state (see
// TextInput's stateImage): Idle, Disabled, Hover while hovered or
// focused, Pressed while the left button pressed on it is held, and
// PressedHover and PressedDisabled for both; a state without one shows
// Idle.
type TextInputImage struct {
	Idle     *image.NineSlice
	Disabled *image.NineSlice
	// Highlight defaults to image.NewNineSliceColor(color.NRGBA{6, 67, 161, 100}).
	Highlight *image.NineSlice

	Hover           *image.NineSlice
	Pressed         *image.NineSlice
	PressedHover    *image.NineSlice
	PressedDisabled *image.NineSlice
}

// TextInputColor is a text input's colors: its text Idle, Disabled, also
// for the placeholder, Hover while hovered and Pressed while the left
// button pressed on it is held; its caret's.
type TextInputColor struct {
	Idle          color.Color
	Disabled      color.Color
	Caret         color.Color
	DisabledCaret color.Color
	Hover         color.Color
	Pressed       color.Color
}

// TextInputValidationFunc checks the text an edit would make: it returns
// true to take it, or false and a replacement to take in its place, or
// false and nil to refuse the edit.
type TextInputValidationFunc func(newInputText string) (bool, *string)

type textInputControlCommand int

type textInputCommandFunc func()

// TextInputOpts holds the options of NewTextInput.
var TextInputOpts TextInputOptions

const (
	textInputGoLeft = textInputControlCommand(iota + 1)
	textInputGoRight
	textInputGoStart
	textInputGoEnd
	textInputBackspace
	textInputDelete
	textInputEnter
	textInputEscape
	textInputGoUp
	textInputGoDown
)

// textInputKeys are the editing commands (input.CommandTextLeft...) and
// what each runs, in the order they are looked for when several are held.
var textInputKeys = [...]struct {
	command input.Command
	cmd     textInputControlCommand
}{
	{input.CommandTextLeft, textInputGoLeft},
	{input.CommandTextRight, textInputGoRight},
	{input.CommandTextStart, textInputGoStart},
	{input.CommandTextEnd, textInputGoEnd},
	{input.CommandTextBackspace, textInputBackspace},
	{input.CommandTextDelete, textInputDelete},
	{input.CommandTextSubmit, textInputEnter},
	{input.CommandTextDeselect, textInputEscape},
	{input.CommandTextUp, textInputGoUp},
	{input.CommandTextDown, textInputGoDown},
}

// NewTextInput makes a text input with the given options. Its look comes
// from its options, then its UI's theme; Validate panics if it has no face
// or idle text color.
func NewTextInput(opts ...TextInputOpt) *TextInput {
	t := &TextInput{
		ChangedEvent:       &event.Event{},
		SubmitEvent:        &event.Event{},
		PressedEvent:       &event.Event{},
		ReleasedEvent:      &event.Event{},
		ClickedEvent:       &event.Event{},
		CursorEnteredEvent: &event.Event{},
		CursorMovedEvent:   &event.Event{},
		CursorExitedEvent:  &event.Event{},

		init:          &MultiOnce{},
		commandToFunc: map[textInputControlCommand]textInputCommandFunc{},
		renderBuf:     image.NewMaskedRenderBuffer(),

		mobileInputMode: mobile.TEXT,
		focusMap:        make(map[FocusDirection]Focuser),
		dragStartIndex:  -1,
	}

	t.commandToFunc[textInputGoLeft] = t.selectingMove(t.CursorMoveLeft, true)
	t.commandToFunc[textInputGoRight] = t.selectingMove(t.CursorMoveRight, false)
	t.commandToFunc[textInputGoStart] = t.selectingMove(t.CursorMoveStart, true)
	t.commandToFunc[textInputGoEnd] = t.selectingMove(t.CursorMoveEnd, false)
	t.commandToFunc[textInputBackspace] = t.Backspace
	t.commandToFunc[textInputDelete] = t.Delete
	t.commandToFunc[textInputEnter] = t.submitWithEnter
	t.commandToFunc[textInputEscape] = t.DeselectText
	t.commandToFunc[textInputGoUp] = t.selectingMove(t.moveUp, true)
	t.commandToFunc[textInputGoDown] = t.selectingMove(t.moveDown, false)

	t.init.Append(t.createWidget)

	for _, o := range opts {
		o(t)
	}
	if t.ime {
		t.initIME()
	}

	return t
}

// Validate takes the input's look and behavior from its options, its theme
// and the defaults, and builds it; it panics if it has no face or idle text
// color.
func (t *TextInput) Validate() {
	t.init.Do()
	t.populateComputedParams()

	if t.computedParams.Face == nil {
		panic("TextInput: Font Face is required.")
	}
	if t.computedParams.Color.Idle == nil {
		panic("TextInput: Color.Idle is required.")
	}

	t.initWidget()
}

// earlyParams computes the input's params from its options and the theme
// that reaches it, if it isn't validated yet, as before it joins a UI.
func (t *TextInput) earlyParams() {
	if t.computedParams.Padding == nil {
		t.populateComputedParams()
	}
}

func (t *TextInput) populateComputedParams() {
	var themed TextInputParams
	var face *text.Face
	if theme := t.GetWidget().GetTheme(); theme != nil {
		face = theme.DefaultFace
		if theme.TextInputTheme != nil {
			themed = *theme.TextInputTheme
		}
	}
	d := t.definedParams
	params := TextInputParams{
		Image:                d.Image.over(themed.Image.over(&TextInputImage{})),
		Color:                d.Color.over(themed.Color.over(&TextInputColor{})),
		Padding:              first(d.Padding, themed.Padding, &Insets{}),
		Face:                 first(d.Face, themed.Face, face),
		RepeatDelay:          first(d.RepeatDelay, themed.RepeatDelay, new(300*time.Millisecond)),
		RepeatInterval:       first(d.RepeatInterval, themed.RepeatInterval, new(35*time.Millisecond)),
		Secure:               first(d.Secure, themed.Secure, new(false)),
		ClearOnSubmit:        first(d.ClearOnSubmit, themed.ClearOnSubmit, new(false)),
		IgnoreEmptySubmit:    first(d.IgnoreEmptySubmit, themed.IgnoreEmptySubmit, new(false)),
		AllowDuplicateSubmit: first(d.AllowDuplicateSubmit, themed.AllowDuplicateSubmit, new(false)),
		SubmitOnEnter:        first(d.SubmitOnEnter, themed.SubmitOnEnter, new(true)),
		ScrollSensitivity:    first(d.ScrollSensitivity, themed.ScrollSensitivity, new(15)),
		CaretWidth:           first(d.CaretWidth, themed.CaretWidth, new(2)),
		Multiline:            first(d.Multiline, themed.Multiline),
		Scrollbar:            d.Scrollbar.over(themed.Scrollbar.over(defaultScrollbar())),
	}
	params.Image.Highlight = first(params.Image.Highlight, image.NewNineSliceColor(color.NRGBA{6, 67, 161, 100}))
	params.Color.Caret = first(params.Color.Caret, params.Color.Idle)
	t.computedParams = params
}

// WidgetOpts sets the options of the input's widget.
func (o TextInputOptions) WidgetOpts(opts ...Opt) TextInputOpt {
	return func(t *TextInput) {
		t.widgetOpts = append(t.widgetOpts, opts...)
	}
}

// ChangedHandler sets a function told of the input's text changed
// (ChangedEvent).
func (o TextInputOptions) ChangedHandler(f TextInputChangedHandlerFunc) TextInputOpt {
	return func(t *TextInput) {
		t.ChangedEvent.AddHandler(event.WrapHandler(f))
	}
}

// SubmitHandler sets a function told of the input's text submitted, by
// Enter or Submit (SubmitEvent).
func (o TextInputOptions) SubmitHandler(f TextInputChangedHandlerFunc) TextInputOpt {
	return func(t *TextInput) {
		t.SubmitEvent.AddHandler(event.WrapHandler(f))
	}
}

// ClearOnSubmit sets whether a submit empties the input.
func (o TextInputOptions) ClearOnSubmit(clearOnSubmit bool) TextInputOpt {
	return func(t *TextInput) {
		t.definedParams.ClearOnSubmit = &clearOnSubmit
	}
}

// IgnoreEmptySubmit sets whether submitting an empty input tells nothing.
func (o TextInputOptions) IgnoreEmptySubmit(ignoreEmptySubmit bool) TextInputOpt {
	return func(t *TextInput) {
		t.definedParams.IgnoreEmptySubmit = &ignoreEmptySubmit
	}
}

// AllowDuplicateSubmit sets whether submitting the text submitted last
// tells of it again; by default it doesn't.
func (o TextInputOptions) AllowDuplicateSubmit(allowDuplicateSubmit bool) TextInputOpt {
	return func(t *TextInput) {
		t.definedParams.AllowDuplicateSubmit = &allowDuplicateSubmit
	}
}

// Image sets the input's images for each of its states.
func (o TextInputOptions) Image(i *TextInputImage) TextInputOpt {
	return func(t *TextInput) {
		t.definedParams.Image = i
	}
}

// Color sets the colors of the input's text and caret; Idle is required,
// here or by the theme.
func (o TextInputOptions) Color(c *TextInputColor) TextInputOpt {
	return func(t *TextInput) {
		t.definedParams.Color = c
	}
}

// Padding sets the room between the input's edges and its text.
func (o TextInputOptions) Padding(i *Insets) TextInputOpt {
	return func(t *TextInput) {
		t.definedParams.Padding = i
	}
}

// Face sets the face of the input's text; it is required, here or by the
// theme.
func (o TextInputOptions) Face(f *text.Face) TextInputOpt {
	return func(t *TextInput) {
		t.definedParams.Face = f
	}
}

// RepeatInterval sets how often an editing command held repeats, once its
// repeat delay is over; 35 ms by default.
func (o TextInputOptions) RepeatInterval(i time.Duration) TextInputOpt {
	return func(t *TextInput) {
		t.definedParams.RepeatInterval = &i
	}
}

// Validation sets the function checking each edit of the text before it is
// taken.
func (o TextInputOptions) Validation(f TextInputValidationFunc) TextInputOpt {
	return func(t *TextInput) {
		t.validationFunc = f
	}
}

// Placeholder sets the text shown, in the disabled color, while the input
// is empty.
func (o TextInputOptions) Placeholder(s string) TextInputOpt {
	return func(t *TextInput) {
		t.placeholderText = s
	}
}

// Secure sets whether the input shows its text as asterisks, as for a
// password.
func (o TextInputOptions) Secure(b bool) TextInputOpt {
	return func(t *TextInput) {
		t.definedParams.Secure = &b
	}
}

// CaretWidth sets the width of the input's caret in pixels; 2 by default.
func (o TextInputOptions) CaretWidth(caretWidth int) TextInputOpt {
	return func(t *TextInput) {
		t.definedParams.CaretWidth = &caretWidth
	}
}

// TabOrder sets the input's place in the focus order; below 0 it takes no
// focus.
func (o TextInputOptions) TabOrder(to int) TextInputOpt {
	return func(t *TextInput) {
		t.tabOrder = to
	}
}

// SubmitOnEnter sets whether Enter, the TextSubmit command, submits the
// input; it does by default. In a multiline input it starts a new line.
func (o TextInputOptions) SubmitOnEnter(submitOnEnter bool) TextInputOpt {
	return func(t *TextInput) {
		t.definedParams.SubmitOnEnter = &submitOnEnter
	}
}

// MobileInputMode sets the keyboard a mobile browser shows for the input.
//
// https://css-tricks.com/everything-you-ever-wanted-to-know-about-inputmode
func (o TextInputOptions) MobileInputMode(mobileInputMode mobile.InputMode) TextInputOpt {
	return func(t *TextInput) {
		t.mobileInputMode = mobileInputMode
	}
}

// ScrollSensitivity sets how near the input's edge, in pixels, the pointer
// selecting must be to scroll its text that way; 15 by default.
func (o TextInputOptions) ScrollSensitivity(scrollSensitivity int) TextInputOpt {
	return func(t *TextInput) {
		t.definedParams.ScrollSensitivity = &scrollSensitivity
	}
}

/*********** End of Configuration *****************/

// GetWidget returns the input's widget.
func (t *TextInput) GetWidget() *Widget {
	t.init.Do()
	return t.widget
}

// SetLocation places the input in rect.
func (t *TextInput) SetLocation(rect img.Rectangle) {
	t.init.Do()
	t.widget.Rect = rect
}

// PreferredSize is 50 pixels wide and as tall as a line and the padding, at
// least its widget's minimum size.
func (t *TextInput) PreferredSize() (int, int) {
	t.init.Do()
	t.earlyParams()
	_, h := t.caret.PreferredSize()
	h = h + t.computedParams.Padding.Top + t.computedParams.Padding.Bottom
	return t.widget.atLeastMin(50, h)
}

// Render draws the input's image for its state, its text, selection and
// placeholder, and its caret while it has the focus.
func (t *TextInput) Render(screen *ebiten.Image) {
	t.init.Do()

	t.widget.Render(screen)

	t.renderImage(screen)
	if t.pane != nil {
		t.placePane()
		t.followCaret()
		t.pane.Render(screen)
		return
	}
	t.renderTextAndCaret(screen)
}

// Update runs the editing commands and types the keys pressed while the
// input has the focus, selects by the pointer, and tells of the text
// changed (ChangedEvent).
func (t *TextInput) Update(updObj *UpdateObject) {
	t.init.Do()
	t.handleInput()

	defer func() {
		t.lastInputText = t.inputText
	}()

	if t.inputText != t.lastInputText {
		event.FireNew(t.ChangedEvent, t.GetWidget().Queue(), TextInputChangedEventArgs{
			TextInput: t,
			InputText: t.inputText,
		})
	}

	t.widget.Update(updObj)
	t.tellHover(t.widget.cursorOffset()) // enabled or disabled under the pointer
	if t.pane != nil {
		t.placePane()
		t.pane.Update(updObj)
	}
	if t.text != nil {
		t.text.Update(updObj)
	}
	if t.caret != nil && t.focused { // drawn only while focused, and reset as the focus comes
		t.caret.Update(updObj)
	}
}

// handleInput does what the keys and the pointer ask this update: a held
// command key's command, as the key goes down and then repeating; the
// text typed; a command key going down; the pointer placing the caret or
// selecting text.
func (t *TextInput) handleInput() {
	if !t.focused {
		t.dragStartIndex = -1
		t.heldCommand = 0
		return
	}
	if t.heldCommand != 0 {
		if t.widget.Input().CommandPressed(t.heldInput) {
			t.repeatHeldCommand()
			return
		}
		t.heldCommand = 0
	}

	if t.ime {
		if t.updateIME() {
			return
		}
	} else if chars := t.widget.Input().Chars(); len(chars) > 0 {
		if !t.widget.Input().KeyPressed(ebiten.KeyControl) { // either Control key: typed with it, a shortcut's, not text
			if !t.widget.IsDisabled() {
				t.Insert(string(chars)) // in place of the selection
			}
			t.caret.ResetBlinking()
			return
		}
		t.DeselectText()
		return
	}

	for _, k := range textInputKeys {
		if t.widget.Input().CommandPressed(k.command) {
			t.heldInput, t.heldCommand, t.heldUpdates, t.repeating = k.command, k.cmd, 0, false
			t.runCommand(k.cmd)
			return
		}
	}

	t.handlePointer()
}

// repeatHeldCommand runs the held key's command again once the key has
// been held the repeat delay, and then every repeat interval, counted in
// updates.
func (t *TextInput) repeatHeldCommand() {
	t.heldUpdates++
	wait := *t.computedParams.RepeatDelay
	if t.repeating {
		wait = *t.computedParams.RepeatInterval
	}
	if t.heldUpdates >= updatesIn(wait) {
		t.heldUpdates, t.repeating = 0, true
		t.runCommand(t.heldCommand)
	}
}

// runCommand ends a composition in progress and runs a command.
func (t *TextInput) runCommand(cmd textInputControlCommand) {
	t.endIME(true)
	t.commandToFunc[cmd]()
}

// handlePointer places the caret where the left button goes down and
// selects text as it drags, scrolling the text at the input's edges. It
// works out where the pointer points only while the button acts.
func (t *TextInput) handlePointer() {
	layer := t.widget.EffectiveInputLayer()
	justPressed := t.widget.Input().MouseButtonJustPressedLayer(ebiten.MouseButtonLeft, layer)
	pressed := t.widget.Input().MouseButtonPressed(ebiten.MouseButtonLeft)
	released := t.widget.Input().MouseButtonJustReleasedLayer(ebiten.MouseButtonLeft, layer)
	if justPressed {
		t.barPress = t.onScrollbar()
	}
	if t.barPress { // the scrollbar's: it scrolls
		t.barPress = pressed
		return
	}

	if justPressed || pressed || released {
		x, curIdx := t.pointerIndex()
		if justPressed {
			t.endIME(true)
			t.press(curIdx)
		} else if pressed && !t.wordSelected {
			t.dragTo(x, curIdx)
		}

		if released {
			if t.wordSelected {
				t.wordSelected = false
			} else {
				t.cursorPosition = curIdx
				if t.dragStartIndex == curIdx {
					t.dragStartIndex = -1
				}
			}
			t.caret.ResetBlinking()
		}
	}

	if runtime.GOOS == jsUtil.JS && runtime.GOARCH == jsUtil.WASM {
		dragStartDraw := min(t.cursorPosition, t.dragStartIndex)
		dragEndDraw := max(t.cursorPosition, t.dragStartIndex)
		jsUtil.SetCursorPosition(dragStartDraw, dragEndDraw)
	}
}

// press places the caret at index, where the left button goes down: with
// the TextSelect command held, Shift by default, it selects from the caret
// there; as the second press of a
// double click (DoubleClick), it selects the word there.
func (t *TextInput) press(index int) {
	x, y := t.widget.Input().CursorPosition()
	switch {
	case t.widget.Input().CommandPressed(input.CommandTextSelect):
		if t.dragStartIndex == -1 {
			t.dragStartIndex = t.cursorPosition
		}
		t.cursorPosition = index
	case t.widget.pairs(ebiten.MouseButtonLeft, img.Pt(x, y), t.widget.Input().TouchCount() > 0):
		t.dragStartIndex, t.cursorPosition = wordBounds([]rune(t.inputText), index)
		t.wordSelected = true
	default:
		t.dragStartIndex = index
		t.cursorPosition = index
	}
}

// selectingMove returns a command that runs move, selecting as it moves
// while the TextSelect command is held.
func (t *TextInput) selectingMove(move func(), towardStart bool) textInputCommandFunc {
	return func() {
		t.moveCursor(move, towardStart, t.widget.Input().CommandPressed(input.CommandTextSelect))
	}
}

// moveCursor runs move, extending the selection if extend is set.
// Otherwise it ends a selection with the caret at its start, moving toward
// the start, or at its end, and only without one runs move.
func (t *TextInput) moveCursor(move func(), towardStart bool, extend bool) {
	if extend {
		if t.dragStartIndex == -1 {
			t.dragStartIndex = t.cursorPosition
		}
		move()
		return
	}
	if t.dragStartIndex != -1 && t.dragStartIndex != t.cursorPosition {
		edge := max(t.dragStartIndex, t.cursorPosition)
		if towardStart {
			edge = min(t.dragStartIndex, t.cursorPosition)
		}
		t.DeselectText()
		t.cursorPosition = edge
		t.caret.ResetBlinking()
		return
	}
	t.DeselectText()
	move()
}

// wordBounds returns the start and end of the word at index. Runs of spaces
// and of punctuation count as words.
func wordBounds(runes []rune, index int) (int, int) {
	if len(runes) == 0 {
		return 0, 0
	}
	index = min(max(index, 0), len(runes))
	if index == len(runes) {
		index--
	}
	class := runeClass(runes[index])
	start, end := index, index+1
	for start > 0 && runeClass(runes[start-1]) == class {
		start--
	}
	for end < len(runes) && runeClass(runes[end]) == class {
		end++
	}
	return start, end
}

func runeClass(r rune) int {
	switch {
	case unicode.IsLetter(r), unicode.IsDigit(r), r == '_':
		return 0
	case unicode.IsSpace(r):
		return 1
	default:
		return 2
	}
}

// dragTo moves the caret to idx as the button drags, selecting from where
// the drag began, and scrolls the text a pixel when x, the pointer, nears
// an edge the text runs past.
func (t *TextInput) dragTo(x, idx int) {
	if t.dragStartIndex == -1 {
		t.dragStartIndex = idx
	}
	t.cursorPosition = idx
	if t.multiline() {
		return
	}
	tr := t.computedParams.Padding.Apply(t.widget.Rect)
	textSize := tr.Dx() - fontAdvanceAt(t.inputText, utf8.RuneCountInString(t.inputText), t.computedParams.Face)
	if t.scrollOffset < 0 && x < t.widget.Rect.Min.X+*t.computedParams.ScrollSensitivity {
		t.scrollOffset = min(0, t.scrollOffset+1)
	} else if t.scrollOffset > textSize && x > t.widget.Rect.Max.X-*t.computedParams.ScrollSensitivity {
		t.scrollOffset = max(t.scrollOffset-1, textSize)
	}
}

// pointerIndex returns the pointer's x, held within the text's area, and
// where in the text it points, the nearest place between two letters: in
// a one-line input, at that x wherever the pointer is, left of the input
// the first letter shown, the text scrolling on toward its start, and
// right of it the last; in a multi-line one, in it, and outside the start
// above it and the end below it.
func (t *TextInput) pointerIndex() (x, idx int) {
	x, y := t.widget.Input().CursorPosition()
	p := img.Point{x, y}
	tr := t.computedParams.Padding.Apply(t.widget.Rect)
	if t.lines != nil { // the lines, where the pane scrolls them
		tr = t.lines.widget.Rect
	}
	x = min(max(x, tr.Min.X), tr.Max.X)
	switch {
	case !t.multiline():
		idx = fontStringIndex([]rune(t.inputText), t.computedParams.Face, x-t.scrollOffset-tr.Min.X)
	case t.widget.In(p.X, p.Y):
		idx = t.lineIndex(x, y, tr)
	case y < tr.Min.Y:
		idx = 0
	default:
		idx = utf8.RuneCountInString(t.inputText)
	}
	return x, idx
}

// Insert puts c in at the caret, in place of the selection, as the
// validation function has it (see edit).
func (t *TextInput) Insert(c string) {
	t.init.Do()
	runes, at := []rune(t.inputText), t.cursorPosition
	if t.dragStartIndex != -1 {
		start, end := t.selection()
		runes, at = slices.Concat(runes[:start], runes[end:]), start
	}
	if t.edit(string(insertChars(runes, []rune(c), at)), at+utf8.RuneCountInString(c)) {
		t.dragStartIndex = -1
	}
	t.caret.ResetBlinking()
}

// edit makes s the text, the caret before rune cursor, as the validation
// function has it: refused, nothing changes and edit reports false;
// replaced, the replacement is the text, the caret before what followed
// it in s where the replacement still ends so, else where it was, within
// the text.
func (t *TextInput) edit(s string, cursor int) bool {
	if t.validationFunc != nil {
		if ok, replacement := t.validationFunc(s); !ok {
			if replacement == nil {
				return false
			}
			after := string([]rune(s)[cursor:])
			s = *replacement
			n := utf8.RuneCountInString(s)
			if strings.HasSuffix(s, after) {
				cursor = n - utf8.RuneCountInString(after)
			}
			cursor = min(cursor, n)
		}
	}
	t.inputText, t.cursorPosition = s, cursor
	return true
}

// selection returns the runes selected, from start to end.
func (t *TextInput) selection() (start, end int) {
	return min(t.dragStartIndex, t.cursorPosition), max(t.dragStartIndex, t.cursorPosition)
}

// CursorMoveLeft moves the caret a character to the left.
func (t *TextInput) CursorMoveLeft() {
	t.init.Do()
	if t.cursorPosition > 0 {
		t.cursorPosition--
	}
	t.caret.ResetBlinking()
}

// CursorMoveRight moves the caret a character to the right.
func (t *TextInput) CursorMoveRight() {
	t.init.Do()
	if t.cursorPosition < len([]rune(t.inputText)) {
		t.cursorPosition++
	}
	t.caret.ResetBlinking()
}

// CursorMoveStart moves the caret to the start of the text, or of its
// line in a multiline input.
func (t *TextInput) CursorMoveStart() {
	t.init.Do()
	if t.multiline() {
		t.cursorPosition, _ = t.lineEnds()
	} else {
		t.cursorPosition = 0
	}
	t.caret.ResetBlinking()
}

// CursorMoveEnd moves the caret to the end of the text, or of its line in
// a multiline input.
func (t *TextInput) CursorMoveEnd() {
	t.init.Do()
	if t.multiline() {
		_, t.cursorPosition = t.lineEnds()
	} else {
		t.cursorPosition = len([]rune(t.inputText))
	}
	t.caret.ResetBlinking()
}

// CursorPosition returns where the caret is: before which character of the
// text, counted from 0.
func (t *TextInput) CursorPosition() int {
	t.init.Do()
	return t.cursorPosition
}

// SetCursorPosition puts the caret before character i of the text, within
// it, as a click there does: the IME's composition committed first, and
// the selection taken away.
func (t *TextInput) SetCursorPosition(i int) {
	t.Select(i, i)
}

// Select selects the characters of the text from start to end, counted
// from 0 and kept within it, the caret at end, as a drag from start to end
// does: the IME's composition committed first. With start equal to end it
// selects nothing and puts the caret there.
func (t *TextInput) Select(start, end int) {
	t.init.Do()
	t.endIME(true)
	n := utf8.RuneCountInString(t.inputText)
	t.selectRunes(min(max(start, 0), n), min(max(end, 0), n))
}

// selectRunes selects the characters from start to end, both within the
// text, the caret at end.
func (t *TextInput) selectRunes(start, end int) {
	t.dragStartIndex = -1
	if start != end {
		t.dragStartIndex = start
	}
	t.cursorPosition = end
	t.caret.ResetBlinking()
	if runtime.GOOS == jsUtil.JS && runtime.GOARCH == jsUtil.WASM {
		jsUtil.SetCursorPosition(min(start, end), max(start, end))
	}
}

// Backspace deletes the selection, or else the character before the caret;
// a disabled input changes nothing.
func (t *TextInput) Backspace() {
	t.init.Do()
	if !t.widget.IsDisabled() {
		if t.dragStartIndex != -1 {
			t.DeleteSelectedText()
		} else if t.cursorPosition > 0 {
			t.edit(string(removeChar([]rune(t.inputText), t.cursorPosition-1)), t.cursorPosition-1)
		}
	}
	t.DeselectText()
	t.caret.ResetBlinking()
}

// Delete deletes the selection, or else the character after the caret; a
// disabled input changes nothing.
func (t *TextInput) Delete() {
	t.init.Do()
	if !t.widget.IsDisabled() {
		if t.dragStartIndex != -1 {
			t.DeleteSelectedText()
		} else if t.cursorPosition < len([]rune(t.inputText)) {
			t.edit(string(removeChar([]rune(t.inputText), t.cursorPosition)), t.cursorPosition)
		}
	}
	t.DeselectText()
	t.caret.ResetBlinking()
}

func (t *TextInput) submitWithEnter() {
	if t.multiline() {
		if !t.widget.IsDisabled() {
			t.Insert("\n")
		}
		return
	}
	if *t.computedParams.SubmitOnEnter {
		t.Submit()
	}
}

// Submit tells of the input's text submitted (SubmitEvent), unless it is
// empty and IgnoreEmptySubmit, or the text submitted last and not
// AllowDuplicateSubmit; then empties the input with ClearOnSubmit, and
// deselects.
func (t *TextInput) Submit() {
	t.init.Do()
	t.earlyParams()
	if !*t.computedParams.IgnoreEmptySubmit || len(t.inputText) > 0 {
		if *t.computedParams.AllowDuplicateSubmit || t.previousSubmittedText == nil || t.inputText != *t.previousSubmittedText {
			event.FireNew(t.SubmitEvent, t.GetWidget().Queue(), TextInputChangedEventArgs{
				TextInput: t,
				InputText: t.inputText,
			})
			previousText := t.inputText
			t.previousSubmittedText = &previousText
		}
	}
	if *t.computedParams.ClearOnSubmit {
		t.cursorPosition = 0
		t.inputText = ""
		t.caret.ResetBlinking()
	}

	t.DeselectText()
}

// SelectedText returns the text selected, or "".
func (t *TextInput) SelectedText() string {
	t.init.Do()
	if t.dragStartIndex != -1 {
		start := min(t.dragStartIndex, t.cursorPosition)
		end := max(t.dragStartIndex, t.cursorPosition)

		runes := []rune(t.inputText)
		return string(runes[start:end])
	}
	return ""
}

// DeselectText takes away the selection, leaving the text.
func (t *TextInput) DeselectText() {
	t.dragStartIndex = -1
}

// SelectAll selects the whole text, the caret at its end, past every line,
// as Select does: the IME's composition committed first.
func (t *TextInput) SelectAll() {
	t.init.Do()
	t.endIME(true)
	t.selectRunes(0, utf8.RuneCountInString(t.inputText))
}

// DeleteSelectedText deletes the selection, as the validation function
// has it (see edit): refused, the selection stays.
func (t *TextInput) DeleteSelectedText() {
	if t.dragStartIndex != -1 {
		start, end := t.selection()
		runes := []rune(t.inputText)
		if t.edit(string(slices.Concat(runes[:start], runes[end:])), start) {
			t.dragStartIndex = -1
		}
		t.caret.ResetBlinking()
	}
}

func insertChars(r []rune, c []rune, pos int) []rune {
	res := make([]rune, len(r)+len(c))
	copy(res, r[:pos])
	copy(res[pos:], c)
	copy(res[pos+len(c):], r[pos:])
	return res
}

func removeChar(r []rune, pos int) []rune {
	res := make([]rune, len(r)-1)
	copy(res, r[:pos])
	copy(res[pos:], r[pos+1:])
	return res
}

func (t *TextInput) renderImage(screen *ebiten.Image) {
	if t.computedParams.Image != nil && t.computedParams.Image.Idle != nil {
		i := t.stateImage()
		rect := t.widget.Rect
		i.Draw(screen, rect.Dx(), rect.Dy(), func(opts *ebiten.DrawImageOptions) {
			opts.GeoM.Translate(float64(rect.Min.X), float64(rect.Min.Y))
		})
	}
}

func (t *TextInput) renderTextAndCaret(screen *ebiten.Image) {
	t.renderBuf.DrawIn(screen, t.computedParams.Padding.Apply(t.widget.Rect),
		func(buf *ebiten.Image) {
			t.drawTextAndCaret(buf)
		},
		func(buf *ebiten.Image) {
			rect := t.widget.Rect
			t.mask.Draw(buf, rect.Dx()-t.computedParams.Padding.Left-t.computedParams.Padding.Right, rect.Dy()-t.computedParams.Padding.Top-t.computedParams.Padding.Bottom,
				func(opts *ebiten.DrawImageOptions) {
					opts.GeoM.Translate(float64(rect.Min.X+t.computedParams.Padding.Left), float64(rect.Min.Y+t.computedParams.Padding.Top))
					opts.Blend = ebiten.BlendCopy
				})
		})
}

// drawTextAndCaret draws a single-line input's text and caret; a multiline
// input's lines draw in its pane.
func (t *TextInput) drawTextAndCaret(screen *ebiten.Image) {
	rect := t.widget.Rect
	tr := rect
	tr = tr.Add(img.Point{t.computedParams.Padding.Left, t.computedParams.Padding.Top})

	inputStr := t.shown()

	cx := 0
	if t.focused {
		cx = fontAdvanceAt(inputStr, t.shownCaret(), t.computedParams.Face)

		dx := tr.Min.X + t.scrollOffset + cx + t.caret.Width + t.computedParams.Padding.Right - rect.Max.X
		if dx > 0 {
			t.scrollOffset -= dx
		}

		dx = tr.Min.X + t.scrollOffset + cx - t.computedParams.Padding.Left - rect.Min.X
		if dx < 0 {
			t.scrollOffset -= dx
		}
		if t.dragStartIndex != -1 {
			dragXStart := fontAdvanceAt(inputStr, t.dragStartIndex, t.computedParams.Face)

			dragStartDraw := min(dragXStart, cx)
			dragEndDraw := max(dragXStart, cx)

			// Change the Dx and the tr.Min.X based on selection
			t.computedParams.Image.Highlight.Draw(screen, dragEndDraw-dragStartDraw, tr.Dy(),
				func(opts *ebiten.DrawImageOptions) {
					opts.GeoM.Translate(float64(tr.Min.X+dragStartDraw+t.scrollOffset), float64(tr.Min.Y))
				})
		}
		if t.composition != "" {
			start := fontAdvanceAt(inputStr, t.cursorPosition, t.computedParams.Face)
			end := fontAdvanceAt(inputStr, t.cursorPosition+utf8.RuneCountInString(t.composition), t.computedParams.Face)
			t.computedParams.Image.Highlight.Draw(screen, end-start, tr.Dy(),
				func(opts *ebiten.DrawImageOptions) {
					opts.GeoM.Translate(float64(tr.Min.X+start+t.scrollOffset), float64(tr.Min.Y))
				})
		}
	}
	tr = tr.Add(img.Point{t.scrollOffset, 0})

	t.text.SetLocation(tr)
	if len([]rune(t.inputText)) > 0 {
		t.text.Label = inputStr
	} else {
		t.text.Label = t.placeholderText
	}
	t.setTextColor()
	t.text.Render(screen)

	if t.focused {
		t.setCaretColor()

		tr = tr.Add(img.Point{cx, 0})
		t.caret.SetLocation(tr)
		t.caretRect = img.Rect(tr.Min.X, tr.Min.Y, tr.Min.X+max(1, t.caret.Width), tr.Min.Y+t.caret.Height)

		t.caret.Render(screen)
	}
}

// setTextColor colors the text for the input's state: Disabled while
// disabled or empty, showing the placeholder, otherwise Pressed, Hover or
// Idle.
func (t *TextInput) setTextColor() {
	c := t.computedParams.Color
	switch {
	case t.widget.IsDisabled():
		t.text.SetColor(first(c.Disabled, c.Idle))
	case t.inputText == "" && c.Disabled != nil: // the placeholder
		t.text.SetColor(c.Disabled)
	case t.pressing && c.Pressed != nil:
		t.text.SetColor(c.Pressed)
	case t.hover.on && c.Hover != nil:
		t.text.SetColor(c.Hover)
	default:
		t.text.SetColor(c.Idle)
	}
}

// setCaretColor colors the caret DisabledCaret while the input is
// disabled, and otherwise Caret.
func (t *TextInput) setCaretColor() {
	if t.widget.IsDisabled() && t.computedParams.Color.DisabledCaret != nil {
		t.caret.Color = t.computedParams.Color.DisabledCaret
	} else {
		t.caret.Color = t.computedParams.Color.Caret
	}
}

// GetText returns the input's text.
func (t *TextInput) GetText() string {
	return t.inputText
}

// SetText sets the input's text, as its validation function takes it, with
// the caret at its end; a change tells of it (ChangedEvent).
func (t *TextInput) SetText(text string) {
	t.setText(text, false)
}

func (t *TextInput) setJSText(text string) string {
	t.setText(text, true)
	return t.inputText
}

func (t *TextInput) setText(text string, isJS bool) {
	t.init.Do()
	t.endIME(false)
	t.DeselectText()
	cursor := t.cursorPosition
	if !t.edit(text, utf8.RuneCountInString(text)) {
		return // refused: nothing changes
	}
	if t.inputText == t.lastInputText { // the same text: the caret stays
		t.cursorPosition = min(cursor, utf8.RuneCountInString(t.inputText))
		return
	}
	event.FireNew(t.ChangedEvent, t.GetWidget().Queue(), TextInputChangedEventArgs{
		TextInput: t,
		InputText: t.inputText,
	})
	t.lastInputText = t.inputText
	if isJS {
		t.cursorPosition = jsUtil.GetCursorPosition()
	} else {
		t.CursorMoveEnd()
	}
}

/** Focuser Interface - Start **/

// Focus gives the input the focus, or takes it away, ending a selection and
// the IME's composition.
func (t *TextInput) Focus(focused bool) {
	t.init.Do()
	if focused != t.focused { // a change of the focus only
		t.GetWidget().FireFocusEvent(t, focused, img.Point{-1, -1})
	}
	t.caret.resetBlinking()
	t.focused = focused

	if focused && !t.ime && runtime.GOOS == jsUtil.JS && runtime.GOARCH == jsUtil.WASM {
		jsUtil.Prompt(t.mobileInputMode, "Please enter a value.", t.inputText, t.cursorPosition, t.widget.Rect.Min.Y, t.setJSText, t.SelectAll)
	}
	if !focused {
		t.endIME(true)
		t.dragStartIndex = -1
	}
}

// IsFocused reports whether the input has the focus.
func (t *TextInput) IsFocused() bool {
	return t.focused
}

// TabOrder returns the input's place in the focus order.
func (t *TextInput) TabOrder() int {
	return t.tabOrder
}

// GetFocus returns the widget the focus moves to from the input in
// direction, as AddFocus set it, or nil.
func (t *TextInput) GetFocus(direction FocusDirection) Focuser {
	return t.focusMap[direction]
}

// AddFocus sets the widget the focus moves to from the input in direction.
func (t *TextInput) AddFocus(direction FocusDirection, focus Focuser) {
	t.focusMap[direction] = focus
}

/** Focuser Interface - End **/

func (t *TextInput) createWidget() {
	t.widget = NewWidget(append(append([]Opt{Opts.TrackHover(true)}, t.pointerOpts()...), t.widgetOpts...)...)
	t.widget.focusable = t
	t.caret = NewCaret()
	t.caret.GetWidget().setParent(t.widget) // it marks its blinks in the input's UI
	t.mask = image.NewNineSliceColor(color.NRGBA{255, 0, 255, 255})
}

func (t *TextInput) initWidget() {
	_, height := text.Measure(" ", *t.computedParams.Face, 0)
	h := int(math.Round(height))

	t.caret.Color = t.computedParams.Color.Caret
	t.caret.Height = h
	t.caret.Width = *t.computedParams.CaretWidth
	t.caret.Validate()

	t.text = NewText(TextOpts.Text("", t.computedParams.Face, color.White))
	t.text.GetWidget().setParent(t.widget) // it draws from the input's UI's text cache
	t.text.Validate()
	t.makePane()
}

// fontAdvanceAt returns the distance, rounded to a pixel, from the start of s
// to the caret before its rune p, measured within s as it is drawn using f.
func fontAdvanceAt(s string, p int, f *text.Face) int {
	return int(math.Round(text.AdvanceAt(s, runeOffset(s, p), *f)))
}

// runeOffset returns the byte index of the rune p of s, or len(s) if s has
// no more than p runes.
func runeOffset(s string, p int) int {
	for i := range s {
		if p == 0 {
			return i
		}
		p--
	}
	return len(s)
}

// fontStringIndex returns the place in r nearest pixel x along string(r)
// drawn in f, x 0 at its start: before the rune x lands on or after it,
// whichever is nearer (before for a tie), the start for x before it and
// the end for x past it.
func fontStringIndex(r []rune, f *text.Face, x int) int {
	s := string(r)
	p := sort.Search(len(r), func(i int) bool { return fontAdvanceAt(s, i+1, f) > x }) // the rune x lands on
	if p < len(r) && fontAdvanceAt(s, p+1, f)-x < x-fontAdvanceAt(s, p, f) {
		p++
	}
	return p
}
