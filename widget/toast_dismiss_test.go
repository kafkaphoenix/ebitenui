package widget_test

import (
	"image"
	"testing"
	"time"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/input"
	"github.com/ebitenui/ebitenui/uitest"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/matryer/is"
)

// dismissing is a UI of toasts taking keys and gamepads, counting the
// times its BackHandler is called and the messages dismissed.
type dismissing struct {
	ui        *ebitenui.UI
	drv       *uitest.Driver
	backs     int
	dismissed []string
}

// start puts widgets in a column of d's UI, taking keys and gamepads, laid
// out, with one gamepad.
func (d *dismissing) start(t *testing.T, widgets ...widget.PreferredSizeLocateableWidget) {
	t.Helper()
	d.ui, d.drv = column(t, widgets...)
	d.ui.GamepadFocus = true
	d.ui.BackHandler = func() { d.backs++ }
	d.drv.Pads = make([]uitest.Pad, 1)
}

// toast returns a toast showing its messages for an hour, 200 by 40, with
// opts, its dismissals told to d.
func (d *dismissing) toast(opts ...widget.ToastOpt) *widget.Toast {
	return widget.NewToast(append([]widget.ToastOpt{widget.ToastOpts.Duration(time.Hour),
		widget.ToastOpts.ContainerOpts(widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.MinSize(200, 40))),
		widget.ToastOpts.DismissedHandler(func(a *widget.ToastDismissedEventArgs) { d.dismissed = append(d.dismissed, a.Message) }),
	}, opts...)...)
}

// show shows message on each toast in turn, an update apart.
func (d *dismissing) show(toasts []*widget.Toast, messages ...string) {
	for i, t := range toasts {
		t.Show(messages[i])
		d.drv.Frames(1)
	}
}

// swipe presses at from, moves the press dx across over two updates and
// lets go, with the mouse or a finger.
func (d *dismissing) swipe(from image.Point, dx int, finger bool) {
	put := func(at image.Point, down bool) {
		if finger {
			d.drv.Touches = d.drv.Touches[:0]
			if down {
				d.drv.Touches = append(d.drv.Touches, at)
			}
		} else {
			d.drv.Cursor, d.drv.Mouse[ebiten.MouseButtonLeft] = at, down
		}
		d.drv.Frames(1)
	}
	put(from, true)
	put(from.Add(image.Pt(dx/2, 0)), true)
	put(from.Add(image.Pt(dx, 0)), true)
	put(from.Add(image.Pt(dx, 0)), false)
}

// middle returns the middle of w's rectangle.
func middle(w widget.HasWidget) image.Point {
	r := w.GetWidget().Rect
	return r.Min.Add(r.Size().Div(2))
}

// Back dismisses the newest dismissible toast showing, the toast shown last
// of two shown in the same update, rather than calling BackHandler; with
// none, it calls it. A toast not dismissible stays, and one shown again is
// the newest.
func TestToast_BackDismissesTheNewest(t *testing.T) {
	is := is.New(t)
	d := &dismissing{}
	a, b, c := d.toast(widget.ToastOpts.Dismissible()), d.toast(widget.ToastOpts.Dismissible()), d.toast()
	d.start(t, a, b, c)
	d.show([]*widget.Toast{a, c, b}, "a", "c", "b")
	d.drv.Key(ebiten.KeyEscape)
	is.Equal(d.dismissed, []string{"b"})
	is.True(a.Showing() && !b.Showing() && c.Showing())
	d.drv.Key(ebiten.KeyEscape)
	is.Equal(d.dismissed, []string{"b", "a"})
	is.Equal(d.backs, 0)
	d.drv.Key(ebiten.KeyEscape)
	is.Equal(d.backs, 1) // none left
	is.True(c.Showing())

	d.show([]*widget.Toast{a, b, a}, "a", "b", "a again")
	d.drv.Key(ebiten.KeyEscape)
	is.Equal(d.dismissed[2:], []string{"a again"})
	a.Show("a")
	b.Show("b")
	d.drv.Frames(1)
	d.drv.Key(ebiten.KeyEscape)
	is.Equal(d.dismissed[3:], []string{"b"}) // as new: the last
}

// backTaker is a widget that takes every Back, as an open combo does.
type backTaker struct{ *widget.Container }

func (b backTaker) Update(updObj *widget.UpdateObject) {
	b.Container.Update(updObj)
	updObj.Actions.Take(widget.ActionBack)
}

// A Back a widget takes, before or after the toast, dismisses nothing.
func TestToast_BackTakenByAWidgetFirst(t *testing.T) {
	is := is.New(t)
	for _, takerFirst := range []bool{true, false} {
		d := &dismissing{}
		toast := d.toast(widget.ToastOpts.Dismissible())
		taker := backTaker{widget.NewContainer()}
		if takerFirst {
			d.start(t, taker, toast)
		} else {
			d.start(t, toast, taker)
		}
		d.show([]*widget.Toast{toast}, "saved")
		d.drv.Key(ebiten.KeyEscape)
		is.True(toast.Showing())
		is.Equal([]any{d.dismissed, d.backs}, []any{[]string(nil), 0})
	}
}

// Back comes from its bindings: a gamepad's right face button with
// GamepadFocus, not without; rebound to F3 and a gamepad's left face
// button, they dismiss, and Escape and the right face button no more.
func TestToast_BackByItsBindings(t *testing.T) {
	is := is.New(t)
	d := &dismissing{}
	toast := d.toast(widget.ToastOpts.Dismissible())
	d.start(t, toast)
	pad := func(b ebiten.StandardGamepadButton) {
		d.drv.Pads[0].Buttons[b] = true
		d.drv.Frames(1)
		d.drv.Pads[0].Buttons[b] = false
		d.drv.Frames(1)
	}
	d.show([]*widget.Toast{toast}, "1")
	pad(ebiten.StandardGamepadButtonRightRight)
	is.True(!toast.Showing())

	d.ui.GamepadFocus = false
	d.show([]*widget.Toast{toast}, "2")
	pad(ebiten.StandardGamepadButtonRightRight)
	is.True(toast.Showing())

	d.ui.GamepadFocus = true
	b := input.DefaultBindings()
	b[input.CommandBack] = []input.Binding{input.Key(ebiten.KeyF3), input.Pad(ebiten.StandardGamepadButtonRightLeft)}
	d.ui.Bindings = &b
	d.drv.Key(ebiten.KeyEscape)
	pad(ebiten.StandardGamepadButtonRightRight)
	is.True(toast.Showing())
	d.drv.Key(ebiten.KeyF3)
	is.True(!toast.Showing())
	d.show([]*widget.Toast{toast}, "3")
	pad(ebiten.StandardGamepadButtonRightLeft)
	is.True(!toast.Showing())
	is.Equal(d.dismissed, []string{"1", "2", "3"}) // 2 by F3
	is.Equal(d.backs, 0)
}

// A finger or the mouse swiping a dismissible toast sideways past a third
// of its width dismisses it, either way; a shorter swipe puts it back. A
// toast not dismissible doesn't follow, and a swipe beside a toast leaves
// it.
func TestToast_SwipeDismisses(t *testing.T) {
	is := is.New(t)
	for _, finger := range []bool{false, true} {
		d := &dismissing{}
		toast, still := d.toast(widget.ToastOpts.Dismissible()), d.toast()
		d.start(t, toast, still)
		d.show([]*widget.Toast{toast, still}, "swiped", "still")
		d.swipe(middle(still), 120, finger)
		is.True(still.Showing() && toast.Showing())
		at := middle(toast)
		d.swipe(at, 60, finger) // under a third of 200
		is.True(toast.Showing())
		d.swipe(at, 70, finger)
		is.True(!toast.Showing())
		d.show([]*widget.Toast{toast}, "back")
		d.swipe(at, -70, finger)
		is.True(!toast.Showing())
		is.Equal(d.dismissed, []string{"swiped", "back"})
	}
}

// A toast's time waits while a press holds it: shown for 6 updates, it
// shows on through a press of 20, and goes the rest of its time after.
func TestToast_TimeWaitsWhilePressed(t *testing.T) {
	is := is.New(t)
	d := &dismissing{}
	toast := d.toast(widget.ToastOpts.Dismissible(), widget.ToastOpts.Duration(100*time.Millisecond))
	d.start(t, toast)
	toast.Show("held")
	d.drv.Frames(2)
	d.drv.Cursor, d.drv.Mouse[ebiten.MouseButtonLeft] = middle(toast), true
	d.drv.Frames(20)
	is.True(toast.Showing())
	d.drv.Mouse[ebiten.MouseButtonLeft] = false
	d.drv.Frames(3)
	is.True(toast.Showing())
	d.drv.Frames(1)
	is.True(!toast.Showing())
	is.Equal(d.dismissed, []string(nil)) // gone by its time
}

// A press on a toast's button that swipes clicks nothing; one let go where
// it went down clicks it, and the toast stays.
func TestToast_SwipeTakesTheClick(t *testing.T) {
	is := is.New(t)
	clicks := 0
	button := widget.NewButton(widget.ButtonOpts.TextLabel("Undo"), widget.ButtonOpts.WidgetOpts(widget.WidgetOpts.MinSize(80, 30)),
		widget.ButtonOpts.ClickedHandler(func(*widget.ButtonClickedEventArgs) { clicks++ }))
	d := &dismissing{}
	toast := d.toast(widget.ToastOpts.Dismissible())
	d.start(t, toast)
	toast.ShowContent(button)
	d.drv.Frames(1)
	d.swipe(middle(button), 30, false) // a swipe, under a third
	is.Equal(clicks, 0)
	d.drv.Click(middle(button))
	is.Equal(clicks, 1)
	is.True(toast.Showing())
}

// Back fades a toast with a fade out from where it is, never brighter,
// and a dismissed toast fading takes no other Back: BackHandler has it.
// Content dismissed is told as content.
func TestToast_BackFadesItOut(t *testing.T) {
	is := is.New(t)
	d := &dismissing{}
	var content widget.PreferredSizeLocateableWidget
	toast := d.toast(widget.ToastOpts.Dismissible(), widget.ToastOpts.Fade(100*time.Millisecond), // 6 updates
		widget.ToastOpts.DismissedHandler(func(a *widget.ToastDismissedEventArgs) { content = a.Content }))
	d.start(t, toast)
	for _, fadedIn := range []int{10, 3} {
		toast.Show("fading")
		d.drv.Frames(fadedIn)
		d.drv.Keys[ebiten.KeyEscape] = true
		d.drv.Frames(1) // its update fades on, then Back dismisses it
		d.drv.Keys[ebiten.KeyEscape] = false
		was := toast.Container().Opacity()
		updates := 0
		for ; toast.Showing(); updates++ {
			o := toast.Container().Opacity()
			is.True(o <= was) // never brighter
			was = o
			d.drv.Frames(1)
		}
		is.True(updates >= 1 && updates <= 6)
	}
	is.Equal(d.dismissed, []string{"fading", "fading"})

	toast.Show("fading")
	d.drv.Frames(10)
	d.drv.Key(ebiten.KeyEscape)
	d.drv.Key(ebiten.KeyEscape) // while it fades
	is.Equal(d.backs, 1)

	text := widget.NewText(widget.TextOpts.TextLabel("content"))
	toast.ShowContent(text)
	d.drv.Frames(10)
	d.drv.Key(ebiten.KeyEscape)
	is.Equal(d.dismissed[3], "")
	is.True(content == text)
}

// A toast in a hidden container takes no Back and follows no swipe.
func TestToast_HiddenTakesNothing(t *testing.T) {
	is := is.New(t)
	d := &dismissing{}
	toast := d.toast(widget.ToastOpts.Dismissible())
	box := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout()))
	box.AddChild(toast)
	d.start(t, box)
	d.show([]*widget.Toast{toast}, "hidden")
	at := middle(toast)
	box.GetWidget().SetVisibility(widget.VisibilityHide)
	d.drv.Key(ebiten.KeyEscape)
	d.swipe(at, 120, false)
	is.True(toast.Showing())
	is.Equal(d.backs, 1)
}

// Notifications' toasts take their options: dismissible, Back dismisses
// the newest notice showing, a waiting one taking its place.
func TestNotifications_BackDismissesTheNewest(t *testing.T) {
	is := is.New(t)
	var dismissed []string
	n := widget.NewNotifications(widget.NotificationsOpts.Limit(2), widget.NotificationsOpts.ToastOpts(
		widget.ToastOpts.Duration(time.Hour), widget.ToastOpts.Dismissible(),
		widget.ToastOpts.DismissedHandler(func(a *widget.ToastDismissedEventArgs) { dismissed = append(dismissed, a.Message) })))
	d := &dismissing{}
	d.start(t, n)
	n.PushText("one")
	d.drv.Frames(1)
	n.PushText("two")
	n.PushText("three")
	d.drv.Frames(1)
	d.drv.Key(ebiten.KeyEscape)
	is.Equal(dismissed, []string{"two"})
	is.Equal(n.Waiting(), 0) // three in its place
	d.drv.Key(ebiten.KeyEscape)
	d.drv.Key(ebiten.KeyEscape)
	is.Equal(dismissed, []string{"two", "three", "one"})
	is.Equal(d.backs, 0)
}
