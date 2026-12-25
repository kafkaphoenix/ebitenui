package tabs

import (
	"fmt"

	"github.com/ebitenui/ebitenui/widget"
)

// NewSelectTab shows the combo buttons in the theme's look: a list combo
// button, a select combo button and a combo button opening content of its
// own.
func NewSelectTab() *widget.TabBookTab {
	result := widget.NewTabBookTab(
		widget.TabBookTabOpts.Label("Select"),
		widget.TabBookTabOpts.ContainerOpts(
			widget.ContainerOpts.Layout(widget.NewAnchorLayout()),
		),
	)
	// The three combo buttons, one under the other.
	column := widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewRowLayout(
			widget.RowLayoutOpts.Direction(widget.DirectionVertical),
			widget.RowLayoutOpts.Spacing(12),
		)),
		widget.ContainerOpts.WidgetOpts(widget.Opts.LayoutData(widget.AnchorLayoutData{
			HorizontalPosition: widget.AnchorCenter,
			VerticalPosition:   widget.AnchorStart,
			Padding:            widget.NewInsetsSimple(20),
		})),
	)
	result.AddChild(column)

	numEntries := 20
	entries := make([]any, 0, numEntries)
	for i := 1; i <= numEntries; i++ {
		entries = append(entries, listEntry{i, fmt.Sprintf("Entry %d", i)})
	}
	// construct a combobox
	comboBox := widget.NewListComboButton(
		widget.ListComboButtonOpts.Entries(entries),

		// Define how the entry is displayed
		widget.ListComboButtonOpts.EntryLabelFunc(
			func(e any) string {
				// Button Label function
				return "Button: " + e.(listEntry).Name
			},
			func(e any) string {
				// List Label function
				return "List: " + e.(listEntry).Name
			}),
		// Callback when a new entry is selected
		widget.ListComboButtonOpts.EntrySelectedHandler(func(args *widget.ListComboButtonEntrySelectedEventArgs) {
			fmt.Println("Selected Entry: ", args.Entry)
		}),
	)

	column.AddChild(comboBox, newFiltersCombo(), newSizeCombo())

	return result
}

// newFiltersCombo returns a combo button opening a panel of check boxes,
// all in the theme's look.
func newFiltersCombo() *widget.ComboButton {
	var combo *widget.ComboButton
	panel := widget.NewPanel(widget.ContainerOpts.Layout(widget.NewRowLayout(
		widget.RowLayoutOpts.Direction(widget.DirectionVertical),
		widget.RowLayoutOpts.Padding(widget.NewInsetsSimple(10)),
		widget.RowLayoutOpts.Spacing(8),
	)))
	ticked := 0
	for _, f := range []string{"In stock", "On sale", "New this week"} {
		panel.AddChild(widget.NewCheckbox(widget.CheckboxOpts.TextLabel(f),
			widget.CheckboxOpts.StateChangedHandler(func(args *widget.CheckboxChangedEventArgs) {
				if args.State == widget.Checked {
					ticked++
				} else {
					ticked--
				}
				combo.SetLabel(fmt.Sprintf("Filters: %d on", ticked))
			})))
	}
	combo = widget.NewComboButton(
		widget.ComboButtonOpts.ButtonOpts(widget.ButtonOpts.TextLabel("Filters: 0 on")),
		widget.ComboButtonOpts.Content(panel),
	)
	return combo
}

// newSizeCombo returns a select combo button whose panel offers sizes, the
// one clicked chosen and shown on the button, all in the theme's look.
func newSizeCombo() *widget.SelectComboButton {
	var combo *widget.SelectComboButton
	panel := widget.NewPanel(widget.ContainerOpts.Layout(widget.NewRowLayout(
		widget.RowLayoutOpts.Padding(widget.NewInsetsSimple(8)),
		widget.RowLayoutOpts.Spacing(6),
	)))
	for _, s := range []string{"Small", "Medium", "Large"} {
		panel.AddChild(widget.NewButton(widget.ButtonOpts.TextLabel(s),
			widget.ButtonOpts.ClickedHandler(func(*widget.ButtonClickedEventArgs) {
				combo.SetSelectedEntry(s)
				combo.SetContentVisible(false)
			})))
	}
	combo = widget.NewSelectComboButton(
		widget.SelectComboButtonOpts.ComboButtonOpts(
			widget.ComboButtonOpts.ButtonOpts(widget.ButtonOpts.TextLabel("")),
			widget.ComboButtonOpts.Content(panel),
		),
		widget.SelectComboButtonOpts.EntryLabelFunc(func(e any) string { return "Size: " + e.(string) }),
	)
	combo.SetSelectedEntry("Medium")
	return combo
}
