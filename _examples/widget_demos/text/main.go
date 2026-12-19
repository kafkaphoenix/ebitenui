package main

import (
	"bytes"
	"fmt"
	"image/color"
	"log"
	"time"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/themes"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"golang.org/x/image/font/gofont/goregular"
)

// Game object used by ebiten: the UI, and the text cache tab's timing of
// it.
type game struct {
	ui     *ebitenui.UI
	timing *widget.Text
	spent  time.Duration
	frames int
}

// Texts, a tab each. Labels: texts and labels, enabled and disabled, a
// colored word and a link the game is told of, clicked or reached by Tab
// or a gamepad and followed by Enter or Activate, a padded and shadowed text
// on a bright panel, and a text too long for its room cut with "…" or
// scrolling as a marquee. Text cache: three hundred texts drawn glyph by
// glyph or, with the checkbox ticked, each from an image of itself
// (UI.TextCache), and how long the interface takes to draw.
func main() {
	g := &game{}
	face, _ := loadFont(20)

	tabs := widget.NewTabBook(
		widget.TabBookOpts.Tabs(page("Labels", labelsPage(&face)), page("Text cache", cachePage(g))),
		widget.TabBookOpts.ContainerOpts(widget.ContainerOpts.WidgetOpts(widget.Opts.LayoutData(widget.AnchorLayoutData{
			StretchHorizontal: true, StretchVertical: true,
		}))),
	)
	root := widget.NewContainer(
		widget.ContainerOpts.BackgroundImage(image.NewNineSliceColor(color.NRGBA{0x13, 0x1a, 0x22, 0xff})),
		widget.ContainerOpts.Layout(widget.NewAnchorLayout()),
	)
	root.AddChild(tabs)

	// construct the UI, its tabs and the cache tab's texts in the theme's look
	g.ui = &ebitenui.UI{
		KeyFocus:     true,
		GamepadFocus: true,
		ManageCursor: true,
		Container:    root,
		PrimaryTheme: themes.GetBasicDarkTheme(),
	}

	// Ebiten setup
	ebiten.SetWindowSize(1000, 720)
	ebiten.SetWindowTitle("Ebiten UI - Text")

	// run Ebiten main loop
	if err := ebiten.RunGame(g); err != nil {
		log.Println(err)
	}
}

// page is a tab labeled label showing contents, stretched over it.
func page(label string, contents *widget.Container) *widget.TabBookTab {
	tab := widget.NewTabBookTab(widget.TabBookTabOpts.Label(label),
		widget.TabBookTabOpts.ContainerOpts(widget.ContainerOpts.Layout(widget.NewAnchorLayout())))
	contents.GetWidget().LayoutData = widget.AnchorLayoutData{StretchHorizontal: true, StretchVertical: true}
	tab.AddChild(contents)
	return tab
}

// labelsPage shows texts and labels in face.
func labelsPage(face *text.Face) *widget.Container {
	rootContainer := widget.NewContainer(
		// the container lays its children out one under the other
		widget.ContainerOpts.Layout(widget.NewRowLayout(
			widget.RowLayoutOpts.Direction(widget.DirectionVertical),
			widget.RowLayoutOpts.Padding(widget.NewInsetsSimple(20)),
			widget.RowLayoutOpts.Spacing(20),
		)),
	)

	/**
	There are two ways to create a label within ebitenui.
	1) widget.NewText - This is a simple method to create a text label.
	   You will want to use this one unless you have a need to provide a
		 separate Disabled color for the text label you're displaying.

	2) widget.NewLabel - This is a more complex method to create a text label that can be disabled.
		You will want to use this one when you want to be able to provide a separate
		Disabled color for the text label you're displaying

	*/

	label1 := widget.NewText(
		widget.TextOpts.Text("Label 1 (NewText)", face, color.White),
		widget.TextOpts.Position(widget.TextPositionCenter, widget.TextPositionCenter),
		widget.TextOpts.WidgetOpts(
			widget.Opts.LayoutData(widget.RowLayoutData{
				Position: widget.RowLayoutPositionCenter,
			}),
		),
	)
	//Set the widget as Disabled. This does not affect NewText
	label1.GetWidget().Disabled = true
	// Add the first Text as a child of the container
	rootContainer.AddChild(label1)

	label := func(s string) *widget.Label {
		return widget.NewLabel(
			widget.LabelOpts.Text(s, face, &widget.LabelColor{
				Idle:     color.White,
				Disabled: color.NRGBA{100, 100, 100, 255},
			}),
			widget.LabelOpts.TextOpts(
				widget.TextOpts.Position(widget.TextPositionCenter, widget.TextPositionCenter),
				widget.TextOpts.WidgetOpts(
					widget.Opts.LayoutData(widget.RowLayoutData{
						Position: widget.RowLayoutPositionCenter,
					}),
				),
			),
		)
	}
	rootContainer.AddChild(label("Label 2 (NewLabel - Enabled)"))
	label3 := label("Label 3 (NewLabel - Disabled)")
	rootContainer.AddChild(label3)
	// Set this label as disabled and tells it to use the
	// Disabled color.
	label3.GetWidget().Disabled = true

	// BBCode colors a word and makes a link, as a game's dialogue might;
	// a click on the link, or Enter or a gamepad's Activate on it once Tab
	// or the gamepad reach it, is told to the game, here shown under it.
	center := widget.TextOpts.WidgetOpts(widget.Opts.LayoutData(widget.RowLayoutData{
		Position: widget.RowLayoutPositionCenter,
	}))
	opened := widget.NewText(widget.TextOpts.Text("", face, color.White), center)
	rootContainer.AddChild(widget.NewText(
		widget.TextOpts.Text("Ask about the [color=#ffcc44]relic[/color] or read the [link=codex]codex[/link].", face, color.White),
		widget.TextOpts.ProcessBBCode(true),
		widget.TextOpts.LinkClickedHandler(func(args *widget.LinkEventArgs) {
			opened.SetLabel("The " + args.ID + " opens.")
		}),
		center,
	), opened)

	// A shadow keeps a text readable over a bright or busy picture, and
	// padding gives it room from the panel's edges.
	panel := widget.NewContainer(
		widget.ContainerOpts.BackgroundImage(image.NewNineSliceColor(color.NRGBA{210, 180, 120, 255})),
		widget.ContainerOpts.Layout(widget.NewAnchorLayout()),
		widget.ContainerOpts.WidgetOpts(widget.Opts.LayoutData(widget.RowLayoutData{
			Position: widget.RowLayoutPositionCenter,
		})),
	)
	panel.AddChild(widget.NewText(
		widget.TextOpts.Text("A title over a bright panel", face, color.White),
		widget.TextOpts.Shadow(color.Black, 2, 2),
		widget.TextOpts.Padding(&widget.Insets{Left: 24, Right: 24, Top: 10, Bottom: 10}),
	))
	rootContainer.AddChild(panel)

	// A text too long for its room, here at most 200 pixels wide, can end
	// where it fits with "…", showing whole in a tooltip while hovered...
	long := "A title far too long for the room it has"
	rootContainer.AddChild(widget.NewText(
		widget.TextOpts.Text(long, face, color.White),
		widget.TextOpts.Overflow(widget.TextOverflowEllipsis),
		widget.TextOpts.WidgetOpts(widget.Opts.LayoutData(widget.RowLayoutData{
			Position: widget.RowLayoutPositionCenter,
			MaxWidth: 200,
		})),
	))
	// ...or scroll to its end and back, waiting at each, while it shows
	// and the game's window has the focus.
	rootContainer.AddChild(widget.NewText(
		widget.TextOpts.Text(long, face, color.White),
		widget.TextOpts.Overflow(widget.TextOverflowMarquee),
		widget.TextOpts.Marquee(40, time.Second),
		widget.TextOpts.WidgetOpts(widget.Opts.LayoutData(widget.RowLayoutData{
			Position: widget.RowLayoutPositionCenter,
			MaxWidth: 200,
		})),
	))
	return rootContainer
}

// cachePage shows three hundred texts, the checkbox that switches g's UI's
// text cache, and the timing of its draw.
func cachePage(g *game) *widget.Container {
	root := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout(
		widget.RowLayoutOpts.Direction(widget.DirectionVertical),
		widget.RowLayoutOpts.Padding(widget.NewInsetsSimple(16)),
		widget.RowLayoutOpts.Spacing(12))))

	g.timing = widget.NewText(widget.TextOpts.TextLabel("Drawing..."))
	root.AddChild(widget.NewCheckbox(
		widget.CheckboxOpts.TextLabel("Draw each text from an image of itself"),
		widget.CheckboxOpts.StateChangedHandler(func(args *widget.CheckboxChangedEventArgs) {
			g.ui.TextCache = args.State == widget.Checked
		}),
	))
	root.AddChild(g.timing)

	grid := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewGridLayout(
		widget.GridLayoutOpts.Columns(6),
		widget.GridLayoutOpts.Spacing(12, 4))))
	for i := range 300 {
		grid.AddChild(widget.NewText(widget.TextOpts.TextLabel(fmt.Sprintf("Text number %d", i))))
	}
	root.AddChild(grid)
	return root
}

// Layout implements Game.
func (g *game) Layout(outsideWidth int, outsideHeight int) (int, int) {
	return outsideWidth, outsideHeight
}

// Update implements Game.
func (g *game) Update() error {
	// update the UI
	g.ui.Update()
	return nil
}

// Draw draws the UI, timing it and showing the average every second.
func (g *game) Draw(screen *ebiten.Image) {
	start := time.Now()
	g.ui.Draw(screen)
	g.spent += time.Since(start)
	if g.frames++; g.frames == 60 {
		g.timing.SetLabel(fmt.Sprintf("The interface takes %.0f µs to draw", float64(g.spent.Microseconds())/60))
		g.spent, g.frames = 0, 0
	}
}

func loadFont(size float64) (text.Face, error) {
	s, err := text.NewGoTextFaceSource(bytes.NewReader(goregular.TTF))
	if err != nil {
		log.Fatal(err)
		return nil, err
	}

	return &text.GoTextFace{
		Source: s,
		Size:   size,
	}, nil
}
