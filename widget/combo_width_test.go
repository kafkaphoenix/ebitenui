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
			content := newRecordingWidget(nil) // 10 by 10
			b := widget.NewComboButton(content, append(c.width,
				widget.ComboButtonOpts.ButtonOpts(widget.ButtonOpts.Image(&widget.ButtonImage{Idle: newNineSliceEmpty(), Pressed: newNineSliceEmpty()})),
			)...)
			b.SetLocation(image.Rect(0, 0, 120, 30))
			b.SetContentVisible(true)
			render(b)
			is.Equal(content.widget.Rect.Dx(), c.want)
			is.Equal(content.widget.Rect.Min, image.Pt(0, 32)) // under the button
		})
	}
}

// Opened as wide as it prefers, asked once more after it is laid out, a
// combo button's content isn't laid out again.
func TestComboButton_ContentLaidOutOnce(t *testing.T) {
	is := is.New(t)
	child := &placedWidget{simpleWidget: newSimpleWidget(10, 10, nil)}
	content := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout()))
	content.AddChild(child)
	b := newComboButton(content, widget.ComboButtonOpts.ContentWidth(widget.ComboWidthContent))
	b.SetContentVisible(true)
	render(b)
	is.Equal(child.placed, 1)
}

// A list combo button's list is as wide as its button, wider than the
// list's entries; with ComboWidthContent, as wide as they are from the
// first time it opens, its labels measured or not; a theme's width is
// taken too.
func TestListComboButton_ContentWidth(t *testing.T) {
	is := is.New(t)
	open := func(opts ...widget.ListComboButtonOpt) (*widget.ListComboButton, *widget.List) {
		l := newListComboButton(t, label, append(opts,
			widget.ListComboButtonOpts.Entries([]any{"Alpha Centauri", "Barnard"}),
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
