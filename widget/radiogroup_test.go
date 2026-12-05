package widget_test

import (
	"testing"

	"github.com/ebitenui/ebitenui/event"
	"github.com/ebitenui/ebitenui/uitest"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/matryer/is"
)

func TestRadioGroup_Active_Initial(t *testing.T) {
	is := is.New(t)

	cbs := make([]*widget.Checkbox, 0, 3)
	for range 3 {
		c := newCheckbox(t)
		cbs = append(cbs, c)
	}

	var eventArgs *widget.RadioGroupChangedEventArgs

	r := newRadioGroup(t, cbs, widget.RadioGroupOpts.ChangedHandler(func(args *widget.RadioGroupChangedEventArgs) {
		eventArgs = args
	}))

	is.Equal(r.Active(), cbs[0])
	is.Equal(eventArgs.Active, cbs[0])
	is.Equal(cbs[0].State(), widget.Checked)
}

// The game setting a member active, or a click on it, makes it the active
// one, checked and the others not, and tells of it once.
func TestRadioGroup_Activate(t *testing.T) {
	for name, activate := range map[string]func(drv *uitest.Driver, r *widget.RadioGroup, c *widget.Checkbox){
		"by the game": func(_ *uitest.Driver, r *widget.RadioGroup, c *widget.Checkbox) {
			r.SetActive(c)
			event.ExecuteDeferred()
		},
		"by a click": func(drv *uitest.Driver, _ *widget.RadioGroup, c *widget.Checkbox) { drv.ClickIn(c.GetWidget().Rect) },
	} {
		t.Run(name, func(t *testing.T) {
			is := is.New(t)

			cbs := []*widget.Checkbox{newCheckbox(t), newCheckbox(t), newCheckbox(t)}
			r := newRadioGroup(t, cbs)
			var told []widget.RadioGroupElement
			r.ChangedEvent.AddHandler(func(args any) { told = append(told, args.(*widget.RadioGroupChangedEventArgs).Active) })
			_, drv := column(t, cbs[0], cbs[1], cbs[2])
			told = nil

			activate(drv, r, cbs[1])

			is.True(r.Active() == cbs[1])
			is.True(len(told) == 1 && told[0] == cbs[1])
			is.Equal([]widget.CheckState{cbs[0].State(), cbs[1].State(), cbs[2].State()}, []widget.CheckState{widget.Unchecked, widget.Checked, widget.Unchecked})
		})
	}
}

func newRadioGroup(t *testing.T, cbs []*widget.Checkbox, opts ...widget.RadioGroupOpt) *widget.RadioGroup {
	t.Helper()

	elements := make([]widget.RadioGroupElement, 0, len(cbs))

	for _, cb := range cbs {
		elements = append(elements, cb)
	}
	r := widget.NewRadioGroup(append(opts, widget.RadioGroupOpts.Elements(elements...))...)
	event.ExecuteDeferred()
	for _, c := range cbs {
		render(c, t)
	}
	return r
}
