package widget

import (
	"slices"
	"strconv"

	"github.com/ebitenui/ebitenui/event"
)

// Pages shows the list's entries a page at a time, whole: as many as fit
// its view on each page, one at least, with Back and Next buttons under it
// and the page's number between them, "2 / 3", while there is more than
// one page. The wheel over the list turns a page a notch, and PageUp,
// PageDown and the tab shoulders turn one while the focus is in the list;
// the view itself never scrolls. As entries come and go or the filter
// changes, the page shown stays, or the last one if there are fewer now;
// the pages are split again as the view's size changes. The buttons take
// the arrows' look (ArrowImage, ArrowColor, ArrowHeight) and no focus.
// Pages takes the place of Arrows, which a paged list doesn't show.
func (o ListOptions) Pages() ListOpt {
	return func(l *List) { l.pages.on = true }
}

// listPages is a paged list's state (Pages).
type listPages struct {
	on       bool
	page     int   // the page shown
	starts   []int // each page's first entry in filtered
	filtered []any // the entries the filter keeps, every page's
	forH     int   // the view's height the pages were split for
	stale    bool  // the entries changed since they were split
	shown    bool  // the bar shows: more than one page
	notches  float64

	bar        *Container
	back, next *Button
	label      *Text
}

// count is how many pages there are, one at least.
func (p *listPages) count() int { return max(1, len(p.starts)) }

// window returns the entries of the page shown, all of them before the
// pages are first split.
func (p *listPages) window() []any {
	if len(p.starts) == 0 {
		p.page = 0
		return p.filtered
	}
	p.page = min(p.page, len(p.starts)-1)
	lo := min(p.starts[p.page], len(p.filtered))
	hi := len(p.filtered)
	if p.page+1 < len(p.starts) {
		hi = min(p.starts[p.page+1], hi)
	}
	return p.filtered[lo:hi]
}

// split returns where each page starts among entries of the heights
// given, each page holding as many as fit room, one at least.
func split(heights []int, room int) []int {
	starts := []int{0}
	used := 0
	for i, h := range heights {
		if used > 0 && used+h > room {
			starts = append(starts, i)
			used = 0
		}
		used += h
	}
	return starts
}

// makePageBar makes the paged list's bar, once, hidden until there is
// more than one page.
func (l *List) makePageBar() {
	p := &l.pages
	if p.bar != nil {
		return
	}
	p.back = NewButton(ButtonOpts.ClickedHandler(func(*ButtonClickedEventArgs) { l.turn(-1) }))
	p.next = NewButton(ButtonOpts.ClickedHandler(func(*ButtonClickedEventArgs) { l.turn(1) }))
	p.label = NewText(TextOpts.Position(TextPositionCenter, TextPositionCenter))
	p.bar = NewContainer(ContainerOpts.Layout(NewGridLayout(GridLayoutOpts.Columns(3),
		GridLayoutOpts.Stretch([]bool{false, true, false}, []bool{true}))))
	p.bar.AddChild(p.back, p.label, p.next)
	p.bar.GetWidget().SetVisibility(VisibilityNone)
}

// lookPageBar gives the bar the list's look: the arrows' images and
// height, left and right arrows drawn in their color, and the page's
// number in the entries' face and color.
func (l *List) lookPageBar() {
	pr, p := l.computedParams, &l.pages
	h := *pr.ArrowHeight
	for i, b := range []*Button{p.back, p.next} {
		way := [2]arrowWay{arrowLeft, arrowRight}[i]
		b.definedParams.Image = pr.ArrowImage
		b.definedParams.GraphicImage = drawnArrow(way, h/2, 3*h/4, pr.ArrowColor)
		b.GetWidget().MinHeight, b.GetWidget().MinWidth = h, 2*h
		b.Validate()
	}
	p.label.SetFace(pr.EntryFace)
	p.label.SetColor(pr.ArrowColor)
}

// pageByWheel turns a page a notch of the wheel over the list's view, away
// from the player the page before; a touchpad's parts of a notch add up.
func (l *List) pageByWheel(a *ScrolledEventArgs) {
	p := &l.pages
	p.notches += a.Y
	for p.notches >= 1 {
		p.notches--
		l.turn(-1)
	}
	for p.notches <= -1 {
		p.notches++
		l.turn(1)
	}
}

// fitPages splits the entries into pages again as they changed or the
// view's height did: by the view's height with the bar showing, and as one
// page once they fit it with the bar's room back, so the bar comes and goes
// without flickering. Split otherwise, it shows the page as it stays, or
// the last; split the same, as when the bar takes its room, the page shown
// is right already.
func (l *List) fitPages() {
	p := &l.pages
	if !p.on || l.pane == nil {
		return
	}
	h := l.view().ViewRect().Dy()
	if h <= 0 || !p.stale && h == p.forH {
		return
	}
	p.stale, p.forH = false, h
	heights := make([]int, len(p.filtered))
	total := 0
	for i, e := range p.filtered {
		heights[i] = l.rows.entryHeight(e)
		total += heights[i]
	}
	_, bar := p.bar.PreferredSize() // the room it takes as it shows, its page's number maybe taller than its buttons
	if p.shown {
		bar = p.bar.GetWidget().Rect.Dy()
	}
	var starts []int // none for one page, all of them
	switch {
	case p.shown && total > h+bar:
		starts = split(heights, h)
	case !p.shown && total > h:
		starts = split(heights, h-bar) // the bar about to take its room
	}
	if !slices.Equal(starts, p.starts) {
		p.starts = starts
		l.showPage()
	}
	if shown := len(p.starts) > 1; shown != p.shown {
		p.shown = shown
		rows, visible := []bool{true}, VisibilityNone
		if shown {
			rows, visible = []bool{true, false}, VisibilityShow
			p.bar.PreferredSize() // its number told to the layout asked here, not asking another
		}
		p.bar.GetWidget().SetVisibility(visible)
		GridLayoutOpts.Stretch([]bool{true}, rows)(l.grid) // the hidden bar leaves the grid
		l.container.RequestRelayout()
	}
}

// turn shows the page by pages on from the one shown, as far as there are.
func (l *List) turn(by int) {
	p := &l.pages
	if page := min(max(p.page+by, 0), p.count()-1); page != p.page {
		p.page = page
		l.showPage()
	}
}

// showPage has the rows show the page's entries, the bar its number.
func (l *List) showPage() {
	p := &l.pages
	l.entries = p.window()
	if l.validated {
		l.rows.reshown()
	}
	l.resetFocusIndex()
	p.label.Label = strconv.Itoa(p.page+1) + " / " + strconv.Itoa(p.count())
	p.back.GetWidget().Disabled = p.page == 0
	p.next.GetWidget().Disabled = p.page >= p.count()-1
	l.container.GetWidget().markChanged()
}

// turnByKeys turns a page by PageUp, PageDown and the tab shoulders while
// the focus is in the list.
func (l *List) turnByKeys(actions *Actions) {
	if !l.pages.on || !l.GetWidget().holdsFocus() {
		return
	}
	if actions.Take(ActionPageUp) || actions.Take(ActionPreviousTab) {
		l.turn(-1)
	}
	if actions.Take(ActionPageDown) || actions.Take(ActionNextTab) {
		l.turn(1)
	}
}

// pageWheel hands the view's wheel to the pages.
func (l *List) pageWheel() {
	l.pane.view.GetWidget().ScrolledEvent.AddHandler(event.WrapHandler(l.pageByWheel))
}
