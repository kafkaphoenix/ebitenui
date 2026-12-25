package widget_test

import (
	"testing"

	"github.com/ebitenui/ebitenui/widget"

	"github.com/matryer/is"
)

// A MultiOnce runs what was appended, in order, once: Do again, also from
// a function it runs, does nothing, and a function appended after it never
// runs.
func TestMultiOnce_Do(t *testing.T) {
	is := is.New(t)
	var m widget.MultiOnce
	var ran []string
	m.Append(func() {
		ran = append(ran, "a")
		m.Do()
	})
	m.Append(func() { ran = append(ran, "b") })
	m.Do()
	m.Do()
	m.Append(func() { ran = append(ran, "late") })
	m.Do()
	is.Equal(ran, []string{"a", "b"})
}
