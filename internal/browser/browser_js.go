//go:build js

package browser

import (
	"regexp"
	"strconv"
	"syscall/js"
	"unicode/utf8"

	"github.com/ebitenui/ebitenui/utilities/mobile"
)

// The page's one hidden input, shared by the text inputs: the focused one
// prompts it. Process-wide, as the page is.
var (
	mobileAgents = regexp.MustCompile("(?i)Android|webOS|iPhone|iPad|iPod|BlackBerry|Windows Phone")
	document     js.Value
	insert       InsertFunc    // told of the typing (Prompt)
	selectAll    SelectAllFunc // told of all the text selected (Prompt)
	started      bool          // prompted, the keyboard to open at the next touch
	offsetTop    int           // the canvas's top on the page

	previousValue    = "" // the text the input last kept
	previousPosition = 0  // the caret as it last kept a new text
)

func init() {
	document = js.Global().Get("document")

	// A hidden HTML input takes the keystrokes.
	p := document.Call("createElement", "input")
	p.Set("id", "tempInput")
	p.Set("style", "height:0px; width:1px; margin:0px; position: fixed; overflow:hidden; top:-10px; border:0px; padding:0px")
	document.Get("body").Call("appendChild", p)
	p.Call("addEventListener", "input", js.FuncOf(handleInput), false)
	p.Call("addEventListener", "select", js.FuncOf(handleSelection), false)

	// Touches on the canvas open the keyboard once prompted.
	requestAnimationFrame := js.Global().Get("requestAnimationFrame")
	requestAnimationFrame.Invoke(js.FuncOf(func(this js.Value, args []js.Value) any {
		canvas := document.Get("body").Call("getElementsByTagName", "canvas").Index(0)
		offsetTop = canvas.Get("offsetTop").Int()
		canvas.Call("addEventListener", "touchstart", js.FuncOf(handleClick), false)
		canvas.Call("addEventListener", "touchend", js.FuncOf(handleClick), false)
		return nil
	}))
}

// IsMobile reports whether the game runs in a mobile browser, by its user
// agent.
func IsMobile() bool {
	return mobileAgents.MatchString(js.Global().Get("navigator").Get("userAgent").String())
}

// Prompt has the hidden input take a text input's typing: the on-screen
// keyboard of mode shows, from value with the caret at rune caret, the
// hidden input at y on the page, ins told of the typing and all of
// selecting all. The keyboard opens at the next touch on the canvas.
func Prompt(mode mobile.InputMode, value string, caret int, y int, ins InsertFunc, all SelectAllFunc) {
	insert, selectAll = ins, all
	p := document.Call("getElementById", "tempInput")
	p.Call("setAttribute", "inputmode", string(mode))
	p.Set("value", value)
	at := unitsAt(value, caret)
	p.Call("setSelectionRange", at, at)
	p.Get("style").Call("setProperty", "top", strconv.Itoa(offsetTop+y)+"px")
	started = true
}

// Select selects the hidden input's text from rune from to rune to.
func Select(from int, to int) {
	p := document.Call("getElementById", "tempInput")
	value := p.Get("value").String()
	p.Call("setSelectionRange", unitsAt(value, from), unitsAt(value, to))
}

// CursorPosition returns where the hidden input's caret is, in runes.
func CursorPosition() int {
	p := document.Call("getElementById", "tempInput")
	return runesAt(p.Get("value").String(), p.Get("selectionStart").Int())
}

// handleClick focuses the hidden input once prompted, opening the keyboard.
func handleClick(this js.Value, args []js.Value) any {
	if started {
		p := document.Call("getElementById", "tempInput")
		p.Call("focus")
		started = false
	}
	return nil
}

// handleInput tells the text input of the hidden input's new text, and
// gives the hidden input the text and caret the text input keeps.
func handleInput(this js.Value, args []js.Value) any {
	newTextString := args[0].Get("target").Get("value").String()
	if insert != nil {
		result := insert(newTextString)
		if result != newTextString {
			p := document.Call("getElementById", "tempInput")
			p.Set("value", result)
		}
		if result == previousValue {
			Select(previousPosition, previousPosition)
		} else {
			previousPosition = CursorPosition()
			previousValue = result
		}
	}
	return nil
}

// handleSelection tells the text input of the player selecting all of the
// hidden input's text.
func handleSelection(this js.Value, args []js.Value) any {
	if selectAll != nil {
		target := args[0].Get("target")
		start, end := target.Get("selectionStart").Int(), target.Get("selectionEnd").Int()
		if value := target.Get("value").String(); start == 0 && end == unitsAt(value, utf8.RuneCountInString(value)) {
			selectAll()
		}
	}
	return nil
}
