//go:build gpu

package gputest_test

import (
	"bytes"
	"image"
	"image/color"
	"testing"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/internal/gputest"
	"github.com/ebitenui/ebitenui/themes"
	"github.com/ebitenui/ebitenui/uitest"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

// A disabled button's or label's text shows all in its disabled color, its
// BBCode's colors and links too: drawn as the same pieces in its own
// color; enabled again, in its colors. Its texts cached or not.
func TestText_DisabledInOneColor(t *testing.T) {
	d := uitest.Use(t)
	d.Cursor = image.Pt(600, 400) // away
	face := text.Face(uitest.Face(13))
	const (
		tagged = "[color=#ff0000]Gold[/color] [link=a]Silver[/link]"
		own    = "[color=#ffffff]Gold[/color] [color=#ffffff]Silver[/color]" // the same pieces, in its own color
	)
	for _, k := range []struct {
		name string
		make func(label string) widget.PreferredSizeLocateableWidget
	}{
		{"button", func(label string) widget.PreferredSizeLocateableWidget {
			return widget.NewButton(widget.ButtonOpts.Text(label, &face, &widget.ButtonTextColor{Idle: color.White}),
				widget.ButtonOpts.TextProcessBBCode(true))
		}},
		{"label", func(label string) widget.PreferredSizeLocateableWidget {
			return widget.NewLabel(widget.LabelOpts.Text(label, &face, &widget.LabelColor{Idle: color.White}),
				widget.LabelOpts.TextOpts(widget.TextOpts.ProcessBBCode(true)))
		}},
	} {
		for _, cached := range []bool{false, true} {
			alike := disabledAlike(k.make(tagged), k.make(own), cached)
			if alike != [3]bool{false, true, false} {
				t.Errorf("%s, cached %v: drawn alike enabled, disabled, enabled again: %v", k.name, cached, alike)
			}
		}
	}
}

// disabledAlike draws a and b side by side, enabled, disabled, then enabled
// again, and reports whether they look alike each time.
func disabledAlike(a, b widget.PreferredSizeLocateableWidget, cached bool) (alike [3]bool) {
	root := widget.NewContainer() // no layout: the widgets stay where they are put
	root.AddChild(a, b)
	ui := &ebitenui.UI{Container: root, PrimaryTheme: themes.GetBasicDarkTheme(), TextCache: cached}
	a.SetLocation(image.Rect(0, 0, 160, 30))
	b.SetLocation(image.Rect(0, 40, 160, 70))
	pix := make([]byte, 4*640*480)
	for i, disabled := range []bool{false, true, false} {
		a.GetWidget().Disabled, b.GetWidget().Disabled = disabled, disabled
		gputest.Frame(func(screen *ebiten.Image) {
			for range 2 {
				screen.Clear()
				ui.Update()
				ui.Draw(screen)
			}
			screen.ReadPixels(pix)
		})
		row := 4 * 640
		alike[i] = true
		for y := range 30 {
			if !bytes.Equal(pix[y*row:y*row+4*160], pix[(y+40)*row:(y+40)*row+4*160]) {
				alike[i] = false
			}
		}
	}
	return alike
}
