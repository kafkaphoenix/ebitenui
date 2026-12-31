package widget_test

import (
	"bytes"
	_ "embed"
	"fmt"
	img "image"
	"image/color"
	"math"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/input"
	"github.com/ebitenui/ebitenui/uitest"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/matryer/is"
)

// notoSans is the tests' font, Noto Sans Regular.
//
//go:embed testdata/fonts/notosans-regular.ttf
var notoSans []byte

type ValidatedRenderer interface {
	Validate()
	Render(screen *ebiten.Image)
}

type simpleWidget struct {
	widget          *widget.Widget
	preferredWidth  int
	preferredHeight int
}

func newSimpleWidget(preferredWidth int, preferredHeight int, ld any) *simpleWidget {
	return &simpleWidget{
		widget:          widget.NewWidget(widget.Opts.LayoutData(ld)),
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

// gone returns w out of its layout, with VisibilityNone.
func gone(w *simpleWidget) *simpleWidget {
	w.GetWidget().SetVisibility(widget.VisibilityNone)
	return w
}

// textTheme returns a theme of texts only: in the test font, white.
func textTheme(t *testing.T) *widget.Theme {
	t.Helper()
	return &widget.Theme{TextTheme: &widget.TextParams{Face: loadFont(t), Color: color.White}}
}

// testFace is the tests' face, Noto Sans at 20 pixels, made once.
var testFace = sync.OnceValues(func() (text.Face, error) {
	s, err := text.NewGoTextFaceSource(bytes.NewReader(notoSans))
	if err != nil {
		return nil, fmt.Errorf("the tests' font: %w", err)
	}
	return &text.GoTextFace{Source: s, Size: 20}, nil
})

// loadFont returns the tests' face, Noto Sans at 20 pixels, the same one
// for every test.
func loadFont(tb testing.TB) text.Face {
	tb.Helper()
	f, err := testFace()
	if err != nil {
		tb.Fatal(err)
	}
	return f
}

// newNineSliceEmpty returns a nine-slice that draws nothing.
func newNineSliceEmpty() *image.NineSlice {
	return image.NewNineSliceSimple(ebiten.NewImage(1, 1), 0, 0)
}

// emptyView returns a scroll container's images, all empty.
func emptyView() *widget.ScrollContainerImage {
	return &widget.ScrollContainerImage{Idle: newNineSliceEmpty(), Disabled: newNineSliceEmpty(), Mask: newNineSliceEmpty()}
}

// scrollView returns a scroll container of an empty content, its looks
// empty.
func scrollView(opts ...widget.Opt) *widget.ScrollContainer {
	return widget.NewScrollContainer(widget.NewContainer(), widget.ScrollContainerOpts.Image(emptyView()), widget.ScrollContainerOpts.WidgetOpts(opts...))
}

// emptySlider returns a scroll bar's images, all empty.
func emptySlider() *widget.SliderParams {
	return &widget.SliderParams{TrackImage: &widget.SliderTrackImage{}, HandleImage: &widget.ButtonImage{Idle: newNineSliceEmpty(), Pressed: newNineSliceEmpty()}}
}

// clearColors returns a list's entry colors, all clear.
func clearColors() *widget.ListEntryColor {
	c := color.Transparent
	return &widget.ListEntryColor{Unselected: c, Selected: c, DisabledUnselected: c, DisabledSelected: c, SelectedBackground: c, DisabledSelectedBackground: c}
}

func render(r ValidatedRenderer) {
	r.Validate()
	screen := ebiten.NewImage(1, 1)
	r.Render(screen)
	widgetOf(r).Queue().Run()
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

// changesSince returns how many changes count tells of since before.
func changesSince(count func() uint64, before uint64) int {
	n := count() - before
	if n > math.MaxInt32 {
		panic("far more changes than a test's updates mark")
	}
	return int(n)
}

// inUI gives w a UI of its own when it is in none, for what its widgets
// share, as a press one of them takes over.
func inUI(w any) { stateOf(w) }

// changer returns a driver of ui on a 640 by 480 screen and a runner of
// one frame in which change runs after the UI's update, before its draw, as
// a handler or a game's update after the UI's does.
func changer(t *testing.T, ui *ebitenui.UI) (*uitest.Driver, func(change func())) {
	t.Helper()
	var next func()
	drv := uitest.NewGame(t, 640, 480, func() {
		ui.Update()
		if next != nil {
			next()
			next = nil
		}
	}, ui.Draw)
	ui.Devices = drv.Devices
	return drv, func(change func()) {
		next = change
		drv.Frames(1)
	}
}

// relayoutAsked returns a reader of whether an update of w, or anything
// since the last read, asked w's UI to lay a tree out again, giving w a UI
// of its own when it is in none.
func relayoutAsked(w widget.Updater) func() bool {
	s := stateOf(w)
	return func() bool {
		w.Update(&widget.UpdateObject{})
		asked := len(s.Relayouts()) > 0
		s.ForgetRelayouts()
		return asked
	}
}

// testInput is the input of a widget's UI in a test, with the key focus,
// read from the stand-in devices a frame at a time.
type testInput struct {
	*input.State
	snap input.Snapshot
}

// current is the devices widgets in no ebitenui.UI read in the running test.
var current = &uitest.Devices{}

// devices returns a test's devices, which until it ends the widgets in no
// ebitenui.UI read too.
func devices(t testing.TB) *uitest.Devices {
	t.Helper()
	before := current
	current = &uitest.Devices{}
	t.Cleanup(func() { current = before })
	return current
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

// pointAt puts the pointer at p, the left button down or not, and runs an
// update of w, a widget in no UI.
func pointAt(w widget.Updater, d *uitest.Devices, p img.Point, down bool) {
	d.Cursor, d.Mouse[ebiten.MouseButtonLeft] = p, down
	updateOnce(w, &widget.UpdateObject{})
}

// clickAt presses the left button at p over w, a widget in no UI, for an
// update and lets go for another.
func clickAt(w widget.Updater, d *uitest.Devices, p img.Point) {
	pointAt(w, d, p, true)
	pointAt(w, d, p, false)
}

// label is the label of an entry that is a string: the string.
func label(e any) string { return entryOf[string](e) }

// entryOf returns e, an entry, row or value a test gave, as a T, or T's
// zero value if it is something else: for funcs without the test's T.
func entryOf[T any](e any) T {
	v, _ := e.(T)
	return v
}

// ints returns n entries, the ints 0 to n-1.
func ints(n int) []any {
	entries := make([]any, n)
	for i := range entries {
		entries[i] = i
	}
	return entries
}

// numbers returns n entries, the strings "0" to n-1.
func numbers(n int) []any {
	entries := make([]any, n)
	for i := range entries {
		entries[i] = strconv.Itoa(i)
	}
	return entries
}

// as returns x as a T, failing the test at once if it is something else;
// call it on the test's goroutine.
func as[T any](t testing.TB, x any) T {
	t.Helper()
	v, ok := x.(T)
	if !ok {
		t.Fatalf("%T, want %T", x, v)
	}
	return v
}

// updateOnce runs an update of w as its UI does: its input reads the
// stand-in devices, w updates with u, the input ends its frame and the
// events fired run.
func updateOnce(w widget.Updater, u *widget.UpdateObject) {
	in := inputOf(w)
	in.update()
	w.Update(u)
	in.after()
	widgetOf(w).Queue().Run()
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
	in.snap.Read(current)
	current.AfterUpdate()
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

// OnUpdate is called with its widget each update, shown or hidden, enabled
// or not.
func TestWidget_OnUpdate(t *testing.T) {
	is := is.New(t)
	var got []widget.HasWidget
	b := newButton(widget.ButtonOpts.WidgetOpts(widget.Opts.OnUpdate(func(w widget.HasWidget) { got = append(got, w) })))
	_, drv := column(t, b)
	b.GetWidget().Disabled = true
	drv.Frames(1)
	b.GetWidget().SetVisibility(widget.VisibilityHide)
	drv.Frames(1)
	is.Equal(len(got), 3)
	for _, w := range got {
		is.True(w == widget.HasWidget(b))
	}
}

// A widget tells of a release, and of a click, only for a press that began
// on it: released on it, a click; released off it, a release alone
// (Inside false); pressed off it and released on it, nothing. Either
// button.
func TestWidget_ReleaseAndClickForAPressOnIt(t *testing.T) {
	on, off := img.Pt(50, 40), img.Pt(150, 40)
	for button, b := range map[string]ebiten.MouseButton{"left": ebiten.MouseButtonLeft, "right": ebiten.MouseButtonRight} {
		for name, tc := range map[string]struct {
			press, release img.Point
			released       []bool // Inside, for each release told
			clicks         int
		}{
			"on, released on":  {on, on, []bool{true}, 1},
			"on, released off": {on, off, []bool{false}, 0},
			"off, released on": {off, on, nil, 0},
		} {
			t.Run(button+", "+name, func(t *testing.T) {
				is := is.New(t)
				var released []bool
				clicks := 0
				c := widget.NewCanvas(widget.CanvasOpts.WidgetOpts(
					widget.Opts.MouseButtonReleasedHandler(func(a *widget.MouseButtonReleasedEventArgs) { released = append(released, a.Inside) }),
					widget.Opts.MouseButtonClickedHandler(func(*widget.MouseButtonClickedEventArgs) { clicks++ })))
				c.Validate()
				c.SetLocation(img.Rect(20, 30, 120, 90))
				d := devices(t)
				for _, at := range []struct {
					p    img.Point
					down bool
				}{{tc.press, true}, {tc.release, true}, {tc.release, false}} {
					d.Cursor, d.Mouse[b] = at.p, at.down
					updateOnce(c, &widget.UpdateObject{})
				}
				is.Equal(released, tc.released)
				is.Equal(clicks, tc.clicks)
			})
		}
	}
}

// A press on a widget disabled, hidden or taken out of its UI as it goes
// clicks nothing and makes no long press, either button. Disabled, it
// tells of the release as it is let go; hidden, as it is let go, off it;
// out of its UI, as it is back, off it. Enabled, shown or back, it tells
// nothing more.
func TestWidget_APressEndsWithItsWidgetDisabledHiddenOrOutOfItsUI(t *testing.T) {
	for name, tc := range map[string]struct {
		lose, back func(root *widget.Container, c *widget.Canvas)
		inside     bool // the release told
	}{
		"disabled": {
			func(_ *widget.Container, c *widget.Canvas) { c.GetWidget().Disabled = true },
			func(_ *widget.Container, c *widget.Canvas) { c.GetWidget().Disabled = false },
			true,
		},
		"hidden": {
			func(_ *widget.Container, c *widget.Canvas) { c.GetWidget().SetVisibility(widget.VisibilityHide) },
			func(_ *widget.Container, c *widget.Canvas) { c.GetWidget().SetVisibility(widget.VisibilityShow) },
			false,
		},
		"out of its UI": {
			func(root *widget.Container, c *widget.Canvas) { root.RemoveChild(c) },
			func(root *widget.Container, c *widget.Canvas) { root.AddChild(c) },
			false,
		},
	} {
		for button, b := range map[string]ebiten.MouseButton{"left": ebiten.MouseButtonLeft, "right": ebiten.MouseButtonRight} {
			t.Run(name+", "+button, func(t *testing.T) {
				is := is.New(t)
				var root *widget.Container
				var released []bool
				clicks, long := 0, 0
				var c *widget.Canvas
				c = widget.NewCanvas(widget.CanvasOpts.Size(100, 60), widget.CanvasOpts.WidgetOpts(
					widget.Opts.LongPressDuration(time.Second/6),
					widget.Opts.MouseButtonPressedHandler(func(*widget.MouseButtonPressedEventArgs) { tc.lose(root, c) }),
					widget.Opts.MouseButtonReleasedHandler(func(a *widget.MouseButtonReleasedEventArgs) { released = append(released, a.Inside) }),
					widget.Opts.MouseButtonClickedHandler(func(*widget.MouseButtonClickedEventArgs) { clicks++ }),
					widget.Opts.MouseButtonLongPressedHandler(func(*widget.MouseButtonLongPressedEventArgs) { long++ })))
				ui, drv := column(t, c)
				root = as[*widget.Container](t, ui.Container)
				drv.Cursor, drv.Mouse[b] = center(c.GetWidget().Rect), true
				drv.Frames(20)             // past the long press
				is.Equal(len(released), 0) // held: not yet
				drv.Mouse[b] = false
				drv.Frames(3)
				tc.back(root, c)
				drv.Frames(3)
				is.Equal(released, []bool{tc.inside}) // once
				is.Equal(clicks, 0)
				is.Equal(long, 0)
			})
		}
	}
}
