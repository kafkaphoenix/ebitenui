package main

import (
	"fmt"
	i "image"
	"image/color"

	"github.com/ebitenui/ebitenui/_examples/internal/look"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

// Struct used as data for combobox. You could just use strings instead of a struct.
type ListEntry struct {
	id   int
	name string
}

// listPage shows list combo buttons, one under the other, each under a
// label telling how wide its list opens, and above them a check box giving
// them only the even entries, or all again (SetEntries): the entry
// selected stays while among them, else the first is selected.
func listPage(buttonImage *widget.ButtonImage, face text.Face) *widget.Container {
	c := column()

	numEntries := 20
	entries := make([]any, 0, numEntries)
	for i := 1; i <= numEntries; i++ {
		entries = append(entries, ListEntry{i, fmt.Sprintf("Entry %d", i)})
	}
	evens := make([]any, 0, numEntries/2)
	for _, e := range entries {
		if e.(ListEntry).id%2 == 0 {
			evens = append(evens, e)
		}
	}
	combos := make([]*widget.ListComboButton, 0, 3)
	c.AddChild(widget.NewCheckbox(widget.CheckboxOpts.TextLabel("Only the even entries"),
		widget.CheckboxOpts.StateChangedHandler(func(a *widget.CheckboxChangedEventArgs) {
			shown := entries
			if a.State == widget.Checked {
				shown = evens
			}
			for _, combo := range combos {
				combo.SetEntries(shown)
			}
		})))
	for _, w := range []struct {
		label string
		width widget.ComboWidth
	}{
		{"As wide as its button (the default)", widget.ComboWidthButton},
		{"As wide as its entries (ComboWidthContent)", widget.ComboWidthContent},
		{"A set width: 340 pixels", 340},
	} {
		c.AddChild(widget.NewText(widget.TextOpts.Text(w.label, face, color.White)))
		comboBox := newComboBox(entries, buttonImage, face, w.width)
		// Select the middle entry -- optional
		comboBox.SetSelectedEntry(entries[numEntries/2-1])
		combos = append(combos, comboBox)
		c.AddChild(comboBox)
	}
	return c
}

// newComboBox returns a combo box of the entries, its button 260 pixels
// wide, its list opening width wide.
func newComboBox(entries []any, buttonImage *widget.ButtonImage, face text.Face, width widget.ComboWidth) *widget.ListComboButton {
	return widget.NewListComboButton(
		// Define how the entry is displayed
		func(e any) string {
			// Button Label function
			return "Button: " + e.(ListEntry).name
		},
		widget.ListComboButtonOpts.Entries(entries),
		widget.ListComboButtonOpts.MaxContentHeight(150),
		widget.ListComboButtonOpts.ContentWidth(width),
		widget.ListComboButtonOpts.ButtonParams(&widget.ButtonParams{
			Image:       buttonImage,
			TextPadding: widget.NewInsetsSimple(5),
			TextColor: &widget.ButtonTextColor{
				Idle:     color.White,
				Disabled: color.White,
			},
			TextFace: face,
			MinSize:  &i.Point{260, 0},
		}),
		widget.ListComboButtonOpts.ListParams(look.List(face)),

		// Define how the entry is displayed
		widget.ListComboButtonOpts.ListEntryLabelFunc(func(e any) string {
			// List Label function
			return e.(ListEntry).name
		}),
		// Callback when a new entry is selected
		widget.ListComboButtonOpts.EntrySelectedHandler(func(args *widget.ListComboButtonEntrySelectedEventArgs) {
			fmt.Println("Selected Entry: ", args.Entry)
		}),
	)
}
