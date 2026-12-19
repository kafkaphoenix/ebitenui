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
	contents := widget.NewContainer(widget.ContainerOpts.WidgetOpts(widget.Opts.MinSize(size.X, size.Y)))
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
		widget.WindowOpts.Size(200, 100),
		widget.WindowOpts.Centered(),
	)
	ui, drv := openWindow(t, w)
	is.Equal(rectOf(w), image.Rect(220, 190, 420, 290)) // in the middle

	w.SetLocation(image.Rect(0, 0, 300, 200))
	drv.Frames(1)
	is.Equal(rectOf(w), image.Rect(170, 140, 470, 340)) // resized, in the middle again

	ui.Update()
	ui.Draw(ebiten.NewImage(800, 600))
	is.Equal(rectOf(w), image.Rect(250, 200, 550, 400)) // on a larger screen
}

// A centered window given no size takes its contents' size; dynamic, it
// follows its contents' size and stays in the middle.
func TestWindow_CenteredAtItsContentsSize(t *testing.T) {
	is := is.New(t)
	fixed := widget.NewWindow(
		widget.WindowOpts.Contents(widget.NewContainer(widget.ContainerOpts.WidgetOpts(widget.Opts.MinSize(120, 80)))),
		widget.WindowOpts.Centered(),
	)
	openWindow(t, fixed)
	is.Equal(rectOf(fixed), image.Rect(260, 200, 380, 280)) // its contents' size

	contents := widget.NewContainer(widget.ContainerOpts.WidgetOpts(widget.Opts.MinSize(120, 80)))
	w := widget.NewWindow(widget.WindowOpts.Contents(contents), widget.WindowOpts.Centered(), widget.WindowOpts.Dynamic())
	_, drv := openWindow(t, w)
	is.Equal(rectOf(w), image.Rect(260, 200, 380, 280))

	contents.GetWidget().MinWidth, contents.GetWidget().MinHeight = 200, 100
	drv.Frames(1)
	is.Equal(rectOf(w), image.Rect(220, 190, 420, 290)) // grown with them, in the middle
}

// A window not centered stays where it is placed.
func TestWindow_NotCentered(t *testing.T) {
	is := is.New(t)
	w := widget.NewWindow(widget.WindowOpts.Contents(widget.NewContainer()), widget.WindowOpts.Location(image.Rect(10, 20, 210, 120)))
	_, drv := openWindow(t, w)
	drv.Frames(1)
	is.Equal(rectOf(w), image.Rect(10, 20, 210, 120))
}

// An anchored window is placed at its anchor on each axis, its margin in
// from the screen's edges: top right, bottom left, and centered within the
// margins; an anchor stretched along an axis spans the screen less its
// margin on that axis, wherever it is anchored along it, the window's own
// size kept on the other. It is placed again when the screen's size
// changes.
func TestWindow_Anchored(t *testing.T) {
	is := is.New(t)
	margin := widget.Insets{Top: 10, Left: 20, Right: 30, Bottom: 40}
	for _, tc := range []struct {
		anchor    widget.WindowOpt
		want, big image.Rectangle // on 640 by 480, and on 800 by 600
	}{
		{widget.WindowOpts.Anchor(widget.AnchorEnd, widget.AnchorStart, margin), image.Rect(410, 10, 610, 110), image.Rect(570, 10, 770, 110)},
		{widget.WindowOpts.Anchor(widget.AnchorStart, widget.AnchorEnd, margin), image.Rect(20, 340, 220, 440), image.Rect(20, 460, 220, 560)},
		{widget.WindowOpts.Anchor(widget.AnchorCenter, widget.AnchorCenter, margin), image.Rect(215, 175, 415, 275), image.Rect(295, 235, 495, 335)},
		{widget.WindowOpts.AnchorAt(widget.WindowAnchor{Horizontal: widget.AnchorEnd, Vertical: widget.AnchorEnd, StretchHorizontal: true, Margin: margin}),
			image.Rect(20, 340, 610, 440), image.Rect(20, 460, 770, 560)}, // stretched, the axis's anchor makes no odds
		{widget.WindowOpts.AnchorAt(widget.WindowAnchor{StretchHorizontal: true, Margin: margin}),
			image.Rect(20, 10, 610, 110), image.Rect(20, 10, 770, 110)}, // across the top: only its width changes
		{widget.WindowOpts.AnchorAt(widget.WindowAnchor{Horizontal: widget.AnchorEnd, StretchVertical: true, Margin: margin}),
			image.Rect(410, 10, 610, 440), image.Rect(570, 10, 770, 560)},
	} {
		w := widget.NewWindow(
			widget.WindowOpts.Contents(widget.NewContainer()),
			widget.WindowOpts.Location(image.Rect(0, 0, 200, 100)),
			tc.anchor,
		)
		ui, _ := openWindow(t, w)
		is.Equal(rectOf(w), tc.want) // at its anchor

		ui.Update()
		ui.Draw(ebiten.NewImage(800, 600))
		is.Equal(rectOf(w), tc.big) // there on a larger screen
	}
}

// A window added again after its UI's theme changed while it was closed
// shows in the new theme, its widgets validated with it.
func TestWindow_ReopenedInTheUIsNewTheme(t *testing.T) {
	is := is.New(t)
	first := textTheme(t)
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

// An anchored window isn't moved: its title bar dragged, it stays at its
// anchor and tells of no move, the pointer still moving as it lets go.
func TestWindow_AnchoredNotDragged(t *testing.T) {
	is := is.New(t)
	moves := 0
	w, _, drv := titledWindow(t, widget.WindowOpts.Anchor(widget.AnchorEnd, widget.AnchorStart, widget.Insets{}),
		widget.WindowOpts.MoveHandler(func(*widget.WindowChangedEventArgs) { moves++ }))
	at := rectOf(w)
	bar := w.TitleBar.GetWidget().Rect
	drv.Press(image.Pt(bar.Min.X+10, bar.Min.Y+5))
	drv.Cursor = image.Pt(bar.Min.X-100, bar.Min.Y+80)
	drv.Frames(1)
	drv.Cursor = image.Pt(bar.Min.X-120, bar.Min.Y+90)
	drv.Release()
	drv.Frames(1)
	is.Equal(rectOf(w), at)
	is.Equal(moves, 0)
}

// An anchored window larger than the screen less its margin is kept
// within it.
func TestWindow_AnchoredWithinItsArea(t *testing.T) {
	is := is.New(t)
	w := widget.NewWindow(widget.WindowOpts.Contents(widget.NewContainer()),
		widget.WindowOpts.Location(image.Rect(0, 0, 900, 700)),
		widget.WindowOpts.Anchor(widget.AnchorEnd, widget.AnchorStart, widget.Insets{Top: 10, Right: 10}))
	openWindow(t, w)
	is.Equal(rectOf(w), image.Rect(0, 10, 630, 480))
}

// A window placed by Location or sized by Size keeps within its MinSize
// and MaxSize.
func TestWindow_PlacedWithinItsMinAndMaxSize(t *testing.T) {
	for _, tc := range []struct {
		name string
		opt  widget.WindowOpt
		want image.Rectangle
	}{
		{"located under its MinSize", widget.WindowOpts.Location(image.Rect(10, 10, 60, 60)), image.Rect(10, 10, 110, 110)},
		{"located over its MaxSize", widget.WindowOpts.Location(image.Rect(10, 10, 510, 410)), image.Rect(10, 10, 310, 310)},
		{"sized under its MinSize", widget.WindowOpts.Size(50, 60), image.Rect(0, 0, 100, 100)},
		{"sized over its MaxSize", widget.WindowOpts.Size(500, 400), image.Rect(0, 0, 300, 300)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := widget.NewWindow(widget.WindowOpts.Contents(widget.NewContainer()),
				widget.WindowOpts.MinSize(100, 100), widget.WindowOpts.MaxSize(300, 300), tc.opt)
			openWindow(t, w)
			is.New(t).Equal(rectOf(w), tc.want)
		})
	}
}

// Size sets a window's size at its place: after Location, at the place
// Location gave; its width and height each its own.
func TestWindow_SizeKeepsItsPlace(t *testing.T) {
	is := is.New(t)
	w := widget.NewWindow(widget.WindowOpts.Contents(widget.NewContainer()),
		widget.WindowOpts.Location(image.Rect(10, 20, 30, 40)), widget.WindowOpts.Size(200, 100))
	openWindow(t, w)
	is.Equal(rectOf(w), image.Rect(10, 20, 210, 120))
}

// A dynamic window the player can resize keeps a larger size given it,
// is never smaller than its contents, and grows as they grow.
func TestWindow_DynamicResizeableFitsItsContents(t *testing.T) {
	is := is.New(t)
	inner := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout(widget.RowLayoutOpts.Direction(widget.DirectionVertical))))
	inner.AddChild(widget.NewContainer(widget.ContainerOpts.WidgetOpts(widget.Opts.MinSize(150, 80))))
	w := widget.NewWindow(widget.WindowOpts.Contents(inner), widget.WindowOpts.Dynamic(), widget.WindowOpts.Resizeable(),
		widget.WindowOpts.Location(image.Rect(10, 10, 310, 210)))
	_, drv := openWindow(t, w)
	is.Equal(rectOf(w), image.Rect(10, 10, 310, 210)) // the size given, larger than its contents
	w.SetLocation(image.Rect(10, 10, 60, 40))
	drv.Frames(1)
	is.Equal(rectOf(w), image.Rect(10, 10, 160, 90)) // no smaller than its contents
	inner.AddChild(widget.NewContainer(widget.ContainerOpts.WidgetOpts(widget.Opts.MinSize(200, 50))))
	drv.Frames(1)
	is.Equal(rectOf(w), image.Rect(10, 10, 210, 140)) // grown with them
}
