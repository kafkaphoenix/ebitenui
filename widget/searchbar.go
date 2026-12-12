package widget

import (
	img "image"
	"image/color"
	"regexp"
	"strings"
	"time"

	"github.com/ebitenui/ebitenui/event"
	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/input"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// SearchBarParams is a search bar's look: the field drawn behind it, the
// magnifier at its start, the clear button's icon and face, the toggles'
// icons and face, and the color of the icons it draws when given none.
type SearchBarParams struct {
	Background       *image.NineSlice
	Icon             *GraphicImage
	ClearIcon        *GraphicImage
	ClearButtonImage *ButtonImage
	MatchCaseIcon    *GraphicImage
	RegexIcon        *GraphicImage
	ToggleImage      *ButtonImage // the toggles' face, Pressed while on
	IconColor        color.Color
}

// SearchBar is a field to search with: a magnifier at its start, the text
// typed, and a button at its end, shown while there is text, that clears
// it. It tells of the search once the player pauses typing, 250 ms by
// default, rather than at every key, so a list or a table filters once a
// search (List.SetFilter). Back, from Escape or a gamepad by default, clears it while
// its input has the focus and holds text.
//
// A search matches a text holding it, of any case. MatchCase has it match
// the case too and Regex read it as a regular expression; toggles after
// the text, "Aa" and ".*", switch them (MatchCaseToggle, RegexToggle).
// Matches, on the bar or the search told of, tells whether a text matches.
//
// The text input inside takes its options from TextInputOpts and its face
// and colors from the theme's text inputs; the search bar draws the field
// around it, and the input none of its own.
type SearchBar struct {
	definedParams  SearchBarParams
	computedParams SearchBarParams

	ChangedEvent *event.Event

	inputOpts  []TextInputOpt
	delay      time.Duration
	typed      string // the text as last seen
	fired      string // the search last told of
	waited     int    // the updates since the text last changed
	pending    bool   // whether the text differs from the search told of
	widgetOpts []WidgetOpt

	matchCase, regex bool
	toggles          [2]bool        // whether it shows the match case and the regex toggle
	matcher          *searchMatcher // the search last told of

	container   *Container
	input       *TextInput
	icon        *Graphic
	clear       *Button
	caseToggle  *Button // nil without
	regexToggle *Button // nil without

	init *MultiOnce
}

// SearchBarChangedEventArgs tell the search typed and how it matches: of
// its case with MatchCase, as a regular expression with Regex. Err tells
// why a regular expression doesn't compile; it then matches nothing.
type SearchBarChangedEventArgs struct {
	SearchBar *SearchBar
	Query     string
	MatchCase bool
	Regex     bool
	Err       error

	matcher *searchMatcher
}

// Matches reports whether text matches the search, as told.
func (a *SearchBarChangedEventArgs) Matches(text string) bool {
	return a.matcher.matches(text)
}

// searchMatcher matches texts against a search, made once a search.
type searchMatcher struct {
	query            string
	matchCase, regex bool
	re               *regexp.Regexp // for any case or a regular expression; nil for a text of its case
	err              error
}

func newSearchMatcher(query string, matchCase, regex bool) *searchMatcher {
	m := &searchMatcher{query: query, matchCase: matchCase, regex: regex}
	pattern := query
	if !regex {
		if matchCase {
			return m
		}
		pattern = regexp.QuoteMeta(query)
	}
	if !matchCase {
		pattern = "(?i)" + pattern
	}
	m.re, m.err = regexp.Compile(pattern)
	return m
}

func (m *searchMatcher) matches(text string) bool {
	switch {
	case m.err != nil:
		return false
	case m.re != nil:
		return m.re.MatchString(text)
	}
	return strings.Contains(text, m.query)
}

// SearchBarChangedHandlerFunc is a function told of the search changed
// (SearchBarOpts.ChangedHandler).
type SearchBarChangedHandlerFunc func(args *SearchBarChangedEventArgs)

// SearchBarOpt is an option of NewSearchBar: it configures the search bar.
type SearchBarOpt func(s *SearchBar)

// SearchBarOptions is the type of SearchBarOpts, whose methods are the
// options of NewSearchBar.
type SearchBarOptions struct{}

// SearchBarOpts holds the options of NewSearchBar.
var SearchBarOpts SearchBarOptions

// NewSearchBar returns a search bar telling of a search 250 ms after the
// player stops typing.
func NewSearchBar(opts ...SearchBarOpt) *SearchBar {
	s := &SearchBar{
		ChangedEvent: &event.Event{},
		delay:        250 * time.Millisecond,
		matcher:      newSearchMatcher("", false, false),
		init:         &MultiOnce{},
	}
	for _, o := range opts {
		o(s)
	}
	s.init.Append(s.createWidget)
	return s
}

// WidgetOpts sets the options of the search bar's widget.
func (o SearchBarOptions) WidgetOpts(opts ...WidgetOpt) SearchBarOpt {
	return func(s *SearchBar) { s.widgetOpts = append(s.widgetOpts, opts...) }
}

// TextInputOpts sets options of the text input inside: its face, colors,
// placeholder, and the rest.
func (o SearchBarOptions) TextInputOpts(opts ...TextInputOpt) SearchBarOpt {
	return func(s *SearchBar) { s.inputOpts = append(s.inputOpts, opts...) }
}

// Delay sets how long after the last key it tells of the search; 0 tells
// at every key.
func (o SearchBarOptions) Delay(d time.Duration) SearchBarOpt {
	return func(s *SearchBar) { s.delay = d }
}

// ChangedHandler sets a function told of the search changed, once the text
// has stood for Delay (ChangedEvent).
func (o SearchBarOptions) ChangedHandler(f SearchBarChangedHandlerFunc) SearchBarOpt {
	return func(s *SearchBar) { s.ChangedEvent.AddHandler(event.WrapHandler(f)) }
}

// Background sets the field drawn behind the bar.
func (o SearchBarOptions) Background(i *image.NineSlice) SearchBarOpt {
	return func(s *SearchBar) { s.definedParams.Background = i }
}

// Icon sets the icon at the bar's start, in place of the magnifier it
// draws.
func (o SearchBarOptions) Icon(i *GraphicImage) SearchBarOpt {
	return func(s *SearchBar) { s.definedParams.Icon = i }
}

// ClearIcon sets the clear button's icon, in place of the cross it draws.
func (o SearchBarOptions) ClearIcon(i *GraphicImage) SearchBarOpt {
	return func(s *SearchBar) { s.definedParams.ClearIcon = i }
}

// ClearButtonImage sets the clear button's face; clear by default.
func (o SearchBarOptions) ClearButtonImage(i *ButtonImage) SearchBarOpt {
	return func(s *SearchBar) { s.definedParams.ClearButtonImage = i }
}

// MatchCaseToggle shows an "Aa" toggle after the text that switches
// matching case (SetMatchCase).
func (o SearchBarOptions) MatchCaseToggle() SearchBarOpt {
	return func(s *SearchBar) { s.toggles[0] = true }
}

// RegexToggle shows a ".*" toggle after the text that switches reading the
// search as a regular expression (SetRegex).
func (o SearchBarOptions) RegexToggle() SearchBarOpt {
	return func(s *SearchBar) { s.toggles[1] = true }
}

// MatchCaseIcon sets the match case toggle's icon, in place of the "Aa"
// it draws.
func (o SearchBarOptions) MatchCaseIcon(i *GraphicImage) SearchBarOpt {
	return func(s *SearchBar) { s.definedParams.MatchCaseIcon = i }
}

// RegexIcon sets the regex toggle's icon, in place of the ".*" it draws.
func (o SearchBarOptions) RegexIcon(i *GraphicImage) SearchBarOpt {
	return func(s *SearchBar) { s.definedParams.RegexIcon = i }
}

// ToggleImage sets the toggles' face, Pressed while one is on; by default
// clear, lighter hovered and lighter still while on.
func (o SearchBarOptions) ToggleImage(i *ButtonImage) SearchBarOpt {
	return func(s *SearchBar) { s.definedParams.ToggleImage = i }
}

// IconColor sets the color of the icons it draws itself.
func (o SearchBarOptions) IconColor(c color.Color) SearchBarOpt {
	return func(s *SearchBar) { s.definedParams.IconColor = c }
}

// TextInput returns the text input inside.
func (s *SearchBar) TextInput() *TextInput {
	s.init.Do()
	return s.input
}

// Query returns the text typed.
func (s *SearchBar) Query() string {
	s.init.Do()
	return s.input.GetText()
}

// SetQuery sets the text and tells of the search at once.
func (s *SearchBar) SetQuery(q string) {
	s.init.Do()
	s.input.SetText(q)
	s.fire(q)
}

// Clear empties the search and tells of it at once.
func (s *SearchBar) Clear() { s.SetQuery("") }

// MatchCase reports whether the search matches the case of the text.
func (s *SearchBar) MatchCase() bool { return s.matchCase }

// SetMatchCase sets whether the search matches the case of the text, its
// toggle too, and tells of the search again at once.
func (s *SearchBar) SetMatchCase(on bool) {
	s.init.Do()
	s.matchCase = on
	setToggle(s.caseToggle, on)
	s.fire(s.input.GetText())
}

// Regex reports whether the search is read as a regular expression.
func (s *SearchBar) Regex() bool { return s.regex }

// SetRegex sets whether the search is read as a regular expression, in
// Go's syntax (regexp), its toggle too, and tells of the search again at
// once.
func (s *SearchBar) SetRegex(on bool) {
	s.init.Do()
	s.regex = on
	setToggle(s.regexToggle, on)
	s.fire(s.input.GetText())
}

// Matches reports whether text matches the search last told of.
func (s *SearchBar) Matches(text string) bool { return s.matcher.matches(text) }

func setToggle(b *Button, on bool) {
	if b == nil {
		return
	}
	if on {
		b.SetState(Checked)
		return
	}
	b.SetState(Unchecked)
}

// fire tells of search q, unless it and how it matches are as last told.
func (s *SearchBar) fire(q string) {
	m := s.matcher
	changed := q != m.query || s.matchCase != m.matchCase || s.regex != m.regex
	s.typed, s.fired, s.waited, s.pending = q, q, 0, false
	s.clear.GetWidget().SetVisibility(visibleIf(q != ""))
	if changed {
		s.matcher = newSearchMatcher(q, s.matchCase, s.regex)
		s.ChangedEvent.Fire(&SearchBarChangedEventArgs{
			SearchBar: s, Query: q, MatchCase: s.matchCase, Regex: s.regex, Err: s.matcher.err, matcher: s.matcher,
		})
	}
}

func visibleIf(shown bool) Visibility {
	if shown {
		return VisibilityShow
	}
	return VisibilityHide
}

// GetWidget returns the widget of the search bar's container.
func (s *SearchBar) GetWidget() *Widget {
	s.init.Do()
	return s.container.GetWidget()
}

// SetLocation places the search bar in rect.
func (s *SearchBar) SetLocation(rect img.Rectangle) {
	s.init.Do()
	s.container.SetLocation(rect)
}

// PreferredSize is the preferred size of the search bar's icon, input,
// clear button and toggles in a row.
func (s *SearchBar) PreferredSize() (int, int) {
	s.init.Do()
	return s.container.PreferredSize()
}

// RequestRelayout marks the search bar to be laid out again.
func (s *SearchBar) RequestRelayout() {
	s.init.Do()
	s.container.RequestRelayout()
}

// SetupInputLayer adds the input layers of the search bar's input, clear
// button and toggles.
func (s *SearchBar) SetupInputLayer(layers *input.Layers) {
	s.init.Do()
	s.container.SetupInputLayer(layers)
}

// GetFocusers returns the text input, the clear button while shown, and
// the toggles.
func (s *SearchBar) GetFocusers() []Focuser {
	s.init.Do()
	return s.container.GetFocusers()
}

// PlaceChildren places the icon, the input, the clear button and the
// toggles.
func (s *SearchBar) PlaceChildren() {
	s.init.Do()
	s.container.PlaceChildren()
}

// Validate takes the look, from the options, the theme or defaults, and
// gives it to the field, the icon and the clear button.
func (s *SearchBar) Validate() {
	s.init.Do()
	s.computeParams(s.container.GetWidget().GetTheme())
	p := s.computedParams
	s.icon.images = p.Icon
	s.clear.definedParams.Image = p.ClearButtonImage
	s.clear.definedParams.GraphicImage = p.ClearIcon
	for _, t := range [...]struct {
		b    *Button
		icon *GraphicImage
	}{{s.caseToggle, p.MatchCaseIcon}, {s.regexToggle, p.RegexIcon}} {
		if t.b != nil {
			t.b.definedParams.Image = p.ToggleImage
			t.b.definedParams.GraphicImage = t.icon
		}
	}
	s.container.SetBackgroundImage(p.Background)
	s.container.Validate()
}

// Render draws the search bar's background, icon, input, clear button and
// toggles.
func (s *SearchBar) Render(screen *ebiten.Image) {
	s.init.Do()
	s.container.Render(screen)
}

// Update updates the input, tells of the search once the text has stood
// for Delay, and clears it on a Back its input is focused for.
func (s *SearchBar) Update(updObj *UpdateObject) {
	s.init.Do()
	s.container.Update(updObj)
	q := s.input.GetText()
	if s.input.IsFocused() && q != "" && updObj.Actions.Take(ActionBack) {
		s.Clear()
		return
	}
	if q != s.typed {
		s.typed, s.waited, s.pending = q, 0, q != s.fired
		s.clear.GetWidget().SetVisibility(visibleIf(q != ""))
		if s.pending && s.delay <= 0 {
			s.fire(q)
		}
		return
	}
	if s.pending {
		s.waited++
		if s.waited >= updatesIn(s.delay) {
			s.fire(q)
		}
	}
}

// computeParams takes the look from the options, then the theme, then
// defaults: the theme's text input field, drawn icons in its text color.
func (s *SearchBar) computeParams(theme *Theme) {
	p := SearchBarParams{}
	if theme != nil && theme.SearchBarTheme != nil {
		p = *theme.SearchBarTheme
	}
	var field *image.NineSlice
	iconColor := color.Color(color.White)
	if theme != nil && theme.TextInputTheme != nil {
		if theme.TextInputTheme.Image != nil {
			field = theme.TextInputTheme.Image.Idle
		}
		if theme.TextInputTheme.Color != nil && theme.TextInputTheme.Color.Idle != nil {
			iconColor = theme.TextInputTheme.Color.Idle
		}
	}
	d := s.definedParams
	p.Background = first(d.Background, p.Background, field, image.NewNineSliceColor(color.NRGBA{0, 0, 0, 96}))
	p.IconColor = first(d.IconColor, p.IconColor, iconColor)
	p.Icon, p.ClearIcon = d.Icon.over(p.Icon), d.ClearIcon.over(p.ClearIcon)
	p.MatchCaseIcon, p.RegexIcon = d.MatchCaseIcon.over(p.MatchCaseIcon), d.RegexIcon.over(p.RegexIcon)
	clearFace := image.NewNineSliceColor(color.Transparent)
	if p.ClearButtonImage = d.ClearButtonImage.over(p.ClearButtonImage); p.ClearButtonImage == nil {
		p.ClearButtonImage = &ButtonImage{Idle: clearFace, Pressed: clearFace}
	}
	if p.ToggleImage = d.ToggleImage.over(p.ToggleImage); p.ToggleImage == nil && (s.toggles[0] || s.toggles[1]) {
		hover, on := image.NewNineSliceColor(color.NRGBA{255, 255, 255, 28}), image.NewNineSliceColor(color.NRGBA{255, 255, 255, 64})
		p.ToggleImage = &ButtonImage{Idle: clearFace, Hover: hover, Pressed: on, PressedHover: on}
	}
	if p.MatchCaseIcon == nil && s.toggles[0] {
		p.MatchCaseIcon = &GraphicImage{Idle: matchCaseIcon(p.IconColor)}
	}
	if p.RegexIcon == nil && s.toggles[1] {
		p.RegexIcon = &GraphicImage{Idle: regexIcon(p.IconColor)}
	}
	if p.Icon == nil {
		p.Icon = &GraphicImage{Idle: magnifier(p.IconColor)}
	}
	if p.ClearIcon == nil {
		p.ClearIcon = &GraphicImage{Idle: cross(p.IconColor)}
	}
	s.computedParams = p
}

// magnifier draws a magnifier 16 pixels wide, once.
func magnifier(c color.Color) *ebiten.Image {
	i := ebiten.NewImage(16, 16)
	vector.StrokeCircle(i, 6.5, 6.5, 5, 2, c, true)
	vector.StrokeLine(i, 10, 10, 15, 15, 2, c, true)
	return i
}

// cross draws a cross 12 pixels wide, once.
func cross(c color.Color) *ebiten.Image {
	i := ebiten.NewImage(12, 12)
	vector.StrokeLine(i, 2, 2, 10, 10, 2, c, true)
	vector.StrokeLine(i, 10, 2, 2, 10, 2, c, true)
	return i
}

// matchCaseIcon draws "Aa" 16 by 12 pixels, once.
func matchCaseIcon(c color.Color) *ebiten.Image {
	i := ebiten.NewImage(16, 12)
	vector.StrokeLine(i, 1, 11, 4, 1, 1.5, c, true) // A
	vector.StrokeLine(i, 4, 1, 7, 11, 1.5, c, true)
	vector.StrokeLine(i, 2.2, 7.5, 5.8, 7.5, 1.5, c, true)
	vector.StrokeCircle(i, 11.5, 8.5, 2.5, 1.5, c, true) // a
	vector.StrokeLine(i, 14, 5.5, 14, 11, 1.5, c, true)
	return i
}

// regexIcon draws ".*" 14 by 12 pixels, once.
func regexIcon(c color.Color) *ebiten.Image {
	i := ebiten.NewImage(14, 12)
	vector.FillCircle(i, 2.5, 10, 1.5, c, true)    // .
	vector.StrokeLine(i, 9, 1, 9, 9, 1.5, c, true) // *
	vector.StrokeLine(i, 5.5, 3, 12.5, 7, 1.5, c, true)
	vector.StrokeLine(i, 5.5, 7, 12.5, 3, 1.5, c, true)
	return i
}

func (s *SearchBar) createWidget() {
	columns, stretch := []bool{false, true, false}, 3
	for _, on := range s.toggles {
		if on {
			columns, stretch = append(columns, false), stretch+1
		}
	}
	s.container = NewContainer(
		ContainerOpts.WidgetOpts(s.widgetOpts...),
		ContainerOpts.Layout(NewGridLayout(
			GridLayoutOpts.Columns(stretch),
			GridLayoutOpts.Stretch(columns, []bool{true}),
			GridLayoutOpts.Spacing(6, 0),
			GridLayoutOpts.Padding(&Insets{Left: 8, Right: 6}),
		)),
	)
	s.widgetOpts = nil

	// The icon's and the clear button's images come as it is validated.
	middle := WidgetOpts.LayoutData(GridLayoutData{VerticalPosition: GridLayoutPositionCenter})
	s.icon = NewGraphic(GraphicOpts.Images(&GraphicImage{}), GraphicOpts.WidgetOpts(middle))
	none := image.NewNineSliceColor(color.Transparent)
	s.input = NewTextInput(append([]TextInputOpt{
		TextInputOpts.Image(&TextInputImage{Idle: none, Disabled: none}),
		TextInputOpts.WidgetOpts(middle),
	}, s.inputOpts...)...)
	s.clear = NewButton(
		ButtonOpts.Graphic(&GraphicImage{}),
		ButtonOpts.TextPadding(NewInsetsSimple(2)), // the theme's pads text: the cross in a square
		ButtonOpts.WidgetOpts(WidgetOpts.MinSize(20, 20), // a square, in the middle of the bar's height
			WidgetOpts.LayoutData(GridLayoutData{VerticalPosition: GridLayoutPositionCenter, MaxHeight: 20})),
		ButtonOpts.ClickedHandler(func(*ButtonClickedEventArgs) {
			s.Clear()
			s.input.Focus(true)
		}),
	)
	s.clear.GetWidget().SetVisibility(VisibilityHide)
	s.container.AddChild(s.icon, s.input, s.clear)
	if s.toggles[0] {
		s.caseToggle = s.newToggle("Match case", s.SetMatchCase)
		s.container.AddChild(s.caseToggle)
	}
	if s.toggles[1] {
		s.regexToggle = s.newToggle("Regular expression", s.SetRegex)
		s.container.AddChild(s.regexToggle)
	}
}

// newToggle returns a toggle after the text that calls set as it is
// switched, with a tooltip telling what it does.
func (s *SearchBar) newToggle(tip string, set func(bool)) *Button {
	t, _ := newTextToolTip(tip, nil, nil, nil, false)
	return NewButton(
		ButtonOpts.Graphic(&GraphicImage{}),
		ButtonOpts.ToggleMode(),
		ButtonOpts.TextPadding(NewInsetsSimple(2)),
		ButtonOpts.WidgetOpts(WidgetOpts.MinSize(22, 20), WidgetOpts.ToolTip(t),
			WidgetOpts.LayoutData(GridLayoutData{VerticalPosition: GridLayoutPositionCenter, MaxHeight: 20})),
		ButtonOpts.StateChangedHandler(func(a *ButtonChangedEventArgs) {
			if on := a.State == Checked; on != s.isOn(a.Button) {
				set(on)
			}
		}),
	)
}

// isOn reports whether what toggle b switches is on.
func (s *SearchBar) isOn(b *Button) bool {
	if b == s.caseToggle {
		return s.matchCase
	}
	return s.regex
}
