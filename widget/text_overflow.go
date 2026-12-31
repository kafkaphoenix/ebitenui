package widget

import (
	"image"
	"image/color"
	"slices"
	"time"
	"unicode/utf8"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

// TextOverflow is what a text does with a line longer than its room: the
// width it is laid out at, less its padding.
type TextOverflow int

const (
	// TextOverflowNone draws the line whole, past its room.
	TextOverflowNone TextOverflow = iota
	// TextOverflowEllipsis cuts the line where it fits, ending it with
	// "…", or with "..." in a face without "…" or one that cannot tell,
	// as a GoXFace within a MultiFace; it shows the whole text in a
	// tooltip after the pointer rests on it half a second, wrapped to fit
	// the screen, in the theme's text and panel, or in no theme in the
	// text's own face and color. It cuts plain text, not BBCode.
	TextOverflowEllipsis
	// TextOverflowMarquee scrolls the text, shown within its room, to
	// where its end shows, waits, and starts over, waiting at its start
	// too. It waits while hidden or while the game's window is unfocused.
	TextOverflowMarquee
	// TextOverflowWrap wraps the line where it no longer fits its room, as
	// MaxWidth does at a set width, and the text is as tall as its lines.
	// It prefers its lines' whole width: laid out narrower, as stretched
	// in a smaller room, it wraps, and its parent lays it out again as
	// tall as it has become.
	TextOverflowWrap
)

// Overflow sets what the text does with a line longer than its room;
// Label takes it through its TextOpts, a button through its TextOverflow.
func (o TextOptions) Overflow(overflow TextOverflow) TextOpt {
	return func(t *Text) { t.overflow = overflow }
}

// Marquee sets a marquee's speed, in pixels a second, and how long it
// waits at its start and at its end: 30 pixels a second and a second by
// default.
func (o TextOptions) Marquee(speed float64, wait time.Duration) TextOpt {
	return func(t *Text) { t.marquee.speed, t.marquee.wait = speed, wait }
}

// textMarquee is a marquee's scroll, counted in updates.
type textMarquee struct {
	speed  float64       // pixels a second
	wait   time.Duration // at each end
	offset float64       // pixels scrolled
	waited int           // updates waited at the end it is at
}

// room is the width the text's lines have, its rect's less its padding;
// -1 before it is laid out.
func (t *Text) room() float64 {
	w := t.widget.Rect.Dx()
	if w == 0 || t.computedParams.Padding == nil {
		return -1
	}
	return float64(w - t.computedParams.Padding.Left - t.computedParams.Padding.Right)
}

// wrapRoom is the width, its padding in it, a wrapping text's lines wrap
// at: its width as laid out; -1 for none, as before it is laid out.
func (t *Text) wrapRoom() float64 {
	if t.overflow != TextOverflowWrap || t.widget.Rect.Dx() == 0 {
		return -1
	}
	return float64(t.widget.Rect.Dx())
}

// fits reports whether a line w wide fits: with its padding, narrower
// than MaxWidth, and no wider than a wrapping text's room.
func (t *Text) fits(w float64) bool {
	m := &t.measurements
	w += float64(t.computedParams.Padding.Left + t.computedParams.Padding.Right)
	return (m.maxWidth <= 0 || w < m.maxWidth) && (m.wrapRoom < 0 || w <= m.wrapRoom)
}

// cutRoom is the room an ellipsis cuts the lines to, -1 for none.
func (t *Text) cutRoom() float64 {
	if t.overflow != TextOverflowEllipsis || t.ProcessBBCode {
		return -1
	}
	return t.room()
}

// cutLines cuts each line longer than the room the measurements were made
// for where it fits, ending it with its ellipsis.
func (t *Text) cutLines() {
	m := &t.measurements
	if m.room < 0 {
		return
	}
	face := t.computedParams.Face
	for i, s := range m.processedLineTexts {
		if m.processedLineWidths[i] <= m.room {
			continue
		}
		if t.ellipsis == nil {
			t.ellipsis = &ellipsis{}
		}
		cut := t.ellipsis.fit(s, face, int(m.room))
		w, _ := text.Measure(cut, *face, 0)
		m.processedLineTexts[i], m.processedLineWidths[i], m.cut = cut, w, true
	}
}

// A cut text's tooltip shows after cutTipDelay, its text wrapped within
// the screen less cutTipMargin, the panel's padding on both sides.
const (
	cutTipDelay  = 500 * time.Millisecond
	cutTipMargin = 20
)

// showCutTip shows the whole text in a tooltip while an ellipsis cuts it:
// in its theme's text and panel, or, in no theme, in its own face and
// color.
func (t *Text) showCutTip() {
	if !t.measurements.cut || t.measurements.room < 0 {
		t.cut.hide()
		return
	}
	var face *text.Face
	var c color.Color
	if t.widget.GetTheme() == nil {
		face, c = t.computedParams.Face, t.computedParams.Color
	}
	t.cut.show(t.widget, t.Label, face, c)
}

// cutTip is a tooltip showing a text cut short whole, on a widget, made the
// first time it shows.
type cutTip struct {
	tip  *ToolTip
	text *Text
	on   *Widget // the widget whose tooltips it is on, nil for none
}

// show puts the tooltip on w, off any other widget, label its text, made
// the first time in face and c, the theme's when nil; its text wraps to fit
// the screen.
func (c *cutTip) show(w *Widget, label string, face *text.Face, ink color.Color) {
	if c.tip == nil {
		c.tip, c.text = newTextToolTip(label, face, ink, nil, false)
		c.tip.Delay = cutTipDelay
	}
	c.text.Label = label
	if mw := float64(w.Input().Size().X - cutTipMargin); mw > 0 {
		c.text.MaxWidth = mw
	}
	if c.on == w {
		return
	}
	c.hide()
	c.on = w
	w.ToolTips = append(slices.Clip(w.ToolTips), c.tip) // in a slice of its own, the game's as it was
}

// release ends the hold a press on the widget keeps on the tooltip until
// the pointer leaves the widget: the pointer went on to another of its
// texts, as a table's next cell, whose tooltip shows.
func (c *cutTip) release() {
	if c.tip != nil {
		c.tip.waitOut = false
	}
}

// hide takes the tooltip off its widget, hidden.
func (c *cutTip) hide() {
	w := c.on
	if w == nil {
		return
	}
	c.on = nil
	c.tip.hide(w)
	if i := slices.Index(w.ToolTips, c.tip); i >= 0 {
		w.ToolTips = slices.Delete(w.ToolTips, i, i+1)
	}
}

// marqueeExcess is how far past its room the text's widest line goes, as
// last measured: how far a marquee scrolls; 0 or less when it fits.
func (t *Text) marqueeExcess() float64 {
	room := t.room()
	if t.overflow != TextOverflowMarquee || room < 0 || t.measurements.face == nil {
		return 0
	}
	return t.measurements.boundingBoxWidth - room
}

// scrollMarquee moves a marquee too long for its room on by an update: it
// waits at its start, scrolls to its end, waits there and starts over,
// telling of each pixel it moves; it waits while hidden or while the
// game's window is unfocused. One that fits stays at its start.
func (t *Text) scrollMarquee() {
	m := &t.marquee
	before := int(m.offset)
	excess := t.marqueeExcess()
	switch {
	case excess <= 0:
		m.offset, m.waited = 0, 0
	case !t.widget.IsVisible() || !t.widget.Input().WindowFocused():
		return
	case m.offset == 0 && m.waited < updatesIn(m.wait):
		m.waited++ // at its start
	case m.offset < excess:
		m.offset = min(excess, m.offset+m.speed/float64(updatesIn(time.Second)))
		m.waited = 0
	case m.waited < updatesIn(m.wait):
		m.waited++ // at its end
	default:
		m.offset, m.waited = 0, 0
	}
	if int(m.offset) != before {
		t.widget.markChanged()
	}
}

// marqueeView returns where a scrolling marquee draws: the part of screen
// its room covers, its origin moved back by its scroll; else screen and
// origin.
func (t *Text) marqueeView(screen *ebiten.Image, origin image.Point) (*ebiten.Image, image.Point) {
	room, scroll, ok := t.marqueeRoom()
	if !ok {
		return screen, origin
	}
	clip, _ := screen.SubImage(room.Intersect(screen.Bounds())).(*ebiten.Image) // Ebitengine keeps each sub-image, by its rect
	return clip, origin.Sub(scroll)
}

// marqueeRoom returns the rect a scrolling marquee shows its lines in, its
// rect less its padding at the sides, and how far back they are scrolled;
// ok is false when no marquee scrolls.
func (t *Text) marqueeRoom() (room image.Rectangle, scroll image.Point, ok bool) {
	if t.marqueeExcess() <= 0 {
		return image.Rectangle{}, image.Point{}, false
	}
	p, r := t.computedParams.Padding, t.widget.Rect
	return image.Rect(r.Min.X+p.Left, r.Min.Y, r.Max.X-p.Right, r.Max.Y), image.Pt(int(t.marquee.offset), 0), true
}

// hPosition is where the text's lines start: at the start while a marquee
// scrolls, else as positioned.
func (t *Text) hPosition() TextPosition {
	if t.marqueeExcess() > 0 {
		return TextPositionStart
	}
	return t.computedParams.Position.HTextPosition
}

// ellipsis cuts text short, ending it with "…", or with "..." in a face
// that may lack "…"; it checks a face as it first cuts in it.
type ellipsis struct {
	face  text.Face // the face it last cut in, nil before
	mark  string    // what ends a cut text in face
	width float64   // mark's width in face
}

// fit returns s, or as much of it as fits in width pixels in face with
// the ellipsis after it.
func (e *ellipsis) fit(s string, face *text.Face, width int) string {
	if fitsIn(s, face, width) {
		return s
	}
	if e.face != *face { // text/v2's faces are pointers, so comparable
		e.face, e.mark = *face, "..."
		if hasGlyph(*face, '…') {
			e.mark = "…"
		}
		e.width = text.AdvanceAt(e.mark, len(e.mark), *face)
	}
	room := float64(width) - e.width
	lo, hi := 0, utf8.RuneCountInString(s)
	for lo < hi {
		mid := (lo + hi + 1) / 2
		if text.AdvanceAt(s, runeOffset(s, mid), *face) <= room {
			lo = mid
		} else {
			hi = mid - 1
		}
	}
	return s[:runeOffset(s, lo)] + e.mark
}

// fitsIn reports whether s, drawn in face, is no wider than width pixels.
func fitsIn(s string, face *text.Face, width int) bool {
	return text.AdvanceAt(s, len(s), *face) <= float64(width)
}

// hasGlyph reports whether face surely draws r, not a stand-in for it. A
// GoXFace tells it through its font. Another face lacking r lays it out
// as it lays out U+FFFF, which no font has: as glyph 0, as U+FFFD for a
// LimitedFace's rune outside its ranges, in a MultiFace by its last face.
// A GoXFace within another face lays out every glyph as 0, so r counts
// as missing there.
func hasGlyph(face text.Face, r rune) bool {
	if f, ok := face.(*text.GoXFace); ok {
		_, ok := f.UnsafeInternal().GlyphAdvance(r)
		return ok
	}
	g := text.AppendLazyGlyphs(nil, string(r)+"\uffff", face, nil)
	return len(g) == 2 && g[0].GID != g[1].GID
}
