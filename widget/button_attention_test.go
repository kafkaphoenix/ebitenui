package widget_test

import (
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
		widget.ButtonOpts.WidgetOpts(widget.WidgetOpts.MinSize(120, 30))}, opts...)...)
	_, drv := updatedUI(t, b)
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

// The pulse fades in and out over its period, 1.2 s; the color style
// turns the text's color to AttentionColor and back over 1.6 s, and given
// up, the text is its own color again.
func TestButton_AttentionLevels(t *testing.T) {
	is := is.New(t)
	b, frames := attentionButton(t, widget.ButtonAttentionPulse)
	b.SetAttention(widget.ButtonAttentionPulse) // from the start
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
