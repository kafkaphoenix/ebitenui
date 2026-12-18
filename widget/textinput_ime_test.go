package widget_test

import (
	img "image"
	"strings"
	"testing"

	"github.com/ebitenui/ebitenui/widget"

	"github.com/ebitenui/ebitenui/uitest"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/exp/textinput"
	"github.com/matryer/is"
)

// imeStub stands in for the platform's IME: Update reports handled and
// counts its calls; ending a session records whether it committed.
type imeStub struct {
	handled bool
	updates int
	ends    []bool // true for a commit, false for a cancel
}

func stubIME(t *testing.T) *imeStub {
	t.Helper()
	s := &imeStub{}
	t.Cleanup(widget.UseIME(
		func(*textinput.Composer) (bool, error) { s.updates++; return s.handled, nil },
		func(_ *textinput.Composer, commit bool) { s.ends = append(s.ends, commit) },
	))
	return s
}

// placedInput returns an input taking its text through the IME, 200 by 30
// px at the origin.
func placedInput(t *testing.T, opts ...widget.TextInputOpt) *widget.TextInput {
	t.Helper()
	ti := newTextInput(t, append(opts, widget.TextInputOpts.IME())...)
	ti.SetLocation(img.Rect(0, 0, 200, 30))
	return ti
}

// drawInput draws ti on a screen its size, without validating it again.
func drawInput(ti *widget.TextInput) {
	ti.Render(ebiten.NewImage(200, 30))
}

// Committed text goes in at the caret, on one line.
func TestTextInput_IMECommit(t *testing.T) {
	is := is.New(t)

	ti := newTextInput(t, widget.TextInputOpts.IME())
	ti.SetText("foo")
	ti.SetCursorPosition(1)

	ti.CommitIME("ab", false, "", "")
	is.Equal(ti.GetText(), "faboo")
	is.Equal(ti.CursorPosition(), 3) // after what was committed

	ti.CommitIME("x\r\ny", false, "", "")
	is.Equal(ti.GetText(), "fabxyoo") // line breaks dropped
}

// When the IME rewrites the text around the caret, its version replaces the
// input's, the caret after what it committed, unless validation refuses it.
func TestTextInput_IMEReplacesSurroundings(t *testing.T) {
	is := is.New(t)

	ti := newTextInput(t, widget.TextInputOpts.IME(), widget.TextInputOpts.Validation(func(s string) (bool, *string) {
		return !strings.Contains(s, "!"), nil
	}))
	ti.SetText("abcd")
	ti.SetCursorPosition(2)

	ti.CommitIME("X", true, "a", "d")
	is.Equal(ti.GetText(), "aXd")
	is.Equal(ti.CursorPosition(), 2)

	ti.CommitIME("!", true, "", "")
	is.Equal(ti.GetText(), "aXd") // refused
}

// The composition shows at the caret, with the caret inside it where the IME
// puts it, and the IME learns where the caret is and the text around it.
func TestTextInput_IMEComposition(t *testing.T) {
	is := is.New(t)

	ti := placedInput(t)
	ti.SetText("foo")
	ti.SetCursorPosition(1)
	ti.Focus(true)
	ti.Compose("かな", len("か"))
	drawInput(ti)

	is.Equal(ti.Text().Label, "fかなoo")
	is.Equal(ti.CaretRect().Min.X-ti.Text().GetWidget().Rect.Min.X, widget.FontAdvanceAt("fかなoo", 2, ti.ComputedParams().Face)) // after "fか"
	is.True(ti.CaretRect().Dy() > 0)

	o := ti.ImeSession()
	is.Equal(o.CaretBounds, ti.CaretRect())
	is.Equal(o.TextBeforeCaret, "f")
	is.Equal(o.TextAfterCaret, "oo")

	ti.Composer().OnComposition(&textinput.Composition{}) // the IME clearing it
	drawInput(ti)
	is.Equal(ti.Text().Label, "foo")
}

// A secure input shows the composition as stars too, and keeps its text
// from the IME.
func TestTextInput_IMESecure(t *testing.T) {
	is := is.New(t)

	ti := placedInput(t, widget.TextInputOpts.Secure(true))
	ti.SetText("pw")
	ti.SetCursorPosition(1)
	ti.Focus(true)
	ti.Compose("ab", 0)
	drawInput(ti)

	is.Equal(ti.Text().Label, "****")
	o := ti.ImeSession()
	is.Equal(o.TextBeforeCaret+o.TextAfterCaret, "")
}

// Keys the IME takes leave the input alone; other keys end the IME's session
// first, then act. Typed characters come only through the IME.
func TestTextInput_IMEKeys(t *testing.T) {
	is := is.New(t)

	ti := newTextInput(t, widget.TextInputOpts.IME())
	ti.SetText("foo")
	ti.Focus(true)
	ime := stubIME(t)
	d := uitest.Use(t)
	d.Keys[ebiten.KeyBackspace] = true
	d.Chars = []rune("x")
	in := inputOf(ti)
	in.update()

	ime.handled = true
	ti.Update(&widget.UpdateObject{})
	is.Equal(ti.GetText(), "foo") // the IME took the key
	is.Equal(ime.updates, 1)

	ime.handled = false
	ti.Update(&widget.UpdateObject{})
	is.Equal(ti.GetText(), "fo")     // Backspace, and no "x"
	is.Equal(ime.ends, []bool{true}) // committed first
}

// Pressing in the input commits the composition before the caret moves,
// as SetCursorPosition does; losing focus commits it; a disabled input
// cancels it and asks the IME nothing; SetText cancels it.
func TestTextInput_IMESessionEnds(t *testing.T) {
	is := is.New(t)

	ti := placedInput(t)
	ti.SetText("foo")
	ti.Focus(true)
	ime := stubIME(t)
	r := ti.GetWidget().Rect
	d := uitest.Use(t)
	pointAt(ti, d, img.Pt(r.Min.X+1, r.Min.Y+r.Dy()/2), true) // a press in the input
	is.Equal(ime.ends, []bool{true})                          // before the caret moved
	is.Equal(ti.CursorPosition(), 0)
	ti.SetCursorPosition(2)
	is.Equal(ime.ends, []bool{true, true})

	ti.GetWidget().Disabled = true
	pointAt(ti, d, img.Pt(0, 0), false)
	is.Equal(ime.updates, 1)                      // not asked while disabled
	is.Equal(ime.ends, []bool{true, true, false}) // canceled

	ti.Focus(false)
	is.Equal(ime.ends, []bool{true, true, false, true}) // committed on losing focus

	ti.SetText("bar")
	is.Equal(ime.ends, []bool{true, true, false, true, false}) // replaced, so canceled
}

// Selecting from code commits the composition first, as placing the caret
// does, so what Select and SelectAll select holds the text committed.
func TestTextInput_IMESelectCommits(t *testing.T) {
	is := is.New(t)

	ti := placedInput(t)
	ti.SetText("foo")
	var ends []bool
	t.Cleanup(widget.UseIME(
		func(*textinput.Composer) (bool, error) { return false, nil },
		func(_ *textinput.Composer, commit bool) {
			ends = append(ends, commit)
			if commit {
				ti.Insert("d") // the composition, committed at the caret
			}
		},
	))
	ti.Select(0, 99)
	is.Equal([]any{ends, ti.SelectedText()}, []any{[]bool{true}, "food"})
	ti.SetText("foo") // canceled
	ti.SelectAll()
	is.Equal([]any{ends, ti.SelectedText()}, []any{[]bool{true, false, true}, "food"})
}

// Dismissing the virtual keyboard ends the input's focus.
func TestTextInput_IMEEndByUser(t *testing.T) {
	is := is.New(t)

	ti := newTextInput(t, widget.TextInputOpts.IME())
	ti.Focus(true)
	ti.Composer().OnEndByUser()
	is.True(!ti.IsFocused())
}
