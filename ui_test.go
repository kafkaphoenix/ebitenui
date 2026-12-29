package ebitenui_test

import (
	"fmt"
	"image"
	"image/color"
	"image/gif"
	"testing"

	"github.com/ebitenui/ebitenui"
	eimage "github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/input"
	"github.com/ebitenui/ebitenui/uitest"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/matryer/is"
)

// goFace returns Go Regular at size, as the widgets' options take a face.
func goFace(size float64) *text.Face {
	var face text.Face = uitest.Face(size)
	return &face
}

// The render hooks run around the container: the windows under it draw,
// then the pre-render hook, the container, the post-render hook, and the
// windows over it.
func TestUI_RenderHooksAroundTheContainer(t *testing.T) {
	is := is.New(t)
	var order []string
	drawn := func(name string) *widget.Canvas {
		return widget.NewCanvas(widget.CanvasOpts.DrawFunc(func(*ebiten.Image, image.Rectangle) { order = append(order, name) }))
	}
	root := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout()))
	root.AddChild(drawn("container"))
	ui := &ebitenui.UI{Container: root,
		PreRenderHook:  func(*ebiten.Image) { order = append(order, "pre") },
		PostRenderHook: func(*ebiten.Image) { order = append(order, "post") },
	}
	for _, w := range []struct {
		name  string
		layer int
	}{{"under", -1}, {"over", 0}} {
		contents := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout()))
		contents.AddChild(drawn(w.name))
		ui.AddWindow(widget.NewWindow(widget.WindowOpts.Contents(contents), widget.WindowOpts.DrawLayer(w.layer),
			widget.WindowOpts.Location(image.Rect(0, 0, 64, 64))))
	}
	drv := uitest.New(t, 320, 240, ui.Update, ui.Draw)
	drv.Frames(1)
	is.Equal(order, []string{"under", "pre", "container", "post", "over"})
}

// benchDevices are the devices BenchmarkUIs reads: idle, a key and the
// mouse held, four gamepads pushed, five fingers down.
func benchDevices() []struct {
	name string
	set  func(*uitest.Devices)
} {
	return []struct {
		name string
		set  func(*uitest.Devices)
	}{
		{"idle", func(*uitest.Devices) {}},
		{"keys", func(d *uitest.Devices) {
			d.Keys[ebiten.KeyA], d.Keys[ebiten.KeyShift] = true, true
			d.Mouse[ebiten.MouseButtonLeft], d.Cursor = true, image.Pt(10, 10)
		}},
		{"pads", func(d *uitest.Devices) {
			d.Pads = make([]uitest.Pad, 4)
			for i := range d.Pads {
				d.Pads[i].Buttons[ebiten.StandardGamepadButtonRightBottom] = true
				d.Pads[i].Axes[ebiten.StandardGamepadAxisLeftStickHorizontal] = 0.7
			}
		}},
		{"touches", func(d *uitest.Devices) {
			d.Touches = []image.Point{{10, 10}, {20, 20}, {30, 30}, {40, 40}, {50, 50}}
		}},
	}
}

// BenchmarkUIs updates n empty UIs a frame, the first with the key focus,
// as a game with several UIs does: with the devices read once for all of
// them (shared, UpdateFrom) or by each (own, Update), for each of
// benchDevices. It reports the frame's time per UI.
func BenchmarkUIs(b *testing.B) {
	for _, dev := range benchDevices() {
		for _, n := range []int{1, 10, 100, 1000} {
			for _, mode := range []string{"shared", "own"} {
				b.Run(fmt.Sprintf("%s/%d/%s", dev.name, n, mode), func(b *testing.B) {
					dev.set(uitest.Use(b))
					benchUIs(b, n, mode == "shared")
				})
			}
		}
	}
}

// benchUIs updates n UIs a frame, after their first update.
func benchUIs(b *testing.B, n int, shared bool) {
	uis := make([]*ebitenui.UI, n)
	for i := range uis {
		uis[i] = &ebitenui.UI{Container: widget.NewContainer(), KeyFocus: i == 0}
		uis[i].Update() // its first update, setting it up
	}
	var snap input.Snapshot
	update := func() {
		for _, u := range uis {
			u.Update()
		}
	}
	if shared {
		update = func() {
			snap.Read()
			for _, u := range uis {
				u.UpdateFrom(&snap)
			}
		}
	}
	b.ReportAllocs()
	for b.Loop() {
		update()
	}
	b.ReportMetric(float64(b.Elapsed().Nanoseconds())/float64(b.N)/float64(n), "ns/UI")
}

// A UI reports a change of its picture that no input made, here a
// focused text input's caret blinking every 27 updates, in the update it
// happens, and none in the updates between.
func TestUIChangedAsTheCaretBlinks(t *testing.T) {
	ui, _ := inputUI("")
	ui.KeyFocus = true
	d := uitest.New(t, 200, 50, ui.Update, ui.Draw)
	d.Frames(3)
	ui.Changed() // what the frames so far did

	var changedAt []int
	for i := range 60 {
		d.Frames(1)
		if ui.Changed() {
			changedAt = append(changedAt, i)
		}
	}
	if len(changedAt) != 2 || changedAt[1]-changedAt[0] != 27 {
		t.Errorf("over 60 updates the UI changed by itself at %v, want twice, 27 updates apart", changedAt)
	}
}

// changedOver runs n frames and returns those, counted from 0, in which
// the UI changed by itself.
func changedOver(d *uitest.Driver, ui *ebitenui.UI, n int) []int {
	ui.Changed() // what came before
	var at []int
	for i := range n {
		d.Frames(1)
		if ui.Changed() {
			at = append(at, i)
		}
	}
	return at
}

// A window coming in changes the picture each update of its transition,
// and no more once it is in.
func TestUIChangedAsAWindowComesIn(t *testing.T) {
	ui := &ebitenui.UI{KeyFocus: true, Container: widget.NewContainer()}
	d := uitest.New(t, 200, 100, ui.Update, ui.Draw)
	d.Frames(1)
	w := widget.NewWindow(
		widget.WindowOpts.Contents(widget.NewContainer(widget.ContainerOpts.WidgetOpts(widget.Opts.MinSize(50, 50)))),
		widget.WindowOpts.Location(image.Rect(10, 10, 60, 60)),
		widget.WindowOpts.Transition(widget.WindowTransition{Duration: 8}),
	)
	ui.AddWindow(w)
	if at := changedOver(d, ui, 20); len(at) != 8 || at[0] != 0 || at[7] != 7 {
		t.Errorf("as the window came in over 8 updates, the UI changed by itself at %v", at)
	}
}

// A GIF changes the picture as it moves to its next frame: every 3
// updates for frames of 50 ms.
func TestUIChangedAsAGIFPlays(t *testing.T) {
	picture := func() *image.Paletted {
		return image.NewPaletted(image.Rect(0, 0, 2, 2), color.Palette{color.Black, color.White})
	}
	g := widget.NewGraphic(widget.GraphicOpts.GIF(&gif.GIF{Image: []*image.Paletted{picture(), picture()}, Delay: []int{5, 5}}))
	root := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout()))
	root.AddChild(g)
	ui := &ebitenui.UI{KeyFocus: true, Container: root}
	d := uitest.New(t, 100, 100, ui.Update, ui.Draw)
	d.Frames(1)
	if at := changedOver(d, ui, 12); len(at) != 4 || at[1]-at[0] != 3 {
		t.Errorf("over 12 updates of frames of 3 updates, the UI changed by itself at %v", at)
	}
}

// A tooltip showing, the pointer resting on its widget, changes the
// picture once, as it shows.
func TestUIChangedAsATooltipShows(t *testing.T) {
	tip := widget.NewToolTip(widget.ToolTipOpts.Content(widget.NewContainer(widget.ContainerOpts.WidgetOpts(widget.Opts.MinSize(20, 10)))))
	target := widget.NewContainer(widget.ContainerOpts.WidgetOpts(widget.Opts.MinSize(80, 40), widget.Opts.ToolTip(tip)))
	root := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout()))
	root.AddChild(target)
	ui := &ebitenui.UI{KeyFocus: true, Container: root}
	d := uitest.New(t, 200, 100, ui.Update, ui.Draw)
	d.Frames(1)
	d.Cursor = image.Pt(20, 20)
	if at := changedOver(d, ui, 10); len(at) != 1 {
		t.Errorf("as the tooltip showed, the UI changed by itself at %v, want once", at)
	}
}

// A list let go of while dragged glides on, changing the picture each
// update, until it stops.
func TestUIChangedAsAListGlides(t *testing.T) {
	content := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout(widget.RowLayoutOpts.Direction(widget.DirectionVertical))))
	for range 40 {
		content.AddChild(widget.NewContainer(widget.ContainerOpts.WidgetOpts(widget.Opts.MinSize(80, 20))))
	}
	empty := eimage.NewNineSliceColor(color.Transparent)
	scroll := widget.NewScrollContainer(
		widget.ScrollContainerOpts.Content(content),
		widget.ScrollContainerOpts.Image(&widget.ScrollContainerImage{Idle: empty, Mask: empty}),
		widget.ScrollContainerOpts.DragToScroll(),
		widget.ScrollContainerOpts.WidgetOpts(widget.Opts.MinSize(100, 100), widget.Opts.LayoutData(widget.RowLayoutData{MaxHeight: 100})),
	)
	root := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout()))
	root.AddChild(scroll)
	ui := &ebitenui.UI{KeyFocus: true, Container: root}
	d := uitest.New(t, 200, 200, ui.Update, ui.Draw)
	d.Frames(1)
	d.Cursor = image.Pt(50, 90)
	d.Mouse[ebiten.MouseButtonLeft] = true
	for y := 90; y >= 30; y -= 20 { // a fast drag up
		d.Cursor = image.Pt(50, y)
		d.Frames(1)
	}
	d.Mouse[ebiten.MouseButtonLeft] = false
	d.Frames(1)
	at := changedOver(d, ui, 200) // a glide slows by 5% an update: some 70 updates
	if len(at) < 3 || at[0] != 0 || at[len(at)-1] != len(at)-1 {
		t.Fatalf("let go of while dragged, the list changed by itself at %v, want every update from the first until it stops", at)
	}
	if len(at) == 200 {
		t.Errorf("the list still glided 200 updates after it was let go of")
	}
}

// Two UIs side by side each report their own widgets' changes: a canvas
// marked changed in one changes no other, nor does a window coming in.
func TestUIChangedOwnWidgetsOnly(t *testing.T) {
	canvas := widget.NewCanvas()
	a := &ebitenui.UI{KeyFocus: true, Container: widget.NewContainer()}
	a.Container.AddChild(canvas)
	b := &ebitenui.UI{KeyFocus: true, Container: widget.NewContainer()}
	screen := ebiten.NewImage(200, 200)
	for _, ui := range []*ebitenui.UI{a, b} {
		ui.Update()
		ui.Draw(screen)
		ui.Changed()
	}

	canvas.MarkChanged()
	if !a.Changed() || b.Changed() {
		t.Error("a canvas marked changed changed another UI, or not its own")
	}
	w := widget.NewWindow(widget.WindowOpts.Contents(widget.NewContainer()),
		widget.WindowOpts.Transition(widget.WindowTransition{Duration: 4, In: widget.WindowMotion{Offset: image.Pt(0, 40)}}))
	w.SetLocation(image.Rect(0, 0, 100, 50))
	b.AddWindow(w)
	b.Update()
	if a.Changed() || !b.Changed() {
		t.Error("a window coming in changed another UI, or not its own")
	}
}

// A UI tells its DeviceHandler as the player switches device, once a
// switch, and its GamepadsHandler as a gamepad connects or disconnects,
// with how many are connected; the last gone, the device is the keyboard
// and mouse again.
func TestUI_DeviceHandlers(t *testing.T) {
	is := is.New(t)
	d := uitest.Use(t)
	var devices []input.Device
	type pads struct {
		n         int
		connected bool
	}
	var told []pads
	ui := &ebitenui.UI{Container: widget.NewContainer(), KeyFocus: true,
		DeviceHandler:   func(dv input.Device) { devices = append(devices, dv) },
		GamepadsHandler: func(n int, connected bool) { told = append(told, pads{n, connected}) },
	}
	ui.Update()
	is.Equal(len(devices)+len(told), 0) // nothing yet
	d.Pads = make([]uitest.Pad, 1)
	ui.Update()
	is.Equal(told, []pads{{1, true}})
	d.Pads[0].Buttons[ebiten.StandardGamepadButtonRightBottom] = true
	ui.Update()
	ui.Update()
	is.Equal(devices, []input.Device{input.DeviceGamepad}) // once
	d.Pads = nil
	ui.Update()
	is.Equal(told, []pads{{1, true}, {0, false}})
	is.Equal(devices, []input.Device{input.DeviceGamepad, input.DeviceKeyboardMouse})
}

// A UI given the game's device follows it, not its own input: a gamepad's
// button or the pointer switch nothing, the game's switch is told once,
// and it needs no key focus.
func TestUI_DeviceFromTheGame(t *testing.T) {
	is := is.New(t)
	d := uitest.Use(t)
	d.Pads = make([]uitest.Pad, 1)
	game := input.DeviceKeyboardMouse
	var devices []input.Device
	ui := &ebitenui.UI{Container: widget.NewContainer(), KeyFocus: true,
		Device:        func() input.Device { return game },
		DeviceHandler: func(dv input.Device) { devices = append(devices, dv) },
	}
	ui.Update()
	d.Pads[0].Buttons[ebiten.StandardGamepadButtonRightBottom] = true // the UI's own rule: the gamepad
	ui.Update()
	is.Equal(ui.Input().LastDevice(), input.DeviceKeyboardMouse)
	is.Equal(len(devices), 0)

	game = input.DeviceGamepad
	ui.Update()
	d.Cursor = image.Pt(7, 7) // the UI's own rule: the keyboard and mouse
	ui.Update()
	is.Equal(ui.Input().LastDevice(), input.DeviceGamepad)
	is.Equal(devices, []input.Device{input.DeviceGamepad}) // once

	ui.KeyFocus = false
	game = input.DeviceKeyboardMouse
	ui.Update()
	game = input.DeviceGamepad
	ui.Update()
	is.Equal(devices, []input.Device{input.DeviceGamepad, input.DeviceKeyboardMouse, input.DeviceGamepad})
}

// A UI drawn on an image of the game's, which the game draws to the
// screen enlarged and moved (ScreenTransform), takes the pointer and the
// fingers where it shows: on the screen where the button shows, a click
// or a tap clicks it, while the button's place in the UI's own pixels
// clicks nothing. Without a transform, the two are one.
func TestUI_ScreenTransform(t *testing.T) {
	is := is.New(t)

	clicks := 0
	b := focusButton(image.Rect(10, 10, 50, 30), widget.ButtonOpts.ClickedHandler(func(*widget.ButtonClickedEventArgs) { clicks++ }))
	ui := focusUI(b)
	var g ebiten.GeoM
	g.Scale(2, 2)
	g.Translate(100, 50)
	ui.ScreenTransform = g
	d := uitest.New(t, 400, 300, ui.Update, ui.Draw)
	d.Frames(1)

	d.Click(image.Pt(30, 20)) // the button's place in the UI
	is.Equal(clicks, 0)
	d.Click(image.Pt(100+2*30, 50+2*20)) // where it shows on the screen
	is.Equal(clicks, 1)
	d.Tap(image.Pt(100+2*12, 50+2*28)) // a finger, near its corner
	is.Equal(clicks, 2)
	d.Tap(image.Pt(100+2*52, 50+2*20)) // past its right edge
	is.Equal(clicks, 2)

	ui.ScreenTransform = ebiten.GeoM{}
	d.Click(image.Pt(30, 20))
	is.Equal(clicks, 3)

	var flat ebiten.GeoM
	flat.Scale(0, 0) // can't be undone: the pointer as is
	ui.ScreenTransform = flat
	d.Click(image.Pt(30, 20))
	is.Equal(clicks, 4)
}

// A UI keeps the size of the screen it last drew on.
func TestUI_KeepsItsScreenSize(t *testing.T) {
	is := is.New(t)
	ui := &ebitenui.UI{Container: widget.NewContainer()}
	ui.Update()
	ui.Draw(ebiten.NewImage(320, 240))
	is.Equal(ui.Input().Size(), image.Pt(320, 240))
}

// A UI's cursor updater gives its pointer in place of the devices: its
// press clicks the button under it, the devices holding nothing.
func TestUI_CursorUpdaterGivesThePointer(t *testing.T) {
	is := is.New(t)
	ui, clicks := buttonUI(image.Rect(0, 0, 100, 50))
	p := &uitest.Pointer{At: image.Pt(50, 25)}
	ui.CursorUpdater = p
	drv := uitest.New(t, 200, 100, ui.Update, ui.Draw)
	drv.Frames(1)
	p.Down = true
	drv.Frames(1)
	p.Down = false
	drv.Frames(1)
	is.Equal(*clicks, 1)
}
