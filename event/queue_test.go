package event_test

import (
	"runtime"
	"testing"
	"weak"

	"github.com/ebitenui/ebitenui/event"
	"github.com/matryer/is"
)

// recorder returns events that note their name and argument in the order
// handled.
func recorder(names ...string) ([]*event.Event, *[]string) {
	var told []string
	events := make([]*event.Event, len(names))
	for i, name := range names {
		events[i] = &event.Event{}
		events[i].AddHandler(func(a any) {
			s, _ := a.(string)
			told = append(told, name+s)
		})
	}
	return events, &told
}

// A queue handles its events in the order fired, those fired as they are
// handled after, in the same run; running another queue handles none of
// them.
func TestQueue_Run(t *testing.T) {
	is := is.New(t)
	var q, other event.Queue
	events, told := recorder("a", "b")
	a, b := events[0], events[1]
	a.AddHandler(func(any) { b.Fire(&q, "1") })
	b.Fire(&q, "0")
	a.Fire(&q, "")

	other.Run()
	is.Equal(len(*told), 0) // another queue's
	is.Equal(q.Len(), 2)
	q.Run()
	is.Equal(*told, []string{"b0", "a", "b1"})
	is.Equal(q.Len(), 0)
}

// A run started by a handler handles the events left, the outer run then
// finding none. The queue's length counts those waiting, not those
// handled.
func TestQueue_RunFromAHandler(t *testing.T) {
	is := is.New(t)
	var q event.Queue
	events, told := recorder("a", "b", "c")
	waiting := -1
	events[0].AddHandler(func(any) {
		waiting = q.Len()
		q.Run()
	})
	for _, e := range events {
		e.Fire(&q, "")
	}
	q.Run()
	is.Equal(*told, []string{"a", "b", "c"})
	is.Equal([]int{waiting, q.Len()}, []int{2, 0})
}

// Moving a queue puts its events at the end of the other, in their order,
// and leaves it empty; moved to itself, it keeps them.
func TestQueue_MoveTo(t *testing.T) {
	is := is.New(t)
	var q, to event.Queue
	events, told := recorder("a", "b", "c")
	events[0].Fire(&to, "")
	events[1].Fire(&q, "")
	events[2].Fire(&q, "")
	q.MoveTo(&q)
	is.Equal(q.Len(), 2)

	q.MoveTo(&to)
	is.Equal([]int{q.Len(), to.Len()}, []int{0, 3})
	q.Run()
	is.Equal(len(*told), 0)
	to.Run()
	is.Equal(*told, []string{"a", "b", "c"})
}

// A queue moved by a handler as it runs moves the events still waiting,
// not those handled.
func TestQueue_MoveToFromAHandler(t *testing.T) {
	is := is.New(t)
	var q, to event.Queue
	events, told := recorder("a", "b", "c")
	events[1].AddHandler(func(any) { q.MoveTo(&to) })
	for _, e := range events {
		e.Fire(&q, "")
	}
	q.Run()
	is.Equal(*told, []string{"a", "b"})
	is.Equal(to.Len(), 1)
	to.Run()
	is.Equal(*told, []string{"a", "b", "c"})
}

// held is an event's arguments holding memory.
type held struct{ _ [64]byte }

// A queue keeps none of the arguments of the events it handled or moved
// on, those fired as it runs included.
func TestQueue_KeepsNothingItHandled(t *testing.T) {
	var q, to event.Queue
	e := &event.Event{}
	e.AddHandler(func(a any) {
		if _, ok := a.(string); ok {
			e.Fire(&q, &held{}) // one fired as they run
		}
	})
	gone := func(fire func(any)) weak.Pointer[held] { // the arguments' last reference the queue's
		a := &held{}
		fire(a)
		return weak.Make(a)
	}
	ran := gone(func(a any) { e.Fire(&q, a) })
	e.Fire(&q, "")
	q.Run()
	moved := gone(func(a any) { e.Fire(&q, a) })
	q.MoveTo(&to)
	to.Run()
	runtime.GC()
	if ran.Value() != nil {
		t.Error("a queue keeps the arguments of an event it handled")
	}
	if moved.Value() != nil {
		t.Error("a queue keeps the arguments of an event it moved")
	}
	runtime.KeepAlive(&q) // the queues, not what they held, live on
	runtime.KeepAlive(&to)
}

// A queue's run takes back its room: firing as many again allocates
// nothing.
func TestQueue_RunReusesItsRoom(t *testing.T) {
	var q event.Queue
	e := &event.Event{}
	e.AddHandler(func(any) {})
	if n := testing.AllocsPerRun(1, func() {
		for range 1000 {
			e.Fire(&q, nil)
		}
		q.Run()
	}); n != 0 {
		t.Errorf("%v allocations firing into a queue that ran as many", n)
	}
}

// BenchmarkQueue_Run fires an event with a handler 100 times and runs the
// queue.
func BenchmarkQueue_Run(b *testing.B) {
	var q event.Queue
	e := &event.Event{}
	e.AddHandler(func(any) {})
	for b.Loop() {
		for range 100 {
			e.Fire(&q, nil)
		}
		q.Run()
	}
}
