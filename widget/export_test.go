package widget

import (
	image2 "image"
	"image/color"
	"reflect"
	"slices"

	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/input"
	ebiten "github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/exp/textinput"
	text "github.com/hajimehoshi/ebiten/v2/text/v2"
)

// What the external tests reach inside the package.

type ColorSwatch = colorSwatch
type Ellipsis = ellipsis

// Fit cuts s as a Text's or a Table's ellipsis does.
func (e *ellipsis) Fit(s string, face *text.Face, width int) string { return e.fit(s, face, width) }

var EachGIFFrame = eachGIFFrame
var FontAdvanceAt = fontAdvanceAt
var FontStringIndex = fontStringIndex
var FreeTextSlot = freeTextSlot
var HsvToRGB = hsvToRGB
var HueTrack = hueTrack
var JoinPieces = joinPieces
var RgbToHSV = rgbToHSV
var RingPixels = ringPixels

type TextPage = textPage

const TextPageMaxSlot = textPageMaxSlot

var WordBounds = wordBounds

const TextPageSize = textPageSize

type TextSlot = textSlot
type ThemedPanel = themedPanel

func (x *Button) ComputedParams() *ButtonParams                       { return &x.computedParams }
func (x *Button) AttentionTick() int                                  { return x.attentionState.tick }
func (x *Button) AttentionLevel() float64                             { return x.attentionLevel() }
func (x *Button) TextColorShown() color.Color                         { return x.text.computedParams.Color }
func (x *Button) Graphic() *Graphic                                   { return x.graphic }
func (x *Button) Hovering() bool                                      { return x.hover.on }
func (x *Button) ImageShown() *image.NineSlice                        { return x.imageShown() }
func (x *Checkbox) BoxRect() image2.Rectangle                         { return x.box }
func (x *Button) TextLabel() string                                   { return x.textLabel }
func (x *Caret) Visible() bool                                        { return x.visible }
func (x *UIState) Raised() int                                        { return len(x.raised) }
func (x *Checkbox) ComputedParams() *CheckboxParams                   { return &x.computedParams }
func (x *Checkbox) CurrentImage() *image.NineSlice                    { return x.currentImage() }
func (x *ColorPicker) Container() *Container                          { return x.container }
func (x *ColorPicker) Ring() *ebiten.Image                            { return x.ring }
func (x *ColorPicker) Slider() *Slider                                { x.init.Do(); return x.slider }
func (x *ColorPicker) Square() *colorSquare                           { return x.square }
func (x *ColorPicker) SwatchFrames() [2][2]*image.NineSlice           { return x.swatchFrames }
func (x *ColorPicker) Wheel() *colorWheel                             { return x.wheel }
func (x *ComboButton) Button() *Button                                { return x.button }
func (x *ComboButton) Content() HasWidget                             { return x.content }
func (x *Container) ChildrenForTest() []PreferredSizeLocateableWidget { return x.children }
func (x *Container) EffectBuffer() *ebiten.Image                      { return x.effectBuffer }
func (x *Container) Widget() *Widget                                  { return x.widget }
func (x *Dialog) Contents() *themedPanel                              { return x.contents }
func (x *Graphic) GifCurrentImage() int                               { return x.gifCurrentImage }
func (x *Graphic) ImageForTest() *ebiten.Image                        { return x.image() }
func (x *Label) Text() *Text                                          { return x.text }
func (x *List) ComputedParams() *ListParams                           { return &x.computedParams }
func (x *List) DefinedParams() *ListParams                            { return &x.definedParams }
func (x *List) FocusIndex() int                                       { return x.focusIndex }
func (x *List) HSlider() *Slider                                      { return x.pane.bars[axisX] }
func (x *List) Rows() *listRows                                       { return x.rows }
func (x *List) ScrollContainer() *ScrollContainer                     { return x.pane.view }
func (x *List) SetScrollTop(a0 float64)                               { x.setScrollTop(a0) }
func (x *List) VSlider() *Slider                                      { return x.pane.bars[axisY] }
func (x *Canvas) Filter() ebiten.Filter                               { return x.filtered() }
func (x *Canvas) Picture() *ebiten.Image                              { return x.picture }
func (x *Carousel) ComputedParams() *CarouselParams                   { return &x.computedParams }
func (x *Carousel) Dot() *ebiten.Image                                { return x.dot }
func (x *Carousel) DotRect(a0 int) image2.Rectangle                   { return x.dotRect(a0) }
func (x *Carousel) NextButton() *Button                               { return x.next }
func (x *Carousel) PageRect() image2.Rectangle                        { return x.pageRect() }
func (x *Carousel) PrevButton() *Button                               { return x.prev }
func (x *Loading) BandX() int                                         { return x.bandX() }
func (x *Loading) ComputedParams() *LoadingParams                     { return &x.computedParams }
func (x *Loading) Dot() *ebiten.Image                                 { return x.dot }
func (x *Loading) IndicatorRect() image2.Rectangle                    { return x.indicatorRect() }
func (x *Loading) Step() int                                          { return x.step() }
func (x *Loading) Tip() string                                        { return x.tip.Label }
func (x *Loading) TipText() *Text                                     { return x.tip }
func (x *ListComboButton) Button() *SelectComboButton                 { return x.button }
func (x *ListComboButton) DefinedParams() *ListComboButtonParams      { return &x.definedParams }
func (x *ListComboButton) List() *List                                { return x.list }
func (x *ListParams) EntrySelectedColor() *ButtonImage                { return x.entrySelectedColor }
func (x *ListParams) EntryUnselectedColor() *ButtonImage              { return x.entryUnselectedColor }
func (x *OnScreenKeyboard) Container() *themedPanel                   { return x.container }
func (x *OnScreenKeyboard) Letters() []*Button                        { return x.letters }
func (x *OnScreenKeyboard) Preview() *Text                            { return x.preview }
func (x *Panel) EffectShaderOp() *ebiten.DrawRectShaderOptions        { return &x.effectShaderOp }
func (x *SearchBar) ClearButton() *Button                             { return x.clear }
func (x *SearchBar) MatchCaseToggle() *Button                         { return x.caseToggle }
func (x *SearchBar) RegexToggle() *Button                             { return x.regexToggle }

// IconRect is where a button's icon shows.
func (x *Button) IconRect() image2.Rectangle                       { return x.graphic.GetWidget().Rect }
func (x *SearchBar) ComputedParams() *SearchBarParams              { return &x.computedParams }
func (x *SearchBar) Icon() *Graphic                                { return x.icon }
func (x *ScrollContainer) Image() *ScrollContainerImage            { return x.image }
func (x *ScrollContainer) RenderBuffer() *image.MaskedRenderBuffer { return x.renderBuf }
func (x *SelectComboButton) Button() *ComboButton                  { return x.button }
func (x *Table) CellText(i, col int) string {
	r := x.list.rows
	for _, lr := range r.labels {
		if lr.entry == i {
			return lr.row.(*tableRow).cells[col].Label
		}
	}
	return ""
}
func (x *Table) ComputedParams() *TableParams { return &x.computedParams }
func (x *Table) Header() *tableHeader         { return x.header }
func (x *Table) List() *List                  { return x.list }
func (x *Table) RowHighlighted(i int) bool {
	for _, lr := range x.list.rows.labels {
		if lr.entry == i {
			return lr.row.(*tableRow).highlighted
		}
	}
	return false
}
func (x *tableHeader) CellRect(i int) image2.Rectangle { return x.cellRect(i) }
func (x *tableHeader) Text(i int) string               { return x.texts[i].Label }

// Hover and Pressed are the header's columns hovered and pressed, -1 for
// none; Span the header as wide as the body; CutTip the table's tooltip
// with a cut header's or cell's text.
func (x *tableHeader) Face(i int) *image.NineSlice                      { return x.face(i) }
func (x *tableHeader) Hover() int                                       { return x.hover }
func (x *tableHeader) Pressed() int                                     { return x.pressed }
func (x *tableHeader) Span() image2.Rectangle                           { return x.span() }
func (x *Table) CutTip() *ToolTip                                       { return x.cut.tip }
func (x *TabBook) BtnContainer() *Container                             { return x.btnContainer }
func (x *TabBook) Arrows() [2]*Button                                   { return x.arrows }
func (x *TabBook) TabView() *ScrollContainer                            { return x.tabView }
func (x *TabBook) FlipBook() *FlipBook                                  { return x.flipBook }
func (x *TabBook) TabToButton() map[*TabBookTab]*Button                 { return x.tabToButton }
func (x *TabBook) Tabs() []*TabBookTab                                  { return x.tabs }
func (x *TextInput) Pane() *ScrollPane                                  { return x.pane }
func (x *Text) ColorStackSize() int                                     { return x.colorList.Size() }
func (x *Text) Cache() *textCache                                       { return x.cache }
func (x *Text) ComputedParams() *TextParams                             { return &x.computedParams }
func (x *Text) LinePieces() []*bbCodeText                               { return x.linePieces }
func (x *Checklist) ItemsHeld() []ChecklistItem                         { return x.items }
func (x *Checklist) RowsHeld() []checklistRow                           { return x.rows }
func (x *Text) Glyphs() []text.Glyph                                    { return x.glyphs }
func (x *Text) Measurements() *textMeasurements                         { return &x.measurements }
func (x *TextArea) HSlider() *Slider                                    { return x.pane.bars[axisX] }
func (x *TextArea) ScrollContainer() *ScrollContainer                   { return x.pane.view }
func (x *TextArea) VSlider() *Slider                                    { return x.pane.bars[axisY] }
func (x *TextArea) Text() *Text                                         { return x.text }
func (x *TextInput) CaretRect() image2.Rectangle                        { return x.caretRect }
func (x *TextInput) RenderBuffer() *image.MaskedRenderBuffer            { return x.renderBuf }
func (x *TextInput) CommitIME(a0 string, a1 bool, a2 string, a3 string) { x.commitIME(a0, a1, a2, a3) }
func (x *TextInput) Compose(a0 string, a1 int)                          { x.compose(a0, a1) }
func (x *TextInput) Composer() *textinput.Composer                      { return &x.composer }
func (x *TextInput) ComputedParams() *TextInputParams                   { return &x.computedParams }
func (x *TextInput) CursorPosition() int                                { return x.cursorPosition }
func (x *TextInput) ImeSession() *textinput.SessionOptions              { return x.imeSession() }
func (x *TextInput) StateImage() *image.NineSlice                       { return x.stateImage() }
func (x *TextInput) CaretColor() color.Color                            { return x.caret.Color }
func (x *TextInput) Text() *Text                                        { return x.text }
func (x *TextInput) Wrap()                                              { x.wrappedLines() }
func (x *TextInput) WrappedLines() []string {
	lines := x.wrappedLines()
	s := make([]string, 0, len(lines))
	for _, l := range lines {
		s = append(s, l.text)
	}
	return s
}
func (x *ToolTip) Content() Containerer    { return x.content }
func (x *Widget) LongPressDuration() int   { return updatesIn(x.longPressDuration) }
func (x *Window) Layer() *input.Layer      { return &x.layer }
func (x *bbCodeText) Glyphs() []text.Glyph { return x.glyphs }
func (x *bbCodeText) Text() string         { return x.text }
func (x *bbCodeText) Color() color.Color   { return x.color }

// Link is the id of the link the block is in, "" for none.
func (x *bbCodeText) Link() string {
	if x.linkValue == nil {
		return ""
	}
	return x.linkValue.id
}
func (x *colorSquare) Widget() *Widget                                  { return x.widget }
func (x *colorSwatch) Chosen() bool                                     { return x.chosen() }
func (x *colorSwatch) Fill() *image.NineSlice                           { return x.fill }
func (x *colorSwatch) Widget() *Widget                                  { return x.widget }
func (x *colorWheel) Widget() *Widget                                   { return x.widget }
func (x *listLabelRow) Entry() int                                      { return x.entry }
func (x *listLabelRow) Text() *Text                                     { return x.text }
func (x *listRows) Background(a0 int) *image.NineSlice                  { return x.background(a0) }
func (x *listRows) Labels() []listLabelRow                              { return x.labels }
func (x *listRows) RowRect(a0 int) image2.Rectangle                     { return x.rowRect(a0) }
func (x *listRows) RowSpan(a0 int) (top int, bottom int)                { return x.rowSpan(a0) }
func (x *listRows) Widget() *Widget                                     { return x.widget }
func (x *listRows) Widgets() map[any]PreferredSizeLocateableWidget      { return x.widgets }
func (x *textCache) Image() *ebiten.Image                               { return x.image }
func (x *textCache) Own() *ebiten.Image                                 { return x.own }
func (x *textCache) Renders() int                                       { return x.renders }
func (x *textCache) Slot() *textSlot                                    { return x.slot }
func (x *textCache) TooLarge() bool                                     { return x.tooLarge }
func (x *textMeasurements) BoundingBoxWidth() float64                   { return x.boundingBoxWidth }
func (x *textMeasurements) Label() string                               { return x.label }
func (x *textMeasurements) LineHeight() float64                         { return x.lineHeight }
func (x *textMeasurements) ProcessedLineGlyphs() [][]text.Glyph         { return x.processedLineGlyphs }
func (x *textMeasurements) ProcessedLineTexts() []string                { return x.processedLineTexts }
func (x *textMeasurements) ProcessedLineWidths() []float64              { return x.processedLineWidths }
func (x *textMeasurements) ProcessedLines() [][]*bbCodeText             { return x.processedLines }
func (x *textMeasurements) ProcessedLinesLaid() []bool                  { return x.processedLinesLaid }
func (x *textPage) Alloc(a0 int, a1 int) *textSlot                      { return x.alloc(a0, a1) }
func (x *textPage) Free(a0 *textSlot)                                   { x.free(a0) }
func (x *textPage) Shelves() []textShelf                                { return x.shelves }
func (x *textPage) Used() int                                           { return x.used }
func (x *textSlot) Freed() bool                                         { return x.freed }
func (x *textSlot) Page() *textPage                                     { return x.page }
func (x *textSlot) Rect() image2.Rectangle                              { return x.rect }
func (x *themedPanel) ChildrenForTest() []PreferredSizeLocateableWidget { return x.children }
func (x *Container) ComputedParams() *PanelParams                       { return &x.computedParams }

// CachingUI returns the state of a UI whose texts draw from images of
// themselves, with text pages of its own.
func CachingUI() *UIState { return &UIState{textCache: true} }

// AllocTextSlot returns room for a w by h text on a page of ui's.
func AllocTextSlot(ui *UIState, w, h int) *textSlot { return ui.textPages.alloc(w, h) }

// SweepTextSlots sweeps ui's pages.
func SweepTextSlots(ui *UIState) { ui.textPages.sweep() }

// TextPageCount returns how many pages ui's text pool has.
func TextPageCount(ui *UIState) int { return len(ui.textPages.pages) }

// TextPageUsed returns how many slots page i of ui's gives out.
func TextPageUsed(ui *UIState, i int) int { return ui.textPages.pages[i].used }

// KeepTextSlot has the sweeps of s's pool look at s, as at a slot a text
// keeps.
func KeepTextSlot(s *textSlot) { s.page.pool.kept = append(s.page.pool.kept, s) }

// SetHoveredLink sets the link a text last had under the pointer.
func (x *Text) SetHoveredLink(b *bbCodeText) { x.hoveredLink = b.linkValue }

// ShownHovered reports whether the text draws b, a piece of a link, in the
// link's hover color.
func (x *Text) ShownHovered(b *bbCodeText) bool { return b.linkValue != nil && x.hovers(b.linkValue) }

// SetCursorPosition puts the caret before rune i.
func (x *TextInput) SetCursorPosition(i int) { x.cursorPosition = i }

// SetDragStartIndex starts a selection at rune i.
func (x *TextInput) SetDragStartIndex(i int) { x.dragStartIndex = i }

// SetLastInputText sets the text the input last reported as changed.
func (x *TextInput) SetLastInputText(s string) { x.lastInputText = s }

// UseIME has text inputs reach update and end in place of the platform's
// text input, and returns what puts the platform's back.
func UseIME(update func(*textinput.Composer) (bool, error), end func(*textinput.Composer, bool)) (restore func()) {
	oldUpdate, oldEnd := imeUpdate, imeEnd
	imeUpdate, imeEnd = update, end
	return func() { imeUpdate, imeEnd = oldUpdate, oldEnd }
}

// Handle returns the slider's handle.
func (x *Slider) Handle() *Button              { return x.handle }
func (x *Slider) TrackShown() *image.NineSlice { return x.trackImage() }

func (x *Checklist) ComputedParams() *ChecklistParams { return &x.computedParams }
func (x *Checklist) RowRect(i int) image2.Rectangle   { x.layout(); return x.rowRect(i) }
func (x *Checklist) RowShown(i int) bool              { x.layout(); return x.rows[i].h > 0 }
func (x *Checklist) Label(i int) *Text                { return x.rows[i].label }
func (x *Checklist) Detail(i int) *Text               { return x.rows[i].detail }
func (x *Checklist) TitleText() *Text                 { return x.titleText }
func (x *Checklist) ProgressText() *Text              { return x.progressText }
func (x *Checklist) Background(i int) *image.NineSlice {
	return x.background(i)
}
func (x *Checklist) MarkOf(i int) *ebiten.Image { return x.mark(x.items[i].State) }
func (x *Checklist) DrawnMarks() ChecklistMarks { return x.marks }
func (x *Checklist) FocusedRow() int            { return x.focused }

// Strikes returns the lines drawn through item i's label.
func (x *Checklist) Strikes(i int) []image2.Rectangle {
	if !x.strike || x.items[i].State != ChecklistDone {
		return nil
	}
	var s []image2.Rectangle
	for k := range x.rows[i].label.measurements.processedLineWidths {
		s = append(s, x.strikeRect(i, k))
	}
	return s
}

// Glyphs returns a text's glyphs as the cache lays it out.
func (x *GlyphCache) Glyphs(s string, face text.Face, layout text.LayoutOptions) []text.Glyph {
	return x.text(s, face, layout).glyphs
}

// Len returns how many texts the cache holds laid out.
func (x *GlyphCache) Len() int { return len(x.texts) }

// UIStateOf returns the state of the UI x is in, at the top of its tree;
// nil in no UI.
func (x *Widget) UIStateOf() *UIState { return x.uiStateOf() }

// SetMask gives the widget a mask, as a button ignoring its transparent
// pixels reads one from its image.
func (x *Widget) SetMask(mask []byte) { x.mask = mask }

// ComputedParams return the merged looks of the widgets whose looks the
// option table checks.
func (x *Label) ComputedParams() *LabelParams                     { return &x.computedParams }
func (x *ProgressBar) ComputedParams() *ProgressBarParams         { return &x.computedParams }
func (x *Slider) ComputedParams() *SliderParams                   { return &x.computedParams }
func (x *TabBook) ComputedParams() *TabBookParams                 { return &x.computedParams }
func (x *TextArea) ComputedParams() *TextAreaParams               { return &x.computedParams }
func (x *ListComboButton) ComputedParams() *ListComboButtonParams { return &x.computedParams }

// Overs are the looks' merges, by type, to test them alike: given over base.
var Overs = map[reflect.Type]func(given, base any) any{
	reflect.TypeFor[ButtonImage]():          func(g, b any) any { return g.(*ButtonImage).over(b.(*ButtonImage)) },
	reflect.TypeFor[ButtonTextColor]():      func(g, b any) any { return g.(*ButtonTextColor).over(b.(*ButtonTextColor)) },
	reflect.TypeFor[GraphicImage]():         func(g, b any) any { return g.(*GraphicImage).over(b.(*GraphicImage)) },
	reflect.TypeFor[LabelColor]():           func(g, b any) any { return g.(*LabelColor).over(b.(*LabelColor)) },
	reflect.TypeFor[CheckboxImage]():        func(g, b any) any { return g.(*CheckboxImage).over(b.(*CheckboxImage)) },
	reflect.TypeFor[ListEntryColor]():       func(g, b any) any { return g.(*ListEntryColor).over(b.(*ListEntryColor)) },
	reflect.TypeFor[ListEntryImage]():       func(g, b any) any { return g.(*ListEntryImage).over(b.(*ListEntryImage)) },
	reflect.TypeFor[ProgressBarImage]():     func(g, b any) any { return g.(*ProgressBarImage).over(b.(*ProgressBarImage)) },
	reflect.TypeFor[SliderTrackImage]():     func(g, b any) any { return g.(*SliderTrackImage).over(b.(*SliderTrackImage)) },
	reflect.TypeFor[ScrollContainerImage](): func(g, b any) any { return g.(*ScrollContainerImage).over(b.(*ScrollContainerImage)) },
	reflect.TypeFor[TextInputImage]():       func(g, b any) any { return g.(*TextInputImage).over(b.(*TextInputImage)) },
	reflect.TypeFor[TextInputColor]():       func(g, b any) any { return g.(*TextInputColor).over(b.(*TextInputColor)) },
	reflect.TypeFor[TextLinkColor]():        func(g, b any) any { return g.(*TextLinkColor).over(b.(*TextLinkColor)) },
	reflect.TypeFor[SliderParams]():         func(g, b any) any { return g.(*SliderParams).over(b.(*SliderParams)) },
	reflect.TypeFor[LabelParams]():          func(g, b any) any { return g.(*LabelParams).over(b.(*LabelParams)) },
	reflect.TypeFor[ButtonParams]():         func(g, b any) any { return g.(*ButtonParams).over(b.(*ButtonParams)) },
	reflect.TypeFor[ListParams]():           func(g, b any) any { return g.(*ListParams).over(b.(*ListParams)) },
	reflect.TypeFor[WindowParams]():         func(g, b any) any { return g.(*WindowParams).over(b.(*WindowParams)) },
	reflect.TypeFor[ProgressBarParams]():    func(g, b any) any { return g.(*ProgressBarParams).over(b.(*ProgressBarParams)) },
	reflect.TypeFor[PromptParams]():         func(g, b any) any { return g.(*PromptParams).over(b.(*PromptParams)) },
	reflect.TypeFor[KnobParams]():           func(g, b any) any { return g.(*KnobParams).over(b.(*KnobParams)) },
	reflect.TypeFor[KnobImage]():            func(g, b any) any { return g.(*KnobImage).over(b.(*KnobImage)) },
	reflect.TypeFor[ProgressBarMarkImage](): func(g, b any) any { return g.(*ProgressBarMarkImage).over(b.(*ProgressBarMarkImage)) },
}

// TitleText and TitleButtons are a window's title bar's text and buttons, as Title builds them.
func (x *Window) TitleText() *Text { return x.title.text }
func (x *Window) TitleButtons() (closeButton, minimizeButton *Button) {
	return x.title.close, x.title.minimize
}

// DrawnLines are a text's lines as it draws them, cut by an ellipsis;
// CutTip the tooltip showing it whole while one cuts it, else nil;
// MarqueeOffset how far a marquee has scrolled.
func (x *Text) DrawnLines() []string { return x.measurements.processedLineTexts }
func (x *Text) CutTip() *ToolTip {
	if x.cut.on == nil {
		return nil
	}
	return x.cut.tip
}
func (x *Text) MarqueeOffset() float64 { return x.marquee.offset }

// Window is the window a tooltip shows in.
func (x *ToolTip) Window() *Window { return x.window }

// MarkRects are where a slider's marks were last drawn, MarkLabels their
// labels, nil for none; Orientation the slider's.
func (x *Slider) MarkRects() []image2.Rectangle { return x.ticks }
func (x *Slider) MarkLabels() []*Text           { return x.markLabels }
func (x *Slider) Orientation() Direction        { return *x.computedParams.Orientation }

// CapText and ActionText are a prompt's texts, in its cap and after it;
// CapRect where its cap shows; Caps each device's cap.
func (x *Prompt) CapText() *Text            { return x.capText }
func (x *Prompt) ActionText() *Text         { return x.text }
func (x *Prompt) CapRect() image2.Rectangle { return x.capRect }
func (x *Prompt) Caps() [2]*ebiten.Image    { return x.caps }

// Drawn are the face and the indicator a knob shows.
func (x *Knob) Drawn() (face, indicator *ebiten.Image) {
	return x.face(), first(x.computedParams.Indicator, x.pointer)
}

// LabelText is a progress bar's label, as Label shows it.
func (x *ProgressBar) LabelText() *Text { return x.label }

// Grip is a window's grip, as ResizeGrip shows it, and nil without one;
// GripIcon its icon.
func (x *Window) Grip() *Widget {
	if x.grip == nil {
		return nil
	}
	return x.grip.widget
}
func (x *Window) GripIcon() *ebiten.Image { return x.grip.icon }

// SparePiecesHold reports whether a piece a text keeps for reuse, not in
// use, holds anything.
func (x *Text) SparePiecesHold() bool {
	return slices.ContainsFunc(x.pieces[x.used:], func(p *bbCodeText) bool {
		return p.text != "" || p.glyphs != nil || p.color != nil || p.linkValue != nil || p.width != 0
	})
}

// LinesHeld reports whether a text's lines or their glyphs hold anything
// past their length.
func (x *textMeasurements) LinesHeld() bool {
	lines, glyphs := x.processedLines, x.processedLineGlyphs
	return slices.ContainsFunc(lines[len(lines):cap(lines)], func(l []*bbCodeText) bool { return l != nil }) ||
		slices.ContainsFunc(glyphs[len(glyphs):cap(glyphs)], func(g []text.Glyph) bool { return g != nil })
}
