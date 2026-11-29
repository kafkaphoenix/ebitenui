package widget

import (
	"github.com/ebitenui/ebitenui/input"
	"github.com/hajimehoshi/ebiten/v2"
)

// ringShaderSource draws a prompt's ring: the outline of a box with round
// corners, as far round as its progress goes from the middle of its top
// clockwise, smooth at its edges and at its end.
const ringShaderSource = `//kage:unit pixels

package main

// Box is the rect drawn's width and height, the outline's corners' radius
// and the ring's width; Ring's x how far round it goes, 0 to 1; Color its
// color, premultiplied.
var Box vec4
var Ring vec4
var Color vec4

func Fragment(dstPos vec4, srcPos vec2, color vec4) vec4 {
	const tau = 6.28318530718
	p := srcPos - Box.xy/2
	half := Box.xy/2 - Box.w/2
	q := abs(p) - half + Box.z
	d := length(max(q, 0)) + min(max(q.x, q.y), 0) - Box.z
	edge := clamp(Box.w/2-abs(d)+0.5, 0, 1)
	a := atan2(p.x, -p.y)
	if a < 0 {
		a += tau
	}
	along := clamp((Ring.x-a/tau)*tau*length(p)+0.5, 0, 1)
	return Color * edge * along
}
`

// ringShader is the UI's prompts' ring shader, made the first time one is
// drawn, or, for a prompt in no UI, its own.
func (s *UIState) ringShader(own **ebiten.Shader) *ebiten.Shader {
	at := own
	if s != nil {
		at = &s.promptRing
	}
	if *at == nil {
		sh, err := ebiten.NewShader([]byte(ringShaderSource))
		if err != nil {
			panic("Prompt: ring shader: " + err.Error())
		}
		*at = sh
	}
	return *at
}

// promptRing is a hold's ring: the shader's uniforms, kept and set in
// place as the hold goes, and its options.
type promptRing struct {
	box, progress, color []float32
	op                   ebiten.DrawRectShaderOptions
	own                  *ebiten.Shader // in no UI
}

// drawRing draws the hold's ring around the cap as far as it has been
// held: one rect a frame, through the UI's ring shader.
func (p *Prompt) drawRing(screen *ebiten.Image) {
	if p.held == 0 || p.hold <= 0 {
		return
	}
	g := &p.ring
	if g.op.Uniforms == nil {
		g.box, g.progress, g.color = make([]float32, 4), make([]float32, 4), make([]float32, 4)
		g.op.Uniforms = map[string]any{"Box": g.box, "Ring": g.progress, "Color": g.color}
	}
	width := float32(*p.computedParams.RingWidth)
	m := *p.computedParams.RingWidth + 2 // the ring's room around the cap
	r := p.capRect.Inset(-m)
	radius := float32(p.capRect.Dy()) / 5
	if p.device == input.DeviceGamepad {
		radius = float32(p.capRect.Dy()) / 2
	}
	g.box[0], g.box[1], g.box[2], g.box[3] = float32(r.Dx()), float32(r.Dy()), radius+width/2+2, width
	g.progress[0] = float32(p.HoldProgress())
	cr, cg, cb, ca := p.computedParams.RingColor.RGBA()
	g.color[0], g.color[1], g.color[2], g.color[3] = float32(cr)/0xffff, float32(cg)/0xffff, float32(cb)/0xffff, float32(ca)/0xffff
	g.op.GeoM.Reset()
	g.op.GeoM.Translate(float64(r.Min.X), float64(r.Min.Y))
	screen.DrawRectShader(r.Dx(), r.Dy(), p.widget.uiStateOf().ringShader(&g.own), &g.op)
}
