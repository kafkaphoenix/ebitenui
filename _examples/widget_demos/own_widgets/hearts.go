package main

import (
	"image"
	"image/color"

	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// hearts is a row of hearts, the first full of them filled: a widget that
// draws itself. What a container asks of a widget is its Widget
// (GetWidget), its size (PreferredSize), to take a place (SetLocation) and
// to take the theme (Validate); it is drawn and updated as it has Render and
// Update.
type hearts struct {
	widget      *widget.Widget
	full, total int
}

const heart = 24 // a heart's side, in pixels

func newHearts(full, total int) *hearts {
	return &hearts{widget: widget.NewWidget(), full: full, total: total}
}

// set sets how many hearts there are and how many are full. More or fewer
// of them take another size, so what holds the row is laid out again.
func (h *hearts) set(full, total int) {
	if total != h.total {
		h.widget.RelayoutTree()
	}
	h.full, h.total = full, total
}

func (h *hearts) GetWidget() *widget.Widget { return h.widget }

// PreferredSize is the row's size, or more if its widget is given a minimum.
func (h *hearts) PreferredSize() (int, int) {
	return max(h.total*heart, h.widget.MinWidth), max(heart, h.widget.MinHeight)
}

func (h *hearts) SetLocation(rect image.Rectangle) { h.widget.Rect = rect }

// Validate takes what the widget needs of its theme: nothing here.
func (h *hearts) Validate() {}

// Update gives the widget its events: the pointer over it, clicks, tooltips.
func (h *hearts) Update(updObj *widget.UpdateObject) { h.widget.Update(updObj) }

func (h *hearts) Render(screen *ebiten.Image) {
	h.widget.Render(screen)
	at := h.widget.Rect.Min
	for i := range h.total {
		c := color.NRGBA{70, 80, 95, 255}
		if i < h.full {
			c = color.NRGBA{220, 60, 80, 255}
		}
		drawHeart(screen, float32(at.X+i*heart), float32(at.Y), c)
	}
}

// drawHeart draws a heart with its top left corner at x, y.
func drawHeart(screen *ebiten.Image, x, y float32, c color.Color) {
	const s = heart
	var p vector.Path
	p.MoveTo(x+s*0.5, y+s*0.9)
	p.CubicTo(x-s*0.2, y+s*0.45, x+s*0.15, y-s*0.05, x+s*0.5, y+s*0.3)
	p.CubicTo(x+s*0.85, y-s*0.05, x+s*1.2, y+s*0.45, x+s*0.5, y+s*0.9)
	op := &vector.DrawPathOptions{AntiAlias: true}
	op.ColorScale.ScaleWithColor(c)
	vector.FillPath(screen, &p, nil, op)
}
