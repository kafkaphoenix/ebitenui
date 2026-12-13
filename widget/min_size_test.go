package widget_test

import (
	img "image"
	"testing"

	"github.com/ebitenui/ebitenui/themes"
	"github.com/ebitenui/ebitenui/widget"
)

// A look's MinSize is a least size of its own: the widget prefers no less
// than it nor than its MinWidth and MinHeight, which stay as the caller
// set them; a look without one leaves no least size behind.
func TestLook_MinSizeIsAFloorOfItsOwn(t *testing.T) {
	tall := themes.GetBasicDarkTheme()
	tall.ButtonTheme.MinSize = &img.Point{98, 60}
	b := widget.NewButton(widget.ButtonOpts.TextLabel("b"), widget.ButtonOpts.WidgetOpts(widget.WidgetOpts.MinSize(150, 20)))
	list := widget.NewList(widget.ListOpts.EntryLabelFunc(label),
		widget.ListOpts.ContainerOpts(widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.MinSize(100, 45))))
	ui, drv := column(t, b, list)
	ui.PrimaryTheme = tall
	drv.Frames(1)

	look := ui.PrimaryTheme.ListTheme.MinSize.X
	if w, h := list.PreferredSize(); w < look || h < 45 {
		t.Errorf("list prefers %dx%d, less than its look's width %d or its own height 45", w, h, look)
	}
	if w, h := b.PreferredSize(); w < 150 || h < 60 {
		t.Errorf("button prefers %dx%d, less than its own width 150 or its look's height 60", w, h)
	}
	for _, x := range []widget.HasWidget{b, list} {
		if w := x.GetWidget(); w.MinWidth > 150 || w.MinHeight > 45 {
			t.Errorf("%T's MinWidth and MinHeight are %dx%d, its look's in place of its own", x, w.MinWidth, w.MinHeight)
		}
	}

	ui.PrimaryTheme = themes.GetBasicDarkTheme()
	drv.Frames(1)
	if _, h := b.PreferredSize(); h >= 60 {
		t.Errorf("in a look without a MinSize, the button prefers %d high, its last look's", h)
	}
}
