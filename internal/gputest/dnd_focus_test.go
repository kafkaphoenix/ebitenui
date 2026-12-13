//go:build gpu

package gputest_test

import (
	"image"
	"image/color"
	"testing"

	"github.com/ebitenui/ebitenui"
	eimage "github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/internal/widgetcatalog"
	"github.com/ebitenui/ebitenui/themes"
	"github.com/ebitenui/ebitenui/uitest"
	"github.com/ebitenui/ebitenui/widget"
)

// A drag source's own focus stop holding the focus frames the source,
// white over black, 3 pixels wide; the drag's FocusFrame in its place,
// faded with a source half seen through. Hidden, or unfocused, the source
// shows no frame.
func TestDragAndDrop_FramesItsFocusedSource(t *testing.T) {
	uitest.Use(t)
	white, black, green := color.RGBA{255, 255, 255, 255}, color.RGBA{0, 0, 0, 255}, color.RGBA{0, 255, 0, 255}
	edge := []image.Point{{0, 8}, {1, 8}, {2, 8}} // from the source's top left, across the frame's left edge
	for _, c := range []struct {
		name    string
		opts    []widget.DragAndDropOpt
		opacity float32
		want    []color.RGBA
	}{
		{name: "its own", opacity: 1, want: []color.RGBA{black, white, black}},
		{name: "the drag's", opacity: 1, want: []color.RGBA{green},
			opts: []widget.DragAndDropOpt{widget.DragAndDropOpts.FocusFrame(eimage.NewBorderedNineSliceColor(color.Transparent, green, 1))}},
		{name: "half seen through", opacity: 0.5, want: []color.RGBA{{0, 0, 0, 128}, {128, 128, 128, 128}}},
	} {
		t.Run(c.name, func(t *testing.T) {
			dnd := widget.NewDragAndDrop(append([]widget.DragAndDropOpt{
				widget.DragAndDropOpts.ContentsCreator(widgetcatalog.DragContents(widgetcatalog.Column(widgetcatalog.Line("Dragged"))))}, c.opts...)...)
			source := widget.NewContainer(widget.ContainerOpts.Opacity(c.opacity),
				widget.ContainerOpts.WidgetOpts(widget.Opts.MinSize(100, 40), widget.Opts.EnableDragAndDrop(dnd)))
			root := widget.NewContainer() // no layout: the source stays where it is put
			root.AddChild(source)
			source.SetLocation(image.Rect(40, 40, 140, 80))
			ui := &ebitenui.UI{Container: root, PrimaryTheme: themes.GetBasicDarkTheme()}
			pixels := func() []color.RGBA {
				return framePixels(ui, func() image.Point { return source.GetWidget().Rect.Min }, edge)
			}
			unfocused := pixels()
			ui.SetFocusedWidget(root.GetFocusers()[0])
			pixelsAre(t, "focused", edge, pixels()[:len(c.want)], c.want, nearRGBA)
			same := func(a, b color.RGBA) bool { return a == b }
			source.GetWidget().SetVisibility(widget.VisibilityHide)
			pixelsAre(t, "hidden", edge, pixels(), unfocused, same)
			source.GetWidget().SetVisibility(widget.VisibilityShow)
			ui.SetFocusedWidget(nil)
			pixelsAre(t, "unfocused", edge, pixels(), unfocused, same)
		})
	}
}
