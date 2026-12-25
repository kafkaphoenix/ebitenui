package widget

import (
	img "image"
	"image/color"
	"slices"
	"strconv"

	"github.com/ebitenui/ebitenui/event"
	"github.com/ebitenui/ebitenui/image"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

// ProgressBarParams are a progress bar's look: its track, its fill and the
// track's padding around it, its label's face and color (Label), and its
// marks' images and width along it (Marks).
type ProgressBarParams struct {
	TrackImage   *ProgressBarImage
	FillImage    *ProgressBarImage
	TrackPadding *Insets
	LabelFace    *text.Face
	LabelColor   color.Color
	MarkImage    *ProgressBarMarkImage
	MarkWidth    *int
}

func (p *ProgressBarParams) over(base *ProgressBarParams) *ProgressBarParams {
	return overlay(p, base, func(m, p *ProgressBarParams) {
		m.TrackImage, m.FillImage = p.TrackImage.over(m.TrackImage), p.FillImage.over(m.FillImage)
		m.TrackPadding = first(p.TrackPadding, m.TrackPadding)
		m.LabelFace, m.LabelColor = first(p.LabelFace, m.LabelFace), first(p.LabelColor, m.LabelColor)
		m.MarkImage, m.MarkWidth = p.MarkImage.over(m.MarkImage), first(p.MarkWidth, m.MarkWidth)
	})
}

// ProgressBarMarkImage is a bar's marks' image: Pending while the value is
// before a mark, Reached once at or past it. Each is stretched across the
// fill's room, the look's MarkWidth along the bar.
type ProgressBarMarkImage struct {
	Pending, Reached *image.NineSlice
}

func (i *ProgressBarMarkImage) over(base *ProgressBarMarkImage) *ProgressBarMarkImage {
	return overlay(i, base, func(m, i *ProgressBarMarkImage) {
		m.Pending, m.Reached = first(i.Pending, m.Pending), first(i.Reached, m.Reached)
	})
}

// ProgressBarZone is a part of a bar's values, from the end of the zone
// before it up to Until, filled in its own Fill (Zones); without one, the
// bar's FillImage.
type ProgressBarZone struct {
	Until int
	Fill  *ProgressBarImage
}

// ProgressBarLevelChangedEventArgs tell of a bar's value reaching another
// level (Levels).
type ProgressBarLevelChangedEventArgs struct {
	ProgressBar     *ProgressBar
	Level, Previous int
}

// ProgressBarFilledEventArgs tell of a bar's value reaching its Max.
type ProgressBarFilledEventArgs struct {
	ProgressBar *ProgressBar
}

// ProgressBarEmptiedEventArgs tell of a bar's value reaching its Min.
type ProgressBarEmptiedEventArgs struct {
	ProgressBar *ProgressBar
}

// ProgressBarMarkPassedEventArgs tell of a bar's value passing one of its
// marks (Marks): Reached as it comes to the mark or past it, not as it
// goes back under it.
type ProgressBarMarkPassedEventArgs struct {
	ProgressBar *ProgressBar
	Mark        int
	Reached     bool
}

// ProgressBar shows progress that is known: its value's place between Min
// and Max, or with Levels its place in its level, as an XP bar does. It can
// show a label over it (Label), milestones along it (Marks), and parts of
// its values in their own fills (Zones). It draws what it holds each frame
// and works out its label only as its value or range changes.
//
// Its events tell what SetCurrent does: the value passing a mark, reaching
// another level, reaching Max or Min. A change that does several tells of
// the marks passed, in the order passed, then of the level, then of the
// end.
type ProgressBar struct {
	definedParams  ProgressBarParams
	computedParams ProgressBarParams

	// LevelChangedEvent tells of the value reaching another level (Levels),
	// with ProgressBarLevelChangedEventArgs.
	LevelChangedEvent *event.Event
	// FilledEvent tells of the value reaching Max, with
	// ProgressBarFilledEventArgs.
	FilledEvent *event.Event
	// EmptiedEvent tells of the value reaching Min, with
	// ProgressBarEmptiedEventArgs.
	EmptiedEvent *event.Event
	// MarkPassedEvent tells of the value passing one of its marks (Marks),
	// either way, with ProgressBarMarkPassedEventArgs.
	MarkPassedEvent *event.Event

	Min     int
	Max     int
	current int

	widgetOpts []Opt
	direction  Direction
	inverted   bool

	marks      []int // in order, each once
	zones      []ProgressBarZone
	fillByZone bool
	thresholds []int
	level      int

	labelFunc func(*ProgressBar) string
	labelOpts []TextOpt
	label     *Text
	labeledAt [3]int // the value and range the label shows
	labelSet  bool

	hovering bool // the pointer over the bar: its images' Hover shown

	init   *multiOnce
	widget *Widget
}

// ProgressBarImage is a progress bar's track or fill image: Idle, Hover
// while the pointer is over the bar and Disabled while the bar is
// disabled, Idle for either without one.
type ProgressBarImage struct {
	Idle     *image.NineSlice
	Hover    *image.NineSlice
	Disabled *image.NineSlice
}

// ProgressBarOpt is an option of NewProgressBar: it configures the progress
// bar.
type ProgressBarOpt func(s *ProgressBar)

// ProgressBarOptions is the type of ProgressBarOpts, whose methods are the
// options of NewProgressBar.
type ProgressBarOptions struct {
}

// ProgressBarOpts holds the options of NewProgressBar.
var ProgressBarOpts ProgressBarOptions

// NewProgressBar makes a progress bar with the given options, from 1 to 100
// and at 1 unless they say otherwise. Its look comes from its options, then
// its UI's theme; Validate panics without a track image.
func NewProgressBar(opts ...ProgressBarOpt) *ProgressBar {
	pb := &ProgressBar{
		Min:     1,
		Max:     100,
		current: 1,

		LevelChangedEvent: &event.Event{},
		FilledEvent:       &event.Event{},
		EmptiedEvent:      &event.Event{},
		MarkPassedEvent:   &event.Event{},
		init:              &multiOnce{},
	}

	pb.init.Append(pb.createWidget)

	for _, o := range opts {
		o(pb)
	}
	pb.level = pb.levelOf(pb.current)

	return pb
}

// Validate takes the progress bar's look from its options, its theme and
// the defaults, and gives its label its face and color; it panics without a
// track image or its Idle.
func (p *ProgressBar) Validate() {
	p.init.Do()
	p.populateComputedParams()

	if p.computedParams.TrackImage == nil {
		panic("ProgressBar: TrackImage is required.")
	}
	if p.computedParams.TrackImage.Idle == nil {
		panic("ProgressBar: TrackImage.Idle is required.")
	}
	if p.label != nil {
		p.label.SetFace(p.computedParams.LabelFace)
		p.label.SetColor(p.computedParams.LabelColor)
		p.label.Validate()
	}
}

func (p *ProgressBar) populateComputedParams() {
	var themed *ProgressBarParams
	defaults := &ProgressBarParams{TrackPadding: &Insets{}, MarkWidth: new(2)}
	if theme := p.widget.GetTheme(); theme != nil {
		defaults.LabelFace, defaults.LabelColor = theme.DefaultFace, theme.DefaultTextColor
		themed = theme.ProgressBarTheme
	}
	p.computedParams = *p.definedParams.over(themed.over(defaults))
}

// WidgetOpts sets the options of the progress bar's widget.
func (o ProgressBarOptions) WidgetOpts(opts ...Opt) ProgressBarOpt {
	return func(s *ProgressBar) {
		s.widgetOpts = append(s.widgetOpts, opts...)
	}
}

// Direction sets the direction of the progress bar.
// The default is horizontal.
func (o ProgressBarOptions) Direction(d Direction) ProgressBarOpt {
	return func(s *ProgressBar) {
		s.direction = d
	}
}

// Inverted sets whether the progress bar is inverted.
// The default is false, which means from left to right or top to bottom.
func (o ProgressBarOptions) Inverted(inverted bool) ProgressBarOpt {
	return func(s *ProgressBar) {
		s.inverted = inverted
	}
}

// Images sets the track's images, which are required, here or by the theme,
// and the fill's.
func (o ProgressBarOptions) Images(track *ProgressBarImage, fill *ProgressBarImage) ProgressBarOpt {
	return func(s *ProgressBar) {
		s.definedParams.TrackImage = track
		s.definedParams.FillImage = fill
	}
}

// TrackImage sets the track's images; Idle is required, here or by the
// theme.
func (o ProgressBarOptions) TrackImage(track *ProgressBarImage) ProgressBarOpt {
	return func(s *ProgressBar) {
		s.definedParams.TrackImage = track
	}
}

// FillImage sets the fill's images: drawn over the track up to the value.
func (o ProgressBarOptions) FillImage(fill *ProgressBarImage) ProgressBarOpt {
	return func(s *ProgressBar) {
		s.definedParams.FillImage = fill
	}
}

// TrackPadding sets the room between the track's edges and the fill.
func (o ProgressBarOptions) TrackPadding(i *Insets) ProgressBarOpt {
	return func(s *ProgressBar) {
		s.definedParams.TrackPadding = i
	}
}

// Values sets the bar's range, Min to Max, and its value; a range with Max
// at or under Min shows no fill.
func (o ProgressBarOptions) Values(lowest, highest, current int) ProgressBarOpt {
	return func(p *ProgressBar) {
		p.Min = lowest
		p.Max = highest
		p.current = current
	}
}

// Label shows over the bar, centered, the text label gives for it, in the
// look's LabelFace and LabelColor: ProgressBarPercent, ProgressBarFraction,
// or the game's own, which can read the bar's Level. label is called as
// the bar's value or range changes, not each frame.
func (o ProgressBarOptions) Label(label func(p *ProgressBar) string) ProgressBarOpt {
	return func(p *ProgressBar) { p.labelFunc = label }
}

// LabelFace sets the label's face over the theme's.
func (o ProgressBarOptions) LabelFace(face *text.Face) ProgressBarOpt {
	return func(p *ProgressBar) { p.definedParams.LabelFace = face }
}

// LabelColor sets the label's color over the theme's.
func (o ProgressBarOptions) LabelColor(c color.Color) ProgressBarOpt {
	return func(p *ProgressBar) { p.definedParams.LabelColor = c }
}

// LabelOpts sets the label's text options, after its own centering over
// the bar: its position and padding, as at the bar's end, clear of a mark
// low on it, or its shadow. Its face and color are LabelFace's and
// LabelColor's.
func (o ProgressBarOptions) LabelOpts(opts ...TextOpt) ProgressBarOpt {
	return func(p *ProgressBar) { p.labelOpts = append(p.labelOpts, opts...) }
}

// Marks shows a mark at each of values along the bar, its milestones, in
// the look's MarkImage: Reached once the value is at or past one, Pending
// before. A mark at an end of the range shown, as at a level's start,
// shows nothing. MarkPassedEvent tells of the value passing one.
func (o ProgressBarOptions) Marks(values ...int) ProgressBarOpt {
	return func(p *ProgressBar) { p.marks = slices.Compact(slices.Sorted(slices.Values(values))) }
}

// MarkPassedHandler is told as the value passes one of the bar's marks.
func (o ProgressBarOptions) MarkPassedHandler(f func(args *ProgressBarMarkPassedEventArgs)) ProgressBarOpt {
	return func(p *ProgressBar) { p.MarkPassedEvent.AddHandler(event.WrapHandler(f)) }
}

// FilledHandler is told as the value reaches Max.
func (o ProgressBarOptions) FilledHandler(f func(args *ProgressBarFilledEventArgs)) ProgressBarOpt {
	return func(p *ProgressBar) { p.FilledEvent.AddHandler(event.WrapHandler(f)) }
}

// EmptiedHandler is told as the value reaches Min.
func (o ProgressBarOptions) EmptiedHandler(f func(args *ProgressBarEmptiedEventArgs)) ProgressBarOpt {
	return func(p *ProgressBar) { p.EmptiedEvent.AddHandler(event.WrapHandler(f)) }
}

// MarkImage sets the marks' images over the theme's.
func (o ProgressBarOptions) MarkImage(i *ProgressBarMarkImage) ProgressBarOpt {
	return func(p *ProgressBar) { p.definedParams.MarkImage = i }
}

// Zones splits the bar's values into zones, in the order of their Until,
// each filled in its own Fill: a gauge's red zone at its end. Values past
// the last zone fill in the FillImage.
func (o ProgressBarOptions) Zones(zones ...ProgressBarZone) ProgressBarOpt {
	return func(p *ProgressBar) {
		p.zones = slices.SortedFunc(slices.Values(zones), func(a, b ProgressBarZone) int { return a.Until - b.Until })
	}
}

// FillByZone fills the whole bar in the Fill of the zone its value is in,
// rather than each zone in its own: a health bar red when low.
func (o ProgressBarOptions) FillByZone() ProgressBarOpt {
	return func(p *ProgressBar) { p.fillByZone = true }
}

// Levels splits the bar's values into levels, each starting at its
// threshold: the bar shows its value's place in its level, as an XP bar
// does, full at the last threshold. It sets Min and Max to the first and
// last thresholds; LevelChangedEvent tells of the value reaching another
// level.
func (o ProgressBarOptions) Levels(thresholds ...int) ProgressBarOpt {
	return func(p *ProgressBar) {
		p.thresholds = slices.Sorted(slices.Values(thresholds))
		if n := len(p.thresholds); n > 0 {
			p.Min, p.Max = p.thresholds[0], p.thresholds[n-1]
		}
	}
}

// LevelChangedHandler is told as the bar's value reaches another level.
func (o ProgressBarOptions) LevelChangedHandler(f func(args *ProgressBarLevelChangedEventArgs)) ProgressBarOpt {
	return func(p *ProgressBar) {
		p.LevelChangedEvent.AddHandler(event.WrapHandler(f))
	}
}

// GetWidget returns the progress bar's widget.
func (p *ProgressBar) GetWidget() *Widget {
	p.init.Do()
	return p.widget
}

// PreferredSize is the least size of the track's idle image, at least its
// widget's minimum size.
func (p *ProgressBar) PreferredSize() (int, int) {
	p.init.Do()
	if p.computedParams.TrackPadding == nil { // not validated yet, as before it joins a UI
		p.populateComputedParams()
	}
	var w, h int
	if t := p.computedParams.TrackImage; t != nil && t.Idle != nil {
		w, h = t.Idle.MinSize()
	}
	return p.widget.atLeastMin(w, h)
}

// SetLocation places the progress bar in rect.
func (p *ProgressBar) SetLocation(rect img.Rectangle) {
	p.init.Do()
	p.widget.Rect = rect
}

// Render draws the track, the fill up to the value, the marks over it and
// the label over all.
func (p *ProgressBar) Render(screen *ebiten.Image) {
	p.init.Do()
	p.widget.Render(screen)
	p.draw(screen)
}

// Update updates the progress bar's widget.
func (p *ProgressBar) Update(updObj *UpdateObject) {
	p.init.Do()

	p.widget.Update(updObj)
}

// draw draws the track, the fill up to the value, the marks over it and
// the label over all.
func (p *ProgressBar) draw(screen *ebiten.Image) {
	disabled := p.widget.IsDisabled()
	if t := p.computedParams.TrackImage.state(disabled, p.hovering); t != nil {
		t.Draw(screen, p.widget.Rect.Dx(), p.widget.Rect.Dy(), p.widget.drawImageOptions)
	}
	area := p.computedParams.TrackPadding.Apply(p.widget.Rect)
	p.drawFill(screen, area, disabled)
	p.drawMarks(screen, area)
	if p.label != nil {
		p.showLabel()
		p.label.Render(screen)
	}
}

// drawFill draws the fill from the start of the range shown to the value:
// zone by zone, each in its zone's Fill, or all in the Fill of the zone
// the value is in (FillByZone); past the zones, in the FillImage.
func (p *ProgressBar) drawFill(screen *ebiten.Image, area img.Rectangle, disabled bool) {
	from, _ := p.LevelRange()
	if p.fillByZone || len(p.zones) == 0 {
		p.drawPart(screen, area, p.zoneFill(p.current).state(disabled, p.hovering), from, p.current)
		return
	}
	for _, z := range p.zones {
		if from >= p.current {
			return
		}
		if to := min(z.Until, p.current); to > from {
			p.drawPart(screen, area, first(z.Fill, p.computedParams.FillImage).state(disabled, p.hovering), from, to)
			from = to
		}
	}
	p.drawPart(screen, area, p.computedParams.FillImage.state(disabled, p.hovering), from, p.current)
}

// zoneFill is the fill of the zone v is in, or the FillImage past them or
// without one.
func (p *ProgressBar) zoneFill(v int) *ProgressBarImage {
	for _, z := range p.zones {
		if v <= z.Until {
			return first(z.Fill, p.computedParams.FillImage)
		}
	}
	return p.computedParams.FillImage
}

// drawPart draws n over the part of area the values from from to to show
// in, if any.
func (p *ProgressBar) drawPart(screen *ebiten.Image, area img.Rectangle, n *image.NineSlice, from, to int) {
	if r := p.span(area, from, to); n != nil && !r.Empty() {
		drawAt(screen, n, r)
	}
}

// drawMarks draws the marks inside the range shown, each reached one in
// MarkImage's Reached, the others in its Pending.
func (p *ProgressBar) drawMarks(screen *ebiten.Image, area img.Rectangle) {
	look := p.computedParams.MarkImage
	if look == nil {
		return
	}
	lowest, highest := p.LevelRange()
	w := *p.computedParams.MarkWidth
	for _, v := range p.marks {
		n := look.Pending
		if p.current >= v {
			n = look.Reached
		}
		if v <= lowest || v >= highest || n == nil {
			continue
		}
		c := p.at(area, v) - w/2
		r := img.Rect(c, area.Min.Y, c+w, area.Max.Y)
		if p.direction == DirectionVertical {
			r = img.Rect(area.Min.X, c, area.Max.X, c+w)
		}
		drawAt(screen, n, r)
	}
}

// drawAt draws n over r.
func drawAt(screen *ebiten.Image, n *image.NineSlice, r img.Rectangle) { drawFaded(screen, n, r, 1) }

// drawFaded draws n over r at alpha, from 0, unseen, to 1, as it is.
func drawFaded(screen *ebiten.Image, n *image.NineSlice, r img.Rectangle, alpha float32) {
	n.Draw(screen, r.Dx(), r.Dy(), func(opts *ebiten.DrawImageOptions) {
		opts.GeoM.Translate(float64(r.Min.X), float64(r.Min.Y))
		opts.ColorScale.ScaleAlpha(alpha)
	})
}

// at is the coordinate along the bar, in area, where value v is: from its
// start, or its end when inverted.
func (p *ProgressBar) at(area img.Rectangle, v int) int {
	start, end := area.Min.X, area.Max.X
	if p.direction == DirectionVertical {
		start, end = area.Min.Y, area.Max.Y
	}
	d := int(float64(end-start) * p.shown(v))
	if p.inverted {
		return end - d
	}
	return start + d
}

// span is the part of area the values from from to to show in.
func (p *ProgressBar) span(area img.Rectangle, from, to int) img.Rectangle {
	a, b := p.at(area, from), p.at(area, to) // img.Rect orders them, inverted
	if p.direction == DirectionVertical {
		return img.Rect(area.Min.X, a, area.Max.X, b)
	}
	return img.Rect(a, area.Min.Y, b, area.Max.Y)
}

// shown is where v is across the range shown, from 0 at its start to 1 at
// its end.
func (p *ProgressBar) shown(v int) float64 {
	lowest, highest := p.LevelRange()
	if highest <= lowest {
		return 0
	}
	return min(1, max(0, float64(v-lowest)/float64(highest-lowest)))
}

// showLabel sets the label's text from Label's func when the value or the
// range has changed since, and lays it over the bar.
func (p *ProgressBar) showLabel() {
	lowest, highest := p.LevelRange()
	if now := [3]int{p.current, lowest, highest}; !p.labelSet || now != p.labeledAt {
		p.label.Label = p.labelFunc(p)
		p.labeledAt, p.labelSet = now, true
	}
	p.label.SetLocation(p.widget.Rect)
}

// state is the image for a bar's state: Disabled while disabled, Hover
// while hovered, if given, else Idle; nil without the image.
func (i *ProgressBarImage) state(disabled, hovering bool) *image.NineSlice {
	switch {
	case i == nil:
		return nil
	case disabled:
		return first(i.Disabled, i.Idle)
	case hovering:
		return first(i.Hover, i.Idle)
	default:
		return i.Idle
	}
}

// SetCurrent sets the bar's value, kept between Min and Max, and reports
// whether it changed. Its events tell what the change does: a mark passed,
// another level, an end reached.
func (p *ProgressBar) SetCurrent(value int) bool {
	old := p.current
	switch {
	case value < p.Min:
		p.current = p.Min
	case value > p.Max:
		p.current = p.Max
	default:
		p.current = value
	}
	p.tellMarksPassed(old)
	if level := p.levelOf(p.current); level != p.level {
		previous := p.level
		p.level = level
		event.FireNew(p.LevelChangedEvent, p.GetWidget().Queue(), ProgressBarLevelChangedEventArgs{ProgressBar: p, Level: level, Previous: previous})
	}
	switch {
	case old < p.Max && p.current == p.Max:
		event.FireNew(p.FilledEvent, p.GetWidget().Queue(), ProgressBarFilledEventArgs{ProgressBar: p})
	case old > p.Min && p.current == p.Min:
		event.FireNew(p.EmptiedEvent, p.GetWidget().Queue(), ProgressBarEmptiedEventArgs{ProgressBar: p})
	}
	return old != p.current
}

// tellMarksPassed tells of each mark the value passed coming from old, in
// the order passed: reached rising to it or past it, left falling under it.
func (p *ProgressBar) tellMarksPassed(old int) {
	if p.current > old {
		for _, m := range p.marks {
			if old < m && m <= p.current {
				event.FireNew(p.MarkPassedEvent, p.GetWidget().Queue(), ProgressBarMarkPassedEventArgs{ProgressBar: p, Mark: m, Reached: true})
			}
		}
		return
	}
	for _, m := range slices.Backward(p.marks) {
		if p.current < m && m <= old {
			event.FireNew(p.MarkPassedEvent, p.GetWidget().Queue(), ProgressBarMarkPassedEventArgs{ProgressBar: p, Mark: m})
		}
	}
}

// GetCurrent returns the progress bar's value.
func (p *ProgressBar) GetCurrent() int {
	return p.current
}

// Level is the level the value is in (Levels): the index of the last
// threshold it reached, 0 below the second, the last threshold's index
// once there; 0 without levels.
func (p *ProgressBar) Level() int { return p.level }

// LevelRange returns the values the bar shows from its start to its end:
// its level's, from its threshold to the next, the last level the one
// before it, full; Min and Max without levels.
func (p *ProgressBar) LevelRange() (lowest, highest int) {
	n := len(p.thresholds)
	if n < 2 {
		return p.Min, p.Max
	}
	k := min(p.level, n-2)
	return p.thresholds[k], p.thresholds[k+1]
}

// levelOf is the level v is in.
func (p *ProgressBar) levelOf(v int) int {
	if len(p.thresholds) < 2 {
		return 0
	}
	reached, _ := slices.BinarySearch(p.thresholds, v+1) // the thresholds at or under v
	return max(0, reached-1)
}

// ProgressBarPercent labels a bar with its value's percent of the range it
// shows, rounded down, so it shows 100% only once there: "45%".
func ProgressBarPercent(p *ProgressBar) string {
	lowest, highest := p.LevelRange()
	if highest <= lowest {
		return "0%"
	}
	done := min(max(p.current, lowest), highest) - lowest
	return strconv.Itoa(done*100/(highest-lowest)) + "%"
}

// ProgressBarFraction labels a bar with its value and the size of the
// range it shows, both counted from its start: "3/5".
func ProgressBarFraction(p *ProgressBar) string {
	lowest, highest := p.LevelRange()
	return strconv.Itoa(p.current-lowest) + "/" + strconv.Itoa(highest-lowest)
}

func (p *ProgressBar) createWidget() {
	p.widget = NewWidget(append([]Opt{
		Opts.TrackHover(true),
		Opts.CursorEnterHandler(func(*CursorEnterEventArgs) { p.hovering = true }),
		Opts.CursorExitHandler(func(*CursorExitEventArgs) { p.hovering = false }),
	}, p.widgetOpts...)...)
	if p.labelFunc != nil {
		p.label = NewText(append([]TextOpt{TextOpts.Position(TextPositionCenter, TextPositionCenter)}, p.labelOpts...)...)
		p.label.GetWidget().setParent(p.widget)
	}
}
