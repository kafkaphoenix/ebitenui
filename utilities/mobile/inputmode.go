// Package mobile names the keyboards a mobile browser shows for a text
// input (widget.TextInputOpts.MobileInputMode).
package mobile

// InputMode is a keyboard a mobile browser shows for a text input: the
// value of an HTML input's inputmode attribute.
type InputMode string

const (
	// TEXT is the usual keyboard, for text.
	TEXT = InputMode("text")
	// DECIMAL is a keyboard for numbers with a decimal separator.
	DECIMAL = InputMode("decimal")
	// NUMERIC is a keyboard for digits.
	NUMERIC = InputMode("numeric")
	// TELEPHONE is a telephone keypad.
	TELEPHONE = InputMode("tel")
	// SEARCH is a keyboard for a search.
	SEARCH = InputMode("search")
	// EMAIL is a keyboard for email addresses.
	EMAIL = InputMode("email")
	// URL is a keyboard for web addresses.
	URL = InputMode("url")
)
