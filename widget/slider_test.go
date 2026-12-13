package widget_test

import (
	img "image"
	"testing"

	"github.com/ebitenui/ebitenui/uitest"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"

	"github.com/ebitenui/ebitenui/event"
	"github.com/matryer/is"
)

// A slider starting at its Min, or at InitialCurrent, tells of no change
// as it first updates, whatever its range: where it starts is no change.
func TestSlider_Current_Initial(t *testing.T) {
	is := is.New(t)

	for _, opts := range [][]widget.SliderOpt{
		{widget.SliderOpts.MinMax(10, 20)},
		{widget.SliderOpts.MinMax(0, 10)},
		{widget.SliderOpts.MinMax(0, 10), widget.SliderOpts.InitialCurrent(4)},
	} {
		told := 0
		s := newSlider(t, append(opts, widget.SliderOpts.ChangedHandler(func(*widget.SliderChangedEventArgs) { told++ }))...)
		start := s.Current
		s.Update(&widget.UpdateObject{})
		event.ExecuteDeferred()
		is.Equal(s.Current, start)
		is.Equal(told, 0)
	}
}

// A slider starts at its Min, or where InitialCurrent puts it, whichever
// option comes first.
func TestSlider_StartsAtItsMin(t *testing.T) {
	is := is.New(t)

	is.Equal(newSlider(t, widget.SliderOpts.MinMax(0, 10)).Current, 0)
	is.Equal(newSlider(t, widget.SliderOpts.MinMax(-5, 10)).Current, -5)
	is.Equal(newSlider(t, widget.SliderOpts.InitialCurrent(4), widget.SliderOpts.MinMax(0, 10)).Current, 4)
	is.Equal(newSlider(t, widget.SliderOpts.MinMax(0, 10), widget.SliderOpts.InitialCurrent(4)).Current, 4)
}

func newSlider(t *testing.T, opts ...widget.SliderOpt) *widget.Slider {
	s := widget.NewSlider(append(opts, widget.SliderOpts.Images(&widget.SliderTrackImage{
		Idle: newNineSliceEmpty(t),
	}, &widget.ButtonImage{
		Idle:    newNineSliceEmpty(t),
		Pressed: newNineSliceEmpty(t),
	}))...)
	event.ExecuteDeferred()
	render(s, t)
	return s
}

// An inverted slider has its Max at the start of its track: a vertical
// one, a volume control, its largest values at the top. Up raises it, and
// a click on the track above the handle does too.
func TestSlider_Inverted(t *testing.T) {
	s := newSlider(t, widget.SliderOpts.Orientation(widget.DirectionVertical), widget.SliderOpts.MinMax(0, 100),
		widget.SliderOpts.InitialCurrent(100), widget.SliderOpts.Inverted(), widget.SliderOpts.PageSizeFunc(func() int { return 10 }))
	s.SetLocation(img.Rect(0, 0, 20, 200))
	screen := ebiten.NewImage(20, 200)
	handleAt := func() img.Rectangle {
		s.Render(screen)
		return s.Handle().GetWidget().Rect
	}
	if top := handleAt(); top.Min.Y != 0 {
		t.Errorf("at its Max the handle is at %v, want at the top", top)
	}
	s.Current = 0
	if bottom := handleAt(); bottom.Max.Y != 200 {
		t.Errorf("at its Min the handle is at %v, want at the bottom", bottom)
	}

	s.Focus(true)
	s.Update(&widget.UpdateObject{Actions: given(widget.ActionUp)})
	if s.Current != 10 {
		t.Errorf("Up took it to %d, want 10: up raises an inverted slider", s.Current)
	}
	d := uitest.Use(t)
	s.Current = 50
	h := handleAt()
	pointAt(s, d, img.Pt(10, h.Min.Y-5), true) // on the track, above the handle
	if s.Current != 60 {
		t.Errorf("a click above the handle took it to %d, want 60", s.Current)
	}
}

// A slider without a range, its Max not above its Min, shows its handle
// at the track's start and keeps its value.
func TestSlider_WithoutARange(t *testing.T) {
	is := is.New(t)
	s := newSlider(t, widget.SliderOpts.MinMax(5, 5), widget.SliderOpts.FixedHandleSize(16))
	s.SetLocation(img.Rect(0, 0, 200, 20))
	render(s, t)
	is.Equal(s.Handle().GetWidget().Rect, img.Rect(0, 0, 16, 20))
	s.Focus(true)
	s.Update(&widget.UpdateObject{Actions: given(widget.ActionRight)})
	is.Equal(s.Current, 5)
}

// wheeledSlider puts a slider from 0 to 100 a page of 10, 216 by 20, at
// 0 with opts, in the dark theme's UI.
func wheeledSlider(t *testing.T, opts ...widget.SliderOpt) (*widget.Slider, *uitest.Driver) {
	t.Helper()
	s := widget.NewSlider(append([]widget.SliderOpt{
		widget.SliderOpts.MinMax(0, 100), widget.SliderOpts.FixedHandleSize(16), widget.SliderOpts.PageSizeFunc(func() int { return 10 }),
		widget.SliderOpts.WidgetOpts(widget.WidgetOpts.MinSize(216, 20)),
	}, opts...)...)
	_, drv := column(t, s)
	drv.Frames(1)
	return s, drv
}

// A notch up moves a horizontal slider's handle right and a vertical one's
// up, a page each.
func TestSlider_WheelUpMovesItsHandle(t *testing.T) {
	is := is.New(t)
	vertical := []widget.SliderOpt{widget.SliderOpts.Orientation(widget.DirectionVertical), widget.SliderOpts.WidgetOpts(widget.WidgetOpts.MinSize(20, 216))}
	for _, c := range []struct {
		opts  []widget.SliderOpt
		moved func(from, to img.Point) bool
		want  int
	}{
		{nil, func(from, to img.Point) bool { return to.X > from.X }, 60},
		{vertical, func(from, to img.Point) bool { return to.Y < from.Y }, 40},
	} {
		s, drv := wheeledSlider(t, append(c.opts, widget.SliderOpts.InitialCurrent(50))...)
		from := center(s.Handle().GetWidget().Rect)
		drv.Cursor, drv.WheelY = from, 1
		drv.Frames(1)
		drv.WheelY = 0
		drv.Frames(1)
		is.Equal(s.Current, c.want)
		is.True(c.moved(from, center(s.Handle().GetWidget().Rect)))
	}
}

// The wheel on a slider's handle moves it a page a notch, as on its track,
// once; turned back at its Min, it stays there.
func TestSlider_WheelOnItsHandle(t *testing.T) {
	is := is.New(t)
	s, drv := wheeledSlider(t, widget.SliderOpts.InitialCurrent(50))
	drv.Cursor = center(s.Handle().GetWidget().Rect)
	drv.WheelY = 1
	drv.Frames(2)
	is.Equal(s.Current, 60)
	s.Current = 0
	drv.Frames(1)
	drv.Cursor = center(s.Handle().GetWidget().Rect)
	drv.WheelY = -1
	drv.Frames(2)
	is.Equal(s.Current, 0)
}

// Dragged, an inverted slider takes the value its handle shows: at its
// track's start, its Max.
func TestSlider_InvertedDragged(t *testing.T) {
	is := is.New(t)
	s := widget.NewSlider(widget.SliderOpts.MinMax(0, 100), widget.SliderOpts.FixedHandleSize(16), widget.SliderOpts.Inverted(),
		widget.SliderOpts.WidgetOpts(widget.WidgetOpts.MinSize(216, 20)))
	ui, drv := column(t, s)
	dragHandle(ui, drv, s, -300)
	is.Equal(s.Current, 100)
}
