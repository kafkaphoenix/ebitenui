package widget_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/matryer/is"
)

// named is an entry whose label changes.
type named struct{ name string }

func nameOf(e any) string { return e.(*named).name }

// entriesNamed returns n entries named "a", the one at wide named a long
// name.
func entriesNamed(n, wide int) []any {
	e := make([]any, n)
	for i := range e {
		e[i] = &named{"a"}
	}
	e[wide].(*named).name = strings.Repeat("wide ", 20)
	return e
}

// A list measures its labels as their rows come into view, so a wide label
// further down widens it only then; with MeasureLabels it is as wide as
// its widest label from the start, and stays so as entries come, go and
// change.
func TestList_MeasureLabels(t *testing.T) {
	is := is.New(t)

	lazy := newList(t, widget.ListOpts.Entries(entriesNamed(100, 90)), widget.ListOpts.EntryLabelFunc(nameOf))
	entries := entriesNamed(100, 90)
	all := newList(t, widget.ListOpts.Entries(entries), widget.ListOpts.EntryLabelFunc(nameOf), widget.ListOpts.MeasureLabels())
	lazyW, _ := lazy.Rows().PreferredSize()
	wide, _ := all.Rows().PreferredSize()
	is.True(wide > 2*lazyW) // the wide label, out of view, counted

	all.RemoveEntry(entries[90])
	narrow, _ := all.Rows().PreferredSize()
	is.Equal(narrow, lazyW) // it narrows as the widest goes

	entries[5].(*named).name = strings.Repeat("wide ", 20)
	all.UpdateEntry(entries[5])
	w, _ := all.Rows().PreferredSize()
	is.Equal(w, wide) // and widens as one changes

	all.SetEntries(entriesNamed(3, 1))
	w, _ = all.Rows().PreferredSize()
	is.Equal(w, wide)
	all.AddEntry(&named{strings.Repeat("wider ", 20)})
	w, _ = all.Rows().PreferredSize()
	is.True(w > wide)
}

// A list in a column as wide as it prefers widens to the labels it shows
// though its view draws nothing, as wide as a list measuring all its
// labels: as it starts with no width, and off the screen as its entries
// change, after its view drew them.
func TestList_WidensUndrawn(t *testing.T) {
	is := is.New(t)
	label := widget.ListOpts.EntryLabelFunc(func(e any) string { return e.(string) })
	measured := func(entries []any) int {
		w, _ := newList(t, widget.ListOpts.Entries(entries), label, widget.ListOpts.MeasureLabels()).PreferredSize()
		return w
	}
	short, long := []any{"Alpha Centauri", "Barnard"}, []any{"Alpha Centauri", "Barnard", "Proxima Centauri b and c"}

	l := widget.NewList(widget.ListOpts.Entries(short), label,
		widget.ListOpts.ScrollContainerImage(emptyView(t)),
		widget.ListOpts.SliderParams(emptySlider(t)),
		widget.ListOpts.EntryFontFace(loadFont(t)),
		widget.ListOpts.EntryColor(clearColors()),
	)
	root := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewGridLayout(widget.GridLayoutOpts.Columns(2))))
	root.AddChild(newSimpleWidget(500, 10, nil), l) // the list right of x 500
	ui := &ebitenui.UI{Container: root}
	wide, narrow := ebiten.NewImage(800, 300), ebiten.NewImage(400, 300)
	for range 3 {
		frame(ui, wide)
	}
	is.True(measured(short) > 60) // the labels' width
	is.Equal(l.GetWidget().Rect.Dx(), measured(short))

	l.SetEntries(long)
	for range 3 {
		frame(ui, narrow) // the list off the screen
	}
	is.True(measured(long) > measured(short))
	is.Equal(l.GetWidget().Rect.Dx(), measured(long))
}

// A list measuring its labels may have at most ListMeasureLabelsMax
// entries: one made with more, or given more, panics.
func TestList_MeasureLabelsAtMost(t *testing.T) {
	is := is.New(t)

	over := entriesNamed(widget.ListMeasureLabelsMax+1, 0)
	opts := []widget.ListOpt{widget.ListOpts.EntryLabelFunc(nameOf), widget.ListOpts.MeasureLabels()}
	is.Equal(try(func() { widget.NewList(append(opts, widget.ListOpts.Entries(over))...) }), tooMany(len(over))) // made with more

	l := newList(t, append(opts, widget.ListOpts.Entries(over[:widget.ListMeasureLabelsMax]))...)
	is.Equal(try(func() { l.AddEntry(over[widget.ListMeasureLabelsMax]) }), tooMany(len(over))) // given one more
	is.Equal(try(func() { l.SetEntries(over) }), tooMany(len(over)))                            // set to more

	// Without it, as many as wanted.
	newList(t, widget.ListOpts.EntryLabelFunc(nameOf), widget.ListOpts.Entries(over))
}

// tooMany is what a list measuring its labels panics with at n entries,
// too many.
func tooMany(n int) string {
	return fmt.Sprintf("List: MeasureLabels takes at most %d entries (ListMeasureLabelsMax), not %d", widget.ListMeasureLabelsMax, n)
}
