package widget_test

// The contract every widget keeps, checked on every entry of the widget
// catalog (internal/widgetcatalog), each built with only its required
// options and its look from the theme:
//   - its events tell of changes only: none fire as it is set up, laid
//     out, given another theme, hidden or shown again;
//   - whatever the game may call before the first frame, as soon as it
//     is made or once in its UI, works then as after it;
//   - disabled or hidden, it takes no input: no event, no focus;
//   - the theme reaches it, and switching it reaches it again, wherever it
//     is held: a container, a flip book's page, a tab, a scroll view, a
//     window, a combo button's content, a carousel's page;
//   - one click fires each of its events once at most;
//   - it prefers no less room than its MinWidth and MinHeight.

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	img "image"
	"maps"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/event"
	"github.com/ebitenui/ebitenui/internal/widgetcatalog"
	"github.com/ebitenui/ebitenui/themes"
	"github.com/ebitenui/ebitenui/uitest"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/matryer/is"
)

// Every type a New function of the package makes has an entry in the
// catalog or a reason not to, so a widget added without one fails here.
func TestContract_EveryWidgetHasAnEntry(t *testing.T) {
	missing, stale, err := widgetcatalog.Missing(".", widgetcatalog.Widgets())
	if err != nil {
		t.Fatal(err)
	}
	if len(missing) > 0 {
		t.Errorf("no catalog entry for %v: add one to widgetcatalog.Entries", missing)
	}
	if len(stale) > 0 {
		t.Errorf("%v: no New function makes them, or they have both an entry and a reason", stale)
	}
}

// contract is a catalog entry's widget shown in a UI in the dark theme,
// within holder, the pointer away from it.
type contract struct {
	b   widgetcatalog.Built
	ui  *ebitenui.UI
	drv *uitest.Driver
	// shown is what holder shows: the widget, or its window.
	shown *widget.Widget
	// window is the window the widget shows in, if any.
	window *widget.Window
}

// windows returns the window the widget shows in, if any.
func (c *contract) windows() []*widget.Window {
	if c.window == nil {
		return nil
	}
	return []*widget.Window{c.window}
}

// holder puts a widget in something that holds it, returning what goes in
// the UI's root; open shows the widget once the UI has run, as a combo
// button's content opens.
type holder struct {
	name string
	hold func(w widget.PreferredSizeLocateableWidget) (root widget.PreferredSizeLocateableWidget, open func())
}

// inColumn holds the widget in a plain container.
var inColumn = holder{"container", func(w widget.PreferredSizeLocateableWidget) (widget.PreferredSizeLocateableWidget, func()) {
	return widgetcatalog.Column(w), nil
}}

// holders are every widget that holds others.
var holders = []holder{
	inColumn,
	{"flip book", func(w widget.PreferredSizeLocateableWidget) (widget.PreferredSizeLocateableWidget, func()) {
		f := widget.NewFlipBook()
		f.SetPage(w)
		return f, nil
	}},
	{"tab", func(w widget.PreferredSizeLocateableWidget) (widget.PreferredSizeLocateableWidget, func()) {
		tab := widget.NewTabBookTab(widget.TabBookTabOpts.Label("Tab"),
			widget.TabBookTabOpts.ContainerOpts(widget.ContainerOpts.Layout(widget.NewRowLayout())))
		tab.AddChild(w)
		return widget.NewTabBook(widget.TabBookOpts.Tabs(tab)), nil
	}},
	{"scroll view", func(w widget.PreferredSizeLocateableWidget) (widget.PreferredSizeLocateableWidget, func()) {
		return widget.NewScrollContainer(widget.ScrollContainerOpts.Content(widgetcatalog.Column(w)),
			widget.ScrollContainerOpts.WidgetOpts(widget.Opts.MinSize(400, 300))), nil
	}},
	{"scroll pane", func(w widget.PreferredSizeLocateableWidget) (widget.PreferredSizeLocateableWidget, func()) {
		return widget.NewScrollPane(widget.ScrollPaneOpts.Content(widgetcatalog.Column(w)), widget.ScrollPaneOpts.MaxHeight(300)), nil
	}},
	{"combo button's content", func(w widget.PreferredSizeLocateableWidget) (widget.PreferredSizeLocateableWidget, func()) {
		c := widget.NewComboButton(widget.ComboButtonOpts.ButtonOpts(widget.ButtonOpts.TextLabel("Open")),
			widget.ComboButtonOpts.Content(widgetcatalog.Column(w)))
		return c, func() { c.SetContentVisible(true) }
	}},
	{"carousel's page", func(w widget.PreferredSizeLocateableWidget) (widget.PreferredSizeLocateableWidget, func()) {
		return widget.NewCarousel(widget.CarouselOpts.Pages(widgetcatalog.Column(w))), nil
	}},
	{"window", nil}, // the widget's own window, or one holding it
}

// show shows b in a new UI within h, runs two frames, and opens what h
// opens; attach, when not nil, runs before the first frame.
func show(t *testing.T, b widgetcatalog.Built, h holder, attach func(c *contract)) *contract {
	t.Helper()
	root := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout(widget.RowLayoutOpts.Padding(widget.NewInsetsSimple(20)))))
	c := &contract{b: b, ui: &ebitenui.UI{Container: root, PrimaryTheme: themes.GetBasicDarkTheme(), KeyFocus: true, GamepadFocus: true}}
	var open func()
	switch {
	case b.Window != nil:
		c.ui.AddWindow(b.Window)
		c.shown, c.window = b.Window.GetContainer().GetWidget(), b.Window
	case h.hold == nil: // a window holding the widget
		w := widget.NewWindow(widget.WindowOpts.Contents(widgetcatalog.Column(b.Shown)), widget.WindowOpts.Location(img.Rect(20, 20, 520, 420)))
		c.ui.AddWindow(w)
		c.shown, c.window = b.Shown.GetWidget(), w
	default:
		var held widget.PreferredSizeLocateableWidget
		held, open = h.hold(b.Shown)
		root.AddChild(held)
		c.shown = b.Shown.GetWidget()
	}
	c.drv = uitest.New(t, 640, 480, c.ui.Update, c.ui.Draw)
	c.drv.Cursor = img.Pt(635, 475) // away from every widget
	c.drv.Pads = make([]uitest.Pad, 1)
	if attach != nil {
		attach(c)
	}
	c.drv.Frames(2)
	if open != nil {
		open()
		c.drv.Frames(2)
	}
	return c
}

// events returns every event of x, by name: its exported fields of a type
// event.Event, its embedded structs' too, each as a function that has f
// called as it fires.
func events(x any) map[string]func(f func()) {
	out := map[string]func(f func()){}
	v := reflect.ValueOf(x)
	for v.Kind() == reflect.Pointer || v.Kind() == reflect.Interface {
		if v.IsNil() {
			return out
		}
		v = v.Elem()
	}
	if v.Kind() != reflect.Struct {
		return out
	}
	for _, f := range reflect.VisibleFields(v.Type()) {
		if !f.IsExported() || f.Type.PkgPath() != reflect.TypeFor[event.Queue]().PkgPath() || !strings.HasPrefix(f.Type.Name(), "Event[") {
			continue
		}
		add := v.FieldByIndex(f.Index).Addr().MethodByName("AddHandler")
		out[f.Name] = func(f func()) {
			add.Call([]reflect.Value{reflect.MakeFunc(add.Type().In(0), func([]reflect.Value) []reflect.Value {
				f()
				return nil
			})})
		}
	}
	return out
}

// The events the contract tests listen to are found: a button's own and its
// widget's.
func TestContract_FindsTheEvents(t *testing.T) {
	is := is.New(t)
	b := widget.NewButton()
	is.Equal(len(events(b)), 7)
	is.Equal(len(events(b.GetWidget())), 13)
}

// count counts every event of the widget built and of its Widget from now
// on: fired, by name.
func (c *contract) count() map[string]int {
	fired := map[string]int{}
	add := func(prefix string, x any) {
		for name, listen := range events(x) {
			if name == "FocusEvent" {
				continue // its children's focus too: the focus is checked itself
			}
			listen(func() { fired[prefix+name]++ })
		}
	}
	add("", c.b.Made)
	if h, ok := c.b.Made.(widget.HasWidget); ok {
		add("Widget.", h.GetWidget())
	}
	return fired
}

// countBefore counts from before the first frame, through show's attach.
func countBefore(fired *map[string]int) func(c *contract) {
	return func(c *contract) { *fired = c.count() }
}

// firedOf lists the events fired, by name, sorted.
func firedOf(fired map[string]int) []string {
	var out []string
	for name, n := range fired {
		if n > 0 {
			out = append(out, fmt.Sprintf("%s ×%d", name, n))
		}
	}
	slices.Sort(out)
	return out
}

// A widget's events tell of changes only: setting it up, laying it out,
// giving it another theme, hiding it and showing it again fire none.
func TestContract_NoEventsWithoutAChange(t *testing.T) {
	for _, e := range widgetcatalog.Entries() {
		t.Run(e.String(), func(t *testing.T) {
			var fired map[string]int
			c := show(t, e.Make(), inColumn, countBefore(&fired))
			c.ui.PrimaryTheme = themes.GetBasicLightTheme()
			c.drv.Frames(2)
			c.ui.PrimaryTheme = themes.GetBasicDarkTheme()
			c.drv.Frames(2)
			c.shown.SetVisibility(widget.VisibilityHide)
			c.drv.Frames(2)
			c.shown.SetVisibility(widget.VisibilityShow)
			c.drv.Frames(2)
			if f := firedOf(fired); len(f) > 0 {
				t.Errorf("fired without a change: %v", f)
			}
		})
	}
}

// A widget settled asks for no layout: in every holder, frames without a
// change lay nothing out, after a theme switch too. One asking each frame
// would have its UI laid out each frame.
func TestContract_SettledLaysNothingOut(t *testing.T) {
	for _, h := range holders {
		for _, e := range widgetcatalog.Entries() {
			t.Run(h.name+"/"+e.String(), func(t *testing.T) {
				c := show(t, e.Make(), h, nil)
				s, asked := stateOf(c.shown), 0
				drv := uitest.New(t, 640, 480, func() { // c's frames, counting those a layout is asked in before the draw
					c.ui.Update()
					if len(s.Relayouts()) > 0 {
						asked++
					}
				}, c.ui.Draw)
				drv.Cursor, drv.Pads = c.drv.Cursor, c.drv.Pads
				c.ui.PrimaryTheme = themes.GetBasicLightTheme()
				drv.Frames(3) // the switch laid out, and what it asked again
				asked = 0
				drv.Frames(10)
				if asked > 0 {
					t.Errorf("a layout asked in %d of 10 frames without a change", asked)
				}
			})
		}
	}
}

// try runs f, returning what it panicked with, if it did.
func try(f func()) (panicked any) {
	defer func() { panicked = recover() }()
	f()
	return nil
}

// call calls x's method m with the zero value of each argument.
func call(x any, m string) {
	f := reflect.ValueOf(x).MethodByName(m)
	in := make([]reflect.Value, f.Type().NumIn())
	for i := range in {
		if f.Type().IsVariadic() && i == len(in)-1 {
			in = in[:i]
			break
		}
		in[i] = reflect.Zero(f.Type().In(i))
	}
	f.Call(in)
}

// testMethods is the methods export_test.go gives each type, by type:
// reached by the tests only.
type testMethods map[string]map[string]bool

// on reports whether method is one of them on typ, a widget's type or a
// pointer to it, or on a type it embeds.
func (m testMethods) on(typ reflect.Type, method string) bool {
	if typ.Kind() == reflect.Pointer {
		typ = typ.Elem()
	}
	if m[typ.Name()][method] {
		return true
	}
	if typ.Kind() != reflect.Struct {
		return false
	}
	for f := range typ.Fields() {
		if f.Anonymous && m.on(f.Type, method) {
			return true
		}
	}
	return false
}

// testOnly returns them, read from export_test.go.
func testOnly(t *testing.T) testMethods {
	t.Helper()
	f, err := parser.ParseFile(token.NewFileSet(), "export_test.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]map[string]bool{}
	for _, d := range f.Decls {
		fn, ok := d.(*ast.FuncDecl)
		if !ok || fn.Recv == nil {
			continue
		}
		recv := fn.Recv.List[0].Type
		if star, ok := recv.(*ast.StarExpr); ok {
			recv = star.X
		}
		if id, ok := recv.(*ast.Ident); ok {
			if out[id.Name] == nil {
				out[id.Name] = map[string]bool{}
			}
			out[id.Name][fn.Name.Name] = true
		}
	}
	return out
}

// Whatever the game may call on a widget before its first frame works
// then as it does after: as soon as it is made, and once it is in its UI.
// Each method, called with zero arguments, panics before the first frame,
// or in the frames after, only if it panics when called after; Validate,
// the UI's to call, may then only say what the widget lacks, as no theme
// reaches it yet.
func TestContract_CallableBeforeTheFirstFrame(t *testing.T) {
	only := testOnly(t)
	for _, e := range widgetcatalog.Entries() {
		t.Run(e.String(), func(t *testing.T) {
			typ := reflect.TypeOf(e.Make().Made)
			for method := range typ.Methods() {
				if m := method.Name; !only.on(typ, m) {
					for _, p := range panicsEarly(t, e, m) {
						t.Error(p)
					}
				}
			}
		})
	}
}

// panicsEarly calls m, with zero arguments, on a widget of e as made and on
// one in its UI before its first frame, and tells how each panicked. It
// tells nothing if m panics after the first frame too, its zero arguments
// at fault; nor, for Validate, the UI's to call, of a panic only saying
// what the widget lacks, as no theme reaches it yet.
func panicsEarly(t *testing.T, e widgetcatalog.Entry, m string) []string {
	t.Helper()
	after := try(func() {
		b := e.Make()
		c := show(t, b, inColumn, nil)
		call(b.Made, m)
		c.drv.Frames(2)
	})
	if after != nil {
		return nil
	}
	var out []string
	for _, when := range []struct {
		name     string
		panicked any
	}{
		{"as made", try(func() {
			b := e.Make()
			call(b.Made, m)
			show(t, b, inColumn, nil)
		})},
		{"in its UI", try(func() {
			b := e.Make()
			show(t, b, inColumn, func(*contract) { call(b.Made, m) })
		})},
	} {
		if when.panicked == nil || m == "Validate" && strings.Contains(fmt.Sprint(when.panicked), "required") {
			continue
		}
		out = append(out, fmt.Sprintf("%s, called %s, before the first frame, panics: %v", m, when.name, when.panicked))
	}
	return out
}

// within reports whether f is w or inside it.
func within(f widget.HasWidget, w *widget.Widget) bool {
	for p := f.GetWidget(); p != nil; p = p.Parent() {
		if p == w {
			return true
		}
	}
	return false
}

// player works the screen the way a player would, over r: points at it,
// clicks it, right clicks it, turns the wheel, drags across it, taps it,
// tabs through the UI and presses the keys and buttons widgets act on.
func player(drv *uitest.Driver, r img.Rectangle) {
	mid := center(r)
	drv.Cursor = mid
	drv.Frames(1)
	drv.Click(mid)
	for _, down := range []bool{true, false} {
		drv.Mouse[ebiten.MouseButtonRight] = down
		drv.Frames(1)
	}
	drv.Wheel(0, -1)
	drv.Drag(mid, mid.Add(img.Pt(40, 0)), 4)
	drv.Tap(mid)
	for range 3 {
		drv.Key(ebiten.KeyTab)
	}
	for _, k := range []ebiten.Key{ebiten.KeyEnter, ebiten.KeySpace, ebiten.KeyDown, ebiten.KeyRight, ebiten.KeyEscape} {
		drv.Key(k)
	}
	for _, b := range []ebiten.StandardGamepadButton{ebiten.StandardGamepadButtonRightBottom, ebiten.StandardGamepadButtonLeftBottom} {
		drv.Button(b)
	}
	drv.Cursor = img.Pt(635, 475)
	drv.Frames(1)
}

// A disabled or hidden widget takes no input, nor one left out of its
// layout where it last was: worked by every device, it fires no event and
// never holds the focus. A disabled one still tells of the pointer over it
// and of the wheel scrolling its view, which changes only what shows
// (Widget.Disabled).
func TestContract_DisabledOrHiddenTakesNoInput(t *testing.T) {
	for _, mode := range []struct {
		name string
		set  func(w *widget.Widget)
		// shows tells the events a widget in the mode fires.
		shows func(event string) bool
	}{
		{"disabled", func(w *widget.Widget) { w.Disabled = true }, func(e string) bool {
			return strings.Contains(e, "Cursor") || e == "Widget.ScrolledEvent"
		}},
		{"hidden", func(w *widget.Widget) { w.SetVisibility(widget.VisibilityHide) }, func(string) bool { return false }},
		{"left out", func(w *widget.Widget) { w.SetVisibility(widget.VisibilityNone) }, func(string) bool { return false }},
	} {
		for _, e := range widgetcatalog.Entries() {
			t.Run(mode.name+"/"+e.String(), func(t *testing.T) {
				fired, focused := worked(t, e, mode.set)
				maps.DeleteFunc(fired, func(name string, _ int) bool { return mode.shows(name) })
				if f := firedOf(fired); len(f) > 0 {
					t.Errorf("fired: %v", f)
				}
				if focused {
					t.Error("took the focus")
				}
			})
		}
	}
}

// A widget made with nothing in it, as a carousel with no pages or a list
// with no entries, lays out, draws and is worked by every device as one
// with something in it: nothing panics. (A tab book needs a tab, a combo
// button, scroll container or scroll pane its content: required.)
func TestContract_EmptyWidgetsWork(t *testing.T) {
	for _, c := range []struct {
		name string
		make func() widget.PreferredSizeLocateableWidget
	}{
		{"carousel", func() widget.PreferredSizeLocateableWidget { return widget.NewCarousel() }},
		{"checklist", func() widget.PreferredSizeLocateableWidget { return widget.NewChecklist() }},
		{"container", func() widget.PreferredSizeLocateableWidget { return widget.NewContainer() }},
		{"flip book", func() widget.PreferredSizeLocateableWidget { return widget.NewFlipBook() }},
		{"list", func() widget.PreferredSizeLocateableWidget {
			return widget.NewList(widget.ListOpts.EntryLabelFunc(label))
		}},
		{"list combo button", func() widget.PreferredSizeLocateableWidget {
			return widget.NewListComboButton(widget.ListComboButtonOpts.EntryLabelFunc(label, label))
		}},
		{"search bar", func() widget.PreferredSizeLocateableWidget { return widget.NewSearchBar() }},
		{"table", func() widget.PreferredSizeLocateableWidget {
			return widget.NewTable(widget.TableOpts.Columns(widget.TableColumn{Header: "a"}))
		}},
		{"table without columns", func() widget.PreferredSizeLocateableWidget { return widget.NewTable() }},
		{"text area", func() widget.PreferredSizeLocateableWidget { return widget.NewTextArea() }},
		{"text input", func() widget.PreferredSizeLocateableWidget { return widget.NewTextInput() }},
	} {
		t.Run(c.name, func(t *testing.T) {
			w := c.make()
			w.GetWidget().MinWidth, w.GetWidget().MinHeight = 200, 100 // room to work it in
			if p := try(func() {
				_, drv := column(t, w)
				player(drv, w.GetWidget().Rect)
			}); p != nil {
				t.Fatalf("panicked: %v", p)
			}
		})
	}
}

// worked shows a widget of e, set as set has it, and works it by every
// device, returning the events it fired and whether it held the focus.
func worked(t *testing.T, e widgetcatalog.Entry, set func(w *widget.Widget)) (fired map[string]int, focused bool) {
	t.Helper()
	c := show(t, e.Make(), inColumn, nil)
	set(c.shown)
	c.drv.Frames(2)
	fired = c.count()
	r := c.shown.Rect
	for step := range 4 {
		if step > 0 {
			player(c.drv, r)
		}
		if f := c.ui.GetFocusedWidget(); f != nil && within(f, c.shown) {
			focused = true
		}
	}
	return fired, focused
}

// fingerprint describes the computed look of x and of the widgets in it,
// through its fields, a few levels down.
func fingerprint(x any) string {
	var b strings.Builder
	look(&b, reflect.ValueOf(x), 0, map[uintptr]bool{})
	return b.String()
}

// look writes the computed looks in v to b, depth levels down, each value
// pointed at once.
func look(b *strings.Builder, v reflect.Value, depth int, seen map[uintptr]bool) {
	v, ok := pointedAt(v, seen)
	if !ok || depth > 6 {
		return
	}
	if v.Kind() == reflect.Slice {
		for i := range min(v.Len(), 50) {
			look(b, v.Index(i), depth+1, seen)
		}
	}
	if v.Kind() != reflect.Struct {
		return
	}
	if f := v.FieldByName("computedParams"); f.IsValid() {
		fmt.Fprintf(b, "%v;", f)
	}
	for i := range v.NumField() {
		switch v.Type().Field(i).Name {
		case "parent", "self", "computedParams", "definedParams":
			continue
		}
		if f := v.Field(i); f.Kind() == reflect.Pointer || f.Kind() == reflect.Interface || f.Kind() == reflect.Slice || f.Kind() == reflect.Struct {
			look(b, f, depth+1, seen)
		}
	}
}

// pointedAt returns the value v holds or points at, false if nil or seen
// before.
func pointedAt(v reflect.Value, seen map[uintptr]bool) (reflect.Value, bool) {
	for v.Kind() == reflect.Interface {
		if v.IsNil() {
			return v, false
		}
		v = v.Elem()
	}
	if v.Kind() == reflect.Pointer {
		if v.IsNil() || seen[v.Pointer()] {
			return v, false
		}
		seen[v.Pointer()] = true
		v = v.Elem()
	}
	return v, true
}

// The theme reaches a widget wherever it is held, and switching it
// reaches it again: a widget whose look follows the theme in a container
// follows it in every holder.
func TestContract_ThemeReachesItInEveryHolder(t *testing.T) {
	light := themes.GetBasicLightTheme()
	switched := func(t *testing.T, e widgetcatalog.Entry, h holder) (bool, *contract) {
		b := e.Make()
		c := show(t, b, h, nil)
		dark := fingerprint(b.Made)
		c.ui.PrimaryTheme = light
		c.drv.Frames(2)
		return fingerprint(b.Made) != dark, c
	}
	for _, e := range widgetcatalog.Entries() {
		if e.Make().Window != nil {
			continue // a window is held by the UI only
		}
		t.Run(e.String(), func(t *testing.T) {
			if themed, _ := switched(t, e, inColumn); !themed {
				t.Skip("its look doesn't follow the theme")
			}
			for _, h := range holders[1:] {
				themed, c := switched(t, e, h)
				if !themed || c.shown.GetTheme() != light {
					t.Errorf("in a %s: the theme switch didn't reach it", h.name)
				}
			}
		})
	}
}

// One click fires each of a widget's events once at most.
func TestContract_OneClickFiresEachEventOnce(t *testing.T) {
	for _, e := range widgetcatalog.Entries() {
		t.Run(e.String(), func(t *testing.T) {
			c := show(t, e.Make(), inColumn, nil)
			fired := c.count()
			c.drv.Click(center(c.shown.Rect))
			c.drv.Frames(1)
			for name, n := range fired {
				if n > 1 {
					t.Errorf("%s fired %d times", name, n)
				}
			}
		})
	}
}

// handsOutCopy reports whether get, a getter of a slice, returns a copy:
// written over, the next it returns is as the first was, of n elements.
func handsOutCopy(get reflect.Value) (n int, copied bool) {
	got := get.Call(nil)[0]
	was := reflect.AppendSlice(reflect.Zero(got.Type()), got)
	got.Clear()
	now := get.Call(nil)[0]
	if now.Len() != was.Len() {
		return was.Len(), false
	}
	for i := range was.Len() {
		if !now.Index(i).Equal(was.Index(i)) {
			return was.Len(), false
		}
	}
	return was.Len(), true
}

// What a widget hands out of its own is a copy: each slice its methods
// return, written over, leaves what they return next as it was.
func TestContract_HandsOutCopies(t *testing.T) {
	only, handed := testOnly(t), map[string]bool{}
	for _, e := range widgetcatalog.Entries() {
		t.Run(e.String(), func(t *testing.T) {
			b := e.Make()
			show(t, b, inColumn, nil)
			v := reflect.ValueOf(b.Made)
			name := v.Type().Elem().Name()
			for m, get := range v.Methods() {
				if typ := get.Type(); only.on(v.Type(), m.Name) || typ.NumIn() > 0 || typ.NumOut() != 1 || typ.Out(0).Kind() != reflect.Slice {
					continue
				}
				n, copied := handsOutCopy(get)
				handed[name+"."+m.Name] = n > 0
				if !copied {
					t.Errorf("%s returns the widget's own slice", m.Name)
				}
			}
		})
	}
	for _, m := range []string{"Container.Children", "Checklist.Items", "List.Entries", "List.ShownEntries", "Table.Rows", "Table.ShownRows", "Text.GetFocusers"} {
		if !handed[m] {
			t.Errorf("%s returned nothing to write over", m)
		}
	}
}

// A widget prefers no less room than its MinWidth and MinHeight, before
// it is first validated and after, in its UI; set in place there, they
// have it laid out at no less from its next update, or, set after the
// UI's update and measured by the game, as that frame draws; but for one
// its layout leaves out (VisibilityNone), as a toast not showing.
func TestContract_PrefersNoLessThanItsMinSize(t *testing.T) {
	for _, e := range widgetcatalog.Entries() {
		if e.Make().Shown == nil {
			continue // a window is sized by its own MinSize
		}
		t.Run(e.String(), func(t *testing.T) {
			b := e.Make()
			least := func(when string) {
				w := b.Shown.GetWidget()
				w.MinWidth, w.MinHeight = 701, 503
				if pw, ph := b.Shown.PreferredSize(); pw < 701 || ph < 503 {
					t.Errorf("%s: prefers %dx%d, less than its MinWidth and MinHeight, 701x503", when, pw, ph)
				}
			}
			least("before its first frame")
			show(t, b, inColumn, nil)
			least("in its UI")
			fresh := e.Make() // at its own size
			c := show(t, fresh, inColumn, nil)
			w := fresh.Shown.GetWidget()
			laidOut := func(when string, least img.Point) {
				if r := w.Rect; w.GetVisibility() != widget.VisibilityNone && (r.Dx() < least.X || r.Dy() < least.Y) {
					t.Errorf("%s: laid out %v, less than %v", when, r.Size(), least)
				}
			}
			_, change := changer(t, c.ui)
			w.MinWidth, w.MinHeight = 333, 222
			change(func() {})
			laidOut("set in place", img.Pt(333, 222))
			change(func() {
				w.MinWidth, w.MinHeight = 444, 333
				fresh.Shown.PreferredSize() // the game's measure
			})
			laidOut("set after the UI's update and measured", img.Pt(444, 333))
		})
	}
}

// passesThePointer are the catalog's widgets the pointer passes through to
// the game: they neither act on it nor draw a box.
var passesThePointer = map[string]bool{
	"Container": true, "Graphic": true, "Label": true, "Loading": true, "Loading/spinner": true,
	"Notifications": true, "Prompt": true, "Text": true, "Toast": true,
}

// The pointer on a widget that acts on it or draws a box counts as on the
// UI (UI.Hovered), at its corners and middle, so the game leaves it to the
// UI; on the others it reaches the game. TakesPointerAt says the same.
func TestContract_PointerOnItIsOnTheUI(t *testing.T) {
	for _, e := range widgetcatalog.Entries() {
		t.Run(e.String(), func(t *testing.T) {
			c := show(t, e.Make(), inColumn, nil)
			r := c.shown.Rect
			if passesThePointer[e.String()] {
				if r.Empty() {
					return // not shown: a toast unless sent
				}
				if onUI(t, c.ui, c.drv, center(r), c.windows()...) {
					t.Errorf("the pointer on it at %v counts as on the UI", center(r))
				}
				return
			}
			for _, p := range []img.Point{r.Min.Add(img.Pt(2, 2)), center(r), r.Max.Sub(img.Pt(3, 3))} {
				if !onUI(t, c.ui, c.drv, p, c.windows()...) {
					t.Errorf("the pointer on it at %v, in %v, reaches the game", p, r)
				}
			}
		})
	}
}
