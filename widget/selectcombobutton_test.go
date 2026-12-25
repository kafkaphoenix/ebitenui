package widget_test

import (
	"image/color"
	"testing"

	"github.com/ebitenui/ebitenui/themes"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/matryer/is"
)

func TestSelectComboButton_SetSelectedEntry(t *testing.T) {
	is := is.New(t)

	var eventArgs *widget.SelectComboButtonEntrySelectedEventArgs
	numEvents := 0

	b := newSelectComboButton(t,
		widget.SelectComboButtonOpts.EntrySelectedHandler(func(args *widget.SelectComboButtonEntrySelectedEventArgs) {
			eventArgs = args
			numEvents++
		}))

	entry := "foo"
	b.SetSelectedEntry(entry)
	b.GetWidget().Queue().Run()

	is.Equal(b.SelectedEntry(), entry)
	is.Equal(eventArgs.Entry, entry)
	is.Equal(b.Label(), "label foo")

	b.SetSelectedEntry(entry)
	b.GetWidget().Queue().Run()

	is.Equal(numEvents, 1)

	entry2 := "bar"
	b.SetSelectedEntry(entry2)
	b.GetWidget().Queue().Run()

	is.Equal(eventArgs.PreviousEntry, entry)
}

func TestSelectComboButton_ContentVisible_Click(t *testing.T) {
	is := is.New(t)

	b := newSelectComboButton(t)
	_, drv := column(t, b)

	drv.ClickIn(b.GetWidget().Rect)
	is.True(b.ContentVisible())

	drv.ClickIn(b.GetWidget().Rect)
	is.True(!b.ContentVisible())
}

func TestSelectComboButton_ContentVisible_Programmatic(t *testing.T) {
	is := is.New(t)

	b := newSelectComboButton(t)

	b.SetContentVisible(true)
	b.GetWidget().Queue().Run()

	is.True(b.ContentVisible())

	b.SetContentVisible(false)
	b.GetWidget().Queue().Run()

	is.True(!b.ContentVisible())
}

func newSelectComboButton(t *testing.T, opts ...widget.SelectComboButtonOpt) *widget.SelectComboButton {
	t.Helper()

	b := widget.NewSelectComboButton(append(opts,
		widget.SelectComboButtonOpts.ComboButtonOpts(
			widget.ComboButtonOpts.ButtonOpts(
				widget.ButtonOpts.Image(&widget.ButtonImage{
					Idle:    newNineSliceEmpty(),
					Pressed: newNineSliceEmpty(),
				}),
				widget.ButtonOpts.TextAndImage("", loadFont(t), &widget.GraphicImage{
					Idle:     ebiten.NewImage(1, 1),
					Disabled: ebiten.NewImage(1, 1),
				}, &widget.ButtonTextColor{
					Idle:     color.Transparent,
					Disabled: color.Transparent,
				}),
			),
			widget.ComboButtonOpts.Content(newButton()),
		),
		widget.SelectComboButtonOpts.EntryLabelFunc(func(e any) string {
			result, _ := e.(string)
			return "label " + result
		}),
	)...)

	b.GetWidget().Queue().Run()
	render(b)
	return b
}

// A label set (SetLabel) shows on the button, the entry staying selected,
// until an entry is selected again.
func TestSelectComboButton_SetLabel(t *testing.T) {
	is := is.New(t)
	b := newSelectComboButton(t)
	b.SetSelectedEntry("foo")
	b.SetLabel("Pick one")
	is.Equal(b.Label(), "Pick one")
	is.Equal(b.SelectedEntry(), "foo")
	b.SetSelectedEntry("bar")
	is.Equal(b.Label(), "label bar")
}

// An entry set before the button's first frame, and one set after, shows
// on its button, and stays there as the theme switches.
func TestSelectComboButton_EntryLabelKept(t *testing.T) {
	is := is.New(t)

	b := widget.NewSelectComboButton(
		widget.SelectComboButtonOpts.ComboButtonOpts(widget.ComboButtonOpts.ButtonOpts(widget.ButtonOpts.TextLabel("Choose")),
			widget.ComboButtonOpts.Content(widget.NewContainer())),
		widget.SelectComboButtonOpts.EntryLabelFunc(func(e any) string { return "Color: " + label(e) }))
	b.SetSelectedEntry("Teal") // before its first frame
	is.Equal(b.Label(), "Color: Teal")
	ui, drv := column(t, b)
	is.Equal(b.Label(), "Color: Teal")

	b.SetSelectedEntry("Red")
	ui.PrimaryTheme = themes.GetBasicLightTheme()
	drv.Frames(2)
	is.Equal(b.Label(), "Color: Red")
}
