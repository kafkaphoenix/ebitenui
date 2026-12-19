package widget_test

import (
	"image"
	"testing"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/themes"
	"github.com/ebitenui/ebitenui/uitest"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/matryer/is"
)

// paneScrolled returns how far a notch of the wheel down and one sideways
// scroll a 200 by 150 pane over a 500 by 500 block in a UI with settings,
// in pixels: the platform giving 30 and 20 pixels for them, or none, the
// pane taking a third of its view.
func paneScrolled(t *testing.T, settings *widget.WheelSettings, pixels bool) image.Point {
	t.Helper()
	pane := widget.NewScrollPane(widget.ScrollPaneOpts.Content(newBlock(500, 500)))
	root := widget.NewContainer() // no layout: the pane stays where it is placed
	root.AddChild(pane)
	pane.SetLocation(image.Rect(0, 0, 200, 150))
	ui := &ebitenui.UI{Container: root, PrimaryTheme: themes.GetBasicDarkTheme(), Wheel: settings}
	drv := uitest.New(t, 640, 480, ui.Update, ui.Draw)
	drv.Frames(2)
	drv.Cursor = image.Pt(100, 75)
	drv.WheelX, drv.WheelY = -1, -1
	if pixels {
		drv.ScrollX, drv.ScrollY = -20, -30
	}
	drv.Frames(2)
	return scrolledBy(pane)
}

// The UI's wheel speed scales how far a notch scrolls a pane, either way,
// the pixels the platform gives or the pane's own step: twice as far at
// 2, nothing at 0, the defaults as before.
func TestUI_WheelSettingsScrollPanes(t *testing.T) {
	is := is.New(t)
	fast, still := widget.DefaultWheel(), widget.DefaultWheel()
	fast.Speed, still.Speed = 2, 0
	is.Equal(widget.DefaultWheel(), widget.WheelSettings{Speed: 1})
	is.Equal(paneScrolled(t, nil, true), image.Pt(20, 30))
	is.Equal(paneScrolled(t, &fast, true), image.Pt(40, 60))
	is.Equal(paneScrolled(t, &still, true), image.Point{})
	step := paneScrolled(t, nil, false)
	is.True(step.X > 0 && step.Y > 0)
	twice := paneScrolled(t, &fast, false) // whole pixels, the rest waiting
	is.True(abs(twice.X-2*step.X) <= 1 && abs(twice.Y-2*step.Y) <= 1)
}

// The UI's wheel speed scales how far a notch scrolls a tab book's tabs.
func TestUI_WheelSettingsScrollTabs(t *testing.T) {
	is := is.New(t)
	scrolled := func(settings *widget.WheelSettings) float64 {
		tb, _, ui, drv := tabsBook(t, 8)
		ui.Wheel = settings
		drv.Cursor = center(tb.TabView().ViewRect())
		drv.WheelY = -1
		drv.Frames(2)
		v := tb.TabView()
		return v.ScrollLeft * float64(v.ContentRect().Dx()-v.ViewRect().Dx())
	}
	fast := widget.DefaultWheel()
	fast.Speed = 2
	normal := scrolled(nil)
	is.True(normal > 0)
	is.True(nearly(scrolled(&fast), 2*normal))
}
