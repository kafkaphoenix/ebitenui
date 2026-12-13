//go:build gpu

package gputest_test

import (
	"image"
	"testing"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/internal/gputest"
	"github.com/ebitenui/ebitenui/themes"
	"github.com/ebitenui/ebitenui/uitest"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
)

// overflowDrawn draws a long text at 10, 10, 100 by 30, with overflow and
// positioned at h, in the dark theme's UI, its texts cached or not, for
// frames frames, and reports whether any of its glyphs drew left of x 10
// or right of x 110, whether any drew inside, where (the sum of the x of
// each pixel drawn), and the fewest allocations of a draw in its last ten
// frames: Ebitengine's queue of draws grows now and then.
func overflowDrawn(overflow widget.TextOverflow, h widget.TextPosition, cached bool, frames int) (outside, inside bool, ink int, allocs float64) {
	allocs = -1
	txt := widget.NewText(widget.TextOpts.TextLabel("A title far too long for its room"), widget.TextOpts.Overflow(overflow),
		widget.TextOpts.Marquee(120, 0), widget.TextOpts.Position(h, widget.TextPositionCenter))
	root := widget.NewContainer()
	root.AddChild(txt)
	ui := &ebitenui.UI{Container: root, PrimaryTheme: themes.GetBasicDarkTheme(), TextCache: cached}
	txt.SetLocation(image.Rect(10, 10, 110, 40))
	for i := range frames {
		gputest.Frame(func(screen *ebiten.Image) {
			screen.Clear()
			ui.Update()
			ui.Draw(screen)
			if i >= frames-10 {
				if a := testing.AllocsPerRun(1, func() { txt.Render(screen) }); allocs < 0 || a < allocs {
					allocs = a
				}
			}
			if i == frames-1 {
				outside, inside, ink = inkAround(screen, image.Rect(10, 10, 110, 40))
			}
		})
	}
	return outside, inside, ink, allocs
}

// inkAround reports whether anything is drawn on screen in r's rows left or
// right of r, up to x 300, whether anything is in r, and the sum of the x
// of each pixel drawn in r.
func inkAround(screen *ebiten.Image, r image.Rectangle) (outside, inside bool, ink int) {
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := range 300 {
			if _, _, _, a := screen.At(x, y).RGBA(); a == 0 {
				continue
			}
			if x < r.Min.X || x >= r.Max.X {
				outside = true
			} else {
				inside, ink = true, ink+x
			}
		}
	}
	return outside, inside, ink
}

// A marquee draws only within its room as it scrolls, its start gone past
// its room's left, what shows moving on, its text cached or not,
// allocating nothing a frame; a text without overflow draws past it.
func TestText_MarqueeClips(t *testing.T) {
	uitest.Use(t) // devices with the window focused: the marquee scrolls
	if outside, _, _, _ := overflowDrawn(widget.TextOverflowNone, widget.TextPositionStart, false, 2); !outside {
		t.Fatal("a text without overflow drew within its room: the check sees nothing")
	}
	for _, cached := range []bool{false, true} {
		_, _, still, _ := overflowDrawn(widget.TextOverflowMarquee, widget.TextPositionStart, cached, 2)
		outside, inside, ink, allocs := overflowDrawn(widget.TextOverflowMarquee, widget.TextPositionStart, cached, 30)
		if outside || !inside {
			t.Errorf("texts cached %v: drawn outside %v, inside %v", cached, outside, inside)
		}
		if ink == still {
			t.Errorf("texts cached %v: the same shows as it scrolls", cached)
		}
		if allocs != 0 {
			t.Errorf("texts cached %v: %v allocations a draw", cached, allocs)
		}
	}
}

// A marquee starts at its start whatever its position: centered, it draws
// as at the start until it scrolls.
func TestText_MarqueeFromItsStart(t *testing.T) {
	for _, cached := range []bool{false, true} {
		_, _, start, _ := overflowDrawn(widget.TextOverflowMarquee, widget.TextPositionStart, cached, 2)
		_, _, centered, _ := overflowDrawn(widget.TextOverflowMarquee, widget.TextPositionCenter, cached, 2)
		if centered != start {
			t.Errorf("texts cached %v: centered drawn elsewhere than at the start", cached)
		}
	}
}

// An ellipsis's cut line draws within its room, centered or at its end.
func TestText_EllipsisWithinItsRoom(t *testing.T) {
	for _, h := range []widget.TextPosition{widget.TextPositionStart, widget.TextPositionCenter, widget.TextPositionEnd} {
		if outside, inside, _, _ := overflowDrawn(widget.TextOverflowEllipsis, h, false, 2); outside || !inside {
			t.Errorf("positioned %v: drawn outside %v, inside %v", h, outside, inside)
		}
	}
}
