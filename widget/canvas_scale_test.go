package widget_test

import (
	img "image"
	"testing"

	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/matryer/is"
)

// A canvas with a size of its own draws on a picture that size, kept from
// frame to frame, and is that size unless given a minimum one.
func TestCanvas_DrawsOnItsPicture(t *testing.T) {
	is := is.New(t)
	var bounds, at img.Rectangle
	var pictures []*ebiten.Image
	c := widget.NewCanvas(widget.CanvasOpts.Size(64, 48), widget.CanvasOpts.DrawFunc(func(screen *ebiten.Image, rect img.Rectangle) {
		bounds, at = screen.Bounds(), rect
		pictures = append(pictures, screen)
	}))
	c.Validate()
	w, h := c.PreferredSize()
	is.Equal([2]int{w, h}, [2]int{64, 48})
	c.SetLocation(img.Rect(20, 30, 220, 130))
	c.Render(ebiten.NewImage(300, 300))
	c.Render(ebiten.NewImage(300, 300))
	is.Equal(bounds, img.Rect(0, 0, 64, 48))
	is.Equal(at, bounds)
	is.True(pictures[0] == pictures[1]) // the same picture
}

// Its picture shows in its place as its scale says: as big as fits,
// keeping its shape (the default); filling it; by whole numbers; or at its
// size; centered.
func TestCanvas_ScalesItsPicture(t *testing.T) {
	place := img.Rect(10, 20, 210, 160) // 200 by 140, for a picture 64 by 48
	for _, c := range []struct {
		name  string
		scale []widget.CanvasOpt
		want  img.Rectangle
	}{
		{"fit", nil, img.Rect(16, 20, 203, 160)}, // 140/48: 187 by 140
		{"stretch", []widget.CanvasOpt{widget.CanvasOpts.Scale(widget.CanvasScaleStretch)}, place},
		{"whole", []widget.CanvasOpt{widget.CanvasOpts.Scale(widget.CanvasScaleInteger)}, img.Rect(46, 42, 174, 138)}, // 2: 128 by 96
		{"none", []widget.CanvasOpt{widget.CanvasOpts.Scale(widget.CanvasScaleNone)}, img.Rect(78, 66, 142, 114)},
	} {
		t.Run(c.name, func(t *testing.T) {
			is := is.New(t)
			cv := widget.NewCanvas(append(c.scale, widget.CanvasOpts.Size(64, 48), widget.CanvasOpts.DrawFunc(func(*ebiten.Image, img.Rectangle) {}))...)
			cv.Validate()
			cv.SetLocation(place)
			is.Equal(cv.PictureRect(), c.want)
		})
	}
	is := is.New(t)
	cv := widget.NewCanvas(widget.CanvasOpts.Size(64, 48), widget.CanvasOpts.Scale(widget.CanvasScaleInteger))
	cv.Validate()
	cv.SetLocation(img.Rect(0, 0, 40, 30)) // smaller than its picture: at its size, its middle shown
	is.Equal(cv.PictureRect(), img.Rect(-12, -9, 52, 39))
}

// ToPicture finds where a point of the screen is on the picture, so a
// click on a scaled minimap finds its place on the map; a point off the
// picture, as in the bars beside one kept in shape, is on none.
func TestCanvas_ToPicture(t *testing.T) {
	is := is.New(t)
	c := widget.NewCanvas(widget.CanvasOpts.Size(64, 48))
	c.Validate()
	c.SetLocation(img.Rect(10, 20, 210, 160)) // the picture at 16,20 to 203,160
	p, ok := c.ToPicture(img.Pt(110, 90))
	is.True(ok)
	is.Equal(p, img.Pt(32, 24)) // its middle
	p, ok = c.ToPicture(img.Pt(16, 20))
	is.True(ok)
	is.Equal(p, img.Pt(0, 0))
	_, ok = c.ToPicture(img.Pt(12, 90)) // in the bar at its left
	is.True(!ok)

	plain := widget.NewCanvas() // no picture of its own: its place
	plain.Validate()
	plain.SetLocation(img.Rect(10, 20, 210, 160))
	p, ok = plain.ToPicture(img.Pt(110, 90))
	is.True(ok)
	is.Equal(p, img.Pt(100, 70))
}

// Hidden, a canvas gives back its picture, and makes it anew as it draws
// again.
func TestCanvas_PictureReleasedWhileHidden(t *testing.T) {
	is := is.New(t)
	c := widget.NewCanvas(widget.CanvasOpts.Size(64, 48), widget.CanvasOpts.DrawFunc(func(*ebiten.Image, img.Rectangle) {}))
	c.Validate()
	c.SetLocation(img.Rect(0, 0, 128, 96))
	screen := ebiten.NewImage(200, 200)
	c.Render(screen)
	is.True(c.Picture() != nil)
	c.GetWidget().SetVisibility(widget.VisibilityHide)
	is.True(c.Picture() == nil)
	c.GetWidget().SetVisibility(widget.VisibilityShow)
	c.Render(screen)
	is.True(c.Picture() != nil)
}

// Its picture is scaled smooth as it fits or stretches, and crisp by whole
// numbers or at its size, unless given a filter.
func TestCanvas_PictureFilter(t *testing.T) {
	is := is.New(t)
	filter := func(opts ...widget.CanvasOpt) ebiten.Filter {
		return widget.NewCanvas(append(opts, widget.CanvasOpts.Size(64, 48))...).Filter()
	}
	is.Equal(filter(), ebiten.FilterLinear)
	is.Equal(filter(widget.CanvasOpts.Scale(widget.CanvasScaleStretch)), ebiten.FilterLinear)
	is.Equal(filter(widget.CanvasOpts.Scale(widget.CanvasScaleInteger)), ebiten.FilterNearest)
	is.Equal(filter(widget.CanvasOpts.Scale(widget.CanvasScaleNone)), ebiten.FilterNearest)
	is.Equal(filter(widget.CanvasOpts.Filter(ebiten.FilterNearest)), ebiten.FilterNearest)
}
