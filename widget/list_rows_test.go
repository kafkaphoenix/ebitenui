package widget_test

import (
	"bytes"
	"image"
	"image/color"
	"strconv"
	"testing"

	eimage "github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/themes"
	"github.com/ebitenui/ebitenui/uitest"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/matryer/is"
	"golang.org/x/image/font/gofont/goregular"
)

// showList makes a list 200 by 100 pixels with its required looks and
// draws it a few frames, so its rows in view are laid out.
func showList(t *testing.T, opts ...widget.ListOpt) {
	t.Helper()
	src, err := text.NewGoTextFaceSource(bytes.NewReader(goregular.TTF))
	if err != nil {
		t.Fatal(err)
	}
	var face text.Face = &text.GoTextFace{Source: src, Size: 12}
	none := eimage.NewNineSliceColor(color.Transparent)
	l := widget.NewList(append([]widget.ListOpt{
		widget.ListOpts.ScrollContainerImage(&widget.ScrollContainerImage{Idle: none, Mask: none}),
		widget.ListOpts.SliderParams(&widget.SliderParams{TrackImage: &widget.SliderTrackImage{}, HandleImage: &widget.ButtonImage{Idle: none, Pressed: none}}),
		widget.ListOpts.EntryFontFace(&face),
		widget.ListOpts.EntryColor(&widget.ListEntryColor{
			Unselected: color.White, Selected: color.White, DisabledUnselected: color.White, DisabledSelected: color.White,
			SelectedBackground: color.Transparent, DisabledSelectedBackground: color.Transparent,
		}),
	}, opts...)...)
	l.SetLocation(image.Rect(0, 0, 200, 100))
	l.Validate()
	screen := ebiten.NewImage(200, 100)
	for range 3 {
		l.Update(&widget.UpdateObject{})
		l.Render(screen)
	}
}

// A list of ten thousand labeled entries asks only for the labels of the
// rows in view, a few, not every entry's: it keeps a screenful of rows.
func TestList_LabelsOfTheRowsInViewOnly(t *testing.T) {
	entries := make([]any, 10_000)
	for i := range entries {
		entries[i] = i
	}
	asked := map[any]bool{}
	showList(t, widget.ListOpts.Entries(entries), widget.ListOpts.EntryLabelFunc(func(e any) string {
		asked[e] = true
		return "Entry " + strconv.Itoa(entryOf[int](e))
	}))
	if len(asked) == 0 || len(asked) > 20 {
		t.Errorf("a list 100 pixels tall asked for %d labels, want those of the few rows in view", len(asked))
	}
}

// counted is an entry widget h pixels tall that counts its updates and
// draws.
type counted struct {
	widget           *widget.Widget
	h                int
	updates, renders int
}

func (c *counted) GetWidget() *widget.Widget        { return c.widget }
func (c *counted) PreferredSize() (int, int)        { return 50, c.h }
func (c *counted) SetLocation(rect image.Rectangle) { c.widget.Rect = rect }
func (c *counted) Validate()                        {}
func (c *counted) Update(_ *widget.UpdateObject)    { c.updates++ }
func (c *counted) Render(_ *ebiten.Image)           { c.renders++ }

// Entries with widgets of their own take rows as tall as their widgets,
// one under the other, and only the widgets in view are updated and drawn.
func TestList_EntryWidgetsOfTheirHeightsInViewOnly(t *testing.T) {
	entries := make([]any, 50)
	widgets := map[any]*counted{}
	for i := range entries {
		entries[i] = i
		widgets[i] = &counted{widget: widget.NewWidget(), h: 20 + 20*(i%2)} // 20 and 40 pixels, in turn
	}
	showList(t, widget.ListOpts.Entries(entries), widget.ListOpts.EntryTextPadding(&widget.Insets{}),
		widget.ListOpts.EntryWidgetFunc(func(e any) widget.PreferredSizeLocateableWidget { return widgets[e] }))

	for i := 1; i < 4; i++ {
		above, row := widgets[i-1].widget.Rect, widgets[i].widget.Rect
		if row.Min.Y != above.Max.Y || row.Dy() != widgets[i].h {
			t.Errorf("entry %d's row is %v under %v, want right under it and %d tall", i, row, above, widgets[i].h)
		}
	}
	if w := widgets[0]; w.updates == 0 || w.renders == 0 {
		t.Errorf("the first entry's widget, in view, was updated %d and drawn %d times", w.updates, w.renders)
	}
	if w := widgets[49]; w.updates != 0 || w.renders != 0 {
		t.Errorf("the last entry's widget, out of view, was updated %d and drawn %d times, want none", w.updates, w.renders)
	}
}

// A wheel notch over rows as tall as their entries' widgets moves three
// rows of their mean height.
func TestList_AWheelNotchOverEntryWidgets(t *testing.T) {
	entries := make([]any, 100)
	for i := range entries {
		entries[i] = i
	}
	l := newList(t, widget.ListOpts.Entries(entries), widget.ListOpts.EntryTextPadding(&widget.Insets{}),
		widget.ListOpts.EntryWidgetFunc(func(e any) widget.PreferredSizeLocateableWidget {
			return &counted{widget: widget.NewWidget(), h: 20 + 20*(entryOf[int](e)%2)} // 20 and 40 pixels, in turn: 30 a row
		}))
	screen := ebiten.NewImage(200, 300)
	for range 2 {
		l.Render(screen)
	}
	scrollList(l, uitest.Use(t), screen, -1, 0)
	if got := scrolled(l.ScrollContainer()); got != 90 {
		t.Errorf("the view is %d pixels down, want three rows of 30, 90", got)
	}
}

// bigFaced returns the light theme with a 40 pixel face of src for lists'
// entries and buttons' texts, or an 8 pixel one if small.
func bigFaced(src *text.GoTextFaceSource, small bool) *widget.Theme {
	theme := themes.GetBasicLightTheme()
	size := 40.0
	if small {
		size = 8
	}
	var face text.Face = &text.GoTextFace{Source: src, Size: size}
	theme.ListTheme.EntryFace, theme.ButtonTheme.TextFace = &face, &face
	return theme
}

// faceSource is the source of the dark theme's face.
func faceSource() *text.GoTextFaceSource {
	face, _ := (*themes.GetBasicDarkTheme().DefaultFace).(*text.GoTextFace)
	return face.Source
}

// A list's entry widgets take their UI's theme, made once each: a theme
// change styles the same widgets again, keeping what they hold, their rows
// as tall as they now are; an entry added later takes it too.
func TestList_EntryWidgetsTakeTheirTheme(t *testing.T) {
	is := is.New(t)
	made := map[any]*widget.Button{}
	l := widget.NewList(widget.ListOpts.Entries([]any{"a", "b"}),
		widget.ListOpts.EntryWidgetFunc(func(e any) widget.PreferredSizeLocateableWidget {
			b := widget.NewButton(widget.ButtonOpts.TextLabel(label(e)), widget.ButtonOpts.ToggleMode())
			made[e] = b
			return b
		}))
	ui, drv := column(t, l) // the dark theme's
	a := made["a"]
	is.Equal(a.ImageShown(), ui.PrimaryTheme.ButtonTheme.Image.Idle)
	a.SetState(widget.Checked)
	top, bottom := l.Rows().RowSpan(0)
	small := bottom - top

	big := bigFaced(faceSource(), false)
	ui.PrimaryTheme = big
	drv.Frames(1)
	is.Equal(len(made), 2)
	is.True(made["a"] == a)                                 // the same widget
	is.Equal(a.State(), widget.Checked)                     // holding its state
	is.Equal(a.ImageShown(), big.ButtonTheme.Image.Pressed) // in the new theme
	top, bottom = l.Rows().RowSpan(0)
	is.True(bottom-top > small+15) // its row as tall as its larger text

	l.SetEntries([]any{"a", "b", "c"})
	drv.Frames(1)
	is.Equal(made["c"].ImageShown(), big.ButtonTheme.Image.Idle) // added, in the theme
}

// A labeled list's rows take a new theme's face, as tall and as wide as
// its labels are in it, larger or smaller, measuring every label or those
// shown.
func TestList_LabelsTakeANewTheme(t *testing.T) {
	for name, opts := range map[string][]widget.ListOpt{"shown": nil, "every label": {widget.ListOpts.MeasureLabels()}} {
		t.Run(name, func(t *testing.T) {
			is := is.New(t)
			l := widget.NewList(append(opts, widget.ListOpts.Entries([]any{"a", "a longer label"}), widget.ListOpts.EntryLabelFunc(label))...)
			ui, drv := column(t, l)
			size := func() (w, h int) {
				top, bottom := l.Rows().RowSpan(0)
				w, _ = l.Rows().PreferredSize()
				return w, bottom - top
			}
			w0, h0 := size()

			ui.PrimaryTheme = bigFaced(faceSource(), false)
			drv.Frames(1)
			w1, h1 := size()
			is.True(h1 > h0+15 && w1 > w0) // larger
			is.True(l.Rows().Labels()[0].Text().ComputedParams().Face == ui.PrimaryTheme.ListTheme.EntryFace)

			ui.PrimaryTheme = bigFaced(faceSource(), true)
			drv.Frames(1)
			w2, h2 := size()
			is.True(h2 < h0 && w2 < w0) // smaller
		})
	}
}

// A list of EntryRows makes its rows again in a new theme; the rows it
// dropped pass their events on no more.
func TestList_RowsDroppedPassNothingOn(t *testing.T) {
	is := is.New(t)
	var rows []*widget.Container
	l := widget.NewList(widget.ListOpts.Entries([]any{"a"}),
		widget.ListOpts.EntryRows(func() widget.PreferredSizeLocateableWidget {
			w, _ := heldWidget()
			rows = append(rows, w)
			return w
		}, func(widget.PreferredSizeLocateableWidget, any) {}))
	ui, drv := column(t, l)
	drv.Frames(1)
	old := len(rows)
	ui.PrimaryTheme = themes.GetBasicLightTheme()
	drv.Frames(2)
	is.True(len(rows) > old) // made again
	passed := 0
	ui.Container.GetWidget().ContextMenuEvent.AddHandler(func(any) { passed++ })
	first := rows[0].GetWidget()
	first.FireContextMenuEvent(first, center(first.Rect))
	drv.Frames(1)
	is.Equal(passed, 0)
}

// countedValidations is an entry widget counting its validations.
type countedValidations struct {
	*widget.Container
	n int
}

func (c *countedValidations) Validate() {
	c.n++
	c.Container.Validate()
}

// An entry added to a list shown is validated as it is made, before it is
// measured: the list validates no more until its theme changes.
func TestList_EntryAddedValidated(t *testing.T) {
	is := is.New(t)
	made := map[any]*countedValidations{}
	l := widget.NewList(widget.ListOpts.Entries([]any{"a"}),
		widget.ListOpts.EntryWidgetFunc(func(e any) widget.PreferredSizeLocateableWidget {
			made[e] = &countedValidations{Container: widget.NewContainer(widget.ContainerOpts.WidgetOpts(widget.Opts.MinSize(40, 20)))}
			return made[e]
		}))
	_, drv := column(t, l)
	is.Equal(made["a"].n, 1) // validated once, with the list
	l.SetEntries([]any{"a", "b"})
	is.Equal(made["b"].n, 1) // as it is made
	drv.Frames(1)
	is.Equal(made["a"].n, 1)
}

// A list dragged to scroll shows no row pressed nor hovered: neither the
// row pressed nor those the drag moves past where the press was. Let go,
// the row under the pointer shows hovered again.
func TestList_DragToScrollShowsNoPressNorHover(t *testing.T) {
	is := is.New(t)
	entries := make([]any, 50)
	for i := range entries {
		entries[i] = "Row " + strconv.Itoa(i+1)
	}
	l := widget.NewList(widget.ListOpts.Entries(entries), widget.ListOpts.DragToScroll(),
		widget.ListOpts.EntryLabelFunc(label),
		widget.ListOpts.ContainerOpts(widget.ContainerOpts.WidgetOpts(widget.Opts.LayoutData(widget.RowLayoutData{MaxHeight: 220}))))
	_, drv := column(t, l)
	rows := l.Rows()
	idle := rows.Background(49)
	at := rows.RowRect(3).Min.Add(image.Pt(20, 5))
	drv.Cursor = at
	drv.Frames(2)
	hover := rows.Background(3)
	is.True(hover != idle)
	drv.Press(at)
	is.True(rows.Background(3) != idle && rows.Background(3) != hover) // pressed
	// Past the drag's threshold, it took the press.
	for dy := 16; dy <= 64; dy += 8 {
		drv.Cursor = at.Sub(image.Pt(0, dy))
		drv.Frames(1)
		for i := range entries {
			is.Equal([3]any{dy, i, rows.Background(i)}, [3]any{dy, i, idle})
		}
	}
	drv.Release()
	drv.Frames(1)
	under := -1
	for i := range entries {
		if drv.Cursor.In(rows.RowRect(i)) {
			under = i
		}
	}
	is.True(under >= 0)
	is.Equal(rows.Background(under), hover)
	is.Equal(l.SelectedEntry(), nil) // the drag chose nothing
}
