//go:build gpu

package gputest_test

import (
	"bytes"
	"image"
	"testing"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/internal/gputest"
	"github.com/ebitenui/ebitenui/themes"
	"github.com/ebitenui/ebitenui/uitest"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
)

// A sweeping button draws its band across its face for the first 0.8 s of
// each 2 s, then rests, drawn as a button calling no attention: beside
// one, it differs at 0.4 s and is alike at 1.4 s.
func TestButton_SweepRests(t *testing.T) {
	d := uitest.Use(t)
	d.Cursor = image.Pt(600, 400) // away
	newButton := func(opts ...widget.ButtonOpt) *widget.Button {
		return widget.NewButton(append(opts, widget.ButtonOpts.TextLabel("Play"))...)
	}
	sweep, still := newButton(widget.ButtonOpts.Attention(widget.ButtonAttentionSweep)), newButton()
	root := widget.NewContainer() // no layout: the buttons stay where they are put
	root.AddChild(sweep, still)
	ui := &ebitenui.UI{Container: root, PrimaryTheme: themes.GetBasicDarkTheme()}
	sweep.SetLocation(image.Rect(0, 0, 120, 30))
	still.SetLocation(image.Rect(0, 40, 120, 70))
	pix := make([]byte, 4*640*480)
	alike := func(screen *ebiten.Image) bool {
		screen.ReadPixels(pix)
		row := 4 * screen.Bounds().Dx()
		for y := range 30 {
			a, b := pix[y*row:y*row+4*120], pix[(y+40)*row:(y+40)*row+4*120]
			if !bytes.Equal(a, b) {
				return false
			}
		}
		return true
	}
	for i := 1; i <= 84; i++ {
		var same bool
		gputest.Frame(func(screen *ebiten.Image) {
			screen.Clear()
			ui.Update()
			ui.Draw(screen)
			same = alike(screen)
		})
		switch {
		case i == 24 && same:
			t.Error("at 0.4 s: no band drawn")
		case i == 84 && !same:
			t.Error("at 1.4 s: not resting")
		}
	}
}
