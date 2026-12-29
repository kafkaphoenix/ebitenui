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

// A scroll view whose mask is an opaque color draws its content clipped to
// the view, straight on the screen, lighting the same pixels as a view
// whose mask, a white image stretched over it, covers it the same way and
// is drawn through the view's images: see-through boxes over one another
// and a text, scrolled so the view cuts them at both edges.
func TestScrollViewClipsAsItsMask(t *testing.T) {
	white := ebiten.NewImage(1, 1)
	white.Fill(color.White)
	masks := []*eimage.NineSlice{eimage.NewNineSliceColor(color.White), eimage.NewNineSliceSimple(white, 0, 1)}
	if !masks[0].Covers() || masks[1].Covers() {
		t.Fatal("the color mask should cover and the image one not, for the one to clip and the other to draw through images")
	}
	var shots [2][]byte
	for i, mask := range masks {
		content := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout(
			widget.RowLayoutOpts.Direction(widget.DirectionVertical), widget.RowLayoutOpts.Spacing(-20))),
			widget.ContainerOpts.BackgroundImage(eimage.NewNineSliceColor(color.NRGBA{40, 90, 200, 120})))
		for k := range uint8(6) {
			content.AddChild(widget.NewContainer(widget.ContainerOpts.BackgroundImage(
				eimage.NewNineSliceColor(color.NRGBA{60 + 30*k, 200, 220 - 30*k, 140})),
				widget.ContainerOpts.WidgetOpts(widget.Opts.MinSize(180-10*int(k), 60))))
		}
		content.AddChild(widget.NewText(widget.TextOpts.TextLabel("Clipped at the view's edges")))
		view := widget.NewScrollContainer(content, widget.ScrollContainerOpts.Padding(widget.NewInsetsSimple(4)),
			widget.ScrollContainerOpts.Image(&widget.ScrollContainerImage{Idle: eimage.NewNineSliceColor(color.NRGBA{20, 20, 30, 255}), Mask: mask}),
			widget.ScrollContainerOpts.WidgetOpts(widget.Opts.LayoutData(widget.RowLayoutData{MaxWidth: 200, MaxHeight: 120})))
		root := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout(widget.RowLayoutOpts.Padding(widget.NewInsetsSimple(10)))))
		root.AddChild(view)
		ui := &ebitenui.UI{Container: root, PrimaryTheme: themes.GetBasicDarkTheme(), Devices: &uitest.Devices{}}
		for range 3 {
			gputest.Frame(func(screen *ebiten.Image) {
				view.ScrollTop = 0.37
				ui.Update()
				ui.Draw(screen)
				w, h := screen.Bounds().Dx(), screen.Bounds().Dy()
				shots[i] = make([]byte, 4*w*h)
				screen.ReadPixels(shots[i])
			})
		}
	}
	lit, off := 0, 0
	for p := 0; p < len(shots[0]); p += 4 {
		if shots[1][p+3] > 0 {
			lit++
		}
		for c := range 4 {
			if d := int(shots[0][p+c]) - int(shots[1][p+c]); d > 2 || d < -2 {
				off++
				break
			}
		}
	}
	if lit < 5000 || off > 0 {
		t.Errorf("%d pixels drawn, %d differ by more than 2 in a channel; want thousands, none", lit, off)
	}
}

// A single-line input's text, longer than the input, is cut at its padding:
// the padding on its right and the screen past the input show as with no
// text.
func TestTextInputClipsItsText(t *testing.T) {
	var shots [2][]byte
	var rect, inner image.Rectangle
	for i, label := range []string{"WWWWWWWWWWWWWWWWWWWWWWWWWWWWWWWW", ""} {
		in := widget.NewTextInput(widget.TextInputOpts.WidgetOpts(widget.Opts.MinSize(120, 0)))
		in.SetText(label)
		root := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout(widget.RowLayoutOpts.Padding(widget.NewInsetsSimple(10)))))
		root.AddChild(in)
		ui := &ebitenui.UI{Container: root, PrimaryTheme: themes.GetBasicDarkTheme(), Devices: &uitest.Devices{}}
		for range 3 {
			gputest.Frame(func(screen *ebiten.Image) {
				ui.Update()
				ui.Draw(screen)
				w, h := screen.Bounds().Dx(), screen.Bounds().Dy()
				shots[i] = make([]byte, 4*w*h)
				screen.ReadPixels(shots[i])
			})
		}
		rect = in.GetWidget().Rect
		inner = widget.NewInsetsSimple(5).Apply(rect) // the dark theme's padding
	}
	w := 0
	gputest.Frame(func(screen *ebiten.Image) { w = screen.Bounds().Dx() })
	differ := 0
	for y := rect.Min.Y; y < rect.Max.Y; y++ {
		for x := inner.Max.X; x < rect.Max.X+40; x++ {
			if p := 4 * (y*w + x); string(shots[0][p:p+4]) != string(shots[1][p:p+4]) {
				differ++
			}
		}
	}
	if differ > 0 {
		t.Errorf("%d pixels right of the input's padding differ from an empty input's: the text shows past it", differ)
	}
}
