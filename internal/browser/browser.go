// Package browser gives a text input in a browser the browser's own input:
// a hidden HTML input takes the typing, with a mobile browser's on-screen
// keyboard, and tells the text input of it. Outside a browser its functions
// do nothing.
package browser

// InsertFunc is told of the hidden input's text as the player types, and
// returns the text the input keeps.
type InsertFunc func(text string) string

// SelectAllFunc is told of the player selecting all of the hidden input's
// text.
type SelectAllFunc func()

// A browser counts a text's selection in UTF-16 code units, a text input
// in runes: a rune past the Basic Multilingual Plane, as an emoji, is two
// units. unitsAt and runesAt convert at the hidden input.

// unitsAt returns where rune offset runes falls in s, in UTF-16 code units.
func unitsAt(s string, runes int) int {
	units := 0
	for _, r := range s {
		if runes == 0 {
			break
		}
		units += unitsOf(r)
		runes--
	}
	return units
}

// runesAt returns where UTF-16 offset units falls in s, in runes: an offset
// between a rune's two units counts as before it.
func runesAt(s string, units int) int {
	runes := 0
	for _, r := range s {
		if units < unitsOf(r) {
			break
		}
		units -= unitsOf(r)
		runes++
	}
	return runes
}

// unitsOf returns how many UTF-16 code units r takes.
func unitsOf(r rune) int {
	if r >= 0x10000 {
		return 2
	}
	return 1
}
