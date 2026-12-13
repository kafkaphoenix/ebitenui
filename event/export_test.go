package event

// SetFired sets how many firings e has counted, for a test of the count's
// wrap.
func SetFired(e *Event, n uint32) { e.fired = n }
