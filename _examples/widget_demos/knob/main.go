package main

import (
	"log"
	"strconv"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/themes"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
)

// Knobs in the theme's look, each with its value under it: drag one up or
// right to turn it up, down or left to turn it down, turn the wheel over
// it, or Tab to one and use Left and Right.
func main() {
	theme := themes.GetBasicDarkTheme()

	row := widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewRowLayout(widget.RowLayoutOpts.Spacing(40))),
		widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.AnchorLayoutData{
			HorizontalPosition: widget.AnchorCenter, VerticalPosition: widget.AnchorCenter,
		})),
	)
	for _, k := range []struct {
		name                string
		low, high, at, step int
	}{
		{"Volume", 0, 100, 70, 5},
		{"Balance", -50, 50, 0, 5},
		{"Speed", 1, 10, 3, 1},
	} {
		value := widget.NewText(widget.TextOpts.TextLabel(k.name+" "+strconv.Itoa(k.at)),
			widget.TextOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.RowLayoutData{Position: widget.RowLayoutPositionCenter})))
		name := k.name
		knob := widget.NewKnob(
			widget.KnobOpts.MinMax(k.low, k.high),
			widget.KnobOpts.InitialCurrent(k.at),
			widget.KnobOpts.Step(k.step),
			widget.KnobOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.RowLayoutData{Position: widget.RowLayoutPositionCenter})),
			widget.KnobOpts.ChangedHandler(func(args *widget.KnobChangedEventArgs) {
				value.Label = name + " " + strconv.Itoa(args.Current)
			}),
		)
		column := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout(
			widget.RowLayoutOpts.Direction(widget.DirectionVertical), widget.RowLayoutOpts.Spacing(8))))
		column.AddChild(knob, value)
		row.AddChild(column)
	}

	root := widget.NewContainer(
		widget.ContainerOpts.BackgroundImage(theme.PanelTheme.BackgroundImage),
		widget.ContainerOpts.Layout(widget.NewAnchorLayout()),
	)
	root.AddChild(row)

	ui := &ebitenui.UI{Container: root, PrimaryTheme: theme, KeyFocus: true}

	ebiten.SetWindowSize(480, 240)
	ebiten.SetWindowTitle("Ebiten UI - Knob")
	if err := ebiten.RunGame(&game{ui: ui}); err != nil {
		log.Println(err)
	}
}

type game struct {
	ui *ebitenui.UI
}

func (g *game) Update() error {
	g.ui.Update()
	return nil
}

func (g *game) Draw(screen *ebiten.Image) {
	g.ui.Draw(screen)
}

func (g *game) Layout(w, h int) (int, int) {
	return w, h
}
