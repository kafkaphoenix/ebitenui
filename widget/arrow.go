package widget

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// arrowWay is the way a drawn arrow points.
type arrowWay int

const (
	arrowRight arrowWay = iota
	arrowLeft
	arrowUp
	arrowDown
)

// drawnArrow draws an arrow w by h pixels pointing way, in c, and faded
// for an arrow that can't move what it moves: a carousel's, a tab book's
// or a list's own, where a game gives no icon of its own.
func drawnArrow(way arrowWay, w, h int, c color.Color) *GraphicImage {
	fw, fh := float32(w), float32(h)
	var tip [3][2]float32 // the base's two ends, then the tip
	switch way {
	case arrowRight:
		tip = [3][2]float32{{0, 0}, {0, fh}, {fw, fh / 2}}
	case arrowLeft:
		tip = [3][2]float32{{fw, 0}, {fw, fh}, {0, fh / 2}}
	case arrowUp:
		tip = [3][2]float32{{0, fh}, {fw, fh}, {fw / 2, 0}}
	case arrowDown:
		tip = [3][2]float32{{0, 0}, {fw, 0}, {fw / 2, fh}}
	}
	arrow := func(alpha float32) *ebiten.Image {
		i := ebiten.NewImage(w, h)
		var path vector.Path
		path.MoveTo(tip[0][0], tip[0][1])
		path.LineTo(tip[2][0], tip[2][1])
		path.LineTo(tip[1][0], tip[1][1])
		path.Close()
		op := &vector.DrawPathOptions{AntiAlias: true}
		op.ColorScale.ScaleWithColor(c)
		op.ColorScale.ScaleAlpha(alpha)
		vector.FillPath(i, &path, &vector.FillOptions{}, op)
		return i
	}
	return &GraphicImage{Idle: arrow(1), Disabled: arrow(0.35)}
}
