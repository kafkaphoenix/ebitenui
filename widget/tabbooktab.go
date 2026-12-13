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

type TabBookTabSelectedEventArgs struct {
	TabBook     *TabBook
	Tab         *TabBookTab
	PreviousTab *TabBookTab
}

type TabBookTabSelectedHandlerFunc func(args *TabBookTabSelectedEventArgs)

type TabParams struct {
	BackgroundImage *image.NineSlice
}

type TabBookTabOptions struct {
}

type TabBookTabOpt func(o *TabBookTab)

var TabBookTabOpts TabBookTabOptions

func (o TabBookTabOptions) ContainerOpts(opts ...ContainerOpt) TabBookTabOpt {
	return func(t *TabBookTab) {
		for _, o := range opts {
			o(&t.Container)
		}
	}
}

func (o TabBookTabOptions) Image(img *GraphicImage) TabBookTabOpt {
	return func(t *TabBookTab) {
		t.image = img
	}
}

func (o TabBookTabOptions) Label(label string) TabBookTabOpt {
	return func(t *TabBookTab) {
		t.label = label
	}
}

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
