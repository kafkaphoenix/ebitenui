package widget_test

import (
	img "image"
	"strconv"
	"strings"
	"testing"

	"github.com/ebitenui/ebitenui/uitest"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
)

// longList is a list of n entries, laid out on a 200 by 300 screen.
func longList(t *testing.T, n int) (*widget.List, *ebiten.Image) {
	t.Helper()
	entries := make([]any, n)
	for i := range entries {
		entries[i] = strconv.Itoa(i)
	}
	l, screen := newList(t, widget.ListOpts.Entries(entries), widget.ListOpts.EntryLabelFunc(label)), ebiten.NewImage(200, 300)
	for range 2 {
		l.Render(screen)
	}
	return l, screen
}

// scrolled returns how many pixels sc's content is scrolled up, as last
// laid out.
func scrolled(sc *widget.ScrollContainer) int {
	return sc.ViewRect().Min.Y - sc.ContentRect().Min.Y
}

// wheel turns d's wheel notches over w, the platform making pixels of
// them, for an update of w.
func wheel(d *uitest.Devices, w interface {
	widget.Updater
	widget.HasWidget
}, notches, pixels float64) {
	d.Cursor = center(w.GetWidget().Rect)
	d.WheelY, d.ScrollY = notches, pixels
	updateOnce(w, &widget.UpdateObject{})
}

// scrollList turns d's wheel over the list, as wheel does, and lays the
// list out again.
func scrollList(l *widget.List, d *uitest.Devices, screen *ebiten.Image, notches, pixels float64) {
	wheel(d, l, notches, pixels)
	for range 2 {
		l.Render(screen)
	}
}

// A wheel turned over a list scrolls it the pixels the platform's settings
// make of the turn, which the widget under the pointer is told alongside
// the notches. For ebitenui/ebitenui#200.
func TestList_TheWheelScrollsThePlatformsPixels(t *testing.T) {
	l, screen := longList(t, 10_000)
	d := uitest.Use(t)
	d.Cursor = img.Pt(100, 150)
	d.WheelY, d.ScrollY = -1, -7
	updateOnce(l, &widget.UpdateObject{})
	for range 2 {
		l.Render(screen)
	}
	if got := scrolled(l.ScrollContainer()); got != 7 {
		t.Errorf("a notch the platform makes 7 pixels scrolled %d", got)
	}
}

// A precision touchpad scrolls a fraction of a pixel at a time; the
// fractions add up rather than round away.
func TestList_FractionsOfAPixelAddUp(t *testing.T) {
	l, screen := longList(t, 10_000)
	d := uitest.Use(t)
	scrollList(l, d, screen, -0.1, -0.4)
	if got := scrolled(l.ScrollContainer()); got != 0 {
		t.Errorf("0.4 pixels scrolled %d", got)
	}
	scrollList(l, d, screen, -0.1, -0.4)
	scrollList(l, d, screen, -0.1, -0.4)
	if got := scrolled(l.ScrollContainer()); got != 1 {
		t.Errorf("1.2 pixels scrolled %d, want 1", got)
	}
}

// A slider moves a page a notch of the wheel; half a notch, as a touchpad
// gives, waits for the other half.
func TestSlider_HalfNotchesAddUp(t *testing.T) {
	s, drv := wheeledSlider(t, widget.SliderOpts.InitialCurrent(50))
	r := s.GetWidget().Rect
	scroll := func(notches float64) {
		drv.Cursor, drv.WheelY = img.Pt(r.Min.X+2, center(r).Y), notches // on the track, off the handle
		drv.Frames(1)
	}
	scroll(-0.5)
	if s.Current != 50 {
		t.Errorf("half a notch down moved it to %d", s.Current)
	}
	scroll(-0.5)
	if s.Current != 40 {
		t.Errorf("two halves down moved it to %d, want a page, 40", s.Current)
	}
}

// The platform's pixels scroll a text area as many pixels.
func TestTextArea_TheWheelScrollsThePlatformsPixels(t *testing.T) {
	a := newTextArea(t,
		widget.TextAreaOpts.VerticalScrollbar(widget.ScrollbarAlways),
		widget.TextAreaOpts.Text(strings.Repeat("a line\n", 40)),
	)
	a.GetWidget().Rect = img.Rect(0, 0, 200, 60)
	render(a, t)
	view := a.ScrollContainer().ViewRect().Dy()
	span := a.ScrollContainer().ContentRect().Dy() - view
	if span <= 0 {
		t.Fatalf("the text scrolls %d pixels: it fits in view", span)
	}
	from := scrolled(a.ScrollContainer())
	wheel(uitest.Use(t), a, -1, -float64(span)/4)
	render(a, t)
	if got, want := scrolled(a.ScrollContainer())-from, span/4; got != want {
		t.Errorf("a quarter of the span scrolled %d pixels, want %d", got, want)
	}
}
