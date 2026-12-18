package widget

import (
	"image"
	"image/color"
	"math"

	"github.com/ebitenui/ebitenui/event"
	eimage "github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/input"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// ColorPicker picks an opaque color: a wheel of every hue around, red to the
// right, and every saturation outward, white at the middle, and under it a
// slider of the color's brightness, from black to full, and optionally a row
// of preset swatches. With Square, a square of every saturation across and
// every brightness down, of one hue, and under it a slider of hues, take
// the wheel's and the brightness slider's place. The color can be picked by
// pressing the wheel or the square or dragging across it, or by pressing a
// swatch. The keys and gamepads reach the wheel or the square, the slider
// and each swatch: on the wheel or the square the directions move the
// marker a step, repeating while held, and the Press command or Activate
// on a swatch picks its color. A part holding the focus is framed
// (FocusFrame).
type ColorPicker struct {
	ChangedEvent *event.Event

	widgetOpts  []Opt
	wheelSize   int
	squared     bool
	spacing     int
	handleImage *ButtonImage
	handleSize  int
	swatchSize  int
	presets     []color.NRGBA

	// With rounded swatches, their frames: plain and chosen, outer then
	// inner.
	swatchRadius int
	swatchFrames [2][2]*eimage.NineSlice
	frames       [2]*eimage.NineSlice // the game's swatch frames, plain and chosen
	marker       *ebiten.Image        // the game's marker, in the ring's place
	focusFrame   *eimage.NineSlice    // the game's frame of a part holding the focus
	tabOrder     int

	init      *MultiOnce
	container *Container
	wheel     *colorWheel
	square    *colorSquare  // in the wheel's place, with Square
	slider    *Slider       // of brightness, or of hue with Square
	track     *ebiten.Image // the slider's track, drawn once: black to white, tinted the color at full brightness, or every hue
	ring      *ebiten.Image // the ring that marks the color, drawn once
	ringOp    ebiten.DrawImageOptions

	// The frames of a part holding the focus, made as first drawn: the
	// wheel's ring, and the square's and swatches' edges, square then
	// rounded.
	focusRing  *ebiten.Image
	focusEdges [2]*eimage.NineSlice

	h, s, v        float64 // the color: hue from 0 to 1 around from red, saturation and value
	sliderDragging bool
}

// ColorPickerChangedEventArgs reports a color picked, and whether the wheel
// or the slider is still being dragged.
type ColorPickerChangedEventArgs struct {
	ColorPicker *ColorPicker
	Color       color.NRGBA
	Dragging    bool
}

// ColorPickerChangedHandlerFunc is a function told of a color picked
// (ColorPickerOpts.ChangedHandler).
type ColorPickerChangedHandlerFunc func(args *ColorPickerChangedEventArgs)

// ColorPickerOpt is an option of NewColorPicker: it configures the color
// picker.
type ColorPickerOpt func(p *ColorPicker)

// ColorPickerOptions is the type of ColorPickerOpts, whose methods are the
// options of NewColorPicker.
type ColorPickerOptions struct {
}

// ColorPickerOpts holds the options of NewColorPicker.
var ColorPickerOpts ColorPickerOptions

// trackSteps is how many shades the brightness slider's track holds.
const trackSteps = 64

// hueSteps is how many hues the hue slider of Square holds, a degree each.
const hueSteps = 360

// NewColorPicker makes a color picker with the given options: a wheel 160
// pixels across, its parts 8 pixels apart, at full brightness, unless they
// say otherwise.
func NewColorPicker(opts ...ColorPickerOpt) *ColorPicker {
	p := &ColorPicker{
		ChangedEvent: &event.Event{},
		init:         &MultiOnce{},
		wheelSize:    160,
		spacing:      8,
		v:            1,
	}
	p.init.Append(p.createWidget)
	for _, o := range opts {
		o(p)
	}
	return p
}

// WidgetOpts sets the options of the color picker's widget.
func (o ColorPickerOptions) WidgetOpts(opts ...Opt) ColorPickerOpt {
	return func(p *ColorPicker) {
		p.widgetOpts = append(p.widgetOpts, opts...)
	}
}

// WheelSize sets the wheel's diameter, or the square's side, in pixels; 160
// by default.
func (o ColorPickerOptions) WheelSize(size int) ColorPickerOpt {
	return func(p *ColorPicker) {
		p.wheelSize = size
	}
}

// Square makes the picker a square of saturations, left to right, and
// brightnesses, top to bottom, of one hue, with a slider of hues under it,
// in place of the wheel and the brightness slider.
func (o ColorPickerOptions) Square() ColorPickerOpt {
	return func(p *ColorPicker) {
		p.squared = true
	}
}

// Spacing sets the space between the wheel and the slider, in pixels; 8 by
// default.
func (o ColorPickerOptions) Spacing(spacing int) ColorPickerOpt {
	return func(p *ColorPicker) {
		p.spacing = spacing
	}
}

// InitialColor sets the color the picker starts with; white by default.
// Its alpha is ignored.
func (o ColorPickerOptions) InitialColor(c color.Color) ColorPickerOpt {
	return func(p *ColorPicker) {
		p.h, p.s, p.v = rgbToHSV(toNRGBA(c))
	}
}

// Swatches adds a row of square swatches, size pixels wide, of preset
// colors under the slider. Pressing one picks its color; the one of the
// color picked is framed in white over black.
func (o ColorPickerOptions) Swatches(size int, colors ...color.Color) ColorPickerOpt {
	return func(p *ColorPicker) {
		p.swatchSize = size
		for _, c := range colors {
			p.presets = append(p.presets, toNRGBA(c))
		}
	}
}

// Marker sets the image marking the color picked on the wheel or the
// square, drawn centered on it, in place of the ring the picker draws.
func (o ColorPickerOptions) Marker(marker *ebiten.Image) ColorPickerOpt {
	return func(p *ColorPicker) {
		p.marker = marker
	}
}

// FocusFrame sets the frame drawn over a part of the picker holding the
// focus, its wheel or square or a swatch, 4 pixels past its edge, in place
// of the picker's own: white over black, a pixel off the part, a ring
// around the wheel.
func (o ColorPickerOptions) FocusFrame(frame *eimage.NineSlice) ColorPickerOpt {
	return func(p *ColorPicker) {
		p.focusFrame = frame
	}
}

// TabOrder sets where the picker's parts, its wheel or square, its slider
// and its swatches, come in the focus order (Focuser.TabOrder); below 0,
// none of them takes the focus. 0 by default.
func (o ColorPickerOptions) TabOrder(order int) ColorPickerOpt {
	return func(p *ColorPicker) {
		p.tabOrder = order
	}
}

// SwatchFrames sets the frames drawn around the swatches, plain and for
// the color picked, in place of the picker's: each swatch's color is drawn
// over its frame, 4 pixels in from its edge.
func (o ColorPickerOptions) SwatchFrames(plain, chosen *eimage.NineSlice) ColorPickerOpt {
	return func(p *ColorPicker) {
		p.frames = [2]*eimage.NineSlice{plain, chosen}
	}
}

// SwatchRadius rounds the swatches' corners by radius pixels; they are
// square by default.
func (o ColorPickerOptions) SwatchRadius(radius int) ColorPickerOpt {
	return func(p *ColorPicker) {
		p.swatchRadius = radius
	}
}

// SliderHandle sets the image and the fixed size of the brightness slider's
// handle; without it, the slider takes them from the theme.
func (o ColorPickerOptions) SliderHandle(handle *ButtonImage, size int) ColorPickerOpt {
	return func(p *ColorPicker) {
		p.handleImage = handle
		p.handleSize = size
	}
}

// ChangedHandler sets a function told of each color picked (ChangedEvent).
func (o ColorPickerOptions) ChangedHandler(f ColorPickerChangedHandlerFunc) ColorPickerOpt {
	return func(p *ColorPicker) {
		p.ChangedEvent.AddHandler(event.WrapHandler(f))
	}
}

// Color returns the color picked.
func (p *ColorPicker) Color() color.NRGBA {
	return hsvToRGB(p.h, p.s, p.v)
}

// SetColor sets the color picked, telling of it (ChangedEvent) when it
// differs from the color picked before. Its alpha is ignored.
func (p *ColorPicker) SetColor(c color.Color) {
	p.init.Do()
	before := p.Color()
	p.take(toNRGBA(c))
	p.updateTrack()
	p.slider.Current = p.sliderValue()
	if p.Color() != before {
		p.fireChanged(false)
	}
}

// take makes c the color picked. A gray, which has no hue, keeps the hue
// picked, so a square stays on it.
func (p *ColorPicker) take(c color.NRGBA) {
	h, s, v := rgbToHSV(c)
	if s == 0 {
		h = p.h
	}
	p.h, p.s, p.v = h, s, v
}

// GetFocusers returns the picker's parts that take the focus.
func (p *ColorPicker) GetFocusers() []Focuser {
	p.init.Do()
	return p.container.GetFocusers()
}

// GetWidget returns the widget of the color picker's container.
func (p *ColorPicker) GetWidget() *Widget {
	p.init.Do()
	return p.container.GetWidget()
}

// PreferredSize is the preferred size of the color picker's parts, one
// under another.
func (p *ColorPicker) PreferredSize() (int, int) {
	p.init.Do()
	return p.container.PreferredSize()
}

// SetLocation places the color picker in rect.
func (p *ColorPicker) SetLocation(rect image.Rectangle) {
	p.init.Do()
	p.container.SetLocation(rect)
}

// RequestRelayout marks the color picker to be laid out again.
func (p *ColorPicker) RequestRelayout() {
	p.init.Do()
	p.container.RequestRelayout()
}

// SetupInputLayer adds the input layers of the color picker's parts.
func (p *ColorPicker) SetupInputLayer(layers *input.Layers) {
	p.init.Do()
	p.container.SetupInputLayer(layers)
}

// Validate validates the color picker's parts.
func (p *ColorPicker) Validate() {
	p.init.Do()
	p.container.Validate()
}

// Render draws the color picker's parts.
func (p *ColorPicker) Render(screen *ebiten.Image) {
	p.init.Do()
	p.container.Render(screen)
}

// Update updates the color picker's parts, picking a color as they are
// pressed, dragged or moved by the keys.
func (p *ColorPicker) Update(updObj *UpdateObject) {
	p.init.Do()
	p.container.Update(updObj)
}

func (p *ColorPicker) createWidget() {
	p.container = NewContainer(
		ContainerOpts.WidgetOpts(append([]Opt{Opts.TrackHover(true)}, p.widgetOpts...)...),
		ContainerOpts.Layout(NewRowLayout(RowLayoutOpts.Direction(DirectionVertical), RowLayoutOpts.Spacing(p.spacing))),
	)
	p.widgetOpts = nil

	if p.ring = p.marker; p.ring == nil {
		p.ring = ringImage(max(4, float64(p.wheelSize)/24))
	}
	steps, sliderMax := trackSteps, 255
	if p.squared {
		p.square = newColorSquare(p)
		p.container.AddChild(p.square)
		steps, sliderMax = hueSteps, hueSteps-1 // drawn once, so a shade a degree
		p.track = ebiten.NewImage(steps, 1)
		p.track.WritePixels(hueTrack())
	} else {
		p.wheel = newColorWheel(p)
		p.container.AddChild(p.wheel)
		p.track = ebiten.NewImage(steps, 1)
		p.track.WritePixels(greyTrack())
	}
	track := eimage.NewNineSlice(p.track, [3]int{0, steps, 0}, [3]int{0, 1, 0})
	sliderOpts := []SliderOpt{
		SliderOpts.Orientation(DirectionHorizontal),
		SliderOpts.MinMax(0, sliderMax),
		SliderOpts.InitialCurrent(p.sliderValue()),
		SliderOpts.TrackImage(&SliderTrackImage{Idle: track, Hover: track}),
		SliderOpts.WidgetOpts(Opts.LayoutData(RowLayoutData{Stretch: true})),
		SliderOpts.ChangedHandler(p.sliderChanged),
		SliderOpts.TabOrder(p.tabOrder),
	}
	if p.handleImage != nil {
		sliderOpts = append(sliderOpts, SliderOpts.HandleImage(p.handleImage), SliderOpts.FixedHandleSize(p.handleSize))
	}
	p.slider = NewSlider(sliderOpts...)
	p.container.AddChild(p.slider)
	p.updateTrack()

	if len(p.presets) > 0 {
		if p.frames[0] != nil {
			p.swatchFrames = [2][2]*eimage.NineSlice{{p.frames[0], nil}, {p.frames[1], nil}}
		} else if r := p.swatchRadius; r > 0 {
			for chosen, colors := range [2][2]color.NRGBA{
				{{0x60, 0x60, 0x60, 0xff}, {0x60, 0x60, 0x60, 0xff}},
				{{0xff, 0xff, 0xff, 0xff}, {A: 0xff}},
			} {
				p.swatchFrames[chosen][0] = eimage.NewNineSliceRounded(colors[0], r, nil, 0)
				p.swatchFrames[chosen][1] = eimage.NewNineSliceRounded(colors[1], max(r-2, 0), nil, 0)
			}
		}
		row := NewContainer(ContainerOpts.Layout(NewRowLayout(RowLayoutOpts.Spacing(p.spacing))))
		for _, c := range p.presets {
			row.AddChild(newColorSwatch(p, c))
		}
		p.container.AddChild(row)
	}
}

// sliderValue is the slider's place for the color's brightness, or for its
// hue with Square.
func (p *ColorPicker) sliderValue() int {
	if p.squared {
		return int(math.Round(p.h*hueSteps)) % hueSteps
	}
	return int(math.Round(p.v * 255))
}

// sliderChanged takes a brightness, or a hue with Square, from the slider.
// The slider also reports values set by SetColor, which change nothing.
func (p *ColorPicker) sliderChanged(args *SliderChangedEventArgs) {
	value := &p.v
	x := float64(args.Current) / 255
	if p.squared {
		value, x = &p.h, float64(args.Current)/hueSteps
	}
	ended := p.sliderDragging && !args.Dragging
	p.sliderDragging = args.Dragging
	if x == *value && !ended {
		return
	}
	*value = x
	p.fireChanged(args.Dragging)
}

// pick takes a hue and saturation from the wheel, keeping the brightness,
// or full brightness from black, where no hue shows.
func (p *ColorPicker) pick(h, s float64) {
	p.h, p.s = h, s
	if p.v == 0 {
		p.v = 1
		p.slider.Current = p.sliderValue()
	}
	p.updateTrack()
}

// pickSV takes a saturation and a brightness from the square, keeping the
// hue.
func (p *ColorPicker) pickSV(s, v float64) {
	p.s, p.v = s, v
}

// choose picks a swatch's color, telling of it when it differs from the
// color picked before.
func (p *ColorPicker) choose(c color.NRGBA) {
	before := p.Color()
	p.take(c)
	p.updateTrack()
	p.slider.Current = p.sliderValue()
	if p.Color() != before {
		p.fireChanged(false)
	}
}

func (p *ColorPicker) fireChanged(dragging bool) {
	event.FireNew(p.ChangedEvent, p.GetWidget().Queue(), ColorPickerChangedEventArgs{ColorPicker: p, Color: p.Color(), Dragging: dragging})
}

// updateTrack tints the brightness slider's track, black to white, the
// color's hue and saturation at full brightness: each shade is then the
// color at its brightness, as a color's brightness scales its red, green
// and blue. The hue slider's track of Square never changes.
func (p *ColorPicker) updateTrack() {
	if p.squared {
		return
	}
	c := hsvToRGB(p.h, p.s, 1) // by its channels: a color.Color would allocate
	p.slider.trackTint.Reset()
	p.slider.trackTint.Scale(float32(c.R)/0xff, float32(c.G)/0xff, float32(c.B)/0xff, 1)
}

// colorField is the part of a picker picked by pressing it or dragging
// across it, or by the directions while it holds the focus: its wheel or
// its square, as wide and tall as WheelSize, which is its shape.
type colorField struct {
	widget   *Widget
	picker   *ColorPicker
	shape    fieldShape
	dragging bool
	at       image.Point // where it last picked, while dragging
	op       ebiten.DrawImageOptions
	focused  bool
	focusMap map[FocusDirection]Focuser
}

// fieldShape is a field's shape, the wheel or the square, the focus stop
// it is: the two values it picks, hue and saturation or saturation and
// brightness, where they lie and what lies at a point, from the field's
// top left corner.
type fieldShape interface {
	Focuser
	values() (a, b float64)
	valuesAt(x, y float64) (a, b float64) // a point past the field's edge takes the edge's
	markerAt() (x, y float64)
	moveBy(dx, dy float64) (x, y float64) // the marker moved, kept in the field along its row or column
	pick(a, b float64)
}

// newColorField returns a field of p of the shape given. A press picks and
// shows the color under it; the drag tells each color it picks after
// (ChangedEvent, Dragging), and its end the color picked, once.
func newColorField(p *ColorPicker, shape fieldShape) *colorField {
	f := &colorField{widget: NewWidget(), picker: p, shape: shape}
	f.widget.MouseButtonPressedEvent.AddHandler(event.WrapHandler(func(a *MouseButtonPressedEventArgs) {
		if a.Button == ebiten.MouseButtonLeft { // a disabled field gets no presses
			f.dragging, f.at = true, image.Pt(a.OffsetX, a.OffsetY)
			f.pickAt(a.OffsetX, a.OffsetY)
		}
	}))
	return f
}

func (f *colorField) GetWidget() *Widget { return f.widget }

func (f *colorField) PreferredSize() (int, int) { return f.picker.wheelSize, f.picker.wheelSize }

func (f *colorField) SetLocation(rect image.Rectangle) { f.widget.Rect = rect }

func (f *colorField) Validate() {}

func (f *colorField) Focus(focused bool) {
	if focused != f.focused { // a change of the focus only
		f.widget.FireFocusEvent(f.shape, focused, image.Point{-1, -1})
	}
	f.focused = focused
}

func (f *colorField) IsFocused() bool { return f.focused }

func (f *colorField) TabOrder() int { return f.picker.tabOrder }

func (f *colorField) GetFocus(direction FocusDirection) Focuser { return f.focusMap[direction] }

func (f *colorField) AddFocus(direction FocusDirection, focus Focuser) {
	if f.focusMap == nil {
		f.focusMap = map[FocusDirection]Focuser{}
	}
	f.focusMap[direction] = focus
}

// pickAt picks the color under the pixel x, y from the field's top left
// corner.
func (f *colorField) pickAt(x, y int) {
	f.shape.pick(f.shape.valuesAt(float64(x)+0.5, float64(y)+0.5))
}

// Update follows a drag that began on the field, picking under the pointer
// as it moves while the field shows and is enabled, until its widget's
// press ends: released, or the field hidden or out of its UI meanwhile.
// Not dragged, it moves its marker by the directions while it holds the
// focus.
func (f *colorField) Update(updObj *UpdateObject) {
	f.widget.Update(updObj) // ends the press, released or lost
	if !f.dragging {
		if f.focused { // the UI moves the focus off a field hidden or disabled
			f.takeDirections(updObj.Actions)
		}
		return
	}
	p := f.picker
	if !f.widget.mouseLeftPressedInside {
		f.dragging = false
		p.fireChanged(false)
		return
	}
	at := f.widget.cursorOffset()
	if at == f.at || !f.widget.IsVisible() || f.widget.IsDisabled() {
		return
	}
	f.at = at
	before := p.Color()
	f.pickAt(at.X, at.Y)
	if p.Color() != before {
		p.fireChanged(true)
	}
}

// takeDirections moves the marker a step, a 32nd of the field, for each
// direction given that moves it, along its row or column, taking it; one
// that moves it no more, at the field's edge, it leaves, for a gamepad to
// move the focus on. It tells of the color picked, once, done.
func (f *colorField) takeDirections(actions *Actions) {
	if !actions.Any() {
		return
	}
	step := float64(max(1, f.picker.wheelSize/32))
	moved := false
	for _, d := range [...]struct {
		action Action
		dx, dy float64
	}{{ActionUp, 0, -1}, {ActionDown, 0, 1}, {ActionLeft, -1, 0}, {ActionRight, 1, 0}} {
		a, b := f.shape.valuesAt(f.shape.moveBy(d.dx*step, d.dy*step))
		a0, b0 := f.shape.values()
		if (math.Abs(a-a0) > 1e-9 || math.Abs(b-b0) > 1e-9) && actions.Take(d.action) {
			f.shape.pick(a, b)
			moved = true
		}
	}
	if moved {
		f.picker.fireChanged(false)
	}
}

// colorWheel is the picker's disc of hues and saturations, drawn once, with
// a ring where the color lies.
type colorWheel struct {
	*colorField
	disc *ebiten.Image
}

func newColorWheel(p *ColorPicker) *colorWheel {
	w := &colorWheel{disc: wheelDisc(p.wheelSize)}
	w.colorField = newColorField(p, w)
	return w
}

func (w *colorWheel) Render(screen *ebiten.Image) {
	w.widget.Render(screen)
	r := w.widget.Rect
	w.op.GeoM.Reset()
	w.op.GeoM.Translate(float64(r.Min.X), float64(r.Min.Y))
	w.op.ColorScale.Reset()
	if w.widget.IsDisabled() {
		w.op.ColorScale.ScaleAlpha(0.35)
	}
	screen.DrawImage(w.disc, &w.op)

	x, y := w.markerAt()
	w.picker.drawRing(screen, float64(r.Min.X)+x, float64(r.Min.Y)+y)
	if w.focused {
		n := w.picker.wheelSize
		w.picker.drawFocusRing(screen, image.Rectangle{Min: r.Min, Max: r.Min.Add(image.Pt(n, n))})
	}
}

func (w *colorWheel) values() (h, s float64) { return w.picker.h, w.picker.s }

// valuesAt returns the hue and saturation at a point from the wheel's top
// left corner; a point past the rim takes the rim's.
func (w *colorWheel) valuesAt(x, y float64) (h, s float64) {
	r := float64(w.picker.wheelSize) / 2
	dx, dy := x-r, r-y
	h = math.Atan2(dy, dx) / (2 * math.Pi)
	return h - math.Floor(h), min(1, math.Hypot(dx, dy)/r)
}

// markerAt returns where the color lies, from the wheel's top left corner.
func (w *colorWheel) markerAt() (x, y float64) {
	r := float64(w.picker.wheelSize) / 2
	h, s := w.picker.h, w.picker.s
	return r + s*r*math.Cos(2*math.Pi*h), r - s*r*math.Sin(2*math.Pi*h)
}

// moveBy returns the marker moved by dx or dy, kept on the disc along its
// row or column: at the rim, a move out of it goes nowhere.
func (w *colorWheel) moveBy(dx, dy float64) (x, y float64) {
	r := float64(w.picker.wheelSize) / 2
	x, y = w.markerAt()
	if dx != 0 {
		half := math.Sqrt(max(0, r*r-(y-r)*(y-r)))
		x = min(r+half, max(r-half, x+dx))
	}
	if dy != 0 {
		half := math.Sqrt(max(0, r*r-(x-r)*(x-r)))
		y = min(r+half, max(r-half, y+dy))
	}
	return x, y
}

func (w *colorWheel) pick(h, s float64) { w.picker.pick(h, s) }

// ringImage returns the ring that marks the color, of radius r (ringPixels).
// Its pixels are worked out once: stroked with vector each frame, its two
// circles cost a frame about 0.1 ms on Ebitengine 2.10.6, and before 2.10.5
// far more, with a gap where they close.
func ringImage(r float64) *ebiten.Image {
	pix, size := ringPixels(r)
	img := ebiten.NewImage(size, size)
	img.WritePixels(pix)
	return img
}

// ringPixels returns the premultiplied pixels of a ring of radius r, centered
// in a square size pixels wide: a white line 1.5 pixels wide on a black one
// 3 wide, smoothed over a pixel.
func ringPixels(r float64) (pix []byte, size int) {
	size = int(math.Ceil(2*r + 5)) // the black line's half width and a pixel of smoothing on each side
	pix = make([]byte, 4*size*size)
	c := float64(size) / 2
	cover := func(halfWidth, d float64) float64 { return min(1, max(0, halfWidth+0.5-d)) }
	for y := range size {
		for x := range size {
			d := math.Abs(math.Hypot(float64(x)+0.5-c, float64(y)+0.5-c) - r)
			white, black := cover(0.75, d), cover(1.5, d)
			a := white + black*(1-white) // white over black
			i := 4 * (y*size + x)
			w := uint8(math.Round(255 * white))
			pix[i], pix[i+1], pix[i+2], pix[i+3] = w, w, w, uint8(math.Round(255*a))
		}
	}
	return pix, size
}

// drawFocus frames rect, a part holding the focus, rounded by radius: the
// game's FocusFrame 4 pixels past it, else white over black, 3 pixels wide
// a pixel off its edge.
func (p *ColorPicker) drawFocus(screen *ebiten.Image, rect image.Rectangle, radius int) {
	if p.focusFrame != nil {
		drawAt(screen, p.focusFrame, rect.Inset(-4))
		return
	}
	rounded := 0
	if radius > 0 {
		rounded = 1
	}
	if p.focusEdges[rounded] == nil {
		p.focusEdges[rounded] = focusEdge(radius)
	}
	drawAt(screen, p.focusEdges[rounded], rect.Inset(-4))
}

// focusEdge returns the frame of a part holding the focus, rounded by
// radius around it, as one image: a black line 3 pixels wide, its corners
// rounded by radius and 4 pixels, under a white one a pixel wide down its
// middle, the part 4 pixels in.
func focusEdge(radius int) *eimage.NineSlice {
	outer, inner := 0, 0
	if radius > 0 {
		outer, inner = radius+4, radius+3
	}
	corner := max(outer, 3)
	size := 2*corner + 1
	img := ebiten.NewImage(size, size)
	drawAt(img, eimage.NewNineSliceRounded(color.Transparent, outer, color.Black, 3), image.Rect(0, 0, size, size))
	drawAt(img, eimage.NewNineSliceRounded(color.Transparent, inner, color.White, 1), image.Rect(1, 1, size-1, size-1))
	return eimage.NewNineSlice(img, [3]int{corner, 1, corner}, [3]int{corner, 1, corner})
}

// drawFocusRing frames disc, the wheel's square, holding the focus: the
// game's FocusFrame 4 pixels past it, else a ring a pixel off its rim, as
// the marker is drawn.
func (p *ColorPicker) drawFocusRing(screen *ebiten.Image, disc image.Rectangle) {
	if p.focusFrame != nil {
		drawAt(screen, p.focusFrame, disc.Inset(-4))
		return
	}
	if p.focusRing == nil {
		p.focusRing = ringImage(float64(disc.Dx())/2 + 2.5)
	}
	c := float64(disc.Dx()) / 2
	half := float64(p.focusRing.Bounds().Dx()) / 2
	p.ringOp.GeoM.Reset()
	p.ringOp.GeoM.Translate(float64(disc.Min.X)+c-half, float64(disc.Min.Y)+c-half)
	screen.DrawImage(p.focusRing, &p.ringOp)
}

// drawRing draws the ring centered on x, y.
func (p *ColorPicker) drawRing(screen *ebiten.Image, x, y float64) {
	half := float64(p.ring.Bounds().Dx()) / 2
	p.ringOp.GeoM.Reset()
	p.ringOp.GeoM.Translate(x-half, y-half)
	screen.DrawImage(p.ring, &p.ringOp)
}

// colorSquare is the picker's square of saturations, left to right, and
// brightnesses, top to bottom, of the color's hue, with a ring where the
// color lies. It is drawn as the hue, under white fading out across it and
// black fading in down it, which is the hue at each saturation and
// brightness: a change of hue draws nothing new.
type colorSquare struct {
	*colorField
	across, down *ebiten.Image // the white and the black, a pixel thick
	fill         *ebiten.Image // a white pixel, tinted the hue
}

func newColorSquare(p *ColorPicker) *colorSquare {
	n := p.wheelSize
	across, down := make([]byte, 4*n), make([]byte, 4*n)
	for i := range n {
		white := uint8(math.Round(255 * (1 - float64(i)/float64(max(1, n-1)))))
		black := uint8(math.Round(255 * float64(i) / float64(max(1, n-1))))
		across[4*i], across[4*i+1], across[4*i+2], across[4*i+3] = white, white, white, white // premultiplied
		down[4*i+3] = black
	}
	s := &colorSquare{across: ebiten.NewImage(n, 1), down: ebiten.NewImage(1, n), fill: eimage.NewImageColor(color.White)}
	s.across.WritePixels(across)
	s.down.WritePixels(down)
	s.colorField = newColorField(p, s)
	return s
}

func (s *colorSquare) Render(screen *ebiten.Image) {
	s.widget.Render(screen)
	r := s.widget.Rect
	alpha := float32(1)
	if s.widget.IsDisabled() {
		alpha = 0.35
	}
	hue := hsvToRGB(s.picker.h, 1, 1)
	s.draw(screen, s.fill, float32(hue.R)/0xff, float32(hue.G)/0xff, float32(hue.B)/0xff, alpha)
	s.draw(screen, s.across, 1, 1, 1, alpha)
	s.draw(screen, s.down, 1, 1, 1, alpha)

	x, y := s.markerAt()
	s.picker.drawRing(screen, float64(r.Min.X)+x, float64(r.Min.Y)+y)
	if s.focused {
		s.picker.drawFocus(screen, r, 0)
	}
}

// draw draws img stretched over the square, tinted r, g, b, at alpha.
func (s *colorSquare) draw(screen, img *ebiten.Image, r, g, b, alpha float32) {
	rect, size := s.widget.Rect, img.Bounds()
	s.op.GeoM.Reset()
	s.op.GeoM.Scale(float64(rect.Dx())/float64(size.Dx()), float64(rect.Dy())/float64(size.Dy()))
	s.op.GeoM.Translate(float64(rect.Min.X), float64(rect.Min.Y))
	s.op.ColorScale.Reset()
	s.op.ColorScale.Scale(r, g, b, 1)
	s.op.ColorScale.ScaleAlpha(alpha)
	screen.DrawImage(img, &s.op)
}

func (s *colorSquare) values() (sat, v float64) { return s.picker.s, s.picker.v }

// valuesAt returns the saturation and the brightness at a point from the
// square's top left corner; a point past its edges takes the edges'.
func (s *colorSquare) valuesAt(x, y float64) (sat, v float64) {
	r := s.widget.Rect
	clamp := func(f float64) float64 { return min(1, max(0, f)) }
	return clamp(x / float64(max(1, r.Dx()))), clamp(1 - y/float64(max(1, r.Dy())))
}

// markerAt returns where the color lies, from the square's top left
// corner.
func (s *colorSquare) markerAt() (x, y float64) {
	r := s.widget.Rect
	return s.picker.s * float64(r.Dx()), (1 - s.picker.v) * float64(r.Dy())
}

// moveBy returns the marker moved by dx and dy; valuesAt keeps it in the
// square.
func (s *colorSquare) moveBy(dx, dy float64) (x, y float64) {
	x, y = s.markerAt()
	return x + dx, y + dy
}

func (s *colorSquare) pick(sat, v float64) { s.picker.pickSV(sat, v) }

// greyTrack returns the pixels of the brightness slider's track: black to
// white in trackSteps shades.
func greyTrack() []byte {
	pix := make([]byte, 4*trackSteps)
	for x := range trackSteps {
		g := byte(math.Round(float64(x) * 255 / (trackSteps - 1)))
		pix[4*x], pix[4*x+1], pix[4*x+2], pix[4*x+3] = g, g, g, 0xff
	}
	return pix
}

// hueTrack returns the pixels of the hue slider's track, hueSteps wide:
// every hue, a degree a pixel, from red, the slider's 0.
func hueTrack() []byte {
	pix := make([]byte, 4*hueSteps)
	for x := range hueSteps {
		c := hsvToRGB(float64(x)/hueSteps, 1, 1)
		pix[4*x], pix[4*x+1], pix[4*x+2], pix[4*x+3] = c.R, c.G, c.B, 0xff
	}
	return pix
}

// colorSwatch is a square of a preset color, framed in white over black
// while it is the color picked and in gray otherwise. It takes the focus;
// the Press command or Activate picks its color.
type colorSwatch struct {
	widget   *Widget
	picker   *ColorPicker
	color    color.NRGBA
	fill     *eimage.NineSlice // the color, rounded; nil for square swatches
	focused  bool
	focusMap map[FocusDirection]Focuser
}

func newColorSwatch(p *ColorPicker, c color.NRGBA) *colorSwatch {
	s := &colorSwatch{widget: NewWidget(), picker: p, color: c}
	switch {
	case p.swatchRadius > 0:
		s.fill = eimage.NewNineSliceRounded(c, max(p.swatchRadius-4, 0), nil, 0)
	case p.frames[0] != nil:
		s.fill = eimage.NewNineSliceColor(c)
	}
	s.widget.MouseButtonPressedEvent.AddHandler(event.WrapHandler(func(a *MouseButtonPressedEventArgs) {
		if a.Button == ebiten.MouseButtonLeft { // a disabled swatch gets no presses
			p.choose(s.color)
		}
	}))
	return s
}

func (s *colorSwatch) GetWidget() *Widget { return s.widget }

func (s *colorSwatch) PreferredSize() (int, int) { return s.picker.swatchSize, s.picker.swatchSize }

func (s *colorSwatch) SetLocation(rect image.Rectangle) { s.widget.Rect = rect }

func (s *colorSwatch) Validate() {}

func (s *colorSwatch) Update(updObj *UpdateObject) {
	s.widget.Update(updObj)
	if s.focused && s.widget.Input().CommandJustPressed(input.CommandPress) {
		s.Click()
	}
}

// Click picks the swatch's color, as a press on it does.
func (s *colorSwatch) Click() { s.picker.choose(s.color) }

func (s *colorSwatch) Focus(focused bool) {
	if focused != s.focused { // a change of the focus only
		s.widget.FireFocusEvent(s, focused, image.Point{-1, -1})
	}
	s.focused = focused
}

func (s *colorSwatch) IsFocused() bool { return s.focused }

func (s *colorSwatch) TabOrder() int { return s.picker.tabOrder }

func (s *colorSwatch) GetFocus(direction FocusDirection) Focuser { return s.focusMap[direction] }

func (s *colorSwatch) AddFocus(direction FocusDirection, focus Focuser) {
	if s.focusMap == nil {
		s.focusMap = map[FocusDirection]Focuser{}
	}
	s.focusMap[direction] = focus
}

// chosen reports whether the swatch's color is the color picked.
func (s *colorSwatch) chosen() bool { return s.picker.Color() == s.color }

func (s *colorSwatch) Render(screen *ebiten.Image) {
	s.widget.Render(screen)
	if s.fill != nil {
		chosen := 0
		if s.chosen() {
			chosen = 1
		}
		s.drawRounded(screen, s.picker.swatchFrames[chosen][0], 0)
		s.drawRounded(screen, s.picker.swatchFrames[chosen][1], 2)
		s.drawRounded(screen, s.fill, 4)
		s.drawFocus(screen)
		return
	}
	outer, inner := color.NRGBA{0x60, 0x60, 0x60, 0xff}, color.NRGBA{0x60, 0x60, 0x60, 0xff}
	if s.chosen() {
		outer, inner = color.NRGBA{0xff, 0xff, 0xff, 0xff}, color.NRGBA{A: 0xff}
	}
	r := s.widget.Rect
	fill := func(inset int, c color.NRGBA) {
		x, y := float32(r.Min.X+inset), float32(r.Min.Y+inset)
		w, h := float32(r.Dx()-2*inset), float32(r.Dy()-2*inset)
		if w > 0 && h > 0 {
			vector.FillRect(screen, x, y, w, h, c, false)
		}
	}
	fill(0, outer)
	fill(2, inner)
	fill(4, s.color)
	s.drawFocus(screen)
}

// drawFocus frames the swatch while it holds the focus.
func (s *colorSwatch) drawFocus(screen *ebiten.Image) {
	if s.focused {
		s.picker.drawFocus(screen, s.widget.Rect, s.picker.swatchRadius)
	}
}

// drawRounded draws a rounded layer of the swatch, inset pixels inside its
// edge.
func (s *colorSwatch) drawRounded(screen *ebiten.Image, n *eimage.NineSlice, inset int) {
	r := s.widget.Rect.Inset(inset)
	if r.Empty() || n == nil {
		return
	}
	n.Draw(screen, r.Dx(), r.Dy(), func(opts *ebiten.DrawImageOptions) {
		opts.GeoM.Translate(float64(r.Min.X), float64(r.Min.Y))
	})
}

// wheelDisc draws a disc size pixels wide of every hue around and every
// saturation outward at full brightness, its rim smoothed over a pixel.
func wheelDisc(size int) *ebiten.Image {
	pix := make([]byte, 4*size*size)
	r := float64(size) / 2
	for y := range size {
		for x := range size {
			dx, dy := float64(x)+0.5-r, r-(float64(y)+0.5)
			d := math.Hypot(dx, dy) / r
			if d > 1 {
				continue
			}
			c := hsvToRGB(math.Atan2(dy, dx)/(2*math.Pi), d, 1)
			edge := min(1, (1-d)*r)
			i := 4 * (y*size + x)
			pix[i], pix[i+1], pix[i+2], pix[i+3] = uint8(float64(c.R)*edge), uint8(float64(c.G)*edge), uint8(float64(c.B)*edge), uint8(255*edge)
		}
	}
	disc := ebiten.NewImage(size, size)
	disc.WritePixels(pix)
	return disc
}

// hsvToRGB returns the opaque color of a hue, from 0 to 1 around from red,
// a saturation and a value, both from 0 to 1.
func hsvToRGB(h, s, v float64) color.NRGBA {
	h = (h - math.Floor(h)) * 6
	sector := math.Floor(h)
	f := h - sector
	p, q, t := v*(1-s), v*(1-s*f), v*(1-s*(1-f))
	var r, g, b float64
	switch int(sector) % 6 {
	case 0:
		r, g, b = v, t, p
	case 1:
		r, g, b = q, v, p
	case 2:
		r, g, b = p, v, t
	case 3:
		r, g, b = p, q, v
	case 4:
		r, g, b = t, p, v
	default:
		r, g, b = v, p, q
	}
	channel := func(x float64) uint8 { return uint8(math.Round(x * 255)) }
	return color.NRGBA{R: channel(r), G: channel(g), B: channel(b), A: 0xff}
}

// rgbToHSV returns a color's hue, from 0 to 1 around from red, its
// saturation and its value; gray has hue 0.
func rgbToHSV(c color.NRGBA) (h, s, v float64) {
	r, g, b := float64(c.R)/255, float64(c.G)/255, float64(c.B)/255
	hi, lo := max(r, g, b), min(r, g, b)
	v = hi
	if hi == 0 {
		return 0, 0, 0
	}
	s = (hi - lo) / hi
	if hi == lo {
		return 0, s, v
	}
	switch hi {
	case r:
		h = (g - b) / (hi - lo)
	case g:
		h = 2 + (b-r)/(hi-lo)
	default:
		h = 4 + (r-g)/(hi-lo)
	}
	h /= 6
	return h - math.Floor(h), s, v
}
