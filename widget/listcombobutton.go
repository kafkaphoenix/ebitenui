package widget

import (
	"image"

	"github.com/ebitenui/ebitenui/event"
	"github.com/ebitenui/ebitenui/input"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

// ListComboButtonParams are a list combo button's look and behavior: its
// open list's and its button's, its keys, and the open list's greatest
// height and width. A field left nil takes its theme's
// (Theme.ListComboButtonTheme), then the default. The open list selects
// only the entry chosen, never the one its focus moves to (its
// SelectFocus is off).
type ListComboButtonParams struct {
	List               *ListParams
	Button             *ButtonParams
	DisableDefaultKeys *bool
	MaxContentHeight   *int
	// ContentWidth is how wide the open list is: ComboWidthButton, the
	// default, ComboWidthContent, or a width in pixels.
	ContentWidth *ComboWidth
}

// ListComboButton is a button showing the entry selected, which opens a
// list of the entries to choose another: by a click, or by the keys and a
// gamepad while it has the focus.
type ListComboButton struct {
	definedParams  ListComboButtonParams
	computedParams ListComboButtonParams

	EntrySelectedEvent *event.Event

	init       *multiOnce
	widget     *Widget
	widgetOpts []Opt
	entries    []any

	button          *SelectComboButton
	list            *List
	buttonLabelFunc SelectComboButtonEntryLabelFunc
	listLabelFunc   ListEntryLabelFunc
	listWidgetFunc  ListEntryWidgetFunc
	measureLabels   bool

	selectedEntry any

	tabOrder int
	focusMap map[FocusDirection]Focuser
}

// ListComboButtonOpt is an option of NewListComboButton: it configures the
// combo button.
type ListComboButtonOpt func(l *ListComboButton)

// ListComboButtonEntrySelectedEventArgs are the arguments of a list combo
// button's EntrySelectedEvent: the combo button, the entry selected and the
// one before.
type ListComboButtonEntrySelectedEventArgs struct {
	Button        *ListComboButton
	Entry         any
	PreviousEntry any
}

// ListComboButtonEntrySelectedHandlerFunc is a function told of a list
// combo button's entry selected (ListComboButtonOpts.EntrySelectedHandler).
type ListComboButtonEntrySelectedHandlerFunc func(args *ListComboButtonEntrySelectedEventArgs)

// ListComboButtonOptions is the type of ListComboButtonOpts, whose methods
// are the options of NewListComboButton.
type ListComboButtonOptions struct {
}

// ListComboButtonOpts holds the options of NewListComboButton.
var ListComboButtonOpts ListComboButtonOptions

// NewListComboButton makes a list combo button with the given options; its
// look comes from its options, then its UI's theme. Without InitialEntry it
// shows the first entry, selected.
func NewListComboButton(opts ...ListComboButtonOpt) *ListComboButton {
	l := &ListComboButton{
		EntrySelectedEvent: &event.Event{},

		init:     &multiOnce{},
		focusMap: make(map[FocusDirection]Focuser),
	}

	l.init.Append(l.createWidget)

	for _, o := range opts {
		o(l)
	}

	return l
}

// Validate gives the list and the button their look, from the options,
// then the theme.
func (l *ListComboButton) Validate() {
	l.init.Do()
	l.populateComputedParams()
	p := l.computedParams
	l.list.definedParams = *p.List
	l.list.definedParams.DisableDefaultKeys = p.DisableDefaultKeys
	l.list.definedParams.SelectFocus = new(false) // the button shows the entry chosen (list.chosen)
	combo := l.button.button
	combo.maxContentHeight, combo.contentWidth = *p.MaxContentHeight, *p.ContentWidth
	combo.button.definedParams = *p.Button // the whole look
	l.button.Validate()
}

func (l *ListComboButton) populateComputedParams() {
	defaults := &ListComboButtonParams{MaxContentHeight: new(200), DisableDefaultKeys: new(false), ContentWidth: new(ComboWidthButton)}
	button, list := &ButtonParams{}, &ListParams{}
	var themed ListComboButtonParams
	if theme := l.GetWidget().GetTheme(); theme != nil {
		button.TextFace, list.EntryFace = theme.DefaultFace, theme.DefaultFace
		if theme.ListComboButtonTheme != nil {
			themed = *theme.ListComboButtonTheme
		}
	}
	d := l.definedParams
	l.computedParams = ListComboButtonParams{
		Button:             d.Button.over(themed.Button.over(button)),
		List:               d.List.over(themed.List.over(list)),
		DisableDefaultKeys: first(d.DisableDefaultKeys, themed.DisableDefaultKeys, defaults.DisableDefaultKeys),
		MaxContentHeight:   first(d.MaxContentHeight, themed.MaxContentHeight, defaults.MaxContentHeight),
		ContentWidth:       first(d.ContentWidth, themed.ContentWidth, defaults.ContentWidth),
	}
}

// WidgetOpts sets the options of the combo button's widget.
func (o ListComboButtonOptions) WidgetOpts(opts ...Opt) ListComboButtonOpt {
	return func(l *ListComboButton) {
		l.widgetOpts = append(l.widgetOpts, opts...)
	}
}

// ButtonParams sets the look of the combo button's button.
func (o ListComboButtonOptions) ButtonParams(buttonParams *ButtonParams) ListComboButtonOpt {
	return func(l *ListComboButton) {
		l.definedParams.Button = buttonParams
	}
}

// ListParams sets the look of the open list.
func (o ListComboButtonOptions) ListParams(listParams *ListParams) ListComboButtonOpt {
	return func(l *ListComboButton) {
		l.definedParams.List = listParams
	}
}

// Text sets the face, graphic and colors of the button's text.
func (o ListComboButtonOptions) Text(face *text.Face, image *GraphicImage, color *ButtonTextColor) ListComboButtonOpt {
	return func(l *ListComboButton) {
		if l.definedParams.Button == nil {
			l.definedParams.Button = &ButtonParams{}
		}
		l.definedParams.Button.GraphicImage = image
		l.definedParams.Button.TextColor = color
		l.definedParams.Button.TextFace = face
	}
}

// Entries sets the entries to choose from, each once; the list keeps its
// own copy.
func (o ListComboButtonOptions) Entries(e []any) ListComboButtonOpt {
	return func(l *ListComboButton) {
		l.entries = e
	}
}

// InitialEntry sets the entry selected as the combo button is made, shown
// and not told of; without it, the first entry.
func (o ListComboButtonOptions) InitialEntry(e any) ListComboButtonOpt {
	return func(l *ListComboButton) {
		l.selectedEntry = e
	}
}

// EntryLabelFunc sets the functions giving an entry's label on the button
// and in the open list; the button's is given nil while no entry is
// selected.
func (o ListComboButtonOptions) EntryLabelFunc(button SelectComboButtonEntryLabelFunc, list ListEntryLabelFunc) ListComboButtonOpt {
	return func(l *ListComboButton) {
		l.buttonLabelFunc = button
		l.listLabelFunc = list
	}
}

// EntryWidgetFunc shows each entry of the open list as a widget f returns,
// in place of the list's label (see ListOptions.EntryWidgetFunc). The button
// still shows its label for the selected entry.
func (o ListComboButtonOptions) EntryWidgetFunc(f ListEntryWidgetFunc) ListComboButtonOpt {
	return func(l *ListComboButton) {
		l.listWidgetFunc = f
	}
}

// EntrySelectedHandler sets a function told of the entry selected
// (EntrySelectedEvent).
func (o ListComboButtonOptions) EntrySelectedHandler(f ListComboButtonEntrySelectedHandlerFunc) ListComboButtonOpt {
	return func(l *ListComboButton) {
		l.EntrySelectedEvent.AddHandler(event.WrapHandler(f))
	}
}

// MeasureLabels has the list measure every entry's label as it is made
// and as its entries change (ListOpts.MeasureLabels), so the open list is
// as wide as its widest entry from the first time it opens. As there, at
// most ListMeasureLabelsMax entries: with more, it panics as its list is
// made or given them. Keep it to short choices.
func (o ListComboButtonOptions) MeasureLabels() ListComboButtonOpt {
	return func(l *ListComboButton) {
		l.measureLabels = true
	}
}

// MaxContentHeight sets the greatest height of the open list, in pixels;
// 200 by default.
func (o ListComboButtonOptions) MaxContentHeight(h int) ListComboButtonOpt {
	return func(c *ListComboButton) {
		c.definedParams.MaxContentHeight = &h
	}
}

// ContentWidth sets how wide the open list is: ComboWidthButton, the
// default, ComboWidthContent, or a width in pixels.
func (o ListComboButtonOptions) ContentWidth(w ComboWidth) ListComboButtonOpt {
	return func(c *ListComboButton) {
		c.definedParams.ContentWidth = &w
	}
}

// TabOrder sets the combo button's place in the focus order; below 0 it
// takes no focus.
func (o ListComboButtonOptions) TabOrder(tabOrder int) ListComboButtonOpt {
	return func(sl *ListComboButton) {
		sl.tabOrder = tabOrder
	}
}

// DisableDefaultKeys sets whether the focused combo button and its open
// list leave the keys and a gamepad alone; by default Activate or the Open
// command opens the list, Back closes it, and the list's keys move through
// its entries.
func (o ListComboButtonOptions) DisableDefaultKeys(val bool) ListComboButtonOpt {
	return func(sl *ListComboButton) {
		sl.definedParams.DisableDefaultKeys = &val
	}
}

/** Focuser Interface - Start **/

// Focus gives the combo button the focus, or takes it away, closing the
// list.
func (l *ListComboButton) Focus(focused bool) {
	l.init.Do()
	if focused != l.button.button.button.focused { // a change of the focus only
		l.GetWidget().FireFocusEvent(l, focused, image.Point{-1, -1})
	}
	l.button.button.button.focused = focused
	if !focused {
		l.SetContentVisible(false)
	}
}

// IsFocused reports whether the combo button has the focus.
func (l *ListComboButton) IsFocused() bool {
	l.init.Do()
	return l.button.button.button.focused
}

// TabOrder returns the combo button's place in the focus order.
func (l *ListComboButton) TabOrder() int {
	return l.tabOrder
}

// GetFocus returns the widget the focus moves to from the combo button in
// direction, as AddFocus set it, or nil.
func (l *ListComboButton) GetFocus(direction FocusDirection) Focuser {
	return l.focusMap[direction]
}

// AddFocus sets the widget the focus moves to from the combo button in
// direction.
func (l *ListComboButton) AddFocus(direction FocusDirection, focus Focuser) {
	l.focusMap[direction] = focus
}

/** Focuser Interface - End **/

// FocusNext opens the list and moves its focus to the next entry.
func (l *ListComboButton) FocusNext() {
	if l.list != nil {
		l.SetContentVisible(true)
		l.list.FocusNext()
	}
}

// FocusPrevious opens the list and moves its focus to the entry before.
func (l *ListComboButton) FocusPrevious() {
	if l.list != nil {
		l.SetContentVisible(true)
		l.list.FocusPrevious()
	}
}

// SelectFocused chooses the entry focused in the list, as Activate there
// does: the list closes and the button shows it.
func (l *ListComboButton) SelectFocused() {
	l.init.Do()
	if i := l.list.focusIndex; i >= 0 && i < len(l.list.entries) {
		l.choose(l.list.entries[i])
	}
}

// FocusedEntry returns the entry the open list's keys are on
// (List.FocusedEntry), or nil while the list is closed.
func (l *ListComboButton) FocusedEntry() any {
	l.init.Do()
	return l.list.FocusedEntry()
}

// choose closes the list and shows e on the button, as the player chose
// it there.
func (l *ListComboButton) choose(e any) {
	l.SetContentVisible(false)
	l.SetSelectedEntry(e)
}

// GetWidget returns the combo button's widget.
func (l *ListComboButton) GetWidget() *Widget {
	l.init.Do()
	return l.widget
}

// GetDropTargets returns the drop targets the button is and its open list
// holds: the widgets of its entries in view (EntryWidgetFunc).
func (l *ListComboButton) GetDropTargets() []HasWidget {
	l.init.Do()
	return l.button.button.appendHeldDropTargets(appendDropTarget(nil, l))
}

func (l *ListComboButton) takesPointerAt(x, y int) bool { return takesPointer(l.button, x, y) }

// PreferredSize is the preferred size of the combo button's button, at
// least its widget's minimum size.
func (l *ListComboButton) PreferredSize() (int, int) {
	l.init.Do()
	return l.widget.atLeastMin(l.button.PreferredSize())
}

// SetLocation places the combo button in rect.
func (l *ListComboButton) SetLocation(rect image.Rectangle) {
	l.init.Do()
	l.widget.Rect = rect
	l.button.SetLocation(rect)
}

// SetupInputLayer adds the input layers of the combo button's button and
// open list.
func (l *ListComboButton) SetupInputLayer(layers *input.Layers) {
	l.init.Do()
	l.button.SetupInputLayer(layers)
}

// Render draws the combo button and, while open, its list, over the UI's
// other widgets.
func (l *ListComboButton) Render(screen *ebiten.Image) {
	l.init.Do()

	l.button.Render(screen)
}

// Update updates the combo button and its open list, and opens and closes
// the list by the keys and a gamepad while it has the focus.
func (l *ListComboButton) Update(updObj *UpdateObject) {
	l.init.Do()

	l.widget.Update(updObj)                              // its own widget: tooltips, hover and the events set on it
	l.button.button.button.keysAway = l.ContentVisible() // the open list takes Press, choosing
	l.button.Update(updObj)                              // the open list takes its actions here
	l.handleActions(updObj.Actions)
}

// handleActions opens the focused combo with Activate, or the Open command,
// the Down or Up key by default. Open, it keeps the directions its list
// leaves, so the focus stays in it, and closes with Back.
func (l *ListComboButton) handleActions(actions *Actions) {
	if !l.button.button.button.focused || *l.computedParams.DisableDefaultKeys {
		return
	}
	if !l.ContentVisible() {
		if actions.Take(ActionActivate) || l.widget.Input().CommandJustPressed(input.CommandOpen) {
			l.SetContentVisible(true)
		}
		return
	}
	for _, d := range [...]Action{ActionUp, ActionDown, ActionLeft, ActionRight} {
		actions.Take(d)
	}
	if actions.Take(ActionBack) {
		l.SetContentVisible(false)
	}
}

// createWidget makes the widget, its list and its button, their look to
// come as it is validated, and shows the entry chosen first.
func (l *ListComboButton) createWidget() {
	l.widget = NewWidget(l.widgetOpts...)
	l.widgetOpts = nil
	// Its rows fill the open list while they fit, no room kept for the scrollbar.
	listOpts := []ListOpt{ListOpts.VerticalScrollbar(ScrollbarAutoReflow), ListOpts.HorizontalScrollbar(ScrollbarNever), ListOpts.Entries(l.entries), ListOpts.EntryLabelFunc(l.listLabelFunc), ListOpts.EntryWidgetFunc(l.listWidgetFunc)}
	if l.measureLabels {
		listOpts = append(listOpts, ListOpts.MeasureLabels())
	}
	l.list = NewList(listOpts...)
	l.button = NewSelectComboButton(
		SelectComboButtonOpts.ComboButtonOpts(
			ComboButtonOpts.Content(l.list),
			ComboButtonOpts.ButtonOpts(ButtonOpts.Graphic(nil), ButtonOpts.Text("", nil, nil)),
		),
		SelectComboButtonOpts.EntryLabelFunc(l.buttonLabelFunc),
	)
	// Its parts pass on the menus, tooltips and drags of the widgets in its
	// list (EntryWidgetFunc), not their focus: it is the focuser, telling
	// its own.
	l.button.GetWidget().setParent(l.widget)
	l.button.GetWidget().passEventsButFocusTo(l.widget)

	l.button.EntrySelectedEvent.AddHandler(event.WrapHandler(func(a *SelectComboButtonEntrySelectedEventArgs) {
		event.FireNew(l.EntrySelectedEvent, l.GetWidget().Queue(), ListComboButtonEntrySelectedEventArgs{
			Button:        l,
			Entry:         a.Entry,
			PreviousEntry: a.PreviousEntry,
		})
	}))

	// The player's choice in the list, the entry selected too, closes it
	// and shows on the button; a selection made in code sets both itself
	// (SetSelectedEntry).
	l.list.chosen = l.choose

	if l.selectedEntry == nil && len(l.list.entries) > 0 {
		l.selectedEntry = l.list.entries[0]
	}
	if l.selectedEntry != nil { // InitialEntry's, or the first: shown, not told
		l.button.showEntry(l.selectedEntry)
		l.list.selectedEntry = l.selectedEntry
	}
}

// SetSelectedEntry selects e, shown on the button and in the list, telling
// of a change (EntrySelectedEvent); nil clears the selection, and an entry
// the list doesn't hold changes nothing.
func (l *ListComboButton) SetSelectedEntry(e any) {
	l.init.Do()
	if e != nil && !l.list.holds(e) {
		return
	}
	l.selectedEntry = e
	l.button.SetSelectedEntry(e)
	l.list.setSelectedEntry(e, false)
}

// SetEntries sets the entries to choose from, each once, as Entries does;
// the list keeps its own copy. The entry selected stays selected while
// among them; else the first is, as when the combo button is made, or
// none without entries, told as SetSelectedEntry tells.
func (l *ListComboButton) SetEntries(e []any) {
	l.init.Do()
	l.list.SetEntries(e)
	if s := l.SelectedEntry(); s == nil || !l.list.holds(s) {
		var next any
		if len(l.list.all) > 0 {
			next = l.list.all[0]
		}
		l.SetSelectedEntry(next)
	}
}

// SelectedEntry returns the entry selected.
func (l *ListComboButton) SelectedEntry() any {
	l.init.Do()
	return l.button.SelectedEntry()
}

// SetContentVisible opens the list, focused, or closes it.
func (l *ListComboButton) SetContentVisible(v bool) {
	l.init.Do()
	l.list.Focus(v)
	l.button.SetContentVisible(v)
	if !v {
		l.list.resetFocusIndex()
	}
}

// ContentVisible reports whether the list is open.
func (l *ListComboButton) ContentVisible() bool {
	l.init.Do()
	return l.button.ContentVisible()
}

// Label returns the label the button shows.
func (l *ListComboButton) Label() string {
	l.init.Do()
	return l.button.Label()
}
