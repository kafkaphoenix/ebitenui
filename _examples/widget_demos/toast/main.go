// A toast at the bottom and notifications at the top right, three at
// most, the rest waiting their turn: Save shows the toast, Unlock pushes a
// notice. Each fades in and out, and the player dismisses it before its
// time is up: a swipe sideways, with a finger or the mouse, or Back
// (Escape, or a gamepad's right face button) for the newest showing. With
// none showing, Back reaches the UI's BackHandler, as a game's pause menu
// would. The line under the buttons tells what was dismissed. It starts
// with the toast and two notices showing.
package main

import (
	"fmt"
	"image/color"
	"log"
	"time"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/_examples/internal/look"
	eimage "github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/themes"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
)

func main() {
	theme := themes.GetBasicDarkTheme()
	face := theme.DefaultFace
	status := widget.NewText(widget.TextOpts.Text("Swipe a toast or press Escape.", face, color.White))
	dismissed := func(a *widget.ToastDismissedEventArgs) {
		status.SetLabel("Dismissed: " + a.Message)
	}
	toastOpts := func(d time.Duration) []widget.ToastOpt {
		return []widget.ToastOpt{
			widget.ToastOpts.Dismissible(), widget.ToastOpts.DismissedHandler(dismissed),
			widget.ToastOpts.Duration(d), widget.ToastOpts.Fade(200 * time.Millisecond),
			widget.ToastOpts.Padding(widget.NewInsetsSimple(12)),
			widget.ToastOpts.TextOpts(widget.TextOpts.Text("", face, color.White)),
		}
	}
	box := widget.ContainerOpts.BackgroundImage(eimage.NewNineSliceRounded(color.NRGBA{40, 50, 70, 240}, 8, color.NRGBA{110, 130, 170, 255}, 2))

	toast := widget.NewToast(append(toastOpts(4*time.Second), widget.ToastOpts.ContainerOpts(box,
		widget.ContainerOpts.WidgetOpts(widget.Opts.LayoutData(widget.AnchorLayoutData{
			HorizontalPosition: widget.AnchorCenter, VerticalPosition: widget.AnchorEnd,
		}))))...)
	notices := widget.NewNotifications(widget.NotificationsOpts.Limit(3), widget.NotificationsOpts.Spacing(8),
		widget.NotificationsOpts.ToastOpts(append(toastOpts(6*time.Second), widget.ToastOpts.ContainerOpts(box))...),
		widget.NotificationsOpts.ContainerOpts(widget.ContainerOpts.WidgetOpts(widget.Opts.LayoutData(widget.AnchorLayoutData{
			HorizontalPosition: widget.AnchorEnd, VerticalPosition: widget.AnchorStart,
		}))))

	unlocked := 0
	button := func(label string, clicked func()) *widget.Button {
		return widget.NewButton(widget.ButtonOpts.TextLabel(label), widget.ButtonOpts.WidgetOpts(widget.Opts.MinSize(140, 36)),
			widget.ButtonOpts.ClickedHandler(func(*widget.ButtonClickedEventArgs) { clicked() }))
	}
	controls := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout(
		widget.RowLayoutOpts.Direction(widget.DirectionVertical), widget.RowLayoutOpts.Spacing(10))))
	controls.AddChild(
		button("Save", func() { toast.Show("Game saved") }),
		button("Unlock", func() {
			unlocked++
			notices.PushText(fmt.Sprintf("Achievement %d unlocked", unlocked))
		}),
		status)

	root := widget.NewContainer(
		widget.ContainerOpts.BackgroundImage(eimage.NewNineSliceColor(look.Backdrop)),
		widget.ContainerOpts.Layout(widget.NewAnchorLayout(widget.AnchorLayoutOpts.Padding(widget.NewInsetsSimple(20)))))
	root.AddChild(controls, toast, notices)
	toast.Show("Swipe me away, or press Escape")
	for range 2 {
		unlocked++
		notices.PushText(fmt.Sprintf("Achievement %d unlocked", unlocked))
	}

	ui := &ebitenui.UI{KeyFocus: true, GamepadFocus: true, ManageCursor: true, Container: root, PrimaryTheme: theme,
		BackHandler: func() { status.SetLabel("Back: no toast to dismiss") }}
	ebiten.SetWindowSize(720, 420)
	ebiten.SetWindowTitle("Ebiten UI - Toast")
	if err := ebiten.RunGame(&game{ui: ui}); err != nil {
		log.Println(err)
	}
}

type game struct{ ui *ebitenui.UI }

func (g *game) Update() error {
	g.ui.Update()
	return nil
}

func (g *game) Draw(screen *ebiten.Image) { g.ui.Draw(screen) }

func (g *game) Layout(w, h int) (int, int) { return w, h }
