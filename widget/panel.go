package widget

import (
	"github.com/ebitenui/ebitenui/image"
)

type PanelParams struct {
	BackgroundImage *image.NineSlice
}

type Panel struct {
	Container
}

func NewPanel(opts ...ContainerOpt) *Panel {
	c := &Panel{}
	c.init = &MultiOnce{}

	c.init.Append(c.createWidget)
	c.themedBackground = panelBackground

	for _, o := range opts {
		o(&c.Container)
	}

	return c
}

func (p *Panel) Validate() {
	p.Container.Validate() // its background, or its theme's panel's
	if p.computedParams.BackgroundImage == nil {
		panic("Panel: BackgroundImage is required.")
	}
}

// themedPanel is a container that, without a background of its own, draws
// its theme's panel background and follows the theme as it changes, as a
// Panel does, but draws none without a theme where a Panel panics. The
// on-screen keyboard and the dialog are drawn on one.
type themedPanel struct{ *Container }

// newThemedPanel makes a themed panel from opts.
func newThemedPanel(opts ...ContainerOpt) *themedPanel {
	c := NewContainer(opts...)
	c.themedBackground = panelBackground
	return &themedPanel{c}
}
