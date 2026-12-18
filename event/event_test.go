package event_test

import (
	"math"
	"testing"

	"github.com/ebitenui/ebitenui/event"
	"github.com/matryer/is"
)

// A handler removed as the event fires, a one-shot handler, leaves each
// other handler called once by that firing, and gets no later one.
func TestEvent_AHandlerRemovedAsItFiresLeavesTheOthersCalledOnce(t *testing.T) {
	is := is.New(t)
	var q event.Queue
	e := &event.Event{}
	calls := map[string]int{}
	count := func(name string) event.HandlerFunc { return func(any) { calls[name]++ } }
	e.AddHandler(count("first"))
	event.AddEventHandlerOneShot(e, count("once"))
	e.AddHandler(count("second"))
	e.AddHandler(count("third"))

	e.Fire(&q, nil)
	q.Run()
	is.Equal(calls, map[string]int{"first": 1, "once": 1, "second": 1, "third": 1})
	e.Fire(&q, nil)
	q.Run()
	is.Equal(calls, map[string]int{"first": 2, "once": 1, "second": 2, "third": 2})
}

// A handler removed is called by no firing still to run, even one fired
// before it was removed.
func TestEvent_AHandlerRemovedIsCalledByNoFiringLeft(t *testing.T) {
	is := is.New(t)
	var q event.Queue
	e := &event.Event{}
	removed, kept := 0, 0
	remove := e.AddHandler(func(any) { removed++ })
	e.AddHandler(func(any) { kept++ })
	e.Fire(&q, nil)
	remove()
	q.Run()
	is.Equal([]int{removed, kept}, []int{0, 1})
}

// A handler removed again removes nothing: the handlers added after it
// are still called.
func TestEvent_AHandlerRemovedAgainRemovesNothing(t *testing.T) {
	is := is.New(t)
	var q event.Queue
	e := &event.Event{}
	kept := 0
	remove := e.AddHandler(func(any) {})
	remove()
	e.AddHandler(func(any) { kept++ })
	remove()
	remove()

	e.Fire(&q, nil)
	q.Run()
	is.Equal(kept, 1)
}

// A handler is called by the firings after it is added: not by those fired
// before, nor by the firing whose handler adds it.
func TestEvent_AHandlerIsCalledByTheFiringsAfterIt(t *testing.T) {
	is := is.New(t)
	var q event.Queue
	e := &event.Event{}
	e.AddHandler(func(any) {}) // listened: each firing is queued
	early, late := 0, 0
	e.Fire(&q, nil)
	e.Fire(&q, nil)
	e.AddHandler(func(any) {
		early++
		if early == 1 {
			e.AddHandler(func(any) { late++ })
		}
	})
	q.Run()
	is.Equal(early, 0) // fired before it was added

	e.Fire(&q, nil)
	q.Run()
	is.Equal(early, 1)
	is.Equal(late, 0) // added by that firing

	e.Fire(&q, nil)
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
	e := &event.Event{}
	event.SetFired(e, math.MaxUint32-1)
	e.AddHandler(func(any) {}) // listened: each firing is queued
	calls := 0
	e.Fire(&q, nil) // the count's last value
	e.AddHandler(func(any) { calls++ })
	e.Fire(&q, nil) // 0, wrapped
	q.Run()
	is.Equal(calls, 1)
}

// A handler added between two firings into different queues is called by
// the later only, whichever queue runs first.
func TestEvent_AHandlerCountsTheFiringsOfEveryQueue(t *testing.T) {
	is := is.New(t)
	var before, after event.Queue
	e := &event.Event{}
	e.AddHandler(func(any) {}) // listened: each firing is queued
	calls := 0
	e.Fire(&before, nil)
	e.AddHandler(func(any) { calls++ })
	e.Fire(&after, nil)
	after.Run()
	before.Run()
	is.Equal(calls, 1)
}

// An event without handlers queues nothing as it fires, and FireNew makes
// nothing for it; listened, FireNew queues a firing whose handlers get a
// pointer to its args.
func TestEvent_AnEventWithoutHandlersQueuesNothing(t *testing.T) {
	is := is.New(t)
	var q event.Queue
	e := &event.Event{}
	type args struct{ N int }
	e.Fire(&q, &args{N: 1})
	is.Equal(q.Len(), 0)
	is.Equal(testing.AllocsPerRun(10, func() { event.FireNew(e, &q, args{N: 1}) }), 0.0)
	is.Equal(q.Len(), 0)

	var got []int
	e.AddHandler(event.WrapHandler(func(a *args) { got = append(got, a.N) }))
	event.FireNew(e, &q, args{N: 2})
	is.Equal(q.Len(), 1)
	q.Run()
	is.Equal(got, []int{2})
}
