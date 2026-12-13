package widget

import (
	img "image"
	"image/color"
	"math"

	"github.com/ebitenui/ebitenui/event"
	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/input"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

type SliderParams struct {
	Orientation     *Direction
	TrackImage      *SliderTrackImage
	TrackPadding    *Insets
	MinHandleSize   *int
	FixedHandleSize *int
	TrackOffset     *int
	HandleImage     *ButtonImage
	PageSizeFunc    SliderPageSizeFunc
	// The marks' (Marks) image across the track, its width along it, and
	// their labels' face and color, the theme's text's by default.
	MarkImage      *image.NineSlice
	MarkWidth      *int
	MarkLabelFace  *text.Face
	MarkLabelColor color.Color
}

type Slider struct {
	inverted       bool       // Max at the track's start (Inverted)
	wheel          scrollRest // a fraction of a notch, kept for the next
	definedParams  SliderParams
	computedParams SliderParams

	Min                int
	Max                int
	Current            int
	DrawTrackDisabled  bool
	disableDefaultKeys bool

	widgetOpts []WidgetOpt

	ChangedEvent *event.Event

	init   *MultiOnce
	widget *Widget
	handle *Button

	lastCurrent                  int
	hovering                     bool
	dragging                     bool
	handlePressedCursorX         int
	handlePressedCursorY         int
	handlePressedOffsetX         int
	handlePressedOffsetY         int
	handlePressedInternalCurrent float64
	dragAt                       float64 // where along the track the handle is dragged, 0 to 1
	trackHeld                    int     // the updates a press on the track has been held, 0 for none
	trackWay                     int     // which way along the track the held press pages: -1 or 1

	// handleShare is the share of the track a scrollbar's handle takes, its
	// view's of its content, the range being the pixels past the view; nil
	// sizes the handle by the page.
	handleShare func() float64

	tabOrder    int
	focusMap    map[FocusDirection]Focuser
	handleLayer input.Layer // the handle's input layer, kept from frame to frame

	marks      []SliderMark    // by value
	snap       bool            // kept to its marks (SnapToMarks)
	ticks      []img.Rectangle // where each mark was last drawn
	markLabels []*Text         // each mark's label, nil for none
	labelRoom  int             // the labels' room beside the track, with the gap
}

type SliderTrackImage struct {
	Idle     *image.NineSlice
	Hover    *image.NineSlice
	Disabled *image.NineSlice
}

type SliderOpt func(s *Slider)

type SliderPageSizeFunc func() int

type SliderChangedEventArgs struct {
	Slider   *Slider
	Current  int
	Dragging bool
}

type SliderChangedHandlerFunc func(args *SliderChangedEventArgs)

type SliderOptions struct {
}

var SliderOpts SliderOptions

// NewSlider makes a slider from 1 to 100 unless MinMax says otherwise,
// which starts at its Min unless InitialCurrent says otherwise.
func NewSlider(opts ...SliderOpt) *Slider {
	const notGiven = math.MinInt // no InitialCurrent
	s := &Slider{
		Min:     1,
		Max:     100,
		Current: notGiven,

		ChangedEvent: &event.Event{},

		init:     &MultiOnce{},
		focusMap: make(map[FocusDirection]Focuser),
	}

	s.init.Append(s.createWidget)

	for _, o := range opts {
		o(s)
	}
	if s.Current == notGiven {
		s.Current = s.Min
	}
	s.lastCurrent = s.Current // where it starts: no change to tell

	return s
}

func (s *Slider) Validate() {
	s.init.Do()
	s.populateComputedParams()

	s.setChildComputedParams()
	s.validateMarkLabels()
}

func (s *Slider) populateComputedParams() {
	var themed *SliderParams
	defaults := &SliderParams{
		Orientation: new(DirectionHorizontal), TrackImage: &SliderTrackImage{}, TrackPadding: &Insets{},
		MinHandleSize: new(16), FixedHandleSize: new(0), TrackOffset: new(0), MarkWidth: new(2),
		PageSizeFunc: func() int { return 10 },
	}
	if theme := s.widget.GetTheme(); theme != nil {
		defaults.MarkLabelFace, defaults.MarkLabelColor = theme.DefaultFace, theme.DefaultTextColor
		themed = theme.SliderTheme
	}
	s.computedParams = *s.definedParams.over(themed.over(defaults))
}

func (o SliderOptions) WidgetOpts(opts ...WidgetOpt) SliderOpt {
	return func(s *Slider) {
		s.widgetOpts = append(s.widgetOpts, opts...)
	}
}

func (o SliderOptions) Orientation(d Direction) SliderOpt {
	return func(s *Slider) {
		s.definedParams.Orientation = &d
	}
}

// Deprecated: Use Orientation(o *Direction) instead.
// Inverted puts the slider's Max at the start of its track, its top or
// left, and Min at the end: a vertical volume control, its largest values
// at the top. Up and Left, the wheel and clicks on the track move it the
// way its handle moves. For ebitenui/ebitenui#313.
func (o SliderOptions) Inverted() SliderOpt {
	return func(s *Slider) {
		s.inverted = true
	}
}

func (o SliderOptions) Direction(d Direction) SliderOpt {
	return func(s *Slider) {
		s.definedParams.Orientation = &d
	}
}

// This sets the track images (not required) and the handle images (required).
func (o SliderOptions) Images(track *SliderTrackImage, handle *ButtonImage) SliderOpt {
	return func(s *Slider) {
		s.definedParams.TrackImage = track
		s.definedParams.HandleImage = handle
	}
}

// This sets the track images (not required).
func (o SliderOptions) TrackImage(track *SliderTrackImage) SliderOpt {
	return func(s *Slider) {
		s.definedParams.TrackImage = track
	}
}

// This sets the handle images (required).
func (o SliderOptions) HandleImage(handle *ButtonImage) SliderOpt {
	return func(s *Slider) {
		s.definedParams.HandleImage = handle
	}
}

// MarkImage sets the marks' image (Marks) over the theme's.
func (o SliderOptions) MarkImage(i *image.NineSlice) SliderOpt {
	return func(s *Slider) { s.definedParams.MarkImage = i }
}

// MarkLabel sets the mark labels' face and color over the theme's.
func (o SliderOptions) MarkLabel(face *text.Face, c color.Color) SliderOpt {
	return func(s *Slider) { s.definedParams.MarkLabelFace, s.definedParams.MarkLabelColor = face, c }
}

func (o SliderOptions) TrackPadding(i *Insets) SliderOpt {
	return func(s *Slider) {
		s.definedParams.TrackPadding = i
	}
}
func (o SliderOptions) TrackOffset(i int) SliderOpt {
	return func(s *Slider) {
		s.definedParams.TrackOffset = &i
	}
}

func (o SliderOptions) MinHandleSize(s int) SliderOpt {
	return func(sl *Slider) {
		sl.definedParams.MinHandleSize = &s
	}
}

func (o SliderOptions) FixedHandleSize(s int) SliderOpt {
	return func(sl *Slider) {
		sl.definedParams.FixedHandleSize = &s
	}
}

func (o SliderOptions) MinMax(minValue int, maxValue int) SliderOpt {
	return func(s *Slider) {
		s.Min = minValue
		s.Max = maxValue
	}
}

func (o SliderOptions) InitialCurrent(value int) SliderOpt {
	return func(s *Slider) {
		s.Current = value
	}
}

func (o SliderOptions) PageSizeFunc(f SliderPageSizeFunc) SliderOpt {
	return func(s *Slider) {
		s.definedParams.PageSizeFunc = f
	}
}

func (o SliderOptions) ChangedHandler(f SliderChangedHandlerFunc) SliderOpt {
	return func(s *Slider) {
		s.ChangedEvent.AddHandler(event.WrapHandler(f))
	}
}

func (o SliderOptions) TabOrder(tabOrder int) SliderOpt {
	return func(sl *Slider) {
		sl.tabOrder = tabOrder
	}
}

func (o SliderOptions) DisableDefaultKeys(val bool) SliderOpt {
	return func(sl *Slider) {
		sl.disableDefaultKeys = val
	}
}

/** Focuser Interface - Start **/

func (s *Slider) Focus(focused bool) {
	s.init.Do()
	if focused != s.handle.focused { // a change of the focus only
		s.GetWidget().FireFocusEvent(s, focused, img.Point{-1, -1})
	}
	s.handle.focused = focused
}

func (s *Slider) IsFocused() bool {
	s.init.Do()
	return s.handle.focused
}

func (s *Slider) TabOrder() int {
	return s.tabOrder
}

func (s *Slider) GetFocus(direction FocusDirection) Focuser {
	return s.focusMap[direction]
}

func (s *Slider) AddFocus(direction FocusDirection, focus Focuser) {
	s.focusMap[direction] = focus
}

/** Focuser Interface - End **/

func (s *Slider) GetWidget() *Widget {
	s.init.Do()
	return s.widget
}

func (s *Slider) PreferredSize() (int, int) {
	s.init.Do()
	if s.computedParams.Orientation == nil { // not validated yet, as before it joins a UI
		s.populateComputedParams()
	}
	var w, h int
	if *s.computedParams.Orientation == DirectionHorizontal {
		w = 0
		h = *s.computedParams.MinHandleSize + s.computedParams.TrackPadding.Top + s.computedParams.TrackPadding.Bottom
	} else {
		w = *s.computedParams.MinHandleSize + s.computedParams.TrackPadding.Left + s.computedParams.TrackPadding.Right
		h = 0
	}

	w, h = s.widget.atLeastMin(w, h)
	if *s.computedParams.Orientation == DirectionHorizontal { // the mark labels' room beside the track
		return w, h + s.labelRoom
	}
	return w + s.labelRoom, h
}

func (s *Slider) SetLocation(rect img.Rectangle) {
	s.init.Do()
	s.widget.Rect = rect
}

func (s *Slider) SetupInputLayer(layers *input.Layers) {
	if s.handleLayer.RectFunc == nil { // made once, kept from frame to frame
		s.handleLayer = input.Layer{
			DebugLabel: "slider handle",
			EventTypes: input.LayerEventTypeAll,
			BlockLower: true,
			FullScreen: false,
			RectFunc: func() img.Rectangle {
				return s.handle.GetWidget().Rect
			},
		}
	}
	s.handle.GetWidget().ElevateToNewInputLayer(layers, &s.handleLayer)

	s.handle.SetupInputLayer(layers)
}

func (s *Slider) Render(screen *ebiten.Image) {
	s.init.Do()

	s.widget.Render(screen)

	s.drawTrack(screen)

	hl, tl := s.handleLengthAndTrackLength()
	s.updateHandleLocation(hl, tl)
	s.updateHandleSize(hl)
	s.drawMarks(screen, hl, tl)

	s.handle.Render(screen)
}

// Update follows the player's input: the keys, the wheel, a press on the
// track, the handle dragged. It clamps Current to the range and tells of
// a change, made by the player or by the game, as it is seen.
func (s *Slider) Update(updObj *UpdateObject) {
	s.init.Do()

	s.widget.Update(updObj)
	s.handle.Update(updObj)
	s.handleActions(updObj.Actions)
	s.pageWhileHeld(repeatOf(updObj))
	if s.dragging {
		s.drag()
	}
	s.clampCurrentMinMax()
	if s.Current != s.lastCurrent {
		s.fireEvents()
	}
	s.lastCurrent = s.Current
}

// pointerWay returns which way along the track the pointer is from the
// handle: -1 before it, 1 after it, 0 on it.
func (s *Slider) pointerWay() int {
	x, y := s.widget.Input().CursorPosition()
	at, from, to := x, s.handle.GetWidget().Rect.Min.X, s.handle.GetWidget().Rect.Max.X
	if *s.computedParams.Orientation == DirectionVertical {
		at, from, to = y, s.handle.GetWidget().Rect.Min.Y, s.handle.GetWidget().Rect.Max.Y
	}
	switch {
	case at < from:
		return -1
	case at >= to:
		return 1
	}
	return 0
}

// pageWhileHeld pages on, as repeat goes, while a press on the track is
// held over the slider, until the handle reaches the pointer.
func (s *Slider) pageWhileHeld(repeat RepeatSettings) {
	if s.trackHeld == 0 {
		return
	}
	x, y := s.widget.Input().CursorPosition()
	if s.widget.IsDisabled() || !s.widget.Input().MouseButtonPressed(ebiten.MouseButtonLeft) ||
		!s.widget.In(x, y) || s.pointerWay() != s.trackWay {
		s.trackHeld = 0
		return
	}
	s.trackHeld++
	if repeat.Acts(s.trackHeld) {
		s.moveAlong(s.trackWay * s.computedParams.PageSizeFunc())
	}
}

// drag moves the handle with the pointer, from where it was pressed, by
// the pointer's move along the track the handle runs on.
func (s *Slider) drag() {
	handleLength, trackLength := s.handleLengthAndTrackLength()
	along := math.Ceil(trackLength - handleLength)
	x, y := s.widget.Input().CursorPosition()
	moved := y - s.handlePressedCursorY
	if *s.computedParams.Orientation == DirectionHorizontal {
		moved = x - s.handlePressedCursorX
	}
	i := s.handlePressedInternalCurrent
	if along > 0 {
		i += float64(moved) / along
	}
	s.dragAt = min(max(i, 0), 1)
	s.Current = s.internalToCurrent(s.dragAt)
	if s.snapping() {
		s.Current = s.nearestMark(s.Current)
	}
}

// trackImage returns the track's image for the slider's state: Disabled
// while disabled or DrawTrackDisabled, Hover while hovered, otherwise,
// and for a state without an image, Idle; nil for none.
func (s *Slider) trackImage() *image.NineSlice {
	t := s.computedParams.TrackImage // never nil: an empty one by default
	switch {
	case s.widget.IsDisabled() || s.DrawTrackDisabled:
		return first(t.Disabled, t.Idle)
	case s.hovering:
		return first(t.Hover, t.Idle)
	}
	return t.Idle
}

func (s *Slider) drawTrack(screen *ebiten.Image) {
	i := s.trackImage()
	if i == nil {
		return
	}
	r := s.trackRect()
	i.Draw(screen, r.Dx(), r.Dy(), func(opts *ebiten.DrawImageOptions) {
		if *s.computedParams.Orientation == DirectionHorizontal {
			opts.GeoM.Translate(float64(r.Min.X), float64(r.Min.Y+*s.computedParams.TrackOffset))
		} else {
			opts.GeoM.Translate(float64(r.Min.X+*s.computedParams.TrackOffset), float64(r.Min.Y))
		}
	})
}

// handleActions moves the handle of the focused slider a page with the two
// directions of its orientation, Left and Right or Up and Down, also at its
// ends, so the focus stays on it.
func (s *Slider) handleActions(actions *Actions) {
	if s.disableDefaultKeys || !s.handle.focused || s.computedParams.Orientation == nil { // laid out yet
		return
	}
	less, more := ActionLeft, ActionRight
	if *s.computedParams.Orientation == DirectionVertical {
		less, more = ActionUp, ActionDown
	}
	if actions.Take(less) {
		s.moveAlong(-s.computedParams.PageSizeFunc())
	}
	if actions.Take(more) {
		s.moveAlong(s.computedParams.PageSizeFunc())
	}
	s.clampCurrentMinMax()
}

func (s *Slider) fireEvents() {
	s.ChangedEvent.Fire(&SliderChangedEventArgs{
		Slider:   s,
		Current:  s.Current,
		Dragging: s.dragging,
	})
}

func (s *Slider) updateHandleSize(handleLength float64) {
	l := int(math.Round(handleLength))

	rect := s.trackRect()

	var p img.Point
	if *s.computedParams.Orientation == DirectionHorizontal {
		p = img.Point{l, rect.Dy() - s.computedParams.TrackPadding.Top - s.computedParams.TrackPadding.Bottom}
	} else {
		p = img.Point{rect.Dx() - s.computedParams.TrackPadding.Left - s.computedParams.TrackPadding.Right, l}
	}

	s.handle.GetWidget().Rect.Max = s.handle.GetWidget().Rect.Min.Add(p)
}

func (s *Slider) updateHandleLocation(handleLength float64, trackLength float64) {
	internalTrackLength := int(math.Ceil(trackLength - handleLength))
	internalTrackStart := int(math.Floor(handleLength / 2))
	internalTrackEnd := internalTrackStart + internalTrackLength

	i := s.dragAt // as dragged, between values, unless kept to the marks
	if !s.dragging || s.snapping() {
		i = s.currentToInternal(min(max(s.Current, s.Min), s.Max))
	}

	off := int(math.Round(float64(internalTrackStart)*(1-i)+float64(internalTrackEnd)*i) - handleLength/2)

	rect := s.trackRect()
	if *s.computedParams.Orientation == DirectionHorizontal {
		rect.Min = rect.Min.Add(img.Point{off + s.computedParams.TrackPadding.Left, s.computedParams.TrackPadding.Top})
	} else {
		rect.Min = rect.Min.Add(img.Point{s.computedParams.TrackPadding.Left, off + s.computedParams.TrackPadding.Top})
	}
	s.handle.GetWidget().Rect = rect
}

func (s *Slider) handleLengthAndTrackLength() (float64, float64) {
	var trackLength float64
	r := s.trackRect()
	if *s.computedParams.Orientation == DirectionHorizontal {
		trackLength = float64(r.Dx()) - float64(s.computedParams.TrackPadding.Left) - float64(s.computedParams.TrackPadding.Right)
	} else {
		trackLength = float64(r.Dy()) - float64(s.computedParams.TrackPadding.Top) - float64(s.computedParams.TrackPadding.Bottom)
	}

	var handleLength float64
	switch {
	case *s.computedParams.FixedHandleSize != 0:
		handleLength = float64(*s.computedParams.FixedHandleSize)
	case s.handleShare != nil:
		handleLength = s.handleShare() * trackLength
	default:
		ps := float64(s.computedParams.PageSizeFunc())
		length := float64(s.Max - s.Min + 1)
		handleLength = ps / length * trackLength
	}
	// No smaller than MinHandleSize, a fixed size too, and no longer than
	// the track: the size the handle is drawn at, placed and dragged by.
	handleLength = min(max(handleLength, float64(*s.computedParams.MinHandleSize)), trackLength)

	return handleLength, trackLength
}

// currentToInternal returns where along the track, from 0 at its start to
// 1 at its end, the handle shows c.
func (s *Slider) currentToInternal(c int) float64 {
	if s.Max <= s.Min {
		return 0
	}
	i := float64(c-s.Min) / float64(s.Max-s.Min)
	if s.inverted {
		i = 1 - i
	}
	return i
}

// internalToCurrent returns the value the handle shows i along the track.
func (s *Slider) internalToCurrent(i float64) int {
	if s.inverted {
		i = 1 - i
	}
	return int(math.Round(float64(s.Min)*(1-i) + float64(s.Max)*i))
}

// scroll moves the handle a page a notch of the wheel: a scroll up moves
// a vertical slider's handle up and a horizontal one's right. A fraction of
// a notch waits for more. For ebitenui/ebitenui#200.
func (s *Slider) scroll(notches float64) {
	n := s.wheel.take(notches)
	ps := s.computedParams.PageSizeFunc()
	if *s.computedParams.Orientation == DirectionHorizontal {
		s.moveAlong(ps * n)
	} else {
		s.moveAlong(-ps * n)
	}
	s.clampCurrentMinMax()
}

// moveAlong moves the handle steps toward the track's end, or back with a
// negative count, whichever way the values run; kept to its marks, to the
// next mark that way.
func (s *Slider) moveAlong(steps int) {
	if s.inverted {
		steps = -steps
	}
	if s.snapping() {
		if steps != 0 {
			s.Current = s.nextMark(s.Current, steps)
		}
		return
	}
	s.Current += steps
}

func (s *Slider) clampCurrentMinMax() {
	if s.Current < s.Min {
		s.Current = s.Min
	} else if s.Current > s.Max {
		s.Current = s.Max
	}
}

func (s *Slider) createWidget() {
	s.widget = NewWidget(append([]WidgetOpt{
		WidgetOpts.TrackHover(true),
		WidgetOpts.CursorEnterHandler(func(*CursorEnterEventArgs) { s.hovering = true }), // shown while enabled

		WidgetOpts.CursorExitHandler(func(_ *CursorExitEventArgs) {
			s.hovering = false
		}),
		WidgetOpts.ScrolledHandler(func(args *ScrolledEventArgs) {
			if !s.widget.IsDisabled() {
				s.scroll(args.Y)
			}
		}),

		// A press on the track pages toward the pointer, and held, pages on
		// (pageWhileHeld).
		WidgetOpts.MouseButtonPressedHandler(func(args *MouseButtonPressedEventArgs) {
			if !s.widget.IsDisabled() && args.Button == ebiten.MouseButtonLeft {
				if way := s.pointerWay(); way != 0 {
					s.trackHeld, s.trackWay = 1, way
					s.moveAlong(way * s.computedParams.PageSizeFunc())
					s.clampCurrentMinMax()
				}
			}
		}),
	}, s.widgetOpts...)...)
	s.widgetOpts = nil

	s.handle = NewButton([]ButtonOpt{
		ButtonOpts.Image(s.computedParams.HandleImage),
		ButtonOpts.KeepPressedOnExit(),

		ButtonOpts.PressedHandler(func(args *ButtonPressedEventArgs) {
			s.dragging = true
			s.handlePressedCursorX, s.handlePressedCursorY = s.widget.Input().CursorPosition()
			s.handlePressedOffsetX = args.OffsetX
			s.handlePressedOffsetY = args.OffsetY
			s.handlePressedInternalCurrent = s.currentToInternal(s.Current)
			s.dragAt = s.handlePressedInternalCurrent
		}),

		ButtonOpts.ReleasedHandler(func(_ *ButtonReleasedEventArgs) {
			s.dragging = false
			s.fireEvents()
		}),

		ButtonOpts.WidgetOpts(WidgetOpts.ScrolledHandler(func(args *ScrolledEventArgs) {
			if !s.widget.IsDisabled() {
				s.scroll(args.Y)
			}
		})),
	}...)
	s.handle.GetWidget().parent = s.widget // it reads the slider's UI's input
	s.createMarkLabels()
}

func (s *Slider) setChildComputedParams() {
	s.handle.definedParams.Image = s.computedParams.HandleImage
	s.handle.computedParams.Image = s.computedParams.HandleImage
}
