package widget

import (
	img "image"
	"math"

	"github.com/ebitenui/ebitenui/event"
	"github.com/ebitenui/ebitenui/input"
	"github.com/hajimehoshi/ebiten/v2"
)

// ScrollbarPolicy tells when a scroll pane shows its scrollbar along an
// axis. It decides only what shows: the content scrolls that way whatever
// the policy, by the wheel, a drag, the keys or the game.
type ScrollbarPolicy int

const (
	// ScrollbarAuto shows the scrollbar while the content overflows the
	// view that way, and hides it while it fits, keeping its room, so the
	// view stays the same size and the other way's overflow doesn't change
	// as it shows or hides.
	ScrollbarAuto ScrollbarPolicy = iota
	// ScrollbarAlways always shows the scrollbar.
	ScrollbarAlways
	// ScrollbarNever shows no scrollbar and keeps no room for one.
	ScrollbarNever
	// ScrollbarAutoReflow shows the scrollbar while the content overflows
	// the view that way, as ScrollbarAuto does, and while it fits gives its
	// room to the view: the content reflows to the view's size as the
	// scrollbar shows and hides. For content as tall whatever its width, as
	// a list's rows, which then fill the view.
	ScrollbarAutoReflow
)

// The axes a scroll pane scrolls along, indexing its scrollbars.
const (
	axisY = iota
	axisX
)

// ScrollPane shows content in a view that scrolls up and down and
// sideways, with a scrollbar for each way as its ScrollbarPolicy says, by
// default while the content overflows the view that way. The wheel over the
// view scrolls it, sideways too, as do the scrollbars, dragging (with
// DragToScroll among its ScrollContainerOpts), the game setting the view's
// ScrollTop and ScrollLeft, and a widget inside given the focus, scrolled
// into view. MaxHeight caps the view's height; without it, the view is as
// tall as the pane's layout lets it be. Content narrower than the view is
// stretched to its width; content that comes to fit is scrolled back to
// its start. List and TextArea scroll in one.
//
// The view's scroll and the scrollbars are kept together as the pane
// updates, after its widgets, and again as it draws: a scrollbar moved
// since, by a drag or by the game, scrolls the view; otherwise it follows
// the view. The scrollbars are fitted to the content as the pane is placed,
// so a change of the content's size shows on them in the frame that lays
// it out; the view keeps the pixels scrolled as it is (ScrollContainer).
type ScrollPane struct {
	content       PreferredSizeLocateableWidget
	maxHeight     int
	spacing       int
	focusAt       float64
	policies      [2]ScrollbarPolicy // vertical, horizontal
	wheelStep     func() int
	viewOpts      []ScrollContainerOpt
	sliderOpts    []SliderOpt
	containerOpts []ContainerOpt

	init      *multiOnce
	container *Container
	grid      *GridLayout // the view, the vertical scrollbar beside it, the horizontal under them
	view      *ScrollContainer
	bars      [2]*Slider // vertical, horizontal; nil for ScrollbarNever
	rest      [2]scrollRest
	span      [2]int // the pixels of content past the view each way, as last fitted
	barAt     [2]int // where the pane last put each scrollbar
}

// ScrollPaneOpt is an option of NewScrollPane: it configures the pane.
type ScrollPaneOpt func(p *ScrollPane)

// ScrollPaneOptions is the type of ScrollPaneOpts, whose methods are the
// options of NewScrollPane.
type ScrollPaneOptions struct{}

// ScrollPaneOpts holds the options of NewScrollPane.
var ScrollPaneOpts ScrollPaneOptions

// NewScrollPane returns a scroll pane; its content is required.
func NewScrollPane(opts ...ScrollPaneOpt) *ScrollPane {
	p := &ScrollPane{focusAt: 0.5, init: &multiOnce{}}
	p.init.Append(p.createWidget)
	for _, o := range opts {
		o(p)
	}
	return p
}

// Content sets what the pane shows.
func (o ScrollPaneOptions) Content(c PreferredSizeLocateableWidget) ScrollPaneOpt {
	return func(p *ScrollPane) { p.content = c }
}

// MaxHeight caps the view's height, in pixels; 0 leaves it uncapped.
func (o ScrollPaneOptions) MaxHeight(h int) ScrollPaneOpt {
	return func(p *ScrollPane) { p.maxHeight = h }
}

// Spacing sets the gap between the view and the scrollbars, in pixels.
func (o ScrollPaneOptions) Spacing(s int) ScrollPaneOpt {
	return func(p *ScrollPane) { p.spacing = s }
}

// FocusAt sets where in the view a widget given the focus is scrolled to:
// a fraction of the way down, 0 at its top, 1 at its bottom; by default
// 0.5, halfway.
func (o ScrollPaneOptions) FocusAt(f float64) ScrollPaneOpt {
	return func(p *ScrollPane) { p.focusAt = f }
}

// VerticalScrollbar sets when the vertical scrollbar shows; by default
// ScrollbarAuto, while the content is taller than the view.
func (o ScrollPaneOptions) VerticalScrollbar(policy ScrollbarPolicy) ScrollPaneOpt {
	return func(p *ScrollPane) { p.policies[axisY] = policy }
}

// HorizontalScrollbar sets when the horizontal scrollbar shows; by default
// ScrollbarAuto, while the content is wider than the view.
func (o ScrollPaneOptions) HorizontalScrollbar(policy ScrollbarPolicy) ScrollPaneOpt {
	return func(p *ScrollPane) { p.policies[axisX] = policy }
}

// WheelStep sets how many pixels a notch of the wheel scrolls, from a
// device that gives only the wheel's units, as a list's three rows; by
// default a third of the view, each way. A device that gives pixels, as a
// touchpad, scrolls those.
func (o ScrollPaneOptions) WheelStep(pixels func() int) ScrollPaneOpt {
	return func(p *ScrollPane) { p.wheelStep = pixels }
}

// ScrollContainerOpts configures the view: its images, padding, dragging.
// The pane sets its content.
func (o ScrollPaneOptions) ScrollContainerOpts(opts ...ScrollContainerOpt) ScrollPaneOpt {
	return func(p *ScrollPane) { p.viewOpts = append(p.viewOpts, opts...) }
}

// SliderOpts configures the scrollbars: their images and sizes. The pane
// sets their direction, range and page.
func (o ScrollPaneOptions) SliderOpts(opts ...SliderOpt) ScrollPaneOpt {
	return func(p *ScrollPane) { p.sliderOpts = append(p.sliderOpts, opts...) }
}

// ContainerOpts configures the pane's own container, as its widget options
// and layout data.
func (o ScrollPaneOptions) ContainerOpts(opts ...ContainerOpt) ScrollPaneOpt {
	return func(p *ScrollPane) { p.containerOpts = append(p.containerOpts, opts...) }
}

// View returns the scroll container the content shows in.
func (p *ScrollPane) View() *ScrollContainer {
	p.init.Do()
	return p.view
}

// VerticalScrollbar returns the vertical scrollbar, nil with
// ScrollbarNever: its range is the pixels of content below the view.
func (p *ScrollPane) VerticalScrollbar() *Slider {
	p.init.Do()
	return p.bars[axisY]
}

// HorizontalScrollbar returns the horizontal scrollbar, nil with
// ScrollbarNever: its range is the pixels of content beside the view.
func (p *ScrollPane) HorizontalScrollbar() *Slider {
	p.init.Do()
	return p.bars[axisX]
}

// SetMaxHeight caps the view's height, in pixels, from the next layout on;
// 0 leaves it uncapped.
func (p *ScrollPane) SetMaxHeight(h int) {
	p.init.Do()
	if h == p.maxHeight {
		return
	}
	p.maxHeight = h
	p.view.GetWidget().LayoutData = GridLayoutData{MaxHeight: h}
	p.container.RequestRelayout()
	p.container.GetWidget().relayoutTree() // its preferred height changed
}

// GetWidget implements HasWidget.
func (p *ScrollPane) GetWidget() *Widget {
	p.init.Do()
	return p.container.GetWidget()
}

// PreferredSize implements PreferredSizer.
func (p *ScrollPane) PreferredSize() (int, int) {
	p.init.Do()
	return p.container.PreferredSize()
}

// SetLocation implements Locateable.
func (p *ScrollPane) SetLocation(rect img.Rectangle) {
	p.init.Do()
	p.container.SetLocation(rect)
}

// Validate validates the view, the scrollbars and the content in the UI's
// theme. It panics without Content.
func (p *ScrollPane) Validate() {
	if p.content == nil {
		panic("ScrollPane: Content is required.")
	}
	p.init.Do()
	p.container.Validate()
}

// RequestRelayout implements Relayoutable.
func (p *ScrollPane) RequestRelayout() {
	p.init.Do()
	p.container.RequestRelayout()
}

// SetupInputLayer implements input.Layerer.
func (p *ScrollPane) SetupInputLayer(layers *input.Layers) {
	p.init.Do()
	p.container.SetupInputLayer(layers)
}

// Render draws the view and the scrollbars, moved first to where the view
// was scrolled after the update: by the wheel, or to a widget given the
// focus.
func (p *ScrollPane) Render(screen *ebiten.Image) {
	p.init.Do()
	p.follow(axisY, &p.view.ScrollTop)
	p.follow(axisX, &p.view.ScrollLeft)
	p.container.Render(screen)
}

// Update updates the view and the scrollbars, then fits the scrollbars to
// the last layout and keeps them and the view's scroll together, so what
// is drawn next shows both as they are.
func (p *ScrollPane) Update(updObj *UpdateObject) {
	p.init.Do()
	p.container.Update(updObj)
	p.fit()
}

// GetFocusers returns the widgets in the content that take the focus and
// the scrollbars; with none in the content, the view itself while the
// content overflows it, without the scrollbars: one stop, scrolling both
// ways (ScrollContainer.Focus).
func (p *ScrollPane) GetFocusers() []Focuser {
	p.init.Do()
	if fs := p.view.GetFocusers(); len(fs) == 1 && fs[0] == &p.view.focus {
		return fs
	}
	return p.container.GetFocusers()
}

// GetDropTargets returns the drop targets the pane and its content are and
// hold.
func (p *ScrollPane) GetDropTargets() []HasWidget {
	p.init.Do()
	return p.container.appendChildDropTargets(appendDropTarget(nil, p))
}

// fit fits each scrollbar to the content as last laid out: as the pane is
// placed, for its first frame to show them, and as it updates; before the
// view is first laid out it leaves the scroll as it is, as given before.
func (p *ScrollPane) fit() {
	if p.view.GetWidget().Rect.Empty() {
		return
	}
	p.fitAxis(axisY, p.spanOf(axisY), &p.view.ScrollTop)
	p.fitAxis(axisX, p.spanOf(axisX), &p.view.ScrollLeft)
}

// spanOf returns the pixels of content past the view along axis a, as
// last laid out.
func (p *ScrollPane) spanOf(a int) int {
	view, content := p.view.ViewRect(), p.content.GetWidget().Rect
	if view.Empty() {
		return 0 // not laid out yet, or no room inside its padding: nothing overflows
	}
	if a == axisX {
		return max(0, content.Dx()-view.Dx())
	}
	return max(0, content.Dy()-view.Dy())
}

// fitAxis fits the scrollbar along axis a to span, the pixels of content
// past the view that way, showing it, with ScrollbarAuto or
// ScrollbarAutoReflow, while the content overflows, and keeps it and
// scroll, the view's that way, together (follow). Content that comes to fit
// is scrolled back to its start.
func (p *ScrollPane) fitAxis(a, span int, scroll *float64) {
	bar := p.bars[a]
	if span == 0 { // fitting, at its start
		*scroll = 0
		if bar != nil {
			bar.Current, p.barAt[a] = 0, 0
		}
	}
	if span != p.span[a] {
		p.span[a] = span
		if bar != nil {
			bar.Max = max(span, 1)
			switch p.policies[a] {
			case ScrollbarAuto:
				bar.GetWidget().SetVisibility(visibleIf(span > 0))
			case ScrollbarAutoReflow:
				p.reflow(a, span > 0)
			case ScrollbarAlways, ScrollbarNever: // shown always, or no scrollbar
			}
		}
	}
	p.follow(a, scroll)
}

// follow keeps the scrollbar along axis a and scroll, the view's that way,
// together, while the content last fitted overflows the view: a scrollbar
// moved since, dragged or set by the game, scrolls the view; otherwise it
// follows the view.
func (p *ScrollPane) follow(a int, scroll *float64) {
	bar, span := p.bars[a], p.span[a]
	if bar == nil || span == 0 {
		return
	}
	if bar.Current != p.barAt[a] { // moved by hand or by the game
		*scroll = min(1, max(0, float64(bar.Current)/float64(span)))
	}
	p.barAt[a] = int(math.Round(*scroll * float64(span)))
	bar.Current = p.barAt[a]
}

// reflow shows or hides the ScrollbarAutoReflow scrollbar along axis a,
// hidden with no room: the grid one column while the vertical one is, the
// horizontal one under the view still.
func (p *ScrollPane) reflow(a int, shown bool) {
	v := VisibilityNone
	if shown {
		v = VisibilityShow
	}
	w := p.bars[a].GetWidget()
	if w.GetVisibility() == v {
		return
	}
	w.SetVisibility(v)
	if a == axisY {
		p.grid.columns = 1
		if shown {
			p.grid.columns = 2
		}
	}
	p.container.RequestRelayout()
}

// scrollBy scrolls the view d pixels along axis a, toward the content's
// end for a positive d, within the content.
func (p *ScrollPane) scrollBy(a, d int) {
	span := p.spanOf(a)
	if d == 0 || span == 0 {
		return
	}
	scroll := &p.view.ScrollTop
	if a == axisX {
		scroll = &p.view.ScrollLeft
	}
	*scroll = min(1, max(0, *scroll+float64(d)/float64(span)))
}

// newBar returns the scrollbar along axis a, shown as its policy starts.
func (p *ScrollPane) newBar(a int) *Slider {
	dir := DirectionVertical
	if a == axisX {
		dir = DirectionHorizontal
	}
	view := func() int { // the view's size that way
		if a == axisX {
			return max(1, p.view.ViewRect().Dx())
		}
		return max(1, p.view.ViewRect().Dy())
	}
	bar := NewSlider(append(p.sliderOpts,
		SliderOpts.Orientation(dir),
		SliderOpts.MinMax(0, 1),
		// A page is a view: a press on the track scrolls a view.
		SliderOpts.PageSizeFunc(view),
	)...)
	// The handle is to the track what the view is to the content: the view
	// and the pixels past it, the bar's range.
	bar.handleShare = func() float64 {
		v := float64(view())
		return v / (v + float64(p.span[a]))
	}
	switch p.policies[a] {
	case ScrollbarAuto, ScrollbarNever: // fitting until fitted
		bar.GetWidget().SetVisibility(VisibilityHide)
	case ScrollbarAutoReflow: // fitting until fitted, with no room
		bar.GetWidget().SetVisibility(VisibilityNone)
	case ScrollbarAlways:
	}
	return bar
}

// wheel scrolls, for the view's ScrolledEvent, the pixels the platform's
// settings give, or, from a device that gives only the wheel's units, a
// notch's step, as far as the UI's wheel speed says (WheelSettings). Less
// than a pixel waits for more.
func (p *ScrollPane) wheel(a *ScrolledEventArgs) {
	dy, dx := a.DY, a.DX
	if dy == 0 {
		dy = a.Y * p.view.notch(axisY)
	}
	if dx == 0 {
		dx = a.X * p.view.notch(axisX)
	}
	speed := p.view.GetWidget().wheelSettings().Speed
	p.scrollBy(axisY, -p.rest[axisY].take(dy*speed))
	p.scrollBy(axisX, -p.rest[axisX].take(dx*speed))
}

func (p *ScrollPane) createWidget() {
	p.view = NewScrollContainer(append(p.viewOpts,
		ScrollContainerOpts.Content(p.content),
		ScrollContainerOpts.StretchContentWidth(),
		ScrollContainerOpts.WidgetOpts(Opts.LayoutData(GridLayoutData{MaxHeight: p.maxHeight})),
	)...)
	p.view.wheelStep = p.wheelStep
	p.view.focusAt = p.focusAt // the focus moved by keys and pads goes there too
	for a := range p.bars {
		if p.policies[a] != ScrollbarNever {
			p.bars[a] = p.newBar(a)
		}
	}
	p.view.GetWidget().ScrolledEvent.AddHandler(event.WrapHandler(p.wheel))
	p.view.GetWidget().FocusEvent.AddHandler(event.WrapHandler(func(a *FocusEventArgs) {
		if a.Focused && a.Widget != nil {
			p.view.ScrollVisible(a.Widget, p.focusAt)
		}
	}))

	columns := 1
	if p.bars[axisY] != nil && p.policies[axisY] != ScrollbarAutoReflow {
		columns = 2
	}
	p.grid = NewGridLayout(
		GridLayoutOpts.Columns(columns),
		GridLayoutOpts.Spacing(p.spacing, p.spacing),
		GridLayoutOpts.Stretch([]bool{true, false}, []bool{true, false}),
	)
	p.container = NewContainer(append(append([]ContainerOpt{ContainerOpts.WidgetOpts(Opts.TrackHover(true))}, p.containerOpts...),
		ContainerOpts.Layout(p.grid))...)
	p.container.AddChild(p.view)
	for _, bar := range p.bars {
		if bar != nil {
			p.container.AddChild(bar)
		}
	}
	p.viewOpts, p.sliderOpts, p.containerOpts = nil, nil, nil
}

// keepScroll scrolls p's view as old's was, for a widget building its pane
// anew as it validates, as on a change of theme: what showed stays, and a
// view holding the focus hands it on.
func (p *ScrollPane) keepScroll(old *ScrollPane) {
	if old == nil {
		return
	}
	p.View().ScrollTop, p.View().ScrollLeft = old.View().ScrollTop, old.View().ScrollLeft
	if old.View().IsFocused() {
		p.View().Focus(true)
	}
}

// scrollbarOpts returns a list's or a text area's scrollbar options from
// its slider params: a handle sized by the view unless they fix its size,
// and their images and track; none for no params, which leaves the theme's.
func scrollbarOpts(params *SliderParams) []SliderOpt {
	if params == nil {
		return nil
	}
	handle := 0
	if params.FixedHandleSize != nil {
		handle = *params.FixedHandleSize
	}
	opts := []SliderOpt{SliderOpts.FixedHandleSize(handle)}
	if params.HandleImage != nil {
		opts = append(opts, SliderOpts.HandleImage(params.HandleImage))
	}
	if params.TrackImage != nil {
		opts = append(opts, SliderOpts.TrackImage(params.TrackImage))
	}
	if params.MinHandleSize != nil {
		opts = append(opts, SliderOpts.MinHandleSize(*params.MinHandleSize))
	}
	if params.TrackOffset != nil {
		opts = append(opts, SliderOpts.TrackOffset(*params.TrackOffset))
	}
	if params.TrackPadding != nil {
		opts = append(opts, SliderOpts.TrackPadding(params.TrackPadding))
	}
	return opts
}
