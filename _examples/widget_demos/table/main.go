// Two tables in the theme's look. At the left, bodies of the solar system:
// a search bar filters them by name, a click on a header sorts by its
// column and again the other way, Shift and a click adds a column to the
// sort, and dragging a header's edge resizes its column; the masses are in
// scientific notation, as the game formats them. Under it, the body chosen
// or the one a double click travels to, and the row the keys are on
// (FocusedRow). At the right, a leaderboard: a rank column, sorted by
// score, the player's row highlighted, which it opens on and Find me
// scrolls back to (ScrollToRow). With the keys or a gamepad, Tab or the
// D-pad reaches a table, Enter or A chooses the row they are on and again
// travels to it, and Up from its first row reaches its header: Left and
// Right choose a column, Enter or A sorts by it, Shift+Enter or X adds it
// to the sort, Ctrl+Left and Ctrl+Right or the shoulders resize it, Down
// goes back to the rows.
package main

import (
	"cmp"
	"log"
	"strconv"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/_examples/internal/look"
	eimage "github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/themes"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
)

func main() {
	theme := themes.GetBasicDarkTheme()

	type body struct {
		name   string
		kind   string
		mass   float64 // kg
		radius float64 // km
	}
	const planet, moon, dwarf = "planet", "moon", "dwarf planet" // the bodies' kinds
	bodies := []any{
		&body{"Mercury", planet, 3.30e23, 2440}, &body{"Venus", planet, 4.87e24, 6052},
		&body{"Earth", planet, 5.97e24, 6371}, &body{"Moon", moon, 7.35e22, 1737},
		&body{"Mars", planet, 6.42e23, 3390}, &body{"Phobos", moon, 1.07e16, 11},
		&body{"Ceres", dwarf, 9.38e20, 470}, &body{"Jupiter", planet, 1.90e27, 69911},
		&body{"Io", moon, 8.93e22, 1822}, &body{"Europa", moon, 4.80e22, 1561},
		&body{"Ganymede", moon, 1.48e23, 2634}, &body{"Callisto", moon, 1.08e23, 2410},
		&body{"Saturn", planet, 5.68e26, 58232}, &body{"Titan", moon, 1.35e23, 2575},
		&body{"Uranus", planet, 8.68e25, 25362}, &body{"Neptune", planet, 1.02e26, 24622},
		&body{"Triton", moon, 2.14e22, 1353}, &body{"Pluto", dwarf, 1.30e22, 1188},
	}
	b := func(r any) *body { return r.(*body) }
	status := widget.NewText(widget.TextOpts.TextLabel("No body chosen"))
	bodyTable := widget.NewTable(
		widget.TableOpts.Columns(
			widget.TableColumn{Header: "Name", Text: func(r any) string { return b(r).name },
				Compare: func(x, y any) int { return cmp.Compare(b(x).name, b(y).name) }, Width: 110},
			widget.TableColumn{Header: "Kind", Text: func(r any) string { return b(r).kind },
				Compare: func(x, y any) int { return cmp.Compare(b(x).kind, b(y).kind) }, Width: 110},
			widget.TableColumn{Header: "Mass (kg)", Text: func(r any) string { return strconv.FormatFloat(b(r).mass, 'e', 2, 64) },
				Compare: func(x, y any) int { return cmp.Compare(b(x).mass, b(y).mass) }, Width: 120, Align: widget.TextPositionEnd},
			widget.TableColumn{Header: "Radius (km)", Text: func(r any) string { return strconv.FormatFloat(b(r).radius, 'f', 0, 64) },
				Compare: func(x, y any) int { return cmp.Compare(b(x).radius, b(y).radius) }, Width: 130, Align: widget.TextPositionEnd},
		),
		widget.TableOpts.Rows(bodies),
		widget.TableOpts.SortBy(widget.TableSort{Column: 2, Descending: true}),
		widget.TableOpts.RowSelectedHandler(func(args *widget.TableRowEventArgs) {
			if args.Row == nil {
				status.SetLabel("No body chosen")
				return
			}
			status.SetLabel(b(args.Row).name + " chosen")
		}),
		widget.TableOpts.RowActivatedHandler(func(args *widget.TableRowEventArgs) {
			status.SetLabel("Traveling to " + b(args.Row).name)
		}),
		// No taller than 300 pixels, its rows scrolling, so the window shows it.
		widget.TableOpts.WidgetOpts(widget.Opts.MinSize(490, 300), widget.Opts.LayoutData(widget.RowLayoutData{MaxHeight: 300})),
	)
	// Its toggles, "Aa" and ".*", have the search match the case or read it
	// as a regular expression, such as "^[A-M]" or "us$".
	search := widget.NewSearchBar(
		widget.SearchBarOpts.TextInputOpts(widget.TextInputOpts.Placeholder("Search bodies")),
		widget.SearchBarOpts.MatchCaseToggle(),
		widget.SearchBarOpts.RegexToggle(),
		widget.SearchBarOpts.ChangedHandler(func(a *widget.SearchBarChangedEventArgs) {
			bodyTable.SetFilter(func(r any) bool { return a.Matches(b(r).name) })
		}),
		widget.SearchBarOpts.WidgetOpts(widget.Opts.MinSize(490, 32)),
	)

	type score struct {
		name   string
		points int
	}
	you := &score{"You", 7450}
	scores := []any{&score{"Ada", 9120}, you, &score{"Grace", 8800}, &score{"Linus", 6100}, &score{"Hedy", 7990}}
	for i := 1; i <= 25; i++ {
		scores = append(scores, &score{"Pilot " + strconv.Itoa(i), 9500 - 150*i})
	}
	s := func(r any) *score { return r.(*score) }
	board := widget.NewTable(
		widget.TableOpts.RankColumn("#"),
		widget.TableOpts.Columns(
			widget.TableColumn{Header: "Player", Text: func(r any) string { return s(r).name }, Width: 110},
			widget.TableColumn{Header: "Score", Text: func(r any) string { return strconv.Itoa(s(r).points) },
				Compare: func(x, y any) int { return cmp.Compare(s(x).points, s(y).points) }, Width: 90, Align: widget.TextPositionEnd},
		),
		widget.TableOpts.Rows(scores),
		widget.TableOpts.SortBy(widget.TableSort{Column: 1, Descending: true}),
		widget.TableOpts.Highlight(func(r any) bool { return r == you }),
		widget.TableOpts.WidgetOpts(widget.Opts.MinSize(260, 300), widget.Opts.LayoutData(widget.RowLayoutData{MaxHeight: 300})),
	)
	board.ScrollToRow(you) // laid out, it opens on the player's row
	findMe := widget.NewButton(widget.ButtonOpts.TextLabel("Find me"),
		widget.ButtonOpts.ClickedHandler(func(*widget.ButtonClickedEventArgs) { board.ScrollToRow(you) }))
	right := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout(
		widget.RowLayoutOpts.Direction(widget.DirectionVertical), widget.RowLayoutOpts.Spacing(8))))
	right.AddChild(board, findMe)

	left := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout(
		widget.RowLayoutOpts.Direction(widget.DirectionVertical), widget.RowLayoutOpts.Spacing(8))))
	keysOn := widget.NewText(widget.TextOpts.TextLabel(""))
	statusRow := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout(widget.RowLayoutOpts.Spacing(30))))
	statusRow.AddChild(status, keysOn)
	left.AddChild(search, bodyTable, statusRow)
	// The row the keys are on, its label set as it changes.
	var on any
	showKeys := func() {
		if r := bodyTable.FocusedRow(); r != on {
			on = r
			keysOn.SetLabel("")
			if r != nil {
				keysOn.SetLabel("Keys on " + b(r).name)
			}
		}
	}
	root := widget.NewContainer(
		widget.ContainerOpts.BackgroundImage(eimage.NewNineSliceColor(look.Backdrop)),
		widget.ContainerOpts.Layout(widget.NewRowLayout(
			widget.RowLayoutOpts.Padding(widget.NewInsetsSimple(20)), widget.RowLayoutOpts.Spacing(20))))
	root.AddChild(left, right)

	ui := &ebitenui.UI{KeyFocus: true, GamepadFocus: true, ManageCursor: true, Container: root, PrimaryTheme: theme}
	ebiten.SetWindowSize(850, 430)
	ebiten.SetWindowTitle("Ebiten UI - Table")
	if err := ebiten.RunGame(&game{ui: ui, showKeys: showKeys}); err != nil {
		log.Println(err)
	}
}

type game struct {
	ui       *ebitenui.UI
	showKeys func() // shows the row the bodies' keys are on
}

func (g *game) Update() error {
	g.ui.Update()
	g.showKeys()
	return nil
}

func (g *game) Draw(screen *ebiten.Image) { g.ui.Draw(screen) }

func (g *game) Layout(w, h int) (int, int) { return w, h }
