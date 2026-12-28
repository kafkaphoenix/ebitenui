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
	"github.com/ebitenui/ebitenui/_examples/internal/look"
	"github.com/ebitenui/ebitenui/_examples/internal/page"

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

	// the images of a button in each state, in shades of gray
	buttonImage := look.Button(look.Gray)
	// load the font
	face := fonts.Regular(20)

	// construct a new container that serves as the root of the UI hierarchy
	rootContainer := widget.NewContainer(
		// the container will use a plain color as its background
		widget.ContainerOpts.BackgroundImage(image.NewNineSliceColor(look.Backdrop)),

		// the container will use a row layout to layout the textinput widgets
		widget.ContainerOpts.Layout(widget.NewRowLayout(
			widget.RowLayoutOpts.Direction(widget.DirectionVertical),
			widget.RowLayoutOpts.Spacing(20),
			widget.RowLayoutOpts.Padding(widget.NewInsetsSimple(20)))),
	)

	// a standard input, as newInput makes each
	g.standardTextInput = newInput(&face, widget.TextInputOpts.Placeholder("Standard Textbox"))
	rootContainer.AddChild(g.standardTextInput)

	// a disabled input, its text in a color of its own
	disabledTextInput := newInput(&face,
		widget.TextInputOpts.Placeholder("Disabled Textbox"),
		widget.TextInputOpts.Color(&widget.TextInputColor{
			Disabled:      color.NRGBA{255, 200, 200, 255},
			DisabledCaret: color.NRGBA{255, 200, 200, 255},
		}),
	)
	disabledTextInput.GetWidget().Disabled = true
	rootContainer.AddChild(disabledTextInput)

	// a password's input: its text hidden
	secureTextInput := newInput(&face,
		widget.TextInputOpts.Placeholder("Password Textbox"),
		widget.TextInputOpts.Secure(true),
	)
	rootContainer.AddChild(secureTextInput)

	// an input taking its text through the platform's text input: an IME
	// composes in place (Japanese, Chinese, Korean...), and on iOS and Android
	// a virtual keyboard shows while the input has focus
	rootContainer.AddChild(newInput(&face,
		widget.TextInputOpts.Placeholder("IME and virtual keyboard Textbox"),
		widget.TextInputOpts.IME(),
	))

	// Validation is called whenever the text changes and accepts it, or
	// returns what to put in its place, nil for the text as it was: here no
	// more than five runes, and next all capitals
	maxLenTextInput := newInput(&face,
		widget.TextInputOpts.Placeholder("Max length (5) Textbox"),
		widget.TextInputOpts.Validation(func(newInputText string) (bool, *string) {
			return utf8.RuneCountInString(newInputText) <= 5, nil
		}),
	)
	// This will do nothing because the validation above prevents this from being set.
	maxLenTextInput.SetText("123456")
	rootContainer.AddChild(maxLenTextInput)

	allCapsTextInput := newInput(&face,
		widget.TextInputOpts.Placeholder("All Caps Textbox"),
		widget.TextInputOpts.Validation(func(newInputText string) (bool, *string) {
			return false, new(strings.ToUpper(newInputText))
		}),
	)
	// This will show in all caps due to validation function above
	allCapsTextInput.SetText("Hello World")
	rootContainer.AddChild(allCapsTextInput)

	// a multiline input, tall enough for several lines: Enter inserts a
	// newline, text wraps at the widget's edge, and the Up and Down arrow keys
	// move between lines. Lines past its height scroll, by the wheel, a finger
	// or the scrollbar shown beside them
	multilineTextInput := newInput(&face,
		widget.TextInputOpts.Placeholder("Multiline Textbox"),
		widget.TextInputOpts.Multiline(true),
		widget.TextInputOpts.WidgetOpts(widget.Opts.MinSize(0, 80)),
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
	root := page.Book(
		widget.TabBookOpts.Tabs(page.New("Inputs", rootContainer), page.New("Cut, copy, paste", clipboardPage(&g))),
	)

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

// Draw implements Ebiten's Draw method.
func (g *game) Draw(screen *ebiten.Image) {
	// draw the UI onto the screen
	g.ui.Draw(screen)
}

// newInput returns an input in face: a gray field that prints what is typed
// in it and what is submitted, and what opts add or set in its place.
func newInput(face *text.Face, opts ...widget.TextInputOpt) *widget.TextInput {
	return widget.NewTextInput(append([]widget.TextInputOpt{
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
			Idle:     image.NewNineSliceColor(look.Field),
			Disabled: image.NewNineSliceColor(look.Field),
		}),

		// Set the font face and size for the widget
		widget.TextInputOpts.Face(face),

		// Set the colors for the text and caret
		widget.TextInputOpts.Color(&widget.TextInputColor{
			Idle:          color.White,
			Disabled:      color.NRGBA{200, 200, 200, 255},
			Caret:         color.White,
			DisabledCaret: color.NRGBA{200, 200, 200, 255},
		}),

		// Set how much padding there is between the edge of the input and the text
		widget.TextInputOpts.Padding(widget.NewInsetsSimple(5)),

		// This is called when the user hits the "Enter" key.
		// There are other options that can configure this behavior.
		widget.TextInputOpts.SubmitHandler(func(args *widget.TextInputChangedEventArgs) {
			fmt.Println("Text Submitted: ", args.InputText)
		}),

		// This is called whenever there is a change to the text
		widget.TextInputOpts.ChangedHandler(func(args *widget.TextInputChangedEventArgs) {
			fmt.Println("Text Changed: ", args.InputText)
		}),
	}, opts...)...)
}
