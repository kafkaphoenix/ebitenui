package main

import (
	"fmt"
	"image/color"

	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

// contentPage shows a combo button opening content of the game's own: a
// panel of check boxes, drawn in the theme's look, the button telling how
// many are ticked.
func contentPage(buttonImage *widget.ButtonImage, face *text.Face) *widget.Container {
	c := column()
	c.AddChild(widget.NewText(widget.TextOpts.Text("A combo button opens any content", face, color.White)))

	var combo *widget.ComboButton
	boxes := make([]*widget.Checkbox, 0, 4)
	panel := widget.NewPanel(widget.ContainerOpts.Layout(widget.NewRowLayout(
		widget.RowLayoutOpts.Direction(widget.DirectionVertical),
		widget.RowLayoutOpts.Padding(widget.NewInsetsSimple(10)),
		widget.RowLayoutOpts.Spacing(8),
	)))
	for _, filter := range []string{"In stock", "On sale", "New this week", "Free delivery"} {
		box := widget.NewCheckbox(widget.CheckboxOpts.TextLabel(filter),
			widget.CheckboxOpts.StateChangedHandler(func(_ *widget.CheckboxChangedEventArgs) {
				combo.SetLabel(filtersLabel(boxes))
			}))
		boxes = append(boxes, box)
		panel.AddChild(box)
	}

	combo = widget.NewComboButton(
		widget.ComboButtonOpts.ButtonOpts(
			widget.ButtonOpts.Image(buttonImage),
			widget.ButtonOpts.Text(filtersLabel(boxes), face, &widget.ButtonTextColor{Idle: color.White}),
			widget.ButtonOpts.TextPadding(widget.NewInsetsSimple(5)),
			widget.ButtonOpts.WidgetOpts(widget.Opts.MinSize(260, 0)),
		),
		// Any widget: here a panel of check boxes, which stays open while
		// they are ticked, until a click outside it or on the button.
		widget.ComboButtonOpts.Content(panel),
	)
	c.AddChild(combo)
	return c
}

// filtersLabel is the button's label: how many filters are ticked.
func filtersLabel(boxes []*widget.Checkbox) string {
	n := 0
	for _, b := range boxes {
		if b.State() == widget.Checked {
			n++
		}
	}
	if n == 0 {
		return "Filters: none"
	}
	return fmt.Sprintf("Filters: %d on", n)
}
