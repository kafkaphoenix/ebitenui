package widget_test

import (
	img "image"
	"image/color"
	"strconv"
	"testing"

	"github.com/ebitenui/ebitenui/themes"
	"github.com/ebitenui/ebitenui/uitest"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/matryer/is"
)

// A tab book shows from the start, before its first frame, its InitialTab
// unless disabled, else its first enabled tab, else its first, and tells
// nothing of it.
func TestTabBook_Tab_Initial(t *testing.T) {
	tab := func(name string, disabled bool) *widget.TabBookTab {
		tb := widget.NewTabBookTab(widget.TabBookTabOpts.Label(name), widget.TabBookTabOpts.ContainerOpts(newTabContainerOpts()...))
		tb.Disabled = disabled
		return tb
	}
	for _, c := range []struct {
		name    string
		tabs    []*widget.TabBookTab
		initial int // -1 for none, len(tabs) for a tab not one of them
		want    int
	}{
		{"the first", []*widget.TabBookTab{tab("1", false), tab("2", false)}, -1, 0},
		{"the initial", []*widget.TabBookTab{tab("1", false), tab("2", false)}, 1, 1},
		{"the first enabled", []*widget.TabBookTab{tab("1", true), tab("2", false)}, -1, 1},
		{"the initial disabled", []*widget.TabBookTab{tab("1", true), tab("2", false), tab("3", true)}, 2, 1},
		{"the initial not its own", []*widget.TabBookTab{tab("1", true), tab("2", false)}, 2, 1},
		{"all disabled", []*widget.TabBookTab{tab("1", true), tab("2", true)}, -1, 0},
	} {
		t.Run(c.name, func(t *testing.T) {
			is := is.New(t)
			told := 0
			opts := []widget.TabBookOpt{widget.TabBookOpts.Tabs(c.tabs...),
				widget.TabBookOpts.TabSelectedHandler(func(*widget.TabBookTabSelectedEventArgs) { told++ })}
			if c.initial == len(c.tabs) {
				opts = append(opts, widget.TabBookOpts.InitialTab(tab("other", false)))
			} else if c.initial >= 0 {
				opts = append(opts, widget.TabBookOpts.InitialTab(c.tabs[c.initial]))
			}
			tb := widget.NewTabBook(opts...)
			is.Equal(tb.Tab(), c.tabs[c.want]) // before its first frame
			column(t, tb)
			is.Equal(tb.Tab(), c.tabs[c.want])
			is.Equal(told, 0)
		})
	}
}

// A tab book with its tabs down a side, whose buttons never scroll, turns
// to a tab clicked as one with them across the top.
func TestTabBook_TabsDownItsSideTurn(t *testing.T) {
	is := is.New(t)
	tab1 := widget.NewTabBookTab(widget.TabBookTabOpts.Label("Tab 1"), widget.TabBookTabOpts.ContainerOpts(newTabContainerOpts()...))
	tab2 := widget.NewTabBookTab(widget.TabBookTabOpts.Label("Tab 2"), widget.TabBookTabOpts.ContainerOpts(newTabContainerOpts()...))
	tb := newTabBook(t, widget.TabBookOpts.Tabs(tab1, tab2), widget.TabBookOpts.TabPosition(widget.TabPositionLeft))
	_, drv := column(t, tb)
	drv.ClickIn(tb.GetTabButton(tab2).GetWidget().Rect)
	is.True(tb.Tab() == tab2)
}

// Set to a tab not its own, a tab book stays on its tab and tells nothing.
func TestTabBook_SetTabNotItsOwn(t *testing.T) {
	is := is.New(t)
	tab1 := widget.NewTabBookTab(widget.TabBookTabOpts.Label("Tab 1"), widget.TabBookTabOpts.ContainerOpts(newTabContainerOpts()...))
	told := 0
	tb := newTabBook(t, widget.TabBookOpts.Tabs(tab1),
		widget.TabBookOpts.TabSelectedHandler(func(*widget.TabBookTabSelectedEventArgs) { told++ }))
	column(t, tb)
	tb.SetTab(widget.NewTabBookTab(widget.TabBookTabOpts.Label("other")))
	tb.GetWidget().Queue().Run()
	is.Equal(tb.Tab(), tab1)
	is.Equal(told, 0)
}

// The game setting a tab, or a click on its button, turns the book to it
// and tells of it once, with the tab it was on; the same tab again tells
// nothing.
func TestTabBook_TurnToATab(t *testing.T) {
	for name, turn := range map[string]func(drv *uitest.Driver, tb *widget.TabBook, tab *widget.TabBookTab){
		"by the game": func(_ *uitest.Driver, tb *widget.TabBook, tab *widget.TabBookTab) {
			tb.SetTab(tab)
			tb.GetWidget().Queue().Run()
		},
		"by a click": func(drv *uitest.Driver, tb *widget.TabBook, tab *widget.TabBookTab) {
			drv.ClickIn(tb.GetTabButton(tab).GetWidget().Rect)
		},
	} {
		t.Run(name, func(t *testing.T) {
			is := is.New(t)

			var told []widget.TabBookTabSelectedEventArgs
			tab1 := widget.NewTabBookTab(widget.TabBookTabOpts.Label("Tab 1"), widget.TabBookTabOpts.ContainerOpts(newTabContainerOpts()...))
			tab2 := widget.NewTabBookTab(widget.TabBookTabOpts.Label("Tab 2"), widget.TabBookTabOpts.ContainerOpts(newTabContainerOpts()...))
			tb := newTabBook(t, widget.TabBookOpts.Tabs(tab1, tab2),
				widget.TabBookOpts.TabSelectedHandler(func(args *widget.TabBookTabSelectedEventArgs) { told = append(told, *args) }))
			_, drv := column(t, tb)
			is.Equal(len(told), 0) // laid out: nothing to tell

			turn(drv, tb, tab2)
			is.True(tb.Tab() == tab2)
			is.True(len(told) == 1 && told[0].Tab == tab2 && told[0].PreviousTab == tab1)

			turn(drv, tb, tab2)
			is.Equal(len(told), 1)
		})
	}
}

func TestTabBook_GetTabButton(t *testing.T) {
	is := is.New(t)

	tab1 := widget.NewTabBookTab(widget.TabBookTabOpts.Label("Tab 1"), widget.TabBookTabOpts.ContainerOpts(newTabContainerOpts()...))
	tab2 := widget.NewTabBookTab(widget.TabBookTabOpts.Label("Tab 2"), widget.TabBookTabOpts.ContainerOpts(newTabContainerOpts()...))
	tab3 := widget.NewTabBookTab(widget.TabBookTabOpts.Label("Tab 3"), widget.TabBookTabOpts.ContainerOpts(newTabContainerOpts()...))

	tb := newTabBook(t,
		widget.TabBookOpts.Tabs(tab1, tab2),
	)
	// Test Nil Pointer
	is.True(tb.GetTabButton(nil) == nil)

	// Test existing tab
	is.True(tb.GetTabButton(tab1) != nil)
	is.True(tb.GetTabButton(tab1).Text() != nil)
	is.Equal(tb.GetTabButton(tab1).Text().Label, "Tab 1")

	// Test existing tab
	is.True(tb.GetTabButton(tab2) != nil)
	is.True(tb.GetTabButton(tab2).Text() != nil)
	is.Equal(tb.GetTabButton(tab2).Text().Label, "Tab 2")

	// Test non-existing tab
	is.True(tb.GetTabButton(tab3) == nil)
}

func newTabBook(t *testing.T, opts ...widget.TabBookOpt) *widget.TabBook {
	t.Helper()

	tb := widget.NewTabBook(append(opts, []widget.TabBookOpt{
		widget.TabBookOpts.TabButtonImage(&widget.ButtonImage{
			Idle:    newNineSliceEmpty(t),
			Pressed: newNineSliceEmpty(t),
		}),
		widget.TabBookOpts.TabButtonText(loadFont(t), &widget.ButtonTextColor{
			Idle:     color.Transparent,
			Disabled: color.Transparent,
		}),
	}...)...)

	tb.GetWidget().Queue().Run()
	render(tb, t)
	return tb
}

func tabBookButtons(t *widget.TabBook) []*widget.Button {
	buttons := make([]*widget.Button, 0, len(t.Tabs()))
	for _, tab := range t.Tabs() {
		buttons = append(buttons, t.TabToButton()[tab])
	}
	return buttons
}

func newTabContainerOpts() []widget.ContainerOpt {
	result := []widget.ContainerOpt{}

	return result
}

// newPlacedTabBook returns a tab book of two tabs, "A" and "Longer", whose
// pages ask for 60 by 80 and 100 by 120 px, so that the one not shown is the
// larger, with opts, laid out in 300 by 200 px.
func newPlacedTabBook(t *testing.T, opts ...widget.TabBookOpt) *widget.TabBook {
	t.Helper()
	page := func(label string, w, h int) *widget.TabBookTab {
		return widget.NewTabBookTab(widget.TabBookTabOpts.Label(label), widget.TabBookTabOpts.ContainerOpts(widget.ContainerOpts.WidgetOpts(widget.Opts.MinSize(w, h))))
	}
	tb := newTabBook(t, append([]widget.TabBookOpt{widget.TabBookOpts.Tabs(page("A", 60, 80), page("Longer", 100, 120)), widget.TabBookOpts.ContentSpacing(5)}, opts...)...)
	tb.SetLocation(img.Rect(0, 0, 300, 200))
	render(tb, t)
	tb.Render(ebiten.NewImage(300, 200)) // on a screen its size: what scrolls lays out only where it shows
	return tb
}

// The tabs' buttons run where TabPosition puts them: across the top, the
// default, or the bottom of the pages, or down their left or right side,
// each button then as wide as the widest. The pages take the rest,
// ContentSpacing apart.
func TestTabBook_TabPosition(t *testing.T) {
	is := is.New(t)

	for _, pos := range []widget.TabPosition{widget.TabPositionTop, widget.TabPositionBottom, widget.TabPositionLeft, widget.TabPositionRight} {
		tb := newPlacedTabBook(t, widget.TabBookOpts.TabPosition(pos))
		b := tabBookButtons(tb)
		b0, b1, page := b[0].GetWidget().Rect, b[1].GetWidget().Rect, tb.FlipBook().GetWidget().Rect
		switch pos {
		case widget.TabPositionTop:
			is.True(b0.Min.Y == 0 && b1.Min.Y == 0 && b1.Min.X >= b0.Max.X) // a row at the top
			is.Equal(page, img.Rect(0, b0.Max.Y+5, 300, 200))
		case widget.TabPositionBottom:
			is.True(b0.Max.Y == 200 && b1.Max.Y == 200 && b1.Min.X >= b0.Max.X) // a row at the bottom
			is.Equal(page, img.Rect(0, 0, 300, b0.Min.Y-5))
		case widget.TabPositionLeft:
			is.True(b0.Min.X == 0 && b1.Min.Y >= b0.Max.Y) // a column on the left
			is.Equal(b0.Dx(), b1.Dx())                     // as wide as the widest
			is.Equal(page, img.Rect(b0.Max.X+5, 0, 300, 200))
		case widget.TabPositionRight:
			is.True(b0.Max.X == 300 && b1.Min.Y >= b0.Max.Y) // a column on the right
			is.Equal(b0.Dx(), b1.Dx())
			is.Equal(page, img.Rect(0, 0, b0.Min.X-5, 200))
		}
	}
}

// A tab book asks for room for its largest page and its buttons, beside the
// pages or above them, ContentSpacing apart.
func TestTabBook_PreferredSizeByPosition(t *testing.T) {
	is := is.New(t)

	for _, pos := range []widget.TabPosition{widget.TabPositionTop, widget.TabPositionLeft} {
		tb := newPlacedTabBook(t, widget.TabBookOpts.TabPosition(pos))
		bw, bh := tb.BtnContainer().PreferredSize()
		w, h := tb.PreferredSize()
		if pos == widget.TabPositionTop {
			is.Equal([]int{w, h}, []int{max(100, bw), bh + 5 + 120})
		} else {
			is.Equal([]int{w, h}, []int{bw + 5 + 100, max(120, bh)})
		}
	}
}

// A tab book set to a tab before its first frame shows it from the first
// frame, telling it once; a theme switch keeps the tab, its buttons and the
// focus on one, tells nothing, and gives the buttons the new theme's look.
func TestTabBook_SetBeforeTheFirstFrameAndThemeSwitch(t *testing.T) {
	is := is.New(t)
	tab1 := widget.NewTabBookTab(widget.TabBookTabOpts.Label("Tab 1"))
	tab2 := widget.NewTabBookTab(widget.TabBookTabOpts.Label("Tab 2"))
	var told []*widget.TabBookTab
	tb := widget.NewTabBook(widget.TabBookOpts.Tabs(tab1, tab2),
		widget.TabBookOpts.TabSelectedHandler(func(a *widget.TabBookTabSelectedEventArgs) { told = append(told, a.Tab) }))
	tb.SetTab(tab2)
	ui, drv := column(t, tb)
	is.Equal(tb.Tab(), tab2)
	is.Equal(told, []*widget.TabBookTab{tab2})

	b := tb.GetTabButton(tab2)
	b.Focus(true)
	light := themes.GetBasicLightTheme()
	ui.PrimaryTheme = light
	drv.Frames(2)
	is.Equal(tb.Tab(), tab2)
	is.True(tb.GetTabButton(tab2) == b) // the same button
	is.True(b.IsFocused())
	is.Equal(len(told), 1)
	is.True(b.ComputedParams().Image.Idle == light.TabbookTheme.TabButton.Image.Idle) // in the new look
}

// A tab book's strip, its tabs wider than it, shows the tab shown first.
func TestTabBook_StripShowsTheFirstTab(t *testing.T) {
	is := is.New(t)
	tabs := make([]*widget.TabBookTab, 8)
	for i := range tabs {
		tabs[i] = widget.NewTabBookTab(widget.TabBookTabOpts.Label("Tab " + strconv.Itoa(i+1)))
	}
	tb := widget.NewTabBook(widget.TabBookOpts.Tabs(tabs...), widget.TabBookOpts.InitialTab(tabs[7]), widget.TabBookOpts.ContainerOpts(
		widget.ContainerOpts.WidgetOpts(widget.Opts.LayoutData(widget.RowLayoutData{Stretch: true, MaxWidth: 300}))))
	_, drv := column(t, tb)
	drv.Frames(2)
	is.True(tb.GetTabButton(tabs[7]).GetWidget().Rect.In(tb.TabView().ViewRect())) // scrolled into view
}

// A tab's button shows its tab disabled as the tab book draws: the tab book
// joining the interface after the update, or a handler disabling the tab.
func TestTabBook_DisabledTabDrawnSo(t *testing.T) {
	is := is.New(t)
	tabs := make([]*widget.TabBookTab, 3)
	for i := range tabs {
		tabs[i] = widget.NewTabBookTab(widget.TabBookTabOpts.Label(strconv.Itoa(i)), widget.TabBookTabOpts.ContainerOpts(newTabContainerOpts()...))
	}
	tabs[2].Disabled = true
	tb := widget.NewTabBook(widget.TabBookOpts.Tabs(tabs...))
	ui, _ := column(t)
	_, change := changer(t, ui)
	change(func() { ui.Container.AddChild(tb) })
	is.True(tb.TabToButton()[tabs[2]].GetWidget().Disabled)
	change(func() { tabs[1].Disabled = true })
	is.True(tb.TabToButton()[tabs[1]].GetWidget().Disabled)
}
