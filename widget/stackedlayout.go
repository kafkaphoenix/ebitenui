package widget

import (
	"image"
)

// StackedLayout lays out its widgets on top of each other, in the order they
// are added: each takes the container's whole area inside the layout's
// padding. It prefers its largest widget's size and the padding.
//
// Note: Events will propagate to each layer. e.g. if you have overlapping buttons, a click event over both will trigger both events.
//
// Widget.LayoutData of widgets being laid out by StackedLayout should be left empty.
type StackedLayout struct {
	padding *Insets
}

// StackedLayoutOpt is an option of NewStackedLayout: it configures the
// layout.
type StackedLayoutOpt func(a *StackedLayout)

// StackedLayoutOptions is the type of StackedLayoutOpts, whose methods are
// the options of NewStackedLayout.
type StackedLayoutOptions struct {
}

// StackedLayoutData specifies layout settings for a widget.
type StackedLayoutData struct {
}

// StackedLayoutOpts contains functions that configure an StackedLayout.
var StackedLayoutOpts StackedLayoutOptions

// NewStackedLayout constructs a new StackedLayout, configured by opts.
func NewStackedLayout(opts ...StackedLayoutOpt) *StackedLayout {
	a := &StackedLayout{}

	for _, o := range opts {
		o(a)
	}

	if a.padding == nil {
		a.padding = &Insets{}
	}
	return a
}

// Padding configures an Stacked layout to use padding i.
func (o StackedLayoutOptions) Padding(i *Insets) StackedLayoutOpt {
	return func(a *StackedLayout) {
		a.padding = i
	}
}

// PreferredSize implements Layouter.
func (a *StackedLayout) PreferredSize(widgets []PreferredSizeLocateableWidget) (int, int) {
	w, h := 0, 0
	for _, x := range widgets {
		if takesRoom(x) {
			xw, xh := x.PreferredSize()
			w, h = max(w, xw), max(h, xh)
		}
	}
	return w + a.padding.Dx(), h + a.padding.Dy()
}

// Layout implements Layouter.
func (a *StackedLayout) Layout(widgets []PreferredSizeLocateableWidget, rect image.Rectangle) {
	rect = a.padding.Apply(rect)
	for _, x := range widgets {
		if takesRoom(x) {
			x.SetLocation(rect)
		}
	}
}
