package widget_test

import (
	img "image"
	"image/color"
	"testing"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/uitest"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/matryer/is"
)

// textDrag drags a text that takes its face and color from the theme.
type textDrag struct{ contents *widget.Container }

func (d *textDrag) Create(widget.HasWidget) (*widget.Container, any) {
	d.contents = widget.NewContainer(widget.ContainerOpts.Layout(widget.NewAnchorLayout()))
	d.contents.AddChild(widget.NewText(widget.TextOpts.TextLabel("dragged")))
	return d.contents, "data"
}

// What a drag shows, taking its looks from the theme, is measured with the
// theme of the widget it is dragged from, before the UI shows its window.
func TestDragAndDrop_ContentsTakeTheTheme(t *testing.T) {
	is := is.New(t)

	theme := &widget.Theme{TextTheme: &widget.TextParams{Face: loadFont(t), Color: color.White}}
	drag := &textDrag{}
	source := widget.NewContainer(widget.ContainerOpts.WidgetOpts(
		widget.WidgetOpts.MinSize(100, 40),
		widget.WidgetOpts.EnableDragAndDrop(widget.NewDragAndDrop(widget.DragAndDropOpts.ContentsCreator(drag))),
	))
	root := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout()))
	root.AddChild(source)
	ui := &ebitenui.UI{Container: root, PrimaryTheme: theme}
	drv := uitest.New(t, 640, 480, ui.Update, ui.Draw)
	drv.Frames(1)

	drv.Cursor, drv.Mouse[0] = img.Pt(20, 20), true
	drv.Frames(1)
	drv.Cursor = img.Pt(80, 60)
	drv.Frames(2)
	is.True(drag.contents != nil)                         // dragging
	is.Equal(drag.contents.GetWidget().GetTheme(), theme) // the source's theme
	is.True(drag.contents.GetWidget().Rect.Dx() > 0)      // measured with it

	drv.Mouse[0] = false // dropped
	drv.Frames(2)
}

// A hidden drop target takes no drop, one keeping its room too; shown
// again, it does.
func TestDragAndDrop_HiddenTargetTakesNoDrop(t *testing.T) {
	is := is.New(t)

	theme := &widget.Theme{TextTheme: &widget.TextParams{Face: loadFont(t), Color: color.White}}
	source := widget.NewContainer(widget.ContainerOpts.WidgetOpts(
		widget.WidgetOpts.MinSize(100, 40),
		widget.WidgetOpts.EnableDragAndDrop(widget.NewDragAndDrop(widget.DragAndDropOpts.ContentsCreator(&textDrag{}))),
	))
	drops := 0
	target := widget.NewContainer(widget.ContainerOpts.WidgetOpts(
		widget.WidgetOpts.MinSize(100, 40),
		widget.WidgetOpts.CanDrop(func(*widget.DragAndDropDroppedEventArgs) bool { return true }),
		widget.WidgetOpts.Dropped(func(*widget.DragAndDropDroppedEventArgs) { drops++ }),
	))
	root := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout(widget.RowLayoutOpts.Direction(widget.DirectionVertical))))
	root.AddChild(source, target)
	ui := &ebitenui.UI{Container: root, PrimaryTheme: theme}
	drv := uitest.New(t, 640, 480, ui.Update, ui.Draw)
	drv.Frames(1)
	drop := func() {
		drv.Cursor, drv.Mouse[0] = img.Pt(20, 20), true
		drv.Frames(1)
		drv.Cursor = img.Pt(50, 60) // over the target
		drv.Frames(2)
		drv.Mouse[0] = false
		drv.Frames(2)
	}
	target.GetWidget().SetVisibility(widget.VisibilityHide)
	drv.Frames(1)
	drop()
	is.Equal(drops, 0) // hidden
	target.GetWidget().SetVisibility(widget.VisibilityShow)
	drv.Frames(1)
	drop()
	is.Equal(drops, 1) // shown
}
