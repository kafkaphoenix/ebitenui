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

// setterCase is a widget, a setter of its value telling of a change, and
// two values for it, each other than the widget's at first.
type setterCase struct {
	name string
	// build returns the widget, the setter, the two values and the count
	// of changes told so far.
	build func() (w widget.PreferredSizeLocateableWidget, set func(any), a, b any, told *int)
}

// focusable is a widget that takes the focus.
type focusable interface {
	widget.PreferredSizeLocateableWidget
	widget.Focuser
}

// focusCase is the focus of the widget build returns, as a setter: its
// FocusEvent tells of a change.
func focusCase(name string, build func() focusable) setterCase {
	return setterCase{name, func() (widget.PreferredSizeLocateableWidget, func(any), any, any, *int) {
		n := new(int)
		w := build()
		w.GetWidget().FocusEvent.AddHandler(func(any) { *n++ })
		return w, func(v any) { w.Focus(v.(bool)) }, true, false, n
	}}
}

// setterCases are the widgets with a setter and an event telling of it.
func setterCases() []setterCase {
	return []setterCase{
		{"Button.SetState", func() (widget.PreferredSizeLocateableWidget, func(any), any, any, *int) {
			n := new(int)
			b := widget.NewButton(widget.ButtonOpts.ToggleMode(),
				widget.ButtonOpts.StateChangedHandler(func(*widget.ButtonChangedEventArgs) { *n++ }))
			return b, func(v any) { b.SetState(v.(widget.CheckState)) }, widget.Checked, widget.Unchecked, n
		}},
		focusCase("Button.Focus", func() focusable { return widget.NewButton() }),
		focusCase("Checkbox.Focus", func() focusable { return widget.NewCheckbox(widget.CheckboxOpts.Text("c", nil, nil)) }),
		focusCase("Checklist.Focus", func() focusable {
			return widget.NewChecklist(widget.ChecklistOpts.Items(widget.ChecklistItem{Label: "x", Tickable: true}))
		}),
		focusCase("List.Focus", func() focusable {
			return widget.NewList(widget.ListOpts.Entries([]any{"a"}), widget.ListOpts.EntryLabelFunc(label))
		}),
		focusCase("ListComboButton.Focus", func() focusable {
			return widget.NewListComboButton(widget.ListComboButtonOpts.Entries([]any{"a"}), widget.ListComboButtonOpts.EntryLabelFunc(label, label))
		}),
		focusCase("Slider.Focus", func() focusable { return widget.NewSlider() }),
		focusCase("TextInput.Focus", func() focusable { return widget.NewTextInput() }),
		{"Checkbox.SetState", func() (widget.PreferredSizeLocateableWidget, func(any), any, any, *int) {
			n := new(int)
			c := widget.NewCheckbox(widget.CheckboxOpts.Text("c", nil, nil),
				widget.CheckboxOpts.StateChangedHandler(func(*widget.CheckboxChangedEventArgs) { *n++ }))
			return c, func(v any) { c.SetState(v.(widget.CheckState)) }, widget.Checked, widget.Unchecked, n
		}},
		{"Checklist.SetState", func() (widget.PreferredSizeLocateableWidget, func(any), any, any, *int) {
			n := new(int)
			c := widget.NewChecklist(widget.ChecklistOpts.Items(widget.ChecklistItem{Label: "x"}),
				widget.ChecklistOpts.ItemChangedHandler(func(*widget.ChecklistItemChangedEventArgs) { *n++ }))
			return c, func(v any) { c.SetState(0, v.(widget.ChecklistState)) }, widget.ChecklistDone, widget.ChecklistFailed, n
		}},
		{"List.SetSelectedEntry", func() (widget.PreferredSizeLocateableWidget, func(any), any, any, *int) {
			n := new(int)
			l := widget.NewList(widget.ListOpts.Entries([]any{"a", "b", "c"}), widget.ListOpts.EntryLabelFunc(label),
				widget.ListOpts.EntrySelectedHandler(func(*widget.ListEntrySelectedEventArgs) { *n++ }))
			return l, l.SetSelectedEntry, "b", "c", n
		}},
		{"ListComboButton.SetSelectedEntry", func() (widget.PreferredSizeLocateableWidget, func(any), any, any, *int) {
			n := new(int)
			l := widget.NewListComboButton(widget.ListComboButtonOpts.Entries([]any{"a", "b", "c"}),
				widget.ListComboButtonOpts.EntryLabelFunc(label, label),
				widget.ListComboButtonOpts.EntrySelectedHandler(func(*widget.ListComboButtonEntrySelectedEventArgs) { *n++ }))
			return l, l.SetSelectedEntry, "b", "c", n
		}},
		{"RadioGroup.SetActive", func() (widget.PreferredSizeLocateableWidget, func(any), any, any, *int) {
			n := new(int)
			one, two := widget.NewCheckbox(widget.CheckboxOpts.Text("1", nil, nil)), widget.NewCheckbox(widget.CheckboxOpts.Text("2", nil, nil))
			r := widget.NewRadioGroup(widget.RadioGroupOpts.Elements(one, two),
				widget.RadioGroupOpts.ChangedHandler(func(*widget.RadioGroupChangedEventArgs) { *n++ }))
			box := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout()))
			box.AddChild(one, two)
			return box, func(v any) { r.SetActive(v.(*widget.Checkbox)) }, two, one, n
		}},
		{"TabBook.SetTab", func() (widget.PreferredSizeLocateableWidget, func(any), any, any, *int) {
			n := new(int)
			one, two, three := widget.NewTabBookTab(widget.TabBookTabOpts.Label("1")),
				widget.NewTabBookTab(widget.TabBookTabOpts.Label("2")), widget.NewTabBookTab(widget.TabBookTabOpts.Label("3"))
			tb := widget.NewTabBook(widget.TabBookOpts.Tabs(one, two, three),
				widget.TabBookOpts.TabSelectedHandler(func(*widget.TabBookTabSelectedEventArgs) { *n++ }))
			return tb, func(v any) { tb.SetTab(v.(*widget.TabBookTab)) }, two, three, n
		}},
		{"TextInput.SetText", func() (widget.PreferredSizeLocateableWidget, func(any), any, any, *int) {
			n := new(int)
			in := widget.NewTextInput(widget.TextInputOpts.ChangedHandler(func(*widget.TextInputChangedEventArgs) { *n++ }))
			return in, func(v any) { in.SetText(v.(string)) }, "a", "b", n
		}},
		{"Slider.Current", func() (widget.PreferredSizeLocateableWidget, func(any), any, any, *int) {
			n := new(int)
			s := widget.NewSlider(widget.SliderOpts.MinMax(0, 10),
				widget.SliderOpts.ChangedHandler(func(*widget.SliderChangedEventArgs) { *n++ }))
			return s, func(v any) { s.Current = v.(int) }, 3, 7, n
		}},
		{"Carousel.SetPage", func() (widget.PreferredSizeLocateableWidget, func(any), any, any, *int) {
			n := new(int)
			c := widget.NewCarousel(widget.CarouselOpts.Pages(widget.NewContainer(), widget.NewContainer(), widget.NewContainer()),
				widget.CarouselOpts.PageChangedHandler(func(*widget.CarouselPageChangedEventArgs) { *n++ }))
			return c, func(v any) { c.SetPage(v.(int)) }, 1, 2, n
		}},
		{"ColorPicker.SetColor", func() (widget.PreferredSizeLocateableWidget, func(any), any, any, *int) {
			n := new(int)
			p := widget.NewColorPicker(widget.ColorPickerOpts.ChangedHandler(func(*widget.ColorPickerChangedEventArgs) { *n++ }))
			return p, func(v any) { p.SetColor(v.(color.NRGBA)) }, color.NRGBA{200, 0, 0, 255}, color.NRGBA{0, 0, 200, 255}, n
		}},
		{"SearchBar.SetQuery", func() (widget.PreferredSizeLocateableWidget, func(any), any, any, *int) {
			n := new(int)
			s := widget.NewSearchBar(widget.SearchBarOpts.ChangedHandler(func(*widget.SearchBarChangedEventArgs) { *n++ }))
			return s, func(v any) { s.SetQuery(v.(string)) }, "a", "b", n
		}},
	}
}

// A setter tells of a change once, whether the game or the player makes
// it, and of nothing when the value stays as it was: laid out, or its
// theme changed, the widget tells nothing; set to a new value, its event
// fires once; set to that value again, it doesn't; set to another, once
// more.
func TestSetters_TellOnlyOfAChange(t *testing.T) {
	for _, c := range setterCases() {
		t.Run(c.name, func(t *testing.T) {
			is := is.New(t)
			w, set, a, b, told := c.build()
			ui, drv := inTheme(t, w)
			is.Equal(*told, 0) // laid out: nothing to tell
			ui.PrimaryTheme = themes.GetBasicLightTheme()
			drv.Frames(2)
			is.Equal(*told, 0) // a theme change: nothing either
			set(a)
			drv.Frames(1)
			is.Equal(*told, 1) // changed
			set(a)
			drv.Frames(1)
			is.Equal(*told, 1) // the same: nothing
			set(b)
			drv.Frames(1)
			is.Equal(*told, 2) // changed again
		})
	}
}

// inTheme puts w in the dark theme's UI on a 640 by 480 screen, drawn
// twice.
func inTheme(t *testing.T, w widget.PreferredSizeLocateableWidget) (*ebitenui.UI, *uitest.Driver) {
	t.Helper()
	root := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout()))
	root.AddChild(w)
	ui := &ebitenui.UI{Container: root, PrimaryTheme: themes.GetBasicDarkTheme()}
	drv := uitest.New(t, 640, 480, ui.Update, ui.Draw)
	drv.Frames(2)
	return ui, drv
}

// A widget the game focuses itself takes the focus from the one the UI
// had: one widget is focused at a time.
func TestFocus_OneAtATime(t *testing.T) {
	is := is.New(t)
	a, b := widget.NewButton(), widget.NewButton()
	box := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout()))
	box.AddChild(a, b)
	ui, drv := inTheme(t, box)
	ui.SetFocusedWidget(a)
	drv.Frames(1)
	b.Focus(true)
	drv.Frames(1)
	is.True(!a.IsFocused())
	is.True(ui.GetFocusedWidget() == b)
}

// A widget's TabOrder places it in the tab order, wherever it is laid
// out, and below 0 takes it out: Tab goes to the one ordered first, then
// the next, and never to one out of the order.
func TestFocus_TabOrderOfEachWidget(t *testing.T) {
	for name, ordered := range map[string]func(order int) widget.PreferredSizeLocateableWidget{
		"checkbox": func(o int) widget.PreferredSizeLocateableWidget {
			return widget.NewCheckbox(widget.CheckboxOpts.TabOrder(o))
		},
		"knob": func(o int) widget.PreferredSizeLocateableWidget { return widget.NewKnob(widget.KnobOpts.TabOrder(o)) },
		"slider": func(o int) widget.PreferredSizeLocateableWidget {
			return widget.NewSlider(widget.SliderOpts.TabOrder(o))
		},
		"text input": func(o int) widget.PreferredSizeLocateableWidget {
			return widget.NewTextInput(widget.TextInputOpts.TabOrder(o))
		},
		"list": func(o int) widget.PreferredSizeLocateableWidget {
			return widget.NewList(widget.ListOpts.Entries([]any{"a"}), widget.ListOpts.EntryLabelFunc(label), widget.ListOpts.TabOrder(o))
		},
		"list combo": func(o int) widget.PreferredSizeLocateableWidget {
			return widget.NewListComboButton(widget.ListComboButtonOpts.Entries([]any{"a"}),
				widget.ListComboButtonOpts.EntryLabelFunc(label, label), widget.ListComboButtonOpts.TabOrder(o))
		},
	} {
		t.Run(name, func(t *testing.T) {
			is := is.New(t)
			later, out := ordered(1), ordered(-1)
			b := widget.NewButton(widget.ButtonOpts.TextLabel("b"))
			ui, drv := column(t, later, out, b)
			got := make([]widget.Focuser, 0, 3)
			for range 3 {
				drv.Key(ebiten.KeyTab)
				got = append(got, ui.GetFocusedWidget())
			}
			is.Equal(got, []widget.Focuser{b, later.(widget.Focuser), b})
		})
	}
}
