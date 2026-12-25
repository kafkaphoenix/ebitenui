// Checkboxes: at the top one with three states, checked, greyed and
// unchecked, without a label; C clicks it and D disables or enables it.
// Under it two with labels, the second's before its box.
package main

import (
	"bytes"
	"embed"
	"fmt"
	"image/color"
	"log"

	"github.com/ebitenui/ebitenui/_examples/internal/fonts"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

//go:embed assets
var embeddedAssets embed.FS

// Game object used by ebiten.
type game struct {
	ui       *ebitenui.UI
	checkBox *widget.Checkbox
}

func main() {
	g := game{}
	// load images for the checkbox states
	checkboxImage, _ := loadCheckboxImage()

	// load the labels' font
	face := fonts.Regular(20)

	// construct a new container that serves as the root of the UI hierarchy
	rootContainer := widget.NewContainer(
		// the container will use a plain color as its background
		widget.ContainerOpts.BackgroundImage(image.NewNineSliceColor(color.NRGBA{0x13, 0x1a, 0x22, 0xff})),

		// the container lays its children out one under the other
		widget.ContainerOpts.Layout(widget.NewRowLayout(
			widget.RowLayoutOpts.Direction(widget.DirectionVertical),
			widget.RowLayoutOpts.Spacing(35),
			widget.RowLayoutOpts.Padding(widget.NewInsetsSimple(30)),
		)),
	)
	center := widget.Opts.LayoutData(widget.RowLayoutData{Position: widget.RowLayoutPositionCenter})

	rootContainer.AddChild(widget.NewText(
		widget.TextOpts.Text("C clicks the first, D disables it", &face, color.White),
		widget.TextOpts.WidgetOpts(center),
	))

	g.checkBox = widget.NewCheckbox(
		widget.CheckboxOpts.WidgetOpts(center),
		// Set the check object images
		widget.CheckboxOpts.Image(checkboxImage),
		// Set the state change handler
		widget.CheckboxOpts.StateChangedHandler(func(args *widget.CheckboxChangedEventArgs) {
			switch args.State {
			case widget.Checked:
				fmt.Println("Checkbox is Checked")
			case widget.Greyed:
				fmt.Println("Checkbox is Greyed")
			case widget.Unchecked:
				fmt.Println("Checkbox is Unchecked")
			}
		}),
		widget.CheckboxOpts.TriState(),
		widget.CheckboxOpts.InitialState(widget.Checked),
	)
	rootContainer.AddChild(g.checkBox)

	labeled := func(label string, labelFirst bool) *widget.Checkbox {
		opts := []widget.CheckboxOpt{
			widget.CheckboxOpts.WidgetOpts(center, widget.Opts.MinSize(30, 30)),
			// Set the images
			widget.CheckboxOpts.Image(checkboxImage),
			// Set the label
			widget.CheckboxOpts.Text(label, &face, &widget.LabelColor{
				Idle:     color.White,
				Disabled: color.White,
			}),
			// Set the spacing between the label and the checkbox
			widget.CheckboxOpts.Spacing(15),
			// Set the state change handler
			widget.CheckboxOpts.StateChangedHandler(func(args *widget.CheckboxChangedEventArgs) {
				if args.State == widget.Checked {
					fmt.Println(label, "is Checked")
				} else {
					fmt.Println(label, "is Unchecked")
				}
			}),
		}
		if labelFirst {
			// Set the label to be before the checkbox.
			opts = append(opts, widget.CheckboxOpts.LabelFirst())
		}
		return widget.NewCheckbox(opts...)
	}
	second := labeled("Labeled Checkbox2", true)
	// Set this checkbox as Checked by default
	second.SetState(widget.Checked)
	rootContainer.AddChild(labeled("Labeled Checkbox1", false), second)

	// construct the UI
	g.ui = &ebitenui.UI{
		KeyFocus:     true,
		ManageCursor: true,
		Container:    rootContainer,
	}

	// Ebiten setup
	ebiten.SetWindowSize(400, 400)
	ebiten.SetWindowTitle("Ebiten UI - Checkbox")

	// run Ebiten main loop
	err := ebiten.RunGame(&g)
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
	// update the UI
	g.ui.Update()

	if inpututil.IsKeyJustPressed(ebiten.KeyC) {
		g.checkBox.Click()
	}

	if inpututil.IsKeyJustPressed(ebiten.KeyD) {
		g.checkBox.GetWidget().Disabled = !g.checkBox.GetWidget().Disabled
	}

	return nil
}

// Draw implements Ebiten's Draw method.
func (g *game) Draw(screen *ebiten.Image) {
	// draw the UI onto the screen
	g.ui.Draw(screen)
}

func loadCheckboxImage() (*widget.CheckboxImage, error) {
	load := func(name string) (*image.NineSlice, error) {
		b, err := embeddedAssets.ReadFile("assets/" + name + ".png")
		if err != nil {
			return nil, fmt.Errorf("reading %s: %w", name, err)
		}
		i, _, err := ebitenutil.NewImageFromReader(bytes.NewReader(b))
		if err != nil {
			return nil, fmt.Errorf("decoding %s: %w", name, err)
		}
		return image.NewFixedNineSlice(i), nil
	}
	names := []string{"checkbox-idle", "checkbox-checked", "checkbox-greyed", "checkbox-hover", "checkbox-checked-hover",
		"checkbox-greyed-hover", "checkbox-disabled", "checkbox-checked-disabled", "checkbox-greyed-disabled"}
	images := make([]*image.NineSlice, len(names))
	for i, name := range names {
		var err error
		if images[i], err = load(name); err != nil {
			return nil, err
		}
	}
	return &widget.CheckboxImage{
		Unchecked:         images[0],
		Checked:           images[1],
		Greyed:            images[2],
		UncheckedHovered:  images[3],
		CheckedHovered:    images[4],
		GreyedHovered:     images[5],
		UncheckedDisabled: images[6],
		CheckedDisabled:   images[7],
		GreyedDisabled:    images[8],
	}, nil
}
