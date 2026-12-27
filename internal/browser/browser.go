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
