package ebitenui

import (
	"image"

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

	shared  sharedState        // what its widgets share, made as first asked (state)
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
	c := u.state().Changes()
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
func (u *UI) Input() *input.State { return u.state().Input() }

// Hovered reports whether the pointer was on one of the UI's widgets as it
// last drew: a game passes the pointer to its world only when not.
func (u *UI) Hovered() bool { return u.state().Input().Hovered() }

// tellDevices tells DeviceHandler of a switch of device and
// GamepadsHandler of a gamepad connected or disconnected this update.
func (u *UI) tellDevices() {
	in := u.state().Input()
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
		u.state().Attach(u.Container.GetWidget())
	}
	u.state().SetTextCache(u.TextCache)
	u.state().SetWheel(u.Wheel)
	u.state().SetDrag(u.Drag)
	in := u.state().Input()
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
		u.state().Input().PointerAway()
	}
	u.stepKeyMove()

	// The focus moves on from a widget disabled, hidden or gone from the UI.
	if f := u.focusedWidget; f != nil && (f.GetWidget().IsDisabled() || !f.GetWidget().IsVisible() || !u.holds(f.GetWidget())) {
		u.ChangeFocus(widget.FocusNext)
	}
	u.state().BeginUpdate(u.focusedWidget)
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
	if u.updObj.CloseEphemeralWindows {
		u.closeEphemeralWindows(0)
	}
	clicked = u.updateWindows(u.updating[under:], clicked)
	clear(u.updating) // holding no window closed
	u.raise(clicked)

	u.actOnActionsLeft()
	u.state().Queue().Run()
}

func (u *UI) resetUpdateObject() {
	// Reset update object
	if u.updObj == nil {
		u.updObj = &widget.UpdateObject{}
	}

	u.updObj.CloseEphemeralWindows = false
	u.updObj.DebugMode = u.debugMode
	u.updObj.Actions = &u.navigation.actions
	u.updObj.DoubleClick = u.DoubleClick
	u.updObj.Repeat = u.Repeat
}

// Draw renders u onto screen. This function should be called in the Ebiten Draw function.
func (u *UI) Draw(screen *ebiten.Image) {
	u.setTheme()
	in := u.state().Input()
	in.Draw(screen)
	defer in.AfterDraw(screen, u.ManageCursor)
	u.state().DropDeferred()
	x, y := screen.Bounds().Dx(), screen.Bounds().Dy()
	rect := image.Rect(0, 0, x, y)
	u.state().SetScreen(rect)
	u.setupInputLayers()
	if changed := u.retheme || len(u.state().Relayouts()) > 0 || rect != u.Container.GetWidget().Rect; changed {
		u.relayout()
		u.Container.SetLocation(rect)
		u.settle()
	}
	u.render(screen)
	// Render elements that pop up (like combobox) on top of everything else
	u.state().RenderDeferred(screen)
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

// SetDebugMode enables or disables DebugMode which shows the
// margins of the Widgets when hovering the cursor on them.
func (u *UI) SetDebugMode(dm bool) {
	u.debugMode = dm
}

// GetDebugMode reports whether DebugMode is on.
func (u *UI) GetDebugMode() bool {
	return u.debugMode
}
