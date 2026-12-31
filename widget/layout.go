package widget

import (
	"image"
)

// Layouter places a container's widgets: PreferredSize returns the size
// they need, and Layout places them in rect.
type Layouter interface {
	PreferredSize(widgets []PreferredSizeLocateableWidget) (int, int)
	Layout(widgets []PreferredSizeLocateableWidget, rect image.Rectangle)
}

// Relayoutable is a widget that can be asked to lay itself out again before
// it is next drawn.
type Relayoutable interface {
	RequestRelayout()
}

// Locateable is a widget that can be placed: SetLocation puts it in rect,
// and has it lay itself out again if that changes its place.
type Locateable interface {
	SetLocation(rect image.Rectangle)
}

// A Locater finds the widget shown at a point within it: a container and
// a flip book are.
type Locater interface {
	WidgetAt(x int, y int) HasWidget
}

// Insets are room kept inside each edge of a rectangle, in pixels.
type Insets struct {
	Top    int
	Left   int
	Right  int
	Bottom int
}

// Direction is which way something runs: across or up and down.
type Direction int

const (
	// DirectionHorizontal runs across, left to right.
	DirectionHorizontal = Direction(iota)
	// DirectionVertical runs up and down, top to bottom.
	DirectionVertical
)

// NewInsetsSimple returns insets of widthHeight on every edge.
func NewInsetsSimple(widthHeight int) *Insets {
	return &Insets{
		Top:    widthHeight,
		Left:   widthHeight,
		Right:  widthHeight,
		Bottom: widthHeight,
	}
}

// capped returns w and h no larger than maxW and maxH, a maximum of 0 or
// less capping nothing: a layout data's maximum size.
func capped(w, h, maxW, maxH int) (int, int) {
	if maxW > 0 {
		w = min(w, maxW)
	}
	if maxH > 0 {
		h = min(h, maxH)
	}
	return w, h
}

// Apply returns rect less the insets.
func (i Insets) Apply(rect image.Rectangle) image.Rectangle {
	rect.Min = rect.Min.Add(image.Point{i.Left, i.Top})
	rect.Max = rect.Max.Sub(image.Point{i.Right, i.Bottom})
	return rect
}

// Dx returns the insets across: Left and Right.
func (i Insets) Dx() int {
	return i.Left + i.Right
}

// Dy returns the insets up and down: Top and Bottom.
func (i Insets) Dy() int {
	return i.Top + i.Bottom
}
