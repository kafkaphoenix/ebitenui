package widget

import (
	"github.com/ebitenui/ebitenui/event"
)

// CheckState is the state of a checkbox or a toggle button: unchecked,
// checked, or greyed, between them, for a tri-state checkbox.
type CheckState int

const (
	// Unchecked is not checked.
	Unchecked = CheckState(iota)
	// Checked is checked.
	Checked
	// Greyed is neither checked nor unchecked: a tri-state checkbox's third
	// state.
	Greyed
)

// RadioGroupElement is a radio group's element: a checkbox, or a button,
// which the group makes a toggle button.
type RadioGroupElement interface {
	SetState(state CheckState)
	getStateChangedEvent() *event.Event
}

// RadioGroup keeps one of its elements checked, its active one, the others
// unchecked: checking one makes it active.
type RadioGroup struct {
	ChangedEvent *event.Event

	elements  []RadioGroupElement
	active    RadioGroupElement
	initial   RadioGroupElement
	listen    bool
	doneEvent *event.Event
}

// RadioGroupOpt is an option of NewRadioGroup: it configures the radio
// group.
type RadioGroupOpt func(r *RadioGroup)

// RadioGroupOptions is the type of RadioGroupOpts, whose methods are the
// options of NewRadioGroup.
type RadioGroupOptions struct {
}

// RadioGroupChangedEventArgs are the arguments of a radio group's
// ChangedEvent: the element now active.
type RadioGroupChangedEventArgs struct {
	Active RadioGroupElement
}

// RadioGroupChangedHandlerFunc is a function told of a radio group's active
// element changed (RadioGroupOpts.ChangedHandler).
type RadioGroupChangedHandlerFunc func(args *RadioGroupChangedEventArgs)

// RadioGroupOpts holds the options of NewRadioGroup.
var RadioGroupOpts RadioGroupOptions

// NewRadioGroup makes a radio group with the given options, its first
// element active, or InitialElement's, checked and not told of.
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

// Elements sets the group's elements, making its buttons toggle buttons.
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

// ChangedHandler sets a function told of the active element changed
// (ChangedEvent).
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

// Active returns the active element.
func (r *RadioGroup) Active() RadioGroupElement {
	return r.active
}

// SetActive makes a the active element, checked, and the others unchecked,
// telling of a change (ChangedEvent).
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
