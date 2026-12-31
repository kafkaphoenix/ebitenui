package widget_test

import (
	"image"
	"testing"
	"time"

	"github.com/ebitenui/ebitenui/themes"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/matryer/is"
)

// What a widget is given and reads as it goes on it keeps in a copy: the
// game's slice written over later changes nothing in it.
func TestOptions_KeepTheirOwnCopies(t *testing.T) {
	t.Run("a grid's stretches", func(t *testing.T) {
		is := is.New(t)
		columns, rows := []bool{true, false}, []bool{true}
		grid := widget.NewGridLayout(widget.GridLayoutOpts.Columns(2), widget.GridLayoutOpts.Stretch(columns, rows))
		clear(columns)
		clear(rows)
		wide := newSimpleWidget(10, 10, nil)
		grid.Layout([]widget.PreferredSizeLocateableWidget{wide, newSimpleWidget(10, 10, nil)}, image.Rect(0, 0, 100, 50))
		is.Equal(wide.GetWidget().Rect, image.Rect(0, 0, 90, 50))
	})
	t.Run("a list combo button's entries", func(t *testing.T) {
		is := is.New(t)
		entries := []any{"first", "second"}
		l := widget.NewListComboButton(widget.ListComboButtonOpts.Entries(entries), widget.ListComboButtonOpts.EntryLabelFunc(label, label))
		clear(entries)
		l.GetWidget() // made as it is first used
		is.Equal(l.List().Entries(), []any{"first", "second"})
	})
	t.Run("a loading indicator's tips", func(t *testing.T) {
		is := is.New(t)
		tips := []string{"a", "b"}
		l := newLoading(t, image.Rect(0, 0, 200, 60), widget.LoadingOpts.Tips(tips, time.Second))
		clear(tips)
		marks(l, ebiten.TPS())
		is.Equal(l.Tip(), "b") // the second, a second on
	})
	t.Run("a radio group's elements", func(t *testing.T) {
		is := is.New(t)
		a, b, other := newCheckbox(), newCheckbox(), newCheckbox()
		elements := []widget.RadioGroupElement{a, b}
		r := widget.NewRadioGroup(widget.RadioGroupOpts.Elements(elements...))
		elements[0] = other
		r.SetActive(b)
		is.Equal([]widget.CheckState{a.State(), b.State()}, []widget.CheckState{widget.Unchecked, widget.Checked})
	})
}

// A text cut short adds its tooltip to its widget's in a slice of its own:
// two texts given one slice of the game's show each its own label.
func TestText_CutTipLeavesTheGamesSlice(t *testing.T) {
	is := is.New(t)
	tips := make([]*widget.ToolTip, 0, 1) // with room for one more
	cut := func(label string) *widget.Text {
		txt := widget.NewText(widget.TextOpts.TextLabel(label), widget.TextOpts.Overflow(widget.TextOverflowEllipsis))
		txt.GetWidget().ToolTips = tips
		return txt
	}
	a, b := cut(longTitle), cut(longTitle+" too")
	root := widget.NewContainer()
	root.AddChild(a, b)
	_, drv := placed(t, root, image.Rect(0, 0, 320, 240))
	a.SetLocation(image.Rect(10, 10, 110, 40))
	b.SetLocation(image.Rect(10, 60, 110, 90))
	for _, txt := range []*widget.Text{a, b} {
		drv.Cursor = center(txt.GetWidget().Rect)
		drv.Frames(2)
		is.True(txt.CutTip() != nil)
		is.Equal(txt.GetWidget().ToolTips, []*widget.ToolTip{txt.CutTip()})
		is.True(tips[:1][0] == nil) // the game's as it was
	}
}

// The images a button returns are a copy: changed, they change neither what
// it shows nor the ones the game gave it, which other buttons may show.
func TestButton_ReturnsCopiesOfItsImages(t *testing.T) {
	is := is.New(t)
	given := &widget.ButtonImage{Idle: newNineSliceEmpty(), Pressed: newNineSliceEmpty()}
	graphic := &widget.GraphicImage{Idle: ebiten.NewImage(8, 8)}
	face, icon := *given, *graphic
	b := widget.NewButton(widget.ButtonOpts.Image(given), widget.ButtonOpts.Graphic(graphic))
	is.True(b.Image() == nil && b.GraphicImage() == nil) // none yet
	b.Validate()
	b.Image().Idle, b.GraphicImage().Idle = nil, nil
	is.Equal([]widget.ButtonImage{*b.Image(), *given}, []widget.ButtonImage{face, face})
	is.Equal([]widget.GraphicImage{*b.GraphicImage(), *graphic}, []widget.GraphicImage{icon, icon})
}

// The keys a table says it is sorted by are a copy.
func TestTable_SortedByIsACopy(t *testing.T) {
	is := is.New(t)
	tb := newTable(t, 500, bodies(), widget.TableOpts.SortBy(widget.TableSort{Column: 1}))
	clear(tb.SortedBy())
	is.Equal(tb.SortedBy(), []widget.TableSort{{Column: 1}})
}

// The arguments a link's event tells are a copy: a handler that changes them
// changes nothing in what the next event tells.
func TestText_LinkArgsAreACopy(t *testing.T) {
	is := is.New(t)
	var told []string
	txt := widget.NewText(widget.TextOpts.ProcessBBCode(true), widget.TextOpts.TextLabel("[link=home to=door]there[/link]"),
		widget.TextOpts.LinkClickedHandler(func(a *widget.LinkEventArgs) {
			told = append(told, a.Args["to"])
			a.Args["to"] = "window"
		}))
	_, drv := column(t, txt)
	there, _ := text.Measure("there", *themes.GetBasicDarkTheme().DefaultFace, 0)
	at := txt.GetWidget().Rect.Min.Add(image.Pt(int(there/2), txt.GetWidget().Rect.Dy()/2))
	drv.Click(at)
	drv.Click(at)
	is.Equal(told, []string{"door", "door"})
}
