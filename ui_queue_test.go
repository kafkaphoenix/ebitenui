package ebitenui_test

import (
	"image"
	"testing"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/matryer/is"
)

// buttonOf returns the button of a UI buttonUI made.
func buttonOf(ui *ebitenui.UI) *widget.Button {
	b, _ := ui.Container.Children()[0].(*widget.Button)
	return b
}

// Each UI handles the events of its own widgets: the game's click on a
// button in one is handled by that UI's update, not the other's.
func TestTwoUIs_EachItsEvents(t *testing.T) {
	is := is.New(t)
	a, aClicks := buttonUI(image.Rect(0, 0, 200, 100))
	b, bClicks := buttonUI(image.Rect(0, 0, 200, 100))
	a.Update()
	b.Update()
	buttonOf(b).Click()
	a.Update()
	is.Equal([]int{*aClicks, *bClicks}, []int{0, 0}) // the other UI's
	b.Update()
	is.Equal([]int{*aClicks, *bClicks}, []int{0, 1})
}

// A widget never in a UI keeps what it fires until its tree joins one,
// under its container, as a window or as its container, whose update
// handles it, once: no other UI's update does.
func TestUI_AWidgetNeverInAUIFiresIntoTheUIItJoins(t *testing.T) {
	for name, join := range map[string]func(top widget.Containerer) *ebitenui.UI{
		"under its container": func(top widget.Containerer) *ebitenui.UI {
			ui, _ := buttonUI(image.Rect(0, 0, 10, 10))
			ui.Update()
			ui.Container.AddChild(top)
			return ui
		},
		"as a window": func(top widget.Containerer) *ebitenui.UI {
			ui, _ := buttonUI(image.Rect(0, 0, 10, 10))
			ui.Update()
			ui.AddWindow(widget.NewWindow(widget.WindowOpts.Contents(top)))
			return ui
		},
		"as its container": func(top widget.Containerer) *ebitenui.UI { return &ebitenui.UI{Container: top} },
	} {
		t.Run(name, func(t *testing.T) {
			is := is.New(t)
			other, _ := buttonUI(image.Rect(0, 0, 10, 10))
			away, clicks := buttonUI(image.Rect(0, 0, 10, 10)) // never updated: its container in no UI
			buttonOf(away).Click()
			other.Update()
			is.Equal(*clicks, 0)

			ui := join(away.Container)
			other.Update()
			is.Equal(*clicks, 0) // another UI's
			ui.Update()
			ui.Update()
			is.Equal(*clicks, 1)
		})
	}
}

// A widget taken out of a tree never in a UI fires into a queue of its
// own, which goes with it: the UI it joins handles what it fired since,
// and what it fired before once the tree joins.
func TestUI_AWidgetTakenOutOfATreeInNoUIKeepsWhatItFires(t *testing.T) {
	is := is.New(t)
	ui, _ := buttonUI(image.Rect(0, 0, 10, 10))
	ui.Update()
	away, clicks := buttonUI(image.Rect(0, 0, 10, 10)) // never updated: its container in no UI
	b := buttonOf(away)
	b.Click() // its tree's
	away.Container.RemoveChild(b)
	b.Click() // its own
	ui.Container.AddChild(b)
	ui.Update()
	is.Equal(*clicks, 1)
	ui.Container.AddChild(away.Container)
	ui.Update()
	is.Equal(*clicks, 2)
}

// A widget taken out of its UI fires into it still: the UI's next update
// handles the game's click on it, once, and nothing again once it is back.
func TestUI_AWidgetTakenOutFiresIntoItsUI(t *testing.T) {
	is := is.New(t)
	ui, clicks := buttonUI(image.Rect(0, 0, 10, 10))
	ui.Update()
	b := buttonOf(ui)
	ui.Container.RemoveChild(b)
	b.Click()
	ui.Update()
	is.Equal(*clicks, 1)
	ui.Container.AddChild(b)
	ui.Update()
	is.Equal(*clicks, 1)
}
