package widget_test

import (
	img "image"
	"image/color"
	"reflect"
	"testing"

	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
)

// Each look option is the widget's look, over its theme's: validated in
// the dark theme, the widget's merged look has the option's value where
// the option puts it.
func TestOptions_SetTheLook(t *testing.T) {
	face := loadFont(t)
	red := color.NRGBA{255, 0, 0, 255}
	ns := newNineSliceEmpty(t)
	pad := &widget.Insets{Left: 7, Top: 3}
	mark := ebiten.NewImage(3, 3)
	page := func() widget.PreferredSizeLocateableWidget { return widget.NewText(widget.TextOpts.TextLabel("p")) }
	type row struct {
		name string
		w    widget.PreferredSizeLocateableWidget
		got  func() any
		want any
	}
	var rows []row
	add := func(name string, w widget.PreferredSizeLocateableWidget, got func() any, want any) {
		rows = append(rows, row{name, w, got, want})
	}

	carousel := func(o widget.CarouselOpt) *widget.Carousel {
		return widget.NewCarousel(widget.CarouselOpts.Pages(page()), o)
	}
	c1 := carousel(widget.CarouselOpts.ArrowColor(red))
	add("carousel arrow color", c1, func() any { return c1.ComputedParams().ArrowColor }, color.Color(red))
	c2 := carousel(widget.CarouselOpts.ArrowSize(30, 40))
	add("carousel arrow size", c2, func() any { return *c2.ComputedParams().ArrowSize }, img.Pt(30, 40))
	c3 := carousel(widget.CarouselOpts.DotColor(red))
	add("carousel dot color", c3, func() any { return c3.ComputedParams().DotColor }, color.Color(red))
	c4 := carousel(widget.CarouselOpts.DotDoneColor(red))
	add("carousel done dot color", c4, func() any { return c4.ComputedParams().DotDoneColor }, color.Color(red))
	c5 := carousel(widget.CarouselOpts.DotSize(10, 3))
	add("carousel dot size", c5, func() any { return [2]int{*c5.ComputedParams().DotSize, *c5.ComputedParams().DotSpacing} }, [2]int{10, 3})

	b1 := widget.NewCheckbox(widget.CheckboxOpts.TextFace(face), widget.CheckboxOpts.TextLabel("c")) // in any order
	add("checkbox text face", b1, func() any { return b1.ComputedParams().Label.Face }, face)
	b2 := widget.NewCheckbox(widget.CheckboxOpts.TextColor(&widget.LabelColor{Idle: red}), widget.CheckboxOpts.TextLabel("c"))
	add("checkbox text color", b2, func() any { return b2.ComputedParams().Label.Color.Idle }, color.Color(red))

	checklist := func(o widget.ChecklistOpt) *widget.Checklist { return widget.NewChecklist(o) }
	k1 := checklist(widget.ChecklistOpts.TitleFace(face))
	add("checklist title face", k1, func() any { return k1.ComputedParams().TitleFace }, face)
	k2 := checklist(widget.ChecklistOpts.CurrentImage(ns))
	add("checklist current image", k2, func() any { return k2.ComputedParams().CurrentImage }, ns)
	k3 := checklist(widget.ChecklistOpts.Padding(pad))
	add("checklist padding", k3, func() any { return k3.ComputedParams().Padding }, pad)
	k4 := checklist(widget.ChecklistOpts.RowPadding(pad))
	add("checklist row padding", k4, func() any { return k4.ComputedParams().RowPadding }, pad)
	k5 := checklist(widget.ChecklistOpts.Spacing(9))
	add("checklist spacing", k5, func() any { return *k5.ComputedParams().Spacing }, 9)

	l1 := widget.NewLabel(widget.LabelOpts.LabelText("l"), widget.LabelOpts.LabelFace(face))
	add("label face", l1, func() any { return l1.ComputedParams().Face }, face)
	l2 := widget.NewLabel(widget.LabelOpts.LabelText("l"), widget.LabelOpts.LabelColor(&widget.LabelColor{Idle: red}))
	add("label color", l2, func() any { return l2.ComputedParams().Color.Idle }, color.Color(red))
	l3 := widget.NewLabel(widget.LabelOpts.LabelText("l"), widget.LabelOpts.LabelPadding(pad))
	add("label padding", l3, func() any { return l3.ComputedParams().Padding }, pad)

	list := func(o widget.ListOpt) *widget.List {
		return widget.NewList(widget.ListOpts.Entries([]any{"a"}), widget.ListOpts.EntryLabelFunc(label), o)
	}
	i1 := list(widget.ListOpts.ScrollContainerPadding(pad))
	add("list view padding", i1, func() any { return i1.ComputedParams().ScrollContainerPadding }, pad)
	i2 := list(widget.ListOpts.ControlWidgetSpacing(9))
	add("list control spacing", i2, func() any { return *i2.ComputedParams().ControlWidgetSpacing }, 9)
	i3 := list(widget.ListOpts.EntryTextPosition(widget.TextPositionEnd, widget.TextPositionStart))
	add("list entry text position", i3, func() any {
		p := i3.ComputedParams()
		return [2]widget.TextPosition{*p.EntryTextHorizontalPosition, *p.EntryTextVerticalPosition}
	}, [2]widget.TextPosition{widget.TextPositionEnd, widget.TextPositionStart})
	i4 := list(widget.ListOpts.SliderParams(&widget.SliderParams{FixedHandleSize: new(12), TrackPadding: pad}))
	add("list scrollbar handle size and track padding", i4, func() any {
		p := i4.VSlider().ComputedParams()
		return []any{*p.FixedHandleSize, p.TrackPadding}
	}, []any{12, pad})
	i5 := list(widget.ListOpts.ArrowColor(red))
	add("list arrow color", i5, func() any { return i5.ComputedParams().ArrowColor }, color.Color(red))
	i6 := list(widget.ListOpts.ArrowHeight(26))
	add("list arrow height", i6, func() any { return *i6.ComputedParams().ArrowHeight }, 26)
	i7 := list(widget.ListOpts.ArrowImage(&widget.ButtonImage{Idle: ns}))
	add("list arrow image", i7, func() any { return i7.ComputedParams().ArrowImage.Idle }, ns)

	combo := func(o widget.ListComboButtonOpt) *widget.ListComboButton {
		return widget.NewListComboButton(widget.ListComboButtonOpts.Entries([]any{"a"}),
			widget.ListComboButtonOpts.EntryLabelFunc(label, label), o)
	}
	icon := &widget.GraphicImage{Idle: mark}
	m1 := combo(widget.ListComboButtonOpts.Text(face, icon, &widget.ButtonTextColor{Idle: red}))
	add("list combo text", m1, func() any {
		b := m1.ComputedParams().Button
		return []any{b.TextFace, b.GraphicImage.Idle, b.TextColor.Idle}
	}, []any{face, mark, color.Color(red)})
	m2 := combo(widget.ListComboButtonOpts.MaxContentHeight(90))
	add("list combo max height", m2, func() any { return *m2.ComputedParams().MaxContentHeight }, 90)

	loading := func(o widget.LoadingOpt) *widget.Loading { return widget.NewLoading(o) }
	g1 := loading(widget.LoadingOpts.TrackImage(ns))
	add("loading track", g1, func() any { return g1.ComputedParams().TrackImage }, ns)
	g2 := loading(widget.LoadingOpts.FillImage(ns))
	add("loading fill", g2, func() any { return g2.ComputedParams().FillImage }, ns)
	g3 := loading(widget.LoadingOpts.Color(red))
	add("loading color", g3, func() any { return g3.ComputedParams().Color }, color.Color(red))
	g4 := loading(widget.LoadingOpts.TipColor(red))
	add("loading tip color", g4, func() any { return g4.ComputedParams().TipColor }, color.Color(red))

	bar := func(o widget.ProgressBarOpt) *widget.ProgressBar {
		return widget.NewProgressBar(widget.ProgressBarOpts.Values(0, 10, 5), o)
	}
	p1 := bar(widget.ProgressBarOpts.FillImage(&widget.ProgressBarImage{Idle: ns}))
	add("progress bar fill", p1, func() any { return p1.ComputedParams().FillImage.Idle }, ns)
	p2 := bar(widget.ProgressBarOpts.TrackPadding(pad))
	add("progress bar track padding", p2, func() any { return p2.ComputedParams().TrackPadding }, pad)
	p3 := bar(widget.ProgressBarOpts.LabelFace(face))
	add("progress bar label face", p3, func() any { return p3.ComputedParams().LabelFace }, face)

	s1 := widget.NewSearchBar(widget.SearchBarOpts.IconColor(red))
	add("search bar icon color", s1, func() any { return s1.ComputedParams().IconColor }, color.Color(red))

	slider := func(o widget.SliderOpt) *widget.Slider { return widget.NewSlider(widget.SliderOpts.MinMax(0, 10), o) }
	d1 := slider(widget.SliderOpts.MarkLabel(face, red))
	add("slider mark label", d1, func() any { return []any{d1.ComputedParams().MarkLabelFace, d1.ComputedParams().MarkLabelColor} },
		[]any{face, color.Color(red)})
	d2 := slider(widget.SliderOpts.TrackPadding(pad))
	add("slider track padding", d2, func() any { return d2.ComputedParams().TrackPadding }, pad)
	d3 := slider(widget.SliderOpts.TrackOffset(4))
	add("slider track offset", d3, func() any { return *d3.ComputedParams().TrackOffset }, 4)

	book := func(o widget.TabBookOpt) *widget.TabBook {
		return widget.NewTabBook(widget.TabBookOpts.Tabs(widget.NewTabBookTab(widget.TabBookTabOpts.Label("t"))), o)
	}
	t1 := book(widget.TabBookOpts.ContentPadding(pad))
	add("tab book content padding", t1, func() any { return t1.ComputedParams().ContentPadding }, pad)
	t2 := book(widget.TabBookOpts.TabButtonSpacing(9))
	add("tab book tab spacing", t2, func() any { return *t2.ComputedParams().TabSpacing }, 9)
	t3 := book(widget.TabBookOpts.TabButtonTextPadding(pad))
	add("tab book tab text padding", t3, func() any { return t3.ComputedParams().TabButton.TextPadding }, pad)
	size := &img.Point{50, 20}
	t4 := book(widget.TabBookOpts.TabButtonMinSize(size))
	add("tab book tab min size", t4, func() any { return t4.ComputedParams().TabButton.MinSize }, size)

	table := func(o widget.TableOpt) *widget.Table {
		return widget.NewTable(widget.TableOpts.Columns(widget.TableColumn{Header: "a"}), o)
	}
	blue := color.NRGBA{0, 0, 255, 255}
	b3 := table(widget.TableOpts.TextColors(red, blue))
	add("table text colors", b3, func() any { return []color.Color{b3.ComputedParams().TextColor, b3.ComputedParams().HeaderTextColor} },
		[]color.Color{red, blue})
	b4 := table(widget.TableOpts.CellPadding(pad))
	add("table cell padding", b4, func() any { return b4.ComputedParams().CellPadding }, pad)
	down := ebiten.NewImage(3, 3)
	b5 := table(widget.TableOpts.SortMarks(mark, down))
	add("table sort marks", b5, func() any { return []any{b5.ComputedParams().SortAscending, b5.ComputedParams().SortDescending} },
		[]any{mark, down})
	b6 := table(widget.TableOpts.HighlightImage(ns))
	add("table highlight", b6, func() any { return b6.ComputedParams().HighlightImage }, ns)

	a1 := widget.NewTextArea(widget.TextAreaOpts.Text("t"), widget.TextAreaOpts.TextPadding(*pad))
	add("text area text padding", a1, func() any { return *a1.ComputedParams().TextPadding }, *pad)
	at := widget.TextPositioning{HTextPosition: widget.TextPositionEnd, VTextPosition: widget.TextPositionCenter}
	a2 := widget.NewTextArea(widget.TextAreaOpts.Text("t"), widget.TextAreaOpts.TextPosition(at))
	add("text area text position", a2, func() any { return *a2.ComputedParams().TextPosition }, at)

	bars := &widget.SliderParams{TrackOffset: new(5)}
	n1 := widget.NewTextInput(widget.TextInputOpts.Multiline(true), widget.TextInputOpts.Scrollbar(bars))
	add("text input scrollbar", n1, func() any { return *n1.ComputedParams().Scrollbar.TrackOffset }, 5)

	for _, r := range rows {
		t.Run(r.name, func(t *testing.T) {
			column(t, r.w)
			if got := r.got(); !reflect.DeepEqual(got, r.want) {
				t.Errorf("got %v, want %v", got, r.want)
			}
		})
	}
}

// Each widget's WidgetOpts, ContainerOpts or TextOpts reach the widget it
// shows as: given a min size there, the widget has it.
func TestOptions_PassThroughReachTheWidget(t *testing.T) {
	least := widget.Opts.MinSize(123, 45)
	inContainer := widget.ContainerOpts.WidgetOpts(least)
	img16 := ebiten.NewImage(16, 16)
	tab := widget.NewTabBookTab(widget.TabBookTabOpts.Label("t"), widget.TabBookTabOpts.ContainerOpts(inContainer))
	keyboard := widget.NewOnScreenKeyboard(widget.OnScreenKeyboardOpts.ContainerOpts(inContainer))
	cases := []struct {
		name string
		w    widget.PreferredSizeLocateableWidget
	}{
		{"button", widget.NewButton(widget.ButtonOpts.TextLabel("b"), widget.ButtonOpts.WidgetOpts(least))},
		{"canvas", widget.NewCanvas(widget.CanvasOpts.Size(10, 10), widget.CanvasOpts.WidgetOpts(least))},
		{"carousel", widget.NewCarousel(widget.CarouselOpts.WidgetOpts(least))},
		{"checkbox", widget.NewCheckbox(widget.CheckboxOpts.TextLabel("c"), widget.CheckboxOpts.WidgetOpts(least))},
		{"checklist", widget.NewChecklist(widget.ChecklistOpts.WidgetOpts(least))},
		{"color picker", widget.NewColorPicker(widget.ColorPickerOpts.WidgetOpts(least))},
		{"container", widget.NewContainer(widget.ContainerOpts.WidgetOpts(least))},
		{"flip book", widget.NewFlipBook(widget.FlipBookOpts.ContainerOpts(inContainer))},
		{"graphic", widget.NewGraphic(widget.GraphicOpts.Image(img16), widget.GraphicOpts.WidgetOpts(least))},
		{"knob", widget.NewKnob(widget.KnobOpts.WidgetOpts(least))},
		{"label", widget.NewLabel(widget.LabelOpts.LabelText("l"), widget.LabelOpts.TextOpts(widget.TextOpts.WidgetOpts(least)))},
		{"list", widget.NewList(widget.ListOpts.EntryLabelFunc(label), widget.ListOpts.ContainerOpts(inContainer))},
		{"list combo button", widget.NewListComboButton(widget.ListComboButtonOpts.EntryLabelFunc(label, label),
			widget.ListComboButtonOpts.WidgetOpts(least))},
		{"loading", widget.NewLoading(widget.LoadingOpts.WidgetOpts(least))},
		{"notifications", widget.NewNotifications(widget.NotificationsOpts.ContainerOpts(inContainer))},
		{"on-screen keyboard", keyboard.GetContainer()},
		{"progress bar", widget.NewProgressBar(widget.ProgressBarOpts.Values(0, 10, 5), widget.ProgressBarOpts.WidgetOpts(least))},
		{"prompt", widget.NewPrompt(widget.PromptOpts.Text("p"), widget.PromptOpts.WidgetOpts(least))},
		{"scroll container", widget.NewScrollContainer(widget.ScrollContainerOpts.Content(widget.NewContainer()),
			widget.ScrollContainerOpts.WidgetOpts(least))},
		{"scroll pane", widget.NewScrollPane(widget.ScrollPaneOpts.Content(widget.NewContainer()), widget.ScrollPaneOpts.ContainerOpts(inContainer))},
		{"search bar", widget.NewSearchBar(widget.SearchBarOpts.WidgetOpts(least))},
		{"slider", widget.NewSlider(widget.SliderOpts.MinMax(0, 10), widget.SliderOpts.WidgetOpts(least))},
		{"tab book", widget.NewTabBook(widget.TabBookOpts.Tabs(widget.NewTabBookTab(widget.TabBookTabOpts.Label("t"))),
			widget.TabBookOpts.ContainerOpts(inContainer))},
		{"tab", tab},
		{"table", widget.NewTable(widget.TableOpts.WidgetOpts(least))},
		{"text", widget.NewText(widget.TextOpts.TextLabel("t"), widget.TextOpts.WidgetOpts(least))},
		{"text area", widget.NewTextArea(widget.TextAreaOpts.ContainerOpts(inContainer))},
		{"text input", widget.NewTextInput(widget.TextInputOpts.WidgetOpts(least))},
		{"toast", widget.NewToast(widget.ToastOpts.ContainerOpts(inContainer))},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			column(t, c.w)
			if w := c.w.GetWidget(); w.MinWidth != 123 || w.MinHeight != 45 {
				t.Errorf("min size %dx%d, want 123x45", w.MinWidth, w.MinHeight)
			}
		})
	}
	t.Run("toast's text", func(t *testing.T) {
		toast := widget.NewToast(widget.ToastOpts.TextOpts(widget.TextOpts.TextLabel("t"), widget.TextOpts.WidgetOpts(least)))
		column(t, toast)
		if w, h := toast.PreferredSize(); w < 123 || h < 45 {
			t.Errorf("prefers %dx%d, less than its text's 123x45", w, h)
		}
	})
}
