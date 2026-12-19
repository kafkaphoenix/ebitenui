package widget_test

import (
	"image"
	"image/color"
	"math"
	"strings"
	"testing"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/input"
	"github.com/ebitenui/ebitenui/themes"
	"github.com/ebitenui/ebitenui/uitest"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/matryer/is"
)

// titledWindow opens a draggable window titled "Settings", with a close
// and a minimize button, over contents 240 by 160 at 50, 50, as
// placedWindow does.
func titledWindow(t *testing.T, opts ...widget.WindowOpt) (*widget.Window, *ebitenui.UI, *uitest.Driver) {
	t.Helper()
	return placedWindow(t, image.Pt(50, 50), image.Pt(240, 160), append([]widget.WindowOpt{
		widget.WindowOpts.Title("Settings"), widget.WindowOpts.CloseButton(), widget.WindowOpts.MinimizeButton(),
		widget.WindowOpts.Draggable(),
	}, opts...)...)
}

func rectOf(w *widget.Window) image.Rectangle { return w.GetContainer().GetWidget().Rect }

// iconOf is the image b's icon shows.
func iconOf(b *widget.Button) *ebiten.Image { return b.GraphicImage().Idle }

// A window's Title shows its title over its contents in the theme's look,
// in from the bar's start by its padding, its icons the theme's, drawn once
// for every window.
func TestWindow_Title(t *testing.T) {
	is := is.New(t)
	w, ui, _ := titledWindow(t)
	is.Equal(w.TitleText().Label, "Settings")
	theme := ui.PrimaryTheme
	is.Equal(w.TitleText().ComputedParams().Color, theme.WindowTheme.TitleColor)
	closeButton, _ := w.TitleButtons()
	is.True(iconOf(closeButton) == theme.WindowTheme.CloseIcon.Idle) // the theme's image itself
	title := w.TitleText().GetWidget().Rect
	is.True(title.Max.Y <= w.Contents.GetWidget().Rect.Min.Y) // above the contents
	is.Equal(title.Min.X-w.TitleBar.GetWidget().Rect.Min.X, theme.WindowTheme.TitlePadding.Left)
}

// The minimize button collapses the window to its title bar, its contents
// hidden without room, whatever its MinSize's height, not resized from its
// edge, telling of it once; pressed again, its restore icon then, also once
// validated again, it shows the window at its height again. The close
// button closes it.
func TestWindow_MinimizeAndClose(t *testing.T) {
	is := is.New(t)
	var told []bool
	closed := 0
	w, ui, drv := titledWindow(t, widget.WindowOpts.MinSize(200, 150), widget.WindowOpts.Resizeable(),
		widget.WindowOpts.MinimizedHandler(func(a *widget.WindowMinimizedEventArgs) { told = append(told, a.Minimized) }),
		widget.WindowOpts.ClosedHandler(func(*widget.WindowClosedEventArgs) { closed++ }))
	full := rectOf(w)
	closeButton, minimizeButton := w.TitleButtons()
	theme := ui.PrimaryTheme
	_, titleH := w.TitleBar.PreferredSize()
	edge := image.Pt(full.Max.X-2, full.Min.Y+titleH/2) // the right edge, beside the buttons
	drv.Cursor = edge
	drv.Frames(1)
	is.Equal(ui.Input().CursorShape(), input.CursorEWResize)

	drv.ClickIn(minimizeButton.GetWidget().Rect)
	drv.Frames(2)
	is.True(w.Minimized())
	is.Equal(rectOf(w).Dy(), titleH) // the title bar alone, under MinSize's 150
	_, preferred := w.GetContainer().PreferredSize()
	is.Equal(preferred, titleH) // the contents without room
	is.True(!w.Contents.GetWidget().IsVisible())
	is.True(iconOf(minimizeButton) == theme.WindowTheme.RestoreIcon.Idle)
	w.GetContainer().Validate() // as on a change of theme
	is.True(iconOf(minimizeButton) == theme.WindowTheme.RestoreIcon.Idle)
	drv.Cursor = edge
	drv.Frames(1)
	is.Equal(ui.Input().CursorShape(), input.CursorDefault) // no resize

	drv.ClickIn(minimizeButton.GetWidget().Rect)
	drv.Frames(2)
	is.True(!w.Minimized())
	is.Equal(rectOf(w), full) // as it was
	is.True(w.Contents.GetWidget().IsVisible())
	is.True(iconOf(minimizeButton) == theme.WindowTheme.MinimizeIcon.Idle)
	w.SetMinimized(false) // as it is: nothing to tell
	drv.Frames(1)
	is.Equal(told, []bool{true, false})

	drv.ClickIn(closeButton.GetWidget().Rect)
	drv.Frames(2)
	is.Equal(closed, 1)
	is.True(!ui.IsWindowOpen(w))
}

// The title bar drags the window, but a press on one of its buttons drags
// nothing.
func TestWindow_TitleButtonsDragNothing(t *testing.T) {
	is := is.New(t)
	w, _, drv := titledWindow(t)
	at := rectOf(w)
	closeButton, minimizeButton := w.TitleButtons()
	for _, b := range []*widget.Button{closeButton, minimizeButton} {
		from := b.GetWidget().Rect.Min.Add(image.Pt(3, 3))
		drv.Cursor = from
		drv.Frames(1)
		drv.Mouse[ebiten.MouseButtonLeft] = true
		drv.Frames(1)
		drv.Cursor = from.Add(image.Pt(60, 40)) // released away: no click
		drv.Frames(2)
		drv.Mouse[ebiten.MouseButtonLeft] = false
		drv.Frames(1)
		is.Equal(rectOf(w), at) // not moved
	}

	title := w.TitleText().GetWidget().Rect
	drv.Cursor = title.Min.Add(image.Pt(5, 5))
	drv.Frames(1)
	drv.Mouse[ebiten.MouseButtonLeft] = true
	drv.Frames(1)
	drv.Cursor = drv.Cursor.Add(image.Pt(60, 40))
	drv.Frames(2)
	drv.Mouse[ebiten.MouseButtonLeft] = false
	drv.Frames(1)
	is.Equal(rectOf(w), at.Add(image.Pt(60, 40))) // dragged by the title
}

// In a theme without a window look a title takes the theme's face and text
// color, its buttons clear, their icons drawn.
func TestWindow_TitleInAPlainTheme(t *testing.T) {
	is := is.New(t)
	face := themes.GetBasicDarkTheme().DefaultFace
	w := widget.NewWindow(widget.WindowOpts.Contents(widget.NewContainer()), widget.WindowOpts.Title("Log"),
		widget.WindowOpts.CloseButton(), widget.WindowOpts.MinimizeButton())
	ui := &ebitenui.UI{Container: widget.NewContainer(), PrimaryTheme: &widget.Theme{DefaultFace: face, DefaultTextColor: color.White}}
	ui.AddWindow(w)
	drv := uitest.New(t, 320, 240, ui.Update, ui.Draw)
	drv.Frames(2)
	is.Equal(w.TitleText().ComputedParams().Color, color.Color(color.White))
	closeButton, minimizeButton := w.TitleButtons()
	is.True(iconOf(closeButton) != nil && iconOf(minimizeButton) != nil)
}

// SetTitle shows a title in place of Title's from the next frame; a
// window without a Title bar keeps what its bar shows.
func TestWindow_SetTitle(t *testing.T) {
	is := is.New(t)
	w, _, drv := titledWindow(t)
	w.SetTitle("Rover")
	drv.Frames(1)
	is.Equal(w.TitleText().DrawnLines(), []string{"Rover"})

	own := widget.NewText(widget.TextOpts.TextLabel("Mine"))
	bar := widget.NewContainer()
	bar.AddChild(own)
	plain := widget.NewWindow(widget.WindowOpts.Contents(widget.NewContainer()), widget.WindowOpts.TitleBar(bar, 20))
	plain.SetTitle("Rover")
	is.Equal(own.Label, "Mine")
}

// A title longer than its bar's room shows as much of it as fits, ending
// with "…" before the bar's buttons.
func TestWindow_TitleCutBeforeItsButtons(t *testing.T) {
	is := is.New(t)
	title := longTitle + ", and longer still"
	w, _, _ := titledWindow(t, widget.WindowOpts.Title(title))
	measure := func(s string) float64 {
		v, _ := text.Measure(s, *w.TitleText().ComputedParams().Face, 0)
		return v
	}
	is.True(measure(title) > 240) // wider than the window
	line := w.TitleText().DrawnLines()[0]
	is.True(strings.HasSuffix(line, "…"))
	is.True(strings.HasPrefix(title, strings.TrimSuffix(line, "…")))
	_, minimize := w.TitleButtons()
	ends := w.TitleText().GetWidget().Rect.Min.X + int(math.Ceil(measure(line)))
	is.True(ends <= minimize.GetWidget().Rect.Min.X) // before the buttons
}

// A window prefers its title bar's and its contents' size together, within
// MinSize and MaxSize: placed at it, it shows its contents whole.
func TestWindow_PreferredSize(t *testing.T) {
	is := is.New(t)
	contents := widget.NewContainer(widget.ContainerOpts.WidgetOpts(widget.Opts.MinSize(100, 50)))
	w := widget.NewWindow(widget.WindowOpts.Contents(contents), widget.WindowOpts.Title("Settings"))
	ui := &ebitenui.UI{Container: widget.NewContainer(), PrimaryTheme: themes.GetBasicDarkTheme()}
	ui.ThemeWindow(w)
	pw, ph := w.PreferredSize()
	is.True(ph > 50) // the bar's height in it
	w.SetLocation(image.Rect(10, 10, 10+pw, 10+ph))
	ui.AddWindow(w)
	uitest.New(t, 640, 480, ui.Update, ui.Draw).Frames(1)
	is.Equal(contents.GetWidget().Rect.Size(), image.Pt(pw, 50))

	bounded := widget.NewWindow(widget.WindowOpts.Contents(widget.NewContainer(widget.ContainerOpts.WidgetOpts(widget.Opts.MinSize(100, 50)))),
		widget.WindowOpts.MinSize(300, 20), widget.WindowOpts.MaxSize(400, 30))
	bw, bh := bounded.PreferredSize()
	is.Equal(image.Pt(bw, bh), image.Pt(300, 30))
}

// A window without a title bar isn't minimized.
func TestWindow_MinimizeWithoutTitleBar(t *testing.T) {
	is := is.New(t)
	told := 0
	w := widget.NewWindow(widget.WindowOpts.Contents(widget.NewContainer()),
		widget.WindowOpts.MinimizedHandler(func(*widget.WindowMinimizedEventArgs) { told++ }))
	ui := &ebitenui.UI{Container: widget.NewContainer(), PrimaryTheme: themes.GetBasicDarkTheme()}
	ui.AddWindow(w)
	w.SetLocation(image.Rect(10, 10, 110, 70))
	w.SetMinimized(true)
	is.True(!w.Minimized())
	is.Equal(rectOf(w), image.Rect(10, 10, 110, 70))
	is.Equal(told, 0)
}

// A window's Params lay its own look over its theme's: here its title's
// color; without icons in its look a window draws its own once, kept,
// within three quarters of its title's line.
func TestWindow_TitleParams(t *testing.T) {
	is := is.New(t)
	red := color.NRGBA{255, 0, 0, 255}
	w, ui, drv := titledWindow(t, widget.WindowOpts.Params(&widget.WindowParams{TitleColor: red}))
	is.Equal(w.TitleText().ComputedParams().Color, color.Color(red))
	closeButton, _ := w.TitleButtons()
	is.True(iconOf(closeButton) == ui.PrimaryTheme.WindowTheme.CloseIcon.Idle) // the rest the theme's

	ui.PrimaryTheme.WindowTheme.CloseIcon = nil
	plain := widget.NewWindow(widget.WindowOpts.Contents(widget.NewContainer()), widget.WindowOpts.Title("Log"), widget.WindowOpts.CloseButton())
	ui.AddWindow(plain)
	drv.Frames(2)
	drawn, _ := plain.TitleButtons()
	icon := iconOf(drawn)
	is.True(icon != nil) // drawn
	m := (*ui.PrimaryTheme.WindowTheme.TitleFace).Metrics()
	is.True(float64(icon.Bounds().Dy()) <= (m.HAscent+m.HDescent)*3/4)
	plain.GetContainer().Validate() // validated again, as on a change of theme
	is.True(iconOf(drawn) == icon)  // the same, not drawn again
}

// A click on a draggable window's title bar moves it nowhere, and tells of
// no move.
func TestWindow_TitleClickTellsOfNoMove(t *testing.T) {
	is := is.New(t)
	moves := 0
	w, _, drv := titledWindow(t, widget.WindowOpts.MoveHandler(func(*widget.WindowChangedEventArgs) { moves++ }))
	r := rectOf(w)
	drv.Click(center(w.TitleText().GetWidget().Rect))
	is.Equal(rectOf(w), r)
	is.Equal(moves, 0)
}

// A window whose title has no minimize button collapses to its title bar
// all the same as the game minimizes it, telling of it.
func TestWindow_MinimizedWithoutItsButton(t *testing.T) {
	is := is.New(t)
	told := 0
	w, _, drv := placedWindow(t, image.Pt(50, 50), image.Pt(240, 160), widget.WindowOpts.Title("Settings"),
		widget.WindowOpts.MinimizedHandler(func(*widget.WindowMinimizedEventArgs) { told++ }))
	w.SetMinimized(true)
	drv.Frames(1)
	_, h := w.TitleBar.PreferredSize()
	is.Equal(rectOf(w).Dy(), h)
	is.Equal(told, 1)
}

// A window dragged by its title bar, by the mouse or a finger, tells of
// each move as it moves, with how far the pointer moved, and of nothing
// while the pointer rests; once let go, MoveEvent tells of the drag.
func TestWindow_DragTellsOfEachMove(t *testing.T) {
	for _, c := range []struct {
		name string
		drag func(drv *uitest.Driver, from, to image.Point, steps int)
	}{
		{"the mouse", (*uitest.Driver).Drag},
		{"a finger", (*uitest.Driver).Swipe},
	} {
		t.Run(c.name, func(t *testing.T) {
			is := is.New(t)
			var dragged []*widget.Window
			var diffs []image.Point
			moves := 0
			w, _, drv := titledWindow(t,
				widget.WindowOpts.DragHandler(func(a *widget.WindowDraggedEventArgs) {
					dragged, diffs = append(dragged, a.Window), append(diffs, a.Diff)
				}),
				widget.WindowOpts.MoveHandler(func(*widget.WindowChangedEventArgs) { moves++ }))
			r := rectOf(w)
			from := center(w.TitleText().GetWidget().Rect)
			c.drag(drv, from, from.Add(image.Pt(40, 30)), 4) // a press, four moves, a release
			is.Equal(rectOf(w), r.Add(image.Pt(40, 30)))
			is.Equal(len(diffs), 4)
			sum := image.Point{}
			for i, d := range diffs {
				is.Equal(dragged[i], w)
				is.True(d != image.Point{})
				sum = sum.Add(d)
			}
			is.Equal(sum, image.Pt(40, 30))
			is.Equal(moves, 1)
		})
	}
}

// A drag handler that snaps the window to a grid of 20 pixels moves it from
// cell to cell as the pointer moves a pixel an update: the drag places the
// window from where it was pressed, as far as the pointer moved since, not
// from where the handler left it.
func TestWindow_DragSnapsToAGrid(t *testing.T) {
	is := is.New(t)
	snap := func(r image.Rectangle) image.Rectangle {
		at := image.Pt((r.Min.X+10)/20*20, (r.Min.Y+10)/20*20)
		return r.Add(at.Sub(r.Min))
	}
	w, _, drv := titledWindow(t, widget.WindowOpts.DragHandler(func(a *widget.WindowDraggedEventArgs) {
		a.Window.SetLocation(snap(rectOf(a.Window)))
	}))
	r := rectOf(w) // at 50, 50
	from := center(w.TitleText().GetWidget().Rect)
	drv.Drag(from, from.Add(image.Pt(40, 0)), 40)
	is.Equal(rectOf(w), snap(r.Add(image.Pt(40, 0)))) // at 100, 60
}

// A window dragged or resized as it eases in moves or grows by the pointer
// alone, its transition's offset aside; clicked, it tells of no move.
func TestWindow_DraggedWhileEasingIn(t *testing.T) {
	slow := widget.WindowTransition{Duration: 60, In: widget.WindowMotion{Offset: image.Pt(0, 40)}}
	t.Run("clicked", func(t *testing.T) {
		is := is.New(t)
		moves := 0
		w, _, drv := titledWindow(t, widget.WindowOpts.Transition(slow),
			widget.WindowOpts.MoveHandler(func(*widget.WindowChangedEventArgs) { moves++ }))
		drv.Click(center(w.TitleText().GetWidget().Rect))
		is.Equal(moves, 0)
	})
	t.Run("dragged", func(t *testing.T) {
		is := is.New(t)
		w, _, drv := titledWindow(t, widget.WindowOpts.Transition(slow))
		from := center(w.TitleText().GetWidget().Rect)
		drv.Drag(from, from.Add(image.Pt(30, 0)), 3)
		drv.Frames(60) // eased in
		is.Equal(rectOf(w).Min, image.Pt(80, 50))
	})
	t.Run("resized", func(t *testing.T) {
		is := is.New(t)
		w, _, drv := titledWindow(t, widget.WindowOpts.Transition(slow), widget.WindowOpts.Resizeable())
		r := rectOf(w)
		from := image.Pt(r.Min.X+r.Dx()/2, r.Max.Y-2) // the bottom edge, as shown
		drv.Drag(from, from.Add(image.Pt(0, 20)), 2)
		drv.Frames(60)
		is.Equal(rectOf(w).Min, image.Pt(50, 50))
		is.Equal(rectOf(w).Dy(), r.Dy()+20)
	})
}
