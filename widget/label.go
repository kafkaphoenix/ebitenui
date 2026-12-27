package widget

import (
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

// LabelParams are a label's look: its face, colors and padding. A field
// left nil takes its theme's (Theme.LabelTheme), then the theme's face and
// text color.
type LabelParams struct {
	Face    *text.Face
	Color   *LabelColor
	Padding *Insets
}

// Label shows a text, Label, in its color, or its disabled color while
// disabled.
type Label struct {
	Label string

	definedParams  LabelParams
	computedParams LabelParams

	textOpts []TextOpt
	init     *multiOnce
	text     *Text
}

// LabelOpt is an option of NewLabel: it configures the label.
type LabelOpt func(l *Label)

// LabelColor is a label's text's color: Idle, or Disabled while it is
// disabled, coloring all the text, its BBCode's colors too.
type LabelColor struct {
	Idle     color.Color
	Disabled color.Color
}

// LabelOptions is the type of LabelOpts, whose methods are the options of
// NewLabel.
type LabelOptions struct {
}

// LabelOpts holds the options of NewLabel.
var LabelOpts LabelOptions

// NewLabel makes a label with the given options. Its look comes from its
// options, then its UI's theme; Validate panics without a face or an idle
// color.
func NewLabel(opts ...LabelOpt) *Label {
	l := &Label{
		init: &multiOnce{},
	}

	l.init.Append(l.createWidget)

	for _, o := range opts {
		o(l)
	}

	return l
}

// Validate takes the label's look from its options, its theme and the
// defaults, and gives it to its text; it panics without a face or an idle
// color.
func (l *Label) Validate() {
	l.init.Do()
	l.populateComputedParams()

	if l.computedParams.Color == nil {
		panic("Label: LabelColor is required.")
	}
	if l.computedParams.Color.Idle == nil {
		panic("Label: LabelColor.Idle is required.")
	}
	if l.computedParams.Face == nil {
		panic("Label: Font Face is required.")
	}

	l.setChildComputedParams()
}

func (l *Label) populateComputedParams() {
	defaults := &LabelParams{}
	var themed *LabelParams
	if theme := l.text.GetWidget().GetTheme(); theme != nil {
		defaults.Face = theme.DefaultFace
		if c := theme.DefaultTextColor; c != nil {
			defaults.Color = &LabelColor{Idle: c, Disabled: c}
		}
		themed = theme.LabelTheme
	}
	l.computedParams = *l.definedParams.over(themed.over(defaults))
}

// TextOpts sets options of the label's text, such as TextOpts.ProcessBBCode.
func (o LabelOptions) TextOpts(opts ...TextOpt) LabelOpt {
	return func(l *Label) {
		l.textOpts = append(l.textOpts, opts...)
	}
}

// Text sets the label's text, face and colors.
func (o LabelOptions) Text(label string, face *text.Face, color *LabelColor) LabelOpt {
	return func(l *Label) {
		l.Label = label
		l.definedParams.Face = face
		l.definedParams.Color = color
	}
}

// LabelText sets the label's text.
func (o LabelOptions) LabelText(label string) LabelOpt {
	return func(l *Label) {
		l.Label = label
	}
}

// LabelFace sets the label's face; it is required, here or by the theme.
func (o LabelOptions) LabelFace(face *text.Face) LabelOpt {
	return func(l *Label) {
		l.definedParams.Face = face
	}
}

// LabelColor sets the label's colors; Idle is required, here or by the
// theme.
func (o LabelOptions) LabelColor(color *LabelColor) LabelOpt {
	return func(l *Label) {
		l.definedParams.Color = color
	}
}

// LabelPadding sets the room around the label's text.
func (o LabelOptions) LabelPadding(padding *Insets) LabelOpt {
	return func(l *Label) {
		l.definedParams.Padding = padding
	}
}

// GetWidget returns the label's widget.
func (l *Label) GetWidget() *Widget {
	l.init.Do()
	return l.text.GetWidget()
}

func (l *Label) takesPointerAt(x, y int) bool { return l.text.takesPointerAt(x, y) }

// GetFocusers returns the links of the label's text as focus stops, with
// TextOpts.ProcessBBCode (Text.GetFocusers).
func (l *Label) GetFocusers() []Focuser {
	l.init.Do()
	l.text.Label = l.Label
	return l.text.GetFocusers()
}

// SetLocation places the label in rect.
func (l *Label) SetLocation(rect image.Rectangle) {
	l.init.Do()
	l.text.SetLocation(rect)
}

// PreferredSize is the preferred size of the label's text.
func (l *Label) PreferredSize() (int, int) {
	l.init.Do()
	return l.text.PreferredSize()
}

// Render draws the label's text, in its color for the label's state.
func (l *Label) Render(screen *ebiten.Image) {
	l.init.Do()

	l.text.Label = l.Label

	disabled := l.text.GetWidget().IsDisabled()
	if c := l.computedParams.Color; disabled {
		l.text.SetColor(first(c.Disabled, c.Idle))
	} else {
		l.text.SetColor(c.Idle)
	}
	l.text.oneColor = disabled // its BBCode's colors too

	l.text.Render(screen)
}

// Update updates the label's text, a Label set in place laid out from
// this update.
func (l *Label) Update(updObj *UpdateObject) {
	l.init.Do()
	l.text.Label = l.Label
	l.text.Update(updObj)
}

// SetLabel sets the label's text, laid out as Text.SetLabel lays out its
// label.
func (l *Label) SetLabel(label string) {
	l.init.Do()
	l.Label = label
	l.text.SetLabel(label)
}

func (l *Label) createWidget() {
	l.text = NewText(append(l.textOpts, TextOpts.TextLabel(l.Label))...)
	l.textOpts = nil
}

func (l *Label) setChildComputedParams() {
	l.text.definedParams.Color = l.computedParams.Color.Idle
	l.text.definedParams.Face = l.computedParams.Face
	if l.computedParams.Padding != nil {
		l.text.definedParams.Padding = l.computedParams.Padding
	}
	l.text.Validate()
}
