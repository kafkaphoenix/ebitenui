package widget

import "time"

// RepeatSettings tell how a press held repeats, a direction's key or
// gamepad button moving the focus or a press on a slider's track paging:
// it acts as it goes down, then once Delay has passed, every Interval,
// counted in updates at Ebitengine's TPS, 60 a second when the TPS follows
// the display. An interval under an update repeats every update. A UI's
// are its Repeat, which a game may let the player change.
type RepeatSettings struct {
	Delay, Interval time.Duration
}

// DefaultRepeat returns the repeat a UI has unless set: after 0.4 s, every
// 0.08 s.
func DefaultRepeat() RepeatSettings {
	return RepeatSettings{Delay: 400 * time.Millisecond, Interval: 80 * time.Millisecond}
}

// Acts reports whether a press held for held updates, 1 the update it
// goes down in, acts in this one.
func (r RepeatSettings) Acts(held int) bool {
	delay, interval := updatesIn(r.Delay), updatesIn(r.Interval)
	return held == 1 || held > delay && (held-1-delay)%interval == 0
}

// repeatOf returns the repeat the UI hands in an update, or the defaults.
func repeatOf(updObj *UpdateObject) RepeatSettings {
	if updObj != nil && updObj.Repeat != nil {
		return *updObj.Repeat
	}
	return DefaultRepeat()
}
