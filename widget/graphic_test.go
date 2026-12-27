package widget_test

import (
	img "image"
	"testing"

	"github.com/ebitenui/ebitenui/uitest"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"

	"github.com/matryer/is"
)

func TestGraphic_PreferredSize(t *testing.T) {
	is := is.New(t)

	i := ebiten.NewImage(47, 11)
	g := newGraphic(widget.GraphicOpts.Image(i))
	w, h := g.PreferredSize()
	is.Equal(w, i.Bounds().Dx())
	is.Equal(h, i.Bounds().Dy())
}

// A graphic of images is as big as its idle image.
func TestGraphic_PreferredSizeOfImages(t *testing.T) {
	is := is.New(t)

	g := newGraphic(widget.GraphicOpts.Images(&widget.GraphicImage{
		Idle: ebiten.NewImage(47, 11), Hover: ebiten.NewImage(60, 60)}))
	w, h := g.PreferredSize()
	is.Equal([]int{w, h}, []int{47, 11})
}

// A graphic draws Image while it is set, otherwise its images for its
// state, and picking one allocates nothing.
// An Image set in place, of another size, is laid out for it as the next
// frame draws; set after the UI's update and measured by the game, as that
// frame draws.
func TestGraphic_ImageSetInPlaceLaidOut(t *testing.T) {
	for _, c := range []struct {
		name string
		set  func(g *widget.Graphic, change func(func()))
	}{
		{"before the UI's update", func(g *widget.Graphic, change func(func())) {
			g.Image = ebiten.NewImage(60, 60)
			change(func() {})
		}},
		{"after it, measured by the game", func(g *widget.Graphic, change func(func())) {
			change(func() {
				g.Image = ebiten.NewImage(60, 60)
				g.PreferredSize()
			})
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			g := widget.NewGraphic(widget.GraphicOpts.Image(ebiten.NewImage(10, 10)))
			ui, _ := column(t, g)
			_, change := changer(t, ui)
			c.set(g, change)
			is.New(t).Equal(g.GetWidget().Rect.Size(), img.Pt(60, 60))
		})
	}
}

// A graphic its layout leaves out (VisibilityNone) asks for a layout once
// as an Image set in place changes its size, not in every update after:
// no layout measures it to take the new size as told.
func TestGraphic_LeftOutAsksOnce(t *testing.T) {
	is := is.New(t)
	g := widget.NewGraphic(widget.GraphicOpts.Image(ebiten.NewImage(10, 10)))
	_, drv := column(t, g)
	g.GetWidget().SetVisibility(widget.VisibilityNone)
	drv.Frames(1)
	g.Image = ebiten.NewImage(60, 60)
	asked := relayoutAsked(g)
	is.True(asked())  // the change
	is.True(!asked()) // and no more
}

func TestGraphic_DrawsItsImage(t *testing.T) {
	is := is.New(t)

	idle, disabled, single := ebiten.NewImage(2, 2), ebiten.NewImage(2, 2), ebiten.NewImage(3, 3)
	g := newGraphic(widget.GraphicOpts.Images(&widget.GraphicImage{Idle: idle, Disabled: disabled}))
	is.Equal(g.ImageForTest(), idle)
	g.GetWidget().Disabled = true
	is.Equal(g.ImageForTest(), disabled)

	g.Image = single
	is.Equal(g.ImageForTest(), single)
	is.Equal(testing.AllocsPerRun(10, func() { g.ImageForTest() }), 0.0)
	render(g)
	g.Image = nil
	is.Equal(g.ImageForTest(), disabled) // its images again
}

// A graphic of images shows Hover while the pointer is over it, and
// Pressed while the left button, pressed on it, is held; disabled, it
// shows Disabled, and without an image for a state, Idle.
func TestGraphic_HoverAndPressed(t *testing.T) {
	is := is.New(t)

	idle, hover, pressed, disabled := ebiten.NewImage(2, 2), ebiten.NewImage(2, 2), ebiten.NewImage(2, 2), ebiten.NewImage(2, 2)
	d := uitest.Use(t)
	shown := func(g *widget.Graphic, x int, down bool) *ebiten.Image {
		pointAt(g, d, img.Pt(x, 10), down)
		return g.ImageForTest()
	}

	g := newGraphic(widget.GraphicOpts.Images(&widget.GraphicImage{Idle: idle, Hover: hover, Pressed: pressed, Disabled: disabled}))
	g.SetLocation(img.Rect(0, 0, 20, 20))
	is.Equal(shown(g, 50, false), idle)   // away
	is.Equal(shown(g, 10, false), hover)  // over it
	is.Equal(shown(g, 10, true), pressed) // pressed on it
	is.Equal(shown(g, 10, true), pressed) // held
	is.Equal(shown(g, 10, false), hover)  // let go
	is.Equal(shown(g, 50, false), idle)   // away
	is.Equal(shown(g, 50, true), idle)    // pressed elsewhere
	is.Equal(shown(g, 50, false), idle)

	d.Mouse[ebiten.MouseButtonRight] = true
	is.Equal(shown(g, 10, false), hover) // the right button pressed on it
	d.Mouse[ebiten.MouseButtonRight] = false
	is.Equal(shown(g, 10, true), pressed)
	d.Mouse[ebiten.MouseButtonRight] = true
	is.Equal(shown(g, 10, true), pressed)
	d.Mouse[ebiten.MouseButtonRight] = false
	is.Equal(shown(g, 10, true), pressed) // the right button let go, the left held
	is.Equal(shown(g, 10, false), hover)

	g.GetWidget().Disabled = true
	is.Equal(shown(g, 10, false), disabled) // over it, disabled
	is.Equal(shown(g, 10, true), disabled)

	plain := newGraphic(widget.GraphicOpts.Images(&widget.GraphicImage{Idle: idle}))
	plain.SetLocation(img.Rect(0, 0, 20, 20))
	is.Equal(shown(plain, 10, false), idle) // no Hover
	is.Equal(shown(plain, 10, true), idle)  // no Pressed

	noDisabled := newGraphic(widget.GraphicOpts.Images(&widget.GraphicImage{Idle: idle, Hover: hover}))
	noDisabled.SetLocation(img.Rect(0, 0, 20, 20))
	noDisabled.GetWidget().Disabled = true
	is.Equal(shown(noDisabled, 10, false), idle) // disabled without Disabled: Idle, not Hover
}

// A finger shows Pressed while it touches a graphic of images: it goes
// down without the pointer entering first.
func TestGraphic_PressedByATouch(t *testing.T) {
	is := is.New(t)

	idle, pressed := ebiten.NewImage(2, 2), ebiten.NewImage(2, 2)
	g := newGraphic(widget.GraphicOpts.Images(&widget.GraphicImage{Idle: idle, Pressed: pressed}))
	g.SetLocation(img.Rect(0, 0, 20, 20))
	d := uitest.Use(t)
	touch := func(on bool) *ebiten.Image {
		d.Touches = d.Touches[:0]
		if on {
			d.Touches = append(d.Touches, img.Pt(10, 10))
		}
		updateOnce(g, &widget.UpdateObject{})
		return g.ImageForTest()
	}
	is.Equal(touch(true), pressed)
	is.Equal(touch(true), pressed)
	is.Equal(touch(false), idle)
}

func newGraphic(opts ...widget.GraphicOpt) *widget.Graphic {
	g := widget.NewGraphic(opts...)
	g.GetWidget().Queue().Run()
	render(g)
	return g
}
