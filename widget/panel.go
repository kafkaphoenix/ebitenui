package widget

import (
	"github.com/ebitenui/ebitenui/image"
)

// PanelParams are a panel's look: the background drawn behind its children.
type PanelParams struct {
	BackgroundImage *image.NineSlice
}

// Panel is a container drawn on a background: its own
// (ContainerOpts.BackgroundImage), or else its theme's panel's, following
// the theme as it changes.
type Panel struct {
	Container
}

// NewPanel makes a panel from opts, a container's options.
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

// Validate takes the panel's background, its own or its theme's, and
// validates its children. It panics without either.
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
