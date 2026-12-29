package widget

import "github.com/ebitenui/ebitenui/event"

// hoverState is the pointer's hover over a widget telling of it by events
// of its own, as a button does: on while the pointer is on the widget,
// enabled or not, which its look shows only while it is enabled; told while
// its events last told of the pointer entering, which they do only while it
// is enabled.
type hoverState struct {
	on, told bool
}

// hoverChange returns the event of the widget's that tells now of the pointer
// entering or leaving, as it came or went or the widget was enabled or
// disabled under it: enter, entered, or exit; nil when its events told of
// it already.
func hoverChange[T any](h *hoverState, enabled bool, enter, exit *event.Event[T]) (e *event.Event[T], entered bool) {
	want := h.on && enabled
	if want == h.told {
		return nil, false
	}
	h.told = want
	if want {
		return enter, true
	}
	return exit, false
}
