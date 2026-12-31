package widget_test

import (
	img "image"
	"image/color"
	"testing"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/themes"
	"github.com/ebitenui/ebitenui/uitest"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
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

// setter takes f, a setter of a T, as a setterCase's setter of any value.
func setter[T any](f func(T)) func(any) {
	return func(v any) { f(entryOf[T](v)) }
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
		w.GetWidget().FocusEvent.AddHandler(func(*widget.FocusEventArgs) { *n++ })
		return w, setter(w.Focus), true, false, n
	}}
}

// setterCases are the widgets with a setter and an event telling of it.
func setterCases() []setterCase {
	return []setterCase{
		{"Button.SetState", func() (widget.PreferredSizeLocateableWidget, func(any), any, any, *int) {
			n := new(int)
			b := widget.NewButton(widget.ButtonOpts.ToggleMode(),
				widget.ButtonOpts.StateChangedHandler(func(*widget.ButtonChangedEventArgs) { *n++ }))
			return b, setter(b.SetState), widget.Checked, widget.Unchecked, n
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
			return c, setter(c.SetState), widget.Checked, widget.Unchecked, n
		}},
		{"Checklist.SetState", func() (widget.PreferredSizeLocateableWidget, func(any), any, any, *int) {
			n := new(int)
			c := widget.NewChecklist(widget.ChecklistOpts.Items(widget.ChecklistItem{Label: "x"}),
				widget.ChecklistOpts.ItemChangedHandler(func(*widget.ChecklistItemChangedEventArgs) { *n++ }))
			return c, setter(func(s widget.ChecklistState) { c.SetState(0, s) }), widget.ChecklistDone, widget.ChecklistFailed, n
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
			return box, setter(r.SetActive), two, one, n
		}},
		{"TabBook.SetTab", func() (widget.PreferredSizeLocateableWidget, func(any), any, any, *int) {
			n := new(int)
			one, two, three := widget.NewTabBookTab(widget.TabBookTabOpts.Label("1")),
				widget.NewTabBookTab(widget.TabBookTabOpts.Label("2")), widget.NewTabBookTab(widget.TabBookTabOpts.Label("3"))
			tb := widget.NewTabBook(widget.TabBookOpts.Tabs(one, two, three),
				widget.TabBookOpts.TabSelectedHandler(func(*widget.TabBookTabSelectedEventArgs) { *n++ }))
			return tb, setter(tb.SetTab), two, three, n
		}},
		{"TextInput.SetText", func() (widget.PreferredSizeLocateableWidget, func(any), any, any, *int) {
			n := new(int)
			in := widget.NewTextInput(widget.TextInputOpts.ChangedHandler(func(*widget.TextInputChangedEventArgs) { *n++ }))
			return in, setter(in.SetText), "a", "b", n
		}},
		{"Slider.Current", func() (widget.PreferredSizeLocateableWidget, func(any), any, any, *int) {
			n := new(int)
			s := widget.NewSlider(widget.SliderOpts.MinMax(0, 10),
				widget.SliderOpts.ChangedHandler(func(*widget.SliderChangedEventArgs) { *n++ }))
			return s, setter(func(v int) { s.Current = v }), 3, 7, n
		}},
		{"Carousel.SetPage", func() (widget.PreferredSizeLocateableWidget, func(any), any, any, *int) {
			n := new(int)
			c := widget.NewCarousel(widget.CarouselOpts.Pages(widget.NewContainer(), widget.NewContainer(), widget.NewContainer()),
				widget.CarouselOpts.PageChangedHandler(func(*widget.CarouselPageChangedEventArgs) { *n++ }))
			return c, setter(c.SetPage), 1, 2, n
		}},
		{"ColorPicker.SetColor", func() (widget.PreferredSizeLocateableWidget, func(any), any, any, *int) {
			n := new(int)
			p := widget.NewColorPicker(widget.ColorPickerOpts.ChangedHandler(func(*widget.ColorPickerChangedEventArgs) { *n++ }))
			return p, setter(p.SetColor), color.NRGBA{200, 0, 0, 255}, color.NRGBA{0, 0, 200, 255}, n
		}},
		{"SearchBar.SetQuery", func() (widget.PreferredSizeLocateableWidget, func(any), any, any, *int) {
			n := new(int)
			s := widget.NewSearchBar(widget.SearchBarOpts.ChangedHandler(func(*widget.SearchBarChangedEventArgs) { *n++ }))
			return s, setter(s.SetQuery), "a", "b", n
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

// A setter changing a widget's size after the UI's update, as a handler
// or the game's own update calls it, has the widget laid out for its new
// size as that frame draws: the label of a button, a combo button, a
// select combo button, a label and a text, as bytes too; a text's face and
// padding; a prompt's text and the key it shows; a checklist's title, an
// item added to it and an item's detail; a button's graphic for one of
// another size; a widget's own theme, and a container's, which reaches what
// it holds.
func TestSetters_SizeLaidOutInItsFrame(t *testing.T) {
	type built = func() (widget.PreferredSizeLocateableWidget, func())
	large := text.Face(uitest.Face(40))
	largeText := *themes.GetBasicDarkTheme() // the dark theme, its texts in a larger face
	params := *largeText.TextTheme
	params.Face = &large
	largeText.TextTheme = &params
	for _, c := range []struct {
		name string
		make built
	}{
		{"a button's text", func() (widget.PreferredSizeLocateableWidget, func()) {
			b := widget.NewButton(widget.ButtonOpts.TextLabel("Go"))
			return b, func() { b.SetText("Go much further than before") }
		}},
		{"a combo button's label", func() (widget.PreferredSizeLocateableWidget, func()) {
			b := widget.NewComboButton(widget.ComboButtonOpts.ButtonOpts(widget.ButtonOpts.TextLabel("Filters")),
				widget.ComboButtonOpts.Content(widget.NewContainer()))
			return b, func() { b.SetLabel("Filters for the bodies shown") }
		}},
		{"a select combo button's label", func() (widget.PreferredSizeLocateableWidget, func()) {
			b := widget.NewSelectComboButton(widget.SelectComboButtonOpts.EntryLabelFunc(label),
				widget.SelectComboButtonOpts.ComboButtonOpts(widget.ComboButtonOpts.ButtonOpts(widget.ButtonOpts.TextLabel("Pick")),
					widget.ComboButtonOpts.Content(widget.NewContainer())))
			return b, func() { b.SetLabel("Pick one of the bodies shown") }
		}},
		{"a label's", func() (widget.PreferredSizeLocateableWidget, func()) {
			l := widget.NewLabel(widget.LabelOpts.LabelText("short"))
			return l, func() { l.SetLabel("a label far longer than it was") }
		}},
		{"a text's", func() (widget.PreferredSizeLocateableWidget, func()) {
			txt := widget.NewText(widget.TextOpts.TextLabel("short"))
			return txt, func() { txt.SetLabel("a label far longer than it was") }
		}},
		{"a text's, as bytes", func() (widget.PreferredSizeLocateableWidget, func()) {
			txt := widget.NewText(widget.TextOpts.TextLabel("a label far longer than it will be"))
			return txt, func() { txt.SetLabelBytes([]byte("short again")) }
		}},
		{"a text's face", func() (widget.PreferredSizeLocateableWidget, func()) {
			txt := widget.NewText(widget.TextOpts.TextLabel("short"))
			return txt, func() { txt.SetFace(&large) }
		}},
		{"a text's padding", func() (widget.PreferredSizeLocateableWidget, func()) {
			txt := widget.NewText(widget.TextOpts.TextLabel("short"))
			return txt, func() { txt.SetPadding(&widget.Insets{Left: 30, Right: 30, Top: 20, Bottom: 20}) }
		}},
		{"a prompt's text", func() (widget.PreferredSizeLocateableWidget, func()) {
			p := widget.NewPrompt(widget.PromptOpts.Text("Go"), widget.PromptOpts.Key(ebiten.KeyF, ""))
			return p, func() { p.SetText("Pay respects to the fallen") }
		}},
		{"a prompt's key", func() (widget.PreferredSizeLocateableWidget, func()) {
			p := widget.NewPrompt(widget.PromptOpts.Text("Go"), widget.PromptOpts.Key(ebiten.KeyF, ""))
			return p, func() { p.SetKey(ebiten.KeySpace, "") } // a wider cap
		}},
		{"a checklist's title", func() (widget.PreferredSizeLocateableWidget, func()) {
			c := widget.NewChecklist(widget.ChecklistOpts.Items(widget.ChecklistItem{Label: "Dock"}), widget.ChecklistOpts.Title("Log"))
			return c, func() { c.SetTitle("The log of the voyage so far") }
		}},
		{"a checklist's item added", func() (widget.PreferredSizeLocateableWidget, func()) {
			c := widget.NewChecklist(widget.ChecklistOpts.Items(widget.ChecklistItem{Label: "Dock"}))
			return c, func() { c.AddItem(widget.ChecklistItem{Label: "Refuel"}) } // a row taller
		}},
		{"a checklist item's detail", func() (widget.PreferredSizeLocateableWidget, func()) {
			c := widget.NewChecklist(widget.ChecklistOpts.Items(widget.ChecklistItem{Label: "Ore", Detail: "1/9"}))
			return c, func() { c.SetDetail(0, "1 of 9 tonnes delivered") }
		}},
		{"a button's graphic, for one of another size", func() (widget.PreferredSizeLocateableWidget, func()) {
			b := widget.NewButton(widget.ButtonOpts.TextLabel("Go"), widget.ButtonOpts.Graphic(&widget.GraphicImage{Idle: ebiten.NewImage(10, 10)}))
			return b, func() { b.SetGraphicImage(&widget.GraphicImage{Idle: ebiten.NewImage(60, 60)}) }
		}},
		{"a widget's theme", func() (widget.PreferredSizeLocateableWidget, func()) {
			txt := widget.NewText(widget.TextOpts.TextLabel("short"))
			return txt, func() { txt.GetWidget().SetTheme(&largeText) }
		}},
		{"a container's theme, to what it holds", func() (widget.PreferredSizeLocateableWidget, func()) {
			c := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout()))
			c.AddChild(widget.NewText(widget.TextOpts.TextLabel("short")))
			return c, func() { c.GetWidget().SetTheme(&largeText) }
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			is := is.New(t)
			w, set := c.make()
			ui, _ := column(t, w)
			_, change := changer(t, ui)
			was := w.GetWidget().Rect.Size()
			change(set)
			pw, ph := w.PreferredSize()
			is.True(img.Pt(pw, ph) != was) // the set takes another size
			is.Equal(w.GetWidget().Rect.Size(), img.Pt(pw, ph))
		})
	}
}

// A widget takes a theme at once under a game's own container at the top of
// its UI, one another container held before too.
func TestSetters_ThemeUnderAGamesContainer(t *testing.T) {
	is := is.New(t)
	txt := widget.NewText(widget.TextOpts.TextLabel("short"))
	top := &countedValidations{Container: widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout()))}
	top.AddChild(txt)
	widget.NewContainer().AddChild(top)() // held, then taken out
	ui := &ebitenui.UI{Container: top, PrimaryTheme: themes.GetBasicDarkTheme()}
	uitest.New(t, 640, 480, ui.Update, ui.Draw).Frames(1)
	light := themes.GetBasicLightTheme()
	txt.GetWidget().SetTheme(light)
	is.Equal(txt.ComputedParams().Color, light.TextTheme.Color)
}

// A widget given again the theme it has asks for no layout: its look is
// as it was.
func TestSetters_SameThemeLaysNothingOut(t *testing.T) {
	is := is.New(t)
	txt := widget.NewText(widget.TextOpts.TextLabel("short"))
	_, drv := column(t, txt)
	theme := themes.GetBasicLightTheme()
	txt.GetWidget().SetTheme(theme)
	drv.Frames(1) // laid out in it
	txt.GetWidget().SetTheme(theme)
	is.Equal(len(stateOf(txt).Relayouts()), 0)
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
			is.Equal(got, []widget.Focuser{b, as[widget.Focuser](t, later), b})
		})
	}
}
