package widget

import (
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

type LabelParams struct {
	Face    *text.Face
	Color   *LabelColor
	Padding *Insets
}

type Label struct {
	Label string

	definedParams  LabelParams
	computedParams LabelParams

	textOpts []TextOpt
	init     *MultiOnce
	text     *Text
}

type LabelOpt func(l *Label)

// LabelColor is a label's text's color: Idle, or Disabled while it is
// disabled, coloring all the text, its BBCode's colors too.
type LabelColor struct {
	Idle     color.Color
	Disabled color.Color
}

type LabelOptions struct {
}

var LabelOpts LabelOptions

func NewLabel(opts ...LabelOpt) *Label {
	l := &Label{
		init: &MultiOnce{},
	}

	l.init.Append(l.createWidget)

	for _, o := range opts {
		o(l)
	}

	return l
}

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

// Set the label text, font, and font colors.
func (o LabelOptions) Text(label string, face *text.Face, color *LabelColor) LabelOpt {
	return func(l *Label) {
		l.Label = label
		l.definedParams.Face = face
		l.definedParams.Color = color
	}
}

// Set the label text.
func (o LabelOptions) LabelText(label string) LabelOpt {
	return func(l *Label) {
		l.Label = label
	}
}

// Set the label font.
func (o LabelOptions) LabelFace(face *text.Face) LabelOpt {
	return func(l *Label) {
		l.definedParams.Face = face
	}
}

// Set the label font colors.
func (o LabelOptions) LabelColor(color *LabelColor) LabelOpt {
	return func(l *Label) {
		l.definedParams.Color = color
	}
}

// Set the label padding.
func (o LabelOptions) LabelPadding(padding *Insets) LabelOpt {
	return func(l *Label) {
		l.definedParams.Padding = padding
	}
}

func (l *Label) GetWidget() *Widget {
	l.init.Do()
	return l.text.GetWidget()
}

func (l *Label) takesPointerAt(x, y int) bool { return l.text.takesPointerAt(x, y) }

func (l *Label) SetLocation(rect image.Rectangle) {
	l.init.Do()
	l.text.SetLocation(rect)
}

func (l *Label) PreferredSize() (int, int) {
	l.init.Do()
	return l.text.PreferredSize()
}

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

func (l *Label) Update(updObj *UpdateObject) {
	l.init.Do()
	l.text.Update(updObj)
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
