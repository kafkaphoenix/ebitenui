package widget_test

import (
	"image"
	"math"
	"testing"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/event"
	"github.com/ebitenui/ebitenui/uitest"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/matryer/is"
)

// knobUI puts a knob from 0 to 100 at 50, with opts, in the dark theme's
// UI, telling its changes into told, and draws a frame.
func knobUI(t *testing.T, told *[]int, opts ...widget.KnobOpt) (*widget.Knob, *ebitenui.UI, *uitest.Driver) {
	t.Helper()
	k := widget.NewKnob(append([]widget.KnobOpt{widget.KnobOpts.MinMax(0, 100), widget.KnobOpts.InitialCurrent(50),
		widget.KnobOpts.ChangedHandler(func(a *widget.KnobChangedEventArgs) { *told = append(*told, a.Current) })}, opts...)...)
	ui, drv := updatedUI(t, k)
	drv.Frames(1)
	return k, ui, drv
}

// A knob turns as dragged: up or right raises it, down or left lowers
// it, its whole range in 200 pixels, within its Min and Max, telling of
// each value it reaches.
func TestKnob_Drag(t *testing.T) {
	is := is.New(t)
	var told []int
	k, _, drv := knobUI(t, &told)
	at := center(k.GetWidget().Rect)
	drv.Cursor = at
	drv.Frames(1)
	drv.Mouse[ebiten.MouseButtonLeft] = true
	drv.Frames(1)
	for _, step := range []struct {
		by   image.Point
		want int
	}{
		{image.Pt(0, -40), 70},
		{image.Pt(0, -400), 100}, // its Max
		{image.Pt(0, 0), 50},     // back where pressed
		{image.Pt(20, 0), 60},
		{image.Pt(20, 40), 40},
	} {
		drv.Cursor = at.Add(step.by)
		drv.Frames(1)
		is.Equal(k.Current, step.want)
	}
	drv.Mouse[ebiten.MouseButtonLeft] = false
	drv.Frames(1)
	drv.Cursor = at.Add(image.Pt(0, -100)) // let go: no turn
	drv.Frames(1)
	is.Equal(k.Current, 40)
	event.ExecuteDeferred()
	is.Equal(told[len(told)-1], 40)
	is.Equal(told[0], 70)
}

// A knob turns a step a notch of the wheel, and with Left and Right while
// focused, leaving Up and Down to the focus.
func TestKnob_WheelAndKeys(t *testing.T) {
	is := is.New(t)
	var told []int
	k, _, _ := knobUI(t, &told, widget.KnobOpts.Step(5))
	k.GetWidget().ScrolledEvent.Fire(&widget.ScrolledEventArgs{Y: 1})
	event.ExecuteDeferred()
	is.Equal(k.Current, 55)
	k.GetWidget().ScrolledEvent.Fire(&widget.ScrolledEventArgs{Y: -2})
	event.ExecuteDeferred()
	is.Equal(k.Current, 45)

	a := given(widget.ActionRight)
	k.Update(&widget.UpdateObject{Actions: a})
	is.True(a.Left(widget.ActionRight)) // not focused
	k.Focus(true)
	for _, step := range []struct {
		act   widget.Action
		taken bool
		want  int
	}{{widget.ActionRight, true, 50}, {widget.ActionLeft, true, 45}, {widget.ActionUp, false, 45}, {widget.ActionDown, false, 45}} {
		a := given(step.act)
		k.Update(&widget.UpdateObject{Actions: a})
		is.Equal([2]any{!a.Left(step.act), k.Current}, [2]any{step.taken, step.want})
	}
}

// A disabled knob takes no drag, wheel nor key.
func TestKnob_Disabled(t *testing.T) {
	is := is.New(t)
	var told []int
	k, _, drv := knobUI(t, &told)
	k.GetWidget().Disabled = true
	at := center(k.GetWidget().Rect)
	drv.Cursor = at
	drv.Frames(1)
	drv.Mouse[ebiten.MouseButtonLeft] = true
	drv.Frames(1)
	drv.Cursor = at.Add(image.Pt(0, -40))
	drv.Frames(1)
	k.GetWidget().ScrolledEvent.Fire(&widget.ScrolledEventArgs{Y: 1})
	event.ExecuteDeferred()
	k.Focus(true)
	k.Update(&widget.UpdateObject{Actions: given(widget.ActionRight)})
	is.Equal(k.Current, 50)
}

// A knob hidden while dragged stops turning, the drag over even once
// shown again.
func TestKnob_HiddenStopsTheDrag(t *testing.T) {
	is := is.New(t)
	var told []int
	k, _, drv := knobUI(t, &told)
	at := center(k.GetWidget().Rect)
	drv.Cursor = at
	drv.Frames(1)
	drv.Mouse[ebiten.MouseButtonLeft] = true
	drv.Frames(1)
	drv.Cursor = at.Add(image.Pt(0, -20))
	drv.Frames(1)
	is.Equal(k.Current, 60)
	k.GetWidget().SetVisibility(widget.VisibilityHide)
	drv.Cursor = at.Add(image.Pt(0, -60))
	drv.Frames(1)
	is.Equal(k.Current, 60)
	k.GetWidget().SetVisibility(widget.VisibilityShow)
	drv.Cursor = at.Add(image.Pt(0, -80))
	drv.Frames(1)
	is.Equal(k.Current, 60) // held still, but the drag ended
}

// A knob's indicator points from -135 degrees, straight up being 0, at
// its Min, to 135 at its Max, through 0 at the middle of its range.
func TestKnob_Angle(t *testing.T) {
	is := is.New(t)
	var told []int
	k, _, _ := knobUI(t, &told)
	for _, c := range []struct{ v, deg int }{{0, -135}, {50, 0}, {100, 135}, {75, 68}} {
		k.Current = c.v
		is.Equal(int(math.Round(k.Angle()*180/math.Pi)), c.deg)
	}
}

// A knob takes its size and its face and indicator from its look, its
// theme's by default; without them it draws its own once, keeping them as
// it is validated again.
func TestKnob_Look(t *testing.T) {
	is := is.New(t)
	var told []int
	k, ui, drv := knobUI(t, &told)
	drv.Cursor = image.Pt(600, 400) // not hovered: idle
	drv.Frames(1)
	w, h := k.PreferredSize()
	size := *ui.PrimaryTheme.KnobTheme.Size
	is.Equal([2]int{w, h}, [2]int{size, size})
	face, indicator := k.Drawn()
	is.True(face == ui.PrimaryTheme.KnobTheme.Face.Idle && indicator == ui.PrimaryTheme.KnobTheme.Indicator)

	own := widget.NewKnob() // in no theme: its own
	own.Validate()
	face, indicator = own.Drawn()
	is.True(face != nil && indicator != nil)
	own.Validate()
	f2, i2 := own.Drawn()
	is.True(f2 == face && i2 == indicator)
}
