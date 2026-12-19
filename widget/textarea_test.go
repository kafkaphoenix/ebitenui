package widget_test

import (
	"image"
	"image/color"
	"strings"
	"testing"

	"github.com/ebitenui/ebitenui/widget"
	"github.com/matryer/is"
)

// A text area starts at the top of its text, and the left of it: its
// sliders, which count thousandths, start at 0.
func TestTextAreaStartsAtTheTop(t *testing.T) {
	a := newTextArea(t,
		widget.TextAreaOpts.VerticalScrollbar(widget.ScrollbarAlways),
		widget.TextAreaOpts.HorizontalScrollbar(widget.ScrollbarAlways),
		widget.TextAreaOpts.Text(strings.Repeat("a long line, longer than the area is wide\n", 40)),
	)
	a.GetWidget().Rect = image.Rect(0, 0, 100, 60)
	render(a, t)
	if v, h := a.VSlider().Current, a.HSlider().Current; v != 0 || h != 0 {
		t.Errorf("the sliders start at %d down and %d across, want 0 and 0", v, h)
	}
	if sc := a.ScrollContainer(); sc.ScrollTop != 0 || sc.ScrollLeft != 0 {
		t.Errorf("the text starts scrolled to %v, %v, want 0, 0", sc.ScrollTop, sc.ScrollLeft)
	}
}

// As its text changes, a text area set to scroll to its end or its start
// goes there; one set to neither, or only to start at its end, stays where
// the reader left it.
func TestTextAreaScrollsAsItsTextChanges(t *testing.T) {
	text := strings.Repeat("a line\n", 40)
	const left = 7 // where the reader left the slider
	for name, tc := range map[string]struct {
		mode widget.ScrollMode
		want func(s *widget.Slider) int
	}{
		"to the end":         {widget.ScrollEnd, func(s *widget.Slider) int { return s.Max }},
		"to the start":       {widget.ScrollBeginning, func(*widget.Slider) int { return 0 }},
		"not at all":         {widget.ScrollNone, func(*widget.Slider) int { return left }},
		"only as it is made": {widget.PositionAtEnd, func(*widget.Slider) int { return left }},
	} {
		t.Run(name, func(t *testing.T) {
			a := newTextArea(t,
				widget.TextAreaOpts.VerticalScrollbar(widget.ScrollbarAlways),
				widget.TextAreaOpts.VerticalScrollMode(tc.mode),
				widget.TextAreaOpts.Text(text),
			)
			a.GetWidget().Rect = image.Rect(0, 0, 200, 60)
			frame := func() { // a draw, then an update, which fits the scrollbar
				render(a, t)
				a.Update(&widget.UpdateObject{})
			}
			frame()
			if m := a.VSlider().Max; m == 0 || m == left {
				t.Fatalf("the slider ends at %d, which doesn't tell the modes apart", m)
			}
			a.VSlider().Current = left
			a.Update(&widget.UpdateObject{}) // the view follows
			a.SetText(text + "one more\n")
			frame()
			if got, want := a.VSlider().Current, tc.want(a.VSlider()); got != want {
				t.Errorf("the slider is at %d after the text changed, want %d", got, want)
			}
		})
	}
}

// A text area places its text and its slider without drawing
// (PlaceChildren), as UI.Layout has it.
func TestTextAreaPlacesItsParts(t *testing.T) {
	a := newTextArea(t,
		widget.TextAreaOpts.VerticalScrollbar(widget.ScrollbarAlways),
		widget.TextAreaOpts.Text(strings.Repeat("a line\n", 40)),
	)
	a.Validate()
	a.SetLocation(image.Rect(0, 0, 200, 60))
	a.PlaceChildren()
	if r := a.VSlider().GetWidget().Rect; r.Empty() {
		t.Errorf("the slider is at %v: not placed", r)
	}
}

// newTextArea returns a text area of empty looks and white text.
func newTextArea(t *testing.T, opts ...widget.TextAreaOpt) *widget.TextArea {
	t.Helper()
	return widget.NewTextArea(append([]widget.TextAreaOpt{
		widget.TextAreaOpts.ScrollContainerImage(emptyView(t)),
		widget.TextAreaOpts.SliderParams(emptySlider(t)),
		widget.TextAreaOpts.FontFace(loadFont(t)),
		widget.TextAreaOpts.FontColor(color.White),
	}, opts...)...)
}

// newLog returns a text area keeping at most lines lines.
func newLog(t *testing.T, lines int, opts ...widget.TextAreaOpt) *widget.TextArea {
	t.Helper()
	a := newTextArea(t, append([]widget.TextAreaOpt{widget.TextAreaOpts.MaxLines(lines)}, opts...)...)
	a.Validate()
	return a
}

// A text area with MaxLines keeps that many lines, as a log or a console
// does: the oldest go as text is appended or set, those at the end as it
// is prepended, newest first. A newline at the end closes the last line
// rather than starting another.
func TestTextArea_MaxLines(t *testing.T) {
	is := is.New(t)

	log := newLog(t, 3)
	for _, l := range []string{"a\n", "b\n", "c\n"} {
		log.AppendText(l)
	}
	is.Equal(log.GetText(), "a\nb\nc\n") // three lines, all kept
	log.AppendText("d\n")
	is.Equal(log.GetText(), "b\nc\nd\n")
	log.AppendText("e\nf")
	is.Equal(log.GetText(), "d\ne\nf")

	log.SetText("1\n2\n3\n4\n5")
	is.Equal(log.GetText(), "3\n4\n5")

	log.SetText("b\nc\nd\n")
	log.PrependText("a\n")
	is.Equal(log.GetText(), "a\nb\nc\n") // newest first: the last went
	log.SetText("b")
	log.PrependText("a\n")
	is.Equal(log.GetText(), "a\nb") // fewer: all kept, the last line open

	is.Equal(newLog(t, 2, widget.TextAreaOpts.Text("x\ny\nz")).GetText(), "y\nz") // from the start

	all := newLog(t, 0)
	all.SetText("1\n2\n3\n4\n5")
	is.Equal(all.GetText(), "1\n2\n3\n4\n5") // 0 keeps all
	all.PrependText("0\n")
	is.Equal(all.GetText(), "0\n1\n2\n3\n4\n5")
}

// A text area with BBCode tells its handlers of the pointer entering a
// link, a click on it and the pointer leaving it; StripBBCode leaves out
// the tags it would show as written, and set false, over its theme's, it
// shows them.
func TestTextArea_LinksAndTags(t *testing.T) {
	is := is.New(t)
	var told []string
	tell := func(what string) widget.LinkHandlerFunc {
		return func(a *widget.LinkEventArgs) { told = append(told, what+" "+a.ID) }
	}
	wide := widget.TextAreaOpts.ContainerOpts(widget.ContainerOpts.WidgetOpts(widget.Opts.MinSize(300, 60)))
	a := widget.NewTextArea(wide, widget.TextAreaOpts.ProcessBBCode(true), widget.TextAreaOpts.Text("[link=go]here[/link] and on"),
		widget.TextAreaOpts.LinkCursorEnteredEvent(tell("entered")), widget.TextAreaOpts.LinkClickedEvent(tell("clicked")),
		widget.TextAreaOpts.LinkCursorExitedEvent(tell("exited")))
	stripped := widget.NewTextArea(wide, widget.TextAreaOpts.StripBBCode(true), widget.TextAreaOpts.Text("[b]bold[/b]"))
	shown := widget.NewTextArea(wide, widget.TextAreaOpts.StripBBCode(false), widget.TextAreaOpts.Text("[b]bold[/b]")) // over the theme's
	_, drv := column(t, a, stripped, shown)
	r, pad := a.Text().GetWidget().Rect, a.Text().ComputedParams().Padding
	drv.Click(r.Min.Add(image.Pt(pad.Left+5, pad.Top+5)))
	drv.Cursor = image.Pt(600, 400)
	drv.Frames(1)
	is.Equal(told, []string{"entered go", "clicked go", "exited go"})
	is.Equal(shownLines(stripped.Text()), []string{"bold"})
	is.Equal(shownLines(shown.Text()), []string{"[b]bold[/b]"})
}

// Across, a text area set to scroll to the end starts at its lines' end
// and goes there as its text changes; one set to start there only starts
// there; one set to neither stays where the reader left it.
func TestTextArea_HorizontalScrollMode(t *testing.T) {
	line := strings.Repeat("a long line ", 10)
	for name, tc := range map[string]struct {
		mode         widget.ScrollMode
		start, after float64
	}{
		"to the end":         {widget.ScrollEnd, 1, 1},
		"only as it is made": {widget.PositionAtEnd, 1, 0.5},
		"not at all":         {widget.ScrollNone, 0, 0.5},
	} {
		t.Run(name, func(t *testing.T) {
			is := is.New(t)
			a := newTextArea(t, widget.TextAreaOpts.HorizontalScrollbar(widget.ScrollbarAlways),
				widget.TextAreaOpts.HorizontalScrollMode(tc.mode), widget.TextAreaOpts.Text(line))
			a.GetWidget().Rect = image.Rect(0, 0, 100, 60)
			render(a, t)
			view := a.ScrollContainer()
			is.Equal(view.ScrollLeft, tc.start)
			view.ScrollLeft = 0.5
			a.SetText(line + "more")
			is.Equal(view.ScrollLeft, tc.after)
		})
	}
}

// A text area made to scroll by dragging scrolls as its text is dragged;
// one not, doesn't. Its view and scrollbar sit ControlWidgetSpacing
// apart, its text ScrollContainerPadding inside its view.
func TestTextArea_DragsAndPlacesItsParts(t *testing.T) {
	is := is.New(t)
	text := widget.TextAreaOpts.Text(strings.Repeat("a line\n", 40))
	size := widget.TextAreaOpts.ContainerOpts(widget.ContainerOpts.WidgetOpts(
		widget.Opts.MinSize(200, 0), widget.Opts.LayoutData(widget.RowLayoutData{MaxHeight: 100})))
	dragged := widget.NewTextArea(text, size, widget.TextAreaOpts.DragToScroll(),
		widget.TextAreaOpts.ControlWidgetSpacing(9), widget.TextAreaOpts.ScrollContainerPadding(widget.NewInsetsSimple(7)))
	still := widget.NewTextArea(text, size)
	_, drv := column(t, dragged, still)
	for _, a := range []*widget.TextArea{dragged, still} {
		c := center(a.GetWidget().Rect)
		drv.Drag(c, c.Sub(image.Pt(0, 40)), 4)
	}
	is.True(dragged.ScrollContainer().ScrollTop > 0)
	is.Equal(still.ScrollContainer().ScrollTop, 0.0)

	view := dragged.ScrollContainer().GetWidget().Rect
	is.Equal(dragged.VSlider().GetWidget().Rect.Min.X-view.Max.X, 9)
	is.Equal(dragged.ScrollContainer().ViewRect().Min.Sub(view.Min), image.Pt(7, 7))
}

// A log the game adds to after the UI's update grows its area in that
// frame, the scrollbar never showing while the area grows to fit.
func TestTextArea_GrowsWithItsLog(t *testing.T) {
	is := is.New(t)
	log := widget.NewTextArea(widget.TextAreaOpts.FontFace(loadFont(t)), widget.TextAreaOpts.MaxLines(5),
		widget.TextAreaOpts.ContainerOpts(widget.ContainerOpts.WidgetOpts(widget.Opts.MinSize(300, 40))))
	ui, _ := column(t, log)
	drv, change := changer(t, ui)
	for i := range 7 {
		change(func() { log.AppendText("Event " + strings.Repeat("I", i+1) + "\n") })
		_, h := log.PreferredSize()
		is.Equal(log.GetWidget().Rect.Dy(), h)
		drv.Frames(1)
		is.True(!log.VSlider().GetWidget().IsVisible())
	}
}

// A text area as tall as its text follows the width it is given: narrower,
// its text wraps onto more lines and it grows in that frame, its scrollbar
// never showing; wider again, it shrinks back.
func TestTextArea_FollowsItsWidth(t *testing.T) {
	is := is.New(t)
	area := widget.NewTextArea(widget.TextAreaOpts.FontFace(loadFont(t)),
		widget.TextAreaOpts.Text("a line long enough to wrap on a narrow screen\nand another as long as the first one"),
		widget.TextAreaOpts.ContainerOpts(widget.ContainerOpts.WidgetOpts(widget.Opts.LayoutData(widget.RowLayoutData{Stretch: true}))))
	_, drv := column(t, area)
	tall := area.GetWidget().Rect.Dy()
	drv.Resize(200, 480)
	drv.Frames(1)
	_, h := area.PreferredSize()
	is.Equal(area.GetWidget().Rect.Dy(), h)
	is.True(h > tall)
	drv.Frames(1)
	is.True(!area.VSlider().GetWidget().IsVisible())
	drv.Resize(640, 480)
	drv.Frames(1)
	is.Equal(area.GetWidget().Rect.Dy(), tall)
}
