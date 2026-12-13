package widget

import (
	"image/color"

	"github.com/ebitenui/ebitenui/event"
	"github.com/ebitenui/ebitenui/image"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// A tab book's buttons in a row scroll in a bar of their own: a view as
// wide as the tab book, and an arrow at either side, shown while the
// buttons are wider than the bar. An arrow scrolls them most of a view its
// way, faded at their end; the wheel over them scrolls them, and a tab
// chosen or a button focused scrolls into view.

const (
	tabArrowWidth = 24  // an arrow button's width
	tabArrowStep  = 0.8 // the share of the view an arrow scrolls
	tabWheelStep  = 40  // the pixels a notch of the wheel scrolls
)

// makeStrip makes the bar the tab buttons scroll in: the view over them,
// and the arrows, hidden until they overflow.
func (t *TabBook) makeStrip() {
	none := image.NewNineSliceColor(color.Transparent)
	t.tabView = NewScrollContainer(
		ScrollContainerOpts.Content(t.btnContainer),
		ScrollContainerOpts.Image(&ScrollContainerImage{Idle: none, Disabled: none, Mask: image.NewNineSliceColor(color.White)}),
		ScrollContainerOpts.TabOrder(-1), // the tab buttons take the focus, and scroll into view
	)
	t.tabView.GetWidget().ScrolledEvent.AddHandler(event.WrapHandler(func(a *ScrolledEventArgs) {
		t.scrollTabs(-(a.X + a.Y) * tabWheelStep)
	}))
	t.tabView.GetWidget().FocusEvent.AddHandler(event.WrapHandler(func(a *FocusEventArgs) {
		if a.Focused && a.Widget != nil {
			t.tabView.ScrollVisible(a.Widget, 0.5)
		}
	}))
	t.arrows = [2]*Button{t.tabArrow(true), t.tabArrow(false)}
	t.stripGrid = NewGridLayout(GridLayoutOpts.Columns(1), GridLayoutOpts.Stretch([]bool{true}, []bool{true}))
	t.strip = NewContainer(ContainerOpts.Layout(t.stripGrid))
	t.strip.AddChild(t.arrows[0], t.tabView, t.arrows[1])
	t.overflows = false
}

// tabArrow returns an arrow button pointing left or right that scrolls the
// tabs its way; hidden, and out of the tab order: the tabs scroll to the
// focus by themselves. Its look comes as the tab book is validated
// (lookArrows).
func (t *TabBook) tabArrow(left bool) *Button {
	step := tabArrowStep
	if left {
		step = -step
	}
	b := NewButton(
		ButtonOpts.Graphic(nil),
		ButtonOpts.TabOrder(-1),
		ButtonOpts.WidgetOpts(WidgetOpts.MinSize(tabArrowWidth, 0)),
		ButtonOpts.ClickedHandler(func(*ButtonClickedEventArgs) {
			t.scrollTabs(step * float64(t.tabView.ViewRect().Dx()))
		}),
	)
	b.GetWidget().SetVisibility(VisibilityNone)
	return b
}

// lookArrows gives the arrows the tab buttons' look, their arrows drawn
// in the buttons' text color.
func (t *TabBook) lookArrows() {
	p := t.computedParams.TabButton
	for i, a := range t.arrows {
		a.definedParams.Image = p.Image
		a.definedParams.GraphicImage = tabArrowImage(i == 0, p.TextColor.Idle)
	}
}

// tabArrowImage draws an arrow 8 by 12 pixels pointing left or right, in c,
// and faded for an arrow at the tabs' end.
func tabArrowImage(left bool, c color.Color) *GraphicImage {
	arrow := func(alpha float32) *ebiten.Image {
		i := ebiten.NewImage(8, 12)
		var path vector.Path
		x0, x1 := float32(0), float32(8)
		if left {
			x0, x1 = x1, x0
		}
		path.MoveTo(x0, 0)
		path.LineTo(x1, 6)
		path.LineTo(x0, 12)
		path.Close()
		op := &vector.DrawPathOptions{AntiAlias: true}
		op.ColorScale.ScaleWithColor(c)
		op.ColorScale.ScaleAlpha(alpha)
		vector.FillPath(i, &path, &vector.FillOptions{}, op)
		return i
	}
	return &GraphicImage{Idle: arrow(1), Disabled: arrow(0.35)}
}

// scrollTabs scrolls the tab buttons by pixels, right for more.
func (t *TabBook) scrollTabs(by float64) {
	v := t.tabView
	span := v.ContentRect().Dx() - v.ViewRect().Dx()
	if span <= 0 {
		return
	}
	v.ScrollLeft = min(1, max(0, v.ScrollLeft+by/float64(span)))
	v.GetWidget().markChanged()
}

// fitStrip shows the arrows while the tab buttons are wider than their
// bar, the bar's grid three columns, and hides them, one column, while they
// fit; it fades an arrow at the tabs' end. It reports whether the arrows
// showed or hid.
func (t *TabBook) fitStrip() bool {
	if t.tabView == nil {
		return false
	}
	room := t.strip.GetWidget().Rect.Dx()
	if room == 0 {
		return false // not laid out yet
	}
	t.scrollToTab()
	w, _ := t.btnContainer.PreferredSize()
	over := w > room
	changed := over != t.overflows
	if changed {
		t.overflows = over
		v, columns, stretch := VisibilityNone, 1, []bool{true}
		if over {
			v, columns, stretch = VisibilityShow, 3, []bool{false, true, false}
		}
		for _, a := range t.arrows {
			a.GetWidget().SetVisibility(v)
		}
		t.stripGrid.columns, t.stripGrid.columnStretch = columns, stretch
		t.strip.RequestRelayout()
	}
	t.arrows[0].GetWidget().Disabled = t.tabView.ScrollLeft <= 0
	t.arrows[1].GetWidget().Disabled = t.tabView.ScrollLeft >= 1
	return changed
}
