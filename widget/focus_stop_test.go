package widget_test

import (
	"testing"

	"github.com/ebitenui/ebitenui/internal/widgetcatalog"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/matryer/is"
)

// stopsOf returns the focus stops made holds: itself, if it takes the
// focus, and those it hands out, as a color picker's field and swatches.
func stopsOf(made any) []widget.Focuser {
	var stops []widget.Focuser
	if f, ok := made.(widget.Focuser); ok {
		stops = append(stops, f)
	}
	if h, ok := made.(interface{ GetFocusers() []widget.Focuser }); ok {
		stops = append(stops, h.GetFocusers()...)
	}
	return stops
}

// A link set on any focus stop (AddFocus) moves the focus there from it the
// way it was set, ahead of the order and the screen, and GetFocus returns
// it; a way with none set returns nil.
func TestFocusLinks_MoveTheFocus(t *testing.T) {
	for _, e := range widgetcatalog.Entries() {
		built := e.Make()
		if built.Shown == nil { // a window
			continue
		}
		t.Run(e.String(), func(t *testing.T) {
			there := smallButton("there")
			ui, _ := column(t, built.Shown, there)
			for _, stop := range stopsOf(built.Made) {
				is := is.New(t)
				stop.AddFocus(widget.FocusEast, there)
				is.Equal(stop.GetFocus(widget.FocusEast), widget.Focuser(there))
				is.Equal(stop.GetFocus(widget.FocusWest), nil)
				ui.SetFocusedWidget(stop)
				ui.ChangeFocus(widget.FocusEast)
				is.Equal(ui.GetFocusedWidget(), widget.Focuser(there)) // the link, from the stop
			}
		})
	}
}
