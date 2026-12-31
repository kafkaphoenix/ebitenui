package widget

import (
	"image"
	"image/color"
	"maps"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/ebitenui/ebitenui/event"
	"github.com/ebitenui/ebitenui/input"
	"github.com/ebitenui/ebitenui/utilities/colorutil"
	"github.com/frustra/bbcode"
	"github.com/go-text/typesetting/segmenter"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

// ColorTag is the BBCode tag of a color: [color=#FFFFFF]text[/color].
const ColorTag = "color"

// LinkTag is the BBCode tag of a link: [link=id]text[/link].
const LinkTag = "link"

// TextParams are a text's look: its face, color, padding, link colors,
// placing and shadow. A field left nil takes its theme's (Theme.TextTheme),
// then the theme's face and text color.
type TextParams struct {
	Face      *text.Face
	Color     color.Color
	Padding   *Insets
	LinkColor *TextLinkColor
	Position  *TextPositioning
	Shadow    *TextShadow
}

// TextShadow is a copy of the text drawn under it, in Color, moved by
// OffsetX and OffsetY pixels: a drop shadow, or with no offset and a
// slightly larger look, a halo. It doesn't change the text's size in a
// layout.
type TextShadow struct {
	Color   color.Color
	OffsetX float64
	OffsetY float64
}

// Text shows a label in a face and color, on one line or wrapped at
// MaxWidth, placed within its rectangle; it can take BBCode's colors and
// links, and cut, wrap or scroll a line too long for its room.
type Text struct {
	definedParams  TextParams
	computedParams TextParams
	Label          string
	MaxWidth       float64
	ProcessBBCode  bool
	StripBBCode    bool

	widgetOpts []Opt
	noShadow   bool // SetShadow(nil): none, whatever its theme's

	init         *multiOnce
	widget       *Widget
	measurements textMeasurements
	measured     int           // measurements made, so an image of the text knows when it is stale
	told         [2]float64    // the size measured as it last told a layout its size (PreferredSize)
	toldOnce     bool          // whether a layout asked it
	cache        *textCache    // the text as an image, with its UI's TextCache
	tagColors    []color.Color // the colors of the color tags open, the innermost last (tagColor)
	tagLinks     []*linkData   // the link tags open, the innermost last (tagLink)
	hoveredLink  *linkData     // the link the pointer was on as it last updated, nil for none
	oneColor     bool          // its BBCode's colors and links drawn in its own color, as a disabled button's
	glyphOp      ebiten.DrawImageOptions
	segmenter    segmenter.Segmenter // finds where a wrapped line may break
	glyphs       []text.Glyph        // every line's or piece's glyphs, reused by each measure

	// Reused by each measure: the pieces of text it lays out, pieces[:used]
	// in use, every line's pieces in order, each line a run of them, and a
	// line's one block when it has no tags.
	pieces     []*bbCodeText
	used       int
	linePieces []*bbCodeText
	blocks     []*bbCodeText

	// Reused by wrapBlocks: a line's runes, where each starts in its block,
	// where its blocks end, and the pieces of one segment.
	wrapRunes []rune
	wrapAt    []int
	wrapEnds  []int
	wrapParts []wrapPiece

	// What it does with a line longer than its room (Overflow): a
	// marquee's scroll, the ellipsis cutting it and its tooltip with the
	// whole text (the ellipsis made as it first cuts, as few texts do).
	overflow TextOverflow
	marquee  textMarquee
	ellipsis *ellipsis
	cut      cutTip

	links *textLinks // its links as focus stops, made as it first gives them or an option sets them

	LinkClickedEvent       *event.Event
	LinkCursorEnteredEvent *event.Event
	LinkCursorExitedEvent  *event.Event
}

type textMeasurements struct {
	label         string
	face          *text.Face
	metrics       text.Metrics // the face's metrics when measured
	maxWidth      float64
	ProcessBBCode bool
	stripBBCode   bool
	links         int     // the label's links, counted as they open
	room          float64 // the room an ellipsis cut the lines to, -1 for none
	wrapRoom      float64 // the width a wrapping text's lines wrapped at, -1 for none
	cut           bool    // whether it cut a line

	processedLines      [][]*bbCodeText
	processedLineWidths []float64
	processedLineTexts  []string       // each line's text, when not processing BBCode
	processedLineGlyphs [][]text.Glyph // each line's glyphs, when not processing BBCode
	processedLinesLaid  []bool         // whether each line's glyphs are laid out
	lineHeight          float64
	ascent              float64
	boundingBoxWidth    float64
	boundingBoxHeight   float64
}

type bbCodeText struct {
	text      string
	width     float64      // measured when wrapped
	glyphs    []text.Glyph // laid out when processing BBCode and first drawn
	color     color.Color  // its color tag's; nil in none, for the text's own (pieceColor)
	linkValue *linkData
}

// linkData is a link of a label, as measured.
type linkData struct {
	id   string
	text string
	args map[string]string
	n    int // which of the label's links it is, from 0
}

// sameLink reports whether a and b, links perhaps measured apart, are the
// same link of the label: the same of its links, by the same id.
func sameLink(a, b *linkData) bool {
	return a == b || a != nil && b != nil && a.n == b.n && a.id == b.id
}

// TextLinkColor is the color of a text's links, idle and hovered.
type TextLinkColor struct {
	Idle  color.Color
	Hover color.Color
}

// LinkEventArgs are the arguments of a text's link events: the text, the
// link's id, text and arguments, and where the pointer is off the text's
// top left corner; for a link the keys or a gamepad follow, where the
// link's top left corner is.
type LinkEventArgs struct {
	Text    *Text
	ID      string
	Value   string
	Args    map[string]string
	OffsetX int
	OffsetY int
}

// LinkHandlerFunc is a function told of a link of a text clicked, entered
// or left (TextOpts.LinkClickedHandler and the like).
type LinkHandlerFunc func(args *LinkEventArgs)

// TextPosition is where a text sits along an axis of its room: at its
// start, center or end.
type TextPosition int

const (
	// TextPositionStart puts the text at the start: left, or top.
	TextPositionStart = TextPosition(iota)
	// TextPositionCenter puts the text in the middle.
	TextPositionCenter
	// TextPositionEnd puts the text at the end: right, or bottom.
	TextPositionEnd
)

// TextPositioning is where a text sits in its room, up and down and across.
type TextPositioning struct {
	VTextPosition TextPosition
	HTextPosition TextPosition
}

// TextOpt is an option of NewText: it configures the text.
type TextOpt func(t *Text)

// TextOptions is the type of TextOpts, whose methods are the options of
// NewText.
type TextOptions struct {
}

// TextOpts holds the options of NewText.
var TextOpts TextOptions

// NewText makes a text with the given options. Its look comes from its
// options, then its UI's theme; Validate panics if it has no face or color.
func NewText(opts ...TextOpt) *Text {
	t := &Text{
		init:                   &multiOnce{},
		LinkClickedEvent:       &event.Event{},
		LinkCursorEnteredEvent: &event.Event{},
		LinkCursorExitedEvent:  &event.Event{},
		marquee:                textMarquee{speed: 30, wait: time.Second},
	}

	t.init.Append(t.createWidget)

	for _, o := range opts {
		o(t)
	}

	return t
}

// Validate takes the text's look from its options, its theme and the
// defaults; it panics if it has no face or color.
func (t *Text) Validate() {
	t.init.Do()
	t.populateComputedParams()

	if t.computedParams.Color == nil {
		panic("Text: Color is required.")
	}
	if t.computedParams.Face == nil {
		panic("Text: Face is required.")
	}
}

// populateComputedParams merges the text's look: its options over its
// theme's text look over the theme's face and text color; link colors
// state by state.
func (t *Text) populateComputedParams() {
	p := TextParams{}
	if theme := t.widget.GetTheme(); theme != nil {
		p.Face, p.Color = theme.DefaultFace, theme.DefaultTextColor
		if tt := theme.TextTheme; tt != nil {
			p.Face, p.Color = first(tt.Face, p.Face), first(tt.Color, p.Color)
			p.Padding, p.LinkColor, p.Position, p.Shadow = tt.Padding, tt.LinkColor, tt.Position, tt.Shadow
		}
	}
	d := t.definedParams
	p.Face, p.Color = first(d.Face, p.Face), first(d.Color, p.Color)
	p.Padding, p.Position = first(d.Padding, p.Padding, &Insets{}), first(d.Position, p.Position, &TextPositioning{})
	p.Shadow = first(d.Shadow, p.Shadow)
	if t.noShadow {
		p.Shadow = nil
	}
	if p.LinkColor = d.LinkColor.over(p.LinkColor); p.LinkColor == nil {
		p.LinkColor = &TextLinkColor{
			Idle:  color.NRGBA{R: 0, G: 0, B: 250, A: 255},
			Hover: color.NRGBA{R: 255, G: 0, B: 250, A: 255},
		}
	}
	t.computedParams = p
}

// WidgetOpts sets the options of the text's widget.
func (o TextOptions) WidgetOpts(opts ...Opt) TextOpt {
	return func(t *Text) {
		t.widgetOpts = append(t.widgetOpts, opts...)
	}
}

// Text combines three options: TextLabel, TextFace and TextColor.
// It can be used for the inline configurations of Text object while
// separate functions are useful for a multi-step configuration.
func (o TextOptions) Text(label string, face *text.Face, color color.Color) TextOpt {
	return func(t *Text) {
		t.Label = label
		t.definedParams.Face = face
		t.definedParams.Color = color
	}
}

// TextLabel sets the text's label.
func (o TextOptions) TextLabel(label string) TextOpt {
	return func(t *Text) {
		t.Label = label
	}
}

// TextFace sets the text's face; it is required, here or by the theme.
func (o TextOptions) TextFace(face *text.Face) TextOpt {
	return func(t *Text) {
		t.definedParams.Face = face
	}
}

// TextColor sets the text's color; it is required, here or by the theme.
func (o TextOptions) TextColor(color color.Color) TextOpt {
	return func(t *Text) {
		t.definedParams.Color = color
	}
}

// Padding sets the room around the text.
func (o TextOptions) Padding(padding *Insets) TextOpt {
	return func(t *Text) {
		t.definedParams.Padding = padding
	}
}

// Shadow draws the text over a copy of itself in c, moved by dx and dy
// pixels.
func (o TextOptions) Shadow(c color.Color, dx, dy float64) TextOpt {
	return func(t *Text) {
		t.definedParams.Shadow = &TextShadow{Color: c, OffsetX: dx, OffsetY: dy}
	}
}

// Position sets where the text sits in its room, across (h) and up and down
// (v); at the start of both by default.
func (o TextOptions) Position(h TextPosition, v TextPosition) TextOpt {
	return func(t *Text) {
		t.definedParams.Position = &TextPositioning{
			HTextPosition: h,
			VTextPosition: v,
		}
	}
}

// ProcessBBCode sets whether the text takes these BBCode tags:
//   - [color=#FFFFFF]text[/color] draws text in a color, written as CSS
//     writes it: an optional # and three, four, six or eight hex digits
//     (#fff, #ffff, #ffffff, #ffffffff; colorutil.HexToColor); a color
//     tag naming no color keeps the color it is in;
//   - [link=id name1=value1 ... nameN=valueN]text[/link] makes text a link,
//     telling its handlers its id, its arguments, named in lower case, and
//     its text.
//
// A color or a link goes on over the lines after the one it opens on until
// its tag ends it, and ends with the label. Other tags show as written,
// unless stripped.
func (o TextOptions) ProcessBBCode(processBBCode bool) TextOpt {
	return func(t *Text) {
		t.ProcessBBCode = processBBCode
	}
}

// StripBBCode sets whether the text leaves out the BBCode tags it would
// show as written: tags other than color and link, and, when it does not
// process BBCode, those too.
func (o TextOptions) StripBBCode(stripBBCode bool) TextOpt {
	return func(t *Text) {
		t.StripBBCode = stripBBCode
	}
}

// LinkColor sets the colors of the text's links, idle and hovered; with
// ProcessBBCode only. Nil keeps the theme's.
func (o TextOptions) LinkColor(linkColor *TextLinkColor) TextOpt {
	return func(t *Text) {
		if linkColor != nil {
			t.definedParams.LinkColor = linkColor
		}
	}
}

// MaxWidth sets the max width the text will allow before wrapping to the next line.
func (o TextOptions) MaxWidth(maxWidth float64) TextOpt {
	return func(t *Text) {
		t.MaxWidth = maxWidth
	}
}

// LinkClickedHandler sets a function told of a link clicked
// (LinkClickedEvent); with ProcessBBCode only.
func (o TextOptions) LinkClickedHandler(f LinkHandlerFunc) TextOpt {
	return func(b *Text) {
		if f != nil {
			b.LinkClickedEvent.AddHandler(event.WrapHandler(f))
		}
	}
}

// LinkCursorEnteredHandler sets a function told of the pointer entering a
// link (LinkCursorEnteredEvent); with ProcessBBCode only.
func (o TextOptions) LinkCursorEnteredHandler(f LinkHandlerFunc) TextOpt {
	return func(b *Text) {
		if f != nil {
			b.LinkCursorEnteredEvent.AddHandler(event.WrapHandler(f))
		}
	}
}

// LinkCursorExitedHandler sets a function told of the pointer leaving a
// link (LinkCursorExitedEvent); with ProcessBBCode only.
func (o TextOptions) LinkCursorExitedHandler(f LinkHandlerFunc) TextOpt {
	return func(b *Text) {
		if f != nil {
			b.LinkCursorExitedEvent.AddHandler(event.WrapHandler(f))
		}
	}
}

// SetLabel sets the label, its parents laid out for its new size in the
// frame it comes, even from a handler or after the interface's update; a
// Label set in place is laid out from the text's next update, or as it is
// measured (PreferredSize), whichever comes first.
func (t *Text) SetLabel(label string) {
	t.init.Do()
	t.Label = label
	if t.computedParams.Face != nil { // measured once it has a face
		t.relayoutIfResized()
	}
}

// SetLabelBytes sets the label to the text in b, as SetLabel, making a new
// string only when it differs from the label: a label built in a buffer
// the game keeps and rebuilds each frame, as a readout, allocates only when
// what it shows changes. b is not kept.
func (t *Text) SetLabelBytes(b []byte) {
	if string(b) != t.Label { // compared without a copy
		t.SetLabel(string(b))
	}
}

// SetColor sets the text's color; nil takes its theme's.
func (t *Text) SetColor(color color.Color) {
	setTextParam(t, &t.definedParams.Color, &t.computedParams.Color, color)
}

// setTextParam sets one of t's params, as Validate would: defined and
// computed to v, or, for nil, computed to what its theme and the defaults
// give.
func setTextParam[T comparable](t *Text, defined, computed *T, v T) {
	*defined, *computed = v, v
	var none T
	if v == none {
		t.init.Do()
		t.populateComputedParams()
	}
}

// SetFace sets the face the text is drawn in, its parents laid out for its
// new size in the frame it comes, as SetLabel. Text lays itself out again
// when the face's metrics change, as when its size changes in place; call
// SetFace after other changes to the same face, such as its variations,
// features or Unicode ranges. Nil takes its theme's face.
func (t *Text) SetFace(face *text.Face) {
	setTextParam(t, &t.definedParams.Face, &t.computedParams.Face, face)
	t.measurements.face = nil
	if t.computedParams.Face != nil { // measured once it has a face
		t.relayoutIfResized()
	}
}

// SetShadow sets the text's shadow; nil draws none, whatever its theme's.
func (t *Text) SetShadow(shadow *TextShadow) {
	t.noShadow = shadow == nil
	t.definedParams.Shadow = shadow
	t.computedParams.Shadow = shadow
}

// SetPadding sets the room around the text, its parents laid out for its
// new size in the frame it comes; nil takes its theme's.
func (t *Text) SetPadding(padding *Insets) {
	t.init.Do()
	was := t.computedParams.Padding
	setTextParam(t, &t.definedParams.Padding, &t.computedParams.Padding, padding)
	if p := t.computedParams.Padding; was == nil || p == nil || *p != *was {
		t.widget.RelayoutTree() // its size is its text's and its padding's
	}
}

// SetPosition sets where the text sits in its room; nil takes its theme's.
func (t *Text) SetPosition(position *TextPositioning) {
	setTextParam(t, &t.definedParams.Position, &t.computedParams.Position, position)
}

// GetWidget returns the text's widget.
func (t *Text) GetWidget() *Widget {
	t.init.Do()
	return t.widget
}

// SetLocation places the text in rect, asking its parents to lay out
// again when it is taller or shorter there than it last told them, as a
// text wrapping at another width.
func (t *Text) SetLocation(rect image.Rectangle) {
	t.init.Do()
	t.widget.Rect = rect
	if t.computedParams.Face == nil { // measured with a face
		return
	}
	if t.measure(); t.measurements.boundingBoxHeight != t.told[1] {
		t.told[1] = t.measurements.boundingBoxHeight
		t.widget.RelayoutTree()
	}
}

// PreferredSize is the size of the text as measured, wrapped at MaxWidth,
// with its padding: at least its widget's minimum size. A size other than
// the one it last told has its parents laid out for it, whoever measures:
// a game measuring a Label set in place takes nothing from its layout.
func (t *Text) PreferredSize() (int, int) {
	t.init.Do()
	if t.computedParams.Padding == nil { // not validated yet, as before it joins a UI
		t.populateComputedParams()
	}
	var tw, th float64
	if t.computedParams.Face != nil { // with no face yet, no text to measure
		t.measure()
		size := [2]float64{t.measurements.boundingBoxWidth, t.measurements.boundingBoxHeight}
		if t.toldOnce && size != t.told {
			t.widget.RelayoutTree() // measured anew by the game, as a Label set in place: the layout that placed it is told too
		}
		t.told, t.toldOnce = size, true
		tw, th = size[0], size[1]
	}
	w := int(math.Ceil(tw)) + t.computedParams.Padding.Left + t.computedParams.Padding.Right
	h := int(math.Ceil(th)) + t.computedParams.Padding.Top + t.computedParams.Padding.Bottom

	return t.widget.atLeastMin(w, h)
}

// Render draws the text, its shadow under it.
func (t *Text) Render(screen *ebiten.Image) {
	t.init.Do()
	t.widget.Render(screen)
	t.draw(screen)
	t.drawLinkFocus(screen)
}

// Update asks for a layout when the text's size changed, runs its overflow
// (the cut text's tooltip, the marquee), tells of its links while shown,
// and follows the link holding the focus as Press goes down.
func (t *Text) Update(updObj *UpdateObject) {
	t.init.Do()

	t.relayoutIfResized()
	switch t.overflow {
	case TextOverflowEllipsis:
		t.showCutTip()
	case TextOverflowMarquee:
		t.scrollMarquee()
	case TextOverflowNone, TextOverflowWrap: // wrapped as it is measured
	}
	t.widget.Update(updObj)
	if t.ProcessBBCode && t.widget.IsVisible() { // links take the pointer only shown
		t.handleLinkEvents()
	}
	t.updateFocusedLink()
}

// relayoutIfResized asks the text's parents to lay out again, once, when
// its size is no longer the one it last told a layout, such as after a
// change of label, face or wrapping width, or a wrapping text's room, even
// measured as it drew; before a layout asked it, when its size changes.
func (t *Text) relayoutIfResized() {
	before := [2]float64{t.measurements.boundingBoxWidth, t.measurements.boundingBoxHeight}
	t.measure()
	size := [2]float64{t.measurements.boundingBoxWidth, t.measurements.boundingBoxHeight}
	switch {
	case t.toldOnce && size != t.told:
		t.told = size
		t.widget.RelayoutTree()
	case !t.toldOnce && size != before:
		t.widget.RelayoutTree()
	}
}

// handleLinkEvents hovers and clicks the link under the pointer, where draw
// draws it, telling of a link entered or left only as the pointer enters
// or leaves it, its label changing or not.
func (t *Text) handleLinkEvents() {
	was, is := t.hoveredLink, (*linkData)(nil)
	if piece := t.linkAtPointer(); piece != nil {
		is = piece.linkValue
		t.widget.Input().SetCursorShape(input.CursorPointer)
		t.widget.claimHover()
	}
	if was != nil && (is == nil || !sameLink(is, was)) {
		t.fireLink(t.LinkCursorExitedEvent, was, t.widget.cursorOffset())
	}
	if is != nil && (was == nil || !sameLink(is, was)) {
		t.fireLink(t.LinkCursorEnteredEvent, is, t.widget.cursorOffset())
	}
	if is != nil && t.widget.Input().MouseButtonJustPressedLayer(ebiten.MouseButtonLeft, t.widget.EffectiveInputLayer()) {
		t.fireLink(t.LinkClickedEvent, is, t.widget.cursorOffset())
	}
	t.hoveredLink = is
}

// linkAtPointer returns the piece of a link under the pointer, as linkAt,
// none where its input layer is inactive, as outside a scroll container's
// view or under a window.
func (t *Text) linkAtPointer() *bbCodeText {
	x, y := t.widget.Input().CursorPosition()
	if !t.widget.EffectiveInputLayer().ActiveFor(x, y, input.LayerEventTypeAny) {
		return nil
	}
	return t.linkAt(image.Pt(x, y))
}

// takesPointerAt reports whether a link is at x, y: there the text takes
// the pointer, unless the caller turned TrackHover off (claimHover).
func (t *Text) takesPointerAt(x, y int) bool {
	return t.widget.hoverAllowed() && t.linkAt(image.Pt(x, y)) != nil
}

// linkAt returns the piece of a link at at, where draw draws it, nil for
// none: none while the text is disabled.
func (t *Text) linkAt(at image.Point) *bbCodeText {
	p, shown := t.linkView()
	if t.widget.IsDisabled() || !at.In(shown) {
		return nil
	}
	var found *bbCodeText
	t.eachLinkPiece(p, func(piece *bbCodeText, r image.Rectangle) bool {
		if at.In(r) {
			found = piece
		}
		return found == nil
	})
	return found
}

// linkView returns where draw starts the text's lines, a marquee's scroll
// taken, and where they show: in its parent, as negative padding moves
// them, and in a marquee's room.
func (t *Text) linkView() (image.Point, image.Rectangle) {
	p, shown := t.origin(), t.widget.Rect
	if t.widget.parent != nil {
		shown = t.widget.parent.Rect
	}
	if room, scroll, ok := t.marqueeRoom(); ok {
		shown, p = shown.Intersect(room), p.Sub(scroll)
	}
	return p, shown
}

// eachLinkPiece calls f with each piece of a link, line by line, and where
// it is with the lines starting at p, until f returns false.
func (t *Text) eachLinkPiece(p image.Point, f func(piece *bbCodeText, r image.Rectangle) bool) {
	m := &t.measurements
	for i, line := range m.processedLines {
		ly := float64(p.Y) + m.lineHeight*float64(i)
		lx := float64(p.X) + t.lineX(i, t.widget.Rect.Dx())
		for _, piece := range line {
			if piece.linkValue != nil && !f(piece, image.Rect(int(lx), int(ly), int(lx+piece.width), int(ly+m.lineHeight))) {
				return
			}
			lx += piece.width
		}
	}
}

// hovers reports whether l is the link the pointer was on as the text last
// updated.
func (t *Text) hovers(l *linkData) bool {
	return t.hoveredLink != nil && sameLink(l, t.hoveredLink)
}

// fireLink tells e of link l, and of off, where the pointer is from the
// text's corner.
func (t *Text) fireLink(e *event.Event, l *linkData, off image.Point) {
	event.FireNew(e, t.GetWidget().Queue(), LinkEventArgs{Text: t, Value: l.text, ID: l.id, Args: maps.Clone(l.args), OffsetX: off.X, OffsetY: off.Y})
}

func (t *Text) draw(screen *ebiten.Image) {
	t.measure()

	w := t.widget.Rect.Dx()
	screen, p := t.marqueeView(screen, t.origin())
	if s := t.widget.uiStateOf(); s != nil && s.textCache && t.drawCached(screen, p, &s.textPages) {
		return
	}

	// Draw the lines on the image, which is only a scroll container's view
	// when drawn in one; a text outside its parent, as negative padding
	// moves it, still shows.
	b := screen.Bounds()
	for linesIdx := range t.measurements.processedLines {
		ly := float64(p.Y) + t.measurements.lineHeight*float64(linesIdx)
		if ly > float64(b.Max.Y) {
			return
		}
		if ly < float64(b.Min.Y)-t.measurements.lineHeight {
			continue
		}

		lx := float64(p.X) + t.lineX(linesIdx, w)

		if !t.measurements.processedLinesLaid[linesIdx] {
			t.layOutLine(linesIdx)
		}
		if shadow := t.computedParams.Shadow; shadow != nil && shadow.Color != nil {
			t.drawLine(screen, linesIdx, lx+shadow.OffsetX, ly+shadow.OffsetY, shadow.Color)
		}
		t.drawLine(screen, linesIdx, lx, ly, nil)
	}
}

// origin is where the text's lines start, its first at the top, at lineX
// from it: its rect's corner moved down to where its vertical position
// puts its lines in its room, its rect less its padding.
func (t *Text) origin() image.Point {
	r, pad := t.widget.Rect, t.computedParams.Padding
	y := float64(pad.Top)
	left := float64(r.Dy()-pad.Top-pad.Bottom) - t.measurements.boundingBoxHeight // the room the lines leave
	switch t.computedParams.Position.VTextPosition {
	case TextPositionCenter:
		y += left / 2
	case TextPositionEnd:
		y += left
	case TextPositionStart:
	}
	return r.Min.Add(image.Pt(0, int(y)))
}

// lineX returns where line i starts, from the left of a text w pixels wide:
// where its position puts it in its room, the width less its padding.
func (t *Text) lineX(i, w int) float64 {
	pad := t.computedParams.Padding
	x := float64(pad.Left)
	left := float64(w-pad.Left-pad.Right) - t.measurements.processedLineWidths[i] // the room the line leaves
	switch t.hPosition() {
	case TextPositionCenter:
		x += left / 2
	case TextPositionEnd:
		x += left
	case TextPositionStart:
	}
	return x
}

// drawLine draws a laid out line at (x, y), in its own colors, or all in
// shadow, color glyphs included, when shadow is not nil.
func (t *Text) drawLine(screen *ebiten.Image, linesIdx int, x, y float64, shadow color.Color) {
	if !t.ProcessBBCode {
		clr := t.computedParams.Color
		if shadow != nil {
			clr = shadow
		}
		t.drawGlyphs(screen, t.measurements.processedLineGlyphs[linesIdx], x, y, clr, shadow != nil)
		return
	}
	for _, piece := range t.measurements.processedLines[linesIdx] {
		clr := t.pieceColor(piece)
		switch {
		case shadow != nil:
			clr = shadow
		case t.oneColor:
			clr = t.computedParams.Color
		case piece.linkValue != nil && t.hovers(piece.linkValue) && t.computedParams.LinkColor.Hover != nil:
			clr = t.computedParams.LinkColor.Hover
		case piece.linkValue != nil:
			clr = t.computedParams.LinkColor.Idle
		}
		t.drawGlyphs(screen, piece.glyphs, x, y, clr, shadow != nil)
		x += piece.width
	}
}

// drawGlyphs draws glyphs laid out by layOutGlyphs as text.Draw would draw
// their text at (x, y): in clr, except color glyphs such as emoji, which keep
// their own colors and take only clr's alpha unless tintColored.
func (t *Text) drawGlyphs(screen *ebiten.Image, glyphs []text.Glyph, x, y float64, clr color.Color, tintColored bool) {
	var tint, colored ebiten.ColorScale
	tint.ScaleWithColor(clr)
	colored.ScaleAlpha(tint.A())
	op := &t.glyphOp
	for _, g := range glyphs {
		op.GeoM.Reset()
		op.GeoM.Translate(g.X, g.Y)
		op.GeoM.Translate(x, y)
		op.ColorScale = tint
		if g.Colored && !tintColored {
			op.ColorScale = colored
		}
		screen.DrawImage(g.Image, op)
	}
}

// layOutLine lays out a line's glyphs, the first time the line is drawn
// after measure.
func (t *Text) layOutLine(i int) {
	face := *t.computedParams.Face
	if t.ProcessBBCode {
		for _, piece := range t.measurements.processedLines[i] {
			piece.glyphs = t.layOutGlyphs(piece.text, face)
		}
	} else {
		t.measurements.processedLineGlyphs[i] = t.layOutGlyphs(t.measurements.processedLineTexts[i], face)
	}
	t.measurements.processedLinesLaid[i] = true
}

// layOutGlyphs lays out the glyphs of s that have an image at the end of
// t.glyphs and returns them.
func (t *Text) layOutGlyphs(s string, face text.Face) []text.Glyph {
	start := len(t.glyphs)
	t.glyphs = text.AppendGlyphs(t.glyphs, s, face, nil)
	kept := slices.DeleteFunc(t.glyphs[start:], func(g text.Glyph) bool { return g.Image == nil })
	t.glyphs = t.glyphs[:start+len(kept)]
	return slices.Clip(t.glyphs[start:])
}

// handleBBCodeColor returns the blocks of text line makes, in the colors
// and links its tags give; a line with no tag is one block.
func (t *Text) handleBBCodeColor(line string) ([]*bbCodeText, color.Color, *linkData) {
	newColor, link := t.tagColor(), t.tagLink()
	if !strings.Contains(line, "[") {
		t.blocks = append(t.blocks[:0], t.block(line, newColor, link))
		return t.blocks, newColor, link
	}
	tokens := bbcode.Lex(line)
	tree := bbcode.Parse(tokens)
	return t.processTree(tree, newColor, link)
}

// processTree returns the blocks of text node and its children make, in
// color c and in link, none when nil, as their tags change them: color
// and link tags, processed or stripped, open and end colors and links;
// other tags are text, unless stripped.
func (t *Text) processTree(node *bbcode.BBCodeNode, c color.Color, link *linkData) ([]*bbCodeText, color.Color, *linkData) {
	var result []*bbCodeText
	var tb *bbCodeText
	var closing *bbcode.BBClosingTag // the tag closing node's, after its children
	switch node.ID {
	case bbcode.TEXT:
		if s, ok := node.Value.(string); ok {
			tb = t.block(s, c, link)
		}
	case bbcode.CLOSING_TAG: // closing a tag opened on an earlier line, or none
		if tag, ok := node.Value.(bbcode.BBClosingTag); ok {
			tb, c, link = t.closeTag(tag, c, link)
		}
	default:
		if tag := node.GetOpeningTag(); tag != nil {
			tb, c, link = t.openTag(tag, c, link)
		}
		closing = node.ClosingTag
	}
	if tb != nil {
		result = append(result, tb)
	}
	for _, child := range node.Children {
		var blocks []*bbCodeText
		blocks, c, link = t.processTree(child, c, link)
		result = append(result, blocks...)
	}
	if closing != nil {
		if tb, c, link = t.closeTag(*closing, c, link); tb != nil {
			result = append(result, tb)
		}
	}
	return result, c, link
}

// openTag opens the color tag opens, processed or stripped, a color that
// is no color keeping c until its tag closes, and the link tag opens,
// processed; else it returns the tag as a block of text, unless stripped:
// a link tag stripped makes no link.
func (t *Text) openTag(tag *bbcode.BBOpeningTag, c color.Color, link *linkData) (*bbCodeText, color.Color, *linkData) {
	taken := t.StripBBCode || t.ProcessBBCode
	switch {
	case tag.Name == ColorTag && taken:
		if parsed, err := colorutil.HexToColor(tag.Value); err == nil {
			c = parsed
		}
		t.tagColors = append(t.tagColors, c)
	case tag.Name == LinkTag && t.ProcessBBCode:
		link = &linkData{id: tag.Value, args: tag.Args, n: t.measurements.links}
		t.measurements.links++
		t.tagLinks = append(t.tagLinks, link)
	case !t.StripBBCode:
		return t.block(tag.Raw, c, link), c, link
	}
	return nil, c, link
}

// closeTag ends the color tag ends, processed or stripped, and the link
// tag ends, processed, going back to the one before; else it returns the
// tag as a block of text, unless stripped.
func (t *Text) closeTag(tag bbcode.BBClosingTag, c color.Color, link *linkData) (*bbCodeText, color.Color, *linkData) {
	taken := t.StripBBCode || t.ProcessBBCode
	switch {
	case tag.Name == ColorTag && taken:
		if n := len(t.tagColors); n > 0 {
			t.tagColors = t.tagColors[:n-1]
		}
		return nil, t.tagColor(), link
	case tag.Name == LinkTag && t.ProcessBBCode:
		if n := len(t.tagLinks); n > 0 {
			t.tagLinks = t.tagLinks[:n-1]
		}
		return nil, c, t.tagLink()
	case !t.StripBBCode:
		return t.block(tag.Raw, c, link), c, link
	}
	return nil, c, link
}

// tagColor returns the color of the innermost color tag open; nil with
// none, for the text's own color as it draws.
func (t *Text) tagColor() color.Color {
	if n := len(t.tagColors); n > 0 {
		return t.tagColors[n-1]
	}
	return nil
}

// pieceColor returns the color p is in: its color tag's, or the text's own
// as it is now, which may change without a new measure (SetColor, a theme).
func (t *Text) pieceColor(p *bbCodeText) color.Color {
	if p.color == nil {
		return t.computedParams.Color
	}
	return p.color
}

// tagLink returns the innermost link tag open, nil with none.
func (t *Text) tagLink() *linkData {
	if n := len(t.tagLinks); n > 0 {
		return t.tagLinks[n-1]
	}
	return nil
}

// block returns a block of s in c, part of link when not nil.
func (t *Text) block(s string, c color.Color, link *linkData) *bbCodeText {
	if link != nil {
		link.text += s
	}
	return t.piece(s, c, link)
}

// piece returns a piece of text s in c, part of link when not nil: one of
// the text's own, reused from measure to measure.
func (t *Text) piece(s string, c color.Color, link *linkData) *bbCodeText {
	if t.used == len(t.pieces) {
		t.pieces = append(t.pieces, new(bbCodeText))
	}
	p := t.pieces[t.used]
	t.used++
	*p = bbCodeText{text: s, color: c, linkValue: link}
	return p
}

// emptied returns s with no elements, its array kept for reuse, holding
// nothing it held.
func emptied[S ~[]E, E any](s S) S {
	clear(s[:cap(s)])
	return s[:0]
}

// measure lays the label out in lines and measures them, again only when
// the label or what lays it out changes. It reuses its slices and pieces,
// which keep nothing of an earlier label.
func (t *Text) measure() {
	m := (*t.computedParams.Face).Metrics()
	room, wrapRoom := t.cutRoom(), t.wrapRoom()
	if t.Label == t.measurements.label && t.computedParams.Face == t.measurements.face && m == t.measurements.metrics &&
		t.MaxWidth == t.measurements.maxWidth && t.ProcessBBCode == t.measurements.ProcessBBCode && t.StripBBCode == t.measurements.stripBBCode && room == t.measurements.room &&
		wrapRoom == t.measurements.wrapRoom {
		return
	}
	t.measured++
	old := t.measurements
	t.measurements = textMeasurements{
		label:               t.Label,
		face:                t.computedParams.Face,
		metrics:             m,
		ProcessBBCode:       t.ProcessBBCode,
		stripBBCode:         t.StripBBCode,
		ascent:              m.HAscent,
		maxWidth:            t.MaxWidth,
		room:                room,
		wrapRoom:            wrapRoom,
		processedLines:      emptied(old.processedLines),
		processedLineWidths: old.processedLineWidths[:0],
		processedLineTexts:  emptied(old.processedLineTexts),
		processedLineGlyphs: emptied(old.processedLineGlyphs),
		processedLinesLaid:  old.processedLinesLaid[:0],
	}
	t.used, t.linePieces = 0, emptied(t.linePieces)

	_, sHeight := text.Measure(" ", *t.measurements.face, 0)

	fh := m.HAscent + m.HDescent
	t.measurements.lineHeight = sHeight
	ld := t.measurements.lineHeight - fh

	// Colors and links left open end with the label: it starts in the
	// text's own color, in no link.
	t.tagColors, t.tagLinks = emptied(t.tagColors), emptied(t.tagLinks)
	for rest := t.Label; rest != ""; {
		var line string
		line, rest, _ = strings.Cut(rest, "\n")
		line = strings.TrimSuffix(line, "\r")

		if t.MaxWidth > 0 || t.ProcessBBCode || t.StripBBCode || wrapRoom >= 0 {
			blocks, _, _ := t.handleBBCodeColor(line)
			t.wrapBlocks(blocks)
		} else {
			lw, _ := text.Measure(line, *t.computedParams.Face, 0)
			t.linePieces = append(t.linePieces, t.piece(line, nil, nil))
			t.addLine(len(t.linePieces)-1, lw)
		}
	}
	for _, p := range t.pieces[t.used:] {
		*p = bbCodeText{} // holds nothing of an earlier label
	}

	// Measure each piece and join each line once here, not on every draw;
	// draw lays out each line's glyphs when it first draws the line.
	clear(t.glyphs) // holds no glyph image of an earlier label
	t.glyphs = t.glyphs[:0]
	n := len(t.measurements.processedLines)
	t.measurements.processedLinesLaid = append(t.measurements.processedLinesLaid, make([]bool, n)...)
	if !t.ProcessBBCode { // pieces were measured as they were wrapped
		for _, pieces := range t.measurements.processedLines {
			t.measurements.processedLineTexts = append(t.measurements.processedLineTexts, joinPieces(pieces))
		}
		t.cutLines()
		t.measurements.processedLineGlyphs = append(t.measurements.processedLineGlyphs, make([][]text.Glyph, n)...)
	}

	t.measurements.boundingBoxHeight = float64(n)*t.measurements.lineHeight - ld
}

// wrapPiece is a piece of a segment within one block: the bytes lo to hi
// of the block's text, and how wide they are.
type wrapPiece struct {
	block, lo, hi int
	width         float64
}

// wrapBlocks lays out one line of the label, given as its BBCode blocks, on
// as many lines as MaxWidth, or a wrapping text's room, needs (fits). It
// breaks the line only where the Unicode line breaking rules allow (after
// spaces, between ideographs, after hyphens...), looking across the blocks,
// so a block's edge is no break by itself. Each piece of a wrapped line
// lies within one block, as much of it as the line holds. A wrapping text
// is as wide as the line whole. An empty line is a line too.
func (t *Text) wrapBlocks(blocks []*bbCodeText) {
	ends, at, runes := t.wrapEnds[:0], t.wrapAt[:0], t.wrapRunes[:0]
	for _, b := range blocks {
		for i, r := range b.text {
			runes = append(runes, r)
			at = append(at, i) // where it starts in its block
		}
		ends = append(ends, len(runes))
	}
	t.wrapEnds, t.wrapAt, t.wrapRunes = ends, at, runes
	t.segmenter.Init(runes)

	from := len(t.linePieces)    // where the line laid out starts
	last := wrapPiece{block: -1} // the line's last piece
	var width, whole float64
	block := 0
	for it := t.segmenter.LineIterator(); it.Next(); {
		seg := it.Line()
		var segWidth float64
		segWidth, block = t.cutSegment(blocks, seg.Offset, seg.Offset+len(seg.Text), block)
		parts := t.wrapParts

		if len(t.linePieces) > from && !t.fits(width+segWidth) {
			t.addLine(from, width)
			from, width, last = len(t.linePieces), 0, wrapPiece{block: -1}
		}
		for _, p := range parts {
			b := blocks[p.block]
			if p.block == last.block && p.lo == last.hi { // the line's last piece goes on
				last.hi, last.width = p.hi, last.width+p.width
				lp := t.linePieces[len(t.linePieces)-1]
				lp.text, lp.width = b.text[last.lo:last.hi], last.width
				continue
			}
			last = p
			piece := t.piece(b.text[p.lo:p.hi], b.color, b.linkValue)
			piece.width = p.width
			t.linePieces = append(t.linePieces, piece)
		}
		whole += segWidth
		width += segWidth
	}
	if len(t.linePieces) == from { // no text: an empty line, of an empty piece
		t.linePieces = append(t.linePieces, t.piece("", t.tagColor(), nil))
	}
	t.addLine(from, width)
	if t.measurements.wrapRoom >= 0 {
		t.measurements.boundingBoxWidth = max(t.measurements.boundingBoxWidth, whole)
	}
}

// cutSegment cuts the segment of the line's runes start to end where the
// blocks change, into t.wrapParts, each part measured, and returns how wide
// the segment is and the block it ends in. The segment starts in block or
// in one after it.
func (t *Text) cutSegment(blocks []*bbCodeText, start, end, block int) (float64, int) {
	ends, at, face := t.wrapEnds, t.wrapAt, *t.computedParams.Face
	parts := t.wrapParts[:0]
	var width float64
	for start < end {
		for ends[block] <= start {
			block++
		}
		stop, hi := min(end, ends[block]), len(blocks[block].text)
		if stop < ends[block] {
			hi = at[stop]
		}
		p := wrapPiece{block: block, lo: at[start], hi: hi}
		p.width, _ = text.Measure(blocks[block].text[p.lo:p.hi], face, 0)
		width += p.width
		parts = append(parts, p)
		start = stop
	}
	t.wrapParts = parts
	return width, block
}

// addLine adds a laid out line, width wide, of the pieces from from on.
func (t *Text) addLine(from int, width float64) {
	t.measurements.processedLines = append(t.measurements.processedLines, slices.Clip(t.linePieces[from:]))
	t.measurements.processedLineWidths = append(t.measurements.processedLineWidths, width)
	t.measurements.boundingBoxWidth = max(t.measurements.boundingBoxWidth, width)
}

func joinPieces(pieces []*bbCodeText) string {
	if len(pieces) == 1 {
		return pieces[0].text
	}
	var b strings.Builder
	for _, piece := range pieces {
		b.WriteString(piece.text)
	}
	return b.String()
}

func (t *Text) createWidget() {
	t.widget = NewWidget(t.widgetOpts...)
	t.widgetOpts = nil
}
