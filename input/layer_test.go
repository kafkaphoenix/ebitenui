package input_test

import (
	"image"
	"testing"

	"github.com/ebitenui/ebitenui/input"

	"github.com/matryer/is"
)

// funcLayerer sets its layers up with a function.
type funcLayerer func(layers *input.Layers)

func (f funcLayerer) SetupInputLayer(layers *input.Layers) { f(layers) }

// Setting a stack up has each root set its layers up, once.
func TestLayers_Setup(t *testing.T) {
	var ls input.Layers
	calls := 0
	ls.Setup([]input.Layerer{funcLayerer(func(*input.Layers) { calls++ })})
	if calls != 1 {
		t.Errorf("the layerer set its layers up %d times, want once", calls)
	}
}

// What the layerers defer runs after every layerer has set its own layers
// up, in the order deferred, and what a deferred setup defers after it, so
// a layer deferred lies above them all.
func TestLayers_DeferredAfterAll(t *testing.T) {
	is := is.New(t)

	var ls input.Layers
	var order []string
	layerer := func(name string) input.Layerer {
		return funcLayerer(func(layers *input.Layers) {
			order = append(order, name)
			layers.Defer(func(layers *input.Layers) {
				order = append(order, name+" deferred")
				layers.Defer(func(*input.Layers) { order = append(order, name+" deferred again") })
			})
		})
	}
	ls.Setup([]input.Layerer{layerer("a"), layerer("b")})
	is.Equal(order, []string{"a", "b", "a deferred", "b deferred", "a deferred again", "b deferred again"})
	order = nil
	ls.Setup(nil)
	is.Equal(len(order), 0) // nothing deferred left over
}

func TestLayer_ActiveFor_FullScreen(t *testing.T) {
	is := is.New(t)

	var ls input.Layers
	l1 := input.Layer{EventTypes: input.LayerEventTypeAll, FullScreen: true}
	ls.Add(&l1)
	l2 := input.Layer{EventTypes: input.LayerEventTypeAll, FullScreen: true}
	ls.Add(&l2)

	is.True(l1.ActiveFor(100, 100, input.LayerEventTypeMouseButton))
	is.True(l2.ActiveFor(100, 100, input.LayerEventTypeMouseButton))
}

func TestLayer_ActiveFor_BlockLower(t *testing.T) {
	is := is.New(t)

	var ls input.Layers
	l1 := input.Layer{EventTypes: input.LayerEventTypeAll, FullScreen: true}
	ls.Add(&l1)
	l2 := input.Layer{EventTypes: input.LayerEventTypeAll, BlockLower: true, FullScreen: true}
	ls.Add(&l2)

	is.True(!l1.ActiveFor(100, 100, input.LayerEventTypeMouseButton))
	is.True(l2.ActiveFor(100, 100, input.LayerEventTypeMouseButton))
	is.True(!ls.Default().ActiveFor(100, 100, input.LayerEventTypeMouseButton)) // the default under them
}

func TestLayer_ActiveFor_Rect(t *testing.T) {
	is := is.New(t)

	var ls input.Layers
	l1 := input.Layer{EventTypes: input.LayerEventTypeAll, FullScreen: true}
	ls.Add(&l1)
	l2 := input.Layer{
		EventTypes: input.LayerEventTypeAll,
		BlockLower: true,
		RectFunc:   func() image.Rectangle { return image.Rect(10, 10, 20, 20) },
	}
	ls.Add(&l2)

	is.True(!l1.ActiveFor(15, 15, input.LayerEventTypeMouseButton))
	is.True(l2.ActiveFor(15, 15, input.LayerEventTypeMouseButton))
	is.True(l1.ActiveFor(100, 100, input.LayerEventTypeMouseButton))
	is.True(!l2.ActiveFor(100, 100, input.LayerEventTypeMouseButton))
}

func TestLayer_ActiveFor_EventTypes(t *testing.T) {
	is := is.New(t)

	var ls input.Layers
	l1 := input.Layer{EventTypes: input.LayerEventTypeAll, FullScreen: true}
	ls.Add(&l1)
	l2 := input.Layer{EventTypes: input.LayerEventTypeMouseButton, BlockLower: true, FullScreen: true}
	ls.Add(&l2)

	is.True(!l1.ActiveFor(100, 100, input.LayerEventTypeMouseButton))
	is.True(l2.ActiveFor(100, 100, input.LayerEventTypeMouseButton))
	is.True(l1.ActiveFor(100, 100, input.LayerEventTypeWheel))
	is.True(!l2.ActiveFor(100, 100, input.LayerEventTypeWheel))
}

// A layer kept by a widget and added again in a later frame is on that
// frame's stack, as a new one would be; one not added again is not.
func TestLayer_KeptFromFrameToFrame(t *testing.T) {
	is := is.New(t)

	var ls input.Layers
	kept := &input.Layer{EventTypes: input.LayerEventTypeAll, FullScreen: true}
	left := &input.Layer{EventTypes: input.LayerEventTypeAll, FullScreen: true}
	ls.Setup(nil)
	ls.Add(left)
	ls.Add(kept)
	ls.Setup(nil) // the next frame
	ls.Add(kept)

	is.True(kept.Valid() && kept.ActiveFor(10, 10, input.LayerEventTypeMouseButton))
	is.True(!left.Valid() && !left.ActiveFor(10, 10, input.LayerEventTypeMouseButton))
}

// Each UI's stack is its own: a layer that blocks in one blocks nothing in
// another, whose default layer still takes the event.
func TestLayers_EachUIItsOwn(t *testing.T) {
	is := is.New(t)

	var a, b input.Layers
	blocking := input.Layer{EventTypes: input.LayerEventTypeAll, BlockLower: true, FullScreen: true}
	a.Add(&blocking)
	is.True(!a.Default().ActiveFor(10, 10, input.LayerEventTypeMouseButton)) // blocked in its own
	is.True(b.Default().ActiveFor(10, 10, input.LayerEventTypeMouseButton))  // not in another
}

// A layer never added takes nothing; a widget's in no UI, the loose layer,
// takes everything, nothing being above it.
func TestLayer_NotAdded(t *testing.T) {
	is := is.New(t)

	is.True(!(&input.Layer{EventTypes: input.LayerEventTypeAll, FullScreen: true}).ActiveFor(10, 10, input.LayerEventTypeMouseButton))
	is.True(input.Loose().ActiveFor(10, 10, input.LayerEventTypeMouseButton))
}

// A layer that blocked in a frame and isn't added again blocks nothing in
// the next: a popup closed lets the widgets under it take events again.
func TestLayer_GoneBlocksNothing(t *testing.T) {
	is := is.New(t)

	var ls input.Layers
	popup := &input.Layer{EventTypes: input.LayerEventTypeAll, BlockLower: true, FullScreen: true}
	ls.Setup(nil)
	ls.Add(popup)
	is.True(!ls.Default().ActiveFor(10, 10, input.LayerEventTypeMouseButton)) // blocked while it is up
	ls.Setup(nil)                                                             // the next frame, without it
	is.True(ls.Default().ActiveFor(10, 10, input.LayerEventTypeMouseButton))
}
