package widget

import (
	"image"

	"github.com/hajimehoshi/ebiten/v2"
)

// ResizeGrip shows a grip at a resizeable window's bottom right corner,
// over its contents, in its look's GripIcon: pressed and dragged there, as
// at its corner without one, the window resizes its width and height
// together. It shows nothing while the window is minimized.
func (o WindowOptions) ResizeGrip() WindowOpt {
	return func(w *Window) { w.showGrip = true }
}

// windowGrip is a window's grip: its icon at the window's bottom right
// corner, drawn once and shared, costing a draw of one image a frame.
type windowGrip struct {
	window *Window
	widget *Widget
	icon   *ebiten.Image
	drawn  *ebiten.Image // the icon drawn, when the window's look gives none
}

func newWindowGrip(w *Window) *windowGrip { return &windowGrip{window: w, widget: NewWidget()} }

func (g *windowGrip) GetWidget() *Widget { return g.widget }

// PreferredSize is the icon's; laid over the contents, it takes no room.
func (g *windowGrip) PreferredSize() (int, int) {
	if g.icon == nil {
		return 0, 0
	}
	b := g.icon.Bounds()
	return b.Dx(), b.Dy()
}

func (g *windowGrip) SetLocation(rect image.Rectangle) { g.widget.Rect = rect }

// Validate takes the grip's icon from the window's look, or draws one once
// in its title's color at two thirds of its face's height.
func (g *windowGrip) Validate() {
	p := g.window.look(g.widget.GetTheme())
	g.icon = p.GripIcon
	if g.icon != nil {
		return
	}
	if g.drawn == nil && p.TitleFace != nil && p.TitleColor != nil {
		g.drawn = NewWindowIcon(WindowIconGrip, iconSize(*p.TitleFace), p.TitleColor)
	}
	g.icon = g.drawn
}

func (g *windowGrip) Render(screen *ebiten.Image) {
	if g.icon == nil {
		return
	}
	g.widget.Render(screen)
	var opts ebiten.DrawImageOptions
	g.widget.drawImageOptions(&opts)
	screen.DrawImage(g.icon, &opts)
}

// gripLayout lays out a window's title bar and contents in its grid, and
// its grip, its last widget, at its bottom right corner over the contents,
// taking no room.
type gripLayout struct {
	*GridLayout
	grip *windowGrip
}

func (l *gripLayout) PreferredSize(widgets []PreferredSizeLocateableWidget) (int, int) {
	return l.GridLayout.PreferredSize(l.withoutGrip(widgets))
}

func (l *gripLayout) Layout(widgets []PreferredSizeLocateableWidget, rect image.Rectangle) {
	l.GridLayout.Layout(l.withoutGrip(widgets), rect)
	w, h := l.grip.PreferredSize()
	l.grip.SetLocation(image.Rect(rect.Max.X-w, rect.Max.Y-h, rect.Max.X, rect.Max.Y))
}

// withoutGrip is widgets but the grip, their last.
func (l *gripLayout) withoutGrip(widgets []PreferredSizeLocateableWidget) []PreferredSizeLocateableWidget {
	if n := len(widgets); n > 0 && widgets[n-1] == l.grip {
		return widgets[:n-1]
	}
	return widgets
}
