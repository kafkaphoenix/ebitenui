package widget

import "github.com/ebitenui/ebitenui/event"

// WindowMinimizedEventArgs tell of a window minimized, collapsed to its
// title bar, or shown again.
type WindowMinimizedEventArgs struct {
	Window    *Window
	Minimized bool
}

// WindowMinimizedHandlerFunc handles a window minimized or shown again.
type WindowMinimizedHandlerFunc func(args *WindowMinimizedEventArgs)

// Title gives the window a title bar showing title at its start, in the
// theme's window look (WindowParams), cut with "…" before the bar's
// buttons when the bar is narrower (TextOverflowEllipsis): drag it with
// Draggable, and give it buttons with CloseButton and MinimizeButton. It
// takes the place of a TitleBar given.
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
		w.MinimizedEvent.AddHandler(event.WrapHandler(f))
	}
}

// SetTitle shows title in the title bar Title gave the window, in place of
// the one before; a window without that bar changes nothing.
func (w *Window) SetTitle(title string) {
	if w.title == nil {
		return
	}
	w.title.text.Label = title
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
	shown := VisibilityShow
	if minimized {
		shown = VisibilityNone
	}
	if w.grip != nil {
		w.grip.widget.SetVisibility(shown)
	}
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
	event.FireNew(w.MinimizedEvent, w.container.GetWidget().Queue(), WindowMinimizedEventArgs{Window: w, Minimized: minimized})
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
	t.Container = NewContainer(ContainerOpts.Layout(t.layout), ContainerOpts.WidgetOpts(Opts.TrackHover(true)))
	t.text = NewText(TextOpts.TextLabel(t.label), TextOpts.Position(TextPositionStart, TextPositionCenter),
		TextOpts.Overflow(TextOverflowEllipsis), TextOpts.WidgetOpts(Opts.LayoutData(GridLayoutData{VerticalPosition: GridLayoutPositionCenter})))
	t.AddChild(t.text)
	button := func(clicked func()) *Button {
		b := NewButton(ButtonOpts.Graphic(&GraphicImage{}),
			ButtonOpts.WidgetOpts(Opts.LayoutData(GridLayoutData{VerticalPosition: GridLayoutPositionCenter})),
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
		if b != nil && b.GetWidget().In(x, y) {
			return true
		}
	}
	return false
}

// Validate takes the bar's look, the window's (look), the icons drawn once
// when none is given.
func (t *windowTitle) Validate() {
	p := t.window.look(t.GetWidget().GetTheme())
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
	t.SetBackgroundImage(p.TitleBackground)
	t.Container.Validate() // the bar and its widgets, their looks set
}

// icon returns given, or the icon kind drawn once, in the title's color at
// two thirds of its face's height, kept for the next validation.
func (t *windowTitle) icon(given *GraphicImage, kind WindowIcon, p WindowParams) *GraphicImage {
	if given != nil {
		return given
	}
	drawn := map[WindowIcon]**GraphicImage{WindowIconClose: &t.icons.CloseIcon, WindowIconMinimize: &t.icons.MinimizeIcon, WindowIconRestore: &t.icons.RestoreIcon}[kind]
	if *drawn == nil && p.TitleFace != nil && p.TitleColor != nil {
		*drawn = &GraphicImage{Idle: NewWindowIcon(kind, iconSize(*p.TitleFace), p.TitleColor)}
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
