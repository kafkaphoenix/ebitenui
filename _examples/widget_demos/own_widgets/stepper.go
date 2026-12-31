package main

import "github.com/ebitenui/ebitenui/widget"

// stepper is a setting's name, and its value between two buttons that step
// it: a widget made of widgets. Embedding a container is all it takes: the
// container lays the parts out, draws them, gives them the theme and the
// input, and passes their focus on.
type stepper struct {
	*widget.Container
	low, high, at int
	name          func(v int) string // what a value shows as
	value         *widget.Text
	less, more    *widget.Button
	changed       func(v int)
}

// newStepper returns a stepper of values from low to high, at at.
func newStepper(label string, low, high, at int, name func(v int) string, changed func(v int)) *stepper {
	s := &stepper{low: low, high: high, at: at, name: name, changed: changed}
	s.Container = widget.NewContainer(widget.ContainerOpts.Layout(widget.NewGridLayout(
		widget.GridLayoutOpts.Columns(4), widget.GridLayoutOpts.Spacing(8, 0),
	)))
	width := func(w int) widget.TextOpt {
		return widget.TextOpts.WidgetOpts(widget.Opts.MinSize(w, 0),
			widget.Opts.LayoutData(widget.GridLayoutData{VerticalPosition: widget.GridLayoutPositionCenter}))
	}
	step := func(sign string, by int) *widget.Button {
		return widget.NewButton(widget.ButtonOpts.TextLabel(sign), widget.ButtonOpts.WidgetOpts(widget.Opts.MinSize(32, 0)),
			widget.ButtonOpts.ClickedHandler(func(*widget.ButtonClickedEventArgs) { s.set(s.at + by) }))
	}
	s.value = widget.NewText(width(80), widget.TextOpts.Position(widget.TextPositionCenter, widget.TextPositionCenter))
	s.less, s.more = step("-", -1), step("+", 1)
	title := widget.NewText(width(110), widget.TextOpts.TextLabel(label), widget.TextOpts.Position(widget.TextPositionStart, widget.TextPositionCenter))
	s.AddChild(title, s.less, s.value, s.more)
	s.show()
	return s
}

// set moves the value to v, within its bounds, telling of a change.
func (s *stepper) set(v int) {
	if v = min(max(v, s.low), s.high); v == s.at {
		return
	}
	s.at = v
	s.show()
	s.changed(v)
}

// show has the parts show the value; a button that leads nowhere is
// disabled.
func (s *stepper) show() {
	s.value.Label = s.name(s.at)
	s.less.GetWidget().Disabled, s.more.GetWidget().Disabled = s.at == s.low, s.at == s.high
}
