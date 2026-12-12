package widget_test

import (
	img "image"
	"image/color"
	"testing"
	"time"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/event"
	eimage "github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/themes"
	"github.com/ebitenui/ebitenui/uitest"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/matryer/is"
)

// newCarousel returns a carousel of n pages, 100 by 50 pixels, at 0,0 to
// 300,200, drawn once, and its pages.
func newCarousel(t *testing.T, n int, opts ...widget.CarouselOpt) (*widget.Carousel, []*simpleWidget) {
	t.Helper()
	pages := make([]*simpleWidget, n)
	ws := make([]widget.PreferredSizeLocateableWidget, n)
	for i := range pages {
		pages[i] = newSimpleWidget(100, 50, nil)
		ws[i] = pages[i]
	}
	c := widget.NewCarousel(append([]widget.CarouselOpt{widget.CarouselOpts.Pages(ws...)}, opts...)...)
	c.Validate()
	c.SetLocation(img.Rect(0, 0, 300, 200))
	c.Render(ebiten.NewImage(300, 200))
	return c, pages
}

// updateCarousel runs n updates of c, the input's too, and draws it.
func updateCarousel(c *widget.Carousel, n int) {
	for range n {
		updateOnce(c, &widget.UpdateObject{})
	}
	c.Render(ebiten.NewImage(300, 200))
}

// A carousel shows one page at a time, in the page area above its dots;
// Next and Previous move along, stopping at the ends unless it loops, and
// it tells of each move. For loading screens and tutorials.
func TestCarousel_Pages(t *testing.T) {
	is := is.New(t)

	var moves [][2]int
	c, pages := newCarousel(t, 3, widget.CarouselOpts.SlideTime(0),
		widget.CarouselOpts.PageChangedHandler(func(a *widget.CarouselPageChangedEventArgs) {
			moves = append(moves, [2]int{a.Previous, a.Page})
		}))
	is.Equal(c.Page(), 0)
	is.Equal(pages[0].GetWidget().Rect, c.PageRect())
	is.Equal(c.PageRect(), img.Rect(0, 0, 300, 180)) // the dots' row under it

	c.Next()
	event.ExecuteDeferred()
	is.Equal(c.Page(), 1)
	c.Render(ebiten.NewImage(300, 200))
	is.Equal(pages[1].GetWidget().Rect, c.PageRect())
	c.Previous()
	c.Previous() // the start
	is.Equal(c.Page(), 0)
	c.SetPage(2)
	c.Next() // the end
	event.ExecuteDeferred()
	is.Equal(c.Page(), 2)
	is.Equal(moves, [][2]int{{0, 1}, {1, 0}, {0, 2}})

	loop, _ := newCarousel(t, 3, widget.CarouselOpts.Loop())
	loop.Previous()
	is.Equal(loop.Page(), 2)
	loop.Next()
	is.Equal(loop.Page(), 0)
}

// A move slides the new page in over SlideTime, marking a change each
// update so a game that skips unchanged frames draws it; a still carousel
// marks none.
func TestCarousel_Slides(t *testing.T) {
	is := is.New(t)

	c, _ := newCarousel(t, 3, widget.CarouselOpts.SlideTime(500*time.Millisecond))
	count := changesOf(c)
	from := count()
	updateCarousel(c, 10)
	is.Equal(count(), from) // still
	c.Next()
	is.True(c.Sliding())
	from = count()
	updateCarousel(c, ebiten.TPS()/2)
	is.True(!c.Sliding())
	is.True(changesSince(count, from) >= ebiten.TPS()/2)
	from = count()
	updateCarousel(c, 10)
	is.Equal(count(), from) // still again
}

// A page moved to slides in from its side: a later page from the right,
// an earlier one, as SetPage goes back, from the left. A move to the page
// shown, as a looping carousel of one page moving on, is no move.
func TestCarousel_SlidesFromItsSide(t *testing.T) {
	is := is.New(t)
	c, pages := newCarousel(t, 3, widget.CarouselOpts.SlideTime(500*time.Millisecond))
	area := c.PageRect()
	c.SetPage(2)
	updateCarousel(c, 3)
	is.True(pages[2].GetWidget().Rect.Min.X > area.Min.X) // from the right
	updateCarousel(c, ebiten.TPS())
	c.SetPage(0)
	updateCarousel(c, 3)
	is.True(pages[0].GetWidget().Rect.Min.X < area.Min.X) // from the left

	moves := 0
	one, _ := newCarousel(t, 1, widget.CarouselOpts.Loop(), widget.CarouselOpts.SlideTime(500*time.Millisecond),
		widget.CarouselOpts.PageChangedHandler(func(*widget.CarouselPageChangedEventArgs) { moves++ }))
	one.Next()
	event.ExecuteDeferred()
	is.Equal(moves, 0)
	is.True(!one.Sliding())
}

// AutoAdvance moves on every while, round to the start with Loop, and
// waits while the pointer is over the carousel.
func TestCarousel_AutoAdvance(t *testing.T) {
	is := is.New(t)

	d := uitest.Use(t)
	d.Cursor = img.Pt(400, 400) // away
	c, _ := newCarousel(t, 2, widget.CarouselOpts.AutoAdvance(time.Second), widget.CarouselOpts.Loop(), widget.CarouselOpts.SlideTime(0))
	updateCarousel(c, ebiten.TPS()-1)
	is.Equal(c.Page(), 0)
	updateCarousel(c, 1)
	is.Equal(c.Page(), 1)
	updateCarousel(c, ebiten.TPS())
	is.Equal(c.Page(), 0) // round again

	d.Cursor = img.Pt(150, 100) // over it
	updateCarousel(c, 3*ebiten.TPS())
	is.Equal(c.Page(), 0)
	d.Cursor = img.Pt(400, 400)
	updateCarousel(c, ebiten.TPS()+1) // an update for the leaving to be told, as events are
	is.Equal(c.Page(), 1)
}

// In Steps mode a page is reached only once the steps before it are done:
// the game marks each as its condition is met. Going back is always
// allowed; with AdvanceWhenDone, a step done moves on by itself.
func TestCarousel_Steps(t *testing.T) {
	is := is.New(t)

	c, _ := newCarousel(t, 3, widget.CarouselOpts.Steps(), widget.CarouselOpts.SlideTime(0))
	c.Next()
	is.Equal(c.Page(), 0) // step 0 not done
	is.True(c.NextButton().GetWidget().Disabled)
	c.SetStepDone(0, true)
	is.True(c.StepDone(0))
	c.Render(ebiten.NewImage(300, 200))
	is.True(!c.NextButton().GetWidget().Disabled)
	c.SetPage(2)
	is.Equal(c.Page(), 0) // step 1 not done
	c.Next()
	is.Equal(c.Page(), 1)
	c.Previous()
	is.Equal(c.Page(), 0)
	c.SetStepDone(1, true)
	c.SetPage(2)
	is.Equal(c.Page(), 2)

	later, _ := newCarousel(t, 3, widget.CarouselOpts.Steps(), widget.CarouselOpts.SlideTime(0))
	later.SetStepDone(1, true)
	later.SetPage(2)
	is.Equal(later.Page(), 0) // step 0, before it, not done

	auto, _ := newCarousel(t, 3, widget.CarouselOpts.Steps(), widget.CarouselOpts.AdvanceWhenDone(), widget.CarouselOpts.SlideTime(0))
	auto.SetStepDone(0, true)
	is.Equal(auto.Page(), 1)
	auto.Previous()
	auto.SetStepDone(1, true) // not the step shown: no move
	is.Equal(auto.Page(), 0)
}

// The arrows and the dots move it: the right arrow on, the left back, a
// dot to its page; the arrows sit at the page area's sides.
func TestCarousel_ArrowsAndDots(t *testing.T) {
	is := is.New(t)

	d := uitest.Use(t)
	c, _ := newCarousel(t, 3, widget.CarouselOpts.SlideTime(0))
	next, prev := c.NextButton().GetWidget().Rect, c.PrevButton().GetWidget().Rect
	is.Equal(next, img.Rect(300-4-24, 90-16, 300-4, 90+16))
	is.Equal(prev, img.Rect(4, 90-16, 4+24, 90+16))

	is.True(c.PrevButton().GetWidget().Disabled) // nothing before the first page
	p := center(next)
	clickAt(c, d, p)
	is.Equal(c.Page(), 1)
	is.True(!c.PrevButton().GetWidget().Disabled)
	p = center(prev)
	clickAt(c, d, p)
	is.Equal(c.Page(), 0)
	p = center(c.DotRect(2))
	clickAt(c, d, p)
	is.Equal(c.Page(), 2)
	is.Equal(c.DotRect(1).Max.Y, 194) // in the row under the pages: 180 + 6 + 8

	none, _ := newCarousel(t, 3, widget.CarouselOpts.NoArrows(), widget.CarouselOpts.NoDots())
	is.Equal(none.PageRect(), img.Rect(0, 0, 300, 200))
	is.True(none.NextButton() == nil)
}

// drag drags the pointer from x0 to x1 at y 100 over four updates.
func drag(c *widget.Carousel, d *uitest.Devices, x0, x1 int) {
	d.Cursor = img.Pt(x0, 100)
	d.Mouse[ebiten.MouseButtonLeft] = true
	updateCarousel(c, 1)
	for _, f := range []int{1, 2, 3} {
		d.Cursor = img.Pt(x0+(x1-x0)*f/3, 100)
		updateCarousel(c, 1)
	}
	d.Mouse[ebiten.MouseButtonLeft] = false
	updateCarousel(c, 1)
}

// A swipe across more than a fifth of the page moves to the page that way;
// a shorter one springs back, as does one toward a page not reached yet.
func TestCarousel_Swipe(t *testing.T) {
	is := is.New(t)

	d := uitest.Use(t)
	c, _ := newCarousel(t, 3, widget.CarouselOpts.SlideTime(0))
	drag(c, d, 200, 100) // 100 left
	is.Equal(c.Page(), 1)
	drag(c, d, 100, 140) // 40 right: short
	is.Equal(c.Page(), 1)
	drag(c, d, 100, 200)
	is.Equal(c.Page(), 0)

	steps, pages := newCarousel(t, 3, widget.CarouselOpts.Steps(), widget.CarouselOpts.SlideTime(0))
	d.Cursor = img.Pt(200, 100)
	d.Mouse[ebiten.MouseButtonLeft] = true
	updateCarousel(steps, 1)
	d.Cursor = img.Pt(100, 100)
	updateCarousel(steps, 1)
	is.Equal(pages[0].GetWidget().Rect.Min.X, 0) // the page doesn't follow toward a step not reached
	d.Mouse[ebiten.MouseButtonLeft] = false
	updateCarousel(steps, 1)
	is.Equal(steps.Page(), 0) // step 0 not done

	still, _ := newCarousel(t, 3, widget.CarouselOpts.NoSwipe(), widget.CarouselOpts.SlideTime(0))
	drag(still, d, 200, 50)
	is.Equal(still.Page(), 0)
}

// A swipe let go past a fifth slides the page on from where the swipe
// left it: let go half way, the new page is about half way in.
func TestCarousel_SwipeSlidesOnFromWhereItIs(t *testing.T) {
	is := is.New(t)
	d := uitest.Use(t)
	c, pages := newCarousel(t, 3, widget.CarouselOpts.SlideTime(500*time.Millisecond))
	area := c.PageRect()
	drag(c, d, 250, 100) // 150 left: half the page
	is.Equal(c.Page(), 1)
	x := pages[1].GetWidget().Rect.Min.X - area.Min.X
	is.True(x > 100 && x < 170) // about half way in, not at the edge
}

// The page shown takes updates; the others don't.
func TestCarousel_UpdatesThePageShown(t *testing.T) {
	is := is.New(t)

	a, b := &boundRow{simpleWidget: *newSimpleWidget(10, 10, nil)}, &boundRow{simpleWidget: *newSimpleWidget(10, 10, nil)}
	c := widget.NewCarousel(widget.CarouselOpts.Pages(a, b))
	c.Validate()
	c.SetLocation(img.Rect(0, 0, 300, 200))
	updateCarousel(c, 3)
	is.Equal([]int{a.updates, b.updates}, []int{3, 0})
}

// Its preferred size is its largest page's, and the dots' row under it.
func TestCarousel_PreferredSize(t *testing.T) {
	is := is.New(t)

	c := widget.NewCarousel(widget.CarouselOpts.Pages(newSimpleWidget(100, 50, nil), newSimpleWidget(120, 40, nil)))
	c.Validate()
	w, h := c.PreferredSize()
	is.Equal([]int{w, h}, []int{120, 50 + 6 + 8 + 6})
}

// An update of a still carousel allocates nothing.
func TestCarousel_IdleUpdateAllocatesNothing(t *testing.T) {
	uitest.Use(t)
	c, _ := newCarousel(t, 3)
	updateCarousel(c, 1)
	if n := updateAllocs(c); n != 0 {
		t.Errorf("an update allocated %v times", n)
	}
}

// The arrows that can move it and the focusable widgets of the page shown
// take the focus: on the first page the left arrow can't, nor the right
// one on the last.
func TestCarousel_Focusers(t *testing.T) {
	is := is.New(t)

	b := widget.NewButton(widget.ButtonOpts.Image(&widget.ButtonImage{Idle: newNineSliceEmpty(t), Pressed: newNineSliceEmpty(t)}))
	c := widget.NewCarousel(widget.CarouselOpts.Pages(b, newSimpleWidget(10, 10, nil)), widget.CarouselOpts.SlideTime(0))
	c.Validate()
	fs := c.GetFocusers()
	is.Equal(len(fs), 2)
	is.True(fs[0] == c.NextButton() && fs[1] == b)
	c.Next()
	fs = c.GetFocusers()
	is.Equal(len(fs), 1)
	is.True(fs[0] == c.PrevButton())
}

// keyCarousel puts a carousel of three pages, the first two buttons side
// by side, after a button of its own, in a UI that keys and gamepads
// navigate, and draws a frame. Tab twice gives the carousel the focus.
func keyCarousel(t *testing.T, opts ...widget.CarouselOpt) (*widget.Carousel, []*widget.Button, *ebitenui.UI, *uitest.Driver) {
	t.Helper()
	buttons := []*widget.Button{newButton(t), newButton(t)}
	for _, b := range buttons {
		b.GetWidget().MinWidth, b.GetWidget().MinHeight = 40, 20
	}
	row := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout(widget.RowLayoutOpts.Spacing(10))))
	row.AddChild(buttons[0], buttons[1])
	c := widget.NewCarousel(append([]widget.CarouselOpt{
		widget.CarouselOpts.Pages(row, newSimpleWidget(200, 80, nil), newSimpleWidget(200, 80, nil)),
		widget.CarouselOpts.SlideTime(0),
	}, opts...)...)
	before := newButton(t)
	before.GetWidget().MinWidth, before.GetWidget().MinHeight = 40, 20
	root := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout(widget.RowLayoutOpts.Spacing(10))))
	root.AddChild(before, c)
	ui := &ebitenui.UI{Container: root, KeyFocus: true, GamepadFocus: true}
	drv := uitest.New(t, 640, 480, ui.Update, ui.Draw)
	drv.Frames(1)
	return c, buttons, ui, drv
}

// Left and Right turn the pages while an arrow holds the focus, the focus
// staying on the carousel: an arrow that can't move it any more, at the
// first or last page, gives the focus to the other. Left on the first page
// turns nothing, nor does Right on the last.
func TestCarousel_KeysTurnPages(t *testing.T) {
	is := is.New(t)
	c, _, _, drv := keyCarousel(t)
	drv.Key(ebiten.KeyTab)
	drv.Key(ebiten.KeyTab)
	is.True(c.NextButton().IsFocused()) // the left arrow can't move it yet
	for _, step := range []struct {
		key  ebiten.Key
		page int
		next bool // the right arrow holds the focus, else the left
	}{
		{ebiten.KeyRight, 1, true},
		{ebiten.KeyRight, 2, false},
		{ebiten.KeyRight, 2, false},
		{ebiten.KeyLeft, 1, false},
		{ebiten.KeyLeft, 0, true},
		{ebiten.KeyLeft, 0, true},
	} {
		drv.Key(step.key)
		is.Equal(c.Page(), step.page)                                                                             // the page
		is.Equal([2]bool{c.PrevButton().IsFocused(), c.NextButton().IsFocused()}, [2]bool{!step.next, step.next}) // the arrow holding the focus
	}
}

// A gamepad's D-pad turns the pages as the arrow keys do.
func TestCarousel_GamepadTurnsPages(t *testing.T) {
	is := is.New(t)
	c, _, _, drv := keyCarousel(t)
	drv.Key(ebiten.KeyTab)
	drv.Key(ebiten.KeyTab)
	is.True(c.NextButton().IsFocused())
	drv.Button(ebiten.StandardGamepadButtonLeftRight)
	is.Equal(c.Page(), 1)
	drv.Button(ebiten.StandardGamepadButtonLeftLeft)
	is.Equal(c.Page(), 0)
}

// Left and Right stay with the widgets of the page while one of them holds
// the focus: a gamepad's move it between the page's buttons, the page
// stays.
func TestCarousel_PageKeepsItsKeys(t *testing.T) {
	is := is.New(t)
	c, buttons, ui, drv := keyCarousel(t)
	ui.SetFocusedWidget(buttons[0])
	drv.Pads = make([]uitest.Pad, 1)
	drv.Frames(1)
	drv.Pads[0].Buttons[ebiten.StandardGamepadButtonLeftRight] = true
	drv.Frames(1)
	is.True(buttons[1].IsFocused())
	is.Equal(c.Page(), 0)
}

// A widget of a page that takes the focus by itself, a text input
// clicked, has its UI follow it, as in a container.
func TestCarousel_UIFollowsThePagesFocus(t *testing.T) {
	is := is.New(t)
	in := widget.NewTextInput(widget.TextInputOpts.WidgetOpts(widget.WidgetOpts.MinSize(150, 30)))
	c := widget.NewCarousel(widget.CarouselOpts.Pages(in, newSimpleWidget(200, 80, nil)))
	root := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout()))
	root.AddChild(c)
	ui := &ebitenui.UI{Container: root, KeyFocus: true, PrimaryTheme: themes.GetBasicDarkTheme()}
	drv := uitest.New(t, 640, 480, ui.Update, ui.Draw)
	drv.Frames(1)
	drv.ClickIn(in.GetWidget().Rect)
	is.True(in.IsFocused())
	is.True(ui.GetFocusedWidget() == in)
}

// AutoAdvance waits while an arrow holds the focus, as it does while the
// pointer is over the carousel.
func TestCarousel_AutoAdvanceWaitsForTheFocus(t *testing.T) {
	is := is.New(t)
	c, _, ui, drv := keyCarousel(t, widget.CarouselOpts.AutoAdvance(time.Second))
	drv.Cursor = img.Pt(600, 400)
	drv.Key(ebiten.KeyTab)
	drv.Key(ebiten.KeyTab)
	drv.Frames(2 * ebiten.TPS())
	is.Equal(c.Page(), 0)
	ui.SetFocusedWidget(nil)
	drv.Frames(ebiten.TPS() + 1)
	is.Equal(c.Page(), 1)
}

// A theme gives a carousel its arrows' and dots' look.
func TestCarousel_Theme(t *testing.T) {
	is := is.New(t)

	arrow := &widget.ButtonImage{Idle: eimage.NewNineSliceColor(color.Black), Pressed: eimage.NewNineSliceColor(color.White)}
	c := widget.NewCarousel(widget.CarouselOpts.Pages(newSimpleWidget(10, 10, nil)))
	c.GetWidget().SetTheme(&widget.Theme{CarouselTheme: &widget.CarouselParams{ArrowImage: arrow, DotColor: color.Black}})
	c.Validate()
	is.Equal(*c.ComputedParams().ArrowImage, *arrow)
	is.Equal(c.ComputedParams().DotColor, color.Black)
}

// While the game's window is unfocused, as minimized, a carousel moving on
// by itself waits, so no page goes by unseen; back in focus, it counts on
// from where it was.
func TestCarousel_AutoAdvanceWaitsWhileUnfocused(t *testing.T) {
	is := is.New(t)
	d := uitest.Use(t)
	d.Cursor = img.Pt(400, 400) // away, so hovering doesn't hold it
	c, _ := newCarousel(t, 3, widget.CarouselOpts.AutoAdvance(time.Second), widget.CarouselOpts.SlideTime(0))
	updateCarousel(c, ebiten.TPS()/2)
	d.Unfocused = true
	updateCarousel(c, 3*ebiten.TPS())
	is.Equal(c.Page(), 0) // waited
	d.Unfocused = false
	updateCarousel(c, ebiten.TPS()/2)
	is.Equal(c.Page(), 1) // its second, half before and half after
}

// A carousel without dots takes no click on its bottom row, where they
// would be, for a page.
func TestCarousel_NoDotsNoDotClicks(t *testing.T) {
	d := uitest.Use(t)
	dotted, _ := newCarousel(t, 3, widget.CarouselOpts.SlideTime(0))
	dot := center(dotted.DotRect(2)).Sub(dotted.GetWidget().Rect.Max) // from the bottom right corner
	c, _ := newCarousel(t, 3, widget.CarouselOpts.NoDots(), widget.CarouselOpts.SlideTime(0))
	d.Cursor = c.GetWidget().Rect.Max.Add(dot)
	d.Mouse[ebiten.MouseButtonLeft] = true
	updateCarousel(c, 1)
	d.Mouse[ebiten.MouseButtonLeft] = false
	updateCarousel(c, 1)
	if c.Page() != 0 {
		t.Errorf("page %d, want 0", c.Page())
	}
}

// A step marked done straight from NewCarousel, before the carousel is
// built, stays done, and with AdvanceWhenDone the carousel moves on.
func TestCarousel_StepDoneBeforeItIsBuilt(t *testing.T) {
	is := is.New(t)
	pages := func() widget.CarouselOpt {
		return widget.CarouselOpts.Pages(newSimpleWidget(100, 50, nil), newSimpleWidget(100, 50, nil))
	}
	c := widget.NewCarousel(pages(), widget.CarouselOpts.Steps())
	c.SetStepDone(0, true)
	is.True(c.StepDone(0))
	auto := widget.NewCarousel(pages(), widget.CarouselOpts.Steps(), widget.CarouselOpts.AdvanceWhenDone(), widget.CarouselOpts.SlideTime(0))
	auto.SetStepDone(0, true)
	is.Equal(auto.Page(), 1)
}

// A carousel turned straight from NewCarousel, before it is built, shows
// the page it was turned to.
func TestCarousel_TurnsBeforeItIsBuilt(t *testing.T) {
	is := is.New(t)
	c := widget.NewCarousel(widget.CarouselOpts.Pages(newSimpleWidget(100, 50, nil), newSimpleWidget(100, 50, nil), newSimpleWidget(100, 50, nil)),
		widget.CarouselOpts.SlideTime(0))
	c.SetPage(2)
	is.Equal(c.Page(), 2)
	c.Previous()
	is.Equal(c.Page(), 1)
	c.Validate()
	is.Equal(c.Page(), 1)
}
