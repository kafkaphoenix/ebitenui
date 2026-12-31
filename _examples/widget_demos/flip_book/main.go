// A flip book of colored pages, a list combo button choosing the one it
// shows.
package main

import (
	"fmt"
	img "image"
	"image/color"
	"log"

	"github.com/ebitenui/ebitenui/_examples/internal/fonts"
	"github.com/ebitenui/ebitenui/_examples/internal/look"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
)

// game is what Ebitengine runs.
type game struct {
	ui *ebitenui.UI
}

type ListEntry struct {
	name   string
	widget *widget.Container
}

/*
Flipbook is an advanced component used to build other widgets such
as the tabbook. It is designed to only show a single widget/container at
a time set by the SetPage() function. The flipbook is an AnchorContainer
so anything that is Set should utilize the AnchorLayoutData to ensure it
is displayed properly as seen below.

This example shows Flipbook used with a combobox. Please review the
combo_box widget demo prior to working with this one.
*/

func main() {
	// the images of a button in each state, in shades of gray
	buttonImage := look.Button(look.Gray)

	// load text font
	face := fonts.Regular(16)

	// construct a new container that serves as the root of the UI hierarchy
	rootContainer := widget.NewContainer(
		// the container will use a plain color as its background
		widget.ContainerOpts.BackgroundImage(image.NewNineSliceColor(look.Backdrop)),

		// the container will use an anchor layout to layout its single child widget
		widget.ContainerOpts.Layout(widget.NewGridLayout(
			// A single column
			widget.GridLayoutOpts.Columns(1),
			// The objects are stretched horizontally.
			// Only the second object is stretched vertically to create a header
			widget.GridLayoutOpts.Stretch([]bool{true}, []bool{false, true}),
		)),
	)

	// Create the first tab
	// A TabBookTab is a labeled container. The text here is what will show up in the tab button
	tabRed := widget.NewContainer(
		widget.ContainerOpts.BackgroundImage(image.NewNineSliceColor(color.NRGBA{255, 0, 0, 255})),
		widget.ContainerOpts.Layout(widget.NewAnchorLayout()),
		// Since this will be added to a FlipBook we need to tell it to fill the entire space
		// of the flipbook
		widget.ContainerOpts.WidgetOpts(
			widget.Opts.LayoutData(widget.AnchorLayoutData{
				StretchHorizontal:  true,
				StretchVertical:    true,
				HorizontalPosition: widget.AnchorCenter,
				VerticalPosition:   widget.AnchorCenter,
			})),
	)

	redBtn := widget.NewText(
		widget.TextOpts.Text("The red page", face, color.White),
		widget.TextOpts.WidgetOpts(widget.Opts.LayoutData(widget.AnchorLayoutData{
			HorizontalPosition: widget.AnchorCenter,
			VerticalPosition:   widget.AnchorCenter,
		})),
	)
	tabRed.AddChild(redBtn)

	tabGreen := widget.NewContainer(
		widget.ContainerOpts.BackgroundImage(image.NewNineSliceColor(color.NRGBA{0, 255, 0, 0xff})),
		widget.ContainerOpts.Layout(widget.NewAnchorLayout()),
		// Since this will be added to a FlipBook we need to tell it to fill the entire space
		// of the flipbook
		widget.ContainerOpts.WidgetOpts(
			widget.Opts.LayoutData(widget.AnchorLayoutData{
				StretchHorizontal:  true,
				StretchVertical:    true,
				HorizontalPosition: widget.AnchorCenter,
				VerticalPosition:   widget.AnchorCenter,
			})),
	)
	greenBtn := widget.NewText(
		widget.TextOpts.Text("The green page\nShown first.", face, color.Black),
		widget.TextOpts.Position(widget.TextPositionCenter, widget.TextPositionCenter),
		widget.TextOpts.WidgetOpts(widget.Opts.LayoutData(widget.AnchorLayoutData{
			HorizontalPosition: widget.AnchorCenter,
			VerticalPosition:   widget.AnchorCenter,
		})),
	)
	tabGreen.AddChild(greenBtn)

	tabBlue := widget.NewContainer(
		widget.ContainerOpts.BackgroundImage(image.NewNineSliceColor(color.NRGBA{0, 0, 255, 0xff})),
		widget.ContainerOpts.Layout(widget.NewRowLayout(
			widget.RowLayoutOpts.Direction(widget.DirectionVertical),
			widget.RowLayoutOpts.Spacing(5),
		)),
		// Since this will be added to a FlipBook we need to tell it to fill the entire space
		// of the flipbook
		widget.ContainerOpts.WidgetOpts(
			widget.Opts.LayoutData(widget.AnchorLayoutData{
				StretchHorizontal:  true,
				StretchVertical:    true,
				HorizontalPosition: widget.AnchorCenter,
				VerticalPosition:   widget.AnchorCenter,
			})),
	)
	blueBtn1 := widget.NewText(
		widget.TextOpts.Text("The blue page, a text", face, color.White),
		widget.TextOpts.WidgetOpts(widget.Opts.LayoutData(widget.RowLayoutData{
			Position: widget.RowLayoutPositionCenter,
		})),
	)
	tabBlue.AddChild(blueBtn1)
	blueBtn2 := widget.NewText(
		widget.TextOpts.Text("and another under it", face, color.White),
		widget.TextOpts.WidgetOpts(widget.Opts.LayoutData(widget.RowLayoutData{
			Position: widget.RowLayoutPositionCenter,
		})),
	)
	tabBlue.AddChild(blueBtn2)

	// Create the new flipbook its size is defined by its parent.
	// In this case it is defined by the GridLayout on the rootContainer
	flipBook := widget.NewFlipBook()

	// Set up the list of entries for the combobox mapping
	// the tab name to the tab container objects
	entries := make([]any, 0, 3)
	entries = append(entries, ListEntry{"Red page", tabRed})
	entries = append(entries, ListEntry{"Green page", tabGreen})
	entries = append(entries, ListEntry{"Blue page", tabBlue})

	// construct a combobox, its list as wide as its button
	listParams := look.List(face)
	listParams.MinSize = &img.Point{150, 0}
	comboBox := widget.NewListComboButton(
		// Define how the entry is displayed
		func(e any) string {
			// Button Label function
			return "Button: " + e.(ListEntry).name
		},
		widget.ListComboButtonOpts.Entries(entries),
		widget.ListComboButtonOpts.InitialEntry(entries[1]),
		widget.ListComboButtonOpts.WidgetOpts(
			// Set the combobox's position
			widget.Opts.LayoutData(widget.GridLayoutData{
				HorizontalPosition: widget.GridLayoutPositionCenter,
				VerticalPosition:   widget.GridLayoutPositionCenter,
				MaxWidth:           150,
			}),
		),
		widget.ListComboButtonOpts.MaxContentHeight(150),
		widget.ListComboButtonOpts.ButtonParams(&widget.ButtonParams{
			// Set the parameters for the primary displayed button
			Image:       buttonImage,
			TextPadding: widget.NewInsetsSimple(5),
			TextFace:    face,
			TextColor: &widget.ButtonTextColor{
				Idle:     color.White,
				Disabled: color.White,
			},
			MinSize: &img.Point{150, 0},
		}),
		widget.ListComboButtonOpts.ListParams(listParams),
		// Define how the entry is displayed
		widget.ListComboButtonOpts.ListEntryLabelFunc(func(e any) string {
			// List Label function
			return "List: " + e.(ListEntry).name
		}),
		// Callback when a new entry is selected
		widget.ListComboButtonOpts.EntrySelectedHandler(func(args *widget.ListComboButtonEntrySelectedEventArgs) {
			fmt.Println("Selected Entry: ", args.Entry.(ListEntry).name)
			// On select, update the widget displayed by the flipbook
			flipBook.SetPage(args.Entry.(ListEntry).widget)
		}),
	)
	// The following line is needed if you don't set a selected entry in the combobox
	// since the callback for the combobox isn't called when selecting the first entry
	// flipBook.SetPage(entries[0].(ListEntry).widget)
	rootContainer.AddChild(comboBox)
	rootContainer.AddChild(flipBook)

	// construct the UI
	ui := ebitenui.UI{
		KeyFocus:     true,
		ManageCursor: true,
		Container:    rootContainer,
	}

	// Ebiten setup
	ebiten.SetWindowSize(400, 400)
	ebiten.SetWindowTitle("Ebiten UI - Flipbook")

	g := game{
		ui: &ui,
	}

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
	return nil
}

// Draw implements Ebiten's Draw method.
func (g *game) Draw(screen *ebiten.Image) {
	// draw the UI onto the screen
	g.ui.Draw(screen)
}
