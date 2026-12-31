//go:build gpu

package gputest_test

import (
	"image"
	"image/color"
	"testing"

	eimage "github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/internal/gputest"
	"github.com/hajimehoshi/ebiten/v2"
)

// tileByTile draws a nine-slice of src with border b (corners b by b, the
// middle m by m) as nine-slices were drawn before their tiles went at
// once: each tile a sub-image of src, scaled to its place, then placed by
// opts.
func tileByTile(dst, src *ebiten.Image, b, m, w, h int, opts func(*ebiten.DrawImageOptions)) {
	sizes := [3]int{b, m, b}
	origin := src.Bounds().Min
	sy, ty := origin.Y, 0
	for row, sh := range sizes {
		th := sh
		if row == 1 {
			th = h - 2*b
		}
		sx, tx := origin.X, 0
		for col, sw := range sizes {
			tw := sw
			if col == 1 {
				tw = w - 2*b
			}
			if sw > 0 && sh > 0 && tw > 0 && th > 0 {
				tile, _ := src.SubImage(image.Rect(sx, sy, sx+sw, sy+sh)).(*ebiten.Image)
				op := &ebiten.DrawImageOptions{}
				op.GeoM.Scale(float64(tw)/float64(sw), float64(th)/float64(sh))
				op.GeoM.Translate(float64(tx), float64(ty))
				opts(op)
				dst.DrawImage(tile, op)
			}
			sx, tx = sx+sw, tx+tw
		}
		sy, ty = sy+sh, ty+th
	}
}

// A nine-slice whose tiles are drawn at once lights the same pixels as
// drawn tile by tile: its corners, edges and stretched middle in their
// places, at a fractional place, color scaled over a blend, from a sub-image
// of a larger image, mirrored, and a color's one tile. Each size and place
// keeps the pixels' centers off the edges between texels: there either texel
// is right, and which it is depends on where the image drawn on is in memory.
func TestNineSliceDrawsAtOnceAsTileByTile(t *testing.T) {
	src := ebiten.NewImage(40, 40)
	for i := range uint8(9) { // each tile its own color, a pixel off in each corner
		x, y := 20+4*int(i%3), 30-12+4*int(i/3)
		c := color.RGBA{30 * i, 250 - 25*i, 90 + 15*i, 255}
		tile, _ := src.SubImage(image.Rect(x, y, x+4, y+4)).(*ebiten.Image)
		tile.Fill(c)
		src.Set(x, y, color.RGBA{255, 255, 255, 255})
	}
	part, _ := src.SubImage(image.Rect(20, 18, 32, 30)).(*ebiten.Image) // the 12 by 12 of tiles, off the image's origin
	white := ebiten.NewImage(1, 1)
	white.Fill(color.White)
	for _, c := range []struct {
		name string
		n    *eimage.NineSlice
		src  *ebiten.Image
		b, m int
		w, h int
		opts func(*ebiten.DrawImageOptions)
	}{
		{"placed", eimage.NewNineSliceSimple(part, 4, 4), part, 4, 4, 52, 32, func(o *ebiten.DrawImageOptions) { o.GeoM.Translate(10, 10) }},
		{"at a fraction", eimage.NewNineSliceSimple(part, 4, 4), part, 4, 4, 37, 21, func(o *ebiten.DrawImageOptions) { o.GeoM.Translate(70.3, 9.6) }},
		{"scaled colors over a blend", eimage.NewNineSliceSimple(part, 4, 4), part, 4, 4, 32, 40, func(o *ebiten.DrawImageOptions) {
			o.GeoM.Translate(10, 50)
			o.ColorScale.ScaleAlpha(0.5)
			o.ColorScale.Scale(1, 0.5, 1, 1)
			o.Blend = ebiten.BlendLighter
		}},
		{"mirrored", eimage.NewNineSliceSimple(part, 4, 4), part, 4, 4, 32, 20, func(o *ebiten.DrawImageOptions) {
			o.GeoM.Scale(-1, 1)
			o.GeoM.Translate(120, 60)
		}},
		{"a color's one tile", eimage.NewNineSliceColor(color.RGBA{200, 40, 40, 255}), white, 0, 1, 25, 15, func(o *ebiten.DrawImageOptions) { o.GeoM.Translate(130, 10) }},
	} {
		atOnce := drawnOn(func(dst *ebiten.Image) { c.n.Draw(dst, c.w, c.h, c.opts) })
		tiles := drawnOn(func(dst *ebiten.Image) {
			src := c.src
			if c.n.FillColor() != nil { // a color's nine-slice draws its own 1 by 1 image: the same color here
				src = ebiten.NewImage(1, 1)
				src.Fill(c.n.FillColor())
			}
			tileByTile(dst, src, c.b, c.m, c.w, c.h, c.opts)
		})
		if differ := apart(atOnce, tiles); differ > 0 {
			t.Errorf("%s: %d bytes differ from the nine-slice drawn tile by tile", c.name, differ)
		}
	}
}

// drawnOn returns the pixels draw leaves on a 160 by 100 image filled with
// one dark color, drawn in a frame.
func drawnOn(draw func(dst *ebiten.Image)) []byte {
	px := make([]byte, 4*160*100)
	gputest.Frame(func(*ebiten.Image) {
		dst := ebiten.NewImage(160, 100)
		defer dst.Deallocate()
		dst.Fill(color.RGBA{10, 20, 30, 255})
		draw(dst)
		dst.ReadPixels(px)
	})
	return px
}

// apart returns how many bytes of a and b differ by more than 1.
func apart(a, b []byte) int {
	n := 0
	for i := range a {
		if d := int(a[i]) - int(b[i]); d > 1 || d < -1 {
			n++
		}
	}
	return n
}
