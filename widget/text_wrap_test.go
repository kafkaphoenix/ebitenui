package widget_test

import (
	"image"
	"math"
	"testing"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/themes"
	"github.com/ebitenui/ebitenui/uitest"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/matryer/is"
)

// A wrapping text too long for its room wraps where it no longer fits,
// each line within the room, still preferring its whole width; given room
// for it, it is one line again.
func TestText_WrapsToItsRoom(t *testing.T) {
	is := is.New(t)
	txt, _, drv := overflowText(t, longTitle, widget.TextOpts.Overflow(widget.TextOverflowWrap)) // 100 wide
	lines := txt.DrawnLines()
	is.True(len(lines) > 1)
	for _, l := range lines {
		is.True(width(l) <= 100)
	}
	pw, ph := txt.PreferredSize()
	is.Equal(pw, int(math.Ceil(width(longTitle))))

	txt.SetLocation(image.Rect(10, 10, 10+pw, 40))
	drv.Frames(1)
	is.Equal(txt.DrawnLines(), []string{longTitle})
	_, one := txt.PreferredSize()
	is.True(ph >= len(lines)*one-one/2) // it was as tall as its lines
}

// A wrapping text wraps at MaxWidth too, where it is narrower than its
// room.
func TestText_WrapsAtMaxWidthFirst(t *testing.T) {
	is := is.New(t)
	txt, _, _ := overflowText(t, longTitle, widget.TextOpts.Overflow(widget.TextOverflowWrap), widget.TextOpts.MaxWidth(60))
	for _, l := range txt.DrawnLines() {
		is.True(width(l) <= 60)
	}
}

// Stretched in a column, at most 100 pixels wide, a wrapping text longer
// than that is as tall as its lines once laid out again; given the
// column's width, it is one line, and as tall as one.
func TestText_WrapTallensItsPlace(t *testing.T) {
	is := is.New(t)
	txt := widget.NewText(widget.TextOpts.TextLabel(longTitle), widget.TextOpts.Overflow(widget.TextOverflowWrap),
		widget.TextOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.RowLayoutData{Stretch: true, MaxWidth: 100})))
	column := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout(widget.RowLayoutOpts.Direction(widget.DirectionVertical))))
	column.AddChild(txt)
	ui := &ebitenui.UI{Container: column, PrimaryTheme: themes.GetBasicDarkTheme()}
	drv := uitest.New(t, 320, 240, ui.Update, ui.Draw)
	drv.Frames(3)
	is.Equal(txt.GetWidget().Rect.Dx(), 100)
	is.True(len(txt.DrawnLines()) > 1)
	_, ph := txt.PreferredSize()
	is.Equal(txt.GetWidget().Rect.Dy(), ph) // laid out as tall as its lines

	txt.GetWidget().LayoutData = widget.RowLayoutData{Stretch: true}
	column.RequestRelayout()
	drv.Frames(3)
	is.Equal(txt.DrawnLines(), []string{longTitle})
	_, one := txt.PreferredSize()
	is.True(one < ph)
	is.Equal(txt.GetWidget().Rect.Dy(), one)
}

// A text laid out asks for the layout to be done again once as its size
// changes, though its draw measured it first, and not again until laid
// out.
func TestText_RelayoutOnceLaidOut(t *testing.T) {
	is := is.New(t)
	tw := newText(t, "short")
	parent := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout()))
	parent.AddChild(tw)
	parent.Validate()
	parent.SetLocation(image.Rect(0, 0, 300, 100))
	screen := ebiten.NewImage(300, 100)
	parent.Render(screen) // laid out
	relayout := func() bool {
		u := &widget.UpdateObject{}
		parent.Update(u)
		return u.RelayoutRequested
	}
	relayout()
	tw.Label = "a much longer label"
	parent.Render(screen) // drawn, its new size measured
	is.True(relayout())
	is.True(!relayout()) // asked once
}
