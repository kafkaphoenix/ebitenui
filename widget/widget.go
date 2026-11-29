package widget

import (
	"image"
	"image/color"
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

	// If the Widget is not a perfect Rect, the specific implementation (like Button with IgnoreTransparentPixels)
	// will fill this mask that then will be used to precisely check if actions on this widget
	// are actually happening in it
	mask []byte

	// LayoutData specifies additional optional data for a Layouter that is used to layout this widget's
	// parent container. The exact type depends on the layout being used, for example, GridLayout requires
	// GridLayoutData to be used.
	LayoutData any

	// The minimum width for this Widget
	MinWidth int

	// The minimum height for this Widget
	MinHeight int

	// Disabled specifies whether the widget is disabled, whatever that means. Disabled widgets should
	// usually render in some sort of "greyed out" visual state, and not react to user input.
	//
	// Not reacting to user input depends on the actual implementation. For example, List will not allow
	// entry selection via clicking, but the scrollbars will still be usable. The reasoning is that from
	// the user's perspective, scrolling does not change state, but only the display of that state.
	Disabled bool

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

	// MouseButtonReleasedEvent fires an event with *MouseButtonReleasedEventArgs when a mouse button is released
	// while the cursor is inside the widget's Rect.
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

	OnUpdate UpdateFunc

	// Custom Data is a field to allow users to attach data to any widget
	CustomData any
	// This allows for non-focusable widgets (Containers) to report hover.
	TrackHover bool

	// This determines if the widget should use it's own layer.
	// The new layer will be added in the order that the widget is added to the render tree.
	// This means the last widiget added where this value is true will have the highest input layer.
	ElevateLayer bool

	canDrop CanDropFunc
	drop    DropFunc

	parent                      *Widget
	self                        HasWidget
	lastUpdateCursorEntered     bool
	lastUpdateCursorPosition    image.Point
	lastUpdateMouseLeftPressed  bool
	lastUpdateMouseRightPressed bool
	mouseLeftPressedInside      bool
	mouseRightPressedInside     bool
	pressedAt                   uint64 // the UI's press cancels when the left button went down on it
	inputLayer                  *input.Layer
	raisedLayer                 input.Layer // the layer ElevateLayer raises it to, kept from frame to frame
	focusable                   Focuser
	theme                       *Theme
	uiTheme                     *Theme               // at the top of a UI's tree, the UI's (SetUITheme)
	doubleClick                 *DoubleClickSettings // the UI's, as of the last update
	uiState                     *UIState             // at the top of a UI's tree, the UI's (SetUIState)
	longPressButton             ebiten.MouseButton
	longPressDuration           time.Duration
	longPressCurrent            int
	firstClick                  firstClick // a click a second may make a double click of
	pressedByTouch              bool       // whether the left button's press on it is a touch

	ContextMenu          *Container
	ContextMenuWindow    *Window
	ContextMenuCloseMode WindowCloseMode

	ToolTips []*ToolTip

	DragAndDrop *DragAndDrop

	CursorHovered string
	CursorPressed string

	relayoutParent bool
	debugMode      bool
}

// WidgetOpt is a function that configures w.
type WidgetOpt func(w *Widget)

// HasWidget must be implemented by concrete widget types to get their Widget.
type HasWidget interface {
	GetWidget() *Widget
}

// Renderer may be implemented by concrete widget types that can render onto the screen.
type Renderer interface {
	// Render renders the widget onto screen.
	Render(screen *ebiten.Image)
}

type UpdateObject struct {
	RelayoutRequested     bool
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

type FocusDirection int

const (
	FocusNext FocusDirection = iota
	FocusPrevious
	FocusNorth
	FocusNortheast
	FocusEast
	FocusSoutheast
	FocusSouth
	FocusSouthwest
	FocusWest
	FocusNorthwest
)

type Focuser interface {
	HasWidget
	Focus(focused bool)
	IsFocused() bool
	TabOrder() int
	GetFocus(direction FocusDirection) Focuser
	AddFocus(direction FocusDirection, focus Focuser)
}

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
// in order: widgets itself when all are, else in buf, reused.
func withRoom(widgets []PreferredSizeLocateableWidget, buf *[]PreferredSizeLocateableWidget) []PreferredSizeLocateableWidget {
	i := 0
	for i < len(widgets) && takesRoom(widgets[i]) {
		i++
	}
	if i == len(widgets) {
		return widgets
	}
	*buf = append((*buf)[:0], widgets[:i]...)
	for _, w := range widgets[i+1:] {
		if takesRoom(w) {
			*buf = append(*buf, w)
		}
	}
	return *buf
}

type RenderFunc func(screen *ebiten.Image)

type UpdateFunc func(w HasWidget)

// PreferredSizer may be implemented by concrete widget types that can report a preferred size.
type PreferredSizer interface {
	PreferredSize() (int, int)
}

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
	IsValidated() bool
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

// MouseButtonPressedEventArgs are the arguments for mouse button press events.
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

// ScrolledEventArgs are the arguments for mouse wheel scroll events.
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

type FocusEventArgs struct {
	Widget   Focuser
	Focused  bool
	Location image.Point
}

type ContextMenuEventArgs struct {
	Widget   *Widget
	Location image.Point
}

type ToolTipEventArgs struct {
	Window *Window
	Show   bool
}

type DragAndDropEventArgs struct {
	Window *Window
	Show   bool
	DnD    *DragAndDrop
}

type DragAndDropDroppedEventArgs struct {
	Source  HasWidget
	SourceX int
	SourceY int
	Target  HasWidget
	TargetX int
	TargetY int
	Data    any
}

type CanDropFunc func(args *DragAndDropDroppedEventArgs) bool
type DropFunc func(args *DragAndDropDroppedEventArgs)

type DragAndDropDroppedHandlerFunc func(args *DragAndDropDroppedEventArgs)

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

type WidgetOptions struct {
}

// WidgetOpts contains functions that configure a Widget.
var WidgetOpts WidgetOptions

// NewWidget constructs a new Widget configured with opts.
func NewWidget(opts ...WidgetOpt) *Widget {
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
func (o WidgetOptions) LayoutData(ld any) WidgetOpt {
	return func(w *Widget) {
		w.LayoutData = ld
	}
}

// CursorEnterHandler configures a Widget with cursor enter event handler f.
func (o WidgetOptions) CursorEnterHandler(f CursorEnterHandlerFunc) WidgetOpt {
	return func(w *Widget) {
		w.CursorEnterEvent.AddHandler(func(args any) {
			if arg, ok := args.(*CursorEnterEventArgs); ok {
				f(arg)
			}
		})
	}
}

// CursorMoveHandler configures a Widget with cursor move event handler f.
func (o WidgetOptions) CursorMoveHandler(f CursorMoveHandlerFunc) WidgetOpt {
	return func(w *Widget) {
		w.CursorMoveEvent.AddHandler(func(args any) {
			if arg, ok := args.(*CursorMoveEventArgs); ok {
				f(arg)
			}
		})
	}
}

// CursorExitHandler configures a Widget with cursor exit event handler f.
func (o WidgetOptions) CursorExitHandler(f CursorExitHandlerFunc) WidgetOpt {
	return func(w *Widget) {
		w.CursorExitEvent.AddHandler(func(args any) {
			if arg, ok := args.(*CursorExitEventArgs); ok {
				f(arg)
			}
		})
	}
}

// MouseButtonPressedHandler configures a Widget with mouse button press event handler f.
func (o WidgetOptions) MouseButtonPressedHandler(f MouseButtonPressedHandlerFunc) WidgetOpt {
	return func(w *Widget) {
		w.MouseButtonPressedEvent.AddHandler(func(args any) {
			if arg, ok := args.(*MouseButtonPressedEventArgs); ok {
				f(arg)
			}
		})
	}
}

// MouseButtonLongPressedHandler configures a Widget with mouse button long press event handler f.
// Triggered after holding down left or right mouse button 500ms.
func (o WidgetOptions) MouseButtonLongPressedHandler(f MouseButtonLongPressedHandlerFunc) WidgetOpt {
	return func(w *Widget) {
		w.MouseButtonLongPressedEvent.AddHandler(func(args any) {
			if arg, ok := args.(*MouseButtonLongPressedEventArgs); ok {
				f(arg)
			}
		})
	}
}

// MouseButtonReleasedHandler configures a Widget with mouse button release event handler f.
func (o WidgetOptions) MouseButtonReleasedHandler(f MouseButtonReleasedHandlerFunc) WidgetOpt {
	return func(w *Widget) {
		w.MouseButtonReleasedEvent.AddHandler(func(args any) {
			if arg, ok := args.(*MouseButtonReleasedEventArgs); ok {
				f(arg)
			}
		})
	}
}

// MouseButtonClickedHandler configures a Widget with mouse button release event handler f.
func (o WidgetOptions) MouseButtonClickedHandler(f MouseButtonClickedHandlerFunc) WidgetOpt {
	return func(w *Widget) {
		w.MouseButtonClickedEvent.AddHandler(func(args any) {
			if arg, ok := args.(*MouseButtonClickedEventArgs); ok {
				f(arg)
			}
		})
	}
}

// ScrolledHandler configures a Widget with mouse wheel scroll event handler f.
func (o WidgetOptions) ScrolledHandler(f ScrolledHandlerFunc) WidgetOpt {
	return func(w *Widget) {
		w.ScrolledEvent.AddHandler(func(args any) {
			if arg, ok := args.(*ScrolledEventArgs); ok {
				f(arg)
			}
		})
	}
}

// CustomData configures a Widget with custom data cd.
func (o WidgetOptions) CustomData(cd any) WidgetOpt {
	return func(w *Widget) {
		w.CustomData = cd
	}
}

func (o WidgetOptions) MinSize(minWidth int, minHeight int) WidgetOpt {
	return func(w *Widget) {
		w.MinWidth = minWidth
		w.MinHeight = minHeight
	}
}

func (o WidgetOptions) ContextMenu(contextMenu *Container) WidgetOpt {
	return func(w *Widget) {
		w.ContextMenu = contextMenu
	}
}

func (o WidgetOptions) ContextMenuCloseMode(contextMenuCloseMode WindowCloseMode) WidgetOpt {
	return func(w *Widget) {
		w.ContextMenuCloseMode = contextMenuCloseMode
	}
}

func (o WidgetOptions) ToolTip(toolTips ...*ToolTip) WidgetOpt {
	return func(w *Widget) {
		for _, tt := range toolTips {
			if w.ToolTips == nil {
				w.ToolTips = make([]*ToolTip, 0)
			}
			if tt != nil {
				w.ToolTips = append(w.ToolTips, tt)
				if tt.window != nil {
					tt.window.container.GetWidget().parent = w
				}
			}
		}
	}
}

// This sets the source of a Drag and Drop action.
func (o WidgetOptions) EnableDragAndDrop(d *DragAndDrop) WidgetOpt {
	return func(w *Widget) {
		w.DragAndDrop = d
	}
}

// This sets the widget as a target of a Drag and Drop action
//
//	The Drop function must return true if it accepts this drop and false if it does not accept the drop.
func (o WidgetOptions) CanDrop(candropFunc CanDropFunc) WidgetOpt {
	return func(w *Widget) {
		w.canDrop = candropFunc
	}
}

// This is the function that is run if an item is dropped on this widget.
func (o WidgetOptions) Dropped(dropFunc DropFunc) WidgetOpt {
	return func(w *Widget) {
		w.drop = dropFunc
	}
}

func (o WidgetOptions) CursorHovered(cursorHovered string) WidgetOpt {
	return func(w *Widget) {
		w.CursorHovered = cursorHovered
	}
}

func (o WidgetOptions) CursorPressed(cursorPressed string) WidgetOpt {
	return func(w *Widget) {
		w.CursorPressed = cursorPressed
	}
}

// This allows for non-focusable widgets (Containers) to report hover.
func (o WidgetOptions) TrackHover(trackHover bool) WidgetOpt {
	return func(w *Widget) {
		w.TrackHover = trackHover
	}
}

// This tells the system to create a new input layer for this focusable widget.
// The new layer will be added in the order that the widget is added to the render tree.
// This means the last widiget added where this value is true will have the highest input layer.
func (o WidgetOptions) ElevateLayer(elevate bool) WidgetOpt {
	return func(w *Widget) {
		w.ElevateLayer = elevate
	}
}

// This specifies a function to be called each update loop for this widget.
func (o WidgetOptions) OnUpdate(updateFunc UpdateFunc) WidgetOpt {
	return func(w *Widget) {
		w.OnUpdate = updateFunc
	}
}

// LongPressDuration sets how long a press is held to be a long press; by
// default half a second. It must be positive.
func (o WidgetOptions) LongPressDuration(d time.Duration) WidgetOpt {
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

// always call this method first before rendering themselves.
func (w *Widget) Render(screen *ebiten.Image) {
	if w.lastUpdateCursorEntered && w.debugMode {
		vector.StrokeRect(screen, float32(w.Rect.Min.X), float32(w.Rect.Min.Y), float32(w.Rect.Dx()), float32(w.Rect.Dy()), 2, color.White, false)
	}
}

func (w *Widget) Update(updObj *UpdateObject) {
	w.doubleClick = updObj.DoubleClick
	if w.IsVisible() {
		w.fireEvents()
	}
	if w.DragAndDrop != nil {
		w.DragAndDrop.Update(w.self)
	}
	for _, t := range w.ToolTips {
		t.Update(w)
	}
	if w.OnUpdate != nil {
		w.OnUpdate(w.self)
	}
	if w.relayoutParent {
		updObj.RelayoutRequested = true
		w.relayoutParent = false
	}

	w.debugMode = updObj.DebugMode
}

// SetVisibility changes the visibility of the Widget.
func (w *Widget) SetVisibility(v Visibility) {
	if w.visibility != v {
		w.visibility = v
		w.relayoutParent = true
		releaseBuffers(w.self) // hidden, it isn't drawn; shown, it was hidden and holds none
	}
}

// GetVisibility changes the visibility of the Widget.
func (w *Widget) GetVisibility() Visibility {
	return w.visibility
}

// cancelPresses takes over the left button's press in progress in the
// widget's UI, as a scroll container dragging its content does: released,
// it clicks nothing.
func (w *Widget) cancelPresses() {
	if s := w.uiStateOf(); s != nil {
		s.pressCancels++
	}
}

// pressCancelCount returns how many presses the widget's UI took over so
// far: a widget clicks on release only when none was since the button
// went down on it.
func (w *Widget) pressCancelCount() uint64 {
	if s := w.uiStateOf(); s != nil {
		return s.pressCancels
	}
	return 0
}

// touchLongPress makes a touch's long press on w what a right click and a
// hover are to a mouse: it opens w's context menu, the touch clicks nothing
// when it lifts, and the pointer stays where it lifts, so w's tooltip
// shows, until the next touch.
func (w *Widget) touchLongPress(p image.Point) {
	if w.ContextMenu != nil {
		w.FireContextMenuEvent(nil, p)
	}
	w.cancelPresses()
	w.Input().KeepTouchHover()
}

func (w *Widget) fireEvents() {
	x, y := w.Input().CursorPosition()
	p := image.Point{x, y}
	layer := w.EffectiveInputLayer()
	inside := w.In(x, y)
	w.ageFirstClick(inside)
	if !w.Input().MouseButtonPressed(ebiten.MouseButtonLeft) {
		entered := inside && layer.ActiveFor(x, y, input.LayerEventTypeAny)
		if entered != w.lastUpdateCursorEntered {
			if entered {
				off := p.Sub(w.Rect.Min)
				w.CursorEnterEvent.Fire(&CursorEnterEventArgs{
					Widget:  w,
					OffsetX: off.X,
					OffsetY: off.Y,
				})
			} else {
				off := p.Sub(w.Rect.Min)
				w.CursorExitEvent.Fire(&CursorExitEventArgs{
					Widget:  w,
					OffsetX: off.X,
					OffsetY: off.Y,
				})
			}

			w.lastUpdateCursorEntered = entered
		}

		if entered && w.lastUpdateCursorPosition != p {
			off := p.Sub(w.Rect.Min)
			w.CursorMoveEvent.Fire(&CursorMoveEventArgs{
				Widget:  w,
				OffsetX: off.X,
				OffsetY: off.Y,
				DiffX:   p.X - w.lastUpdateCursorPosition.X,
				DiffY:   p.Y - w.lastUpdateCursorPosition.Y,
			})

			w.lastUpdateCursorPosition = p
		}

		if entered && len(w.CursorHovered) > 0 {
			w.Input().SetCursorShape(w.CursorHovered)
		}

		if entered && len(w.CursorPressed) > 0 && w.Input().MouseButtonPressedLayer(ebiten.MouseButtonLeft, layer) {
			w.Input().SetCursorShape(w.CursorPressed)
		}
	}

	if w.Input().MouseButtonJustPressed(ebiten.MouseButtonRight) {
		w.lastUpdateMouseRightPressed = true
	}

	if w.Input().MouseButtonJustPressedLayer(ebiten.MouseButtonRight, layer) {
		if inside {
			w.mouseRightPressedInside = true
			off := p.Sub(w.Rect.Min)
			w.MouseButtonPressedEvent.Fire(&MouseButtonPressedEventArgs{
				Widget:  w,
				Button:  ebiten.MouseButtonRight,
				OffsetX: off.X,
				OffsetY: off.Y,
			})
			if w.ContextMenu != nil {
				w.FireContextMenuEvent(nil, p)
			}
			w.longPressButton = ebiten.MouseButtonRight
			w.longPressCurrent = 0
		}
	}

	if w.lastUpdateMouseRightPressed && !w.Input().MouseButtonPressed(ebiten.MouseButtonRight) {
		off := p.Sub(w.Rect.Min)
		w.MouseButtonReleasedEvent.Fire(&MouseButtonReleasedEventArgs{
			Widget:  w,
			Button:  ebiten.MouseButtonRight,
			Inside:  inside,
			OffsetX: off.X,
			OffsetY: off.Y,
		})
		if w.lastUpdateMouseRightPressed && inside {
			w.MouseButtonClickedEvent.Fire(&MouseButtonClickedEventArgs{
				Widget:  w,
				Button:  ebiten.MouseButtonRight,
				OffsetX: off.X,
				OffsetY: off.Y,
			})
			w.clicked(ebiten.MouseButtonRight, p, false)
		}
		w.lastUpdateMouseRightPressed = false
		w.mouseRightPressedInside = false
	}

	if w.Input().MouseButtonJustPressed(ebiten.MouseButtonLeft) {
		w.lastUpdateMouseLeftPressed = true
	}

	if w.Input().MouseButtonJustPressedLayer(ebiten.MouseButtonLeft, layer) {
		if inside {
			w.mouseLeftPressedInside = inside
			w.pressedAt = w.pressCancelCount()
			w.pressedByTouch = w.Input().TouchCount() > 0

			if w.focusable != nil && !w.Disabled {
				w.focusable.Focus(true)
			} else {
				w.FireFocusEvent(nil, false, p)
			}

			off := p.Sub(w.Rect.Min)
			w.MouseButtonPressedEvent.Fire(&MouseButtonPressedEventArgs{
				Widget:  w,
				Button:  ebiten.MouseButtonLeft,
				OffsetX: off.X,
				OffsetY: off.Y,
			})
			w.longPressButton = ebiten.MouseButtonLeft
			w.longPressCurrent = 0
		}
	}

	if w.lastUpdateMouseLeftPressed && !w.Input().MouseButtonPressed(ebiten.MouseButtonLeft) {
		off := p.Sub(w.Rect.Min)
		w.MouseButtonReleasedEvent.Fire(&MouseButtonReleasedEventArgs{
			Widget:  w,
			Button:  ebiten.MouseButtonLeft,
			Inside:  inside,
			OffsetX: off.X,
			OffsetY: off.Y,
		})
		if w.mouseLeftPressedInside && inside && w.pressedAt == w.pressCancelCount() && !w.Input().TouchGesture() {
			w.MouseButtonClickedEvent.Fire(&MouseButtonClickedEventArgs{
				Widget:  w,
				Button:  ebiten.MouseButtonLeft,
				OffsetX: off.X,
				OffsetY: off.Y,
			})
			w.clicked(ebiten.MouseButtonLeft, p, w.pressedByTouch)
		}
		w.mouseLeftPressedInside = false
		w.lastUpdateMouseLeftPressed = false
	}

	if w.longPressButton != -1 {
		if w.Input().MouseButtonPressed(w.longPressButton) && inside && !w.Input().TouchGesture() {
			w.longPressCurrent++
		} else {
			w.longPressCurrent = 0
			w.longPressButton = -1
		}
		if w.longPressCurrent >= updatesIn(w.longPressDuration) {
			off := p.Sub(w.Rect.Min)
			w.MouseButtonLongPressedEvent.Fire(&MouseButtonLongPressedEventArgs{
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
	}

	scrollX, scrollY := w.Input().WheelLayer(layer)
	if inside && (scrollX != 0 || scrollY != 0) {
		dx, dy := w.Input().ScrollDelta()
		w.ScrolledEvent.Fire(&ScrolledEventArgs{
			Widget: w,
			X:      scrollX,
			Y:      scrollY,
			DX:     dx,
			DY:     dy,
		})
	}

	if inside && w.TrackHover {
		w.Input().SetHovered()
	}
}

// SetLocation sets w's position to rect. This is usually not called directly, but by a layout.
func (w *Widget) SetLocation(rect image.Rectangle) {
	w.Rect = rect
}

// ElevateToNewInputLayer adds l to the top of the input layer stack, then sets w's input layer to l.
// ElevateToNewInputLayer adds l to layers, the widget's UI's, and makes it the widget's.
func (w *Widget) ElevateToNewInputLayer(layers *input.Layers, l *input.Layer) {
	layers.Add(l)
	w.inputLayer = l
}

func (w *Widget) Parent() *Widget {
	return w.parent
}

func (w *Widget) FireFocusEvent(focuser Focuser, focused bool, location image.Point) {
	w.FocusEvent.Fire(&FocusEventArgs{
		Widget:   focuser,
		Focused:  focused,
		Location: location,
	})
}

func (w *Widget) FireContextMenuEvent(target *Widget, l image.Point) {
	if target == nil {
		target = w
	}
	if target.ContextMenu != nil {
		w.ContextMenuEvent.Fire(&ContextMenuEventArgs{
			Widget:   target,
			Location: l,
		})
	}
}

func (w *Widget) FireToolTipEvent(window *Window, show bool) {
	w.markChanged()
	w.ToolTipEvent.Fire(&ToolTipEventArgs{
		Window: window,
		Show:   show,
	})
}

func (w *Widget) FireDragAndDropEvent(window *Window, show bool, dnd *DragAndDrop) {
	w.DragAndDropEvent.Fire(&DragAndDropEventArgs{
		Window: window,
		Show:   show,
		DnD:    dnd,
	})
}

// IsVisible will check if this particular widget is visible by checking Visibility of it and
// all the parents it has, as if one of the parents is not visible this widget will not be visible
// even if it has VisibilityShow.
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

// In checks if the x and y are inside of the widget
// even if they have a mask.
func (w *Widget) In(x, y int) bool {
	p := image.Point{x, y}
	in := p.In(w.Rect)
	if w.mask == nil || !in {
		return in
	}

	off := p.Sub(w.Rect.Min)

	x, y = off.X, off.Y
	i := ((x * 4) + (y * w.Rect.Dx() * 4) + 3)
	if len(w.mask)-1 < i {
		return false
	}
	return (w.mask[i] > 0)
}

func (w *Widget) SetTheme(theme *Theme) {
	w.theme = theme
}

// GetTheme returns the widget's theme: its own, or else its parent's, or
// else, at the top of a UI's tree, its container's or a window's, the
// UI's; nil for a widget in no UI.
func (w *Widget) GetTheme() *Theme {
	if w.theme != nil {
		return w.theme
	} else if w.parent != nil {
		return w.parent.GetTheme()
	}
	return w.uiTheme
}

// SetUITheme gives a widget at the top of a UI's tree, the UI's container
// or a window's, the UI's theme, which it and the widgets under it take
// when they have none of their own. The UI calls it; applications don't
// need to.
func (w *Widget) SetUITheme(theme *Theme) {
	w.uiTheme = theme
}
