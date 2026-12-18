package widget

import (
	img "image"

	"github.com/ebitenui/ebitenui/event"
	"github.com/ebitenui/ebitenui/image"
	"github.com/hajimehoshi/ebiten/v2"
)

// The pointer over a text input, and the left button pressed on it, as a
// button tells of them, and the images and colors they show.

// TextInputPressedEventArgs are the arguments of a text input's
// PressedEvent: the input, and the pointer's place off its corner.
type TextInputPressedEventArgs struct {
	TextInput        *TextInput
	OffsetX, OffsetY int
}

// TextInputReleasedEventArgs are the arguments of a text input's
// ReleasedEvent: the input, whether the pointer is inside it, and the
// pointer's place off its corner.
type TextInputReleasedEventArgs struct {
	TextInput        *TextInput
	Inside           bool
	OffsetX, OffsetY int
}

// TextInputClickedEventArgs are the arguments of a text input's
// ClickedEvent: the input, and the pointer's place off its corner.
type TextInputClickedEventArgs struct {
	TextInput        *TextInput
	OffsetX, OffsetY int
}

// TextInputHoverEventArgs are the arguments of a text input's
// CursorEnteredEvent, CursorMovedEvent and CursorExitedEvent: the input,
// whether the pointer entered it (on entering and leaving), the pointer's
// place off its corner, and how far it moved (on moving).
type TextInputHoverEventArgs struct {
	TextInput        *TextInput
	Entered          bool
	OffsetX, OffsetY int
	DiffX, DiffY     int
}

type (
	// TextInputPressedHandlerFunc is a function told of the left button
	// going down on a text input (TextInputOpts.PressedHandler).
	TextInputPressedHandlerFunc func(args *TextInputPressedEventArgs)
	// TextInputReleasedHandlerFunc is a function told of the left button
	// coming up after a press on a text input
	// (TextInputOpts.ReleasedHandler).
	TextInputReleasedHandlerFunc func(args *TextInputReleasedEventArgs)
	// TextInputClickedHandlerFunc is a function told of a click on a text
	// input (TextInputOpts.ClickedHandler).
	TextInputClickedHandlerFunc func(args *TextInputClickedEventArgs)
	// TextInputCursorHoverHandlerFunc is a function told of the pointer
	// entering, moving over or leaving a text input
	// (TextInputOpts.CursorEnteredHandler, CursorMovedHandler and
	// CursorExitedHandler).
	TextInputCursorHoverHandlerFunc func(args *TextInputHoverEventArgs)
)

// PressedHandler is called as the left button goes down on the input.
func (o TextInputOptions) PressedHandler(f TextInputPressedHandlerFunc) TextInputOpt {
	return func(t *TextInput) { t.PressedEvent.AddHandler(event.WrapHandler(f)) }
}

// ReleasedHandler is called as the left button pressed on the input comes
// up, inside it or not.
func (o TextInputOptions) ReleasedHandler(f TextInputReleasedHandlerFunc) TextInputOpt {
	return func(t *TextInput) { t.ReleasedEvent.AddHandler(event.WrapHandler(f)) }
}

// ClickedHandler is called as the left button pressed on the input comes
// up on it.
func (o TextInputOptions) ClickedHandler(f TextInputClickedHandlerFunc) TextInputOpt {
	return func(t *TextInput) { t.ClickedEvent.AddHandler(event.WrapHandler(f)) }
}

// CursorEnteredHandler is called as the pointer comes over the input.
func (o TextInputOptions) CursorEnteredHandler(f TextInputCursorHoverHandlerFunc) TextInputOpt {
	return func(t *TextInput) { t.CursorEnteredEvent.AddHandler(event.WrapHandler(f)) }
}

// CursorMovedHandler is called as the pointer moves over the input.
func (o TextInputOptions) CursorMovedHandler(f TextInputCursorHoverHandlerFunc) TextInputOpt {
	return func(t *TextInput) { t.CursorMovedEvent.AddHandler(event.WrapHandler(f)) }
}

// CursorExitedHandler is called as the pointer leaves the input.
func (o TextInputOptions) CursorExitedHandler(f TextInputCursorHoverHandlerFunc) TextInputOpt {
	return func(t *TextInput) { t.CursorExitedEvent.AddHandler(event.WrapHandler(f)) }
}

// tellHover tells of the pointer entering or leaving the input, off from
// its corner, as it comes on or goes, or as the input is enabled or
// disabled under it: its hover events tell of it only while it is enabled.
func (t *TextInput) tellHover(off img.Point) {
	changed, entered := t.hover.change(!t.widget.IsDisabled())
	if !changed {
		return
	}
	e := t.CursorExitedEvent
	if entered {
		e = t.CursorEnteredEvent
	}
	event.FireNew(e, t.GetWidget().Queue(), TextInputHoverEventArgs{TextInput: t, Entered: entered, OffsetX: off.X, OffsetY: off.Y})
}

// pointerOpts are the widget options that track the pointer and the left
// button for the states and tell of them.
func (t *TextInput) pointerOpts() []Opt {
	return []Opt{
		Opts.CursorEnterHandler(func(args *CursorEnterEventArgs) {
			t.hover.on = true
			t.tellHover(img.Pt(args.OffsetX, args.OffsetY))
		}),
		Opts.CursorMoveHandler(func(args *CursorMoveEventArgs) {
			if t.hover.told {
				event.FireNew(t.CursorMovedEvent, t.GetWidget().Queue(), TextInputHoverEventArgs{TextInput: t, OffsetX: args.OffsetX, OffsetY: args.OffsetY, DiffX: args.DiffX, DiffY: args.DiffY})
			}
		}),
		Opts.CursorExitHandler(func(args *CursorExitEventArgs) {
			t.hover.on = false
			t.tellHover(img.Pt(args.OffsetX, args.OffsetY))
		}),
		Opts.MouseButtonPressedHandler(func(args *MouseButtonPressedEventArgs) {
			if args.Button != ebiten.MouseButtonLeft { // a disabled input gets no presses
				return
			}
			t.pressing = true
			event.FireNew(t.PressedEvent, t.GetWidget().Queue(), TextInputPressedEventArgs{TextInput: t, OffsetX: args.OffsetX, OffsetY: args.OffsetY})
		}),
		Opts.MouseButtonReleasedHandler(func(args *MouseButtonReleasedEventArgs) {
			if t.pressing && !t.widget.IsDisabled() && args.Button == ebiten.MouseButtonLeft {
				event.FireNew(t.ReleasedEvent, t.GetWidget().Queue(), TextInputReleasedEventArgs{TextInput: t, Inside: args.Inside, OffsetX: args.OffsetX, OffsetY: args.OffsetY})
			}
			t.pressing = false
		}),
		Opts.MouseButtonClickedHandler(func(args *MouseButtonClickedEventArgs) {
			if args.Button == ebiten.MouseButtonLeft {
				event.FireNew(t.ClickedEvent, t.GetWidget().Queue(), TextInputClickedEventArgs{TextInput: t, OffsetX: args.OffsetX, OffsetY: args.OffsetY})
			}
		}),
	}
}

// stateImage returns the image for the input's state: Disabled, or
// PressedDisabled while pressed; Hover while focused or hovered, or
// PressedHover while pressed too; Pressed while pressed on it; otherwise,
// and for a state without an image, Idle.
func (t *TextInput) stateImage() *image.NineSlice {
	i := t.computedParams.Image
	pressed := t.pressing && t.hover.on
	switch {
	case t.widget.IsDisabled():
		if pressed && i.PressedDisabled != nil {
			return i.PressedDisabled
		}
		return first(i.Disabled, i.Idle)
	case (t.focused || t.hover.on) && i.Hover != nil:
		if pressed && i.PressedHover != nil {
			return i.PressedHover
		}
		return i.Hover
	case pressed && i.Pressed != nil:
		return i.Pressed
	}
	return i.Idle
}
