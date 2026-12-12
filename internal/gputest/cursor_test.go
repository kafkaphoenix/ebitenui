//go:build gpu

package gputest_test

import (
	"image"
	"image/color"
	"testing"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/input"
	"github.com/ebitenui/ebitenui/internal/gputest"
	"github.com/ebitenui/ebitenui/uitest"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
)

// A UI managing the cursor gives the system's cursor the shape the widget
// under the pointer wishes, hiding it for CursorNone, or draws the image
// it has for that shape at the pointer by its offset, the system's hidden;
// the images of a cursor updater in place of its own, the system's cursor
// shown for a shape it has none for. With the pointer off the screen, or
// not managing the cursor, it leaves the cursor be. For
// ebitenui/ebitenui#65.
func TestUI_ManagesTheCursor(t *testing.T) {
	d := uitest.Use(t)
	var white *ebiten.Image
	gputest.Frame(func(*ebiten.Image) {
		white = ebiten.NewImage(2, 2)
		white.Fill(color.White)
	})
	box := widget.NewContainer(widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.CursorHovered(input.CursorPointer)))
	root := widget.NewContainer() // no layout: the box stays where it is put
	root.AddChild(box)
	ui := &ebitenui.UI{Container: root}
	box.SetLocation(image.Rect(0, 0, 40, 40))
	on, drawnAt := image.Pt(20, 20), image.Pt(23, 24) // the pointer; an image there by (3, 4)
	for _, c := range []struct {
		name   string
		setup  func()
		cursor image.Point
		before ebiten.CursorModeType // the system's cursor before
		mode   ebiten.CursorModeType // and after
		shape  ebiten.CursorShapeType
		drawn  bool // an image at the pointer by its offset
	}{
		{"the shape wished", func() {}, on, ebiten.CursorModeHidden, ebiten.CursorModeVisible, ebiten.CursorShapePointer, false},
		{"none", func() { box.GetWidget().CursorHovered = input.CursorNone }, on, ebiten.CursorModeVisible, ebiten.CursorModeHidden, ebiten.CursorShapeDefault, false},
		{"the UI's image", func() {
			box.GetWidget().CursorHovered = input.CursorPointer
			ui.Input().SetCursorImage(input.CursorPointer, white, image.Pt(3, 4))
		}, on, ebiten.CursorModeVisible, ebiten.CursorModeHidden, ebiten.CursorShapeDefault, true},
		{"the updater's image", func() {
			ui.Input().SetCursorImage(input.CursorPointer, nil, image.Point{})
			ui.CursorUpdater = &uitest.Pointer{At: on, Shape: input.CursorPointer, Image: white, Offset: image.Pt(3, 4)}
		}, on, ebiten.CursorModeVisible, ebiten.CursorModeHidden, ebiten.CursorShapeDefault, true},
		{"the updater without an image", func() {
			ui.CursorUpdater = &uitest.Pointer{At: on} // for no shape
		}, on, ebiten.CursorModeHidden, ebiten.CursorModeVisible, ebiten.CursorShapePointer, false},
		{"off the screen", func() { ui.CursorUpdater = nil }, image.Pt(-5, -5), ebiten.CursorModeHidden, ebiten.CursorModeHidden, ebiten.CursorShapeDefault, false},
		{"not managed", func() { ui.ManageCursor = false }, on, ebiten.CursorModeHidden, ebiten.CursorModeHidden, ebiten.CursorShapeDefault, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			ui.ManageCursor = true
			c.setup()
			d.Cursor = c.cursor
			gputest.Frame(func(*ebiten.Image) {
				ebiten.SetCursorMode(c.before)
				ebiten.SetCursorShape(ebiten.CursorShapeDefault)
				dst := ebiten.NewImage(80, 60)
				defer dst.Deallocate()
				ui.Update()
				ui.Draw(dst)
				if got := ebiten.CursorMode(); got != c.mode {
					t.Errorf("mode %v, want %v", got, c.mode)
				}
				if got := ebiten.CursorShape(); got != c.shape {
					t.Errorf("shape %v, want %v", got, c.shape)
				}
				if got := dst.At(drawnAt.X, drawnAt.Y).(color.RGBA).A == 255; got != c.drawn {
					t.Errorf("drawn %v, want %v", got, c.drawn)
				}
			})
		})
	}
	gputest.Frame(func(*ebiten.Image) { ebiten.SetCursorMode(ebiten.CursorModeVisible) })
}
