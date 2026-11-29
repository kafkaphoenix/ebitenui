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
		c = dst.At(20, 12).(color.RGBA) //nolint:forcetypeassert // an ebiten.Image's colors are color.RGBA
		dst.Deallocate()
	})
	return c
}

func grey(v uint8) color.RGBA { return color.RGBA{v, v, v, 255} }

// Each basic theme draws each look in its palette's color: its buttons,
// tabs, inputs, tracks, a slider's handle and a scrollbar's, panels and
// check boxes, idle and hovered where they differ.
func TestThemes_LooksInTheirPalettes(t *testing.T) {
	for _, c := range []struct {
		name  string
		theme *widget.Theme
		want  map[string]color.RGBA
	}{
		{"dark", themes.GetBasicDarkTheme(), map[string]color.RGBA{
			"button": grey(51), "button hover": grey(77), "button pressed": grey(119), "tab": grey(51), "tab pressed": grey(119),
			"input": grey(77), "input disabled": grey(47), "list view": grey(77), "slider track": grey(77),
			"slider handle": grey(255), "scrollbar handle": grey(77), "scrollbar handle hover": grey(99),
			"panel": grey(0), "tab page": grey(32), "loading fill": grey(177), "check box": grey(119), "check box hover": grey(140),
			"slider handle pressed hover": grey(210), "table highlight": {40, 40, 40, 40},
		}},
		{"light", themes.GetBasicLightTheme(), map[string]color.RGBA{
			"button": {233, 231, 231, 255}, "button hover": {223, 220, 220, 255}, "button pressed": {197, 192, 196, 255},
			"tab": {233, 231, 231, 255}, "tab pressed": {197, 192, 196, 255},
			"input": grey(255), "input disabled": {223, 220, 220, 255}, "list view": grey(255), "slider track": {233, 231, 231, 255},
			"slider handle": grey(77), "scrollbar handle": grey(255), "scrollbar handle hover": grey(235),
			"panel": {245, 246, 247, 255}, "tab page": grey(197), "loading fill": grey(77), "check box": grey(255), "check box hover": {214, 242, 255, 255},
			"slider handle pressed hover": grey(99), "table highlight": {0, 0, 0, 30},
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			th := c.theme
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
			if h := th.SliderTheme.HandleImage; h != nil {
				looks["slider handle pressed hover"] = h.PressedHover
			}
			if th.TableTheme != nil {
				looks["table highlight"] = th.TableTheme.HighlightImage
			}
			for name, want := range c.want {
				if looks[name] == nil {
					t.Errorf("%s: none", name)
					continue
				}
				if got := fillOf(looks[name]); got != want {
					t.Errorf("%s: %v, want %v", name, got, want)
				}
			}
		})
	}
}
