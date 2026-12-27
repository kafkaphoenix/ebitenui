package ebitenui_test

import (
	"image"
	"image/color"
	"testing"

	"github.com/ebitenui/ebitenui"

	eimage "github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/uitest"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/matryer/is"
)

// goFace returns Go Regular at size, as the widgets' options take a face.
func goFace(size float64) *text.Face {
	var face text.Face = uitest.Face(size)
	return &face
}

func textTheme(c color.Color) *widget.Theme {
	return &widget.Theme{TextTheme: &widget.TextParams{Face: goFace(16), Color: c}}
}

func newThemedUI(theme *widget.Theme) *ebitenui.UI {
	ui := &ebitenui.UI{KeyFocus: true, Container: widget.NewContainer(), PrimaryTheme: theme}
	ui.Update()
	return ui
}

func newTextWindow() (*widget.Window, *widget.Text) {
	label := widget.NewText(widget.TextOpts.TextLabel("Hello")) // no face or color of its own
	contents := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewAnchorLayout()))
	contents.AddChild(label)
	return widget.NewWindow(widget.WindowOpts.Contents(contents)), label
}

// A window given the UI's theme before it is added can be measured to place
// it; a window in no UI has no theme.
func TestUI_WindowContentsTakeTheThemeBeforeBeingAdded(t *testing.T) {
	is := is.New(t)

	theme := textTheme(color.White)
	ui := newThemedUI(theme)
	w, label := newTextWindow()
	is.Equal(label.GetWidget().GetTheme(), nil) // in no UI

	ui.ThemeWindow(w)
	is.Equal(label.GetWidget().GetTheme(), theme)
	is.True(!ui.IsWindowOpen(w)) // not opened
	x, y := w.Contents.PreferredSize()
	is.True(x > 0 && y > 0) // measured with the theme's face
}

// Two UIs each give their own theme to their widgets and windows, and a
// change of one's theme reaches only its own.
func TestUI_EachUIItsTheme(t *testing.T) {
	is := is.New(t)

	first, second := textTheme(color.White), textTheme(color.Black)
	a, b := newThemedUI(first), newThemedUI(second)
	wa, la := newTextWindow()
	wb, lb := newTextWindow()
	a.AddWindow(wa)
	b.AddWindow(wb)
	is.Equal(la.GetWidget().GetTheme(), first)
	is.Equal(lb.GetWidget().GetTheme(), second)
	is.Equal(a.Container.GetWidget().GetTheme(), first)
	is.Equal(b.Container.GetWidget().GetTheme(), second)

	third := textTheme(color.Gray{Y: 128})
	a.PrimaryTheme = third
	a.Update()
	is.Equal(la.GetWidget().GetTheme(), third)  // the first UI's window follows
	is.Equal(lb.GetWidget().GetTheme(), second) // the second's keeps its UI's
}

// A window or a UI's container with a theme of its own keeps it, whatever
// the UI's.
func TestUI_OwnThemesKept(t *testing.T) {
	is := is.New(t)

	own, uis := textTheme(color.Black), textTheme(color.White)
	root := widget.NewContainer()
	root.GetWidget().SetTheme(own)
	ui := &ebitenui.UI{KeyFocus: true, Container: root, PrimaryTheme: uis}
	w, label := newTextWindow()
	w.GetContainer().GetWidget().SetTheme(own)
	ui.AddWindow(w)
	ui.Update()
	is.Equal(root.GetWidget().GetTheme(), own)
	is.Equal(label.GetWidget().GetTheme(), own)
}

// A window added before the UI's first update takes the UI's theme: its
// contents are validated as it is added.
func TestUI_WindowAddedBeforeTheFirstUpdate(t *testing.T) {
	is := is.New(t)

	theme := textTheme(color.White)
	ui := &ebitenui.UI{KeyFocus: true, Container: widget.NewContainer(), PrimaryTheme: theme}
	w, label := newTextWindow()
	ui.AddWindow(w)

	is.Equal(label.GetWidget().GetTheme(), theme)
}

// A theme switched after the UI's update, as a handler or the game's own
// update switches it, has the UI laid out for it as that frame draws: a
// text in the new theme's larger face, in the container or an open window,
// is as tall as it prefers; a text wrapping at the room a label beside it
// leaves, narrower as the label grows, is as tall as its lines there, laid
// out again once placed.
func TestUI_ThemeSwitchedLaidOutInItsFrame(t *testing.T) {
	alone := func() (*widget.Container, *widget.Text) {
		txt := widget.NewText(widget.TextOpts.TextLabel("Hello"))
		holder := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout()))
		holder.AddChild(txt)
		return holder, txt
	}
	for _, c := range []struct {
		name     string
		inWindow bool
		build    func() (holder *widget.Container, checked *widget.Text)
	}{
		{"in the container", false, alone},
		{"in a window", true, alone},
		{"wrapping beside a label", false, func() (*widget.Container, *widget.Text) {
			wrapping := widget.NewText(widget.TextOpts.TextLabel("a text far longer than the room the label leaves it"),
				widget.TextOpts.Overflow(widget.TextOverflowWrap))
			holder := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewGridLayout(widget.GridLayoutOpts.Columns(2),
				widget.GridLayoutOpts.Stretch([]bool{false, true}, nil), widget.GridLayoutOpts.Padding(&widget.Insets{Right: 440}))))
			holder.AddChild(widget.NewText(widget.TextOpts.TextLabel("Name")), wrapping)
			return holder, wrapping
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			is := is.New(t)
			holder, checked := c.build()
			ui := &ebitenui.UI{Container: holder, PrimaryTheme: textTheme(color.White)}
			if c.inWindow {
				ui.Container = widget.NewContainer()
				w := widget.NewWindow(widget.WindowOpts.Contents(holder))
				w.SetLocation(image.Rect(0, 0, 300, 200))
				ui.AddWindow(w)
			}
			var next *widget.Theme
			drv := uitest.New(t, 640, 480, func() {
				ui.Update()
				if next != nil {
					ui.PrimaryTheme, next = next, nil
				}
			}, ui.Draw)
			drv.Frames(1)
			was := checked.GetWidget().Rect.Dy()
			next = &widget.Theme{TextTheme: &widget.TextParams{Face: goFace(32), Color: color.White}}
			drv.Frames(1)
			_, h := checked.PreferredSize()
			is.True(h > was) // the larger face
			is.Equal(checked.GetWidget().Rect.Dy(), h)
		})
	}
}

// An open window follows the UI's theme when it changes.
func TestUI_WindowsFollowThemeChanges(t *testing.T) {
	is := is.New(t)

	light, dark := textTheme(color.White), textTheme(color.Black)
	ui := newThemedUI(light)
	w, label := newTextWindow()
	w.SetLocation(image.Rect(0, 0, 100, 50))
	ui.AddWindow(w)

	ui.PrimaryTheme = dark
	ui.Update()

	is.Equal(w.GetContainer().GetWidget().GetTheme(), dark) // the window's
	is.Equal(label.GetWidget().GetTheme(), dark)            // its contents'
}

// A window with a transition stays in the UI on its way out and leaves at
// the end; added again on its way out, it comes back instead.
func TestUI_WindowTransition(t *testing.T) {
	is := is.New(t)

	ui := newThemedUI(textTheme(color.White))
	w := widget.NewWindow(
		widget.WindowOpts.Contents(widget.NewContainer()),
		widget.WindowOpts.Transition(widget.WindowTransition{Duration: 4, In: widget.WindowMotion{Offset: image.Pt(0, 40)}}),
	)
	w.SetLocation(image.Rect(0, 0, 100, 50))
	update := func(n int) {
		for range n {
			ui.Update()
		}
	}

	closeWindow := ui.AddWindow(w)
	update(4)
	closeWindow()
	update(2)
	is.True(ui.IsWindowOpen(w)) // on its way out

	ui.AddWindow(w)
	update(4)
	is.True(ui.IsWindowOpen(w)) // came back
	is.True(!w.Closing())

	w.Close()
	update(4)
	is.True(!ui.IsWindowOpen(w)) // out
}

// A modal window takes the pointer from the widgets under it: a click on
// a button behind it clicks nothing.
func TestUI_ModalWindowBlocksTheWidgetsUnder(t *testing.T) {
	is := is.New(t)
	clicks := 0
	look := eimage.NewNineSliceColor(color.White)
	b := widget.NewButton(widget.ButtonOpts.Image(&widget.ButtonImage{Idle: look, Pressed: look}),
		widget.ButtonOpts.WidgetOpts(widget.Opts.MinSize(100, 50)),
		widget.ButtonOpts.ClickedHandler(func(*widget.ButtonClickedEventArgs) { clicks++ }))
	root := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout()))
	root.AddChild(b)
	ui := &ebitenui.UI{KeyFocus: true, Container: root}
	drv := uitest.New(t, 200, 100, ui.Update, ui.Draw)
	drv.Frames(1)
	drv.Click(image.Pt(50, 25))
	is.Equal(clicks, 1) // clickable

	w := widget.NewWindow(widget.WindowOpts.Contents(widget.NewContainer()), widget.WindowOpts.Modal(),
		widget.WindowOpts.Location(image.Rect(150, 0, 200, 50)))
	ui.AddWindow(w)
	drv.Frames(1)
	drv.Click(image.Pt(50, 25))
	is.Equal(clicks, 1) // behind the modal window: no click
}

// The render hooks run around the container: the windows under it draw,
// then the pre-render hook, the container, the post-render hook, and the
// windows over it.
func TestUI_RenderHooksAroundTheContainer(t *testing.T) {
	is := is.New(t)
	var order []string
	drawn := func(name string) *widget.Canvas {
		return widget.NewCanvas(widget.CanvasOpts.DrawFunc(func(*ebiten.Image, image.Rectangle) { order = append(order, name) }))
	}
	root := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout()))
	root.AddChild(drawn("container"))
	ui := &ebitenui.UI{Container: root,
		PreRenderHook:  func(*ebiten.Image) { order = append(order, "pre") },
		PostRenderHook: func(*ebiten.Image) { order = append(order, "post") },
	}
	for _, w := range []struct {
		name  string
		layer int
	}{{"under", -1}, {"over", 0}} {
		contents := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout()))
		contents.AddChild(drawn(w.name))
		ui.AddWindow(widget.NewWindow(widget.WindowOpts.Contents(contents), widget.WindowOpts.DrawLayer(w.layer),
			widget.WindowOpts.Location(image.Rect(0, 0, 64, 64))))
	}
	drv := uitest.New(t, 320, 240, ui.Update, ui.Draw)
	drv.Frames(1)
	is.Equal(order, []string{"under", "pre", "container", "post", "over"})
}
