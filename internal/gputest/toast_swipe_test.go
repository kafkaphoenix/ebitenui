//go:build gpu

package gputest_test

import (
	"image"
	"image/color"
	"testing"
	"time"

	"github.com/ebitenui/ebitenui"
	eimage "github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/internal/gputest"
	"github.com/ebitenui/ebitenui/themes"
	"github.com/ebitenui/ebitenui/uitest"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
)

// A dismissible toast swiped draws as far across as the press, fainter: a
// red toast 200 pixels wide at the left, pressed and held 60 pixels to the
// right, shows red from 60 to 260, at 0.7 of its alpha, and none at its
// left end.
func TestToast_DrawsWhereSwiped(t *testing.T) {
	d := uitest.Use(t)
	red := color.RGBA{255, 0, 0, 255}
	toast := widget.NewToast(widget.ToastOpts.Dismissible(), widget.ToastOpts.Duration(time.Hour),
		widget.ToastOpts.ContainerOpts(widget.ContainerOpts.BackgroundImage(eimage.NewNineSliceColor(red)),
			widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.MinSize(200, 40))))
	root := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout()))
	root.AddChild(toast)
	ui := &ebitenui.UI{Container: root, PrimaryTheme: themes.GetBasicDarkTheme()}
	toast.Show("Swiped")
	var left, right color.RGBA
	for i, x := range []int{100, 100, 130, 160, 160} {
		d.Cursor, d.Mouse[ebiten.MouseButtonLeft] = image.Pt(x, 20), i > 0
		gputest.Frame(func(screen *ebiten.Image) {
			screen.Clear()
			ui.Update()
			ui.Draw(screen)
			left, right = screen.At(30, 20).(color.RGBA), screen.At(230, 20).(color.RGBA)
		})
	}
	if left.R != 0 {
		t.Errorf("at its left end: %v, want nothing", left)
	}
	if right.R < 170 || right.R > 185 {
		t.Errorf("60 pixels past its right end: %v, want red at 0.7", right)
	}
}
