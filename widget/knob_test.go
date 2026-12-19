package widget_test

import (
	"image"
	"math"
	"testing"

	"github.com/ebitenui/ebitenui"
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
	ui, drv := column(t, k)
	drv.Frames(1)
	return k, ui, drv
}

// A knob turns up as dragged up or right and down as dragged down or left,
// the two adding, its whole range in 200 pixels, within its Min and Max,
// back where pressed at the value it had, telling of each value it
// reaches.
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
		{image.Pt(20, 0), 60},    // right: up
		{image.Pt(-40, 0), 30},   // left: down
		{image.Pt(20, -20), 70},  // up and right: both
		{image.Pt(20, 20), 50},   // down and right: neither
		{image.Pt(20, 62), 29},
	} {
		drv.Cursor = at.Add(step.by)
		drv.Frames(1)
		is.Equal(k.Current, step.want)
	}
	drv.Mouse[ebiten.MouseButtonLeft] = false
	drv.Frames(1)
	drv.Cursor = at.Add(image.Pt(0, -100)) // let go: no turn
	drv.Frames(1)
	is.Equal(k.Current, 29)
	k.GetWidget().Queue().Run()
	is.Equal(told[len(told)-1], 29)
	is.Equal(told[0], 70)
}

// A click turns a knob nothing, though the pointer moves a pixel or two
// as it presses, nor one after a drag: a drag turns it once it has moved a
// few pixels, either way.
func TestKnob_ClickTurnsNothing(t *testing.T) {
	is := is.New(t)
	var told []int
	k, _, drv := knobUI(t, &told)
	at := center(k.GetWidget().Rect)
	drv.Cursor = at
	drv.Frames(1)
	drv.Mouse[ebiten.MouseButtonLeft] = true
	drv.Frames(1)
	drv.Cursor = at.Add(image.Pt(1, -2))
	drv.Frames(1)
	drv.Mouse[ebiten.MouseButtonLeft] = false
	drv.Frames(1)
	is.Equal(k.Current, 50)
	is.Equal(len(told), 0)

	drv.Cursor = at
	drv.Frames(1)
	drv.Mouse[ebiten.MouseButtonLeft] = true
	drv.Frames(1)
	drv.Cursor = at.Add(image.Pt(6, 0)) // past the slop, sideways: turned as far
	drv.Frames(1)
	is.Equal(k.Current, 53)
	drv.Mouse[ebiten.MouseButtonLeft] = false
	drv.Frames(1)

	drv.Cursor = at // a click after a drag turns nothing either
	drv.Frames(1)
	drv.Mouse[ebiten.MouseButtonLeft] = true
	drv.Frames(1)
	drv.Cursor = at.Add(image.Pt(1, -2))
	drv.Frames(1)
	drv.Mouse[ebiten.MouseButtonLeft] = false
	drv.Frames(1)
	is.Equal(k.Current, 53)
}

// A knob turns a step a notch of the wheel, and with Left and Right while
// focused, leaving Up and Down to the focus.
func TestKnob_WheelAndKeys(t *testing.T) {
	is := is.New(t)
	var told []int
	k, _, drv := knobUI(t, &told, widget.KnobOpts.Step(5))
	drv.Cursor = center(k.GetWidget().Rect)
	drv.WheelY = 1
	drv.Frames(1)
	is.Equal(k.Current, 55)
	drv.WheelY = -2
	drv.Frames(1)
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
	drv.Mouse[ebiten.MouseButtonLeft] = false
	drv.Cursor, drv.WheelY = at, 1
	drv.Frames(1)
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

// A circular knob points where the pointer is around its middle, from its
// press on: up its middle value, right five sixths of its sweep along,
// left a quarter; near its middle the pointer moves it nothing; in the gap
// at its bottom it holds the end nearer, and it never wraps across the gap
// from one end to the other, but where it is pressed.
func TestKnob_CircularDrag(t *testing.T) {
	is := is.New(t)
	var told []int
	k, _, drv := knobUI(t, &told, widget.KnobOpts.Drag(widget.KnobDragCircular), widget.KnobOpts.InitialCurrent(0))
	c := center(k.GetWidget().Rect)
	drv.Cursor = c.Add(image.Pt(20, 0)) // right: 225 of its 270 degrees
	drv.Frames(1)
	drv.Mouse[ebiten.MouseButtonLeft] = true
	drv.Frames(2)           // the press, then its turn
	is.Equal(k.Current, 83) // where pressed, far from its 0
	for _, step := range []struct {
		at   image.Point
		want int
	}{
		{image.Pt(2, 1), 83},    // near its middle: nothing
		{image.Pt(14, 14), 100}, // its end, down and right
		{image.Pt(1, 20), 100},  // in the gap, its Max's side
		{image.Pt(-1, 20), 100}, // across the gap: no wrap
		{image.Pt(-20, 0), 100}, // left, past the gap: still no wrap
		{image.Pt(0, -20), 50},  // back up, along the sweep
		{image.Pt(-20, 0), 17},
		{image.Pt(-1, 20), 0}, // in the gap, its Min's side
	} {
		drv.Cursor = c.Add(step.at)
		drv.Frames(1)
		is.Equal([2]any{step.at, k.Current}, [2]any{step.at, step.want})
	}
}

// A knob whose range is empty points at its start, and one drawn before it
// is validated draws nothing and doesn't panic.
func TestKnob_EmptyRangeAndEarlyRender(t *testing.T) {
	is := is.New(t)
	k := widget.NewKnob(widget.KnobOpts.MinMax(5, 5), widget.KnobOpts.InitialCurrent(5))
	k.Render(ebiten.NewImage(10, 10)) // before it is validated
	is.Equal(k.Angle(), widget.NewKnob(widget.KnobOpts.MinMax(0, 10)).Angle())
}
