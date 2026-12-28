package widget_test

import (
	img "image"
	"testing"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/themes"
	"github.com/ebitenui/ebitenui/uitest"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/matryer/is"
)

// clickedWindow returns a window at r filled by a button that adds name to
// clicks as it is clicked; its contents take what the options give them.
func clickedWindow(clicks *[]string, name string, r img.Rectangle, contents []widget.Opt, opts ...widget.WindowOpt) *widget.Window {
	b := widget.NewButton(widget.ButtonOpts.ClickedHandler(func(*widget.ButtonClickedEventArgs) { *clicks = append(*clicks, name) }),
		widget.ButtonOpts.WidgetOpts(widget.Opts.LayoutData(widget.AnchorLayoutData{StretchHorizontal: true, StretchVertical: true})))
	c := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewAnchorLayout()), widget.ContainerOpts.WidgetOpts(contents...))
	c.AddChild(b)
	return widget.NewWindow(append(opts, widget.WindowOpts.Contents(c), widget.WindowOpts.Location(r))...)
}

// A click raises a window over the others of its draw layer, under the
// container or over it, never over a window of a higher one; with the
// window's DisableRelayering or the UI's, not at all.
func TestWindow_ClickRaisesItInItsDrawLayer(t *testing.T) {
	under := widget.WindowOpts.DrawLayer(-1)
	for _, c := range []struct {
		name  string
		a, b  []widget.WindowOpt
		uiOff bool   // the UI's DisableWindowRelayering
		top   string // the window over the other once a is clicked
	}{
		{name: "one layer", top: "a"},
		{name: "under the container", a: []widget.WindowOpt{under}, b: []widget.WindowOpt{under}, top: "a"},
		{name: "a layer under", b: []widget.WindowOpt{widget.WindowOpts.DrawLayer(1)}, top: "b"},
		{name: "relayering off", a: []widget.WindowOpt{widget.WindowOpts.DisableRelayering(true)}, top: "b"},
		{name: "the UI's relayering off", uiOff: true, top: "b"},
	} {
		t.Run(c.name, func(t *testing.T) {
			is := is.New(t)
			var clicks []string
			ui := &ebitenui.UI{Container: widget.NewContainer(), PrimaryTheme: themes.GetBasicDarkTheme(), DisableWindowRelayering: c.uiOff}
			drv := uitest.New(t, 640, 480, ui.Update, ui.Draw)
			ui.AddWindow(clickedWindow(&clicks, "a", img.Rect(0, 0, 200, 200), nil, c.a...))
			ui.AddWindow(clickedWindow(&clicks, "b", img.Rect(100, 100, 300, 300), nil, c.b...))
			drv.Frames(1)
			drv.Click(img.Pt(50, 50))
			drv.Click(img.Pt(150, 150)) // on both
			is.Equal(clicks, []string{"a", c.top})
		})
	}
}

// A click that closes a window opened before the one it is on, as a click
// out of a popup does, reaches that window, which it raises: the windows
// after the one closing still update.
func TestWindow_AClickClosingAWindowUnderStillLands(t *testing.T) {
	is := is.New(t)
	var clicks []string
	ui := &ebitenui.UI{Container: widget.NewContainer(), PrimaryTheme: themes.GetBasicDarkTheme()}
	drv := uitest.New(t, 640, 480, ui.Update, ui.Draw)
	popup := clickedWindow(&clicks, "popup", img.Rect(0, 0, 100, 100), nil, widget.WindowOpts.CloseMode(widget.WindowCloseClickOut))
	ui.AddWindow(popup)
	ui.AddWindow(clickedWindow(&clicks, "a", img.Rect(200, 200, 400, 400), nil))
	ui.AddWindow(clickedWindow(&clicks, "b", img.Rect(300, 300, 500, 500), nil))
	drv.Frames(1)
	drv.Click(img.Pt(250, 250)) // on a alone
	is.True(!ui.IsWindowOpen(popup))
	is.Equal(clicks, []string{"a"})
	drv.Click(img.Pt(350, 350)) // on both: a, raised
	is.Equal(clicks, []string{"a", "a"})
}

// A window closed earlier in an update takes none of its input, as an
// ephemeral window closing with the window before it: a click out of a
// popup that closes them both reaches neither.
func TestWindow_ClosedInTheUpdateTakesNoClick(t *testing.T) {
	is := is.New(t)
	var clicks []string
	ui := &ebitenui.UI{Container: widget.NewContainer(), PrimaryTheme: themes.GetBasicDarkTheme()}
	drv := uitest.New(t, 640, 480, ui.Update, ui.Draw)
	popup := clickedWindow(&clicks, "popup", img.Rect(0, 0, 100, 100), nil, widget.WindowOpts.CloseMode(widget.WindowCloseClickOut))
	ui.AddWindow(popup)
	tip := clickedWindow(&clicks, "tip", img.Rect(200, 200, 300, 300), nil)
	tip.Ephemeral = true
	ui.AddWindowQuietly(tip, false)
	drv.Frames(1)
	drv.Click(img.Pt(250, 250)) // on the tip, out of the popup
	is.True(!ui.IsWindowOpen(popup) && !ui.IsWindowOpen(tip))
	is.Equal(clicks, nil)
}

// A hidden window, modal, plain or drawn under the container, keeps no
// input from what is under it: a click reaches a button there, the pointer
// a text.
func TestWindow_HiddenTakesNoInput(t *testing.T) {
	for name, opt := range map[string]widget.WindowOpt{
		"modal": widget.WindowOpts.Modal(), "plain": widget.WindowOpts.DrawLayer(0), "under": widget.WindowOpts.DrawLayer(-1),
	} {
		t.Run(name, func(t *testing.T) {
			is := is.New(t)
			var clicks []string
			b := widget.NewButton(widget.ButtonOpts.ClickedHandler(func(*widget.ButtonClickedEventArgs) { clicks = append(clicks, "button") }),
				widget.ButtonOpts.WidgetOpts(widget.Opts.MinSize(100, 40)))
			entered := 0
			txt := widget.NewText(widget.TextOpts.TextLabel("text"),
				widget.TextOpts.WidgetOpts(widget.Opts.CursorEnterHandler(func(*widget.CursorEnterEventArgs) { entered++ })))
			ui, drv := column(t, b, txt)
			w := clickedWindow(&clicks, "window", img.Rect(0, 0, 300, 300), nil, opt)
			ui.AddWindow(w)
			drv.Frames(1)
			w.GetContainer().GetWidget().SetVisibility(widget.VisibilityHide)
			drv.Frames(1)
			drv.Click(center(b.GetWidget().Rect))
			drv.Cursor = center(txt.GetWidget().Rect)
			drv.Frames(2)
			is.Equal(clicks, []string{"button"})
			is.Equal(entered, 1)
		})
	}
}

// A window drawn under the container (a DrawLayer below 0) takes what the
// container's widgets drawn over it leave: a click on a button or a link
// of the container's over it reaches that, not the window; one on a text
// off its link, or beside them, the window. A drop goes alike, to a target
// of the container's drawing a box over the window.
func TestWindow_UnderTheContainer(t *testing.T) {
	is := is.New(t)
	var clicks, dropped []string
	button := widget.NewButton(widget.ButtonOpts.ClickedHandler(func(*widget.ButtonClickedEventArgs) { clicks = append(clicks, "button") }),
		widget.ButtonOpts.WidgetOpts(widget.Opts.MinSize(100, 40)))
	link := widget.NewText(widget.TextOpts.ProcessBBCode(true), widget.TextOpts.TextLabel("[link=a]go[/link] on and on"),
		widget.TextOpts.LinkClickedHandler(func(*widget.LinkEventArgs) { clicks = append(clicks, "link") }))
	box := widget.NewContainer(widget.ContainerOpts.BackgroundImage(newNineSliceEmpty()),
		widget.ContainerOpts.WidgetOpts(append(takesDrops(&dropped, "box"), widget.Opts.MinSize(100, 40))...))
	ui, drv := column(t, button, link, box)
	ui.AddWindow(clickedWindow(&clicks, "window", img.Rect(0, 0, 300, 300), takesDrops(&dropped, "window"), widget.WindowOpts.DrawLayer(-1)))
	dnd := widget.NewDragAndDrop(widget.DragAndDropOpts.ContentsCreator(&textDrag{}))
	source := widget.NewContainer(widget.ContainerOpts.WidgetOpts(widget.Opts.MinSize(100, 40), widget.Opts.EnableDragAndDrop(dnd)))
	ui.AddWindow(widget.NewWindow(widget.WindowOpts.Contents(source), widget.WindowOpts.Location(img.Rect(400, 400, 500, 440))))
	drv.Frames(1)

	r := link.GetWidget().Rect
	for _, p := range []img.Point{center(button.GetWidget().Rect), img.Pt(r.Min.X+3, center(r).Y), img.Pt(r.Max.X-3, center(r).Y), img.Pt(200, 20)} {
		drv.Click(p)
	}
	is.Equal(clicks, []string{"button", "link", "window", "window"})
	for _, p := range []img.Point{center(box.GetWidget().Rect), img.Pt(200, 250)} {
		drv.Cursor, drv.Mouse[0] = img.Pt(450, 420), true
		drv.Frames(1)
		drv.Cursor = p
		drv.Frames(3)
		drv.Mouse[0] = false
		drv.Frames(2)
	}
	is.Equal(dropped, []string{"box", "window"})

	button.GetWidget().SetVisibility(widget.VisibilityHide) // the window shows there now
	drv.Frames(1)
	drv.Click(center(button.GetWidget().Rect))
	is.Equal(clicks[len(clicks)-1], "window")
}

// ownHolder is a holder of a game's own, made of no container: it holds
// held and counts how often it is asked for it.
type ownHolder struct {
	*simpleWidget
	held  widget.PreferredSizeLocateableWidget
	asked int
}

func (h *ownHolder) Children() []widget.PreferredSizeLocateableWidget {
	h.asked++
	return []widget.PreferredSizeLocateableWidget{h.held}
}

// Whether the container is over a window drawn under it is worked out once
// a frame at the pointer, not for each widget asking.
func TestWindow_UnderTheContainerWorkedOutOnce(t *testing.T) {
	is := is.New(t)
	root := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout()))
	holder := &ownHolder{simpleWidget: newSimpleWidget(10, 10, nil), held: newSimpleWidget(10, 10, nil)}
	root.AddChild(holder)
	for range 20 {
		root.AddChild(widget.NewButton(widget.ButtonOpts.WidgetOpts(widget.Opts.MinSize(20, 8))))
	}
	ui := &ebitenui.UI{Container: root, PrimaryTheme: themes.GetBasicDarkTheme()}
	drv := uitest.New(t, 640, 480, ui.Update, ui.Draw)
	var clicks []string
	ui.AddWindow(clickedWindow(&clicks, "window", img.Rect(0, 0, 600, 470), nil, widget.WindowOpts.DrawLayer(-1)))
	drv.Cursor = img.Pt(500, 460) // on the window, off every button
	drv.Frames(2)
	holder.asked = 0
	drv.Frames(10)
	is.Equal(holder.asked, 10)
}
