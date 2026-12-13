package widget_test

import (
	img "image"
	"image/color"
	"testing"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/event"
	"github.com/ebitenui/ebitenui/uitest"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/matryer/is"
)

// The gamepad's buttons the keys' drag goes by.
const (
	padActivate = ebiten.StandardGamepadButtonRightBottom
	padBack     = ebiten.StandardGamepadButtonRightRight
	padUp       = ebiten.StandardGamepadButtonLeftTop
	padDown     = ebiten.StandardGamepadButtonLeftBottom
	padLeft     = ebiten.StandardGamepadButtonLeftLeft
	padRight    = ebiten.StandardGamepadButtonLeftRight
)

// pickUp gives the focus to the drag source's own focus stop and picks it
// up by a gamepad's Activate: the drag's contents show.
func (s *dragScene) pickUp(t *testing.T) {
	t.Helper()
	s.ui.GamepadFocus = true
	s.ui.SetFocusedWidget(stopOf(t, s.root, s.source))
	s.drv.Button(padActivate)
	s.drv.Frames(1)
}

// stopOf returns the focus stop in root whose widget is w's.
func stopOf(t *testing.T, root *widget.Container, w widget.HasWidget) widget.Focuser {
	t.Helper()
	for _, f := range root.GetFocusers() {
		if f.GetWidget() == w.GetWidget() {
			return f
		}
	}
	t.Fatal("no focus stop of its own")
	return nil
}

// shownAt returns the middle of the drag's contents, where they show.
func (s *dragScene) shownAt() img.Point { return center(s.window.GetContainer().GetWidget().Rect) }

// The keys and the gamepads pick up the drag source holding the focus, by
// Activate, or Enter on its own focus stop, its contents over it; the
// directions, of the D-pad, the left stick or the arrow keys, take them to
// the drop target that way, and Activate or Enter drops them on the target
// they are over, the drop going from the source's middle to the target's.
// Without the focus, neither picks it up.
func TestDragAndDrop_TheKeysAndGamepadsDragFromTheFocus(t *testing.T) {
	pad := func(drv *uitest.Driver) { drv.Button(padActivate) }
	enter := func(drv *uitest.Driver) { drv.Key(ebiten.KeyEnter) }
	for _, c := range []struct {
		name       string
		take, down func(drv *uitest.Driver)
	}{
		{"a gamepad's D-pad", pad, func(drv *uitest.Driver) { drv.Button(padDown) }},
		{"a gamepad's left stick", pad, func(drv *uitest.Driver) { drv.Stick(ebiten.StandardGamepadAxisLeftStickVertical, 1, 1) }},
		{"the keys", enter, func(drv *uitest.Driver) { drv.Key(ebiten.KeyArrowDown) }},
	} {
		t.Run(c.name, func(t *testing.T) {
			is := is.New(t)
			drag := &recordDrag{}
			s := newDragScene(t, drag)
			s.ui.GamepadFocus = true
			stop := stopOf(t, s.root, s.source)
			c.take(s.drv)
			s.drv.Frames(1)
			is.True(!s.dragShown()) // without the focus

			s.ui.SetFocusedWidget(stop)
			c.take(s.drv)
			s.drv.Frames(1)
			is.True(s.dragShown())
			from, to := center(s.source.GetWidget().Rect), center(s.target.GetWidget().Rect)
			is.Equal(s.shownAt(), from) // over its source
			is.True(!drag.droppable())
			c.down(s.drv)
			is.Equal(s.shownAt(), to) // over the target below
			is.True(drag.droppable())
			is.Equal(drag.target, s.target)
			c.take(s.drv)
			is.Equal(s.drops, 1)
			is.Equal(img.Pt(s.dropped.SourceX, s.dropped.SourceY), from)
			is.Equal(img.Pt(s.dropped.TargetX, s.dropped.TargetY), to)
			is.Equal(drag.ended, []bool{true})
			is.True(!s.dragShown())
		})
	}
}

// A drag by the keys leaves nothing to the next: the keys' starts over its
// source again, and the pointer's follows the pointer.
func TestDragAndDrop_AKeysDragLeavesNothingToTheNext(t *testing.T) {
	is := is.New(t)
	s := newDragScene(t, &textDrag{})
	s.pickUp(t)
	s.drv.Button(padDown)
	s.drv.Button(padBack)
	s.pickUp(t)
	is.Equal(s.shownAt(), center(s.source.GetWidget().Rect))
	s.drv.Button(padBack)

	s.dropAt(middle(s.target))
	is.Equal(s.drops, 1)
}

// Back cancels a drag, the keys' or the pointer's, and is the drag's: the
// UI doesn't act on it too, calling its BackHandler.
func TestDragAndDrop_BackCancelsADragAndIsItsOwn(t *testing.T) {
	for name, drag := range map[string]func(t *testing.T, s *dragScene){
		"the gamepad's": func(t *testing.T, s *dragScene) {
			s.pickUp(t)
			s.drv.Button(padDown)
		},
		"the pointer's": func(_ *testing.T, s *dragScene) { s.grab() },
	} {
		t.Run(name, func(t *testing.T) {
			is := is.New(t)
			contents := &recordDrag{}
			s := newDragScene(t, contents)
			backs := 0
			s.ui.BackHandler = func() { backs++ }
			drag(t, s)
			is.True(s.dragShown())

			s.drv.Key(ebiten.KeyEscape)
			is.True(!s.dragShown())
			is.Equal(contents.ended, []bool{false})
			is.Equal(s.drops, 0)
			is.Equal(backs, 0)
		})
	}
}

// gridOf puts the scene's source first in a grid of 100 by 40 cells, 3 a
// row, and a drop target named for each name after it, adding its name to
// dropped as it takes a drop; "" is a cell taking none. It returns the
// targets by name.
func gridOf(s *dragScene, dropped *[]string, names ...string) map[string]*widget.Container {
	s.root.RemoveChildren()
	grid := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewGridLayout(widget.GridLayoutOpts.Columns(3))))
	grid.AddChild(s.source)
	targets := map[string]*widget.Container{}
	for _, n := range names {
		opts := []widget.Opt{widget.Opts.MinSize(100, 40)}
		if n != "" {
			opts = append(opts, takesDrops(dropped, n)...)
		}
		c := widget.NewContainer(widget.ContainerOpts.WidgetOpts(opts...))
		grid.AddChild(c)
		targets[n] = c
	}
	s.root.AddChild(grid)
	s.drv.Frames(1)
	return targets
}

// The keys take a drag the way they point, together, to the nearest drop
// target there that takes it, from the target chosen; past ones hidden,
// disabled or not taking it. With none that way, the choice stays, and
// with none chosen Activate drops it nowhere.
func TestDragAndDrop_TheKeysTakeItToTheNearestTargetTakingIt(t *testing.T) {
	refuse := widget.Opts.CanDrop(func(*widget.DragAndDropDroppedEventArgs) bool { return false })
	for _, c := range []struct {
		name  string
		set   func(e1 *widget.Container)
		moves [][]ebiten.StandardGamepadButton
		want  []string
	}{
		{name: "right", moves: [][]ebiten.StandardGamepadButton{{padRight}}, want: []string{"e1"}},
		{name: "right twice", moves: [][]ebiten.StandardGamepadButton{{padRight}, {padRight}}, want: []string{"e2"}},
		{name: "and back", moves: [][]ebiten.StandardGamepadButton{{padRight}, {padRight}, {padLeft}}, want: []string{"e1"}},
		{name: "down and right at once", moves: [][]ebiten.StandardGamepadButton{{padDown, padRight}}, want: []string{"y"}},
		{name: "up and right at once", moves: [][]ebiten.StandardGamepadButton{{padDown, padRight}, {padUp, padRight}}, want: []string{"e2"}},
		{name: "down and left at once", moves: [][]ebiten.StandardGamepadButton{{padRight}, {padRight}, {padDown, padLeft}}, want: []string{"y"}},
		{name: "up and left at once", moves: [][]ebiten.StandardGamepadButton{{padRight}, {padRight}, {padDown}, {padUp, padLeft}},
			want: []string{"e1"}},
		{name: "down and up at once", moves: [][]ebiten.StandardGamepadButton{{padDown, padUp}}},
		{name: "none that way", moves: [][]ebiten.StandardGamepadButton{{padLeft}}},
		{name: "none past the last", moves: [][]ebiten.StandardGamepadButton{{padRight}, {padRight}, {padRight}}, want: []string{"e2"}},
		{name: "past one refusing", set: func(e1 *widget.Container) { refuse(e1.GetWidget()) },
			moves: [][]ebiten.StandardGamepadButton{{padRight}}, want: []string{"e2"}},
		{name: "past one disabled", set: func(e1 *widget.Container) { e1.GetWidget().Disabled = true },
			moves: [][]ebiten.StandardGamepadButton{{padRight}}, want: []string{"e2"}},
		{name: "past one hidden", set: func(e1 *widget.Container) { e1.GetWidget().SetVisibility(widget.VisibilityHide) },
			moves: [][]ebiten.StandardGamepadButton{{padRight}}, want: []string{"e2"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			is := is.New(t)
			s := newDragScene(t, &textDrag{})
			var dropped []string
			targets := gridOf(s, &dropped, "e1", "e2", "", "y", "z")
			if c.set != nil {
				c.set(targets["e1"])
			}
			s.pickUp(t)
			for _, m := range c.moves {
				s.drv.Button(m[0], m[1:]...)
			}
			want := center(s.source.GetWidget().Rect)
			if len(c.want) > 0 {
				want = center(targets[c.want[0]].GetWidget().Rect)
			}
			is.Equal(s.shownAt(), want)
			s.drv.Button(padActivate)
			is.Equal(dropped, c.want)
		})
	}
}

// A target the keys chose that is hidden, or stops taking the drag, as it
// goes leaves the drag over its source again, the choice forgotten as it
// is back, dropping nowhere; one hidden as the drop goes takes none.
func TestDragAndDrop_TheKeysChoiceGoneLeavesItOverItsSource(t *testing.T) {
	for name, lose := range map[string]func(s *dragScene) func(){
		"hidden": func(s *dragScene) func() { return hide(s, s.target) },
		"no longer taking": func(s *dragScene) func() {
			s.target.GetWidget().Disabled = true
			return func() { s.target.GetWidget().Disabled = false }
		},
	} {
		t.Run(name, func(t *testing.T) {
			is := is.New(t)
			contents := &recordDrag{}
			s := newDragScene(t, contents)
			s.pickUp(t)
			s.drv.Button(padDown)
			back := lose(s)
			s.drv.Frames(1)
			is.Equal(s.shownAt(), center(s.source.GetWidget().Rect))
			is.True(!contents.droppable())
			back()
			s.drv.Frames(1)
			is.Equal(s.shownAt(), center(s.source.GetWidget().Rect))
			s.drv.Button(padActivate)
			is.Equal(s.drops, 0)
			is.Equal(contents.ended, []bool{false})
		})
	}
	t.Run("hidden as it drops", func(t *testing.T) {
		is := is.New(t)
		s := newDragScene(t, &textDrag{})
		s.pickUp(t)
		s.drv.Button(padDown)
		s.drv.Pads[0].Buttons[padActivate] = true
		s.drv.Frames(1)
		s.drv.Pads[0].Buttons[padActivate] = false
		hide(s, s.target)
		s.drv.Frames(2)
		is.Equal(s.drops, 0)
	})
}

// The pointer moves nothing of the keys' drag: a click over a target
// drops nothing there.
func TestDragAndDrop_ThePointerLeavesTheKeysDrag(t *testing.T) {
	is := is.New(t)
	s := newDragScene(t, &textDrag{})
	s.pickUp(t)
	s.drv.Click(center(s.target.GetWidget().Rect))
	s.drv.Frames(1)
	is.True(s.dragShown())
	is.Equal(s.shownAt(), center(s.source.GetWidget().Rect))
	is.Equal(s.drops, 0)
}

// StartDragByKeys starts the keys' drag of a source without the focus;
// StopDrag after it, before it starts, keeps it from starting.
func TestDragAndDrop_StartDragByKeys(t *testing.T) {
	is := is.New(t)
	contents := &recordDrag{}
	s := newDragScene(t, contents)
	s.ui.GamepadFocus = true
	s.dnd.StartDragByKeys()
	s.dnd.StopDrag()
	s.drv.Frames(3)
	is.True(!s.dragShown())
	is.Equal(contents.ended, nil)

	s.dnd.StartDragByKeys()
	s.drv.Frames(2)
	is.Equal(s.ui.GetFocusedWidget(), nil)
	is.Equal(s.shownAt(), center(s.source.GetWidget().Rect))
	s.drv.Button(padDown)
	s.drv.Button(padActivate)
	is.Equal(s.drops, 1)
}

// sourceOf returns a 100 by 40 drag source holding w, if not nil, and
// whether a drag of it shows.
func sourceOf(w widget.PreferredSizeLocateableWidget) (*widget.Container, func(ui *ebitenui.UI) bool) {
	var window *widget.Window
	c := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewAnchorLayout()), widget.ContainerOpts.WidgetOpts(widget.Opts.MinSize(100, 40),
		widget.Opts.EnableDragAndDrop(widget.NewDragAndDrop(widget.DragAndDropOpts.ContentsCreator(&textDrag{})))))
	c.GetWidget().DragAndDropEvent.AddHandler(event.WrapHandler(func(a *widget.DragAndDropEventArgs) { window = a.Window }))
	if w != nil {
		c.AddChild(w)
	}
	return c, func(ui *ebitenui.UI) bool { return window != nil && ui.IsWindowOpen(window) }
}

// Activate picks up the widget holding the focus that is a drag source,
// not clicking it, and else, when it activates nothing there, its nearest
// holder that is one.
func TestDragAndDrop_ActivatePicksUpTheFocusedSourceOrItsHolder(t *testing.T) {
	for _, c := range []struct {
		name          string
		make          func(t *testing.T, clicks *int) (root widget.PreferredSizeLocateableWidget, focus widget.Focuser, shown func(*ebitenui.UI) bool)
		clicks        int
		dragged, held bool
	}{
		{name: "a button that is a source", dragged: true, make: func(t *testing.T, clicks *int) (widget.PreferredSizeLocateableWidget, widget.Focuser, func(*ebitenui.UI) bool) {
			var window *widget.Window
			b := newButton(t, widget.ButtonOpts.ClickedHandler(func(*widget.ButtonClickedEventArgs) { *clicks++ }), widget.ButtonOpts.WidgetOpts(
				widget.Opts.EnableDragAndDrop(widget.NewDragAndDrop(widget.DragAndDropOpts.ContentsCreator(&textDrag{})))))
			b.GetWidget().DragAndDropEvent.AddHandler(event.WrapHandler(func(a *widget.DragAndDropEventArgs) { window = a.Window }))
			return b, b, func(ui *ebitenui.UI) bool { return window != nil && ui.IsWindowOpen(window) }
		}},
		{name: "a slider in a source", dragged: true, make: func(t *testing.T, _ *int) (widget.PreferredSizeLocateableWidget, widget.Focuser, func(*ebitenui.UI) bool) {
			s := newSlider(t, widget.SliderOpts.WidgetOpts(widget.Opts.MinSize(80, 20)))
			c, shown := sourceOf(s)
			return c, s, shown
		}},
		{name: "a button in a source", clicks: 1, make: func(t *testing.T, clicks *int) (widget.PreferredSizeLocateableWidget, widget.Focuser, func(*ebitenui.UI) bool) {
			b := newButton(t, widget.ButtonOpts.ClickedHandler(func(*widget.ButtonClickedEventArgs) { *clicks++ }), widget.ButtonOpts.WidgetOpts(widget.Opts.MinSize(80, 20)))
			c, shown := sourceOf(b)
			return c, b, shown
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			is := is.New(t)
			clicks := 0
			source, focus, shown := c.make(t, &clicks)
			root := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout()))
			root.AddChild(source)
			ui := &ebitenui.UI{Container: root, PrimaryTheme: textTheme(t), KeyFocus: true, GamepadFocus: true}
			drv := uitest.New(t, 320, 240, ui.Update, ui.Draw)
			drv.Frames(1)
			ui.SetFocusedWidget(focus)
			drv.Button(padActivate)
			drv.Frames(1)
			is.Equal(shown(ui), c.dragged)
			is.Equal(clicks, c.clicks)
		})
	}
}

// A drag source holding nothing that takes the focus is a focus stop of
// its own, which the keys reach, telling of the focus as it takes it and
// loses it; one holding a widget that takes the focus is not, nor one
// hidden or disabled.
func TestDragAndDrop_ASourceHoldingNothingFocusableIsAFocusStop(t *testing.T) {
	text := func(t *testing.T) widget.PreferredSizeLocateableWidget {
		return widget.NewText(widget.TextOpts.Text("Drag me", loadFont(t), color.White))
	}
	for _, c := range []struct {
		name string
		hold func(t *testing.T) widget.PreferredSizeLocateableWidget
		set  func(w *widget.Widget)
		stop bool
	}{
		{name: "holding nothing", stop: true},
		{name: "holding a text", hold: text, stop: true},
		{name: "holding a button", hold: func(t *testing.T) widget.PreferredSizeLocateableWidget { return newButton(t) }},
		{name: "hidden", set: func(w *widget.Widget) { w.SetVisibility(widget.VisibilityHide) }},
		{name: "disabled", set: func(w *widget.Widget) { w.Disabled = true }},
	} {
		t.Run(c.name, func(t *testing.T) {
			is := is.New(t)
			var held widget.PreferredSizeLocateableWidget
			if c.hold != nil {
				held = c.hold(t)
			}
			source, _ := sourceOf(held)
			if c.set != nil {
				c.set(source.GetWidget())
			}
			root := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout()))
			root.AddChild(source)
			var told []bool
			source.GetWidget().FocusEvent.AddHandler(event.WrapHandler(func(a *widget.FocusEventArgs) { told = append(told, a.Focused) }))
			ui := &ebitenui.UI{Container: root, KeyFocus: true}
			drv := uitest.New(t, 320, 240, ui.Update, ui.Draw)
			drv.Frames(1)

			own := 0
			for _, f := range root.GetFocusers() {
				if f.GetWidget() == source.GetWidget() {
					own++
				}
			}
			is.Equal(own == 1, c.stop)
			if !c.stop {
				return
			}
			drv.Key(ebiten.KeyTab)
			is.Equal(ui.GetFocusedWidget().GetWidget(), source.GetWidget())
			ui.SetFocusedWidget(nil)
			drv.Frames(1)
			is.Equal(told, []bool{true, false})
		})
	}
}

// The keys drop on the target they chose, though another, held in it, lies
// at its middle, where the pointer would drop on that one.
func TestDragAndDrop_TheKeysDropOnTheTargetTheyChose(t *testing.T) {
	is := is.New(t)
	s := newDragScene(t, &textDrag{})
	var dropped []string
	outer := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewAnchorLayout()),
		widget.ContainerOpts.WidgetOpts(append(takesDrops(&dropped, "outer"), widget.Opts.MinSize(100, 80))...))
	outer.AddChild(widget.NewContainer(widget.ContainerOpts.WidgetOpts(append(takesDrops(&dropped, "inner"), widget.Opts.MinSize(60, 30),
		widget.Opts.LayoutData(widget.AnchorLayoutData{HorizontalPosition: widget.AnchorCenter, VerticalPosition: widget.AnchorCenter}))...)))
	s.root.RemoveChildren()
	s.root.AddChild(s.source, outer)
	s.drv.Frames(1)
	s.pickUp(t)
	s.drv.Button(padDown)
	s.drv.Button(padActivate)
	is.Equal(dropped, []string{"outer"})
}
