package widget_test

import (
	"image"
	"image/color"
	"strconv"
	"testing"

	"github.com/ebitenui/ebitenui"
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
		is.Equal(p.GetCurrent(), min(c.set, p.Max))                                        // kept up to Max
	}
	p.GetWidget().Queue().Run() // events tell as the UI's update ends
	is.Equal(told, [][2]int{{0, 1}, {1, 2}, {2, 3}, {3, 0}})

	unsorted := widget.NewProgressBar(widget.ProgressBarOpts.Levels(250, 0, 500, 100)) // in any order
	unsorted.SetCurrent(120)
	lowest, highest := unsorted.LevelRange()
	is.Equal([3]int{unsorted.Level(), lowest, highest}, [3]int{1, 100, 250})
	is.Equal([2]int{unsorted.Min, unsorted.Max}, [2]int{0, 500})
}

// toldBar returns a bar with marks, from 0 to 100 at value, and what its
// events tell, in order, once the UI's update ends: "filled", "emptied",
// "level 1", "reached 25", "left 25".
func toldBar(value int, opts ...widget.ProgressBarOpt) (*widget.ProgressBar, func() []string) {
	var told []string
	p := widget.NewProgressBar(append([]widget.ProgressBarOpt{
		widget.ProgressBarOpts.Values(0, 100, value),
		widget.ProgressBarOpts.FilledHandler(func(*widget.ProgressBarFilledEventArgs) { told = append(told, "filled") }),
		widget.ProgressBarOpts.EmptiedHandler(func(*widget.ProgressBarEmptiedEventArgs) { told = append(told, "emptied") }),
		widget.ProgressBarOpts.LevelChangedHandler(func(a *widget.ProgressBarLevelChangedEventArgs) {
			told = append(told, "level "+strconv.Itoa(a.Level))
		}),
		widget.ProgressBarOpts.MarkPassedHandler(func(a *widget.ProgressBarMarkPassedEventArgs) {
			if a.Reached {
				told = append(told, "reached "+strconv.Itoa(a.Mark))
			} else {
				told = append(told, "left "+strconv.Itoa(a.Mark))
			}
		}),
	}, opts...)...)
	return p, func() []string {
		p.GetWidget().Queue().Run() // events tell as the UI's update ends
		t := told
		told = nil
		return t
	}
}

// A bar tells of its value reaching Max and reaching Min, each time it
// comes to one from inside the range, a value set past it included; not
// as it stays there, nor as it is made there.
func TestProgressBar_TellsOfItsEnds(t *testing.T) {
	is := is.New(t)
	p, told := toldBar(100)
	is.Equal(told(), []string(nil)) // made full
	for _, c := range []struct {
		set  int
		told []string
	}{
		{50, nil},
		{100, []string{"filled"}},
		{120, nil}, // still full
		{99, nil},
		{150, []string{"filled"}},
		{0, []string{"emptied"}},
		{-5, nil},
		{1, nil},
		{-1, []string{"emptied"}},
	} {
		p.SetCurrent(c.set)
		is.Equal(told(), c.told) // after setting c.set
	}
}

// A bar tells of its value passing each of its marks, in the order
// passed: reached as it comes to the mark or past it, left as it goes
// back under it. Marks given in any order, or twice, tell once each.
func TestProgressBar_TellsOfMarksPassed(t *testing.T) {
	is := is.New(t)
	p, told := toldBar(0, widget.ProgressBarOpts.Marks(75, 25, 50, 25))
	for _, c := range []struct {
		set  int
		told []string
	}{
		{24, nil},
		{25, []string{"reached 25"}},
		{60, []string{"reached 50"}},
		{50, nil}, // at the mark: still reached
		{49, []string{"left 50"}},
		{100, []string{"reached 50", "reached 75", "filled"}},
		{10, []string{"left 75", "left 50", "left 25"}},
	} {
		p.SetCurrent(c.set)
		is.Equal(told(), c.told) // after setting c.set
	}
}

// A change that does several things tells of the marks it passes, then of
// the level it reaches, then of the end.
func TestProgressBar_TellsInOrder(t *testing.T) {
	is := is.New(t)
	p, told := toldBar(0, widget.ProgressBarOpts.Levels(0, 100, 200), widget.ProgressBarOpts.Marks(150))
	p.SetCurrent(200)
	is.Equal(told(), []string{"reached 150", "level 2", "filled"})
	p.SetCurrent(0)
	is.Equal(told(), []string{"left 150", "level 0", "emptied"})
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
		widget.ProgressBarOpts.WidgetOpts(widget.Opts.MinSize(200, 20)),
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

// A bar's LabelOpts reach its label's text: here at the bar's end, padded,
// its face still the bar's.
func TestProgressBar_LabelOpts(t *testing.T) {
	is := is.New(t)
	face := loadFont(t)
	p := widget.NewProgressBar(widget.ProgressBarOpts.Label(widget.ProgressBarPercent), widget.ProgressBarOpts.LabelFace(face),
		widget.ProgressBarOpts.LabelOpts(widget.TextOpts.Position(widget.TextPositionEnd, widget.TextPositionCenter),
			widget.TextOpts.Padding(&widget.Insets{Right: 6})),
		widget.ProgressBarOpts.WidgetOpts(widget.Opts.MinSize(200, 20)))
	column(t, p)
	label := p.LabelText().ComputedParams()
	is.Equal(label.Position.HTextPosition, widget.TextPositionEnd)
	is.Equal(label.Padding.Right, 6)
	is.Equal(label.Face, face)
}
