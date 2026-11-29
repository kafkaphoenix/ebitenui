//go:build gpu

package gputest_test

import (
	"image"
	"testing"
	"time"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/internal/gputest"
	"github.com/ebitenui/ebitenui/themes"
	"github.com/ebitenui/ebitenui/uitest"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
)

// A UI holding the window title and grip, a progress bar's label, marks
// and levels, a cut text and a marquee, slider marks, a prompt and a knob
// updates and draws its frames allocating nothing once warm, its texts
// cached or not: the fewest of twenty frames, as Ebitengine's queue of
// draws grows now and then by itself.
func TestNewWidgets_FrameAllocatesNothing(t *testing.T) {
	uitest.Use(t)
	for _, cached := range []bool{false, true} {
		th := themes.GetBasicDarkTheme()
		root := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout(widget.RowLayoutOpts.Direction(widget.DirectionVertical))))
		long := "A title far too long for its room"
		root.AddChild(
			widget.NewProgressBar(widget.ProgressBarOpts.Values(0, 100, 40), widget.ProgressBarOpts.Label(widget.ProgressBarPercent), widget.ProgressBarOpts.Marks(25, 50),
				widget.ProgressBarOpts.WidgetOpts(widget.WidgetOpts.MinSize(200, 20))),
			widget.NewText(widget.TextOpts.TextLabel(long), widget.TextOpts.Overflow(widget.TextOverflowEllipsis), widget.TextOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.RowLayoutData{MaxWidth: 100}))),
			widget.NewText(widget.TextOpts.TextLabel(long), widget.TextOpts.Overflow(widget.TextOverflowMarquee), widget.TextOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.RowLayoutData{MaxWidth: 100}))),
			widget.NewSlider(widget.SliderOpts.MinMax(0, 100), widget.SliderOpts.Marks(widget.SliderMark{Value: 0, Label: "Off"}, widget.SliderMark{Value: 100, Label: "Max"}),
				widget.SliderOpts.WidgetOpts(widget.WidgetOpts.MinSize(200, 20))),
			widget.NewPrompt(widget.PromptOpts.Text("Pay respects"), widget.PromptOpts.Key(ebiten.KeyF, ""), widget.PromptOpts.Hold(time.Second)),
			widget.NewKnob(),
		)
		ui := &ebitenui.UI{Container: root, PrimaryTheme: th, KeyFocus: true, TextCache: cached}
		w := widget.NewWindow(widget.WindowOpts.Contents(widget.NewContainer(widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.MinSize(200, 100)))),
			widget.WindowOpts.Title("Inventory"), widget.WindowOpts.CloseButton(), widget.WindowOpts.MinimizeButton(),
			widget.WindowOpts.Resizeable(), widget.WindowOpts.ResizeGrip(), widget.WindowOpts.Draggable(), widget.WindowOpts.Location(image.Rect(300, 20, 500, 160)))
		ui.AddWindow(w)
		upd, drw := -1.0, -1.0
		for i := range 30 {
			gputest.Frame(func(screen *ebiten.Image) {
				u := testing.AllocsPerRun(1, ui.Update)
				d := testing.AllocsPerRun(1, func() { ui.Draw(screen) })
				if i >= 10 {
					if upd < 0 || u < upd {
						upd = u
					}
					if drw < 0 || d < drw {
						drw = d
					}
				}
			})
		}
		if upd != 0 || drw != 0 {
			t.Errorf("texts cached %v: %v allocations an update, %v a draw", cached, upd, drw)
		}
	}
}
