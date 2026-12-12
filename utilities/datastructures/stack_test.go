package datastructures_test

import (
	"runtime"
	"testing"
	"weak"

	"github.com/ebitenui/ebitenui/utilities/datastructures"
)

// A stack takes values off in the order opposite to how they went on,
// none when empty, and holds a value it took off no longer.
func TestStack_PushPop(t *testing.T) {
	var s datastructures.Stack[[64]byte]
	a := new([64]byte)
	s.Push(a)
	b := pushed(&s)
	if s.Size() != 2 || s.Top() != b.Value() {
		t.Fatalf("size %d, top %p, want 2, %p", s.Size(), s.Top(), b.Value())
	}
	if s.Pop() != b.Value() || s.Pop() != a || s.Pop() != nil || s.Top() != nil || s.Size() != 0 {
		t.Fatal("not taken off last first, or something taken off an empty stack")
	}
	runtime.GC()
	if b.Value() != nil {
		t.Error("a value taken off still held")
	}
	s.Push(a) // the stack's array, kept, in use again
	if s.Top() != a {
		t.Error("a value put on after taking all off not on top")
	}
}

// pushed puts a new value on s, held by s alone, and returns a weak pointer
// to it.
func pushed(s *datastructures.Stack[[64]byte]) weak.Pointer[[64]byte] {
	v := new([64]byte)
	s.Push(v)
	return weak.Make(v)
}

// A stack shows its values from the bottom up, between commas; empty, as
// nothing.
func TestStack_String(t *testing.T) {
	var s datastructures.Stack[int]
	if got := s.String(); got != "" {
		t.Errorf("empty %q, want none", got)
	}
	for _, v := range []int{1, 2, 3} {
		s.Push(&v)
	}
	if got := s.String(); got != "1, 2, 3" {
		t.Errorf("%q, want 1, 2, 3", got)
	}
}
