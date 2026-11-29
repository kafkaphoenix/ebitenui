package widget

import "image"

// AnchorLayout layouts widgets anchored to either a corner or edge of a rectangle,
// optionally stretching it in one or both directions.
//
// AnchorLayout will layout all widgets  in the container to the specified locations regardless of overlap.
// The widgets in the container will be drawn in the order they were added to the container.
//
// Widget.LayoutData of widgets being layouted by AnchorLayout need to be of type AnchorLayoutData.
type AnchorLayout struct {
	padding *Insets
}

// AnchorLayoutOpt is a function that configures a.
type AnchorLayoutOpt func(a *AnchorLayout)

type AnchorLayoutOptions struct {
}

// Anchor is where along an axis something is placed in the room it has:
// at its start, left or top, its center, or its end, right or bottom. Anchor
// layouts, windows (WindowAnchor), tooltips and drags place by it.
type Anchor int

// AnchorLayoutData specifies layout settings for a widget.
type AnchorLayoutData struct {
	// HorizontalPosition specifies the horizontal anchoring position.
	HorizontalPosition Anchor

	// VerticalPosition specifies the vertical anchoring position.
	VerticalPosition Anchor

	// StretchHorizontal specifies whether to stretch in the horizontal direction.
	StretchHorizontal bool

	// StretchVertical specifies whether to stretch in the vertical direction.
	StretchVertical bool

	// Sets the padding for the child.
	Padding *Insets
}

const (
	// AnchorStart is the start of an axis: left, or top.
	AnchorStart = Anchor(iota)

	// AnchorCenter is the center of an axis.
	AnchorCenter

	// AnchorEnd is the end of an axis: right, or bottom.
	AnchorEnd
)

// AnchorLayoutOpts contains functions that configure an AnchorLayout.
var AnchorLayoutOpts AnchorLayoutOptions

// NewAnchorLayout constructs a new AnchorLayout, configured by opts.
func NewAnchorLayout(opts ...AnchorLayoutOpt) *AnchorLayout {
	a := &AnchorLayout{}

	for _, o := range opts {
		o(a)
	}

	if a.padding == nil {
		a.padding = &Insets{}
	}

	return a
}

// Padding configures an anchor layout to use padding i. This affects all children.
func (o AnchorLayoutOptions) Padding(i *Insets) AnchorLayoutOpt {
	return func(a *AnchorLayout) {
		a.padding = i
	}
}

// PreferredSize implements Layouter.
func (a *AnchorLayout) PreferredSize(widgets []PreferredSizeLocateableWidget) (int, int) {
	px, py := a.padding.Dx(), a.padding.Dy()

	var w, h int // the largest of the widgets with room, each placed alone
	for _, widget := range widgets {
		if takesRoom(widget) {
			ww, wh := widget.PreferredSize()
			w, h = max(w, ww), max(h, wh)
		}
	}
	return w + px, h + py
}

// Layout implements Layouter.
func (a *AnchorLayout) Layout(widgets []PreferredSizeLocateableWidget, rect image.Rectangle) {
	if len(widgets) == 0 {
		return
	}
	for idx := range widgets {
		widget := widgets[idx]
		if !takesRoom(widget) {
			continue
		}

		ww, wh := widget.PreferredSize()
		wrect := a.padding.Apply(rect)
		wx := 0
		wy := 0

		if ald, ok := widget.GetWidget().LayoutData.(AnchorLayoutData); ok {
			if ald.Padding != nil {
				wrect = ald.Padding.Apply(wrect)
			}
			wx, wy, ww, wh = a.applyLayoutData(ald, wx, wy, ww, wh, wrect)
		}

		r := image.Rect(0, 0, ww, wh)
		r = r.Add(image.Point{wx, wy})
		r = r.Add(wrect.Min)

		widget.SetLocation(r)
	}
}

func (a *AnchorLayout) applyLayoutData(ld AnchorLayoutData, wx int, wy int, ww int, wh int, rect image.Rectangle) (int, int, int, int) {
	if ld.StretchHorizontal {
		ww = rect.Dx()
	}

	if ld.StretchVertical {
		wh = rect.Dy()
	}

	hPos := ld.HorizontalPosition
	vPos := ld.VerticalPosition

	switch hPos {
	case AnchorCenter:
		wx = (rect.Dx() - ww) / 2
	case AnchorEnd:
		wx = rect.Dx() - ww
	case AnchorStart:
		// Do nothing
	}

	switch vPos {
	case AnchorCenter:
		wy = (rect.Dy() - wh) / 2
	case AnchorEnd:
		wy = rect.Dy() - wh
	case AnchorStart:
		// Do nothing
	}

	return wx, wy, ww, wh
}
