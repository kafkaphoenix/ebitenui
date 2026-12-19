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

// ToolTipPosition is where a tooltip shows (ToolTipOpts.Position): at the
// pointer, at its widget, at a point of the screen, or at its offset.
type ToolTipPosition int

const (
	// ToolTipPositionCursorFollow shows the tooltip at the pointer,
	// following it while it shows; the default.
	ToolTipPositionCursorFollow ToolTipPosition = iota
	// ToolTipPositionCursorSticky shows the tooltip where the pointer
	// rested as it came to show.
	ToolTipPositionCursorSticky
	// ToolTipPositionWidget shows the tooltip at the point of its widget
	// the anchor origins name: by default under it, right-aligned with it.
	ToolTipPositionWidget
	// ToolTipPositionAbsolute shows the tooltip at its offset from the
	// screen's top left corner.
	ToolTipPositionAbsolute
	// ToolTipPositionScreen shows the tooltip at the point of the screen
	// the anchor origins name, its content's origin there: by default the
	// bottom right.
	ToolTipPositionScreen
)

// ToolTip shows its content over the interface for the widget it is given
// to (Opts.ToolTip): while the pointer rests on the widget, after
// Delay; on a finger's long press; or while keys or a gamepad have moved
// the focus onto the widget or a widget inside it, after Delay too. A
// disabled widget shows it only with ShowOnDisabled.
type ToolTip struct {
	// Position, the origins, Delay, Offset, KeepOnHover and ShowOnDisabled
	// are as the options of the same names set them (ToolTipOpts).
	Position                ToolTipPosition
	AnchorOriginVertical    Anchor
	AnchorOriginHorizontal  Anchor
	ContentOriginVertical   Anchor
	ContentOriginHorizontal Anchor
	Delay                   time.Duration
	Offset                  image.Point
	KeepOnHover             bool
	ShowOnDisabled          bool
	content                 Containerer
	window                  *Window
	visible                 bool

	state          toolTipState
	armedUpdates   int            // the updates the pointer has rested since the tooltip armed
	waitOut        bool           // hidden by a press over its widget: shown again once the pointer has left it
	ToolTipUpdater ToolTipUpdater // as its option sets it
}

// ToolTipOpt is an option of NewToolTip: it configures the tooltip.
type ToolTipOpt func(t *ToolTip)

// ToolTipOptions is the type of ToolTipOpts, whose methods are the options
// of NewToolTip.
type ToolTipOptions struct {
}

// ToolTipOpts holds the options of NewToolTip.
var ToolTipOpts ToolTipOptions

type toolTipState func(*Widget) toolTipState

// ToolTipUpdater is called with a tooltip's content each update it shows,
// to update what it shows (ToolTipOpts.ToolTipUpdater).
type ToolTipUpdater func(Containerer)

// NewToolTip makes a tool tip from opts, its content and every aspect of
// how it shows.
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

// Validate panics if the tooltip has no content.
func (t *ToolTip) Validate() {
	if t.content == nil {
		panic("ToolTip: Contents is required.")
	}
}

// NewTextToolTip makes a tool tip showing label, with these defaults:
//   - ProcessBBCode = true
//   - Padding = Top/Bottom: 5px Left/Right: 10px
//   - Delay = 800ms
//   - Offset = 0, 20
//   - ContentOriginHorizontal = AnchorStart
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
	c := newThemedPanel(
		ContainerOpts.BackgroundImage(background),
		ContainerOpts.Layout(NewAnchorLayout(AnchorLayoutOpts.Padding(&Insets{
			Top:    5,
			Bottom: 5,
			Left:   10,
			Right:  10,
		}))),
	)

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

// Content sets the container the tooltip shows; it is required.
func (o ToolTipOptions) Content(c Containerer) ToolTipOpt {
	return func(t *ToolTip) {
		t.content = c
	}
}

// Offset sets how far from its anchor point the tooltip shows; 10, 10 by
// default. Where the tooltip would cross an edge of the screen it shows on
// the other side: of its widget, with ToolTipPositionWidget, the offset the
// gap; else of its anchor point, the offset mirrored.
func (o ToolTipOptions) Offset(off image.Point) ToolTipOpt {
	return func(t *ToolTip) {
		t.Offset = off
	}
}

// AnchorOriginVertical sets where the anchor point is up and down on the
// widget, or the screen, with ToolTipPositionWidget and
// ToolTipPositionScreen; at the end by default.
func (o ToolTipOptions) AnchorOriginVertical(anchorOriginVertical Anchor) ToolTipOpt {
	return func(t *ToolTip) {
		t.AnchorOriginVertical = anchorOriginVertical
	}
}

// AnchorOriginHorizontal sets where the anchor point is across the widget,
// or the screen, with ToolTipPositionWidget and ToolTipPositionScreen; at
// the end by default.
func (o ToolTipOptions) AnchorOriginHorizontal(anchorOriginHorizontal Anchor) ToolTipOpt {
	return func(t *ToolTip) {
		t.AnchorOriginHorizontal = anchorOriginHorizontal
	}
}

// ContentOriginVertical sets which point of the tooltip, up and down, goes
// at its anchor point; its start by default.
func (o ToolTipOptions) ContentOriginVertical(contentOriginVertical Anchor) ToolTipOpt {
	return func(t *ToolTip) {
		t.ContentOriginVertical = contentOriginVertical
	}
}

// ContentOriginHorizontal sets which point of the tooltip, across, goes at
// its anchor point; its end by default.
func (o ToolTipOptions) ContentOriginHorizontal(contentOriginHorizontal Anchor) ToolTipOpt {
	return func(t *ToolTip) {
		t.ContentOriginHorizontal = contentOriginHorizontal
	}
}

// Position sets where the tooltip shows; at the pointer, following it, by
// default.
func (o ToolTipOptions) Position(position ToolTipPosition) ToolTipOpt {
	return func(t *ToolTip) {
		t.Position = position
	}
}

// Delay sets how long the pointer rests on the widget, or the focus stays
// on it, before the tooltip shows.
func (o ToolTipOptions) Delay(d time.Duration) ToolTipOpt {
	return func(t *ToolTip) {
		t.Delay = d
	}
}

// ToolTipUpdater sets a function called with the tooltip's content each
// update it shows, to update what it shows.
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

// ShowOnDisabled shows the tooltip on its widget while it is disabled too,
// as one telling why; by default a disabled widget shows none.
func (o ToolTipOptions) ShowOnDisabled(b bool) ToolTipOpt {
	return func(t *ToolTip) {
		t.ShowOnDisabled = b
	}
}

// Update shows or hides the tooltip of parent, its widget, as the pointer,
// a touch and the focus go; a widget's Update calls it.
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

// pointerOn reports whether the pointer at p reaches parent (Widget.reaches).
func pointerOn(parent *Widget, p image.Point) bool {
	return parent.reaches(p.X, p.Y)
}

// The tooltip shows for the pointer resting on its widget, or for the focus
// on it while keys or a gamepad navigate (forFocus): idle, then armed for
// the delay, then showing, until what it shows for goes.
func (t *ToolTip) idleState() toolTipState {
	return func(parent *Widget) toolTipState {
		x, y := parent.Input().CursorPosition()
		p := image.Point{x, y}
		over := parent.In(x, y)
		if !over {
			t.waitOut = false
		}
		if press := pressed(parent.Input()); press || !parent.IsVisible() || t.offOn(parent) {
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

// offOn reports whether the tooltip shows on parent no more: disabled,
// without ShowOnDisabled.
func (t *ToolTip) offOn(parent *Widget) bool {
	return parent.IsDisabled() && !t.ShowOnDisabled
}

// gone reports whether what the tooltip shows for has gone, hiding it
// then: its widget disabled, without ShowOnDisabled; for the focus, the
// focus leaving its widget or keys and gamepads no longer navigating; for
// the pointer, a press or the pointer leaving the widget, unless
// KeepOnHover keeps it while on the tooltip.
func (t *ToolTip) gone(parent *Widget, focus bool, cp image.Point) bool {
	press := pressed(parent.Input())
	switch {
	case t.offOn(parent):
	case focus && forFocus(parent):
		return false
	case !focus && !press && pointerOn(parent, cp):
		return false
	case !focus && t.KeepOnHover && t.content.GetWidget().In(cp.X, cp.Y):
		return false
	}
	t.hidden(parent, press, parent.In(cp.X, cp.Y))
	return true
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
		if !t.visible { // opening: in its widget, for its theme, input layer, visibility and disabled state
			t.window.GetContainer().GetWidget().setParent(parent)
		}
		sx, sy := t.content.PreferredSize()

		position := p
		switch t.Position {
		case ToolTipPositionCursorSticky:
			// Where the pointer was as the tooltip armed.
		case ToolTipPositionCursorFollow:
			position = cp
		case ToolTipPositionWidget:
			position = anchoredIn(parent.Rect, image.Point{}, t.AnchorOriginHorizontal, t.AnchorOriginVertical)
		case ToolTipPositionAbsolute:
			position = image.Point{}
		case ToolTipPositionScreen:
			position = anchoredIn(image.Rectangle{Max: parent.Input().Size()}, image.Point{}, t.AnchorOriginHorizontal, t.AnchorOriginVertical)
		}
		if focus && (t.Position == ToolTipPositionCursorFollow || t.Position == ToolTipPositionCursorSticky) {
			position = image.Pt((parent.Rect.Min.X+parent.Rect.Max.X)/2, parent.Rect.Max.Y)
		}
		position = position.Add(t.Offset)
		position = t.placed(position, image.Pt(sx, sy), parent.Rect, parent.Input().Size())

		if t.ToolTipUpdater != nil {
			t.ToolTipUpdater(t.content)
		}

		r := image.Rect(0, 0, sx, sy)
		r = r.Add(position)
		t.window.SetLocation(r)
		t.content.SetLocation(r)
		if !t.visible || !t.window.inUI() { // opening, or closed by its UI as it changed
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

// placed returns where the tooltip's content, size big, starts with its
// origin at p. Where it would cross an edge of the screen it goes on the
// other side: of its widget, placed by it, the offset the gap; else of p,
// the offset mirrored. It stays within the screen.
func (t *ToolTip) placed(p, size image.Point, widget image.Rectangle, screen image.Point) image.Point {
	h, v := t.ContentOriginHorizontal, t.ContentOriginVertical
	at := originAt(p, size, h, v)
	switch {
	case at.X+size.X > screen.X:
		h, p.X = AnchorEnd, t.flipped(p.X, widget.Min.X, t.Offset.X)
	case at.X < 0:
		h, p.X = AnchorStart, t.flipped(p.X, widget.Max.X, t.Offset.X)
	}
	switch {
	case at.Y+size.Y > screen.Y:
		v, p.Y = AnchorEnd, t.flipped(p.Y, widget.Min.Y, t.Offset.Y)
	case at.Y < 0:
		v, p.Y = AnchorStart, t.flipped(p.Y, widget.Max.Y, t.Offset.Y)
	}
	at = originAt(p, size, h, v)
	// A tooltip wider or taller than the room on both sides starts at the
	// screen's edge.
	at.X = max(0, min(at.X, screen.X-size.X))
	at.Y = max(0, min(at.Y, screen.Y-size.Y))
	return at
}

// flipped returns where along an axis the tooltip's origin goes on the
// other side: off before the widget's edge, placed by its widget; else
// off before p, the point it was offset from.
func (t *ToolTip) flipped(p, edge, off int) int {
	if t.Position == ToolTipPositionWidget {
		return edge - off
	}
	return p - 2*off
}
