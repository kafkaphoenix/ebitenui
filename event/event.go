package event

import "slices"

// Event tells its handlers of what happens, with arguments of type T. Its
// zero value has no handlers; it is not to be copied once it has.
type Event[T any] struct {
	idCounter uint32
	fired     uint32 // the firings queued so far: a handler added after one isn't called by it
	handlers  []handler[T]
}

// RemoveHandlerFunc is a function that removes a handler from an event.
type RemoveHandlerFunc func()

type handler[T any] struct {
	id    uint32
	since uint32 // the event's firings queued as it was added: those after call it
	h     func(args *T)
}

// AddHandler registers event handler h with e. It returns a function to remove h from e if desired.
// h is called by the firings queued after it is added: not by one queued before, nor by the one
// that calls AddHandler from a handler. Removed, it is called by none still to run.
func (e *Event[T]) AddHandler(h func(args *T)) RemoveHandlerFunc {
	// Small enough to inline, so a caller that drops what it returns
	// allocates no function to remove h.
	id := e.add(h)
	return func() {
		e.removeHandler(id)
	}
}

// add adds h and returns its id.
func (e *Event[T]) add(h func(args *T)) uint32 {
	e.idCounter++
	id := e.idCounter
	// A firing going through the handlers goes through as many as it began with.
	e.handlers = append(e.handlers, handler[T]{id: id, since: e.fired, h: h})
	return id
}

// removeHandler removes the handler id. The handlers left go to a new
// array, as a firing may be going through the old one, each handler there
// called once; the old one, and what the handler removed holds, go.
func (e *Event[T]) removeHandler(id uint32) {
	for i := range e.handlers {
		if e.handlers[i].id == id {
			e.handlers = slices.Concat(e.handlers[:i], e.handlers[i+1:])
			return
		}
	}
}

// Fire tells the handlers registered of args, a copy of them which they
// share, made only when there is one: a firing nobody listens to allocates
// nothing.
//
// The handlers are not called at once: the firing goes into q, which its
// owner runs, a UI at the end of its update. A widget fires into its UI's
// queue (widget.Widget.Queue). An event without handlers puts nothing in q:
// no handler added later would be called by it.
func (e *Event[T]) Fire(q *Queue, args T) {
	if len(e.handlers) == 0 {
		return
	}
	p := new(T)
	*p = args
	e.fired++
	q.add(firing{event: e, args: p, seq: e.fired})
}

// handle calls the handlers added before the firing seq was queued: seq
// is past since by less than half the count's range, as it wraps; the
// firings waiting in a queue are far fewer.
func (e *Event[T]) handle(args any, seq uint32) {
	arg, ok := args.(*T)
	if !ok { // Fire queues no other
		return
	}
	for _, h := range e.handlers {
		if after := seq - h.since; after != 0 && after < 1<<31 {
			h.h(arg)
		}
	}
}
