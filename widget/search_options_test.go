package widget_test

import (
	img "image"
	"image/color"
	"testing"

	"github.com/ebitenui/ebitenui/event"
	"github.com/ebitenui/ebitenui/uitest"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/matryer/is"
)

// A search matches a text holding it, of any case; with MatchCase, of its
// case; with Regex, a text matching it as a regular expression, of any
// case unless with MatchCase too. An empty one matches every text. The
// search told of matches as the search bar does.
func TestSearchBar_Matches(t *testing.T) {
	for _, c := range []struct {
		query            string
		matchCase, regex bool
		text             string
		want             bool
	}{
		{"ice", false, false, "Iceland", true},
		{"ICE", false, false, "iceland", true},
		{"ice", true, false, "Iceland", false},
		{"Ice", true, false, "Iceland", true},
		{"a.b", false, false, "a.b", true}, // a dot, not any letter
		{"a.b", false, false, "axb", false},
		{"", true, true, "anything", true},
		{"^i.e", false, true, "Iceland", true},
		{"^i.e", true, true, "Iceland", false},
		{"land$", false, true, "Iceland", true},
		{"land$", false, true, "Landing", false},
	} {
		is := is.New(t)
		var told *widget.SearchBarChangedEventArgs
		s, _ := newSearchBar(t, widget.SearchBarOpts.ChangedHandler(func(a *widget.SearchBarChangedEventArgs) { told = a }))
		s.SetMatchCase(c.matchCase)
		s.SetRegex(c.regex)
		s.SetQuery(c.query)
		event.ExecuteDeferred()
		is.Equal(s.Matches(c.text), c.want)
		if told != nil { // none for an empty search, as it was
			is.Equal(told.Matches(c.text), c.want)
			is.Equal([2]bool{told.MatchCase, told.Regex}, [2]bool{c.matchCase, c.regex})
		}
	}
}

// A regular expression that doesn't compile tells why, and matches
// nothing until it does.
func TestSearchBar_BadPattern(t *testing.T) {
	is := is.New(t)
	var told *widget.SearchBarChangedEventArgs
	s, _ := newSearchBar(t, widget.SearchBarOpts.ChangedHandler(func(a *widget.SearchBarChangedEventArgs) { told = a }))
	s.SetRegex(true)
	s.SetQuery("(ice")
	event.ExecuteDeferred()
	is.True(told.Err != nil)
	is.True(!told.Matches("(ice"))
	is.True(!s.Matches("(ice"))
	s.SetQuery("(ice)")
	event.ExecuteDeferred()
	is.NoErr(told.Err)
	is.True(told.Matches("Iceland"))
}

// Changing how it matches tells of the search again at once, the text
// the same.
func TestSearchBar_OptionsTellAtOnce(t *testing.T) {
	is := is.New(t)
	s, got := newSearchBar(t)
	s.SetQuery("ice")
	s.SetMatchCase(true)
	s.SetRegex(true)
	s.SetRegex(true) // no change: nothing told
	event.ExecuteDeferred()
	is.Equal(*got, []string{"ice", "ice", "ice"})
	is.True(s.MatchCase() && s.Regex())
}

// With its toggles, a click on "Aa" switches matching case and one on
// ".*" reading the search as a regular expression; the game setting them
// switches the toggles too. Without, it has none.
func TestSearchBar_Toggles(t *testing.T) {
	is := is.New(t)
	d := uitest.Use(t)
	s, got := newSearchBar(t, widget.SearchBarOpts.MatchCaseToggle(), widget.SearchBarOpts.RegexToggle(), widget.SearchBarOpts.Delay(0))
	typeAndWait(s, d, "ice", 0, nil)
	click := func(b *widget.Button) {
		r := b.GetWidget().Rect
		d.Cursor = img.Pt((r.Min.X+r.Max.X)/2, (r.Min.Y+r.Max.Y)/2)
		for _, down := range []bool{true, false} {
			d.Mouse[ebiten.MouseButtonLeft] = down
			typeAndWait(s, d, "", 1, nil)
		}
	}
	told := len(*got)
	click(s.MatchCaseToggle())
	is.True(s.MatchCase())
	is.Equal(len(*got), told+1) // told again
	click(s.RegexToggle())
	is.True(s.Regex())
	click(s.MatchCaseToggle())
	is.True(!s.MatchCase())
	s.SetRegex(false)
	is.Equal(s.RegexToggle().State(), widget.Unchecked)
	is.True(s.MatchCaseToggle().GetWidget().Rect.Min.X > s.TextInput().GetWidget().Rect.Max.X) // after the text

	plain, _ := newSearchBar(t)
	is.True(plain.MatchCaseToggle() == nil && plain.RegexToggle() == nil)
}

// Matching a text allocates nothing, as a filter runs it on every row.
func TestSearchBar_MatchesAllocatesNothing(t *testing.T) {
	for _, mode := range [][2]bool{{false, false}, {true, false}, {false, true}, {true, true}} {
		s, _ := newSearchBar(t)
		s.SetMatchCase(mode[0])
		s.SetRegex(mode[1])
		s.SetQuery("ice")
		if n := testing.AllocsPerRun(100, func() { s.Matches("The Iceland moon") }); n != 0 {
			t.Errorf("matching case %v, regex %v: %v allocations", mode[0], mode[1], n)
		}
	}
}

// The toggles' icons and faces are the game's, given as options or by a
// theme.
func TestSearchBar_ToggleImages(t *testing.T) {
	is := is.New(t)
	aa := &widget.GraphicImage{Idle: ebiten.NewImage(12, 12)}
	re := &widget.GraphicImage{Idle: ebiten.NewImage(12, 12)}
	face := &widget.ButtonImage{Idle: newNineSliceEmpty(t), Pressed: newNineSliceEmpty(t)}
	s, _ := newSearchBar(t, widget.SearchBarOpts.MatchCaseToggle(), widget.SearchBarOpts.RegexToggle(),
		widget.SearchBarOpts.MatchCaseIcon(aa), widget.SearchBarOpts.RegexIcon(re), widget.SearchBarOpts.ToggleImage(face))
	is.True(s.MatchCaseToggle().GraphicImage() == aa)
	is.True(s.RegexToggle().GraphicImage() == re)
	is.True(s.ComputedParams().ToggleImage == face)

	themed := widget.NewSearchBar(widget.SearchBarOpts.MatchCaseToggle(), widget.SearchBarOpts.TextInputOpts(widget.TextInputOpts.Face(loadFont(t)),
		widget.TextInputOpts.Color(&widget.TextInputColor{Idle: color.White})))
	themed.GetWidget().SetTheme(&widget.Theme{SearchBarTheme: &widget.SearchBarParams{MatchCaseIcon: aa}})
	themed.Validate()
	is.True(themed.MatchCaseToggle().GraphicImage() == aa)

	plain, _ := newSearchBar(t, widget.SearchBarOpts.MatchCaseToggle(), widget.SearchBarOpts.RegexToggle())
	is.True(plain.MatchCaseToggle().GraphicImage().Idle != nil && plain.RegexToggle().GraphicImage().Idle != nil) // its own
}

// An idle search bar with its toggles allocates nothing an update.
func TestSearchBar_IdleTogglesAllocateNothing(t *testing.T) {
	uitest.Use(t)
	s, _ := newSearchBar(t, widget.SearchBarOpts.MatchCaseToggle(), widget.SearchBarOpts.RegexToggle())
	s.SetQuery("ice")
	u := &widget.UpdateObject{}
	in := inputOf(s)
	if n := testing.AllocsPerRun(100, func() {
		in.update()
		s.Update(u)
		in.after()
	}); n != 0 {
		t.Errorf("an update allocated %v times", n)
	}
}
