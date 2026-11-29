package widget_test

import (
	"testing"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/themes"
	"github.com/ebitenui/ebitenui/uitest"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/matryer/is"
)

// iconCentered reports whether b's icon sits in the middle of its box,
// within a pixel.
func iconCentered(b *widget.Button) bool {
	d := center(b.IconRect()).Sub(center(b.GetWidget().Rect))
	return abs(d.X) <= 1 && abs(d.Y) <= 1
}

// In a theme whose buttons pad their text, more on one side, a carousel's
// arrows show in the middle of their boxes, and a search bar's clear
// button is a square with its cross in the middle.
func TestIconButtons_IconsCentered(t *testing.T) {
	is := is.New(t)
	c := widget.NewCarousel(widget.CarouselOpts.Pages(newSimpleWidget(100, 50, nil), newSimpleWidget(100, 50, nil)),
		widget.CarouselOpts.WidgetOpts(widget.WidgetOpts.MinSize(320, 240)))
	s := widget.NewSearchBar(widget.SearchBarOpts.WidgetOpts(widget.WidgetOpts.MinSize(200, 30)))
	theme := themes.GetBasicDarkTheme()
	theme.ButtonTheme.TextPadding = &widget.Insets{Left: 30, Right: 4, Top: 5, Bottom: 5}
	root := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout(widget.RowLayoutOpts.Direction(widget.DirectionVertical))))
	root.AddChild(c, s)
	ui := &ebitenui.UI{Container: root, PrimaryTheme: theme}
	drv := uitest.New(t, 640, 480, ui.Update, ui.Draw)
	drv.Frames(1)
	s.TextInput().SetText("Jup") // the clear button shown
	drv.Frames(2)
	is.True(iconCentered(c.PrevButton()))
	is.True(iconCentered(c.NextButton()))
	clearButton := s.ClearButton()
	is.True(clearButton.GetWidget().IsVisible())
	r := clearButton.GetWidget().Rect
	is.Equal(r.Dx(), r.Dy())
	is.True(iconCentered(clearButton))
}

// A button with an icon and no label shows its icon in its middle; given a
// label after, its text takes its room beside the icon.
func TestButton_TextRoomFollowsItsLabel(t *testing.T) {
	is := is.New(t)
	b := widget.NewButton(widget.ButtonOpts.Graphic(&widget.GraphicImage{Idle: ebiten.NewImage(12, 12)}),
		widget.ButtonOpts.WidgetOpts(widget.WidgetOpts.MinSize(80, 30)))
	_, drv := updatedUI(t, b)
	drv.Frames(1)
	is.True(iconCentered(b))
	b.Text().Label = "Go"
	drv.Frames(2)
	is.True(b.Text().GetWidget().IsVisible())
	is.True(!iconCentered(b)) // beside its text now
}

// A carousel's arrows take its theme's look again as the theme switches;
// its dot and arrows drawn once are kept while their look stays.
func TestCarousel_ArrowsFollowTheTheme(t *testing.T) {
	is := is.New(t)
	c := widget.NewCarousel(widget.CarouselOpts.Pages(newSimpleWidget(100, 50, nil), newSimpleWidget(100, 50, nil)),
		widget.CarouselOpts.WidgetOpts(widget.WidgetOpts.MinSize(320, 240)))
	ui, drv := updatedUI(t, c)
	drv.Frames(1)
	dot, arrow := c.Dot(), c.PrevButton().GraphicImage()
	c.Validate() // as on any validation
	is.True(c.Dot() == dot && c.PrevButton().GraphicImage().Idle == arrow.Idle)
	light := themes.GetBasicLightTheme()
	ui.PrimaryTheme = light
	drv.Frames(2)
	is.True(c.PrevButton().ComputedParams().Image.Idle == light.CarouselTheme.ArrowImage.Idle)
	is.True(c.NextButton().ComputedParams().Image.Idle == light.CarouselTheme.ArrowImage.Idle)
	is.True(c.PrevButton().GraphicImage().Idle != arrow.Idle) // in the light theme's color
}
