package widget_test

import (
	"image/color"
	"reflect"
	"testing"

	eimage "github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/themes"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/matryer/is"
)

// widgetPkg is the widget package's path, whose structs deepCopy copies.
var widgetPkg = reflect.TypeFor[widget.Theme]().PkgPath()

// deepCopy copies v through the widget package's structs, the params,
// images and colors a theme holds, keeping every other pointer, as images
// and faces, as it is.
func deepCopy(v reflect.Value) reflect.Value {
	if v.Kind() == reflect.Pointer {
		if v.IsNil() || v.Elem().Kind() != reflect.Struct || v.Elem().Type().PkgPath() != widgetPkg {
			return v
		}
		c := reflect.New(v.Elem().Type())
		c.Elem().Set(deepCopy(v.Elem()))
		return c
	}
	if v.Kind() != reflect.Struct {
		return v
	}
	c := reflect.New(v.Type()).Elem()
	c.Set(v)
	for i := range v.NumField() {
		if c.Field(i).CanSet() {
			c.Field(i).Set(deepCopy(v.Field(i)))
		}
	}
	return c
}

// sameLook reports whether a and b hold the same look: equal values through
// the widget package's structs, the same funcs, the same other pointers.
func sameLook(a, b reflect.Value) bool {
	if a.Kind() == reflect.Func {
		if a.IsNil() || b.IsNil() || a.Type().NumIn() != 0 || a.Type().NumOut() != 1 {
			return a.IsNil() == b.IsNil() && a.Pointer() == b.Pointer()
		}
		return a.Call(nil)[0].Interface() == b.Call(nil)[0].Interface() // made by reflect.MakeFunc, they share one pointer
	}
	if a.Kind() == reflect.Pointer {
		if a.IsNil() || b.IsNil() || a.Elem().Kind() != reflect.Struct || a.Elem().Type().PkgPath() != widgetPkg {
			return a.Pointer() == b.Pointer()
		}
		return sameLook(a.Elem(), b.Elem())
	}
	if a.Kind() != reflect.Struct || a.Type().PkgPath() != widgetPkg {
		return reflect.DeepEqual(a.Interface(), b.Interface())
	}
	for i := range a.NumField() {
		if a.Type().Field(i).IsExported() && !sameLook(a.Field(i), b.Field(i)) {
			return false
		}
	}
	return true
}

// A widget given part of a look its theme has, as only one of a button's
// images, takes the rest from the theme without changing it: the theme
// every widget of its UI shares stays as it was.
func TestThemes_WidgetsLeaveTheirThemeAsItWas(t *testing.T) {
	img := ebiten.NewImage(4, 4)
	nine := newNineSliceEmpty(t)
	red := color.NRGBA{255, 0, 0, 255}
	for _, c := range []struct {
		name string
		make func() widget.PreferredSizeLocateableWidget
	}{
		{"button", func() widget.PreferredSizeLocateableWidget {
			return widget.NewButton(widget.ButtonOpts.Image(&widget.ButtonImage{Hover: nine}),
				widget.ButtonOpts.TextAndImage("b", nil, &widget.GraphicImage{Idle: img, Hover: img}, &widget.ButtonTextColor{Hover: red}))
		}},
		{"checkbox", func() widget.PreferredSizeLocateableWidget {
			return widget.NewCheckbox(widget.CheckboxOpts.Image(&widget.CheckboxImage{CheckedHovered: nine}),
				widget.CheckboxOpts.Text("c", nil, &widget.LabelColor{Disabled: red}))
		}},
		{"label", func() widget.PreferredSizeLocateableWidget {
			return widget.NewLabel(widget.LabelOpts.Text("l", nil, &widget.LabelColor{Disabled: red}))
		}},
		{"list", func() widget.PreferredSizeLocateableWidget {
			return widget.NewList(widget.ListOpts.Entries([]any{"a"}), widget.ListOpts.EntryLabelFunc(label),
				widget.ListOpts.EntryColor(&widget.ListEntryColor{Selected: red}),
				widget.ListOpts.EntryImage(&widget.ListEntryImage{Selected: nine}),
				widget.ListOpts.SliderParams(&widget.SliderParams{TrackImage: &widget.SliderTrackImage{Hover: nine}}),
				widget.ListOpts.ScrollContainerImage(&widget.ScrollContainerImage{Disabled: nine}))
		}},
		{"list combo button", func() widget.PreferredSizeLocateableWidget {
			return widget.NewListComboButton(widget.ListComboButtonOpts.Entries([]any{"a"}), widget.ListComboButtonOpts.EntryLabelFunc(label, label),
				widget.ListComboButtonOpts.ButtonParams(&widget.ButtonParams{Image: &widget.ButtonImage{Hover: nine}, TextColor: &widget.ButtonTextColor{Hover: red}}),
				widget.ListComboButtonOpts.ListParams(&widget.ListParams{EntryColor: &widget.ListEntryColor{Selected: red},
					Slider: &widget.SliderParams{TrackImage: &widget.SliderTrackImage{Hover: nine}}}))
		}},
		{"progress bar", func() widget.PreferredSizeLocateableWidget {
			return widget.NewProgressBar(widget.ProgressBarOpts.Images(&widget.ProgressBarImage{Hover: nine}, &widget.ProgressBarImage{Hover: nine}))
		}},
		{"tab book", func() widget.PreferredSizeLocateableWidget {
			return widget.NewTabBook(widget.TabBookOpts.Tabs(widget.NewTabBookTab(widget.TabBookTabOpts.Label("t"))),
				widget.TabBookOpts.TabButtonImage(&widget.ButtonImage{Hover: nine}),
				widget.TabBookOpts.TabButtonText(nil, &widget.ButtonTextColor{Hover: red}))
		}},
		{"text area", func() widget.PreferredSizeLocateableWidget {
			return widget.NewTextArea(widget.TextAreaOpts.Text("t"),
				widget.TextAreaOpts.SliderParams(&widget.SliderParams{TrackImage: &widget.SliderTrackImage{Hover: nine}}),
				widget.TextAreaOpts.ScrollContainerImage(&widget.ScrollContainerImage{Disabled: nine}),
				widget.TextAreaOpts.LinkColor(&widget.TextLinkColor{Hover: red}))
		}},
		{"text input", func() widget.PreferredSizeLocateableWidget {
			return widget.NewTextInput(widget.TextInputOpts.Image(&widget.TextInputImage{Disabled: nine}),
				widget.TextInputOpts.Color(&widget.TextInputColor{Caret: red}))
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			theme := themes.GetBasicDarkTheme()
			before := deepCopy(reflect.ValueOf(theme)).Interface()
			w := c.make()
			w.GetWidget().SetTheme(theme)
			w.Validate()
			now, was := reflect.ValueOf(theme).Elem(), reflect.ValueOf(before).Elem()
			for i := range now.NumField() {
				if !sameLook(now.Field(i), was.Field(i)) {
					t.Errorf("the theme's %s changed", now.Type().Field(i).Name)
				}
			}
		})
	}
}

// A look given in part takes the rest from the theme: a button given only
// its hover image draws its theme's others, a text input given only its
// caret's color its theme's text colors, a list given only its selected
// entry's color its theme's others, without the theme's entry images; a
// carousel's arrows and icons, a search bar's buttons and icons, a table's
// header and list and a text's link colors alike. A checkbox's label takes
// its theme's checkbox label over its labels.
func TestThemes_PartialLooksMerge(t *testing.T) {
	is := is.New(t)
	nine := newNineSliceEmpty(t)
	red := color.NRGBA{255, 0, 0, 255}
	theme := themes.GetBasicDarkTheme()
	themed := func(w widget.PreferredSizeLocateableWidget) {
		w.GetWidget().SetTheme(theme)
		w.Validate()
	}

	b := widget.NewButton(widget.ButtonOpts.Image(&widget.ButtonImage{Hover: nine}))
	themed(b)
	is.Equal([]any{b.Image().Hover, b.Image().Idle}, []any{nine, theme.ButtonTheme.Image.Idle})

	in := widget.NewTextInput(widget.TextInputOpts.Color(&widget.TextInputColor{Caret: red}))
	themed(in)
	c := in.ComputedParams().Color
	is.Equal([]color.Color{c.Caret, c.Idle}, []color.Color{red, theme.TextInputTheme.Color.Idle})

	l := widget.NewList(widget.ListOpts.Entries([]any{"a"}), widget.ListOpts.EntryLabelFunc(label),
		widget.ListOpts.EntryColor(&widget.ListEntryColor{Selected: red}))
	themed(l)
	lc := l.ComputedParams()
	is.Equal([]color.Color{lc.EntryColor.Selected, lc.EntryColor.Unselected}, []color.Color{red, theme.ListTheme.EntryColor.Unselected})
	is.True(lc.EntryImage == nil) // colors given show, not the theme's images

	plain := themes.GetBasicDarkTheme()
	plain.ButtonTheme.TextColor, plain.TextInputTheme.Color.Caret = nil, nil
	pb := widget.NewButton()
	pb.GetWidget().SetTheme(plain)
	pb.Validate()
	is.Equal(pb.ComputedParams().TextColor.Hover, plain.DefaultTextColor) // the theme's text color, every state
	pi := widget.NewTextInput()
	pi.GetWidget().SetTheme(plain)
	pi.Validate()
	is.Equal(pi.ComputedParams().Color.Caret, pi.ComputedParams().Color.Idle) // the caret as the text

	given, themedOnes := newNineSliceEmpty(t), newNineSliceEmpty(t)
	icon, themedIcon := ebiten.NewImage(8, 8), ebiten.NewImage(8, 8)
	full := &widget.ButtonImage{Idle: themedOnes, Hover: themedOnes, Pressed: themedOnes}
	fullIcon := &widget.GraphicImage{Idle: themedIcon, Hover: themedIcon}
	hoverOnly, hoverIcon := &widget.ButtonImage{Hover: given}, &widget.GraphicImage{Hover: icon}
	merged := []any{given, themedOnes, icon, themedIcon} // hovers given, idles themed
	theme.CarouselTheme = &widget.CarouselParams{ArrowImage: full, PrevGraphic: fullIcon}
	car := widget.NewCarousel(widget.CarouselOpts.Pages(widget.NewText(widget.TextOpts.TextLabel("p"))),
		widget.CarouselOpts.ArrowImage(hoverOnly), widget.CarouselOpts.ArrowGraphics(hoverIcon, nil))
	themed(car)
	cp := car.ComputedParams()
	is.Equal([]any{cp.ArrowImage.Hover, cp.ArrowImage.Idle, cp.PrevGraphic.Hover, cp.PrevGraphic.Idle}, merged)
	theme.SearchBarTheme = &widget.SearchBarParams{ClearButtonImage: full, ToggleImage: full, Icon: fullIcon, MatchCaseIcon: fullIcon}
	sb := widget.NewSearchBar(widget.SearchBarOpts.ClearButtonImage(hoverOnly), widget.SearchBarOpts.ToggleImage(hoverOnly),
		widget.SearchBarOpts.Icon(hoverIcon), widget.SearchBarOpts.MatchCaseToggle(), widget.SearchBarOpts.MatchCaseIcon(hoverIcon))
	themed(sb)
	sp := sb.ComputedParams()
	is.Equal([]any{sp.ClearButtonImage.Hover, sp.ClearButtonImage.Idle, sp.Icon.Hover, sp.Icon.Idle}, merged)
	is.Equal([]any{sp.ToggleImage.Hover, sp.ToggleImage.Idle, sp.MatchCaseIcon.Hover, sp.MatchCaseIcon.Idle}, merged)
	blue := color.NRGBA{0, 0, 255, 255}
	theme.TableTheme = &widget.TableParams{HeaderImage: full, List: &widget.ListParams{EntryColor: &widget.ListEntryColor{Unselected: blue}}}
	tb := widget.NewTable(widget.TableOpts.Columns(widget.TableColumn{Header: "a"}), widget.TableOpts.HeaderImage(hoverOnly),
		widget.TableOpts.ListParams(&widget.ListParams{EntryColor: &widget.ListEntryColor{Selected: red}}))
	themed(tb)
	tp := tb.ComputedParams()
	is.Equal([]any{tp.HeaderImage.Hover, tp.HeaderImage.Idle}, []any{given, themedOnes})
	is.Equal([]color.Color{tp.List.EntryColor.Selected, tp.List.EntryColor.Unselected}, []color.Color{red, blue})
	theme.TextTheme = &widget.TextParams{LinkColor: &widget.TextLinkColor{Idle: blue, Hover: blue}}
	tx := widget.NewText(widget.TextOpts.TextLabel("t"), widget.TextOpts.LinkColor(&widget.TextLinkColor{Hover: red}))
	themed(tx)
	lk := tx.ComputedParams().LinkColor
	is.Equal([]color.Color{lk.Hover, lk.Idle}, []color.Color{red, blue})

	theme.LabelTheme = &widget.LabelParams{Face: theme.DefaultFace, Color: &widget.LabelColor{Idle: color.White}}
	theme.CheckboxTheme.Label = &widget.LabelParams{Color: &widget.LabelColor{Idle: red}}
	cb := widget.NewCheckbox(widget.CheckboxOpts.Text("c", nil, nil))
	themed(cb)
	is.Equal(cb.ComputedParams().Label.Color.Idle, color.Color(red))

	theme.ChecklistTheme = &widget.ChecklistParams{Marks: &widget.ChecklistMarks{Pending: themedIcon, Done: themedIcon}}
	ck := widget.NewChecklist(widget.ChecklistOpts.Marks(&widget.ChecklistMarks{Done: icon}))
	themed(ck)
	km := ck.ComputedParams().Marks
	is.Equal([]any{km.Done, km.Pending, km.Failed}, []any{icon, themedIcon, (*ebiten.Image)(nil)}) // the failed one drawn
}

// filled returns a new t, a look's struct, with every exported field set to
// a value of its own, seed apart from another filled's: each image, color,
// number and nested look different.
func filled(t reflect.Type, seed *int) reflect.Value {
	v := reflect.New(t)
	for i := range t.NumField() {
		if !t.Field(i).IsExported() {
			continue
		}
		v.Elem().Field(i).Set(fillValue(t.Field(i).Type, seed))
	}
	return v
}

// fillValue returns a value of type ft of its own.
func fillValue(ft reflect.Type, seed *int) reflect.Value {
	*seed++
	n := *seed
	switch {
	case ft == reflect.TypeFor[*eimage.NineSlice]():
		return reflect.ValueOf(eimage.NewNineSliceColor(color.NRGBA{uint8(n & 0xff), 0, 0, 255}))
	case ft == reflect.TypeFor[*ebiten.Image]():
		return reflect.ValueOf(ebiten.NewImage(1+n%7, 1))
	case ft == reflect.TypeFor[color.Color]():
		return reflect.ValueOf(color.Color(color.NRGBA{0, uint8(n & 0xff), 0, 255}))
	case ft.Kind() == reflect.Func:
		f := reflect.MakeFunc(ft, func([]reflect.Value) []reflect.Value { return []reflect.Value{reflect.ValueOf(n).Convert(ft.Out(0))} })
		return f
	case ft.Kind() == reflect.Pointer && ft.Elem().Kind() == reflect.Struct && ft.Elem().PkgPath() == widgetPkg && widget.Overs[ft.Elem()] != nil:
		return filled(ft.Elem(), seed)
	case ft.Kind() == reflect.Pointer && ft.Elem().Kind() == reflect.Struct && ft.Elem().PkgPath() == widgetPkg:
		p := reflect.New(ft.Elem()) // as Insets: compared by value, its numbers its own
		for i := range ft.Elem().NumField() {
			if f := p.Elem().Field(i); f.CanSet() && f.CanInt() {
				f.SetInt(int64(n))
			}
		}
		return p
	case ft.Kind() == reflect.Pointer:
		return reflect.New(ft.Elem()) // compared by pointer: its own
	}
	return reflect.Zero(ft)
}

// Each look's merge sets, field by field, what is given over the base:
// a field given wins, every field not given is the base's, and the base is
// left as it was. Given entry colors drop the base's entry images.
func TestThemes_EveryFieldMerges(t *testing.T) {
	for typ, over := range widget.Overs {
		t.Run(typ.Name(), func(t *testing.T) {
			seed := 0
			for i := range typ.NumField() {
				if typ.Field(i).IsExported() {
					checkFieldMerges(t, typ, over, i, &seed)
				}
			}
		})
	}
}

// nestedOver returns the merge of field f's look, nil for a field that
// isn't a look.
func nestedOver(f reflect.StructField) func(given, base any) any {
	if f.Type.Kind() != reflect.Pointer {
		return nil
	}
	return widget.Overs[f.Type.Elem()]
}

// givenOnly returns a look of type typ with field i alone set: a nested
// look in part, its first field.
func givenOnly(typ reflect.Type, i int, seed *int) reflect.Value {
	given, f := reflect.New(typ), typ.Field(i)
	if nestedOver(f) == nil {
		given.Elem().Field(i).Set(fillValue(f.Type, seed))
		return given
	}
	part := reflect.New(f.Type.Elem())
	part.Elem().Field(0).Set(fillValue(f.Type.Elem().Field(0).Type, seed))
	given.Elem().Field(i).Set(part)
	return given
}

// wantField returns what field j of given over base is with field i given:
// the given's, merged when a nested look, or the base's. A list's entry
// images given show alone, and entry colors given drop the base's.
func wantField(typ reflect.Type, i, j int, given, base reflect.Value) reflect.Value {
	f, list := typ.Field(j), typ.Name() == "ListParams"
	switch {
	case list && f.Name == "EntryImage" && typ.Field(i).Name == "EntryColor":
		return reflect.Zero(f.Type)
	case j != i:
		return base.Elem().Field(j)
	case nestedOver(f) != nil && (!list || f.Name != "EntryImage"):
		return reflect.ValueOf(nestedOver(f)(given.Elem().Field(j).Interface(), base.Elem().Field(j).Interface()))
	}
	return given.Elem().Field(j)
}

// checkFieldMerges checks over with field i of typ alone given.
func checkFieldMerges(t *testing.T, typ reflect.Type, over func(given, base any) any, i int, seed *int) {
	t.Helper()
	base := filled(typ, seed)
	was := deepCopy(base)
	given := givenOnly(typ, i, seed)
	merged := reflect.ValueOf(over(given.Interface(), base.Interface()))
	if !sameLook(base, was) {
		t.Errorf("%s given: the base changed", typ.Field(i).Name)
	}
	for j := range typ.NumField() {
		if f := typ.Field(j); f.IsExported() && !sameLook(merged.Elem().Field(j), wantField(typ, i, j, given, base)) {
			t.Errorf("%s given: %s isn't as merged", typ.Field(i).Name, f.Name)
		}
	}
}

// A look for the buttons a widget makes reaches them whole: every part of
// a list combo button's button look and of a tab book's tab buttons', a
// tab's own image over the look's graphic.
func TestThemes_ButtonLooksReachInnerButtonsWhole(t *testing.T) {
	is := is.New(t)
	at := &widget.TextPositioning{HTextPosition: widget.TextPositionStart, VTextPosition: widget.TextPositionEnd}
	pad := &widget.Insets{Left: 9}
	red := color.NRGBA{255, 0, 0, 255}
	parts := func(p *widget.ButtonParams) []any { return []any{p.TextPosition, p.GraphicPadding, p.AttentionColor} }
	want := []any{at, pad, color.Color(red)}

	theme := themes.GetBasicDarkTheme()
	look := *theme.ButtonTheme
	look.TextPosition, look.GraphicPadding, look.AttentionColor = at, pad, red
	combo := widget.NewListComboButton(widget.ListComboButtonOpts.Entries([]any{"a"}),
		widget.ListComboButtonOpts.EntryLabelFunc(label, label), widget.ListComboButtonOpts.ButtonParams(&look))

	icon, tabIcon := &widget.GraphicImage{Idle: ebiten.NewImage(4, 4)}, &widget.GraphicImage{Idle: ebiten.NewImage(4, 4)}
	tabLook := *theme.TabbookTheme.TabButton
	tabLook.TextPosition, tabLook.GraphicPadding, tabLook.AttentionColor, tabLook.GraphicImage = at, pad, red, icon
	theme.TabbookTheme.TabButton = &tabLook
	plain, pictured := widget.NewTabBookTab(widget.TabBookTabOpts.Label("a")),
		widget.NewTabBookTab(widget.TabBookTabOpts.Label("b"), widget.TabBookTabOpts.Image(tabIcon))
	book := widget.NewTabBook(widget.TabBookOpts.Tabs(plain, pictured))

	for _, w := range []widget.PreferredSizeLocateableWidget{combo, book} {
		w.GetWidget().SetTheme(theme)
		w.Validate()
	}
	is.Equal(parts(combo.Button().Button().Button().ComputedParams()), want)
	buttons := book.TabToButton()
	is.Equal(parts(buttons[plain].ComputedParams()), want)
	is.Equal(buttons[plain].ComputedParams().GraphicImage.Idle, icon.Idle)
	is.Equal(buttons[pictured].ComputedParams().GraphicImage.Idle, tabIcon.Idle) // the tab's own
}
