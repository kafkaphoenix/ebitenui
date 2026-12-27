package widget_test

import (
	"image"
	"image/color"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/themes"
	"github.com/ebitenui/ebitenui/uitest"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/matryer/is"
	"golang.org/x/image/font/basicfont"
	"golang.org/x/image/font/opentype"
)

const longTitle = "A title far too long for its room"

// overflowText puts a text of label, with opts, at 10, 10, 100 by 30, in
// the dark theme's UI, and draws a frame.
func overflowText(t *testing.T, label string, opts ...widget.TextOpt) (*widget.Text, *ebitenui.UI, *uitest.Driver) {
	t.Helper()
	txt := widget.NewText(append([]widget.TextOpt{widget.TextOpts.TextLabel(label)}, opts...)...)
	ui, drv := placed(t, txt, image.Rect(10, 10, 110, 40))
	return txt, ui, drv
}

// placed shows w at rect in a container with no layout, where it stays, in
// the dark theme with the keys moving the focus, on a 320 by 240 screen,
// after a frame.
func placed(t *testing.T, w widget.PreferredSizeLocateableWidget, rect image.Rectangle) (*ebitenui.UI, *uitest.Driver) {
	t.Helper()
	root := widget.NewContainer()
	root.AddChild(w)
	w.SetLocation(rect)
	ui := &ebitenui.UI{Container: root, PrimaryTheme: themes.GetBasicDarkTheme(), KeyFocus: true}
	drv := uitest.New(t, 320, 240, ui.Update, ui.Draw)
	drv.Frames(1)
	return ui, drv
}

// width is how wide s is in the dark theme's face.
func width(s string) float64 {
	w, _ := text.Measure(s, *themes.GetBasicDarkTheme().DefaultFace, 0)
	return w
}

// A text with an ellipsis too long for its room ends where it fits with
// "…", still preferring its whole width; hovered, a tooltip shows it
// whole, as it is now. Once it fits, it shows whole and hovered shows no
// tooltip.
func TestText_Ellipsis(t *testing.T) {
	is := is.New(t)
	txt, ui, drv := overflowText(t, longTitle, widget.TextOpts.Overflow(widget.TextOverflowEllipsis))
	line := txt.DrawnLines()[0]
	is.True(strings.HasSuffix(line, "…"))
	is.True(strings.HasPrefix(longTitle, strings.TrimSuffix(line, "…")))
	is.True(width(line) <= 100)
	is.True(width(strings.TrimSuffix(line, "…")+"x…") > 100) // as much as fits
	pw, _ := txt.PreferredSize()
	is.Equal(pw, int(math.Ceil(width(longTitle))))

	drv.Cursor = image.Pt(50, 25)
	drv.Frames(60) // past the tooltip's delay
	tip := txt.CutTip()
	is.True(tip != nil)
	is.True(ui.IsWindowOpen(tip.Window()))
	tipText := func() string { return as[*widget.Text](t, tip.Content().Children()[0]).Label }
	is.Equal(tipText(), longTitle)
	txt.Label = longTitle + " still"
	drv.Frames(1)
	is.Equal(tipText(), longTitle+" still")

	txt.Label = "Short"
	drv.Frames(2)
	is.Equal(txt.DrawnLines(), []string{"Short"})
	is.True(txt.CutTip() == nil)
	is.True(!ui.IsWindowOpen(tip.Window()))
	drv.Cursor = image.Pt(200, 200)
	drv.Frames(2)
	drv.Cursor = image.Pt(30, 25)
	drv.Frames(60)
	is.True(!ui.IsWindowOpen(tip.Window())) // hovered again: none
}

// In no theme an ellipsis's tooltip shows the text in its own face and
// color.
func TestText_EllipsisInNoTheme(t *testing.T) {
	is := is.New(t)
	face := themes.GetBasicDarkTheme().DefaultFace
	red := color.NRGBA{255, 0, 0, 255}
	txt := widget.NewText(widget.TextOpts.Text(longTitle, face, red), widget.TextOpts.Overflow(widget.TextOverflowEllipsis))
	root := widget.NewContainer()
	root.AddChild(txt)
	ui := &ebitenui.UI{Container: root}
	txt.SetLocation(image.Rect(10, 10, 110, 40))
	drv := uitest.New(t, 320, 240, ui.Update, ui.Draw)
	drv.Cursor = image.Pt(50, 25)
	drv.Frames(60)
	tip := txt.CutTip()
	is.True(tip != nil && ui.IsWindowOpen(tip.Window()))
	shown := as[*widget.Text](t, tip.Content().Children()[0])
	is.True(shown.ComputedParams().Face == face)
	is.Equal(shown.ComputedParams().Color, color.Color(red))
}

// An ellipsis cuts each line too long for its room, the rest as they are;
// a text that fits has no tooltip.
func TestText_EllipsisLines(t *testing.T) {
	is := is.New(t)
	txt, _, _ := overflowText(t, "Short\n"+longTitle, widget.TextOpts.Overflow(widget.TextOverflowEllipsis))
	lines := txt.DrawnLines()
	is.Equal(lines[0], "Short")
	is.True(strings.HasSuffix(lines[1], "…"))
	fits, _, _ := overflowText(t, "Short", widget.TextOpts.Overflow(widget.TextOverflowEllipsis))
	is.True(fits.CutTip() == nil)
}

// A padded ellipsis cuts a line to its room, its rect less its padding,
// though the line fits its rect.
func TestText_EllipsisInItsPaddedRoom(t *testing.T) {
	is := is.New(t)
	const label = "A title far"
	is.True(width(label) > 70 && width(label) <= 100) // fits the rect, not the room
	txt, _, _ := overflowText(t, label, widget.TextOpts.Overflow(widget.TextOverflowEllipsis),
		widget.TextOpts.Padding(&widget.Insets{Left: 10, Right: 20}))
	line := txt.DrawnLines()[0]
	is.True(strings.HasSuffix(line, "…"))
	is.True(width(line) <= 70)
	is.True(width(strings.TrimSuffix(line, "…")+"x…") > 70) // as much as fits
}

// An ellipsis ends a cut line with "…" in a face that has it and with
// "..." in one without it, as much of the line as fits before it.
func TestText_EllipsisInItsFace(t *testing.T) {
	noto := *loadFont(t)
	basic := text.Face(text.NewGoXFace(basicfont.Face7x13)) // no "…"
	parsed, err := opentype.Parse(notoSans)
	if err != nil {
		t.Fatal(err)
	}
	notoX, err := opentype.NewFace(parsed, &opentype.FaceOptions{Size: 20, DPI: 72})
	if err != nil {
		t.Fatal(err)
	}
	ascii := text.NewLimitedFace(noto)
	ascii.AddUnicodeRange(' ', '~')
	notoAfterBasic, err := text.NewMultiFace(basic, noto)
	if err != nil {
		t.Fatal(err)
	}
	asciiAfterBasic, err := text.NewMultiFace(basic, ascii) // a LimitedFace draws a rune outside its ranges as U+FFFD, which basic has
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		name string
		face text.Face
		mark string
	}{
		{"with it", noto, "…"},
		{"GoXFace with it", text.NewGoXFace(notoX), "…"},
		{"GoXFace without it", basic, "..."},
		{"outside a LimitedFace's ranges", ascii, "..."},
		{"in a MultiFace's later face", notoAfterBasic, "…"},
		{"in none of a MultiFace's faces", asciiAfterBasic, "..."},
	} {
		t.Run(c.name, func(t *testing.T) {
			is := is.New(t)
			txt, _, _ := overflowText(t, longTitle, widget.TextOpts.Text(longTitle, &c.face, color.White), widget.TextOpts.Overflow(widget.TextOverflowEllipsis))
			line := txt.DrawnLines()[0]
			is.True(strings.HasSuffix(line, c.mark))
			kept := strings.TrimSuffix(line, c.mark)
			is.True(strings.HasPrefix(longTitle, kept))
			w := func(s string) float64 { w, _ := text.Measure(s, c.face, 0); return w }
			is.True(w(line) <= 100)
			is.True(w(longTitle[:len(kept)+1]+c.mark) > 100) // as much as fits
		})
	}
}

// A text given a face with "…" after one without it ends its cut line
// with "…".
func TestText_EllipsisInANewFace(t *testing.T) {
	is := is.New(t)
	basic := text.Face(text.NewGoXFace(basicfont.Face7x13))
	txt, _, drv := overflowText(t, longTitle, widget.TextOpts.Text(longTitle, &basic, color.White), widget.TextOpts.Overflow(widget.TextOverflowEllipsis))
	is.True(strings.HasSuffix(txt.DrawnLines()[0], "..."))
	txt.SetFace(loadFont(t))
	drv.Frames(1)
	is.True(strings.HasSuffix(txt.DrawnLines()[0], "…"))
}

// At every width an ellipsis keeps a text whole if it fits, and cuts one
// that doesn't to as much as fits with "…": never wider than the width,
// and a rune more would not fit.
func TestEllipsis_FitsEveryWidth(t *testing.T) {
	face := loadFont(t)
	w := func(s string) float64 { w, _ := text.Measure(s, *face, 0); return w }
	var e widget.Ellipsis
	for width := 20; float64(width) < w(longTitle)+2; width++ {
		room := float64(width)
		cut := e.Fit(longTitle, face, width)
		kept, ok := strings.CutSuffix(cut, "…")
		switch {
		case cut == longTitle && w(cut) > room:
			t.Errorf("width %d: %q whole, %v wide", width, cut, w(cut))
		case cut == longTitle:
		case !ok || w(longTitle) <= room:
			t.Errorf("width %d: %q cut, though %v wide", width, cut, w(longTitle))
		case w(cut) > room:
			t.Errorf("width %d: %q %v wide", width, cut, w(cut))
		case w(longTitle[:len(kept)+1]+"…") <= room:
			t.Errorf("width %d: %q, though a rune more fits", width, cut)
		}
	}
}

// An ellipsis checks a face for "…" as it first cuts in it, not each time.
func TestEllipsis_ChecksAFaceOnce(t *testing.T) {
	is := is.New(t)
	face := loadFont(t)
	var e widget.Ellipsis
	e.Fit(longTitle, face, 100)
	again := testing.AllocsPerRun(10, func() { e.Fit(longTitle, face, 100) })
	first := testing.AllocsPerRun(10, func() {
		var e widget.Ellipsis
		e.Fit(longTitle, face, 100)
	})
	is.True(again < first)
}

// A marquee too long for its room waits at its start, scrolls a pixel an
// update at 60 pixels a second to where its end shows, waits there, and
// starts over, telling UI.Changed of each pixel it moves and nothing while
// it waits.
func TestText_Marquee(t *testing.T) {
	is := is.New(t)
	txt, ui, drv := overflowText(t, longTitle, widget.TextOpts.Overflow(widget.TextOverflowMarquee),
		widget.TextOpts.Marquee(60, 100*time.Millisecond)) // 6 updates' wait
	excess := width(longTitle) - 100
	for range 10 { // the first wait, from its first measure
		if txt.MarqueeOffset() > 0 {
			break
		}
		drv.Frames(1)
	}
	is.Equal(txt.MarqueeOffset(), 1.0)
	drv.Frames(int(math.Ceil(excess)) - 1)
	is.Equal(txt.MarqueeOffset(), excess) // its end shown
	ui.Changed()
	drv.Frames(6)
	is.Equal(txt.MarqueeOffset(), excess) // waiting at the end
	is.True(!ui.Changed())
	drv.Frames(1)
	is.Equal(txt.MarqueeOffset(), 0.0) // over again
	is.True(ui.Changed())
	drv.Frames(6)
	is.Equal(txt.MarqueeOffset(), 0.0) // waiting at the start
	is.True(!ui.Changed())
	drv.Frames(1)
	is.Equal(txt.MarqueeOffset(), 1.0)
	is.True(ui.Changed())
}

// A padded marquee scrolls to where its end shows at its room's end, its
// rect less its padding.
func TestText_MarqueeInItsPaddedRoom(t *testing.T) {
	is := is.New(t)
	txt, _, drv := overflowText(t, longTitle, widget.TextOpts.Overflow(widget.TextOverflowMarquee),
		widget.TextOpts.Marquee(6000, time.Second), widget.TextOpts.Padding(&widget.Insets{Left: 10, Right: 20}))
	drv.Frames(70) // its wait at the start, then 100 pixels an update
	is.Equal(txt.MarqueeOffset(), width(longTitle)-70)
}

// A marquee waits while hidden or while the game's window is unfocused.
func TestText_MarqueeWaits(t *testing.T) {
	is := is.New(t)
	txt, _, drv := overflowText(t, longTitle, widget.TextOpts.Overflow(widget.TextOverflowMarquee),
		widget.TextOpts.Marquee(60, 0))
	drv.Frames(3)
	at := txt.MarqueeOffset()
	is.True(at > 0)
	txt.GetWidget().SetVisibility(widget.VisibilityHide)
	drv.Frames(5)
	is.Equal(txt.MarqueeOffset(), at)
	txt.GetWidget().SetVisibility(widget.VisibilityShow)
	drv.Unfocused = true
	drv.Frames(5)
	is.Equal(txt.MarqueeOffset(), at)
	drv.Unfocused = false
	drv.Frames(1)
	is.True(txt.MarqueeOffset() > at)
}

// A marquee given a label that fits goes back to its start, telling of it.
func TestText_MarqueeComesToFit(t *testing.T) {
	is := is.New(t)
	txt, ui, drv := overflowText(t, longTitle, widget.TextOpts.Overflow(widget.TextOverflowMarquee), widget.TextOpts.Marquee(60, 0))
	drv.Frames(5)
	is.True(txt.MarqueeOffset() > 1)
	ui.Changed()
	txt.Label = "Short"
	drv.Frames(2)
	is.Equal(txt.MarqueeOffset(), 0.0)
	is.True(ui.Changed())
}

// A marquee that fits its room stays still and tells of nothing.
func TestText_MarqueeFits(t *testing.T) {
	is := is.New(t)
	txt, ui, drv := overflowText(t, "Short", widget.TextOpts.Overflow(widget.TextOverflowMarquee), widget.TextOpts.Marquee(60, 0))
	ui.Changed()
	drv.Frames(10)
	is.Equal(txt.MarqueeOffset(), 0.0)
	is.True(!ui.Changed())
}

// A link takes the pointer where it is drawn: placed by the text's
// position and padding in a room larger than it, scrolled with a marquee,
// and only within the marquee's room.
func TestText_LinkTakesThePointerWhereDrawn(t *testing.T) {
	const link, tail = "[link=go]go[/link]", " and a long tail far past its room"
	big := image.Rect(10, 10, 210, 110)
	small := image.Rect(10, 10, 110, 40)
	marquee := []widget.TextOpt{widget.TextOpts.Overflow(widget.TextOverflowMarquee), widget.TextOpts.Marquee(6000, time.Second)}
	padded := func(i widget.Insets) widget.TextOpt { return widget.TextOpts.Padding(&i) }
	placed := widget.TextOpts.Position
	scrolled := 70 // updates: a second's wait, then the marquee's end shows
	for name, tc := range map[string]struct {
		label  string
		opts   []widget.TextOpt
		rect   image.Rectangle // the text's
		frames int             // run before pointing
		at     func(r image.Rectangle, w, h int) image.Point
		want   bool
	}{
		"centered, at its middle": {link, []widget.TextOpt{placed(widget.TextPositionCenter, widget.TextPositionCenter)}, big, 0,
			func(r image.Rectangle, _, _ int) image.Point { return center(r) }, true},
		"centered, above its middle": {link, []widget.TextOpt{placed(widget.TextPositionCenter, widget.TextPositionCenter)}, big, 0,
			func(r image.Rectangle, _, h int) image.Point { return image.Pt(center(r).X, r.Min.Y+h/2) }, false},
		"at the end, in its corner": {link, []widget.TextOpt{placed(widget.TextPositionEnd, widget.TextPositionEnd)}, big, 0,
			func(r image.Rectangle, w, h int) image.Point { return r.Max.Sub(image.Pt(w/2, h/2)) }, true},
		"centered, padded, in its room's middle": {link, []widget.TextOpt{placed(widget.TextPositionCenter, widget.TextPositionCenter), padded(widget.Insets{Left: 40, Top: 40})}, big, 0,
			func(r image.Rectangle, _, _ int) image.Point {
				return center(image.Rect(r.Min.X+40, r.Min.Y+40, r.Max.X, r.Max.Y))
			}, true},
		"at the end, padded, in its room's corner": {link, []widget.TextOpt{placed(widget.TextPositionEnd, widget.TextPositionEnd), padded(widget.Insets{Left: 10, Right: 30, Top: 10, Bottom: 30})}, big, 0,
			func(r image.Rectangle, w, h int) image.Point { return r.Max.Sub(image.Pt(30+w/2, 30+h/2)) }, true},
		"padded, below its top": {link, []widget.TextOpt{padded(widget.Insets{Top: 30})}, big, 0,
			func(r image.Rectangle, w, h int) image.Point { return r.Min.Add(image.Pt(w/2, 30+h/2)) }, true},
		"padded, at its top": {link, []widget.TextOpt{padded(widget.Insets{Top: 30})}, big, 0,
			func(r image.Rectangle, w, h int) image.Point { return r.Min.Add(image.Pt(w/2, h/2)) }, false},
		"marquee, at its start": {link + tail, marquee, small, 0,
			func(r image.Rectangle, w, h int) image.Point { return r.Min.Add(image.Pt(w/2, h/2)) }, true},
		"marquee, scrolled past it": {link + tail, marquee, small, scrolled,
			func(r image.Rectangle, w, h int) image.Point { return r.Min.Add(image.Pt(w/2, h/2)) }, false},
		"centered marquee, at its start": {link + tail, append([]widget.TextOpt{placed(widget.TextPositionCenter, widget.TextPositionStart)}, marquee...), small, 0,
			func(r image.Rectangle, w, h int) image.Point { return r.Min.Add(image.Pt(w/2, h/2)) }, true},
		"marquee, scrolled, in its room": {"[link=go]" + longTitle + "[/link]", append([]widget.TextOpt{padded(widget.Insets{Left: 20})}, marquee...), small, scrolled,
			func(r image.Rectangle, _, h int) image.Point { return r.Min.Add(image.Pt(30, h/2)) }, true},
		"marquee, scrolled, in its padding": {"[link=go]" + longTitle + "[/link]", append([]widget.TextOpt{padded(widget.Insets{Left: 20})}, marquee...), small, scrolled,
			func(r image.Rectangle, _, h int) image.Point { return r.Min.Add(image.Pt(10, h/2)) }, false},
	} {
		t.Run(name, func(t *testing.T) {
			is := is.New(t)
			var entered []string
			opts := append([]widget.TextOpt{widget.TextOpts.ProcessBBCode(true),
				widget.TextOpts.LinkCursorEnteredHandler(func(args *widget.LinkEventArgs) { entered = append(entered, args.ID) })}, tc.opts...)
			txt, _, drv := overflowText(t, tc.label, opts...)
			txt.SetLocation(tc.rect)
			drv.Frames(1 + tc.frames)
			drv.Cursor = tc.at(tc.rect, int(width("go")), int(txt.Measurements().LineHeight()))
			drv.Frames(1)
			is.Equal(len(entered) == 1, tc.want) // the link hovered
		})
	}
}

// A button's text takes an overflow: too long for the button, cut short.
func TestButton_TextOverflow(t *testing.T) {
	is := is.New(t)
	b := widget.NewButton(widget.ButtonOpts.TextLabel(longTitle), widget.ButtonOpts.TextOverflow(widget.TextOverflowEllipsis))
	root := widget.NewContainer()
	root.AddChild(b)
	ui := &ebitenui.UI{Container: root, PrimaryTheme: themes.GetBasicDarkTheme()}
	b.SetLocation(image.Rect(0, 0, 120, 40))
	drv := uitest.New(t, 320, 240, ui.Update, ui.Draw)
	drv.Frames(2)
	is.True(strings.HasSuffix(b.Text().DrawnLines()[0], "…"))
}

// A tooltip showing takes no allocation an update.
func TestToolTip_ShowingAllocatesNothing(t *testing.T) {
	is := is.New(t)
	txt, _, drv := overflowText(t, longTitle, widget.TextOpts.Overflow(widget.TextOverflowEllipsis))
	drv.Cursor = image.Pt(50, 25)
	drv.Frames(60)
	tip := txt.CutTip()
	is.True(tip != nil)
	allocs := testing.AllocsPerRun(20, func() { tip.Update(txt.GetWidget()) })
	is.Equal(allocs, 0.0)
}

// A cut text's tooltip shows after half a second, its text wrapped to fit
// the screen.
func TestText_CutTipWaitsAndWraps(t *testing.T) {
	is := is.New(t)
	long := strings.Repeat("A title far too long ", 6)
	txt, ui, drv := overflowText(t, long, widget.TextOpts.Overflow(widget.TextOverflowEllipsis))
	drv.Cursor = image.Pt(50, 25)
	drv.Frames(29)
	tip := txt.CutTip()
	is.True(tip != nil && !ui.IsWindowOpen(tip.Window()))
	drv.Frames(3)
	is.True(ui.IsWindowOpen(tip.Window()))
	is.True(tip.Content().GetWidget().Rect.Dx() <= 320) // the screen's width
	is.True(tip.Content().GetWidget().Rect.Min.X >= 0)
}

// A button's label cut short shows the same tooltip in the button's UI.
func TestButton_CutLabelShowsItsTip(t *testing.T) {
	is := is.New(t)
	b := widget.NewButton(widget.ButtonOpts.TextLabel(strings.Repeat("A title far too long ", 6)),
		widget.ButtonOpts.TextOverflow(widget.TextOverflowEllipsis))
	root := widget.NewContainer() // no layout: the button stays where it is put
	root.AddChild(b)
	ui := &ebitenui.UI{Container: root, PrimaryTheme: themes.GetBasicDarkTheme()}
	b.SetLocation(image.Rect(10, 10, 110, 40))
	drv := uitest.New(t, 320, 240, ui.Update, ui.Draw)
	drv.Cursor = image.Pt(50, 25)
	drv.Frames(40) // past the tooltip's half second
	tip := b.Text().CutTip()
	is.True(tip != nil)                    // cut
	is.True(ui.IsWindowOpen(tip.Window())) // shown
}
