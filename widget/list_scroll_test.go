package widget_test

import (
	"strconv"
	"testing"

	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/matryer/is"
)

// ScrollToIndex scrolls the list at once, as little as shows entry i's row
// whole: one below the view comes to its bottom, one above to its top, one
// in view stays; an index out of range scrolls nothing.
func TestList_ScrollToIndex(t *testing.T) {
	is := is.New(t)

	entries := make([]any, 1000)
	for i := range entries {
		entries[i] = strconv.Itoa(i)
	}
	l := newList(t, widget.ListOpts.Entries(entries), widget.ListOpts.EntryLabelFunc(label))
	screen := ebiten.NewImage(200, 300)
	draw := func() {
		for range 2 {
			l.Render(screen)
		}
	}
	view := func() (int, int) {
		v := l.ScrollContainer().ViewRect()
		return v.Min.Y, v.Max.Y
	}
	row := func(i int) (int, int) {
		r := l.Rows().RowRect(i)
		return r.Min.Y, r.Max.Y
	}

	l.ScrollToIndex(500)
	draw()
	is.Equal(shownLabel(l, 500), "500")
	_, vBottom := view()
	_, rBottom := row(500)
	is.Equal(rBottom, vBottom) // at the bottom

	l.ScrollToIndex(400)
	draw()
	vTop, _ := view()
	rTop, _ := row(400)
	is.Equal(rTop, vTop) // at the top

	at := l.ScrollContainer().ScrollTop
	l.ScrollToIndex(401)
	l.ScrollToIndex(-1)
	l.ScrollToIndex(1000)
	draw()
	is.Equal(l.ScrollContainer().ScrollTop, at) // in view, or none: no scroll
	h0, h1 := l.Rows().RowSpan(0)
	l.Update(&widget.UpdateObject{})
	is.Equal(l.VSlider().Current, 400*(h1-h0)) // the scrollbar at row 400's top

	l.ScrollToIndex(0)
	draw()
	is.Equal(l.ScrollContainer().ScrollTop, 0.0)
}

// A list scrolled to an entry right after its entries change, set anew
// or filtered, shows it whole, laid out for them first.
func TestList_ScrollToIndexAfterAChange(t *testing.T) {
	entries := make([]any, 1000)
	for i := range entries {
		entries[i] = strconv.Itoa(i)
	}
	for name, c := range map[string]struct {
		start  []any
		change func(l *widget.List)
	}{
		"fewer": {entries, func(l *widget.List) { l.SetEntries(entries[:100]) }},
		"filtered": {entries, func(l *widget.List) {
			l.SetFilter(func(e any) bool { n, _ := strconv.Atoi(label(e)); return n < 100 })
		}},
	} {
		t.Run(name, func(t *testing.T) {
			is := is.New(t)
			l := newList(t, widget.ListOpts.Entries(c.start), widget.ListOpts.EntryLabelFunc(label))
			screen := ebiten.NewImage(200, 300)
			draw := func() {
				for range 2 {
					l.Render(screen)
				}
			}
			draw()
			c.change(l)
			l.ScrollToIndex(99)
			draw()
			is.Equal(shownLabel(l, 99), "99")
			is.Equal(l.Rows().RowRect(99).Max.Y, l.ScrollContainer().ViewRect().Max.Y) // at the bottom
		})
	}
}

// An entry added and selected comes into view as the focus moves to it,
// each in turn from the list's top: once at its end too, where each new
// row lands just below the view.
func TestList_AddedAndSelectedComesIntoView(t *testing.T) {
	entries := make([]any, 21)
	for i := range entries {
		entries[i] = strconv.Itoa(i)
	}
	l := widget.NewList(widget.ListOpts.Entries(entries), widget.ListOpts.EntryLabelFunc(label),
		widget.ListOpts.ContainerOpts(widget.ContainerOpts.WidgetOpts(widget.Opts.MinSize(150, 300),
			widget.Opts.LayoutData(widget.RowLayoutData{MaxHeight: 300}))))
	_, drv := column(t, l)
	for i := 21; i < 27; i++ {
		e := strconv.Itoa(i)
		l.AddEntry(e)
		l.SetSelectedEntry(e)
		drv.Frames(15)
		if r := l.Rows().RowRect(i); !r.In(l.ScrollContainer().ViewRect()) {
			t.Fatalf("entry %d added and selected: its row %v out of the view %v", i, r, l.ScrollContainer().ViewRect())
		}
	}
}
