package main

import (
	"fmt"
	"image/color"

	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

// swatch is a color to choose: the select combo button's entry.
type swatch struct {
	name  string
	color color.NRGBA
}

// choicePage shows a select combo button: its content offers choices, the
// game sets the one chosen, which the button shows, and a text tells of
// the change.
func choicePage(buttonImage *widget.ButtonImage, face *text.Face) *widget.Container {
	c := column()
	c.AddChild(widget.NewText(widget.TextOpts.Text("A select combo button shows the choice", face, color.White)))
	told := widget.NewText(widget.TextOpts.Text("Chosen: none yet", face, color.White))

	var sel *widget.SelectComboButton
	grid := widget.NewPanel(widget.ContainerOpts.Layout(widget.NewGridLayout(
		widget.GridLayoutOpts.Columns(3),
		widget.GridLayoutOpts.DefaultStretch(true, false),
		widget.GridLayoutOpts.Spacing(6, 6),
		widget.GridLayoutOpts.Padding(widget.NewInsetsSimple(10)),
	)))
	for _, s := range []swatch{
		{"Red", color.NRGBA{190, 60, 60, 255}}, {"Green", color.NRGBA{60, 150, 80, 255}}, {"Blue", color.NRGBA{60, 90, 190, 255}},
		{"Amber", color.NRGBA{200, 140, 40, 255}}, {"Teal", color.NRGBA{40, 150, 150, 255}}, {"Violet", color.NRGBA{130, 70, 180, 255}},
	} {
		grid.AddChild(widget.NewButton(
			widget.ButtonOpts.Image(&widget.ButtonImage{
				Idle:    image.NewNineSliceColor(s.color),
				Hover:   image.NewBorderedNineSliceColor(s.color, color.White, 2),
				Pressed: image.NewBorderedNineSliceColor(s.color, color.Black, 2),
			}),
			widget.ButtonOpts.Text(s.name, face, &widget.ButtonTextColor{Idle: color.White}),
			widget.ButtonOpts.TextPadding(widget.NewInsetsSimple(6)),
			// The game sets the entry chosen and closes the content.
			widget.ButtonOpts.ClickedHandler(func(_ *widget.ButtonClickedEventArgs) {
				sel.SetSelectedEntry(s)
				sel.SetContentVisible(false)
			}),
		))
	}

	sel = widget.NewSelectComboButton(
		widget.SelectComboButtonOpts.ComboButtonOpts(
			widget.ComboButtonOpts.ButtonOpts(
				widget.ButtonOpts.Image(buttonImage),
				widget.ButtonOpts.Text("Color: choose one", face, &widget.ButtonTextColor{Idle: color.White}),
				widget.ButtonOpts.TextPadding(widget.NewInsetsSimple(5)),
				widget.ButtonOpts.WidgetOpts(widget.WidgetOpts.MinSize(260, 0)),
			),
			widget.ComboButtonOpts.Content(grid),
		),
		// The button's label for the entry chosen.
		widget.SelectComboButtonOpts.EntryLabelFunc(func(e any) string { return "Color: " + e.(swatch).name }),
		widget.SelectComboButtonOpts.EntrySelectedHandler(func(args *widget.SelectComboButtonEntrySelectedEventArgs) {
			was := "none"
			if p, ok := args.PreviousEntry.(swatch); ok {
				was = p.name
			}
			told.Label = fmt.Sprintf("Chosen: %s, was %s", args.Entry.(swatch).name, was)
		}),
	)
	c.AddChild(sel, told)
	return c
}
