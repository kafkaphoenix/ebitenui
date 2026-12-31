# Event

`event` tells a game and its widgets what happens: typed events, and the queue they fire into. Every widget's events are made with it, and so can those of a widget of your own.

```go
type Inventory struct {
	*widget.Container
	MovedEvent event.Event[MovedEventArgs] // its zero value is ready
}

// The game listens.
remove := inventory.MovedEvent.AddHandler(func(args *MovedEventArgs) { save(args.Item, args.To) })

// The widget fires, into its interface's queue.
i.MovedEvent.Fire(i.GetWidget().Queue(), MovedEventArgs{Item: item, To: slot})
```

## Events

An `Event[T]` is a field of the widget it belongs to, held by value, and carries arguments of type `T`.

- **`AddHandler`** adds a handler and returns the function that removes it. A handler is called for what fires after it is added, never for what was already waiting; once removed, it is not called again.
- **`Fire`** puts the event in a queue with a copy of its arguments, which its handlers share. With no handler it does nothing and allocates nothing.

An event tells of a change once, whether the player or the game made it. Setting a value to what it already is tells nothing, and neither does the value a widget is made with.

## The queue

Handlers don't run as an event fires. A `Queue` holds what fired, and its owner runs it: each UI runs its own at the end of its update, after every widget has updated. So a handler may add, remove or replace widgets freely, and what it changes is laid out in the same frame's draw.

- `Run` calls the handlers in the order the events fired, including those fired meanwhile, until none is left.
- `Call` puts a function in the queue, to run after what fired before it.

A widget finds its queue with `GetWidget().Queue()`:

| The widget is | Its events go to |
|---|---|
| In a UI | That UI's queue |
| Removed from a UI | The queue of the UI it left |
| Not added to a UI yet | A queue of its own, which moves to the UI it joins |

A test of a widget in no UI runs the widget's queue itself.

## Files

| File | Contents |
|---|---|
| `event.go` | `Event`: its handlers and `Fire` |
| `queue.go` | `Queue` |
