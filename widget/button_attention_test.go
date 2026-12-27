package widget_test

import (
	"image"
	"image/color"
	"testing"

	"github.com/ebitenui/ebitenui/themes"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/matryer/is"
)

// attentionButton returns a button calling attention in style a, in the
// dark theme's UI, drawn a frame.
func attentionButton(t *testing.T, a widget.ButtonAttention, opts ...widget.ButtonOpt) (*widget.Button, func(int)) {
	t.Helper()
	b := widget.NewButton(append([]widget.ButtonOpt{widget.ButtonOpts.Attention(a), widget.ButtonOpts.TextLabel("Claim"),
		widget.ButtonOpts.WidgetOpts(widget.Opts.MinSize(120, 30))}, opts...)...)
	_, drv := column(t, b)
	return b, drv.Frames
}

// A button calling attention moves at the game's tick rate while shown and
// enabled, and waits while hidden or disabled; with none, it stands still.
func TestButton_AttentionWaitsWhileHidden(t *testing.T) {
	is := is.New(t)
	b, frames := attentionButton(t, widget.ButtonAttentionPulse)
	n := b.AttentionTick()
	frames(10)
	is.Equal(b.AttentionTick(), n+10)
	for i, stop := range []func(){
		func() { b.GetWidget().SetVisibility(widget.VisibilityHide) },
		func() { b.GetWidget().SetVisibility(widget.VisibilityShow); b.GetWidget().Disabled = true },
		func() { b.GetWidget().Disabled = false; b.SetAttention(widget.ButtonAttentionNone) },
	} {
		stop()
		n = b.AttentionTick()
		frames(5)
		is.Equal([2]int{i, b.AttentionTick()}, [2]int{i, n})
	}
}

// A pulsing button, or one turning its text's color, asks for every
// frame to be drawn.
func TestButton_AttentionAsksForEveryFrame(t *testing.T) {
	for _, a := range []widget.ButtonAttention{widget.ButtonAttentionPulse, widget.ButtonAttentionColor} {
		b := widget.NewButton(widget.ButtonOpts.Attention(a), widget.ButtonOpts.TextLabel("Claim"),
			widget.ButtonOpts.WidgetOpts(widget.Opts.MinSize(120, 30)))
		ui, drv := column(t, b)
		drv.Cursor = image.Pt(600, 400) // away
		for i := range 100 {
			drv.Frames(1)
			if !ui.Changed() {
				t.Fatalf("style %d: frame %d not asked for", a, i)
			}
		}
	}
}

// A sweeping button asks for frames while its band moves, the first 0.8 s
// of each 2 s, and as it leaves, then for none while it rests.
func TestButton_SweepRestsUndrawn(t *testing.T) {
	is := is.New(t)
	b := widget.NewButton(widget.ButtonOpts.Attention(widget.ButtonAttentionSweep), widget.ButtonOpts.TextLabel("Claim"),
		widget.ButtonOpts.WidgetOpts(widget.Opts.MinSize(120, 30)))
	ui, drv := column(t, b)
	drv.Cursor = image.Pt(600, 400) // away
	for b.AttentionTick()%120 != 47 {
		drv.Frames(1)
	}
	ui.Changed()
	drv.Frames(1) // to 0.8 s: the band leaves
	is.True(ui.Changed())
	drv.Frames(60) // to 1.8 s: resting
	is.True(!ui.Changed())
	drv.Frames(20) // to 2.13 s: moving again
	is.True(ui.Changed())
}

// The pulse fades in and out over its period, 1.2 s; the color style
// turns the text's color to AttentionColor and back over 1.6 s, and given
// up, the text is its own color again.
func TestButton_AttentionLevels(t *testing.T) {
	is := is.New(t)
	b, frames := attentionButton(t, widget.ButtonAttentionPulse)
	b.SetAttention(widget.ButtonAttentionPulse) // from the start
	is.Equal(b.Attention(), widget.ButtonAttentionPulse)
	is.Equal(b.AttentionLevel(), 0.0)
	frames(36) // half the period
	is.True(b.AttentionLevel() > 0.99)
	frames(36)
	is.True(b.AttentionLevel() < 0.01)

	red := color.NRGBA{255, 0, 0, 255}
	c, frames := attentionButton(t, widget.ButtonAttentionColor, widget.ButtonOpts.TextColor(&widget.ButtonTextColor{Idle: color.White}),
		widget.ButtonOpts.AttentionColor(red))
	c.SetAttention(widget.ButtonAttentionColor)
	frames(48) // half the period
	is.Equal(c.TextColorShown(), color.Color(red))
	c.SetAttention(widget.ButtonAttentionNone)
	frames(1)
	is.Equal(c.Attention(), widget.ButtonAttentionNone)
	is.Equal(c.TextColorShown(), color.Color(color.White))
}

// Its attention color is its own, or its theme's, or gold.
func TestButton_AttentionColorFromTheTheme(t *testing.T) {
	is := is.New(t)
	b, _ := attentionButton(t, widget.ButtonAttentionSweep)
	is.True(b.ComputedParams().AttentionColor != nil)
	themed := color.NRGBA{0, 200, 255, 255}
	theme := *themes.GetBasicDarkTheme()
	look := *theme.ButtonTheme
	look.AttentionColor = themed
	theme.ButtonTheme = &look
	b.GetWidget().SetTheme(&theme)
	b.Validate()
	is.Equal(b.ComputedParams().AttentionColor, color.Color(themed))
}
