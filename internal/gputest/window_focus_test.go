//go:build gpu

package gputest_test

import (
	"image"
	"image/color"
	"testing"

	"github.com/ebitenui/ebitenui"
	eimage "github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/internal/gputest"
	"github.com/ebitenui/ebitenui/themes"
	"github.com/ebitenui/ebitenui/uitest"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
)

// A window's own focus stop, its title bar, is framed while it holds the
// focus, white over black, 3 pixels wide from its edge; the window's
// FocusFrame in its place, or its theme's, taken as the theme changes.
// Unfocused, its title bar shows as it is.
func TestWindow_FramesItsOwnFocusStop(t *testing.T) {
	uitest.Use(t)
	white, black, green, red := color.RGBA{255, 255, 255, 255}, color.RGBA{0, 0, 0, 255}, color.RGBA{0, 255, 0, 255}, color.RGBA{255, 0, 0, 255}
	edged := func(c color.Color) *eimage.NineSlice {
		return eimage.NewBorderedNineSliceColor(color.Transparent, c, 1)
	}
	themed := func(c color.Color) *widget.Theme { // the dark theme, its windows' FocusFrame c
		th := *themes.GetBasicDarkTheme()
		wt := *th.WindowTheme
		wt.FocusFrame = edged(c)
		th.WindowTheme = &wt
		return &th
	}
	at := []image.Point{{0, 8}, {1, 8}, {2, 8}} // from the title bar's top left, down its left edge
	for _, c := range []struct {
		name   string
		opts   []widget.WindowOpt
		theme  *widget.Theme // switched to while focused, if any
		want   []color.RGBA
		themed []color.RGBA // after the switch
	}{
		{"its own", nil, nil, []color.RGBA{black, white, black}, nil},
		{"the window's", []widget.WindowOpt{widget.WindowOpts.Params(&widget.WindowParams{FocusFrame: edged(green)})}, nil,
			[]color.RGBA{green}, nil},
		{"the theme's", nil, themed(red), []color.RGBA{black, white, black}, []color.RGBA{red}},
	} {
		t.Run(c.name, func(t *testing.T) {
			w := widget.NewWindow(append([]widget.WindowOpt{widget.WindowOpts.Contents(widget.NewContainer()),
				widget.WindowOpts.Title("Map"), widget.WindowOpts.Draggable(),
				widget.WindowOpts.Location(image.Rect(40, 40, 240, 160))}, c.opts...)...)
			ui := &ebitenui.UI{Container: widget.NewContainer(), PrimaryTheme: themes.GetBasicDarkTheme()}
			ui.AddWindow(w)
			// pixels draws a frame and returns the pixels at at.
			pixels := func() []color.RGBA {
				got := make([]color.RGBA, len(at))
				gputest.Frame(func(screen *ebiten.Image) {
					screen.Clear()
					ui.Update()
					ui.Draw(screen)
					origin := w.TitleBar.GetWidget().Rect.Min
					for i, p := range at {
						got[i] = gputest.RGBA(screen, origin.X+p.X, origin.Y+p.Y)
					}
				})
				return got
			}
			check := func(state string, want []color.RGBA) {
				t.Helper()
				for i, got := range pixels()[:len(want)] {
					if !nearRGBA(got, want[i]) {
						t.Errorf("%s, at %v: %v, want %v", state, at[i], got, want[i])
					}
				}
			}
			unfocused := pixels()
			ui.SetFocusedWidget(w.FocusStop())
			check("focused", c.want)
			if c.theme != nil {
				ui.PrimaryTheme = c.theme
				pixels() // the theme taken in the update
				check("themed", c.themed)
			}
			ui.SetFocusedWidget(nil)
			check("unfocused", unfocused)
		})
	}
}
