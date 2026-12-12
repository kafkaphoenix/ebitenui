package widget

// hoverState is the pointer's hover over a widget telling of it by events
// of its own, as a button does: on while the pointer is on the widget,
// enabled or not, which its look shows only while it is enabled; told while
// its events last told of the pointer entering, which they do only while it
// is enabled.
type hoverState struct {
	on, told bool
}

// change reports whether the widget's events tell of the pointer entering
// or leaving now, enabled or not, and which: entered, or left.
func (h *hoverState) change(enabled bool) (changed, entered bool) {
	want := h.on && enabled
	if want == h.told {
		return false, false
	}
	h.told = want
	return true, want
}
