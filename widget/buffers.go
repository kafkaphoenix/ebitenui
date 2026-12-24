package widget

// Scroll containers and text inputs draw through images of their own, a
// MaskedRenderBuffer the size of what they show, and canvases with a size
// of their own on a picture that size. They give them back as they stop
// showing: hidden, or a widget holding them hidden, removed from
// its container, or in a window gone from its UI. Shown and drawn again,
// they make them anew. Each widget holding other widgets passes it on.

// bufferHolder is a widget holding images it draws through, or widgets
// that do.
type bufferHolder interface {
	releaseBuffers()
}

// releaseBuffers gives back the images w and the widgets in it draw
// through.
func releaseBuffers(w any) {
	if h, ok := w.(bufferHolder); ok {
		h.releaseBuffers()
	}
}

func (c *Container) releaseBuffers() {
	for _, ch := range c.children {
		releaseBuffers(ch)
	}
}

func (s *ScrollContainer) releaseBuffers() {
	s.renderBuf.Release()
	releaseBuffers(s.content)
}

// releaseBuffers gives back what a multiline input's pane draws through; a
// single-line input draws its text clipped, with no images of its own.
func (t *TextInput) releaseBuffers() {
	if t.pane != nil {
		releaseBuffers(t.pane)
	}
}

func (c *Canvas) releaseBuffers() {
	if c.picture != nil {
		c.picture.Deallocate()
		c.picture = nil
	}
}

func (l *List) releaseBuffers() { releaseBuffers(l.container) }

func (t *TextArea) releaseBuffers() { releaseBuffers(t.container) }

func (p *ScrollPane) releaseBuffers() { releaseBuffers(p.container) }

func (t *TabBook) releaseBuffers() { releaseBuffers(t.container) }

func (f *FlipBook) releaseBuffers() { releaseBuffers(f.container) }

func (t *Table) releaseBuffers() { releaseBuffers(t.container) }

func (s *SearchBar) releaseBuffers() { releaseBuffers(s.container) }

func (c *Carousel) releaseBuffers() {
	for _, p := range c.pages {
		releaseBuffers(p)
	}
}

func (b *Button) releaseBuffers() { releaseBuffers(b.content) }

func (c *ComboButton) releaseBuffers() {
	releaseBuffers(c.button)
	releaseBuffers(c.content)
}

func (s *SelectComboButton) releaseBuffers() { releaseBuffers(s.button) }

func (l *ListComboButton) releaseBuffers() { releaseBuffers(l.button) }

func (t *Toast) releaseBuffers() { releaseBuffers(t.container) }

func (n *Notifications) releaseBuffers() { releaseBuffers(n.container) }

// releaseBuffers passes it on to the entries' widgets and the rows of
// EntryRows, in view or not.
func (r *listRows) releaseBuffers() {
	for _, w := range r.widgets {
		releaseBuffers(w)
	}
	for i := range r.labels {
		releaseBuffers(r.labels[i].row)
	}
}

// ReleaseBuffers gives back the images the window's widgets draw through,
// a scroll container's or a text input's; its UI calls it as the window
// goes. A widget drawn again makes its own anew.
func (w *Window) ReleaseBuffers() { releaseBuffers(w.Contents) }
