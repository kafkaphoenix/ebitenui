package widget

import (
	img "image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
)

// arcShaderSource draws an arc along the outline of a box with round
// corners, a circle when square and fully round, from its start as far
// round as it goes, clockwise, smooth at its edges and at its end.
const arcShaderSource = `//kage:unit pixels

package main

// Box is the rect drawn's width and height, the outline's corners' radius
// and the arc's width; Arc's x how far round it goes and y where it
// starts, in turns from the top clockwise; Color its color, premultiplied.
var Box vec4
var Arc vec4
var Color vec4

func Fragment(dstPos vec4, srcPos vec2, color vec4) vec4 {
	const tau = 6.28318530718
	p := srcPos - Box.xy/2
	half := Box.xy/2 - Box.w/2
	q := abs(p) - half + Box.z
	d := length(max(q, 0)) + min(max(q.x, q.y), 0) - Box.z
	edge := clamp(Box.w/2-abs(d)+0.5, 0, 1)
	a := mod(atan2(p.x, -p.y)-Arc.y*tau+2*tau, tau)
	along := clamp((Arc.x-a/tau)*tau*length(p)+0.5, 0, 1)
	return Color * edge * along
}
`

// arcShader is the UI's arc shader, made the first time an arc is drawn,
// or, for a widget in no UI, its own.
func (s *UIState) arcShader(own **ebiten.Shader) *ebiten.Shader {
	at := own
	if s != nil {
		at = &s.arcs
	}
	if *at == nil {
		sh, err := ebiten.NewShader([]byte(arcShaderSource))
		if err != nil {
			panic("arc shader: " + err.Error())
		}
		*at = sh
	}
	return *at
}

// arcDraw is an arc drawn each frame through its UI's arc shader: one rect
// a frame, its uniforms kept and set in place.
type arcDraw struct {
	box, arc, color []float32
	op              ebiten.DrawRectShaderOptions
	own             *ebiten.Shader // in no UI
}

// draw draws the arc in r along the outline of r less half the arc's
// width, its corners radius round, width wide, from start, in turns from
// the top clockwise, as far round as turns, in c, in s's UI; nothing in an
// empty r.
func (a *arcDraw) draw(screen *ebiten.Image, s *UIState, r img.Rectangle, radius, width, start, turns float32, c color.Color) {
	if r.Empty() {
		return
	}
	if a.op.Uniforms == nil {
		a.box, a.arc, a.color = make([]float32, 4), make([]float32, 4), make([]float32, 4)
		a.op.Uniforms = map[string]any{"Box": a.box, "Arc": a.arc, "Color": a.color}
	}
	a.box[0], a.box[1], a.box[2], a.box[3] = float32(r.Dx()), float32(r.Dy()), radius, width
	a.arc[0], a.arc[1] = turns, start
	cr, cg, cb, ca := c.RGBA()
	a.color[0], a.color[1], a.color[2], a.color[3] = float32(cr)/0xffff, float32(cg)/0xffff, float32(cb)/0xffff, float32(ca)/0xffff
	a.op.GeoM.Reset()
	a.op.GeoM.Translate(float64(r.Min.X), float64(r.Min.Y))
	screen.DrawRectShader(r.Dx(), r.Dy(), s.arcShader(&a.own), &a.op)
}
