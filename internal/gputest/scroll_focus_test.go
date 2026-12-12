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

// A scroll container's view draws its Focused image while it holds the
// focus itself, its Idle one otherwise, and its Disabled one while
// disabled, focused or not: blue, then red, then blue, then green, in its
// padding beside the content.
func TestScrollContainer_DrawsItsFocusedImage(t *testing.T) {
	uitest.Use(t)
	blue, red, green := color.RGBA{0, 0, 255, 255}, color.RGBA{255, 0, 0, 255}, color.RGBA{0, 255, 0, 255}
	view := widget.NewScrollContainer(
		widget.ScrollContainerOpts.Content(widget.NewContainer(widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.MinSize(200, 300)))),
		widget.ScrollContainerOpts.Padding(widget.NewInsetsSimple(4)),
		widget.ScrollContainerOpts.Image(&widget.ScrollContainerImage{
			Idle:     eimage.NewNineSliceColor(blue),
			Focused:  eimage.NewNineSliceColor(red),
			Disabled: eimage.NewNineSliceColor(green),
			Mask:     eimage.NewNineSliceColor(color.White),
		}),
		widget.ScrollContainerOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.RowLayoutData{MaxWidth: 200, MaxHeight: 100})))
	root := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout()))
	root.AddChild(view)
	ui := &ebitenui.UI{Container: root, PrimaryTheme: themes.GetBasicDarkTheme()}
	// edge draws a frame and returns the color in the view's padding.
	edge := func() (c color.RGBA) {
		gputest.Frame(func(screen *ebiten.Image) {
			screen.Clear()
			ui.Update()
			ui.Draw(screen)
			c = screen.At(2, 50).(color.RGBA)
		})
		return c
	}
	for i, c := range []struct {
		set  func()
		want color.RGBA
	}{
		{func() {}, blue},
		{func() { view.Focus(true) }, red},
		{func() { view.Focus(false) }, blue},
		{func() { view.Focus(true); view.GetWidget().Disabled = true }, green},
	} {
		c.set()
		edge() // the focus as an update handles its event
		if got := edge(); got != c.want {
			t.Errorf("%d: %v, want %v", i, got, c.want)
		}
	}
}

// A disabled scroll container without a Disabled image draws its Idle one
// faded, at 0.35 of its alpha: 89 of 255.
func TestScrollContainer_DisabledFades(t *testing.T) {
	uitest.Use(t)
	blue := color.RGBA{0, 0, 255, 255}
	view := widget.NewScrollContainer(
		widget.ScrollContainerOpts.Content(widget.NewContainer(widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.MinSize(200, 300)))),
		widget.ScrollContainerOpts.Padding(widget.NewInsetsSimple(4)),
		widget.ScrollContainerOpts.Image(&widget.ScrollContainerImage{Idle: eimage.NewNineSliceColor(blue), Mask: eimage.NewNineSliceColor(color.White)}),
		widget.ScrollContainerOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.RowLayoutData{MaxWidth: 200, MaxHeight: 100})))
	view.GetWidget().Disabled = true
	root := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout()))
	root.AddChild(view)
	ui := &ebitenui.UI{Container: root, PrimaryTheme: themes.GetBasicDarkTheme()}
	var got color.RGBA
	for range 2 {
		gputest.Frame(func(screen *ebiten.Image) {
			screen.Clear()
			ui.Update()
			ui.Draw(screen)
			got = screen.At(2, 50).(color.RGBA)
		})
	}
	if want := uint8(89); got.A < want-2 || got.A > want+2 || got.B != got.A {
		t.Errorf("%v, want blue at alpha %d", got, want)
	}
}
