// Package event queues the actions done at the end of a UI's update: events
// fired and handlers added.
package event

// A DeferredAction is an action that is executed at a later time.
type DeferredAction interface {
	// Do executes the action.
	Do()
}

// deferredActions is the process's queue of deferred actions: events fired
// and handlers added, done at the end of the update that queued them, as
// each UI drains it (UI.Update). It is the process's, not a UI's, as an
// event.Event has no owner to tell whose UI it belongs to: UIs updating
// one after another on the game's goroutine, as Ebitengine runs them, each
// drain what their own update queued. UIs updating at once on different
// goroutines would share it, and aren't supported.
var deferredActions []DeferredAction

// AddDeferred adds d to the queue of deferred actions.
func AddDeferred(d DeferredAction) {
	deferredActions = append(deferredActions, d)
}

// ExecuteDeferred processes the queue of deferred actions and executes them.
func ExecuteDeferred() {
	defer func(d []DeferredAction) {
		clear(d[:cap(d)]) // the actions done, and what they hold, go
		deferredActions = d[:0]
	}(deferredActions)

	for len(deferredActions) > 0 {
		a := deferredActions[0]
		deferredActions = deferredActions[1:]

		a.Do()
	}
}
