package widget_test

import (
	"bytes"
	_ "embed"
	"fmt"
	img "image"
	"image/color"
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

// emptyView returns a scroll container's images, all empty.
func emptyView(t *testing.T) *widget.ScrollContainerImage {
	t.Helper()
	return &widget.ScrollContainerImage{Idle: newNineSliceEmpty(t), Disabled: newNineSliceEmpty(t), Mask: newNineSliceEmpty(t)}
}

// emptySlider returns a scroll bar's images, all empty.
func emptySlider(t *testing.T) *widget.SliderParams {
	t.Helper()
	return &widget.SliderParams{TrackImage: &widget.SliderTrackImage{}, HandleImage: &widget.ButtonImage{Idle: newNineSliceEmpty(t), Pressed: newNineSliceEmpty(t)}}
}

// clearColors returns a list's entry colors, all clear.
func clearColors() *widget.ListEntryColor {
	c := color.Transparent
	return &widget.ListEntryColor{Unselected: c, Selected: c, DisabledUnselected: c, DisabledSelected: c, SelectedBackground: c, DisabledSelectedBackground: c}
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

// widgetOf returns w's widget: w itself, or a widget's.
func widgetOf(w any) *widget.Widget {
	switch w := w.(type) {
	case *widget.Widget:
		return w
	case widget.HasWidget:
		return w.GetWidget()
	}
	panic(fmt.Sprintf("%T has no widget", w))
}

// stateOf returns the state of the UI w is in, giving the top of its tree
// one of its own when it is in none, as a UI gives the top of its trees;
// w is a widget or has one.
func stateOf(w any) *widget.UIState {
	if s := widgetOf(w).UIStateOf(); s != nil {
		return s
	}
	top := widgetOf(w)
	for top.Parent() != nil {
		top = top.Parent()
	}
	s := &widget.UIState{}
	top.SetUIState(s)
	return s
}

// changesOf returns a reader of the changes w and the widgets in its UI
// mark there by themselves, those UI.Changed tells of, giving it a UI of
// its own when it is in none.
func changesOf(w any) func() uint64 { return stateOf(w).Changes }

// inUI gives w a UI of its own when it is in none, for what its widgets
// share, as a press one of them takes over.
func inUI(w any) { stateOf(w) }

// testInput is the input of a widget's UI in a test, with the key focus,
// read from the stand-in devices a frame at a time.
type testInput struct {
	*input.State
	snap input.Snapshot
}

// inputOf returns the input of w's UI, giving it a UI of its own when it is
// in none.
func inputOf(w any) *testInput {
	in := stateOf(w).Input()
	in.KeyFocus = true
	return &testInput{State: in}
}

// center returns r's middle.
func center(r img.Rectangle) img.Point { return img.Pt((r.Min.X+r.Max.X)/2, (r.Min.Y+r.Max.Y)/2) }

// updateOnce runs an update of w as its UI does: its input reads the
// stand-in devices, w updates with u, the input ends its frame and the
// deferred events run.
func updateOnce(w widget.Updater, u *widget.UpdateObject) {
	in := inputOf(w)
	in.update()
	w.Update(u)
	in.after()
	event.ExecuteDeferred()
}

// updateAllocs returns the allocations of an update of w, as its UI runs
// it (its input's frame around it, one UpdateObject for every update), on
// average over 100.
func updateAllocs(w widget.Updater) float64 {
	u := &widget.UpdateObject{}
	in := inputOf(w)
	return testing.AllocsPerRun(100, func() {
		in.update()
		w.Update(u)
		in.after()
	})
}

// update starts a frame of the input, reading the stand-in devices, as a
// UI's update does before its widgets update.
func (in *testInput) update() {
	in.snap.Read()
	in.Update(&in.snap)
}

// after ends the frame: what was typed, turned and scrolled goes.
func (in *testInput) after() { in.AfterUpdate() }

// point moves the stand-in pointer to x, y with the left button down or
// not, and starts a frame of the input with it: a button goes down or
// comes up in the first update after.
func (in *testInput) point(d *uitest.Devices, x, y int, down bool) {
	d.Cursor = img.Pt(x, y)
	d.Mouse[ebiten.MouseButtonLeft] = down
	in.update()
}
