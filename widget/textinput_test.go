package widget_test

import (
	"image"
	"image/color"
	"math"
	"strings"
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
			ti.ChangedEvent.AddHandler(event.WrapHandler(func(a *widget.TextInputChangedEventArgs) {
				told = append(told, a.InputText)
			}))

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

// A game reads where the caret is and puts it elsewhere, within the text,
// the selection taken away; what goes in next goes in there.
func TestTextInput_SetCursorPosition(t *testing.T) {
	is := is.New(t)
	ti := newTextInput(t)
	ti.SetText("Gnymede")
	is.Equal(ti.CursorPosition(), 7)
	ti.SetCursorPosition(1)
	ti.Insert("a")
	is.Equal([]any{ti.GetText(), ti.CursorPosition()}, []any{"Ganymede", 2})

	ti.SelectAll()
	ti.SetCursorPosition(99)
	is.Equal([]any{ti.CursorPosition(), ti.SelectedText()}, []any{8, ""})
	ti.SetCursorPosition(-3)
	is.Equal(ti.CursorPosition(), 0)
}

// A game selects part of the text, either way, within the text, the caret
// at the end it gives; the same start and end select nothing, so Backspace
// deletes the character before the caret. What goes in next replaces the
// selection.
func TestTextInput_Select(t *testing.T) {
	is := is.New(t)
	ti := newTextInput(t)
	ti.SetText("Ganymede")
	ti.Select(1, 4)
	is.Equal([]any{ti.SelectedText(), ti.CursorPosition()}, []any{"any", 4})
	ti.Select(4, 1)
	is.Equal([]any{ti.SelectedText(), ti.CursorPosition()}, []any{"any", 1})
	ti.Select(-2, 99)
	is.Equal([]any{ti.SelectedText(), ti.CursorPosition()}, []any{"Ganymede", 8})
	ti.Select(9, -1)
	is.Equal([]any{ti.SelectedText(), ti.CursorPosition()}, []any{"Ganymede", 0})
	ti.Select(3, 3)
	is.Equal([]any{ti.SelectedText(), ti.CursorPosition()}, []any{"", 3})
	ti.Backspace()
	is.Equal(ti.GetText(), "Gaymede")

	ti.Select(4, 7)
	ti.Insert("ia")
	is.Equal(ti.GetText(), "Gaymia")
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
	ti.GetWidget().Queue().Run()
	render(ti, t)
	return ti
}

// A text input tells of each text submitted once: the same text again
// tells nothing unless AllowDuplicateSubmit, an empty one nothing with
// IgnoreEmptySubmit. Enter submits a focused single-line input unless
// SubmitOnEnter is off.
func TestTextInput_SubmitOptions(t *testing.T) {
	for _, tc := range []struct {
		name      string
		opts      []widget.TextInputOpt
		submitted []string
		told      []string
	}{
		{"once per text", nil, []string{"a", "a", "b", "", ""}, []string{"a", "b", ""}},
		{"again", []widget.TextInputOpt{widget.TextInputOpts.AllowDuplicateSubmit(true)}, []string{"a", "a", "", ""}, []string{"a", "a", "", ""}},
		{"not empty", []widget.TextInputOpt{widget.TextInputOpts.IgnoreEmptySubmit(true)}, []string{"", "a", "", "a"}, []string{"a"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			is := is.New(t)
			var told []string
			ti := widget.NewTextInput(append(tc.opts, widget.TextInputOpts.SubmitHandler(func(a *widget.TextInputChangedEventArgs) {
				told = append(told, a.InputText)
			}))...)
			_, drv := column(t, ti)
			for _, s := range tc.submitted {
				ti.SetText(s)
				ti.Submit()
				drv.Frames(1)
			}
			is.Equal(told, tc.told)
		})
	}
	for _, tc := range []struct {
		name string
		opts []widget.TextInputOpt
		told int
	}{
		{"Enter submits", nil, 1},
		{"Enter off", []widget.TextInputOpt{widget.TextInputOpts.SubmitOnEnter(false)}, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			told := 0
			ti := widget.NewTextInput(append(tc.opts, widget.TextInputOpts.SubmitHandler(func(*widget.TextInputChangedEventArgs) { told++ }))...)
			ui, drv := column(t, ti)
			ui.SetFocusedWidget(ti)
			ti.SetText("a")
			drv.Key(ebiten.KeyEnter)
			is.New(t).Equal(told, tc.told)
		})
	}
}

// An empty text input shows its placeholder, in its Disabled color; with a
// text, the text in its Idle color.
func TestTextInput_Placeholder(t *testing.T) {
	is := is.New(t)
	colors := &widget.TextInputColor{Idle: color.NRGBA{1, 2, 3, 255}, Disabled: color.NRGBA{4, 5, 6, 255}, Caret: color.White}
	ti := widget.NewTextInput(widget.TextInputOpts.Placeholder("Name"), widget.TextInputOpts.Color(colors))
	_, drv := column(t, ti)
	shown := ti.Text()
	is.Equal([]any{shown.Label, shown.ComputedParams().Color}, []any{"Name", colors.Disabled})
	ti.SetText("Ada")
	drv.Frames(1)
	is.Equal([]any{shown.Label, shown.ComputedParams().Color}, []any{"Ada", colors.Idle})
}

// A focused single-line input scrolls its text to keep the caret in view,
// inside its padding: at the end of a long text, the text moves left; at
// its start, back.
func TestTextInput_CaretKeptInView(t *testing.T) {
	is := is.New(t)
	ti := widget.NewTextInput(widget.TextInputOpts.Padding(widget.NewInsetsSimple(5)),
		widget.TextInputOpts.WidgetOpts(widget.Opts.MinSize(100, 0)))
	ui, drv := column(t, ti)
	ui.SetFocusedWidget(ti)
	ti.SetText(strings.Repeat("w", 40))
	drv.Frames(1)
	r, c := ti.GetWidget().Rect, ti.CaretRect()
	is.Equal(c.Max.X, r.Max.X-5) // at the right, inside the padding
	ti.CursorMoveStart()
	drv.Frames(1)
	is.Equal(ti.CaretRect().Min.X, r.Min.X+5) // at the left
}

// Dragging a selection within ScrollSensitivity pixels of an edge the text
// runs past scrolls the text a pixel an update that way; farther from the
// edge, it stays.
func TestTextInput_DragScrollsNearAnEdge(t *testing.T) {
	for _, tc := range []struct {
		name   string
		opts   []widget.TextInputOpt
		inside int // how far in from each edge the pointer is held
		moved  bool
	}{
		{"near", nil, 10, true},
		{"far", nil, 20, false},
		{"far, more sensitive", []widget.TextInputOpt{widget.TextInputOpts.ScrollSensitivity(30)}, 20, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			is := is.New(t)
			ti := widget.NewTextInput(append(tc.opts, widget.TextInputOpts.WidgetOpts(widget.Opts.MinSize(100, 0)))...)
			ui, drv := column(t, ti)
			ui.SetFocusedWidget(ti)
			ti.SetText(strings.Repeat("w", 40))
			ti.CursorMoveStart()
			drv.Frames(1)
			r := ti.GetWidget().Rect
			left := func() int { return ti.Text().GetWidget().Rect.Min.X }
			x0, y := left(), center(r).Y
			drv.Press(image.Pt(r.Min.X+tc.inside, y))
			drv.Cursor = image.Pt(r.Max.X-tc.inside, y)
			drv.Frames(5)
			right := x0 - left()
			drv.Cursor = image.Pt(r.Min.X+tc.inside, y)
			drv.Frames(3)
			back := x0 - left()
			drv.Release()
			if tc.moved {
				is.Equal([]int{right, back}, []int{5, 2}) // 5 to the left, then 3 back
			} else {
				is.Equal([]int{right, back}, []int{0, 0})
			}
		})
	}
}

// A focused input draws its caret CaretWidth wide, in its Caret color, or
// disabled, as drawn before the focus moves off it, in DisabledCaret.
func TestTextInput_CaretLook(t *testing.T) {
	is := is.New(t)
	colors := &widget.TextInputColor{Idle: color.White, Caret: color.NRGBA{1, 2, 3, 255}, DisabledCaret: color.NRGBA{4, 5, 6, 255}}
	ti := widget.NewTextInput(widget.TextInputOpts.Face(loadFont(t)), widget.TextInputOpts.CaretWidth(4), widget.TextInputOpts.Color(colors))
	ti.GetWidget().Rect = image.Rect(0, 0, 100, 20)
	ti.Focus(true)
	render(ti, t)
	is.Equal(ti.CaretRect().Dx(), 4)
	is.Equal(ti.CaretColor(), colors.Caret)
	ti.GetWidget().Disabled = true
	render(ti, t)
	is.Equal(ti.CaretColor(), colors.DisabledCaret)
}

// The place a pixel along a text points at is the nearest between two
// runes: before the rune it lands on in that rune's first half and at its
// middle, after it past that; the start before the text, the end past it.
func TestTextInput_PlaceAtAPixel(t *testing.T) {
	face := loadFont(t)
	r := []rune("hello")
	at := func(p int) int { return widget.FontAdvanceAt(string(r), p, face) }
	even := -1 // a rune of an even width, with a middle pixel
	for i := range r {
		if (at(i+1)-at(i))%2 == 0 {
			even = i
			break
		}
	}
	if even < 0 {
		t.Fatal("no rune of an even width")
	}
	middle := (at(even) + at(even+1)) / 2
	for _, c := range []struct{ x, want int }{
		{-5, 0}, {0, 0}, {at(5), 5}, {at(5) + 5, 5},
		{middle - 1, even}, {middle, even}, {middle + 1, even + 1},
	} {
		if got := widget.FontStringIndex(r, face, c.x); got != c.want {
			t.Errorf("at %d px: place %d, want %d", c.x, got, c.want)
		}
	}
}
