package widget_test

import (
	img "image"
	"testing"

	"github.com/ebitenui/ebitenui/uitest"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/matryer/is"
)

// A drag starts past 8 pixels, and a fling keeps 0.95 of its speed each
// update, stopping under half a pixel, unless the UI says otherwise.
func TestDefaultDrag(t *testing.T) {
	is := is.New(t)
	is.Equal(widget.DefaultDrag(), widget.DragSettings{Start: 8, Fling: 0.95, Stop: 0.5})
}

// flung drags a 50 px view of 150 px to scroll with settings, up, or
// left over a row of the same, 21 pixels past its press, then 10 an
// update, lets go and returns the pixels the content moves each update
// after, until it stops.
func flung(t *testing.T, settings widget.DragSettings, sideways bool) []float64 {
	t.Helper()
	d := uitest.Use(t)
	var s *widget.ScrollContainer
	at, scroll := func(p int) img.Point { return img.Pt(25, p) }, func() float64 { return s.ScrollTop }
	if sideways {
		row := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout()))
		for range 10 {
			row.AddChild(newSimpleWidget(20, 50, nil))
		}
		ns := newNineSliceEmpty(t)
		s = widget.NewScrollContainer(widget.ScrollContainerOpts.Content(row), widget.ScrollContainerOpts.DragToScroll(),
			widget.ScrollContainerOpts.Image(&widget.ScrollContainerImage{Idle: ns, Mask: ns}))
		s.SetLocation(img.Rect(0, 0, 50, 50))
		inUI(s)
		render(s, t)
		at, scroll = func(p int) img.Point { return img.Pt(p, 25) }, func() float64 { return s.ScrollLeft }
	} else {
		s = newDragScroll(t, nil, widget.ScrollContainerOpts.DragToScroll())
	}
	stateOf(s).SetDrag(&settings)
	point := func(p int, pressed bool) {
		pointAt(s, d, at(p), pressed)
		s.Render(ebiten.NewImage(1, 1))
		s.GetWidget().Queue().Run()
	}
	point(45, true)
	point(24, true)
	point(14, true)
	var moves []float64
	for range 200 {
		last := scroll()
		point(14, false)
		if scroll() == last {
			break
		}
		moves = append(moves, (scroll()-last)*150)
	}
	return moves
}

// The UI's drag settings say when a press drags a scroll view's content,
// past Start along a way, and how the content flung slows: Fling of its
// speed kept each update, stopping under Stop.
func TestScrollContainer_DragSettings(t *testing.T) {
	is := is.New(t)

	d := uitest.Use(t)
	s := newDragScroll(t, nil, widget.ScrollContainerOpts.DragToScroll())
	late := widget.DefaultDrag()
	late.Start = 20
	stateOf(s).SetDrag(&late)
	pointerAt(t, s, s, d, 45, true)
	pointerAt(t, s, s, d, 30, true) // 15 px: past the defaults' 8, not 20
	is.Equal(s.ScrollTop, 0.0)
	pointerAt(t, s, s, d, 24, true) // 21 px: dragged
	is.True(nearly(s.ScrollTop, 21.0/150))
	pointerAt(t, s, s, d, 24, false)

	for _, sideways := range []bool{false, true} {
		half := widget.DefaultDrag()
		half.Fling = 0.5
		moves := flung(t, half, sideways) // 10 as it is let go, then half the speed before each update, under 0.5 stopping
		is.Equal(len(moves), 5)
		for i, want := range []float64{10, 5, 2.5, 1.25, 0.625} {
			is.True(nearly(moves[i], want))
		}
		half.Stop = 2
		is.Equal(len(flung(t, half, sideways)), 3) // 10, 5, 2.5: 1.25 is under 2
		half.Fling = 0
		is.Equal(len(flung(t, half, sideways)), 1)                 // only as it is let go
		is.True(len(flung(t, widget.DefaultDrag(), sideways)) > 5) // 0.95 an update: on to the end
	}
}

// The UI's drag Start says when a press swiping a carousel's page or a
// toast takes the press from what is under it: a 30 pixel swipe on a
// button, too short to turn the page or dismiss the toast, clicks nothing
// by default, and clicks it with a Start of 40.
func TestUI_DragSettingsSwipes(t *testing.T) {
	is := is.New(t)
	for _, swiped := range []string{"carousel", "toast"} {
		clicks := func(settings *widget.DragSettings) int {
			n := 0
			button := widget.NewButton(widget.ButtonOpts.WidgetOpts(widget.Opts.MinSize(180, 30)), // a fifth of a page this wide is 36
				widget.ButtonOpts.ClickedHandler(func(*widget.ButtonClickedEventArgs) { n++ }))
			if swiped == "carousel" {
				c := widget.NewCarousel(widget.CarouselOpts.Pages(button, newSimpleWidget(180, 30, nil)), widget.CarouselOpts.SlideTime(0))
				ui, drv := column(t, c)
				ui.Drag = settings
				drv.Frames(1)
				drv.Drag(middle(button), middle(button).Add(img.Pt(-30, 0)), 3)
				is.Equal(c.Page(), 0) // sprung back
				return n
			}
			d := &dismissing{}
			toast := d.toast(widget.ToastOpts.Dismissible())
			d.start(t, toast)
			d.ui.Drag = settings
			toast.ShowContent(button)
			d.drv.Frames(1)
			d.swipe(middle(button), 30, false)
			is.True(toast.Showing())
			return n
		}
		late := widget.DefaultDrag()
		late.Start = 40
		is.Equal([]any{swiped, clicks(nil)}, []any{swiped, 0})
		is.Equal([]any{swiped, clicks(&late)}, []any{swiped, 1})
	}
}
