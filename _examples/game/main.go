// Copyright 2018 The Ebiten Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//	http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
//
// This file was modified from the example found: https://github.com/hajimehoshi/ebiten/blob/main/examples/tiles/main.go with permission from the author
package main

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	_ "image/png"
	"log"
	"time"

	"github.com/ebitenui/ebitenui"
	eimage "github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/themes"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/examples/resources/images"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

const (
	screenWidth  = 480
	screenHeight = 480
	tileSize     = 16
	tileMapWidth = 15

	tps        = 60 // Ebitengine's updates a second
	healthMax  = 10
	healthLow  = 4  // under it health is low: a notice, the bar red
	drainEvery = 90 // updates a point of health lasts
	rested     = 3  // the points a rest gives back
	daySeconds = 20 // a day's length, its bar a step a second
)

func main() {
	g := &Game{}
	g.ui = g.newHUD()

	ebiten.SetWindowSize(screenWidth, screenHeight)
	ebiten.SetWindowTitle("Game Demo")
	if err := ebiten.RunGame(g); err != nil {
		log.Fatal(err)
	}
}

// Game draws its world, a tile map, under a HUD that a player works with
// the mouse, a finger, the keys or a gamepad: a health bar that drains,
// red when low, telling as it gets low and empties; a day bar that fills,
// a step a second, and starts over; a prompt to rest, by its key, its
// gamepad button, a click or a tap; notices of what happens, and of the
// tile clicked or tapped where no HUD is; and a pause menu, opened by Back
// (Escape or a gamepad's right face button) or the Pause button, where
// Back resumes. The game's logic waits while it is paused.
type Game struct {
	world *ebiten.Image // the tile map, drawn once: it never changes

	ui          *ebitenui.UI
	health, day *widget.ProgressBar
	rest        *widget.Prompt
	notices     *widget.Notifications
	pauseMenu   *widget.Dialog
	paused      bool
	quit        bool
	ticks       int // updates played, those paused not counted
	days        int // days past
	touches     []ebiten.TouchID
}

func (g *Game) Update() error {
	if g.quit {
		return ebiten.Termination
	}
	// Ensure that the UI is updated to receive events
	g.ui.Update()
	if g.paused {
		return nil
	}

	g.ticks++
	if g.ticks%drainEvery == 0 {
		g.health.SetCurrent(g.health.GetCurrent() - 1)
	}
	if g.ticks%tps == 0 { // a second played: the day goes on, or starts over once full
		next := g.day.GetCurrent() + 1
		if next > g.day.Max {
			next = 0
		}
		g.day.SetCurrent(next)
	}
	g.lookAtTheMap()
	return nil
}

// lookAtTheMap tells of the tile clicked or tapped where no HUD is: a
// click on the HUD is the HUD's (ebitenui.UI.Hovered).
func (g *Game) lookAtTheMap() {
	var at image.Point
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		at = image.Pt(ebiten.CursorPosition())
	} else {
		g.touches = inpututil.AppendJustPressedTouchIDs(g.touches[:0])
		if len(g.touches) == 0 {
			return
		}
		at = image.Pt(ebiten.TouchPosition(g.touches[0]))
	}
	if g.ui.Hovered() {
		return
	}
	g.notices.PushText(fmt.Sprintf("Tile %d, %d", at.X/(tileSize*2), at.Y/(tileSize*2)))
}

func (g *Game) Draw(screen *ebiten.Image) {
	if g.world == nil {
		g.world = drawWorld()
	}
	screen.DrawImage(g.world, nil)
	// Ensure ui.Draw is called after the game world is drawn
	g.ui.Draw(screen)
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return outsideWidth, outsideHeight
}

// newHUD builds the HUD in the basic dark theme: the bars at the top left,
// the Pause button at the top right, the notices in the middle and the
// prompt at the bottom.
func (g *Game) newHUD() *ebitenui.UI {
	theme := themes.GetBasicDarkTheme()
	panel := theme.PanelTheme.BackgroundImage
	at := func(h, v widget.Anchor) widget.Opt {
		return widget.Opts.LayoutData(widget.AnchorLayoutData{HorizontalPosition: h, VerticalPosition: v})
	}

	fill := func(r, g, b uint8) *widget.ProgressBarImage {
		return &widget.ProgressBarImage{Idle: eimage.NewNineSliceColor(color.NRGBA{R: r, G: g, B: b, A: 255})}
	}
	// Each bar's label is worked out only as its value changes.
	bar := func(label func(*widget.ProgressBar) string, opts ...widget.ProgressBarOpt) *widget.ProgressBar {
		return widget.NewProgressBar(append(opts, widget.ProgressBarOpts.Label(label),
			widget.ProgressBarOpts.WidgetOpts(widget.Opts.MinSize(220, 22)))...)
	}
	g.health = bar(func(p *widget.ProgressBar) string { return fmt.Sprintf("Health %d/%d", p.GetCurrent(), p.Max) },
		widget.ProgressBarOpts.Values(0, healthMax, healthMax),
		// The label at the bar's end, clear of the mark
		widget.ProgressBarOpts.LabelOpts(widget.TextOpts.Position(widget.TextPositionEnd, widget.TextPositionCenter),
			widget.TextOpts.Padding(&widget.Insets{Right: 6})),
		widget.ProgressBarOpts.FillImage(fill(60, 150, 70)),
		// The whole bar red under the mark
		widget.ProgressBarOpts.Zones(widget.ProgressBarZone{Until: healthLow - 1, Fill: fill(190, 50, 50)}),
		widget.ProgressBarOpts.FillByZone(),
		widget.ProgressBarOpts.Marks(healthLow),
		widget.ProgressBarOpts.MarkPassedHandler(func(a *widget.ProgressBarMarkPassedEventArgs) {
			if !a.Reached { // gone under it
				g.notices.PushText("Health low: rest")
			}
		}),
		widget.ProgressBarOpts.EmptiedHandler(func(*widget.ProgressBarEmptiedEventArgs) {
			g.notices.PushText("You fainted, and woke up rested")
			g.health.SetCurrent(healthMax)
		}),
	)
	g.day = bar(func(*widget.ProgressBar) string { return fmt.Sprintf("Day %d", g.days+1) },
		widget.ProgressBarOpts.Values(0, daySeconds, 0),
		widget.ProgressBarOpts.FillImage(fill(170, 130, 40)),
		widget.ProgressBarOpts.FilledHandler(func(*widget.ProgressBarFilledEventArgs) {
			g.days++
			g.notices.PushText(fmt.Sprintf("Day %d begins", g.days+1))
		}),
	)
	bars := widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewRowLayout(
			widget.RowLayoutOpts.Direction(widget.DirectionVertical), widget.RowLayoutOpts.Spacing(6))),
		widget.ContainerOpts.WidgetOpts(at(widget.AnchorStart, widget.AnchorStart)),
	)
	bars.AddChild(g.health, g.day)

	pause := widget.NewButton(
		widget.ButtonOpts.TextLabel("Pause"),
		widget.ButtonOpts.TextPadding(widget.NewInsetsSimple(8)),
		widget.ButtonOpts.ClickedHandler(func(*widget.ButtonClickedEventArgs) { g.pause() }),
		widget.ButtonOpts.WidgetOpts(at(widget.AnchorEnd, widget.AnchorStart)),
	)

	// The prompt rests by its key, its gamepad button, a click or a tap
	g.rest = widget.NewPrompt(
		widget.PromptOpts.Text("Rest"),
		widget.PromptOpts.Key(ebiten.KeyR, "R"),
		widget.PromptOpts.Button(ebiten.StandardGamepadButtonRightLeft, "X"),
		widget.PromptOpts.ActivatedHandler(func(*widget.PromptActivatedEventArgs) {
			g.health.SetCurrent(g.health.GetCurrent() + rested)
		}),
		widget.PromptOpts.Params(&widget.PromptParams{
			Background: panel,
			Padding:    &widget.Insets{Left: 12, Right: 12, Top: 6, Bottom: 6},
		}),
		widget.PromptOpts.WidgetOpts(at(widget.AnchorCenter, widget.AnchorEnd)),
	)

	// Notices time out on their own: a dismissible one would take Back
	// before the pause menu.
	g.notices = widget.NewNotifications(
		widget.NotificationsOpts.Limit(3),
		widget.NotificationsOpts.Spacing(6),
		widget.NotificationsOpts.ToastOpts(
			widget.ToastOpts.Duration(3*time.Second),
			widget.ToastOpts.Fade(200*time.Millisecond),
			widget.ToastOpts.Padding(widget.NewInsetsSimple(8)),
			widget.ToastOpts.TextOpts(widget.TextOpts.Text("", theme.DefaultFace, color.White)),
			widget.ToastOpts.ContainerOpts(widget.ContainerOpts.BackgroundImage(panel)),
		),
		widget.NotificationsOpts.ContainerOpts(widget.ContainerOpts.WidgetOpts(at(widget.AnchorCenter, widget.AnchorCenter))),
	)

	root := widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewAnchorLayout(widget.AnchorLayoutOpts.Padding(widget.NewInsetsSimple(8)))),
	)
	root.AddChild(bars, pause, g.notices, g.rest)

	// The pause menu, opened again each pause; Resume takes the focus as
	// it opens, for the keys and the gamepads, and Back resumes
	g.pauseMenu = widget.NewDialog(
		widget.DialogOpts.Title("Paused"),
		widget.DialogOpts.Choices("Resume", "Quit"),
		widget.DialogOpts.BackChoice(0),
		widget.DialogOpts.FocusChoice(0),
		widget.DialogOpts.ChoiceHandler(func(a *widget.DialogChoiceEventArgs) {
			g.quit = a.Choice == 1
			g.paused = false
			g.rest.GetWidget().Disabled = false
		}),
	)

	return &ebitenui.UI{
		Container:    root,
		PrimaryTheme: theme,
		KeyFocus:     true,
		GamepadFocus: true,
		ManageCursor: true,
		BackHandler:  g.pause, // Back with nothing else taking it
	}
}

// pause stops the game under the pause menu.
func (g *Game) pause() {
	if g.paused {
		return
	}
	g.paused = true
	g.rest.GetWidget().Disabled = true
	g.ui.AddWindow(g.pauseMenu.Window()) // in the middle of the screen
}

// drawWorld draws the tile map, its layers in order, at twice the tiles'
// size.
func drawWorld() *ebiten.Image {
	tiles := getTileImage()
	perRow := tiles.Bounds().Dx() / tileSize
	world := ebiten.NewImage(screenWidth, screenHeight)
	op := &ebiten.DrawImageOptions{}
	for _, l := range getLayers() {
		for i, t := range l {
			op.GeoM.Reset()
			op.GeoM.Translate(float64((i%tileMapWidth)*tileSize), float64((i/tileMapWidth)*tileSize))
			op.GeoM.Scale(2, 2)
			sx, sy := (t%perRow)*tileSize, (t/perRow)*tileSize
			world.DrawImage(tiles.SubImage(image.Rect(sx, sy, sx+tileSize, sy+tileSize)).(*ebiten.Image), op)
		}
	}
	return world
}

func getTileImage() *ebiten.Image {
	// Decode an image from the image file's byte slice.
	img, _, err := image.Decode(bytes.NewReader(images.Tiles_png))
	if err != nil {
		log.Fatal(err)
	}
	return ebiten.NewImageFromImage(img)
}

func getLayers() [][]int {
	return [][]int{
		{
			243, 243, 243, 243, 243, 243, 243, 243, 243, 243, 243, 243, 243, 243, 243,
			243, 243, 243, 243, 243, 243, 243, 243, 243, 243, 243, 243, 243, 243, 243,
			243, 243, 243, 243, 243, 243, 243, 243, 243, 243, 243, 243, 243, 243, 243,
			243, 218, 243, 243, 243, 243, 243, 243, 243, 243, 243, 218, 243, 244, 243,
			243, 243, 243, 243, 243, 243, 243, 243, 243, 243, 243, 243, 243, 243, 243,

			243, 243, 243, 243, 243, 243, 243, 243, 243, 243, 243, 243, 243, 243, 243,
			243, 243, 243, 243, 243, 243, 243, 243, 243, 243, 243, 243, 243, 243, 243,
			243, 243, 244, 243, 243, 243, 243, 243, 243, 243, 243, 243, 243, 243, 243,
			243, 243, 243, 243, 243, 243, 243, 243, 243, 219, 243, 243, 243, 219, 243,
			243, 243, 243, 243, 243, 243, 243, 243, 243, 243, 243, 243, 243, 243, 243,

			243, 243, 243, 243, 243, 243, 243, 243, 243, 243, 243, 243, 243, 243, 243,
			243, 243, 243, 243, 243, 243, 243, 243, 243, 243, 243, 243, 243, 243, 243,
			243, 243, 243, 243, 243, 243, 243, 243, 243, 243, 243, 243, 243, 243, 243,
			243, 218, 243, 243, 243, 243, 243, 243, 243, 243, 243, 244, 243, 243, 243,
			243, 243, 243, 243, 243, 243, 243, 243, 243, 243, 243, 243, 243, 243, 243,
		},
		{
			0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
			0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0,
			0, 0, 0, 0, 0, 26, 27, 28, 29, 30, 31, 0, 0, 0, 0,
			0, 0, 0, 0, 0, 51, 52, 53, 54, 55, 56, 0, 0, 0, 0,
			0, 0, 0, 0, 0, 76, 77, 78, 79, 80, 81, 0, 0, 0, 0,
			0, 0, 0, 0, 0, 101, 102, 103, 104, 105, 106, 0, 0, 0, 0,

			0, 0, 0, 0, 0, 126, 127, 128, 129, 130, 131, 0, 0, 0, 0,
			0, 0, 0, 0, 0, 303, 303, 245, 242, 303, 303, 0, 0, 0, 0,
			0, 0, 0, 0, 0, 0, 0, 245, 242, 0, 0, 0, 0, 0, 0,
			0, 0, 0, 0, 0, 0, 0, 245, 242, 0, 0, 0, 0, 0, 0,
			0, 0, 0, 0, 0, 0, 0, 245, 242, 0, 0, 0, 0, 0, 0,

			0, 0, 0, 0, 0, 0, 0, 245, 242, 0, 0, 0, 0, 0, 0,
			0, 0, 0, 0, 0, 0, 0, 245, 242, 0, 0, 0, 0, 0, 0,
			0, 0, 0, 0, 0, 0, 0, 245, 242, 0, 0, 0, 0, 0, 0,
			0, 0, 0, 0, 0, 0, 0, 245, 242, 0, 0, 0, 0, 0, 0,
		},
	}
}
