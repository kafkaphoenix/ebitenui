package input

import "math"

// StickSettings tell what a gamepad's stick does by how far it is pushed,
// from 0 to 1. Pushed past Press along a way, it points there: the
// commands bound to that way are held, a direction moving the focus as a
// D-pad would, and the gamepad becomes the device last used (LastDevice).
// It keeps pointing until it falls under Release, so a stick resting near
// Press doesn't press again and again; a Release over Press acts as Press.
// At its middle, it points nowhere, whatever the settings.
// Bound to scrolling, it scrolls nothing within DeadZone, from 0 to under
// 1, then faster, up to Scroll pixels an update pushed all the way. A UI's
// are its Stick (ebitenui.UI.Stick), which a game may let the player
// change: a worn stick drifts off its middle, and wants a wider dead zone.
type StickSettings struct {
	Press, Release, DeadZone, Scroll float64
}

// DefaultStick returns the stick settings a UI has unless given its own:
// pointing past half its travel, until under a third, and scrolling past a
// fifth, up to 12 pixels an update.
func DefaultStick() StickSettings {
	return StickSettings{Press: 0.5, Release: 0.33, DeadZone: 0.2, Scroll: 12}
}

// Points reports whether a stick pushed v along a way, from 0 to 1, points
// there, given whether it pointed there the update before.
func (s StickSettings) Points(v float64, before bool) bool {
	return v > 0 && (v >= s.Press || before && v >= s.Release)
}

// Speed returns the pixels a stick pushed v along an axis, from -1 to 1,
// scrolls an update: none within DeadZone, then up to Scroll.
func (s StickSettings) Speed(v float64) float64 {
	a := math.Abs(v)
	if a <= s.DeadZone {
		return 0
	}
	return math.Copysign(s.Scroll*(a-s.DeadZone)/(1-s.DeadZone), v)
}

// SetStick sets the stick settings the State reads as each update begins;
// nil, DefaultStick. It keeps s, so changes take effect as the next update
// begins.
func (st *State) SetStick(s *StickSettings) { st.stickSettings = s }

// Stick returns the stick settings the State reads: those set (SetStick),
// or the defaults.
func (st *State) Stick() StickSettings {
	if st == nil || st.stickSettings == nil {
		return DefaultStick()
	}
	return *st.stickSettings
}
