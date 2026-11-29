package widget_test

import (
	"image"
	"testing"

	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/matryer/is"
)

// An open combo button's content is as wide as it prefers or as the
// button, whichever is wider, by default; as it prefers with
// ComboWidthContent; as wide as a width given.
func TestComboButton_ContentWidth(t *testing.T) {
	for _, c := range []struct {
		name  string
		width []widget.ComboButtonOpt
		want  int
	}{
		{"default: the button's", nil, 120},
		{"its own", []widget.ComboButtonOpt{widget.ComboButtonOpts.ContentWidth(widget.ComboWidthContent)}, 10},
		{"given", []widget.ComboButtonOpt{widget.ComboButtonOpts.ContentWidth(200)}, 200},
	} {
		t.Run(c.name, func(t *testing.T) {
			is := is.New(t)
			content := &recordingWidget{widget: widget.NewWidget()} // 10 by 10
			b := widget.NewComboButton(append(c.width,
				widget.ComboButtonOpts.ButtonOpts(widget.ButtonOpts.Image(&widget.ButtonImage{Idle: newNineSliceEmpty(t), Pressed: newNineSliceEmpty(t)})),
				widget.ComboButtonOpts.Content(content),
			)...)
			b.SetLocation(image.Rect(0, 0, 120, 30))
			b.ContentVisible = true
			render(b, t)
			is.Equal(content.widget.Rect.Dx(), c.want)
			is.Equal(content.widget.Rect.Min, image.Pt(0, 32)) // under the button
		})
	}
}

// A list combo button's list is as wide as its button, wider than the
// list's entries; with ComboWidthContent, as wide as they are from the
// first time it opens, its labels measured or not; a theme's width is
// taken too.
func TestListComboButton_ContentWidth(t *testing.T) {
	is := is.New(t)
	open := func(opts ...widget.ListComboButtonOpt) (*widget.ListComboButton, *widget.List) {
		l := newListComboButton(t, append(opts,
			widget.ListComboButtonOpts.Entries([]any{"Alpha Centauri", "Barnard"}),
			widget.ListComboButtonOpts.EntryLabelFunc(func(e any) string { return e.(string) }, func(e any) string { return e.(string) }),
		)...)
		openAt300(l)
		return l, listComboButtonContentList(l)
	}
	_, list := open()
	is.Equal(list.GetWidget().Rect.Dx(), 300)
	is.Equal(list.ScrollContainer().GetWidget().Rect.Dx(), 300) // its rows filling it, no room kept for a scrollbar
	_, list = open(widget.ListComboButtonOpts.ContentWidth(widget.ComboWidthContent), widget.ListComboButtonOpts.MeasureLabels())
	own, _ := list.PreferredSize()
	is.True(own > 60 && own < 300) // its entries' width, from the first time it opens
	is.Equal(list.GetWidget().Rect.Dx(), own)
	_, list = open(widget.ListComboButtonOpts.ContentWidth(widget.ComboWidthContent)) // its labels measured as it lays out
	is.Equal(list.GetWidget().Rect.Dx(), own)                                         // from the first time too

	l, _ := open()
	w := widget.ComboWidth(250)
	l.GetWidget().SetTheme(&widget.Theme{ListComboButtonTheme: &widget.ListComboButtonParams{ContentWidth: &w}})
	l.Validate()
	openAt300(l)
	is.Equal(listComboButtonContentList(l).GetWidget().Rect.Dx(), 250) // the theme's
}

// openAt300 opens l's list under it, l 300 pixels wide, and draws it;
// validated again, l would make its list anew.
func openAt300(l *widget.ListComboButton) {
	l.SetLocation(image.Rect(0, 0, 300, 30))
	l.SetContentVisible(true)
	l.Render(ebiten.NewImage(1, 1))
}
