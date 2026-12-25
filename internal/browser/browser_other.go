//go:build !js

package browser

import "github.com/ebitenui/ebitenui/utilities/mobile"

// IsMobile reports whether the game runs in a mobile browser: never outside
// a browser.
func IsMobile() bool {
	return false
}

// Prompt has the hidden input take a text input's typing. Outside a browser
// it does nothing.
func Prompt(_ mobile.InputMode, _ string, _ int, _ int, _ InsertFunc, _ SelectAllFunc) {}

// Select selects the hidden input's text between two places. Outside a
// browser it does nothing.
func Select(_ int, _ int) {}

// CursorPosition returns where the hidden input's caret is; 0 outside a
// browser.
func CursorPosition() int {
	return 0
}
