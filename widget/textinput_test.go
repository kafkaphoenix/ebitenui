package widget_test

import (
	"image/color"
	"math"
	"testing"
	"unicode/utf8"

	"github.com/ebitenui/ebitenui/widget"

	"github.com/ebitenui/ebitenui/event"
	"github.com/ebitenui/ebitenui/uitest"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/matryer/is"
)

// The caret before each rune sits where that rune is drawn, kerning against
// the rune before it included.
func TestTextInput_CaretAtDrawnGlyphs(t *testing.T) {
	is := is.New(t)

	face := loadFont(t)
	s := "To Wa AV"
	for _, g := range text.AppendLazyGlyphs(nil, s, *face, nil) {
		p := utf8.RuneCountInString(s[:g.StartIndexInBytes])
		is.Equal(widget.FontAdvanceAt(s, p, face), int(math.Round(g.OriginX))) // caret before the rune
	}
}

func TestTextInput_ChangedEvent(t *testing.T) {
	is := is.New(t)

	var eventArgs *widget.TextInputChangedEventArgs
	ti := newTextInput(t, widget.TextInputOpts.ChangedHandler(func(args *widget.TextInputChangedEventArgs) {
		eventArgs = args
	}))

	ti.SetText("foo")
	render(ti, t)

	is.Equal(eventArgs.InputText, "foo")
}

func TestTextInput_ChangedEvent_OnlyOnce(t *testing.T) {
	is := is.New(t)

	numEvents := 0
	ti := newTextInput(t, widget.TextInputOpts.ChangedHandler(func(_ *widget.TextInputChangedEventArgs) {
		numEvents++
	}))

	ti.SetText("foo")
	render(ti, t)
	render(ti, t)

	is.Equal(numEvents, 1)
}

// Backspace takes the letter before the caret and Delete the one after
// it, the next update telling of the change once; a disabled input takes
// neither and tells nothing.
func TestTextInput_BackspaceAndDelete(t *testing.T) {
	for name, c := range map[string]struct {
		edit     func(*widget.TextInput)
		caret    int
		disabled bool
		want     string
	}{
		"backspace":          {(*widget.TextInput).Backspace, 1, false, "oo"},
		"delete":             {(*widget.TextInput).Delete, 0, false, "oo"},
		"backspace disabled": {(*widget.TextInput).Backspace, 1, true, "foo"},
		"delete disabled":    {(*widget.TextInput).Delete, 0, true, "foo"},
	} {
		t.Run(name, func(t *testing.T) {
			is := is.New(t)

			uitest.Use(t)
			ti := newTextInput(t)
			ti.GetWidget().Disabled = c.disabled
			ti.SetText("foo")
			ti.SetLastInputText(ti.GetText())
			ti.SetCursorPosition(c.caret)
			render(ti, t)
			var told []string
			ti.ChangedEvent.AddHandler(func(args any) {
				told = append(told, args.(*widget.TextInputChangedEventArgs).InputText)
			})

			c.edit(ti)
			updateOnce(ti, &widget.UpdateObject{})

			is.Equal(ti.GetText(), c.want)
			if c.disabled {
				is.Equal(len(told), 0)
			} else {
				is.Equal(told, []string{c.want})
			}
		})
	}
}

func TestTextInput_DoInsert(t *testing.T) {
	is := is.New(t)

	ti := newTextInput(t)
	ti.SetText("foo")
	ti.SetLastInputText(ti.GetText())
	ti.SetCursorPosition(1)
	render(ti, t)

	ti.Insert("ab€c")

	is.Equal(ti.GetText(), "fab€coo")
	is.Equal(ti.CursorPosition(), 5)
}

// Typed characters go in, except while Control is held, as the input package
// reports the keys: then they belong to a shortcut.
func TestTextInput_TypingWithControlHeld(t *testing.T) {
	is := is.New(t)

	d := uitest.Use(t)
	ti := newTextInput(t)
	ti.Focus(true)
	for i, s := range []struct {
		control bool
		text    string
	}{
		{true, ""},
		{false, "a"},
	} {
		d.Keys[ebiten.KeyControl] = s.control
		d.Chars = []rune("a")
		updateOnce(ti, &widget.UpdateObject{})
		is.Equal([]any{i, ti.GetText()}, []any{i, s.text})
	}
}

func newTextInput(t *testing.T, opts ...widget.TextInputOpt) *widget.TextInput {
	ti := widget.NewTextInput(append(opts, []widget.TextInputOpt{
		widget.TextInputOpts.Face(loadFont(t)),
		widget.TextInputOpts.Color(&widget.TextInputColor{
			Idle:     color.White,
			Disabled: color.White,
			Caret:    color.White,
		}),
	}...)...)
	event.ExecuteDeferred()
	render(ti, t)
	return ti
}
