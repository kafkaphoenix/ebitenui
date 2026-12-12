package widget

import (
	img "image"

	"github.com/ebitenui/ebitenui/input"
	"github.com/hajimehoshi/ebiten/v2"
)

// A FlipBook is a container that always renders exactly one child widget: the current page.
// The current page will be embedded in a AnchorLayout.
type FlipBook struct {
	containerOpts    []ContainerOpt
	anchorLayoutOpts []AnchorLayoutOpt

	init          *MultiOnce
	container     *Container
	removeCurrent RemoveChildFunc
}

// FlipBookOpt is a function that configures f.
type FlipBookOpt func(f *FlipBook)

// FlipBookOptions is the type of FlipBookOpts, whose methods are the
// options of NewFlipBook.
type FlipBookOptions struct {
}

// FlipBookOpts contains functions that configure a FlipBook.
var FlipBookOpts FlipBookOptions

// NewFlipBook constructs a new FlipBook configured with opts.
func NewFlipBook(opts ...FlipBookOpt) *FlipBook {
	f := &FlipBook{
		init: &MultiOnce{},
	}

	f.init.Append(f.createWidget)

	for _, o := range opts {
		o(f)
	}

	return f
}

// ContainerOpts sets the options of the flip book's container.
func (o FlipBookOptions) ContainerOpts(opts ...ContainerOpt) FlipBookOpt {
	return func(f *FlipBook) {
		f.containerOpts = append(f.containerOpts, opts...)
	}
}

// Padding sets the room between the flip book's edges and its page.
func (o FlipBookOptions) Padding(i *Insets) FlipBookOpt {
	return func(f *FlipBook) {
		f.anchorLayoutOpts = append(f.anchorLayoutOpts, AnchorLayoutOpts.Padding(i))
	}
}

// GetWidget implements HasWidget.
func (f *FlipBook) GetWidget() *Widget {
	f.init.Do()
	return f.container.GetWidget()
}

func (f *FlipBook) takesPointerAt(x, y int) bool { return takesPointer(f.container, x, y) }

// PreferredSize implements PreferredSizer.
func (f *FlipBook) PreferredSize() (int, int) {
	f.init.Do()
	return f.container.PreferredSize()
}

// SetLocation implements Locateable.
func (f *FlipBook) SetLocation(rect img.Rectangle) {
	f.init.Do()
	f.container.SetLocation(rect)
}

// Validate validates the page shown, in the UI's theme, as a container
// validates its children.
func (f *FlipBook) Validate() {
	f.init.Do()
	f.container.Validate()
}

// RequestRelayout implements Relayoutable.
func (f *FlipBook) RequestRelayout() {
	f.init.Do()
	f.container.RequestRelayout()
}

// SetupInputLayer implements input.Layerer.
func (f *FlipBook) SetupInputLayer(layers *input.Layers) {
	f.init.Do()
	f.container.SetupInputLayer(layers)
}

// Render implements Renderer.
func (f *FlipBook) Render(screen *ebiten.Image) {
	f.init.Do()
	f.container.Render(screen)
}

// Update updates the flip book and the page shown.
func (f *FlipBook) Update(updObj *UpdateObject) {
	f.init.Do()
	f.container.Update(updObj)
}

// WidgetAt returns the widget shown at x, y: on its page, as a container
// finds it there, or the flip book itself; nil off it.
func (f *FlipBook) WidgetAt(x int, y int) HasWidget {
	f.init.Do()
	w := f.container.WidgetAt(x, y)
	if w == HasWidget(f.container) { // on the book, off its page
		return f
	}
	return w
}

// GetFocusers returns what the page shown holds that takes the focus, so
// keys and gamepads reach it.
func (f *FlipBook) GetFocusers() []Focuser {
	f.init.Do()
	return f.container.GetFocusers()
}

// GetDropTargets returns the drop targets the flip book and its page are
// and hold.
func (f *FlipBook) GetDropTargets() []HasWidget {
	f.init.Do()
	return f.container.appendChildDropTargets(appendDropTarget(nil, f))
}

func (f *FlipBook) createWidget() {
	f.container = NewContainer(append(f.containerOpts, ContainerOpts.Layout(NewAnchorLayout(f.anchorLayoutOpts...)))...)
	f.containerOpts = nil
	f.anchorLayoutOpts = nil
}

// SetPage sets the current page to be rendered to page. The previous page will no longer be rendered.
//
// Note that when switching to a new page, it may be necessary to re-layout parent containers if the pages
// are of different sizes.
func (f *FlipBook) SetPage(page PreferredSizeLocateableWidget) {
	f.init.Do()

	if f.removeCurrent != nil {
		f.removeCurrent()
	}

	f.removeCurrent = f.container.AddChild(page)
}
