package widget_test

import (
	"image"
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

// newMaskedScroll returns a scroll container over a tall content, 50 by 50.
func newMaskedScroll() *widget.ScrollContainer {
	return newScrollIn(widget.NewContainer(widget.ContainerOpts.WidgetOpts(widget.Opts.MinSize(50, 200))))
}

// newScrollIn returns a scroll container over content whose mask, half
// see-through, it draws through its images (an opaque color's needs none).
func newScrollIn(content widget.PreferredSizeLocateableWidget) *widget.ScrollContainer {
	return widget.NewScrollContainer(
		widget.ScrollContainerOpts.Content(content),
		widget.ScrollContainerOpts.Image(&widget.ScrollContainerImage{
			Idle: eimage.NewNineSliceColor(color.Transparent),
			Mask: eimage.NewNineSliceColor(color.NRGBA{255, 255, 255, 128}),
		}),
		widget.ScrollContainerOpts.WidgetOpts(widget.Opts.MinSize(50, 50)),
	)
}

// newBufferUI returns a UI in the dark theme over a row of children, and a
// frame of it: an update and a draw. The input starts over for it.
func newBufferUI(t *testing.T, children ...widget.PreferredSizeLocateableWidget) (*ebitenui.UI, *widget.Container, func()) {
	t.Helper()
	uitest.Use(t)
	root := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout()))
	root.AddChild(children...)
	ui := &ebitenui.UI{Container: root, PrimaryTheme: themes.GetBasicDarkTheme()}
	screen := ebiten.NewImage(1000, 300)
	return ui, root, func() {
		ui.Update()
		ui.Draw(screen)
	}
}

// A scroll container drawn keeps the images it draws its content into, and
// gives them back as it stops showing: hidden, its parent hidden, removed
// from its container, or in a window, its contents or its title bar, or a
// container gone from its UI. Shown and drawn again, it makes them anew.
func TestBuffers_GivenBackWhenNotShown(t *testing.T) {
	is := is.New(t)

	sc := newMaskedScroll()
	pane := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout()))
	pane.AddChild(sc)
	ui, root, frame := newBufferUI(t, pane)
	frame()
	is.True(sc.RenderBuffer().Allocated())

	sc.GetWidget().SetVisibility(widget.VisibilityHide)
	is.True(!sc.RenderBuffer().Allocated()) // at once, not a frame later
	sc.GetWidget().SetVisibility(widget.VisibilityShow)
	frame()
	is.True(sc.RenderBuffer().Allocated())

	pane.GetWidget().SetVisibility(widget.VisibilityNone) // as a window's section shown another
	is.True(!sc.RenderBuffer().Allocated())
	pane.GetWidget().SetVisibility(widget.VisibilityShow)
	frame()
	root.RemoveChild(pane)
	is.True(!sc.RenderBuffer().Allocated())

	inner := newMaskedScroll()
	outer := newScrollIn(inner)
	root.AddChild(outer)
	frame()
	is.True(inner.RenderBuffer().Allocated())
	outer.GetWidget().SetVisibility(widget.VisibilityNone) // what it scrolls too
	is.True(!outer.RenderBuffer().Allocated() && !inner.RenderBuffer().Allocated())

	holding := func(sc *widget.ScrollContainer) *widget.Container {
		c := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout()))
		c.AddChild(sc)
		return c
	}
	inWindow, inTitle := newMaskedScroll(), newMaskedScroll()
	window := widget.NewWindow(widget.WindowOpts.Contents(holding(inWindow)), widget.WindowOpts.TitleBar(holding(inTitle), 60),
		widget.WindowOpts.Location(image.Rect(0, 0, 200, 200)))
	ui.AddWindow(window)
	frame()
	is.True(inWindow.RenderBuffer().Allocated() && inTitle.RenderBuffer().Allocated())
	window.Close()
	frame() // the UI removes it as it updates
	is.True(!inWindow.RenderBuffer().Allocated() && !inTitle.RenderBuffer().Allocated())

	before := newMaskedScroll()
	ui.Container = holding(before)
	frame()
	is.True(before.RenderBuffer().Allocated())
	ui.Container = widget.NewContainer()
	frame()
	is.True(!before.RenderBuffer().Allocated())

	moved := newMaskedScroll()
	held := holding(moved)
	ui.Container = held
	frame()
	_, inAnother, frameAnother := newBufferUI(t)
	ui.Container = widget.NewContainer()
	inAnother.AddChild(held)
	frameAnother() // it shows there before its first UI lets it go
	frame()
	is.True(moved.RenderBuffer().Allocated())
}

// A scroll container whose theme's mask turns to an opaque color gives
// back the images it drew through: it clips from then on.
func TestBuffers_GivenBackForAnOpaqueMask(t *testing.T) {
	is := is.New(t)
	sc := widget.NewScrollContainer(widget.ScrollContainerOpts.Content(widget.NewContainer(widget.ContainerOpts.WidgetOpts(widget.Opts.MinSize(50, 200)))),
		widget.ScrollContainerOpts.WidgetOpts(widget.Opts.MinSize(50, 50))) // its theme's lists' look
	themed := func(mask color.Color) *widget.Theme {
		th := themes.GetBasicDarkTheme()
		th.ListTheme.ScrollContainerImage = &widget.ScrollContainerImage{Idle: eimage.NewNineSliceColor(color.Transparent), Mask: eimage.NewNineSliceColor(mask)}
		return th
	}
	ui, _, frame := newBufferUI(t, sc)
	ui.PrimaryTheme = themed(color.NRGBA{255, 255, 255, 128})
	frame()
	is.True(sc.RenderBuffer().Allocated())
	ui.PrimaryTheme = themed(color.White)
	frame()
	is.True(!sc.RenderBuffer().Allocated())
}

// The widgets holding scroll containers pass it on: a list, a text area, a
// table, a tab book's tab, a flip book's page and a carousel's page, each
// hidden. A text input holds no images: a single-line one draws its text
// clipped, a multiline one's pane clips through its opaque mask.
func TestBuffers_HoldersPassItOn(t *testing.T) {
	is := is.New(t)

	face := loadFont(t)
	list := widget.NewList(widget.ListOpts.Entries([]any{"a", "b"}), widget.ListOpts.EntryLabelFunc(label),
		widget.ListOpts.ContainerOpts(widget.ContainerOpts.WidgetOpts(widget.Opts.MinSize(80, 60))))
	area := widget.NewTextArea(widget.TextAreaOpts.Text("a log"), widget.TextAreaOpts.ContainerOpts(widget.ContainerOpts.WidgetOpts(widget.Opts.MinSize(80, 60))))
	table := widget.NewTable(widget.TableOpts.Columns(widget.TableColumn{Header: "N", Text: label}),
		widget.TableOpts.Rows([]any{"a", "b"}), widget.TableOpts.Face(face), widget.TableOpts.WidgetOpts(widget.Opts.MinSize(80, 60)))
	lines := widget.NewTextInput(widget.TextInputOpts.Multiline(true), widget.TextInputOpts.WidgetOpts(widget.Opts.MinSize(80, 60)))
	inTab, inPage, inSlide := newMaskedScroll(), newMaskedScroll(), newMaskedScroll()
	tab := widget.NewTabBookTab(widget.TabBookTabOpts.Label("Tab"),
		widget.TabBookTabOpts.ContainerOpts(widget.ContainerOpts.Layout(widget.NewRowLayout())))
	tab.AddChild(inTab)
	book := widget.NewTabBook(widget.TabBookOpts.Tabs(tab))
	flip := widget.NewFlipBook()
	carousel := widget.NewCarousel(widget.CarouselOpts.Pages(inSlide), widget.CarouselOpts.WidgetOpts(widget.Opts.MinSize(80, 80)))
	_, _, frame := newBufferUI(t, list, area, table, lines, book, flip, carousel)
	flip.SetPage(inPage)
	frame()
	frame()

	for _, h := range []struct {
		name   string
		holder widget.HasWidget
		buffer *eimage.MaskedRenderBuffer
	}{
		{"list", list, list.ScrollContainer().RenderBuffer()},
		{"text area", area, area.ScrollContainer().RenderBuffer()},
		{"table", table, table.List().ScrollContainer().RenderBuffer()},
		{"tab book", book, inTab.RenderBuffer()},
		{"flip book", flip, inPage.RenderBuffer()},
		{"carousel", carousel, inSlide.RenderBuffer()},
	} {
		if !h.buffer.Allocated() {
			t.Fatalf("%s: drawn, it holds no images", h.name)
		}
		h.holder.GetWidget().SetVisibility(widget.VisibilityNone)
		is.Equal([]any{h.name, h.buffer.Allocated()}, []any{h.name, false})
	}
	is.True(!lines.Pane().View().RenderBuffer().Allocated()) // drawn, clipped
}

// The widgets holding the game's widgets pass it on: a button's content, a
// combo button's content open and its button's, a select or list combo
// button's open content, a list's entry widgets and rows, a toast's and a
// notice's content, each hidden.
func TestBuffers_HoldersOfOtherWidgetsPassItOn(t *testing.T) {
	is := is.New(t)

	in := make([]*widget.ScrollContainer, 9)
	for i := range in {
		in[i] = newMaskedScroll()
	}
	button := widget.NewButton(widget.ButtonOpts.Content(in[0]))
	labeled := widget.ComboButtonOpts.ButtonOpts(widget.ButtonOpts.TextLabel("open"))
	combo := widget.NewComboButton(labeled, widget.ComboButtonOpts.Content(in[1]))
	comboButton := widget.NewComboButton(widget.ComboButtonOpts.ButtonOpts(widget.ButtonOpts.Content(in[2])), widget.ComboButtonOpts.Content(widget.NewContainer()))
	selectCombo := widget.NewSelectComboButton(widget.SelectComboButtonOpts.ComboButtonOpts(labeled, widget.ComboButtonOpts.Content(in[3])),
		widget.SelectComboButtonOpts.EntryLabelFunc(label))
	listCombo := widget.NewListComboButton(widget.ListComboButtonOpts.Entries([]any{"a"}), widget.ListComboButtonOpts.EntryLabelFunc(label, label),
		widget.ListComboButtonOpts.EntryWidgetFunc(func(any) widget.PreferredSizeLocateableWidget { return in[4] }))
	size := widget.ListOpts.ContainerOpts(widget.ContainerOpts.WidgetOpts(widget.Opts.MinSize(80, 60)))
	entries := widget.NewList(widget.ListOpts.Entries([]any{"a"}), size,
		widget.ListOpts.EntryWidgetFunc(func(any) widget.PreferredSizeLocateableWidget { return in[5] }))
	made := 0
	rows := widget.NewList(widget.ListOpts.Entries([]any{"a"}), size, widget.ListOpts.EntryRows(func() widget.PreferredSizeLocateableWidget {
		made++
		if made == 1 {
			return in[6]
		}
		return newMaskedScroll()
	}, func(widget.PreferredSizeLocateableWidget, any) {}))
	toast := widget.NewToast()
	notices := widget.NewNotifications()
	_, _, frame := newBufferUI(t, button, combo, comboButton, selectCombo, listCombo, entries, rows, toast, notices)
	combo.SetContentVisible(true)
	selectCombo.SetContentVisible(true)
	listCombo.SetContentVisible(true)
	toast.ShowContent(in[7])
	notices.Push(in[8])
	frame()
	frame()

	for i, h := range []struct {
		name   string
		holder widget.HasWidget
	}{
		{"button", button}, {"combo button", combo}, {"combo button's button", comboButton}, {"select combo button", selectCombo},
		{"list combo button", listCombo}, {"list entry", entries}, {"list row", rows}, {"toast", toast}, {"notifications", notices},
	} {
		if !in[i].RenderBuffer().Allocated() {
			t.Fatalf("%s: drawn, it holds no images", h.name)
		}
		h.holder.GetWidget().SetVisibility(widget.VisibilityNone)
		is.Equal([]any{h.name, in[i].RenderBuffer().Allocated()}, []any{h.name, false})
	}
}
