package widget_test

import (
	"bytes"
	_ "embed"
	img "image"
	"log"
	"sync"
	"testing"

	"github.com/ebitenui/ebitenui/widget"

	"github.com/ebitenui/ebitenui/event"
	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/input"
	"github.com/ebitenui/ebitenui/uitest"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

//go:embed testdata/fonts/notosans-regular.ttf
var data []byte

type ValidatedRenderer interface {
	Validate()
	Render(screen *ebiten.Image)
}

type simpleWidget struct {
	widget          *widget.Widget
	preferredWidth  int
	preferredHeight int
}

var loadFontOnce sync.Once
var fontFace2 text.Face

func newSimpleWidget(preferredWidth int, preferredHeight int, ld any) *simpleWidget {
	return &simpleWidget{
		widget:          widget.NewWidget(widget.WidgetOpts.LayoutData(ld)),
		preferredWidth:  preferredWidth,
		preferredHeight: preferredHeight,
	}
}

func (s *simpleWidget) GetWidget() *widget.Widget {
	return s.widget
}

func (s *simpleWidget) PreferredSize() (int, int) {
	return s.preferredWidth, s.preferredHeight
}

func (s *simpleWidget) SetLocation(rect img.Rectangle) {
	s.widget.Rect = rect
}

func (s *simpleWidget) Validate() {

}

func loadFont(t *testing.T) *text.Face {
	t.Helper()

	loadFontOnce.Do(func() {
		s, err := text.NewGoTextFaceSource(bytes.NewReader(data))
		if err != nil {
			log.Fatal(err)
		}

		fontFace2 = &text.GoTextFace{
			Source: s,
			Size:   20,
		}
	})

	return &fontFace2
}

func newImageEmpty(t *testing.T) *ebiten.Image {
	t.Helper()
	return newImageEmptySize(1, 1, t)
}

func newImageEmptySize(width int, height int, t *testing.T) *ebiten.Image {
	t.Helper()
	return ebiten.NewImage(width, height)
}

func newNineSliceEmpty(t *testing.T) *image.NineSlice {
	t.Helper()
	return image.NewNineSliceSimple(newImageEmpty(t), 0, 0)
}

func leftMouseButtonClick(w widget.HasWidget, t *testing.T) {
	t.Helper()
	w.GetWidget().MouseButtonClickedEvent.Fire(&widget.MouseButtonClickedEventArgs{
		Widget:  w.GetWidget(),
		Button:  ebiten.MouseButtonLeft,
		OffsetX: 0,
		OffsetY: 0,
	})

	event.ExecuteDeferred()
}

func leftMouseButtonPress(w widget.HasWidget, t *testing.T) {
	t.Helper()

	w.GetWidget().MouseButtonPressedEvent.Fire(&widget.MouseButtonPressedEventArgs{
		Widget:  w.GetWidget(),
		Button:  ebiten.MouseButtonLeft,
		OffsetX: 0,
		OffsetY: 0,
	})

	event.ExecuteDeferred()
}

func leftMouseButtonRelease(w widget.HasWidget, t *testing.T) {
	t.Helper()

	w.GetWidget().MouseButtonReleasedEvent.Fire(&widget.MouseButtonReleasedEventArgs{
		Widget:  w.GetWidget(),
		Button:  ebiten.MouseButtonLeft,
		OffsetX: 0,
		OffsetY: 0,
		Inside:  true,
	})

	event.ExecuteDeferred()
}

func render(r ValidatedRenderer, t *testing.T) {
	t.Helper()
	r.Validate()
	screen := ebiten.NewImage(1, 1)
	r.Render(screen)
	event.ExecuteDeferred()
}

// point moves the stand-in pointer to x, y with the left button down or
// not, and updates the input with it, as a frame does before its widgets
// update: a button goes down or comes up in the first update after.
func point(d *uitest.Devices, x, y int, down bool) {
	d.Cursor = img.Pt(x, y)
	d.Mouse[ebiten.MouseButtonLeft] = down
	input.Update()
}

// changesOf gives w the state of a UI of its own, as a UI gives the top of
// its trees, and returns a reader of the changes w and the widgets under
// it mark there by themselves, those UI.Changed tells of.
func changesOf(w widget.HasWidget) func() uint64 {
	s := &widget.UIState{}
	w.GetWidget().SetUIState(s)
	return s.Changes
}

// inUI gives w the state of a UI of its own, as a UI gives the top of its
// trees, for what its widgets share, as a press one of them takes over.
func inUI(w widget.HasWidget) { changesOf(w) }
