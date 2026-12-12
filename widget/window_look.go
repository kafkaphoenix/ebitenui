package widget

import (
	"image/color"
	"math"

	eimage "github.com/ebitenui/ebitenui/image"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// WindowParams are the look of the parts a window builds: the title bar
// WindowOpts.Title builds, with the title's face and color, the bar's
// background and padding, and its buttons' images and icons, and the grip
// ResizeGrip shows. The theme's WindowTheme gives them; WindowOpts.Params
// lays a window's own over it.
type WindowParams struct {
	TitleFace       *text.Face
	TitleColor      color.Color
	TitleBackground *eimage.NineSlice
	TitlePadding    *Insets
	// ButtonImage is the close and minimize buttons' boxes.
	ButtonImage *ButtonImage
	// The buttons' icons and the grip's, drawn once and shared
	// (NewWindowIcon); without them a window draws its own once, in its
	// title's color.
	CloseIcon, MinimizeIcon, RestoreIcon *GraphicImage
	GripIcon                             *ebiten.Image
	// FocusFrame is drawn over the window's own focus stop, its title bar
	// or the window without one, while it holds the focus
	// (Window.FocusStop); without it, a frame white over black, 3 pixels
	// wide.
	FocusFrame *eimage.NineSlice
}

func (p *WindowParams) over(base *WindowParams) *WindowParams {
	return overlay(p, base, func(m, p *WindowParams) {
		m.TitleFace, m.TitleColor = first(p.TitleFace, m.TitleFace), first(p.TitleColor, m.TitleColor)
		m.TitleBackground, m.TitlePadding = first(p.TitleBackground, m.TitleBackground), first(p.TitlePadding, m.TitlePadding)
		m.ButtonImage = p.ButtonImage.over(m.ButtonImage)
		m.CloseIcon, m.MinimizeIcon = p.CloseIcon.over(m.CloseIcon), p.MinimizeIcon.over(m.MinimizeIcon)
		m.RestoreIcon, m.GripIcon = p.RestoreIcon.over(m.RestoreIcon), first(p.GripIcon, m.GripIcon)
		m.FocusFrame = first(p.FocusFrame, m.FocusFrame)
	})
}

// look is the window's look in theme: its Params over the theme's
// WindowTheme over defaults, clear buttons in the theme's face and text
// color.
func (w *Window) look(theme *Theme) WindowParams {
	var themed *WindowParams
	none := eimage.NewNineSliceColor(color.Transparent) // an image's none: nothing to draw
	defaults := &WindowParams{TitlePadding: NewInsetsSimple(6), ButtonImage: &ButtonImage{Idle: none, Pressed: none}}
	if theme != nil {
		defaults.TitleFace, defaults.TitleColor = theme.DefaultFace, theme.DefaultTextColor
		themed = theme.WindowTheme
	}
	return *w.definedParams.over(themed.over(defaults))
}

// WindowIcon is one of the icons a window shows.
type WindowIcon int

const (
	// WindowIconClose is a cross: close.
	WindowIconClose WindowIcon = iota
	// WindowIconMinimize is a line at the bottom: collapse to the title.
	WindowIconMinimize
	// WindowIconRestore is a square: show the contents again.
	WindowIconRestore
	// WindowIconGrip is three lines across the bottom right corner: resize.
	WindowIconGrip
)

// NewWindowIcon draws icon once into a new image size pixels square, in c:
// the icons a window shows, as the basic themes draw theirs. Drawn once and
// shared, each costs a draw of one image a frame.
func NewWindowIcon(icon WindowIcon, size int, c color.Color) *ebiten.Image {
	img := ebiten.NewImage(size, size)
	s, w := float32(size), max(1.5, float32(size)/7)
	in := w + 1 // the strokes clear of the edges
	switch icon {
	case WindowIconClose:
		vector.StrokeLine(img, in, in, s-in, s-in, w, c, true)
		vector.StrokeLine(img, s-in, in, in, s-in, w, c, true)
	case WindowIconMinimize:
		vector.StrokeLine(img, in, s-in, s-in, s-in, w, c, true)
	case WindowIconRestore:
		vector.StrokeRect(img, in, in, s-2*in, s-2*in, w, c, true)
	case WindowIconGrip:
		w = max(1, s/12) // thinner, three lines in the room of one icon
		step := (s - 2*w) / 3
		for k := float32(1); k <= 3; k++ { // the last from corner to corner
			vector.StrokeLine(img, s-w-k*step, s-w, s-w, s-w-k*step, w, c, true)
		}
	}
	return img
}

// iconSize is the size a window draws its own icons at for face: two
// thirds of its height.
func iconSize(face text.Face) int {
	m := face.Metrics()
	return max(8, int(math.Round((m.HAscent+m.HDescent)*2/3)))
}
