package event

import internalevent "github.com/ebitenui/ebitenui/internal/event"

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
	id uint32
	h  HandlerFunc
}

type deferredEvent struct {
	event *Event
	args  any
}

type deferredAddHandler struct {
	event   *Event
	handler handler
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
func (e *Event) AddHandler(h HandlerFunc) RemoveHandlerFunc {
	e.idCounter++

	id := e.idCounter

	internalevent.AddDeferred(&deferredAddHandler{
		event: e,
		handler: handler{
			id: id,
			h:  h,
		},
	})

	return func() {
		e.removeHandler(id)
	}
}

func (e *Event) removeHandler(id uint32) {
	index := -1
	for i, h := range e.handlers {
		if h.id == id {
			index = i
			break
		}
	}

	if index < 0 {
		return
	}

	e.handlers = append(e.handlers[:index], e.handlers[index+1:]...)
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
		h.h(args)
	}
}

// Do implements DeferredAction.
func (e *deferredEvent) Do() {
	e.event.handle(e.args)
}

// Do implements DeferredAction.
func (a *deferredAddHandler) Do() {
	a.event.handlers = append(a.event.handlers, a.handler)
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
