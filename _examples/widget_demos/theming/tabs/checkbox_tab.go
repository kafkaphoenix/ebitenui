package tabs

import (
	"fmt"

	"github.com/ebitenui/ebitenui/widget"
)

// NewCheckboxTab shows checkboxes in the theme's look: two labeled, one with
// its label first, and one with three states.
func NewCheckboxTab() *widget.TabBookTab {
	result := widget.NewTabBookTab(
		widget.TabBookTabOpts.Label("Checkbox"),
		widget.TabBookTabOpts.ContainerOpts(
			widget.ContainerOpts.Layout(
				widget.NewRowLayout(
					widget.RowLayoutOpts.Direction(widget.DirectionVertical),
					widget.RowLayoutOpts.Spacing(35),
					widget.RowLayoutOpts.Padding(widget.NewInsetsSimple(30)),
				),
			),
		),
	)
	labeledCheckBox1 := widget.NewCheckbox(
		// Set the labeled checkbox's position
		widget.CheckboxOpts.WidgetOpts(
			// Set the location of the checkbox
			widget.Opts.LayoutData(widget.RowLayoutData{
				Position: widget.RowLayoutPositionCenter,
				Stretch:  false,
			}),
			widget.Opts.MinSize(30, 30),
		),

		// Set the label
		widget.CheckboxOpts.TextLabel("Labeled Checkbox1"),
		// Set the state change handler
		widget.CheckboxOpts.StateChangedHandler(func(args *widget.CheckboxChangedEventArgs) {
			if args.State == widget.Checked {
				fmt.Println("Checkbox1 is Checked")
			} else {
				fmt.Println("Checkbox1 is Unchecked")
			}
		}),
	)
	result.AddChild(labeledCheckBox1)

	labeledCheckBox2 := widget.NewCheckbox(
		// Set the labeled checkbox's position
		widget.CheckboxOpts.WidgetOpts(
			// Set the location of the checkbox
			widget.Opts.LayoutData(widget.RowLayoutData{
				Position: widget.RowLayoutPositionCenter,
				Stretch:  false,
			}),
			// Set the minimum size of the checkbox
			widget.Opts.MinSize(30, 30),
		),

		// Set the label
		widget.CheckboxOpts.TextLabel("Labeled Checkbox2"),

		widget.CheckboxOpts.LabelFirst(),

		// Set the state change handler
		widget.CheckboxOpts.StateChangedHandler(func(args *widget.CheckboxChangedEventArgs) {
			if args.State == widget.Checked {
				fmt.Println("Checkbox2 is Checked")
			} else {
				fmt.Println("Checkbox2 is Unchecked")
			}
		}),
	)
	// Set this checkbox as Checked by default
	labeledCheckBox2.SetState(widget.Checked)

	result.AddChild(labeledCheckBox2)

	labeledCheckBox3 := widget.NewCheckbox(
		// Set the labeled checkbox's position
		widget.CheckboxOpts.WidgetOpts(
			// Set the location of the checkbox
			widget.Opts.LayoutData(widget.RowLayoutData{
				Position: widget.RowLayoutPositionCenter,
				Stretch:  false,
			}),
			// Set the minimum size of the checkbox
			widget.Opts.MinSize(30, 30),
		),

		// Set the label
		widget.CheckboxOpts.TextLabel("Labeled Tristate Checkbox"),
		// Set this checkbox to be tri-state
		widget.CheckboxOpts.TriState(),

		widget.CheckboxOpts.LabelFirst(),

		// Set the state change handler
		widget.CheckboxOpts.StateChangedHandler(func(args *widget.CheckboxChangedEventArgs) {
			switch args.State {
			case widget.Checked:
				fmt.Println("Checkbox3 is Checked")
			case widget.Greyed:
				fmt.Println("Checkbox3 is Greyed")
			case widget.Unchecked:
				fmt.Println("Checkbox3 is Unchecked")
			}
		}),
	)
	// Set this checkbox as Checked by default
	labeledCheckBox3.SetState(widget.Greyed)

	result.AddChild(labeledCheckBox3)
	return result
}
