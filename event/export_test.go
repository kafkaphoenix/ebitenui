package event

// SetFired sets how many firings e has counted, for a test of the count's
// wrap.
func SetFired[T any](e *Event[T], n uint32) { e.fired = n }
