package widget

import (
	img "image"
	"image/color"
	"math"

	"github.com/ebitenui/ebitenui/event"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// knobDrag is how far, in pixels, a drag turns a knob across its range;
// knobSlop how far a press moves before it turns it, so a click turns
// nothing.
const (
	knobDrag = 200
	knobSlop = 4
)

// KnobDrag is how a drag turns a knob.
type KnobDrag int

const (
	// KnobDragLinear turns it up as dragged up or right and down as
	// dragged down or left, the two adding, its whole range in 200 pixels,
	// once the press has moved a few pixels, so a click turns nothing; back
	// where pressed, it is back at the value it had.
	KnobDragLinear KnobDrag = iota
	// KnobDragCircular has it point where the pointer is around its middle,
	// from its press on, as a dial turned by hand. Near its middle the
	// pointer turns it nothing; in the gap at its bottom it holds the end
	// nearer, and it never wraps across the gap from one end to the other.
	KnobDragCircular
)

// Drag sets how a drag turns the knob: up or right, down or left, by
// default (KnobDragLinear).
func (o KnobOptions) Drag(d KnobDrag) KnobOpt {
	return func(k *Knob) { k.drag = d }
}

// A knob's range turns from knobStart, in turns from the top clockwise,
// through knobSweep of a turn: from -135 degrees to 135.
const (
	knobStart = -0.375
	knobSweep = 0.75
)

// KnobImage is a knob's face for each state: Idle, Hover while hovered or
// focused, Pressed while turned by a drag, Disabled; one not given is
// Idle.
type KnobImage struct {
	Idle, Hover, Pressed, Disabled *ebiten.Image
}

func (i *KnobImage) over(base *KnobImage) *KnobImage {
	return overlay(i, base, func(m, i *KnobImage) {
		m.Idle, m.Hover = first(i.Idle, m.Idle), first(i.Hover, m.Hover)
		m.Pressed, m.Disabled = first(i.Pressed, m.Pressed), first(i.Disabled, m.Disabled)
	})
}

// KnobParams are a knob's look: its face, the indicator turned on it with
// its value, pointing up at the middle of its range, the arcs around it of
// its range (TrackColor) and up to its value (FillColor), ArcWidth wide,
// and its size across. Without a face or an indicator it draws its own
// once (NewKnobFace, NewKnobIndicator), in FaceColor and IndicatorColor.
type KnobParams struct {
	Face           *KnobImage
	Indicator      *ebiten.Image
	FaceColor      color.Color
	IndicatorColor color.Color
	TrackColor     color.Color
	FillColor      color.Color
	ArcWidth       *int
	Size           *int
}

func (p *KnobParams) over(base *KnobParams) *KnobParams {
	return overlay(p, base, func(m, p *KnobParams) {
		m.Face, m.Indicator = p.Face.over(m.Face), first(p.Indicator, m.Indicator)
		m.FaceColor, m.IndicatorColor = first(p.FaceColor, m.FaceColor), first(p.IndicatorColor, m.IndicatorColor)
		m.TrackColor, m.FillColor = first(p.TrackColor, m.TrackColor), first(p.FillColor, m.FillColor)
		m.ArcWidth, m.Size = first(p.ArcWidth, m.ArcWidth), first(p.Size, m.Size)
	})
}

// NewKnobFace draws a knob's face once: a circle size pixels across in c.
func NewKnobFace(size int, c color.Color) *ebiten.Image {
	i := ebiten.NewImage(size, size)
	r := float32(size) / 2
	vector.FillCircle(i, r, r, r, c, true)
	return i
}

// NewKnobIndicator draws a knob's indicator once: a line, pointing up,
// from near the middle of a face size pixels across to near its edge, in c.
func NewKnobIndicator(size int, c color.Color) *ebiten.Image {
	i := ebiten.NewImage(size, size)
	s, w := float32(size), max(2, float32(size)/12)
	vector.StrokeLine(i, s/2, s*0.45, s/2, s*0.12, w, c, true)
	return i
}

// KnobChangedEventArgs tell of a knob's value changed.
type KnobChangedEventArgs struct {
	Knob     *Knob
	Current  int
	Dragging bool
}

// Knob picks a number between its Min and Max by turning, as a dial does:
// dragged up it turns up and down down, its whole range in 200 pixels, or
// with KnobDragCircular it points where the pointer is; a notch of the wheel and Left and Right while focused turn
// it a step. Its indicator points from -135 degrees at its Min to 135 at
// its Max, an arc around it filling up to its value. It tells of each
// value it reaches (ChangedEvent), and draws its face and indicator once
// for its look.
type Knob struct {
	definedParams  KnobParams
	computedParams KnobParams

	Min, Max, Current int
	// ChangedEvent tells of the value changed, by the player or the game,
	// as it is seen in an update, with KnobChangedEventArgs.
	ChangedEvent *event.Event

	step        int
	drag        KnobDrag
	pressed     bool // a circular knob's press, not yet followed
	lastCurrent int
	dragging    bool
	pressAt     img.Point // where the drag began
	pressedAt   float64   // the value then, 0 to 1 across the range
	turning     bool      // the drag moved past knobSlop: it turns the knob
	wheel       scrollRest
	hovering    bool
	focused     bool
	tabOrder    int
	focusMap    map[FocusDirection]Focuser

	drawn    KnobImage     // the faces it drew, when its look gives none
	pointer  *ebiten.Image // the indicator it drew, when its look gives none
	drawnFor knobDrawn
	track    arcDraw
	fill     arcDraw
	op       ebiten.DrawImageOptions

	widgetOpts []Opt
	init       *MultiOnce
	widget     *Widget
}

// knobDrawn is what a knob's own face and indicator were drawn for.
type knobDrawn struct {
	size             int
	face, indicator  [4]uint32
	faceGiven, given bool
}

// KnobOpt is an option of NewKnob: it configures the knob.
type KnobOpt func(k *Knob)

// KnobOptions is the type of KnobOpts, whose methods are the options of
// NewKnob.
type KnobOptions struct{}

// KnobOpts holds the options of NewKnob.
var KnobOpts KnobOptions

// NewKnob makes a knob from 0 to 100 unless MinMax says otherwise, at its
// Min unless InitialCurrent says otherwise, turning a step of 1.
func NewKnob(opts ...KnobOpt) *Knob {
	const notGiven = math.MinInt // no InitialCurrent
	k := &Knob{Max: 100, Current: notGiven, step: 1, ChangedEvent: &event.Event{}, init: &MultiOnce{}, focusMap: map[FocusDirection]Focuser{}}
	k.init.Append(k.createWidget)
	for _, o := range opts {
		o(k)
	}
	if k.Current == notGiven {
		k.Current = k.Min
	}
	k.lastCurrent = k.Current
	return k
}

// MinMax sets the knob's range, from lowest to highest; 0 to 100 by
// default.
func (o KnobOptions) MinMax(lowest, highest int) KnobOpt {
	return func(k *Knob) { k.Min, k.Max = lowest, highest }
}

// InitialCurrent sets the knob's value as it is made, told of by no event;
// its Min by default.
func (o KnobOptions) InitialCurrent(v int) KnobOpt {
	return func(k *Knob) { k.Current = v }
}

// Step sets how far a notch of the wheel and a key turn the knob.
func (o KnobOptions) Step(step int) KnobOpt {
	return func(k *Knob) { k.step = step }
}

// Params sets the knob's look over its theme's KnobTheme.
func (o KnobOptions) Params(p *KnobParams) KnobOpt {
	return func(k *Knob) { k.definedParams = *p }
}

// TabOrder sets the knob's place in the focus order; below 0 it takes no
// focus.
func (o KnobOptions) TabOrder(order int) KnobOpt {
	return func(k *Knob) { k.tabOrder = order }
}

// ChangedHandler is told of each value the knob reaches.
func (o KnobOptions) ChangedHandler(f func(args *KnobChangedEventArgs)) KnobOpt {
	return func(k *Knob) {
		k.ChangedEvent.AddHandler(event.WrapHandler(f))
	}
}

// WidgetOpts sets the options of the knob's widget.
func (o KnobOptions) WidgetOpts(opts ...Opt) KnobOpt {
	return func(k *Knob) { k.widgetOpts = append(k.widgetOpts, opts...) }
}

// GetWidget returns the knob's widget.
func (k *Knob) GetWidget() *Widget {
	k.init.Do()
	return k.widget
}

// Focus gives the knob the focus, or takes it away.
func (k *Knob) Focus(focused bool) {
	k.init.Do()
	if focused != k.focused {
		k.widget.FireFocusEvent(k, focused, img.Point{-1, -1})
	}
	k.focused = focused
}

// IsFocused reports whether the knob has the focus.
func (k *Knob) IsFocused() bool { return k.focused }

// TabOrder returns the knob's place in the focus order.
func (k *Knob) TabOrder() int { return k.tabOrder }

// GetFocus returns the widget the focus moves to from the knob in
// direction, as AddFocus set it, or nil.
func (k *Knob) GetFocus(direction FocusDirection) Focuser { return k.focusMap[direction] }

// AddFocus sets the widget the focus moves to from the knob in direction.
func (k *Knob) AddFocus(direction FocusDirection, focus Focuser) { k.focusMap[direction] = focus }

// Angle is where the indicator points, in radians from straight up
// clockwise: -3π/4 at the knob's Min, 3π/4 at its Max.
func (k *Knob) Angle() float64 {
	return 2 * math.Pi * (knobStart + knobSweep*k.across())
}

// across is the value's place across the range, from 0 to 1.
func (k *Knob) across() float64 {
	if k.Max <= k.Min {
		return 0
	}
	return min(1, max(0, float64(k.Current-k.Min)/float64(k.Max-k.Min)))
}

// Validate takes the knob's look, its params over its theme's KnobTheme
// over defaults, drawing its own face and indicator when what they show
// changed.
func (k *Knob) Validate() {
	k.init.Do()
	var themed *KnobParams
	defaults := &KnobParams{FaceColor: color.NRGBA{120, 120, 120, 255}, IndicatorColor: color.White,
		TrackColor: color.NRGBA{80, 80, 80, 255}, FillColor: color.White, ArcWidth: new(4), Size: new(48)}
	if theme := k.widget.GetTheme(); theme != nil {
		themed = theme.KnobTheme
	}
	k.computedParams = *k.definedParams.over(themed.over(defaults))
	k.drawOwn()
}

// drawOwn draws the face and the indicator the knob's look doesn't give,
// once for its size and colors.
func (k *Knob) drawOwn() {
	p := &k.computedParams
	face := *p.Size - 2*(*p.ArcWidth+3)
	want := knobDrawn{size: face, face: rgba(p.FaceColor), indicator: rgba(p.IndicatorColor),
		faceGiven: p.Face != nil && p.Face.Idle != nil, given: p.Indicator != nil}
	if want == k.drawnFor && (k.drawn.Idle != nil || want.faceGiven) && (k.pointer != nil || want.given) {
		return
	}
	k.drawnFor = want
	if !want.faceGiven {
		k.drawn = KnobImage{Idle: NewKnobFace(face, p.FaceColor)}
	}
	if !want.given {
		k.pointer = NewKnobIndicator(face, p.IndicatorColor)
	}
}

// PreferredSize is the knob's Size, 48 pixels by default, square: at least
// its widget's minimum size.
func (k *Knob) PreferredSize() (int, int) {
	k.init.Do()
	s := 48
	if k.computedParams.Size != nil {
		s = *k.computedParams.Size
	}
	return k.widget.atLeastMin(s, s)
}

// SetLocation places the knob in rect.
func (k *Knob) SetLocation(rect img.Rectangle) {
	k.init.Do()
	k.widget.Rect = rect
}

// Update turns the knob as dragged and with the keys while focused, and
// tells of the value changed; hidden or disabled, a drag ends.
func (k *Knob) Update(updObj *UpdateObject) {
	k.init.Do()
	k.widget.Update(updObj)
	in := k.widget.Input()
	if k.dragging && (k.widget.IsDisabled() || !k.widget.IsVisible() || !in.MouseButtonPressed(ebiten.MouseButtonLeft)) {
		k.dragging = false // disabled or hidden, it ends
	}
	if k.dragging {
		x, y := in.CursorPosition()
		if k.drag == KnobDragCircular {
			k.pointAt(img.Pt(x, y))
		} else {
			d := img.Pt(x, y).Sub(k.pressAt)
			k.turning = k.turning || abs(d.X)+abs(d.Y) > knobSlop
			if k.turning {
				k.Current = k.valueAt(k.pressedAt + float64(d.X-d.Y)/knobDrag)
			}
		}
	}
	if k.focused && !k.widget.IsDisabled() {
		if updObj.Actions.Take(ActionLeft) {
			k.Current -= k.step
		}
		if updObj.Actions.Take(ActionRight) {
			k.Current += k.step
		}
	}
	k.Current = min(max(k.Current, k.Min), k.Max)
	if k.Current != k.lastCurrent {
		k.lastCurrent = k.Current
		event.FireNew(k.ChangedEvent, k.GetWidget().Queue(), KnobChangedEventArgs{Knob: k, Current: k.Current, Dragging: k.dragging})
	}
}

// pointAt turns a circular knob to point at p, the pointer: near its
// middle nothing; in the gap at its bottom the end nearer p; never across
// the gap from one end to the other, a turn of more than half its range at
// once, but at its press, which turns it wherever the pointer is.
func (k *Knob) pointAt(p img.Point) {
	r := k.widget.Rect
	d := p.Sub(r.Min.Add(img.Pt(r.Dx()/2, r.Dy()/2)))
	if math.Hypot(float64(d.X), float64(d.Y)) < float64(min(r.Dx(), r.Dy()))/6 {
		return // near its middle, where the angle jumps
	}
	turn := math.Mod(math.Atan2(float64(d.X), -float64(d.Y))/(2*math.Pi)+1, 1) // from the top clockwise, 0 to 1
	t := math.Mod(turn-knobStart, 1) / knobSweep                               // its range's 0 to 1, the gap past 1
	switch {
	case t > (1+1/knobSweep)/2:
		t = 0 // the gap's half by its Min
	case t > 1:
		t = 1 // the gap's half by its Max
	}
	if !k.pressed && math.Abs(t-k.across()) > 0.5 {
		return // across the gap: no wrap
	}
	k.pressed = false
	k.Current = k.valueAt(t)
}

// valueAt is the value at t across the range, 0 to 1, past its ends when
// t is; the update keeps the value within the range.
func (k *Knob) valueAt(t float64) int {
	return int(math.Round(float64(k.Min) + t*float64(k.Max-k.Min)))
}

// face is the face for the knob's state.
func (k *Knob) face() *ebiten.Image {
	f := k.computedParams.Face
	if f == nil || f.Idle == nil {
		return k.drawn.Idle
	}
	switch {
	case k.widget.IsDisabled():
		return first(f.Disabled, f.Idle)
	case k.dragging && f.Pressed != nil:
		return f.Pressed
	case (k.hovering || k.focused) && f.Hover != nil:
		return f.Hover
	}
	return f.Idle
}

// Render draws the knob in the largest square centered in its rectangle:
// its track, its fill up to the value, its face and its indicator.
func (k *Knob) Render(screen *ebiten.Image) {
	k.init.Do()
	k.widget.Render(screen)
	p := &k.computedParams
	if p.Size == nil {
		return // not validated yet
	}
	r := k.widget.Rect
	s := min(r.Dx(), r.Dy())
	box := img.Rect(0, 0, s, s).Add(r.Min).Add(img.Pt((r.Dx()-s)/2, (r.Dy()-s)/2))
	w := float32(*p.ArcWidth)
	ui := k.widget.uiStateOf()
	k.track.draw(screen, ui, box, float32(s)/2-w/2, w, knobStart, knobSweep, p.TrackColor)
	if t := k.across(); t > 0 {
		k.fill.draw(screen, ui, box, float32(s)/2-w/2, w, knobStart, float32(knobSweep*t), p.FillColor)
	}
	c := box.Min.Add(img.Pt(s/2, s/2))
	if f := k.face(); f != nil {
		k.op.Filter = ebiten.FilterNearest
		k.op.GeoM.Reset()
		k.op.GeoM.Translate(float64(c.X-f.Bounds().Dx()/2), float64(c.Y-f.Bounds().Dy()/2))
		screen.DrawImage(f, &k.op)
	}
	if i := first(p.Indicator, k.pointer); i != nil {
		k.op.Filter = ebiten.FilterLinear // turned: smooth, not stepped
		k.op.GeoM.Reset()
		k.op.GeoM.Translate(-float64(i.Bounds().Dx())/2, -float64(i.Bounds().Dy())/2)
		k.op.GeoM.Rotate(k.Angle())
		k.op.GeoM.Translate(float64(c.X), float64(c.Y))
		screen.DrawImage(i, &k.op)
	}
}

func (k *Knob) createWidget() {
	k.widget = NewWidget(append([]Opt{
		Opts.TrackHover(true),
		Opts.CursorEnterHandler(func(*CursorEnterEventArgs) { k.hovering = true }),
		Opts.CursorExitHandler(func(*CursorExitEventArgs) { k.hovering = false }),
		Opts.MouseButtonPressedHandler(func(args *MouseButtonPressedEventArgs) {
			if args.Button == ebiten.MouseButtonLeft { // disabled, the update ends it
				x, y := k.widget.Input().CursorPosition()
				k.dragging, k.pressAt, k.pressedAt, k.pressed, k.turning = true, img.Pt(x, y), k.across(), true, false
			}
		}),
		Opts.ScrolledHandler(func(args *ScrolledEventArgs) {
			if !k.widget.IsDisabled() {
				k.Current = min(max(k.Current+k.wheel.take(args.Y)*k.step, k.Min), k.Max)
			}
		}),
	}, k.widgetOpts...)...)
	k.widgetOpts = nil
}
