package widget_test

import (
	"image/color"
	"testing"

	"github.com/ebitenui/ebitenui/event"
	"github.com/ebitenui/ebitenui/uitest"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/matryer/is"
)

func TestListComboButton_SelectedEntry_Initial(t *testing.T) {
	is := is.New(t)

	entries := []any{"first", "second", "third"}

	l := newListComboButton(t,
		widget.ListComboButtonOpts.Entries(entries),

		widget.ListComboButtonOpts.EntryLabelFunc(
			func(e any) string {
				result, _ := e.(string)
				return "label " + result
			}, label))

	is.Equal(l.SelectedEntry(), entries[0])
	is.Equal(l.Label(), "label first")
}

func TestListComboButton_SetSelectedEntry(t *testing.T) {
	is := is.New(t)

	entries := []any{"first", "second", "third"}

	var eventArgs *widget.ListComboButtonEntrySelectedEventArgs
	numEvents := 0

	l := newListComboButton(t,
		widget.ListComboButtonOpts.Entries(entries),

		widget.ListComboButtonOpts.EntrySelectedHandler(func(args *widget.ListComboButtonEntrySelectedEventArgs) {
			eventArgs = args
			numEvents++
		}),

		widget.ListComboButtonOpts.EntryLabelFunc(
			func(e any) string {
				result, _ := e.(string)
				return "label " + result
			}, label))

	l.SetSelectedEntry(entries[1])
	event.ExecuteDeferred()

	is.Equal(l.SelectedEntry(), entries[1])
	is.Equal(eventArgs.Entry, entries[1])
	is.Equal(eventArgs.PreviousEntry, entries[0])
	is.Equal(l.Label(), "label second")

	l.SetSelectedEntry(entries[1])
	event.ExecuteDeferred()
	is.Equal(numEvents, 2)
}

func TestListComboButton_EntrySelectedEvent_User(t *testing.T) {
	is := is.New(t)

	entries := []any{"first", "second", "third"}

	var eventArgs *widget.ListComboButtonEntrySelectedEventArgs
	numEvents := 0

	l := newListComboButton(t,
		widget.ListComboButtonOpts.Entries(entries),

		widget.ListComboButtonOpts.EntrySelectedHandler(func(args *widget.ListComboButtonEntrySelectedEventArgs) {
			eventArgs = args
			numEvents++
		}),

		widget.ListComboButtonOpts.EntryLabelFunc(
			func(e any) string {
				result, _ := e.(string)
				return "label " + result
			}, label))

	_, drv := column(t, l)
	choose := func(i int) { // opens the list and clicks entry i
		drv.ClickIn(l.Button().GetWidget().Rect)
		drv.Frames(1)
		drv.ClickIn(listComboButtonContentList(l).Rows().RowRect(i))
	}

	choose(1)

	is.Equal(l.SelectedEntry(), entries[1])
	is.Equal(eventArgs.Entry, entries[1])
	is.Equal(eventArgs.PreviousEntry, entries[0])
	is.Equal(l.Label(), "label second")

	choose(1)

	is.Equal(numEvents, 3)
}

// The game, or a click on the button, opens a list combo button's list and
// closes it again.
func TestListComboButton_OpenAndClose(t *testing.T) {
	for name, toggle := range map[string]func(drv *uitest.Driver, l *widget.ListComboButton){
		"by the game": func(_ *uitest.Driver, l *widget.ListComboButton) { l.SetContentVisible(!l.ContentVisible()) },
		"by a click":  func(drv *uitest.Driver, l *widget.ListComboButton) { drv.ClickIn(l.Button().GetWidget().Rect) },
	} {
		t.Run(name, func(t *testing.T) {
			is := is.New(t)

			l := newListComboButton(t, widget.ListComboButtonOpts.Entries([]any{"first", "second", "third"}),
				widget.ListComboButtonOpts.EntryLabelFunc(label, label))
			_, drv := column(t, l)

			toggle(drv, l)
			is.True(l.ContentVisible())
			toggle(drv, l)
			is.True(!l.ContentVisible())
		})
	}
}

func newListComboButton(t *testing.T, opts ...widget.ListComboButtonOpt) *widget.ListComboButton {
	t.Helper()

	l := widget.NewListComboButton(append(opts, []widget.ListComboButtonOpt{
		widget.ListComboButtonOpts.ButtonParams(&widget.ButtonParams{
			Image: &widget.ButtonImage{
				Idle:    newNineSliceEmpty(t),
				Pressed: newNineSliceEmpty(t),
			}},
		),
		widget.ListComboButtonOpts.ListParams(&widget.ListParams{
			ScrollContainerImage: emptyView(t),
			Slider:               emptySlider(t),
			EntryColor:           clearColors(),
			EntryFace:            loadFont(t),
		}),
		widget.ListComboButtonOpts.Text(loadFont(t), &widget.GraphicImage{
			Idle:     newImageEmpty(t),
			Disabled: newImageEmpty(t),
		}, &widget.ButtonTextColor{
			Idle:     color.Transparent,
			Disabled: color.Transparent,
		}),
	}...)...)

	event.ExecuteDeferred()
	render(l, t)
	return l
}

func listComboButtonContentList(l *widget.ListComboButton) *widget.List {
	result, _ := l.Button().Button().Content().(*widget.List)
	return result
}

// The open list of a ListComboButton shows its entries as the widgets
// EntryWidgetFunc builds.
func TestListComboButton_EntryWidgets(t *testing.T) {
	is := is.New(t)

	var built []any
	l := newListComboButton(t,
		widget.ListComboButtonOpts.Entries([]any{"a", "b"}),
		widget.ListComboButtonOpts.EntryLabelFunc(func(e any) string { return e.(string) }, nil),
		widget.ListComboButtonOpts.EntryWidgetFunc(func(e any) widget.PreferredSizeLocateableWidget {
			built = append(built, e)
			return newSimpleWidget(30, 15, nil)
		}),
	)

	is.Equal(built, []any{"a", "b"})
	is.Equal(len(l.List().Rows().Widgets()), 2) // widgets in place of labels
}

// With MeasureLabels its list measures every label as it is made, so the
// open list is as wide as its widest entry from the first time it opens;
// without, as wide as the entries it has shown yet.
func TestListComboButton_MeasureLabels(t *testing.T) {
	is := is.New(t)

	width := func(opts ...widget.ListComboButtonOpt) int {
		l := newListComboButton(t, append(opts, widget.ListComboButtonOpts.Entries(entriesNamed(100, 90)),
			widget.ListComboButtonOpts.EntryLabelFunc(nameOf, nameOf))...)
		w, _ := l.List().PreferredSize()
		return w
	}
	lazy, all := width(), width(widget.ListComboButtonOpts.MeasureLabels())
	is.True(all > 2*lazy) // the wide entry, out of view, counted
}
