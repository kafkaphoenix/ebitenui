package widget

import (
	"image"
	"image/color"

	"github.com/ebitenui/ebitenui/event"
	eimage "github.com/ebitenui/ebitenui/image"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

// Dialog is a modal window asking the player to choose: a title, a message
// and a button for each choice under them, stretched to the dialog's width.
// One choice makes an alert, two a confirmation. Choosing fires ChoiceEvent
// and closes the dialog, unless KeepOpen was set. Add Window to a UI to show
// it: in the middle of the UI's screen, there as the screen's size changes,
// or where CenterIn places it. With BackChoice, Back, from Escape or a
// gamepad by default, chooses a choice as its button would; with
// FocusChoice, a choice takes the focus as the dialog opens.
type Dialog struct {
	ChoiceEvent *event.Event

	title, message string
	choices        []string
	maxWidth       float64
	titleFace      *text.Face
	titleColor     color.Color
	messageFace    *text.Face
	messageColor   color.Color
	button         *ButtonParams
	background     *eimage.NineSlice
	padding        *Insets
	spacing        int
	keepOpen       bool
	focus          int // the choice taking the focus as the dialog opens, -1 for none
	windowOpts     []WindowOpt

	window   *Window
	contents *themedPanel // the theme's panel background, without one of its own
	buttons  []*Button    // the choices' buttons, in their order
	back     int          // the choice Back chooses, -1 for none
}

// DialogChoiceEventArgs reports a choice: its index among the choices and
// its label.
type DialogChoiceEventArgs struct {
	Dialog *Dialog
	Choice int
	Label  string
}

// DialogChoiceHandlerFunc is a function told of a choice made in a dialog
// (DialogOpts.ChoiceHandler).
type DialogChoiceHandlerFunc func(args *DialogChoiceEventArgs)

// DialogOpt is an option of NewDialog: it configures the dialog.
type DialogOpt func(d *Dialog)

// DialogOptions is the type of DialogOpts, whose methods are the options of
// NewDialog.
type DialogOptions struct {
}

// DialogOpts holds the options of NewDialog.
var DialogOpts DialogOptions

// NewDialog makes a dialog from opts and builds its window; add Window to a
// UI to show it.
func NewDialog(opts ...DialogOpt) *Dialog {
	d := &Dialog{
		ChoiceEvent: &event.Event{},
		padding:     NewInsetsSimple(16),
		spacing:     10,
		focus:       -1,
		back:        -1,
	}
	for _, o := range opts {
		o(d)
	}
	d.build()
	return d
}

// Title sets the dialog's title, drawn above the message.
func (o DialogOptions) Title(title string) DialogOpt {
	return func(d *Dialog) {
		d.title = title
	}
}

// Message sets the dialog's message.
func (o DialogOptions) Message(message string) DialogOpt {
	return func(d *Dialog) {
		d.message = message
	}
}

// Choices sets the labels of the dialog's buttons, from top to bottom.
func (o DialogOptions) Choices(labels ...string) DialogOpt {
	return func(d *Dialog) {
		d.choices = labels
	}
}

// MaxWidth wraps the title and the message at a width, in pixels.
func (o DialogOptions) MaxWidth(width float64) DialogOpt {
	return func(d *Dialog) {
		d.maxWidth = width
	}
}

// TitleText sets the title's face and color; without it, the theme's text
// face and color.
func (o DialogOptions) TitleText(face *text.Face, c color.Color) DialogOpt {
	return func(d *Dialog) {
		d.titleFace, d.titleColor = face, c
	}
}

// MessageText sets the message's face and color; without it, the theme's
// text face and color.
func (o DialogOptions) MessageText(face *text.Face, c color.Color) DialogOpt {
	return func(d *Dialog) {
		d.messageFace, d.messageColor = face, c
	}
}

// ButtonParams sets the choice buttons' look; each part it leaves out, the
// theme's button's.
func (o DialogOptions) ButtonParams(params *ButtonParams) DialogOpt {
	return func(d *Dialog) {
		d.button = params
	}
}

// BackgroundImage sets the dialog's background; without one, the dialog
// draws its theme's panel background.
func (o DialogOptions) BackgroundImage(i *eimage.NineSlice) DialogOpt {
	return func(d *Dialog) {
		d.background = i
	}
}

// WindowOpts adds options to the dialog's window, such as a Transition.
func (o DialogOptions) WindowOpts(opts ...WindowOpt) DialogOpt {
	return func(d *Dialog) {
		d.windowOpts = append(d.windowOpts, opts...)
	}
}

// Padding sets the space between the dialog's edge and its contents; 16
// pixels by default.
func (o DialogOptions) Padding(p *Insets) DialogOpt {
	return func(d *Dialog) {
		d.padding = p
	}
}

// Spacing sets the space between the title, the message and the buttons;
// 10 pixels by default.
func (o DialogOptions) Spacing(s int) DialogOpt {
	return func(d *Dialog) {
		d.spacing = s
	}
}

// KeepOpen keeps the dialog open after a choice; it closes with
// Window().Close().
func (o DialogOptions) KeepOpen() DialogOpt {
	return func(d *Dialog) {
		d.keepOpen = true
	}
}

// ChoiceHandler is told of each choice made (ChoiceEvent).
func (o DialogOptions) ChoiceHandler(f DialogChoiceHandlerFunc) DialogOpt {
	return func(d *Dialog) {
		d.ChoiceEvent.AddHandler(event.WrapHandler(f))
	}
}

// BackChoice has Back, from Escape or a gamepad's right face button by
// default, choose choice i while the dialog is open, as its button would: the
// cancel of a confirmation, the OK of an alert. Without it Back is left to
// the UI (BackHandler).
func (o DialogOptions) BackChoice(i int) DialogOpt {
	return func(d *Dialog) { d.back = i }
}

// FocusChoice has choice i take the focus as the dialog opens, so Enter or
// a gamepad's Activate chooses it at once, and the focus go back to the
// widget focused before as the dialog closes (WindowOpts.FocusOnOpen).
func (o DialogOptions) FocusChoice(i int) DialogOpt {
	return func(d *Dialog) { d.focus = i }
}

// Window returns the dialog's window, to add to a UI.
func (d *Dialog) Window() *Window {
	return d.window
}

// Choice returns choice i's button, nil for no such choice: to disable a
// choice the game doesn't allow now, which neither its button nor Back
// chooses then, or to label it anew, the label its choice tells of.
func (d *Dialog) Choice(i int) *Button {
	if i < 0 || i >= len(d.buttons) {
		return nil
	}
	return d.buttons[i]
}

// CenterIn places the dialog, at its preferred size, in the middle of an
// area, where it stays: no longer kept in the middle of the screen. Its
// size is measured as it is: a dialog taking its looks from the UI's theme
// is measured with them once given the theme (ebitenui.UI.ThemeWindow).
func (d *Dialog) CenterIn(area image.Rectangle) {
	d.window.Anchor = nil
	w, h := d.contents.PreferredSize()
	at := area.Min.Add(image.Pt((area.Dx()-w)/2, (area.Dy()-h)/2))
	d.window.SetLocation(image.Rectangle{Min: at, Max: at.Add(image.Pt(w, h))})
}

func (d *Dialog) build() {
	containerOpts := []ContainerOpt{
		ContainerOpts.Layout(NewRowLayout(
			RowLayoutOpts.Direction(DirectionVertical),
			RowLayoutOpts.Padding(d.padding),
			RowLayoutOpts.Spacing(d.spacing),
		)),
	}
	if d.background != nil {
		containerOpts = append(containerOpts, ContainerOpts.BackgroundImage(d.background))
	}
	d.contents = newThemedPanel(containerOpts...)

	if d.title != "" {
		d.contents.AddChild(d.text(d.title, d.titleFace, d.titleColor))
	}
	if d.message != "" {
		d.contents.AddChild(d.text(d.message, d.messageFace, d.messageColor))
	}
	contents := &dialogPanel{themedPanel: d.contents, dialog: d}
	windowOpts := []WindowOpt{WindowOpts.Contents(contents), WindowOpts.Modal(), WindowOpts.Centered()}
	for i, label := range d.choices {
		b := d.choiceButton(i, label)
		d.buttons = append(d.buttons, b)
		d.contents.AddChild(b)
		if i == d.focus {
			windowOpts = append(windowOpts, WindowOpts.FocusOnOpen(b))
		}
	}
	d.window = NewWindow(append(windowOpts, d.windowOpts...)...)
}

// dialogPanel is a dialog's contents in its window, taking Back for its
// BackChoice.
type dialogPanel struct {
	*themedPanel
	dialog *Dialog
}

func (p *dialogPanel) Update(updObj *UpdateObject) {
	p.themedPanel.Update(updObj)
	d := p.dialog
	if b := d.Choice(d.back); b != nil && !b.GetWidget().IsDisabled() && updObj.Actions.Take(ActionBack) {
		d.choose(d.back)
	}
}

// choose reports choice i, by the label its button shows, and closes the
// dialog, unless KeepOpen.
func (d *Dialog) choose(i int) {
	event.FireNew(d.ChoiceEvent, d.window.GetContainer().GetWidget().Queue(), DialogChoiceEventArgs{Dialog: d, Choice: i, Label: d.buttons[i].textLabel})
	if !d.keepOpen {
		d.window.Close()
	}
}

func (d *Dialog) text(label string, face *text.Face, c color.Color) *Text {
	opts := []TextOpt{TextOpts.TextLabel(label), TextOpts.MaxWidth(d.maxWidth)}
	if face != nil {
		opts = append(opts, TextOpts.TextFace(face))
	}
	if c != nil {
		opts = append(opts, TextOpts.TextColor(c))
	}
	return NewText(opts...)
}

func (d *Dialog) choiceButton(i int, label string) *Button {
	opts := []ButtonOpt{
		ButtonOpts.WidgetOpts(Opts.LayoutData(RowLayoutData{Stretch: true})),
		ButtonOpts.TextLabel(label),
		ButtonOpts.ClickedHandler(func(*ButtonClickedEventArgs) { d.choose(i) }),
	}
	b := NewButton(opts...)
	if p := d.button; p != nil {
		b.definedParams = *p // the whole look, each part not given the theme's
	}
	return b
}
