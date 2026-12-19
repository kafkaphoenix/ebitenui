package tabs

import (
	"cmp"
	"strconv"
	"time"

	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
)

// NewTableTab shows a leaderboard in the theme's look: its header cells
// as its buttons, its rows as a list's, the player's row highlighted.
func NewTableTab() *widget.TabBookTab {
	result := widget.NewTabBookTab(
		widget.TabBookTabOpts.Label("Table"),
		widget.TabBookTabOpts.ContainerOpts(
			widget.ContainerOpts.Layout(widget.NewRowLayout(widget.RowLayoutOpts.Padding(widget.NewInsetsSimple(20)))),
		),
	)
	type score struct {
		name   string
		points int
	}
	s := func(r any) *score { return r.(*score) }
	result.AddChild(widget.NewTable(
		widget.TableOpts.RankColumn("#"),
		widget.TableOpts.Columns(
			widget.TableColumn{Header: "Player", Text: func(r any) string { return s(r).name },
				Compare: func(a, b any) int { return cmp.Compare(s(a).name, s(b).name) }, Width: 120},
			widget.TableColumn{Header: "Score", Text: func(r any) string { return strconv.Itoa(s(r).points) },
				Compare: func(a, b any) int { return cmp.Compare(s(a).points, s(b).points) }, Width: 90, Align: widget.TextPositionEnd},
		),
		widget.TableOpts.Rows([]any{&score{"Ada", 9120}, &score{"You", 7450}, &score{"Grace", 8800}, &score{"Linus", 6100}, &score{"Hedy", 7990}}),
		widget.TableOpts.SortBy(widget.TableSort{Column: 1, Descending: true}),
		widget.TableOpts.Highlight(func(r any) bool { return s(r).name == "You" }),
		widget.TableOpts.WidgetOpts(widget.Opts.LayoutData(widget.RowLayoutData{MaxHeight: 200})),
	))
	return result
}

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
			widget.TextOpts.WidgetOpts(widget.Opts.LayoutData(widget.RowLayoutData{Position: widget.RowLayoutPositionCenter})))
		column.AddChild(widget.NewKnob(widget.KnobOpts.InitialCurrent(at), widget.KnobOpts.Step(5),
			widget.KnobOpts.WidgetOpts(widget.Opts.LayoutData(widget.RowLayoutData{Position: widget.RowLayoutPositionCenter})),
			widget.KnobOpts.ChangedHandler(func(args *widget.KnobChangedEventArgs) { value.SetLabel(strconv.Itoa(args.Current)) })),
			value)
		result.AddChild(column)
	}
	return result
}

// NewPromptTab shows prompts in the theme's look: a cap in the text's
// color, its name in the panel's, and one disabled, in a label's disabled
// color; hold F, or X on a gamepad.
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
	trade := widget.NewPrompt(widget.PromptOpts.Text("Trade"), widget.PromptOpts.Key(ebiten.KeyT, ""),
		widget.PromptOpts.Button(ebiten.StandardGamepadButtonRightTop, "Y"))
	trade.GetWidget().Disabled = true
	result.AddChild(trade)
	return result
}
