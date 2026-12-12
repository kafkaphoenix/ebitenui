package input

import (
	"image"
	"slices"
)

// Layerer may be implemented by widgets that need to set up input layers on their UI's stack.
type Layerer interface {
	// SetupInputLayer adds the widget's input layers to layers, its UI's, and may defer more with
	// layers.Defer, to add them above those added now.
	SetupInputLayer(layers *Layers)
}

// SetupInputLayerFunc is a function that adds input layers to a UI's stack, as a Layerer does.
type SetupInputLayerFunc func(layers *Layers)

// A Layer is an input layer that can be used to block user input from lower layers of the user interface.
// For example, if two clickable areas overlap each other, clicking on the overlapping part should only result
// in a click event sent to the upper area instead of both. Input layers can be used to achieve this.
//
// Input layers are stacked: Lower layers may be eligible to handle an event if upper layers are not, or if
// upper layers specify to pass events on to lower layers regardless.
//
// Input layers may specify a screen Rectangle as their area of interest, or they may specify to cover the
// full screen.
type Layer struct {
	// DebugLabel is a label used in debugging to distinguish input layers. It is not used in any other way.
	DebugLabel string

	// EventTypes is a bit mask that specifies the types of events the input layer is eligible for.
	EventTypes LayerEventType

	// BlockLower specifies if events will be passed on to lower input layers even if the current layer
	// is eligible to handle them.
	BlockLower bool

	// FullScreen specifies if the input layer covers the full screen.
	FullScreen bool

	// RectFunc is a function that returns the input layer's screen area of interest. This function is only
	// called if FullScreen is false.
	RectFunc LayerRectFunc

	// ContainsFunc, if set, reports whether the input layer covers a screen position, for an area no
	// rectangle describes; FullScreen and RectFunc are not used then.
	ContainsFunc func(x, y int) bool

	invalid bool
	layers  *Layers // the stack it was last added to
}

// LayerRectFunc is a function that returns a Layer's screen area of interest.
type LayerRectFunc func() image.Rectangle

// LayerEventType is a type of input event, such as mouse button press or release, wheel click, and so on.
type LayerEventType uint16

const (
	// LayerEventTypeAny is used for ActiveFor to indicate no special event types.
	LayerEventTypeAny = LayerEventType(0)
)

const (
	// LayerEventTypeMouseButton indicates an interest in mouse button events.
	LayerEventTypeMouseButton = LayerEventType(1 << iota)

	// LayerEventTypeWheel indicates an interest in mouse wheel events.
	LayerEventTypeWheel

	// LayerEventTypeAll indicates an interest in all event types.
	LayerEventTypeAll = LayerEventType(^uint16(0))
)

// Layers is a UI's stack of input layers, rebuilt from its widgets as it draws, over its default layer: the
// bottom-most, full screen, eligible for every event type. Each UI owns its own, so the layers of one never
// decide what reaches another's widgets. The zero value is ready to use.
type Layers struct {
	stack    []*Layer
	deferred []SetupInputLayerFunc
	def      Layer
}

// looseLayer is the default layer of a widget in no UI: nothing above it, it takes every event. It is never added
// to a stack.
var looseLayer = Layer{DebugLabel: "no UI", EventTypes: LayerEventTypeAll, BlockLower: true, FullScreen: true}

// Loose returns the layer of a widget in no UI, which takes every event: nothing is above it.
func Loose() *Layer { return &looseLayer }

// Default returns the stack's default layer, the bottom-most.
func (ls *Layers) Default() *Layer {
	if ls.def.layers == nil {
		ls.def = Layer{DebugLabel: "default", EventTypes: LayerEventTypeAll, BlockLower: true, FullScreen: true, layers: ls}
	}
	return &ls.def
}

// Add adds l at the top of the stack.
//
// Layers are only valid for the duration of a frame. Layers are removed automatically for the next frame. A
// layer added again in a later frame is valid again, so a widget can keep its layer instead of making one each
// frame.
func (ls *Layers) Add(l *Layer) {
	if l.EventTypes == LayerEventTypeAny {
		panic("input: LayerEventTypeAny is not a layer's event types; LayerEventTypeAll is every type.")
	}

	l.invalid = false
	l.layers = ls
	ls.stack = append(ls.stack, l)
}

// Defer has s add its layers after those being added now, above them all.
func (ls *Layers) Defer(s SetupInputLayerFunc) {
	ls.deferred = append(ls.deferred, s)
}

// Valid returns whether l is on this frame's layer stack, or was never added to one: a layer added in an earlier
// frame and not since is not.
func (l *Layer) Valid() bool {
	return !l.invalid
}

// ActiveFor returns whether l is eligible for an event of type eventType, according to l.EventTypes. It returns
// false if l is not a fullscreen layer and does not contain the position x,y.
func (l *Layer) ActiveFor(x int, y int, eventType LayerEventType) bool {
	if !l.Valid() {
		return false
	}
	ls := l.layers
	if ls == nil { // never added: only a widget's in no UI takes events
		return l == &looseLayer
	}

	for _, layer := range slices.Backward(ls.stack) {
		if !layer.contains(x, y) {
			continue
		}

		if eventType != LayerEventTypeAny && layer.EventTypes&eventType != eventType {
			continue
		}

		if layer != l {
			if layer.BlockLower {
				return false
			}
			continue
		}

		return true
	}

	return l == &ls.def
}

func (l *Layer) contains(x int, y int) bool {
	if l.ContainsFunc != nil {
		return l.ContainsFunc(x, y)
	}
	if l.FullScreen {
		return true
	}
	return image.Point{x, y}.In(l.RectFunc())
}

// Setup rebuilds the stack from roots, the UI's container and windows, bottom to top, and what they defer after
// them all, in order. The UI calls it as it draws.
func (ls *Layers) Setup(roots []Layerer) {
	for _, layer := range ls.stack {
		layer.invalid = true
	}
	ls.stack = ls.stack[:0]

	for _, l := range roots {
		l.SetupInputLayer(ls)
	}
	for i := 0; i < len(ls.deferred); i++ { // a deferred setup may defer more
		ls.deferred[i](ls)
	}
	clear(ls.deferred)
	ls.deferred = ls.deferred[:0]
	clear(ls.stack[len(ls.stack):cap(ls.stack)]) // holds no layer it dropped
}
