package event_test

import (
	"testing"

	"github.com/ebitenui/ebitenui/event"
	"github.com/matryer/is"
)

// A handler removed as the event fires, a one-shot handler, leaves each
// other handler called once by that firing, and gets no later one.
func TestEvent_AHandlerRemovedAsItFiresLeavesTheOthersCalledOnce(t *testing.T) {
	is := is.New(t)
	e := &event.Event{}
	calls := map[string]int{}
	count := func(name string) event.HandlerFunc { return func(any) { calls[name]++ } }
	e.AddHandler(count("first"))
	event.AddEventHandlerOneShot(e, count("once"))
	e.AddHandler(count("second"))
	e.AddHandler(count("third"))
	event.ExecuteDeferred()

	e.Fire(nil)
	event.ExecuteDeferred()
	is.Equal(calls, map[string]int{"first": 1, "once": 1, "second": 1, "third": 1})
	e.Fire(nil)
	event.ExecuteDeferred()
	is.Equal(calls, map[string]int{"first": 2, "once": 1, "second": 2, "third": 2})
}

// A handler removed before its turn in the queue is never called, and
// leaves a handler added after it waiting for its own: a firing queued
// between their turns calls neither.
func TestEvent_AHandlerRemovedBeforeItsTurnIsNeverCalled(t *testing.T) {
	is := is.New(t)
	e := &event.Event{}
	removed, later := 0, 0
	remove := e.AddHandler(func(any) { removed++ })
	e.Fire(nil) // between the two handlers' turns
	e.AddHandler(func(any) { later++ })
	remove()
	event.ExecuteDeferred()
	is.Equal(later, 0) // its turn came after that firing

	e.Fire(nil)
	event.ExecuteDeferred()
	is.Equal(removed, 0)
	is.Equal(later, 1)
}

// A handler removed again, after its turn took it out, removes nothing:
// the handler added after it is still called.
func TestEvent_AHandlerRemovedAgainRemovesNothing(t *testing.T) {
	is := is.New(t)
	e := &event.Event{}
	kept := 0
	remove := e.AddHandler(func(any) {})
	remove()
	event.ExecuteDeferred() // its turn takes it out
	e.AddHandler(func(any) { kept++ })
	remove()
	remove()
	event.ExecuteDeferred()

	e.Fire(nil)
	event.ExecuteDeferred()
	is.Equal(kept, 1)
}

// A handler is called from its turn in the queue on: not by a firing
// queued before it was added, nor by the firing whose handler adds it.
func TestEvent_AHandlerWaitsForItsTurn(t *testing.T) {
	is := is.New(t)
	e := &event.Event{}
	early, late := 0, 0
	e.Fire(nil)
	e.AddHandler(func(any) {
		early++
		if early == 1 {
			e.AddHandler(func(any) { late++ })
		}
	})
	event.ExecuteDeferred()
	is.Equal(early, 0) // fired before it was added

	e.Fire(nil)
	event.ExecuteDeferred()
	is.Equal(early, 1)
	is.Equal(late, 0) // added by that firing

	e.Fire(nil)
	event.ExecuteDeferred()
	is.Equal(early, 2)
	is.Equal(late, 1)
}
