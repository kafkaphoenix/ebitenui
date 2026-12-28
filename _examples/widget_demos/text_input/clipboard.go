package main

import (
	"github.com/ebitenui/ebitenui/_examples/internal/fonts"
	"github.com/ebitenui/ebitenui/_examples/internal/look"

	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"golang.design/x/clipboard"
)

// clipboardPage is a text input whose selection Ctrl and C, X and V copy,
// cut and paste through the system's clipboard (HandleCCP), and Ctrl and
// A selects whole.
func clipboardPage(g *game) *widget.Container {
	// load the font
	face := fonts.Regular(20)

	// construct a new container that serves as the root of the UI hierarchy.
	rootContainer := widget.NewContainer(
		// the container will use a plain color as its background
		widget.ContainerOpts.BackgroundImage(image.NewNineSliceColor(look.Backdrop)),

		// the container will use a row layout to layout the textinput widgets
		widget.ContainerOpts.Layout(widget.NewRowLayout(
			widget.RowLayoutOpts.Direction(widget.DirectionVertical),
			widget.RowLayoutOpts.Spacing(20),
			widget.RowLayoutOpts.Padding(widget.NewInsetsSimple(20)))),
	)

	// the standard input, its text cut, copied and pasted
	g.clipboardInput = newInput(&face, widget.TextInputOpts.Placeholder("Standard Textbox"))

	rootContainer.AddChild(g.clipboardInput)
	return rootContainer
}

// HandleCCP copies, cuts and pastes the clipboard page's input's text
// with Ctrl and C, X and V, through the system's clipboard.
func (g *game) HandleCCP() {
	// Copy
	if ebiten.IsKeyPressed(ebiten.KeyControlLeft) && inpututil.IsKeyJustPressed(ebiten.KeyC) {
		text := g.clipboardInput.SelectedText()
		if len(text) > 0 {
			clipboard.Write(clipboard.FmtText, []byte(text))
		}
	}

	// Cut
	if ebiten.IsKeyPressed(ebiten.KeyControlLeft) && inpututil.IsKeyJustPressed(ebiten.KeyX) {
		text := g.clipboardInput.SelectedText()
		if len(text) > 0 {
			clipboard.Write(clipboard.FmtText, []byte(text))
			g.clipboardInput.DeleteSelectedText()
		}
	}

	// Paste
	if ebiten.IsKeyPressed(ebiten.KeyControlLeft) && inpututil.IsKeyJustPressed(ebiten.KeyV) {
		clipVal := string(clipboard.Read(clipboard.FmtText))
		if len(clipVal) > 0 {
			g.clipboardInput.Insert(clipVal)
		}
	}
}
