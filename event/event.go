package event

import (
	"slices"

	internalevent "github.com/ebitenui/ebitenui/internal/event"
)

// Event encapsulates an arbitrary event that event handlers may be interested in.
type Event struct {
	idCounter uint32
	handlers  []handler
}

// A HandlerFunc is a function that receives and handles an event. When firing an event using
// Event.Fire, arbitrary event arguments may be passed that are in turn passed on to the handler function.
type HandlerFunc func(args any)

// RemoveHandlerFunc is a function that removes a handler from an event.
type RemoveHandlerFunc func()

type handler struct {
	id      uint32
	waiting bool        // added, its turn in the queue still to come: not called yet
	h       HandlerFunc // nil once removed while waiting, kept for its turn
}

type deferredEvent struct {
	event *Event
	args  any
}

// addTurn is an event as a handler's turn in the deferred queue, the
// event's own pointer, so a turn queued allocates nothing. Turns come in
// the order the handlers were added: each is the first handler waiting.
type addTurn Event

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
// h is called from its turn in the deferred queue on: not by a firing queued before it, nor
// by the one that calls AddHandler from a handler. Removed before its turn, it is never called.
func (e *Event) AddHandler(h HandlerFunc) RemoveHandlerFunc {
	// Small enough to inline, so a caller that drops what it returns
	// allocates no function to remove h.
	id := e.add(h)
	return func() {
		e.removeHandler(id)
	}
}

// add adds h, waiting for its turn in the queue, and returns its id.
func (e *Event) add(h HandlerFunc) uint32 {
	e.idCounter++
	id := e.idCounter
	// A firing going through the handlers goes through as many as it began with.
	e.handlers = append(e.handlers, handler{id: id, waiting: true, h: h})
	internalevent.AddDeferred((*addTurn)(e))
	return id
}

// removeHandler removes the handler id. One still waiting stays until its
// turn, which takes it out, only its function dropped: each turn finds its
// own handler. The handlers left go to a new array, as a firing may be
// going through the old one, each handler there called once; the old one,
// and what the handler removed holds, go.
func (e *Event) removeHandler(id uint32) {
	switch i := e.index(id); {
	case i < 0:
	case e.handlers[i].waiting:
		e.handlers[i].h = nil
	default:
		e.dropHandler(i)
	}
}

// dropHandler takes out the handler at i.
func (e *Event) dropHandler(i int) {
	e.handlers = slices.Concat(e.handlers[:i], e.handlers[i+1:])
}

// index returns where the handler id is in e's handlers, or -1.
func (e *Event) index(id uint32) int {
	for i := range e.handlers {
		if e.handlers[i].id == id {
			return i
		}
	}
	return -1
}

// Fire fires an event to all registered handlers. Arbitrary event arguments may be passed
// which are in turn passed on to event handlers.
//
// Events are not fired directly, but are put into a deferred queue. This queue is then
// processed by the UI, at the end of its update. The queue is the process's:
// UIs updating one after another on the game's goroutine each process what
// their own update fired.
func (e *Event) Fire(args any) {
	internalevent.AddDeferred(&deferredEvent{
		event: e,
		args:  args,
	})
}

func (e *Event) handle(args any) {
	for _, h := range e.handlers {
		if !h.waiting {
			h.h(args)
		}
	}
}

// Do implements DeferredAction.
func (e *deferredEvent) Do() {
	e.event.handle(e.args)
}

// Do implements DeferredAction: the turn of the first handler waiting,
// which is called from now on, or goes if it was removed.
func (a *addTurn) Do() {
	e := (*Event)(a)
	for i := range e.handlers {
		if h := &e.handlers[i]; h.waiting {
			if h.h == nil {
				e.dropHandler(i)
			} else {
				h.waiting = false
			}
			return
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
