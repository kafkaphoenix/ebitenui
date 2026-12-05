package widget_test

import (
	img "image"
	"image/color"
	"testing"
	"time"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/widget"

	"github.com/ebitenui/ebitenui/event"
	"github.com/ebitenui/ebitenui/themes"
	"github.com/ebitenui/ebitenui/uitest"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/matryer/is"
)

// A text tooltip given no face, color or background takes its theme's
// text face and color and panel background; given ones win.
func TestTextToolTip_ThemeFallback(t *testing.T) {
	is := is.New(t)

	ns := newNineSliceEmpty(t)
	theme := &widget.Theme{TextTheme: &widget.TextParams{Face: loadFont(t), Color: color.White}, PanelTheme: &widget.PanelParams{BackgroundImage: ns}}
	looks := func(tip *widget.ToolTip) (*widget.Text, any) {
		tip.Content().GetWidget().SetTheme(theme)
		tip.Content().Validate()
		var background any // none unless drawn on a themed panel
		if p, ok := tip.Content().(*widget.ThemedPanel); ok {
			background = p.ComputedParams().BackgroundImage
		}
		return tip.Content().Children()[0].(*widget.Text), background
	}

	txt, background := looks(widget.NewTextToolTip("tip", nil, nil, nil))
	is.True(txt.ComputedParams().Face == theme.TextTheme.Face)
	is.Equal(txt.ComputedParams().Color, color.White)
	is.True(background == ns)

	shared := *loadFont(t)
	var face text.Face = &text.GoTextFace{Source: shared.(*text.GoTextFace).Source, Size: 30}
	own := newNineSliceEmpty(t)
	txt, background = looks(widget.NewTextToolTip("tip", &face, color.Black, own))
	is.True(txt.ComputedParams().Face == &face)
	is.Equal(txt.ComputedParams().Color, color.Black)
	is.True(background == own)
}

// A list combo button's own widget gets its updates: a tooltip on it shows
// while the pointer rests on the button.
func TestListComboButton_ToolTip(t *testing.T) {
	is := is.New(t)

	d := uitest.Use(t)
	tip := widget.NewToolTip(widget.ToolTipOpts.Content(widget.NewContainer()))
	l := newListComboButton(t, widget.ListComboButtonOpts.Entries([]any{"a"}), widget.ListComboButtonOpts.EntryLabelFunc(label, label),
		widget.ListComboButtonOpts.WidgetOpts(widget.WidgetOpts.ToolTip(tip)))
	l.SetLocation(img.Rect(0, 0, 100, 30))
	shown := 0
	l.GetWidget().ToolTipEvent.AddHandler(func(a any) {
		if a.(*widget.ToolTipEventArgs).Show {
			shown++
		}
	})

	inputOf(l).point(d, 50, 15, false)
	for range 2 {
		l.Update(&widget.UpdateObject{})
		event.ExecuteDeferred()
	}
	is.Equal(shown, 1)
}

// A tooltip with a delay shows once the pointer has rested on its widget
// that long, counted in updates: 500 ms is 30 at 60 a second, between the
// update that sees the pointer arrive and the one that shows it. Moving
// off starts it over.
func TestToolTip_DelayInUpdates(t *testing.T) {
	d := uitest.Use(t)
	tip := widget.NewToolTip(widget.ToolTipOpts.Content(widget.NewContainer()), widget.ToolTipOpts.Delay(500*time.Millisecond))
	l := newListComboButton(t, widget.ListComboButtonOpts.Entries([]any{"a"}), widget.ListComboButtonOpts.EntryLabelFunc(label, label),
		widget.ListComboButtonOpts.WidgetOpts(widget.WidgetOpts.ToolTip(tip)))
	l.SetLocation(img.Rect(0, 0, 100, 30))
	shown := 0
	l.GetWidget().ToolTipEvent.AddHandler(func(a any) {
		if a.(*widget.ToolTipEventArgs).Show {
			shown++
		}
	})
	update := func(n int) int {
		for range n {
			l.Update(&widget.UpdateObject{})
			event.ExecuteDeferred()
		}
		return shown
	}

	inputOf(l).point(d, 50, 15, false)
	if got := update(31); got != 0 {
		t.Fatalf("shown %d times in the 31 updates since the pointer came, want none yet", got)
	}
	if got := update(1); got != 1 {
		t.Fatalf("shown %d times in the 32 updates since the pointer came, want once", got)
	}
	inputOf(l).point(d, 500, 500, false)
	update(1)
	inputOf(l).point(d, 50, 15, false)
	if got := update(31); got != 1 {
		t.Errorf("shown %d times in the 31 updates since the pointer came back, want no new show yet", got)
	}
}

// A tooltip whose text takes its face and color from the theme is measured
// with its widget's UI's theme, before the UI shows its window.
func TestToolTip_MeasuredWithTheUIsTheme(t *testing.T) {
	is := is.New(t)

	theme := &widget.Theme{TextTheme: &widget.TextParams{Face: loadFont(t), Color: color.White}}
	tip := widget.NewTextToolTip("tip", nil, nil, nil)
	tip.Delay = 0
	area := widget.NewContainer(widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.MinSize(100, 40), widget.WidgetOpts.ToolTip(tip)))
	root := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout()))
	root.AddChild(area)
	ui := &ebitenui.UI{Container: root, PrimaryTheme: theme}
	drv := uitest.New(t, 640, 480, ui.Update, ui.Draw)
	drv.Frames(1)
	drv.Cursor = img.Pt(50, 20)
	drv.Frames(3)
	is.True(tip.Content().GetWidget().Rect.Dx() > 0) // measured and shown
}

// tipUI puts a 100 by 40 area with a text tooltip of label, shown at once,
// at area in the dark theme's UI on a 320 by 240 screen, and draws a frame.
func tipUI(t *testing.T, label string, area img.Rectangle) (*widget.ToolTip, *ebitenui.UI, *uitest.Driver) {
	t.Helper()
	tip := widget.NewTextToolTip(label, nil, nil, nil)
	tip.Delay = 0
	c := widget.NewContainer(widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.ToolTip(tip)))
	root := widget.NewContainer()
	root.AddChild(c)
	c.SetLocation(area)
	ui := &ebitenui.UI{Container: root, PrimaryTheme: themes.GetBasicDarkTheme()}
	drv := uitest.New(t, 320, 240, ui.Update, ui.Draw)
	drv.Frames(1)
	return tip, ui, drv
}

// A tooltip too wide for the room right of the pointer, or left of it,
// shows within the screen; one wider than the screen starts at its left.
func TestToolTip_KeptOnScreen(t *testing.T) {
	is := is.New(t)
	screen := img.Rect(0, 0, 320, 240)
	for _, label := range []string{"A tooltip wide enough", "A tooltip much wider than the screen it shows on"} {
		tip, ui, drv := tipUI(t, label, img.Rect(180, 100, 280, 140))
		drv.Cursor = img.Pt(230, 120)
		drv.Frames(3)
		r := tip.Content().GetWidget().Rect
		is.True(ui.IsWindowOpen(tip.Window()))
		if r.Dx() <= screen.Dx() {
			is.True(r.In(screen)) // within it
		} else {
			is.Equal(r.Min.X, 0) // its start shown
		}
	}
}

// focusTips puts two buttons in a row, each with a text tooltip shown after
// 100 ms, and a third holding the focus inside a container with a tooltip
// of its own, in the dark theme's UI that keys and gamepads navigate, and
// draws a frame.
func focusTips(t *testing.T) (tips []*widget.ToolTip, buttons []*widget.Button, ui *ebitenui.UI, drv *uitest.Driver) {
	t.Helper()
	tip := func(label string) *widget.ToolTip {
		tt := widget.NewTextToolTip(label, nil, nil, nil)
		tt.Delay = 100 * time.Millisecond
		tips = append(tips, tt)
		return tt
	}
	button := func(opts ...widget.WidgetOpt) *widget.Button {
		b := widget.NewButton(widget.ButtonOpts.TextLabel("Button"), widget.ButtonOpts.WidgetOpts(append(opts, widget.WidgetOpts.MinSize(80, 30))...))
		buttons = append(buttons, b)
		return b
	}
	root := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout(widget.RowLayoutOpts.Spacing(10),
		widget.RowLayoutOpts.Padding(widget.NewInsetsSimple(20)))))
	root.AddChild(button(widget.WidgetOpts.ToolTip(tip("First"))), button(widget.WidgetOpts.ToolTip(tip("Second"))))
	holder := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout()),
		widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.ToolTip(tip("Around the third"))))
	holder.AddChild(button())
	root.AddChild(holder)
	ui = &ebitenui.UI{Container: root, PrimaryTheme: themes.GetBasicDarkTheme(), KeyFocus: true, GamepadFocus: true}
	drv = uitest.New(t, 640, 480, ui.Update, ui.Draw)
	drv.Frames(1)
	return tips, buttons, ui, drv
}

// A widget focused by keys shows its tooltip after the delay, placed as if
// the pointer rested at the middle of the widget's bottom edge, as no
// pointer shows where; the focus moving on hides it and shows the next
// widget's.
func TestToolTip_ShownForTheFocus(t *testing.T) {
	is := is.New(t)
	tips, buttons, ui, drv := focusTips(t)
	drv.Key(ebiten.KeyTab)
	is.True(buttons[0].IsFocused())
	is.True(!ui.IsWindowOpen(tips[0].Window())) // not before the delay
	drv.Frames(8)
	is.True(ui.IsWindowOpen(tips[0].Window()))
	r, b := tips[0].Content().GetWidget().Rect, buttons[0].GetWidget().Rect
	is.Equal(r.Min, img.Pt((b.Min.X+b.Max.X)/2, b.Max.Y+20)) // as from a pointer resting at the button's bottom middle, 20 under it

	drv.Key(ebiten.KeyTab)
	is.True(buttons[1].IsFocused())
	is.True(!ui.IsWindowOpen(tips[0].Window())) // gone with the focus
	drv.Frames(8)
	is.True(ui.IsWindowOpen(tips[1].Window()))
}

// A gamepad moving the focus shows the focused widget's tooltip as keys
// do.
func TestToolTip_ShownForAGamepadsFocus(t *testing.T) {
	is := is.New(t)
	tips, buttons, ui, drv := focusTips(t)
	drv.Pads = make([]uitest.Pad, 1)
	drv.Pads[0].Buttons[ebiten.StandardGamepadButtonLeftRight] = true
	drv.Frames(1)
	drv.Pads[0].Buttons[ebiten.StandardGamepadButtonLeftRight] = false
	drv.Frames(9)
	is.True(buttons[0].IsFocused())
	is.True(ui.IsWindowOpen(tips[0].Window()))
}

// A container's tooltip shows while the focus is on a widget inside it,
// as it shows while the pointer is.
func TestToolTip_ShownForTheFocusInside(t *testing.T) {
	is := is.New(t)
	tips, buttons, ui, drv := focusTips(t)
	for range 3 {
		drv.Key(ebiten.KeyTab)
	}
	drv.Frames(8)
	is.True(buttons[2].IsFocused())
	is.True(ui.IsWindowOpen(tips[2].Window()))
}

// The mouse moving takes over from the focus: its tooltip goes, and the
// one under the pointer shows.
func TestToolTip_FocusTipGoesAsTheMouseMoves(t *testing.T) {
	is := is.New(t)
	tips, buttons, ui, drv := focusTips(t)
	drv.Key(ebiten.KeyTab)
	drv.Frames(8)
	is.True(ui.IsWindowOpen(tips[0].Window()))
	b := buttons[1].GetWidget().Rect
	drv.Cursor = b.Min.Add(img.Pt(b.Dx()/2, b.Dy()/2))
	drv.Frames(1)
	is.True(!ui.IsWindowOpen(tips[0].Window()))
	drv.Frames(8)
	is.True(ui.IsWindowOpen(tips[1].Window()))
}

// A widget focused by a click shows no tooltip for the focus once the
// pointer leaves it: the pointer, not the focus, shows where the player
// is.
func TestToolTip_NoneForAClicksFocus(t *testing.T) {
	is := is.New(t)
	tip := widget.NewTextToolTip("Name", nil, nil, nil)
	tip.Delay = 0
	in := widget.NewTextInput(widget.TextInputOpts.WidgetOpts(widget.WidgetOpts.MinSize(200, 30), widget.WidgetOpts.ToolTip(tip)))
	root := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout(widget.RowLayoutOpts.Padding(widget.NewInsetsSimple(20)))))
	root.AddChild(in)
	ui := &ebitenui.UI{Container: root, PrimaryTheme: themes.GetBasicDarkTheme(), KeyFocus: true}
	drv := uitest.New(t, 640, 480, ui.Update, ui.Draw)
	drv.Frames(1)
	drv.ClickIn(in.GetWidget().Rect)
	is.True(in.IsFocused())
	drv.Cursor = img.Pt(600, 400)
	drv.Frames(10)
	is.True(!ui.IsWindowOpen(tip.Window()))
}

// A tooltip shown for the pointer goes as the pointer leaves its widget,
// unless KeepOnHover keeps it while the pointer is on the tooltip.
func TestToolTip_GoesAsThePointerLeaves(t *testing.T) {
	is := is.New(t)
	for _, keep := range []bool{false, true} {
		tip, ui, drv := tipUI(t, "Tip", img.Rect(20, 20, 120, 60))
		tip.KeepOnHover = keep
		drv.Cursor = img.Pt(60, 40)
		drv.Frames(2)
		is.True(ui.IsWindowOpen(tip.Window()))
		r := tip.Content().GetWidget().Rect
		drv.Cursor = r.Min.Add(img.Pt(r.Dx()/2, r.Dy()/2)) // off the widget, on the tooltip
		drv.Frames(1)
		is.Equal(ui.IsWindowOpen(tip.Window()), keep) // kept with KeepOnHover only
		drv.Cursor = img.Pt(300, 220)
		drv.Frames(1)
		is.True(!ui.IsWindowOpen(tip.Window()))
	}
}

// A click hides a tooltip, and it stays hidden while the pointer stays;
// once the pointer leaves and comes back it shows again. Held over a
// widget whose tooltip doesn't show, a button tells of nothing hidden.
func TestToolTip_HiddenAfterAClick(t *testing.T) {
	is := is.New(t)
	tip, ui, drv := tipUI(t, "Tip", img.Rect(20, 20, 120, 60))
	c := ui.Container.Children()[0]
	hidden := 0
	c.GetWidget().ToolTipEvent.AddHandler(func(a any) {
		if !a.(*widget.ToolTipEventArgs).Show {
			hidden++
		}
	})
	drv.Cursor = img.Pt(60, 40)
	drv.Frames(2)
	is.True(ui.IsWindowOpen(tip.Window()))
	drv.Mouse[ebiten.MouseButtonLeft] = true
	drv.Frames(3) // held: told once
	is.Equal(hidden, 1)
	drv.Mouse[ebiten.MouseButtonLeft] = false
	drv.Frames(30)
	is.True(!ui.IsWindowOpen(tip.Window()))
	drv.Cursor = img.Pt(200, 200)
	drv.Frames(1)
	drv.Cursor = img.Pt(60, 40)
	drv.Frames(2)
	is.True(ui.IsWindowOpen(tip.Window()))
}
