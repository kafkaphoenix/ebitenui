package widget

import (
	"image"
	"image/color"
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
	// "…", and shows the whole text in a tooltip after the pointer rests on
	// it half a second, wrapped to fit the screen, in the theme's text and
	// panel, or in no theme in the text's own face and color. It cuts plain
	// text, not BBCode.
	TextOverflowEllipsis
	// TextOverflowMarquee scrolls the text, shown within its room, to
	// where its end shows, waits, and starts over, waiting at its start
	// too. It waits while hidden or while the game's window is unfocused.
	TextOverflowMarquee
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

// cutRoom is the room an ellipsis cuts the lines to, -1 for none.
func (t *Text) cutRoom() float64 {
	if t.overflow != TextOverflowEllipsis || t.ProcessBBCode {
		return -1
	}
	return t.room()
}

// cutLines cuts each line longer than the room the measurements were made
// for where it fits, ending it with "…".
func (t *Text) cutLines() {
	m := &t.measurements
	if m.room < 0 {
		return
	}
	face := t.computedParams.Face
	padding := float64(t.computedParams.Padding.Left + t.computedParams.Padding.Right)
	for i, s := range m.processedLineTexts {
		if m.processedLineWidths[i]-padding <= m.room {
			continue
		}
		cut := fitText(s, face, int(m.room))
		w, _ := text.Measure(cut, *face, 0)
		m.processedLineTexts[i], m.processedLineWidths[i], m.cut = cut, w+padding, true
	}
}

// A cut text's tooltip shows after cutTipDelay, its text wrapped within
// the screen less cutTipMargin, the panel's padding on both sides.
const (
	cutTipDelay  = 500 * time.Millisecond
	cutTipMargin = 20
)

// showCutTip shows the whole text in a tooltip while an ellipsis cuts it,
// made the first time it does: in its theme's text and panel, or, in no
// theme, in its own face and color.
func (t *Text) showCutTip() {
	cut := t.measurements.cut && t.measurements.room >= 0
	if cut && t.tip == nil {
		var face *text.Face
		var c color.Color
		if t.widget.GetTheme() == nil {
			face, c = t.computedParams.Face, t.computedParams.Color
		}
		t.tip, t.tipText = newTextToolTip(t.Label, face, c, nil, false)
		t.tip.Delay = cutTipDelay
	}
	if cut {
		t.tipText.Label = t.Label
		if w := float64(t.widget.Input().Size().X - cutTipMargin); w > 0 {
			t.tipText.MaxWidth = w // wrapped to fit the screen
		}
	}
	if cut == t.tipShown {
		return
	}
	t.tipShown = cut
	if cut {
		t.widget.ToolTips = append(t.widget.ToolTips, t.tip)
		return
	}
	t.tip.hide(t.widget)
	for i, tip := range t.widget.ToolTips {
		if tip == t.tip {
			t.widget.ToolTips = append(t.widget.ToolTips[:i], t.widget.ToolTips[i+1:]...)
			break
		}
	}
}

// marqueeExcess is how far past its room the text's widest line goes, as
// last measured: how far a marquee scrolls; 0 or less when it fits.
func (t *Text) marqueeExcess() float64 {
	room := t.room()
	if t.overflow != TextOverflowMarquee || room < 0 || t.measurements.face == nil {
		return 0
	}
	p := t.computedParams.Padding
	return t.measurements.boundingBoxWidth - float64(p.Left+p.Right) - room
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
	if t.marqueeExcess() <= 0 {
		return screen, origin
	}
	m := &t.marquee
	p, r := t.computedParams.Padding, t.widget.Rect
	r = image.Rect(r.Min.X+p.Left, r.Min.Y, r.Max.X-p.Right, r.Max.Y).Intersect(screen.Bounds())
	clip, _ := screen.SubImage(r).(*ebiten.Image) // Ebitengine keeps each sub-image, by its rect
	return clip, origin.Sub(image.Pt(int(m.offset), 0))
}

// hPosition is where the text's lines start: at the start while a marquee
// scrolls, else as positioned.
func (t *Text) hPosition() TextPosition {
	if t.marqueeExcess() > 0 {
		return TextPositionStart
	}
	return t.computedParams.Position.HTextPosition
}

// fitText returns s, or as much of it as fits in width pixels with "…"
// after it.
func fitText(s string, face *text.Face, width int) string {
	n := utf8.RuneCountInString(s)
	if fontAdvanceAt(s, n, face) <= width {
		return s
	}
	room := width - fontAdvanceAt("…", 1, face)
	lo, hi := 0, n
	for lo < hi {
		mid := (lo + hi + 1) / 2
		if fontAdvanceAt(s, mid, face) <= room {
			lo = mid
		} else {
			hi = mid - 1
		}
	}
	return s[:runeOffset(s, lo)] + "…"
}
