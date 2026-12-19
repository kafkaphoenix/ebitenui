package widget_test

import (
	img "image"
	"image/color"
	"testing"

	"github.com/ebitenui/ebitenui"
	eimage "github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/themes"
	"github.com/ebitenui/ebitenui/uitest"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/matryer/is"
)

// arrowsList returns a list with arrows of n entries whose widgets are 30
// and 50 pixels tall in turn, unpadded, in the dark theme's UI with the
// key focus, laid out 200 by 140 and drawn three frames, with opts.
func arrowsList(t *testing.T, n int, opts ...widget.ListOpt) (*widget.List, *ebitenui.UI, *uitest.Driver) {
	t.Helper()
	return themedArrowsList(t, themes.GetBasicDarkTheme(), n, opts...)
}

// themedArrowsList returns arrowsList's list in theme's UI.
func themedArrowsList(t *testing.T, theme *widget.Theme, n int, opts ...widget.ListOpt) (*widget.List, *ebitenui.UI, *uitest.Driver) {
	t.Helper()
	entries := make([]any, n)
	for i := range entries {
		entries[i] = i
	}
	l := widget.NewList(append([]widget.ListOpt{
		widget.ListOpts.Entries(entries),
		widget.ListOpts.EntryWidgetFunc(func(e any) widget.PreferredSizeLocateableWidget {
			return newSimpleWidget(100, 30+20*(entryOf[int](e)%2), nil)
		}),
		widget.ListOpts.EntryTextPadding(&widget.Insets{}),
		widget.ListOpts.Arrows(),
	}, opts...)...)
	root := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewGridLayout(widget.GridLayoutOpts.Columns(1),
		widget.GridLayoutOpts.Stretch([]bool{true}, []bool{true}), widget.GridLayoutOpts.Padding(&widget.Insets{Right: 440, Bottom: 340}))))
	root.AddChild(l)
	ui := &ebitenui.UI{Container: root, PrimaryTheme: theme, KeyFocus: true}
	drv := uitest.New(t, 640, 480, ui.Update, ui.Draw)
	drv.Frames(3)
	return l, ui, drv
}

// top returns the entry at the top of the list's view and the pixels the
// view is scrolled down.
func top(l *widget.List) (entry, at int) {
	v := l.ScrollContainer()
	at = v.ViewRect().Min.Y - v.ContentRect().Min.Y
	return l.Rows().EntryAt(v.ViewRect().Min.Y), at
}

// With arrows, a list whose entries overflow it shows an arrow above its
// view and one under it, no vertical scrollbar; one whose entries fit
// shows neither, its view's pane taking their room, and either turns to
// the other as entries come and go.
func TestList_ArrowsWhileTheEntriesOverflow(t *testing.T) {
	is := is.New(t)
	l, _, drv := arrowsList(t, 10)
	up, down := l.ArrowButtons()[0].GetWidget(), l.ArrowButtons()[1].GetWidget()
	view := l.ScrollContainer().ViewRect()
	is.True(up.IsVisible() && down.IsVisible())
	is.True(l.VSlider() == nil || !l.VSlider().GetWidget().IsVisible())
	is.True(up.Rect.Max.Y <= view.Min.Y && down.Rect.Min.Y >= view.Max.Y) // above and under
	is.Equal(up.Rect.Dy(), 20)                                            // the default height

	few, _, fewDrv := arrowsList(t, 2) // 80 pixels in 140
	a := few.ArrowButtons()
	for range 3 { // hidden for good, not turning on and off
		fewDrv.Frames(1)
		is.True(!a[0].GetWidget().IsVisible() && !a[1].GetWidget().IsVisible())
	}
	is.Equal(few.Pane().GetWidget().Rect, few.GetWidget().Rect)

	few.SetEntries(l.Entries())
	fewDrv.Frames(2)
	is.True(a[0].GetWidget().IsVisible() && a[1].GetWidget().IsVisible())
	is.Equal(few.ScrollContainer().ViewRect(), view)
	l.SetEntries([]any{0, 1})
	drv.Frames(1) // laid out as it draws: the next update hides them
	for range 3 {
		drv.Frames(1)
		is.True(!up.IsVisible() && !down.IsVisible())
	}
	is.Equal(l.Pane().GetWidget().Rect, l.GetWidget().Rect)
}

// The arrows step through the entries one at a time, rows of their own
// heights: down brings the next entry to the view's top, up the one
// before, or the entry the view cuts; each is faded at its end.
func TestList_ArrowsStepAnEntry(t *testing.T) {
	is := is.New(t)
	l, ui, drv := arrowsList(t, 10) // 400 pixels of rows
	up, down := l.ArrowButtons()[0], l.ArrowButtons()[1]
	is.True(up.GetWidget().Disabled && !down.GetWidget().Disabled) // at the top
	press := func(b *widget.Button) {
		clickUpdating(ui, drv, center(b.GetWidget().Rect))
		drv.Frames(1)
	}
	for i, want := range [][2]int{{1, 30}, {2, 80}, {3, 110}} {
		press(down)
		e, at := top(l)
		is.Equal([]any{i, e, at}, []any{i, want[0], want[1]})
	}
	press(up)
	e, at := top(l)
	is.Equal([2]int{e, at}, [2]int{2, 80})

	v := l.ScrollContainer()
	l.SetScrollTop(95 / float64(v.ContentRect().Dy()-v.ViewRect().Dy())) // the wheel left the view inside entry 2
	drv.Frames(1)
	press(up)
	e, at = top(l)
	is.Equal([2]int{e, at}, [2]int{2, 80}) // the cut entry's top, not the one before

	l.SetScrollTop(79.7 / float64(v.ContentRect().Dy()-v.ViewRect().Dy())) // drawn at entry 2's top, rounded
	drv.Frames(1)
	press(down)
	e, at = top(l)
	is.Equal([2]int{e, at}, [2]int{3, 110}) // from entry 2, as shown

	for range 12 {
		press(down)
	}
	is.Equal(l.ScrollContainer().ScrollTop, 1.0) // as far as it goes
	is.True(down.GetWidget().Disabled && !up.GetWidget().Disabled)
}

// The arrows look as the options say over the theme, with icons of the
// game's in place of the arrows drawn.
func TestList_ArrowsLook(t *testing.T) {
	is := is.New(t)
	red := eimage.NewNineSliceColor(color.NRGBA{R: 255, A: 255})
	icon := &widget.GraphicImage{Idle: ebiten.NewImage(6, 6)}
	l, _, _ := arrowsList(t, 10, widget.ListOpts.ArrowImage(&widget.ButtonImage{Idle: red}), widget.ListOpts.ArrowHeight(30),
		widget.ListOpts.ArrowGraphics(icon, nil))
	up, down := l.ArrowButtons()[0], l.ArrowButtons()[1]
	is.Equal(up.GetWidget().Rect.Dy(), 30)
	is.True(up.ComputedParams().Image.Idle == red)
	hover := up.ComputedParams().Image.Hover
	is.True(hover != nil && hover != red) // the theme's
	is.True(up.ComputedParams().GraphicImage.Idle == icon.Idle)
	drawn := down.ComputedParams().GraphicImage
	is.Equal(drawn.Idle.Bounds().Size(), img.Pt(45, 15)) // half as tall as the button, three times that wide
	is.True(drawn.Disabled != nil)                       // faded at its end

	theme := themes.GetBasicDarkTheme()
	up2, down2 := &widget.GraphicImage{Idle: ebiten.NewImage(5, 5)}, &widget.GraphicImage{Idle: ebiten.NewImage(7, 7)}
	theme.ListTheme.UpGraphic, theme.ListTheme.DownGraphic = up2, down2
	themed, _, _ := themedArrowsList(t, theme, 10)
	is.True(themed.ArrowButtons()[0].ComputedParams().GraphicImage.Idle == up2.Idle) // the theme's icons
	is.True(themed.ArrowButtons()[1].ComputedParams().GraphicImage.Idle == down2.Idle)
}

// A theme with no arrow look gives the arrows its scrollbar's handle, its
// Pressed left out its Hover, its Disabled left out for the button to
// fade, and its entries' text color.
func TestList_ArrowsLookOfAThemeWithout(t *testing.T) {
	is := is.New(t)
	theme := themes.GetBasicDarkTheme()
	theme.ListTheme.ArrowImage, theme.ListTheme.ArrowColor = nil, nil
	handle := theme.ListTheme.Slider.HandleImage
	handle.Pressed, handle.Disabled = nil, nil
	entries := *theme.ListTheme.EntryColor
	entries.Unselected = color.NRGBA{10, 200, 30, 255}
	theme.ListTheme.EntryColor = &entries
	l, _, _ := themedArrowsList(t, theme, 10)
	p := l.ComputedParams()
	is.True(handle.Hover != nil)
	is.True(p.ArrowImage.Idle == handle.Idle && p.ArrowImage.Hover == handle.Hover)
	is.True(p.ArrowImage.Pressed == handle.Hover)
	is.True(p.ArrowImage.Disabled == nil)
	is.Equal(p.ArrowColor, entries.Unselected)
	is.True(l.ArrowButtons()[0].ComputedParams().Image.Idle == handle.Idle)
}

// The arrows take no focus: Tab goes from the list to the widget after it,
// and a press on an arrow leaves the focus on the list.
func TestList_ArrowsTakeNoFocus(t *testing.T) {
	is := is.New(t)
	entries := make([]any, 20)
	for i := range entries {
		entries[i] = i
	}
	l := widget.NewList(widget.ListOpts.Entries(entries), widget.ListOpts.EntryLabelFunc(func(any) string { return "e" }),
		widget.ListOpts.Arrows(),
		widget.ListOpts.ContainerOpts(widget.ContainerOpts.WidgetOpts(widget.Opts.LayoutData(widget.RowLayoutData{MaxHeight: 140}))))
	after := widget.NewButton(widget.ButtonOpts.TextLabel("after"))
	ui, drv := column(t, l, after)
	drv.Frames(2)
	ui.SetFocusedWidget(l)
	drv.Key(ebiten.KeyTab)
	is.True(after.IsFocused())

	ui.SetFocusedWidget(l)
	before := l.ScrollContainer().ScrollTop
	clickUpdating(ui, drv, center(l.ArrowButtons()[1].GetWidget().Rect))
	drv.Frames(1)
	is.True(l.ScrollContainer().ScrollTop > before) // stepped
	is.True(l.IsFocused())
}

// Down from a last entry taller than the view, at its top, scrolls to the
// end, showing the rest of it.
func TestList_ArrowsStepToTheEnd(t *testing.T) {
	is := is.New(t)
	l, ui, drv := arrowsList(t, 3, widget.ListOpts.EntryWidgetFunc(func(e any) widget.PreferredSizeLocateableWidget {
		return newSimpleWidget(100, []int{30, 50, 200}[entryOf[int](e)], nil)
	}))
	down := l.ArrowButtons()[1]
	for _, want := range []int{30, 80} {
		clickUpdating(ui, drv, center(down.GetWidget().Rect))
		drv.Frames(1)
		_, at := top(l)
		is.Equal(at, want)
	}
	clickUpdating(ui, drv, center(down.GetWidget().Rect))
	drv.Frames(1)
	is.Equal(l.ScrollContainer().ScrollTop, 1.0)
	is.True(down.GetWidget().Disabled)
}

// A change of theme draws the arrows again in its color, and keeps them.
func TestList_ArrowsFollowTheTheme(t *testing.T) {
	is := is.New(t)
	l, ui, drv := arrowsList(t, 10)
	dark := l.ArrowButtons()[1].ComputedParams().GraphicImage.Idle
	ui.PrimaryTheme = themes.GetBasicLightTheme()
	drv.Frames(2)
	light := l.ArrowButtons()[1].ComputedParams().GraphicImage.Idle
	is.True(light != dark)
	is.True(l.ArrowButtons()[1].GetWidget().IsVisible())
	is.Equal(l.ComputedParams().ArrowColor, themes.GetBasicLightTheme().ListTheme.ArrowColor)
}
