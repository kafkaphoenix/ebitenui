package widget

import (
	img "image"
	"image/color"
	"math"
	"runtime"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/ebitenui/ebitenui/event"
	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/internal/jsUtil"
	"github.com/ebitenui/ebitenui/utilities/mobile"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/exp/textinput"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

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
}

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

	widgetOpts     []WidgetOpt
	init           *MultiOnce
	commandToFunc  map[textInputControlCommand]textInputCommandFunc
	widget         *Widget
	caret          *Caret
	text           *Text
	renderBuf      *image.MaskedRenderBuffer
	mask           *image.NineSlice
	cursorPosition int
	// The command key held, its command, and the updates since the command
	// last ran; repeating once the repeat delay is over.
	heldKey               ebiten.Key
	heldCommand           textInputControlCommand
	heldUpdates           int
	repeating             bool
	scrollOffset          int
	scrollOffsetY         int  // how far a multiline input's text is scrolled up
	wrap                  wrap // a multiline input's text in lines
	lastInputText         string
	previousSubmittedText *string
	dragStartIndex        int
	wordSelected          bool // a double click's word, kept while the button is held
	hovering, pressing    bool // the pointer over the input, the left button pressed on it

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

type TextInputOpt func(t *TextInput)

type TextInputOptions struct {
}

type TextInputChangedEventArgs struct {
	TextInput *TextInput
	InputText string
}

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

type TextInputValidationFunc func(newInputText string) (bool, *string)

type textInputControlCommand int

type textInputCommandFunc func()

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

// textInputKeys are the keys that run commands, in the order they are
// looked for when several are held.
var textInputKeys = [...]struct {
	key ebiten.Key
	cmd textInputControlCommand
}{
	{ebiten.KeyLeft, textInputGoLeft},
	{ebiten.KeyRight, textInputGoRight},
	{ebiten.KeyHome, textInputGoStart},
	{ebiten.KeyEnd, textInputGoEnd},
	{ebiten.KeyBackspace, textInputBackspace},
	{ebiten.KeyDelete, textInputDelete},
	{ebiten.KeyEnter, textInputEnter},
	{ebiten.KeyNumpadEnter, textInputEnter},
	{ebiten.KeyEscape, textInputEscape},
	{ebiten.KeyUp, textInputGoUp},
	{ebiten.KeyDown, textInputGoDown},
}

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

func (t *TextInput) Validate() {
	t.init.Do()
	t.populateComputedParams()

	if t.computedParams.Face == nil {
		panic("TextInput: Font Face is required.")
	}
	if t.computedParams.Color == nil {
		panic("TextInput: Color is required.")
	}
	if t.computedParams.Color.Idle == nil {
		panic("TextInput: Color.Idle is required.")
	}

	t.initWidget()
}

func (t *TextInput) populateComputedParams() {
	TRUE := true
	FALSE := false
	params := TextInputParams{Color: &TextInputColor{}, Image: &TextInputImage{}}

	theme := t.GetWidget().GetTheme()

	// Set theme values
	if theme != nil {
		if theme.TextInputTheme != nil {
			params.AllowDuplicateSubmit = theme.TextInputTheme.AllowDuplicateSubmit
			params.ClearOnSubmit = theme.TextInputTheme.ClearOnSubmit
			if theme.TextInputTheme.Color != nil {
				params.Color.Idle = theme.TextInputTheme.Color.Idle
				params.Color.Disabled = theme.TextInputTheme.Color.Disabled
				params.Color.Caret = theme.TextInputTheme.Color.Caret
				params.Color.DisabledCaret = theme.TextInputTheme.Color.DisabledCaret
				params.Color.Hover = theme.TextInputTheme.Color.Hover
				params.Color.Pressed = theme.TextInputTheme.Color.Pressed
			}
			if theme.TextInputTheme.Face != nil {
				params.Face = theme.TextInputTheme.Face
			} else {
				params.Face = theme.DefaultFace
			}
			params.IgnoreEmptySubmit = theme.TextInputTheme.IgnoreEmptySubmit
			if theme.TextInputTheme.Image != nil {
				params.Image.Idle = theme.TextInputTheme.Image.Idle
				params.Image.Disabled = theme.TextInputTheme.Image.Disabled
				params.Image.Highlight = theme.TextInputTheme.Image.Highlight
				params.Image.Hover = theme.TextInputTheme.Image.Hover
				params.Image.Pressed = theme.TextInputTheme.Image.Pressed
				params.Image.PressedHover = theme.TextInputTheme.Image.PressedHover
				params.Image.PressedDisabled = theme.TextInputTheme.Image.PressedDisabled
			}
			params.Padding = theme.TextInputTheme.Padding
			params.RepeatDelay = theme.TextInputTheme.RepeatDelay
			params.RepeatInterval = theme.TextInputTheme.RepeatInterval
			params.ScrollSensitivity = theme.TextInputTheme.ScrollSensitivity
			params.Secure = theme.TextInputTheme.Secure
			params.SubmitOnEnter = theme.TextInputTheme.SubmitOnEnter
			params.CaretWidth = theme.TextInputTheme.CaretWidth
			params.Multiline = theme.TextInputTheme.Multiline
		}
	}

	// Set Defined values
	if t.definedParams.AllowDuplicateSubmit != nil {
		params.AllowDuplicateSubmit = t.definedParams.AllowDuplicateSubmit
	}
	if t.definedParams.ClearOnSubmit != nil {
		params.ClearOnSubmit = t.definedParams.ClearOnSubmit
	}
	if t.definedParams.Color != nil {
		params.Color.Idle = t.definedParams.Color.Idle
		params.Color.Disabled = t.definedParams.Color.Disabled
		params.Color.Caret = t.definedParams.Color.Caret
		params.Color.DisabledCaret = t.definedParams.Color.DisabledCaret
		params.Color.Hover = t.definedParams.Color.Hover
		params.Color.Pressed = t.definedParams.Color.Pressed
	}
	if t.definedParams.Face != nil {
		params.Face = t.definedParams.Face
	}
	if t.definedParams.IgnoreEmptySubmit != nil {
		params.IgnoreEmptySubmit = t.definedParams.IgnoreEmptySubmit
	}
	if t.definedParams.Image != nil {
		params.Image.Idle = t.definedParams.Image.Idle
		params.Image.Disabled = t.definedParams.Image.Disabled
		params.Image.Highlight = t.definedParams.Image.Highlight
		params.Image.Hover = t.definedParams.Image.Hover
		params.Image.Pressed = t.definedParams.Image.Pressed
		params.Image.PressedHover = t.definedParams.Image.PressedHover
		params.Image.PressedDisabled = t.definedParams.Image.PressedDisabled
	}
	if t.definedParams.Padding != nil {
		params.Padding = t.definedParams.Padding
	}
	if t.definedParams.RepeatDelay != nil {
		params.RepeatDelay = t.definedParams.RepeatDelay
	}
	if t.definedParams.RepeatInterval != nil {
		params.RepeatInterval = t.definedParams.RepeatInterval
	}
	if t.definedParams.ScrollSensitivity != nil {
		params.ScrollSensitivity = t.definedParams.ScrollSensitivity
	}
	if t.definedParams.Secure != nil {
		params.Secure = t.definedParams.Secure
	}
	if t.definedParams.SubmitOnEnter != nil {
		params.SubmitOnEnter = t.definedParams.SubmitOnEnter
	}
	if t.definedParams.CaretWidth != nil {
		params.CaretWidth = t.definedParams.CaretWidth
	}
	if t.definedParams.Multiline != nil {
		params.Multiline = t.definedParams.Multiline
	}

	// Set Default values
	if params.Image == nil {
		params.Image = &TextInputImage{}
	}
	if params.Image.Highlight == nil {
		params.Image.Highlight = image.NewNineSliceColor(color.NRGBA{6, 67, 161, 100})
	}
	if params.RepeatDelay == nil {
		delay := 300 * time.Millisecond
		params.RepeatDelay = &delay
	}
	if params.RepeatInterval == nil {
		interval := 35 * time.Millisecond
		params.RepeatInterval = &interval
	}
	if params.ScrollSensitivity == nil {
		sensitivity := 15
		params.ScrollSensitivity = &sensitivity
	}
	if params.Padding == nil {
		params.Padding = &Insets{}
	}
	if params.Secure == nil {
		params.Secure = &FALSE
	}
	if params.ClearOnSubmit == nil {
		params.ClearOnSubmit = &FALSE
	}
	if params.IgnoreEmptySubmit == nil {
		params.IgnoreEmptySubmit = &FALSE
	}
	if params.AllowDuplicateSubmit == nil {
		params.AllowDuplicateSubmit = &FALSE
	}
	if params.SubmitOnEnter == nil {
		params.SubmitOnEnter = &TRUE
	}
	if params.CaretWidth == nil {
		width := 2
		params.CaretWidth = &width
	}
	if params.Color != nil && params.Color.Caret == nil {
		params.Color.Caret = params.Color.Idle
	}

	t.computedParams = params
}

func (o TextInputOptions) WidgetOpts(opts ...WidgetOpt) TextInputOpt {
	return func(t *TextInput) {
		t.widgetOpts = append(t.widgetOpts, opts...)
	}
}

func (o TextInputOptions) ChangedHandler(f TextInputChangedHandlerFunc) TextInputOpt {
	return func(t *TextInput) {
		t.ChangedEvent.AddHandler(func(args any) {
			if arg, ok := args.(*TextInputChangedEventArgs); ok {
				f(arg)
			}
		})
	}
}

func (o TextInputOptions) SubmitHandler(f TextInputChangedHandlerFunc) TextInputOpt {
	return func(t *TextInput) {
		t.SubmitEvent.AddHandler(func(args any) {
			if arg, ok := args.(*TextInputChangedEventArgs); ok {
				f(arg)
			}
		})
	}
}

func (o TextInputOptions) ClearOnSubmit(clearOnSubmit bool) TextInputOpt {
	return func(t *TextInput) {
		t.definedParams.ClearOnSubmit = &clearOnSubmit
	}
}

func (o TextInputOptions) IgnoreEmptySubmit(ignoreEmptySubmit bool) TextInputOpt {
	return func(t *TextInput) {
		t.definedParams.IgnoreEmptySubmit = &ignoreEmptySubmit
	}
}

func (o TextInputOptions) AllowDuplicateSubmit(allowDuplicateSubmit bool) TextInputOpt {
	return func(t *TextInput) {
		t.definedParams.AllowDuplicateSubmit = &allowDuplicateSubmit
	}
}

func (o TextInputOptions) Image(i *TextInputImage) TextInputOpt {
	return func(t *TextInput) {
		t.definedParams.Image = i
	}
}

func (o TextInputOptions) Color(c *TextInputColor) TextInputOpt {
	return func(t *TextInput) {
		t.definedParams.Color = c
	}
}

func (o TextInputOptions) Padding(i *Insets) TextInputOpt {
	return func(t *TextInput) {
		t.definedParams.Padding = i
	}
}

func (o TextInputOptions) Face(f *text.Face) TextInputOpt {
	return func(t *TextInput) {
		t.definedParams.Face = f
	}
}

func (o TextInputOptions) RepeatInterval(i time.Duration) TextInputOpt {
	return func(t *TextInput) {
		t.definedParams.RepeatInterval = &i
	}
}

func (o TextInputOptions) Validation(f TextInputValidationFunc) TextInputOpt {
	return func(t *TextInput) {
		t.validationFunc = f
	}
}

func (o TextInputOptions) Placeholder(s string) TextInputOpt {
	return func(t *TextInput) {
		t.placeholderText = s
	}
}

func (o TextInputOptions) Secure(b bool) TextInputOpt {
	return func(t *TextInput) {
		t.definedParams.Secure = &b
	}
}

func (o TextInputOptions) CaretWidth(caretWidth int) TextInputOpt {
	return func(t *TextInput) {
		t.definedParams.CaretWidth = &caretWidth
	}
}

func (o TextInputOptions) TabOrder(to int) TextInputOpt {
	return func(t *TextInput) {
		t.tabOrder = to
	}
}

// Sets if the input will submit when pressing enter or not.
func (o TextInputOptions) SubmitOnEnter(submitOnEnter bool) TextInputOpt {
	return func(t *TextInput) {
		t.definedParams.SubmitOnEnter = &submitOnEnter
	}
}

// Sets the keyboard type to use when viewed on a mobile browser.
//
// https://css-tricks.com/everything-you-ever-wanted-to-know-about-inputmode
func (o TextInputOptions) MobileInputMode(mobileInputMode mobile.InputMode) TextInputOpt {
	return func(t *TextInput) {
		t.mobileInputMode = mobileInputMode
	}
}

// Sets how many pixels from the edge the cursor must be dragged prior to it scrolling in that direction.
//
// Default: 15.
func (o TextInputOptions) ScrollSensitivity(scrollSensitivity int) TextInputOpt {
	return func(t *TextInput) {
		t.definedParams.ScrollSensitivity = &scrollSensitivity
	}
}

/*********** End of Configuration *****************/

func (t *TextInput) GetWidget() *Widget {
	t.init.Do()
	return t.widget
}

func (t *TextInput) SetLocation(rect img.Rectangle) {
	t.init.Do()
	t.widget.Rect = rect
}

func (t *TextInput) PreferredSize() (int, int) {
	t.init.Do()
	_, h := t.caret.PreferredSize()
	h = h + t.computedParams.Padding.Top + t.computedParams.Padding.Bottom
	w := 50

	if t.widget != nil && h < t.widget.MinHeight {
		h = t.widget.MinHeight
	}
	if t.widget != nil && w < t.widget.MinWidth {
		w = t.widget.MinWidth
	}

	return w, h
}

func (t *TextInput) Render(screen *ebiten.Image) {
	t.init.Do()

	t.widget.Render(screen)

	t.renderImage(screen)
	t.renderTextAndCaret(screen)
}

func (t *TextInput) Update(updObj *UpdateObject) {
	t.init.Do()
	t.text.GetWidget().Disabled = t.widget.Disabled
	if t.lastInputText != t.inputText {
		if t.validationFunc != nil {
			result, replacement := t.validationFunc(t.inputText)
			if !result {
				if replacement != nil {
					t.inputText = *replacement
				} else {
					t.inputText = t.lastInputText
				}
			}
		}
	}

	t.handleInput()

	defer func() {
		t.lastInputText = t.inputText
	}()

	if t.inputText != t.lastInputText {
		t.ChangedEvent.Fire(&TextInputChangedEventArgs{
			TextInput: t,
			InputText: t.inputText,
		})
	}

	t.widget.Update(updObj)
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
		if t.widget.Input().KeyPressed(t.heldKey) {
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
		if !t.widget.Input().KeyPressed(ebiten.KeyControl) { // either Control key
			t.DeleteSelectedText()
			if !t.widget.Disabled {
				t.Insert(string(chars))
			}
			t.caret.ResetBlinking()
			return
		}
		t.DeselectText()
		return
	}

	for _, k := range textInputKeys {
		if t.widget.Input().KeyPressed(k.key) {
			t.heldKey, t.heldCommand, t.heldUpdates, t.repeating = k.key, k.cmd, 0, false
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
// Shift held, it selects from the caret there; as the second press of a
// double click (DoubleClick), it selects the word there.
func (t *TextInput) press(index int) {
	x, y := t.widget.Input().CursorPosition()
	switch {
	case t.widget.Input().KeyPressed(ebiten.KeyShift):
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
// while Shift is held.
func (t *TextInput) selectingMove(move func(), towardStart bool) textInputCommandFunc {
	return func() {
		t.moveCursor(move, towardStart, t.widget.Input().KeyPressed(ebiten.KeyShift))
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
// where in the text it points: in the input, the nearest place between
// two letters; outside, the start above it and the end below it.
func (t *TextInput) pointerIndex() (x, idx int) {
	x, y := t.widget.Input().CursorPosition()
	p := img.Point{x, y}
	tr := t.computedParams.Padding.Apply(t.widget.Rect)
	x = min(max(x, tr.Min.X), tr.Max.X)
	switch {
	case p.In(t.widget.Rect) && t.multiline():
		idx = t.lineIndex(x, y, tr)
	case p.In(t.widget.Rect):
		idx = fontStringIndex([]rune(t.inputText), t.computedParams.Face, x-t.scrollOffset-tr.Min.X)
	case y < tr.Min.Y:
		idx = 0
	default:
		idx = utf8.RuneCountInString(t.inputText)
	}
	return x, idx
}

func (t *TextInput) Insert(c string) {
	t.init.Do()
	t.DeleteSelectedText()
	s := string(insertChars([]rune(t.inputText), []rune(c), t.cursorPosition))

	if t.validationFunc != nil {
		result, replacement := t.validationFunc(s)
		if !result {
			if replacement != nil {
				s = *replacement
			} else {
				return
			}
		}
	}
	t.inputText = s

	t.cursorPosition += len([]rune(c))
	if t.cursorPosition > len([]rune(t.inputText)) {
		t.cursorPosition = len([]rune(t.inputText))
	}
	t.caret.ResetBlinking()
}

func (t *TextInput) CursorMoveLeft() {
	t.init.Do()
	if t.cursorPosition > 0 {
		t.cursorPosition--
	}
	t.caret.ResetBlinking()
}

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

func (t *TextInput) Backspace() {
	t.init.Do()
	if !t.widget.Disabled {
		if t.dragStartIndex != -1 {
			t.DeleteSelectedText()
		} else if t.cursorPosition > 0 {
			t.inputText = string(removeChar([]rune(t.inputText), t.cursorPosition-1))
			t.cursorPosition--
		}
	}
	t.DeselectText()
	t.caret.ResetBlinking()
}

func (t *TextInput) Delete() {
	t.init.Do()
	if !t.widget.Disabled {
		if t.dragStartIndex != -1 {
			t.DeleteSelectedText()
		} else if t.cursorPosition < len([]rune(t.inputText)) {
			t.inputText = string(removeChar([]rune(t.inputText), t.cursorPosition))
		}
	}
	t.DeselectText()
	t.caret.ResetBlinking()
}

func (t *TextInput) submitWithEnter() {
	if t.multiline() {
		if !t.widget.Disabled {
			t.Insert("\n")
		}
		return
	}
	if *t.computedParams.SubmitOnEnter {
		t.Submit()
	}
}

func (t *TextInput) Submit() {
	t.init.Do()
	if !*t.computedParams.IgnoreEmptySubmit || len(t.inputText) > 0 {
		if *t.computedParams.AllowDuplicateSubmit || t.previousSubmittedText == nil || t.inputText != *t.previousSubmittedText {
			t.SubmitEvent.Fire(&TextInputChangedEventArgs{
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

func (t *TextInput) DeselectText() {
	t.dragStartIndex = -1
}

func (t *TextInput) SelectAll() {
	t.init.Do()
	if len(t.inputText) > 0 {
		t.dragStartIndex = 0
		t.CursorMoveEnd()
		if runtime.GOOS == jsUtil.JS && runtime.GOARCH == jsUtil.WASM {
			dragStartDraw := min(t.cursorPosition, t.dragStartIndex)
			dragEndDraw := max(t.cursorPosition, t.dragStartIndex)
			jsUtil.SetCursorPosition(dragStartDraw, dragEndDraw)
		}
	}
}

func (t *TextInput) DeleteSelectedText() {
	if t.dragStartIndex != -1 {
		start := min(t.dragStartIndex, t.cursorPosition)
		end := max(t.dragStartIndex, t.cursorPosition)

		runes := []rune(t.inputText)
		kept := make([]rune, 0, len(runes)-(end-start))
		kept = append(kept, runes[:start]...)
		kept = append(kept, runes[end:]...)
		t.inputText = string(kept)
		if t.cursorPosition > t.dragStartIndex {
			t.cursorPosition -= (end - start)
		}

		t.dragStartIndex = -1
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

func (t *TextInput) drawTextAndCaret(screen *ebiten.Image) {
	if t.multiline() {
		t.drawLines(screen)
		return
	}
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
	case (t.widget.Disabled || t.inputText == "") && c.Disabled != nil:
		t.text.SetColor(c.Disabled)
	case t.pressing && c.Pressed != nil:
		t.text.SetColor(c.Pressed)
	case t.hovering && c.Hover != nil:
		t.text.SetColor(c.Hover)
	default:
		t.text.SetColor(c.Idle)
	}
}

// setCaretColor colors the caret DisabledCaret while the input is
// disabled, and otherwise Caret.
func (t *TextInput) setCaretColor() {
	if t.widget.Disabled && t.computedParams.Color.DisabledCaret != nil {
		t.caret.Color = t.computedParams.Color.DisabledCaret
	} else {
		t.caret.Color = t.computedParams.Color.Caret
	}
}

func (t *TextInput) GetText() string {
	return t.inputText
}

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
	t.inputText = text
	if t.validationFunc != nil {
		result, replacement := t.validationFunc(t.inputText)
		if !result {
			if replacement != nil {
				t.inputText = *replacement
			} else {
				t.inputText = t.lastInputText
			}
		}
	}
	if t.inputText != t.lastInputText {
		t.ChangedEvent.Fire(&TextInputChangedEventArgs{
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
}

/** Focuser Interface - Start **/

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

func (t *TextInput) IsFocused() bool {
	return t.focused
}

func (t *TextInput) TabOrder() int {
	return t.tabOrder
}

func (t *TextInput) GetFocus(direction FocusDirection) Focuser {
	return t.focusMap[direction]
}

func (t *TextInput) AddFocus(direction FocusDirection, focus Focuser) {
	t.focusMap[direction] = focus
}

/** Focuser Interface - End **/

func (t *TextInput) createWidget() {
	t.widget = NewWidget(append(append([]WidgetOpt{WidgetOpts.TrackHover(true)}, t.pointerOpts()...), t.widgetOpts...)...)
	t.widget.focusable = t
	t.caret = NewCaret()
	t.caret.GetWidget().parent = t.widget // it marks its blinks in the input's UI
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
	t.text.GetWidget().parent = t.widget // it draws from the input's UI's text cache
	t.text.Validate()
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

// fontStringIndex returns an index into r that corresponds closest to pixel position x
// when string(r) is drawn using f. Pixel position x==0 corresponds to r[0].
func fontStringIndex(r []rune, f *text.Face, x int) int {
	s := string(r)
	start := 0
	end := len(r)
	p := 0
loop:
	for {
		p = start + (end-start)/2
		a := fontAdvanceAt(s, p, f)

		switch {
		// x is right of advance
		case x > a:
			if p == start {
				break loop
			}

			start = p

		// x is left of advance
		case x < a:
			if end == p {
				break loop
			}

			end = p

		// x matches advance exactly
		default:
			return p
		}
	}

	if len(r) > 0 {
		a1 := fontAdvanceAt(s, p, f)
		a2 := fontAdvanceAt(s, p+1, f)
		if math.Abs(float64(x-a2)) < math.Abs(float64(x-a1)) {
			p++
		}
	}

	return p
}
