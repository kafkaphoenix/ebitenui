// Package widgetcatalog builds every widget of the widget package with
// only its required options, its look left to the theme, for the tests
// that check every widget: the contract tests and the allocation table.
// A widget added to the package without an entry, or an allocation case,
// fails their coverage tests (Missing).
package widgetcatalog

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"image"
	"image/color"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
)

// Built is what an entry makes.
type Built struct {
	// Made is what NewX made, whose events and methods the tests check.
	Made any
	// Shown goes in a container; nil for a window.
	Shown widget.PreferredSizeLocateableWidget
	// Window opens in a UI, for a window or a dialog.
	Window *widget.Window
}

// Entry is a widget of the package, built anew by each call of Make.
type Entry struct {
	Widget string // X, for NewX
	Name   string // the variant, when the widget has more than one
	Make   func() Built
}

// String names the entry: its widget, and its variant if it has one.
func (e Entry) String() string {
	if e.Name == "" {
		return e.Widget
	}
	return e.Widget + "/" + e.Name
}

// shown is a Built of a widget that goes in a container.
func shown[W widget.PreferredSizeLocateableWidget](w W) Built { return Built{Made: w, Shown: w} }

// Entries returns every widget of the package, one entry for each, and for
// variants that work differently (a spinner, a square picker).
func Entries() []Entry {
	return []Entry{
		{Widget: "Button", Make: func() Built { return shown(widget.NewButton(widget.ButtonOpts.TextLabel("Play"))) }},
		{Widget: "Canvas", Make: func() Built {
			return shown(widget.NewCanvas(widget.CanvasOpts.Size(100, 60), widget.CanvasOpts.DrawFunc(func(*ebiten.Image, image.Rectangle) {})))
		}},
		{Widget: "Carousel", Make: func() Built { return shown(widget.NewCarousel(widget.CarouselOpts.Pages(Lines("Page", 3)...))) }},
		{Widget: "Checkbox", Make: func() Built { return shown(widget.NewCheckbox(widget.CheckboxOpts.TextLabel("Music"))) }},
		{Widget: "Checklist", Make: func() Built {
			items := make([]widget.ChecklistItem, 3)
			for i := range items {
				items[i] = widget.ChecklistItem{Label: fmt.Sprintf("Step %d", i), Tickable: true}
			}
			return shown(widget.NewChecklist(widget.ChecklistOpts.Items(items...), widget.ChecklistOpts.Title("Steps")))
		}},
		{Widget: "ColorPicker", Make: func() Built { return shown(widget.NewColorPicker()) }},
		{Widget: "ColorPicker", Name: "square and swatches", Make: func() Built {
			return shown(widget.NewColorPicker(widget.ColorPickerOpts.Square(), widget.ColorPickerOpts.Swatches(24, color.Black, color.White)))
		}},
		{Widget: "ComboButton", Make: func() Built {
			return shown(widget.NewComboButton(widget.ComboButtonOpts.ButtonOpts(widget.ButtonOpts.TextLabel("Open")),
				widget.ComboButtonOpts.Content(Column(widget.NewCheckbox(widget.CheckboxOpts.TextLabel("In stock"))))))
		}},
		{Widget: "Container", Make: func() Built { return shown(Column(Lines("Line", 2)...)) }},
		{Widget: "FlipBook", Make: func() Built {
			f := widget.NewFlipBook()
			f.SetPage(Column(widget.NewButton(widget.ButtonOpts.TextLabel("On the page"))))
			return shown(f)
		}},
		{Widget: "Graphic", Make: func() Built {
			img := ebiten.NewImage(16, 16)
			img.Fill(color.White)
			return shown(widget.NewGraphic(widget.GraphicOpts.Image(img)))
		}},
		{Widget: "Knob", Make: func() Built { return shown(widget.NewKnob(widget.KnobOpts.InitialCurrent(50))) }},
		{Widget: "Label", Make: func() Built { return shown(widget.NewLabel(widget.LabelOpts.LabelText("Volume"))) }},
		{Widget: "List", Make: func() Built {
			return shown(widget.NewList(widget.ListOpts.Entries(Strings("Entry", 20)), widget.ListOpts.EntryLabelFunc(Label),
				widget.ListOpts.ContainerOpts(widget.ContainerOpts.WidgetOpts(widget.Opts.MinSize(150, 100)))))
		}},
		{Widget: "ListComboButton", Make: func() Built {
			return shown(widget.NewListComboButton(widget.ListComboButtonOpts.Entries(Strings("Entry", 5)),
				widget.ListComboButtonOpts.EntryLabelFunc(Label, Label)))
		}},
		{Widget: "Loading", Make: func() Built {
			return shown(widget.NewLoading(widget.LoadingOpts.WidgetOpts(widget.Opts.MinSize(150, 8))))
		}},
		{Widget: "Loading", Name: "spinner", Make: func() Built { return shown(widget.NewLoading(widget.LoadingOpts.Spinner())) }},
		{Widget: "Notifications", Make: func() Built { return shown(widget.NewNotifications()) }},
		{Widget: "Panel", Make: func() Built {
			p := widget.NewPanel(widget.ContainerOpts.Layout(widget.NewRowLayout()))
			p.AddChild(widget.NewButton(widget.ButtonOpts.TextLabel("Inside")))
			return shown(p)
		}},
		{Widget: "ProgressBar", Make: func() Built {
			return shown(widget.NewProgressBar(widget.ProgressBarOpts.Values(0, 100, 40), widget.ProgressBarOpts.Marks(25, 50),
				widget.ProgressBarOpts.Label(widget.ProgressBarPercent), widget.ProgressBarOpts.WidgetOpts(widget.Opts.MinSize(150, 20))))
		}},
		{Widget: "Prompt", Make: func() Built {
			return shown(widget.NewPrompt(widget.PromptOpts.Text("Open"), widget.PromptOpts.Key(ebiten.KeyF, ""),
				widget.PromptOpts.Hold(time.Second)))
		}},
		{Widget: "ScrollContainer", Make: func() Built {
			return shown(widget.NewScrollContainer(widget.ScrollContainerOpts.Content(Column(Lines("Line", 20)...)),
				widget.ScrollContainerOpts.WidgetOpts(widget.Opts.MinSize(150, 80))))
		}},
		{Widget: "ScrollPane", Make: func() Built {
			return shown(widget.NewScrollPane(widget.ScrollPaneOpts.Content(Column(Lines("Line", 20)...)), widget.ScrollPaneOpts.MaxHeight(80)))
		}},
		{Widget: "SearchBar", Make: func() Built { return shown(widget.NewSearchBar()) }},
		{Widget: "SelectComboButton", Make: func() Built {
			return shown(widget.NewSelectComboButton(widget.SelectComboButtonOpts.EntryLabelFunc(Label),
				widget.SelectComboButtonOpts.ComboButtonOpts(widget.ComboButtonOpts.ButtonOpts(widget.ButtonOpts.TextLabel("Pick")),
					widget.ComboButtonOpts.Content(Column(widget.NewButton(widget.ButtonOpts.TextLabel("Small")))))))
		}},
		{Widget: "Slider", Make: func() Built {
			return shown(widget.NewSlider(widget.SliderOpts.MinMax(0, 100), widget.SliderOpts.InitialCurrent(50),
				widget.SliderOpts.WidgetOpts(widget.Opts.MinSize(150, 20))))
		}},
		{Widget: "TabBook", Make: func() Built {
			tab := func(name string) *widget.TabBookTab {
				t := widget.NewTabBookTab(widget.TabBookTabOpts.Label(name),
					widget.TabBookTabOpts.ContainerOpts(widget.ContainerOpts.Layout(widget.NewRowLayout())))
				t.AddChild(widget.NewButton(widget.ButtonOpts.TextLabel(name + "'s button")))
				return t
			}
			return shown(widget.NewTabBook(widget.TabBookOpts.Tabs(tab("One"), tab("Two"))))
		}},
		{Widget: "Table", Make: func() Built {
			rows := make([]any, 20)
			for i := range rows {
				rows[i] = i
			}
			return shown(widget.NewTable(widget.TableOpts.Rows(rows), widget.TableOpts.WidgetOpts(widget.Opts.MinSize(200, 100)),
				widget.TableOpts.Columns(widget.TableColumn{Header: "Rank", Text: func(r any) string { return strconv.Itoa(rank(r)) },
					Compare: func(a, b any) int { return rank(a) - rank(b) }})))
		}},
		{Widget: "Text", Make: func() Built { return shown(Line("Hello")) }},
		{Widget: "Text", Name: "links", Make: func() Built {
			return shown(widget.NewText(widget.TextOpts.TextLabel("[link=a]The map, [/link][link=b]the log[/link]"), widget.TextOpts.ProcessBBCode(true)))
		}},
		{Widget: "TextArea", Make: func() Built {
			return shown(widget.NewTextArea(widget.TextAreaOpts.Text(strings.Repeat("A line\n", 20)),
				widget.TextAreaOpts.ContainerOpts(widget.ContainerOpts.WidgetOpts(widget.Opts.MinSize(150, 80)))))
		}},
		{Widget: "TextInput", Make: func() Built {
			return shown(widget.NewTextInput(widget.TextInputOpts.WidgetOpts(widget.Opts.MinSize(150, 30))))
		}},
		{Widget: "Toast", Make: func() Built { return shown(widget.NewToast(widget.ToastOpts.Dismissible())) }},
		{Widget: "ToolTip", Make: func() Built {
			tip := widget.NewToolTip(widget.ToolTipOpts.Content(Column(Line("A tip"))))
			return Built{Made: tip, Shown: widget.NewButton(widget.ButtonOpts.TextLabel("Hover me"), widget.ButtonOpts.WidgetOpts(widget.Opts.ToolTip(tip)))}
		}},
		{Widget: "Window", Make: func() Built {
			w := widget.NewWindow(widget.WindowOpts.Contents(Column(widget.NewButton(widget.ButtonOpts.TextLabel("Inside")))),
				widget.WindowOpts.Title("Inventory"), widget.WindowOpts.CloseButton(), widget.WindowOpts.Draggable(),
				widget.WindowOpts.Location(image.Rect(300, 20, 500, 160)))
			return Built{Made: w, Window: w}
		}},
		{Widget: "Dialog", Make: func() Built {
			d := widget.NewDialog(widget.DialogOpts.Title("Quit?"), widget.DialogOpts.Message("Unsaved progress is lost."),
				widget.DialogOpts.Choices("Quit", "Stay"))
			return Built{Made: d, Window: d.Window()}
		}},
		{Widget: "OnScreenKeyboard", Make: func() Built {
			k := widget.NewOnScreenKeyboard()
			return Built{Made: k, Shown: k.GetContainer()}
		}},
		{Widget: "RadioGroup", Make: func() Built {
			a, b := widget.NewCheckbox(widget.CheckboxOpts.TextLabel("Easy")), widget.NewCheckbox(widget.CheckboxOpts.TextLabel("Hard"))
			return Built{Made: widget.NewRadioGroup(widget.RadioGroupOpts.Elements(a, b)), Shown: Column(a, b)}
		}},
		{Widget: "DragAndDrop", Make: func() Built {
			d := widget.NewDragAndDrop(widget.DragAndDropOpts.ContentsCreator(contents{Column(Line("Dragged"))}))
			return Built{Made: d, Shown: widget.NewContainer(widget.ContainerOpts.WidgetOpts(widget.Opts.MinSize(100, 40),
				widget.Opts.EnableDragAndDrop(d)))}
		}},
	}
}

// NotWidgets are the types a New function of the package makes that need
// no entry, or allocation case, of their own, and why.
func NotWidgets() map[string]string {
	return map[string]string{
		"AnchorLayout":  "a layout: every container lays out with one",
		"GridLayout":    "a layout, in the widgets that use it",
		"RowLayout":     "a layout, in the entries' columns",
		"StackedLayout": "a layout, in the widgets that use it",
		"Insets":        "a value",
		"Widget":        "the part of every widget",
		"Caret":         "a text input's part",
		"TabBookTab":    "a tab book's part",
	}
}

// contents gives the same contents to every drag.
type contents struct{ c *widget.Container }

func (c contents) Create(widget.HasWidget) (*widget.Container, any) { return c.c, nil }

// DragContents gives c to every drag.
func DragContents(c *widget.Container) widget.DragContentsCreator { return contents{c} }

// Column returns a container laying children out one under the other.
func Column(children ...widget.PreferredSizeLocateableWidget) *widget.Container {
	c := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout(widget.RowLayoutOpts.Direction(widget.DirectionVertical))))
	c.AddChild(children...)
	return c
}

// Line returns a text showing s.
func Line(s string) *widget.Text { return widget.NewText(widget.TextOpts.TextLabel(s)) }

// Lines returns n texts, "prefix 0" and on.
func Lines(prefix string, n int) []widget.PreferredSizeLocateableWidget {
	out := make([]widget.PreferredSizeLocateableWidget, n)
	for i := range out {
		out[i] = Line(fmt.Sprintf("%s %d", prefix, i))
	}
	return out
}

// Strings returns n entries, "prefix 0" and on.
func Strings(prefix string, n int) []any {
	out := make([]any, n)
	for i := range out {
		out[i] = fmt.Sprintf("%s %d", prefix, i)
	}
	return out
}

// Label is the label of an entry that is a string: the string.
func Label(e any) string {
	s, _ := e.(string)
	return s
}

// rank is a table row that is an int: the int.
func rank(r any) int {
	n, _ := r.(int)
	return n
}

// MadeTypes returns the exported types that the New functions of the
// package in dir make: NewX returning one pointer to X.
func MadeTypes(dir string) (map[string]bool, error) {
	files, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("the package's files: %w", err)
	}
	made := map[string]bool{}
	fset := token.NewFileSet()
	for _, fi := range files {
		if !strings.HasSuffix(fi.Name(), ".go") || strings.HasSuffix(fi.Name(), "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, filepath.Join(dir, fi.Name()), nil, 0)
		if err != nil {
			return nil, fmt.Errorf("parsing %s: %w", fi.Name(), err)
		}
		for _, d := range f.Decls {
			if name, ok := madeBy(d); ok {
				made[name] = true
			}
		}
	}
	return made, nil
}

// madeBy reports the exported type that d makes, when d is a function NewX
// returning one pointer to it.
func madeBy(d ast.Decl) (string, bool) {
	fn, ok := d.(*ast.FuncDecl)
	if !ok || fn.Recv != nil || !strings.HasPrefix(fn.Name.Name, "New") || fn.Type.Results == nil || len(fn.Type.Results.List) != 1 {
		return "", false
	}
	star, ok := fn.Type.Results.List[0].Type.(*ast.StarExpr)
	if !ok {
		return "", false
	}
	id, ok := star.X.(*ast.Ident)
	if !ok || !id.IsExported() {
		return "", false
	}
	return id.Name, true
}

// Missing returns the types made in dir that are neither covered nor
// given a reason in NotWidgets, and the names in either that nothing
// makes or that have both; both sorted.
func Missing(dir string, covered map[string]bool) (missing, stale []string, err error) {
	made, err := MadeTypes(dir)
	if err != nil {
		return nil, nil, err
	}
	not := NotWidgets()
	for name := range made {
		if !covered[name] && not[name] == "" {
			missing = append(missing, name)
		}
	}
	for name := range covered {
		if !made[name] {
			stale = append(stale, name)
		}
	}
	for name := range not {
		if !made[name] || covered[name] {
			stale = append(stale, name)
		}
	}
	slices.Sort(missing)
	slices.Sort(stale)
	return missing, stale, nil
}

// Widgets returns the widgets the entries cover.
func Widgets() map[string]bool {
	covered := map[string]bool{}
	for _, e := range Entries() {
		covered[e.Widget] = true
	}
	return covered
}
