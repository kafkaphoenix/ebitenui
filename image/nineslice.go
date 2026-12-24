package image

import (
	"image"
	"image/color"
	"sync"

	"github.com/hajimehoshi/ebiten/v2"
)

// A NineSlice is an image that can be drawn with any width and height. It is basically a 3x3 grid of image tiles:
// The corner tiles are drawn as-is, while the center columns and rows of tiles will be stretched to fit the desired
// width and height.
type NineSlice struct {
	image       *ebiten.Image
	widths      [3]int
	heights     [3]int
	transparent bool
	fill        color.Color // the color NewNineSliceColor fills with

	init  sync.Once
	tiles [9]*ebiten.Image
	op    ebiten.DrawImageOptions // reused by drawTile
}

// Border is a nine-slice's border: the width of each side and its color.
type Border struct {
	borderTop    int
	borderRight  int
	borderBottom int
	borderLeft   int
	borderColor  color.Color
}

// NewBorder returns a Border for the NewAdvancedNineSlice* functions: each
// side's width, at least 0, and the color.
func NewBorder(borderTop int, borderRight int, borderBottom int, borderLeft int, borderColor color.Color) Border {
	return Border{max(borderTop, 0), max(borderRight, 0), max(borderBottom, 0), max(borderLeft, 0), borderColor}
}

// A DrawImageOptionsFunc is responsible for setting DrawImageOptions when drawing an image.
// This is usually used to translate the image.
type DrawImageOptionsFunc func(opts *ebiten.DrawImageOptions)

// NewNineSlice constructs a new NineSlice from i, having columns widths w and row heights h.
func NewNineSlice(i *ebiten.Image, w [3]int, h [3]int) *NineSlice {
	return &NineSlice{
		image:   i,
		widths:  w,
		heights: h,
	}
}

// NewFixedNineSlice makes a nine-slice of i that doesn't stretch: drawn at
// any size, it draws i at its own size from the top left corner.
func NewFixedNineSlice(i *ebiten.Image) *NineSlice {
	return &NineSlice{
		image:   i,
		widths:  [3]int{i.Bounds().Dx(), 0, 0},
		heights: [3]int{i.Bounds().Dy(), 0, 0},
	}
}

// NewNineSliceSimple constructs a new NineSlice from image. borderWidthHeight specifies the width of the
// left and right column and the height of the top and bottom row. centerWidthHeight specifies the width
// of the center column and row.
func NewNineSliceSimple(image *ebiten.Image, borderWidthHeight int, centerWidthHeight int) *NineSlice {
	return &NineSlice{
		image:   image,
		widths:  [3]int{borderWidthHeight, centerWidthHeight, borderWidthHeight},
		heights: [3]int{borderWidthHeight, centerWidthHeight, borderWidthHeight},
	}
}

// NewNineSliceBorder constructs a new NineSlice from image. borderWidthHeight specifies the width of the
// left and right column and the height of the top and bottom row. The center column and row take the rest
// of the image: its width and height minus 2*borderWidthHeight.
func NewNineSliceBorder(image *ebiten.Image, borderWidthHeight int) *NineSlice {
	return NewNineSliceSimple(image, borderWidthHeight, image.Bounds().Dx()-borderWidthHeight*2)
}

// NewNineSliceColor constructs a new NineSlice that when drawn fills with
// color c. Each call makes one of its own, for the caller to keep.
func NewNineSliceColor(c color.Color) *NineSlice {
	if c == nil {
		return &NineSlice{transparent: true}
	}
	if _, _, _, a := c.RGBA(); a == 0 {
		return &NineSlice{transparent: true, fill: c}
	}
	return &NineSlice{
		image:   NewImageColor(c),
		widths:  [3]int{0, 1, 0},
		heights: [3]int{0, 1, 0},
		fill:    c,
	}
}

// FillColor returns the color a nine-slice from NewNineSliceColor fills
// with, or nil for any other nine-slice.
func (n *NineSlice) FillColor() color.Color { return n.fill }

// Covers reports whether the nine-slice covers all it is drawn on,
// opaquely, at any size: one from NewNineSliceColor in an opaque color. A
// mask that does lets everything under it through, as clipping does.
func (n *NineSlice) Covers() bool {
	if n == nil || n.fill == nil {
		return false
	}
	_, _, _, a := n.fill.RGBA()
	return a == 0xffff
}

// NewBorderedNineSliceColor constructs a new NineSlice that when drawn fills with color c and has a border with
// the specified color and width.
func NewBorderedNineSliceColor(bodyColor color.Color, borderColor color.Color, borderWidth int) *NineSlice {
	i := ebiten.NewImage(borderWidth*2+1, borderWidth*2+1)
	i.Fill(borderColor)
	i.Set(borderWidth, borderWidth, bodyColor)

	return &NineSlice{
		image:   i,
		widths:  [3]int{borderWidth, 1, borderWidth},
		heights: [3]int{borderWidth, 1, borderWidth},
	}
}

// NewBorderedNineSliceImage constructs a new NineSlice that when drawn fills with the provided image and has a border with
// the specified color and width.
func NewBorderedNineSliceImage(img *ebiten.Image, borderColor color.Color, borderWidth int) *NineSlice {
	i := ebiten.NewImage(borderWidth*2+img.Bounds().Dx(), borderWidth*2+img.Bounds().Dy())
	// Set the border color.
	i.Fill(borderColor)
	// Draw the image in the middle.
	geo := ebiten.GeoM{}
	geo.Translate(float64(borderWidth), float64(borderWidth))
	i.DrawImage(img, &ebiten.DrawImageOptions{
		GeoM: geo,
	})

	return &NineSlice{
		image:   i,
		widths:  [3]int{borderWidth, img.Bounds().Dx(), borderWidth},
		heights: [3]int{borderWidth, img.Bounds().Dy(), borderWidth},
	}
}

// NewAdvancedNineSliceColor constructs a new NineSlice that when drawn fills with color c and
// has a border defined by a Border.
func NewAdvancedNineSliceColor(bodyColor color.Color, border Border) *NineSlice {
	i := ebiten.NewImage(border.borderLeft+border.borderRight+1, border.borderTop+border.borderBottom+1)
	i.Fill(border.borderColor)
	i.Set(border.borderLeft, border.borderTop, bodyColor)

	return &NineSlice{
		image:   i,
		widths:  [3]int{border.borderLeft, 1, border.borderRight},
		heights: [3]int{border.borderTop, 1, border.borderBottom},
	}
}

// NewAdvancedNineSliceImage constructs a new NineSlice that when drawn fills with the provided image and
// has a border defined by a Border.
func NewAdvancedNineSliceImage(img *ebiten.Image, border Border) *NineSlice {
	i := ebiten.NewImage(border.borderLeft+border.borderRight+img.Bounds().Dx(), border.borderTop+border.borderBottom+img.Bounds().Dy())
	// Set the border color.
	i.Fill(border.borderColor)
	// Draw the image in the middle.
	geo := ebiten.GeoM{}
	geo.Translate(float64(border.borderLeft), float64(border.borderTop))
	i.DrawImage(img, &ebiten.DrawImageOptions{
		GeoM: geo,
	})

	return &NineSlice{
		image:   i,
		widths:  [3]int{border.borderLeft, img.Bounds().Dx(), border.borderRight},
		heights: [3]int{border.borderTop, img.Bounds().Dy(), border.borderBottom},
	}
}

// NewImageColor constructs a new Image that when drawn fills with color c.
func NewImageColor(c color.Color) *ebiten.Image {
	i := ebiten.NewImage(1, 1)
	i.Fill(c)
	return i
}

// Draw draws n onto screen, with the size specified by width and height. If optsFunc is not nil, it is used to set
// DrawImageOptions for each tile drawn. Nothing is drawn when n would land wholly outside screen's bounds.
func (n *NineSlice) Draw(screen *ebiten.Image, width int, height int, optsFunc DrawImageOptionsFunc) {
	if n.transparent || !n.lands(screen, width, height, optsFunc) {
		return
	}

	n.drawTiles(screen, width, height, optsFunc)
}

// lands reports whether n, drawn width by height with optsFunc, covers any of screen's bounds.
func (n *NineSlice) lands(screen *ebiten.Image, width int, height int, optsFunc DrawImageOptionsFunc) bool {
	n.op = ebiten.DrawImageOptions{}
	if optsFunc != nil {
		optsFunc(&n.op)
	}
	g := &n.op.GeoM
	x0, y0 := g.Apply(0, 0)
	x1, y1 := g.Apply(float64(width), 0)
	x2, y2 := g.Apply(0, float64(height))
	x3, y3 := g.Apply(float64(width), float64(height))
	b := screen.Bounds()
	return max(x0, x1, x2, x3) > float64(b.Min.X) && min(x0, x1, x2, x3) < float64(b.Max.X) &&
		max(y0, y1, y2, y3) > float64(b.Min.Y) && min(y0, y1, y2, y3) < float64(b.Max.Y)
}

func (n *NineSlice) drawTiles(screen *ebiten.Image, width int, height int, optsFunc DrawImageOptionsFunc) {
	n.init.Do(n.createTiles)

	sy := 0
	ty := 0
	for r, sh := range n.heights {
		sx := 0
		tx := 0

		var th int
		if r == 1 {
			th = height - n.heights[0] - n.heights[2]
		} else {
			th = sh
		}

		for c, sw := range n.widths {
			var tw int
			if c == 1 {
				tw = width - n.widths[0] - n.widths[2]
			} else {
				tw = sw
			}

			n.drawTile(screen, n.tiles[r*3+c], tx, ty, sw, sh, tw, th, optsFunc)

			sx += sw
			tx += tw
		}

		sy += sh
		ty += th
	}
}

func (n *NineSlice) drawTile(screen *ebiten.Image, tile *ebiten.Image, tx int, ty int, sw int, sh int, tw int, th int, optsFunc DrawImageOptionsFunc) {
	if sw <= 0 || sh <= 0 || tw <= 0 || th <= 0 {
		return
	}

	n.op = ebiten.DrawImageOptions{
		Filter: ebiten.FilterNearest,
	}
	opts := &n.op

	if tw != sw || th != sh {
		opts.GeoM.Scale(float64(tw)/float64(sw), float64(th)/float64(sh))
	}

	opts.GeoM.Translate(float64(tx), float64(ty))

	if optsFunc != nil {
		optsFunc(opts)
	}

	screen.DrawImage(tile, opts)
}

func (n *NineSlice) createTiles() {
	defer func() {
		n.image = nil
	}()

	n.tiles = [9]*ebiten.Image{}

	if n.centerOnly() {
		n.tiles[1*3+1] = n.image
		return
	}

	minSize := n.image.Bounds().Min

	sy := minSize.Y
	for r, sh := range n.heights {
		sx := minSize.X
		for c, sw := range n.widths {
			if sh > 0 && sw > 0 {
				rect := image.Rect(0, 0, sw, sh)
				rect = rect.Add(image.Point{sx, sy})
				n.tiles[r*3+c], _ = n.image.SubImage(rect).(*ebiten.Image) // always one
			}
			sx += sw
		}
		sy += sh
	}
}

func (n *NineSlice) centerOnly() bool {
	if n.widths[0] > 0 || n.widths[2] > 0 || n.heights[0] > 0 || n.heights[2] > 0 {
		return false
	}

	w, h := n.image.Bounds().Dx(), n.image.Bounds().Dy()
	return n.widths[1] == w && n.heights[1] == h
}

// MinSize returns the minimum width and height to draw n correctly. If n is drawn with a smaller size,
// the corner or edge tiles will overlap.
func (n *NineSlice) MinSize() (int, int) {
	if n.transparent {
		return 0, 0
	}

	return n.widths[0] + n.widths[2], n.heights[0] + n.heights[2]
}
