package ebitenui_test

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

func textTheme(c color.Color) *widget.Theme {
	return &widget.Theme{TextTheme: &widget.TextParams{Face: uitest.Face(16), Color: c}}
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
			next = &widget.Theme{TextTheme: &widget.TextParams{Face: uitest.Face(32), Color: color.White}}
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

// Given a dark and a light theme, the UI follows the system's color mode:
// the dark theme while the system is dark, the light one while it is light
// or doesn't say. It reads the mode at once and then every half second, and
// the themes are the caller's own.
func TestUI_FollowsTheSystemMode(t *testing.T) {
	is := is.New(t)

	dark, light := themes.GetBasicDarkTheme(), themes.GetBasicLightTheme()
	mode := ebiten.ColorModeDark
	ui := &ebitenui.UI{KeyFocus: true, Container: widget.NewContainer(), DarkTheme: dark, LightTheme: light}
	ui.SetColorMode(func() ebiten.ColorMode { return mode })
	ui.Update()
	is.True(ui.PrimaryTheme == dark) // at once

	mode = ebiten.ColorModeLight
	for range ebiten.TPS()/2 - 1 {
		ui.Update()
	}
	is.True(ui.PrimaryTheme == dark) // not read again yet
	ui.Update()
	is.True(ui.PrimaryTheme == light) // half a second on

	mode = ebiten.ColorModeUnknown
	for range ebiten.TPS() / 2 {
		ui.Update()
	}
	is.True(ui.PrimaryTheme == light) // a system that doesn't say

	onlyDark := &ebitenui.UI{KeyFocus: true, Container: widget.NewContainer(), DarkTheme: dark}
	onlyDark.SetColorMode(func() ebiten.ColorMode { return ebiten.ColorModeLight })
	onlyDark.Update()
	is.True(onlyDark.PrimaryTheme == dark) // the one given, whatever the mode

	own := themes.GetBasicDarkTheme()
	plain := &ebitenui.UI{KeyFocus: true, Container: widget.NewContainer(), PrimaryTheme: own}
	plain.SetColorMode(func() ebiten.ColorMode { return ebiten.ColorModeLight })
	plain.Update()
	is.True(plain.PrimaryTheme == own) // neither given: the UI keeps its own
}

// Before its first update, a UI following the system's mode gives a window
// the mode's theme.
func TestUI_ThemeWindowBeforeTheFirstUpdate(t *testing.T) {
	is := is.New(t)
	dark, light := themes.GetBasicDarkTheme(), themes.GetBasicLightTheme()
	ui := &ebitenui.UI{KeyFocus: true, Container: widget.NewContainer(), DarkTheme: dark, LightTheme: light}
	ui.SetColorMode(func() ebiten.ColorMode { return ebiten.ColorModeDark })
	w := widget.NewWindow(widget.WindowOpts.Contents(widget.NewContainer()))
	ui.ThemeWindow(w)
	is.True(w.Contents.GetWidget().GetTheme() == dark)
}

// Laid out before its first update, a UI following the system's mode has the
// mode's theme: a text with no look of its own takes the theme's.
func TestUI_LayoutBeforeTheFirstUpdate(t *testing.T) {
	is := is.New(t)
	dark, light := themes.GetBasicDarkTheme(), themes.GetBasicLightTheme()
	words := widget.NewText(widget.TextOpts.TextLabel("words"))
	ui := &ebitenui.UI{Container: column(words), DarkTheme: dark, LightTheme: light}
	ui.SetColorMode(func() ebiten.ColorMode { return ebiten.ColorModeDark })
	ui.Layout(200, 200)
	is.True(words.GetWidget().GetTheme() == dark)
	is.True(!words.GetWidget().Rect.Empty())
}
