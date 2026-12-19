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
		return as[*widget.Text](t, tip.Content().Children()[0]), background
	}

	txt, background := looks(widget.NewTextToolTip("tip", nil, nil, nil))
	is.True(txt.ComputedParams().Face == theme.TextTheme.Face)
	is.Equal(txt.ComputedParams().Color, color.White)
	is.True(background == ns)

	shared := *loadFont(t)
	var face text.Face = &text.GoTextFace{Source: as[*text.GoTextFace](t, shared).Source, Size: 30}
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
		widget.ListComboButtonOpts.WidgetOpts(widget.Opts.ToolTip(tip)))
	l.SetLocation(img.Rect(0, 0, 100, 30))
	shown := 0
	l.GetWidget().ToolTipEvent.AddHandler(event.WrapHandler(func(a *widget.ToolTipEventArgs) {
		if a.Show {
			shown++
		}
	}))

	inputOf(l).point(d, 50, 15, false)
	for range 2 {
		l.Update(&widget.UpdateObject{})
		l.GetWidget().Queue().Run()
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
		widget.ListComboButtonOpts.WidgetOpts(widget.Opts.ToolTip(tip)))
	l.SetLocation(img.Rect(0, 0, 100, 30))
	shown := 0
	l.GetWidget().ToolTipEvent.AddHandler(event.WrapHandler(func(a *widget.ToolTipEventArgs) {
		if a.Show {
			shown++
		}
	}))
	update := func(n int) int {
		for range n {
			l.Update(&widget.UpdateObject{})
			l.GetWidget().Queue().Run()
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
// with its widget's UI's theme before the UI shows its window: placed at
// its size from the frame it opens, given by the option or added to the
// widget's tooltips.
func TestToolTip_MeasuredWithTheUIsTheme(t *testing.T) {
	for name, add := range map[string]func(*widget.ToolTip) *widget.Container{
		"option": func(tip *widget.ToolTip) *widget.Container {
			return widget.NewContainer(widget.ContainerOpts.WidgetOpts(widget.Opts.MinSize(100, 40), widget.Opts.ToolTip(tip)))
		},
		"added": func(tip *widget.ToolTip) *widget.Container {
			c := widget.NewContainer(widget.ContainerOpts.WidgetOpts(widget.Opts.MinSize(100, 40)))
			c.GetWidget().ToolTips = append(c.GetWidget().ToolTips, tip)
			return c
		},
	} {
		t.Run(name, func(t *testing.T) {
			is := is.New(t)
			theme := textTheme(t)
			tip := widget.NewTextToolTip("tip", nil, nil, nil)
			tip.Delay = 0
			root := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout()))
			root.AddChild(add(tip))
			ui := &ebitenui.UI{Container: root, PrimaryTheme: theme}
			drv := uitest.New(t, 640, 480, ui.Update, ui.Draw)
			drv.Frames(1)
			drv.Cursor = img.Pt(50, 20)
			for range 5 {
				if drv.Frames(1); ui.IsWindowOpen(tip.Window()) {
					break
				}
			}
			w, h := tip.Content().PreferredSize()
			is.True(w > 30)                                                             // the text's width, in the theme's face
			is.Equal(tip.Window().GetContainer().GetWidget().Rect.Size(), img.Pt(w, h)) // as it opens
		})
	}
}

// textTip returns a text tooltip of label, shown at once, with opts.
func textTip(label string, opts ...widget.ToolTipOpt) *widget.ToolTip {
	tip := widget.NewTextToolTip(label, nil, nil, nil)
	for _, o := range append(opts, widget.ToolTipOpts.Delay(0)) {
		o(tip)
	}
	return tip
}

// tipUI puts an area with tip at area in the dark theme's UI on a 320 by
// 240 screen, and draws a frame.
func tipUI(t *testing.T, tip *widget.ToolTip, area img.Rectangle) (*ebitenui.UI, *uitest.Driver) {
	t.Helper()
	c := widget.NewContainer(widget.ContainerOpts.WidgetOpts(widget.Opts.ToolTip(tip)))
	root := widget.NewContainer()
	root.AddChild(c)
	c.SetLocation(area)
	ui := &ebitenui.UI{Container: root, PrimaryTheme: themes.GetBasicDarkTheme()}
	drv := uitest.New(t, 320, 240, ui.Update, ui.Draw)
	drv.Frames(1)
	return ui, drv
}

// A tooltip shows where its Position, anchor origin, content origin and
// offset place it: at the pointer, at its widget's anchor or the screen's,
// or at the screen's top left, its content's origin there. Past an edge
// of the screen it shows on the other side: of its widget, its offset the
// gap, placed by its widget; else of the pointer, its offset mirrored.
func TestToolTip_Placed(t *testing.T) {
	type at struct{ h, v widget.Anchor }
	start, middle, end := widget.AnchorStart, widget.AnchorCenter, widget.AnchorEnd
	for name, tc := range map[string]struct {
		position        widget.ToolTipPosition
		area            img.Rectangle
		anchor, content at
		offset          img.Point
		cursor          img.Point // the area's middle if zero
		want            img.Rectangle
	}{
		"under its widget":           {widget.ToolTipPositionWidget, img.Rect(100, 100, 200, 140), at{middle, end}, at{middle, start}, img.Pt(0, 4), img.Point{}, img.Rect(130, 144, 170, 164)},
		"above its widget's end":     {widget.ToolTipPositionWidget, img.Rect(100, 100, 200, 140), at{end, start}, at{start, end}, img.Point{}, img.Point{}, img.Rect(200, 80, 240, 100)},
		"left of its widget":         {widget.ToolTipPositionWidget, img.Rect(100, 100, 200, 140), at{start, middle}, at{end, middle}, img.Point{}, img.Point{}, img.Rect(60, 110, 100, 130)},
		"in the screen's corner":     {widget.ToolTipPositionScreen, img.Rect(100, 100, 200, 140), at{end, end}, at{end, end}, img.Pt(-4, -4), img.Point{}, img.Rect(276, 216, 316, 236)},
		"at the screen's top right":  {widget.ToolTipPositionScreen, img.Rect(0, 0, 100, 40), at{end, start}, at{end, start}, img.Pt(-4, 4), img.Point{}, img.Rect(276, 4, 316, 24)},
		"in the screen's middle":     {widget.ToolTipPositionScreen, img.Rect(0, 0, 100, 40), at{middle, middle}, at{middle, middle}, img.Point{}, img.Point{}, img.Rect(140, 110, 180, 130)},
		"at its offset":              {widget.ToolTipPositionAbsolute, img.Rect(100, 100, 200, 140), at{end, end}, at{start, start}, img.Pt(10, 5), img.Point{}, img.Rect(10, 5, 50, 25)},
		"past the right, its left":   {widget.ToolTipPositionWidget, img.Rect(260, 100, 320, 140), at{end, start}, at{start, start}, img.Pt(4, 0), img.Point{}, img.Rect(216, 100, 256, 120)},
		"past the bottom, above it":  {widget.ToolTipPositionWidget, img.Rect(100, 210, 200, 240), at{start, end}, at{start, start}, img.Pt(0, 4), img.Point{}, img.Rect(100, 186, 140, 206)},
		"past the left, its right":   {widget.ToolTipPositionWidget, img.Rect(0, 100, 60, 140), at{start, start}, at{end, start}, img.Pt(-4, 0), img.Point{}, img.Rect(64, 100, 104, 120)},
		"past the top, under it":     {widget.ToolTipPositionWidget, img.Rect(100, 0, 200, 30), at{start, start}, at{start, end}, img.Pt(0, -4), img.Point{}, img.Rect(100, 34, 140, 54)},
		"pointer's left, mirrored":   {widget.ToolTipPositionCursorFollow, img.Rect(0, 100, 100, 140), at{end, end}, at{end, start}, img.Pt(-5, 5), img.Pt(20, 120), img.Rect(25, 125, 65, 145)},
		"pointer's bottom, mirrored": {widget.ToolTipPositionCursorFollow, img.Rect(100, 200, 200, 240), at{end, end}, at{start, start}, img.Pt(0, 10), img.Pt(150, 230), img.Rect(150, 200, 190, 220)},
	} {
		t.Run(name, func(t *testing.T) {
			is := is.New(t)
			box := widget.NewContainer(widget.ContainerOpts.WidgetOpts(widget.Opts.MinSize(40, 20)))
			tip := widget.NewToolTip(widget.ToolTipOpts.Content(box), widget.ToolTipOpts.Delay(0),
				widget.ToolTipOpts.Position(tc.position), widget.ToolTipOpts.Offset(tc.offset),
				widget.ToolTipOpts.AnchorOriginHorizontal(tc.anchor.h), widget.ToolTipOpts.AnchorOriginVertical(tc.anchor.v),
				widget.ToolTipOpts.ContentOriginHorizontal(tc.content.h), widget.ToolTipOpts.ContentOriginVertical(tc.content.v))
			ui, drv := tipUI(t, tip, tc.area)
			drv.Cursor = tc.cursor
			if drv.Cursor == (img.Point{}) {
				drv.Cursor = center(tc.area)
			}
			drv.Frames(2)
			is.True(ui.IsWindowOpen(tip.Window()))
			is.Equal(box.GetWidget().Rect, tc.want)
		})
	}
}

// A tooltip sticking to the pointer shows where the pointer rested as it
// opened, and stays there as the pointer moves on its widget; one
// following the pointer moves with it.
func TestToolTip_StickyStaysWhereItOpened(t *testing.T) {
	for _, tc := range []struct {
		position widget.ToolTipPosition
		moved    img.Point // how far the tooltip moves as the pointer moves 30, 10
	}{
		{widget.ToolTipPositionCursorSticky, img.Point{}},
		{widget.ToolTipPositionCursorFollow, img.Pt(30, 10)},
	} {
		is := is.New(t)
		tip := textTip("Tip", widget.ToolTipOpts.Position(tc.position))
		ui, drv := tipUI(t, tip, img.Rect(20, 20, 220, 120))
		drv.Cursor = img.Pt(60, 40)
		drv.Frames(2)
		is.True(ui.IsWindowOpen(tip.Window()))
		r := tip.Content().GetWidget().Rect
		is.True(r.Min.Y >= 40) // under the pointer
		drv.Cursor = img.Pt(90, 50)
		drv.Frames(2)
		is.Equal(tip.Content().GetWidget().Rect, r.Add(tc.moved))
	}
}

// A tooltip's updater runs with its content on each update it shows, and
// on none once it has gone.
func TestToolTip_UpdaterRunsWhileItShows(t *testing.T) {
	is := is.New(t)
	var told []widget.Containerer
	tip := textTip("Tip", widget.ToolTipOpts.ToolTipUpdater(func(c widget.Containerer) { told = append(told, c) }))
	_, drv := tipUI(t, tip, img.Rect(20, 20, 120, 60))
	drv.Frames(3)
	is.Equal(len(told), 0) // not shown
	drv.Cursor = img.Pt(60, 40)
	drv.Frames(4)
	is.True(len(told) >= 3)
	is.Equal(told[0], tip.Content())
	drv.Cursor = img.Pt(300, 220)
	drv.Frames(1)
	n := len(told)
	drv.Frames(3)
	is.Equal(len(told), n) // gone
}

// A tooltip too wide for the room right of the pointer, or left of it,
// shows within the screen from the frame it opens; one wider than the
// screen starts at its left.
func TestToolTip_KeptOnScreen(t *testing.T) {
	is := is.New(t)
	screen := img.Rect(0, 0, 320, 240)
	for _, label := range []string{"A tooltip wide enough", "A tooltip much wider than the screen it shows on"} {
		tip := textTip(label)
		ui, drv := tipUI(t, tip, img.Rect(180, 100, 280, 140))
		drv.Cursor = img.Pt(230, 120)
		for range 5 {
			if drv.Frames(1); ui.IsWindowOpen(tip.Window()) {
				break
			}
		}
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
	button := func(opts ...widget.Opt) *widget.Button {
		b := widget.NewButton(widget.ButtonOpts.TextLabel("Button"), widget.ButtonOpts.WidgetOpts(append(opts, widget.Opts.MinSize(80, 30))...))
		buttons = append(buttons, b)
		return b
	}
	root := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout(widget.RowLayoutOpts.Spacing(10),
		widget.RowLayoutOpts.Padding(widget.NewInsetsSimple(20)))))
	root.AddChild(button(widget.Opts.ToolTip(tip("First"))), button(widget.Opts.ToolTip(tip("Second"))))
	holder := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout()),
		widget.ContainerOpts.WidgetOpts(widget.Opts.ToolTip(tip("Around the third"))))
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
	drv.Cursor = center(b)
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
	in := widget.NewTextInput(widget.TextInputOpts.WidgetOpts(widget.Opts.MinSize(200, 30), widget.Opts.ToolTip(tip)))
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
		tip := textTip("Tip", widget.ToolTipOpts.KeepOnHover(keep))
		ui, drv := tipUI(t, tip, img.Rect(20, 20, 120, 60))
		drv.Cursor = img.Pt(60, 40)
		drv.Frames(2)
		is.True(ui.IsWindowOpen(tip.Window()))
		r := tip.Content().GetWidget().Rect
		drv.Cursor = center(r) // off the widget, on the tooltip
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
	tip := textTip("Tip")
	ui, drv := tipUI(t, tip, img.Rect(20, 20, 120, 60))
	c := ui.Container.Children()[0]
	hidden := 0
	c.GetWidget().ToolTipEvent.AddHandler(event.WrapHandler(func(a *widget.ToolTipEventArgs) {
		if !a.Show {
			hidden++
		}
	}))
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

// A tooltip that its UI closes as the UI changes, a widget taken out,
// shows again by the next frame, the pointer still on its widget.
func TestToolTip_ClosedByAChangeShowsAgain(t *testing.T) {
	is := is.New(t)
	tip := textTip("tip")
	ui, drv := tipUI(t, tip, img.Rect(0, 0, 100, 40))
	root := as[*widget.Container](t, ui.Container)
	spare := widget.NewContainer()
	root.AddChild(spare)
	drv.Cursor = img.Pt(50, 20)
	drv.Frames(2)
	is.True(ui.IsWindowOpen(tip.Window()))
	root.RemoveChild(spare)
	drv.Frames(2)
	is.True(ui.IsWindowOpen(tip.Window()))
}

// A widget replaced in its container while its tooltip shows takes the
// tooltip away, as a widget taken out does.
func TestToolTip_ClosesWithItsWidgetReplaced(t *testing.T) {
	is := is.New(t)
	tip := textTip("tip")
	ui, drv := tipUI(t, tip, img.Rect(0, 0, 100, 40))
	root := as[*widget.Container](t, ui.Container)
	drv.Cursor = img.Pt(50, 20)
	drv.Frames(2)
	is.True(ui.IsWindowOpen(tip.Window()))
	root.ReplaceChild(root.Children()[0], widget.NewContainer())
	drv.Frames(2)
	is.True(!ui.IsWindowOpen(tip.Window()))
}

// A widget added to the interface leaves the tooltip showing as it is:
// only a widget taken out closes it.
func TestToolTip_StaysAsAWidgetIsAdded(t *testing.T) {
	is := is.New(t)
	tip := textTip("tip")
	ui, drv := tipUI(t, tip, img.Rect(0, 0, 100, 40))
	drv.Cursor = img.Pt(50, 20)
	drv.Frames(2)
	is.True(ui.IsWindowOpen(tip.Window()))
	as[*widget.Container](t, ui.Container).AddChild(widget.NewContainer())
	drv.Frames(1)
	is.True(ui.IsWindowOpen(tip.Window()))
}

// A widget taken out closes the tooltip though another is added before
// the next update.
func TestToolTip_ClosesWithAWidgetTakenOutAndAnotherAdded(t *testing.T) {
	is := is.New(t)
	tip := textTip("tip")
	ui, drv := tipUI(t, tip, img.Rect(0, 0, 100, 40))
	root := as[*widget.Container](t, ui.Container)
	drv.Cursor = img.Pt(50, 20)
	drv.Frames(2)
	is.True(ui.IsWindowOpen(tip.Window()))
	root.RemoveChild(root.Children()[0])
	root.AddChild(widget.NewContainer())
	drv.Frames(2)
	is.True(!ui.IsWindowOpen(tip.Window()))
}

// A disabled widget shows no tooltip: one showing as its widget is
// disabled hides, and the pointer coming back shows none.
func TestToolTip_NoneOnADisabledWidget(t *testing.T) {
	is := is.New(t)
	tip := textTip("Tip")
	ui, drv := tipUI(t, tip, img.Rect(20, 20, 120, 60))
	drv.Cursor = img.Pt(60, 40)
	drv.Frames(2)
	is.True(ui.IsWindowOpen(tip.Window())) // shown while enabled
	ui.Container.Children()[0].GetWidget().Disabled = true
	drv.Frames(1)
	is.True(!ui.IsWindowOpen(tip.Window())) // hidden as disabled
	drv.Cursor = img.Pt(300, 220)
	drv.Frames(1)
	drv.Cursor = img.Pt(60, 40)
	drv.Frames(2)
	is.True(!ui.IsWindowOpen(tip.Window())) // none on the disabled widget
}

// With ShowOnDisabled a tooltip shows on its disabled widget, as one
// telling why it is disabled.
func TestToolTip_ShowOnDisabled(t *testing.T) {
	is := is.New(t)
	tip := textTip("Unlocked at level 5", widget.ToolTipOpts.ShowOnDisabled(true))
	ui, drv := tipUI(t, tip, img.Rect(20, 20, 120, 60))
	ui.Container.Children()[0].GetWidget().Disabled = true
	drv.Cursor = img.Pt(60, 40)
	drv.Frames(2)
	is.True(ui.IsWindowOpen(tip.Window()))
}

// A disabled widget under the pointer costs its tooltip nothing a frame:
// it stays idle, making no state to show it.
func TestToolTip_IdleOnADisabledWidget(t *testing.T) {
	is := is.New(t)
	tip := textTip("Tip")
	ui, drv := tipUI(t, tip, img.Rect(20, 20, 120, 60))
	area := ui.Container.Children()[0].GetWidget()
	area.Disabled = true
	drv.Cursor = img.Pt(60, 40)
	drv.Frames(2)
	is.Equal(testing.AllocsPerRun(10, func() { tip.Update(area) }), 0.0)
}
