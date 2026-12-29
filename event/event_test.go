package event_test

import (
	"math"
	"testing"

	"github.com/ebitenui/ebitenui/event"
	"github.com/matryer/is"
)

// A handler removing itself as the event fires leaves each
// other handler called once by that firing, and gets no later one.
func TestEvent_AHandlerRemovedAsItFiresLeavesTheOthersCalledOnce(t *testing.T) {
	is := is.New(t)
	var q event.Queue
	e := &event.Event[int]{}
	calls := map[string]int{}
	count := func(name string) func(*int) { return func(*int) { calls[name]++ } }
	e.AddHandler(count("first"))
	var remove event.RemoveHandlerFunc
	remove = e.AddHandler(func(n *int) {
		remove()
		count("once")(n)
	})
	e.AddHandler(count("second"))
	e.AddHandler(count("third"))

	e.Fire(&q, 0)
	q.Run()
	is.Equal(calls, map[string]int{"first": 1, "once": 1, "second": 1, "third": 1})
	e.Fire(&q, 0)
	q.Run()
	is.Equal(calls, map[string]int{"first": 2, "once": 1, "second": 2, "third": 2})
}

// A handler removed is called by no firing still to run, even one fired
// before it was removed.
func TestEvent_AHandlerRemovedIsCalledByNoFiringLeft(t *testing.T) {
	is := is.New(t)
	var q event.Queue
	e := &event.Event[int]{}
	removed, kept := 0, 0
	remove := e.AddHandler(func(*int) { removed++ })
	e.AddHandler(func(*int) { kept++ })
	e.Fire(&q, 0)
	remove()
	q.Run()
	is.Equal([]int{removed, kept}, []int{0, 1})
}

// A handler removed again removes nothing: the handlers added after it
// are still called.
func TestEvent_AHandlerRemovedAgainRemovesNothing(t *testing.T) {
	is := is.New(t)
	var q event.Queue
	e := &event.Event[int]{}
	kept := 0
	remove := e.AddHandler(func(*int) {})
	remove()
	e.AddHandler(func(*int) { kept++ })
	remove()
	remove()

	e.Fire(&q, 0)
	q.Run()
	is.Equal(kept, 1)
}

// A handler is called by the firings after it is added: not by those fired
// before, nor by the firing whose handler adds it.
func TestEvent_AHandlerIsCalledByTheFiringsAfterIt(t *testing.T) {
	is := is.New(t)
	var q event.Queue
	e := &event.Event[int]{}
	e.AddHandler(func(*int) {}) // listened: each firing is queued
	early, late := 0, 0
	e.Fire(&q, 0)
	e.Fire(&q, 0)
	e.AddHandler(func(*int) {
		early++
		if early == 1 {
			e.AddHandler(func(*int) { late++ })
		}
	})
	q.Run()
	is.Equal(early, 0) // fired before it was added

	e.Fire(&q, 0)
	q.Run()
	is.Equal(early, 1)
	is.Equal(late, 0) // added by that firing

	e.Fire(&q, 0)
	q.Run()
	is.Equal(early, 2)
	is.Equal(late, 1)
}

// A handler counts the firings across the wrap of the event's count:
// added at its last value, it is called by the next firing, not by the
// one before.
func TestEvent_AHandlerCountsAcrossTheWrap(t *testing.T) {
	is := is.New(t)
	var q event.Queue
	e := &event.Event[int]{}
	event.SetFired(e, math.MaxUint32-1)
	e.AddHandler(func(*int) {}) // listened: each firing is queued
	calls := 0
	e.Fire(&q, 0) // the count's last value
	e.AddHandler(func(*int) { calls++ })
	e.Fire(&q, 0) // 0, wrapped
	q.Run()
	is.Equal(calls, 1)
}

// A handler added between two firings into different queues is called by
// the later only, whichever queue runs first.
func TestEvent_AHandlerCountsTheFiringsOfEveryQueue(t *testing.T) {
	is := is.New(t)
	var before, after event.Queue
	e := &event.Event[int]{}
	e.AddHandler(func(*int) {}) // listened: each firing is queued
	calls := 0
	e.Fire(&before, 0)
	e.AddHandler(func(*int) { calls++ })
	e.Fire(&after, 0)
	after.Run()
	before.Run()
	is.Equal(calls, 1)
}

// An event without handlers queues nothing as it fires, and makes nothing;
// listened, it queues a firing whose handlers get a pointer to its args.
func TestEvent_AnEventWithoutHandlersQueuesNothing(t *testing.T) {
	is := is.New(t)
	var q event.Queue
	var e event.Event[int] // its zero value
	is.Equal(testing.AllocsPerRun(10, func() { e.Fire(&q, 1000) }), 0.0)
	is.Equal(q.Len(), 0)

	var got []int
	e.AddHandler(func(n *int) { got = append(got, *n) })
	e.Fire(&q, 2)
	is.Equal(q.Len(), 1)
	q.Run()
	is.Equal(got, []int{2})
}
