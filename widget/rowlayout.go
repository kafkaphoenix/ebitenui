package widget

import (
	"image"
)

// RowLayout layouts widgets in either a single row or a single column,
// optionally stretching them in the other direction.
//
// Each widget gets its preferred size in the layout's direction, so widgets
// that need more room than the layout has run past its end padding. A widget
// whose RowLayoutData has Fill takes the room the others leave instead,
// shrinking to it or growing.
//
// Widget.LayoutData of widgets being layouted by RowLayout need to be of type RowLayoutData.
type RowLayout struct {
	direction Direction
	padding   *Insets
	spacing   int

	// The widgets' sizes along and across the layout's direction, measured
	// for those that fill, for the next layout to reuse; nil while a layout
	// holds them.
	spareAlong, spareAcross []int
}

// RowLayoutOptions is the type of RowLayoutOpts, whose methods are the
// options of NewRowLayout.
type RowLayoutOptions struct {
}

// RowLayoutOpt is an option of NewRowLayout: it configures the layout.
type RowLayoutOpt func(r *RowLayout)

// RowLayoutData specifies layout settings for a widget.
type RowLayoutData struct {
	// Position specifies the anchoring position for the direction that is not the primary direction of the layout.
	Position RowLayoutPosition

	// Stretch specifies whether to stretch in the direction that is not the primary direction of the layout.
	Stretch bool

	// MaxWidth specifies the maximum width.
	MaxWidth int

	// MaxHeight specifies the maximum height.
	MaxHeight int

	// Fill specifies whether to take the room the other widgets leave in the
	// primary direction of the layout, less than the preferred size or more.
	// Widgets that fill share that room as a GridLayout's stretched columns
	// share theirs.
	Fill bool
}

// RowLayoutPosition is the type used to specify an anchoring position.
type RowLayoutPosition int

const (
	// RowLayoutPositionStart is the anchoring position for "left" (in the horizontal direction) or "top" (in the vertical direction.)
	RowLayoutPositionStart = RowLayoutPosition(iota)

	// RowLayoutPositionCenter is the center anchoring position.
	RowLayoutPositionCenter

	// RowLayoutPositionEnd is the anchoring position for "right" (in the horizontal direction) or "bottom" (in the vertical direction.)
	RowLayoutPositionEnd
)

// RowLayoutOpts contains functions that configure a RowLayout.
var RowLayoutOpts RowLayoutOptions

// NewRowLayout constructs a new RowLayout, configured by opts.
func NewRowLayout(opts ...RowLayoutOpt) *RowLayout {
	r := &RowLayout{}

	for _, o := range opts {
		o(r)
	}
	if r.padding == nil {
		r.padding = &Insets{}
	}

	return r
}

// Direction configures a row layout to layout widgets in the primary direction d. This will also switch the meaning
// of any widget's RowLayoutData.Position and RowLayoutData.Stretch to the other direction.
func (o RowLayoutOptions) Direction(d Direction) RowLayoutOpt {
	return func(r *RowLayout) {
		r.direction = d
	}
}

// Padding configures a row layout to use padding i.
func (o RowLayoutOptions) Padding(i *Insets) RowLayoutOpt {
	return func(r *RowLayout) {
		r.padding = i
	}
}

// Spacing configures a row layout to separate widgets by spacing s.
func (o RowLayoutOptions) Spacing(s int) RowLayoutOpt {
	return func(f *RowLayout) {
		f.spacing = s
	}
}

// PreferredSize implements Layouter. It holds every widget as Layout places
// them, empty ones too.
func (r *RowLayout) PreferredSize(widgets []PreferredSizeLocateableWidget) (int, int) {
	w, h := 0, 0
	r.layout(widgets, image.Rectangle{}, false, func(_ PreferredSizeLocateableWidget, wr image.Rectangle) {
		w, h = max(w, wr.Max.X-r.padding.Left), max(h, wr.Max.Y-r.padding.Top)
	})
	return w + r.padding.Dx(), h + r.padding.Dy()
}

// Layout implements Layouter.
func (r *RowLayout) Layout(widgets []PreferredSizeLocateableWidget, rect image.Rectangle) {
	r.layout(widgets, rect, true, func(w PreferredSizeLocateableWidget, wr image.Rectangle) {
		w.SetLocation(wr)
	})
}

func (r *RowLayout) layout(widgets []PreferredSizeLocateableWidget, rect image.Rectangle, usePosition bool, locationFunc func(w PreferredSizeLocateableWidget, wr image.Rectangle)) {
	if len(widgets) == 0 {
		return
	}

	rect = r.padding.Apply(rect)
	x, y := 0, 0

	var along, across []int
	if usePosition {
		along, across = r.filled(widgets, rect)
		defer r.keep(along, across)
	}

	for i, widget := range widgets {
		if !takesRoom(widget) {
			continue
		}

		wx, wy := x, y
		var ww, wh int
		switch {
		case along == nil:
			ww, wh = widget.PreferredSize()
		case r.direction == DirectionHorizontal:
			ww, wh = along[i], across[i]
		default:
			ww, wh = across[i], along[i]
		}

		ld := widget.GetWidget().LayoutData
		if rld, ok := ld.(RowLayoutData); ok {
			wx, wy, ww, wh = r.applyLayoutData(rld, wx, wy, ww, wh, usePosition, rect, x, y)
		}

		wr := image.Rect(0, 0, ww, wh)
		wr = wr.Add(rect.Min)
		wr = wr.Add(image.Point{wx, wy})
		locationFunc(widget, wr)

		if r.direction == DirectionHorizontal {
			x += ww + r.spacing
		} else {
			y += wh + r.spacing
		}
	}
}

// filled returns the sizes of the widgets along and across the layout's
// direction, by their index, when some fill: those that do sharing the room
// the others leave in rect, the others at their preferred sizes, capped by
// their maximum sizes. It returns nil when none fill.
func (r *RowLayout) filled(widgets []PreferredSizeLocateableWidget, rect image.Rectangle) ([]int, []int) {
	n, filling := 0, false
	for _, w := range widgets {
		if takesRoom(w) {
			n++
			filling = filling || fills(w)
		}
	}
	if !filling {
		return nil, nil
	}

	along, across := take(&r.spareAlong, len(widgets)), take(&r.spareAcross, len(widgets))
	for i, w := range widgets {
		if !takesRoom(w) {
			continue
		}
		ww, wh := w.PreferredSize()
		if rld, ok := w.GetWidget().LayoutData.(RowLayoutData); ok {
			ww, wh = capped(ww, wh, rld.MaxWidth, rld.MaxHeight)
		}
		along[i], across[i] = wh, ww
		if r.direction == DirectionHorizontal {
			along[i], across[i] = ww, wh
		}
	}
	room := rect.Dy()
	if r.direction == DirectionHorizontal {
		room = rect.Dx()
	}
	stretch(along, room-r.spacing*(n-1), nil, func(i int) bool { return fills(widgets[i]) })
	return along, across
}

// fills reports whether a row layout gives w the room the others leave.
func fills(w PreferredSizeLocateableWidget) bool {
	rld, ok := w.GetWidget().LayoutData.(RowLayoutData)
	return ok && rld.Fill && takesRoom(w)
}

// keep keeps a layout's sizes for the next, when it measured them.
func (r *RowLayout) keep(along, across []int) {
	if along != nil {
		r.spareAlong, r.spareAcross = along, across
	}
}

func (r *RowLayout) applyLayoutData(ld RowLayoutData, wx int, wy int, ww int, wh int, usePosition bool, rect image.Rectangle, x int, y int) (int, int, int, int) {
	if usePosition {
		ww, wh = r.applyStretch(ld, ww, wh, rect)
	}

	ww, wh = capped(ww, wh, ld.MaxWidth, ld.MaxHeight)

	if usePosition {
		wx, wy = r.applyPosition(ld, wx, wy, ww, wh, rect, x, y)
	}

	return wx, wy, ww, wh
}

func (r *RowLayout) applyStretch(ld RowLayoutData, ww int, wh int, rect image.Rectangle) (int, int) {
	if !ld.Stretch {
		return ww, wh
	}

	if r.direction == DirectionHorizontal {
		wh = rect.Dy()
	} else {
		ww = rect.Dx()
	}

	return ww, wh
}

func (r *RowLayout) applyPosition(ld RowLayoutData, wx int, wy int, ww int, wh int, rect image.Rectangle, x int, y int) (int, int) {
	switch ld.Position {
	case RowLayoutPositionCenter:
		if r.direction == DirectionHorizontal {
			wy = y + (rect.Dy()-wh)/2
		} else {
			wx = x + (rect.Dx()-ww)/2
		}

	case RowLayoutPositionEnd:
		if r.direction == DirectionHorizontal {
			wy = y + rect.Dy() - wh
		} else {
			wx = x + rect.Dx() - ww
		}
	case RowLayoutPositionStart:
		// Do Nothing
	}

	return wx, wy
}
