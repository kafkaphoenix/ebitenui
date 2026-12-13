//go:build gpu

package gputest_test

import (
	"image"
	"image/color"
	"math"
	"testing"
	"time"

	"github.com/ebitenui/ebitenui"
	eimage "github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/internal/gputest"
	"github.com/ebitenui/ebitenui/themes"
	"github.com/ebitenui/ebitenui/uitest"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
)

// promptPixels is a prompt's pixels, 200 by 50 at 20, 20.
type promptPixels [200 * 50]color.RGBA

// A prompt draws its cap in its look's color, a box with round corners,
// and no ring until held; held, a ring around the cap
// from the middle of its top clockwise, at half its hold over the cap's
// right half only, then all round, drawing allocating nothing a frame.
func TestPrompt_DrawsItsRing(t *testing.T) {
	d := uitest.Use(t)
	p := widget.NewPrompt(widget.PromptOpts.Text("Pay respects"), widget.PromptOpts.Key(ebiten.KeyF, ""),
		widget.PromptOpts.Hold(time.Second))
	root := widget.NewContainer()
	root.AddChild(p)
	ui := &ebitenui.UI{Container: root, PrimaryTheme: themes.GetBasicDarkTheme(), KeyFocus: true}
	p.SetLocation(image.Rect(20, 20, 220, 70))
	allocs := -1.0
	frame := func(measure bool) (pixels promptPixels) {
		gputest.Frame(func(screen *ebiten.Image) {
			screen.Clear()
			ui.Update()
			ui.Draw(screen)
			if a := testing.AllocsPerRun(1, func() { p.Render(screen) }); measure && (allocs < 0 || a < allocs) {
				allocs = a
			}
			for y := range 50 {
				for x := range 200 {
					pixels[y*200+x] = screen.At(20+x, 20+y).(color.RGBA)
				}
			}
		})
		return pixels
	}
	frame(false)
	idle := frame(false)
	if got := idle[25*200+7]; got != (color.RGBA{255, 255, 255, 255}) { // inside the cap, left of its name
		t.Errorf("the cap: %v, want white", got)
	}
	ring := func(now promptPixels) (minX, maxX int) {
		minX, maxX = 200, -1
		for i := range now {
			if now[i] != idle[i] {
				minX, maxX = min(minX, i%200), max(maxX, i%200)
			}
		}
		return minX, maxX
	}
	d.Keys[ebiten.KeyF] = true
	var half promptPixels
	for i := range 30 {
		half = frame(i >= 20)
	}
	hMin, hMax := ring(half)
	capMin, capMax := -1, -1 // the cap's run of white across its middle
	for x := range 200 {
		if idle[25*200+x] == (color.RGBA{255, 255, 255, 255}) {
			if capMin < 0 {
				capMin = x
			}
			capMax = x
		} else if capMin >= 0 {
			break
		}
	}
	if middle := (capMin + capMax) / 2; hMin < middle-3 {
		t.Errorf("half held, the ring reaches %d, left of the cap's middle %d", hMin, middle)
	}
	white := func(x, y int) bool { return idle[y*200+x] == (color.RGBA{255, 255, 255, 255}) }
	capTop := 25
	for capTop > 0 && white(capMin+3, capTop-1) {
		capTop--
	}
	if white(capMin, capTop) || !white((capMin+capMax)/2, capTop) || !white(capMin, 25) {
		t.Error("the cap is not a box with round corners")
	}
	for _, dy := range []int{3, 4} { // the ring's room above the cap, empty while not held
		for _, dx := range []int{0, 1} {
			if got := idle[(capTop-dy)*200+(capMin+capMax)/2+dx]; got != (color.RGBA{}) {
				t.Errorf("not held, %v above the cap", got)
			}
		}
	}
	var full promptPixels
	for range 31 {
		full = frame(false)
	}
	fMin, fMax := ring(full)
	if hMax < 0 || fMax < 0 {
		t.Fatal("no ring drawn")
	}
	if fMin >= hMin-5 || fMax != hMax {
		t.Errorf("half held, the ring from %d to %d; held, from %d to %d: want it to reach left once held", hMin, hMax, fMin, fMax)
	}
	if allocs != 0 {
		t.Errorf("%v allocations a draw while held", allocs)
	}
}

// A prompt with a background draws it behind its cap and text, across
// its padding too; without one, nothing there.
func TestPrompt_DrawsItsBackground(t *testing.T) {
	blue := color.RGBA{0, 0, 255, 255}
	for _, c := range []struct {
		background bool
		want       color.RGBA
	}{{true, blue}, {false, color.RGBA{}}} {
		params := &widget.PromptParams{Padding: &widget.Insets{Left: 10, Top: 6, Right: 10, Bottom: 6}}
		if c.background {
			params.Background = eimage.NewNineSliceColor(blue)
		}
		p := widget.NewPrompt(widget.PromptOpts.Text("Speak"), widget.PromptOpts.Key(ebiten.KeyE, ""), widget.PromptOpts.Params(params))
		root := widget.NewContainer()
		root.AddChild(p)
		ui := &ebitenui.UI{Container: root, PrimaryTheme: themes.GetBasicDarkTheme()}
		p.SetLocation(image.Rect(20, 20, 220, 70))
		var corner color.Color
		for range 2 {
			gputest.Frame(func(screen *ebiten.Image) {
				screen.Clear()
				ui.Update()
				ui.Draw(screen)
				corner = screen.At(22, 22) // in the padding
			})
		}
		if corner != c.want {
			t.Errorf("with a background %v: %v in the padding, want %v", c.background, corner, c.want)
		}
	}
}

// A held gamepad prompt's ring goes round its round cap as a circle, not
// as a key's box with round corners: past the cap's bottom right on its
// diagonal, the corner of the ring's room left empty.
func TestPrompt_GamepadRingIsRound(t *testing.T) {
	d := uitest.Use(t)
	b := ebiten.StandardGamepadButtonRightLeft
	p := widget.NewPrompt(widget.PromptOpts.Text("Pay respects"), widget.PromptOpts.Button(b, "X"), widget.PromptOpts.Hold(time.Second))
	root := widget.NewContainer()
	root.AddChild(p)
	ui := &ebitenui.UI{Container: root, PrimaryTheme: themes.GetBasicDarkTheme(), KeyFocus: true}
	p.SetLocation(image.Rect(20, 20, 220, 70))
	d.Pads = make([]uitest.Pad, 1)
	var shot [80][80]color.RGBA
	frame := func() {
		gputest.Frame(func(screen *ebiten.Image) {
			screen.Clear()
			ui.Update()
			ui.Draw(screen)
			for y := range 80 {
				for x := range 80 {
					shot[y][x] = screen.At(x, y).(color.RGBA)
				}
			}
		})
	}
	frame()
	idle := shot
	var capBox image.Rectangle // what the cap covers, left of the text
	for y := range 80 {
		for x := range 70 {
			if idle[y][x] != (color.RGBA{}) {
				capBox = capBox.Union(image.Rect(x, y, x+1, y+1))
			}
		}
	}
	d.Pads[0].Buttons[b] = true
	for range 40 { // two thirds held: round past the bottom right
		frame()
	}
	c := capBox.Min.Add(capBox.Max).Div(2)
	along := (float64(capBox.Dy())/2 + 3.5) / math.Sqrt2 // the ring's middle, 3 wide and 2 out, on the diagonal
	on := c.Add(image.Pt(int(along), int(along)))
	if shot[on.Y][on.X] == idle[on.Y][on.X] {
		t.Errorf("no ring at %v, past the cap %v's bottom right", on, capBox)
	}
	corner := capBox.Inset(-5).Max.Sub(image.Pt(4, 4)) // in the ring's room
	if got := shot[corner.Y][corner.X]; got != (color.RGBA{}) {
		t.Errorf("%v at %v, in the corner of the ring's room: the ring a box", got, corner)
	}
}
