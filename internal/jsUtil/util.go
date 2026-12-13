// Package jsUtil gives a text input in a browser the browser's own input: a
// hidden HTML input takes the typing, with a mobile browser's on-screen
// keyboard, and tells the text input of it. Outside a browser its functions
// do nothing.
package jsUtil

// InsertCallBack is told of the hidden input's text as the player types,
// and returns the text the input keeps.
type InsertCallBack func(t string) string

// SelectAllCallback is told of the player selecting all of the hidden
// input's text.
type SelectAllCallback func()

// WASM is the GOARCH of a browser build.
const WASM = "wasm"

// JS is the GOOS of a browser build.
const JS = "js"
