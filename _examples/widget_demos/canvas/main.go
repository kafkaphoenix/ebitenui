package main

import (
	"image"
	"image/color"
	"log"

	"github.com/ebitenui/ebitenui"
	eimage "github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/themes"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// Two minimaps, each in a window that drags and resizes as any; a click or
// a drag on one moves its view there.
//
// At the left, a Canvas drawn at its size: its draw function scales a
// game's world, made once, to the canvas's place, and draws a frame for the
// part in view, smooth at any size.
//
// At the right, a Canvas with a picture of its own, 64 by 48 pixels
// (CanvasOpts.Size), as a pixel art minimap: its draw function draws at
// that size, and the canvas scales the picture by whole numbers, crisp,
// centered in its place (CanvasScaleInteger). The picture is a buffer, an
// image kept from frame to frame and given back while the canvas is
// hidden. ToPicture finds where a click is on the picture.
func main() {
	theme := themes.GetBasicDarkTheme()
	root := widget.NewContainer(widget.ContainerOpts.BackgroundImage(eimage.NewNineSliceColor(color.NRGBA{0x13, 0x1a, 0x22, 0xff})))
	ui := &ebitenui.UI{KeyFocus: true, ManageCursor: true, Container: root, PrimaryTheme: theme}
	ui.AddWindow(window("Drawn at its size", smoothMap(), image.Rect(40, 40, 280, 300)))
	ui.AddWindow(window("A picture, whole scale", pixelMap(), image.Rect(320, 40, 600, 300)))

	ebiten.SetWindowSize(640, 480)
	ebiten.SetWindowTitle("Ebiten UI - Canvas")
	if err := ebiten.RunGame(&game{ui: ui}); err != nil {
		log.Println(err)
	}
}

// smoothMap is a minimap drawn at its size: the world scaled to its place.
func smoothMap() *widget.Canvas {
	world := makeWorld()
	view := image.Rect(0, 0, 64, 48) // the part of the world in view, in world pixels

	var canvas *widget.Canvas
	moveView := func(p image.Point) { // p on the screen
		r := canvas.GetWidget().Rect
		wx := (p.X - r.Min.X) * world.Bounds().Dx() / max(1, r.Dx())
		wy := (p.Y - r.Min.Y) * world.Bounds().Dy() / max(1, r.Dy())
		view = view.Sub(view.Min).Add(image.Pt(wx-view.Dx()/2, wy-view.Dy()/2))
		canvas.MarkChanged()
	}
	canvas = widget.NewCanvas(
		widget.CanvasOpts.WidgetOpts(append(followDrag(moveView), widget.WidgetOpts.MinSize(200, 200))...),
		widget.CanvasOpts.DrawFunc(func(screen *ebiten.Image, rect image.Rectangle) {
			sx := float64(rect.Dx()) / float64(world.Bounds().Dx())
			sy := float64(rect.Dy()) / float64(world.Bounds().Dy())
			op := &ebiten.DrawImageOptions{}
			op.GeoM.Scale(sx, sy)
			op.GeoM.Translate(float64(rect.Min.X), float64(rect.Min.Y))
			screen.DrawImage(world, op)
			vector.StrokeRect(screen, float32(rect.Min.X)+float32(float64(view.Min.X)*sx), float32(rect.Min.Y)+float32(float64(view.Min.Y)*sy),
				float32(float64(view.Dx())*sx), float32(float64(view.Dy())*sy), 2, color.White, false)
		}),
	)
	return canvas
}

// pixelMap is a minimap on a picture 64 by 48 pixels, scaled by whole
// numbers.
func pixelMap() *widget.Canvas {
	world := makePixelWorld()
	view := image.Rect(0, 0, 16, 12) // in picture pixels

	var canvas *widget.Canvas
	moveView := func(p image.Point) { // p on the screen
		q, ok := canvas.ToPicture(p)
		if !ok { // in the bars beside the picture, or off it
			return
		}
		view = view.Sub(view.Min).Add(image.Pt(q.X-view.Dx()/2, q.Y-view.Dy()/2))
		canvas.MarkChanged()
	}
	op := &ebiten.DrawImageOptions{}
	canvas = widget.NewCanvas(
		widget.CanvasOpts.Size(64, 48),
		widget.CanvasOpts.Scale(widget.CanvasScaleInteger),
		widget.CanvasOpts.WidgetOpts(append(followDrag(moveView), widget.WidgetOpts.MinSize(128, 96))...),
		widget.CanvasOpts.DrawFunc(func(screen *ebiten.Image, _ image.Rectangle) {
			screen.DrawImage(world, op) // at the picture's size: the canvas scales it
			vector.StrokeRect(screen, float32(view.Min.X)+0.5, float32(view.Min.Y)+0.5, float32(view.Dx()-1), float32(view.Dy()-1), 1, color.White, false)
		}),
	)
	return canvas
}

// followDrag returns the options moving a minimap's view, with moveView,
// to a press on it with the left button, then to the pointer as it moves
// while the button stays down. The pointer moving tells a widget of moves
// only with the button up, so the drag is followed as the widget updates.
func followDrag(moveView func(p image.Point)) []widget.WidgetOpt {
	dragging, last := false, image.Point{}
	return []widget.WidgetOpt{
		widget.WidgetOpts.MouseButtonPressedHandler(func(a *widget.MouseButtonPressedEventArgs) {
			if a.Button == ebiten.MouseButtonLeft {
				dragging, last = true, a.Widget.Rect.Min.Add(image.Pt(a.OffsetX, a.OffsetY))
				moveView(last)
			}
		}),
		widget.WidgetOpts.MouseButtonReleasedHandler(func(a *widget.MouseButtonReleasedEventArgs) {
			if a.Button == ebiten.MouseButtonLeft {
				dragging = false
			}
		}),
		widget.WidgetOpts.OnUpdate(func(w widget.HasWidget) {
			if !dragging {
				return
			}
			if p := image.Pt(w.GetWidget().Input().CursorPosition()); p != last { // moved: the view follows
				last = p
				moveView(p)
			}
		}),
	}
}

// window shows a canvas, stretched over its contents, in a window titled
// title at at.
func window(title string, canvas *widget.Canvas, at image.Rectangle) *widget.Window {
	contents := widget.NewContainer(
		widget.ContainerOpts.BackgroundImage(eimage.NewNineSliceColor(color.NRGBA{45, 50, 60, 255})),
		widget.ContainerOpts.Layout(widget.NewAnchorLayout(widget.AnchorLayoutOpts.Padding(widget.NewInsetsSimple(10)))))
	canvas.GetWidget().LayoutData = widget.AnchorLayoutData{StretchHorizontal: true, StretchVertical: true}
	contents.AddChild(canvas)
	return widget.NewWindow(
		widget.WindowOpts.Contents(contents),
		widget.WindowOpts.Title(title),
		widget.WindowOpts.Draggable(), widget.WindowOpts.Resizeable(),
		widget.WindowOpts.MinSize(120, 120),
		widget.WindowOpts.Location(at),
	)
}

// makeWorld draws a world of land and sea once: the canvas scales it.
func makeWorld() *ebiten.Image {
	const size = 256
	w := ebiten.NewImage(size, size)
	w.Fill(color.NRGBA{30, 60, 120, 255})
	for i := range 40 {
		x, y := float32((i*97)%size), float32((i*57)%size)
		vector.FillCircle(w, x, y, float32(8+(i*13)%24), color.NRGBA{60, 120, 60, 255}, true)
	}
	return w
}

// makePixelWorld draws a world 64 by 48 pixels once, its islands with
// hard edges, as pixel art.
func makePixelWorld() *ebiten.Image {
	w := ebiten.NewImage(64, 48)
	w.Fill(color.NRGBA{30, 60, 120, 255})
	seed := uint32(7)
	next := func(n uint32) float32 { // a number below n, the same each run
		seed = seed*1103515245 + 12345
		return float32((seed >> 16) % n)
	}
	for range 16 {
		vector.FillCircle(w, next(64), next(48), 2+next(5), color.NRGBA{60, 120, 60, 255}, false)
	}
	return w
}

type game struct{ ui *ebitenui.UI }

func (g *game) Update() error {
	g.ui.Update()
	return nil
}

func (g *game) Draw(screen *ebiten.Image) { g.ui.Draw(screen) }

func (g *game) Layout(w, h int) (int, int) { return w, h }
