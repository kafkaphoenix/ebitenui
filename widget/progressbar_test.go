package widget_test

import (
	"image"
	"image/color"
	"testing"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/event"
	eimage "github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/themes"
	"github.com/ebitenui/ebitenui/uitest"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/matryer/is"
)

// A bar's Levels split its values at their thresholds: its Min and Max the
// first and last, its level the last threshold reached, the range it shows
// that level's, the last level showing the one before it full. Reaching
// another level tells of it, with the level left.
func TestProgressBar_Levels(t *testing.T) {
	is := is.New(t)
	var told [][2]int
	p := widget.NewProgressBar(widget.ProgressBarOpts.Levels(0, 100, 250, 500),
		widget.ProgressBarOpts.LevelChangedHandler(func(a *widget.ProgressBarLevelChangedEventArgs) {
			told = append(told, [2]int{a.Previous, a.Level})
		}))
	is.Equal([2]int{p.Min, p.Max}, [2]int{0, 500})
	for _, c := range []struct{ set, level, lowest, highest int }{
		{0, 0, 0, 100},
		{99, 0, 0, 100},
		{100, 1, 100, 250},
		{120, 1, 100, 250},
		{499, 2, 250, 500},
		{600, 3, 250, 500}, // the most, full
		{50, 0, 0, 100},
	} {
		p.SetCurrent(c.set)
		lowest, highest := p.LevelRange()
		is.Equal([3]int{p.Level(), lowest, highest}, [3]int{c.level, c.lowest, c.highest}) // set
	}
	event.ExecuteDeferred() // events tell as the UI's update ends
	is.Equal(told, [][2]int{{0, 1}, {1, 2}, {2, 3}, {3, 0}})

	unsorted := widget.NewProgressBar(widget.ProgressBarOpts.Levels(250, 0, 500, 100)) // in any order
	unsorted.SetCurrent(120)
	lowest, highest := unsorted.LevelRange()
	is.Equal([3]int{unsorted.Level(), lowest, highest}, [3]int{1, 100, 250})
	is.Equal([2]int{unsorted.Min, unsorted.Max}, [2]int{0, 500})
}

// Without levels a bar's range is its Min and Max, its level 0.
func TestProgressBar_NoLevels(t *testing.T) {
	is := is.New(t)
	p := widget.NewProgressBar(widget.ProgressBarOpts.Values(10, 20, 15))
	lowest, highest := p.LevelRange()
	is.Equal([3]int{p.Level(), lowest, highest}, [3]int{0, 10, 20})
}

// The labels the library gives: the value's percent of the range shown,
// rounded down, and the value and the range's size, both counted from its
// start; with levels, the level's.
func TestProgressBar_LabelFormats(t *testing.T) {
	is := is.New(t)
	bar := widget.NewProgressBar
	is.Equal(widget.ProgressBarPercent(bar(widget.ProgressBarOpts.Values(0, 200, 90))), "45%")
	is.Equal(widget.ProgressBarPercent(bar(widget.ProgressBarOpts.Values(0, 3, 2))), "66%") // not 67 before it is
	is.Equal(widget.ProgressBarFraction(bar(widget.ProgressBarOpts.Values(0, 5, 3))), "3/5")
	levels := bar(widget.ProgressBarOpts.Levels(0, 100, 250))
	levels.SetCurrent(175)
	is.Equal(widget.ProgressBarPercent(levels), "50%")
	is.Equal(widget.ProgressBarFraction(levels), "75/150")
	empty := bar(widget.ProgressBarOpts.Values(5, 5, 5))
	is.Equal(widget.ProgressBarPercent(empty), "0%") // no range: none of it
}

// labeledBar puts a bar 200 by 20 with a label counting its calls in the
// dark theme's UI and draws a frame.
func labeledBar(t *testing.T, opts ...widget.ProgressBarOpt) (*widget.ProgressBar, *int, *uitest.Driver) {
	t.Helper()
	calls := new(int)
	p := widget.NewProgressBar(append([]widget.ProgressBarOpt{
		widget.ProgressBarOpts.Values(0, 10, 3),
		widget.ProgressBarOpts.WidgetOpts(widget.WidgetOpts.MinSize(200, 20)),
		widget.ProgressBarOpts.Label(func(p *widget.ProgressBar) string { *calls++; return widget.ProgressBarFraction(p) }),
	}, opts...)...)
	root := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout()))
	root.AddChild(p)
	ui := &ebitenui.UI{Container: root, PrimaryTheme: themes.GetBasicDarkTheme()}
	drv := uitest.New(t, 320, 240, ui.Update, ui.Draw)
	drv.Frames(1)
	return p, calls, drv
}

// A bar's Label shows what its func gives over the bar, centered, the func
// called as the value or the range changes, not each frame.
func TestProgressBar_LabelFollowsValue(t *testing.T) {
	is := is.New(t)
	p, calls, drv := labeledBar(t)
	is.Equal(p.LabelText().Label, "3/10")
	is.Equal(p.LabelText().GetWidget().Rect, p.GetWidget().Rect)
	drv.Frames(3)
	is.Equal(*calls, 1) // unchanged: not called again

	p.SetCurrent(4)
	drv.Frames(2)
	is.Equal(p.LabelText().Label, "4/10")
	p.Max = 20
	drv.Frames(1)
	is.Equal(p.LabelText().Label, "4/20")
	is.Equal(*calls, 3)
}

// A label takes its theme's text face and color, or the bar's own look's.
func TestProgressBar_LabelLook(t *testing.T) {
	is := is.New(t)
	p, _, _ := labeledBar(t)
	theme := themes.GetBasicDarkTheme()
	is.Equal(p.LabelText().ComputedParams().Color, theme.DefaultTextColor)
	red := color.NRGBA{255, 0, 0, 255}
	own, _, _ := labeledBar(t, widget.ProgressBarOpts.LabelColor(red))
	is.Equal(own.LabelText().ComputedParams().Color, color.Color(red))
}

// A disabled bar with no fill image draws its track.
func TestProgressBar_DisabledWithoutFill(t *testing.T) {
	track := &widget.ProgressBarImage{Idle: eimage.NewNineSliceColor(color.White)}
	p := widget.NewProgressBar(widget.ProgressBarOpts.TrackImage(track), widget.ProgressBarOpts.Values(0, 10, 5))
	p.GetWidget().Disabled = true
	root := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout()))
	root.AddChild(p)
	p.SetLocation(image.Rect(0, 0, 100, 10))
	ui := &ebitenui.UI{Container: root}
	drv := uitest.New(t, 320, 240, ui.Update, ui.Draw)
	drv.Frames(1) // no panic
}
