package main

import (
	"github.com/ebitenui/ebitenui/widget"
)

type dragContents struct {
	res *uiResources

	text *widget.Text
}

func (d *dragContents) Create(sourceWidget widget.HasWidget) (*widget.Container, any) {

	c := widget.NewContainer(
		widget.ContainerOpts.BackgroundImage(d.res.toolTip.background),
		widget.ContainerOpts.WidgetOpts(widget.Opts.LayoutData(widget.RowLayoutData{
			Stretch: true,
		})),
		widget.ContainerOpts.Layout(widget.NewAnchorLayout(
			widget.AnchorLayoutOpts.Padding(d.res.toolTip.padding),
		)),
	)

	d.text = widget.NewText(widget.TextOpts.Text("Drag Me!", d.res.toolTip.face, d.res.toolTip.color))
	c.AddChild(d.text)

	return c, nil
}

func (d *dragContents) Update(isDroppable bool, _ widget.HasWidget, _ any) {
	if isDroppable {
		d.text.SetLabel("* DROP ME! *")
	} else {
		d.text.SetLabel("Drag Me!")
	}
}
