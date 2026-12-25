package widget_test

import (
	"image"
	"strconv"
	"testing"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/themes"
	"github.com/ebitenui/ebitenui/uitest"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/matryer/is"
)

// pagedList returns a paged list of n entries whose widgets are 30 and 50
// pixels tall in turn, unpadded, in pagedUI drawn three frames, with opts;
// made tells how many entry widgets were made.
func pagedList(t *testing.T, n int, opts ...widget.ListOpt) (l *widget.List, ui *ebitenui.UI, drv *uitest.Driver, made *int) {
	t.Helper()
	made = new(int)
	l = widget.NewList(append([]widget.ListOpt{
		widget.ListOpts.Entries(ints(n)),
		widget.ListOpts.EntryWidgetFunc(func(e any) widget.PreferredSizeLocateableWidget {
			*made++
			return newSimpleWidget(100, 30+20*(entryOf[int](e)%2), nil)
		}),
		widget.ListOpts.EntryTextPadding(&widget.Insets{}),
		widget.ListOpts.Pages(),
	}, opts...)...)
	ui, drv = pagedUI(t, l)
	drv.Frames(3)
	return l, ui, drv, made
}

// pagedUI returns the dark theme's UI with the key focus over l, laid out
// 200 by 140, and its driver, no frame run yet.
func pagedUI(t *testing.T, l *widget.List) (*ebitenui.UI, *uitest.Driver) {
	t.Helper()
	root := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewGridLayout(widget.GridLayoutOpts.Columns(1),
		widget.GridLayoutOpts.Stretch([]bool{true}, []bool{true}), widget.GridLayoutOpts.Padding(&widget.Insets{Right: 440, Bottom: 340}))))
	root.AddChild(l)
	ui := &ebitenui.UI{Container: root, PrimaryTheme: themes.GetBasicDarkTheme(), KeyFocus: true}
	return ui, uitest.New(t, 640, 480, ui.Update, ui.Draw)
}

// height is entry e's widget's height in pagedList.
func height(e any) int { return 30 + 20*(entryOf[int](e)%2) }

// pages returns every page's entries, turning through them by Next from
// the first, and the labels read on the way.
func pages(l *widget.List, drv *uitest.Driver) (got [][]any, labels []string) {
	next := l.PageButtons()[1]
	for range 20 {
		got = append(got, l.ShownEntries())
		labels = append(labels, l.PageLabel())
		if next.GetWidget().Disabled {
			break
		}
		drv.ClickIn(next.GetWidget().Rect)
		drv.Frames(1)
	}
	return got, labels
}

// A paged list shows its entries a page at a time, whole: each page as
// many as fit the view in order, one more not fitting, every entry on one
// page; the bar under the view numbers the page, Back faded on the first
// and Next on the last; the view never scrolls and has no scrollbar.
func TestList_PagesHoldWholeEntries(t *testing.T) {
	is := is.New(t)
	l, _, drv, _ := pagedList(t, 10)
	room := l.ScrollContainer().ViewRect().Dy()
	is.True(l.PageBar().GetWidget().IsVisible())
	is.True(l.VSlider() == nil)                      // none, nor its room
	is.True(l.PageButtons()[0].GetWidget().Disabled) // Back on the first
	got, labels := pages(l, drv)
	next := 0
	for k, page := range got {
		sum := 0
		for _, e := range page {
			is.Equal(entryOf[int](e), next) // in order, each once
			next++
			sum += height(e)
		}
		is.True(len(page) > 0 && sum <= room)
		if next < 10 {
			is.True(sum+height(next) > room) // no more would fit
		}
		is.Equal(labels[k], strconv.Itoa(k+1)+" / "+strconv.Itoa(len(got)))
	}
	is.Equal(next, 10)
	is.True(len(got) > 1 && l.PageButtons()[1].GetWidget().Disabled) // Next on the last
	is.Equal(l.ScrollContainer().ScrollTop, 0.0)
	drv.ClickIn(l.PageButtons()[0].GetWidget().Rect)
	drv.Frames(1)
	is.Equal(l.ShownEntries(), got[len(got)-2]) // Back
}

// One entry taller than the view, first, has a page of its own, never an
// empty one before it; entries filling the view exactly share a page.
func TestList_PagesAtTheirEdges(t *testing.T) {
	is := is.New(t)
	l, _, _, _ := pagedList(t, 10)
	room := l.ScrollContainer().ViewRect().Dy()
	heights := map[int]int{0: 400, 1: room - 30, 2: 30, 3: 30} // the first overflows, the next two fill a page
	sized, _, drv, _ := pagedList(t, 4, widget.ListOpts.EntryWidgetFunc(func(e any) widget.PreferredSizeLocateableWidget {
		return newSimpleWidget(100, heights[entryOf[int](e)], nil)
	}))
	got, _ := pages(sized, drv)
	want := [][]any{{0}, {1, 2}, {3}}
	is.Equal(got, want)
}

// The wheel over the list turns a page a notch, down the next; PageDown
// and PageUp, and the tab shoulders' Ctrl+PageDown and Ctrl+PageUp, turn
// one while the focus is in it, and nothing while it is elsewhere.
func TestList_PagesTurnByTheWheelAndKeys(t *testing.T) {
	is := is.New(t)
	l, ui, drv, _ := pagedList(t, 10)
	first := l.ShownEntries()
	r := l.ScrollContainer().ViewRect()
	drv.Cursor = image.Pt((r.Min.X+r.Max.X)/2, (r.Min.Y+r.Max.Y)/2)
	drv.WheelY = -1
	drv.Frames(1)
	second := l.ShownEntries()
	is.True(entryOf[int](second[0]) == len(first)) // the next page
	drv.WheelY = 1
	drv.Frames(1)
	is.Equal(l.ShownEntries(), first)
	drv.WheelY = 1 // at the first page
	drv.Frames(1)
	is.Equal(l.ShownEntries(), first)
	for range 2 { // a touchpad's half notches
		drv.WheelY = -0.5
		drv.Frames(1)
	}
	is.Equal(l.ShownEntries(), second)
	drv.WheelY = 1
	drv.Frames(1)

	press := func(k ebiten.Key, mods ...ebiten.Key) {
		for _, m := range mods {
			drv.Keys[m] = true
		}
		drv.Keys[k] = true
		drv.Frames(1)
		drv.Keys[k] = false
		for _, m := range mods {
			drv.Keys[m] = false
		}
		drv.Frames(1)
	}
	press(ebiten.KeyPageDown) // the focus elsewhere
	is.Equal(l.ShownEntries(), first)
	ui.SetFocusedWidget(l)
	press(ebiten.KeyPageDown)
	is.Equal(l.ShownEntries(), second)
	press(ebiten.KeyPageUp)
	is.Equal(l.ShownEntries(), first)
	press(ebiten.KeyPageDown, ebiten.KeyControl) // the next tab's
	is.Equal(l.ShownEntries(), second)
	press(ebiten.KeyPageUp, ebiten.KeyControl)
	is.Equal(l.ShownEntries(), first)
}

// The page shown stays as an entry comes, or the filter changes, the last
// one if there are fewer pages now; turning pages makes no entry widget
// again.
func TestList_PageStaysAsEntriesChange(t *testing.T) {
	is := is.New(t)
	l, _, drv, made := pagedList(t, 10)
	before := *made
	drv.ClickIn(l.PageButtons()[1].GetWidget().Rect)
	drv.Frames(1)
	drv.ClickIn(l.PageButtons()[1].GetWidget().Rect)
	drv.Frames(1)
	is.Equal(*made, before) // every page's widgets kept
	page := l.PageLabel()[0]
	l.SetEntries(append([]any{-2}, l.Entries()...)) // one more, at the front: 30 px
	drv.Frames(2)
	is.Equal(l.PageLabel()[0], page) // the same page
	is.Equal(*made, before+1)        // the new entry's widget alone made

	l.SetFilter(func(e any) bool { return entryOf[int](e) < 4 }) // two pages at most
	is.True(len(l.ShownEntries()) < 4)                           // a page at once, not every entry kept
	drv.Frames(2)
	label := l.PageLabel()
	is.Equal(label[0], label[len(label)-1]) // the last, "2 / 2"
	is.True(l.PageButtons()[1].GetWidget().Disabled)
}

// With few entries the list is one page: no bar, the view taking its room;
// it shows as entries come, and goes once they fit again with its room
// back, for good, not turning on and off.
func TestList_OnePageHasNoBar(t *testing.T) {
	is := is.New(t)
	l, _, drv, _ := pagedList(t, 2)
	bar := l.PageBar().GetWidget()
	for range 3 {
		drv.Frames(1)
		is.True(!bar.IsVisible())
	}
	is.Equal(l.Pane().GetWidget().Rect, l.GetWidget().Rect)

	l.SetEntries([]any{0, 1, 2, 3, 4, 5})
	drv.Frames(2)
	is.True(bar.IsVisible())
	drv.ClickIn(l.PageButtons()[1].GetWidget().Rect) // the second page
	drv.Frames(1)
	l.SetEntries([]any{0, 1})
	drv.Frames(1) // laid out as it draws: the next update hides it
	for range 3 {
		drv.Frames(1)
		is.True(!bar.IsVisible())
	}
	is.Equal(l.PageLabel(), "1 / 1")
}

// The bar takes the arrows' look: the theme's arrow images, buttons at
// least ArrowHeight tall, as tall as the bar, its page's number maybe
// taller, left and right arrows drawn half as wide as ArrowHeight.
func TestList_PageBarLook(t *testing.T) {
	is := is.New(t)
	l, _, _, _ := pagedList(t, 10, widget.ListOpts.ArrowHeight(30))
	back, next := l.PageButtons()[0], l.PageButtons()[1]
	p := l.ComputedParams()
	is.True(back.GetWidget().Rect.Dy() >= 30 && back.GetWidget().Rect.Dy() == l.PageBar().GetWidget().Rect.Dy())
	is.True(back.ComputedParams().Image.Idle == p.ArrowImage.Idle)
	is.Equal(next.ComputedParams().GraphicImage.Idle.Bounds().Size(), image.Pt(15, 22))
	is.True(back.ComputedParams().GraphicImage.Idle != next.ComputedParams().GraphicImage.Idle) // left and right
}

// The bar goes once the entries fit with its room back, even if they
// don't fit the view while it shows, for good.
func TestList_BarGoesWithItsRoomBack(t *testing.T) {
	is := is.New(t)
	room := 0
	heights := func(e int) int {
		if e >= 10 {
			return [2]int{room - 10, 20}[e-10] // 10 px more than the view with the bar
		}
		return 60
	}
	l, _, drv, _ := pagedList(t, 6, widget.ListOpts.EntryWidgetFunc(func(e any) widget.PreferredSizeLocateableWidget {
		return newSimpleWidget(100, heights(entryOf[int](e)), nil)
	}))
	is.True(l.PageBar().GetWidget().IsVisible())
	room = l.ScrollContainer().ViewRect().Dy()
	l.SetEntries([]any{10, 11})
	drv.Frames(1)
	for range 3 {
		drv.Frames(1)
		is.True(!l.PageBar().GetWidget().IsVisible())
	}
	is.Equal(len(l.ShownEntries()), 2)
}

// The pages split as the bar first shows are those it keeps: split for the
// bar's own height, its page's number taller than its buttons here, not
// for its buttons', so no frame shows a page split again the next.
func TestList_PagesSplitOnceAsTheBarShows(t *testing.T) {
	is := is.New(t)
	l := widget.NewList(widget.ListOpts.Entries(ints(10)),
		widget.ListOpts.EntryWidgetFunc(func(e any) widget.PreferredSizeLocateableWidget {
			return newSimpleWidget(100, height(e), nil)
		}),
		widget.ListOpts.EntryTextPadding(&widget.Insets{}), widget.ListOpts.Pages(), widget.ListOpts.ArrowHeight(4))
	_, drv := pagedUI(t, l)
	var first []any
	for range 6 {
		drv.Frames(1)
		if l.PageBar().GetWidget().IsVisible() {
			if first == nil {
				first = l.ShownEntries()
			}
			is.Equal(l.ShownEntries(), first) // the same page every frame
		}
	}
	is.True(first != nil)
	is.True(l.PageBar().GetWidget().Rect.Dy() > 4) // its number taller than its buttons
}

// A paged list of recycled rows is as wide as the widest row its page
// binds: turned to a page of narrow rows it narrows, and back it widens.
func TestList_PagedRowsAsWideAsThePage(t *testing.T) {
	is := is.New(t)
	l := widget.NewList(widget.ListOpts.Entries(ints(20)),
		widget.ListOpts.EntryRows(
			func() widget.PreferredSizeLocateableWidget { return newSimpleWidget(60, 20, nil) },
			func(row widget.PreferredSizeLocateableWidget, e any) {
				w := 60
				if entryOf[int](e) == 0 {
					w = 180 // the first entry's row wide
				}
				entryOf[*simpleWidget](row).preferredWidth = w
			}),
		widget.ListOpts.EntryTextPadding(&widget.Insets{}), widget.ListOpts.Pages())
	_, drv := pagedUI(t, l)
	drv.Frames(3)
	width := func() int {
		w, _ := l.Rows().PreferredSize()
		return w
	}
	turn := func(by int) {
		drv.ClickIn(l.PageButtons()[(by+1)/2].GetWidget().Rect)
		drv.Frames(1)
	}
	is.Equal(width(), 180) // the first page's, with the wide row
	turn(1)
	is.Equal(width(), 60) // the next page's narrow rows
	turn(-1)
	is.Equal(width(), 180)
}
