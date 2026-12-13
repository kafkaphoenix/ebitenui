package widget_test

import (
	"image"
	"testing"

	"github.com/ebitenui/ebitenui/event"
	"github.com/ebitenui/ebitenui/uitest"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/matryer/is"
)

var thirds = []widget.SliderMark{{Value: 0, Label: "Low"}, {Value: 50, Label: "Mid"}, {Value: 100, Label: "High"}}

// markedSlider puts a slider from 0 to 100, 216 by 20 at least, with
// marks and opts, in the dark theme's UI, and draws two frames.
func markedSlider(t *testing.T, marks []widget.SliderMark, opts ...widget.SliderOpt) (*widget.Slider, *uitest.Driver) {
	t.Helper()
	s := widget.NewSlider(append([]widget.SliderOpt{
		widget.SliderOpts.MinMax(0, 100), widget.SliderOpts.FixedHandleSize(16), widget.SliderOpts.Marks(marks...),
		widget.SliderOpts.WidgetOpts(widget.WidgetOpts.MinSize(216, 20)),
	}, opts...)...)
	_, drv := column(t, s)
	drv.Frames(1)
	return s, drv
}

// along is where along the slider's axis r's middle is.
func along(s *widget.Slider, r image.Rectangle) int {
	c := center(r)
	if s.Orientation() == widget.DirectionVertical {
		return c.Y
	}
	return c.X
}

// A slider's marks show along its track where its handle shows their
// values, under the handle; without labels they take no room.
func TestSlider_Marks(t *testing.T) {
	is := is.New(t)
	plain := []widget.SliderMark{{Value: 0}, {Value: 25}, {Value: 100}}
	for _, opts := range [][]widget.SliderOpt{nil, {widget.SliderOpts.Inverted()}, {widget.SliderOpts.Orientation(widget.DirectionVertical),
		widget.SliderOpts.WidgetOpts(widget.WidgetOpts.MinSize(20, 216))}} {
		s, drv := markedSlider(t, plain, opts...)
		ticks := s.MarkRects()
		is.Equal(len(ticks), 3)
		for i, m := range plain {
			s.Current = m.Value
			drv.Frames(2)
			d := along(s, ticks[i]) - along(s, s.Handle().GetWidget().Rect)
			is.True(d >= -1 && d <= 1) // the mark where the handle shows its value
		}
		bare := widget.NewSlider(append([]widget.SliderOpt{widget.SliderOpts.MinMax(0, 100), widget.SliderOpts.FixedHandleSize(16),
			widget.SliderOpts.WidgetOpts(widget.WidgetOpts.MinSize(216, 20))}, opts...)...)
		column(t, bare)
		bw, bh := bare.PreferredSize()
		w, h := s.PreferredSize()
		is.Equal([2]int{w, h}, [2]int{bw, bh}) // no room of their own
	}
}

// A horizontal slider's mark labels show under its track, each centered
// on its mark, the slider taller by their room, the track and the handle
// above it.
func TestSlider_MarkLabels(t *testing.T) {
	is := is.New(t)
	s, _ := markedSlider(t, thirds)
	bare, _ := markedSlider(t, nil)
	_, h := s.PreferredSize()
	_, bh := bare.PreferredSize()
	labels, ticks := s.MarkLabels(), s.MarkRects()
	_, lh := labels[0].PreferredSize()
	is.True(h >= bh+lh) // room for the labels
	handle := s.Handle().GetWidget().Rect
	for i, l := range labels {
		is.Equal(l.Label, thirds[i].Label)
		r := l.GetWidget().Rect
		d := along(s, r) - along(s, ticks[i])
		is.True(d >= -1 && d <= 1)       // centered on its mark
		is.True(r.Min.Y >= handle.Max.Y) // under the track
		is.True(r.Max.Y <= s.GetWidget().Rect.Max.Y)
		is.True(ticks[i].Max.Y <= handle.Max.Y) // the mark on the track
	}
}

// A vertical slider's mark labels show at its track's side, each level
// with its mark, the slider wider by their room.
func TestSlider_MarkLabelsVertical(t *testing.T) {
	is := is.New(t)
	vertical := []widget.SliderOpt{widget.SliderOpts.Orientation(widget.DirectionVertical), widget.SliderOpts.WidgetOpts(widget.WidgetOpts.MinSize(20, 216))}
	s, _ := markedSlider(t, thirds, vertical...)
	bare, _ := markedSlider(t, nil, vertical...)
	w, _ := s.PreferredSize()
	bw, _ := bare.PreferredSize()
	labels, ticks := s.MarkLabels(), s.MarkRects()
	lw, _ := labels[2].PreferredSize()
	is.True(w >= bw+lw)
	handle := s.Handle().GetWidget().Rect
	for i, l := range labels {
		r := l.GetWidget().Rect
		d := along(s, r) - along(s, ticks[i])
		is.True(d >= -1 && d <= 1)
		is.True(r.Min.X >= handle.Max.X) // beside the track
		is.True(r.Max.X <= s.GetWidget().Rect.Max.X)
	}
}

// Snapping to its marks, a slider dragged shows and takes the mark
// nearest the pointer, telling of each mark it reaches once.
func TestSlider_SnapsWhenDragged(t *testing.T) {
	is := is.New(t)
	var told []int
	s := widget.NewSlider(widget.SliderOpts.MinMax(0, 100), widget.SliderOpts.FixedHandleSize(16), widget.SliderOpts.Marks(thirds...),
		widget.SliderOpts.SnapToMarks(), widget.SliderOpts.InitialCurrent(0),
		widget.SliderOpts.WidgetOpts(widget.WidgetOpts.MinSize(216, 20)),
		widget.SliderOpts.ChangedHandler(func(a *widget.SliderChangedEventArgs) { told = append(told, a.Current) }))
	ui, drv := column(t, s)
	dragHandle(ui, drv, s, 60) // past a quarter of the 200 the handle runs: nearer the middle
	ui.Draw(ebiten.NewImage(640, 480))
	is.Equal(s.Current, 50)
	is.Equal(along(s, s.Handle().GetWidget().Rect), along(s, s.MarkRects()[1])) // at the mark, not the pointer
	drv.Cursor = drv.Cursor.Add(image.Pt(10, 0))                                // still nearer the middle
	ui.Update()
	drv.Mouse[ebiten.MouseButtonLeft] = false
	ui.Update()
	event.ExecuteDeferred()
	is.Equal(s.Current, 50)
	is.Equal(told[0], 50)
	for _, v := range told {
		is.Equal(v, 50) // nothing between
	}
}

// Snapping, a slider dragged short of halfway to the next mark, or just
// halfway, takes the one before.
func TestSlider_SnapsToTheNearer(t *testing.T) {
	is := is.New(t)
	for _, c := range []struct{ dx, want int }{{40, 0}, {50, 0}, {52, 50}} { // 20, 25 (as near either), 26
		s := widget.NewSlider(widget.SliderOpts.MinMax(0, 100), widget.SliderOpts.FixedHandleSize(16), widget.SliderOpts.Marks(thirds...),
			widget.SliderOpts.SnapToMarks(), widget.SliderOpts.InitialCurrent(0), widget.SliderOpts.WidgetOpts(widget.WidgetOpts.MinSize(216, 20)))
		ui, drv := column(t, s)
		dragHandle(ui, drv, s, c.dx)
		is.Equal([2]int{c.dx, s.Current}, [2]int{c.dx, c.want})
	}
}

// Snapping to its marks, a focused slider's keys and wheel move it from
// mark to mark, from where it is between them to the next that way, its
// marks given in any order.
func TestSlider_SnapsByKeysAndWheel(t *testing.T) {
	is := is.New(t)
	s := newSlider(t, widget.SliderOpts.MinMax(0, 100), widget.SliderOpts.Marks(widget.SliderMark{Value: 100}, widget.SliderMark{Value: 0}, widget.SliderMark{Value: 50}),
		widget.SliderOpts.SnapToMarks(),
		widget.SliderOpts.InitialCurrent(0))
	s.Focus(true)
	for _, step := range []struct {
		act  widget.Action
		want int
	}{{widget.ActionRight, 50}, {widget.ActionRight, 100}, {widget.ActionRight, 100}, {widget.ActionLeft, 50}} {
		s.Update(&widget.UpdateObject{Actions: given(step.act)})
		is.Equal(s.Current, step.want)
	}
	s.Current = 30 // the game's, between marks
	s.Update(&widget.UpdateObject{Actions: given(widget.ActionLeft)})
	is.Equal(s.Current, 0)
	s.Current = 30
	s.Update(&widget.UpdateObject{Actions: given(widget.ActionRight)})
	is.Equal(s.Current, 50)
	wheeled, drv := wheeledSlider(t, widget.SliderOpts.Marks(thirds...), widget.SliderOpts.SnapToMarks(), widget.SliderOpts.InitialCurrent(30))
	drv.Cursor = center(wheeled.GetWidget().Rect)
	drv.WheelY = 1
	drv.Frames(2)
	is.Equal(wheeled.Current, 50)
}

// Snapping to marks within its range, a slider dragged past its last mark
// takes that mark, and its keys keep it at its end marks.
func TestSlider_SnapsWithinItsEndMarks(t *testing.T) {
	is := is.New(t)
	s := widget.NewSlider(widget.SliderOpts.MinMax(0, 100), widget.SliderOpts.FixedHandleSize(16),
		widget.SliderOpts.Marks(widget.SliderMark{Value: 20}, widget.SliderMark{Value: 50}, widget.SliderMark{Value: 80}),
		widget.SliderOpts.SnapToMarks(), widget.SliderOpts.WidgetOpts(widget.WidgetOpts.MinSize(216, 20)))
	ui, drv := column(t, s)
	dragHandle(ui, drv, s, 300)
	is.Equal(s.Current, 80)
	drv.Mouse[ebiten.MouseButtonLeft] = false
	ui.Update()
	s.Focus(true)
	s.Update(&widget.UpdateObject{Actions: given(widget.ActionRight)})
	is.Equal(s.Current, 80)
	s.Current = 20
	s.Update(&widget.UpdateObject{Actions: given(widget.ActionLeft)})
	is.Equal(s.Current, 20)
}
