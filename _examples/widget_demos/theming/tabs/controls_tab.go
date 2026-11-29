package tabs

import (
	"strconv"
	"time"

	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
)

// NewKnobTab shows knobs in the theme's look: its faces, indicator and
// arcs, each value under its knob.
func NewKnobTab() *widget.TabBookTab {
	result := widget.NewTabBookTab(
		widget.TabBookTabOpts.Label("Knob"),
		widget.TabBookTabOpts.ContainerOpts(
			widget.ContainerOpts.Layout(widget.NewRowLayout(widget.RowLayoutOpts.Spacing(30), widget.RowLayoutOpts.Padding(widget.NewInsetsSimple(20)))),
		),
	)
	for _, at := range []int{20, 50, 90} {
		column := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout(
			widget.RowLayoutOpts.Direction(widget.DirectionVertical), widget.RowLayoutOpts.Spacing(6))))
		value := widget.NewText(widget.TextOpts.TextLabel(strconv.Itoa(at)),
			widget.TextOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.RowLayoutData{Position: widget.RowLayoutPositionCenter})))
		column.AddChild(widget.NewKnob(widget.KnobOpts.InitialCurrent(at), widget.KnobOpts.Step(5),
			widget.KnobOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.RowLayoutData{Position: widget.RowLayoutPositionCenter})),
			widget.KnobOpts.ChangedHandler(func(args *widget.KnobChangedEventArgs) { value.Label = strconv.Itoa(args.Current) })),
			value)
		result.AddChild(column)
	}
	return result
}

// NewPromptTab shows prompts in the theme's look: a cap in the text's
// color, its name in the panel's; hold F, or X on a gamepad.
func NewPromptTab() *widget.TabBookTab {
	result := widget.NewTabBookTab(
		widget.TabBookTabOpts.Label("Prompt"),
		widget.TabBookTabOpts.ContainerOpts(
			widget.ContainerOpts.Layout(widget.NewRowLayout(widget.RowLayoutOpts.Direction(widget.DirectionVertical),
				widget.RowLayoutOpts.Spacing(14), widget.RowLayoutOpts.Padding(widget.NewInsetsSimple(20)))),
		),
	)
	result.AddChild(
		widget.NewPrompt(widget.PromptOpts.Text("Pay respects"), widget.PromptOpts.Key(ebiten.KeyF, ""),
			widget.PromptOpts.Button(ebiten.StandardGamepadButtonRightLeft, "X"), widget.PromptOpts.Hold(time.Second)),
		widget.NewPrompt(widget.PromptOpts.Text("Speak"), widget.PromptOpts.Key(ebiten.KeyE, ""),
			widget.PromptOpts.Button(ebiten.StandardGamepadButtonRightBottom, "A")),
	)
	return result
}
