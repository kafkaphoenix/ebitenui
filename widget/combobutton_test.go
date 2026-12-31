package widget_test

import (
	"image"
	"testing"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/uitest"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"

	"github.com/matryer/is"
)

// A click on a combo button of each kind opens its content and another
// closes it, as the game opens and closes it: a combo button, a select
// combo button and a list combo button.
func TestComboButtons_OpenAndClose(t *testing.T) {
	type combo interface {
		widget.PreferredSizeLocateableWidget
		ContentVisible() bool
		SetContentVisible(visible bool)
	}
	for _, kind := range []struct {
		name string
		make func(t *testing.T) (c combo, button *widget.Widget)
	}{
		{"a combo button", func(*testing.T) (combo, *widget.Widget) {
			b := newComboButton()
			return b, b.GetWidget()
		}},
		{"a select combo button", func(t *testing.T) (combo, *widget.Widget) {
			b := newSelectComboButton(t)
			return b, b.GetWidget()
		}},
		{"a list combo button", func(t *testing.T) (combo, *widget.Widget) {
			l := newListComboButton(t, widget.ListComboButtonOpts.Entries([]any{"first", "second", "third"}),
				widget.ListComboButtonOpts.EntryLabelFunc(label, label))
			return l, l.Button().GetWidget()
		}},
	} {
		for way, toggle := range map[string]func(drv *uitest.Driver, c combo, button *widget.Widget){
			"by a click":  func(drv *uitest.Driver, _ combo, button *widget.Widget) { drv.ClickIn(button.Rect) },
			"by the game": func(_ *uitest.Driver, c combo, _ *widget.Widget) { c.SetContentVisible(!c.ContentVisible()) },
		} {
			t.Run(kind.name+", "+way, func(t *testing.T) {
				is := is.New(t)
				c, button := kind.make(t)
				_, drv := column(t, c)
				toggle(drv, c, button)
				is.True(c.ContentVisible())
				toggle(drv, c, button)
				is.True(!c.ContentVisible())
			})
		}
	}
}

func newComboButton(opts ...widget.ComboButtonOpt) *widget.ComboButton {
	b := widget.NewComboButton(append([]widget.ComboButtonOpt{
		widget.ComboButtonOpts.ButtonOpts(widget.ButtonOpts.Image(&widget.ButtonImage{
			Idle:    newNineSliceEmpty(),
			Pressed: newNineSliceEmpty(),
		})),
		widget.ComboButtonOpts.Content(newButton()),
	}, opts...)...) // opts over the defaults
	b.GetWidget().Queue().Run()
	render(b)
	return b
}

// An open combo button's content draws after the rest of its UI, on top,
// in that UI's draw only; a combo button in no UI draws it at once.
func TestComboButton_ContentDrawsOnTopInItsUI(t *testing.T) {
	is := is.New(t)
	content := newRecordingWidget(nil)
	b := widget.NewComboButton(
		widget.ComboButtonOpts.ButtonOpts(widget.ButtonOpts.Image(&widget.ButtonImage{Idle: newNineSliceEmpty(), Pressed: newNineSliceEmpty()})),
		widget.ComboButtonOpts.Content(content),
	)
	b.SetContentVisible(true)
	content.drawnOn = nil
	render(b)
	is.True(content.drawnOn != nil) // in no UI: at once

	var order []string
	content.drew = func() { order = append(order, "content") }
	after := newRecordingWidget(func() { order = append(order, "after") })
	a := &ebitenui.UI{Container: widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout()))}
	a.Container.AddChild(b, after)
	other := &ebitenui.UI{Container: widget.NewContainer()}
	screen := ebiten.NewImage(200, 200)
	a.Update()
	content.drawnOn = nil
	a.Draw(screen)
	is.True(content.drawnOn == screen)            // in its UI's draw
	is.Equal(order, []string{"after", "content"}) // on top: after the widget drawn after the button
	order = nil
	a.Update()
	a.Draw(screen)
	is.Equal(order, []string{"after", "content"}) // once a frame
	content.drawnOn = nil
	other.Update()
	other.Draw(screen)
	is.True(content.drawnOn == nil) // not in another UI's draw
}

// A combo button's content fits its look to its place in the frame it
// opens, and in the frame it changes: a paged list draws its first page and
// the bar under it, not every entry a frame before.
func TestComboButton_ContentFitsAsItOpens(t *testing.T) {
	is := is.New(t)
	var (
		l     *widget.List
		drawn []any
		bar   bool // the bar shown, as the entries drew
	)
	l = widget.NewList(widget.ListOpts.Entries(ints(10)), widget.ListOpts.EntryTextPadding(&widget.Insets{}),
		widget.ListOpts.Pages(), seenEntries(func(e any) {
			drawn, bar = append(drawn, e), l.PageBar().GetWidget().IsVisible()
		}))
	c := widget.NewComboButton(widget.ComboButtonOpts.ButtonOpts(widget.ButtonOpts.WidgetOpts(widget.Opts.MinSize(100, 20))),
		widget.ComboButtonOpts.Content(l), widget.ComboButtonOpts.MaxContentHeight(140))
	_, drv := column(t, c)

	c.SetContentVisible(true)
	drv.Frames(1)
	is.True(bar)
	is.Equal(drawn, l.ShownEntries()) // its first page
	is.True(len(drawn) < 10)

	drawn = nil
	l.SetEntries(ints(2)) // they fit
	drv.Frames(1)
	is.True(!bar)
	is.Equal(drawn, ints(2))
}

// UI.Layout places the open content of a combo button of each kind under
// its button, where Draw puts it.
func TestComboButtons_LayoutPlacesTheOpenContent(t *testing.T) {
	is := is.New(t)
	own, picks := newComboButton(), newSelectComboButton(t)
	list := newListComboButton(t, widget.ListComboButtonOpts.Entries([]any{"first", "second"}),
		widget.ListComboButtonOpts.EntryLabelFunc(label, label))
	ui, drv := column(t, own, picks, list)
	own.SetContentVisible(true)
	picks.SetContentVisible(true)
	list.SetContentVisible(true)

	ui.Layout(640, 480)
	combos := []*widget.ComboButton{own, picks.Button(), list.Button().Button()}
	laidOut := make([]image.Rectangle, len(combos))
	for i, c := range combos {
		laidOut[i] = c.Content().GetWidget().Rect
		is.True(!laidOut[i].Empty() && laidOut[i].Min.Y >= c.GetWidget().Rect.Max.Y)
	}
	drv.Frames(1)
	for i, c := range combos {
		is.Equal(c.Content().GetWidget().Rect, laidOut[i])
	}
}

// An open combo button's content is in its UI: drawn in the UI's theme,
// clicked through the UI's input.
func TestComboButton_ContentInItsUI(t *testing.T) {
	is := is.New(t)

	var told []widget.CheckState
	c := widget.NewCheckbox(widget.CheckboxOpts.TextLabel("In stock"),
		widget.CheckboxOpts.StateChangedHandler(func(args *widget.CheckboxChangedEventArgs) { told = append(told, args.State) }))
	b := widget.NewComboButton(widget.ComboButtonOpts.ButtonOpts(widget.ButtonOpts.TextLabel("Filters")),
		widget.ComboButtonOpts.Content(c))
	_, drv := column(t, b)

	drv.ClickIn(b.GetWidget().Rect)
	is.True(b.ContentVisible())
	drv.ClickIn(c.GetWidget().Rect)

	is.Equal(c.State(), widget.Checked)
	is.Equal(told, []widget.CheckState{widget.Checked})
	is.True(b.ContentVisible()) // a click in the content leaves it open
}

// bareContent is a combo button's content that is only a widget: nothing
// to place or draw.
type bareContent struct{ w *widget.Widget }

func (b bareContent) GetWidget() *widget.Widget { return b.w }

// An open combo button's content is no taller than MaxContentHeight; a
// content with nothing to place or draw opens and draws nothing.
func TestComboButton_ContentHeightAndBareContent(t *testing.T) {
	is := is.New(t)
	tall := widget.NewContainer(widget.ContainerOpts.WidgetOpts(widget.Opts.MinSize(80, 300)))
	b := newComboButton(widget.ComboButtonOpts.Content(tall), widget.ComboButtonOpts.MaxContentHeight(90))
	b.SetContentVisible(true)
	render(b)
	is.Equal(tall.GetWidget().Rect.Dy(), 90)

	bare := newComboButton(widget.ComboButtonOpts.Content(bareContent{widget.NewWidget()}))
	bare.SetContentVisible(true)
	render(bare)
}
