package widget_test

import (
	"testing"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/themes"
	"github.com/ebitenui/ebitenui/uitest"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/matryer/is"
)

// column puts widgets one above the other in the dark theme's UI, with the
// key focus, on a 640 by 480 screen, drawn once.
func column(t *testing.T, widgets ...widget.PreferredSizeLocateableWidget) (*ebitenui.UI, *uitest.Driver) {
	t.Helper()
	root := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout(
		widget.RowLayoutOpts.Direction(widget.DirectionVertical), widget.RowLayoutOpts.Spacing(10))))
	root.AddChild(widgets...)
	ui := &ebitenui.UI{Container: root, PrimaryTheme: themes.GetBasicDarkTheme(), KeyFocus: true}
	drv := uitest.New(t, 640, 480, ui.Update, ui.Draw)
	drv.Frames(1)
	return ui, drv
}

// Enter or Space held as a button takes the focus, as from a text input
// whose submit moved the focus on, presses nothing: the button acts on a
// key pressed while it has the focus, as a checkbox or a list does.
func TestButton_KeyHeldAsItIsFocused(t *testing.T) {
	for _, k := range []ebiten.Key{ebiten.KeyEnter, ebiten.KeySpace} {
		t.Run(k.String(), func(t *testing.T) {
			is := is.New(t)
			presses, clicks := 0, 0
			b := widget.NewButton(widget.ButtonOpts.ClickedHandler(func(*widget.ButtonClickedEventArgs) { clicks++ }),
				widget.ButtonOpts.PressedHandler(func(*widget.ButtonPressedEventArgs) { presses++ }),
				widget.ButtonOpts.WidgetOpts(widget.WidgetOpts.MinSize(80, 30)))
			ui, drv := column(t, b)
			drv.Keys[k] = true
			drv.Frames(2)
			ui.SetFocusedWidget(b)
			drv.Frames(2)
			is.Equal(presses, 0) // held from before
			drv.Keys[k] = false
			drv.Frames(1)
			is.Equal(clicks, 0)
			drv.Keys[k] = true // pressed while focused
			drv.Frames(3)
			is.Equal(presses, 1)
			is.Equal(clicks, 0) // held: pressed, not clicked yet
			drv.Keys[k] = false
			drv.Frames(1)
			is.Equal(clicks, 1) // clicked as it comes up
		})
	}
}

// A focused button with its default keys off takes no Enter or Space; one
// a key pressed as they are turned off lets go as the key does, clicked.
func TestButton_DefaultKeysOff(t *testing.T) {
	is := is.New(t)
	clicks := map[string]int{}
	counted := func(name string, opts ...widget.ButtonOpt) *widget.Button {
		return widget.NewButton(append(opts, widget.ButtonOpts.TextLabel(name),
			widget.ButtonOpts.ClickedHandler(func(*widget.ButtonClickedEventArgs) { clicks[name]++ }))...)
	}
	b, off := counted("b"), counted("off", widget.ButtonOpts.DisableDefaultKeys())
	ui, drv := column(t, b, off)
	ui.SetFocusedWidget(off)
	drv.Key(ebiten.KeyEnter)
	drv.Key(ebiten.KeySpace)
	is.Equal(clicks["off"], 0)

	pressed := func() bool {
		i, theme := b.ImageShown(), ui.PrimaryTheme.ButtonTheme.Image
		return i == theme.Pressed || i == theme.PressedHover
	}
	ui.SetFocusedWidget(b)
	drv.Keys[ebiten.KeyEnter] = true
	drv.Frames(1)
	is.True(pressed())
	b.DisableDefaultKeys = true
	drv.Keys[ebiten.KeyEnter] = false
	drv.Frames(1)
	is.True(!pressed())
	is.Equal(clicks["b"], 1)
}
