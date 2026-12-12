package widget

import (
	"github.com/ebitenui/ebitenui/event"
)

type CheckState int

const (
	Unchecked = CheckState(iota)
	Checked
	Greyed
)

type RadioGroupElement interface {
	SetState(state CheckState)
	getStateChangedEvent() *event.Event
}

type RadioGroup struct {
	ChangedEvent *event.Event

	elements  []RadioGroupElement
	active    RadioGroupElement
	initial   RadioGroupElement
	listen    bool
	doneEvent *event.Event
}

type RadioGroupOpt func(r *RadioGroup)

type RadioGroupOptions struct {
}

type RadioGroupChangedEventArgs struct {
	Active RadioGroupElement
}

type RadioGroupChangedHandlerFunc func(args *RadioGroupChangedEventArgs)

var RadioGroupOpts RadioGroupOptions

func NewRadioGroup(opts ...RadioGroupOpt) *RadioGroup {
	r := &RadioGroup{
		ChangedEvent: &event.Event{},

		listen:    true,
		doneEvent: &event.Event{},
	}

	for _, o := range opts {
		o(r)
	}

	r.create()
	return r
}

func (o RadioGroupOptions) Elements(e ...RadioGroupElement) RadioGroupOpt {
	return func(r *RadioGroup) {
		for idx := range e {
			if eletype, ok := e[idx].(*Button); ok {
				eletype.ToggleMode = true
			}
		}
		r.elements = e
	}
}

func (o RadioGroupOptions) ChangedHandler(f RadioGroupChangedHandlerFunc) RadioGroupOpt {
	return func(r *RadioGroup) {
		r.ChangedEvent.AddHandler(event.WrapHandler(f))
	}
}

// InitialElement makes e the active element as the group is made, checked
// and untold; else the first element is.
func (o RadioGroupOptions) InitialElement(e RadioGroupElement) RadioGroupOpt {
	return func(r *RadioGroup) {
		r.initial = e
	}
}

func (r *RadioGroup) Active() RadioGroupElement {
	return r.active
}

func (r *RadioGroup) SetActive(a RadioGroupElement) {
	oldActive := r.active
	r.check(a)
	if a != oldActive {
		r.ChangedEvent.Fire(&RadioGroupChangedEventArgs{
			Active: a,
		})
	}
}

// check makes a the active element, checked, and the others unchecked,
// untold.
func (r *RadioGroup) check(a RadioGroupElement) {
	r.listen = false
	for _, c := range r.elements {
		if c == a {
			r.active = c

			// ignore unchecking and reset to checked
			c.SetState(Checked)
		} else {
			c.SetState(Unchecked)
		}
	}

	// SetState() fires deferred events, so we need something *after* those to tell us we should listen again
	event.AddEventHandlerOneShot(r.doneEvent, func(_ any) {
		r.listen = true
	})
	r.doneEvent.Fire(nil)
}

func (r *RadioGroup) create() {
	for _, c := range r.elements {
		c.getStateChangedEvent().AddHandler(func(args any) {
			if !r.listen {
				return
			}
			switch args := args.(type) {
			case *CheckboxChangedEventArgs:
				r.SetActive(args.Active)
			case *ButtonChangedEventArgs:
				r.SetActive(args.Button)
			}
		})
	}

	if r.initial != nil { // the first element active: checked, not told
		r.check(r.initial)
	} else if len(r.elements) > 0 {
		r.check(r.elements[0])
	}
}
