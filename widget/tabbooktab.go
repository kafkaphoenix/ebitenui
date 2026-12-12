package widget

import (
	"github.com/ebitenui/ebitenui/image"
)

// TabBookTab is a tab book's page and its button's label. It is a
// container: its content shows as its layout places it, and without one,
// where each widget is put (ContainerOpts). Without a background of its
// own, it draws its theme's tab background.
type TabBookTab struct {
	Container
	Disabled bool
	label    string
	image    *GraphicImage
}

// TabBookTabSelectedEventArgs are the arguments of a tab book's
// TabSelectedEvent: the tab book, the tab shown and the one before.
type TabBookTabSelectedEventArgs struct {
	TabBook     *TabBook
	Tab         *TabBookTab
	PreviousTab *TabBookTab
}

// TabBookTabSelectedHandlerFunc is a function told of a tab book's tab
// shown changed (TabBookOpts.TabSelectedHandler).
type TabBookTabSelectedHandlerFunc func(args *TabBookTabSelectedEventArgs)

// TabParams are a tab's look: the background its page draws without one of
// its own (Theme.TabTheme).
type TabParams struct {
	BackgroundImage *image.NineSlice
}

// TabBookTabOptions is the type of TabBookTabOpts, whose methods are the
// options of NewTabBookTab.
type TabBookTabOptions struct {
}

// TabBookTabOpt is an option of NewTabBookTab: it configures the tab.
type TabBookTabOpt func(o *TabBookTab)

// TabBookTabOpts holds the options of NewTabBookTab.
var TabBookTabOpts TabBookTabOptions

// ContainerOpts sets the options of the tab's container, its page.
func (o TabBookTabOptions) ContainerOpts(opts ...ContainerOpt) TabBookTabOpt {
	return func(t *TabBookTab) {
		for _, o := range opts {
			o(&t.Container)
		}
	}
}

// Image sets the graphic of the tab's button, over the tab book's.
func (o TabBookTabOptions) Image(img *GraphicImage) TabBookTabOpt {
	return func(t *TabBookTab) {
		t.image = img
	}
}

// Label sets the label of the tab's button.
func (o TabBookTabOptions) Label(label string) TabBookTabOpt {
	return func(t *TabBookTab) {
		t.label = label
	}
}

// NewTabBookTab makes a tab with the given options; its page fills the tab
// book's room for pages.
func NewTabBookTab(opts ...TabBookTabOpt) *TabBookTab {
	c := &TabBookTab{}
	c.init = &MultiOnce{}
	c.init.Append(c.createWidget)
	c.themedBackground = tabBackground // without its own

	// The tab fills the book's page.
	c.widgetOpts = append(c.widgetOpts, WidgetOpts.LayoutData(AnchorLayoutData{
		StretchHorizontal:  true,
		StretchVertical:    true,
		HorizontalPosition: AnchorCenter,
		VerticalPosition:   AnchorCenter,
	}))

	for _, o := range opts {
		o(c)
	}
	return c
}
