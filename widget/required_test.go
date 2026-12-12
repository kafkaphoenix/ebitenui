package widget_test

import (
	"image/color"
	"testing"

	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
)

// A widget missing a part it needs, given neither by its options nor by a
// theme, says which as it is validated, or as the part is given, rather
// than failing later as it draws; in a UI, as the UI first runs.
func TestWidgets_NameTheMissingPart(t *testing.T) {
	ns := newNineSliceEmpty(t)
	face := loadFont(t)
	box := &widget.CheckboxImage{Checked: ns, Unchecked: ns}
	idle := &widget.ButtonTextColor{Idle: color.White}
	images := widget.ButtonOpts.Image(&widget.ButtonImage{Idle: ns, Pressed: ns})
	tab := widget.NewTabBookTab(widget.TabBookTabOpts.Label("a"))
	tabs := widget.TabBookOpts.Tabs(tab)
	for _, c := range []struct {
		name string
		make func()
		want string
	}{
		{"button", func() { widget.NewButton().Validate() }, "Button: Image is required."},
		{"button idle", func() { widget.NewButton(widget.ButtonOpts.Image(&widget.ButtonImage{Pressed: ns})).Validate() }, "Button: Image.Idle is required."},
		{"button pressed", func() { widget.NewButton(widget.ButtonOpts.Image(&widget.ButtonImage{Idle: ns})).Validate() }, "Button: Image.Pressed is required."},
		{"button face", func() { widget.NewButton(images, widget.ButtonOpts.TextLabel("x")).Validate() }, "Button: TextFace is required if TextLabel is set."},
		{"button color", func() {
			widget.NewButton(images, widget.ButtonOpts.TextLabel("x"), widget.ButtonOpts.TextFace(face)).Validate()
		},
			"Button: TextColor is required if TextLabel is set."},
		{"button color idle", func() {
			widget.NewButton(images, widget.ButtonOpts.TextLabel("x"), widget.ButtonOpts.TextFace(face), widget.ButtonOpts.TextColor(&widget.ButtonTextColor{})).Validate()
		}, "Button: TextColor.Idle is required if TextLabel is set."},
		{"button graphic idle", func() {
			widget.NewButton(images, widget.ButtonOpts.Graphic(&widget.GraphicImage{Hover: ebiten.NewImage(4, 4)})).Validate()
		},
			"Button: GraphicImage.Idle is required if GraphicImage is set."},
		{"button set image", func() {
			b := widget.NewButton(images)
			b.Validate()
			b.SetImage(&widget.ButtonImage{Idle: ns})
		}, "Button: Image.Pressed is required."},
		{"checkbox", func() { widget.NewCheckbox().Validate() }, "Checkbox: Image.Checked is required."},
		{"checkbox unchecked", func() { widget.NewCheckbox(widget.CheckboxOpts.Image(&widget.CheckboxImage{Checked: ns})).Validate() },
			"Checkbox: Image.Unchecked is required."},
		{"checkbox greyed", func() { widget.NewCheckbox(widget.CheckboxOpts.Image(box), widget.CheckboxOpts.TriState()).Validate() },
			"Checkbox: Image.Greyed is required if this is a tristate checkbox."},
		{"checkbox greyed of two", func() {
			widget.NewCheckbox(widget.CheckboxOpts.Image(box), widget.CheckboxOpts.InitialState(widget.Greyed)).Validate()
		},
			"Checkbox: non-tri state Checkbox cannot be in greyed state."},
		{"checkbox set greyed", func() { widget.NewCheckbox(widget.CheckboxOpts.Image(box)).SetState(widget.Greyed) },
			"Checkbox: only a tri-state checkbox can be Greyed."},
		{"checklist", func() { widget.NewChecklist().Validate() }, "Checklist: Face is required."},
		{"combo", func() { widget.NewComboButton().Validate() }, "ComboButton: Content is required."},
		{"combo in a UI", func() { column(t, widget.NewComboButton()) }, "ComboButton: Content is required."},
		{"combo button", func() { widget.NewComboButton(widget.ComboButtonOpts.Content(widget.NewContainer())).Validate() },
			"ComboButton: ButtonOpts are required."},
		{"container", func() { widget.NewContainer().AddChild(nil) }, "Container: cannot add a nil child."},
		{"drag and drop", func() { widget.NewDragAndDrop().Validate() }, "DragAndDrop: ContentsCreator is required."},
		{"graphic", func() { widget.NewGraphic().Validate() }, "Graphic: one of Image, ImageNineSlice, Images or GIF is required."},
		{"graphic of two", func() {
			widget.NewGraphic(widget.GraphicOpts.Image(ebiten.NewImage(1, 1)), widget.GraphicOpts.ImageNineSlice(ns)).Validate()
		}, "Graphic: only one of Image, ImageNineSlice, Images or GIF can be given."},
		{"label", func() { widget.NewLabel().Validate() }, "Label: LabelColor is required."},
		{"label idle", func() { widget.NewLabel(widget.LabelOpts.Text("a", nil, &widget.LabelColor{})).Validate() }, "Label: LabelColor.Idle is required."},
		{"label face", func() {
			widget.NewLabel(widget.LabelOpts.Text("a", nil, &widget.LabelColor{Idle: color.White})).Validate()
		},
			"Label: Font Face is required."},
		{"list", func() { widget.NewList().Validate() }, "List: EntryFontFace is required."},
		{"list color", func() { widget.NewList(widget.ListOpts.EntryFontFace(face)).Validate() }, "List: EntryColor is required."},
		{"list label", func() {
			widget.NewList(widget.ListOpts.EntryFontFace(face), widget.ListOpts.EntryColor(clearColors())).Validate()
		},
			"List: EntryLabelFunc is required."},
		{"loading tips", func() { widget.NewLoading(widget.LoadingOpts.Tips([]string{"a"}, 0)).Validate() }, "Loading: TipFace is required for tips."},
		{"panel", func() { widget.NewPanel().Validate() }, "Panel: BackgroundImage is required."},
		{"progress bar", func() { widget.NewProgressBar().Validate() }, "ProgressBar: TrackImage is required."},
		{"progress bar idle", func() {
			widget.NewProgressBar(widget.ProgressBarOpts.TrackImage(&widget.ProgressBarImage{})).Validate()
		},
			"ProgressBar: TrackImage.Idle is required."},
		{"scroll container", func() { widget.NewScrollContainer().Validate() }, "ScrollContainer: Content is required."},
		{"scroll container in a UI", func() { column(t, widget.NewScrollContainer()) }, "ScrollContainer: Content is required."},
		{"scroll pane", func() { widget.NewScrollPane().Validate() }, "ScrollPane: Content is required."},
		{"scroll pane in a UI", func() { column(t, widget.NewScrollPane()) }, "ScrollPane: Content is required."},
		{"scroll container image", func() {
			widget.NewScrollContainer(widget.ScrollContainerOpts.Content(widget.NewContainer())).Validate()
		},
			"ScrollContainer: Image is required, given or in the theme's lists."},
		{"scroll container idle", func() {
			widget.NewScrollContainer(widget.ScrollContainerOpts.Content(widget.NewContainer()), widget.ScrollContainerOpts.Image(&widget.ScrollContainerImage{})).Validate()
		}, "ScrollContainer: Image.Idle is required."},
		{"scroll container mask", func() {
			widget.NewScrollContainer(widget.ScrollContainerOpts.Content(widget.NewContainer()), widget.ScrollContainerOpts.Image(&widget.ScrollContainerImage{Idle: ns})).Validate()
		}, "ScrollContainer: Image.Mask is required."},
		{"select combo", func() { widget.NewSelectComboButton().Validate() }, "SelectComboButton: EntryLabelFunc is required."},
		{"tab book", func() { widget.NewTabBook().Validate() }, "TabBook: At least one tab is required."},
		{"tab book text", func() { widget.NewTabBook(tabs).Validate() }, "TabBook: TabButtonText Color.Idle is required."},
		{"tab book text idle", func() {
			widget.NewTabBook(tabs, widget.TabBookOpts.TabButtonText(nil, &widget.ButtonTextColor{})).Validate()
		},
			"TabBook: TabButtonText Color.Idle is required."},
		{"tab book face", func() { widget.NewTabBook(tabs, widget.TabBookOpts.TabButtonText(nil, idle)).Validate() },
			"TabBook: TabButtonText Font Face is required."},
		{"tab book image", func() { widget.NewTabBook(tabs, widget.TabBookOpts.TabButtonText(face, idle)).Validate() },
			"TabBook: TabButtonImage is required."},
		{"tab book image idle", func() {
			widget.NewTabBook(tabs, widget.TabBookOpts.TabButtonText(face, idle), widget.TabBookOpts.TabButtonImage(&widget.ButtonImage{})).Validate()
		}, "TabBook: TabButtonImage.Idle is required."},
		{"tab book image pressed", func() {
			widget.NewTabBook(tabs, widget.TabBookOpts.TabButtonText(face, idle), widget.TabBookOpts.TabButtonImage(&widget.ButtonImage{Idle: ns})).Validate()
		}, "TabBook: TabButtonImage.Pressed is required."},
		{"table", func() { widget.NewTable().Validate() }, "Table: Face is required."},
		{"text", func() { widget.NewText().Validate() }, "Text: Color is required."},
		{"text face", func() { widget.NewText(widget.TextOpts.TextColor(color.White)).Validate() }, "Text: Face is required."},
		{"text area", func() { widget.NewTextArea().Validate() }, "TextArea: FontColor is required."},
		{"text area face", func() { widget.NewTextArea(widget.TextAreaOpts.FontColor(color.White)).Validate() }, "TextArea: FontFace is required."},
		{"text input", func() { widget.NewTextInput().Validate() }, "TextInput: Font Face is required."},
		{"text input color", func() { widget.NewTextInput(widget.TextInputOpts.Face(face)).Validate() }, "TextInput: Color.Idle is required."},
		{"tooltip", func() { widget.NewToolTip().Validate() }, "ToolTip: Contents is required."},
		{"long press", func() { widget.NewWidget(widget.WidgetOpts.LongPressDuration(0)) }, "Widget: LongPressDuration must be positive."},
		{"window", func() { widget.NewWindow().Validate() }, "Window: Contents is required."},
	} {
		if got := try(c.make); got != c.want {
			t.Errorf("%s: panicked with %v, want %q", c.name, got, c.want)
		}
	}
}
