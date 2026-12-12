//go:build gpu

package gputest_test

import (
	"image/color"
	"testing"

	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/internal/gputest"
	"github.com/ebitenui/ebitenui/themes"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
)

// fillOf returns the color a box draws at its middle, drawn 40 by 24.
func fillOf(n *image.NineSlice) color.RGBA {
	var c color.RGBA
	gputest.Frame(func(*ebiten.Image) {
		dst := ebiten.NewImage(40, 24)
		n.Draw(dst, 40, 24, nil)
		c = gputest.RGBA(dst, 20, 12)
		dst.Deallocate()
	})
	return c
}

func grey(v uint8) color.RGBA { return color.RGBA{v, v, v, 255} }

// Each basic theme draws each look in its palette's color: its buttons,
// tabs, inputs, tracks, a slider's handle and a scrollbar's, panels, check
// boxes, a window's title bar and its buttons, a progress bar's fill and
// marks and a slider's, idle and hovered where
// they differ; its window's title icons in its text's color, its grip in
// its disabled label's.
func TestThemes_LooksInTheirPalettes(t *testing.T) {
	for _, c := range []struct {
		name  string
		theme *widget.Theme
		ink   color.RGBA // the text's color
		dim   uint8      // the disabled label's grey
		want  map[string]color.RGBA
	}{
		{"dark", themes.GetBasicDarkTheme(), grey(255), 122, map[string]color.RGBA{
			"button": grey(51), "button hover": grey(77), "button pressed": grey(119), "tab": grey(51), "tab pressed": grey(119),
			"input": grey(77), "input disabled": grey(47), "list view": grey(77), "slider track": grey(77),
			"slider handle": grey(255), "scrollbar handle": grey(77), "scrollbar handle hover": grey(99),
			"panel": grey(0), "tab page": grey(32), "loading fill": grey(177), "check box": grey(119), "check box hover": grey(140),
			"slider handle pressed hover": grey(210), "table highlight": {40, 40, 40, 40},
			"window title": grey(40), "window button": {}, "window button hover": grey(77),
			"progress fill": grey(119), "progress mark": grey(122), "progress mark reached": grey(32), "slider mark": grey(122),
		}},
		{"light", themes.GetBasicLightTheme(), color.RGBA{0, 0, 0, 255}, 122, map[string]color.RGBA{
			"button": {233, 231, 231, 255}, "button hover": {223, 220, 220, 255}, "button pressed": {197, 192, 196, 255},
			"tab": {233, 231, 231, 255}, "tab pressed": {197, 192, 196, 255},
			"input": grey(255), "input disabled": {223, 220, 220, 255}, "list view": grey(255), "slider track": {233, 231, 231, 255},
			"slider handle": grey(77), "scrollbar handle": grey(255), "scrollbar handle hover": grey(235),
			"panel": {245, 246, 247, 255}, "tab page": grey(197), "loading fill": grey(77), "check box": grey(255), "check box hover": {214, 242, 255, 255},
			"slider handle pressed hover": grey(99), "table highlight": {0, 0, 0, 30},
			"window title": grey(220), "window button": {}, "window button hover": {223, 220, 220, 255},
			"progress fill": grey(180), "progress mark": grey(177), "progress mark reached": grey(245), "slider mark": grey(177),
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			th := c.theme
			looks := looksOf(th)
			for name, want := range c.want {
				if looks[name] == nil {
					t.Errorf("%s: none", name)
					continue
				}
				if got := fillOf(looks[name]); got != want {
					t.Errorf("%s: %v, want %v", name, got, want)
				}
			}
			if wt := th.WindowTheme; wt != nil {
				checkWindowIcons(t, wt, c.ink, c.dim)
			}
		})
	}
}

// checkWindowIcons checks a theme's window title icons are in ink, its
// text's color, and its grip in dim, its disabled label's grey.
func checkWindowIcons(t *testing.T, wt *widget.WindowParams, ink color.RGBA, dim uint8) {
	t.Helper()
	if wt.CloseIcon != nil {
		var got color.RGBA
		gputest.Frame(func(*ebiten.Image) {
			got = gputest.RGBA(wt.CloseIcon.Idle, 7, 7)
		})
		if got != ink {
			t.Errorf("close icon: %v, want %v", got, ink)
		}
	}
	if wt.GripIcon != nil {
		var got color.NRGBA
		gputest.Frame(func(*ebiten.Image) {
			got, _ = color.NRGBAModel.Convert(wt.GripIcon.At(5, 6)).(color.NRGBA)
		})
		if d := int(got.R) - int(dim); got.A == 0 || d < -2 || d > 2 || got.R != got.G || got.G != got.B {
			t.Errorf("grip: %v, want grey %d", got, dim)
		}
	}
}

// looksOf returns the theme's looks that TestThemes_LooksInTheirPalettes
// checks, by name; a look the theme lacks is nil or missing.
func looksOf(th *widget.Theme) map[string]*image.NineSlice {
	looks := map[string]*image.NineSlice{
		"button": th.ButtonTheme.Image.Idle, "button hover": th.ButtonTheme.Image.Hover, "button pressed": th.ButtonTheme.Image.Pressed,
		"tab": th.TabbookTheme.TabButton.Image.Idle, "tab pressed": th.TabbookTheme.TabButton.Image.Pressed,
		"input": th.TextInputTheme.Image.Idle, "input disabled": th.TextInputTheme.Image.Disabled,
		"list view": th.ListTheme.ScrollContainerImage.Idle, "slider track": th.SliderTheme.TrackImage.Idle,
		"slider handle": th.SliderTheme.HandleImage.Idle, "scrollbar handle": th.ListTheme.Slider.HandleImage.Idle,
		"scrollbar handle hover": th.TextAreaTheme.Slider.HandleImage.Hover,
		"panel":                  th.PanelTheme.BackgroundImage, "tab page": th.TabTheme.BackgroundImage, "loading fill": th.LoadingTheme.FillImage,
		"check box": th.CheckboxTheme.Image.Unchecked, "check box hover": th.CheckboxTheme.Image.UncheckedHovered,
	}
	looks["slider mark"] = th.SliderTheme.MarkImage
	if h := th.SliderTheme.HandleImage; h != nil {
		looks["slider handle pressed hover"] = h.PressedHover
	}
	if th.TableTheme != nil {
		looks["table highlight"] = th.TableTheme.HighlightImage
	}
	if pb := th.ProgressBarTheme; pb.FillImage != nil && pb.MarkImage != nil {
		looks["progress fill"] = pb.FillImage.Idle
		looks["progress mark"], looks["progress mark reached"] = pb.MarkImage.Pending, pb.MarkImage.Reached
	}
	if wt := th.WindowTheme; wt != nil && wt.ButtonImage != nil {
		looks["window title"], looks["window button"] = wt.TitleBackground, wt.ButtonImage.Idle
		looks["window button hover"] = wt.ButtonImage.Hover
	}
	return looks
}

// Each basic theme's view holding the focus itself, a text area's or a
// bare scroll container's, keeps its idle fill inside an edge two pixels
// wide in its focus color: light grey on the dark theme, dark grey on the
// light one.
func TestThemes_FocusedViewEdges(t *testing.T) {
	for _, c := range []struct {
		name       string
		theme      *widget.Theme
		fill, edge color.RGBA
	}{
		{"dark", themes.GetBasicDarkTheme(), grey(77), grey(235)},
		{"light", themes.GetBasicLightTheme(), grey(255), grey(77)},
	} {
		for _, i := range []*widget.ScrollContainerImage{c.theme.TextAreaTheme.ScrollContainerImage, c.theme.ListTheme.ScrollContainerImage} {
			var got [3]color.RGBA
			gputest.Frame(func(*ebiten.Image) {
				dst := ebiten.NewImage(40, 24)
				i.Focused.Draw(dst, 40, 24, nil)
				got = [3]color.RGBA{gputest.RGBA(dst, 0, 12), gputest.RGBA(dst, 1, 12), gputest.RGBA(dst, 20, 12)}
				dst.Deallocate()
			})
			if want := [3]color.RGBA{c.edge, c.edge, c.fill}; got != want {
				t.Errorf("%s: edge, inner edge and middle %v, want %v", c.name, got, want)
			}
		}
	}
}
