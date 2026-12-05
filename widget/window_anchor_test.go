package widget_test

import (
	"image"
	"image/color"
	"testing"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/themes"
	"github.com/ebitenui/ebitenui/uitest"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/matryer/is"
)

// placedWindow opens a window over contents of size, at at, in the dark
// theme's UI on a 640 by 480 screen, and draws two frames.
func placedWindow(t *testing.T, at, size image.Point, opts ...widget.WindowOpt) (*widget.Window, *ebitenui.UI, *uitest.Driver) {
	t.Helper()
	contents := widget.NewContainer(widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.MinSize(size.X, size.Y)))
	w := widget.NewWindow(append([]widget.WindowOpt{widget.WindowOpts.Contents(contents)}, opts...)...)
	ui := &ebitenui.UI{Container: widget.NewContainer(), PrimaryTheme: themes.GetBasicDarkTheme()}
	ui.AddWindow(w)
	_, h := w.GetContainer().PreferredSize()
	w.SetLocation(image.Rect(at.X, at.Y, at.X+size.X, at.Y+h))
	drv := uitest.New(t, 640, 480, ui.Update, ui.Draw)
	drv.Frames(2)
	return w, ui, drv
}

// openWindow opens w in a UI on a 640 by 480 screen and draws a frame.
func openWindow(t *testing.T, w *widget.Window) (*ebitenui.UI, *uitest.Driver) {
	t.Helper()
	ui := &ebitenui.UI{Container: widget.NewContainer()}
	drv := uitest.New(t, 640, 480, ui.Update, ui.Draw)
	ui.AddWindow(w)
	drv.Frames(1)
	return ui, drv
}

// A centered window shows in the middle of the screen at its size, and is
// placed there again when its size changes or the screen's.
func TestWindow_Centered(t *testing.T) {
	is := is.New(t)
	w := widget.NewWindow(
		widget.WindowOpts.Contents(widget.NewContainer()),
		widget.WindowOpts.Location(image.Rect(0, 0, 200, 100)),
		widget.WindowOpts.Centered(),
	)
	ui, drv := openWindow(t, w)
	is.Equal(shownRect(w), image.Rect(220, 190, 420, 290)) // in the middle

	w.SetLocation(image.Rect(0, 0, 300, 200))
	drv.Frames(1)
	is.Equal(shownRect(w), image.Rect(170, 140, 470, 340)) // resized, in the middle again

	ui.Update()
	ui.Draw(ebiten.NewImage(800, 600))
	is.Equal(shownRect(w), image.Rect(250, 200, 550, 400)) // on a larger screen
}

// A centered window given no size takes its contents' size; dynamic, it
// follows its contents' size and stays in the middle.
func TestWindow_CenteredAtItsContentsSize(t *testing.T) {
	is := is.New(t)
	fixed := widget.NewWindow(
		widget.WindowOpts.Contents(widget.NewContainer(widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.MinSize(120, 80)))),
		widget.WindowOpts.Centered(),
	)
	openWindow(t, fixed)
	is.Equal(shownRect(fixed), image.Rect(260, 200, 380, 280)) // its contents' size

	contents := widget.NewContainer(widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.MinSize(120, 80)))
	w := widget.NewWindow(widget.WindowOpts.Contents(contents), widget.WindowOpts.Centered(), widget.WindowOpts.Dynamic())
	_, drv := openWindow(t, w)
	is.Equal(shownRect(w), image.Rect(260, 200, 380, 280))

	contents.GetWidget().MinWidth, contents.GetWidget().MinHeight = 200, 100
	drv.Frames(1)
	is.Equal(shownRect(w), image.Rect(220, 190, 420, 290)) // grown with them, in the middle
}

// A window not centered stays where it is placed.
func TestWindow_NotCentered(t *testing.T) {
	is := is.New(t)
	w := widget.NewWindow(widget.WindowOpts.Contents(widget.NewContainer()), widget.WindowOpts.Location(image.Rect(10, 20, 210, 120)))
	_, drv := openWindow(t, w)
	drv.Frames(1)
	is.Equal(shownRect(w), image.Rect(10, 20, 210, 120))
}

// An anchored window is placed at its anchor on each axis, its margin in
// from the screen's edges: top right, bottom left, and centered within the
// margins; and placed again when the screen's size changes.
func TestWindow_Anchored(t *testing.T) {
	is := is.New(t)
	margin := widget.Insets{Top: 10, Left: 20, Right: 30, Bottom: 40}
	for _, tc := range []struct {
		h, v      widget.Anchor
		want, big image.Rectangle // on 640 by 480, and on 800 by 600
	}{
		{widget.AnchorEnd, widget.AnchorStart, image.Rect(410, 10, 610, 110), image.Rect(570, 10, 770, 110)},
		{widget.AnchorStart, widget.AnchorEnd, image.Rect(20, 340, 220, 440), image.Rect(20, 460, 220, 560)},
		{widget.AnchorCenter, widget.AnchorCenter, image.Rect(215, 175, 415, 275), image.Rect(295, 235, 495, 335)},
	} {
		w := widget.NewWindow(
			widget.WindowOpts.Contents(widget.NewContainer()),
			widget.WindowOpts.Location(image.Rect(0, 0, 200, 100)),
			widget.WindowOpts.Anchor(tc.h, tc.v, margin),
		)
		ui, _ := openWindow(t, w)
		is.Equal(shownRect(w), tc.want) // at its anchor

		ui.Update()
		ui.Draw(ebiten.NewImage(800, 600))
		is.Equal(shownRect(w), tc.big) // there on a larger screen
	}
}

// A window added again after its UI's theme changed while it was closed
// shows in the new theme, its widgets validated with it.
func TestWindow_ReopenedInTheUIsNewTheme(t *testing.T) {
	is := is.New(t)
	first := &widget.Theme{TextTheme: &widget.TextParams{Face: loadFont(t), Color: color.White}}
	second := &widget.Theme{TextTheme: &widget.TextParams{Face: loadFont(t), Color: color.Black}}
	label := widget.NewText(widget.TextOpts.TextLabel("Hello"))
	contents := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewAnchorLayout()))
	contents.AddChild(label)
	w := widget.NewWindow(widget.WindowOpts.Contents(contents), widget.WindowOpts.Location(image.Rect(0, 0, 100, 40)))
	ui := &ebitenui.UI{Container: widget.NewContainer(), PrimaryTheme: first}
	drv := uitest.New(t, 640, 480, ui.Update, ui.Draw)
	closeWindow := ui.AddWindow(w)
	drv.Frames(1)
	is.Equal(label.ComputedParams().Color, color.White)

	closeWindow()
	drv.Frames(1)
	ui.PrimaryTheme = second
	drv.Frames(1)
	ui.AddWindow(w)
	is.Equal(label.ComputedParams().Color, color.Black) // validated with the new theme as it comes back
}

// An anchor stretched along an axis spans the screen less its margin on
// that axis, wherever it is anchored along it, the window's own size kept
// on the other: a window across the bottom, one across the top, and one
// down the right side, following the screen's size.
func TestWindow_AnchoredStretched(t *testing.T) {
	is := is.New(t)
	margin := widget.Insets{Top: 10, Left: 20, Right: 30, Bottom: 40}
	for _, tc := range []struct {
		anchor    widget.WindowAnchor
		want, big image.Rectangle // on 640 by 480, and on 800 by 600
	}{
		{widget.WindowAnchor{Horizontal: widget.AnchorEnd, Vertical: widget.AnchorEnd, StretchHorizontal: true, Margin: margin},
			image.Rect(20, 340, 610, 440), image.Rect(20, 460, 770, 560)}, // stretched, the axis's anchor makes no odds
		{widget.WindowAnchor{StretchHorizontal: true, Margin: margin},
			image.Rect(20, 10, 610, 110), image.Rect(20, 10, 770, 110)}, // across the top: only its width changes
		{widget.WindowAnchor{Horizontal: widget.AnchorEnd, StretchVertical: true, Margin: margin},
			image.Rect(410, 10, 610, 440), image.Rect(570, 10, 770, 560)},
	} {
		w := widget.NewWindow(
			widget.WindowOpts.Contents(widget.NewContainer()),
			widget.WindowOpts.Location(image.Rect(0, 0, 200, 100)),
			widget.WindowOpts.AnchorAt(tc.anchor),
		)
		ui, _ := openWindow(t, w)
		is.Equal(shownRect(w), tc.want)
		ui.Update()
		ui.Draw(ebiten.NewImage(800, 600))
		is.Equal(shownRect(w), tc.big)
	}
}
