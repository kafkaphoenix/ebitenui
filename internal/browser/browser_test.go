package browser_test

import (
	"testing"
	"unicode/utf16"

	"github.com/ebitenui/ebitenui/internal/browser"
	"github.com/matryer/is"
)

// A text input's rune offsets and a browser's UTF-16 offsets convert each
// way: one unit a rune of the Basic Multilingual Plane, accented, CJK or
// not; two a rune past it, as an emoji. An offset between an emoji's two
// units counts as before it.
func TestOffsets(t *testing.T) {
	is := is.New(t)
	for _, c := range []struct {
		s     string
		units []int // rune n's UTF-16 offset, n from 0 to the rune count
	}{
		{"", []int{0}},
		{"abc", []int{0, 1, 2, 3}},
		{"é日本", []int{0, 1, 2, 3}},
		{"a😀b", []int{0, 1, 3, 4}},
		{"😀😀", []int{0, 2, 4}},
	} {
		for n, u := range c.units {
			is.Equal(browser.UnitsAt(c.s, n), u)
			is.Equal(browser.RunesAt(c.s, u), n)
		}
	}
	is.Equal(browser.RunesAt("a😀b", 2), 1) // between the emoji's units
}

// FuzzOffsets checks the conversion against utf16.Encode: rune n's UTF-16
// offset is the length of the text's first n runes encoded, and that
// offset is rune n again; invalid UTF-8 counts as U+FFFD, as []rune does.
func FuzzOffsets(f *testing.F) {
	f.Add("a😀b", 2)
	f.Add("\xff😀", 1)
	f.Fuzz(func(t *testing.T, s string, n int) {
		runes := []rune(s)
		n = int(uint(n) % uint(len(runes)+1))
		want := len(utf16.Encode(runes[:n]))
		if got := browser.UnitsAt(s, n); got != want {
			t.Fatalf("UnitsAt(%q, %d) = %d, want %d", s, n, got, want)
		}
		if got := browser.RunesAt(s, want); got != n {
			t.Fatalf("RunesAt(%q, %d) = %d, want %d", s, want, got, n)
		}
	})
}
