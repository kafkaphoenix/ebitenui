package main

import (
	"fmt"
	"image"
	"image/color"

	"github.com/ebitenui/ebitenui/_examples/internal/fonts"
	"github.com/ebitenui/ebitenui/_examples/internal/look"

	e_image "github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/input"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"

	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

// A cursor updater gives the UI its pointer and its cursor's images: this
// one moves the pointer with the mouse and the arrow keys, and Space
// clicks, while its tab shows (UI.CursorUpdater).
type cursorUpdater struct {
	currentPosition image.Point
	systemPosition  image.Point
	cursorImages    map[string]*ebiten.Image
}

func CreateUpdater() *cursorUpdater {
	cu := cursorUpdater{}
	X, Y := ebiten.CursorPosition()
	cu.systemPosition = image.Point{X, Y}
	cu.currentPosition = image.Point{X, Y}

	cu.cursorImages = make(map[string]*ebiten.Image)
	cu.cursorImages[input.CursorDefault] = loadNormalCursorImage()
	cu.cursorImages["buttonHover"] = loadHoverCursorImage()
	cu.cursorImages["buttonPressed"] = loadPressedCursorImage()
	return &cu
}

// Update moves the pointer as far as the mouse moved, and by the arrow keys.
func (cu *cursorUpdater) Update() {
	X, Y := ebiten.CursorPosition()
	diffX := cu.systemPosition.X - X
	diffY := cu.systemPosition.Y - Y
	cu.currentPosition.X -= diffX
	cu.currentPosition.Y -= diffY

	if ebiten.IsKeyPressed(ebiten.KeyLeft) {
		cu.currentPosition.X -= 2
	}
	if ebiten.IsKeyPressed(ebiten.KeyRight) {
		cu.currentPosition.X += 2
	}
	if ebiten.IsKeyPressed(ebiten.KeyUp) {
		cu.currentPosition.Y -= 2
	}
	if ebiten.IsKeyPressed(ebiten.KeyDown) {
		cu.currentPosition.Y += 2
	}

	cu.systemPosition = image.Point{X, Y}
}

func (cu *cursorUpdater) AfterUpdate() {
}
func (cu *cursorUpdater) Draw(_ *ebiten.Image) {
}
func (cu *cursorUpdater) AfterDraw(_ *ebiten.Image) {
}

// MouseButtonPressed reports whether mouse button b, or Space, is held.
func (cu *cursorUpdater) MouseButtonPressed(b ebiten.MouseButton) bool {
	return ebiten.IsMouseButtonPressed(b) || ebiten.IsKeyPressed(ebiten.KeySpace)
}

// MouseButtonJustPressed reports whether mouse button b, or Space, went down.
func (cu *cursorUpdater) MouseButtonJustPressed(b ebiten.MouseButton) bool {
	return inpututil.IsMouseButtonJustPressed(b) || inpututil.IsKeyJustPressed(ebiten.KeySpace)
}

// MouseButtonJustReleased reports whether mouse button b was let go.
func (cu *cursorUpdater) MouseButtonJustReleased(b ebiten.MouseButton) bool {
	return inpututil.IsMouseButtonJustReleased(b)
}

// CursorPosition returns where the pointer is. The system's cursor stays with
// the mouse, so the pointer is seen by its images.
func (cu *cursorUpdater) CursorPosition() (int, int) {
	return cu.currentPosition.X, cu.currentPosition.Y
}

// GetCursorImage returns the image drawn at the pointer for a shape: the
// default one, and two of the demo's own, which its button wishes for.
func (cu *cursorUpdater) GetCursorImage(name string) *ebiten.Image {
	return cu.cursorImages[name]
}

// GetCursorOffset returns how far from the pointer the image is drawn: at it.
func (cu *cursorUpdater) GetCursorOffset(_ string) image.Point {
	return image.Point{}
}

// updaterPage is buttons for the updater's pointer to hover and click.
func updaterPage() *widget.Container {
	// the images of a button in each state, in shades of gray
	buttonImage := look.Button(look.Gray)

	// load button text font
	face := fonts.Regular(20)

	// construct a new container that serves as the root of the UI hierarchy
	rootContainer := widget.NewContainer(
		// the container will use a plain color as its background
		widget.ContainerOpts.BackgroundImage(e_image.NewNineSliceColor(look.Backdrop)),

		widget.ContainerOpts.Layout(widget.NewRowLayout(
			widget.RowLayoutOpts.Direction(widget.DirectionVertical),
			widget.RowLayoutOpts.Spacing(20),
			widget.RowLayoutOpts.Padding(widget.NewInsetsSimple(20)))),
	)

	// construct a button
	button := widget.NewButton(
		// set general widget options
		widget.ButtonOpts.WidgetOpts(
			// instruct the container's anchor layout to center the button both horizontally and vertically
			// Set the layout information to center the textbox in the parent
			widget.Opts.LayoutData(widget.RowLayoutData{
				Position: widget.RowLayoutPositionCenter,
				Stretch:  true,
			}),
			widget.Opts.CursorHovered("buttonHover"),
			widget.Opts.CursorPressed("buttonPressed"),
		),

		// specify the images to use
		widget.ButtonOpts.Image(buttonImage),

		// specify the button's text, the font face, and the color
		widget.ButtonOpts.Text("Hello, World!", face, &widget.ButtonTextColor{
			Idle: look.Text,
		}),

		// specify that the button's text needs some padding for correct display
		widget.ButtonOpts.TextPadding(&widget.Insets{
			Left:   30,
			Right:  30,
			Top:    5,
			Bottom: 5,
		}),

		// add a handler that reacts to clicking the button
		widget.ButtonOpts.ClickedHandler(func(_ *widget.ButtonClickedEventArgs) {
			fmt.Println("button clicked")
		}),
	)

	// add the button as a child of the container
	rootContainer.AddChild(button)

	// construct a standard textinput widget
	standardTextInput := widget.NewTextInput(
		widget.TextInputOpts.WidgetOpts(
			// Set the layout information to center the textbox in the parent
			widget.Opts.LayoutData(widget.RowLayoutData{
				Position: widget.RowLayoutPositionCenter,
				Stretch:  true,
			}),
		),

		// Set the keyboard type when opened on mobile devices.
		widget.TextInputOpts.MobileInputMode(widget.InputModeText),

		// Set the Idle and Disabled background image for the text input.
		// If the NineSlice image has a minimum size, the widget will use that or
		// widget.Opts.MinSize; whichever is greater.
		widget.TextInputOpts.Image(&widget.TextInputImage{
			Idle:     e_image.NewNineSliceColor(color.NRGBA{R: 100, G: 100, B: 100, A: 255}),
			Disabled: e_image.NewNineSliceColor(color.NRGBA{R: 100, G: 100, B: 100, A: 255}),
		}),

		// Set the font face and size for the widget
		widget.TextInputOpts.Face(face),

		// Set the colors for the text and caret
		widget.TextInputOpts.Color(&widget.TextInputColor{
			Idle:          color.NRGBA{254, 255, 255, 255},
			Disabled:      color.NRGBA{R: 200, G: 200, B: 200, A: 255},
			Caret:         color.NRGBA{254, 255, 255, 255},
			DisabledCaret: color.NRGBA{R: 200, G: 200, B: 200, A: 255},
		}),

		// Set how much padding there is between the edge of the input and the text
		widget.TextInputOpts.Padding(widget.NewInsetsSimple(5)),

		// This text is displayed if the input is empty
		widget.TextInputOpts.Placeholder("Standard Textbox"),

		// This is called when the user hits the "Enter" key.
		// There are other options that can configure this behavior.
		widget.TextInputOpts.SubmitHandler(func(args *widget.TextInputChangedEventArgs) {
			fmt.Println("Text Submitted: ", args.InputText)
		}),

		// This is called whenever there is a change to the text
		widget.TextInputOpts.ChangedHandler(func(args *widget.TextInputChangedEventArgs) {
			fmt.Println("Text Changed: ", args.InputText)
		}),
	)

	rootContainer.AddChild(standardTextInput)

	// construct the UI
	return rootContainer
}
