package widget

// InputMode is the keyboard a mobile browser shows for a text input
// (TextInputOpts.MobileInputMode): an HTML input's inputmode attribute.
type InputMode string

const (
	// InputModeText is the usual keyboard, for text.
	InputModeText InputMode = "text"
	// InputModeDecimal is a keyboard for numbers with a decimal separator.
	InputModeDecimal InputMode = "decimal"
	// InputModeNumeric is a keyboard for digits.
	InputModeNumeric InputMode = "numeric"
	// InputModeTelephone is a telephone keypad.
	InputModeTelephone InputMode = "tel"
	// InputModeSearch is a keyboard for a search.
	InputModeSearch InputMode = "search"
	// InputModeEmail is a keyboard for email addresses.
	InputModeEmail InputMode = "email"
	// InputModeURL is a keyboard for web addresses.
	InputModeURL InputMode = "url"
)
