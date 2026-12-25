package widget_test

import (
	"image/color"
	"testing"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/themes"
	"github.com/ebitenui/ebitenui/uitest"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/matryer/is"
)

// A list combo shows its InitialEntry, by default its first, selected in
// its list too, without telling it.
func TestListComboButton_SelectedEntry_Initial(t *testing.T) {
	is := is.New(t)

	entries := []any{"first", "second", "third"}
	labels := widget.ListComboButtonOpts.EntryLabelFunc(func(e any) string { return "label " + label(e) }, label)
	for _, c := range []struct {
		opts []widget.ListComboButtonOpt
		want string
	}{
		{nil, "first"},
		{[]widget.ListComboButtonOpt{widget.ListComboButtonOpts.InitialEntry("second")}, "second"},
	} {
		told := 0
		l := newListComboButton(t, append(c.opts, widget.ListComboButtonOpts.Entries(entries), labels,
			widget.ListComboButtonOpts.EntrySelectedHandler(func(*widget.ListComboButtonEntrySelectedEventArgs) { told++ }))...)
		is.Equal(l.SelectedEntry(), c.want)
		is.Equal(l.Label(), "label "+c.want)
		is.Equal(l.List().SelectedEntry(), c.want)
		is.Equal(told, 0)
	}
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
	l.GetWidget().Queue().Run()

	is.Equal(l.SelectedEntry(), entries[1])
	is.Equal(eventArgs.Entry, entries[1])
	is.Equal(eventArgs.PreviousEntry, entries[0])
	is.Equal(l.Label(), "label second")

	l.SetSelectedEntry(entries[1])
	l.GetWidget().Queue().Run()
	is.Equal(numEvents, 1) // the change only: the first entry, shown as it was made, and the same one again, untold
}

// A list combo button selected from code tells of each selection once and
// ends on the last, its list kept open.
func TestListComboButton_SelectedFromCode(t *testing.T) {
	is := is.New(t)
	var told []any
	name := func(e any) string { s, _ := e.(string); return s }
	combo := newListComboButton(t, widget.ListComboButtonOpts.Entries([]any{"a", "b", "c"}), widget.ListComboButtonOpts.EntryLabelFunc(name, name),
		widget.ListComboButtonOpts.EntrySelectedHandler(func(a *widget.ListComboButtonEntrySelectedEventArgs) { told = append(told, a.Entry) }))
	combo.SetContentVisible(true)
	combo.SetSelectedEntry("b")
	combo.SetSelectedEntry("c")
	combo.GetWidget().Queue().Run()
	is.Equal(told, []any{"b", "c"})
	is.Equal([]any{combo.SelectedEntry(), combo.List().SelectedEntry(), combo.Label()}, []any{"c", "c", "c"})
	is.True(combo.ContentVisible())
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
	is.True(!l.ContentVisible())

	choose(1)

	is.Equal(numEvents, 1)       // the change only: the first entry, shown as it was made, and the same one again, untold
	is.True(!l.ContentVisible()) // chosen again, its list closes
}

// A list combo button given new entries shows them, each once, its open
// list sized to them. The entry selected stays while among them; else the
// first is selected, or none without entries, told of; one made without
// entries selects the first it is given.
func TestListComboButton_SetEntries(t *testing.T) {
	is := is.New(t)
	var told []any
	name := func(e any) string { s, _ := e.(string); return s }
	tell := widget.ListComboButtonOpts.EntrySelectedHandler(func(a *widget.ListComboButtonEntrySelectedEventArgs) {
		told = append(told, a.Entry)
	})
	combo := newListComboButton(t, widget.ListComboButtonOpts.Entries([]any{"a", "b", "c"}),
		widget.ListComboButtonOpts.EntryLabelFunc(name, name), tell)
	_, drv := column(t, combo)
	combo.SetSelectedEntry("b")
	combo.SetContentVisible(true)
	drv.Frames(1)
	list := combo.List()
	tall := list.GetWidget().Rect.Dy()

	combo.SetEntries([]any{"d", "b", "d"})
	drv.Frames(1)
	is.Equal(list.Entries(), []any{"d", "b"})
	is.True(list.GetWidget().Rect.Dy() < tall) // the open list sized to its entries
	is.Equal(combo.SelectedEntry(), "b")
	combo.SetEntries([]any{"e", "f"})
	drv.Frames(1)
	is.Equal([]any{combo.SelectedEntry(), list.SelectedEntry(), combo.Label()}, []any{"e", "e", "e"})
	combo.SetEntries(nil)
	drv.Frames(1)
	is.Equal([]any{combo.SelectedEntry(), list.SelectedEntry(), combo.Label()}, []any{nil, nil, ""})
	is.Equal(told, []any{"b", "e", nil})

	told = nil
	empty := newListComboButton(t, widget.ListComboButtonOpts.EntryLabelFunc(name, name), tell)
	empty.SetEntries([]any{"g", "h"})
	empty.GetWidget().Queue().Run()
	is.Equal([]any{empty.SelectedEntry(), empty.Label(), told}, []any{"g", "g", []any{"g"}})
}

// A list combo button chooses the entry its list's focus is on as Activate
// there does: told once, shown on the button, the list closed. Its list
// never selects the entry its focus moves to, given SelectFocus or not.
func TestListComboButton_SelectFocused(t *testing.T) {
	is := is.New(t)
	var told []any
	name := func(e any) string { s, _ := e.(string); return s }
	combo := newListComboButton(t, widget.ListComboButtonOpts.Entries([]any{"a", "b", "c"}), widget.ListComboButtonOpts.EntryLabelFunc(name, name),
		widget.ListComboButtonOpts.EntrySelectedHandler(func(a *widget.ListComboButtonEntrySelectedEventArgs) { told = append(told, a.Entry) }))
	_, drv := column(t, combo)
	combo.FocusNext()
	drv.Frames(1)
	is.Equal([]any{combo.SelectedEntry(), combo.List().SelectedEntry()}, []any{"a", "a"}) // the focus moved, nothing chosen
	combo.SelectFocused()
	drv.Frames(1)
	is.Equal([]any{combo.SelectedEntry(), combo.Label(), combo.ContentVisible(), told}, []any{"b", "b", false, []any{"b"}})

	focusing := widget.NewListComboButton(widget.ListComboButtonOpts.Entries([]any{"a", "b", "c"}), widget.ListComboButtonOpts.EntryLabelFunc(name, name),
		widget.ListComboButtonOpts.ListParams(&widget.ListParams{SelectFocus: new(true)})) // in the theme's look
	_, fdrv := column(t, focusing)
	focusing.FocusNext()
	fdrv.Frames(1)
	is.Equal([]any{focusing.SelectedEntry(), focusing.List().SelectedEntry()}, []any{"a", "a"})
}

// A game reads the entry the open list's keys are on; a closed list has
// none.
func TestListComboButton_FocusedEntry(t *testing.T) {
	is := is.New(t)
	combo := newListComboButton(t, widget.ListComboButtonOpts.Entries([]any{"a", "b", "c"}), widget.ListComboButtonOpts.EntryLabelFunc(label, label))
	is.Equal(combo.FocusedEntry(), nil)
	combo.FocusNext()
	is.Equal(combo.FocusedEntry(), "b")
	combo.SetContentVisible(false)
	is.Equal(combo.FocusedEntry(), nil)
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

// Enter in the open list chooses the entry the keys are on and closes the
// list: the combo's button, holding the focus, takes it as no click.
func TestListComboButton_EnterChoosesAndCloses(t *testing.T) {
	is := is.New(t)
	l := newListComboButton(t, widget.ListComboButtonOpts.Entries([]any{"first", "second", "third"}),
		widget.ListComboButtonOpts.EntryLabelFunc(label, label))
	ui, drv := column(t, l)
	ui.SetFocusedWidget(l)
	drv.Key(ebiten.KeyArrowDown)
	is.True(l.ContentVisible())
	drv.Key(ebiten.KeyArrowDown)
	drv.Key(ebiten.KeyEnter)
	is.Equal(l.SelectedEntry(), "second")
	drv.Frames(1)
	is.True(!l.ContentVisible())
	drv.Key(ebiten.KeyEnter)
	is.True(l.ContentVisible()) // closed, Enter opens it
}

func newListComboButton(t *testing.T, opts ...widget.ListComboButtonOpt) *widget.ListComboButton {
	t.Helper()

	l := widget.NewListComboButton(append(opts, []widget.ListComboButtonOpt{
		widget.ListComboButtonOpts.ButtonParams(&widget.ButtonParams{
			Image: &widget.ButtonImage{
				Idle:    newNineSliceEmpty(),
				Pressed: newNineSliceEmpty(),
			}},
		),
		widget.ListComboButtonOpts.ListParams(&widget.ListParams{
			ScrollContainerImage: emptyView(),
			Slider:               emptySlider(),
			EntryColor:           clearColors(),
			EntryFace:            loadFont(t),
		}),
		widget.ListComboButtonOpts.Text(loadFont(t), &widget.GraphicImage{
			Idle:     ebiten.NewImage(1, 1),
			Disabled: ebiten.NewImage(1, 1),
		}, &widget.ButtonTextColor{
			Idle:     color.Transparent,
			Disabled: color.Transparent,
		}),
	}...)...)

	l.GetWidget().Queue().Run()
	render(l)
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
		widget.ListComboButtonOpts.EntryLabelFunc(label, nil),
		widget.ListComboButtonOpts.EntryWidgetFunc(func(e any) widget.PreferredSizeLocateableWidget {
			built = append(built, e)
			return newSimpleWidget(30, 15, nil)
		}),
	)

	is.Equal(built, []any{"a", "b"})
	is.Equal(len(l.List().Rows().Widgets()), 2) // widgets in place of labels
}

// A list combo button leaves the caller's entries as they are, showing
// each once.
func TestListComboButton_EntriesLeftAsGiven(t *testing.T) {
	is := is.New(t)
	entries := []any{"a", "a", "b", "a"}
	l := newListComboButton(t, widget.ListComboButtonOpts.Entries(entries), widget.ListComboButtonOpts.EntryLabelFunc(label, label))
	is.Equal(entries, []any{"a", "a", "b", "a"})
	is.Equal(l.List().Entries(), []any{"a", "b"})
}

// The widgets of a list combo button's entries (EntryWidgetFunc) show their
// tooltips while its list is open.
func TestListComboButton_EntryWidgetsShowTheirToolTips(t *testing.T) {
	is := is.New(t)
	tip := textTip("tip")
	var entry *widget.Container
	l := newListComboButton(t, widget.ListComboButtonOpts.Entries([]any{"a"}),
		widget.ListComboButtonOpts.EntryLabelFunc(func(any) string { return "a" }, nil),
		widget.ListComboButtonOpts.EntryWidgetFunc(func(any) widget.PreferredSizeLocateableWidget {
			entry = widget.NewContainer(widget.ContainerOpts.WidgetOpts(widget.Opts.MinSize(80, 30), widget.Opts.ToolTip(tip)))
			return entry
		}))
	root := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout()))
	root.AddChild(l)
	ui := &ebitenui.UI{Container: root, PrimaryTheme: themes.GetBasicDarkTheme()}
	drv := uitest.New(t, 320, 240, ui.Update, ui.Draw)
	drv.Frames(1)
	l.SetContentVisible(true)
	drv.Frames(2)
	drv.Cursor = center(entry.GetWidget().Rect)
	drv.Frames(2)
	is.True(ui.IsWindowOpen(tip.Window()))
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

// A theme switch keeps a list combo button's list open, its focus and its
// entry, tells nothing, and gives it the new theme's look.
func TestListComboButton_ThemeSwitchKeepsItsState(t *testing.T) {
	is := is.New(t)
	told := 0
	l := widget.NewListComboButton(widget.ListComboButtonOpts.Entries([]any{"first", "second"}),
		widget.ListComboButtonOpts.EntryLabelFunc(label, label),
		widget.ListComboButtonOpts.EntrySelectedHandler(func(*widget.ListComboButtonEntrySelectedEventArgs) { told++ }))
	l.SetSelectedEntry("second")
	ui, drv := column(t, l)
	is.Equal(told, 1) // the entry set, and nothing more as it is laid out
	told = 0
	l.Focus(true)
	l.SetContentVisible(true)
	drv.Frames(1)
	button := l.Button()

	light := themes.GetBasicLightTheme()
	ui.PrimaryTheme = light
	drv.Frames(2)
	is.True(l.Button() == button) // the same button
	is.True(l.ContentVisible() && l.IsFocused())
	is.Equal(l.SelectedEntry(), "second")
	is.Equal(told, 0)
	is.True(button.Button().Button().ComputedParams().Image.Idle == light.ListComboButtonTheme.Button.Image.Idle) // in the new look
}
