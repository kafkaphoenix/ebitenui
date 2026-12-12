package widget

import (
	"image/color"
	"math"
	"time"

	"github.com/ebitenui/ebitenui/image"
	"github.com/hajimehoshi/ebiten/v2"
)

// ButtonAttention is how a button calls the player's eye, as to a reward
// to claim or a new quest: a style that moves at the game's tick rate, in
// the button's AttentionColor, and waits while the button is hidden or
// disabled.
type ButtonAttention int

const (
	// ButtonAttentionNone calls no attention, the default.
	ButtonAttentionNone ButtonAttention = iota
	// ButtonAttentionPulse pulses a border around the button, fading in
	// and out every 1.2 seconds.
	ButtonAttentionPulse
	// ButtonAttentionColor turns the text's color to AttentionColor and
	// back every 1.6 seconds.
	ButtonAttentionColor
	// ButtonAttentionSweep sweeps a band of light across the button every
	// 2 seconds, taking 0.8 of them.
	ButtonAttentionSweep
)

const (
	attentionPulse = 1200 * time.Millisecond
	attentionColor = 1600 * time.Millisecond
	attentionSweep = 2 * time.Second
	sweepMoving    = 0.4  // the share of a sweep's period the band moves
	sweepWidth     = 0.35 // the band's width, a share of the button's
	sweepAlpha     = 0.45
	attentionSteps = 32 // the color style's colors, each worked out once
)

// Attention sets how the button calls attention; none by default.
func (o ButtonOptions) Attention(a ButtonAttention) ButtonOpt {
	return func(b *Button) { b.attention = a }
}

// AttentionColor sets the color the button calls attention in.
func (o ButtonOptions) AttentionColor(c color.Color) ButtonOpt {
	return func(b *Button) { b.definedParams.AttentionColor = c }
}

// Attention reports how the button calls attention.
func (b *Button) Attention() ButtonAttention { return b.attention }

// SetAttention sets how the button calls attention, from the start of its
// motion; ButtonAttentionNone stops it.
func (b *Button) SetAttention(a ButtonAttention) {
	b.init.Do()
	b.attention, b.attentionState.tick = a, 0
	b.widget.markChanged()
}

// buttonAttention is a button's attention's state and what it draws with,
// made once.
type buttonAttention struct {
	tick    int
	border  *image.NineSlice
	band    *ebiten.Image
	ramp    []color.Color // the color style's colors, from the text's own to AttentionColor
	rampFor [2]color.Color
	level   float32 // the pulse's alpha as drawn
	op      ebiten.DrawImageOptions
	place   func(*ebiten.DrawImageOptions)
}

// updateAttention moves the attention on an update, while the button is
// shown and enabled, asking for the frame to be drawn while it changes:
// always, but for a sweep's rest.
func (b *Button) updateAttention() {
	if b.attention == ButtonAttentionNone || !b.widget.IsVisible() || b.widget.IsDisabled() {
		return
	}
	was := b.attentionMoves()
	b.attentionState.tick++
	if was || b.attentionMoves() { // the band leaving counts
		b.widget.markChanged()
	}
}

// attentionMoves reports whether the attention's picture moves now: the
// pulse and the color style always, a sweep while its band moves.
func (b *Button) attentionMoves() bool {
	return b.attention != ButtonAttentionSweep || b.attentionPhase(attentionSweep) < sweepMoving
}

// attentionPhase is how far through its period the attention is, from 0
// to 1.
func (b *Button) attentionPhase(period time.Duration) float64 {
	n := updatesIn(period)
	return float64(b.attentionState.tick%n) / float64(n)
}

// attentionLevel is the pulse's or the color style's strength now, from 0
// to 1 and back over a period.
func (b *Button) attentionLevel() float64 {
	period := attentionPulse
	if b.attention == ButtonAttentionColor {
		period = attentionColor
	}
	return 0.5 - 0.5*math.Cos(2*math.Pi*b.attentionPhase(period))
}

// drawAttention draws the pulse's border or the sweep's band over the
// button's face, under its text.
func (b *Button) drawAttention(screen *ebiten.Image) {
	if b.widget.IsDisabled() {
		return
	}
	a := &b.attentionState
	r := b.widget.Rect
	switch b.attention {
	case ButtonAttentionPulse:
		if a.border == nil {
			a.border = image.NewBorderedNineSliceColor(color.Transparent, color.White, 2)
			a.place = func(opts *ebiten.DrawImageOptions) {
				opts.GeoM.Translate(float64(b.widget.Rect.Min.X), float64(b.widget.Rect.Min.Y))
				opts.ColorScale.ScaleWithColor(b.computedParams.AttentionColor)
				opts.ColorScale.ScaleAlpha(a.level)
			}
		}
		a.level = float32(b.attentionLevel())
		a.border.Draw(screen, r.Dx(), r.Dy(), a.place)
	case ButtonAttentionSweep:
		if !b.attentionMoves() {
			return // resting
		}
		p := b.attentionPhase(attentionSweep) / sweepMoving
		if a.band == nil {
			a.band = sweepBand()
		}
		part, _ := screen.SubImage(r).(*ebiten.Image) // always one
		w := sweepWidth * float64(r.Dx())
		a.op = ebiten.DrawImageOptions{}
		a.op.GeoM.Scale(w/float64(a.band.Bounds().Dx()), float64(r.Dy()))
		a.op.GeoM.Translate(float64(r.Min.X)-w+(float64(r.Dx())+w)*p, float64(r.Min.Y))
		a.op.ColorScale.ScaleWithColor(b.computedParams.AttentionColor)
		a.op.ColorScale.ScaleAlpha(sweepAlpha)
		part.DrawImage(a.band, &a.op)
	case ButtonAttentionNone, ButtonAttentionColor:
	}
}

// attentionTextColor is the text's color with the color style: its own,
// c, turned toward AttentionColor as far as the style is now.
func (b *Button) attentionTextColor(c color.Color) color.Color {
	a := &b.attentionState
	to := b.computedParams.AttentionColor
	if a.ramp == nil || a.rampFor != [2]color.Color{c, to} {
		a.rampFor = [2]color.Color{c, to}
		a.ramp = make([]color.Color, attentionSteps+1)
		for i := range a.ramp {
			a.ramp[i] = mixColor(c, to, float64(i)/attentionSteps)
		}
	}
	return a.ramp[int(math.Round(b.attentionLevel()*attentionSteps))]
}

// mixColor is a share t of the way from c0 to c1.
func mixColor(c0, c1 color.Color, t float64) color.Color {
	a, b := color.NRGBAModel.Convert(c0).(color.NRGBA), color.NRGBAModel.Convert(c1).(color.NRGBA) //nolint:forcetypeassert // the model's
	mix := func(x, y uint8) uint8 { return uint8(math.Round(float64(x) + (float64(y)-float64(x))*t)) }
	return color.NRGBA{mix(a.R, b.R), mix(a.G, b.G), mix(a.B, b.B), mix(a.A, b.A)}
}

// sweepBand draws the sweep's band once: white, clear at its sides and
// brightest in its middle, a pixel tall.
func sweepBand() *ebiten.Image {
	const w = 32
	i := ebiten.NewImage(w, 1)
	px := make([]byte, 4*w)
	for x := range w {
		a := byte(math.Round(255 * math.Sin(math.Pi*(float64(x)+0.5)/w)))
		px[4*x], px[4*x+1], px[4*x+2], px[4*x+3] = a, a, a, a // premultiplied white
	}
	i.WritePixels(px)
	return i
}
