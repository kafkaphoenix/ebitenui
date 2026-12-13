package ebitenui_test

import (
	"image"
	"image/color"
	"testing"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/themes"
	"github.com/ebitenui/ebitenui/uitest"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/matryer/is"
)

// newMenu returns a context menu of two buttons, one above the other, the
// first one and the count of its clicks.
func newMenu() (menu *widget.Container, first *widget.Button, clicks *int) {
	clicks = new(int)
	size := widget.ButtonOpts.WidgetOpts(widget.Opts.MinSize(60, 20))
	first = focusButton(image.Rectangle{}, size, widget.ButtonOpts.ClickedHandler(func(*widget.ButtonClickedEventArgs) { *clicks++ }))
	second := focusButton(image.Rectangle{}, size)
	menu = widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout(widget.RowLayoutOpts.Direction(widget.DirectionVertical))))
	menu.AddChild(first, second)
	return menu, first, clicks
}

// The context-menu key, and Shift+F10, open the focused widget's context
// menu below it, the focus on the menu's first widget; Back closes it,
// rather than calling BackHandler, and gives the focus back. With
// GamepadFocus on, a gamepad's Menu button opens it too. With nothing
// focused, the key opens nothing.
func TestUI_TheContextMenuKeyOpensTheFocusedWidgetsMenu(t *testing.T) {
	is := is.New(t)

	menu, first, _ := newMenu()
	b := focusButton(image.Rect(10, 10, 60, 30), widget.ButtonOpts.WidgetOpts(widget.Opts.ContextMenu(menu)))
	ui := focusUI(b)
	backs := 0
	ui.BackHandler = func() { backs++ }
	d, press := useDevices(t, ui)
	open := func() bool {
		w := b.GetWidget().ContextMenuWindow
		return w != nil && ui.IsWindowOpen(w)
	}
	press(ebiten.KeyContextMenu)
	is.True(!open()) // nothing focused

	ui.SetFocusedWidget(b)
	press(ebiten.KeyContextMenu)
	is.True(open())
	is.True(ui.GetFocusedWidget() == first)
	ui.Draw(ebiten.NewImage(200, 200))
	is.Equal(menu.GetWidget().Rect.Min, image.Pt(10, 30)) // below the widget

	press(ebiten.KeyEscape)
	is.True(!open())
	is.True(ui.GetFocusedWidget() == b)
	is.Equal(backs, 0)

	press(ebiten.KeyF10)
	is.True(!open()) // F10 alone
	d.Keys[ebiten.KeyShift] = true
	press(ebiten.KeyF10)
	d.Keys[ebiten.KeyShift] = false
	is.True(open())
	press(ebiten.KeyEscape)

	press(ebiten.StandardGamepadButtonCenterRight)
	is.True(!open()) // GamepadFocus off
	ui.GamepadFocus = true
	press(ebiten.StandardGamepadButtonCenterRight)
	is.True(open())
	press(ebiten.StandardGamepadButtonRightRight)
	is.True(!open())
	is.True(ui.GetFocusedWidget() == b)
	is.Equal(backs, 0)

	press(ebiten.KeyEscape)
	is.Equal(backs, 1) // no menu open: BackHandler
}

// A focused widget without a context menu opens its nearest parent's;
// with none up the tree, the key opens nothing.
func TestUI_TheContextMenuKeyOpensTheNearestParentsMenu(t *testing.T) {
	is := is.New(t)

	menu, first, _ := newMenu()
	b := focusButton(image.Rect(10, 10, 60, 30))
	group := widget.NewContainer(widget.ContainerOpts.WidgetOpts(widget.Opts.ContextMenu(menu)))
	group.AddChild(b)
	lone := focusButton(image.Rect(100, 10, 150, 30))
	ui := focusUI(group, lone)
	_, press := useDevices(t, ui)

	ui.SetFocusedWidget(lone)
	press(ebiten.KeyContextMenu)
	is.True(ui.GetFocusedWidget() == lone) // nothing opened

	ui.SetFocusedWidget(b)
	press(ebiten.KeyContextMenu)
	is.True(ui.IsWindowOpen(group.GetWidget().ContextMenuWindow))
	is.True(ui.GetFocusedWidget() == first)
}

// A menu keys opened that closes on a click closes as a key chooses in it,
// after the choice: Enter let go, or a gamepad's A. One set not to close
// stays open.
func TestUI_AMenuKeysOpenedClosesOnAChoice(t *testing.T) {
	for name, tc := range map[string]struct {
		mode   widget.WindowCloseMode
		choose any
		closes bool
	}{
		"Enter":                      {widget.WindowCloseClick, ebiten.KeyEnter, true},
		"Space":                      {widget.WindowCloseClick, ebiten.KeySpace, true},
		"A":                          {widget.WindowCloseClick, ebiten.StandardGamepadButtonRightBottom, true},
		"Enter, closing on none":     {widget.WindowCloseNone, ebiten.KeyEnter, false},
		"Enter, closing on clickout": {widget.WindowCloseClickOut, ebiten.KeyEnter, false},
	} {
		t.Run(name, func(t *testing.T) {
			is := is.New(t)

			menu, _, clicks := newMenu()
			b := focusButton(image.Rect(10, 10, 60, 30), widget.ButtonOpts.WidgetOpts(
				widget.Opts.ContextMenu(menu), widget.Opts.ContextMenuCloseMode(tc.mode)))
			ui := focusUI(b)
			ui.GamepadFocus = true
			_, press := useDevices(t, ui)
			ui.SetFocusedWidget(b)
			press(ebiten.KeyContextMenu)

			press(tc.choose)
			is.Equal(*clicks, 1) // chosen
			is.Equal(ui.IsWindowOpen(b.GetWidget().ContextMenuWindow), !tc.closes)
			if tc.closes {
				is.True(ui.GetFocusedWidget() == b)
			}
		})
	}
}

// A context menu whose text takes its looks from the theme is measured with
// the UI's theme as it opens, and placed at its size.
func TestUI_ContextMenuTakesTheUIsTheme(t *testing.T) {
	is := is.New(t)
	theme := textTheme(t, color.White)
	menu := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewAnchorLayout()))
	menu.AddChild(widget.NewText(widget.TextOpts.TextLabel("Copy")))
	b := focusButton(image.Rect(10, 10, 60, 30), widget.ButtonOpts.WidgetOpts(widget.Opts.ContextMenu(menu)))
	ui := focusUI(b)
	ui.PrimaryTheme = theme
	_, press := useDevices(t, ui)
	ui.SetFocusedWidget(b)
	press(ebiten.KeyContextMenu)
	w := b.GetWidget().ContextMenuWindow
	is.True(w != nil && ui.IsWindowOpen(w))
	is.Equal(menu.GetWidget().GetTheme(), theme)
	is.True(w.GetContainer().GetWidget().Rect.Dx() > 0) // placed at its size
}

// A widget shown again, in a window opened again or a page of a flip book
// shown again, even one swapped out within an update, passes its events on
// to the UI once: a right click on it opens one context menu.
func TestUI_AWidgetShownAgainOpensOneContextMenu(t *testing.T) {
	update := func(ui *ebitenui.UI) {
		ui.Update()
	}
	for name, tc := range map[string]func(ui *ebitenui.UI, root, page *widget.Container){
		"window opened again": func(ui *ebitenui.UI, _, page *widget.Container) {
			w := widget.NewWindow(widget.WindowOpts.Contents(page))
			w.SetLocation(image.Rect(0, 0, 100, 100))
			for range 3 {
				ui.AddWindow(w)
				update(ui)
				w.Close()
				update(ui)
			}
			ui.AddWindow(w)
		},
		"page shown again": func(ui *ebitenui.UI, root, page *widget.Container) {
			fb := widget.NewFlipBook()
			root.AddChild(fb)
			for range 3 {
				fb.SetPage(page)
				update(ui)
				fb.SetPage(widget.NewContainer())
				update(ui)
			}
			fb.SetPage(page)
		},
		"page swapped out within an update": func(_ *ebitenui.UI, root, page *widget.Container) {
			fb := widget.NewFlipBook()
			root.AddChild(fb)
			for range 3 {
				fb.SetPage(page)
				fb.SetPage(widget.NewContainer())
			}
			fb.SetPage(page)
		},
	} {
		t.Run(name, func(t *testing.T) {
			is := is.New(t)
			menu, _, _ := newMenu()
			page := widget.NewContainer(widget.ContainerOpts.WidgetOpts(widget.Opts.MinSize(100, 100), widget.Opts.ContextMenu(menu)))
			root := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout()))
			ui := &ebitenui.UI{Container: root, PrimaryTheme: themes.GetBasicDarkTheme()}
			d, _ := useDevices(t, ui)
			tc(ui, root, page)
			update(ui)
			ui.Draw(ebiten.NewImage(200, 200))
			open := ui.WindowCount()
			for _, down := range []bool{true, false} {
				d.Cursor, d.Mouse[ebiten.MouseButtonRight] = image.Pt(50, 50), down
				update(ui)
			}
			is.Equal(ui.WindowCount(), open+1) // one menu
		})
	}
}

// OpenContextMenu opens a widget's context menu, or its nearest parent's,
// below the widget, the focus on the menu's first widget; as the menu
// closes on a choice, the focus goes back to the widget focused before.
func TestUI_OpenContextMenuOpensAWidgetsMenuBelowIt(t *testing.T) {
	for name, inParent := range map[string]bool{"its own": false, "its parent's": true} {
		t.Run(name, func(t *testing.T) {
			is := is.New(t)

			menu, first, clicks := newMenu()
			withMenu := []widget.Opt{widget.Opts.ContextMenu(menu), widget.Opts.ContextMenuCloseMode(widget.WindowCloseClick)}
			var b *widget.Button
			var owner widget.PreferredSizeLocateableWidget
			if inParent {
				b = focusButton(image.Rect(10, 10, 60, 30))
				group := widget.NewContainer(widget.ContainerOpts.WidgetOpts(withMenu...))
				group.AddChild(b)
				owner = group
			} else {
				b = focusButton(image.Rect(10, 10, 60, 30), widget.ButtonOpts.WidgetOpts(withMenu...))
				owner = b
			}
			other := focusButton(image.Rect(100, 10, 150, 30))
			ui := focusUI(owner, other)
			_, press := useDevices(t, ui)
			ui.SetFocusedWidget(other)

			is.True(ui.OpenContextMenu(b))
			window := owner.GetWidget().ContextMenuWindow
			is.True(ui.IsWindowOpen(window))
			is.True(ui.GetFocusedWidget() == first)
			ui.Draw(ebiten.NewImage(200, 200))
			is.Equal(menu.GetWidget().Rect.Min, image.Pt(10, 30)) // below the widget

			press(ebiten.KeyEnter)
			is.Equal(*clicks, 1)
			is.True(!ui.IsWindowOpen(window))
			is.True(ui.GetFocusedWidget() == other)
		})
	}
}

// OpenContextMenu opens nothing for no widget, a hidden or disabled one,
// one the UI doesn't hold, or one with no context menu up its tree, and
// the focus stays where it is.
func TestUI_OpenContextMenuOpensNothingForAWidgetThatCannot(t *testing.T) {
	for name, tc := range map[string]func(b *widget.Button, group *widget.Container) widget.HasWidget{
		"no widget": func(*widget.Button, *widget.Container) widget.HasWidget { return nil },
		"hidden": func(b *widget.Button, _ *widget.Container) widget.HasWidget {
			b.GetWidget().SetVisibility(widget.VisibilityHide)
			return b
		},
		"in a hidden parent": func(b *widget.Button, group *widget.Container) widget.HasWidget {
			group.GetWidget().SetVisibility(widget.VisibilityHide)
			return b
		},
		"disabled": func(b *widget.Button, _ *widget.Container) widget.HasWidget {
			b.GetWidget().Disabled = true
			return b
		},
		"in a disabled parent": func(b *widget.Button, group *widget.Container) widget.HasWidget {
			group.GetWidget().Disabled = true
			return b
		},
		"not in the UI": func(*widget.Button, *widget.Container) widget.HasWidget {
			menu, _, _ := newMenu()
			return focusButton(image.Rect(10, 10, 60, 30), widget.ButtonOpts.WidgetOpts(widget.Opts.ContextMenu(menu)))
		},
		"without a menu": func(_ *widget.Button, group *widget.Container) widget.HasWidget {
			lone := focusButton(image.Rect(10, 40, 60, 60))
			group.AddChild(lone)
			return lone
		},
	} {
		t.Run(name, func(t *testing.T) {
			is := is.New(t)

			menu, _, _ := newMenu()
			b := focusButton(image.Rect(10, 10, 60, 30), widget.ButtonOpts.WidgetOpts(widget.Opts.ContextMenu(menu)))
			group := widget.NewContainer()
			group.AddChild(b)
			other := focusButton(image.Rect(100, 10, 150, 30))
			ui := focusUI(group, other)
			useDevices(t, ui)
			ui.SetFocusedWidget(other)
			w := tc(b, group)

			is.True(!ui.OpenContextMenu(w))
			ui.Update()
			is.Equal(ui.WindowCount(), 0)
			is.True(ui.GetFocusedWidget() == other)
		})
	}
}

// A menu OpenContextMenu opens closes the one open, whether code or a
// right click opened it, and takes the focus; as the last closes, the
// focus goes back to the widget focused before the first opened.
func TestUI_OpenContextMenuClosesTheMenuOpen(t *testing.T) {
	for name, rightClick := range map[string]bool{"opened by code": false, "opened by a right click": true} {
		t.Run(name, func(t *testing.T) {
			is := is.New(t)

			menuA, firstA, _ := newMenu()
			menuB, firstB, _ := newMenu()
			a := focusButton(image.Rect(10, 10, 60, 30), widget.ButtonOpts.WidgetOpts(widget.Opts.ContextMenu(menuA)))
			b := focusButton(image.Rect(70, 10, 120, 30), widget.ButtonOpts.WidgetOpts(widget.Opts.ContextMenu(menuB)))
			other := focusButton(image.Rect(130, 10, 180, 30))
			ui := focusUI(a, b, other)
			d, press := useDevices(t, ui)
			ui.SetFocusedWidget(other)

			if rightClick {
				for _, down := range []bool{true, false} {
					d.Cursor, d.Mouse[ebiten.MouseButtonRight] = image.Pt(20, 20), down
					ui.Update()
				}
			} else {
				is.True(ui.OpenContextMenu(a))
			}
			is.True(ui.IsWindowOpen(a.GetWidget().ContextMenuWindow))
			is.True(ui.OpenContextMenu(b))
			ui.Update()
			is.True(!ui.IsWindowOpen(a.GetWidget().ContextMenuWindow))
			is.True(ui.IsWindowOpen(b.GetWidget().ContextMenuWindow))
			is.True(ui.GetFocusedWidget() == firstB) // the first menu's closing takes nothing

			is.True(ui.OpenContextMenu(a)) // and again
			ui.Update()
			is.True(!ui.IsWindowOpen(b.GetWidget().ContextMenuWindow))
			is.True(ui.GetFocusedWidget() == firstA)

			press(ebiten.KeyEscape)
			is.True(!ui.IsWindowOpen(a.GetWidget().ContextMenuWindow))
			is.True(ui.GetFocusedWidget() == other)
		})
	}
}

// A button's click opens a menu below it, as a menu bar's do, by the mouse
// and by a finger.
func TestUI_OpenContextMenuFromAClick(t *testing.T) {
	for name, tap := range map[string]bool{"mouse": false, "finger": true} {
		t.Run(name, func(t *testing.T) {
			is := is.New(t)

			menu, first, _ := newMenu()
			var ui *ebitenui.UI
			var b *widget.Button
			b = focusButton(image.Rect(10, 10, 60, 30),
				widget.ButtonOpts.WidgetOpts(widget.Opts.ContextMenu(menu)),
				widget.ButtonOpts.ClickedHandler(func(*widget.ButtonClickedEventArgs) { ui.OpenContextMenu(b) }))
			ui = focusUI(b)
			d := uitest.New(t, 200, 200, ui.Update, ui.Draw)
			d.Frames(1)

			if tap {
				d.Tap(image.Pt(20, 20))
			} else {
				d.Click(image.Pt(20, 20))
			}
			d.Frames(1)
			is.True(ui.IsWindowOpen(b.GetWidget().ContextMenuWindow))
			is.True(ui.GetFocusedWidget() == first)
			is.Equal(menu.GetWidget().Rect.Min, image.Pt(10, 30))
		})
	}
}
