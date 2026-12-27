package tabs

import (
	"fmt"

	"github.com/ebitenui/ebitenui/widget"
)

// listEntry is a list entry: its number and the name it shows.
type listEntry struct {
	id   int
	Name string
}

// NewListTab shows a list of numbered entries in the theme's look.
func NewListTab() *widget.TabBookTab {
	result := widget.NewTabBookTab(
		widget.TabBookTabOpts.Label("List"),
		widget.TabBookTabOpts.ContainerOpts(
			widget.ContainerOpts.Layout(widget.NewAnchorLayout()),
		),
	)
	// Create array of list entries
	numEntries := 20
	var id int
	entries := make([]any, 0, numEntries)
	for id = 1; id <= numEntries; id++ {
		entries = append(entries, listEntry{id, fmt.Sprintf("Entry %d", id)})
	}

	// Two lists side by side, stretched down the tab: one with a scrollbar,
	// one with arrows in its place, both in the theme's look.
	lists := widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewGridLayout(widget.GridLayoutOpts.Columns(2), widget.GridLayoutOpts.Spacing(30, 0),
			widget.GridLayoutOpts.Stretch([]bool{false, false}, []bool{true}))),
		widget.ContainerOpts.WidgetOpts(widget.Opts.LayoutData(widget.AnchorLayoutData{
			HorizontalPosition: widget.AnchorCenter,
			VerticalPosition:   widget.AnchorStart,
			StretchVertical:    true,
			Padding:            widget.NewInsetsSimple(50),
		})),
	)
	lists.AddChild(newList(entries), newList(entries, widget.ListOpts.Arrows()))

	// Add the lists to the root container
	result.AddChild(lists)

	return result
}

// newList returns a list of entries, with opts. This is one of the more
// complicated widgets to use since it is composed of multiple widget types.
func newList(entries []any, opts ...widget.ListOpt) *widget.List {
	return widget.NewList(append([]widget.ListOpt{
		// Set how wide the list should be
		widget.ListOpts.ContainerOpts(widget.ContainerOpts.WidgetOpts(widget.Opts.MinSize(150, 0))),
		// Set the entries in the list
		widget.ListOpts.Entries(entries),

		// Hide the horizontal slider
		widget.ListOpts.HorizontalScrollbar(widget.ScrollbarNever),

		// This required function returns the string displayed in the list
		widget.ListOpts.EntryLabelFunc(func(e any) string {
			return e.(listEntry).Name
		}),
		// Padding for each entry
		widget.ListOpts.EntryTextPadding(widget.NewInsetsSimple(5)),
		// Text position for each entry
		widget.ListOpts.EntryTextPosition(widget.TextPositionStart, widget.TextPositionCenter),
		// This handler defines what function to run when a list item is selected.
		widget.ListOpts.EntrySelectedHandler(func(args *widget.ListEntrySelectedEventArgs) {
			entry := args.Entry.(listEntry)
			fmt.Println("Entry Selected: ", entry)
		}),
	}, opts...)...)
}
