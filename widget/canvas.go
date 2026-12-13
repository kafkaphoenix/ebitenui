package widget

import (
	img "image"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// CanvasDrawFunc draws a canvas's content on screen, an image covering
// only rect, the canvas's place, in the screen's coordinates.
type CanvasDrawFunc func(screen *ebiten.Image, rect img.Rectangle)

// Canvas is a widget a game draws into: a minimap, a chart, a preview,
// anything the other widgets don't draw, laid out, clipped and given the
// pointer as any widget is. Its draw function draws on an image covering
// only its place, so nothing it draws spills onto its neighbors, and not
// at all while it is off the screen. The pointer over it reaches the game
// through its widget's events (GetWidget: MouseButtonClickedEvent,
// CursorMoveEvent, ScrolledEvent, and the rest).
//
// It draws every frame. A game that draws only frames that show something
// new tells UI.Changed its picture changed with MarkChanged.
//
// By default the draw function draws at the canvas's size, whatever it is
// laid out at. With a size of its own (Size), it draws on a picture that
// size, as a pixel art minimap 64 pixels wide, which the canvas scales to
// its place as its CanvasScale says: the picture is a buffer, an image
// kept from frame to frame, given back while the canvas is hidden.
// ToPicture finds where a point of the screen is on the picture.
type Canvas struct {
	draw CanvasDrawFunc

	size    img.Point // the picture's, zero for none
	scale   CanvasScale
	filter  *ebiten.Filter // nil for the scale's
	picture *ebiten.Image  // nil until it draws, and while hidden
	op      ebiten.DrawImageOptions

	widgetOpts []WidgetOpt
	init       *MultiOnce
	widget     *Widget
}

// CanvasScale is how a canvas with a size of its own shows its picture in
// its place, centered.
type CanvasScale int

const (
	// CanvasScaleFit scales the picture as big as fits, keeping its shape,
	// bars beside or above it where the place's shape differs: the default.
	CanvasScaleFit CanvasScale = iota
	// CanvasScaleStretch scales the picture to fill its place, its shape
	// following the place's.
	CanvasScaleStretch
	// CanvasScaleInteger scales the picture as big as fits by a whole
	// number, every pixel of it the same size, as pixel art wants; in a
	// place smaller than the picture, at its size, cut to the place.
	CanvasScaleInteger
	// CanvasScaleNone shows the picture at its size, cut to the place.
	CanvasScaleNone
)

// CanvasOpt is an option of NewCanvas: it configures the canvas.
type CanvasOpt func(c *Canvas)

// CanvasOptions is the type of CanvasOpts, whose methods are the options of
// NewCanvas.
type CanvasOptions struct{}

// CanvasOpts holds the options of NewCanvas.
var CanvasOpts CanvasOptions

// NewCanvas returns a canvas, as big as its minimum size, or 64 by 64.
func NewCanvas(opts ...CanvasOpt) *Canvas {
	c := &Canvas{init: &MultiOnce{}}
	c.init.Append(c.createWidget)
	for _, o := range opts {
		o(c)
	}
	return c
}

// WidgetOpts sets the options of the canvas's widget.
func (o CanvasOptions) WidgetOpts(opts ...WidgetOpt) CanvasOpt {
	return func(c *Canvas) { c.widgetOpts = append(c.widgetOpts, opts...) }
}

// DrawFunc sets what draws the canvas's content.
func (o CanvasOptions) DrawFunc(f CanvasDrawFunc) CanvasOpt {
	return func(c *Canvas) { c.draw = f }
}

// Size gives the canvas a picture of its own, w by h pixels: the draw
// function draws on it, rect 0,0 to w,h, and the canvas scales it to its
// place (Scale). It is the canvas's size unless given a minimum one.
func (o CanvasOptions) Size(w, h int) CanvasOpt {
	return func(c *Canvas) { c.size = img.Pt(max(w, 1), max(h, 1)) }
}

// Scale sets how a canvas with a size of its own shows its picture in its
// place; CanvasScaleFit by default.
func (o CanvasOptions) Scale(s CanvasScale) CanvasOpt {
	return func(c *Canvas) { c.scale = s }
}

// Filter sets how the picture is filtered as it is scaled: by default
// linear as it fits or stretches, and nearest, crisp, by whole numbers or
// at its size.
func (o CanvasOptions) Filter(f ebiten.Filter) CanvasOpt {
	return func(c *Canvas) { c.filter = &f }
}

// SetDrawFunc changes what draws the canvas's content.
func (c *Canvas) SetDrawFunc(f CanvasDrawFunc) {
	c.init.Do()
	c.draw = f
	c.widget.markChanged()
}

// MarkChanged tells UI.Changed the canvas's picture changed, for a game
// drawing only frames that show something new.
func (c *Canvas) MarkChanged() {
	c.init.Do()
	c.widget.markChanged()
}

// GetWidget returns the canvas's widget.
func (c *Canvas) GetWidget() *Widget {
	c.init.Do()
	return c.widget
}

// SetLocation places the canvas in rect.
func (c *Canvas) SetLocation(rect img.Rectangle) {
	c.init.Do()
	c.widget.Rect = rect
}

// Validate makes the canvas's widget; a canvas takes nothing of a theme.
func (c *Canvas) Validate() { c.init.Do() }

// PreferredSize is its minimum size, or without one its picture's size,
// or 64 by 64.
func (c *Canvas) PreferredSize() (int, int) {
	c.init.Do()
	w, h := c.widget.MinWidth, c.widget.MinHeight
	switch {
	case w != 0 || h != 0:
		return w, h
	case c.size != img.Point{}:
		return c.size.X, c.size.Y
	}
	return 64, 64
}

// PictureRect is where its picture shows on the screen, as its scale puts
// it in its place; its place without a picture of its own.
func (c *Canvas) PictureRect() img.Rectangle {
	c.init.Do()
	r := c.widget.Rect
	if c.size == (img.Point{}) || c.scale == CanvasScaleStretch {
		return r
	}
	s := math.Min(float64(r.Dx())/float64(c.size.X), float64(r.Dy())/float64(c.size.Y))
	switch c.scale {
	case CanvasScaleInteger:
		s = max(1, math.Floor(s))
	case CanvasScaleNone:
		s = 1
	case CanvasScaleFit, CanvasScaleStretch:
	}
	w, h := int(math.Round(float64(c.size.X)*s)), int(math.Round(float64(c.size.Y)*s))
	at := r.Min.Add(img.Pt((r.Dx()-w)/2, (r.Dy()-h)/2))
	return img.Rectangle{Min: at, Max: at.Add(img.Pt(w, h))}
}

// ToPicture returns where point p of the screen is on the picture, and
// whether it is on it: off it in the bars beside a picture kept in shape.
// Without a picture of its own, it is p from the canvas's corner.
func (c *Canvas) ToPicture(p img.Point) (img.Point, bool) {
	r := c.PictureRect()
	if !p.In(r) {
		return img.Point{}, false
	}
	if c.size == (img.Point{}) {
		return p.Sub(r.Min), true
	}
	d := p.Sub(r.Min)
	return img.Pt(d.X*c.size.X/r.Dx(), d.Y*c.size.Y/r.Dy()), true
}

// Update updates the canvas's widget, which tells of the pointer over it.
func (c *Canvas) Update(updObj *UpdateObject) {
	c.init.Do()
	c.widget.Update(updObj)
}

// Render calls the draw function on the part of screen the canvas covers,
// or on its picture, then scaled to its place.
func (c *Canvas) Render(screen *ebiten.Image) {
	c.init.Do()
	c.widget.Render(screen)
	if c.draw == nil {
		return
	}
	r := c.widget.Rect.Intersect(screen.Bounds())
	if r.Empty() {
		return
	}
	part, _ := screen.SubImage(r).(*ebiten.Image) // always one
	if c.size == (img.Point{}) {
		c.draw(part, c.widget.Rect)
		return
	}
	if c.picture == nil {
		c.picture = ebiten.NewImage(c.size.X, c.size.Y)
	}
	c.picture.Clear()
	c.draw(c.picture, c.picture.Bounds())
	at := c.PictureRect()
	c.op.GeoM.Reset()
	c.op.GeoM.Scale(float64(at.Dx())/float64(c.size.X), float64(at.Dy())/float64(c.size.Y))
	c.op.GeoM.Translate(float64(at.Min.X), float64(at.Min.Y))
	c.op.Filter = c.filtered()
	part.DrawImage(c.picture, &c.op)
}

// filtered is the filter the picture is scaled with.
func (c *Canvas) filtered() ebiten.Filter {
	switch {
	case c.filter != nil:
		return *c.filter
	case c.scale == CanvasScaleInteger || c.scale == CanvasScaleNone:
		return ebiten.FilterNearest
	}
	return ebiten.FilterLinear
}

func (c *Canvas) createWidget() {
	c.widget = NewWidget(append([]WidgetOpt{WidgetOpts.TrackHover(true)}, c.widgetOpts...)...)
	c.widget.self = c // hidden, it gives back its picture
	c.widgetOpts = nil
}
