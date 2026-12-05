package widget

import (
	"image"
	"image/color"
	"time"

	e_image "github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/input"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

type ToolTipPosition int

const (
	// The tooltip will follow the cursor around while visible.
	ToolTipPositionCursorFollow ToolTipPosition = iota
	// The tooltip will stick to where the cursor was when the tooltip was made visible.
	ToolTipPositionCursorSticky
	// The tooltip will display based on the Widget and Content anchor settings.
	// It defaults to opening right aligned and directly under the widget.
	ToolTipPositionWidget
	// The tooltip will display based on x/y (offset is required).
	ToolTipPositionAbsolute
	// The tooltip will display based on the Widget and Content anchor settings.
	// It defaults to opening right aligned and directly under the x: 0, y: 0.
	ToolTipPositionScreen
)

type ToolTipDirection int

// ToolTip shows its content over the interface for the widget it is given
// to (WidgetOpts.ToolTip): while the pointer rests on the widget, after
// Delay; on a finger's long press; or while keys or a gamepad have moved
// the focus onto the widget or a widget inside it, after Delay too.
type ToolTip struct {
	Position ToolTipPosition
	// WidgetOriginVertical was renamed to AnchorOriginVertical to make the it more generic and reuse it for ToolTipPositionScreen
	AnchorOriginVertical Anchor
	// WidgetOriginHorizontal was renamed to AnchorOriginHorizontal to make the it more generic and reuse it for ToolTipPositionScreen
	AnchorOriginHorizontal  Anchor
	ContentOriginVertical   Anchor
	ContentOriginHorizontal Anchor
	Delay                   time.Duration
	Offset                  image.Point
	KeepOnHover             bool
	content                 Containerer
	window                  *Window
	visible                 bool

	state          toolTipState
	armedUpdates   int  // the updates the pointer has rested since the tooltip armed
	waitOut        bool // hidden by a press over its widget: shown again once the pointer has left it
	ToolTipUpdater ToolTipUpdater
}
type ToolTipOpt func(t *ToolTip)
type ToolTipOptions struct {
}

var ToolTipOpts ToolTipOptions

type toolTipState func(*Widget) toolTipState

type ToolTipUpdater func(Containerer)

// Create a new Tooltip. This method allows you to specify
// every aspect of the displayed tooltip's content.
func NewToolTip(opts ...ToolTipOpt) *ToolTip {
	t := &ToolTip{
		Offset: image.Point{10, 10},
	}
	t.state = t.idleState()
	t.AnchorOriginHorizontal = AnchorEnd
	t.AnchorOriginVertical = AnchorEnd
	t.ContentOriginHorizontal = AnchorEnd
	t.ContentOriginVertical = AnchorStart
	for _, o := range opts {
		o(t)
	}

	t.Validate()

	t.window = NewWindow(
		WindowOpts.CloseMode(WindowCloseNone),
		WindowOpts.Contents(t.content),
	)

	return t
}

func (t *ToolTip) Validate() {
	if t.content == nil {
		panic("ToolTip: Contents is required.")
	}
}

// Create a new Text Tooltip with the following defaults:
//   - ProcessBBCode = true
//   - Padding = Top/Bottom: 5px Left/Right: 10px
//   - Delay = 800ms
//   - Offset = 0, 20
//   - ContentOriginHorizontal = AnchorEnd
//   - ContentOriginVertical = AnchorStart
//
// face, color and background may be nil: the tooltip then takes its theme's
// text face and color and its theme's panel background.
func NewTextToolTip(label string, face *text.Face, color color.Color, background *e_image.NineSlice) *ToolTip {
	tip, _ := newTextToolTip(label, face, color, background, true)
	return tip
}

// newTextToolTip makes a text tooltip as NewTextToolTip does, its text
// processing BBCode or not, and returns its text too.
func newTextToolTip(label string, face *text.Face, color color.Color, background *e_image.NineSlice, bbcode bool) (*ToolTip, *Text) {
	c := &themedPanel{NewContainer(
		ContainerOpts.BackgroundImage(background),
		ContainerOpts.AutoDisableChildren(),
		ContainerOpts.Layout(NewAnchorLayout(AnchorLayoutOpts.Padding(&Insets{
			Top:    5,
			Bottom: 5,
			Left:   10,
			Right:  10,
		}))),
	)}

	textOpts := []TextOpt{TextOpts.ProcessBBCode(bbcode), TextOpts.TextLabel(label)}
	if face != nil {
		textOpts = append(textOpts, TextOpts.TextFace(face))
	}
	if color != nil {
		textOpts = append(textOpts, TextOpts.TextColor(color))
	}
	txt := NewText(textOpts...)
	c.AddChild(txt)

	return NewToolTip(
		ToolTipOpts.Content(c),
		ToolTipOpts.Delay(800*time.Millisecond),
		ToolTipOpts.Offset(image.Point{0, 20}),
		ToolTipOpts.ContentOriginHorizontal(AnchorStart),
		ToolTipOpts.ContentOriginVertical(AnchorStart),
	), txt
}

// The container to be displayed.
func (o ToolTipOptions) Content(c Containerer) ToolTipOpt {
	return func(t *ToolTip) {
		t.content = c
	}
}

// The X/Y offsets from the Tooltip anchor point.
func (o ToolTipOptions) Offset(off image.Point) ToolTipOpt {
	return func(t *ToolTip) {
		t.Offset = off
	}
}

// The vertical position of the anchor on the widget. Only used when Position = WIDGET.
func (o ToolTipOptions) AnchorOriginVertical(anchorOriginVertical Anchor) ToolTipOpt {
	return func(t *ToolTip) {
		t.AnchorOriginVertical = anchorOriginVertical
	}
}

// The horizontal position of the anchor on the widget. Only used when Position = WIDGET.
func (o ToolTipOptions) AnchorOriginHorizontal(anchorOriginHorizontal Anchor) ToolTipOpt {
	return func(t *ToolTip) {
		t.AnchorOriginHorizontal = anchorOriginHorizontal
	}
}

// The vertical position of the anchor on the tooltip.
func (o ToolTipOptions) ContentOriginVertical(contentOriginVertical Anchor) ToolTipOpt {
	return func(t *ToolTip) {
		t.ContentOriginVertical = contentOriginVertical
	}
}

// The horizontal position of the anchor on the tooltip.
func (o ToolTipOptions) ContentOriginHorizontal(contentOriginHorizontal Anchor) ToolTipOpt {
	return func(t *ToolTip) {
		t.ContentOriginHorizontal = contentOriginHorizontal
	}
}

// Where to display the tooltip.
func (o ToolTipOptions) Position(position ToolTipPosition) ToolTipOpt {
	return func(t *ToolTip) {
		t.Position = position
	}
}

// How long to wait before displaying the tooltip.
func (o ToolTipOptions) Delay(d time.Duration) ToolTipOpt {
	return func(t *ToolTip) {
		t.Delay = d
	}
}

// A method that is called every draw call that the tooltip is visible.
// This allows you to hook into the draw loop to update the tooltip if necessary.
func (o ToolTipOptions) ToolTipUpdater(toolTipUpdater ToolTipUpdater) ToolTipOpt {
	return func(t *ToolTip) {
		t.ToolTipUpdater = toolTipUpdater
	}
}

// KeepOnHover will make it so if the user cursor is on the ToolTip it'll
// not be hidden as it does by default.
func (o ToolTipOptions) KeepOnHover(b bool) ToolTipOpt {
	return func(t *ToolTip) {
		t.KeepOnHover = b
	}
}

func (t *ToolTip) Update(parent *Widget) {
	newState := t.state(parent)
	if newState != nil {
		t.state = newState
	}
}

// pressed reports whether a mouse button is held, which hides a tooltip.
func pressed(in *input.State) bool {
	return in.MouseButtonPressed(ebiten.MouseButtonLeft) || in.MouseButtonPressed(ebiten.MouseButtonMiddle) ||
		in.MouseButtonPressed(ebiten.MouseButtonRight)
}

// hidden hides the tooltip as a press or its widget hidden does, telling
// of it once, and keeps it hidden after a press over its widget until the
// pointer leaves the widget.
func (t *ToolTip) hidden(parent *Widget, press, over bool) {
	if press && over {
		t.waitOut = true
	}
	if t.visible {
		t.visible = false
		parent.FireToolTipEvent(t.window, false)
	}
}

// forFocus reports whether parent's tooltip shows for the focus: keys or a
// gamepad navigate, so the pointer is sent away and only the focus shows
// where the player is, and the focus is on parent or a widget inside it.
func forFocus(parent *Widget) bool {
	return parent.Input().PointerIsAway() && parent.holdsFocus()
}

// pointerOn reports whether the pointer at p is on parent, where no other
// window's widgets take it.
func pointerOn(parent *Widget, p image.Point) bool {
	return p.In(parent.Rect) && parent.EffectiveInputLayer().ActiveFor(p.X, p.Y, input.LayerEventTypeAny)
}

// The tooltip shows for the pointer resting on its widget, or for the focus
// on it while keys or a gamepad navigate (forFocus): idle, then armed for
// the delay, then showing, until what it shows for goes.
func (t *ToolTip) idleState() toolTipState {
	return func(parent *Widget) toolTipState {
		x, y := parent.Input().CursorPosition()
		p := image.Point{x, y}
		over := p.In(parent.Rect)
		if !over {
			t.waitOut = false
		}
		if press := pressed(parent.Input()); press || !parent.IsVisible() {
			t.hidden(parent, press, over)
			return nil
		}
		focus := forFocus(parent)
		if !focus && (t.waitOut || !pointerOn(parent, p)) {
			return nil
		}
		if t.Delay <= 0 {
			return t.showingState(p, focus)
		}
		t.armedUpdates = 0
		return t.armedState(focus)
	}
}

// gone reports whether what the tooltip shows for has gone, hiding it
// then: for the focus, the focus leaving its widget or keys and gamepads
// no longer navigating; for the pointer, a press or the pointer leaving
// the widget, unless KeepOnHover keeps it while on the tooltip.
func (t *ToolTip) gone(parent *Widget, focus bool, cp image.Point) bool {
	press := pressed(parent.Input())
	switch {
	case focus && forFocus(parent):
	case !focus && !press && pointerOn(parent, cp):
	case !focus && t.KeepOnHover && cp.In(t.content.GetWidget().Rect):
	default:
		t.hidden(parent, press, cp.In(parent.Rect))
		return true
	}
	return false
}

// armedState waits for the delay, counted in updates, the pointer resting
// on the widget or the focus staying, then shows the tooltip from the next
// update on.
func (t *ToolTip) armedState(focus bool) toolTipState {
	return func(parent *Widget) toolTipState {
		x, y := parent.Input().CursorPosition()
		cp := image.Point{x, y}
		if t.gone(parent, focus, cp) {
			return t.idleState()
		}
		t.armedUpdates++
		if t.armedUpdates >= updatesIn(t.Delay) {
			return t.showingState(cp, focus)
		}
		return nil
	}
}

// showingState shows the tooltip where its Position puts it, from p, where
// the pointer was as it armed. For the focus no pointer shows where the
// player is, so a tooltip placed by the pointer is placed as if the
// pointer rested at the middle of its widget's bottom edge.
func (t *ToolTip) showingState(p image.Point, focus bool) toolTipState {
	return func(parent *Widget) toolTipState {
		x, y := parent.Input().CursorPosition()
		cp := image.Point{x, y}
		if t.gone(parent, focus, cp) {
			return t.idleState()
		}
		if w := t.window.GetContainer().GetWidget(); w.GetTheme() == nil {
			w.SetUITheme(parent.GetTheme()) // its widget's, until its window joins the UI and takes the UI's
		}
		sx, sy := t.content.PreferredSize()

		position := p
		switch t.Position {
		case ToolTipPositionCursorSticky:
			// Where the pointer was as the tooltip armed.
		case ToolTipPositionCursorFollow:
			position = cp
		case ToolTipPositionWidget:
			position = t.processWidgetPosition(parent.Rect)
		case ToolTipPositionAbsolute:
			position = image.Point{}
		case ToolTipPositionScreen:
			position = t.processScreenPosition(parent.Input().Size())
		}
		if focus && (t.Position == ToolTipPositionCursorFollow || t.Position == ToolTipPositionCursorSticky) {
			position = image.Pt((parent.Rect.Min.X+parent.Rect.Max.X)/2, parent.Rect.Max.Y)
		}
		position = position.Add(t.Offset)
		position = t.processContentPosition(position, sx, sy, parent.Rect, parent.Input().Size())

		if t.ToolTipUpdater != nil {
			t.ToolTipUpdater(t.content)
		}

		r := image.Rect(0, 0, sx, sy)
		r = r.Add(position)
		t.window.SetLocation(r)
		t.content.SetLocation(r)
		if !t.visible {
			parent.FireToolTipEvent(t.window, true)
			t.visible = true
		}
		return nil // showing still
	}
}

// hide hides the tooltip if it shows and sets it idle, as its widget stops
// showing it.
func (t *ToolTip) hide(parent *Widget) {
	if t.visible {
		t.visible = false
		parent.FireToolTipEvent(t.window, false)
	}
	t.state = t.idleState()
}

func (t *ToolTip) processWidgetPosition(widgetRect image.Rectangle) image.Point {
	p := image.Point{}
	switch t.AnchorOriginVertical {
	case AnchorStart:
		switch t.AnchorOriginHorizontal {
		case AnchorStart:
			p.X = widgetRect.Min.X
			p.Y = widgetRect.Min.Y
		case AnchorCenter:
			p.X = widgetRect.Min.X + (widgetRect.Dx() / 2)
			p.Y = widgetRect.Min.Y
		case AnchorEnd:
			p.X = widgetRect.Max.X
			p.Y = widgetRect.Min.Y
		}
	case AnchorCenter:
		switch t.AnchorOriginHorizontal {
		case AnchorStart:
			p.X = widgetRect.Min.X
			p.Y = widgetRect.Min.Y + (widgetRect.Dy() / 2)
		case AnchorCenter:
			p.X = widgetRect.Min.X + (widgetRect.Dx() / 2)
			p.Y = widgetRect.Min.Y + (widgetRect.Dy() / 2)
		case AnchorEnd:
			p.X = widgetRect.Max.X
			p.Y = widgetRect.Min.Y + (widgetRect.Dy() / 2)
		}
	case AnchorEnd:
		switch t.AnchorOriginHorizontal {
		case AnchorStart:
			p.X = widgetRect.Min.X
			p.Y = widgetRect.Max.Y
		case AnchorCenter:
			p.X = widgetRect.Min.X + (widgetRect.Dx() / 2)
			p.Y = widgetRect.Max.Y
		case AnchorEnd:
			p.X = widgetRect.Max.X
			p.Y = widgetRect.Max.Y
		}
	}
	return p
}

func (t *ToolTip) processScreenPosition(screen image.Point) image.Point {
	windowSize := screen
	p := image.Point{}
	switch t.AnchorOriginHorizontal {
	case AnchorStart:
		p.X = 0
	case AnchorCenter:
		p.X = windowSize.X / 2
	case AnchorEnd:
		p.X = windowSize.X
	}
	switch t.AnchorOriginVertical {
	case AnchorStart:
		p.Y = 0
	case AnchorCenter:
		p.Y = windowSize.Y / 2
	case AnchorEnd:
		p.Y = windowSize.Y
	}
	return p
}

func (t *ToolTip) processContentPosition(p image.Point, sx, sy int, widgetRect image.Rectangle, screen image.Point) image.Point {
	result := processContentPositionWorker(p, sx, sy, t.ContentOriginHorizontal, t.ContentOriginVertical)
	windowSize := screen
	horizontalAnchor := t.ContentOriginHorizontal
	if result.X+sx > windowSize.X {
		horizontalAnchor = AnchorEnd
		if t.Position == ToolTipPositionWidget {
			p.X = widgetRect.Min.X
		}
		p.X -= 2 * t.Offset.X
		result = processContentPositionWorker(p, sx, sy, horizontalAnchor, t.ContentOriginVertical)
	} else if result.X < 0 {
		p.X -= 2 * t.Offset.X
		horizontalAnchor = AnchorStart
		result = processContentPositionWorker(p, sx, sy, horizontalAnchor, t.ContentOriginVertical)
	}

	if result.Y+sy > windowSize.Y {
		if t.Position == ToolTipPositionWidget {
			p.Y = widgetRect.Min.Y
		}
		p.Y -= 2 * t.Offset.Y
		result = processContentPositionWorker(p, sx, sy, horizontalAnchor, AnchorEnd)
	} else if result.Y < 0 {
		p.Y -= 2 * t.Offset.Y
		result = processContentPositionWorker(p, sx, sy, horizontalAnchor, AnchorStart)
	}

	// Within the screen still: a tooltip wider or taller than the room on
	// both sides of the pointer starts at the screen's edge.
	result.X = max(0, min(result.X, windowSize.X-sx))
	result.Y = max(0, min(result.Y, windowSize.Y-sy))
	return result
}

func processContentPositionWorker(p image.Point, sx int, sy int, originHorizontal Anchor, originVertical Anchor) image.Point {
	switch originVertical {
	case AnchorStart:
		switch originHorizontal {
		case AnchorStart:
			// Do nothing
		case AnchorCenter:
			p.X -= (sx / 2)
		case AnchorEnd:
			p.X -= sx
		}
	case AnchorCenter:
		switch originHorizontal {
		case AnchorStart:
			p.Y -= (sy / 2)
		case AnchorCenter:
			p.X -= (sx / 2)
			p.Y -= (sy / 2)
		case AnchorEnd:
			p.X -= sx
			p.Y -= (sy / 2)
		}
	case AnchorEnd:
		switch originHorizontal {
		case AnchorStart:
			p.Y -= sy
		case AnchorCenter:
			p.X -= (sx / 2)
			p.Y -= sy
		case AnchorEnd:
			p.X -= sx
			p.Y -= sy
		}
	}
	return p
}
