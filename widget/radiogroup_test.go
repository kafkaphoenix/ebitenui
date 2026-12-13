package widget_test

import (
	"testing"

	"github.com/ebitenui/ebitenui/event"
	"github.com/ebitenui/ebitenui/uitest"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/matryer/is"
)

// A radio group has its initial member active, checked, as soon as it is
// made, the first one unless InitialElement chose another, and tells
// nothing of it.
func TestRadioGroup_Active_Initial(t *testing.T) {
	for name, tc := range map[string]struct {
		opts   func(cbs []*widget.Checkbox) []widget.RadioGroupOpt
		active int
	}{
		"the first": {func([]*widget.Checkbox) []widget.RadioGroupOpt { return nil }, 0},
		"chosen": {func(cbs []*widget.Checkbox) []widget.RadioGroupOpt {
			return []widget.RadioGroupOpt{widget.RadioGroupOpts.InitialElement(cbs[2])}
		}, 2},
	} {
		t.Run(name, func(t *testing.T) {
			is := is.New(t)
			cbs := []*widget.Checkbox{newCheckbox(t), newCheckbox(t), newCheckbox(t)}
			told := 0
			r := widget.NewRadioGroup(append(tc.opts(cbs), widget.RadioGroupOpts.Elements(cbs[0], cbs[1], cbs[2]),
				widget.RadioGroupOpts.ChangedHandler(func(*widget.RadioGroupChangedEventArgs) { told++ }))...)

			is.True(r.Active() == cbs[tc.active])
			is.Equal(cbs[tc.active].State(), widget.Checked)
			for _, c := range cbs {
				c.GetWidget().Queue().Run()
			}
			is.Equal(told, 0)
		})
	}
}

// The game setting a member active, or a click on it, makes it the active
// one, checked and the others not, and tells of it once; set active again,
// it tells nothing.
func TestRadioGroup_Activate(t *testing.T) {
	for name, activate := range map[string]func(drv *uitest.Driver, r *widget.RadioGroup, c *widget.Checkbox){
		"by the game": func(_ *uitest.Driver, r *widget.RadioGroup, c *widget.Checkbox) {
			r.SetActive(c)
			c.GetWidget().Queue().Run() // the UI's, as the column's
		},
		"by a click": func(drv *uitest.Driver, _ *widget.RadioGroup, c *widget.Checkbox) { drv.ClickIn(c.GetWidget().Rect) },
	} {
		t.Run(name, func(t *testing.T) {
			is := is.New(t)

			cbs := []*widget.Checkbox{newCheckbox(t), newCheckbox(t), newCheckbox(t)}
			r := newRadioGroup(t, cbs)
			var told []widget.RadioGroupElement
			r.ChangedEvent.AddHandler(event.WrapHandler(func(a *widget.RadioGroupChangedEventArgs) { told = append(told, a.Active) }))
			_, drv := column(t, cbs[0], cbs[1], cbs[2])
			is.Equal(len(told), 0) // laid out: nothing to tell

			activate(drv, r, cbs[1])

			is.True(r.Active() == cbs[1])
			is.True(len(told) == 1 && told[0] == cbs[1])
			is.Equal([]widget.CheckState{cbs[0].State(), cbs[1].State(), cbs[2].State()}, []widget.CheckState{widget.Unchecked, widget.Checked, widget.Unchecked})

			r.SetActive(cbs[1])
			drv.Frames(1)
			is.Equal(len(told), 1)
		})
	}
}

// A click on the active member, which unchecks a checkbox, leaves it the
// active one, checked again, and tells nothing.
func TestRadioGroup_ClickOnTheActive(t *testing.T) {
	is := is.New(t)
	cbs := []*widget.Checkbox{newCheckbox(t), newCheckbox(t), newCheckbox(t)}
	r := newRadioGroup(t, cbs)
	told := 0
	r.ChangedEvent.AddHandler(func(any) { told++ })
	_, drv := column(t, cbs[0], cbs[1], cbs[2])
	drv.ClickIn(cbs[0].GetWidget().Rect)
	drv.Frames(1)
	is.True(r.Active() == cbs[0])
	is.Equal([]widget.CheckState{cbs[0].State(), cbs[1].State(), cbs[2].State()}, []widget.CheckState{widget.Checked, widget.Unchecked, widget.Unchecked})
	is.Equal(told, 0)
}

func newRadioGroup(t *testing.T, cbs []*widget.Checkbox, opts ...widget.RadioGroupOpt) *widget.RadioGroup {
	t.Helper()

	elements := make([]widget.RadioGroupElement, 0, len(cbs))

	for _, cb := range cbs {
		elements = append(elements, cb)
	}
	r := widget.NewRadioGroup(append(opts, widget.RadioGroupOpts.Elements(elements...))...)
	for _, c := range cbs {
		render(c, t)
	}
	return r
}
