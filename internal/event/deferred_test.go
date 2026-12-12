package event_test

import (
	"runtime"
	"slices"
	"testing"
	"weak"

	"github.com/ebitenui/ebitenui/internal/event"
)

// action is a deferred action that runs a function.
type action func()

func (a action) Do() { a() }

// An action deferred while deferred actions run runs in the same
// ExecuteDeferred, after the one that deferred it.
func TestAddDeferred(t *testing.T) {
	var ran []string
	second := action(func() { ran = append(ran, "second") })
	first := action(func() {
		ran = append(ran, "first")
		event.AddDeferred(second)
	})

	event.AddDeferred(first)
	event.ExecuteDeferred()

	if want := []string{"first", "second"}; !slices.Equal(ran, want) {
		t.Errorf("ran %v, want %v", ran, want)
	}
}

// held is a deferred action holding memory, as an event's arguments do.
type held struct{ _ [64]byte }

func (*held) Do() {}

// The queue keeps none of the actions it has run, nor what they hold.
func TestExecuteDeferred_KeepsNothingItRan(t *testing.T) {
	w := func() weak.Pointer[held] { // the action's last reference the queue's
		a := &held{}
		event.AddDeferred(a)
		return weak.Make(a)
	}()
	event.AddDeferred(action(func() { event.AddDeferred(&held{}) })) // one deferred as they run
	event.ExecuteDeferred()
	runtime.GC()
	if w.Value() != nil {
		t.Error("the queue keeps an action it ran")
	}
}
