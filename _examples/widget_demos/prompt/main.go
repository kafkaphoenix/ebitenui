package main

import (
	"log"
	"strconv"
	"time"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/input"
	"github.com/ebitenui/ebitenui/themes"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
)

// Prompts at the bottom of the screen, as a game shows over its world:
// each shows its key while the player uses the keyboard and its gamepad
// button once they use a gamepad. Hold F, or X on a gamepad, or the mouse
// or a finger on it, to pay respects, the ring filling as it is held;
// press E, or A, or click or tap it, to speak, after which it reads
// Speak again. Trade, T or Y, shows in its disabled colors and takes
// nothing until spoken. R, or LB, binds paying respects to G and B and
// back, as a game's controls are bound anew. The one at the top shows on
// a background, as in a hint bar. The line under what was done follows
// the device in hand and the gamepads connected, told by the UI's
// DeviceHandler and GamepadsHandler. At the left, two columns of prompts,
// the first of each holding: without RingRoom the other's text starts
// nearer its cap; with it, both line up.
func main() {
	theme := themes.GetBasicDarkTheme()
	root := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewAnchorLayout()))

	middle := widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewRowLayout(
			widget.RowLayoutOpts.Direction(widget.DirectionVertical), widget.RowLayoutOpts.Spacing(10))),
		widget.ContainerOpts.WidgetOpts(widget.Opts.LayoutData(widget.AnchorLayoutData{
			HorizontalPosition: widget.AnchorCenter, VerticalPosition: widget.AnchorCenter,
		})),
	)
	centered := widget.TextOpts.WidgetOpts(widget.Opts.LayoutData(widget.RowLayoutData{Position: widget.RowLayoutPositionCenter}))
	said := widget.NewText(widget.TextOpts.TextLabel("Nothing yet"), centered)
	respects, words := 0, 0

	trade := widget.NewPrompt(
		widget.PromptOpts.Text("Trade"),
		widget.PromptOpts.Key(ebiten.KeyT, ""),
		widget.PromptOpts.Button(ebiten.StandardGamepadButtonRightTop, "Y"),
		widget.PromptOpts.ActivatedHandler(func(*widget.PromptActivatedEventArgs) {
			said.Label = "Traded"
		}),
	)
	trade.GetWidget().Disabled = true // until spoken: in its theme's disabled colors

	prompts := widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewRowLayout(widget.RowLayoutOpts.Spacing(40))),
		widget.ContainerOpts.WidgetOpts(widget.Opts.LayoutData(widget.AnchorLayoutData{
			HorizontalPosition: widget.AnchorCenter, VerticalPosition: widget.AnchorEnd,
			Padding: widget.NewInsetsSimple(30),
		})),
	)
	pay := widget.NewPrompt(
		widget.PromptOpts.Text("Pay respects"),
		widget.PromptOpts.Key(ebiten.KeyF, ""),
		widget.PromptOpts.Button(ebiten.StandardGamepadButtonRightLeft, "X"),
		widget.PromptOpts.Hold(time.Second),
		widget.PromptOpts.ActivatedHandler(func(*widget.PromptActivatedEventArgs) {
			respects++
			said.Label = "Respects paid: " + strconv.Itoa(respects)
		}),
	)
	prompts.AddChild(
		pay,
		widget.NewPrompt(
			widget.PromptOpts.Text("Speak"),
			widget.PromptOpts.Key(ebiten.KeyE, ""),
			widget.PromptOpts.Button(ebiten.StandardGamepadButtonRightBottom, "A"),
			widget.PromptOpts.ActivatedHandler(func(a *widget.PromptActivatedEventArgs) {
				words++
				said.Label = "Spoken: " + strconv.Itoa(words)
				trade.GetWidget().Disabled = false
				if words == 1 {
					a.Prompt.SetText("Speak again")
					root.RequestRelayout() // its row laid out for the longer text
				}
			}),
		),
		trade,
	)

	onG := false
	rebind := widget.NewPrompt(
		widget.PromptOpts.Text("Bind respects to G"),
		widget.PromptOpts.Key(ebiten.KeyR, ""),
		widget.PromptOpts.Button(ebiten.StandardGamepadButtonFrontTopLeft, "LB"),
		widget.PromptOpts.ActivatedHandler(func(a *widget.PromptActivatedEventArgs) {
			onG = !onG
			if onG {
				pay.SetKey(ebiten.KeyG, "")
				pay.SetButton(ebiten.StandardGamepadButtonRightRight, "B")
				a.Prompt.SetText("Bind respects to F")
				return
			}
			pay.SetKey(ebiten.KeyF, "")
			pay.SetButton(ebiten.StandardGamepadButtonRightLeft, "X")
			a.Prompt.SetText("Bind respects to G")
		}),
		widget.PromptOpts.WidgetOpts(widget.Opts.LayoutData(widget.AnchorLayoutData{
			HorizontalPosition: widget.AnchorEnd, VerticalPosition: widget.AnchorCenter,
			Padding: &widget.Insets{Right: 20, Top: 170},
		})),
	)

	hint := widget.NewPrompt(
		widget.PromptOpts.Text("Menu"),
		widget.PromptOpts.Key(ebiten.KeyEscape, "Esc"),
		widget.PromptOpts.Button(ebiten.StandardGamepadButtonCenterRight, "Start"),
		widget.PromptOpts.ActivatedHandler(func(*widget.PromptActivatedEventArgs) {
			said.Label = "Menu opened"
		}),
		widget.PromptOpts.Params(&widget.PromptParams{
			Background: theme.PanelTheme.BackgroundImage,
			Padding:    &widget.Insets{Left: 12, Right: 12, Top: 6, Bottom: 6},
		}),
		widget.PromptOpts.WidgetOpts(widget.Opts.LayoutData(widget.AnchorLayoutData{
			HorizontalPosition: widget.AnchorEnd, VerticalPosition: widget.AnchorStart,
			Padding: widget.NewInsetsSimple(20),
		})),
	)

	device := widget.NewText(widget.TextOpts.TextLabel("On the keyboard and mouse"), centered)
	middle.AddChild(said, device)
	pads := 0
	onDevice := func(d input.Device) {
		on := "On the keyboard and mouse"
		if d == input.DeviceGamepad {
			on = "On a gamepad"
		}
		device.Label = on + ", " + strconv.Itoa(pads) + " gamepads connected"
	}

	column := func(title string, room bool) *widget.Container {
		c := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout(
			widget.RowLayoutOpts.Direction(widget.DirectionVertical), widget.RowLayoutOpts.Spacing(10))))
		look := &widget.PromptParams{RingRoom: &room}
		c.AddChild(
			widget.NewText(widget.TextOpts.TextLabel(title)),
			widget.NewPrompt(widget.PromptOpts.Text("Open"), widget.PromptOpts.Key(ebiten.KeyO, ""),
				widget.PromptOpts.Hold(time.Second), widget.PromptOpts.Params(look)),
			widget.NewPrompt(widget.PromptOpts.Text("Close"), widget.PromptOpts.Key(ebiten.KeyC, ""), widget.PromptOpts.Params(look)),
		)
		return c
	}
	aligned := widget.NewContainer(
		widget.ContainerOpts.Layout(widget.NewRowLayout(widget.RowLayoutOpts.Spacing(30))),
		widget.ContainerOpts.WidgetOpts(widget.Opts.LayoutData(widget.AnchorLayoutData{
			HorizontalPosition: widget.AnchorStart, VerticalPosition: widget.AnchorStart,
			Padding: widget.NewInsetsSimple(20),
		})),
	)
	aligned.AddChild(column("RingRoom off", false), column("RingRoom on", true))

	root.AddChild(middle, prompts, hint, aligned, rebind)

	ui := &ebitenui.UI{Container: root, PrimaryTheme: theme, KeyFocus: true}
	ui.DeviceHandler = onDevice
	ui.GamepadsHandler = func(n int, _ bool) {
		pads = n
		onDevice(ui.Input().LastDevice())
	}

	ebiten.SetWindowSize(640, 400)
	ebiten.SetWindowTitle("Ebiten UI - Prompt")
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
