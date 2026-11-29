package ebitenui_test

import (
	"fmt"
	"image"
	"testing"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/input"
	"github.com/ebitenui/ebitenui/uitest"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
)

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
