//go:build gpu

package gputest_test

import (
	"fmt"
	"image"
	"testing"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/internal/gputest"
	"github.com/ebitenui/ebitenui/themes"
	"github.com/ebitenui/ebitenui/uitest"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
)

// inkOf draws a text of label at r, with overflow and pad, positioned h,
// v, in the dark theme's UI, its texts cached or not, and returns the
// bounds of the pixels it drew.
func inkOf(label string, overflow widget.TextOverflow, r image.Rectangle, pad widget.Insets, h, v widget.TextPosition, cached bool) image.Rectangle {
	txt := widget.NewText(widget.TextOpts.TextLabel(label), widget.TextOpts.Overflow(overflow), widget.TextOpts.Padding(&pad), widget.TextOpts.Position(h, v))
	root := widget.NewContainer() // no layout: the text stays where it is put
	root.AddChild(txt)
	ui := &ebitenui.UI{Container: root, PrimaryTheme: themes.GetBasicDarkTheme(), TextCache: cached, Devices: &uitest.Devices{}}
	txt.SetLocation(r)
	var ink image.Rectangle
	gputest.Frame(func(screen *ebiten.Image) {
		ui.Update()
		ui.Draw(screen)
		b := screen.Bounds()
		pix := make([]byte, 4*b.Dx()*b.Dy())
		screen.ReadPixels(pix)
		for i := 3; i < len(pix); i += 4 {
			if pix[i] > 0 {
				x, y := (i/4)%b.Dx(), (i/4)/b.Dx()
				ink = ink.Union(image.Rect(x, y, x+1, y+1))
			}
		}
	})
	return ink
}

// A padded text draws its lines in its room, its rect less its padding,
// as a text without padding draws in a rect that is its room: at the
// room's start, centered in it or at its end, on each axis, its texts
// cached or not; lines of their own widths, or a line an ellipsis cuts to
// the room.
func TestText_DrawsInItsPaddedRoom(t *testing.T) {
	r := image.Rect(10, 10, 230, 130)
	pad := widget.Insets{Left: 10, Right: 30, Top: 10, Bottom: 30}
	room := image.Rect(r.Min.X+pad.Left, r.Min.Y+pad.Top, r.Max.X-pad.Right, r.Max.Y-pad.Bottom)
	at := []widget.TextPosition{widget.TextPositionStart, widget.TextPositionCenter, widget.TextPositionEnd}
	names := []string{"start", "center", "end"}
	for _, text := range []struct {
		name, label string
		overflow    widget.TextOverflow
	}{
		{"lines", "Wg\nlonger line", widget.TextOverflowNone},
		{"cut", "A title far too long for its room", widget.TextOverflowEllipsis},
	} {
		for _, cached := range []bool{false, true} {
			for _, h := range at {
				for _, v := range at {
					t.Run(fmt.Sprintf("%s, cached %v, at the %s, at the %s", text.name, cached, names[h], names[v]), func(t *testing.T) {
						got := inkOf(text.label, text.overflow, r, pad, h, v, cached)
						want := inkOf(text.label, text.overflow, room, widget.Insets{}, h, v, cached)
						if got != want || !got.In(room) {
							t.Errorf("drawn at %v, want %v, in %v", got, want, room)
						}
					})
				}
			}
		}
	}
}
