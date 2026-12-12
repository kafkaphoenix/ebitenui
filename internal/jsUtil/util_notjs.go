//go:build !js

package jsUtil

import "github.com/ebitenui/ebitenui/utilities/mobile"

// IsMobileBrowser reports whether the game runs in a mobile browser: never
// outside a browser.
func IsMobileBrowser() bool {
	return false
}

// Prompt has the hidden input take a text input's typing. Outside a browser
// it does nothing.
func Prompt(_ mobile.InputMode, _ string, _ string, _ int, _ int, _ InsertCallBack, _ SelectAllCallback) {
}

// SetCursorPosition selects the hidden input's text between two places.
// Outside a browser it does nothing.
func SetCursorPosition(_ int, _ int) {}

// GetCursorPosition returns where the hidden input's caret is; 0 outside a
// browser.
func GetCursorPosition() int {
	return 0
}
