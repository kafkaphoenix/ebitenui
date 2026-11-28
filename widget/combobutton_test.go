package widget_test

import (
	"testing"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"

	"github.com/ebitenui/ebitenui/event"
	"github.com/matryer/is"
)

func TestComboButton_ContentVisible_Click(t *testing.T) {
	is := is.New(t)

	b := newComboButton(t)

	leftMouseButtonClick(b, t)
	is.True(b.ContentVisible)

	leftMouseButtonClick(b, t)
	is.True(!b.ContentVisible)
}

func newComboButton(t *testing.T, opts ...widget.ComboButtonOpt) *widget.ComboButton {
	t.Helper()

	b := widget.NewComboButton(append(opts, []widget.ComboButtonOpt{
		widget.ComboButtonOpts.ButtonOpts(widget.ButtonOpts.Image(&widget.ButtonImage{
			Idle:    newNineSliceEmpty(t),
			Pressed: newNineSliceEmpty(t),
		})),
		widget.ComboButtonOpts.Content(newButton(t)),
	}...)...)
	event.ExecuteDeferred()
	render(b, t)
	return b
}

// An open combo button's content draws after the rest of its UI, on top,
// in that UI's draw only; a combo button in no UI draws it at once.
func TestComboButton_ContentDrawsOnTopInItsUI(t *testing.T) {
	is := is.New(t)
	content := &recordingWidget{widget: widget.NewWidget()}
	b := widget.NewComboButton(
		widget.ComboButtonOpts.ButtonOpts(widget.ButtonOpts.Image(&widget.ButtonImage{Idle: newNineSliceEmpty(t), Pressed: newNineSliceEmpty(t)})),
		widget.ComboButtonOpts.Content(content),
	)
	b.ContentVisible = true
	content.drawnOn = nil
	render(b, t)
	is.True(content.drawnOn != nil) // in no UI: at once

	var order []string
	content.drew = func() { order = append(order, "content") }
	after := &recordingWidget{widget: widget.NewWidget(), drew: func() { order = append(order, "after") }}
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
