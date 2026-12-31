package widget_test

import (
	img "image"
	"testing"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/internal/widgetcatalog"
	"github.com/ebitenui/ebitenui/themes"
	"github.com/ebitenui/ebitenui/uitest"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/matryer/is"
)

// onUI reports whether the pointer at p counts as on ui after two frames,
// as TakesPointerAt says too of ui's container or of the windows given.
func onUI(t *testing.T, ui *ebitenui.UI, drv *uitest.Driver, p img.Point, windows ...*widget.Window) bool {
	t.Helper()
	drv.Cursor = p
	drv.Frames(2)
	took := widget.TakesPointerAt(ui.Container, p.X, p.Y)
	for _, w := range windows {
		took = took || widget.TakesPointerAt(w.GetContainer(), p.X, p.Y)
	}
	if took != ui.Hovered() {
		t.Errorf("at %v TakesPointerAt says %v, the UI's hover %v", p, took, ui.Hovered())
	}
	return ui.Hovered()
}

// A container's background counts the pointer on it as on the UI wherever
// the background comes from: its own, its theme's for a panel or a tab,
// one set later; set to nil, a panel takes its theme's again, a plain
// container draws none and lets the pointer through. TrackHover(false)
// given lets it through over a background.
func TestHover_BackgroundsTakeThePointer(t *testing.T) {
	is := is.New(t)
	sized := widget.ContainerOpts.WidgetOpts(widget.Opts.MinSize(60, 40))
	panel := widget.NewPanel(sized)
	plain := widget.NewContainer(sized)
	through := widget.NewContainer(sized, widget.ContainerOpts.BackgroundImage(newNineSliceEmpty()),
		widget.ContainerOpts.WidgetOpts(widget.Opts.TrackHover(false)))
	tab := widget.NewTabBookTab(widget.TabBookTabOpts.Label("t"), widget.TabBookTabOpts.ContainerOpts(sized))
	book := widget.NewTabBook(widget.TabBookOpts.Tabs(tab))
	ui, drv := column(t, panel, plain, through, book)
	theme := ui.PrimaryTheme

	is.Equal(panel.ComputedParams().BackgroundImage, theme.PanelTheme.BackgroundImage)
	is.True(onUI(t, ui, drv, center(panel.GetWidget().Rect)))
	is.True(!onUI(t, ui, drv, center(plain.GetWidget().Rect)))
	is.True(!onUI(t, ui, drv, center(through.GetWidget().Rect))) // turned off
	is.Equal(tab.ComputedParams().BackgroundImage, theme.TabTheme.BackgroundImage)
	is.True(onUI(t, ui, drv, center(tab.GetWidget().Rect)))

	own := newNineSliceEmpty()
	plain.SetBackgroundImage(own)
	is.True(onUI(t, ui, drv, center(plain.GetWidget().Rect)))
	plain.SetBackgroundImage(nil)
	is.True(plain.ComputedParams().BackgroundImage == nil)
	is.True(!onUI(t, ui, drv, center(plain.GetWidget().Rect)))
	panel.SetBackgroundImage(own)
	is.Equal(panel.ComputedParams().BackgroundImage, own)
	panel.SetBackgroundImage(nil)
	is.Equal(panel.ComputedParams().BackgroundImage, theme.PanelTheme.BackgroundImage) // its theme's again
}

// A text or a label with links counts the pointer as on the UI on a link,
// which takes the click, and lets it through elsewhere, or anywhere with
// TrackHover(false) given.
func TestHover_TextLinksTakeThePointer(t *testing.T) {
	is := is.New(t)
	const label = "[link=a]go[/link] on and on"
	linked := func(opts ...widget.TextOpt) *widget.Text {
		return widget.NewText(append(opts, widget.TextOpts.ProcessBBCode(true), widget.TextOpts.TextLabel(label))...)
	}
	txt, off := linked(), linked(widget.TextOpts.WidgetOpts(widget.Opts.TrackHover(false)))
	lbl := widget.NewLabel(widget.LabelOpts.LabelText(label), widget.LabelOpts.TextOpts(widget.TextOpts.ProcessBBCode(true)))
	ui, drv := column(t, txt, off, lbl)
	for _, w := range []widget.HasWidget{txt, lbl} {
		r := w.GetWidget().Rect
		is.True(onUI(t, ui, drv, img.Pt(r.Min.X+3, center(r).Y)))  // on "go"
		is.True(!onUI(t, ui, drv, img.Pt(r.Max.X-3, center(r).Y))) // on "on"
	}
	r := off.GetWidget().Rect
	is.True(!onUI(t, ui, drv, img.Pt(r.Min.X+3, center(r).Y)))
}

// A holder of a game's own takes the pointer where what it holds does.
func TestTakesPointerAt_InAGamesHolder(t *testing.T) {
	is := is.New(t)
	b := widget.NewButton()
	b.SetLocation(img.Rect(10, 10, 50, 30))
	holder := &ownHolder{simpleWidget: newSimpleWidget(100, 100, nil), held: b}
	is.True(widget.TakesPointerAt(holder, 20, 20))
	is.True(!widget.TakesPointerAt(holder, 80, 80))
}

// Hidden, or in a hidden holder, a widget takes no pointer.
func TestTakesPointerAt_Hidden(t *testing.T) {
	is := is.New(t)
	b := widget.NewButton(widget.ButtonOpts.WidgetOpts(widget.Opts.MinSize(60, 40)))
	holder := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewAnchorLayout()))
	holder.AddChild(b)
	ui, drv := column(t, holder)
	p := center(b.GetWidget().Rect)
	is.True(onUI(t, ui, drv, p))
	is.True(widget.TakesPointerAt(b, p.X, p.Y))
	holder.GetWidget().SetVisibility(widget.VisibilityHide)
	is.True(!onUI(t, ui, drv, p))
	is.True(!widget.TakesPointerAt(b, p.X, p.Y))
}

// In a theme without a tab look, a tab draws no background.
func TestHover_TabWithoutATabLook(t *testing.T) {
	tab := widget.NewTabBookTab(widget.TabBookTabOpts.Label("t"))
	tab.GetWidget().SetTheme(&widget.Theme{})
	tab.Validate()
	if b := tab.ComputedParams().BackgroundImage; b != nil {
		t.Errorf("background %v, want none", b)
	}
}

// A drag starts on a widget with drag and drop: the pointer on it counts
// as on the UI, unless TrackHover(false) is given.
func TestHover_DragSourcesTakeThePointer(t *testing.T) {
	is := is.New(t)
	source := func(opts ...widget.Opt) *widget.Container {
		d := widget.NewDragAndDrop(widget.DragAndDropOpts.ContentsCreator(widgetcatalog.DragContents(widgetcatalog.Column(widgetcatalog.Line("d")))))
		return widget.NewContainer(widget.ContainerOpts.WidgetOpts(append(opts, widget.Opts.MinSize(60, 40),
			widget.Opts.EnableDragAndDrop(d))...))
	}
	on, off := source(), source(widget.Opts.TrackHover(false))
	root := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout()))
	root.AddChild(on, off)
	ui := &ebitenui.UI{Container: root, PrimaryTheme: themes.GetBasicDarkTheme()}
	drv := uitest.New(t, 640, 480, ui.Update, ui.Draw)
	is.True(onUI(t, ui, drv, center(on.GetWidget().Rect)))
	is.True(!onUI(t, ui, drv, center(off.GetWidget().Rect)))
}
