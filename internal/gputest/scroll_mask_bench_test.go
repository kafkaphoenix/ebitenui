//go:build gpu

package gputest_test

import (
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

// Drawing four scroll views with an opaque color mask, each 300 by 200
// over a column of boxes, and four single-line text inputs, a frame at a
// time, the CPU's work and the GPU's: what a settings page or an inbox
// draws.
func BenchmarkScrollViews(b *testing.B) {
	root := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewGridLayout(widget.GridLayoutOpts.Columns(4),
		widget.GridLayoutOpts.Spacing(10, 10), widget.GridLayoutOpts.Padding(widget.NewInsetsSimple(10)))))
	for range 4 {
		content := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout(
			widget.RowLayoutOpts.Direction(widget.DirectionVertical), widget.RowLayoutOpts.Spacing(4))))
		for k := range uint8(12) {
			content.AddChild(widget.NewContainer(widget.ContainerOpts.BackgroundImage(
				eimage.NewNineSliceColor(color.NRGBA{40 + 15*k, 120, 200, 255})),
				widget.ContainerOpts.WidgetOpts(widget.Opts.MinSize(280, 40))))
		}
		root.AddChild(widget.NewScrollContainer(content, widget.ScrollContainerOpts.Image(&widget.ScrollContainerImage{
			Idle: eimage.NewNineSliceColor(color.NRGBA{20, 20, 30, 255}), Mask: eimage.NewNineSliceColor(color.White)}),
			widget.ScrollContainerOpts.WidgetOpts(widget.Opts.MinSize(300, 200), widget.Opts.LayoutData(widget.GridLayoutData{MaxHeight: 200}))))
	}
	for range 4 {
		root.AddChild(widget.NewTextInput(widget.TextInputOpts.Placeholder("Search the notices"),
			widget.TextInputOpts.WidgetOpts(widget.Opts.MinSize(300, 0))))
	}
	ui := &ebitenui.UI{Container: root, PrimaryTheme: themes.GetBasicDarkTheme(), Devices: &uitest.Devices{}}
	frame := func(screen *ebiten.Image) {
		ui.Update()
		ui.Draw(screen)
	}
	for range 30 {
		gputest.Frame(frame)
	}
	b.ReportAllocs()
	for b.Loop() {
		gputest.Frame(frame)
	}
}
