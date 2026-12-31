// Two widgets made outside the library, as a game makes its own; what they
// keep to is in docs/widget.md, "Widgets of your own".
//
// A stepper (stepper.go) is made of the library's widgets: it embeds a
// container, so it is a widget at once, and a settings page is a line for
// each setting instead of the same dozen options again and again.
//
// The hearts (hearts.go) draw themselves: a type with a Widget of its own
// that says its size, takes its place and draws there. One more heart makes
// it wider, so it asks to be laid out again.
package main

import (
	"log"
	"strconv"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/_examples/internal/look"
	eimage "github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/themes"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
)

func main() {
	health := newHearts(3, 5)
	page := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout(
		widget.RowLayoutOpts.Direction(widget.DirectionVertical),
		widget.RowLayoutOpts.Spacing(12),
		widget.RowLayoutOpts.Padding(widget.NewInsetsSimple(24)),
	)))
	page.AddChild(
		newStepper("Health", 0, 5, 3, strconv.Itoa, func(v int) { health.set(v, health.total) }),
		newStepper("Hearts", 5, 10, 5, strconv.Itoa, func(v int) { health.set(health.full, v) }),
		newStepper("Difficulty", 0, 2, 1, func(v int) string { return [...]string{"Easy", "Normal", "Hard"}[v] }, func(int) {}),
		health,
	)
	root := widget.NewContainer(
		widget.ContainerOpts.BackgroundImage(eimage.NewNineSliceColor(look.Backdrop)),
		widget.ContainerOpts.Layout(widget.NewAnchorLayout()),
	)
	root.AddChild(page)

	ebiten.SetWindowSize(480, 320)
	ebiten.SetWindowTitle("Ebiten UI - Widgets of your own")
	ui := &ebitenui.UI{KeyFocus: true, GamepadFocus: true, ManageCursor: true, Container: root, PrimaryTheme: themes.GetBasicDarkTheme()}
	if err := ebiten.RunGame(&game{ui: ui}); err != nil {
		log.Println(err)
	}
}

type game struct{ ui *ebitenui.UI }

func (g *game) Update() error {
	g.ui.Update()
	return nil
}

func (g *game) Draw(screen *ebiten.Image) { g.ui.Draw(screen) }

func (g *game) Layout(width, height int) (int, int) { return width, height }
