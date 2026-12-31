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
func recorder(names ...string) ([]*event.Event[string], *[]string) {
	var told []string
	events := make([]*event.Event[string], len(names))
	for i, name := range names {
		events[i] = &event.Event[string]{}
		events[i].AddHandler(func(s *string) { told = append(told, name+*s) })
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
	a.AddHandler(func(*string) { b.Fire(&q, "1") })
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
	events[0].AddHandler(func(*string) {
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
	events[1].AddHandler(func(*string) { q.MoveTo(&to) })
	for _, e := range events {
		e.Fire(&q, "")
	}
	q.Run()
	is.Equal(*told, []string{"a", "b"})
	is.Equal(to.Len(), 1)
	to.Run()
	is.Equal(*told, []string{"a", "b", "c"})
}

// held is what an event's arguments, or a call, hold.
type held struct{ _ [64]byte }

// A queue keeps nothing the events it handled or moved on held, nor the
// functions it called, those queued as it runs included.
func TestQueue_KeepsNothingItHandled(t *testing.T) {
	var q, to event.Queue
	var e event.Event[*held]
	e.AddHandler(func(a **held) {
		if *a == nil {
			e.Fire(&q, &held{}) // one fired as they run
		}
	})
	gone := func(queue func(*held)) weak.Pointer[held] { // its last reference the queue's
		h := &held{}
		queue(h)
		return weak.Make(h)
	}
	fire := func(h *held) { e.Fire(&q, h) }
	ran := gone(fire)
	called := gone(func(h *held) { q.Call(func() { runtime.KeepAlive(h) }) })
	e.Fire(&q, nil)
	q.Run()
	moved := gone(fire)
	q.MoveTo(&to)
	to.Run()
	runtime.GC()
	if ran.Value() != nil {
		t.Error("a queue keeps the arguments of an event it handled")
	}
	if called.Value() != nil {
		t.Error("a queue keeps a function it called")
	}
	if moved.Value() != nil {
		t.Error("a queue keeps the arguments of an event it moved")
	}
	runtime.KeepAlive(&q) // the queues, not what they held, live on
	runtime.KeepAlive(&to)
}

// A function called through a queue runs in its turn among the events.
func TestQueue_Call(t *testing.T) {
	is := is.New(t)
	var q event.Queue
	events, told := recorder("a", "b")
	events[0].Fire(&q, "")
	q.Call(func() { *told = append(*told, "called") })
	events[1].Fire(&q, "")
	is.Equal(q.Len(), 3)
	q.Run()
	is.Equal(*told, []string{"a", "called", "b"})
}

// A queue's run takes back its room: firing as many again allocates
// nothing.
func TestQueue_RunReusesItsRoom(t *testing.T) {
	var q event.Queue
	e := &event.Event[struct{}]{}
	e.AddHandler(func(*struct{}) {})
	if n := testing.AllocsPerRun(1, func() {
		for range 1000 {
			e.Fire(&q, struct{}{})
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
	e := &event.Event[struct{}]{}
	e.AddHandler(func(*struct{}) {})
	for b.Loop() {
		for range 100 {
			e.Fire(&q, struct{}{})
		}
		q.Run()
	}
}
