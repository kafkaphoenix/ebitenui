package ebitenui

import (
	"cmp"
	"image"
	"slices"

	"github.com/ebitenui/ebitenui/event"
	"github.com/ebitenui/ebitenui/input"
	"github.com/ebitenui/ebitenui/widget"

	"github.com/hajimehoshi/ebiten/v2"
)

// UI encapsulates a complete user interface that can be rendered onto the screen.
// A game may run several, each with input, focus and windows of its own
// (UpdateFrom): one keeps no press or pointer from another, so windows that
// stack and share the focus belong in one UI.
type UI struct {
	// Container is the root container of the UI hierarchy.
	Container widget.Containerer
	// DisableDefaultFocus, when true, has the FocusNext and FocusPrevious
	// commands, Tab and Shift+Tab by default, move no focus.
	DisableDefaultFocus bool

	// Bindings are the keys, gamepad buttons and sticks that give each
	// command the UI and its widgets act on (input.Command): nil, unset, for
	// input.DefaultBindings. The UI only reads them, as each update begins,
	// so a change to the table takes effect then: a game that lets the
	// player rebind keeps its own bindings, saves them and checks them for
	// clashes, and fills this table from them. Each UI has its own.
	Bindings *input.Bindings

	// GamepadFocus, when true, lets the gamepads with the standard layout
	// navigate, their bindings giving commands: by default their D-pad and
	// left stick give the direction actions, as the arrow keys do, and their
	// bottom face button, A on an Xbox pad or cross on a PlayStation one, the
	// Activate action (widget.Action), and their Menu button, the right one
	// in their middle, the Menu action, as the context-menu key does. The
	// focused widget takes those it acts on:
	// a list moves through its entries, a slider its handle. A gamepad's
	// direction it leaves moves the focus (ChangeFocus), an Activate it
	// leaves activates it (ActivateFocused), a Menu opens its context menu;
	// a key's direction moves the focus with DirectionKeysFocus on. A button
	// pressed on two gamepads at once acts once.
	//
	// A context menu the keys or a gamepad open has the focus on its first
	// widget, and gives it back as it closes. One that closes on a click
	// (WindowCloseClick) closes too as a key or a gamepad chooses in it.
	GamepadFocus bool

	// DirectionKeysFocus, when true, has a direction from the keys, by
	// default the arrow keys, that the focused widget leaves move the focus
	// (ChangeFocus), as a gamepad's does; not while typing (Typing), the
	// arrow keys moving the caret.
	DirectionKeysFocus bool

	// Repeat tells how a press held repeats (widget.RepeatSettings): a
	// direction, from a key or a gamepad, moving the focus or a slider, and
	// a press on a slider's track; nil, unset, for widget.DefaultRepeat.
	Repeat *widget.RepeatSettings

	// DoubleClick tells which two clicks on a widget make a double click
	// (widget.DoubleClickSettings): nil, unset, for widget.DefaultDoubleClick;
	// settings with an Interval of 0 turn double clicks off. A game may offer
	// the player its own.
	DoubleClick *widget.DoubleClickSettings

	// Wheel tells how far the wheel and a touchpad scroll content
	// (widget.WheelSettings): nil, unset, for widget.DefaultWheel. A game
	// may offer the player a scroll speed.
	Wheel *widget.WheelSettings

	// Drag tells when a press becomes a drag, of a scroll view's content
	// or a carousel's or toast's swipe, and how content flung by one slows
	// (widget.DragSettings): nil, unset, for widget.DefaultDrag. A game may
	// offer the player a larger start for touch screens.
	Drag *widget.DragSettings

	// Stick tells what a gamepad's sticks do by how far they are pushed
	// (input.StickSettings): how far a direction or a command bound to a
	// stick needs it pushed, and lets it go, and how fast it scrolls; nil,
	// unset, for input.DefaultStick. A game may offer the player its own,
	// as a worn stick drifts off its middle.
	Stick *input.StickSettings

	// KeyFocus is whether the UI takes the keyboard, typed text and the
	// gamepads' buttons and sticks, and navigates by them: off by default,
	// the game gives it to the UI that should, one of several side by side.
	// The pointer and the fingers a UI takes either way.
	KeyFocus bool

	// ManageCursor has the UI set the system's cursor to the shape its
	// widgets wish, or draw its image for it: off by default, the game
	// gives it to the UI that should, as the one under the pointer.
	ManageCursor bool

	// CursorUpdater, when set, gives the UI's pointer and its cursor's
	// images in place of the devices.
	CursorUpdater input.CursorUpdater

	// TextCache, when true, has the texts draw from images of themselves.
	// Each Text draws its glyphs into an image when what it shows changes
	// (its label, face, color, shadow, padding, alignment, width when
	// centered or aligned at the end, a hovered link) and draws that image
	// every frame: one draw instead of one per glyph. The images share 1024
	// by 1024 pages, the UI's, textures of their own outside Ebitengine's
	// atlases, so their draws batch and GPU memory grows a page at a time
	// (4 MiB); a text taller than 256 pixels or wider than a page gets a
	// texture of its own, and one over 2048 pixels on a side still draws
	// glyph by glyph. It covers every Text, those inside buttons, labels
	// and lists too. Set it before the interface is first drawn.
	TextCache bool

	// ScreenTransform is the transform a game draws the interface with onto
	// the screen, when it draws the interface on an image of its own and
	// draws that image enlarged or moved: a pixel-art interface drawn small
	// and scaled up, or one drawn into a part of the screen. The pointer and
	// the fingers, read in the screen's pixels, are mapped back through it
	// to the interface's, so the widgets take them where they show. The
	// zero GeoM, the identity, for an interface drawn straight on the
	// screen; one that can't be undone, a scale of 0, maps nothing.
	//
	//	small := ebiten.NewImage(w/3, h/3)
	//	ui.Draw(small)
	//	var op ebiten.DrawImageOptions
	//	op.GeoM.Scale(3, 3)
	//	screen.DrawImage(small, &op)
	//	ui.ScreenTransform = op.GeoM
	ScreenTransform ebiten.GeoM

	// DeviceHandler, when set, is called as the player switches device
	// (input.State.LastDevice): what the game shows for the device in hand,
	// its own hints and controls, follows then; the UI's prompts follow by
	// themselves. GamepadsHandler is called as a gamepad connects, connected
	// true, or disconnects, with how many are connected now.
	DeviceHandler   func(device input.Device)
	GamepadsHandler func(pads int, connected bool)

	// Device, when set, gives the device the player last used, asked each
	// update, for a game that follows the device itself, as by its own
	// bindings: Input().LastDevice is it, and the UI's prompts and
	// DeviceHandler follow it. Unset, the UI works the device out from its
	// own input, which takes keys and gamepads only with KeyFocus.
	Device func() input.Device

	// BackHandler, when set, is called for a Back action no widget takes:
	// by default Escape, or with GamepadFocus on a gamepad's right face
	// button, B on an Xbox pad or circle on a PlayStation one. Closing a menu or a window is
	// the usual answer. An open list combo button takes Back and closes; an
	// open context menu closes, or else the newest dismissible toast showing
	// is dismissed (widget.ToastOpts.Dismissible), or else the window
	// holding the focus closes if the player can close it
	// (widget.Window.Closable), and BackHandler is not called.
	BackHandler func()

	// OnScreenKeyboard, when set, opens for a gamepad's Activate on a focused
	// text input instead of submitting it: in a modal window across the
	// bottom of the screen, focused on its first key, typing into the input.
	// Done or Back closes it and gives the focus back to the input.
	OnScreenKeyboard *widget.OnScreenKeyboard

	// If true the default relayering of Windows will be disabled
	DisableWindowRelayering bool

	// This exposes a Render call before the Container is drawn,
	// but after the Windows with DrawLayer < 0 are drawn.
	PreRenderHook widget.RenderFunc

	// This exposes a Render call after the Container is drawn,
	// but before the Windows with DrawLayer >= 0 (all by default) are drawn.
	PostRenderHook widget.RenderFunc

	// Theme settings
	PrimaryTheme  *widget.Theme
	previousTheme *widget.Theme

	// DarkTheme and LightTheme, when either is set, make the UI follow the
	// system's color mode: PrimaryTheme becomes DarkTheme while the system
	// is dark, LightTheme while it is light or doesn't say, or the one
	// given when only one is. The UI reads the mode as it starts and then
	// every half second. The themes are the caller's own, so changing one
	// changes no other UI.
	DarkTheme, LightTheme *widget.Theme
	colorMode             func() ebiten.ColorMode // the system's, or a test's
	modeIn                int                     // updates until the mode is read again

	focusedWidget widget.Focuser
	inputLayerers []input.Layerer
	over          overWindows // the container's input over the windows drawn under it
	windows       []*widget.Window
	updating      []*widget.Window              // the windows open as the update began (Update)
	opened        map[*widget.Window]openWindow // what the UI keeps of each window AddWindow added, while it is in it

	previousContainer          widget.Containerer
	previousRemoveHandlerFuncs []event.RemoveHandlerFunc
	navigation                 navigation
	keyboardWindow             *widget.Window // the window OnScreenKeyboard opens in
	contextMenu                contextMenu    // the context menu open
	keyMove                    keyMove        // the window the keys move
	updObj                     *widget.UpdateObject

	debugMode bool

	state   widget.UIState     // what its widgets share: their changes, the presses taken over
	changes uint64             // the changes its widgets made by themselves, as Changed last saw them
	themed  widget.Containerer // the container last given the UI's theme
	retheme bool               // a theme given since the UI last laid out: every tree laid out again, sizes changed with it
	snap    input.Snapshot     // the devices, read each update
	device  input.Device       // the device last told of (DeviceHandler)
}

// Changed reports whether widgets changed the interface's picture by
// themselves since the last call: a text input's caret blinking, a
// tooltip showing or going, a GIF's next frame, a window's transition, a
// list gliding on after a drag, a loading indicator's band moving, spinner
// turning or next tip, a carousel's slide, a toast fading or going, a
// marquee scrolling a pixel, a canvas marked changed (Canvas.MarkChanged). A game that draws only
// frames that show something new draws then; what its own code changes
// and the player's input it knows itself.
func (u *UI) Changed() bool {
	c := u.state.Changes()
	changed := c != u.changes
	u.changes = c
	return changed
}

// Update updates u, reading the devices for it: call it in the game's
// Update. A game with several UIs may read the devices once and give them
// to each (UpdateFrom).
func (u *UI) Update() {
	u.snap.Read()
	u.UpdateFrom(&u.snap)
}

// Input returns the UI's input: what it made of the devices this frame,
// whether it is hovered, the cursor's shape it wishes.
func (u *UI) Input() *input.State { return u.state.Input() }

// Hovered reports whether the pointer was on one of the UI's widgets as it
// last drew: a game passes the pointer to its world only when not.
func (u *UI) Hovered() bool { return u.state.Input().Hovered() }

// tellDevices tells DeviceHandler of a switch of device and
// GamepadsHandler of a gamepad connected or disconnected this update.
func (u *UI) tellDevices() {
	in := u.state.Input()
	if d := in.LastDevice(); d != u.device {
		u.device = d
		if u.DeviceHandler != nil {
			u.DeviceHandler(d)
		}
	}
	if u.GamepadsHandler != nil && (in.PadConnected() || in.PadDisconnected()) {
		u.GamepadsHandler(in.Pads(), in.PadConnected())
	}
}

// UpdateFrom updates u as Update does, from s, the devices this frame, read
// once for every UI of the game (input.Snapshot.Read): each works out what
// changed for itself, so each sees every press once.
func (u *UI) UpdateFrom(s *input.Snapshot) {
	if u.Container != nil {
		u.Container.GetWidget().SetUIState(&u.state)
	}
	u.state.SetTextCache(u.TextCache)
	u.state.SetWheel(u.Wheel)
	u.state.SetDrag(u.Drag)
	in := u.state.Input()
	in.KeyFocus = u.KeyFocus
	in.GamepadCommands = u.GamepadFocus
	in.SetBindings(u.Bindings)
	in.SetStick(u.Stick)
	in.SetScreenTransform(u.ScreenTransform)
	in.SetCursorUpdater(u.CursorUpdater)
	in.Update(s)
	if u.Device != nil {
		in.SetLastDevice(u.Device())
	}
	defer in.AfterUpdate()
	u.followColorMode()
	u.tellDevices()

	if u.previousContainer == nil || u.previousContainer != u.Container {
		for _, removeHandler := range u.previousRemoveHandlerFuncs {
			removeHandler()
		}
		u.previousRemoveHandlerFuncs = []event.RemoveHandlerFunc{
			u.Container.GetWidget().ContextMenuEvent.AddHandler(event.WrapHandler(u.handleContextMenu)),
			u.Container.GetWidget().FocusEvent.AddHandler(event.WrapHandler(u.handleFocusEvent)),
			u.Container.GetWidget().ToolTipEvent.AddHandler(event.WrapHandler(u.handleToolTipEvent)),
			u.Container.GetWidget().DragAndDropEvent.AddHandler(event.WrapHandler(u.handleDragAndDropEvent)),
		}
		u.previousContainer = u.Container
		u.Container.RequestRelayout() // changed while out of the UI, maybe
		// Close all Ephemeral Windows (tooltip/dnd/etc).
		u.closeEphemeralWindows(0)
	}
	u.setTheme()
	u.handleFocusChangeRequest()
	u.giveActions()
	if u.navigation.moved { // keys or a gamepad move through the UI: the pointer's hover goes
		u.state.Input().PointerAway()
	}
	u.stepKeyMove()

	// The focus moves on from a widget disabled, hidden or gone from the UI.
	if f := u.focusedWidget; f != nil && (f.GetWidget().IsDisabled() || !f.GetWidget().IsVisible() || !u.holds(f.GetWidget())) {
		u.ChangeFocus(widget.FocusNext)
	}
	u.state.BeginUpdate(u.focusedWidget)
	// Each window open as the update begins updates once, in draw order,
	// though one closes in the update, moving those after it in u.windows:
	// a window closes in its own update on a click out of it, ephemeral ones
	// with it and as the container's child goes. One closed reads nothing
	// as pressed, out of the UI.
	u.updating = append(u.updating[:0], u.windows...)
	under := u.windowsUnder()
	clicked := u.updateWindows(u.updating[:under], nil)

	u.resetUpdateObject()
	u.Container.Update(u.updObj)
	if u.updObj.RelayoutRequested {
		u.Container.RequestRelayout()
	}
	if u.updObj.CloseEphemeralWindows {
		u.closeEphemeralWindows(0)
	}
	clicked = u.updateWindows(u.updating[under:], clicked)
	clear(u.updating) // holding no window closed
	u.raise(clicked)

	u.actOnActionsLeft()
	u.state.Queue().Run()
}

// updateWindows updates windows in turn and returns the last of them
// clicked, or clicked if none was.
func (u *UI) updateWindows(windows []*widget.Window, clicked *widget.Window) *widget.Window {
	for _, w := range windows {
		if u.updateWindow(w) {
			clicked = w
		}
	}
	return clicked
}

// raise moves w, clicked, over the other windows of its draw layer, unless
// the UI keeps their order, w is nil or w closed.
func (u *UI) raise(w *widget.Window) {
	if w == nil || u.DisableWindowRelayering {
		return
	}
	if i := slices.Index(u.windows, w); i >= 0 {
		// Last, the others keeping their order: on top of its draw layer
		// once sorted, under any window of a higher one.
		u.windows = append(slices.Delete(u.windows, i, i+1), w)
		u.SortWindows()
	}
}

// updateWindow updates w, reporting whether it was clicked, to be drawn
// above the others.
func (u *UI) updateWindow(w *widget.Window) bool {
	u.resetUpdateObject()
	w.Update(u.updObj)
	if u.updObj.RelayoutRequested {
		w.RequestRelayout()
	}
	if !w.FocusedWindow {
		return false
	}
	w.FocusedWindow = false
	return true
}

func (u *UI) resetUpdateObject() {
	// Reset update object
	if u.updObj == nil {
		u.updObj = &widget.UpdateObject{}
	}

	u.updObj.RelayoutRequested = false
	u.updObj.CloseEphemeralWindows = false
	u.updObj.DebugMode = u.debugMode
	u.updObj.Actions = &u.navigation.actions
	u.updObj.DoubleClick = u.DoubleClick
	u.updObj.Repeat = u.Repeat
}

// Draw renders u onto screen. This function should be called in the Ebiten Draw function.
func (u *UI) Draw(screen *ebiten.Image) {
	u.setTheme()
	in := u.state.Input()
	in.Draw(screen)
	defer in.AfterDraw(screen, u.ManageCursor)
	u.state.DropDeferred()
	x, y := screen.Bounds().Dx(), screen.Bounds().Dy()
	rect := image.Rect(0, 0, x, y)
	u.state.SetScreen(rect)
	u.setupInputLayers()
	if changed := u.retheme || len(u.state.Relayouts()) > 0 || rect != u.Container.GetWidget().Rect; changed {
		u.relayout()
		u.Container.SetLocation(rect)
		u.settle()
	}
	u.render(screen)
	// Render elements that pop up (like combobox) on top of everything else
	u.state.RenderDeferred(screen)
}

// Layout lays the interface out on a screen width by height pixels, as
// Draw does before it draws, without drawing: after it, every widget in
// its containers, scroll containers, lists, tab books, flip books, text
// areas, open combo buttons and windows, and in widgets of the game's that
// place children (widget.ChildPlacer), is where it will show. A game places
// things by them before the first frame, or right after a change rather
// than a frame later. A widget's own parts, a button's text, are placed as
// it draws. Draw lays out again only what changed since.
func (u *UI) Layout(width, height int) {
	u.setTheme()
	u.relayout()
	rect := image.Rect(0, 0, width, height)
	u.state.SetScreen(rect)
	u.Container.SetLocation(rect)
	u.settle()
}

// settle lays out what changed, and once more what asked, as it was
// placed, for its parents to be laid out again: a text wrapping at another
// width, taller or shorter there, as a window is resized. What asks again
// is laid out as the next frame draws.
func (u *UI) settle() {
	u.retheme = false
	u.placeChildren()
	if len(u.state.Relayouts()) > 0 {
		u.relayout()
		u.placeChildren()
	}
}

// relayout has the trees a widget asked of laid out again before they
// draw (widget.UIState.Relayouts): the container's, or an open window's.
func (u *UI) relayout() {
	for _, top := range u.state.Relayouts() {
		if top == u.Container.GetWidget() {
			u.Container.RequestRelayout()
		} else if w := u.windowHolding(top); w != nil {
			w.RequestRelayout()
		}
	}
	u.state.ForgetRelayouts()
}

// placeChildren lays out what changed since the UI last laid out: every
// widget is where it shows, those in views not drawn yet too.
func (u *UI) placeChildren() {
	widget.PlaceChildren(u.Container)
	for _, w := range u.windows {
		w.PlaceChildren()
	}
}

func (u *UI) setupInputLayers() {
	num := 1
	if len(u.windows) > 0 {
		num += len(u.windows)
	}

	if cap(u.inputLayerers) < num {
		u.inputLayerers = make([]input.Layerer, num)
	}

	clear(u.inputLayerers) // holds no window closed
	u.inputLayerers = u.inputLayerers[:0]
	under := u.windowsUnder()
	for _, w := range u.windows[:under] {
		u.inputLayerers = append(u.inputLayerers, w)
	}
	u.over.u, u.over.under = u, under > 0
	u.inputLayerers = append(u.inputLayerers, &u.over)
	for _, w := range u.windows[under:] {
		u.inputLayerers = append(u.inputLayerers, w)
	}

	u.state.SetupInputLayers(u.inputLayerers)
}

// windowsUnder returns how many windows draw under the container, first in
// the UI's windows: those with a DrawLayer below 0.
func (u *UI) windowsUnder() int {
	n := 0
	for n < len(u.windows) && u.windows[n].DrawLayer < 0 {
		n++
	}
	return n
}

// overWindows sets up the input layers of a UI's container, which draws
// over the windows with a DrawLayer below 0: where one of its widgets
// takes the pointer over such a window, it takes the input there, not the
// window.
type overWindows struct {
	u     *UI
	under bool // windows draw under the container
	layer input.Layer
	// covers' last answer and where, until the next draw sets the layers
	// up again: every widget asks it at the pointer.
	at                 image.Point
	known, coversKnown bool
}

func (o *overWindows) SetupInputLayer(layers *input.Layers) {
	o.known = false
	if o.under {
		if o.layer.ContainsFunc == nil { // made once, kept from frame to frame
			o.layer = input.Layer{DebugLabel: "container over windows", EventTypes: input.LayerEventTypeAll, BlockLower: true, ContainsFunc: o.covers}
		}
		o.u.Container.GetWidget().ElevateToNewInputLayer(layers, &o.layer)
	}
	o.u.Container.SetupInputLayer(layers)
}

// covers reports whether the container is over x, y: off the windows
// drawn under it, or on a widget of its that takes the pointer there.
func (o *overWindows) covers(x, y int) bool {
	if p := image.Pt(x, y); !o.known || p != o.at {
		o.at, o.known, o.coversKnown = p, true, o.coversAt(x, y)
	}
	return o.coversKnown
}

func (o *overWindows) coversAt(x, y int) bool {
	for _, w := range o.u.windows[:o.u.windowsUnder()] {
		if c := w.GetContainer().GetWidget(); c.IsVisible() && c.In(x, y) {
			return widget.TakesPointerAt(o.u.Container, x, y)
		}
	}
	return true
}

func (u *UI) render(screen *ebiten.Image) {
	index := 0
	for ; index < len(u.windows); index++ {
		if u.windows[index].DrawLayer < 0 {
			u.windows[index].Render(screen)
		} else {
			break
		}
	}

	if u.PreRenderHook != nil {
		u.PreRenderHook(screen)
	}

	u.Container.Render(screen)

	if u.PostRenderHook != nil {
		u.PostRenderHook(screen)
	}

	for ; index < len(u.windows); index++ {
		u.windows[index].Render(screen)
	}
}

// followColorMode sets PrimaryTheme to DarkTheme or LightTheme by the
// system's color mode, read every half second, when either is set.
func (u *UI) followColorMode() {
	if u.DarkTheme == nil && u.LightTheme == nil {
		return
	}
	if u.modeIn > 0 {
		u.modeIn--
		return
	}
	u.modeIn = max(1, ebiten.TPS()/2) - 1
	mode := ebiten.SystemColorMode
	if u.colorMode != nil {
		mode = u.colorMode
	}
	th := u.LightTheme
	if th == nil || u.DarkTheme != nil && mode() == ebiten.ColorModeDark {
		th = u.DarkTheme
	}
	u.PrimaryTheme = th
}

// setTheme gives the container and the open windows a theme set since,
// or the container one set since, validating them with it: they are laid
// out again before they next draw, their sizes changed with it.
func (u *UI) setTheme() {
	if u.Container == nil || u.PrimaryTheme == u.previousTheme && u.Container == u.themed {
		return
	}
	u.Container.GetWidget().SetUITheme(u.PrimaryTheme)
	u.previousTheme, u.themed = u.PrimaryTheme, u.Container
	u.Container.Validate()
	u.Container.RequestRelayout()
	for _, w := range u.windows {
		w.GetContainer().GetWidget().SetUITheme(u.PrimaryTheme)
		w.GetContainer().Validate()
		w.RequestRelayout()
	}
	u.retheme = true
}
func (u *UI) handleFocusEvent(a *widget.FocusEventArgs) {
	switch {
	case a.Focused && !a.Widget.IsFocused(): // unfocused since it was fired: the event is stale
	case a.Focused: // New widget focused, taking the focus from the one before
		if u.focusedWidget != nil && u.focusedWidget != a.Widget {
			u.focusedWidget.Focus(false)
		}
		u.focusedWidget = a.Widget
	case a.Widget == u.focusedWidget: // Current widget focus removed
		u.focusedWidget = nil
	case a.Widget == nil: // Clicked out of focusable widgets
		// If we didnt just click on the same widget
		if !u.focusedWidget.GetWidget().In(a.Location.X, a.Location.Y) {
			u.focusedWidget.Focus(false)
			u.focusedWidget = nil
		}
	}
}

func (u *UI) handleToolTipEvent(a *widget.ToolTipEventArgs) {
	a.Window.Ephemeral = true
	if a.Show {
		u.addWindow(a.Window)
	} else {
		u.removeWindow(a.Window)
	}
}

func (u *UI) handleDragAndDropEvent(a *widget.DragAndDropEventArgs) {
	if a.Show {
		if m := u.contextMenu.window; m != nil && !within(a.Source, m.GetContainer().GetWidget()) {
			u.CloseContextMenu() // a finger's long press opened it, then dragged
		}
		a.Window.Ephemeral = true
		a.DnD.AvailableDropTargets = u.getDropTargets()
		u.addWindow(a.Window)
	} else {
		a.DnD.AvailableDropTargets = nil
		u.removeWindow(a.Window)
	}
}

// getDropTargets returns the UI's drop targets: the container's, then each
// window's, bottom to top as their input layers stack, but for windows
// drawn under the container, whose targets the pointer never reaches where
// the container's targets are; below a modal window, none.
func (u *UI) getDropTargets() []widget.HasWidget {
	modal := u.topmostModal()
	var targets []widget.HasWidget
	if modal < 0 {
		targets = u.Container.GetDropTargets()
	}
	for _, w := range u.windows[max(modal, 0):] {
		targets = append(targets, w.GetContainer().GetDropTargets()...)
	}
	return targets
}

// topmostModal returns the index of the topmost modal window shown in the
// UI's windows, -1 for none: a hidden one holds nothing back.
func (u *UI) topmostModal() int {
	for i, w := range slices.Backward(u.windows) {
		if w.Modal && w.GetContainer().GetWidget().IsVisible() {
			return i
		}
	}
	return -1
}

// focusers returns what takes the focus in the UI, in the order it draws:
// the windows under the container, the container, the windows over it;
// with a modal window shown, that window and those over it only.
func (u *UI) focusers() []widget.Focuser {
	if modal := u.topmostModal(); modal >= 0 {
		return windowFocusers(nil, u.windows[modal:])
	}
	under := u.windowsUnder()
	fs := windowFocusers(nil, u.windows[:under])
	fs = append(fs, u.Container.GetFocusers()...)
	return windowFocusers(fs, u.windows[under:])
}

// windowFocusers appends what each of windows holds that takes the focus,
// or the window's own focus stop (widget.Window.FocusStop).
func windowFocusers(to []widget.Focuser, windows []*widget.Window) []widget.Focuser {
	for _, w := range windows {
		n := len(to)
		if to = append(to, w.GetContainer().GetFocusers()...); len(to) > n {
			continue
		}
		if s := w.FocusStop(); s != nil {
			to = append(to, s)
		}
	}
	return to
}

// handleFocusChangeRequest moves the focus on or back as the FocusNext or
// FocusPrevious command goes down, unless DisableDefaultFocus.
func (u *UI) handleFocusChangeRequest() {
	if u.DisableDefaultFocus {
		return
	}
	switch in := u.state.Input(); {
	case in.CommandJustPressed(input.CommandFocusNext):
		u.ChangeFocus(widget.FocusNext)
	case in.CommandJustPressed(input.CommandFocusPrevious):
		u.ChangeFocus(widget.FocusPrevious)
	default:
		return
	}
	u.navigation.tabbed = true
}

// ChangeFocus moves the focus. FocusNext and FocusPrevious follow the tab
// order, round. A direction follows the focused widget's link for it
// (AddFocus) when it has one that can take the focus, and otherwise goes
// to the nearest focusable widget that way, keeping the focus where it is
// when there is none; a widget scrolled out of a view is reached only from
// inside that view. With nothing focused, it goes to the first. The scroll
// containers holding the widget it moves to scroll to show it. It lays out
// first what changed since the UI last drew, so it works from where the
// widgets are.
func (u *UI) ChangeFocus(direction widget.FocusDirection) {
	u.placeChildren()
	fs := u.focusers()
	if direction == widget.FocusNext || direction == widget.FocusPrevious || u.focusedWidget == nil {
		if len(fs) == 0 {
			return
		}
		slices.SortStableFunc(fs, func(a, b widget.Focuser) int { return cmp.Compare(a.TabOrder(), b.TabOrder()) })
		at, n := slices.Index(fs, u.focusedWidget), len(fs)
		switch {
		case at < 0:
			u.focusOn(fs[0])
		case direction == widget.FocusPrevious:
			u.focusOn(fs[(at+n-1)%n])
		default:
			u.focusOn(fs[(at+1)%n])
		}
		return
	}
	next := u.focusedWidget.GetFocus(direction)
	if next == nil || next.GetWidget().IsDisabled() || !next.GetWidget().IsVisible() {
		next = nearestFocuser(u.focusedWidget, direction, fs)
	}
	if next != nil {
		u.focusOn(next)
	}
}

// focusOn moves the focus to f from the widget that had it, and scrolls
// the views f is in to show it.
func (u *UI) focusOn(f widget.Focuser) {
	if u.focusedWidget != nil && u.focusedWidget != f {
		u.focusedWidget.Focus(false)
	}
	f.Focus(true)
	u.focusedWidget = f
	widget.ScrollIntoView(f)
}

// AddWindow adds window w to ui for rendering. It returns a function to remove w from ui.
func (u *UI) AddWindow(w *widget.Window) widget.RemoveWindowFunc {
	return u.AddWindowQuietly(w, true)
}

// AddWindowQuietly adds window w to ui for rendering. It returns a function to remove w from ui.
// This function allows you to specify if you would like it to close any open ephemeralWindows (tooltip/dnd/etc).
func (u *UI) AddWindowQuietly(w *widget.Window, closeEphemeralWindows bool) widget.RemoveWindowFunc {
	if u.addWindow(w) {
		c := w.GetContainer().GetWidget()
		o := openWindow{handlers: []event.RemoveHandlerFunc{
			c.ContextMenuEvent.AddHandler(event.WrapHandler(u.handleContextMenu)),
			c.FocusEvent.AddHandler(event.WrapHandler(u.handleFocusEvent)),
			c.ToolTipEvent.AddHandler(event.WrapHandler(u.handleToolTipEvent)),
			c.DragAndDropEvent.AddHandler(event.WrapHandler(u.handleDragAndDropEvent)),
		}}
		if w.FocusOnOpen != nil {
			o.tookFocus, o.focusBack = true, u.focusedWidget
		}
		if u.opened == nil {
			u.opened = map[*widget.Window]openWindow{}
		}
		u.opened[w] = o

		if w.Modal && u.focusedWidget != nil {
			u.focusedWidget.Focus(false)
		}
		if o.tookFocus {
			u.SetFocusedWidget(w.FocusOnOpen)
		}
		if closeEphemeralWindows {
			// Close all Ephemeral Windows (tooltip/dnd/etc)
			u.closeEphemeralWindows(0)
		}
	}

	return w.GetCloseFunction()
}

// ThemeWindow gives a window the UI's theme, which it takes when it has
// none of its own, and the state the UI's widgets share (widget.UIState),
// and validates its contents with the theme, without opening it: a window
// can be measured so, to place it before it is added. AddWindow does it
// too.
func (u *UI) ThemeWindow(w *widget.Window) {
	if u.PrimaryTheme == nil {
		u.followColorMode() // before the first update: the system's mode's
	}
	w.GetContainer().GetWidget().SetUITheme(u.PrimaryTheme)
	w.GetContainer().GetWidget().SetUIState(&u.state)
	w.GetContainer().Validate()
}

func (u *UI) addWindow(w *widget.Window) bool {
	if u.IsWindowOpen(w) {
		w.Reopen() // a window still on its way out comes back
		return false
	}

	// A window without a theme of its own takes the UI's, and follows it
	// when it changes. The UI hands its theme out here too, for windows
	// added before its first update.
	u.ThemeWindow(w)
	w.RequestRelayout() // changed while closed, maybe

	closeFunc := func() {
		u.removeWindow(w)
	}
	w.SetCloseFunction(closeFunc)

	u.windows = append(u.windows, w)

	u.SortWindows()

	return true
}

// holds reports whether w is in the UI: under its container or an open
// window's.
func (u *UI) holds(w *widget.Widget) bool {
	return u.Container != nil && rootOf(w) == u.Container.GetWidget() || u.windowHolding(w) != nil
}

// windowHolding returns the open window holding w, or nil.
func (u *UI) windowHolding(w *widget.Widget) *widget.Window {
	r := rootOf(w)
	for _, win := range u.windows {
		if win.GetContainer().GetWidget() == r {
			return win
		}
	}
	return nil
}

// rootOf returns the widget at the top of w's tree.
func rootOf(w *widget.Widget) *widget.Widget {
	for w.Parent() != nil {
		w = w.Parent()
	}
	return w
}

func (u *UI) removeWindow(w *widget.Window) {
	i := slices.Index(u.windows, w)
	if i < 0 {
		return
	}
	u.dropWindow(i)
	if !w.Ephemeral {
		u.closeEphemeralWindows(i)
	}
}

// dropWindow takes the window at i out of the UI: what its widgets draw
// through goes back, and it keeps neither the UI's theme, state nor
// handlers, until added again.
func (u *UI) dropWindow(i int) {
	w := u.windows[i]
	u.windows = slices.Delete(u.windows, i, i+1)
	o := u.opened[w]
	delete(u.opened, w)
	if o.tookFocus {
		u.giveFocusBack(w, o.focusBack)
	}
	w.ReleaseBuffers()
	w.GetContainer().GetWidget().SetUITheme(nil)
	w.GetContainer().GetWidget().SetUIState(nil)
	for _, remove := range o.handlers {
		remove()
	}
}

// openWindow is what the UI keeps of a window AddWindow added, while the
// window is in it: its handlers on the window's events and, for a window
// that took the focus as it opened (Window.FocusOnOpen), the widget
// focused before.
type openWindow struct {
	handlers  []event.RemoveHandlerFunc
	tookFocus bool
	focusBack widget.Focuser
}

// giveFocusBack gives the focus back from w, a window going that took it
// as it opened, to back, the widget focused before, unless the focus went
// out of w; a window opened from w gives the focus back there too as it
// goes.
func (u *UI) giveFocusBack(w *widget.Window, back widget.Focuser) {
	root := w.GetContainer().GetWidget()
	in := func(f widget.Focuser) bool { return f != nil && rootOf(f.GetWidget()) == root }
	for other, o := range u.opened {
		if in(o.focusBack) {
			o.focusBack = back
			u.opened[other] = o
		}
	}
	if f := u.focusedWidget; f == nil || in(f) {
		u.SetFocusedWidget(back)
	}
}

// closeEphemeralWindows closes the ephemeral windows (tooltips, drags) from
// index windowIdx up.
func (u *UI) closeEphemeralWindows(windowIdx int) {
	for i := len(u.windows) - 1; i >= windowIdx; i-- {
		if u.windows[i].Ephemeral {
			u.dropWindow(i)
		}
	}
}

// IsWindowOpen reports whether w is open in the UI.
func (u *UI) IsWindowOpen(w *widget.Window) bool {
	return slices.Contains(u.windows, w)
}

// SortWindows orders the UI's windows by DrawLayer again, those on one
// layer keeping their order: for an open window whose DrawLayer changed.
func (u *UI) SortWindows() {
	slices.SortStableFunc(u.windows, func(a, b *widget.Window) int {
		return cmp.Compare(a.DrawLayer, b.DrawLayer)
	})
}

// Typing reports whether the keys typed are a text input's: one shown and
// enabled has the focus, or the on-screen keyboard types into one. A game
// keeps its own keys off meanwhile.
func (u *UI) Typing() bool {
	if k := u.OnScreenKeyboard; k != nil && k.IsOpen() {
		return true
	}
	t, ok := u.focusedWidget.(*widget.TextInput)
	return ok && t.GetWidget().IsVisible() && !t.GetWidget().IsDisabled()
}

// HasFocus reports whether the UI holds the focus: a widget has it, or a
// modal window is open.
func (u *UI) HasFocus() bool {
	for _, v := range slices.Backward(u.windows) {
		if v.Modal {
			return true
		}
	}
	return u.focusedWidget != nil
}

// ClearFocus takes the focus from the widget that has it.
func (u *UI) ClearFocus() {
	if u.focusedWidget != nil {
		u.focusedWidget.Focus(false)
		u.focusedWidget = nil
	}
}

// GetFocusedWidget returns the widget that has the focus, or nil.
func (u *UI) GetFocusedWidget() widget.Focuser {
	return u.focusedWidget
}

// SetFocusedWidget gives focused the focus, taking it from the widget that
// has it; nil only takes it.
func (u *UI) SetFocusedWidget(focused widget.Focuser) {
	if u.focusedWidget != nil {
		u.focusedWidget.Focus(false)
	}

	u.focusedWidget = focused

	if u.focusedWidget != nil {
		u.focusedWidget.Focus(true)
	}
}

// SetDebugMode enables or disables DebugMode which shows the
// margins of the Widgets when hovering the cursor on them.
func (u *UI) SetDebugMode(dm bool) {
	u.debugMode = dm
}

// GetDebugMode reports whether DebugMode is on.
func (u *UI) GetDebugMode() bool {
	return u.debugMode
}
