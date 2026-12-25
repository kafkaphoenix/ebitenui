package widget

import (
	"image/draw"
	"image/gif"
	"time"

	"github.com/ebitenui/ebitenui/image"

	img "image"

	"github.com/hajimehoshi/ebiten/v2"
)

// Graphic shows one of an image, centered in its rectangle; images for its
// states; an animated GIF; or a nine-slice, drawn to its rectangle.
type Graphic struct {
	Image          *ebiten.Image
	ImageNineSlice *image.NineSlice
	images         *GraphicImage
	gif            *gif.GIF

	gifImages       []*ebiten.Image
	gifCurrentImage int
	gifUpdates      int // the updates the current frame has shown

	// hovering is whether the pointer is over the graphic, pressing whether
	// the left button went down on it and is held, for images' states.
	hovering, pressing bool

	told     img.Point // the size it last told a layout (PreferredSize)
	toldOnce bool      // whether a layout asked it

	widgetOpts []Opt

	init   *multiOnce
	widget *Widget
}

// GraphicImage is a graphic's image for each state: Disabled while its
// widget is disabled, Pressed while the left button, pressed on it, is
// held, Hover while the pointer is over it, and otherwise Idle, also for a
// state without an image. A button's graphic shows them for the button's
// state.
type GraphicImage struct {
	Idle     *ebiten.Image
	Disabled *ebiten.Image
	Pressed  *ebiten.Image
	Hover    *ebiten.Image
}

// GraphicOpt is an option of NewGraphic: it configures the graphic.
type GraphicOpt func(g *Graphic)

// GraphicOptions is the type of GraphicOpts, whose methods are the options
// of NewGraphic.
type GraphicOptions struct {
}

// GraphicOpts holds the options of NewGraphic.
var GraphicOpts GraphicOptions

// NewGraphic makes a graphic with the given options; it panics unless they
// give it exactly one of Image, Images, GIF and ImageNineSlice.
func NewGraphic(opts ...GraphicOpt) *Graphic {
	g := &Graphic{
		init: &multiOnce{},
	}

	g.init.Append(g.createWidget)

	for _, o := range opts {
		o(g)
	}

	g.validate()

	return g
}

func (g *Graphic) validate() {
	hasImage := false
	for _, b := range []bool{g.Image != nil, g.ImageNineSlice != nil, g.gif != nil, g.images != nil} {
		if b && !hasImage {
			hasImage = true
		} else if b && hasImage {
			panic("Graphic: only one of Image, ImageNineSlice, Images or GIF can be given.")
		}
	}
	if !hasImage {
		panic("Graphic: one of Image, ImageNineSlice, Images or GIF is required.")
	}
}

// WidgetOpts sets the options of the graphic's widget.
func (o GraphicOptions) WidgetOpts(opts ...Opt) GraphicOpt {
	return func(g *Graphic) {
		g.widgetOpts = append(g.widgetOpts, opts...)
	}
}

// Image sets the image the graphic shows.
func (o GraphicOptions) Image(i *ebiten.Image) GraphicOpt {
	return func(g *Graphic) {
		g.Image = i
	}
}

// Images sets the graphic's images for its states.
func (o GraphicOptions) Images(i *GraphicImage) GraphicOpt {
	return func(g *Graphic) {
		g.images = i
	}
}

// GIF shows an animated GIF, each frame for its delay, counted in updates,
// as a browser shows it: on the GIF's screen, each frame over what the
// frames before it left, as their disposal says. It pauses while the
// graphic is hidden.
func (o GraphicOptions) GIF(gif *gif.GIF) GraphicOpt {
	return func(g *Graphic) {
		g.gif = gif
		g.gifImages = make([]*ebiten.Image, len(gif.Image))
		eachGIFFrame(gif, func(i int, frame *img.RGBA) {
			g.gifImages[i] = ebiten.NewImageFromImage(frame)
		})
	}
}

// eachGIFFrame calls f with each of g's frames as shown, on the GIF's
// screen, or on its frames' bounds for a GIF made without one: drawn over
// what the frames before left, as their disposal says. The frame is f's
// only for the call.
func eachGIFFrame(g *gif.GIF, f func(i int, frame *img.RGBA)) {
	screen := img.Rect(0, 0, g.Config.Width, g.Config.Height)
	if screen.Empty() {
		for _, p := range g.Image {
			screen = screen.Union(p.Rect)
		}
	}
	canvas := img.NewRGBA(screen)
	var before []uint8
	for i, p := range g.Image {
		var disposal byte
		if i < len(g.Disposal) {
			disposal = g.Disposal[i]
		}
		if disposal == gif.DisposalPrevious {
			before = append(before[:0], canvas.Pix...)
		}
		draw.Draw(canvas, p.Rect, p, p.Rect.Min, draw.Over)
		f(i, canvas)
		switch disposal {
		case gif.DisposalBackground: // cleared to the background: transparent, as browsers show it
			draw.Draw(canvas, p.Rect, img.Transparent, img.Point{}, draw.Src)
		case gif.DisposalPrevious:
			copy(canvas.Pix, before)
		}
	}
}

// ImageNineSlice sets the nine-slice the graphic draws to its rectangle.
func (o GraphicOptions) ImageNineSlice(i *image.NineSlice) GraphicOpt {
	return func(g *Graphic) {
		g.ImageNineSlice = i
	}
}

// GetWidget returns the graphic's widget.
func (g *Graphic) GetWidget() *Widget {
	g.init.Do()
	return g.widget
}

// SetLocation places the graphic in rect.
func (g *Graphic) SetLocation(rect img.Rectangle) {
	g.init.Do()
	g.widget.Rect = rect
}

// PreferredSize returns the size of Image, of the GIF's frames or of the
// idle image of its images; a nine-slice has no size of its own, and takes
// 50 by 50. A size other than the one it last told has its parents laid
// out for it, as an Image set in place and measured before its update.
func (g *Graphic) PreferredSize() (int, int) {
	g.init.Do()
	s := g.size()
	if g.toldOnce && s != g.told {
		g.widget.relayoutTree()
	}
	g.told, g.toldOnce = s, true
	return g.widget.atLeastMin(s.X, s.Y)
}

// size is the size of what the graphic shows (PreferredSize).
func (g *Graphic) size() img.Point {
	switch {
	case g.Image != nil:
		return g.Image.Bounds().Size()
	case g.gif != nil:
		return g.gifImages[0].Bounds().Size()
	case g.images != nil && g.images.Idle != nil:
		return g.images.Idle.Bounds().Size()
	default: // a nine-slice, drawn to the room it is given
		return img.Pt(50, 50)
	}
}

// Validate does nothing: NewGraphic checks the graphic's options.
func (g *Graphic) Validate() {

}

// Render draws the graphic.
func (g *Graphic) Render(screen *ebiten.Image) {
	g.init.Do()
	g.widget.Render(screen)
	g.draw(screen)
}

// Update moves a GIF on to its next frame as its delay runs out, paused
// while hidden, and asks for a layout when an Image set in place has
// another size.
func (g *Graphic) Update(updObj *UpdateObject) {
	g.init.Do()

	// A GIF's frame shows for its delay, in hundredths of a second, counted
	// in updates.
	if g.gif != nil && g.widget.IsVisible() { // paused while hidden
		g.gifUpdates++
		if g.gifUpdates >= updatesIn(time.Duration(g.gif.Delay[g.gifCurrentImage])*10*time.Millisecond) {
			g.gifUpdates = 0
			g.gifCurrentImage = (g.gifCurrentImage + 1) % len(g.gifImages)
			g.widget.markChanged()
		}
	}

	if s := g.size(); g.toldOnce && s != g.told { // an Image set in place, of another size
		g.told = s
		g.widget.relayoutTree()
	}

	g.widget.Update(updObj)
}

func (g *Graphic) draw(screen *ebiten.Image) {
	if g.ImageNineSlice != nil {
		g.ImageNineSlice.Draw(screen, g.widget.Rect.Dx(), g.widget.Rect.Dy(), g.widget.drawImageOptions)
		return
	}

	i := g.image()
	opts := ebiten.DrawImageOptions{}
	ib := i.Bounds()
	w, h := ib.Dx(), ib.Dy()
	opts.GeoM.Translate(float64((g.widget.Rect.Dx()-w)/2), float64((g.widget.Rect.Dy()-h)/2))
	g.widget.drawImageOptions(&opts)
	screen.DrawImage(i, &opts)
}

// image returns the image to draw: Image or the GIF's current frame while
// set, otherwise the image of its images for the widget's state.
func (g *Graphic) image() *ebiten.Image {
	switch {
	case g.Image != nil:
		return g.Image
	case g.gif != nil:
		return g.gifImages[g.gifCurrentImage]
	case g.widget.IsDisabled():
		if g.images.Disabled != nil {
			return g.images.Disabled
		}
	case g.pressing && g.images.Pressed != nil:
		return g.images.Pressed
	case g.hovering && g.images.Hover != nil:
		return g.images.Hover
	}
	return g.images.Idle
}

func (g *Graphic) createWidget() {
	opts := g.widgetOpts
	if g.images != nil {
		// What the images' states need, as a button's.
		opts = append([]Opt{
			Opts.CursorEnterHandler(func(*CursorEnterEventArgs) { g.hovering = true }),
			Opts.CursorExitHandler(func(*CursorExitEventArgs) { g.hovering = false }),
			Opts.MouseButtonPressedHandler(func(a *MouseButtonPressedEventArgs) {
				if a.Button == ebiten.MouseButtonLeft {
					g.pressing = true
				}
			}),
			Opts.MouseButtonReleasedHandler(func(a *MouseButtonReleasedEventArgs) {
				if a.Button == ebiten.MouseButtonLeft {
					g.pressing = false
				}
			}),
		}, opts...)
	}
	g.widget = NewWidget(opts...)
	g.widgetOpts = nil
}
