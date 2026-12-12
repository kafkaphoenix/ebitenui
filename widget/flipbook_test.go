package widget_test

import (
	"testing"

	"github.com/ebitenui/ebitenui/event"
	"github.com/ebitenui/ebitenui/themes"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/matryer/is"
)

func TestFlipBook_SetPage_AlwaysRenderSingleWidget(t *testing.T) {
	is := is.New(t)

	f := newFlipBook(t)

	pages := make([]*control, 0, 3)
	var order []*control

	for range 3 {
		p := newControl()
		p.onRender = func() { order = append(order, p) }
		pages = append(pages, p)
	}

	expectedOrder := []*control{pages[0], pages[1], pages[2], pages[0]}

	for _, p := range expectedOrder {
		f.SetPage(p)
		render(f, t)
	}

	is.Equal([]int{pages[0].renders, pages[1].renders, pages[2].renders}, []int{2, 1, 1})

	is.Equal(order, expectedOrder)
}

func newFlipBook(t *testing.T, opts ...widget.FlipBookOpt) *widget.FlipBook {
	t.Helper()

	f := widget.NewFlipBook(opts...)
	event.ExecuteDeferred()
	render(f, t)
	return f
}

// A flip book's page is validated with the book, in the UI's theme: a list
// combo button on the page shown first takes its input in the first frame,
// and the page's widgets take the theme as it switches.
func TestFlipBook_ValidatesItsPage(t *testing.T) {
	is := is.New(t)

	b := widget.NewButton(widget.ButtonOpts.TextLabel("Go"))
	page := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout()))
	page.AddChild(b, widget.NewListComboButton(widget.ListComboButtonOpts.Entries([]any{"first", "second"}),
		widget.ListComboButtonOpts.EntryLabelFunc(label, label)))
	f := widget.NewFlipBook()
	f.SetPage(page)
	ui, drv := column(t, f)

	light := themes.GetBasicLightTheme()
	ui.PrimaryTheme = light
	drv.Frames(1)
	is.True(b.ComputedParams().Image.Idle == light.ButtonTheme.Image.Idle)
}

// A flip book straight from NewFlipBook, not built yet, holds no widget
// taking the focus or a drop.
func TestFlipBook_FocusersAndDropTargetsBeforeItIsBuilt(t *testing.T) {
	is := is.New(t)
	is.Equal(len(widget.NewFlipBook().GetFocusers()), 0)
	is.Equal(len(widget.NewFlipBook().GetDropTargets()), 0)
}
