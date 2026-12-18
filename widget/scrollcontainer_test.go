package widget_test

import (
	img "image"
	"testing"

	"github.com/ebitenui/ebitenui/widget"

	"github.com/matryer/is"
)

// ScrollVisible brings a row to the top, the middle or the bottom of the
// view, and stops at the content's end.
func TestScrollContainer_ScrollVisible(t *testing.T) {
	is := is.New(t)

	content := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout(widget.RowLayoutOpts.Direction(widget.DirectionVertical))))
	rows := make([]*simpleWidget, 0, 10)
	for range 10 {
		r := newSimpleWidget(50, 20, nil)
		rows = append(rows, r)
		content.AddChild(r)
	}
	ns := newNineSliceEmpty(t)
	s := widget.NewScrollContainer(widget.ScrollContainerOpts.Content(content), widget.ScrollContainerOpts.Image(&widget.ScrollContainerImage{Idle: ns, Mask: ns}))
	s.SetLocation(img.Rect(0, 0, 50, 50)) // a view of 2.5 rows over 10
	render(s, t)

	for _, c := range []struct {
		row    int
		p      float64
		wantAt int // the row's top, from the view's
	}{
		{5, 0, 0},
		{5, 0.5, 15},
		{5, 1, 30},
		{9, 0, 30}, // the content's end stops it
	} {
		s.ScrollVisible(rows[c.row], c.p)
		is.True(s.ScrollTop >= 0 && s.ScrollTop <= 1) // a fraction of the scroll
		render(s, t)
		is.Equal(rows[c.row].GetWidget().Rect.Min.Y, c.wantAt) // where the row shows
	}

	s.ScrollVisible(rows[0], 0)
	render(s, t)
	outside := newSimpleWidget(50, 20, nil)
	outside.SetLocation(img.Rect(0, 120, 50, 140))
	s.ScrollVisible(outside, 0) // not in the content
	is.Equal(s.ScrollTop, 0.0)
}

// A row added to the content and scrolled to before the next draw shows
// where it was asked to: the content laid out for it first.
func TestScrollContainer_ScrollVisibleAfterAChange(t *testing.T) {
	is := is.New(t)

	content := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout(widget.RowLayoutOpts.Direction(widget.DirectionVertical))))
	for range 10 {
		content.AddChild(newSimpleWidget(50, 20, nil))
	}
	ns := newNineSliceEmpty(t)
	s := widget.NewScrollContainer(widget.ScrollContainerOpts.Content(content), widget.ScrollContainerOpts.Image(&widget.ScrollContainerImage{Idle: ns, Mask: ns}))
	s.SetLocation(img.Rect(0, 0, 50, 50))
	render(s, t)

	added := newSimpleWidget(50, 20, nil)
	content.AddChild(added)
	s.ScrollVisible(added, 1)
	render(s, t)
	is.Equal(added.GetWidget().Rect.Max.Y, 50) // at the view's bottom
}

// Without images of its own, a scroll container takes its theme's list
// scroll images and follows the theme; given images, it keeps them (with
// neither, see TestWidgets_NameTheMissingPart). Validated before anything
// else is asked of it, it holds its content.
func TestScrollContainer_ThemeImages(t *testing.T) {
	is := is.New(t)

	ns := newNineSliceEmpty(t)
	dark := &widget.Theme{ListTheme: &widget.ListParams{ScrollContainerImage: &widget.ScrollContainerImage{Idle: ns, Mask: ns}}}
	light := &widget.Theme{ListTheme: &widget.ListParams{ScrollContainerImage: &widget.ScrollContainerImage{Idle: ns, Mask: ns}}}
	images := func(s *widget.ScrollContainer, theme *widget.Theme) *widget.ScrollContainerImage {
		s.GetWidget().SetTheme(theme)
		s.Validate()
		return s.Image()
	}

	s := widget.NewScrollContainer(widget.ScrollContainerOpts.Content(widget.NewContainer()))
	is.True(images(s, dark) == dark.ListTheme.ScrollContainerImage)
	is.True(images(s, light) == light.ListTheme.ScrollContainerImage)

	own := &widget.ScrollContainerImage{Idle: ns, Mask: ns}
	s = widget.NewScrollContainer(widget.ScrollContainerOpts.Content(widget.NewContainer()), widget.ScrollContainerOpts.Image(own))
	is.True(images(s, dark) == own)

	content := widget.NewContainer()
	first := widget.NewScrollContainer(widget.ScrollContainerOpts.Content(content), widget.ScrollContainerOpts.Image(own))
	first.Validate()
	is.True(content.GetWidget().Parent() == first.GetWidget())
}

// Validated again, as on a theme change, a scroll container still forwards
// each event of its content once.
func TestScrollContainer_ForwardsEventsOnce(t *testing.T) {
	is := is.New(t)

	ns := newNineSliceEmpty(t)
	content := widget.NewContainer()
	s := widget.NewScrollContainer(widget.ScrollContainerOpts.Content(content), widget.ScrollContainerOpts.Image(&widget.ScrollContainerImage{Idle: ns, Mask: ns}))
	forwarded := 0
	s.GetWidget().ToolTipEvent.AddHandler(func(any) { forwarded++ })
	for range 3 {
		s.Validate()
	}
	content.GetWidget().FireToolTipEvent(nil, true)
	content.GetWidget().Queue().Run()
	is.Equal(forwarded, 1)
}

// Content that fits the view sits at its start whatever the scroll says.
func TestScrollContainer_FittingContentAtItsStart(t *testing.T) {
	content := widget.NewContainer(widget.ContainerOpts.WidgetOpts(widget.Opts.MinSize(50, 50)))
	sc := widget.NewScrollContainer(widget.ScrollContainerOpts.Content(content),
		widget.ScrollContainerOpts.Image(emptyView(t)))
	sc.SetLocation(img.Rect(0, 0, 200, 150))
	sc.ScrollTop, sc.ScrollLeft = 0.5, 0.5
	render(sc, t)
	if got := content.GetWidget().Rect.Min; got != img.Pt(0, 0) {
		t.Errorf("fitting content is at %v, want the view's start", got)
	}
}
