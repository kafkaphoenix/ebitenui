// Package page gives the demos with several pages their tab book. The tab
// book demo makes its own by hand, option by option.
package page

import (
	"github.com/ebitenui/ebitenui/_examples/internal/look"
	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"
)

// New returns a tab labeled label showing contents, stretched over it.
func New(label string, contents widget.PreferredSizeLocateableWidget) *widget.TabBookTab {
	return At(label, contents, widget.AnchorLayoutData{StretchHorizontal: true, StretchVertical: true})
}

// At returns a tab labeled label showing contents where at puts them.
func At(label string, contents widget.PreferredSizeLocateableWidget, at widget.AnchorLayoutData) *widget.TabBookTab {
	tab := widget.NewTabBookTab(widget.TabBookTabOpts.Label(label),
		widget.TabBookTabOpts.ContainerOpts(widget.ContainerOpts.Layout(widget.NewAnchorLayout())))
	contents.GetWidget().LayoutData = at
	tab.AddChild(contents)
	return tab
}

// Book returns a UI's container, the examples' backdrop behind it, filled by
// a tab book of opts in the theme's look.
func Book(opts ...widget.TabBookOpt) *widget.Container {
	filling := widget.ContainerOpts.WidgetOpts(widget.Opts.LayoutData(widget.AnchorLayoutData{
		StretchHorizontal: true, StretchVertical: true,
	}))
	root := widget.NewContainer(
		widget.ContainerOpts.BackgroundImage(image.NewNineSliceColor(look.Backdrop)),
		widget.ContainerOpts.Layout(widget.NewAnchorLayout()),
	)
	root.AddChild(widget.NewTabBook(append(opts, widget.TabBookOpts.ContainerOpts(filling))...))
	return root
}
