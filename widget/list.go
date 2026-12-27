package widget

import (
	"fmt"
	img "image"
	"image/color"
	"math"

	"github.com/ebitenui/ebitenui/event"
	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/input"

	"slices"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

// ListParams are a list's look and behavior: its entries' face, colors,
// images, padding and text placing, the spacing to its scrollbars, its
// least size, how entries are selected, its keys, its scrollbars and its
// view's image and padding. A field left nil takes its theme's
// (Theme.ListTheme), then the default.
type ListParams struct {
	EntryFace                   *text.Face
	EntryColor                  *ListEntryColor
	EntryImage                  *ListEntryImage
	EntryTextPadding            *Insets
	EntryTextHorizontalPosition *TextPosition
	EntryTextVerticalPosition   *TextPosition
	ControlWidgetSpacing        *int
	// MinSize is the least size the list prefers; its widget's MinWidth and
	// MinHeight, if larger, count over it.
	MinSize *img.Point

	AllowReselect      *bool
	SelectFocus        *bool
	SelectPressed      *bool
	DisableDefaultKeys *bool

	Slider                 *SliderParams
	ScrollContainerImage   *ScrollContainerImage
	ScrollContainerPadding *Insets

	// The arrows' look (ListOpts.Arrows): their buttons' images, the
	// arrows drawn on them and their height, or icons of the game's in
	// their place.
	ArrowImage             *ButtonImage
	ArrowColor             color.Color
	ArrowHeight            *int
	UpGraphic, DownGraphic *GraphicImage

	entryUnselectedColor     *ButtonImage
	entrySelectedColor       *ButtonImage
	entryUnselectedTextColor *ButtonTextColor
	entryTextColor           *ButtonTextColor
}

// List shows entries in a column that scrolls, as labels, widgets or
// recycled rows, one of them selected: chosen by a click, or by the keys
// and a gamepad while the list has the focus.
type List struct {
	definedParams  ListParams
	computedParams ListParams

	EntrySelectedEvent *event.Event

	containerOpts []ContainerOpt
	scrollbars    [2]ScrollbarPolicy // vertical, horizontal
	grid          *GridLayout        // its container's layout: the view, or an arrow, the view and an arrow
	arrows        bool               // arrows in place of the vertical scrollbar (ListOpts.Arrows)
	pages         listPages          // a page of entries at a time (ListOpts.Pages)
	arrowButtons  [2]*Button         // up and down
	arrowsShown   bool               // the entries overflowing, as of the last fitArrows
	ownArrows     [2]*GraphicImage   // the arrows it drew, up and down
	arrowsFor     listArrowKey       // what they were drawn for
	dragToScroll  bool
	measureLabels bool

	entries         []any // the entries shown: all, or those the filter keeps
	all             []any // every entry, in order
	filter          func(entry any) bool
	entryLabelFunc  ListEntryLabelFunc
	entryWidgetFunc ListEntryWidgetFunc
	entryRowFunc    ListEntryRowFunc
	entryBindFunc   ListEntryBindFunc
	entryRowHeight  int
	entrySortFunc   ListEntrySortFunc

	init          *multiOnce
	container     *Container
	rows          *listRows
	pane          *ScrollPane // the rows' view and scrollbars
	selectedEntry any
	validated     bool
	scrollTo      int // 1 + the index ScrollToIndex was given before the list was laid out; 0 for none

	focused        bool
	tabOrder       int
	focusIndex     int
	keysAway       bool // the keys on another part of the widget holding the list, a table's header: the list takes none and shows no focused entry
	prevFocusIndex int
	rechosen       func(entry any) // told of the keys choosing the entry already selected: a table activates its row
	chosen         func(entry any) // told of the player choosing an entry, the one selected too: a combo button closes its list and shows it

	focusMap map[FocusDirection]Focuser
}

// ListOpt is an option of NewList: it configures the list.
type ListOpt func(l *List)

// ListEntryLabelFunc returns the label an entry shows
// (ListOpts.EntryLabelFunc).
type ListEntryLabelFunc func(e any) string

// ListEntryWidgetFunc returns the widget an entry shows, in place of a label.
type ListEntryWidgetFunc func(e any) PreferredSizeLocateableWidget

// ListEntryRowFunc makes a row of a list of recycled rows (EntryRows),
// which the list binds to the entries it comes to show.
type ListEntryRowFunc func() PreferredSizeLocateableWidget

// ListEntryBindFunc shows entry e in row, a row ListEntryRowFunc made.
type ListEntryBindFunc func(row PreferredSizeLocateableWidget, e any)

// ListEntrySortFunc compares two entries for the list's order, as
// slices.SortStableFunc does: negative when a comes before b
// (ListOpts.EntrySortFunc).
type ListEntrySortFunc func(a, b any) int

// ListEntryColor is the colors of a list's entries: their text, unselected
// and selected, enabled and disabled; and their backgrounds, selected,
// focused or hovered, being selected (pressed), both, and selected while
// disabled. Unselected entries have no background color. ListEntryImage
// draws images in place of the backgrounds.
type ListEntryColor struct {
	Unselected                 color.Color
	Selected                   color.Color
	DisabledUnselected         color.Color
	DisabledSelected           color.Color
	SelectingBackground        color.Color
	SelectedBackground         color.Color
	FocusedBackground          color.Color
	SelectingFocusedBackground color.Color
	SelectedFocusedBackground  color.Color
	DisabledSelectedBackground color.Color
}

// ListEntryImage draws the entries' backgrounds, such as rounded or
// bordered ones, each in place of its color in ListEntryColor; a state
// without an image keeps its color. Unselected entries have no color: without
// an image they stay clear. A theme's images apply to a list given neither
// colors nor images.
type ListEntryImage struct {
	Unselected         *image.NineSlice
	DisabledUnselected *image.NineSlice
	Focused            *image.NineSlice
	Selecting          *image.NineSlice
	Selected           *image.NineSlice
	DisabledSelected   *image.NineSlice
	SelectedFocused    *image.NineSlice
	SelectingFocused   *image.NineSlice
}

// ListEntrySelectedEventArgs tell of the entry selected, and the one
// before: Entry is nil as the selection clears, its entry removed.
type ListEntrySelectedEventArgs struct {
	List          *List
	Entry         any
	PreviousEntry any
}

// ListEntrySelectedHandlerFunc is a function told of the entry selected
// (ListOpts.EntrySelectedHandler).
type ListEntrySelectedHandlerFunc func(args *ListEntrySelectedEventArgs)

// ListOptions is the type of ListOpts, whose methods are the options of
// NewList.
type ListOptions struct {
}

// ListOpts holds the options of NewList.
var ListOpts ListOptions

// NewList makes a list with the given options. Its look comes from its
// options, then its UI's theme; Validate panics if a list of labels lacks
// one it needs.
func NewList(opts ...ListOpt) *List {
	l := &List{
		EntrySelectedEvent: &event.Event{},

		init:           &multiOnce{},
		focusIndex:     0,
		prevFocusIndex: -1,
		focusMap:       make(map[FocusDirection]Focuser),
	}

	l.init.Append(l.createWidget)

	for _, o := range opts {
		o(l)
	}
	l.refilter()
	l.checkMeasuredLabels()

	return l
}

// Validate takes the list's look from its options, its theme and the
// defaults, and builds its view and entries. A list of labels panics
// without an entry face, entry colors or EntryLabelFunc.
func (l *List) Validate() {
	l.init.Do()
	l.populateComputedParams()

	if l.labeled() && l.computedParams.EntryFace == nil {
		panic("List: EntryFontFace is required.")
	}
	if l.labeled() && l.computedParams.EntryColor == nil {
		panic("List: EntryColor is required.")
	}
	if l.labeled() && l.entryLabelFunc == nil {
		panic("List: EntryLabelFunc is required.")
	}
	l.initWidget()
	l.resetFocusIndex()
	l.validated = true
}

func (l *List) populateComputedParams() {
	center := TextPositionCenter
	defaults := &ListParams{
		EntryTextPadding:            &Insets{},
		EntryTextHorizontalPosition: &center,
		EntryTextVerticalPosition:   &center,
		ControlWidgetSpacing:        new(0),
		AllowReselect:               new(false),
		SelectFocus:                 new(false),
		SelectPressed:               new(false),
		DisableDefaultKeys:          new(false),
		ScrollContainerPadding:      &Insets{},
	}
	var themed *ListParams
	if theme := l.GetWidget().GetTheme(); theme != nil {
		defaults.EntryFace = theme.DefaultFace
		themed = theme.ListTheme
	}
	params := *l.definedParams.over(themed.over(defaults))
	if l.arrows || l.pages.on {
		params.arrowLook()
	}
	params.entryUnselectedColor, params.entrySelectedColor = entryBackgrounds(params.EntryColor, params.EntryImage)
	if c := params.EntryColor; c != nil {
		params.entryUnselectedTextColor = &ButtonTextColor{Idle: c.Unselected, Disabled: c.DisabledUnselected}
		params.entryTextColor = &ButtonTextColor{Idle: c.Selected, Disabled: c.DisabledSelected}
	}
	l.computedParams = params
}

// entryBackgrounds returns the backgrounds of unselected and of selected
// entries, idle, disabled, focused (Hover) and being selected (Pressed):
// each state's image, or else its color. Either may be nil.
func entryBackgrounds(colors *ListEntryColor, images *ListEntryImage) (unselected, selected *ButtonImage) {
	if colors == nil {
		colors = &ListEntryColor{}
	}
	if images == nil {
		images = &ListEntryImage{}
	}
	unselected = &ButtonImage{
		Idle:     entryBackground(images.Unselected, color.Transparent),
		Disabled: entryBackground(images.DisabledUnselected, color.Transparent),
		Hover:    entryBackground(images.Focused, colors.FocusedBackground),
		Pressed:  entryBackground(images.Selecting, colors.SelectingBackground),
	}
	selected = &ButtonImage{
		Idle:     entryBackground(images.Selected, colors.SelectedBackground),
		Disabled: entryBackground(images.DisabledSelected, colors.DisabledSelectedBackground),
		Hover:    entryBackground(images.SelectedFocused, colors.SelectedFocusedBackground),
		Pressed:  entryBackground(images.SelectingFocused, colors.SelectingFocusedBackground),
	}
	return unselected, selected
}

// entryBackground returns an entry's background in one state: its image, or
// else its color.
func entryBackground(i *image.NineSlice, c color.Color) *image.NineSlice {
	if i != nil {
		return i
	}
	return image.NewNineSliceColor(c)
}

// ContainerOpts sets the options of the container holding the list's view
// and scrollbars.
func (o ListOptions) ContainerOpts(opts ...ContainerOpt) ListOpt {
	return func(l *List) {
		l.containerOpts = append(l.containerOpts, opts...)
	}
}

// ScrollContainerImage sets the images of the list's view.
func (o ListOptions) ScrollContainerImage(image *ScrollContainerImage) ListOpt {
	return func(l *List) {
		l.definedParams.ScrollContainerImage = image
	}
}

// ScrollContainerPadding sets the room between the list's view and its
// entries.
func (o ListOptions) ScrollContainerPadding(padding *Insets) ListOpt {
	return func(l *List) {
		l.definedParams.ScrollContainerPadding = padding
	}
}

// SliderParams sets the look of the list's scrollbars.
func (o ListOptions) SliderParams(sliderParams *SliderParams) ListOpt {
	return func(l *List) {
		l.definedParams.Slider = sliderParams
	}
}

// ControlWidgetSpacing sets the room between the list's view and its
// scrollbars.
func (o ListOptions) ControlWidgetSpacing(s int) ListOpt {
	return func(l *List) {
		l.definedParams.ControlWidgetSpacing = &s
	}
}

// VerticalScrollbar sets when the vertical scrollbar shows; by default
// ScrollbarAuto, while the entries are taller than the list. The entries
// scroll whether it shows or not.
func (o ListOptions) VerticalScrollbar(policy ScrollbarPolicy) ListOpt {
	return func(l *List) {
		l.scrollbars[axisY] = policy
	}
}

// HorizontalScrollbar sets when the horizontal scrollbar shows; by default
// ScrollbarAuto, while the entries are wider than the list.
func (o ListOptions) HorizontalScrollbar(policy ScrollbarPolicy) ListOpt {
	return func(l *List) {
		l.scrollbars[axisX] = policy
	}
}

// DragToScroll lets the pointer scroll the entries by dragging them, as
// ScrollContainerOpts.DragToScroll does; the scrollbars follow.
func (o ListOptions) DragToScroll() ListOpt {
	return func(l *List) {
		l.dragToScroll = true
	}
}

// Entries sets the list's entries, each once, sorted if EntrySortFunc sorts
// them.
func (o ListOptions) Entries(e []any) ListOpt {
	return func(l *List) {
		l.all = l.normalizeEntries(e)
	}
}

// EntryLabelFunc sets the function giving each entry's label; a list of
// labels requires it.
func (o ListOptions) EntryLabelFunc(f ListEntryLabelFunc) ListOpt {
	return func(l *List) {
		l.entryLabelFunc = f
	}
}

// EntryRows shows the entries in rows of one height, any widgets: the list
// makes them with newRow, as many as a screenful needs, and binds each to
// the entry it comes to show with bind, as it does labels, so a list of
// thousands of entries keeps a screenful of widgets. A row is as tall as
// the first row bound to the first entry, unless EntryRowHeight sets it,
// with EntryTextPadding around it; the list is as wide as the widest row
// bound yet. The rows in view take updates, input and the focus.
// UpdateEntry binds the rows again. With it, neither EntryLabelFunc nor
// EntryFontFace is required. For rows of their own heights, one widget an
// entry, EntryWidgetFunc.
func (o ListOptions) EntryRows(newRow ListEntryRowFunc, bind ListEntryBindFunc) ListOpt {
	return func(l *List) {
		l.entryRowFunc, l.entryBindFunc = newRow, bind
	}
}

// EntryRowHeight sets the height of the rows of EntryRows, padding
// excluded, in place of the first row's.
func (o ListOptions) EntryRowHeight(h int) ListOpt {
	return func(l *List) {
		l.entryRowHeight = h
	}
}

// labeled reports whether the list shows its entries as labels, neither
// as rows of EntryRows nor as widgets of EntryWidgetFunc.
func (l *List) labeled() bool {
	return l.entryWidgetFunc == nil && l.entryRowFunc == nil
}

// EntryFilter shows only the entries f keeps, from the start (SetFilter).
func (o ListOptions) EntryFilter(f func(entry any) bool) ListOpt {
	return func(l *List) {
		l.filter = f
	}
}

// ListMeasureLabelsMax is the most entries a list measuring all its labels
// (MeasureLabels) may have.
const ListMeasureLabelsMax = 1000

// MeasureLabels has the list measure every entry's label as its entries
// are set or change, so that it is as wide as its widest label from the
// start, and its horizontal scroll reaches the end of every label. Without
// it, a label is measured as its row comes into view: a wider entry
// further down widens the list only as it shows, and the list never
// narrows.
//
// Measuring shapes every label's text, which a long list would pay for at
// once and again at each change of its entries. So a list measuring its
// labels may have at most ListMeasureLabelsMax entries: made with more, or
// given more by SetEntries or AddEntry, it panics. Keep it to short lists,
// such as a menu or a settings list.
func (o ListOptions) MeasureLabels() ListOpt {
	return func(l *List) {
		l.measureLabels = true
	}
}

// checkMeasuredLabels panics if the list measures all its labels and has
// more entries than it may.
func (l *List) checkMeasuredLabels() {
	if l.measureLabels && len(l.all) > ListMeasureLabelsMax {
		panic(fmt.Sprintf("List: MeasureLabels takes at most %d entries (ListMeasureLabelsMax), not %d", ListMeasureLabelsMax, len(l.all)))
	}
}

// EntryWidgetFunc shows each entry as a widget f returns, such as a
// container of an icon and texts, in place of a label: the list draws its
// selected and unselected backgrounds behind it and selects the entry when
// it is pressed. UpdateEntry asks f for the entry's widget again. With it,
// neither EntryLabelFunc nor EntryFontFace is required.
func (o ListOptions) EntryWidgetFunc(f ListEntryWidgetFunc) ListOpt {
	return func(l *List) {
		l.entryWidgetFunc = f
	}
}

// EntrySortFunc sorts the list's entries by f, keeping the order of those
// it holds equal.
func (o ListOptions) EntrySortFunc(f ListEntrySortFunc) ListOpt {
	return func(l *List) {
		l.entrySortFunc = f
		l.all = l.normalizeEntries(l.all)
	}
}

// EntryFontFace sets the face of the entries' labels; a list of labels
// requires it, here or by the theme.
func (o ListOptions) EntryFontFace(f *text.Face) ListOpt {
	return func(l *List) {
		l.definedParams.EntryFace = f
	}
}

// DisableDefaultKeys sets whether the focused list leaves the keys and a
// gamepad alone, its scrollbars too; by default Up and Down move through
// its entries, and Activate or the Press command selects one.
func (o ListOptions) DisableDefaultKeys(val bool) ListOpt {
	return func(l *List) {
		l.definedParams.DisableDefaultKeys = &val
	}
}

// EntryColor sets the colors of the entries' text and backgrounds; a list
// of labels requires them, here or by the theme.
func (o ListOptions) EntryColor(c *ListEntryColor) ListOpt {
	return func(l *List) {
		l.definedParams.EntryColor = c
	}
}

// EntryImage draws the entries' backgrounds with images, such as rounded or
// bordered ones, in place of their colors; see ListEntryImage.
func (o ListOptions) EntryImage(i *ListEntryImage) ListOpt {
	return func(l *List) {
		l.definedParams.EntryImage = i
	}
}

// EntryTextPadding sets the room around each entry's label, widget or row.
func (o ListOptions) EntryTextPadding(i *Insets) ListOpt {
	return func(l *List) {
		l.definedParams.EntryTextPadding = i
	}
}

// EntryTextPosition sets the position of the text for entries.
// Defaults to both TextPositionCenter.
func (o ListOptions) EntryTextPosition(h TextPosition, v TextPosition) ListOpt {
	return func(l *List) {
		l.definedParams.EntryTextHorizontalPosition = &h
		l.definedParams.EntryTextVerticalPosition = &v
	}
}

// EntrySelectedHandler is called as the entry selected changes: chosen,
// set, or nil as the selected entry is removed.
func (o ListOptions) EntrySelectedHandler(f ListEntrySelectedHandlerFunc) ListOpt {
	return func(l *List) {
		l.EntrySelectedEvent.AddHandler(event.WrapHandler(f))
	}
}

// AllowReselect has an entry chosen again while selected tell of it again
// (EntrySelectedEvent).
func (o ListOptions) AllowReselect() ListOpt {
	return func(l *List) {
		l.definedParams.AllowReselect = new(true)
	}
}

// SelectFocus automatically selects each focused entry.
func (o ListOptions) SelectFocus() ListOpt {
	return func(l *List) {
		l.definedParams.SelectFocus = new(true)
	}
}

// SelectPressed selects entries when pressing instead of releasing (the default).
func (o ListOptions) SelectPressed() ListOpt {
	return func(l *List) {
		l.definedParams.SelectPressed = new(true)
	}
}

// TabOrder sets the list's place in the focus order; below 0 it takes no
// focus.
func (o ListOptions) TabOrder(tabOrder int) ListOpt {
	return func(l *List) {
		l.tabOrder = tabOrder
	}
}

// GetWidget returns the widget of the list's container.
func (l *List) GetWidget() *Widget {
	l.init.Do()
	return l.container.GetWidget()
}

// GetDropTargets returns the drop targets the list is and the widgets of
// its entries in view hold: entry widgets or rows of EntryRows.
func (l *List) GetDropTargets() []HasWidget {
	l.init.Do()
	return l.container.appendChildDropTargets(appendDropTarget(nil, l))
}

// PreferredSize is the preferred size of the list's container: its view of
// the entries and its scrollbars.
func (l *List) PreferredSize() (int, int) {
	l.init.Do()
	return l.container.PreferredSize()
}

// SetLocation places the list in rect.
func (l *List) SetLocation(rect img.Rectangle) {
	l.init.Do()
	l.container.SetLocation(rect)
}

// RequestRelayout marks the list to be laid out again.
func (l *List) RequestRelayout() {
	l.init.Do()
	l.container.RequestRelayout()
}

// SetupInputLayer adds the input layers of the list's view and scrollbars.
func (l *List) SetupInputLayer(layers *input.Layers) {
	l.init.Do()
	l.container.SetupInputLayer(layers)
}

// Render draws the list, scrolling first to show the entry focused, if the
// focus moved, or the entry ScrollToIndex was given before the list was
// laid out.
func (l *List) Render(screen *ebiten.Image) {
	l.init.Do()
	l.scrollAsLaidOut()

	if l.focusIndex != l.prevFocusIndex && l.focusIndex >= 0 && l.focusIndex < len(l.entries) {
		PlaceChildren(l.container) // laid out for its entries as they are, as ScrollToIndex is
		l.scrollVisible(l.rows.rowRect(l.focusIndex))
	}

	l.rows.drawn = false
	l.container.Render(screen)
	if !l.rows.drawn {
		// A view that draws nothing, with no width or off the screen,
		// still binds the rows: a list as wide as its rows grows to them.
		l.rows.layOut()
	}
}

// Update moves through the entries and selects one by the keys and a
// gamepad while the list has the focus, selects the entry focused with
// SelectFocus, and updates the view.
func (l *List) Update(updObj *UpdateObject) {
	l.init.Do()

	l.handleInput(updObj.Actions)
	if f := l.computedParams.SelectFocus; f != nil && *f {
		l.SelectFocused()
	}
	l.fitArrows()
	l.fitPages()
	l.container.Update(updObj)
	l.turnByKeys(updObj.Actions) // after what it holds, as a tab book turns
}

/** Focuser Interface - Start **/

// Focus gives the list the focus, or takes it away.
func (l *List) Focus(focused bool) {
	l.init.Do()
	if focused != l.focused { // a change of the focus only
		l.GetWidget().FireFocusEvent(l, focused, img.Point{-1, -1})
	}
	l.focused = focused
}

// IsFocused reports whether the list has the focus.
func (l *List) IsFocused() bool {
	return l.focused
}

// TabOrder returns the list's place in the focus order.
func (l *List) TabOrder() int {
	return l.tabOrder
}

// GetFocus returns the widget the focus moves to from the list in
// direction, as AddFocus set it, or nil.
func (l *List) GetFocus(direction FocusDirection) Focuser {
	return l.focusMap[direction]
}

// AddFocus sets the widget the focus moves to from the list in direction.
func (l *List) AddFocus(direction FocusDirection, focus Focuser) {
	l.focusMap[direction] = focus
}

/** Focuser Interface - End **/

// GetFocusers returns what the list's entry widgets (EntryWidgetFunc) hold
// that takes the focus, so the keys and a gamepad move through them as
// through a container's widgets, the list scrolling to the one focused;
// out of the focus order (TabOrder below 0), none. A list without such
// widgets, of labels or of EntryRows' rows, is itself the focus stop, and
// moves through its entries with Up and Down.
func (l *List) GetFocusers() []Focuser {
	l.init.Do()
	if l.rows != nil && l.tabOrder >= 0 {
		if fs := l.rows.GetFocusers(); len(fs) > 0 {
			return fs
		}
	}
	return []Focuser{l}
}

// handleInput moves the focused list through its entries with Up and Down,
// leaving them at its ends so a gamepad moves the focus on from there, and
// selects the entry it is on with Activate.
func (l *List) handleInput(actions *Actions) {
	if l.focused && !l.keysAway && !l.GetWidget().IsDisabled() && len(l.entries) > 0 && !*l.computedParams.DisableDefaultKeys {
		if l.focusIndex < len(l.entries)-1 && actions.Take(ActionDown) {
			l.FocusNext()
		}
		if l.focusIndex > 0 && actions.Take(ActionUp) {
			l.FocusPrevious()
		}
		// The player chooses the focused entry, as a click on it would.
		if actions.Take(ActionActivate) || l.container.GetWidget().Input().CommandJustPressed(input.CommandPress) {
			e := l.entries[l.focusIndex]
			if e == l.selectedEntry && l.rechosen != nil {
				l.rechosen(e)
			}
			l.setSelectedEntry(e, true)
		}
	}
}

// FocusNext moves the focus to the next entry, from the last to the first.
func (l *List) FocusNext() { l.moveFocus(1) }

// FocusPrevious moves the focus to the entry before, from the first to the
// last.
func (l *List) FocusPrevious() { l.moveFocus(-1) }

func (l *List) moveFocus(by int) {
	if n := len(l.entries); n > 0 {
		l.prevFocusIndex = l.focusIndex
		l.focusIndex = ((l.focusIndex+by)%n + n) % n
	}
}

// FocusedEntry returns the entry the keys are on, drawn as hovered, which
// Activate chooses: nil while the list hasn't the focus, the keys are on a
// table's header, or the list has no entries.
func (l *List) FocusedEntry() any {
	l.init.Do()
	if i := l.keysOn(); i >= 0 {
		return l.entries[i]
	}
	return nil
}

// keysOn returns the index of the entry the keys are on, or -1 (see
// FocusedEntry).
func (l *List) keysOn() int {
	if l.focused && !l.keysAway && l.focusIndex < len(l.entries) {
		return l.focusIndex
	}
	return -1
}

// SelectFocused selects the focused entry. It scrolls nothing: the list
// scrolls to an entry as the focus moves to it, so with SelectFocus, which
// calls this as the list draws, the wheel and the sliders still scroll away
// from the selected entry.
func (l *List) SelectFocused() {
	if l.focusIndex >= 0 && l.focusIndex < len(l.entries) {
		l.setSelectedEntry(l.entries[l.focusIndex], false)
	}
}

func (l *List) resetFocusIndex() {
	if len(l.entries) > 0 {
		for i := range len(l.entries) {
			if l.entries[i] == l.selectedEntry {
				if i != l.focusIndex {
					l.prevFocusIndex = l.focusIndex
					l.focusIndex = i
				}
				return
			}
		}
		l.focusIndex = 0
	}
}

func (l *List) createWidget() {
	l.grid = NewGridLayout(GridLayoutOpts.Columns(1), GridLayoutOpts.Stretch([]bool{true}, []bool{true}))
	l.container = NewContainer(
		append([]ContainerOpt{
			ContainerOpts.WidgetOpts(Opts.TrackHover(true)),
			ContainerOpts.Layout(l.grid)},
			l.containerOpts...)...,
	)
	l.containerOpts = nil
}

// view returns the scroll container the rows show in.
func (l *List) view() *ScrollContainer { return l.pane.view }

func (l *List) initWidget() {
	l.container.RemoveChildren()

	l.container.GetWidget().setLookMin(l.computedParams.MinSize)

	if l.rows == nil { // made once: the entry widgets stay, validated again in its style
		l.rows = newListRows(l)
		l.rows.changed()
	} else {
		l.rows.restyle()
	}

	viewOpts := []ScrollContainerOpt{
		ScrollContainerOpts.Image(l.computedParams.ScrollContainerImage),
		ScrollContainerOpts.Padding(l.computedParams.ScrollContainerPadding),
	}
	if l.dragToScroll {
		viewOpts = append(viewOpts, ScrollContainerOpts.DragToScroll())
	}
	sliderOpts := scrollbarOpts(l.computedParams.Slider)
	if l.computedParams.DisableDefaultKeys != nil {
		sliderOpts = append(sliderOpts, SliderOpts.DisableDefaultKeys(*l.computedParams.DisableDefaultKeys))
	}
	vertical := l.scrollbars[axisY]
	if l.arrows || l.pages.on { // the arrows take its place, or a page never scrolls
		vertical = ScrollbarNever
	}
	old := l.pane
	l.pane = NewScrollPane(
		ScrollPaneOpts.Content(l.rows),
		ScrollPaneOpts.ScrollContainerOpts(viewOpts...),
		ScrollPaneOpts.SliderOpts(sliderOpts...),
		ScrollPaneOpts.Spacing(*l.computedParams.ControlWidgetSpacing),
		ScrollPaneOpts.VerticalScrollbar(vertical),
		ScrollPaneOpts.HorizontalScrollbar(l.scrollbars[axisX]),
		// The wheel, from a device that gives only its units, scrolls three
		// rows a notch.
		ScrollPaneOpts.WheelStep(func() int { return 3 * l.rows.rowStep() }),
	)
	switch {
	case l.pages.on:
		l.makePageBar()
		l.container.AddChild(l.pane, l.pages.bar)
		l.lookPageBar()
		l.pageWheel()
		l.pages.stale = true // split again in the new look
	case l.arrows:
		l.makeArrows()
		l.container.AddChild(l.arrowButtons[0], l.pane, l.arrowButtons[1])
		l.lookArrows()
	default:
		l.container.AddChild(l.pane)
	}
	l.pane.keepScroll(old) // validated again, as on a change of theme
	l.container.Validate()
}

// SetEntries sets the list's entries, each once: a duplicate is dropped.
// The entry selected stays selected while among them; else the selection
// clears, told as SetSelectedEntry tells.
func (l *List) SetEntries(newEntries []any) {
	l.all = l.normalizeEntries(newEntries)
	l.refilter()
	if l.validated {
		l.rows.changed()
	}
	l.dropGoneSelection()
	l.resetFocusIndex()
}

// UpdateEntry shows the entry again, as it changed: its label, or a widget
// made for it again.
func (l *List) UpdateEntry(entry any) {
	l.init.Do()
	if l.validated {
		l.rows.remake(entry)
	}
	l.pages.stale = true // its height may have changed
}

// RemoveEntry removes entry from the list, if there. The selection stays
// as it was, unless entry was selected: then it clears, told as
// SetSelectedEntry tells.
func (l *List) RemoveEntry(entry any) {
	l.init.Do()
	if entry == nil {
		return
	}
	i := slices.Index(l.all, entry)
	if i < 0 {
		return
	}
	l.all = slices.Delete(l.all, i, i+1)
	l.refilter()
	if l.validated {
		l.rows.changed()
	}
	l.dropGoneSelection()
	l.resetFocusIndex()
}

// dropGoneSelection clears the selection when its entry is no longer one
// of the list's, telling of it.
func (l *List) dropGoneSelection() {
	if l.selectedEntry != nil && !l.holds(l.selectedEntry) {
		l.setSelectedEntry(nil, false)
	}
}

// AddEntry adds entry to the list, unless it is there already: at the end,
// or where it sorts in a sorted list.
func (l *List) AddEntry(entry any) {
	l.init.Do()
	if !l.holds(entry) {
		if l.entrySortFunc != nil {
			index, _ := slices.BinarySearchFunc(l.all, entry, l.entrySortFunc)
			l.all = slices.Insert(l.all, index, entry)
		} else {
			l.all = append(l.all, entry)
		}
		l.refilter()
		if l.validated {
			l.rows.changed()
		}
	}
	l.resetFocusIndex()
}

// Entries returns every entry in the list, those a filter hides too.
func (l *List) Entries() []any {
	l.init.Do()
	return l.all
}

// ShownEntries returns the entries the list shows: all of them, or those
// its filter keeps, in order; with Pages, those of the page shown. Indexes,
// as ScrollToIndex takes, are into them.
func (l *List) ShownEntries() []any {
	l.init.Do()
	return l.entries
}

// SetFilter shows only the entries f keeps, as a search does; nil shows
// every entry. Entries added, removed or set later are filtered too. The
// entry selected stays selected while hidden.
func (l *List) SetFilter(f func(entry any) bool) {
	l.init.Do()
	l.filter = f
	l.refilter()
	if l.validated {
		l.rows.changed()
	}
	l.resetFocusIndex()
}

// setOrder gives the list every entry anew, in a new order, as a table
// sorts its rows: without the checks SetEntries makes, the selection kept.
func (l *List) setOrder(entries []any) {
	l.all = entries
	l.refilter()
	if l.validated {
		l.rows.changed()
	}
	l.dropGoneSelection()
	l.resetFocusIndex()
}

// refilter makes the entries shown those of all the filter keeps, or of
// them the page shown (Pages), split again as the list next updates.
func (l *List) refilter() {
	shown := l.all
	if l.filter != nil {
		shown = make([]any, 0, len(l.all))
		for _, e := range l.all {
			if l.filter(e) {
				shown = append(shown, e)
			}
		}
	}
	if l.pages.on {
		l.pages.filtered, l.pages.stale = shown, true
		shown = l.pages.window()
	}
	l.entries = shown
}

// SelectedEntry returns the entry selected, or nil.
func (l *List) SelectedEntry() any {
	l.init.Do()
	return l.selectedEntry
}

// ScrollToIndex scrolls the list at once, as little as shows the row of
// the entry at index i whole: to the view's bottom from below, to its top
// from above, or to its top for a row taller than the view; a row in view
// stays, and an index out of range scrolls nothing. The list is laid out
// for its entries as they are first, set or filtered just before too.
func (l *List) ScrollToIndex(i int) {
	l.init.Do()
	l.scrollTo = 0
	if i < 0 || i >= len(l.entries) {
		return
	}
	if l.validated {
		PlaceChildren(l.container) // laid out for its entries as they are, set or filtered since it was drawn
	}
	if !l.validated || l.view().ViewRect().Empty() { // not laid out yet: as it first draws
		l.scrollTo = i + 1
		return
	}
	l.prevFocusIndex = l.focusIndex // this scroll wins over a focus move not yet scrolled to
	vrect, crect := l.view().ViewRect(), l.view().ContentRect()
	row := l.rows.rowRect(i)
	top := l.view().ScrollTop
	span := crect.Dy() - vrect.Dy()
	to := scrollTarget(row.Min.Y, row.Max.Y, vrect.Min.Y, vrect.Max.Y, crect.Min.Y, span, top)
	if to != top {
		l.setScrollTop(to)
	}
}

// scrollAsLaidOut scrolls to the entry ScrollToIndex was given before the
// list was laid out, once it is, before it draws.
func (l *List) scrollAsLaidOut() {
	if l.scrollTo != 0 {
		l.ScrollToIndex(l.scrollTo - 1) // which waits again while it isn't
	}
}

// SetSelectedEntry selects entry, telling of a change (EntrySelectedEvent);
// nil clears the selection, and an entry the list doesn't hold changes
// nothing.
func (l *List) SetSelectedEntry(entry any) {
	l.setSelectedEntry(entry, false)
}

func (l *List) setSelectedEntry(e any, user bool) {
	if e != nil && !l.holds(e) {
		return
	}
	if e != l.selectedEntry || (user && *l.computedParams.AllowReselect) {
		l.init.Do()

		prev := l.selectedEntry
		l.selectedEntry = e
		l.resetFocusIndex()

		event.FireNew(l.EntrySelectedEvent, l.GetWidget().Queue(), ListEntrySelectedEventArgs{
			List:          l,
			Entry:         e,
			PreviousEntry: prev,
		})
	}
	if user && l.chosen != nil {
		l.chosen(e)
	}
}

// holds reports whether e is one of the list's entries, shown by its
// filter or not.
func (l *List) holds(e any) bool { return slices.Contains(l.all, e) }

// normalizeEntries returns the entries without duplicates, in their
// order, sorted if the list sorts them.
func (l *List) normalizeEntries(entries []any) []any {
	normalized := make([]any, 0, len(entries))
	seen := make(map[any]bool, len(entries))
	for _, entry := range entries {
		if !seen[entry] {
			seen[entry] = true
			normalized = append(normalized, entry)
		}
	}
	if l.entrySortFunc != nil {
		slices.SortStableFunc(normalized, l.entrySortFunc)
	}
	return normalized
}

// setScrollTop scrolls the rows to t, from 0 at their top to 1 at their
// end; the scrollbar follows.
func (l *List) setScrollTop(t float64) {
	l.init.Do()
	l.view().ScrollTop = t
}

// scrollVisible scrolls toward showing wrect, a row laid out in the
// content, a step a call: along each axis as little as shows it whole, or
// to its start if it is larger than the view that way. Once there, within
// a pixel, it stops scrolling for the focused entry, so the wheel and the
// sliders scroll freely again.
func (l *List) scrollVisible(wrect img.Rectangle) {
	vrect, crect := l.view().ViewRect(), l.view().ContentRect()
	top, left := l.view().ScrollTop, l.view().ScrollLeft
	spanY, spanX := crect.Dy()-vrect.Dy(), crect.Dx()-vrect.Dx()
	toTop := scrollTarget(wrect.Min.Y, wrect.Max.Y, vrect.Min.Y, vrect.Max.Y, crect.Min.Y, spanY, top)
	toLeft := scrollTarget(wrect.Min.X, wrect.Max.X, vrect.Min.X, vrect.Max.X, crect.Min.X, spanX, left)
	if math.Abs(toTop-top)*float64(spanY) < 1 && math.Abs(toLeft-left)*float64(spanX) < 1 {
		l.prevFocusIndex = l.focusIndex // there
		return
	}
	l.view().ScrollTop = scrollClamp(toTop, top)
	l.view().ScrollLeft = scrollClamp(toLeft, left)
}

// scrollTarget returns the scroll along one axis, from 0 to 1, that shows
// the span lo to hi of the content: as little a move from current as shows
// it whole within the view's span vlo to vhi, or its start at the view's if
// it is larger than the view. The content starts at clo and scrolls span
// pixels.
func scrollTarget(lo, hi, vlo, vhi, clo, span int, current float64) float64 {
	if span <= 0 {
		return 0
	}
	target := current
	switch {
	case hi-lo > vhi-vlo || lo < vlo: // larger than the view, or before it
		target = float64(lo-clo) / float64(span)
	case hi > vhi: // after it
		target = float64(hi-(vhi-vlo)-clo) / float64(span)
	}
	return math.Max(0, math.Min(1, target))
}

func scrollClamp(targetScroll, currentScroll float64) float64 {
	const maxScrollStep = 0.1
	minScroll := currentScroll - maxScrollStep
	maxScroll := currentScroll + maxScrollStep
	return math.Max(minScroll, math.Min(targetScroll, maxScroll))
}
