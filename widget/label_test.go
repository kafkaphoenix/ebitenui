package widget_test

import (
	"image/color"
	"testing"

	"github.com/ebitenui/ebitenui/widget"

	"github.com/matryer/is"
)

func TestLabel_SetLabel(t *testing.T) {
	is := is.New(t)

	l := newLabel(t)

	l.Label = "foo"
	render(l, t)

	is.Equal(labelText(l).Label, "foo")
}

// A label set in place is laid out for its size as the next frame draws.
func TestLabel_LaidOutForALabelSetInPlace(t *testing.T) {
	is := is.New(t)
	l := widget.NewLabel(widget.LabelOpts.Text("short", loadFont(t), &widget.LabelColor{Idle: color.White}))
	_, drv := column(t, l)
	l.Label = "a label far longer than it was"
	drv.Frames(1)
	w, _ := l.PreferredSize()
	is.Equal(l.GetWidget().Rect.Dx(), w)
}

// A label set with SetLabel after the UI's update is laid out for its size
// as that frame draws; set before the label joins a UI, it shows once it
// does.
func TestLabel_SetLabelLaidOutInItsFrame(t *testing.T) {
	is := is.New(t)
	early := widget.NewLabel(widget.LabelOpts.Text("before", loadFont(t), &widget.LabelColor{Idle: color.White}))
	early.SetLabel("set before")
	l := widget.NewLabel(widget.LabelOpts.Text("short", loadFont(t), &widget.LabelColor{Idle: color.White}))
	ui, _ := column(t, early, l)
	is.Equal(early.Text().DrawnLines(), []string{"set before"})
	_, change := changer(t, ui)
	change(func() { l.SetLabel("a label far longer than it was") })
	w, _ := l.PreferredSize()
	is.Equal(l.GetWidget().Rect.Dx(), w)
}

func newLabel(t *testing.T, opts ...widget.LabelOpt) *widget.Label {
	t.Helper()

	l := widget.NewLabel(append(opts, widget.LabelOpts.Text("", loadFont(t), &widget.LabelColor{
		Idle:     color.White,
		Disabled: color.Black,
	}))...)
	l.GetWidget().Queue().Run()
	render(l, t)
	return l
}

func labelText(l *widget.Label) *widget.Text {
	return l.Text()
}
