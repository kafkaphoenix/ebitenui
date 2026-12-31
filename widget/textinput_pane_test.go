package widget_test

import (
	"image"
	"image/color"
	"testing"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/uitest"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/matryer/is"
	"golang.org/x/image/font/basicfont"
)

// paneInput puts a focused multiline input of a 7 by 13 pixel monospace
// face holding s at 0,0 to w,h in a UI, and draws two frames: line n lies
// at y = 13n.
func paneInput(t *testing.T, s string, w, h int) (*widget.TextInput, *uitest.Driver) {
	t.Helper()
	ti, ui := paneInputUI(s, w, h)
	drv := uitest.New(t, 200, 200, ui.Update, ui.Draw)
	drv.Frames(1)
	ti.Focus(true)
	drv.Frames(1)
	return ti, drv
}

// paneInputUI returns paneInput's input and its UI, no frame drawn yet.
func paneInputUI(s string, w, h int) (*widget.TextInput, *ebitenui.UI) {
	face := text.Face(text.NewGoXFace(basicfont.Face7x13))
	ti := widget.NewTextInput(widget.TextInputOpts.Face(&face), widget.TextInputOpts.Multiline(true),
		widget.TextInputOpts.Color(&widget.TextInputColor{Idle: color.White, Disabled: color.White, Caret: color.White}))
	ti.SetText(s)
	root := widget.NewContainer() // no layout: the input stays where it is put
	root.AddChild(ti)
	ti.SetLocation(image.Rect(0, 0, w, h))
	return ti, &ebitenui.UI{Container: root}
}

// A multiline input scrolls in a scroll pane: its scrollbar shows while
// its lines overflow it, taking its room only then; the wheel scrolls the
// text, the caret staying where it is, and moving the caret scrolls to it.
func TestTextInput_MultilineScrollsInAPane(t *testing.T) {
	is := is.New(t)
	ti, drv := paneInput(t, "1\n2", 100, 26) // two lines: they fit
	bar := ti.Pane().VerticalScrollbar().GetWidget()
	is.True(!bar.IsVisible())
	is.Equal(ti.Pane().View().ViewRect().Dx(), 100) // the bar's room the text's

	ti.SetText("1\n2\n3\n4\nabcdefghijklmn") // 98 pixels: wider than the view beside the bar
	ti.SetCursorPosition(22)
	drv.Frames(1) // in the frame they overflow
	is.True(bar.IsVisible() && !bar.Rect.Empty())
	is.Equal(ti.WrappedLines()[4:], []string{"abcdefghijkl", "mn"})
	is.Equal(ti.CaretRect().Min.Y, 13) // the last line, at the bottom
	is.Equal(ti.Pane().VerticalScrollbar().Current, 6*13-26)
	ti.SetText("1\n2\n3\n4\n5")
	ti.SetCursorPosition(9)
	drv.Frames(1)

	drv.Cursor = image.Pt(20, 10)
	drv.Wheel(0, 3) // up
	drv.Frames(1)
	is.Equal(ti.CursorPosition(), 9)   // the caret where it was
	is.True(ti.CaretRect().Min.Y > 13) // scrolled out of view, below it
	scrolled := ti.CaretRect().Min.Y
	ti.Validate() // as on a change of theme: scrolled as it was
	drv.Frames(1)
	is.Equal(ti.CaretRect().Min.Y, scrolled)
	ti.SetCursorPosition(8) // moved
	drv.Frames(1)
	is.Equal(ti.CaretRect().Min.Y, 13) // in view again
}

// Lines set between the update and the draw, as by a handler, show their
// scrollbar in that draw, wrapped beside it and scrolled to the caret.
func TestTextInput_MultilineSetBeforeTheDraw(t *testing.T) {
	is := is.New(t)
	ti, ui := paneInputUI("1\n2", 100, 26)
	drv, change := changer(t, ui)
	drv.Frames(1)
	ti.Focus(true)
	drv.Frames(3) // idle: the UI has nothing left to lay out
	change(func() {
		ti.SetText("abcdefghijklmn\n2\n3\n4\n5") // the first line too wide beside the bar
		ti.SetCursorPosition(19)                 // before the 4
	})
	is.True(ti.Pane().VerticalScrollbar().GetWidget().IsVisible())
	is.Equal(ti.WrappedLines(), []string{"abcdefghijkl", "mn", "2", "3", "4", "5"})
	is.Equal(ti.CaretRect().Min.Y, 13) // its line at the view's bottom
}

// A press on a multiline input's scrollbar scrolls; it moves no caret and
// selects nothing.
func TestTextInput_MultilineScrollbarPress(t *testing.T) {
	is := is.New(t)
	ti, drv := paneInput(t, "1\n2\n3\n4\n5\n6\n7\n8", 100, 26)
	ti.SetCursorPosition(0)
	drv.Frames(1)
	view := ti.Pane().View()
	r := ti.Pane().VerticalScrollbar().GetWidget().Rect
	is.True(!r.Empty())
	drv.Cursor = image.Pt((r.Min.X+r.Max.X)/2, r.Max.Y-2) // on the track, under the handle
	for _, down := range []bool{true, false} {
		drv.Mouse[ebiten.MouseButtonLeft] = down
		drv.Frames(1)
	}
	is.True(view.ScrollTop > 0) // a page down
	is.Equal(ti.CursorPosition(), 0)
	is.Equal(ti.SelectedText(), "")
}

// A click on a multiline input's lines, scrolled, puts the caret on the
// line shown there.
func TestTextInput_MultilineClickScrolled(t *testing.T) {
	is := is.New(t)
	ti, drv := paneInput(t, "1\n2\n3\n4\n5", 100, 26) // the caret at the end: lines 4 and 5 shown
	drv.Cursor = image.Pt(3, 5)                       // on the first shown, 4
	for _, down := range []bool{true, false} {
		drv.Mouse[ebiten.MouseButtonLeft] = down
		drv.Frames(1)
	}
	is.Equal(ti.CursorPosition(), 6)
}
