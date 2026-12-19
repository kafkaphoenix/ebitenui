package widget_test

import (
	"testing"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"

	"github.com/matryer/is"
)

func TestComboButton_ContentVisible_Click(t *testing.T) {
	is := is.New(t)

	b := newComboButton(t)
	_, drv := column(t, b)

	drv.ClickIn(b.GetWidget().Rect)
	is.True(b.ContentVisible())

	drv.ClickIn(b.GetWidget().Rect)
	is.True(!b.ContentVisible())
}

func newComboButton(t *testing.T, opts ...widget.ComboButtonOpt) *widget.ComboButton {
	t.Helper()

	b := widget.NewComboButton(append([]widget.ComboButtonOpt{
		widget.ComboButtonOpts.ButtonOpts(widget.ButtonOpts.Image(&widget.ButtonImage{
			Idle:    newNineSliceEmpty(t),
			Pressed: newNineSliceEmpty(t),
		})),
		widget.ComboButtonOpts.Content(newButton(t)),
	}, opts...)...) // opts over the defaults
	b.GetWidget().Queue().Run()
	render(b, t)
	return b
}

// An open combo button's content draws after the rest of its UI, on top,
// in that UI's draw only; a combo button in no UI draws it at once.
func TestComboButton_ContentDrawsOnTopInItsUI(t *testing.T) {
	is := is.New(t)
	content := newRecordingWidget(nil)
	b := widget.NewComboButton(
		widget.ComboButtonOpts.ButtonOpts(widget.ButtonOpts.Image(&widget.ButtonImage{Idle: newNineSliceEmpty(t), Pressed: newNineSliceEmpty(t)})),
		widget.ComboButtonOpts.Content(content),
	)
	b.SetContentVisible(true)
	content.drawnOn = nil
	render(b, t)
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

// A combo button's label set with SetLabel after the UI's update is laid
// out for its size as that frame draws.
func TestComboButton_SetLabelLaidOutInItsFrame(t *testing.T) {
	is := is.New(t)
	b := widget.NewComboButton(widget.ComboButtonOpts.ButtonOpts(widget.ButtonOpts.TextLabel("Filters")),
		widget.ComboButtonOpts.Content(widget.NewContainer()))
	ui, _ := column(t, b)
	_, change := changer(t, ui)
	change(func() { b.SetLabel("Filters for the bodies shown") })
	w, _ := b.PreferredSize()
	is.Equal(b.GetWidget().Rect.Dx(), w)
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
	b := newComboButton(t, widget.ComboButtonOpts.Content(tall), widget.ComboButtonOpts.MaxContentHeight(90))
	b.SetContentVisible(true)
	render(b, t)
	is.Equal(tall.GetWidget().Rect.Dy(), 90)

	bare := newComboButton(t, widget.ComboButtonOpts.Content(bareContent{widget.NewWidget()}))
	bare.SetContentVisible(true)
	render(bare, t)
}
