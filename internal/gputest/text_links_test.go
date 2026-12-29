//go:build gpu

package gputest_test

import (
	"image"
	"image/color"
	"testing"

	"github.com/ebitenui/ebitenui"
	eimage "github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/themes"
	"github.com/ebitenui/ebitenui/uitest"
	"github.com/ebitenui/ebitenui/widget"
)

// A text's link holding the focus is framed, white over black, 3 pixels
// wide from 2 pixels past it; the text's FocusFrame in its place, or a
// text area's, within its view, at a link along its edge; where a
// marquee scrolled the link. Unfocused, the link shows as it is, as the
// other link does meanwhile, but in a marquee, scrolling on under them.
func TestText_FramesItsFocusedLink(t *testing.T) {
	white, black, green, red := color.RGBA{255, 255, 255, 255}, color.RGBA{0, 0, 0, 255}, color.RGBA{0, 255, 0, 255}, color.RGBA{255, 0, 0, 255}
	edged := func(c color.Color) *eimage.NineSlice {
		return eimage.NewBorderedNineSliceColor(color.Transparent, c, 1)
	}
	const label = "[link=a]Map[/link] and [link=b]log[/link]"
	text := func(opts ...widget.TextOpt) widget.PreferredSizeLocateableWidget {
		return widget.NewText(append([]widget.TextOpt{widget.TextOpts.TextLabel(label), widget.TextOpts.ProcessBBCode(true)}, opts...)...)
	}
	past := []image.Point{{-2, 8}, {-1, 8}, {0, 8}} // from the link's top left, across the frame's left edge
	for _, c := range []struct {
		name   string
		w      widget.PreferredSizeLocateableWidget
		at     []image.Point
		want   []color.RGBA
		frames int // run before the link takes the focus
	}{
		{"its own", text(), past, []color.RGBA{black, white, black}, 0},
		{"the text's", text(widget.TextOpts.FocusFrame(edged(green))), past, []color.RGBA{green}, 0},
		{"a text area's", widget.NewTextArea(widget.TextAreaOpts.Text(label), widget.TextAreaOpts.ProcessBBCode(true),
			widget.TextAreaOpts.FocusFrame(edged(red))), []image.Point{{0, 8}}, []color.RGBA{red}, 0}, // at the view's edge
		{"a marquee's", widget.NewText(widget.TextOpts.TextLabel("far far far far far "+label+" and on and on and on"),
			widget.TextOpts.ProcessBBCode(true), widget.TextOpts.Overflow(widget.TextOverflowMarquee), widget.TextOpts.Marquee(60, 0)),
			past, []color.RGBA{black, white, black}, 60},
	} {
		t.Run(c.name, func(t *testing.T) {
			ui, links := linksPlaced(t, c.w, c.frames)
			pixels := func(link widget.Focuser) []color.RGBA {
				return framePixels(ui, func() image.Point { return link.GetWidget().Rect.Min }, c.at)
			}
			unfocused, other := pixels(links[0]), pixels(links[1])
			ui.SetFocusedWidget(links[0])
			pixelsAre(t, "focused", c.at, pixels(links[0])[:len(c.want)], c.want, nearRGBA)
			if c.frames > 0 {
				return // the line scrolls on
			}
			same := func(a, b color.RGBA) bool { return a == b }
			pixelsAre(t, "the other link", c.at, pixels(links[1]), other, same)
			ui.SetFocusedWidget(nil)
			pixelsAre(t, "unfocused", c.at, pixels(links[0]), unfocused, same)
		})
	}
}

// linksPlaced shows w at 40, 40 to 240, 120 in a UI of the dark theme,
// lays it out and runs frames frames, checking its first link moved with
// them, and returns the UI and the links that take the focus.
func linksPlaced(t *testing.T, w widget.PreferredSizeLocateableWidget, frames int) (*ebitenui.UI, []widget.Focuser) {
	t.Helper()
	root := widget.NewContainer() // no layout: the text stays where it is put
	root.AddChild(w)
	w.SetLocation(image.Rect(40, 40, 240, 120))
	ui := &ebitenui.UI{Container: root, PrimaryTheme: themes.GetBasicDarkTheme(), Devices: &uitest.Devices{}}
	nowhere := func() image.Point { return image.Point{} }
	framePixels(ui, nowhere, nil) // laid out
	start := root.GetFocusers()[0].GetWidget().Rect
	for range frames {
		framePixels(ui, nowhere, nil)
	}
	links := root.GetFocusers()
	if frames > 0 && links[0].GetWidget().Rect == start {
		t.Fatalf("the link stayed at %v", start)
	}
	return ui, links
}

// pixelsAre checks the pixels got, at at, are want, as eq tells.
func pixelsAre(t *testing.T, state string, at []image.Point, got, want []color.RGBA, eq func(a, b color.RGBA) bool) {
	t.Helper()
	for i := range got {
		if !eq(got[i], want[i]) {
			t.Errorf("%s, at %v: %v, want %v", state, at[i], got[i], want[i])
		}
	}
}
