package widget_test

import (
	"fmt"
	"image"
	"image/color"
	"strings"
	"testing"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/event"
	"github.com/ebitenui/ebitenui/themes"
	"github.com/ebitenui/ebitenui/uitest"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/matryer/is"
)

// linkTold is a link event a test was told of: the link's id and where it
// was off the text's corner.
type linkTold struct {
	id     string
	offset image.Point
}

// linkText makes a text of label processing BBCode that keeps the link
// clicks it is told of in told.
func linkText(t *testing.T, label string, told *[]linkTold, opts ...widget.TextOpt) *widget.Text {
	t.Helper()
	return widget.NewText(append([]widget.TextOpt{widget.TextOpts.Text(label, loadFont(t), color.White),
		widget.TextOpts.ProcessBBCode(true), widget.TextOpts.LinkClickedHandler(func(a *widget.LinkEventArgs) {
			*told = append(*told, linkTold{a.ID, image.Pt(a.OffsetX, a.OffsetY)})
		})}, opts...)...)
}

// focusedLink returns the id of the link holding ui's focus, "" for none.
func focusedLink(ui *ebitenui.UI) string { return widget.LinkOf(ui.GetFocusedWidget()) }

// A text's links take the focus from the keys and a gamepad, one after the
// other as they show, each where its text is; Press, or a gamepad's
// Activate, follows the link focused as a click on it does, once however
// long it is held, telling of the link's top left corner off the text's.
func TestText_LinksTakeTheFocus(t *testing.T) {
	for _, c := range []struct {
		device       string
		next, follow func(drv *uitest.Driver)
	}{
		{"keys", func(drv *uitest.Driver) { drv.Key(ebiten.KeyTab) }, func(drv *uitest.Driver) { drv.HoldKey(ebiten.KeyEnter, 3) }},
		{"gamepad", func(drv *uitest.Driver) { drv.Button(ebiten.StandardGamepadButtonLeftRight) },
			func(drv *uitest.Driver) { drv.Button(ebiten.StandardGamepadButtonRightBottom) }},
	} {
		t.Run(c.device, func(t *testing.T) {
			is := is.New(t)
			var told []linkTold
			txt := linkText(t, "[link=a]one[/link] and [link=b]two[/link]", &told)
			ui, drv := placed(t, txt, image.Rect(10, 10, 310, 60))
			ui.GamepadFocus = true

			c.next(drv)
			is.Equal(focusedLink(ui), "a")
			c.next(drv)
			is.Equal(focusedLink(ui), "b")
			face := *loadFont(t)
			one, _ := text.Measure("one", face, 0)
			and, _ := text.Measure(" and ", face, 0)
			corner := ui.GetFocusedWidget().GetWidget().Rect.Min.Sub(txt.GetWidget().Rect.Min)
			is.Equal(corner, image.Pt(int(one+and), 0)) // where "two" is
			c.follow(drv)
			is.Equal(told, []linkTold{{"b", corner}})
		})
	}
}

// The links that take the focus are those a text shows, in the order they
// show, each once however many pieces it takes, as its label now has
// them; none in a text that doesn't process BBCode or whose tab order is
// below 0.
func TestText_LinkStops(t *testing.T) {
	for name, c := range map[string]struct {
		label, relabel string // relabel, if any, set after a frame
		opts           []widget.TextOpt
		want           []string
	}{
		"in order":        {"[link=a]one[/link] [link=b]two[/link]", "", nil, []string{"a", "b"}},
		"one id twice":    {"[link=a]one[/link] [link=a]two[/link]", "", nil, []string{"a", "a"}},
		"empty":           {"[link=a][/link] [link=b]two[/link]", "", nil, []string{"b"}},
		"nested":          {"[link=a][link=b]in[/link] out[/link]", "", nil, []string{"b", "a"}},
		"wrapped":         {"[link=a]one two three four[/link]", "", []widget.TextOpt{widget.TextOpts.MaxWidth(60)}, []string{"a"}},
		"relabeled":       {"[link=a]one[/link]", "[link=b]two[/link] [link=c]three[/link]", nil, []string{"b", "c"}},
		"not processed":   {"[link=a]one[/link]", "", []widget.TextOpt{widget.TextOpts.ProcessBBCode(false), widget.TextOpts.StripBBCode(true)}, nil},
		"tab order below": {"[link=a]one[/link]", "", []widget.TextOpt{widget.TextOpts.TabOrder(-1)}, nil},
	} {
		t.Run(name, func(t *testing.T) {
			is := is.New(t)
			txt := linkText(t, c.label, new([]linkTold), c.opts...)
			_, drv := column(t, txt)
			txt.GetFocusers()
			if c.relabel != "" {
				txt.Label = c.relabel
				drv.Frames(1)
			}
			var ids []string
			for _, f := range txt.GetFocusers() {
				ids = append(ids, widget.LinkOf(f))
			}
			is.Equal(ids, c.want)
		})
	}
}

// A text gives its links before it joins a UI, as it is made, in the face
// it was given; with none yet, it has none to give.
func TestText_LinkStopsBeforeAUI(t *testing.T) {
	is := is.New(t)
	faced := linkText(t, "[link=a]one[/link]", new([]linkTold))
	is.Equal(len(faced.GetFocusers()), 1)
	faceless := widget.NewText(widget.TextOpts.TextLabel("[link=a]one[/link]"), widget.TextOpts.ProcessBBCode(true))
	is.Equal(len(faceless.GetFocusers()), 0)
}

// A link holding the focus moves with its text: its label, its place, its
// width as it is centered, and a marquee's scroll.
func TestText_FocusedLinkMovesWithItsText(t *testing.T) {
	so, _ := text.Measure("so ", *themes.GetBasicDarkTheme().DefaultFace, 0)
	for _, c := range []struct {
		name  string
		opts  []widget.TextOpt
		move  func(txt *widget.Text, drv *uitest.Driver)
		moved func(txt *widget.Text) image.Point
	}{
		{"relabeled", nil, func(txt *widget.Text, _ *uitest.Driver) { txt.Label = "so " + txt.Label },
			func(*widget.Text) image.Point { return image.Pt(int(so), 0) }},
		{"moved", nil, func(txt *widget.Text, _ *uitest.Driver) { txt.SetLocation(image.Rect(40, 30, 340, 80)) },
			func(*widget.Text) image.Point { return image.Pt(30, 20) }},
		{"widened, centered", []widget.TextOpt{widget.TextOpts.Position(widget.TextPositionCenter, widget.TextPositionStart)},
			func(txt *widget.Text, _ *uitest.Driver) { txt.SetLocation(image.Rect(10, 10, 410, 60)) },
			func(*widget.Text) image.Point { return image.Pt(50, 0) }},
		{"a marquee", []widget.TextOpt{widget.TextOpts.Overflow(widget.TextOverflowMarquee)},
			func(txt *widget.Text, drv *uitest.Driver) {
				txt.Label += strings.Repeat(" far", 40)
				drv.Frames(120)
			},
			func(txt *widget.Text) image.Point { return image.Pt(-int(txt.MarqueeOffset()), 0) }},
	} {
		t.Run(c.name, func(t *testing.T) {
			is := is.New(t)
			txt := widget.NewText(append([]widget.TextOpt{widget.TextOpts.TextLabel("[link=a]one[/link]"), widget.TextOpts.ProcessBBCode(true)},
				c.opts...)...)
			ui, drv := placed(t, txt, image.Rect(10, 10, 310, 60))
			ui.SetFocusedWidget(txt.GetFocusers()[0])
			at := ui.GetFocusedWidget().GetWidget().Rect.Min
			c.move(txt, drv)
			drv.Frames(1)
			is.Equal(focusedLink(ui), "a")
			is.Equal(ui.GetFocusedWidget().GetWidget().Rect.Min.Sub(at), c.moved(txt))
		})
	}
}

// A link that goes from the label takes the focus with it: the link
// holding the focus as the label loses it, or one a game focuses after,
// which neither draws nor follows anything meanwhile, nor as Enter goes
// down with it going.
func TestText_FocusGoesWithItsLink(t *testing.T) {
	for _, c := range []struct {
		name  string
		after func(ui *ebitenui.UI, drv *uitest.Driver, gone widget.Focuser)
	}{
		{"focused as it goes", func(*ebitenui.UI, *uitest.Driver, widget.Focuser) {}},
		{"focused after", func(ui *ebitenui.UI, _ *uitest.Driver, gone widget.Focuser) { ui.SetFocusedWidget(gone) }},
		{"Enter as it goes", func(_ *ebitenui.UI, drv *uitest.Driver, _ widget.Focuser) { drv.Key(ebiten.KeyEnter) }},
	} {
		t.Run(c.name, func(t *testing.T) {
			is := is.New(t)
			var told []linkTold
			txt := linkText(t, "[link=a]one[/link] and [link=b]two[/link]", &told)
			ui, drv := column(t, txt)
			gone := txt.GetFocusers()[1]
			ui.SetFocusedWidget(gone)

			txt.Label = "[link=a]one[/link]"
			if c.name != "Enter as it goes" {
				txt.GetFocusers()
			}
			c.after(ui, drv, gone)
			render(txt, t)
			ui.ActivateFocused()
			drv.Frames(1)
			is.Equal(ui.GetFocusedWidget(), nil) // gone with its link
			is.Equal(told, nil)                  // followed nothing
		})
	}
}

// A link taking or losing the focus tells the text's FocusEvent, the link
// the widget focused, only as its focus changes: the keys going round the
// text's one link tell it once.
func TestText_LinkFocusIsTold(t *testing.T) {
	for _, c := range []struct {
		name, label string
		tabs        int
		want        []string
	}{
		{"two links", "[link=a]one[/link] and [link=b]two[/link]", 3, []string{"a true", "a false", "b true", "b false", "a true"}},
		{"one link", "[link=a]one[/link]", 3, []string{"a true"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			is := is.New(t)
			txt := linkText(t, c.label, new([]linkTold))
			var told []string
			txt.GetWidget().FocusEvent.AddHandler(event.WrapHandler(func(a *widget.FocusEventArgs) {
				told = append(told, fmt.Sprint(widget.LinkOf(a.Widget), " ", a.Focused))
			}))
			_, drv := column(t, txt)
			for range c.tabs {
				drv.Key(ebiten.KeyTab)
			}
			is.Equal(told, c.want)
		})
	}
}

// A link the text's negative padding moves past its rect, within its
// parent, takes the pointer where it is drawn.
func TestText_LinkPastItsRectTakesThePointer(t *testing.T) {
	is := is.New(t)
	txt := linkText(t, "[link=a]one[/link]", new([]linkTold), widget.TextOpts.Padding(&widget.Insets{Left: -30}))
	placed(t, txt, image.Rect(50, 10, 250, 40))
	is.True(widget.TakesPointerAt(txt, 25, 20)) // left of the text's rect
}

// A text's links come in the focus order where its tab order puts them.
func TestText_LinksTakeTheirTabOrder(t *testing.T) {
	is := is.New(t)
	txt := linkText(t, "[link=a]one[/link]", new([]linkTold), widget.TextOpts.TabOrder(1))
	b := widget.NewButton(widget.ButtonOpts.TextLabel("After"))
	ui, drv := column(t, txt, b)
	drv.Key(ebiten.KeyTab)
	is.Equal(ui.GetFocusedWidget(), b) // tab order 0
	drv.Key(ebiten.KeyTab)
	is.Equal(focusedLink(ui), "a") // tab order 1
}

// A link of a text that is disabled or hidden takes no focus, not even
// for an update: the keys go on to the button after it.
func TestText_LinksOfAnInactiveTextTakeNoFocus(t *testing.T) {
	for name, set := range map[string]func(w *widget.Widget){
		"disabled": func(w *widget.Widget) { w.Disabled = true },
		"hidden":   func(w *widget.Widget) { w.SetVisibility(widget.VisibilityHide) },
	} {
		t.Run(name, func(t *testing.T) {
			is := is.New(t)
			txt := linkText(t, "[link=a]one[/link]", new([]linkTold))
			b := widget.NewButton(widget.ButtonOpts.TextLabel("After"))
			ui, drv := column(t, txt, b)
			set(txt.GetWidget())
			focused := 0
			txt.GetWidget().FocusEvent.AddHandler(func(any) { focused++ })
			drv.Key(ebiten.KeyTab)
			is.Equal(ui.GetFocusedWidget(), b)
			is.Equal(focused, 0) // no link of it took the focus
		})
	}
}

// A text that only strips BBCode has no links: the pointer over the text
// a link's tags held is not on the UI.
func TestText_StrippedLinkTakesNoPointer(t *testing.T) {
	for _, c := range []struct {
		name    string
		process bool
	}{{"processed", true}, {"stripped", false}} {
		t.Run(c.name, func(t *testing.T) {
			is := is.New(t)
			txt := linkText(t, "[link=a]one[/link]", new([]linkTold),
				widget.TextOpts.ProcessBBCode(c.process), widget.TextOpts.StripBBCode(true))
			column(t, txt)
			at := txt.GetWidget().Rect.Min.Add(image.Pt(5, 5))
			is.Equal(widget.TakesPointerAt(txt, at.X, at.Y), c.process)
		})
	}
}

// A label processing BBCode gives its links to the keys as a text does, as
// its label now has them.
func TestLabel_LinksTakeTheFocus(t *testing.T) {
	is := is.New(t)
	var told []string
	l := widget.NewLabel(widget.LabelOpts.Text("Nothing yet", loadFont(t), &widget.LabelColor{Idle: color.White}),
		widget.LabelOpts.TextOpts(widget.TextOpts.ProcessBBCode(true),
			widget.TextOpts.LinkClickedHandler(func(a *widget.LinkEventArgs) { told = append(told, a.ID) })))
	ui, drv := column(t, l)
	l.Label = "[link=a]go[/link]" // the keys find it before it draws
	drv.Key(ebiten.KeyTab)
	is.Equal(focusedLink(ui), "a")
	drv.Key(ebiten.KeyEnter)
	is.Equal(told, []string{"a"})
}

// A text area's links take the focus, the view scrolling to show each, and
// its scrollbar after them; with its tab order below 0, only the
// scrollbar does.
func TestTextArea_LinksTakeTheFocus(t *testing.T) {
	label := "[link=top]top[/link]\n" + strings.Repeat("a line\n", 12) + "[link=end]end[/link]"
	for _, c := range []struct {
		name  string
		opts  []widget.TextAreaOpt
		stops []string // the links the keys go through, "" for the scrollbar
	}{
		{"links", nil, []string{"top", "end", ""}},
		{"tab order below 0", []widget.TextAreaOpt{widget.TextAreaOpts.TabOrder(-1)}, []string{""}},
	} {
		t.Run(c.name, func(t *testing.T) {
			is := is.New(t)
			var told []string
			a := widget.NewTextArea(append([]widget.TextAreaOpt{widget.TextAreaOpts.ProcessBBCode(true), widget.TextAreaOpts.Text(label),
				widget.TextAreaOpts.LinkClickedEvent(func(a *widget.LinkEventArgs) { told = append(told, a.ID) })}, c.opts...)...)
			ui, drv := placed(t, a, image.Rect(0, 0, 200, 80))
			drv.Frames(1) // the scrollbars fitted to the text laid out
			for _, want := range c.stops {
				drv.Key(ebiten.KeyTab)
				if want == "" {
					is.Equal(ui.GetFocusedWidget(), a.VSlider())
					continue
				}
				is.Equal(focusedLink(ui), want)
				r := ui.GetFocusedWidget().GetWidget().Rect
				is.True(r.In(a.ScrollContainer().ViewRect())) // scrolled into view
				drv.Key(ebiten.KeyEnter)
				is.Equal(told[len(told)-1], want)
			}
		})
	}
}
