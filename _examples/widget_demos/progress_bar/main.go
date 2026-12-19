package main

import (
	"bytes"
	"image/color"
	"log"
	"strconv"
	"strings"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"golang.org/x/image/font/gofont/goregular"
)

// Game object used by ebiten
type game struct {
	ui *ebitenui.UI

	// The bars the demo moves, and the updates counted to move them.
	xp, health, gauge *widget.ProgressBar
	updates           int
}

func main() {
	// Construct a new container that serves as the root of the UI hierarchy.
	rootContainer := widget.NewContainer(
		// The container will use a plain color as its background.
		widget.ContainerOpts.BackgroundImage(image.NewNineSliceColor(color.NRGBA{0x13, 0x1a, 0x22, 0xff})),

		// The container will use an anchor layout to lay out its single child.
		widget.ContainerOpts.Layout(widget.NewAnchorLayout()),
	)

	// Construct a container to hold the progress bars.
	progressBarsContainer := widget.NewContainer(
		// The container will use a vertical row layout to lay out the progress
		// bars in a vertical row.
		widget.ContainerOpts.Layout(widget.NewRowLayout(
			widget.RowLayoutOpts.Direction(widget.DirectionVertical),
			widget.RowLayoutOpts.Spacing(20),
		)),
		// Set the required anchor layout data to determine where in the root
		// container to place the progress bars.
		widget.ContainerOpts.WidgetOpts(
			widget.Opts.LayoutData(widget.AnchorLayoutData{
				HorizontalPosition: widget.AnchorCenter,
				VerticalPosition:   widget.AnchorCenter,
			}),
		),
	)

	// Construct a horizontal progress bar.
	hProgressbar := widget.NewProgressBar(
		widget.ProgressBarOpts.WidgetOpts(
			// Set the minimum size for the progress bar.
			// This is necessary if you wish to have the progress bar be larger than
			// the provided track image. In this exampe since we are using NineSliceColor
			// which is 1px x 1px we must set a minimum size.
			widget.Opts.MinSize(200, 20),
		),
		widget.ProgressBarOpts.Images(
			// Set the track images (Idle, Disabled).
			&widget.ProgressBarImage{
				Idle: image.NewNineSliceColor(color.NRGBA{100, 100, 100, 255}),
			},
			// Set the progress images (Idle, Disabled).
			&widget.ProgressBarImage{
				Idle: image.NewNineSliceColor(color.NRGBA{0, 0, 255, 255}),
			},
		),
		// Set the min, max, and current values.
		widget.ProgressBarOpts.Values(0, 10, 7),
		// Set how much of the track is displayed when the bar is overlayed.
		widget.ProgressBarOpts.TrackPadding(&widget.Insets{
			Top:    2,
			Bottom: 2,
		}),
	)
	// Construct a vertical inverted progress bar.
	vProgressbar := widget.NewProgressBar(
		// Set the direction of the progress bar to vertical.
		widget.ProgressBarOpts.Direction(widget.DirectionVertical),
		// Invert the progress bar, meaning here it will fill from the bottom to the top
		// since it’s vertical.
		widget.ProgressBarOpts.Inverted(true),
		widget.ProgressBarOpts.WidgetOpts(
			// Set the minimum size for the progress bar.
			// This is necessary if you wish to have the progress bar be larger than
			// the provided track image. In this example since we are using NineSliceColor
			// which is 1px x 1px we must set a minimum size.
			widget.Opts.MinSize(20, 200),

			// Set the progress bar in the middle of the row container cell
			widget.Opts.LayoutData(widget.RowLayoutData{
				Position: widget.RowLayoutPositionCenter,
			}),
		),
		widget.ProgressBarOpts.Images(
			// Set the track images (Idle, Hover, Disabled).
			&widget.ProgressBarImage{
				Idle:  image.NewNineSliceColor(color.NRGBA{100, 100, 100, 255}),
				Hover: image.NewNineSliceColor(color.NRGBA{100, 100, 100, 255}),
			},
			// Set the progress images (Idle, Hover, Disabled).
			&widget.ProgressBarImage{
				Idle:  image.NewNineSliceColor(color.NRGBA{0, 255, 0, 255}),
				Hover: image.NewNineSliceColor(color.NRGBA{0, 255, 0, 255}),
			},
		),
		// Set the min, max, and current values.
		widget.ProgressBarOpts.Values(0, 10, 4),
		// Set how much of the track is displayed when the bar is overlayed.
		widget.ProgressBarOpts.TrackPadding(&widget.Insets{
			Left:  2,
			Right: 2,
		}),
	)

	// The bars below show a label over them, in this face and color.
	face := loadFont(14)
	label := func(f func(p *widget.ProgressBar) string) []widget.ProgressBarOpt {
		return []widget.ProgressBarOpt{
			widget.ProgressBarOpts.Label(f),
			widget.ProgressBarOpts.LabelFace(&face),
			widget.ProgressBarOpts.LabelColor(color.White),
		}
	}
	fill := func(c color.Color) *widget.ProgressBarImage {
		return &widget.ProgressBarImage{Idle: image.NewNineSliceColor(c)}
	}
	track := widget.ProgressBarOpts.Images(fill(color.NRGBA{60, 60, 60, 255}), fill(color.NRGBA{0, 120, 255, 255}))
	size := widget.ProgressBarOpts.WidgetOpts(widget.Opts.MinSize(200, 20))

	// Lines under the bars show the last three things their events told,
	// the newest first.
	told := widget.NewText(widget.TextOpts.Text("The bars' events show here", &face, color.White),
		widget.TextOpts.WidgetOpts(widget.Opts.MinSize(300, 60)))
	var events []string
	tell := func(s string) {
		events = append([]string{s}, events[:min(len(events), 2)]...)
		told.SetLabel(strings.Join(events, "\n"))
	}

	// An XP bar: its levels start at these values, and it shows the progress
	// through the current one, telling as another is reached.
	xp := widget.NewProgressBar(append(label(func(p *widget.ProgressBar) string {
		return "Level " + strconv.Itoa(p.Level()+1) + "  " + widget.ProgressBarFraction(p)
	}), size, track,
		widget.ProgressBarOpts.Levels(0, 100, 250, 500, 1000),
		widget.ProgressBarOpts.LevelChangedHandler(func(args *widget.ProgressBarLevelChangedEventArgs) {
			tell("XP: level " + strconv.Itoa(args.Level+1))
		}),
	)...)

	// A health bar: all of it red at 25 or under, yellow at 50 or under,
	// green above, telling as it empties and as it is full again; its label
	// at its end.
	health := widget.NewProgressBar(append(label(widget.ProgressBarPercent), size,
		widget.ProgressBarOpts.LabelOpts(widget.TextOpts.Position(widget.TextPositionEnd, widget.TextPositionCenter),
			widget.TextOpts.Padding(&widget.Insets{Right: 6})),
		widget.ProgressBarOpts.EmptiedHandler(func(*widget.ProgressBarEmptiedEventArgs) { tell("Health: empty") }),
		widget.ProgressBarOpts.FilledHandler(func(*widget.ProgressBarFilledEventArgs) { tell("Health: full again") }),
		widget.ProgressBarOpts.Images(fill(color.NRGBA{60, 60, 60, 255}), fill(color.NRGBA{40, 180, 60, 255})),
		widget.ProgressBarOpts.Values(0, 100, 100),
		widget.ProgressBarOpts.Zones(
			widget.ProgressBarZone{Until: 25, Fill: fill(color.NRGBA{200, 40, 40, 255})},
			widget.ProgressBarZone{Until: 50, Fill: fill(color.NRGBA{220, 180, 0, 255})},
		),
		widget.ProgressBarOpts.FillByZone(),
	)...)

	// A gauge: each zone in its own color, its red zone at the end, with
	// marks at each quarter, light once reached, telling as it passes each
	// and as it is full.
	gauge := widget.NewProgressBar(size,
		widget.ProgressBarOpts.MarkPassedHandler(func(args *widget.ProgressBarMarkPassedEventArgs) {
			if args.Reached {
				tell("Gauge: passed " + strconv.Itoa(args.Mark))
			}
		}),
		widget.ProgressBarOpts.FilledHandler(func(*widget.ProgressBarFilledEventArgs) { tell("Gauge: full") }),
		widget.ProgressBarOpts.Images(fill(color.NRGBA{60, 60, 60, 255}), fill(color.NRGBA{200, 40, 40, 255})),
		widget.ProgressBarOpts.Values(0, 100, 0),
		widget.ProgressBarOpts.Zones(
			widget.ProgressBarZone{Until: 70, Fill: fill(color.NRGBA{40, 180, 60, 255})},
			widget.ProgressBarZone{Until: 90, Fill: fill(color.NRGBA{220, 180, 0, 255})},
		),
		widget.ProgressBarOpts.Marks(25, 50, 75),
		widget.ProgressBarOpts.MarkImage(&widget.ProgressBarMarkImage{
			Pending: image.NewNineSliceColor(color.NRGBA{120, 120, 120, 255}),
			Reached: image.NewNineSliceColor(color.White),
		}),
	)

	/*
		To update a progress bar programmatically you can use
		hProgressbar.SetCurrent(value)
		hProgressbar.GetCurrent()
		hProgressbar.Min = 5
		hProgressbar.Max = 10
	*/
	// Add the progress bars as a child of their container.
	progressBarsContainer.AddChild(hProgressbar)
	progressBarsContainer.AddChild(vProgressbar)
	progressBarsContainer.AddChild(xp)
	progressBarsContainer.AddChild(health)
	progressBarsContainer.AddChild(gauge)
	progressBarsContainer.AddChild(told)
	// Add the progress bars container as a child of the root container.
	rootContainer.AddChild(progressBarsContainer)

	// construct the UI
	ui := ebitenui.UI{
		KeyFocus:     true,
		ManageCursor: true,
		Container:    rootContainer,
	}

	// Ebiten setup
	ebiten.SetWindowSize(400, 520)
	ebiten.SetWindowTitle("Ebiten UI - ProgressBar")

	game := game{
		ui: &ui,
		xp: xp, health: health, gauge: gauge,
	}

	// run Ebiten main loop
	err := ebiten.RunGame(&game)
	if err != nil {
		log.Println(err)
	}
}

// Layout implements Game.
func (g *game) Layout(outsideWidth int, outsideHeight int) (int, int) {
	return outsideWidth, outsideHeight
}

// Update implements Game.
func (g *game) Update() error {
	// Move the demo's bars a step every tenth of a second: XP gained, health
	// lost and back, the gauge rising and starting over.
	g.updates++
	if g.updates%(ebiten.TPS()/10) == 0 {
		g.xp.SetCurrent(g.xp.GetCurrent() + 7)
		if !g.health.SetCurrent(g.health.GetCurrent() - 1) {
			g.health.SetCurrent(g.health.Max)
		}
		if !g.gauge.SetCurrent(g.gauge.GetCurrent() + 1) {
			g.gauge.SetCurrent(g.gauge.Min)
		}
	}
	// update the UI
	g.ui.Update()
	return nil
}

// loadFont loads the Go font at size.
func loadFont(size float64) text.Face {
	s, err := text.NewGoTextFaceSource(bytes.NewReader(goregular.TTF))
	if err != nil {
		log.Fatal(err)
	}
	return &text.GoTextFace{Source: s, Size: size}
}

// Draw implements Ebiten's Draw method.
func (g *game) Draw(screen *ebiten.Image) {
	// draw the UI onto the screen
	g.ui.Draw(screen)
}
