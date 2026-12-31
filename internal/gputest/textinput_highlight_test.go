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
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"golang.org/x/image/font/basicfont"
)

// A multiline input's selection draws a band on each line it covers: from
// its start to the end of its first line, whole lines between, and to its
// end on its last. Its runes are 7 pixels wide, its lines 13 tall.
func TestTextInput_HighlightsEachLineSelected(t *testing.T) {
	d := &uitest.Devices{}
	face := text.Face(text.NewGoXFace(basicfont.Face7x13))
	none := eimage.NewNineSliceColor(color.Transparent)
	ti := widget.NewTextInput(widget.TextInputOpts.Multiline(true), widget.TextInputOpts.Face(face),
		widget.TextInputOpts.Padding(&widget.Insets{}),
		widget.TextInputOpts.Color(&widget.TextInputColor{Idle: color.Transparent, Caret: color.Transparent}),
		widget.TextInputOpts.Image(&widget.TextInputImage{Idle: none, Highlight: eimage.NewNineSliceColor(color.White)}))
	root := widget.NewContainer() // no layout: the input stays where it is put
	root.AddChild(ti)
	ui := &ebitenui.UI{Container: root, PrimaryTheme: themes.GetBasicDarkTheme(), Devices: d}
	ti.SetLocation(image.Rect(0, 0, 200, 100))
	ti.SetText("abcd\nefgh\nijkl")
	ui.SetFocusedWidget(ti)
	pix := make([]byte, 4*200*100)
	gputest.Frame(func(*ebiten.Image) {
		dst := ebiten.NewImage(200, 100)
		defer dst.Deallocate()
		frame := func() {
			ui.Update()
			dst.Clear()
			ui.Draw(dst)
		}
		frame()
		d.Cursor, d.Mouse[ebiten.MouseButtonLeft] = image.Pt(15, 6), true // after "ab"
		frame()
		d.Cursor = image.Pt(15, 2*13+6) // after "ij"
		frame()
		d.Mouse[ebiten.MouseButtonLeft] = false
		frame()
		dst.ReadPixels(pix)
	})
	band := func(y int) (x0, x1 int) { // the lit pixels' span across row y
		x0, x1 = -1, -1
		for x := range 200 {
			if pix[4*(y*200+x)+3] > 0 {
				if x0 < 0 {
					x0 = x
				}
				x1 = x + 1
			}
		}
		return x0, x1
	}
	for i, want := range [][2]int{{14, 28}, {0, 28}, {0, 14}, {-1, -1}} {
		x0, x1 := band(i*13 + 6)
		if [2]int{x0, x1} != want {
			t.Errorf("line %d: band %d to %d, want %d to %d", i, x0, x1, want[0], want[1])
		}
	}
}
