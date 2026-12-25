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
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

// promptPixels is a prompt's pixels, 200 by 50 at 20, 20.
type promptPixels [200 * 50]color.RGBA

// at returns the pixel at x, y of the prompt.
func (p *promptPixels) at(x, y int) color.RGBA { return p[y*200+x] }

// white reports whether the pixel at x, y of the prompt is white.
func (p *promptPixels) white(x, y int) bool { return p.at(x, y) == color.RGBA{255, 255, 255, 255} }

// whiteRun returns the first and last x of the first run of white across
// row y, -1 for none.
func (p *promptPixels) whiteRun(y int) (from, to int) {
	from, to = -1, -1
	for x := range 200 {
		switch {
		case p.white(x, y):
			if from < 0 {
				from = x
			}
			to = x
		case from >= 0:
			return from, to
		}
	}
	return from, to
}

// changedAcross returns the leftmost and rightmost x where p differs from
// was; to is -1 where nothing differs.
func (p *promptPixels) changedAcross(was *promptPixels) (from, to int) {
	from, to = 200, -1
	for i := range p {
		if p[i] != was[i] {
			from, to = min(from, i%200), max(to, i%200)
		}
	}
	return from, to
}

// promptScreen draws a UI with a prompt at 20, 20, 200 by 50, a frame at a
// time, keeping the fewest allocations of the prompt's draw in the frames
// measured: -1 until one is.
type promptScreen struct {
	ui     *ebitenui.UI
	p      *widget.Prompt
	allocs float64
}

// frame draws a frame and returns the prompt's pixels, measuring the
// prompt's draw if measure.
func (s *promptScreen) frame(measure bool) (pixels promptPixels) {
	gputest.Frame(func(screen *ebiten.Image) {
		screen.Clear()
		s.ui.Update()
		s.ui.Draw(screen)
		if a := testing.AllocsPerRun(1, func() { s.p.Render(screen) }); measure && (s.allocs < 0 || a < s.allocs) {
			s.allocs = a
		}
		for y := range 50 {
			for x := range 200 {
				pixels[y*200+x] = gputest.RGBA(screen, 20+x, 20+y)
			}
		}
	})
	return pixels
}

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
	s := &promptScreen{ui: &ebitenui.UI{Container: root, PrimaryTheme: themes.GetBasicDarkTheme(), KeyFocus: true}, p: p, allocs: -1}
	p.SetLocation(image.Rect(20, 20, 220, 70))
	s.frame(false)
	idle := s.frame(false)
	if !idle.white(7, 25) { // inside the cap, left of its name
		t.Errorf("the cap: %v, want white", idle.at(7, 25))
	}
	d.Keys[ebiten.KeyF] = true
	var half promptPixels
	for i := range 30 {
		half = s.frame(i >= 20)
	}
	hMin, hMax := half.changedAcross(&idle)
	capMin, capMax := idle.whiteRun(25) // the cap's run of white across its middle
	middle := (capMin + capMax) / 2
	if hMin < middle-3 {
		t.Errorf("half held, the ring reaches %d, left of the cap's middle %d", hMin, middle)
	}
	capTop := 25
	for capTop > 0 && idle.white(capMin+3, capTop-1) {
		capTop--
	}
	if idle.white(capMin, capTop) || !idle.white(middle, capTop) || !idle.white(capMin, 25) {
		t.Error("the cap is not a box with round corners")
	}
	for _, above := range []image.Point{{0, 3}, {1, 3}, {0, 4}, {1, 4}} { // the ring's room above the cap, empty while not held
		if got := idle.at(middle+above.X, capTop-above.Y); got != (color.RGBA{}) {
			t.Errorf("not held, %v above the cap", got)
		}
	}
	var full promptPixels
	for range 31 {
		full = s.frame(false)
	}
	fMin, fMax := full.changedAcross(&idle)
	if hMax < 0 || fMax < 0 {
		t.Fatal("no ring drawn")
	}
	if fMin >= hMin-5 || fMax != hMax {
		t.Errorf("half held, the ring from %d to %d; held, from %d to %d: want it to reach left once held", hMin, hMax, fMin, fMax)
	}
	if s.allocs != 0 {
		t.Errorf("%v allocations a draw while held", s.allocs)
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

// A disabled prompt fills its cap and draws its text in its disabled
// colors, its own or the basic theme's, a label's grey: drawn as a prompt
// always in those colors is; enabled again, in its colors. Its texts
// cached or not.
func TestPrompt_DisabledColors(t *testing.T) {
	d := uitest.Use(t)
	d.Cursor = image.Pt(600, 400) // away
	slate, grey := color.NRGBA{90, 110, 130, 255}, color.NRGBA{122, 122, 122, 255}
	prompt := func(params *widget.PromptParams) widget.PreferredSizeLocateableWidget {
		return widget.NewPrompt(widget.PromptOpts.Text("Rest"), widget.PromptOpts.Key(ebiten.KeyR, ""),
			widget.PromptOpts.Params(params))
	}
	for name, c := range map[string]struct {
		look     *widget.PromptParams
		disabled color.Color
	}{
		"its own":     {&widget.PromptParams{CapColor: color.White, TextColor: color.White, DisabledCapColor: slate, DisabledTextColor: slate}, slate},
		"the theme's": {&widget.PromptParams{}, grey},
	} {
		always := &widget.PromptParams{CapColor: c.disabled, TextColor: c.disabled, DisabledCapColor: c.disabled, DisabledTextColor: c.disabled}
		for _, cached := range []bool{false, true} {
			alike := disabledAlike(prompt(c.look), prompt(always), cached)
			if alike != [3]bool{false, true, false} {
				t.Errorf("%s, cached %v: drawn alike enabled, disabled, enabled again: %v", name, cached, alike)
			}
		}
	}
}

// A prompt fills its cap in its cap's color; disabled, without disabled
// colors, its own or a theme's, it draws in its colors.
func TestPrompt_DisabledInItsColors(t *testing.T) {
	face := text.Face(uitest.Face(13))
	blue := color.RGBA{40, 90, 200, 255}
	p := widget.NewPrompt(widget.PromptOpts.Text("Rest"), widget.PromptOpts.Key(ebiten.KeyR, ""),
		widget.PromptOpts.Params(&widget.PromptParams{CapFace: &face, TextFace: &face, CapColor: blue}))
	root := widget.NewContainer()
	root.AddChild(p)
	s := &promptScreen{ui: &ebitenui.UI{Container: root}, p: p, allocs: -1}
	p.SetLocation(image.Rect(20, 20, 220, 70))
	s.frame(false)
	enabled := s.frame(false)
	if got := enabled.at(3, 25); got != blue { // inside the cap
		t.Fatalf("the cap: %v, want %v", got, blue)
	}
	p.GetWidget().Disabled = true
	if s.frame(false) != enabled {
		t.Error("disabled, drawn otherwise than enabled")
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
					shot[y][x] = gputest.RGBA(screen, x, y)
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
