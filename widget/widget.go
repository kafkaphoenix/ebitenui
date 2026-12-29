package widget

import (
	"image"
	"image/color"
	"slices"
	"time"

	"github.com/ebitenui/ebitenui/event"
	"github.com/ebitenui/ebitenui/input"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// A Widget is an abstraction of a user interface widget, such as a button. Actual widget implementations
// "have" a Widget in their internal structure.
type Widget struct {
	// Rect specifies the widget's position on screen. It is usually not set directly, but a Layouter is
	// used to set the position in relation to other widgets or the space available.
	Rect image.Rectangle

	// mask is the alpha of each of the widget's pixels, row by row, for In
	// to leave out those it shows nothing on; nil for none left out. A
	// button ignoring its transparent pixels fills it.
	mask []byte

	// LayoutData specifies additional optional data for a Layouter that is used to layout this widget's
	// parent container. The exact type depends on the layout being used, for example, GridLayout requires
	// GridLayoutData to be used. Set in place, it takes effect as the container is laid out again,
	// which RelayoutTree has in the frame it comes.
	LayoutData any

	// MinWidth is the least width the widget prefers. A look's MinSize, as
	// a theme's buttons and lists have, sets a least size of its own: the
	// larger counts. Set in place, the widget is laid out for it from its
	// next update, or as it is measured, whichever comes first.
	MinWidth int

	// MinHeight is the least height the widget prefers. A look's MinSize
	// sets a least size of its own: the larger counts. Set in place, as
	// MinWidth.
	MinHeight int

	// Hidden specifies whether the widget is visible. Hidden widgets should
	// not render anything or react to user input.
	visibility Visibility

	// CursorEnterEvent fires an event with *CursorEnterEventArgs when the cursor enters the widget's Rect.
	CursorEnterEvent *event.Event

	// CursorMoveEvent fires an event with *CursorMoveEventArgs when the cursor moves within the widget's Rect.
	CursorMoveEvent *event.Event

	// CursorExitEvent fires an event with *CursorExitEventArgs when the cursor exits the widget's Rect.
	CursorExitEvent *event.Event

	// MouseButtonPressedEvent fires an event with *MouseButtonPressedEventArgs when a mouse button is pressed
	// while the cursor is inside the widget's Rect.
	MouseButtonPressedEvent *event.Event

	// MouseButtonPressedEvent fires an event with *MouseButtonPressedEventArgs when a mouse button is pressed
	// while the cursor is inside the widget's Rect.
	MouseButtonLongPressedEvent *event.Event

	// MouseButtonReleasedEvent fires an event with *MouseButtonReleasedEventArgs when a mouse button
	// pressed on the widget is released, on it or not (Inside).
	MouseButtonReleasedEvent *event.Event

	// MouseButtonClickedEvent fires an event with *MouseButtonClickedEventArgs when a mouse button is pressed and released
	// while the cursor is inside the widget's Rect.
	MouseButtonClickedEvent *event.Event

	// MouseButtonDoubleClickedEvent fires an event with
	// *MouseButtonDoubleClickedEventArgs on the second of two clicks of a
	// button close in time and place (DoubleClick).
	MouseButtonDoubleClickedEvent *event.Event

	// ScrolledEvent fires an event with *ScrolledEventArgs when the mouse wheel is scrolled while
	// the cursor is inside the widget's Rect.
	ScrolledEvent *event.Event

	FocusEvent *event.Event

	ContextMenuEvent *event.Event

	ToolTipEvent *event.Event

	DragAndDropEvent *event.Event

	// OnUpdate is called with the widget each update, shown or hidden,
	// enabled or not.
	OnUpdate UpdateFunc

	// Custom Data is a field to allow users to attach data to any widget
	CustomData any
	// TrackHover makes the pointer on the widget count as on the UI
	// (UI.Hovered), so a game leaves it to the UI. Widgets acting on the
	// pointer, and containers drawing a background, count without it;
	// Opts.TrackHover(false) stops them.
	TrackHover bool

	// This determines if the widget should use it's own layer.
	// The new layer will be added in the order that the widget is added to the render tree.
	// This means the last widiget added where this value is true will have the highest input layer.
	ElevateLayer bool

	// Disabled disables the widget, and the widgets in it (IsDisabled): they
	// show their disabled look and take no input, no press, click, long
	// press, key or focus. The pointer still hovers them, for their tool
	// tips, and the wheel still scrolls their views, which changes only
	// what shows.
	Disabled bool

	canDrop CanDropFunc
	drop    DropFunc

	parent                   *Widget
	self                     HasWidget
	lookMin                  image.Point // the least size its look asks, apart from MinWidth and MinHeight
	minTold                  image.Point // MinWidth and MinHeight as a layout last measured them (minSize)
	minToldOnce              bool        // whether a layout measured them
	lastUpdateCursorPosition image.Point
	pressedAt                uint64  // the UI's press cancels when the left button went down on it
	updated                  uint64  // the UI's update it last ran in
	passTo                   *Widget // the widget holding it, while it does: its events that reach the UI are this one's too (passEventsTo)
	keepsFocus               bool    // but for its focus events (passEventsButFocusTo)
	inputLayer               *input.Layer
	raisedLayer              input.Layer // the layer ElevateLayer raises it to, kept from frame to frame
	focusable                Focuser
	theme                    *Theme
	uiTheme                  *Theme               // at the top of a tree, its UI's, or the one it last took in a UI (uiState.SetTheme, leaveParent)
	doubleClick              *DoubleClickSettings // the UI's, as of the last update
	uiState                  *uiState             // at the top of a UI's tree, the UI's (uiState.Attach)
	queue                    *event.Queue         // at the top of a tree out of every UI, where its events fire: the last UI's, or its own (Queue)
	longPressButton          ebiten.MouseButton
	longPressDuration        time.Duration
	longPressCurrent         int
	longPressTakeovers       uint64     // the UI's press takeovers as the long press began
	firstClick               firstClick // a click a second may make a double click of

	ContextMenu          *Container
	ContextMenuWindow    *Window
	ContextMenuCloseMode WindowCloseMode

	ToolTips []*ToolTip

	DragAndDrop *DragAndDrop

	CursorHovered string
	CursorPressed string

	// Flags together, as each bool between wider fields pads the struct.
	debugMode               bool
	hoverSaid               bool // TrackHover given as an option: the caller's or its kind's say
	drawsBox                bool // draws a background, as a container: the pointer on it counts as on the UI
	lastUpdateCursorEntered bool
	mouseLeftPressedInside  bool // pressed on it, the left button: released, it tells
	mouseRightPressedInside bool
	resumed                 bool // its update follows updates it missed, out of its UI meanwhile, or runs in no UI: what it held then is over
	pressedByTouch          bool // whether the left button's press on it is a touch
	ownQueue                bool // queue is its tree's own, never in a UI, not the last UI's
}

// Opt is an option of NewWidget: it configures the widget.
type Opt func(w *Widget)

// HasWidget must be implemented by concrete widget types to get their Widget.
type HasWidget interface {
	GetWidget() *Widget
}

// Renderer may be implemented by concrete widget types that can render onto the screen.
type Renderer interface {
	// Render renders the widget onto screen.
	Render(screen *ebiten.Image)
}

// UpdateObject is what the UI passes down an update: whether its widgets
// ask it to close its ephemeral windows, its debug mode, the update's
// navigation actions, and its double-click and repeat settings.
type UpdateObject struct {
	CloseEphemeralWindows bool
	DebugMode             bool
	// Actions are the update's navigation actions; the focused widget
	// takes those it acts on.
	Actions *Actions
	// DoubleClick is the UI's double-click settings; nil for the defaults.
	DoubleClick *DoubleClickSettings
	// Repeat is how the UI's presses held repeat; nil for the defaults.
	Repeat *RepeatSettings
}

// Updater may be implemented by concrete widget types that should be updated.
type Updater interface {
	// Update updates the widget state based on input.
	Update(updObj *UpdateObject)
}

// FocusDirection is where the focus moves: on or back in the focus order,
// or to the nearest widget a way on the screen (UI.ChangeFocus).
type FocusDirection int

// The ways the focus moves.
const (
	// FocusNext moves the focus on in the focus order.
	FocusNext FocusDirection = iota
	// FocusPrevious moves the focus back in the focus order.
	FocusPrevious
	// FocusNorth to FocusNorthwest move the focus to the nearest widget
	// that way on the screen, north up, unless the focused widget sets one
	// (Focuser.AddFocus).
	FocusNorth
	FocusNortheast
	FocusEast
	FocusSoutheast
	FocusSouth
	FocusSouthwest
	FocusWest
	FocusNorthwest
)

// Focuser is a widget that takes the focus: the keys and a gamepad act on
// it while it has it. TabOrder places it in the focus order, below 0 out of
// it; AddFocus sets where the focus moves from it a way, in place of the
// nearest widget, and GetFocus returns it.
type Focuser interface {
	HasWidget
	Focus(focused bool)
	IsFocused() bool
	TabOrder() int
	GetFocus(direction FocusDirection) Focuser
	AddFocus(direction FocusDirection, focus Focuser)
}

// Dropper holds drop targets: GetDropTargets returns those it and what it
// holds are, for a drag to find.
type Dropper interface {
	GetDropTargets() []HasWidget
}

// Visibility is whether a widget is drawn and whether it has room in its
// container's layout. Every layout reads it the same way (takesRoom).
type Visibility int

const (
	// VisibilityShow draws the widget and gives it its room.
	VisibilityShow Visibility = iota
	// VisibilityHide draws nothing but keeps the widget's room: its layout
	// places it as if it showed, so the widgets around it stay where they
	// are and it keeps its place and size.
	VisibilityHide
	// VisibilityNone draws nothing and gives the widget no room: its layout
	// leaves it out, as if it weren't there.
	VisibilityNone
)

// takesRoom reports whether a layout gives w room: shown, or hidden with
// VisibilityHide.
func takesRoom(w HasWidget) bool { return w.GetWidget().GetVisibility() != VisibilityNone }

// withRoom returns the widgets a layout gives room, those takesRoom keeps,
// in order: widgets itself when all are, else in *buf, reused. It empties
// *buf until keepRoom gives it back, so that a layout shared by nested
// containers measures each in its own.
func withRoom(widgets []PreferredSizeLocateableWidget, buf *[]PreferredSizeLocateableWidget) []PreferredSizeLocateableWidget {
	i := 0
	for i < len(widgets) && takesRoom(widgets[i]) {
		i++
	}
	if i == len(widgets) {
		return widgets
	}
	room := (*buf)[:0]
	*buf = nil
	room = append(room, widgets[:i]...)
	for _, w := range widgets[i+1:] {
		if takesRoom(w) {
			room = append(room, w)
		}
	}
	return room
}

// keepRoom gives *buf back what withRoom returned for widgets, cleared to
// keep none of them, when it was not widgets itself.
func keepRoom(buf *[]PreferredSizeLocateableWidget, room, widgets []PreferredSizeLocateableWidget) {
	if len(room) < len(widgets) {
		clear(room)
		*buf = room[:0]
	}
}

// RenderFunc draws on screen (UI.PreRenderHook, UI.PostRenderHook,
// Widget.DeferRender).
type RenderFunc func(screen *ebiten.Image)

// UpdateFunc is called with a widget each update (Opts.OnUpdate).
type UpdateFunc func(w HasWidget)

// PreferredSizer may be implemented by concrete widget types that can report a preferred size.
type PreferredSizer interface {
	PreferredSize() (int, int)
}

// Containerer is a widget holding others, which it lays out, updates, draws
// and gives input: a container, or a widget made of one. A UI's container
// and its windows' are.
type Containerer interface {
	Updater
	Renderer
	Dropper
	Relayoutable
	input.Layerer
	PreferredSizeLocateableWidget
	GetFocusers() []Focuser
	AddChild(children ...PreferredSizeLocateableWidget) RemoveChildFunc
	RemoveChild(child PreferredSizeLocateableWidget)
	RemoveChildren()
	Children() []PreferredSizeLocateableWidget
}

// CursorEnterEventArgs are the arguments for cursor enter events.
type CursorEnterEventArgs struct {
	Widget *Widget

	// OffsetX is the x offset relative to the widget's Rect.
	OffsetX int

	// OffsetY is the y offset relative to the widget's Rect.
	OffsetY int
}

// CursorMoveEventArgs are the arguments for cursor move events.
type CursorMoveEventArgs struct {
	Widget *Widget

	// OffsetX is the x offset relative to the widget's Rect.
	OffsetX int

	// OffsetY is the y offset relative to the widget's Rect.
	OffsetY int

	// DiffX is the x change to the old mouse cursor position.
	DiffX int

	// DiffY is the y change to the old mouse cursor position.
	DiffY int
}

// CursorExitEventArgs are the arguments for cursor exit events.
type CursorExitEventArgs struct {
	Widget *Widget

	// OffsetX is the x offset relative to the widget's Rect.
	OffsetX int

	// OffsetY is the y offset relative to the widget's Rect.
	OffsetY int
}

// MouseButtonPressedEventArgs are the arguments for mouse button press events.
type MouseButtonPressedEventArgs struct {
	Widget *Widget
	Button ebiten.MouseButton

	// OffsetX is the x offset relative to the widget's Rect.
	OffsetX int

	// OffsetY is the y offset relative to the widget's Rect.
	OffsetY int
}

// MouseButtonLongPressedEventArgs are the arguments for long press events.
type MouseButtonLongPressedEventArgs struct {
	Widget *Widget
	Button ebiten.MouseButton

	// OffsetX is the x offset relative to the widget's Rect.
	OffsetX int

	// OffsetY is the y offset relative to the widget's Rect.
	OffsetY int
}

// MouseButtonReleasedEventArgs are the arguments for mouse button release events.
type MouseButtonReleasedEventArgs struct {
	Widget *Widget
	Button ebiten.MouseButton

	// Inside specifies whether the button has been released inside the widget's Rect.
	Inside bool

	// OffsetX is the x offset relative to the widget's Rect.
	OffsetX int

	// OffsetY is the y offset relative to the widget's Rect.
	OffsetY int
}

// MouseButtonClickedEventArgs are the arguments for mouse button press events.
type MouseButtonClickedEventArgs struct {
	Widget *Widget
	Button ebiten.MouseButton

	// OffsetX is the x offset relative to the widget's Rect.
	OffsetX int

	// OffsetY is the y offset relative to the widget's Rect.
	OffsetY int
}

// ScrolledEventArgs tell how far the pointer's widget is scrolled: X and Y
// in the wheel's units, which vary among platforms and devices, and DX and
// DY in device-independent pixels, as the platform's settings have it,
// which are what to scroll content by. A precision touchpad gives
// fractions of a notch.
type ScrolledEventArgs struct {
	Widget *Widget
	X      float64
	Y      float64
	DX, DY float64
}

// FocusEventArgs are the arguments of a widget's FocusEvent: the widget
// that took or lost the focus, whether it took it, and where a click gave
// or took it, or -1, -1.
type FocusEventArgs struct {
	Widget   Focuser
	Focused  bool
	Location image.Point
}

// ContextMenuEventArgs are the arguments of a widget's ContextMenuEvent:
// the widget whose context menu opens, and where on the screen.
type ContextMenuEventArgs struct {
	Widget   *Widget
	Location image.Point
}

// ToolTipEventArgs are the arguments of a widget's ToolTipEvent: the window
// of a tooltip to show, or to hide.
type ToolTipEventArgs struct {
	Window *Window
	Show   bool
}

// DragAndDropEventArgs are the arguments of a widget's DragAndDropEvent:
// the window of a drag's contents to show, or to hide, the drag and drop
// and the widget it drags from.
type DragAndDropEventArgs struct {
	Window *Window
	Show   bool
	DnD    *DragAndDrop
	Source *Widget
}

// DragAndDropDroppedEventArgs tell a drop target of a drag over it or
// dropped on it: the widget dragged from and where the drag began, where
// the pointer is, on the screen, and the drag's data; Target is the target,
// set as the drag drops. A drag by the keys begins at the middle of the
// widget dragged from and is at the middle of the target the keys chose.
type DragAndDropDroppedEventArgs struct {
	Source  HasWidget
	SourceX int
	SourceY int
	Target  HasWidget
	TargetX int
	TargetY int
	Data    any
}

// CanDropFunc reports whether a drop target takes the drag args tells of
// (Opts.CanDrop). As the drag goes, args is the same each time, filled
// anew: keep its values, not args.
type CanDropFunc func(args *DragAndDropDroppedEventArgs) bool

// DropFunc takes a drag dropped on a drop target (Opts.Dropped).
type DropFunc func(args *DragAndDropDroppedEventArgs)

// CursorEnterHandlerFunc is a function that handles cursor enter events.
type CursorEnterHandlerFunc func(args *CursorEnterEventArgs)

// CursorMoveHandlerFunc is a function that handles cursor move events.
type CursorMoveHandlerFunc func(args *CursorMoveEventArgs)

// CursorExitHandlerFunc is a function that handles cursor exit events.
type CursorExitHandlerFunc func(args *CursorExitEventArgs)

// MouseButtonPressedHandlerFunc is a function that handles mouse button press events.
type MouseButtonPressedHandlerFunc func(args *MouseButtonPressedEventArgs)

// MouseButtonLongPressedHandlerFunc is a function that handles mouse button long press events (500ms).
type MouseButtonLongPressedHandlerFunc func(args *MouseButtonLongPressedEventArgs)

// MouseButtonReleasedHandlerFunc is a function that handles mouse button release events.
type MouseButtonReleasedHandlerFunc func(args *MouseButtonReleasedEventArgs)

// MouseButtonClickedHandlerFunc is a function that handles mouse button click events.
type MouseButtonClickedHandlerFunc func(args *MouseButtonClickedEventArgs)

// ScrolledHandlerFunc is a function that handles mouse wheel scroll events.
type ScrolledHandlerFunc func(args *ScrolledEventArgs)

// Options is the type of Opts, whose methods are the options of
// NewWidget.
type Options struct {
}

// Opts holds the options of NewWidget.
var Opts Options

// NewWidget constructs a new Widget configured with opts.
func NewWidget(opts ...Opt) *Widget {
	w := &Widget{
		CursorEnterEvent:              &event.Event{},
		CursorMoveEvent:               &event.Event{},
		CursorExitEvent:               &event.Event{},
		MouseButtonPressedEvent:       &event.Event{},
		MouseButtonLongPressedEvent:   &event.Event{},
		MouseButtonReleasedEvent:      &event.Event{},
		MouseButtonClickedEvent:       &event.Event{},
		MouseButtonDoubleClickedEvent: &event.Event{},
		ScrolledEvent:                 &event.Event{},
		FocusEvent:                    &event.Event{},
		ContextMenuEvent:              &event.Event{},
		ToolTipEvent:                  &event.Event{},
		DragAndDropEvent:              &event.Event{},
		ContextMenuCloseMode:          WindowCloseClick,
		longPressDuration:             time.Second / 2,
		longPressButton:               -1,
	}

	for _, o := range opts {
		o(w)
	}

	return w
}

// LayoutData configures a Widget with layout data ld.
func (o Options) LayoutData(ld any) Opt {
	return func(w *Widget) {
		w.LayoutData = ld
	}
}

// CursorEnterHandler configures a Widget with cursor enter event handler f.
func (o Options) CursorEnterHandler(f CursorEnterHandlerFunc) Opt {
	return func(w *Widget) {
		w.CursorEnterEvent.AddHandler(event.WrapHandler(f))
	}
}

// CursorMoveHandler configures a Widget with cursor move event handler f.
func (o Options) CursorMoveHandler(f CursorMoveHandlerFunc) Opt {
	return func(w *Widget) {
		w.CursorMoveEvent.AddHandler(event.WrapHandler(f))
	}
}

// CursorExitHandler configures a Widget with cursor exit event handler f.
func (o Options) CursorExitHandler(f CursorExitHandlerFunc) Opt {
	return func(w *Widget) {
		w.CursorExitEvent.AddHandler(event.WrapHandler(f))
	}
}

// MouseButtonPressedHandler configures a Widget with mouse button press event handler f.
func (o Options) MouseButtonPressedHandler(f MouseButtonPressedHandlerFunc) Opt {
	return func(w *Widget) {
		w.MouseButtonPressedEvent.AddHandler(event.WrapHandler(f))
	}
}

// MouseButtonLongPressedHandler configures a Widget with mouse button long press event handler f.
// Triggered after holding down left or right mouse button 500ms.
func (o Options) MouseButtonLongPressedHandler(f MouseButtonLongPressedHandlerFunc) Opt {
	return func(w *Widget) {
		w.MouseButtonLongPressedEvent.AddHandler(event.WrapHandler(f))
	}
}

// MouseButtonReleasedHandler configures a Widget with mouse button release event handler f.
func (o Options) MouseButtonReleasedHandler(f MouseButtonReleasedHandlerFunc) Opt {
	return func(w *Widget) {
		w.MouseButtonReleasedEvent.AddHandler(event.WrapHandler(f))
	}
}

// MouseButtonClickedHandler configures a Widget with mouse button release event handler f.
func (o Options) MouseButtonClickedHandler(f MouseButtonClickedHandlerFunc) Opt {
	return func(w *Widget) {
		w.MouseButtonClickedEvent.AddHandler(event.WrapHandler(f))
	}
}

// ScrolledHandler configures a Widget with mouse wheel scroll event handler f.
func (o Options) ScrolledHandler(f ScrolledHandlerFunc) Opt {
	return func(w *Widget) {
		w.ScrolledEvent.AddHandler(event.WrapHandler(f))
	}
}

// CustomData configures a Widget with custom data cd.
func (o Options) CustomData(cd any) Opt {
	return func(w *Widget) {
		w.CustomData = cd
	}
}

// MinSize sets the widget's least preferred width and height (MinWidth,
// MinHeight).
func (o Options) MinSize(minWidth int, minHeight int) Opt {
	return func(w *Widget) {
		w.MinWidth = minWidth
		w.MinHeight = minHeight
	}
}

// ContextMenu sets the container shown as the widget's menu at the pointer,
// opened by a right click or a long touch.
func (o Options) ContextMenu(contextMenu *Container) Opt {
	return func(w *Widget) {
		w.ContextMenu = contextMenu
	}
}

// ContextMenuCloseMode sets whether a click closes the widget's context
// menu: anywhere, the default, outside it, or none.
func (o Options) ContextMenuCloseMode(contextMenuCloseMode WindowCloseMode) Opt {
	return func(w *Widget) {
		w.ContextMenuCloseMode = contextMenuCloseMode
	}
}

// ToolTip adds tooltips to the widget, shown as the pointer rests on it;
// nil ones are left out.
func (o Options) ToolTip(toolTips ...*ToolTip) Opt {
	return func(w *Widget) {
		for _, tt := range toolTips {
			if w.ToolTips == nil {
				w.ToolTips = make([]*ToolTip, 0)
			}
			if tt != nil {
				w.ToolTips = append(w.ToolTips, tt)
			}
		}
	}
}

// EnableDragAndDrop makes the widget the source of d's drags.
func (o Options) EnableDragAndDrop(d *DragAndDrop) Opt {
	return func(w *Widget) {
		w.DragAndDrop = d
		if !w.hoverSaid { // a drag starts on it: the pointer there is the UI's
			w.TrackHover = true
		}
	}
}

// CanDrop sets the function telling whether the widget, a drop target,
// takes a drag: true to take it. Without one, it takes every drag.
func (o Options) CanDrop(candropFunc CanDropFunc) Opt {
	return func(w *Widget) {
		w.canDrop = candropFunc
	}
}

// Dropped makes the widget a drop target: f takes a drag dropped on it, one
// CanDrop takes, or any without CanDrop.
func (o Options) Dropped(dropFunc DropFunc) Opt {
	return func(w *Widget) {
		w.drop = dropFunc
	}
}

// CursorHovered is the cursor shape the widget asks for while the pointer
// is over it, the button up; none while it is disabled.
func (o Options) CursorHovered(cursorHovered string) Opt {
	return func(w *Widget) {
		w.CursorHovered = cursorHovered
	}
}

// CursorPressed is the cursor shape the widget asks for while a press of
// the left button that began on it is held over it; none while it is
// disabled.
func (o Options) CursorPressed(cursorPressed string) Opt {
	return func(w *Widget) {
		w.CursorPressed = cursorPressed
	}
}

// TrackHover sets whether the pointer on the widget counts as on the UI
// (Widget.TrackHover); false stops a widget that would count it.
func (o Options) TrackHover(trackHover bool) Opt {
	return func(w *Widget) {
		w.TrackHover, w.hoverSaid = trackHover, true
	}
}

// ElevateLayer gives a focusable widget an input layer of its own, above
// the layers set up before it: of two such widgets, the one added last is
// on top. Within its rect, it keeps the pointer from the widgets under it.
func (o Options) ElevateLayer(elevate bool) Opt {
	return func(w *Widget) {
		w.ElevateLayer = elevate
	}
}

// OnUpdate sets a function called with the widget each update, shown or
// hidden, enabled or not.
func (o Options) OnUpdate(updateFunc UpdateFunc) Opt {
	return func(w *Widget) {
		w.OnUpdate = updateFunc
	}
}

// LongPressDuration sets how long a press is held to be a long press; by
// default half a second. It must be positive.
func (o Options) LongPressDuration(d time.Duration) Opt {
	return func(w *Widget) {
		if d <= 0 {
			panic("Widget: LongPressDuration must be positive.")
		}
		w.longPressDuration = d
	}
}

func (w *Widget) drawImageOptions(opts *ebiten.DrawImageOptions) {
	opts.GeoM.Translate(float64(w.Rect.Min.X), float64(w.Rect.Min.Y))
}

// EffectiveInputLayer returns w's effective input layer. If w does not have an input layer,
// or if the input layer is no longer valid, it returns w's parent widget's effective input layer.
// If w does not have a parent widget, it returns its UI's default layer, or in no UI input.Loose().
func (w *Widget) EffectiveInputLayer() *input.Layer {
	l := w.inputLayer
	if l != nil && !l.Valid() {
		l = nil
	}

	if l == nil {
		if w.parent == nil {
			if w.uiState != nil {
				return w.uiState.layers.Default()
			}
			return input.Loose()
		}

		return w.parent.EffectiveInputLayer()
	}

	return l
}

// Render draws the widget's outline while the pointer is over it in debug
// mode; a widget's Render calls it first.
func (w *Widget) Render(screen *ebiten.Image) {
	if w.lastUpdateCursorEntered && w.debugMode {
		vector.StrokeRect(screen, float32(w.Rect.Min.X), float32(w.Rect.Min.Y), float32(w.Rect.Dx()), float32(w.Rect.Dy()), 2, color.White, false)
	}
}

// Update fires the widget's pointer events, updates its drag and drop and
// its tooltips, asks for a layout when MinWidth or MinHeight was set in
// place since it was measured, and calls OnUpdate; a widget's Update calls
// it.
func (w *Widget) Update(updObj *UpdateObject) {
	w.doubleClick = updObj.DoubleClick
	s := w.uiStateOf()
	var now uint64 // 0 in no UI
	if s != nil {
		now = s.updates
	}
	w.resumed = s == nil || now > w.updated+1
	w.updated = now
	if w.resumed { // pressed before it missed an update (a page swapped out as it was pressed), or before its UI let it go: over, clicking nothing
		w.endPresses(true)
	}
	if w.IsVisible() {
		w.fireEvents()
	} else {
		w.endPresses(false)
	}
	if w.DragAndDrop != nil {
		w.DragAndDrop.update(w.self, updObj.Actions)
	}
	for _, t := range w.ToolTips {
		t.Update(w)
	}
	if w.minToldOnce && image.Pt(w.MinWidth, w.MinHeight) != w.minTold {
		w.minSize() // set in place since it was measured: laid out again
	}
	if w.OnUpdate != nil {
		w.OnUpdate(w.self)
	}
	w.debugMode = updObj.DebugMode
}

// endPresses ends the presses the widget took, all of them or those let
// go, as releases off it, clicking nothing: those of a widget hidden since,
// or out of its UI. It counts no long press meanwhile.
func (w *Widget) endPresses(all bool) {
	w.longPressButton, w.longPressCurrent = -1, 0
	for _, b := range [...]struct {
		held   *bool
		button ebiten.MouseButton
	}{{&w.mouseLeftPressedInside, ebiten.MouseButtonLeft}, {&w.mouseRightPressedInside, ebiten.MouseButtonRight}} {
		if !*b.held || !all && w.Input().MouseButtonPressed(b.button) {
			continue
		}
		*b.held = false
		off := w.cursorOffset()
		event.FireNew(w.MouseButtonReleasedEvent, w.Queue(), MouseButtonReleasedEventArgs{
			Widget:  w,
			Button:  b.button,
			OffsetX: off.X,
			OffsetY: off.Y,
		})
	}
}

// RelayoutTree has the widget's tree, its UI's container or its window,
// laid out again from the top before it next draws, as something its parents
// lay it out by changed: its preferred size, its children, whether it
// shows, its LayoutData. The library's widgets ask as theirs change, but for
// a LayoutData set in place; a widget of a game's own asks as its preferred
// size does. The change may come in an update, a handler, or between
// frames; more than one a frame lays the tree out once. A tree in no UI is
// laid out as it joins one. RequestRelayout is for a container's own
// children, in the room it has.
func (w *Widget) RelayoutTree() {
	r := w.root()
	if s := r.uiState; s != nil && !slices.Contains(s.relayouts, r) {
		s.relayouts = append(s.relayouts, r)
	}
}

// SetVisibility changes the visibility of the Widget.
func (w *Widget) SetVisibility(v Visibility) {
	if w.visibility != v {
		w.visibility = v
		w.RelayoutTree()
		releaseBuffers(w.self) // hidden, it isn't drawn; shown, it was hidden and holds none
	}
}

// GetVisibility changes the visibility of the Widget.
func (w *Widget) GetVisibility() Visibility {
	return w.visibility
}

// cancelPresses has the left button's press in progress in the widget's
// UI click nothing as it is released, as a touch's long press does.
func (w *Widget) cancelPresses() {
	if s := w.uiStateOf(); s != nil {
		s.pressCancels++
	}
}

// takePress takes over the left button's press in progress in the
// widget's UI for a motion, as a scroll container dragging its content
// does: released, it clicks nothing, and held, it long-presses nothing.
func (w *Widget) takePress() {
	w.cancelPresses()
	if s := w.uiStateOf(); s != nil {
		s.takeovers++
	}
}

// pressCancelCount returns how many presses the widget's UI took over so
// far: a widget clicks on release only when none was since the button
// went down on it. Only a widget in a UI holds a press (Widget.Update).
func (w *Widget) pressCancelCount() uint64 {
	return w.uiStateOf().pressCancels
}

// touchLongPress makes a touch's long press on w what a right click and a
// hover are to a mouse: it opens w's context menu, the touch clicks nothing
// when it lifts, and the pointer stays where it lifts, so w's tooltip
// shows, until the next touch. The touch may then drag from w
// (DragAndDrop).
func (w *Widget) touchLongPress(p image.Point) {
	if w.ContextMenu != nil {
		w.FireContextMenuEvent(nil, p)
	}
	if w.DragAndDrop != nil {
		w.DragAndDrop.longPressed = true
	}
	w.cancelPresses()
	w.Input().KeepTouchHover()
}

// fireEvents fires the widget's pointer events of this update: the
// pointer's moves, its buttons' presses, releases, clicks and long
// presses, and the wheel.
func (w *Widget) fireEvents() {
	x, y := w.Input().CursorPosition()
	p := image.Point{x, y}
	layer := w.EffectiveInputLayer()
	inside := w.In(x, y)
	disabled := w.IsDisabled()
	w.ageFirstClick(inside)
	w.firePointerMoves(p, layer, inside, disabled)
	w.fireRightButton(p, layer, inside, disabled)
	w.fireLeftButton(p, layer, inside, disabled)
	w.fireLongPress(p, inside, disabled)
	w.fireWheel(layer, inside)
	if inside && w.countsPointer() {
		w.Input().SetHovered()
	}
}

// firePointerMoves fires the pointer entering, leaving and moving on the
// widget, at p, and shows the hover cursor. The pointer enters and leaves
// widgets while the left button is up and as it goes down, as a finger
// lands; held, only the widget it pressed follows it in and out: a widget
// dragged over is not hovered. Moves and the hover cursor are the button
// up's.
func (w *Widget) firePointerMoves(p image.Point, layer *input.Layer, inside, disabled bool) {
	left := ebiten.MouseButtonLeft
	up := !w.Input().MouseButtonPressed(left)
	entered := inside && (layer.ActiveFor(p.X, p.Y, input.LayerEventTypeAny) || w.reachedInside(p.X, p.Y))
	if (up || w.Input().MouseButtonJustPressed(left) || w.mouseLeftPressedInside) && entered != w.lastUpdateCursorEntered {
		off := p.Sub(w.Rect.Min)
		if entered {
			w.lastUpdateCursorPosition = p // moves on it are from here: entering is no move
			event.FireNew(w.CursorEnterEvent, w.Queue(), CursorEnterEventArgs{
				Widget:  w,
				OffsetX: off.X,
				OffsetY: off.Y,
			})
		} else {
			event.FireNew(w.CursorExitEvent, w.Queue(), CursorExitEventArgs{
				Widget:  w,
				OffsetX: off.X,
				OffsetY: off.Y,
			})
		}
		w.lastUpdateCursorEntered = entered
	}
	if !up || !entered {
		return
	}
	if w.lastUpdateCursorPosition != p {
		off := p.Sub(w.Rect.Min)
		event.FireNew(w.CursorMoveEvent, w.Queue(), CursorMoveEventArgs{
			Widget:  w,
			OffsetX: off.X,
			OffsetY: off.Y,
			DiffX:   p.X - w.lastUpdateCursorPosition.X,
			DiffY:   p.Y - w.lastUpdateCursorPosition.Y,
		})
		w.lastUpdateCursorPosition = p
	}
	if len(w.CursorHovered) > 0 && !disabled {
		w.Input().SetCursorShape(w.CursorHovered)
	}
}

// fireRightButton fires the right button's press on the widget, opening
// its context menu, and its release and click.
func (w *Widget) fireRightButton(p image.Point, layer *input.Layer, inside, disabled bool) {
	right := ebiten.MouseButtonRight
	if w.Input().MouseButtonJustPressedLayer(right, layer) && inside && !disabled {
		w.mouseRightPressedInside = true
		off := p.Sub(w.Rect.Min)
		event.FireNew(w.MouseButtonPressedEvent, w.Queue(), MouseButtonPressedEventArgs{
			Widget:  w,
			Button:  right,
			OffsetX: off.X,
			OffsetY: off.Y,
		})
		if w.ContextMenu != nil {
			w.FireContextMenuEvent(nil, p)
		}
		w.longPressButton = right
		w.longPressCurrent, w.longPressTakeovers = 0, w.uiStateOf().takeovers
	}
	if !w.mouseRightPressedInside || w.Input().MouseButtonPressed(right) {
		return
	}
	off := p.Sub(w.Rect.Min)
	event.FireNew(w.MouseButtonReleasedEvent, w.Queue(), MouseButtonReleasedEventArgs{
		Widget:  w,
		Button:  right,
		Inside:  inside,
		OffsetX: off.X,
		OffsetY: off.Y,
	})
	if inside && !disabled {
		event.FireNew(w.MouseButtonClickedEvent, w.Queue(), MouseButtonClickedEventArgs{
			Widget:  w,
			Button:  right,
			OffsetX: off.X,
			OffsetY: off.Y,
		})
		w.clicked(right, p, false)
	}
	w.mouseRightPressedInside = false
}

// fireLeftButton fires the left button's press on the widget, a finger's
// too, focusing it, shows the pressed cursor while it is held there, and
// fires its release, and its click unless the press was taken over.
func (w *Widget) fireLeftButton(p image.Point, layer *input.Layer, inside, disabled bool) {
	left := ebiten.MouseButtonLeft
	// A press on a disabled widget is one on the container under it, which
	// takes the focus away.
	if w.Input().MouseButtonJustPressedLayer(left, layer) && inside && !disabled {
		w.mouseLeftPressedInside = true
		w.pressedAt = w.pressCancelCount()
		w.pressedByTouch = w.Input().TouchCount() > 0

		if w.focusable != nil {
			w.focusable.Focus(true)
		} else {
			w.FireFocusEvent(nil, false, p)
		}

		off := p.Sub(w.Rect.Min)
		event.FireNew(w.MouseButtonPressedEvent, w.Queue(), MouseButtonPressedEventArgs{
			Widget:  w,
			Button:  left,
			OffsetX: off.X,
			OffsetY: off.Y,
		})
		w.longPressButton = left
		w.longPressCurrent, w.longPressTakeovers = 0, w.uiStateOf().takeovers
	}
	if !w.mouseLeftPressedInside {
		return
	}
	if w.Input().MouseButtonPressed(left) {
		if inside && !disabled && len(w.CursorPressed) > 0 {
			w.Input().SetCursorShape(w.CursorPressed) // pressed on it, over it
		}
		return
	}
	off := p.Sub(w.Rect.Min)
	event.FireNew(w.MouseButtonReleasedEvent, w.Queue(), MouseButtonReleasedEventArgs{
		Widget:  w,
		Button:  left,
		Inside:  inside,
		OffsetX: off.X,
		OffsetY: off.Y,
	})
	if inside && !disabled && w.pressedAt == w.pressCancelCount() && !w.Input().TouchGesture() {
		event.FireNew(w.MouseButtonClickedEvent, w.Queue(), MouseButtonClickedEventArgs{
			Widget:  w,
			Button:  left,
			OffsetX: off.X,
			OffsetY: off.Y,
		})
		w.clicked(left, p, w.pressedByTouch)
	}
	w.mouseLeftPressedInside = false
}

// leftHeld reports whether the left button, or a finger, pressed on the
// widget holds it there: still down, over it, and its press taken over by
// no motion (takePress).
func (w *Widget) leftHeld() bool {
	return w.mouseLeftPressedInside && w.lastUpdateCursorEntered && w.pressedAt == w.pressCancelCount()
}

// fireLongPress counts the updates a button is held on the widget and
// fires its long press once it is held long enough, unless a motion took
// a press in the widget's UI meanwhile (takePress); a finger's long press
// also opens the context menu (touchLongPress).
func (w *Widget) fireLongPress(p image.Point, inside, disabled bool) {
	if w.longPressButton == -1 {
		return
	}
	if w.Input().MouseButtonPressed(w.longPressButton) && inside && !disabled && !w.Input().TouchGesture() &&
		w.uiStateOf().takeovers == w.longPressTakeovers {
		w.longPressCurrent++
	} else {
		w.longPressCurrent = 0
		w.longPressButton = -1
	}
	if w.longPressCurrent < updatesIn(w.longPressDuration) {
		return
	}
	off := p.Sub(w.Rect.Min)
	event.FireNew(w.MouseButtonLongPressedEvent, w.Queue(), MouseButtonLongPressedEventArgs{
		Widget:  w,
		Button:  w.longPressButton,
		OffsetX: off.X,
		OffsetY: off.Y,
	})
	if w.Input().TouchCount() > 0 {
		w.touchLongPress(p)
	}
	w.longPressButton = -1
	w.longPressCurrent = 0
}

// fireWheel fires the wheel turned over the widget.
func (w *Widget) fireWheel(layer *input.Layer, inside bool) {
	scrollX, scrollY := w.Input().WheelLayer(layer)
	if !inside || (scrollX == 0 && scrollY == 0) {
		return
	}
	dx, dy := w.Input().ScrollDelta()
	event.FireNew(w.ScrolledEvent, w.Queue(), ScrolledEventArgs{
		Widget: w,
		X:      scrollX,
		Y:      scrollY,
		DX:     dx,
		DY:     dy,
	})
}

// countsPointer reports whether the pointer on the widget is on the UI: it
// tracks hover, or draws a box and the caller left TrackHover unsaid.
func (w *Widget) countsPointer() bool {
	return w.TrackHover || !w.hoverSaid && w.drawsBox
}

// claimHover counts the pointer as on the UI where the widget acts on it
// though it does not track hover, as on a text's link; unless the caller
// turned TrackHover off.
func (w *Widget) claimHover() {
	if w.hoverAllowed() {
		w.Input().SetHovered()
	}
}

// hoverAllowed reports whether the pointer on a part of the widget that
// acts on it counts as on the UI: unless the caller turned TrackHover off.
func (w *Widget) hoverAllowed() bool {
	return w.TrackHover || !w.hoverSaid
}

// pointerTaker is a widget that takes the pointer at some of its points
// only, as a text on its links.
type pointerTaker interface {
	takesPointerAt(x, y int) bool
}

// TakesPointerAt reports whether w, or a widget it holds, takes the
// pointer at x, y, shown there: acts on it or draws a box. The pointer
// there is on the UI (UI.Hovered).
func TakesPointerAt(w HasWidget, x, y int) bool {
	return w.GetWidget().IsVisible() && takesPointer(w, x, y)
}

// takesPointer is TakesPointerAt for w, its holders shown. What w holds
// may show outside it, as input reaches it there.
func takesPointer(w HasWidget, x, y int) bool {
	ww := w.GetWidget()
	if ww.GetVisibility() != VisibilityShow {
		return false
	}
	if ww.countsPointer() && ww.In(x, y) {
		return true
	}
	switch h := w.(type) {
	case pointerTaker:
		return h.takesPointerAt(x, y)
	case interface { // a holder of a game's own, made of no container
		Children() []PreferredSizeLocateableWidget
	}:
		return slices.ContainsFunc(h.Children(), func(c PreferredSizeLocateableWidget) bool { return takesPointer(c, x, y) })
	}
	return false
}

// atLeastMin returns width and height raised to the widget's MinWidth and
// MinHeight and to its look's least size: each widget's PreferredSize gives
// no less.
func (w *Widget) atLeastMin(width, height int) (int, int) {
	m := w.minSize()
	return max(width, m.X, w.lookMin.X), max(height, m.Y, w.lookMin.Y)
}

// minSize returns MinWidth and MinHeight as a measure reads them, which
// its update compares them with: set in place since, they have its
// parents lay it out again, whoever measures it first.
func (w *Widget) minSize() image.Point {
	m := image.Pt(w.MinWidth, w.MinHeight)
	if w.minToldOnce && m != w.minTold {
		w.RelayoutTree()
	}
	w.minTold, w.minToldOnce = m, true
	return m
}

// setLookMin sets the least size the widget's look asks, none when nil.
func (w *Widget) setLookMin(size *image.Point) {
	w.lookMin = image.Point{}
	if size != nil {
		w.lookMin = *size
	}
}

// ElevateToNewInputLayer adds l to the top of layers, the widget's UI's
// input layer stack, and makes it the widget's input layer. Presses there
// reach the widget, not those under it; the pointer on it still reaches the
// widgets holding it, for their hover, tooltips and drops (CursorEnterEvent).
func (w *Widget) ElevateToNewInputLayer(layers *input.Layers, l *input.Layer) {
	layers.Add(l)
	w.inputLayer = l
	w.raise(l)
}

// Parent returns the widget holding this one, or nil.
func (w *Widget) Parent() *Widget {
	return w.parent
}

// FireFocusEvent tells of focuser taking or losing the focus (FocusEvent),
// clicked at location or -1, -1; a widget's Focus calls it on a change.
func (w *Widget) FireFocusEvent(focuser Focuser, focused bool, location image.Point) {
	args := FocusEventArgs{Widget: focuser, Focused: focused, Location: location}
	for q := w.Queue(); w != nil; w = w.passTo {
		event.FireNew(w.FocusEvent, q, args)
		if w.keepsFocus {
			return
		}
	}
}

// FireContextMenuEvent asks for target's context menu at l on the screen
// (ContextMenuEvent); a nil target is this widget. A target with no context
// menu asks nothing.
func (w *Widget) FireContextMenuEvent(target *Widget, l image.Point) {
	if target == nil {
		target = w
	}
	if target.ContextMenu == nil {
		return
	}
	for q := w.Queue(); w != nil; w = w.passTo {
		event.FireNew(w.ContextMenuEvent, q, ContextMenuEventArgs{Widget: target, Location: l})
	}
}

// FireToolTipEvent asks the UI to show a tooltip's window, or to hide it
// (ToolTipEvent).
func (w *Widget) FireToolTipEvent(window *Window, show bool) {
	w.markChanged()
	for q := w.Queue(); w != nil; w = w.passTo {
		event.FireNew(w.ToolTipEvent, q, ToolTipEventArgs{Window: window, Show: show})
	}
}

// FireDragAndDropEvent asks the UI to show the window of dnd's drag, or to
// hide it (DragAndDropEvent).
func (w *Widget) FireDragAndDropEvent(window *Window, show bool, dnd *DragAndDrop) {
	args := DragAndDropEventArgs{Window: window, Show: show, DnD: dnd, Source: w}
	for q := w.Queue(); w != nil; w = w.passTo {
		event.FireNew(w.DragAndDropEvent, q, args)
	}
}

// IsDisabled reports whether the widget is disabled: it is, or a widget it
// is in is.
func (w *Widget) IsDisabled() bool {
	for ; w != nil; w = w.parent {
		if w.Disabled {
			return true
		}
	}
	return false
}

// IsVisible reports whether the widget shows: it and all its parents have
// VisibilityShow. Hidden or left out, it takes no input.
func (w *Widget) IsVisible() bool {
	if w.GetVisibility() != VisibilityShow {
		return false
	}
	if w.parent != nil {
		return w.parent.IsVisible()
	}
	return true
}

// DeferRender has r draw after the rest of the widget's UI, on top of it,
// as a combo button's list over what is below it: for a widget as it draws,
// and in the same draw; what is deferred outside a draw is dropped. It
// reports false for a widget in no UI, which has nothing to draw it after:
// the caller draws it then.
func (w *Widget) DeferRender(r RenderFunc) bool {
	s := w.uiStateOf()
	if s == nil {
		return false
	}
	s.deferredRenders = append(s.deferredRenders, r)
	return true
}

// cursorOffset returns the pointer's position from the widget's top left
// corner.
func (w *Widget) cursorOffset() image.Point {
	x, y := w.Input().CursorPosition()
	return image.Pt(x, y).Sub(w.Rect.Min)
}

// In reports whether x, y is in the widget: in its Rect, on a pixel its
// mask leaves in. A mask of another size than the Rect's leaves all in.
func (w *Widget) In(x, y int) bool {
	p := image.Pt(x, y)
	if !p.In(w.Rect) {
		return false
	}
	dx := w.Rect.Dx()
	if len(w.mask) != dx*w.Rect.Dy() { // none, or made at another size
		return true
	}
	p = p.Sub(w.Rect.Min)
	return w.mask[p.Y*dx+p.X] > 0
}

// SetTheme sets the widget's own theme, over its parent's and its UI's
// (GetTheme). A widget validated already, as in a UI, takes it at once,
// with what it holds, laid out for it in the frame it comes, as a UI takes
// a new PrimaryTheme; one not yet takes it as it is validated.
func (w *Widget) SetTheme(theme *Theme) {
	if theme == w.theme {
		return
	}
	w.theme = theme
	v, ok := w.self.(interface{ Validate() })
	if top, in := w.root().self.(interface{ isValidated() bool }); ok && in && top.isValidated() {
		v.Validate()
		w.RelayoutTree()
	}
}

// GetTheme returns the widget's theme: its own, or else its parent's, or
// else, at the top of a UI's tree, its container's or a window's, the UI's.
// Out of its UI, a tree keeps the theme it had there for what is added to it
// meanwhile; nil for one in no UI yet.
func (w *Widget) GetTheme() *Theme {
	if w.theme != nil {
		return w.theme
	} else if w.parent != nil {
		return w.parent.GetTheme()
	}
	return w.uiTheme
}
