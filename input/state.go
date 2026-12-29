package input

import (
	"image"
	"math"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/exp/textinput"
)

// Snapshot is the devices' state in one frame: the mouse, the keyboard,
// the gamepads with the standard layout and the fingers on the screen, and
// what was typed, turned and scrolled since the frame before. One snapshot
// can serve several UIs, each working out from it what changed for itself
// (State.Update).
type Snapshot struct {
	Mouse  [ebiten.MouseButtonMax + 1]bool
	Cursor image.Point // in the screen's pixels
	// WheelX and WheelY are how far the wheel turned, in its own units,
	// ScrollX and ScrollY how far that scrolls, in device-independent pixels.
	WheelX, WheelY   float64
	ScrollX, ScrollY float64
	Chars            []rune
	Keys             [ebiten.KeyMax + 1]bool
	// Buttons holds the buttons any gamepad holds, Axes each axis as the
	// gamepad pushing it furthest has it, from -1 to 1.
	Buttons [ebiten.StandardGamepadButtonMax + 1]bool
	Axes    [ebiten.StandardGamepadAxisMax + 1]float64
	Touches []Touch
	// Touchscreen is whether the platform has a touch screen and no mouse
	// pointer; Focused whether the game's window has the focus.
	Touchscreen bool
	Focused     bool

	devices  Devices            // what it was read from
	gamepads []ebiten.GamepadID // reused each read
	touchIDs []ebiten.TouchID
	// Pads is how many gamepads with the standard layout are connected.
	Pads int
}

// Touch is a finger on the screen and where it is, in the screen's pixels.
type Touch struct {
	ID ebiten.TouchID
	At image.Point
}

// Read reads d into s, keeping s's buffers; nil for Ebitengine's devices.
func (s *Snapshot) Read(d Devices) {
	if d == nil {
		d = Ebitengine{}
	}
	s.devices = d
	for b := range s.Mouse {
		s.Mouse[b] = d.IsMouseButtonPressed(ebiten.MouseButton(b))
	}
	s.Cursor.X, s.Cursor.Y = d.CursorPosition()
	s.WheelX, s.WheelY = d.Wheel()
	s.ScrollX, s.ScrollY = d.ScrollDelta()
	s.Chars = d.AppendInputChars(s.Chars[:0])
	for k := range s.Keys {
		s.Keys[k] = d.IsKeyPressed(ebiten.Key(k))
	}
	s.gamepads = d.AppendGamepadIDs(s.gamepads[:0])
	s.gamepads = slices.DeleteFunc(s.gamepads, func(id ebiten.GamepadID) bool { return !d.IsStandardGamepadLayoutAvailable(id) })
	s.Pads = len(s.gamepads)
	for b := range s.Buttons {
		s.Buttons[b] = false
		for _, id := range s.gamepads {
			if d.IsStandardGamepadButtonPressed(id, ebiten.StandardGamepadButton(b)) {
				s.Buttons[b] = true
				break
			}
		}
	}
	for a := range s.Axes {
		v := 0.0
		for _, id := range s.gamepads {
			if w := d.StandardGamepadAxisValue(id, ebiten.StandardGamepadAxis(a)); math.Abs(w) > math.Abs(v) {
				v = w
			}
		}
		s.Axes[a] = v
	}
	s.touchIDs = d.AppendTouchIDs(s.touchIDs[:0])
	s.Touches = s.Touches[:0]
	for _, id := range s.touchIDs {
		x, y := d.TouchPosition(id)
		s.Touches = append(s.Touches, Touch{ID: id, At: image.Pt(x, y)})
	}
	s.Touchscreen = d.IsTouchscreen()
	s.Focused = d.IsFocused()
}

// State is a UI's input: what it makes of each frame's devices, compared
// with its own frame before (what was just pressed or let go, the fingers'
// gestures), where the pointer is in its pixels, whether it is hovered,
// the cursor's shape it wishes, its screen's size. Each UI owns one, so two
// UIs side by side each see every press once. Its methods are safe on a nil
// State, the input of a widget in no UI: nothing is pressed.
type State struct {
	// KeyFocus is whether the UI takes the keyboard, typed text and the
	// gamepads' buttons this frame; without it they read as untouched. The
	// pointer and the fingers it takes either way.
	KeyFocus bool
	// GamepadCommands is whether the gamepads' buttons and sticks give
	// commands (CommandPressed), as the UI's GamepadFocus says; keys give
	// them either way.
	GamepadCommands bool

	bindings, defaults                          *Bindings                  // set (SetBindings), and DefaultBindings made once
	stickSettings                               *StickSettings             // set (SetStick)
	commands                                    [commandCount]commandState // what the bindings hold this update
	commandsSet                                 bool                       // whether any of commands is set
	anyButton, anyAxis                          bool                       // a gamepad's button held, a stick off its middle
	hadKeyFocus                                 bool                       // KeyFocus as of the last update
	updated                                     bool                       // once updated
	devices                                     Devices                    // what the last update's snapshot was read from
	staleKeys                                   [ebiten.KeyMax + 1]bool    // held as the key focus came, until let go
	staleButtons                                [ebiten.StandardGamepadButtonMax + 1]bool
	mouse, lastMouse, justPressed, justReleased [ebiten.MouseButtonMax + 1]bool
	cursor                                      image.Point
	mouseAt                                     image.Point // where the mouse is, though sent away
	away                                        bool        // the pointer sent away as keys or a gamepad navigate (PointerAway)
	wheelX, wheelY, scrollX, scrollY            float64
	chars                                       []rune
	keys, keyJust                               [ebiten.KeyMax + 1]bool
	anyKey                                      bool
	buttons, buttonJust                         [ebiten.StandardGamepadButtonMax + 1]bool
	axes                                        [ebiten.StandardGamepadAxisMax + 1]float64
	axesPushed                                  [ebiten.StandardGamepadAxisMax + 1]bool // past the stick's Press
	device                                      Device                                  // the one last used
	pads, padsBefore                            int                                     // gamepads connected, as of this update and the one before
	unfocused                                   bool                                    // the zero value focused, as a new window's
	withheld                                    bool                                    // the keys and gamepads withheld for the rest of the update (WithholdKeys)

	touchCount           int
	touchGesture         bool
	touchPinch           float64
	touchPanX, touchPanY float64
	pair                 [2]image.Point
	pairIDs              [2]ebiten.TouchID
	paired               bool
	keepTouchHover       bool
	lifted, touched      bool

	hovered, hoveredDrawn bool
	cursorShape           string
	size                  image.Point
	screen, inverse       ebiten.GeoM
	mapped                bool
	updater               CursorUpdater
	cursorImages          map[string]*ebiten.Image
	cursorOffsets         map[string]image.Point
}

// Update takes s, this frame's devices, working out what changed since the
// UI's frame before. The UI calls it as its update begins.
func (st *State) Update(s *Snapshot) {
	st.devices = s.devices
	st.unfocused = !s.Focused
	st.cursorShape = CursorDefault
	st.hovered = false
	was := st.cursor
	if !st.updateTouches(s) && !s.Touchscreen {
		// Only on platforms with a mouse pointer: on touch screens the
		// pointer reads (0, 0), and stays where the touches put it.
		st.mouse = s.Mouse
		at := st.toUI(s.Cursor)
		if st.away && (at != st.mouseAt || held(&s.Mouse) || s.WheelX != 0 || s.WheelY != 0) {
			st.away = false // the mouse is back
		}
		st.mouseAt, st.cursor = at, at
		if st.away {
			st.cursor = image.Pt(-1, -1)
		}
	}
	st.wheelX += s.WheelX
	st.wheelY += s.WheelY
	st.scrollX += s.ScrollX
	st.scrollY += s.ScrollY
	if st.KeyFocus {
		st.chars = append(st.chars, s.Chars...)
	}
	keyWent, padWent := st.updateKeys(s)
	st.updateCommands()
	pointerWent := st.cursor != was || s.WheelX != 0 || s.WheelY != 0
	for b, p := range st.mouse {
		st.justPressed[b] = p && !st.lastMouse[b]
		st.justReleased[b] = !p && st.lastMouse[b]
		pointerWent = pointerWent || st.justPressed[b]
	}
	st.lastMouse = st.mouse
	st.padsBefore, st.pads = st.pads, s.Pads
	switch {
	case keyWent || pointerWent || st.pads == 0 && st.padsBefore > 0: // the last gamepad gone too
		st.device = DeviceKeyboardMouse
	case padWent:
		st.device = DeviceGamepad
	}
	if st.updater != nil {
		st.updater.Update()
	}
}

// UpdateComposer runs the platform's text input for c for a tick, through the
// UI's devices, and reports whether it took the tick's keys.
func (st *State) UpdateComposer(c *textinput.Composer) bool { return st.composes().UpdateComposer(c) }

// EndComposer ends c's session, if any, committing what is composed or not.
func (st *State) EndComposer(c *textinput.Composer, commit bool) {
	st.composes().EndComposer(c, commit)
}

// composes returns the devices text is composed with: the UI's, or in no UI
// Ebitengine's, for a session left open as its input is taken out.
func (st *State) composes() Devices {
	if st == nil || st.devices == nil {
		return Ebitengine{}
	}
	return st.devices
}

// updateKeys takes the keys, the gamepads' buttons and sticks, with the
// key focus, reporting whether a key went down, and whether a gamepad's
// button did or a stick was pushed past its Press (Stick).
func (st *State) updateKeys(s *Snapshot) (keyWent, padWent bool) {
	// A key or button held as the key focus comes, after the UI's first
	// update, reads as up until it is let go: it went down while another UI
	// had the keys, and is no press here.
	gained := st.KeyFocus && !st.hadKeyFocus && st.updated // the first update gains nothing
	st.hadKeyFocus, st.updated = st.KeyFocus, true
	st.anyKey, keyWent = takePresses(s.Keys[:], st.staleKeys[:], st.keyJust[:], st.keys[:], st.KeyFocus, gained)
	st.anyButton, padWent = takePresses(s.Buttons[:], st.staleButtons[:], st.buttonJust[:], st.buttons[:], st.KeyFocus, gained)
	return keyWent, st.updateAxes(s) || padWent
}

// takePresses takes what the devices hold down, keys or buttons, into
// held and just, those that went down this update, with the key focus:
// one held as the focus was gained stays stale, up, until let go. It
// reports whether any is held, and whether one went down.
func takePresses(down, stale, just, held []bool, focus, gained bool) (anyHeld, went bool) {
	for i, p := range down {
		if gained {
			stale[i] = p
		}
		stale[i] = stale[i] && p
		p = p && focus && !stale[i]
		just[i] = p && !held[i]
		held[i] = p
		anyHeld = anyHeld || p
		went = went || just[i]
	}
	return anyHeld, went
}

// updateAxes takes the gamepads' sticks, with the key focus, reporting
// whether one was pushed past its Press (Stick).
func (st *State) updateAxes(s *Snapshot) (pushedPast bool) {
	st.anyAxis = false
	stick := st.Stick()
	for a, v := range s.Axes {
		if !st.KeyFocus {
			v = 0
		}
		st.axes[a] = v
		st.anyAxis = st.anyAxis || v != 0
		pushed := stick.Points(math.Abs(v), false)
		pushedPast = pushedPast || pushed && !st.axesPushed[a]
		st.axesPushed[a] = pushed
	}
	return pushedPast
}

// WithholdKeys has the keyboard, the text typed and the gamepads read as
// untouched for the rest of this update, as without the key focus, the
// commands too: the UI acts on them itself, as on those moving a window
// (ebitenui.UI.MoveWindowByKeys). A key held on reads as held again in the
// next update, not as pressed anew.
func (st *State) WithholdKeys() {
	if st != nil {
		st.withheld = true
	}
}

// AfterUpdate forgets what this frame typed, turned and scrolled, and gives
// back the keys withheld (WithholdKeys). The UI calls it as its update ends.
func (st *State) AfterUpdate() {
	st.withheld = false
	st.chars = st.chars[:0]
	st.wheelX, st.wheelY, st.scrollX, st.scrollY = 0, 0, 0, 0
	if st.updater != nil {
		st.updater.AfterUpdate()
	}
}

// updateTouches takes the fingers, reporting whether they place the
// pointer this frame, the frame a touch lifts in included. The frame after
// a touch lifts, its gesture ends, and the pointer leaves the screen,
// unless kept as a hover; on a platform with a mouse, the mouse then
// places it.
func (st *State) updateTouches(s *Snapshot) bool {
	st.touchCount = len(s.Touches)
	st.updatePair(s)
	switch {
	case st.touchCount > 0:
		if !st.touched { // a new touch
			st.touchGesture, st.keepTouchHover = false, false
		}
		st.touched = true
		st.touchGesture = st.touchGesture || st.touchCount > 1
		st.mouse = [ebiten.MouseButtonMax + 1]bool{ebiten.MouseButtonLeft: true}
		st.cursor = st.toUI(s.Touches[0].At)
		return true
	case st.touched: // lifted: released where it was
		st.touched = false
		st.mouse = [ebiten.MouseButtonMax + 1]bool{}
		st.lifted = true
		return true
	}
	if st.lifted {
		st.touchGesture = false // the touch is over: the mouse clicks again
		if !st.keepTouchHover {
			st.cursor = image.Pt(-1, -1) // with a mouse, the mouse puts it back
		}
	}
	st.lifted = false
	return false
}

// updatePair measures how the first two fingers moved since the frame
// before, when the same two were down then: how much they spread apart, as
// a ratio, and how far their midpoint moved.
func (st *State) updatePair(s *Snapshot) {
	st.touchPinch, st.touchPanX, st.touchPanY = 1, 0, 0
	if len(s.Touches) < 2 {
		st.paired = false
		return
	}
	ids := [2]ebiten.TouchID{s.Touches[0].ID, s.Touches[1].ID}
	at := [2]image.Point{st.toUI(s.Touches[0].At), st.toUI(s.Touches[1].At)}
	if st.paired && ids == st.pairIDs {
		if before := spread(st.pair); before > 0 {
			st.touchPinch = spread(at) / before
		}
		st.touchPanX = float64(at[0].X+at[1].X-st.pair[0].X-st.pair[1].X) / 2
		st.touchPanY = float64(at[0].Y+at[1].Y-st.pair[0].Y-st.pair[1].Y) / 2
	}
	st.pair, st.pairIDs, st.paired = at, ids, true
}

func spread(p [2]image.Point) float64 {
	return math.Hypot(float64(p[1].X-p[0].X), float64(p[1].Y-p[0].Y))
}

// SetScreenTransform has the positions read from the devices, in the
// screen's pixels, mapped back through g, the transform the UI's image is
// drawn to the screen with, into the UI's pixels; the identity, or a
// transform that can't be undone, maps nothing.
func (st *State) SetScreenTransform(g ebiten.GeoM) {
	if st == nil || g == st.screen {
		return
	}
	st.screen, st.inverse = g, g
	st.mapped = g != (ebiten.GeoM{}) && g.IsInvertible()
	if st.mapped {
		st.inverse.Invert()
	}
}

func (st *State) toUI(p image.Point) image.Point {
	if !st.mapped {
		return p
	}
	fx, fy := st.inverse.Apply(float64(p.X), float64(p.Y))
	return image.Pt(int(math.Floor(fx)), int(math.Floor(fy)))
}

// SetCursorUpdater has u give the pointer and the cursor's images in place
// of the devices: a gamepad's virtual pointer, say; nil for the devices.
func (st *State) SetCursorUpdater(u CursorUpdater) {
	if st != nil {
		st.updater = u
	}
}

// MouseButtonPressed reports whether mouse button b is down.
func (st *State) MouseButtonPressed(b ebiten.MouseButton) bool {
	if st == nil || b < 0 || int(b) >= len(st.mouse) {
		return false
	}
	if st.updater != nil {
		return st.updater.MouseButtonPressed(b)
	}
	return st.mouse[b]
}

// MouseButtonJustPressed reports whether mouse button b went down this frame.
func (st *State) MouseButtonJustPressed(b ebiten.MouseButton) bool {
	if st == nil || b < 0 || int(b) >= len(st.mouse) {
		return false
	}
	if st.updater != nil {
		return st.updater.MouseButtonJustPressed(b)
	}
	return st.justPressed[b]
}

// MouseButtonJustReleased reports whether mouse button b was let go this
// frame.
func (st *State) MouseButtonJustReleased(b ebiten.MouseButton) bool {
	if st == nil || b < 0 || int(b) >= len(st.mouse) {
		return false
	}
	if st.updater != nil {
		return st.updater.MouseButtonJustReleased(b)
	}
	return st.justReleased[b]
}

// MouseButtonPressedLayer reports whether mouse button b is down with the
// pointer on layer l.
func (st *State) MouseButtonPressedLayer(b ebiten.MouseButton, l *Layer) bool {
	x, y := st.CursorPosition()
	return st.MouseButtonPressed(b) && l.ActiveFor(x, y, LayerEventTypeMouseButton)
}

// MouseButtonJustPressedLayer reports whether mouse button b went down this
// frame with the pointer on layer l.
func (st *State) MouseButtonJustPressedLayer(b ebiten.MouseButton, l *Layer) bool {
	x, y := st.CursorPosition()
	return st.MouseButtonJustPressed(b) && l.ActiveFor(x, y, LayerEventTypeMouseButton)
}

// MouseButtonJustReleasedLayer reports whether mouse button b was let go
// this frame with the pointer on layer l.
func (st *State) MouseButtonJustReleasedLayer(b ebiten.MouseButton, l *Layer) bool {
	x, y := st.CursorPosition()
	return st.MouseButtonJustReleased(b) && l.ActiveFor(x, y, LayerEventTypeMouseButton)
}

// PointerAway sends the pointer away, as the UI does as keys or a
// gamepad navigate, so only the focus shows: it reads off the screen,
// hovering nothing, until the mouse moves, a button of it goes down or the
// wheel turns; a finger puts it where it touches. With a mouse button
// held, as in a drag, it stays.
func (st *State) PointerAway() {
	if st == nil || st.updater != nil || held(&st.mouse) {
		return
	}
	st.away = true
	st.cursor = image.Pt(-1, -1)
}

// PointerIsAway reports whether the pointer is sent away (PointerAway):
// keys or a gamepad navigate, and only the focus shows where the player
// is.
func (st *State) PointerIsAway() bool { return st != nil && st.away }

// held reports whether any of the mouse buttons is down.
func held(mouse *[ebiten.MouseButtonMax + 1]bool) bool {
	for _, down := range mouse {
		if down {
			return true
		}
	}
	return false
}

// CursorPosition returns where the pointer is, in the UI's pixels; (-1, -1)
// off the screen, as after a tap on a touch screen.
func (st *State) CursorPosition() (int, int) {
	if st == nil {
		return -1, -1
	}
	if st.updater != nil {
		return st.updater.CursorPosition()
	}
	return st.cursor.X, st.cursor.Y
}

// Wheel returns how far the wheel turned this frame, in its own units.
func (st *State) Wheel() (float64, float64) {
	if st == nil {
		return 0, 0
	}
	return st.wheelX, st.wheelY
}

// ScrollDelta returns how far the wheel or the touchpad scrolled this
// frame, in device-independent pixels, as the platform's settings have it.
func (st *State) ScrollDelta() (float64, float64) {
	if st == nil {
		return 0, 0
	}
	return st.scrollX, st.scrollY
}

// WheelLayer returns how far the wheel turned this frame with the pointer
// on layer l, and nothing elsewhere.
func (st *State) WheelLayer(l *Layer) (float64, float64) {
	x, y := st.CursorPosition()
	if !l.ActiveFor(x, y, LayerEventTypeWheel) {
		return 0, 0
	}
	return st.Wheel()
}

// Chars returns a copy of the text typed this frame, with the key focus.
func (st *State) Chars() []rune {
	if !st.keysRead() {
		return nil
	}
	return slices.Clone(st.chars)
}

// keysRead reports whether the keys and gamepads read as they are: with a
// State, the keys not withheld (WithholdKeys).
func (st *State) keysRead() bool { return st != nil && !st.withheld }

// KeyPressed reports whether key k is down, with the key focus.
func (st *State) KeyPressed(k ebiten.Key) bool {
	return st.keysRead() && k >= 0 && int(k) < len(st.keys) && st.keys[k]
}

// KeyJustPressed reports whether key k went down this frame, with the key
// focus.
func (st *State) KeyJustPressed(k ebiten.Key) bool {
	return st.keysRead() && k >= 0 && int(k) < len(st.keys) && st.keyJust[k]
}

// AnyKeyPressed reports whether a key is down, with the key focus.
func (st *State) AnyKeyPressed() bool { return st.keysRead() && st.anyKey }

// GamepadButtonPressed reports whether a gamepad with the standard layout
// holds button b, with the key focus.
func (st *State) GamepadButtonPressed(b ebiten.StandardGamepadButton) bool {
	return st.keysRead() && b >= 0 && int(b) < len(st.buttons) && st.buttons[b]
}

// GamepadButtonJustPressed reports whether button b went down this frame on
// a gamepad with the standard layout, with the key focus.
func (st *State) GamepadButtonJustPressed(b ebiten.StandardGamepadButton) bool {
	return st.keysRead() && b >= 0 && int(b) < len(st.buttons) && st.buttonJust[b]
}

// GamepadAxis returns axis a as the gamepad pushing it furthest has it,
// from -1 to 1, with the key focus.
func (st *State) GamepadAxis(a ebiten.StandardGamepadAxis) float64 {
	if !st.keysRead() || a < 0 || int(a) >= len(st.axes) {
		return 0
	}
	return st.axes[a]
}

// TouchCount returns how many fingers are on the screen.
func (st *State) TouchCount() int {
	if st == nil {
		return 0
	}
	return st.touchCount
}

// TouchGesture reports whether the touch going on, or the one that just
// lifted, is a gesture, which clicks nothing: one that has had two fingers
// or more, or that the game made one (SetTouchGesture).
func (st *State) TouchGesture() bool { return st != nil && st.touchGesture }

// SetTouchGesture makes the touch going on a gesture, which clicks nothing
// as it lifts: for a game that takes a touch for a gesture of its own, as
// a press held on its map.
func (st *State) SetTouchGesture() {
	if st != nil {
		st.touchGesture = true
	}
}

// KeepTouchHover keeps the pointer where the touch going on lifts, as a
// hover, as a long press that opened a tooltip does.
func (st *State) KeepTouchHover() {
	if st != nil {
		st.keepTouchHover = true
	}
}

// TouchPinch returns how much the first two fingers spread apart since the
// frame before, as a ratio: 1 unless the same two were down in both.
func (st *State) TouchPinch() float64 {
	if st == nil {
		return 1
	}
	return st.touchPinch
}

// TouchPan returns how far the midpoint of the first two fingers moved
// since the frame before, in pixels; nothing unless the same two were down
// in both.
func (st *State) TouchPan() (float64, float64) {
	if st == nil {
		return 0, 0
	}
	return st.touchPanX, st.touchPanY
}

// TouchCenter returns the midpoint of the first two fingers, in the UI's
// pixels, and whether two are down.
func (st *State) TouchCenter() (x, y float64, ok bool) {
	if st == nil || !st.paired {
		return 0, 0, false
	}
	p := st.pair
	return float64(p[0].X+p[1].X) / 2, float64(p[0].Y+p[1].Y) / 2, true
}

// LastDevice is the device the player last used: the gamepad from when
// one of its buttons goes down or its stick is pushed past its Press
// (StickSettings), the keyboard and mouse from when a key or a mouse
// button goes down, the wheel turns, the pointer moves or the last gamepad
// is disconnected, and before either. Held, a key or a button changes
// nothing. A game that follows the device itself sets it (SetLastDevice).
func (st *State) LastDevice() Device {
	if st == nil {
		return DeviceKeyboardMouse
	}
	return st.device
}

// SetLastDevice makes d the device the player last used, for a game that
// follows the device itself, by rules of its own (ebitenui.UI.Device). It
// stands until an update works the device out again from its input.
func (st *State) SetLastDevice(d Device) {
	if st != nil {
		st.device = d
	}
}

// Pads is how many gamepads with the standard layout are connected.
func (st *State) Pads() int {
	if st == nil {
		return 0
	}
	return st.pads
}

// PadConnected reports whether a gamepad was connected this update, and
// PadDisconnected whether one was disconnected, for telling the player.
func (st *State) PadConnected() bool { return st != nil && st.pads > st.padsBefore }

// PadDisconnected reports whether a gamepad was disconnected this update.
func (st *State) PadDisconnected() bool { return st != nil && st.pads < st.padsBefore }

// WindowFocused reports whether the game's window had the focus this frame:
// not while it is minimized or another window is in front. What the UI
// times by itself, as a notice's time on screen, waits while it hasn't.
func (st *State) WindowFocused() bool { return st == nil || !st.unfocused }

// SetHovered marks the UI hovered this frame: the pointer on one of its
// widgets. Widgets call it as they draw.
func (st *State) SetHovered() {
	if st != nil {
		st.hovered = true
	}
}

// Hovered reports whether the pointer was on one of the UI's widgets as it
// last drew: a game passes the pointer to the world under it only when not.
func (st *State) Hovered() bool { return st != nil && st.hoveredDrawn }

// SetCursorShape sets the cursor's shape the UI wishes this frame, one of
// the Cursor names; each update starts it over at CursorDefault.
func (st *State) SetCursorShape(name string) {
	if st != nil {
		st.cursorShape = name
	}
}

// CursorShape returns the cursor's shape the UI wishes.
func (st *State) CursorShape() string {
	if st == nil || st.cursorShape == "" {
		return CursorDefault
	}
	return st.cursorShape
}

// SetCursorImage has the cursor drawn with an image of the UI's for shape
// name, offset from the pointer, in place of the system's shape.
func (st *State) SetCursorImage(name string, img *ebiten.Image, offset image.Point) {
	if st == nil {
		return
	}
	if st.cursorImages == nil {
		st.cursorImages, st.cursorOffsets = map[string]*ebiten.Image{}, map[string]image.Point{}
	}
	st.cursorImages[name], st.cursorOffsets[name] = img, offset
}

// Size returns the size of the screen the UI last drew on.
func (st *State) Size() image.Point {
	if st == nil {
		return image.Point{}
	}
	return st.size
}

// Draw takes the screen the UI draws on this frame. The UI calls it as its
// draw begins.
func (st *State) Draw(screen *ebiten.Image) {
	st.size = screen.Bounds().Max
	if st.updater != nil {
		st.updater.Draw(screen)
	}
}

// AfterDraw keeps whether the UI was hovered as it drew, and, when manage,
// sets the system's cursor to the shape the UI wishes, or draws its image
// for it. The UI calls it as its draw ends.
func (st *State) AfterDraw(screen *ebiten.Image, manage bool) {
	st.hoveredDrawn = st.hovered
	if st.updater != nil {
		st.updater.AfterDraw(screen)
	}
	if !manage {
		return
	}
	x, y := st.CursorPosition()
	if x < 0 || y < 0 || x > st.size.X || y > st.size.Y {
		return // off the screen
	}
	shape := st.CursorShape()
	img, offset := st.cursorImages[shape], st.cursorOffsets[shape]
	if st.updater != nil {
		img, offset = st.updater.GetCursorImage(shape), st.updater.GetCursorOffset(shape)
	}
	if img != nil {
		if ebiten.CursorMode() != ebiten.CursorModeHidden {
			ebiten.SetCursorMode(ebiten.CursorModeHidden)
		}
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Translate(float64(x+offset.X), float64(y+offset.Y))
		screen.DrawImage(img, op)
		return
	}
	mode := ebiten.CursorModeVisible
	if shape == CursorNone {
		mode = ebiten.CursorModeHidden
	} else {
		ebiten.SetCursorShape(systemShape(shape))
	}
	if ebiten.CursorMode() != mode {
		ebiten.SetCursorMode(mode)
	}
}

// systemShape is the system's cursor shape for one a UI wishes: the
// default for one the system has none for.
func systemShape(shape string) ebiten.CursorShapeType {
	switch shape {
	case CursorEWResize:
		return ebiten.CursorShapeEWResize
	case CursorNSResize:
		return ebiten.CursorShapeNSResize
	case CursorNWSEResize:
		return ebiten.CursorShapeNWSEResize
	case CursorNESWResize:
		return ebiten.CursorShapeNESWResize
	case CursorMove:
		return ebiten.CursorShapeMove
	case CursorNotAllowed:
		return ebiten.CursorShapeNotAllowed
	case CursorText:
		return ebiten.CursorShapeText
	case CursorCrosshair:
		return ebiten.CursorShapeCrosshair
	case CursorPointer:
		return ebiten.CursorShapePointer
	default:
		return ebiten.CursorShapeDefault
	}
}
