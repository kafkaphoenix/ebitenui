package main

import (
	"bytes"
	"fmt"
	"image/color"
	"log"
	"strings"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/themes"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"golang.org/x/image/font/gofont/goregular"
)

// Struct used as data for combobox. You could just use strings instead of a struct.
type ListEntry struct {
	id   int
	Name string
}

// Game object used by ebiten.
type game struct {
	ui   *ebitenui.UI
	list *widget.List
}

// Lists, a tab each. Editable: a list of entries with buttons that add an
// entry, remove the one selected or clear them all; with the list focused,
// W and S move through the entries, B selects one and F prints the one the
// keys are on, as the game calling the list's methods. Long: a list of a hundred thousand entries, the List
// keeping widgets only for the rows in view and binding them to the
// entries as it scrolls; dragging the rows scrolls them too, and buttons
// above select an entry far off and scroll to it. Inventory: entries shown
// as widgets of their own, the items held or all of them. Notices: a few
// notices at a time, paged one by one by the arrows, a search keeping
// those it finds. Quests: a quest log a page at a time (Pages).
func main() {
	game := game{}
	tabs := widget.NewTabBook(
		widget.TabBookOpts.Tabs(
			page("Editable", editablePage(&game)),
			page("Long", longPage()),
			page("Inventory", inventoryPage()),
			page("Notices", noticesPage()),
			page("Quests", questsPage()),
		),
		widget.TabBookOpts.ContainerOpts(widget.ContainerOpts.WidgetOpts(widget.Opts.LayoutData(widget.AnchorLayoutData{
			StretchHorizontal: true, StretchVertical: true,
		}))),
	)
	root := widget.NewContainer(
		widget.ContainerOpts.BackgroundImage(image.NewNineSliceColor(color.NRGBA{0x13, 0x1a, 0x22, 0xff})),
		widget.ContainerOpts.Layout(widget.NewAnchorLayout()),
	)
	root.AddChild(tabs)

	// construct the UI, its tabs in the theme's look
	game.ui = &ebitenui.UI{
		KeyFocus:     true,
		ManageCursor: true,
		Container:    root,
		PrimaryTheme: themes.GetBasicDarkTheme(),
	}

	// Ebiten setup
	ebiten.SetWindowSize(440, 500)
	ebiten.SetWindowTitle("Ebiten UI - List")

	// run Ebiten main loop
	err := ebiten.RunGame(&game)
	if err != nil {
		log.Println(err)
	}
}

// page is a tab labeled label showing contents, stretched over it.
func page(label string, contents *widget.Container) *widget.TabBookTab {
	tab := widget.NewTabBookTab(widget.TabBookTabOpts.Label(label),
		widget.TabBookTabOpts.ContainerOpts(widget.ContainerOpts.Layout(widget.NewAnchorLayout())))
	contents.GetWidget().LayoutData = widget.AnchorLayoutData{StretchHorizontal: true, StretchVertical: true}
	tab.AddChild(contents)
	return tab
}

// longPage is a list of a hundred thousand entries. A click selects an
// entry; with the list focused (Tab), Up and Down move through the
// entries and Enter or Space selects one. The window's title shows the
// selection. The buttons above it select an entry far off and scroll the
// list to it, as a game showing the player's last choice.
func longPage() *widget.Container {
	root := column()

	entries := make([]any, 100_000)
	for i := range entries {
		entries[i] = i
	}
	list := widget.NewList(
		widget.ListOpts.ContainerOpts(widget.ContainerOpts.WidgetOpts(
			widget.Opts.LayoutData(widget.RowLayoutData{Stretch: true, Fill: true}))),
		widget.ListOpts.Entries(entries),
		// Each row a line of its entry's label, in the theme's list look. For
		// rows of any widget, of one height and recycled as these are,
		// EntryRows makes and binds them; for widgets of their own heights,
		// EntryWidgetFunc makes each entry's (the Inventory tab).
		widget.ListOpts.EntryLabelFunc(func(e any) string { return fmt.Sprintf("Entry %d", e) }),
		// Dragging the rows, with a mouse or a finger, scrolls them too.
		widget.ListOpts.DragToScroll(),
		widget.ListOpts.EntrySelectedHandler(func(args *widget.ListEntrySelectedEventArgs) {
			ebiten.SetWindowTitle(fmt.Sprintf("Ebiten UI - List: entry %d", args.Entry))
		}),
	)
	jumps := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout(widget.RowLayoutOpts.Spacing(10))))
	for _, j := range []struct {
		label string
		i     int
	}{{"First", 0}, {"Halfway", len(entries) / 2}, {"Last", len(entries) - 1}} {
		i := j.i
		jumps.AddChild(widget.NewButton(
			widget.ButtonOpts.TextLabel(j.label),
			widget.ButtonOpts.ClickedHandler(func(*widget.ButtonClickedEventArgs) {
				list.SetSelectedEntry(entries[i])
				list.ScrollToIndex(i)
			}),
		))
	}
	root.AddChild(jumps, list)
	return root
}

// column is a page's container, its widgets one under the other.
func column() *widget.Container {
	return widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout(
		widget.RowLayoutOpts.Direction(widget.DirectionVertical),
		widget.RowLayoutOpts.Padding(widget.NewInsetsSimple(30)),
		widget.RowLayoutOpts.Spacing(10))))
}

// item is an inventory's item: its name, how many the player holds and
// its color.
type item struct {
	name  string
	count int
	color color.NRGBA
}

// inventoryPage is an inventory, each item a row of its own widgets: a
// swatch of its color, its name and its count (EntryWidgetFunc). Use one
// takes one of the item selected, its row made again (UpdateEntry); Hide
// empty shows only the items held (SetFilter).
func inventoryPage() *widget.Container {
	root := column()
	items := []any{
		&item{"Iron ore", 12, color.NRGBA{140, 140, 150, 255}},
		&item{"Ice", 0, color.NRGBA{170, 220, 255, 255}},
		&item{"Fuel cell", 3, color.NRGBA{230, 180, 60, 255}},
		&item{"Hull plate", 1, color.NRGBA{90, 120, 160, 255}},
		&item{"Seeds", 0, color.NRGBA{90, 170, 80, 255}},
		&item{"Medkit", 5, color.NRGBA{220, 70, 70, 255}},
	}
	it := func(e any) *item { return e.(*item) }
	middle := widget.Opts.LayoutData(widget.RowLayoutData{Position: widget.RowLayoutPositionCenter})
	list := widget.NewList(
		widget.ListOpts.ContainerOpts(widget.ContainerOpts.WidgetOpts(
			widget.Opts.LayoutData(widget.RowLayoutData{Stretch: true, Fill: true}))),
		widget.ListOpts.Entries(items),
		widget.ListOpts.EntryWidgetFunc(func(e any) widget.PreferredSizeLocateableWidget {
			row := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout(
				widget.RowLayoutOpts.Spacing(10), widget.RowLayoutOpts.Padding(widget.NewInsetsSimple(4)))))
			row.AddChild(
				widget.NewContainer(widget.ContainerOpts.BackgroundImage(image.NewNineSliceColor(it(e).color)),
					widget.ContainerOpts.WidgetOpts(widget.Opts.MinSize(20, 20), middle)),
				widget.NewText(widget.TextOpts.TextLabel(it(e).name), widget.TextOpts.WidgetOpts(widget.Opts.MinSize(160, 0), middle)),
				widget.NewText(widget.TextOpts.TextLabel(fmt.Sprintf("× %d", it(e).count)), widget.TextOpts.WidgetOpts(middle)),
			)
			return row
		}),
	)
	held := func(e any) bool { return it(e).count > 0 }
	hide := widget.NewCheckbox(widget.CheckboxOpts.TextLabel("Hide empty"),
		widget.CheckboxOpts.StateChangedHandler(func(args *widget.CheckboxChangedEventArgs) {
			if args.State == widget.Checked {
				list.SetFilter(held)
			} else {
				list.SetFilter(nil)
			}
		}))
	use := widget.NewButton(widget.ButtonOpts.TextLabel("Use one"),
		widget.ButtonOpts.ClickedHandler(func(*widget.ButtonClickedEventArgs) {
			e := list.SelectedEntry()
			if e == nil || it(e).count == 0 {
				return
			}
			it(e).count--
			list.UpdateEntry(e)
			if hide.State() == widget.Checked {
				list.SetFilter(held) // the item used up goes
			}
		}))
	controls := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout(widget.RowLayoutOpts.Spacing(20))))
	controls.AddChild(use, hide)
	root.AddChild(controls, list)
	return root
}

// notice is a message for the player: a title and a line or more under it.
type notice struct{ title, body string }

// noticesPage is an inbox: notices of their own heights, a few in view,
// the arrows over and under them bringing the next or the one before to
// the top, faded at the ends (Arrows). The wheel, a drag and the keys
// scroll them too; the search above keeps the notices whose words it finds
// (SetFilter), the arrows going once they all fit.
func noticesPage() *widget.Container {
	root := column()
	notices := []any{
		&notice{"Game saved", "Your progress is saved."},
		&notice{"A friend is online", "Mira joined the game. Send a message to invite them to your crew."},
		&notice{"Achievement", "First steps: you finished the tutorial."},
		&notice{"Update ready", "Restart the game to get the latest fixes."},
		&notice{"Storage almost full", "The cargo hold has room for three more crates. Sell or drop some to make room for what you find next."},
		&notice{"Daily reward", "A crate of supplies waits in your hangar."},
		&notice{"Achievement", "Explorer: you visited ten places."},
		&notice{"Event", "The race starts in an hour."},
	}
	n := func(e any) *notice { return e.(*notice) }
	list := widget.NewList(
		widget.ListOpts.ContainerOpts(widget.ContainerOpts.WidgetOpts(
			widget.Opts.LayoutData(widget.RowLayoutData{Stretch: true, MaxHeight: 300}))),
		widget.ListOpts.Entries(notices),
		widget.ListOpts.EntryWidgetFunc(func(e any) widget.PreferredSizeLocateableWidget {
			card := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout(
				widget.RowLayoutOpts.Direction(widget.DirectionVertical), widget.RowLayoutOpts.Spacing(4),
				widget.RowLayoutOpts.Padding(widget.NewInsetsSimple(8)))))
			card.AddChild(
				widget.NewText(widget.TextOpts.TextLabel(n(e).title)),
				widget.NewText(widget.TextOpts.TextLabel(n(e).body), widget.TextOpts.MaxWidth(300)),
			)
			return card
		}),
		widget.ListOpts.Arrows(),
		widget.ListOpts.DragToScroll(),
	)
	search := widget.NewTextInput(
		widget.TextInputOpts.Placeholder("Search"),
		widget.TextInputOpts.WidgetOpts(widget.Opts.LayoutData(widget.RowLayoutData{Stretch: true})),
		widget.TextInputOpts.ChangedHandler(func(args *widget.TextInputChangedEventArgs) {
			words := strings.ToLower(args.InputText)
			if words == "" {
				list.SetFilter(nil)
				return
			}
			list.SetFilter(func(e any) bool {
				return strings.Contains(strings.ToLower(n(e).title+" "+n(e).body), words)
			})
		}))
	root.AddChild(search, list)
	return root
}

// questsPage is a quest log shown a page at a time (Pages): as many quests
// as fit, whole, with Back and Next under them and the page's number. The
// wheel turns a page; with the focus in the list (Tab), PageUp, PageDown
// and Ctrl with them do too. Hide done ones hides the quests finished, the
// page shown staying, or the last one if there are fewer.
func questsPage() *widget.Container {
	root := column()
	type quest struct {
		title, goal string
		done        bool
	}
	quests := []any{
		&quest{"First light", "Reach the observatory before dawn.", true},
		&quest{"Supply run", "Bring three crates of food to the outpost by the river.", false},
		&quest{"Lost signal", "Find where the beacon's signal comes from.", false},
		&quest{"Old friends", "Talk to the captain about the crew who left.", true},
		&quest{"Spare parts", "Salvage a coil from the wreck in the canyon.", false},
		&quest{"Night watch", "Keep the camp lit until morning.", false},
		&quest{"The long road", "Cross the plains with the caravan, keeping every wagon whole.", false},
		&quest{"A map of stars", "Chart the five brightest stars from the hill.", true},
		&quest{"Homecoming", "Return to the village and tell what you found.", false},
	}
	q := func(e any) *quest { return e.(*quest) }
	list := widget.NewList(
		widget.ListOpts.ContainerOpts(widget.ContainerOpts.WidgetOpts(
			widget.Opts.LayoutData(widget.RowLayoutData{Stretch: true, MaxHeight: 300}))),
		widget.ListOpts.Entries(quests),
		widget.ListOpts.EntryWidgetFunc(func(e any) widget.PreferredSizeLocateableWidget {
			card := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout(
				widget.RowLayoutOpts.Direction(widget.DirectionVertical), widget.RowLayoutOpts.Spacing(4),
				widget.RowLayoutOpts.Padding(widget.NewInsetsSimple(8)))))
			title := q(e).title
			if q(e).done {
				title += " (done)"
			}
			card.AddChild(
				widget.NewText(widget.TextOpts.TextLabel(title)),
				widget.NewText(widget.TextOpts.TextLabel(q(e).goal), widget.TextOpts.MaxWidth(300)),
			)
			return card
		}),
		widget.ListOpts.Pages(),
	)
	hide := widget.NewCheckbox(widget.CheckboxOpts.TextLabel("Hide done ones"),
		widget.CheckboxOpts.StateChangedHandler(func(args *widget.CheckboxChangedEventArgs) {
			if args.State == widget.Checked {
				list.SetFilter(func(e any) bool { return !q(e).done })
			} else {
				list.SetFilter(nil)
			}
		}))
	root.AddChild(hide, list)
	return root
}

// editablePage is a list of 21 entries and buttons that add an entry,
// remove the one selected or clear them all.
func editablePage(g *game) *widget.Container {
	// load images for button states: idle, hover, and pressed
	buttonImage, _ := loadButtonImage()

	// load button text font
	face, _ := loadFont(20)

	// Create array of list entries
	numEntries := 20
	id := 1
	entries := make([]any, 0, numEntries)
	for id = 1; id <= numEntries; id++ {
		entries = append(entries, ListEntry{id, fmt.Sprintf("Entry %d", id)})
	}

	// construct a new container that serves as the root of the UI hierarchy
	rootContainer := widget.NewContainer(
		// the container will use a plain color as its background
		widget.ContainerOpts.BackgroundImage(image.NewNineSliceColor(color.NRGBA{0x13, 0x1a, 0x22, 0xff})),

		// the container will use an anchor layout to layout its single child widget
		widget.ContainerOpts.Layout(widget.NewAnchorLayout()),
	)
	// Construct a list. This is one of the more complicated widgets to use since
	// it is composed of multiple widget types
	g.list = widget.NewList(
		// Set how wide the list should be
		widget.ListOpts.ContainerOpts(widget.ContainerOpts.WidgetOpts(
			widget.Opts.MinSize(150, 0),
			widget.Opts.LayoutData(widget.AnchorLayoutData{
				HorizontalPosition: widget.AnchorCenter,
				VerticalPosition:   widget.AnchorEnd,
				StretchVertical:    true,
				Padding:            widget.NewInsetsSimple(50),
			}),
		)),
		// Set the entries in the list
		// widget.ListOpts.Entries(entries),
		widget.ListOpts.ScrollContainerImage(&widget.ScrollContainerImage{
			Idle:     image.NewNineSliceColor(color.NRGBA{100, 100, 100, 255}),
			Disabled: image.NewNineSliceColor(color.NRGBA{100, 100, 100, 255}),
			Mask:     image.NewNineSliceColor(color.NRGBA{100, 100, 100, 255}),
		}),

		widget.ListOpts.SliderParams(&widget.SliderParams{
			// Set the background images/color for the background of the slider track
			TrackImage: &widget.SliderTrackImage{
				Idle:  image.NewNineSliceColor(color.NRGBA{100, 100, 100, 255}),
				Hover: image.NewNineSliceColor(color.NRGBA{100, 100, 100, 255}),
			},
			// The handle shows pressed while dragged, in a darker gray.
			HandleImage: &widget.ButtonImage{
				Idle:    image.NewNineSliceColor(color.NRGBA{R: 170, G: 170, B: 180, A: 255}),
				Hover:   image.NewNineSliceColor(color.NRGBA{R: 130, G: 130, B: 150, A: 255}),
				Pressed: image.NewNineSliceColor(color.NRGBA{R: 110, G: 110, B: 130, A: 255}),
			},
			MinHandleSize: new(5),
			// Set how wide the track should be
			TrackPadding: widget.NewInsetsSimple(2),
		}),
		// Hide the horizontal slider
		widget.ListOpts.HorizontalScrollbar(widget.ScrollbarNever),
		// Scroll by dragging the entries too, as on a touch screen
		widget.ListOpts.DragToScroll(),
		// Set the font for the list options
		widget.ListOpts.EntryFontFace(&face),
		// Set the colors for the list
		widget.ListOpts.EntryColor(&widget.ListEntryColor{
			Selected:                   color.NRGBA{R: 0, G: 255, B: 0, A: 255},     // Foreground color for the unfocused selected entry
			Unselected:                 color.NRGBA{R: 254, G: 255, B: 255, A: 255}, // Foreground color for the unfocused unselected entry
			SelectedBackground:         color.NRGBA{R: 130, G: 130, B: 200, A: 255}, // Background color for the unfocused selected entry
			SelectingBackground:        color.NRGBA{R: 130, G: 130, B: 130, A: 255}, // Background color for the unfocused being selected entry
			SelectingFocusedBackground: color.NRGBA{R: 130, G: 140, B: 170, A: 255}, // Background color for the focused being selected entry
			SelectedFocusedBackground:  color.NRGBA{R: 130, G: 130, B: 170, A: 255}, // Background color for the focused selected entry
			FocusedBackground:          color.NRGBA{R: 170, G: 170, B: 180, A: 255}, // Background color for the focused unselected entry
			DisabledUnselected:         color.NRGBA{R: 100, G: 100, B: 100, A: 255}, // Foreground color for the disabled unselected entry
			DisabledSelected:           color.NRGBA{R: 100, G: 100, B: 100, A: 255}, // Foreground color for the disabled selected entry
			DisabledSelectedBackground: color.NRGBA{R: 100, G: 100, B: 100, A: 255}, // Background color for the disabled selected entry
		}),
		// This required function returns the string displayed in the list.
		widget.ListOpts.EntryLabelFunc(func(e any) string {
			return e.(ListEntry).Name
		}),
		// Padding for each entry
		widget.ListOpts.EntryTextPadding(widget.NewInsetsSimple(5)),
		// Text position for each entry
		widget.ListOpts.EntryTextPosition(widget.TextPositionStart, widget.TextPositionCenter),
		// This handler defines what function to run when a list item is selected.
		// Entry is nil when the selection clears, as when the entry selected
		// is removed.
		widget.ListOpts.EntrySelectedHandler(func(args *widget.ListEntrySelectedEventArgs) {
			if entry, ok := args.Entry.(ListEntry); ok {
				fmt.Println("Entry Selected: ", entry)
			} else {
				fmt.Println("Selection cleared")
			}
		}),
		// This option will select the entry as it is focused
		// widget.ListOpts.SelectFocus(),
		// This option will select the entry when pressing the mouse button instead of releasing it
		// widget.ListOpts.SelectPressed(),

		// This option will disable default keys (up and down)
		// widget.ListOpts.DisableDefaultKeys(true),
	)

	// Add list to the root container
	rootContainer.AddChild(g.list)
	g.list.SetEntries(entries)
	g.list.AddEntry(ListEntry{999, "Entry 999"})

	buttonsContainer := widget.NewContainer(
		widget.ContainerOpts.WidgetOpts(
			widget.Opts.LayoutData(widget.AnchorLayoutData{
				HorizontalPosition: widget.AnchorCenter,
				VerticalPosition:   widget.AnchorStart,
				Padding:            widget.NewInsetsSimple(5),
			}),
		),
		widget.ContainerOpts.Layout(widget.NewGridLayout(
			widget.GridLayoutOpts.Columns(3),
			widget.GridLayoutOpts.Spacing(10, 3),
		)),
	)

	// construct a button
	buttonAdd := widget.NewButton(

		// specify the images to use
		widget.ButtonOpts.Image(buttonImage),

		// specify the button's text, the font face, and the color
		widget.ButtonOpts.Text("Add Entry", &face, &widget.ButtonTextColor{
			Idle: color.NRGBA{0xdf, 0xf4, 0xff, 0xff},
		}),

		// specify that the button's text needs some padding for correct display
		widget.ButtonOpts.TextPadding(&widget.Insets{
			Left:   10,
			Right:  10,
			Top:    5,
			Bottom: 5,
		}),

		// add a handler that reacts to clicking the button
		widget.ButtonOpts.ClickedHandler(func(args *widget.ButtonClickedEventArgs) {
			entryToAdd := ListEntry{id, fmt.Sprintf("Entry %d", id)}
			id++

			g.list.AddEntry(entryToAdd)
			g.list.SetSelectedEntry(entryToAdd)
		}),
	)
	buttonsContainer.AddChild(buttonAdd)

	// construct a button
	buttonRemove := widget.NewButton(

		// specify the images to use
		widget.ButtonOpts.Image(buttonImage),

		// specify the button's text, the font face, and the color
		widget.ButtonOpts.Text("Remove Entry", &face, &widget.ButtonTextColor{
			Idle: color.NRGBA{0xdf, 0xf4, 0xff, 0xff},
		}),

		// specify that the button's text needs some padding for correct display
		widget.ButtonOpts.TextPadding(&widget.Insets{
			Left:   10,
			Right:  10,
			Top:    5,
			Bottom: 5,
		}),

		// add a handler that reacts to clicking the button
		widget.ButtonOpts.ClickedHandler(func(args *widget.ButtonClickedEventArgs) {
			g.list.RemoveEntry(g.list.SelectedEntry())
		}),
	)
	buttonsContainer.AddChild(buttonRemove)

	// construct a button
	buttonClean := widget.NewButton(

		// specify the images to use
		widget.ButtonOpts.Image(buttonImage),

		// specify the button's text, the font face, and the color
		widget.ButtonOpts.Text("Clear", &face, &widget.ButtonTextColor{
			Idle: color.NRGBA{0xdf, 0xf4, 0xff, 0xff},
		}),

		// specify that the button's text needs some padding for correct display
		widget.ButtonOpts.TextPadding(&widget.Insets{
			Left:   10,
			Right:  10,
			Top:    5,
			Bottom: 5,
		}),

		// add a handler that reacts to clicking the button
		widget.ButtonOpts.ClickedHandler(func(args *widget.ButtonClickedEventArgs) {
			entries = nil
			g.list.SetEntries(entries)
		}),
	)
	buttonsContainer.AddChild(buttonClean)

	rootContainer.AddChild(buttonsContainer)

	return rootContainer
}

// Layout implements Game.
func (g *game) Layout(outsideWidth int, outsideHeight int) (int, int) {
	return outsideWidth, outsideHeight
}

// Update implements Game.
func (g *game) Update() error {
	// update the UI
	g.ui.Update()

	if list, ok := g.ui.GetFocusedWidget().(*widget.List); ok {
		//Test that you can call Click on the focused widget.
		if inpututil.IsKeyJustPressed(ebiten.KeyW) {
			list.FocusPrevious()
		} else if inpututil.IsKeyJustPressed(ebiten.KeyS) {
			list.FocusNext()
		} else if inpututil.IsKeyJustPressed(ebiten.KeyB) {
			list.SelectFocused()
		} else if inpututil.IsKeyJustPressed(ebiten.KeyF) {
			fmt.Println("Keys on:", list.FocusedEntry())
		}
	}

	return nil
}

// Draw implements Ebiten's Draw method.
func (g *game) Draw(screen *ebiten.Image) {
	// draw the UI onto the screen
	g.ui.Draw(screen)
}

func loadButtonImage() (*widget.ButtonImage, error) {
	idle := image.NewNineSliceColor(color.NRGBA{R: 170, G: 170, B: 180, A: 255})

	hover := image.NewNineSliceColor(color.NRGBA{R: 130, G: 130, B: 150, A: 255})

	pressed := image.NewNineSliceColor(color.NRGBA{R: 255, G: 100, B: 120, A: 255})

	return &widget.ButtonImage{
		Idle:    idle,
		Hover:   hover,
		Pressed: pressed,
	}, nil
}

func loadFont(size float64) (text.Face, error) {
	s, err := text.NewGoTextFaceSource(bytes.NewReader(goregular.TTF))
	if err != nil {
		log.Fatal(err)
		return nil, err
	}

	return &text.GoTextFace{
		Source: s,
		Size:   size,
	}, nil
}
