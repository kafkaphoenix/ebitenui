package widget

import (
	"image"
	"image/color"
	"math"

	eimage "github.com/ebitenui/ebitenui/image"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// WindowParams are the look of a window's title bar as WindowOpts.Title
// builds it: the title's face and color, the bar's background and padding,
// and its buttons' images and icons. The theme's WindowTheme gives them;
// WindowOpts.Params lays a window's own over it.
type WindowParams struct {
	TitleFace       *text.Face
	TitleColor      color.Color
	TitleBackground *eimage.NineSlice
	TitlePadding    *Insets
	// ButtonImage is the close and minimize buttons' boxes.
	ButtonImage *ButtonImage
	// The buttons' icons, drawn once and shared (NewWindowIcon); without
	// them a window draws its own once, in its title's color.
	CloseIcon, MinimizeIcon, RestoreIcon *GraphicImage
}

func (p *WindowParams) over(base *WindowParams) *WindowParams {
	return overlay(p, base, func(m, p *WindowParams) {
		m.TitleFace, m.TitleColor = first(p.TitleFace, m.TitleFace), first(p.TitleColor, m.TitleColor)
		m.TitleBackground, m.TitlePadding = first(p.TitleBackground, m.TitleBackground), first(p.TitlePadding, m.TitlePadding)
		m.ButtonImage = p.ButtonImage.over(m.ButtonImage)
		m.CloseIcon, m.MinimizeIcon = p.CloseIcon.over(m.CloseIcon), p.MinimizeIcon.over(m.MinimizeIcon)
		m.RestoreIcon = p.RestoreIcon.over(m.RestoreIcon)
	})
}

// WindowIcon is one of the icons a window's title bar shows.
type WindowIcon int

const (
	WindowIconClose    WindowIcon = iota // a cross
	WindowIconMinimize                   // a line at the bottom: collapse to the title
	WindowIconRestore                    // a square: show the contents again
)

// NewWindowIcon draws icon once into a new image size pixels square, in c:
// the icons a window's title bar shows, as the basic themes draw theirs.
// Drawn once and shared, each costs a draw of one image a frame.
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
	}
	return img
}

// WindowMinimizedEventArgs tell of a window minimized, collapsed to its
// title bar, or shown again.
type WindowMinimizedEventArgs struct {
	Window    *Window
	Minimized bool
}

// WindowMinimizedHandlerFunc handles a window minimized or shown again.
type WindowMinimizedHandlerFunc func(args *WindowMinimizedEventArgs)

// Title gives the window a title bar showing title at its start, in the
// theme's window look (WindowParams): drag it with Draggable, and give it
// buttons with CloseButton and MinimizeButton. It takes the place of a
// TitleBar given.
func (o WindowOptions) Title(title string) WindowOpt {
	return func(w *Window) {
		if w.title == nil {
			w.title = &windowTitle{window: w}
		}
		w.title.label = title
	}
}

// CloseButton puts a button closing the window at the end of its Title.
func (o WindowOptions) CloseButton() WindowOpt {
	return func(w *Window) { w.titleButtons.close = true }
}

// MinimizeButton puts a button minimizing the window at the end of its
// Title: the window collapses to its title bar, and the button shows it
// again (SetMinimized).
func (o WindowOptions) MinimizeButton() WindowOpt {
	return func(w *Window) { w.titleButtons.minimize = true }
}

// Params sets the window's title bar's look over its theme's.
func (o WindowOptions) Params(p *WindowParams) WindowOpt {
	return func(w *Window) { w.definedParams = p }
}

// MinimizedHandler is told as the window is minimized or shown again.
func (o WindowOptions) MinimizedHandler(f WindowMinimizedHandlerFunc) WindowOpt {
	return func(w *Window) {
		w.MinimizedEvent.AddHandler(func(args any) {
			if a, ok := args.(*WindowMinimizedEventArgs); ok {
				f(a)
			}
		})
	}
}

// Minimized reports whether the window is collapsed to its title bar.
func (w *Window) Minimized() bool { return w.minimized }

// SetMinimized collapses the window to its title bar, its contents hidden
// without room, or shows it again at the height it had, telling of the
// change (MinimizedEvent); MinSize's height doesn't hold while minimized,
// and a minimized window isn't resized.
func (w *Window) SetMinimized(minimized bool) {
	if minimized == w.minimized || w.TitleBar == nil {
		return
	}
	w.minimized = minimized
	r := w.placeRect()
	if minimized {
		w.restoreHeight = r.Dy()
		w.Contents.GetWidget().SetVisibility(VisibilityNone)
		_, h := w.TitleBar.PreferredSize()
		r.Max.Y = r.Min.Y + h
	} else {
		w.Contents.GetWidget().SetVisibility(VisibilityShow)
		r.Max.Y = r.Min.Y + w.restoreHeight
	}
	w.SetLocation(r)
	if w.title != nil {
		w.title.showMinimized(minimized)
	}
	w.MinimizedEvent.Fire(&WindowMinimizedEventArgs{Window: w, Minimized: minimized})
}

// windowTitle is a window's title bar as Title builds it: its title, then
// its buttons, taking their look as it is validated, from its theme's
// WindowTheme and the window's Params.
type windowTitle struct {
	*Container
	window          *Window
	label           string
	text            *Text
	close, minimize *Button
	layout          *GridLayout
	icons           WindowParams // the icons drawn, when not given
	minimizeIcon    *GraphicImage
	restoreIcon     *GraphicImage
}

// build makes the bar and its widgets, their look still to come.
func (t *windowTitle) build(withClose, withMinimize bool) {
	columns := []bool{true}
	if withMinimize {
		columns = append(columns, false)
	}
	if withClose {
		columns = append(columns, false)
	}
	t.layout = NewGridLayout(GridLayoutOpts.Columns(len(columns)), GridLayoutOpts.Spacing(4, 0),
		GridLayoutOpts.Stretch(columns, []bool{true}))
	t.Container = NewContainer(ContainerOpts.Layout(t.layout), ContainerOpts.WidgetOpts(WidgetOpts.TrackHover(true)))
	t.text = NewText(TextOpts.TextLabel(t.label), TextOpts.Position(TextPositionStart, TextPositionCenter),
		TextOpts.WidgetOpts(WidgetOpts.LayoutData(GridLayoutData{VerticalPosition: GridLayoutPositionCenter})))
	t.AddChild(t.text)
	button := func(clicked func()) *Button {
		b := NewButton(ButtonOpts.Graphic(&GraphicImage{}),
			ButtonOpts.WidgetOpts(WidgetOpts.LayoutData(GridLayoutData{VerticalPosition: GridLayoutPositionCenter})),
			ButtonOpts.ClickedHandler(func(*ButtonClickedEventArgs) { clicked() }))
		t.AddChild(b)
		return b
	}
	if withMinimize {
		t.minimize = button(func() { t.window.SetMinimized(!t.window.minimized) })
	}
	if withClose {
		t.close = button(t.window.Close)
	}
}

// over reports whether x, y is over one of the bar's buttons.
func (t *windowTitle) over(x, y int) bool {
	for _, b := range []*Button{t.close, t.minimize} {
		if b != nil && image.Pt(x, y).In(b.GetWidget().Rect) {
			return true
		}
	}
	return false
}

// Validate takes the bar's look: the window's Params over its theme's
// WindowTheme over defaults, clear buttons in the theme's face and text
// color, the icons drawn once when none is given.
func (t *windowTitle) Validate() {
	var themed *WindowParams
	none := eimage.NewNineSliceColor(color.Transparent) // an image's none: nothing to draw
	defaults := &WindowParams{TitlePadding: NewInsetsSimple(6), ButtonImage: &ButtonImage{Idle: none, Pressed: none}}
	if theme := t.GetWidget().GetTheme(); theme != nil {
		defaults.TitleFace, defaults.TitleColor = theme.DefaultFace, theme.DefaultTextColor
		themed = theme.WindowTheme
	}
	p := *t.window.definedParams.over(themed.over(defaults))
	t.text.SetFace(p.TitleFace)
	t.text.SetColor(p.TitleColor)
	t.layout.padding = p.TitlePadding
	t.minimizeIcon, t.restoreIcon = t.icon(p.MinimizeIcon, WindowIconMinimize, p), t.icon(p.RestoreIcon, WindowIconRestore, p)
	for b, icon := range map[*Button]*GraphicImage{t.close: t.icon(p.CloseIcon, WindowIconClose, p), t.minimize: t.minimizeIcon} {
		if b == nil {
			continue
		}
		if b == t.minimize && t.window.minimized {
			icon = t.restoreIcon
		}
		b.definedParams.Image, b.definedParams.GraphicImage = p.ButtonImage, icon
		b.definedParams.TextPadding = NewInsetsSimple(2)
	}
	t.SetBackgroundImage(p.TitleBackground) // and validates the bar, its widgets' looks set
}

// icon returns given, or the icon kind drawn once, in the title's color at
// two thirds of its face's height, kept for the next validation.
func (t *windowTitle) icon(given *GraphicImage, kind WindowIcon, p WindowParams) *GraphicImage {
	if given != nil {
		return given
	}
	drawn := map[WindowIcon]**GraphicImage{WindowIconClose: &t.icons.CloseIcon, WindowIconMinimize: &t.icons.MinimizeIcon, WindowIconRestore: &t.icons.RestoreIcon}[kind]
	if *drawn == nil && p.TitleFace != nil && p.TitleColor != nil {
		m := (*p.TitleFace).Metrics()
		size := max(8, int(math.Round((m.HAscent+m.HDescent)*2/3)))
		*drawn = &GraphicImage{Idle: NewWindowIcon(kind, size, p.TitleColor)}
	}
	return *drawn
}

// showMinimized shows the minimize button's icon for the window's state:
// restore while minimized.
func (t *windowTitle) showMinimized(minimized bool) {
	if t.minimize == nil {
		return
	}
	icon := t.minimizeIcon
	if minimized {
		icon = t.restoreIcon
	}
	if icon != nil {
		t.minimize.SetGraphicImage(icon)
	}
}
