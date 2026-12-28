package widget_test

import (
	img "image"
	"image/color"
	"math"
	"strconv"
	"testing"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/themes"
	"github.com/ebitenui/ebitenui/uitest"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/matryer/is"
)

func TestList_SelectedEntry_Initial(t *testing.T) {
	is := is.New(t)

	entries := []any{"first", "second", "third"}

	list := newList(t,
		widget.ListOpts.Entries(entries),

		widget.ListOpts.EntryLabelFunc(label),

		widget.ListOpts.EntrySelectedHandler(func(_ *widget.ListEntrySelectedEventArgs) {
			is.Fail() // event fired without previous action
		}))

	is.Equal(list.SelectedEntry(), nil)
}

func TestList_NoSliderOpts(t *testing.T) {
	entries := []any{"first", "second", "third"}
	_ = widget.NewList(
		widget.ListOpts.Entries(entries),

		widget.ListOpts.EntryLabelFunc(label),

		widget.ListOpts.EntrySelectedHandler(func(_ *widget.ListEntrySelectedEventArgs) {
		}),
		widget.ListOpts.ScrollContainerImage(emptyView()),

		widget.ListOpts.HorizontalScrollbar(widget.ScrollbarNever),
		widget.ListOpts.VerticalScrollbar(widget.ScrollbarNever),

		widget.ListOpts.EntryFontFace(loadFont(t)),

		widget.ListOpts.EntryColor(clearColors()),
	)
}

// The game selecting an entry, or a click on it, selects it and tells of
// it once; the same entry again tells nothing.
func TestList_SelectEntry(t *testing.T) {
	entries := []any{"first", "second", "third"}
	for name, choose := range map[string]func(l *widget.List, d *uitest.Devices){
		"by the game": func(l *widget.List, _ *uitest.Devices) {
			l.SetSelectedEntry(entries[1])
			l.GetWidget().Queue().Run()
		},
		"by a click": func(l *widget.List, d *uitest.Devices) { clickListEntry(l, d, 1) },
	} {
		t.Run(name, func(t *testing.T) {
			is := is.New(t)

			d := uitest.Use(t)
			var told []any
			l := newList(t, widget.ListOpts.Entries(entries), widget.ListOpts.EntryLabelFunc(label),
				widget.ListOpts.EntrySelectedHandler(func(args *widget.ListEntrySelectedEventArgs) { told = append(told, args.Entry) }))

			choose(l, d)
			is.Equal(l.SelectedEntry(), entries[1])
			is.Equal(told, []any{entries[1]})

			choose(l, d)
			is.Equal(len(told), 1)
		})
	}
}

func TestList_UpdateEntry(t *testing.T) {
	is := is.New(t)

	type listEntry struct {
		label string
	}

	entries := []any{
		&listEntry{label: "first"},
		&listEntry{label: "second"},
		&listEntry{label: "third"},
	}

	list := newList(t,
		widget.ListOpts.Entries(entries),

		widget.ListOpts.EntryLabelFunc(func(e any) string {
			return entryOf[*listEntry](e).label
		}),
	)

	entry := as[*listEntry](t, entries[1])

	is.Equal(shownLabel(list, 1), "second")

	screen := ebiten.NewImage(200, 300)
	entry.label = "updated"
	list.Render(screen)
	is.Equal(shownLabel(list, 1), "second") // a row shows what its entry was as it was bound

	list.UpdateEntry(entry)
	list.Render(screen)
	is.Equal(shownLabel(list, 1), "updated")
}

func TestList_EntrySelectedEvent_IncludesList(t *testing.T) {
	is := is.New(t)

	entries := []any{"first", "second", "third"}

	var eventArgs *widget.ListEntrySelectedEventArgs
	var selectedEntry any

	list := newList(t,
		widget.ListOpts.Entries(entries),

		widget.ListOpts.EntryLabelFunc(label),

		widget.ListOpts.EntrySelectedHandler(func(args *widget.ListEntrySelectedEventArgs) {
			eventArgs = args
			selectedEntry = args.List.SelectedEntry()
		}))

	list.SetSelectedEntry(entries[1])
	list.GetWidget().Queue().Run()

	is.Equal(eventArgs.List, list)
	is.Equal(selectedEntry, entries[1])
}

func TestList_EntrySelectedEvent_User_AllowReselect(t *testing.T) {
	is := is.New(t)
	d := uitest.Use(t)

	entries := []any{"first", "second", "third"}

	var eventArgs *widget.ListEntrySelectedEventArgs
	numEvents := 0

	list := newList(t,
		widget.ListOpts.Entries(entries),

		widget.ListOpts.EntryLabelFunc(label),

		widget.ListOpts.AllowReselect(),

		widget.ListOpts.EntrySelectedHandler(func(args *widget.ListEntrySelectedEventArgs) {
			eventArgs = args
			numEvents++
		}))

	clickListEntry(list, d, 1)

	is.Equal(eventArgs.Entry, entries[1])
	is.Equal(list.SelectedEntry(), entries[1])

	clickListEntry(list, d, 1)

	is.Equal(eventArgs.Entry, entries[1])
	is.Equal(eventArgs.PreviousEntry, entries[1])
	is.Equal(list.SelectedEntry(), entries[1])

	is.Equal(numEvents, 2)
}

func TestList_Entries_SortedOnCreate(t *testing.T) {
	is := is.New(t)

	list := newList(t,
		widget.ListOpts.Entries([]any{"third", "first", "second"}),
		widget.ListOpts.EntrySortFunc(func(a, b any) int {
			left := label(a)
			right := label(b)
			switch {
			case left < right:
				return -1
			case left > right:
				return 1
			default:
				return 0
			}
		}),
		widget.ListOpts.EntryLabelFunc(label),
	)

	is.Equal(list.Entries()[0], "first")
	is.Equal(list.Entries()[1], "second")
	is.Equal(list.Entries()[2], "third")
	is.Equal(shownLabel(list, 0), "first")
	is.Equal(shownLabel(list, 1), "second")
	is.Equal(shownLabel(list, 2), "third")
}

func TestList_AddEntry_Resorts(t *testing.T) {
	is := is.New(t)

	list := newList(t,
		widget.ListOpts.Entries([]any{2, 4}),
		widget.ListOpts.EntrySortFunc(func(a, b any) int {
			return entryOf[int](a) - entryOf[int](b)
		}),
		widget.ListOpts.EntryLabelFunc(func(e any) string {
			return strconv.Itoa(entryOf[int](e))
		}),
	)

	list.AddEntry(3)
	render(list)

	is.Equal(list.Entries(), []any{2, 3, 4})
	is.Equal([]string{shownLabel(list, 0), shownLabel(list, 1), shownLabel(list, 2)}, []string{"2", "3", "4"})
}

// listUI returns theme's UI with the key focus over l, laid out 200 by
// 140 on a 640 by 480 screen, and its driver, no frame run yet.
func listUI(t *testing.T, theme *widget.Theme, l *widget.List) (*ebitenui.UI, *uitest.Driver) {
	t.Helper()
	root := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewGridLayout(widget.GridLayoutOpts.Columns(1),
		widget.GridLayoutOpts.Stretch([]bool{true}, []bool{true}), widget.GridLayoutOpts.Padding(&widget.Insets{Right: 440, Bottom: 340}))))
	root.AddChild(l)
	ui := &ebitenui.UI{Container: root, PrimaryTheme: theme, KeyFocus: true}
	return ui, uitest.New(t, 640, 480, ui.Update, ui.Draw)
}

// height is entry e's widget's height in pagedList and arrowsList: 30 and
// 50 pixels in turn.
func height(e any) int { return 30 + 20*(entryOf[int](e)%2) }

// seenEntries makes entry widgets height tall that call seen with their
// entry as they draw.
func seenEntries(seen func(e any)) widget.ListOpt {
	return widget.ListOpts.EntryWidgetFunc(func(e any) widget.PreferredSizeLocateableWidget {
		return &recordingWidget{simpleWidget: newSimpleWidget(100, height(e), nil), drew: func() { seen(e) }}
	})
}

func newList(t *testing.T, opts ...widget.ListOpt) *widget.List {
	t.Helper()

	l := widget.NewList(append(opts, []widget.ListOpt{
		widget.ListOpts.ScrollContainerImage(emptyView()),

		widget.ListOpts.SliderParams(emptySlider()),

		widget.ListOpts.EntryFontFace(loadFont(t)),

		widget.ListOpts.EntryColor(clearColors()),
	}...)...)

	l.SetLocation(img.Rect(0, 0, 200, 300))
	l.GetWidget().Queue().Run()
	render(l)
	render(l) // the rows in view, laid out
	return l
}

// shownLabel returns the label entry i's row shows, "" when it isn't in
// view.
func shownLabel(l *widget.List, i int) string {
	for _, r := range l.Rows().Labels() {
		if r.Entry() == i {
			return r.Text().Label
		}
	}
	return ""
}

// clickListEntry clicks the middle of entry i's row: presses, lets go
// and clicks there.
func clickListEntry(l *widget.List, d *uitest.Devices, i int) {
	clickAt(l, d, center(l.Rows().RowRect(i)))
}

// A list selects the entry it is clicked on as the button is let go, or,
// with SelectPressed, as it goes down, once either way, even where it
// tells of an entry chosen again (AllowReselect).
func TestList_SelectsOnReleaseOrPress(t *testing.T) {
	for _, tc := range []struct {
		name    string
		opts    []widget.ListOpt
		pressed any // selected while the button is down
	}{
		{"on release", nil, nil},
		{"pressed", []widget.ListOpt{widget.ListOpts.SelectPressed()}, "b"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			is := is.New(t)
			d := uitest.Use(t)
			told := 0
			l := newList(t, append(tc.opts, widget.ListOpts.Entries([]any{"a", "b"}), widget.ListOpts.EntryLabelFunc(label),
				widget.ListOpts.AllowReselect(), widget.ListOpts.EntrySelectedHandler(func(*widget.ListEntrySelectedEventArgs) { told++ }))...)
			p := center(l.Rows().RowRect(1))
			pointAt(l, d, p, true)
			is.Equal(l.SelectedEntry(), tc.pressed)
			pointAt(l, d, p, false)
			is.Equal(l.SelectedEntry(), "b")
			is.Equal(told, 1)
		})
	}
}

// Entries can be widgets, built per entry, with neither a label function nor
// a font: each shows inside its entry's button, clicking the button selects
// the entry, and UpdateEntry builds the widget again.
func TestList_EntryWidgets(t *testing.T) {
	is := is.New(t)
	d := uitest.Use(t)

	built := map[any]int{}
	widgets := map[any]*simpleWidget{}
	var selected any
	l := widget.NewList(
		widget.ListOpts.Entries([]any{"a", "b"}),
		widget.ListOpts.EntryWidgetFunc(func(e any) widget.PreferredSizeLocateableWidget {
			built[e]++
			widgets[e] = newSimpleWidget(30, 15, nil)
			return widgets[e]
		}),
		widget.ListOpts.EntrySelectedHandler(func(args *widget.ListEntrySelectedEventArgs) { selected = args.Entry }),
		widget.ListOpts.ScrollContainerImage(emptyView()),
		widget.ListOpts.SliderParams(emptySlider()),
		widget.ListOpts.EntryColor(clearColors()),
	)
	l.SetLocation(img.Rect(0, 0, 100, 100))
	l.GetWidget().Queue().Run()
	render(l)

	is.Equal(len(built), 2)
	is.True(!widgets["b"].GetWidget().Rect.Empty() && widgets["b"].GetWidget().Rect.In(l.Rows().RowRect(1))) // inside its row

	clickListEntry(l, d, 1)
	is.Equal(selected, "b") // selected by clicking
	clickListEntry(l, d, 0)
	is.Equal(selected, "a") // the entry clicked, row by row

	l.UpdateEntry("b")
	is.Equal(built["b"], 2) // built again
}

// newEntryImages returns entry images, each its own.
func newEntryImages() *widget.ListEntryImage {
	return &widget.ListEntryImage{
		Unselected: newNineSliceEmpty(), DisabledUnselected: newNineSliceEmpty(),
		Focused: newNineSliceEmpty(), Selecting: newNineSliceEmpty(),
		Selected: newNineSliceEmpty(), DisabledSelected: newNineSliceEmpty(),
		SelectedFocused: newNineSliceEmpty(), SelectingFocused: newNineSliceEmpty(),
	}
}

// isEntryImages checks that a list draws its entries with images, each state
// its own.
func isEntryImages(is *is.I, l *widget.List, images *widget.ListEntryImage) {
	is.Helper()
	unselected, selected := l.ComputedParams().EntryUnselectedColor(), l.ComputedParams().EntrySelectedColor()
	is.True(unselected.Idle == images.Unselected)
	is.True(unselected.Disabled == images.DisabledUnselected)
	is.True(unselected.Hover == images.Focused)
	is.True(unselected.Pressed == images.Selecting)
	is.True(selected.Idle == images.Selected)
	is.True(selected.Disabled == images.DisabledSelected)
	is.True(selected.Hover == images.SelectedFocused)
	is.True(selected.Pressed == images.SelectingFocused)
}

// Entry images draw the entries' backgrounds, rounded or bordered, in place
// of their colors, each state its own: the selected entry's button takes the
// selected ones. A state without an image keeps its color, and an
// unselected entry without one stays clear.
func TestList_EntryImages(t *testing.T) {
	is := is.New(t)

	images := newEntryImages()
	l := newList(t, widget.ListOpts.EntryImage(images), widget.ListOpts.Entries([]any{"a", "b"}),
		widget.ListOpts.EntryLabelFunc(label))
	isEntryImages(is, l, images)
	l.SetSelectedEntry("b")
	is.True(l.Rows().Background(1) == images.Selected)   // the selected entry
	is.True(l.Rows().Background(0) == images.Unselected) // the others

	focused := color.NRGBA{1, 2, 3, 255}
	partial := newList(t, widget.ListOpts.EntryImage(&widget.ListEntryImage{Selected: images.Selected}), widget.ListOpts.Entries([]any{"a"}),
		widget.ListOpts.EntryLabelFunc(label))
	colors := *partial.DefinedParams().EntryColor
	colors.SelectedFocusedBackground = focused
	partial.DefinedParams().EntryColor = &colors
	partial.Validate()
	is.True(partial.ComputedParams().EntrySelectedColor().Idle == images.Selected)
	is.Equal(partial.ComputedParams().EntrySelectedColor().Hover.FillColor(), color.Color(focused)) // its color
	is.Equal(partial.ComputedParams().EntryUnselectedColor().Idle.FillColor(), color.Transparent)
}

// A theme's entry images reach a list given neither colors nor images, and
// its combo button entry images such a list combo button's list. Images
// given show in their place, and so do colors given: not the theme's images
// over them.
func TestList_EntryImagesFromTheTheme(t *testing.T) {
	is := is.New(t)

	l := newList(t, widget.ListOpts.Entries([]any{"a"}), widget.ListOpts.EntryLabelFunc(label))
	c := newListComboButton(t, widget.ListComboButtonOpts.Entries([]any{"a"}), widget.ListComboButtonOpts.EntryLabelFunc(label, label))
	colors := *l.DefinedParams().EntryColor // the theme's, none given
	l.DefinedParams().EntryColor, c.DefinedParams().List.EntryColor = nil, nil

	themed, comboThemed := newEntryImages(), newEntryImages()
	theme := &widget.Theme{
		ListTheme:            &widget.ListParams{EntryColor: &colors, EntryImage: themed},
		ListComboButtonTheme: &widget.ListComboButtonParams{List: &widget.ListParams{EntryColor: &colors, EntryImage: comboThemed}},
	}
	l.GetWidget().SetTheme(theme)
	l.Validate()
	isEntryImages(is, l, themed)
	c.GetWidget().SetTheme(theme)
	c.Validate()
	isEntryImages(is, c.List(), comboThemed) // a combo's list takes the combo's

	given := newEntryImages()
	l.DefinedParams().EntryImage, c.DefinedParams().List.EntryImage = given, given
	l.Validate()
	c.Validate()
	isEntryImages(is, l, given)
	isEntryImages(is, c.List(), given)

	selected := color.NRGBA{1, 2, 3, 255}
	givenColors := colors
	givenColors.SelectedBackground = selected
	l.DefinedParams().EntryImage, l.DefinedParams().EntryColor = nil, &givenColors
	c.DefinedParams().List.EntryImage, c.DefinedParams().List.EntryColor = nil, &givenColors
	l.Validate()
	c.Validate()
	is.Equal(l.ComputedParams().EntrySelectedColor().Idle.FillColor(), color.Color(selected)) // the colors given
	is.Equal(c.List().ComputedParams().EntrySelectedColor().Idle.FillColor(), color.Color(selected))
}

// By default the vertical scrollbar shows only while the entries overflow
// the list, and keeps its room while hidden.
func TestList_ScrollbarWhileNeeded(t *testing.T) {
	is := is.New(t)

	l := newList(t, widget.ListOpts.HorizontalScrollbar(widget.ScrollbarNever),
		widget.ListOpts.Entries([]any{"first"}), widget.ListOpts.EntryLabelFunc(label))
	l.SetLocation(img.Rect(0, 0, 200, 120))
	l.RequestRelayout() // as a parent laying it out does
	screen := ebiten.NewImage(200, 120)
	l.Render(screen) // laid out
	l.Render(screen)
	l.Update(&widget.UpdateObject{})
	is.Equal(l.VSlider().GetWidget().GetVisibility(), widget.VisibilityHide) // one entry fits

	for i := range 20 {
		l.AddEntry("entry " + strconv.Itoa(i))
	}
	l.Render(screen)
	l.Update(&widget.UpdateObject{})
	is.Equal(l.VSlider().GetWidget().GetVisibility(), widget.VisibilityShow) // twenty-one do not
}

// Entries wider than the list: a move of the focus scrolls to the focused
// entry, showing its start, and stops once there, so the view settles
// instead of shaking sideways, and the wheel and the sliders scroll the
// list freely afterwards instead of being pulled back to the entry.
func TestList_WideEntriesScroll(t *testing.T) {
	is := is.New(t)

	entries := make([]any, 20)
	for i := range entries {
		entries[i] = "A very long entry, much wider than the list, number " + strconv.Itoa(i)
	}
	l := newList(t, widget.ListOpts.Entries(entries), widget.ListOpts.EntryLabelFunc(label))
	l.SetLocation(img.Rect(0, 0, 200, 100))
	l.RequestRelayout()
	screen := ebiten.NewImage(200, 100)
	frames := func(n int) {
		for range n {
			l.Update(&widget.UpdateObject{})
			l.Render(screen)
			l.GetWidget().Queue().Run()
		}
	}
	frames(3)
	sc := l.ScrollContainer()
	is.True(sc.ContentRect().Dx() > 2*sc.ViewRect().Dx()) // the entries are wider than the view

	l.Focus(true)
	for range 6 {
		l.Update(&widget.UpdateObject{Actions: given(widget.ActionDown)}) // to an entry below the view
	}
	frames(30)
	view, focused := sc.ViewRect(), l.Rows().RowRect(6)
	is.True(view.Max.Y-focused.Max.Y <= 1 && focused.Max.Y <= view.Max.Y) // as little as shows it: its end at the view's
	is.Equal(focused.Min.X, view.Min.X)                                   // its start
	top, left := sc.ScrollTop, sc.ScrollLeft
	frames(5)
	is.Equal([]float64{sc.ScrollTop, sc.ScrollLeft}, []float64{top, left}) // settled

	sc.GetWidget().ScrolledEvent.Fire(sc.GetWidget().Queue(), &widget.ScrolledEventArgs{Widget: sc.GetWidget(), Y: -3}) // the wheel, down
	l.HSlider().Current = l.HSlider().Max / 2                                                                           // the scrollbar, sideways
	l.GetWidget().Queue().Run()
	frames(5)
	is.True(sc.ScrollTop > top)                 // still down
	is.True(math.Abs(sc.ScrollLeft-0.5) < 0.01) // still sideways, halfway

	for range 6 {
		l.Update(&widget.UpdateObject{Actions: given(widget.ActionUp)}) // to the first entry, above the view
	}
	frames(30)
	view, first := sc.ViewRect(), l.Rows().RowRect(0)
	is.Equal([]int{first.Min.Y, first.Min.X}, []int{view.Min.Y, view.Min.X}) // its start, at the view's
}

// With SelectFocus, which selects the focused entry as the list updates,
// the wheel still scrolls the list away from that entry.
func TestList_SelectFocusLetsTheWheelScroll(t *testing.T) {
	is := is.New(t)

	l := newList(t, widget.ListOpts.Entries(numbers(20)), widget.ListOpts.EntryLabelFunc(label), widget.ListOpts.SelectFocus())
	l.SetLocation(img.Rect(0, 0, 200, 100))
	l.RequestRelayout()
	screen := ebiten.NewImage(200, 100)
	frames := func(n int) {
		for range n {
			l.Update(&widget.UpdateObject{})
			l.Render(screen)
			l.GetWidget().Queue().Run()
		}
	}
	frames(3)
	sc := l.ScrollContainer()
	sc.GetWidget().ScrolledEvent.Fire(sc.GetWidget().Queue(), &widget.ScrolledEventArgs{Widget: sc.GetWidget(), Y: -3}) // the wheel, down
	sc.GetWidget().Queue().Run()
	frames(5)
	is.True(sc.ScrollTop > 0)        // still down
	is.Equal(l.SelectedEntry(), "0") // the focused entry, selected
}

// The rows show what the entries are: duplicates are dropped, entries set
// anew show at once and grow the content, asking the UI to lay the
// window out again, and a scroll binds the rows
// coming into view to their entries.
func TestList_RowsFollowTheEntries(t *testing.T) {
	is := is.New(t)

	l := newList(t, widget.ListOpts.Entries([]any{"a", "b", "a"}), widget.ListOpts.EntryLabelFunc(label))
	is.Equal(l.Entries(), []any{"a", "b"})
	screen := ebiten.NewImage(200, 300)
	frames := func() {
		for range 2 {
			l.Render(screen)
		}
	}

	entries := make([]any, 60)
	for i := range entries {
		entries[i] = "entry " + strconv.Itoa(i)
	}
	h := l.ScrollContainer().ContentRect().Dy()
	relayout := relayoutAsked(l)
	for range 3 { // the first frames bind rows, and the rows grew wider: done
		relayout()
		frames()
	}
	is.True(!relayout()) // nothing changed
	l.SetEntries(entries)
	is.True(relayout()) // so a window sized by the list follows
	frames()
	is.Equal(shownLabel(l, 0), "entry 0")
	is.True(l.ScrollContainer().ContentRect().Dy() > h) // grown

	l.SetScrollTop(1)
	frames()
	is.Equal(shownLabel(l, 59), "entry 59")
}

// Enter and Space choose the focused entry, as a click on it would.
func TestList_EnterAndSpaceChooseTheFocusedEntry(t *testing.T) {
	for _, key := range []ebiten.Key{ebiten.KeyEnter, ebiten.KeySpace} {
		t.Run(key.String(), func(t *testing.T) {
			d := uitest.Use(t)
			var chosen []any
			l := newList(t, widget.ListOpts.Entries([]any{"a", "b", "c"}), widget.ListOpts.EntryLabelFunc(label),
				widget.ListOpts.EntrySelectedHandler(func(a *widget.ListEntrySelectedEventArgs) { chosen = append(chosen, a.Entry) }))
			l.Focus(true)
			l.Update(&widget.UpdateObject{Actions: given(widget.ActionDown)})
			d.Keys[key] = true
			updateOnce(l, &widget.UpdateObject{Actions: given()})
			if len(chosen) != 1 || chosen[0] != "b" {
				t.Errorf("%v on the focused entry b chose %v", key, chosen)
			}
		})
	}
}

// A game reads the entry the keys are on: none while the list hasn't the
// focus, nor once it has no entries.
func TestList_FocusedEntry(t *testing.T) {
	is := is.New(t)
	l := newList(t, widget.ListOpts.Entries([]any{"a", "b", "c"}), widget.ListOpts.EntryLabelFunc(label))
	is.Equal(l.FocusedEntry(), nil)
	l.Focus(true)
	is.Equal(l.FocusedEntry(), "a")
	l.FocusPrevious()
	is.Equal(l.FocusedEntry(), "c")
	l.Focus(false)
	is.Equal(l.FocusedEntry(), nil)

	l.Focus(true)
	l.SetEntries(nil)
	is.Equal(l.FocusedEntry(), nil)
}

// A press that moves off its entry before it lets go chooses nothing.
func TestList_APressMovedOffChoosesNothing(t *testing.T) {
	var chosen []any
	l := newList(t, widget.ListOpts.Entries([]any{"a", "b", "c"}), widget.ListOpts.EntryLabelFunc(label),
		widget.ListOpts.EntrySelectedHandler(func(a *widget.ListEntrySelectedEventArgs) { chosen = append(chosen, a.Entry) }))
	d := uitest.Use(t)
	pointAt(l, d, center(l.Rows().RowRect(0)), true)
	pointAt(l, d, center(l.Rows().RowRect(1)), false)
	if len(chosen) != 0 {
		t.Errorf("a press on a, let go on b, chose %v", chosen)
	}
}

// On a long list a wheel notch scrolls three rows, not a share of the
// whole list, and the vertical scrollbar counts the pixels.
func TestList_AWheelNotchScrollsThreeRows(t *testing.T) {
	l, screen := longList(t, 10_000)
	scrollList(l, uitest.Use(t), screen, -1, 0)
	sc := l.ScrollContainer()
	row, _ := l.Rows().RowSpan(1)
	if got := scrolled(sc); got != 3*row {
		t.Errorf("the view is %d pixels down, want three rows, %d", got, 3*row)
	}
	l.Update(&widget.UpdateObject{}) // the scrollbar follows
	if got := l.VSlider().Current; got != 3*row {
		t.Errorf("the scrollbar is %d pixels down, want three rows, %d", got, 3*row)
	}
}

// A list scrolled to an entry before its first frame shows it from the
// first frame.
func TestList_ScrollToIndexBeforeItIsLaidOut(t *testing.T) {
	is := is.New(t)
	l := widget.NewList(widget.ListOpts.Entries(numbers(40)), widget.ListOpts.EntryLabelFunc(label),
		widget.ListOpts.ContainerOpts(widget.ContainerOpts.WidgetOpts(widget.Opts.MinSize(150, 100),
			widget.Opts.LayoutData(widget.RowLayoutData{MaxHeight: 100}))))
	l.ScrollToIndex(30)
	column(t, l)
	is.True(l.ScrollContainer().ScrollTop > 0)
	is.True(l.Rows().RowRect(30).In(l.ScrollContainer().ViewRect())) // in view
}

// A list's selection follows its entries: removing an entry or setting new
// ones leaves it as it was, nothing selected included, while its entry
// stays; its entry gone, it clears, told once.
func TestList_SelectionFollowsTheEntries(t *testing.T) {
	is := is.New(t)
	var told []any
	l := newList(t, widget.ListOpts.Entries([]any{"a", "b", "c"}), widget.ListOpts.EntryLabelFunc(label),
		widget.ListOpts.EntrySelectedHandler(func(a *widget.ListEntrySelectedEventArgs) { told = append(told, a.Entry) }))
	step := func(f func()) {
		told = nil
		f()
		l.GetWidget().Queue().Run()
	}
	step(func() { l.RemoveEntry("b") })
	is.Equal([]any{l.SelectedEntry(), len(told)}, []any{nil, 0}) // nothing selected stays so
	step(func() { l.SetSelectedEntry("c") })
	step(func() { l.RemoveEntry("a"); l.RemoveEntry("z") })
	is.Equal([]any{l.SelectedEntry(), len(told)}, []any{"c", 0})
	step(func() { l.SetEntries([]any{"c", "d"}) })
	is.Equal([]any{l.SelectedEntry(), len(told)}, []any{"c", 0})
	step(func() { l.RemoveEntry("c") })
	is.Equal([]any{l.SelectedEntry(), told}, []any{nil, []any{nil}})
	step(func() { l.SetSelectedEntry("d") })
	step(func() { l.SetEntries([]any{"e"}) })
	is.Equal([]any{l.SelectedEntry(), told}, []any{nil, []any{nil}})
}

// A list or a list combo button given an entry it doesn't hold to select
// keeps its selection, telling nothing; given nil, it clears it.
func TestList_SelectsOnlyItsEntries(t *testing.T) {
	is := is.New(t)
	told := 0
	l := newList(t, widget.ListOpts.Entries([]any{"a", "b"}), widget.ListOpts.EntryLabelFunc(label),
		widget.ListOpts.EntrySelectedHandler(func(*widget.ListEntrySelectedEventArgs) { told++ }))
	l.SetSelectedEntry("a")
	l.SetSelectedEntry("z")
	l.GetWidget().Queue().Run()
	is.Equal([]any{l.SelectedEntry(), told}, []any{"a", 1})

	name := func(e any) string { s, _ := e.(string); return s } // "" for none
	combo := newListComboButton(t, widget.ListComboButtonOpts.Entries([]any{"a", "b"}), widget.ListComboButtonOpts.EntryLabelFunc(name, name),
		widget.ListComboButtonOpts.EntrySelectedHandler(func(*widget.ListComboButtonEntrySelectedEventArgs) { told++ }))
	combo.SetSelectedEntry("z")
	combo.GetWidget().Queue().Run()
	is.Equal([]any{combo.SelectedEntry(), combo.List().SelectedEntry(), told}, []any{"a", "a", 1})
	combo.SetSelectedEntry(nil)
	combo.GetWidget().Queue().Run()
	is.Equal([]any{combo.SelectedEntry(), combo.List().SelectedEntry(), told}, []any{nil, nil, 2})
}

// A list's scrollbars, given no slider params of the list's own nor in its
// theme's lists, take the theme's slider look.
func TestList_ScrollbarsInTheThemesSliderLook(t *testing.T) {
	is := is.New(t)
	theme := themes.GetBasicDarkTheme()
	theme.ListTheme.Slider = nil
	l := widget.NewList(widget.ListOpts.Entries([]any{"a"}), widget.ListOpts.EntryLabelFunc(label))
	root := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout()))
	root.AddChild(l)
	ui := &ebitenui.UI{Container: root, PrimaryTheme: theme}
	uitest.New(t, 640, 480, ui.Update, ui.Draw).Frames(1)
	is.True(l.VSlider().ComputedParams().HandleImage.Idle == theme.SliderTheme.HandleImage.Idle)
}
