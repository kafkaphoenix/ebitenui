// Text inputs, a tab each. Inputs: single-line ones, a secure one, one
// through the platform's IME, ones that validate what is typed, and a
// multiline one, each telling what it submits. Cut, copy, paste: an input
// sharing the system's clipboard.
package main

import (
	"fmt"
	"image/color"
	"log"
	"strings"
	"unicode/utf8"

	"github.com/ebitenui/ebitenui/_examples/internal/fonts"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/themes"
	"github.com/ebitenui/ebitenui/utilities/mobile"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"golang.design/x/clipboard"
)

// Game object used by ebiten.
type game struct {
	ui *ebitenui.UI
	// This parameter is so you can keep track of the textInput widget to update and retrieve
	// its values in other parts of your game.
	standardTextInput *widget.TextInput
	// The clipboard page's input (clipboard.go).
	clipboardInput *widget.TextInput
}

func main() {
	// Ebiten setup
	ebiten.SetWindowSize(440, 600)
	ebiten.SetWindowTitle("Ebiten UI - TextInput")

	g := game{}

	// load images for button states: idle, hover, and pressed
	buttonImage := loadButtonImage()
	// load the font
	face := fonts.Regular(20)

	// construct a new container that serves as the root of the UI hierarchy
	rootContainer := widget.NewContainer(
		// the container will use a plain color as its background
		widget.ContainerOpts.BackgroundImage(image.NewNineSliceColor(color.NRGBA{0x13, 0x1a, 0x22, 0xff})),

		// the container will use a row layout to layout the textinput widgets
		widget.ContainerOpts.Layout(widget.NewRowLayout(
			widget.RowLayoutOpts.Direction(widget.DirectionVertical),
			widget.RowLayoutOpts.Spacing(20),
			widget.RowLayoutOpts.Padding(widget.NewInsetsSimple(20)))),
	)

	// construct a standard textinput widget
	g.standardTextInput = standardInput(face)

	rootContainer.AddChild(g.standardTextInput)

	// construct a disabled textinput widget
	disabledTextInput := widget.NewTextInput(
		widget.TextInputOpts.WidgetOpts(
			// Set the layout information to center the textbox in the parent
			widget.Opts.LayoutData(widget.RowLayoutData{
				Position: widget.RowLayoutPositionCenter,
				Stretch:  true,
			}),
		),
		// Set the Idle and Disabled background image for the text input.
		// If the NineSlice image has a minimum size, the widget will use that or
		// widget.Opts.MinSize; whichever is greater.
		widget.TextInputOpts.Image(&widget.TextInputImage{
			Idle:     image.NewNineSliceColor(color.NRGBA{R: 100, G: 100, B: 100, A: 255}),
			Disabled: image.NewNineSliceColor(color.NRGBA{R: 100, G: 100, B: 100, A: 255}),
		}),

		// Set the font face and size for the widget
		widget.TextInputOpts.Face(&face),

		// Set the colors for the text and caret
		widget.TextInputOpts.Color(&widget.TextInputColor{
			Idle:          color.NRGBA{254, 255, 255, 255},
			Disabled:      color.NRGBA{R: 255, G: 200, B: 200, A: 255},
			Caret:         color.NRGBA{254, 255, 255, 255},
			DisabledCaret: color.NRGBA{R: 255, G: 200, B: 200, A: 255},
		}),

		// Set how much padding there is between the edge of the input and the text
		widget.TextInputOpts.Padding(widget.NewInsetsSimple(5)),

		// This text is displayed if the input is empty
		widget.TextInputOpts.Placeholder("Disabled Textbox"),

		// This is called when the user hits the "Enter" key.
		// There are other options that can configure this behavior.
		widget.TextInputOpts.SubmitHandler(func(args *widget.TextInputChangedEventArgs) {
			fmt.Println("Text Submitted: ", args.InputText)
		}),

		// This is called whenver there is a change to the text
		widget.TextInputOpts.ChangedHandler(func(args *widget.TextInputChangedEventArgs) {
			fmt.Println("Text Changed: ", args.InputText)
		}),
	)
	disabledTextInput.GetWidget().Disabled = true
	rootContainer.AddChild(disabledTextInput)

	// construct a secure textinput widget
	secureTextInput := widget.NewTextInput(
		widget.TextInputOpts.WidgetOpts(
			widget.Opts.LayoutData(widget.RowLayoutData{
				Position: widget.RowLayoutPositionCenter,
				Stretch:  true,
			}),
		),
		widget.TextInputOpts.Image(&widget.TextInputImage{
			Idle:     image.NewNineSliceColor(color.NRGBA{R: 100, G: 100, B: 100, A: 255}),
			Disabled: image.NewNineSliceColor(color.NRGBA{R: 100, G: 100, B: 100, A: 255}),
		}),
		widget.TextInputOpts.Face(&face),
		widget.TextInputOpts.Color(&widget.TextInputColor{
			Idle:          color.NRGBA{254, 255, 255, 255},
			Disabled:      color.NRGBA{R: 200, G: 200, B: 200, A: 255},
			Caret:         color.NRGBA{254, 255, 255, 255},
			DisabledCaret: color.NRGBA{R: 200, G: 200, B: 200, A: 255},
		}),

		// This parameter indicates that the inputted text should be hidden
		widget.TextInputOpts.Secure(true),

		widget.TextInputOpts.Placeholder("Password Textbox"),
		widget.TextInputOpts.SubmitHandler(func(args *widget.TextInputChangedEventArgs) {
			fmt.Println("Text Submitted: ", args.InputText)
		}),
		widget.TextInputOpts.ChangedHandler(func(args *widget.TextInputChangedEventArgs) {
			fmt.Println("Text Changed: ", args.InputText)
		}),
	)

	rootContainer.AddChild(secureTextInput)

	// construct a textinput widget taking its text through the platform's text input
	imeTextInput := widget.NewTextInput(
		widget.TextInputOpts.WidgetOpts(
			widget.Opts.LayoutData(widget.RowLayoutData{
				Position: widget.RowLayoutPositionCenter,
				Stretch:  true,
			}),
		),
		widget.TextInputOpts.Image(&widget.TextInputImage{
			Idle:     image.NewNineSliceColor(color.NRGBA{R: 100, G: 100, B: 100, A: 255}),
			Disabled: image.NewNineSliceColor(color.NRGBA{R: 100, G: 100, B: 100, A: 255}),
		}),
		widget.TextInputOpts.Face(&face),
		widget.TextInputOpts.Color(&widget.TextInputColor{
			Idle:          color.NRGBA{254, 255, 255, 255},
			Disabled:      color.NRGBA{R: 200, G: 200, B: 200, A: 255},
			Caret:         color.NRGBA{254, 255, 255, 255},
			DisabledCaret: color.NRGBA{R: 200, G: 200, B: 200, A: 255},
		}),
		widget.TextInputOpts.Padding(widget.NewInsetsSimple(5)),

		// An IME composes in place (Japanese, Chinese, Korean...), and on
		// iOS and Android a virtual keyboard shows while the input has focus.
		widget.TextInputOpts.IME(),

		widget.TextInputOpts.Placeholder("IME and virtual keyboard Textbox"),
		widget.TextInputOpts.SubmitHandler(func(args *widget.TextInputChangedEventArgs) {
			fmt.Println("Text Submitted: ", args.InputText)
		}),
	)

	rootContainer.AddChild(imeTextInput)

	maxLenTextInput := widget.NewTextInput(
		widget.TextInputOpts.WidgetOpts(
			widget.Opts.LayoutData(widget.RowLayoutData{
				Position: widget.RowLayoutPositionCenter,
				Stretch:  true,
			}),
		),
		widget.TextInputOpts.Image(&widget.TextInputImage{
			Idle:     image.NewNineSliceColor(color.NRGBA{R: 100, G: 100, B: 100, A: 255}),
			Disabled: image.NewNineSliceColor(color.NRGBA{R: 100, G: 100, B: 100, A: 255}),
		}),
		widget.TextInputOpts.Face(&face),
		widget.TextInputOpts.Color(&widget.TextInputColor{
			Idle:          color.NRGBA{254, 255, 255, 255},
			Disabled:      color.NRGBA{R: 200, G: 200, B: 200, A: 255},
			Caret:         color.NRGBA{254, 255, 255, 255},
			DisabledCaret: color.NRGBA{R: 200, G: 200, B: 200, A: 255},
		}),
		widget.TextInputOpts.Padding(widget.NewInsetsSimple(5)),

		widget.TextInputOpts.Placeholder("Max length (5) Textbox"),

		// This method is called whenever there is a text change.
		// It allows the developer to allow or deny a change.
		// In this case we are limiting the string to 5 runes.
		// The first return parameter is whether or not to accept the text as is.
		// The second return parameter is what to replace the text with if it is not accepted (optional)
		widget.TextInputOpts.Validation(func(newInputText string) (bool, *string) {
			if utf8.RuneCountInString(newInputText) > 5 {
				return false, nil
			}
			return true, nil
		}),
		widget.TextInputOpts.SubmitHandler(func(args *widget.TextInputChangedEventArgs) {
			fmt.Println("Text Submitted: ", args.InputText)
		}),
		widget.TextInputOpts.ChangedHandler(func(args *widget.TextInputChangedEventArgs) {
			fmt.Println("Text Changed: ", args.InputText)
		}),
	)
	// This will do nothing because the validation above prevents this from being set.
	maxLenTextInput.SetText("123456")
	rootContainer.AddChild(maxLenTextInput)

	allCapsTextInput := widget.NewTextInput(
		widget.TextInputOpts.WidgetOpts(
			widget.Opts.LayoutData(widget.RowLayoutData{
				Position: widget.RowLayoutPositionCenter,
				Stretch:  true,
			}),
		),
		widget.TextInputOpts.Image(&widget.TextInputImage{
			Idle:     image.NewNineSliceColor(color.NRGBA{R: 100, G: 100, B: 100, A: 255}),
			Disabled: image.NewNineSliceColor(color.NRGBA{R: 100, G: 100, B: 100, A: 255}),
		}),
		widget.TextInputOpts.Face(&face),
		widget.TextInputOpts.Color(&widget.TextInputColor{
			Idle:          color.NRGBA{254, 255, 255, 255},
			Disabled:      color.NRGBA{R: 200, G: 200, B: 200, A: 255},
			Caret:         color.NRGBA{254, 255, 255, 255},
			DisabledCaret: color.NRGBA{R: 200, G: 200, B: 200, A: 255},
		}),
		widget.TextInputOpts.Padding(widget.NewInsetsSimple(5)),

		widget.TextInputOpts.Placeholder("All Caps Textbox"),

		// This method is called whenever there is a text change.
		// It allows the developer to allow or deny a change.
		// In this case we are forcing the string to be all caps.
		// The first return parameter is whether or not to accept the text as is.
		// The second return parameter is what to replace the text with if it is not accepted (optional)
		widget.TextInputOpts.Validation(func(newInputText string) (bool, *string) {
			newInputText = strings.ToUpper(newInputText)
			return false, &newInputText
		}),
		widget.TextInputOpts.SubmitHandler(func(args *widget.TextInputChangedEventArgs) {
			fmt.Println("Text Submitted: ", args.InputText)
		}),
		widget.TextInputOpts.ChangedHandler(func(args *widget.TextInputChangedEventArgs) {
			fmt.Println("Text Changed: ", args.InputText)
		}),
	)
	// This will show in all caps due to validation function above
	allCapsTextInput.SetText("Hello World")
	rootContainer.AddChild(allCapsTextInput)

	// construct a multiline textinput widget
	multilineTextInput := widget.NewTextInput(
		widget.TextInputOpts.WidgetOpts(
			widget.Opts.LayoutData(widget.RowLayoutData{
				Position: widget.RowLayoutPositionCenter,
				Stretch:  true,
			}),
			// Set a taller minimum height so multiple lines are visible
			widget.Opts.MinSize(0, 80),
		),
		widget.TextInputOpts.Image(&widget.TextInputImage{
			Idle:     image.NewNineSliceColor(color.NRGBA{R: 100, G: 100, B: 100, A: 255}),
			Disabled: image.NewNineSliceColor(color.NRGBA{R: 100, G: 100, B: 100, A: 255}),
		}),
		widget.TextInputOpts.Face(&face),
		widget.TextInputOpts.Color(&widget.TextInputColor{
			Idle:          color.NRGBA{254, 255, 255, 255},
			Disabled:      color.NRGBA{R: 200, G: 200, B: 200, A: 255},
			Caret:         color.NRGBA{254, 255, 255, 255},
			DisabledCaret: color.NRGBA{R: 200, G: 200, B: 200, A: 255},
		}),
		widget.TextInputOpts.Padding(widget.NewInsetsSimple(5)),
		widget.TextInputOpts.Placeholder("Multiline Textbox"),

		// Enable multiline mode: Enter inserts a newline, text wraps at the widget edge,
		// and Up/Down arrow keys navigate between lines. Lines past its height
		// scroll, by the wheel, a finger or the scrollbar shown beside them.
		widget.TextInputOpts.Multiline(true),

		widget.TextInputOpts.ChangedHandler(func(args *widget.TextInputChangedEventArgs) {
			fmt.Println("Multiline Text Changed: ", args.InputText)
		}),
	)
	rootContainer.AddChild(multilineTextInput)

	// construct a button
	button := widget.NewButton(
		// set general widget options
		widget.ButtonOpts.WidgetOpts(
			// instruct the container's anchor layout to center the button both horizontally and vertically
			widget.Opts.LayoutData(widget.AnchorLayoutData{
				HorizontalPosition: widget.AnchorCenter,
				VerticalPosition:   widget.AnchorCenter,
			}),
		),

		// specify the images to use
		widget.ButtonOpts.Image(buttonImage),

		// specify the button's text, the font face, and the color
		widget.ButtonOpts.Text("Update Text", &face, &widget.ButtonTextColor{
			Idle: color.NRGBA{0xdf, 0xf4, 0xff, 0xff},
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
			// This will replace all text with caps per validation function
			allCapsTextInput.SetText("This is a test")
			// This will do nothing since it fails the validation function
			maxLenTextInput.SetText("This is a test")
			// This will show as secured ***
			secureTextInput.SetText("This is a test")
			// This will show the text as is, the caret put back before
			// "test" for the player to go on from there
			g.standardTextInput.SetText("This is a test")
			g.standardTextInput.SetCursorPosition(utf8.RuneCountInString("This is a "))
			// This will show multi line text
			multilineTextInput.SetText("Line one\nLine two\nLine three")
		}),
	)

	// add the button as a child of the container
	rootContainer.AddChild(button)

	// The inputs as a tab, the clipboard's another, in the theme's look.
	book := widget.NewTabBook(
		widget.TabBookOpts.Tabs(page("Inputs", rootContainer), page("Cut, copy, paste", clipboardPage(&g))),
		widget.TabBookOpts.ContainerOpts(widget.ContainerOpts.WidgetOpts(widget.Opts.LayoutData(widget.AnchorLayoutData{
			StretchHorizontal: true, StretchVertical: true,
		}))),
	)
	root := widget.NewContainer(
		widget.ContainerOpts.BackgroundImage(image.NewNineSliceColor(color.NRGBA{0x13, 0x1a, 0x22, 0xff})),
		widget.ContainerOpts.Layout(widget.NewAnchorLayout()),
	)
	root.AddChild(book)

	// construct the UI
	ui := ebitenui.UI{
		KeyFocus:     true,
		ManageCursor: true,
		Container:    root,
		PrimaryTheme: themes.GetBasicDarkTheme(),
	}
	g.ui = &ui

	// Init returns an error if the clipboard is not ready for use.
	if err := clipboard.Init(); err != nil {
		panic(err)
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
	// Additional keys to manage focus
	if inpututil.IsKeyJustPressed(ebiten.KeyPageUp) {
		g.ui.ChangeFocus(widget.FocusPrevious)
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyPageDown) {
		g.ui.ChangeFocus(widget.FocusNext)
	}

	if inpututil.IsKeyJustPressed(ebiten.KeyEnd) {
		if g.ui.GetFocusedWidget() == g.standardTextInput {
			fmt.Println("standardTextInput selected, its caret at", g.standardTextInput.CursorPosition())
		}
	}
	// F2 selects the standard input's last word, the caret at its end, for
	// the player to type over.
	if inpututil.IsKeyJustPressed(ebiten.KeyF2) && g.ui.GetFocusedWidget() == g.standardTextInput {
		text := g.standardTextInput.GetText()
		end := utf8.RuneCountInString(text)
		g.standardTextInput.Select(end-utf8.RuneCountInString(text[strings.LastIndex(text, " ")+1:]), end)
	}
	// The clipboard page's keys: Ctrl and A selects all, C, X and V copy,
	// cut and paste.
	if g.ui.Input().KeyPressed(ebiten.KeyControlLeft) && inpututil.IsKeyJustPressed(ebiten.KeyA) {
		g.clipboardInput.SelectAll()
	}
	g.HandleCCP()

	g.ui.Update()
	return nil
}

// page is a tab labeled label showing contents, stretched over it.
func page(label string, contents *widget.Container) *widget.TabBookTab {
	tab := widget.NewTabBookTab(widget.TabBookTabOpts.Label(label),
		widget.TabBookTabOpts.ContainerOpts(widget.ContainerOpts.Layout(widget.NewAnchorLayout())))
	contents.GetWidget().LayoutData = widget.AnchorLayoutData{StretchHorizontal: true, StretchVertical: true}
	tab.AddChild(contents)
	return tab
}

// Draw implements Ebiten's Draw method.
func (g *game) Draw(screen *ebiten.Image) {
	// draw the UI onto the screen
	g.ui.Draw(screen)
}

func loadButtonImage() *widget.ButtonImage {
	idle := image.NewNineSliceColor(color.NRGBA{R: 170, G: 170, B: 180, A: 255})

	hover := image.NewNineSliceColor(color.NRGBA{R: 130, G: 130, B: 150, A: 255})

	pressed := image.NewNineSliceColor(color.NRGBA{R: 100, G: 100, B: 120, A: 255})

	return &widget.ButtonImage{
		Idle:    idle,
		Hover:   hover,
		Pressed: pressed,
	}
}

// standardInput returns the demo's standard input in face: a gray field
// that prints what is typed in it and what is submitted.
func standardInput(face text.Face) *widget.TextInput {
	return widget.NewTextInput(
		widget.TextInputOpts.WidgetOpts(
			// Set the layout information to center the textbox in the parent
			widget.Opts.LayoutData(widget.RowLayoutData{
				Position: widget.RowLayoutPositionCenter,
				Stretch:  true,
			}),
		),

		// Set the keyboard type when opened on mobile devices.
		widget.TextInputOpts.MobileInputMode(mobile.TEXT),

		// Set the Idle and Disabled background image for the text input.
		// If the NineSlice image has a minimum size, the widget will use that or
		// widget.Opts.MinSize; whichever is greater.
		widget.TextInputOpts.Image(&widget.TextInputImage{
			Idle:     image.NewNineSliceColor(color.NRGBA{R: 100, G: 100, B: 100, A: 255}),
			Disabled: image.NewNineSliceColor(color.NRGBA{R: 100, G: 100, B: 100, A: 255}),
		}),

		// Set the font face and size for the widget
		widget.TextInputOpts.Face(&face),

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

		// This is called whenver there is a change to the text
		widget.TextInputOpts.ChangedHandler(func(args *widget.TextInputChangedEventArgs) {
			fmt.Println("Text Changed: ", args.InputText)
		}),
	)
}
