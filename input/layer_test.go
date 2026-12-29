package input_test

import (
	"image"
	"testing"

	"github.com/ebitenui/ebitenui/input"
	"github.com/ebitenui/ebitenui/uitest"
	"github.com/hajimehoshi/ebiten/v2"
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

// A layer is active for an event at a point unless a layer above it that
// blocks the ones below takes that event there: over the whole screen or
// within its rect, for its event types. The default layer lies under all.
func TestLayer_ActiveFor(t *testing.T) {
	all, mouse, wheel := input.LayerEventTypeAll, input.LayerEventTypeMouseButton, input.LayerEventTypeWheel
	type check struct {
		x, y              int
		event             input.LayerEventType
		def, lower, upper bool // active for it
	}
	for name, c := range map[string]struct {
		upper  input.Layer
		checks []check
	}{
		"not blocking": {input.Layer{EventTypes: all, FullScreen: true},
			[]check{{100, 100, mouse, true, true, true}}},
		"blocking": {input.Layer{EventTypes: all, BlockLower: true, FullScreen: true},
			[]check{{100, 100, mouse, false, false, true}}},
		"within its rect": {input.Layer{EventTypes: all, BlockLower: true, RectFunc: func() image.Rectangle { return image.Rect(10, 10, 20, 20) }},
			[]check{{15, 15, mouse, false, false, true}, {100, 100, mouse, true, true, false}}},
		"for its event types": {input.Layer{EventTypes: mouse, BlockLower: true, FullScreen: true},
			[]check{{100, 100, mouse, false, false, true}, {100, 100, wheel, true, true, false}}},
	} {
		t.Run(name, func(t *testing.T) {
			is := is.New(t)

			var ls input.Layers
			lower := input.Layer{EventTypes: all, FullScreen: true}
			ls.Add(&lower)
			upper := c.upper
			ls.Add(&upper)
			for _, k := range c.checks {
				got := [3]bool{ls.Default().ActiveFor(k.x, k.y, k.event), lower.ActiveFor(k.x, k.y, k.event), upper.ActiveFor(k.x, k.y, k.event)}
				is.Equal(got, [3]bool{k.def, k.lower, k.upper})
			}
		})
	}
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

// The left button and the wheel read on a layer only with the pointer
// where it takes them: held, gone down, let go, and the wheel turned.
func TestState_ReadsOnTheLayerTakingThePointer(t *testing.T) {
	is := is.New(t)

	d := &uitest.Devices{}
	u := newUI(d)
	var ls input.Layers
	lower := input.Layer{EventTypes: input.LayerEventTypeAll, FullScreen: true}
	upper := input.Layer{EventTypes: input.LayerEventTypeAll, BlockLower: true, RectFunc: func() image.Rectangle { return image.Rect(10, 10, 20, 20) }}
	ls.Add(&lower)
	ls.Add(&upper)
	left := ebiten.MouseButtonLeft
	read := func(l *input.Layer) [4]bool {
		_, wheel := u.WheelLayer(l)
		return [4]bool{u.MouseButtonPressedLayer(left, l), u.MouseButtonJustPressedLayer(left, l), u.MouseButtonJustReleasedLayer(left, l), wheel != 0}
	}
	for _, at := range []image.Point{{15, 15}, {100, 100}} { // on the upper layer; off it
		on, off := &upper, &lower
		if !at.In(image.Rect(10, 10, 20, 20)) {
			on, off = off, on
		}
		d.Cursor, d.Mouse[left], d.WheelY = at, true, 1
		u.update()
		is.Equal([2][4]bool{read(on), read(off)}, [2][4]bool{{true, true, false, true}, {}}) // gone down, the wheel turned
		u.AfterUpdate()
		d.Mouse[left] = false
		u.update()
		is.Equal([2][4]bool{read(on), read(off)}, [2][4]bool{{false, false, true, false}, {}}) // let go
		u.AfterUpdate()
	}
}

// A layer for LayerEventTypeAny, which only asks whether a layer takes any
// event, is no layer to add: adding it panics.
func TestLayers_AddAnyPanics(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("added without a panic")
		}
	}()
	var ls input.Layers
	ls.Add(&input.Layer{EventTypes: input.LayerEventTypeAny, FullScreen: true})
}
