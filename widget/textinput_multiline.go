package widget

import (
	"image/color"
	"math"
	"strings"

	img "image"

	"github.com/ebitenui/ebitenui/image"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

// A multiline text input: its text wrapped at its width and at each
// newline, worked out again only when the text shown, the width or the
// face changes. For ebitenui/ebitenui#340.

// Multiline makes the input take lines: the TextSubmit command, Enter by
// default, starts a new line rather than submitting, the text wraps at the
// input's width, breaking after a space where it can, TextUp and TextDown
// (Up and Down) move the caret between lines and TextStart and TextEnd
// (Home and End) to its line's ends. The lines scroll in a ScrollPane: the wheel,
// a finger and the scrollbar, shown while they overflow the input, scroll
// them, and the input scrolls to the caret as it moves or the text
// changes. Scrollbar sets the scrollbar's look.
func (o TextInputOptions) Multiline(multiline bool) TextInputOpt {
	return func(t *TextInput) {
		t.definedParams.Multiline = &multiline
	}
}

// wrappedLine is a line of the text as drawn: its text, and the index of
// its first rune in the text shown.
type wrappedLine struct {
	text  string
	start int
}

// wrapKey is what a text's lines are wrapped from.
type wrapKey struct {
	text  string
	width int
	face  *text.Face
}

// wrap is the text shown wrapped into lines, as one label for the input's
// Text, and the height of a line.
type wrap struct {
	key     wrapKey
	lines   []wrappedLine
	label   string
	lineH   float64
	wrapped bool
}

func (t *TextInput) multiline() bool {
	return t.computedParams.Multiline != nil && *t.computedParams.Multiline
}

// wrappedLines returns the text shown wrapped into lines at the input's
// width, worked out again when the text, the width or the face changes.
func (t *TextInput) wrappedLines() []wrappedLine {
	w := &t.wrap
	k := wrapKey{t.shown(), t.contentWidth(), t.computedParams.Face}
	if !w.wrapped || k != w.key {
		w.key, w.wrapped = k, true
		w.lines = wrapText(w.lines[:0], k.text, k.face, k.width)
		parts := make([]string, len(w.lines))
		for i, l := range w.lines {
			parts[i] = l.text
		}
		w.label = strings.Join(parts, "\n")
		_, w.lineH = text.Measure(" ", *k.face, 0)
	}
	return w.lines
}

// textInputBarSpacing is the pixels between a multiline input's lines and
// its scrollbar.
const textInputBarSpacing = 2

// contentWidth returns the width the text has: the input's less its
// padding, and a multiline input's scrollbar while shown.
func (t *TextInput) contentWidth() int {
	if t.widget == nil {
		return 0
	}
	w := t.widget.Rect.Dx() - t.computedParams.Padding.Left - t.computedParams.Padding.Right
	if t.pane != nil {
		if bar := t.pane.VerticalScrollbar().GetWidget(); bar.IsVisible() {
			w -= bar.Rect.Dx() + textInputBarSpacing
		}
	}
	return w
}

// Scrollbar sets a multiline input's scrollbar's look.
func (o TextInputOptions) Scrollbar(p *SliderParams) TextInputOpt {
	return func(t *TextInput) { t.definedParams.Scrollbar = p }
}

// defaultScrollbar is a multiline input's scrollbar without a theme's or
// its own: faint, in white.
func defaultScrollbar() *SliderParams {
	handle := image.NewNineSliceColor(color.NRGBA{255, 255, 255, 96})
	pressed := image.NewNineSliceColor(color.NRGBA{255, 255, 255, 160})
	return &SliderParams{
		TrackImage:    &SliderTrackImage{Idle: image.NewNineSliceColor(color.NRGBA{255, 255, 255, 24})},
		HandleImage:   &ButtonImage{Idle: handle, Hover: pressed, Pressed: pressed, PressedHover: pressed},
		MinHandleSize: new(8),
	}
}

// textInputLines is a multiline input's text in its scroll pane: as tall
// as its lines and as wide as the pane's view, drawing the text, the
// selection and the caret where the pane scrolls it.
type textInputLines struct {
	input  *TextInput
	widget *Widget
}

func (l *textInputLines) GetWidget() *Widget             { return l.widget }
func (l *textInputLines) SetLocation(rect img.Rectangle) { l.widget.Rect = rect }
func (l *textInputLines) Validate()                      {}

// PreferredSize is the lines' height; the pane makes it as wide as its
// view.
func (l *textInputLines) PreferredSize() (int, int) {
	t := l.input
	n := len(t.wrappedLines())
	return 0, int(math.Ceil(float64(n) * t.wrap.lineH))
}

func (l *textInputLines) Render(screen *ebiten.Image) { l.input.drawLines(screen, l.widget.Rect) }

// textInputFollow is the caret and the text a multiline input last
// scrolled to.
type textInputFollow struct {
	caret int
	text  string
	done  bool
}

// makePane makes a multiline input's scroll pane over its lines, keeping
// the scroll of the one it had, as validated again, as on a change of
// theme; a single-line input has none.
func (t *TextInput) makePane() {
	if !t.multiline() {
		t.pane, t.lines = nil, nil
		return
	}
	old := t.pane
	t.lines = &textInputLines{input: t, widget: NewWidget()}
	none := image.NewNineSliceColor(color.Transparent)
	t.pane = NewScrollPane(
		ScrollPaneOpts.Content(t.lines),
		ScrollPaneOpts.VerticalScrollbar(ScrollbarAutoReflow), // the lines take its room while they fit
		ScrollPaneOpts.HorizontalScrollbar(ScrollbarNever),
		ScrollPaneOpts.Spacing(textInputBarSpacing),
		ScrollPaneOpts.SliderOpts(scrollbarOpts(t.computedParams.Scrollbar)...),
		ScrollPaneOpts.ScrollContainerOpts(ScrollContainerOpts.Image(&ScrollContainerImage{
			Idle: none, Disabled: none, Mask: image.NewNineSliceColor(color.White),
		})),
	)
	t.pane.GetWidget().parent = t.widget // the input's layer, so its presses reach the input
	t.pane.Validate()
	if old != nil {
		t.pane.keepScroll(old)
	}
}

// placePane puts a multiline input's pane over its text area, inside its
// padding.
func (t *TextInput) placePane() {
	r := t.computedParams.Padding.Apply(t.widget.Rect)
	if t.pane.GetWidget().Rect != r {
		t.pane.SetLocation(r)
		t.pane.RequestRelayout()
	}
}

// followCaret scrolls a multiline input's lines to show the caret's line
// as the caret moves or the text changes; scrolled by other means, it
// leaves them where they are.
func (t *TextInput) followCaret() {
	f := textInputFollow{caret: t.shownCaret(), text: t.shown(), done: true}
	if f == t.followed {
		return
	}
	lines := t.wrappedLines()
	line, _ := lineAt(lines, f.caret)
	lineH := t.wrap.lineH
	if t.pane.View().showRows(int(math.Round(float64(line)*lineH)), int(math.Round(float64(line+1)*lineH))) {
		t.followed = f // once laid out: before, again
	}
}

// onScrollbar reports whether the pointer is on a multiline input's
// scrollbar, shown.
func (t *TextInput) onScrollbar() bool {
	if t.pane == nil {
		return false
	}
	bar := t.pane.VerticalScrollbar()
	if bar == nil || !bar.GetWidget().IsVisible() {
		return false
	}
	x, y := t.widget.Input().CursorPosition()
	return img.Pt(x, y).In(bar.GetWidget().Rect)
}

// wrapText appends to dst the lines of s that fit in maxWidth pixels,
// breaking after a space where it can and at each newline; a word wider
// than maxWidth breaks where it must. With no width, it breaks only at
// newlines.
func wrapText(dst []wrappedLine, s string, face *text.Face, maxWidth int) []wrappedLine {
	runes := []rune(s)
	for start := 0; start <= len(runes); {
		end := start
		for end < len(runes) && runes[end] != '\n' {
			end++
		}
		dst = wrapLine(dst, runes, start, end, face, maxWidth)
		start = end + 1
	}
	return dst
}

// wrapLine appends the lines runes[start:end] wraps into, a line of the
// text without its newline: one empty line for an empty one.
func wrapLine(dst []wrappedLine, runes []rune, start, end int, face *text.Face, maxWidth int) []wrappedLine {
	if start == end {
		return append(dst, wrappedLine{start: start})
	}
	line := string(runes[start:end])
	for from := start; from < end; {
		to := end
		if maxWidth > 0 {
			to = lineBreak(runes, line, start, from, end, face, maxWidth)
		}
		dst = append(dst, wrappedLine{text: string(runes[from:to]), start: from})
		from = to
	}
	return dst
}

// lineBreak returns where the wrapped line from rune from of runes ends:
// after the last space of what fits in maxWidth pixels, or where it
// doesn't fit when there is none, a rune at least. Widths are measured
// within line, runes[start:end], as it is shaped.
func lineBreak(runes []rune, line string, start, from, end int, face *text.Face, maxWidth int) int {
	left := fontAdvanceAt(line, from-start, face)
	fit := from
	for fit < end && fontAdvanceAt(line, fit+1-start, face)-left <= maxWidth {
		fit++
	}
	fit = max(fit, from+1)
	if fit < end {
		at := fit
		for at > from && runes[at-1] != ' ' {
			at--
		}
		if at > from {
			fit = at
		}
	}
	return fit
}

// lineAt returns the line the rune index cursor is on and its column in
// it.
func lineAt(lines []wrappedLine, cursor int) (int, int) {
	for i := len(lines) - 1; i >= 0; i-- {
		if cursor >= lines[i].start {
			return i, min(cursor-lines[i].start, len([]rune(lines[i].text)))
		}
	}
	return 0, 0
}

// CursorMoveUp moves the caret of a multiline input to the line above, in
// the same column where that line is long enough.
func (t *TextInput) CursorMoveUp() {
	t.init.Do()
	t.moveLines(-1)
}

// CursorMoveDown moves the caret of a multiline input to the line below,
// in the same column where that line is long enough.
func (t *TextInput) CursorMoveDown() {
	t.init.Do()
	t.moveLines(1)
}

func (t *TextInput) moveLines(by int) {
	if !t.multiline() {
		return
	}
	lines := t.wrappedLines()
	line, col := lineAt(lines, t.cursorPosition)
	if to := line + by; to >= 0 && to < len(lines) {
		t.cursorPosition = lines[to].start + min(col, len([]rune(lines[to].text)))
	}
	t.caret.ResetBlinking()
}

// moveUp and moveDown are Up's and Down's commands: between lines in a
// multiline input, to the text's ends in a single-line one.
func (t *TextInput) moveUp() {
	if t.multiline() {
		t.CursorMoveUp()
	} else {
		t.CursorMoveStart()
	}
}

func (t *TextInput) moveDown() {
	if t.multiline() {
		t.CursorMoveDown()
	} else {
		t.CursorMoveEnd()
	}
}

// lineEnds returns the rune indexes where the caret's line starts and
// ends.
func (t *TextInput) lineEnds() (int, int) {
	lines := t.wrappedLines()
	line, _ := lineAt(lines, t.cursorPosition)
	l := lines[line]
	return l.start, l.start + len([]rune(l.text))
}

// lineIndex returns where in the text x, y, within the text's area tr,
// points: on the line it lands on, or the nearest, the nearest place
// between two letters.
func (t *TextInput) lineIndex(x, y int, tr img.Rectangle) int {
	lines := t.wrappedLines()
	line := int(math.Floor(float64(y-tr.Min.Y) / t.wrap.lineH))
	line = min(max(line, 0), len(lines)-1)
	return lines[line].start + fontStringIndex([]rune(lines[line].text), t.computedParams.Face, x-tr.Min.X)
}

// drawLines draws a multiline input's text, its selection or composition
// and its caret, its lines at tr, where its pane scrolls them.
func (t *TextInput) drawLines(screen *ebiten.Image, tr img.Rectangle) {
	lines := t.wrappedLines()
	lineH := t.wrap.lineH

	line, col := lineAt(lines, t.shownCaret())
	cx := fontAdvanceAt(lines[line].text, col, t.computedParams.Face)
	cy := int(math.Round(float64(line) * lineH))

	if t.focused {
		if t.dragStartIndex != -1 {
			t.highlightLines(screen, tr, lines, min(t.dragStartIndex, t.cursorPosition), max(t.dragStartIndex, t.cursorPosition))
		}
		if t.composition != "" {
			t.highlightLines(screen, tr, lines, t.cursorPosition, t.cursorPosition+len([]rune(t.composition)))
		}
	}

	t.text.SetLocation(tr)
	if t.inputText != "" {
		t.text.Label = t.wrap.label
	} else {
		t.text.Label = t.placeholderText
	}
	t.setTextColor()
	t.text.Render(screen)

	if t.focused {
		t.setCaretColor()
		at := tr.Add(img.Point{cx, cy})
		t.caret.SetLocation(at)
		t.caretRect = img.Rect(at.Min.X, at.Min.Y, at.Min.X+max(1, t.caret.Width), at.Min.Y+t.caret.Height)
		t.caret.Render(screen)
	}
}

// highlightLines draws the highlight under the runes from to to of the
// text shown, a band on each line they cover.
func (t *TextInput) highlightLines(screen *ebiten.Image, tr img.Rectangle, lines []wrappedLine, from, to int) {
	face := t.computedParams.Face
	first, firstCol := lineAt(lines, from)
	last, lastCol := lineAt(lines, to)
	lineH := t.wrap.lineH
	for i := first; i <= last; i++ {
		x0, x1 := 0, fontAdvanceAt(lines[i].text, len([]rune(lines[i].text)), face)
		if i == first {
			x0 = fontAdvanceAt(lines[i].text, firstCol, face)
		}
		if i == last {
			x1 = fontAdvanceAt(lines[i].text, lastCol, face)
		}
		if x1 <= x0 {
			continue
		}
		y0 := int(math.Round(float64(i) * lineH))
		h := int(math.Round(float64(i+1)*lineH)) - y0
		t.computedParams.Image.Highlight.Draw(screen, x1-x0, h, func(opts *ebiten.DrawImageOptions) {
			opts.GeoM.Translate(float64(tr.Min.X+x0), float64(tr.Min.Y+y0))
		})
	}
}
