// Package sliceutil moves elements within slices.
package sliceutil

// ShiftEnd moves s's element at x to its end in place, those after it
// moving back one, and returns s; it leaves s as it is with x past its end.
func ShiftEnd[T any](s []T, x int) []T {
	if len(s) <= 1 || x >= len(s) {
		return s
	}
	tmp := s[x]

	return append(append(s[:x], s[x+1:]...), tmp)
}
