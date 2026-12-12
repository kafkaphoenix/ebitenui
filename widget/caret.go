package widget

import (
	img "image"
	"image/color"
	"time"

	"github.com/ebitenui/ebitenui/image"
	"github.com/hajimehoshi/ebiten/v2"
)

// Caret is a text input's blinking bar, Width by Height pixels, in Color.
type Caret struct {
	Width         int
	Height        int
	Color         color.Color
	blinkInterval time.Duration

	init   *MultiOnce
	widget *Widget

	// The color's image, made again only as the color changes, and how it
	// is placed, made once.
	image      *image.NineSlice
	imageColor color.Color
	place      image.DrawImageOptionsFunc

	// The updates since the caret last showed after a reset, and whether
	// it shows: it blinks by counting updates.
	updates int
	visible bool
}

// CaretOpt is an option of NewCaret: it configures the caret.
type CaretOpt func(c *Caret)

// CaretOptions is the type of CaretOpts, whose methods are the options of
// NewCaret.
type CaretOptions struct {
}

// CaretOpts holds the options of NewCaret.
var CaretOpts CaretOptions

// NewCaret makes a caret with the given options, shown, blinking every 450
// ms.
func NewCaret(opts ...CaretOpt) *Caret {
	c := &Caret{
		blinkInterval: 450 * time.Millisecond,

		init: &MultiOnce{},
	}
	c.resetBlinking()

	c.init.Append(c.createWidget)

	for _, o := range opts {
		o(c)
	}

	return c
}

// Validate does nothing: a caret needs nothing of a theme.
func (c *Caret) Validate() {

}

// Color sets the caret's color.
func (o CaretOptions) Color(c color.Color) CaretOpt {
	return func(ca *Caret) {
		ca.Color = c
	}
}

// Size sets the caret's height and width, in pixels.
func (o CaretOptions) Size(height int, width int) CaretOpt {
	return func(c *Caret) {
		c.Height = height
		c.Width = width
	}
}

// GetWidget returns the caret's widget.
func (c *Caret) GetWidget() *Widget {
	c.init.Do()
	return c.widget
}

// SetLocation places the caret in rect.
func (c *Caret) SetLocation(rect img.Rectangle) {
	c.init.Do()
	c.widget.Rect = rect
}

// PreferredSize is the caret's width and height.
func (c *Caret) PreferredSize() (int, int) {
	c.init.Do()
	return c.Width, c.Height
}

// Render draws the caret while it shows.
func (c *Caret) Render(screen *ebiten.Image) {
	c.init.Do()

	c.widget.Render(screen)

	if !c.visible {
		return
	}

	if c.image == nil || c.Color != c.imageColor {
		c.image, c.imageColor = image.NewNineSliceColor(c.Color), c.Color
	}
	c.image.Draw(screen, c.Width, c.Height, c.place)
}

// Update blinks the caret: it shows for blinkInterval's updates, then
// hides as long.
func (c *Caret) Update(updObj *UpdateObject) {
	c.init.Do()

	c.updates++
	if visible := c.updates/updatesIn(c.blinkInterval)%2 == 0; visible != c.visible {
		c.visible = visible
		c.widget.markChanged()
	}

	c.widget.Update(updObj)
}

// ResetBlinking shows the caret and starts its blink over.
func (c *Caret) ResetBlinking() {
	c.init.Do()
	c.resetBlinking()
}

// resetBlinking shows the caret and starts its blink over.
func (c *Caret) resetBlinking() {
	c.updates, c.visible = 0, true
}

func (c *Caret) createWidget() {
	c.widget = NewWidget()
	c.place = func(opts *ebiten.DrawImageOptions) {
		p := c.widget.Rect.Min
		opts.GeoM.Translate(float64(p.X), float64(p.Y))
	}
}
