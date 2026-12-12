package widget_test

import (
	"strings"
	"testing"

	"github.com/ebitenui/ebitenui/event"
	"github.com/ebitenui/ebitenui/uitest"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/matryer/is"
)

// twoDigits takes a text of two digits or more; refuseShort refuses any
// other, resetShort makes it 0, replaceShort keeps its digits, a 0 if none.
func twoDigits(s string) bool { return len(s) >= 2 && strings.Trim(s, "0123456789") == "" }

func refuseShort(s string) (bool, *string) { return twoDigits(s), nil }

func resetShort(s string) (bool, *string) {
	zero := "0"
	return twoDigits(s), &zero
}

func replaceShort(s string) (bool, *string) {
	if twoDigits(s) {
		return true, nil
	}
	kept := strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return r
		}
		return -1
	}, s)
	if kept == "" {
		kept = "0"
	}
	return false, &kept
}

// A text input's validation function sees every edit: typed, deleted with
// Backspace or Delete, a selection typed over or deleted, or set. Refused,
// an edit changes nothing, a selection staying, and tells nothing;
// replaced, the replacement is the text, told once, the caret before what
// followed it.
func TestTextInput_ValidatesEveryEdit(t *testing.T) {
	typed := func(s string) func(*uitest.Driver, *widget.TextInput) {
		return func(drv *uitest.Driver, _ *widget.TextInput) { drv.Type(s) }
	}
	key := func(k ebiten.Key) func(*uitest.Driver, *widget.TextInput) {
		return func(drv *uitest.Driver, _ *widget.TextInput) { drv.Key(k) }
	}
	set := func(s string) func(*uitest.Driver, *widget.TextInput) {
		return func(drv *uitest.Driver, ti *widget.TextInput) { ti.SetText(s); drv.Frames(1) }
	}
	for name, tc := range map[string]struct {
		validate widget.TextInputValidationFunc
		caret    int // all selected if -1
		edit     func(*uitest.Driver, *widget.TextInput)
		text     string
		caretAt  int
		selected string
		told     []string
	}{
		"typed, refused":                   {refuseShort, 1, typed("a"), "12", 1, "", nil},
		"typed over a selection, refused":  {refuseShort, -1, typed("a"), "12", 2, "12", nil},
		"backspace, refused":               {refuseShort, 2, key(ebiten.KeyBackspace), "12", 2, "", nil},
		"delete, refused":                  {refuseShort, 0, key(ebiten.KeyDelete), "12", 0, "", nil},
		"selection deleted, refused":       {refuseShort, -1, key(ebiten.KeyBackspace), "12", 2, "", nil},
		"set, refused":                     {refuseShort, 2, set("x"), "12", 2, "", nil},
		"typed, taken":                     {refuseShort, 1, typed("3"), "132", 2, "", []string{"132"}},
		"typed, replaced":                  {replaceShort, 1, typed("3a"), "132", 2, "", []string{"132"}},
		"selection deleted, replaced":      {replaceShort, -1, key(ebiten.KeyDelete), "0", 1, "", []string{"0"}},
		"typed over a selection, replaced": {replaceShort, -1, typed("34"), "34", 2, "", []string{"34"}},
		"backspace, replaced":              {replaceShort, 2, key(ebiten.KeyBackspace), "1", 1, "", []string{"1"}},
		"set, replaced":                    {replaceShort, 2, set("4x5"), "45", 2, "", []string{"45"}},
		"set, the same":                    {refuseShort, 1, set("12"), "12", 1, "", nil},
		"typed, reset":                     {resetShort, 1, typed("x"), "0", 1, "", []string{"0"}},
	} {
		t.Run(name, func(t *testing.T) {
			is := is.New(t)
			ti := newTextInput(t, widget.TextInputOpts.Validation(tc.validate))
			ti.SetText("12")
			_, drv := column(t, ti)
			ti.Focus(true)
			if tc.caret < 0 {
				ti.SelectAll()
			} else {
				ti.SetCursorPosition(tc.caret)
			}
			drv.Frames(1)
			var told []string
			ti.ChangedEvent.AddHandler(event.WrapHandler(func(a *widget.TextInputChangedEventArgs) { told = append(told, a.InputText) }))
			drv.Frames(1)
			tc.edit(drv, ti)
			drv.Frames(2)
			is.Equal(ti.GetText(), tc.text)
			is.Equal(ti.CursorPosition(), tc.caretAt)
			is.Equal(ti.SelectedText(), tc.selected)
			is.Equal(told, tc.told)
		})
	}
}
