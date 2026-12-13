package event

import "slices"

// Event encapsulates an arbitrary event that event handlers may be interested in.
type Event struct {
	idCounter uint32
	fired     uint32 // the firings queued so far: a handler added after one isn't called by it
	handlers  []handler
}

// A HandlerFunc is a function that receives and handles an event. When firing an event using
// Event.Fire, arbitrary event arguments may be passed that are in turn passed on to the handler function.
type HandlerFunc func(args any)

// RemoveHandlerFunc is a function that removes a handler from an event.
type RemoveHandlerFunc func()

type handler struct {
	id    uint32
	since uint32 // the event's firings queued as it was added: those after call it
	h     HandlerFunc
}

// WrapHandler accepts a function of one argument and converts it into a HandlerFunc.
// Use this function when passing adding a new handler to an event object, such as
// button.ClickedEvent.AddHandler(WrapHandler(func (args *widget.ButtonClickedEventArgs){ ... })).
func WrapHandler[T any](f func(T)) HandlerFunc {
	return func(args any) {
		if arg, ok := args.(T); ok {
			f(arg)
		}
	}
}

// AddHandler registers event handler h with e. It returns a function to remove h from e if desired.
// h is called by the firings queued after it is added: not by one queued before, nor by the one
// that calls AddHandler from a handler. Removed, it is called by none still to run.
func (e *Event) AddHandler(h HandlerFunc) RemoveHandlerFunc {
	// Small enough to inline, so a caller that drops what it returns
	// allocates no function to remove h.
	id := e.add(h)
	return func() {
		e.removeHandler(id)
	}
}

// add adds h and returns its id.
func (e *Event) add(h HandlerFunc) uint32 {
	e.idCounter++
	id := e.idCounter
	// A firing going through the handlers goes through as many as it began with.
	e.handlers = append(e.handlers, handler{id: id, since: e.fired, h: h})
	return id
}

// removeHandler removes the handler id. The handlers left go to a new
// array, as a firing may be going through the old one, each handler there
// called once; the old one, and what the handler removed holds, go.
func (e *Event) removeHandler(id uint32) {
	for i := range e.handlers {
		if e.handlers[i].id == id {
			e.handlers = slices.Concat(e.handlers[:i], e.handlers[i+1:])
			return
		}
	}
}

// Fire fires an event to all registered handlers. Arbitrary event arguments may be passed
// which are in turn passed on to event handlers.
//
// Events are not fired directly, but are put into q, which its owner runs:
// a UI's at the end of its update. A widget fires into its UI's queue
// (widget.Widget.Queue). An event without handlers puts nothing in q: no
// handler added later would be called by it.
func (e *Event) Fire(q *Queue, args any) {
	if len(e.handlers) == 0 {
		return
	}
	e.fired++
	q.add(firing{event: e, args: args, seq: e.fired})
}

// FireNew fires e into q with a new *T holding args, as e.Fire(q, &args)
// would, the *T made only when e has handlers: a firing nobody listens to
// allocates nothing.
func FireNew[T any](e *Event, q *Queue, args T) {
	if len(e.handlers) == 0 {
		return
	}
	p := new(T)
	*p = args
	e.Fire(q, p)
}

// handle calls the handlers added before the firing seq was queued: seq
// is past since by less than half the count's range, as it wraps; the
// firings waiting in a queue are far fewer.
func (e *Event) handle(args any, seq uint32) {
	for _, h := range e.handlers {
		if after := seq - h.since; after != 0 && after < 1<<31 {
			h.h(args)
		}
	}
}

// AddEventHandlerOneShot registers event handler h with e. When e fires an event, h is removed from e immediately.
func AddEventHandlerOneShot(e *Event, h HandlerFunc) {
	var r RemoveHandlerFunc
	rh := func(args any) {
		r()
		h(args)
	}
	r = e.AddHandler(rh)
}
