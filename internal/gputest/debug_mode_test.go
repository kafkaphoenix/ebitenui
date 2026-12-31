//go:build gpu

package gputest_test

import (
	"image"
	"image/color"
	"testing"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/internal/gputest"
	"github.com/ebitenui/ebitenui/uitest"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
)

// In debug mode the widget the pointer is on shows its rect outlined in
// white; out of debug mode, or with the pointer off it, it shows nothing.
func TestUI_DebugModeOutlinesTheWidgetPointedAt(t *testing.T) {
	d := &uitest.Devices{}
	box := widget.NewContainer()
	root := widget.NewContainer() // no layout: the box stays where it is put
	root.AddChild(box)
	ui := &ebitenui.UI{Container: root, Devices: d}
	box.SetLocation(image.Rect(20, 20, 60, 40))
	white := color.RGBA{255, 255, 255, 255}
	for _, c := range []struct {
		name   string
		debug  bool
		cursor image.Point
		want   color.RGBA // on the box's left edge
	}{
		{"pointed at", true, image.Pt(40, 30), white},
		{"out of debug mode", false, image.Pt(40, 30), color.RGBA{}},
		{"pointer off it", true, image.Pt(5, 5), color.RGBA{}},
	} {
		t.Run(c.name, func(t *testing.T) {
			ui.SetDebugMode(c.debug)
			if ui.GetDebugMode() != c.debug {
				t.Errorf("debug mode %v, want %v", ui.GetDebugMode(), c.debug)
			}
			d.Cursor = c.cursor
			gputest.Frame(func(*ebiten.Image) {
				dst := ebiten.NewImage(80, 60)
				defer dst.Deallocate()
				ui.Update()
				ui.Draw(dst)
				if got := gputest.RGBA(dst, 20, 30); got != c.want {
					t.Errorf("got %v, want %v", got, c.want)
				}
			})
		})
	}
}
