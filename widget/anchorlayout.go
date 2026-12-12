package widget

import "image"

// AnchorLayout places each widget of its container at an Anchor of the
// container across and down, inside the layout's padding, stretched across,
// down or both as the widget's LayoutData, an AnchorLayoutData, says. It
// places every widget so, overlapping or not; they are drawn in the order
// they were added.
type AnchorLayout struct {
	padding *Insets
}

// AnchorLayoutOpt is an option of NewAnchorLayout: it configures the
// layout.
type AnchorLayoutOpt func(a *AnchorLayout)

// AnchorLayoutOptions is the type of AnchorLayoutOpts, whose methods are
// the options of NewAnchorLayout.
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

	// MaxWidth specifies the maximum width, stretched or not.
	MaxWidth int

	// MaxHeight specifies the maximum height, stretched or not.
	MaxHeight int
}

const (
	// AnchorStart is the start of an axis: left, or top.
	AnchorStart = Anchor(iota)

	// AnchorCenter is the center of an axis.
	AnchorCenter

	// AnchorEnd is the end of an axis: right, or bottom.
	AnchorEnd
)

// anchoredAt returns where along an axis something size long starts when
// placed at pos in the span from start, span long. With size 0 it is the
// span's point at pos; with span 0, where something whose point at pos is
// start begins.
func anchoredAt(start, span, size int, pos Anchor) int {
	switch pos {
	case AnchorCenter:
		return start + (span-size)/2
	case AnchorEnd:
		return start + span - size
	case AnchorStart:
	}
	return start
}

// anchoredIn returns where something size big starts when placed at h and
// v in r.
func anchoredIn(r image.Rectangle, size image.Point, h, v Anchor) image.Point {
	return image.Pt(anchoredAt(r.Min.X, r.Dx(), size.X, h), anchoredAt(r.Min.Y, r.Dy(), size.Y, v))
}

// originAt returns where something size big starts with its point at h
// and v on p.
func originAt(p, size image.Point, h, v Anchor) image.Point {
	return anchoredIn(image.Rectangle{Min: p, Max: p}, size, h, v)
}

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
			if ald, ok := widget.GetWidget().LayoutData.(AnchorLayoutData); ok {
				ww, wh = capped(ww, wh, ald.MaxWidth, ald.MaxHeight)
				if ald.Padding != nil {
					ww, wh = ww+ald.Padding.Dx(), wh+ald.Padding.Dy()
				}
			}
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
	ww, wh = capped(ww, wh, ld.MaxWidth, ld.MaxHeight)

	wx += anchoredAt(0, rect.Dx(), ww, ld.HorizontalPosition)
	wy += anchoredAt(0, rect.Dy(), wh, ld.VerticalPosition)
	return wx, wy, ww, wh
}
