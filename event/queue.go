package event

// Queue holds the events fired and not yet handled, in the order fired.
// A UI runs its own at the end of its update. The zero value is empty.
type Queue struct {
	fired []firing
	next  int // the first firing not yet handled
}

// firing is an event fired into a queue, with its arguments and its count
// among the event's firings.
type firing struct {
	event interface{ handle(args any, seq uint32) }
	args  any // a *T for an Event[T]; nil for a call
	seq   uint32
}

// call is a function run in its turn (Queue.Call).
type call func()

func (c call) handle(any, uint32) { c() }

// Call has f called in its turn, after the events fired into q before it.
func (q *Queue) Call(f func()) { q.add(firing{event: call(f)}) }

func (q *Queue) add(f firing) {
	q.fired = append(q.fired, f)
}

// Run handles the events fired into q, in the order fired, those fired as
// they are handled included, until none is left. A Run called by a handler
// handles those left and returns.
func (q *Queue) Run() {
	for q.next < len(q.fired) {
		f := q.fired[q.next]
		q.fired[q.next] = firing{} // what it holds goes once handled
		q.next++
		f.event.handle(f.args, f.seq)
	}
	q.fired, q.next = q.fired[:0], 0
}

// MoveTo puts the events fired into q and not yet handled at the end of
// to, emptying q: a tree of widgets in no UI joining one.
func (q *Queue) MoveTo(to *Queue) {
	if q == to {
		return
	}
	to.fired = append(to.fired, q.fired[q.next:]...)
	clear(q.fired)
	q.fired, q.next = q.fired[:0], 0
}

// Len returns how many events wait in q.
func (q *Queue) Len() int { return len(q.fired) - q.next }
