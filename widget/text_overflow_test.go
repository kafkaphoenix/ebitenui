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
)

const longTitle = "A title far too long for its room"

// overflowText puts a text of label, with opts, at 10, 10, 100 by 30, in
// the dark theme's UI, and draws a frame.
func overflowText(t *testing.T, label string, opts ...widget.TextOpt) (*widget.Text, *ebitenui.UI, *uitest.Driver) {
	t.Helper()
	txt := widget.NewText(append([]widget.TextOpt{widget.TextOpts.TextLabel(label)}, opts...)...)
	root := widget.NewContainer() // no layout: the text stays where it is put
	root.AddChild(txt)
	ui := &ebitenui.UI{Container: root, PrimaryTheme: themes.GetBasicDarkTheme()}
	txt.SetLocation(image.Rect(10, 10, 110, 40))
	drv := uitest.New(t, 320, 240, ui.Update, ui.Draw)
	drv.Frames(1)
	return txt, ui, drv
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
	tipText := func() string { return tip.Content().Children()[0].(*widget.Text).Label }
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
	shown := tip.Content().Children()[0].(*widget.Text)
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
