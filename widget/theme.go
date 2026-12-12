package widget

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

// Theme is a look for widgets: each kind's look, of which a widget takes
// the parts its options leave out, and the face and text color its text
// takes where neither gives them. A UI has one (UI.PrimaryTheme); a widget
// may have its own over its parent's (Widget.SetTheme).
type Theme struct {
	DefaultFace      *text.Face
	DefaultTextColor color.Color

	ButtonTheme          *ButtonParams
	PanelTheme           *PanelParams
	LabelTheme           *LabelParams
	TextTheme            *TextParams
	CheckboxTheme        *CheckboxParams
	ProgressBarTheme     *ProgressBarParams
	SliderTheme          *SliderParams
	TabbookTheme         *TabBookParams
	TabTheme             *TabParams
	TextInputTheme       *TextInputParams
	TextAreaTheme        *TextAreaParams
	ListTheme            *ListParams
	ListComboButtonTheme *ListComboButtonParams
	LoadingTheme         *LoadingParams
	CarouselTheme        *CarouselParams
	SearchBarTheme       *SearchBarParams
	TableTheme           *TableParams
	ChecklistTheme       *ChecklistParams
	WindowTheme          *WindowParams
	PromptTheme          *PromptParams
	KnobTheme            *KnobParams
}
