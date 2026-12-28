package widget_test

import (
	"image"
	"testing"
	"time"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/themes"
	"github.com/ebitenui/ebitenui/uitest"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/matryer/is"
)

// showNotifications puts notifications with opts, each notice shown for
// 100 ms (6 updates), in the dark theme on a 640 by 480 screen, and draws
// a frame.
func showNotifications(t *testing.T, opts ...widget.NotificationsOpt) (*widget.Notifications, *ebitenui.UI, *uitest.Driver) {
	t.Helper()
	n := widget.NewNotifications(append([]widget.NotificationsOpt{
		widget.NotificationsOpts.ToastOpts(widget.ToastOpts.Duration(100 * time.Millisecond)),
	}, opts...)...)
	root := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewAnchorLayout()))
	root.AddChild(n)
	ui := &ebitenui.UI{Container: root, PrimaryTheme: themes.GetBasicDarkTheme()}
	drv := uitest.New(t, 640, 480, ui.Update, ui.Draw)
	drv.Frames(1)
	return n, ui, drv
}

// shown returns the messages of the notices showing, top to bottom.
func shown(n *widget.Notifications) []string {
	var s []string
	for _, c := range n.Container().Children() {
		if t, ok := c.(*widget.Toast); ok {
			s = append(s, t.Message())
		}
	}
	return s
}

// Notices pushed at once show one after another, none lost: each for its
// whole time, which starts when it shows.
func TestNotifications_OneAfterAnother(t *testing.T) {
	is := is.New(t)
	n, _, drv := showNotifications(t)
	n.PushText("First")
	n.PushText("Second")
	n.PushText("Third")
	is.Equal(shown(n), []string{"First"}) // at once
	is.Equal(n.Waiting(), 2)

	drv.Frames(6)
	is.Equal(shown(n), []string{"Second"}) // the next as the first goes
	drv.Frames(5)
	is.Equal(shown(n), []string{"Second"}) // its own 6 updates
	drv.Frames(1)
	is.Equal(shown(n), []string{"Third"})
	drv.Frames(6)
	is.Equal(len(shown(n)), 0)
	is.Equal(n.Waiting(), 0)
}

// With a limit, as many show at once, one under another in the order
// pushed; a waiting one takes the place of the first to go, at the bottom.
func TestNotifications_Stacked(t *testing.T) {
	is := is.New(t)
	n, _, drv := showNotifications(t, widget.NotificationsOpts.Limit(2), widget.NotificationsOpts.Spacing(4))
	n.PushText("First")
	drv.Frames(2)
	n.PushText("Second")
	n.PushText("Third")
	is.Equal(shown(n), []string{"First", "Second"})
	drv.Frames(1)
	toasts := n.Container().Children()
	is.Equal(toasts[1].GetWidget().Rect.Min.Y, toasts[0].GetWidget().Rect.Max.Y+4) // one under another

	drv.Frames(3)
	is.Equal(shown(n), []string{"Second", "Third"}) // the first gone, the third below
}

// Notices that go in one update all leave the column in it, each giving its
// place to one waiting.
func TestNotifications_GoTogether(t *testing.T) {
	is := is.New(t)
	n, _, drv := showNotifications(t, widget.NotificationsOpts.Limit(3))
	for _, s := range []string{"First", "Second", "Third", "Fourth", "Fifth", "Sixth"} {
		n.PushText(s)
	}
	is.Equal(shown(n), []string{"First", "Second", "Third"})
	drv.Frames(6)
	is.Equal(shown(n), []string{"Fourth", "Fifth", "Sixth"})
	drv.Frames(6)
	is.Equal(len(shown(n)), 0)
}

// A notice gone, those left take their places in the frame it goes: in
// notifications centered on the screen, the one left at its middle.
func TestNotifications_ThoseLeftPlacedAsOneGoes(t *testing.T) {
	is := is.New(t)
	n, _, drv := showNotifications(t, widget.NotificationsOpts.Limit(2),
		widget.NotificationsOpts.ContainerOpts(widget.ContainerOpts.WidgetOpts(widget.Opts.LayoutData(widget.AnchorLayoutData{
			HorizontalPosition: widget.AnchorCenter, VerticalPosition: widget.AnchorCenter}))))
	n.PushText("First")
	drv.Frames(2)
	n.PushText("Second")
	for len(shown(n)) == 2 {
		drv.Frames(1)
	}
	is.Equal(shown(n), []string{"Second"})
	r := n.Container().Children()[0].GetWidget().Rect
	is.Equal((r.Min.Y+r.Max.Y)/2, 240) // at the middle at once
}

// The notices line up on the side the notifications are anchored to: at
// the screen's right, a wider notice coming moves none of the others, each
// ending at the right edge.
func TestNotifications_LineUpOnTheirSide(t *testing.T) {
	for _, side := range []widget.Anchor{widget.AnchorStart, widget.AnchorCenter, widget.AnchorEnd} {
		is := is.New(t)
		n, _, drv := showNotifications(t, widget.NotificationsOpts.Limit(2),
			widget.NotificationsOpts.ContainerOpts(widget.ContainerOpts.WidgetOpts(widget.Opts.LayoutData(widget.AnchorLayoutData{
				HorizontalPosition: side}))))
		n.PushText("Short")
		drv.Frames(1)
		first := n.Container().Children()[0].GetWidget()
		before := first.Rect
		n.PushText("A much longer notice than the first")
		drv.Frames(1)
		is.Equal(first.Rect, before) // unmoved
		second := n.Container().Children()[1].GetWidget().Rect
		switch side {
		case widget.AnchorStart:
			is.Equal(second.Min.X, 0)
		case widget.AnchorCenter:
			is.Equal((second.Min.X+second.Max.X)/2, 320)
		case widget.AnchorEnd:
			is.Equal(second.Max.X, 640)
		}
	}
}

// A notice can be any widget, as an icon beside a title.
func TestNotifications_Content(t *testing.T) {
	is := is.New(t)
	n, _, drv := showNotifications(t)
	icon := widget.NewGraphic(widget.GraphicOpts.Image(ebiten.NewImage(24, 24)))
	n.Push(icon)
	is.Equal(len(n.Container().Children()), 1) // at once
	drv.Frames(1)
	toast, ok := n.Container().Children()[0].(*widget.Toast)
	is.True(ok)
	is.Equal(toast.Container().Children(), []widget.PreferredSizeLocateableWidget{icon})
	is.Equal(icon.GetWidget().Rect.Size(), image.Pt(24, 24))
}

// While the game's window is unfocused, or the notifications hidden,
// nothing counts on: the notices wait for the player.
func TestNotifications_WaitForThePlayer(t *testing.T) {
	is := is.New(t)
	n, _, drv := showNotifications(t)
	n.PushText("First")
	n.PushText("Second")
	drv.Unfocused = true
	drv.Frames(60)
	is.True(!n.GetWidget().Input().WindowFocused())
	is.Equal(shown(n), []string{"First"}) // still the first
	drv.Unfocused = false

	n.GetWidget().SetVisibility(widget.VisibilityNone)
	drv.Frames(60)
	n.GetWidget().SetVisibility(widget.VisibilityShow)
	drv.Frames(1)
	is.Equal(shown(n), []string{"First"}) // waited while hidden
	drv.Frames(5)
	is.Equal(shown(n), []string{"Second"})
}

// A waiting notice showing by itself, as the one before goes, is a change
// of the picture; the frames between are not.
func TestNotifications_MarkWhatTheyShowByThemselves(t *testing.T) {
	is := is.New(t)
	n, ui, drv := showNotifications(t)
	n.PushText("First")
	n.PushText("Second")
	drv.Frames(1)
	ui.Changed()
	drv.Frames(4)
	is.True(!ui.Changed()) // holding
	drv.Frames(1)
	is.True(ui.Changed()) // the second in the first's place
}

// Clear takes every notice away, showing or waiting, its toast free for
// the next.
func TestNotifications_Clear(t *testing.T) {
	is := is.New(t)
	n, _, drv := showNotifications(t)
	n.PushText("First")
	n.PushText("Second")
	toast := as[*widget.Toast](t, n.Container().Children()[0])
	n.Clear()
	is.True(!toast.Showing()) // hidden
	drv.Frames(1)
	is.Equal(len(shown(n)), 0)
	is.Equal(n.Waiting(), 0)
	drv.Frames(10)
	is.Equal(len(shown(n)), 0)
}
