//go:build gpu

package gputest_test

import (
	"bytes"
	"runtime"
	"slices"
	"testing"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/internal/gputest"
	"github.com/ebitenui/ebitenui/themes"
	"github.com/ebitenui/ebitenui/uitest"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
)

// measuredFrames is how many frames each case's state is measured over,
// after as many to warm up.
const measuredFrames = 20

// Every widget case, in each of its states, updates and draws its frames
// allocating no more than the state allows (nothing, unless it says why),
// its texts cached or not. An update counts as the median of its frames,
// what a change costs; a draw as the fewest, as Ebitengine's own work, a
// flush of its queue of draws on its render thread, lands in some frames.
func TestWidgets_FramesAllocateNothing(t *testing.T) {
	for _, c := range widgetCases {
		for _, s := range c.states {
			for _, cached := range []bool{false, true} {
				name := c.widget
				if c.name != "" {
					name += "/" + c.name
				}
				name += "/" + s.name
				if cached {
					name += "/cached"
				}
				t.Run(name, func(t *testing.T) {
					upd, drw := caseAllocs(t, c, s, cached)
					if upd > uint64(s.allocs) || drw > uint64(s.drawAllocs) {
						t.Errorf("%v allocations an update, %v a draw; allowed %v and %v", upd, drw, s.allocs, s.drawAllocs)
					}
				})
			}
		}
	}
}

// caseAllocs runs case c in state s and returns the allocations of an
// update and of a draw over its measured frames, each frame's update and
// draw counted once, as the game loop runs them.
func caseAllocs(t *testing.T, c widgetCase, s caseState, cached bool) (upd, drw uint64) {
	t.Helper()
	e := &caseEnv{devices: uitest.Use(t)}
	e.root = widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout(widget.RowLayoutOpts.Direction(widget.DirectionVertical),
		widget.RowLayoutOpts.Padding(widget.NewInsetsSimple(20)))))
	e.ui = &ebitenui.UI{Container: e.root, PrimaryTheme: themes.GetBasicDarkTheme(), KeyFocus: true, TextCache: cached}
	e.shown = c.make(e)
	var upds, drws [measuredFrames]uint64
	var w screenWatch
	frame := func(i int) {
		gputest.Frame(func(screen *ebiten.Image) {
			screen.Clear()
			u := allocs(e.ui.Update)
			d := allocs(func() { e.ui.Draw(screen) })
			if i < 0 {
				return
			}
			upds[i], drws[i] = u, d
			if s.moves {
				w.look(screen)
			}
		})
	}
	frame(-1) // laid out
	if s.set != nil {
		s.set(e)
	}
	checkInUse(t, e, s)
	for i := range 2 * measuredFrames {
		if s.step != nil {
			s.step(e, i)
		}
		frame(i - measuredFrames)
	}
	if s.moves && !w.moved {
		t.Error("the picture stays the same: the state does nothing")
	}
	if s.inUse != nil && !s.inUse(e) {
		t.Error("the state does nothing: not in use after its frames")
	}
	slices.Sort(upds[:])
	return upds[measuredFrames/2], slices.Min(drws[:])
}

// checkInUse stops the test when state s, just set, has not put the case
// in its use: the focus on nothing, or the pointer off the widget.
func checkInUse(t *testing.T, e *caseEnv, s caseState) {
	t.Helper()
	if s.name == focused.name && e.ui.GetFocusedWidget() == nil {
		t.Fatal("nothing in it takes the focus")
	}
	if r := e.shown.GetWidget().Rect; s.points && !e.devices.Cursor.In(r) {
		t.Fatalf("the pointer at %v is off the widget at %v", e.devices.Cursor, r)
	}
}

// A screenWatch tells whether the screen's picture changes between the
// frames it looks at.
type screenWatch struct {
	now, last []byte // the pixels of this frame and of the last
	looked    bool
	moved     bool
}

// look reads the screen's pixels and compares them with the last frame's.
func (w *screenWatch) look(screen *ebiten.Image) {
	if w.now == nil {
		b := screen.Bounds()
		w.now, w.last = make([]byte, 4*b.Dx()*b.Dy()), make([]byte, 4*b.Dx()*b.Dy())
	}
	screen.ReadPixels(w.now)
	w.moved = w.moved || w.looked && !bytes.Equal(w.now, w.last)
	w.looked = true
	w.now, w.last = w.last, w.now
}

// allocs returns how many allocations f makes, with the other goroutines
// held back as testing.AllocsPerRun does, but running f once: a frame's
// update sees its input once.
func allocs(f func()) uint64 {
	defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(1))
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	before := m.Mallocs
	f()
	runtime.ReadMemStats(&m)
	return m.Mallocs - before
}
