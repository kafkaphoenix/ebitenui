package widget

// WheelSettings tell how far the wheel and a touchpad scroll content: a
// scroll pane, a list, a text area, a tab book's tabs. Speed multiplies
// what the device gives, the pixels the platform's settings make of a
// turn or a touchpad's swipe, or a notch's step from a wheel that gives
// none (ScrollPaneOpts.WheelStep): 2 scrolls twice as far, 0 not at all.
// A slider or a knob steps its value a notch at a time whatever the speed.
// A UI's are its Wheel (ebitenui.UI.Wheel), which a game may let the
// player change.
type WheelSettings struct {
	Speed float64
}

// DefaultWheel returns the wheel settings a UI has unless given its own: a
// speed of 1, as far as the platform and the widgets' steps say.
func DefaultWheel() WheelSettings { return WheelSettings{Speed: 1} }

// SetWheel sets the wheel settings the UI's widgets read; nil, DefaultWheel.
// It keeps w, so changes take effect as they are read. The UI calls it;
// applications don't need to.
func (s *UIState) SetWheel(w *WheelSettings) { s.wheel = w }

// wheelSettings returns the wheel settings of the widget's UI, or the
// defaults in none.
func (w *Widget) wheelSettings() WheelSettings {
	if s := w.uiStateOf(); s != nil && s.wheel != nil {
		return *s.wheel
	}
	return DefaultWheel()
}
