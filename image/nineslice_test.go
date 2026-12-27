package image_test

import (
	"image"
	"image/color"
	"testing"

	eimage "github.com/ebitenui/ebitenui/image"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/matryer/is"
)

func TestNineSlice_MinSize(t *testing.T) {
	is := is.New(t)

	n := eimage.NewNineSlice(newImageEmptySize(20, 20, t), [3]int{3, 10, 7}, [3]int{2, 16, 2})
	w, h := n.MinSize()
	is.Equal(w, 10)
	is.Equal(h, 4)

	n = eimage.NewNineSliceColor(color.White)
	w, h = n.MinSize()
	is.Equal(w, 0)
	is.Equal(h, 0)

	n = eimage.NewNineSliceColor(color.Transparent)
	w, h = n.MinSize()
	is.Equal(w, 0)
	is.Equal(h, 0)
}

func newImageEmptySize(width int, height int, t *testing.T) *ebiten.Image {
	t.Helper()
	return ebiten.NewImage(width, height)
}

func Test_NewNineSliceColor(t *testing.T) {
	is := is.New(t)

	n := eimage.NewNineSliceColor(nil)
	is.Equal(n.Transparent(), true)

	n = eimage.NewNineSliceColor(color.RGBA{0, 0, 0, 0})
	is.Equal(n.Transparent(), true)
}

// Each call makes the caller a nine-slice and an image of its own, kept by
// no one else, so two interfaces asking for the same color share nothing.
func TestNewNineSliceColor_OwnEach(t *testing.T) {
	is := is.New(t)

	red := color.NRGBA{255, 0, 0, 255}
	a, b := eimage.NewNineSliceColor(red), eimage.NewNineSliceColor(red)
	is.True(a != b)
	first, second := eimage.NewImageColor(red), eimage.NewImageColor(red)
	is.True(first != second)
	is.Equal(a.FillColor(), color.Color(red))                                            // what it fills with
	is.Equal(eimage.NewNineSliceColor(color.Transparent).FillColor(), color.Transparent) // transparent too
	is.True(eimage.NewNineSliceColor(nil).FillColor() == nil)
	is.True(eimage.NewFixedNineSlice(ebiten.NewImage(2, 2)).FillColor() == nil) // not a color's
}

// A nine-slice of a color with a border is an image of its slices alone:
// each side's border and a pixel of the body.
func TestNewAdvancedNineSliceColor_SizedBySlices(t *testing.T) {
	is := is.New(t)
	n := eimage.NewAdvancedNineSliceColor(color.White, eimage.NewBorder(1, 2, 3, 4, color.Black))
	is.Equal(n.Widths(), [3]int{4, 1, 2})
	is.Equal(n.Heights(), [3]int{1, 1, 3})
	is.Equal(n.Image().Bounds().Size(), image.Pt(4+1+2, 1+1+3))
}

func Test_NewNineSliceBorder(t *testing.T) {
	is := is.New(t)

	img := newImageEmptySize(20, 20, t)
	n := eimage.NewNineSliceBorder(img, 3)

	is.Equal(n.Widths()[0], 3)
	is.Equal(n.Widths()[1], 20-3*2)
	is.Equal(n.Widths()[2], 3)
	is.Equal(n.Heights()[0], 3)
	is.Equal(n.Heights()[1], 20-3*2)
	is.Equal(n.Heights()[2], 3)
}

// A nine-slice is drawn when any of it lands on the image, and skipped when
// none does. Moved by whole pixels alone, its tiles are drawn at once, its
// options set once; scaled, mirrored, at a fraction of a pixel or filtered
// linearly, tile by tile, its options set once to place it, then once for
// each tile.
func TestNineSlice_SkipsDrawingOffTheImage(t *testing.T) {
	is := is.New(t)

	n := eimage.NewNineSliceSimple(ebiten.NewImage(12, 12), 4, 4)
	screen := ebiten.NewImageWithOptions(image.Rect(100, 100, 200, 200), nil)
	calls := func(opts func(*ebiten.DrawImageOptions)) int {
		count := 0
		n.Draw(screen, 20, 20, func(o *ebiten.DrawImageOptions) {
			count++
			opts(o)
		})
		return count
	}
	at := func(x, y float64) func(*ebiten.DrawImageOptions) {
		return func(o *ebiten.DrawImageOptions) {
			o.GeoM.Translate(x, y)
			o.Filter = ebiten.FilterLinear // tile by tile: each tile's options counted
		}
	}
	nearest := func(o *ebiten.DrawImageOptions) { o.GeoM.Translate(120, 120) }
	is.Equal(calls(nearest), 1) // drawn, its tiles at once
	for _, apart := range []func(*ebiten.DrawImageOptions){
		func(o *ebiten.DrawImageOptions) { o.GeoM.Translate(120.5, 120) }, // a fraction of a pixel
		func(o *ebiten.DrawImageOptions) { o.GeoM.Scale(2, 2); o.GeoM.Translate(120, 120) },
		func(o *ebiten.DrawImageOptions) { o.GeoM.Scale(-1, 1); o.GeoM.Translate(150, 120) },
	} {
		is.Equal(calls(apart), 10) // tile by tile, each kept to its own pixels
	}

	is.Equal(calls(at(120, 120)), 10) // inside
	is.Equal(calls(at(81, 81)), 10)   // a pixel in, at the top left
	is.Equal(calls(at(199, 199)), 10) // a pixel in, at the bottom right
	is.Equal(calls(at(80, 120)), 1)   // touching the left edge
	is.Equal(calls(at(120, 200)), 1)  // touching the bottom edge
	is.Equal(calls(at(0, 0)), 1)      // outside
	is.Equal(calls(func(o *ebiten.DrawImageOptions) {
		o.GeoM.Scale(-1, 1) // mirrored onto the left of x
		o.GeoM.Translate(110, 120)
		o.Filter = ebiten.FilterLinear
	}), 10)
}

// Drawn tile by tile, a nine-slice draws only the tiles with room: drawn
// narrower or shorter than its corners, it skips its middle column or row,
// and one of a middle alone draws that.
func TestNineSlice_SkipsTilesWithoutRoom(t *testing.T) {
	is := is.New(t)
	screen := ebiten.NewImage(100, 100)
	tiles := func(n *eimage.NineSlice, w, h int) int {
		count := -1 // the call placing it
		n.Draw(screen, w, h, func(o *ebiten.DrawImageOptions) {
			count++
			o.GeoM.Translate(10.5, 10) // a fraction of a pixel: tile by tile
		})
		return count
	}
	corners := eimage.NewNineSliceSimple(ebiten.NewImage(12, 12), 4, 4)
	is.Equal(tiles(corners, 6, 20), 6) // the middle column skipped
	is.Equal(tiles(corners, 6, 6), 4)  // the corners alone
	middle := eimage.NewNineSlice(ebiten.NewImage(4, 4), [3]int{0, 4, 0}, [3]int{0, 4, 0})
	is.Equal(tiles(middle, 20, 20), 1)
}
