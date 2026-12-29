//go:build gpu

package gputest_test

import (
	"image"
	"image/color"
	"testing"

	"github.com/ebitenui/ebitenui"
	eimage "github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/internal/gputest"
	"github.com/ebitenui/ebitenui/themes"
	"github.com/ebitenui/ebitenui/uitest"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
)

var (
	trackRed   = color.RGBA{255, 0, 0, 255}
	fillGreen  = color.RGBA{0, 255, 0, 255}
	zoneBlue   = color.RGBA{0, 0, 255, 255}
	zoneYellow = color.RGBA{255, 255, 0, 255}
	markWhite  = color.RGBA{255, 255, 255, 255}
	markBlack  = color.RGBA{0, 0, 0, 255}
	solid      = func(c color.Color) *widget.ProgressBarImage {
		return &widget.ProgressBarImage{Idle: eimage.NewNineSliceColor(c)}
	}
	barTrack    = widget.ProgressBarOpts.Images(solid(trackRed), solid(fillGreen))
	horizontal  = image.Rect(0, 0, 100, 10)
	vertical    = image.Rect(0, 0, 10, 100)
	twoZones    = widget.ProgressBarOpts.Zones(widget.ProgressBarZone{Until: 30, Fill: solid(zoneBlue)}, widget.ProgressBarZone{Until: 60, Fill: solid(zoneYellow)})
	whiteBlack  = &widget.ProgressBarMarkImage{Reached: eimage.NewNineSliceColor(markWhite), Pending: eimage.NewNineSliceColor(markBlack)}
	markedLook  = widget.ProgressBarOpts.Marks(25, 75)
	markedImage = widget.ProgressBarOpts.MarkImage(whiteBlack)
)

// barPixels draws a bar at rect, disabled if asked, and returns the colors
// at points.
func barPixels(rect image.Rectangle, disabled bool, points []image.Point, opts ...widget.ProgressBarOpt) []color.RGBA {
	p := widget.NewProgressBar(append([]widget.ProgressBarOpt{barTrack}, opts...)...)
	p.GetWidget().Disabled = disabled
	p.Validate()
	p.SetLocation(rect)
	got := make([]color.RGBA, len(points))
	gputest.Frame(func(*ebiten.Image) {
		dst := ebiten.NewImage(rect.Dx(), rect.Dy())
		defer dst.Deallocate()
		p.Render(dst)
		for i, pt := range points {
			got[i] = gputest.RGBA(dst, pt.X, pt.Y)
		}
	})
	return got
}

// A bar fills from its start to its value's place along it, zones each in
// their own fill, given in any order, or all of it in the fill of the zone
// its value is in, its marks across it, reached ones, the value at them or
// past, in their look, and with levels its value's place in its level;
// inverted, from its end; disabled, in its disabled images.
func TestProgressBar_Fills(t *testing.T) {
	grey, dim := color.RGBA{128, 128, 128, 255}, color.RGBA{64, 64, 64, 255}
	disabledLook := widget.ProgressBarOpts.Images(&widget.ProgressBarImage{Idle: eimage.NewNineSliceColor(trackRed), Disabled: eimage.NewNineSliceColor(grey)},
		&widget.ProgressBarImage{Idle: eimage.NewNineSliceColor(fillGreen), Disabled: eimage.NewNineSliceColor(dim)})
	for _, c := range []struct {
		name     string
		rect     image.Rectangle
		disabled bool
		opts     []widget.ProgressBarOpt
		points   []image.Point
		want     []color.RGBA
	}{
		{"to its value", horizontal, false, []widget.ProgressBarOpt{widget.ProgressBarOpts.Values(0, 100, 40)},
			[]image.Point{{0, 5}, {39, 5}, {40, 5}, {99, 5}}, []color.RGBA{fillGreen, fillGreen, trackRed, trackRed}},
		{"inverted", horizontal, false, []widget.ProgressBarOpt{widget.ProgressBarOpts.Values(0, 100, 40), widget.ProgressBarOpts.Inverted(true)},
			[]image.Point{{59, 5}, {60, 5}, {99, 5}}, []color.RGBA{trackRed, fillGreen, fillGreen}},
		{"vertical", vertical, false, []widget.ProgressBarOpt{widget.ProgressBarOpts.Values(0, 100, 40), widget.ProgressBarOpts.Direction(widget.DirectionVertical)},
			[]image.Point{{5, 0}, {5, 39}, {5, 40}}, []color.RGBA{fillGreen, fillGreen, trackRed}},
		{"vertical inverted", vertical, false, []widget.ProgressBarOpt{widget.ProgressBarOpts.Values(0, 100, 40), widget.ProgressBarOpts.Direction(widget.DirectionVertical), widget.ProgressBarOpts.Inverted(true)},
			[]image.Point{{5, 59}, {5, 60}, {5, 99}}, []color.RGBA{trackRed, fillGreen, fillGreen}},
		{"zones", horizontal, false, []widget.ProgressBarOpt{widget.ProgressBarOpts.Values(0, 100, 80), twoZones},
			[]image.Point{{0, 5}, {29, 5}, {30, 5}, {59, 5}, {60, 5}, {79, 5}, {80, 5}},
			[]color.RGBA{zoneBlue, zoneBlue, zoneYellow, zoneYellow, fillGreen, fillGreen, trackRed}},
		{"zones under the value", horizontal, false, []widget.ProgressBarOpt{widget.ProgressBarOpts.Values(0, 100, 20), twoZones},
			[]image.Point{{19, 5}, {20, 5}, {40, 5}}, []color.RGBA{zoneBlue, trackRed, trackRed}},
		{"fill by zone", horizontal, false, []widget.ProgressBarOpt{widget.ProgressBarOpts.Values(0, 100, 50), twoZones, widget.ProgressBarOpts.FillByZone()},
			[]image.Point{{0, 5}, {49, 5}, {50, 5}}, []color.RGBA{zoneYellow, zoneYellow, trackRed}},
		{"fill by zone past them", horizontal, false, []widget.ProgressBarOpt{widget.ProgressBarOpts.Values(0, 100, 70), twoZones, widget.ProgressBarOpts.FillByZone()},
			[]image.Point{{0, 5}, {69, 5}}, []color.RGBA{fillGreen, fillGreen}},
		{"marks", horizontal, false, []widget.ProgressBarOpt{widget.ProgressBarOpts.Values(0, 100, 50), markedLook, markedImage},
			[]image.Point{{23, 5}, {24, 5}, {25, 5}, {26, 5}, {74, 5}, {75, 5}, {77, 5}},
			[]color.RGBA{fillGreen, markWhite, markWhite, fillGreen, markBlack, markBlack, trackRed}},
		{"marks inverted", horizontal, false, []widget.ProgressBarOpt{widget.ProgressBarOpts.Values(0, 100, 50), markedLook, markedImage, widget.ProgressBarOpts.Inverted(true)},
			[]image.Point{{74, 5}, {75, 5}, {24, 5}, {25, 5}}, []color.RGBA{markWhite, markWhite, markBlack, markBlack}},
		{"levels", horizontal, false, []widget.ProgressBarOpt{widget.ProgressBarOpts.Levels(0, 100, 300), widget.ProgressBarOpts.Values(0, 300, 200)},
			[]image.Point{{49, 5}, {50, 5}}, []color.RGBA{fillGreen, trackRed}},
		{"zones in any order", horizontal, false, []widget.ProgressBarOpt{widget.ProgressBarOpts.Values(0, 100, 80),
			widget.ProgressBarOpts.Zones(widget.ProgressBarZone{Until: 60, Fill: solid(zoneYellow)}, widget.ProgressBarZone{Until: 30, Fill: solid(zoneBlue)})},
			[]image.Point{{29, 5}, {30, 5}, {59, 5}, {60, 5}}, []color.RGBA{zoneBlue, zoneYellow, zoneYellow, fillGreen}},
		{"fill by zone at its end", horizontal, false, []widget.ProgressBarOpt{widget.ProgressBarOpts.Values(0, 100, 60), twoZones, widget.ProgressBarOpts.FillByZone()},
			[]image.Point{{0, 5}, {59, 5}}, []color.RGBA{zoneYellow, zoneYellow}},
		{"mark at the value", horizontal, false, []widget.ProgressBarOpt{widget.ProgressBarOpts.Values(0, 100, 25), markedLook, markedImage},
			[]image.Point{{24, 5}, {25, 5}}, []color.RGBA{markWhite, markWhite}},
		{"vertical marks", vertical, false, []widget.ProgressBarOpt{widget.ProgressBarOpts.Values(0, 100, 50), markedLook, markedImage, widget.ProgressBarOpts.Direction(widget.DirectionVertical)},
			[]image.Point{{5, 24}, {5, 25}, {5, 26}, {5, 75}}, []color.RGBA{markWhite, markWhite, fillGreen, markBlack}},
		{"marks at its ends", horizontal, false, []widget.ProgressBarOpt{widget.ProgressBarOpts.Values(0, 100, 50), widget.ProgressBarOpts.Marks(0, 100), markedImage},
			[]image.Point{{0, 5}, {99, 5}}, []color.RGBA{fillGreen, trackRed}},
		{"marks without a pending look", horizontal, false, []widget.ProgressBarOpt{widget.ProgressBarOpts.Values(0, 100, 50), markedLook,
			widget.ProgressBarOpts.MarkImage(&widget.ProgressBarMarkImage{Reached: eimage.NewNineSliceColor(markWhite)})},
			[]image.Point{{25, 5}, {75, 5}}, []color.RGBA{markWhite, trackRed}},
		{"an empty range", horizontal, false, []widget.ProgressBarOpt{widget.ProgressBarOpts.Values(50, 50, 50)},
			[]image.Point{{0, 5}, {99, 5}}, []color.RGBA{trackRed, trackRed}},
		{"a range the wrong way round", horizontal, false, []widget.ProgressBarOpt{widget.ProgressBarOpts.Values(100, 0, 50)},
			[]image.Point{{0, 5}, {99, 5}}, []color.RGBA{trackRed, trackRed}},
		{"disabled", horizontal, true, []widget.ProgressBarOpt{widget.ProgressBarOpts.Values(0, 100, 40), disabledLook},
			[]image.Point{{0, 5}, {39, 5}, {40, 5}}, []color.RGBA{dim, dim, grey}},
	} {
		t.Run(c.name, func(t *testing.T) {
			got := barPixels(c.rect, c.disabled, c.points, c.opts...)
			for i, pt := range c.points {
				if got[i] != c.want[i] {
					t.Errorf("at %v: %v, want %v", pt, got[i], c.want[i])
				}
			}
		})
	}
}

// A bar with zones, marks and a label in a UI draws its frames allocating
// nothing while they stay as they are, its texts cached or not, once its
// glyphs are cached.
func TestProgressBar_DrawsWithoutAllocating(t *testing.T) {
	for _, cached := range []bool{false, true} {
		p := widget.NewProgressBar(barTrack, widget.ProgressBarOpts.Values(0, 100, 50), twoZones, markedLook, markedImage,
			widget.ProgressBarOpts.Label(widget.ProgressBarPercent), widget.ProgressBarOpts.WidgetOpts(widget.Opts.MinSize(100, 10)))
		root := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout()))
		root.AddChild(p)
		ui := &ebitenui.UI{Container: root, PrimaryTheme: themes.GetBasicDarkTheme(), TextCache: cached, Devices: &uitest.Devices{}}
		// One draw a frame, as a game's: draws stacked in a frame grow
		// Ebitengine's queue of them, which grows now and then by itself
		// too: the fewest of ten frames, once the first have cached the
		// glyphs.
		allocs := -1.0
		for i := range 12 {
			gputest.Frame(func(screen *ebiten.Image) {
				ui.Update()
				ui.Draw(screen)
				if a := testing.AllocsPerRun(1, func() { p.Render(screen) }); i >= 2 && (allocs < 0 || a < allocs) {
					allocs = a
				}
			})
		}
		if allocs != 0 {
			t.Errorf("texts cached %v: %v allocations a draw", cached, allocs)
		}
	}
}

// A bar shows its track's, its zones' and its fill's Hover while the
// pointer is over it, their Idle as it leaves, and without a Hover; while
// disabled, their Disabled, hovered or not.
func TestProgressBar_HoverLook(t *testing.T) {
	d := &uitest.Devices{}
	away := image.Pt(600, 400)
	d.Cursor = away
	look := func(idle, hover, disabled color.RGBA) *widget.ProgressBarImage {
		return &widget.ProgressBarImage{Idle: eimage.NewNineSliceColor(idle), Hover: eimage.NewNineSliceColor(hover), Disabled: eimage.NewNineSliceColor(disabled)}
	}
	zoneHover, trackHover, fillHover := color.RGBA{255, 0, 255, 255}, color.RGBA{255, 128, 0, 255}, color.RGBA{0, 128, 255, 255}
	grey, dim := color.RGBA{128, 128, 128, 255}, color.RGBA{64, 64, 64, 255}
	p := widget.NewProgressBar(widget.ProgressBarOpts.Values(0, 100, 40),
		widget.ProgressBarOpts.Images(look(trackRed, trackHover, grey), look(fillGreen, fillHover, dim)),
		widget.ProgressBarOpts.Zones(widget.ProgressBarZone{Until: 30, Fill: look(zoneBlue, zoneHover, dim)}))
	plain := widget.NewProgressBar(widget.ProgressBarOpts.Values(0, 100, 40), barTrack)
	root := widget.NewContainer() // no layout: the bars stay where they are put
	root.AddChild(p, plain)
	ui := &ebitenui.UI{Container: root, PrimaryTheme: themes.GetBasicDarkTheme(), Devices: d}
	p.SetLocation(horizontal)
	plain.SetLocation(horizontal.Add(image.Pt(0, 20)))
	// The zone, the fill past it and the track of p, then plain's fill and track.
	points := []image.Point{{10, 5}, {35, 5}, {90, 5}, {10, 25}, {90, 25}}
	check := func(name string, want ...color.RGBA) {
		t.Helper()
		got := make([]color.RGBA, len(points))
		for range 2 {
			gputest.Frame(func(screen *ebiten.Image) {
				ui.Update()
				ui.Draw(screen)
				for i, pt := range points {
					got[i] = gputest.RGBA(screen, pt.X, pt.Y)
				}
			})
		}
		if !equalColors(got, want) {
			t.Errorf("%s: %v, want %v", name, got, want)
		}
	}
	check("away", zoneBlue, fillGreen, trackRed, fillGreen, trackRed)
	d.Cursor = image.Pt(50, 5)
	check("over the first", zoneHover, fillHover, trackHover, fillGreen, trackRed)
	d.Cursor = image.Pt(50, 25)
	check("over the plain one", zoneBlue, fillGreen, trackRed, fillGreen, trackRed)
	p.GetWidget().Disabled = true
	d.Cursor = image.Pt(50, 5)
	check("over the first disabled", dim, dim, grey, fillGreen, trackRed)
}
