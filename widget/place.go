package widget

// A layout pass without drawing: the widgets that place children as they
// draw place them here too, so a UI can be laid out before its first frame
// (UI.Layout).

// ChildPlacer is a widget that places its children, as it does before it
// draws them, without drawing; UI.Layout calls it through the tree. A
// game's widget that holds children of its own implements it to take part.
type ChildPlacer interface {
	PlaceChildren()
}

// PlaceChildren places w's children and theirs, if w is a ChildPlacer;
// a hidden w, as one not drawn, keeps them where they are.
func PlaceChildren(w any) {
	if h, ok := w.(HasWidget); ok && !h.GetWidget().IsVisible() {
		return
	}
	if p, ok := w.(ChildPlacer); ok {
		p.PlaceChildren()
	}
}

// PlaceChildren lays the container's children out, and theirs, as it
// does before it draws them.
func (c *Container) PlaceChildren() {
	c.init.Do()
	c.doLayout()
	for _, ch := range c.children {
		PlaceChildren(ch)
	}
}

// PlaceChildren places the content where it is scrolled to, and its
// children.
func (s *ScrollContainer) PlaceChildren() {
	s.init.Do()
	s.placeContent()
	PlaceChildren(s.content)
}

// PlaceChildren places the page shown, and its children.
func (f *FlipBook) PlaceChildren() {
	f.init.Do()
	f.container.PlaceChildren()
}

// PlaceChildren places the tab buttons and the tab shown, and their
// children, then fits the strip to the buttons as placed.
func (t *TabBook) PlaceChildren() {
	t.init.Do()
	t.container.PlaceChildren()
	t.fitStrip()
}

// PlaceChildren places the view and the scrollbars, and the content, then
// fits the scrollbars to the content as placed.
func (p *ScrollPane) PlaceChildren() {
	p.init.Do()
	p.container.PlaceChildren()
	p.fit()
}

// PlaceChildren places the text area's scroll pane and its text.
func (t *TextArea) PlaceChildren() {
	t.init.Do()
	t.container.PlaceChildren()
}

// PlaceChildren places the list's scroll pane and rows, and the rows in
// view's entries, then fits the arrows or the pages to the view as placed.
func (l *List) PlaceChildren() {
	l.init.Do()
	l.container.PlaceChildren()
	l.fitView()
}

// PlaceChildren places the open content under the button, and its children.
func (c *ComboButton) PlaceChildren() {
	c.init.Do()
	if c.content != nil && c.contentVisible {
		c.relayoutContent()
		PlaceChildren(c.content)
	}
}

// PlaceChildren places the open content, as its combo button does.
func (s *SelectComboButton) PlaceChildren() {
	s.init.Do()
	s.button.PlaceChildren()
}

// PlaceChildren places the open list, as its combo button does.
func (l *ListComboButton) PlaceChildren() {
	l.init.Do()
	l.button.PlaceChildren()
}

// PlaceChildren places a multiline input's lines and their scrollbar, and
// once more as the scrollbar shows or hides, the lines wrapping beside it.
func (t *TextInput) PlaceChildren() {
	t.init.Do()
	if t.pane == nil {
		return
	}
	t.placePane()
	t.pane.PlaceChildren()
	if t.pane.container.layoutDirty {
		t.pane.PlaceChildren()
	}
}

func (r *listRows) PlaceChildren() {
	r.layOut()
	for i := r.first; i < min(r.last, len(r.list.entries)); i++ {
		PlaceChildren(r.shownWidget(i))
	}
}

// PlaceChildren sizes a dynamic window to its contents, places an anchored
// one at its anchor on the screen its UI lays out on, and places its
// contents.
func (w *Window) PlaceChildren() {
	w.init.Do()
	w.fitContents()
	if s := w.container.GetWidget().uiStateOf(); s != nil {
		w.anchor(s.screen)
	}
	PlaceChildren(w.container)
}
