package widget_test

import (
	"image"
	"testing"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/themes"
	"github.com/ebitenui/ebitenui/uitest"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/matryer/is"
)

// The widgets a widget is made of belong to its tree, so they read its
// UI's input and share its UI's state.

// A slider's handle dragged with the mouse in a UI moves the slider.
func TestSlider_HandleDragsInAUI(t *testing.T) {
	is := is.New(t)
	s := widget.NewSlider(widget.SliderOpts.MinMax(0, 100),
		widget.SliderOpts.WidgetOpts(widget.WidgetOpts.MinSize(200, 20)))
	root := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout()))
	root.AddChild(s)
	ui := &ebitenui.UI{Container: root, PrimaryTheme: themes.GetBasicDarkTheme()}
	drv := uitest.New(t, 640, 480, ui.Update, ui.Draw)
	drv.Frames(2)
	h := s.Handle().GetWidget().Rect
	drv.Cursor = h.Min.Add(h.Size().Div(2))
	drv.Frames(1)
	drv.Mouse[ebiten.MouseButtonLeft] = true
	drv.Frames(1)
	drv.Cursor = drv.Cursor.Add(image.Pt(90, 0))
	drv.Frames(2)
	drv.Mouse[ebiten.MouseButtonLeft] = false
	drv.Frames(1)
	is.True(s.Current > 40) // moved with the pointer
}

// A text input's text, and a scroll container's content, are theirs from
// the start, before they are first laid out.
func TestParts_InTheirWidgetsTree(t *testing.T) {
	is := is.New(t)
	in := newTextInput(t)
	is.True(in.Text().GetWidget().Parent() == in.GetWidget())

	content := widget.NewContainer()
	sc := widget.NewScrollContainer(widget.ScrollContainerOpts.Content(content))
	w := sc.GetWidget() // built, as its first update builds it
	is.True(content.GetWidget().Parent() == w)
}
