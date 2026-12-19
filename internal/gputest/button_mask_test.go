//go:build gpu

package gputest_test

import (
	"image"
	"image/color"
	"testing"

	"github.com/ebitenui/ebitenui"
	eimage "github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/internal/gputest"
	"github.com/ebitenui/ebitenui/themes"
	"github.com/ebitenui/ebitenui/uitest"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
)

// half returns an image showing only one half: 2 by 1 pixels, white at
// x, stretched whole.
func half(x int) *eimage.NineSlice {
	var n *eimage.NineSlice
	gputest.Frame(func(*ebiten.Image) {
		i := ebiten.NewImage(2, 1)
		i.Set(x, 0, color.White)
		n = eimage.NewNineSlice(i, [3]int{0, 2, 0}, [3]int{0, 1, 0})
	})
	return n
}

// A button ignoring its transparent pixels takes clicks only where its
// Idle image shows: with an image clear on its left half, on its right
// half alone; resized, on its new right half; given an image clear on its
// right half, on its left half; ignoring them no more, anywhere.
func TestButton_IgnoresTransparentPixels(t *testing.T) {
	d := uitest.Use(t)
	clearLeft, clearRight := half(1), half(0)
	clicks := 0
	b := widget.NewButton(widget.ButtonOpts.Image(&widget.ButtonImage{Idle: clearLeft, Pressed: clearLeft}),
		widget.ButtonOpts.IgnoreTransparentPixels(true), widget.ButtonOpts.ClickedHandler(func(*widget.ButtonClickedEventArgs) { clicks++ }))
	root := widget.NewContainer() // no layout: the button stays where it is put
	root.AddChild(b)
	ui := &ebitenui.UI{Container: root, PrimaryTheme: themes.GetBasicDarkTheme()}
	b.SetLocation(image.Rect(0, 0, 40, 20))
	frame := func() {
		gputest.Frame(func(screen *ebiten.Image) {
			ui.Update()
			ui.Draw(screen)
		})
	}
	clicked := func(x int) bool {
		was := clicks
		d.Cursor, d.Mouse[ebiten.MouseButtonLeft] = image.Pt(x, 10), true
		frame()
		d.Mouse[ebiten.MouseButtonLeft] = false
		frame()
		return clicks > was
	}
	frame() // drawn: the mask read
	for _, c := range []struct {
		name   string
		change func()
		on     []int // where clicks take
		off    []int // and where they don't
	}{
		{"clear on the left", func() {}, []int{30}, []int{5}},
		{"resized", func() { b.SetLocation(image.Rect(0, 0, 80, 20)) }, []int{70}, []int{30}},
		{"clear on the right", func() { b.SetImage(&widget.ButtonImage{Idle: clearRight, Pressed: clearRight}) }, []int{30}, []int{70}},
		{"ignoring them no more", func() { b.IgnoreTransparentPixels = false }, []int{30, 70}, nil},
	} {
		c.change()
		frame()
		for _, x := range c.on {
			if !clicked(x) {
				t.Errorf("%s: a click at %d missed", c.name, x)
			}
		}
		for _, x := range c.off {
			if clicked(x) {
				t.Errorf("%s: a click at %d took", c.name, x)
			}
		}
	}
}

// An open combo button closes for a press on a pixel its button leaves
// out, as for a press anywhere off it.
func TestComboButton_ClosesOffItsButtonsPixels(t *testing.T) {
	d := uitest.Use(t)
	clearLeft := half(1)
	c := widget.NewComboButton(widget.ComboButtonOpts.ButtonOpts(widget.ButtonOpts.IgnoreTransparentPixels(true),
		widget.ButtonOpts.Image(&widget.ButtonImage{Idle: clearLeft, Pressed: clearLeft})),
		widget.ComboButtonOpts.Content(widget.NewText(widget.TextOpts.TextLabel("menu"))))
	root := widget.NewContainer() // no layout: the button stays where it is put
	root.AddChild(c)
	ui := &ebitenui.UI{Container: root, PrimaryTheme: themes.GetBasicDarkTheme()}
	c.SetLocation(image.Rect(0, 0, 40, 20))
	frame := func() {
		gputest.Frame(func(screen *ebiten.Image) {
			ui.Update()
			ui.Draw(screen)
		})
	}
	frame() // drawn: the mask read
	c.SetContentVisible(true)
	frame()
	d.Cursor, d.Mouse[ebiten.MouseButtonLeft] = image.Pt(5, 10), true // on the clear half
	frame()
	d.Mouse[ebiten.MouseButtonLeft] = false
	frame()
	if c.ContentVisible() {
		t.Error("open after a press off its button's pixels")
	}
}
