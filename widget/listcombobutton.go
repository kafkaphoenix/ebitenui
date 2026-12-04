package widget

import (
	"image"

	"slices"

	"github.com/ebitenui/ebitenui/event"
	"github.com/ebitenui/ebitenui/input"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

type ListComboButtonParams struct {
	List               *ListParams
	Button             *ButtonParams
	DisableDefaultKeys *bool
	MaxContentHeight   *int
	// ContentWidth is how wide the open list is: ComboWidthButton, the
	// default, ComboWidthContent, or a width in pixels.
	ContentWidth *ComboWidth
}

type ListComboButton struct {
	definedParams  ListComboButtonParams
	computedParams ListComboButtonParams

	EntrySelectedEvent *event.Event

	init       *MultiOnce
	widget     *Widget
	widgetOpts []WidgetOpt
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

type ListComboButtonOpt func(l *ListComboButton)

type ListComboButtonEntrySelectedEventArgs struct {
	Button        *ListComboButton
	Entry         any
	PreviousEntry any
}

type ListComboButtonEntrySelectedHandlerFunc func(args *ListComboButtonEntrySelectedEventArgs)

type ListComboButtonOptions struct {
}

var ListComboButtonOpts ListComboButtonOptions

func NewListComboButton(opts ...ListComboButtonOpt) *ListComboButton {
	l := &ListComboButton{
		EntrySelectedEvent: &event.Event{},

		init:     &MultiOnce{},
		focusMap: make(map[FocusDirection]Focuser),
	}

	l.init.Append(l.createWidget)

	for _, o := range opts {
		o(l)
	}

	return l
}

func (l *ListComboButton) Validate() {
	l.init.Do()
	l.populateComputedParams()

	l.initWidget()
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

func (o ListComboButtonOptions) WidgetOpts(opts ...WidgetOpt) ListComboButtonOpt {
	return func(l *ListComboButton) {
		l.widgetOpts = append(l.widgetOpts, opts...)
	}
}

func (o ListComboButtonOptions) ButtonParams(buttonParams *ButtonParams) ListComboButtonOpt {
	return func(l *ListComboButton) {
		l.definedParams.Button = buttonParams
	}
}

func (o ListComboButtonOptions) ListParams(listParams *ListParams) ListComboButtonOpt {
	return func(l *ListComboButton) {
		l.definedParams.List = listParams
	}
}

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

func (o ListComboButtonOptions) Entries(e []any) ListComboButtonOpt {
	return func(l *ListComboButton) {
		l.entries = slices.CompactFunc(e, func(a any, b any) bool { return a == b })
	}
}

func (o ListComboButtonOptions) InitialEntry(e any) ListComboButtonOpt {
	return func(l *ListComboButton) {
		l.selectedEntry = e
	}
}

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

func (o ListComboButtonOptions) EntrySelectedHandler(f ListComboButtonEntrySelectedHandlerFunc) ListComboButtonOpt {
	return func(l *ListComboButton) {
		l.EntrySelectedEvent.AddHandler(func(args any) {
			if arg, ok := args.(*ListComboButtonEntrySelectedEventArgs); ok {
				f(arg)
			}
		})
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

func (o ListComboButtonOptions) TabOrder(tabOrder int) ListComboButtonOpt {
	return func(sl *ListComboButton) {
		sl.tabOrder = tabOrder
	}
}

func (o ListComboButtonOptions) DisableDefaultKeys(val bool) ListComboButtonOpt {
	return func(sl *ListComboButton) {
		sl.definedParams.DisableDefaultKeys = &val
	}
}

/** Focuser Interface - Start **/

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

func (l *ListComboButton) IsFocused() bool {
	return l.button.button.button.focused
}

func (l *ListComboButton) TabOrder() int {
	return l.tabOrder
}

func (l *ListComboButton) GetFocus(direction FocusDirection) Focuser {
	return l.focusMap[direction]
}

func (l *ListComboButton) AddFocus(direction FocusDirection, focus Focuser) {
	l.focusMap[direction] = focus
}

/** Focuser Interface - End **/

func (l *ListComboButton) FocusNext() {
	if l.list != nil {
		l.SetContentVisible(true)
		l.list.FocusNext()
	}
}

func (l *ListComboButton) FocusPrevious() {
	if l.list != nil {
		l.SetContentVisible(true)
		l.list.FocusPrevious()
	}
}

func (l *ListComboButton) SelectFocused() {
	if l.list != nil {
		l.SetContentVisible(true)
		l.list.SelectFocused()
	}
}

func (l *ListComboButton) GetWidget() *Widget {
	l.init.Do()
	return l.widget
}

func (l *ListComboButton) PreferredSize() (int, int) {
	l.init.Do()
	return l.button.PreferredSize()
}

func (l *ListComboButton) SetLocation(rect image.Rectangle) {
	l.init.Do()
	l.widget.Rect = rect
	l.button.SetLocation(rect)
}

func (l *ListComboButton) SetupInputLayer(layers *input.Layers) {
	l.init.Do()
	l.button.SetupInputLayer(layers)
}

func (l *ListComboButton) Render(screen *ebiten.Image) {
	l.init.Do()

	l.button.Render(screen)
}

func (l *ListComboButton) Update(updObj *UpdateObject) {
	l.init.Do()

	l.widget.Update(updObj) // its own widget: tooltips, hover and the events set on it
	l.button.GetWidget().Disabled = l.widget.Disabled
	l.button.Update(updObj) // the open list takes its actions here
	l.handleActions(updObj.Actions)
}

// handleActions opens the focused combo with Activate, or the Down or Up
// key. Open, it keeps the directions its list leaves, so the focus stays in
// it, and closes with Back.
func (l *ListComboButton) handleActions(actions *Actions) {
	if !l.button.button.button.focused || *l.computedParams.DisableDefaultKeys {
		return
	}
	if !l.ContentVisible() {
		if actions.Take(ActionActivate) || l.widget.Input().KeyJustPressed(ebiten.KeyArrowDown) || l.widget.Input().KeyJustPressed(ebiten.KeyArrowUp) {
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

func (l *ListComboButton) createWidget() {
	l.widget = NewWidget(l.widgetOpts...)
}

func (l *ListComboButton) initWidget() {
	// Its rows fill the open list while they fit, no room kept for the scrollbar.
	listOpts := []ListOpt{ListOpts.VerticalScrollbar(ScrollbarAutoReflow), ListOpts.HorizontalScrollbar(ScrollbarNever), ListOpts.Entries(l.entries), ListOpts.EntryLabelFunc(l.listLabelFunc), ListOpts.EntryWidgetFunc(l.listWidgetFunc)}
	if l.measureLabels {
		listOpts = append(listOpts, ListOpts.MeasureLabels())
	}
	l.list = NewList(listOpts...)
	l.list.definedParams = *l.computedParams.List
	l.list.definedParams.DisableDefaultKeys = l.computedParams.DisableDefaultKeys
	l.list.definedParams.AllowReselect = new(true)
	l.list.GetWidget().parent = l.widget
	l.list.Validate()
	btnOpts := []ButtonOpt{
		ButtonOpts.Graphic(l.computedParams.Button.GraphicImage),
		ButtonOpts.Image(l.computedParams.Button.Image),
		ButtonOpts.Text("", l.computedParams.Button.TextFace, l.computedParams.Button.TextColor),
	}
	if l.computedParams.Button.MinSize != nil {
		btnOpts = append(btnOpts, ButtonOpts.WidgetOpts(WidgetOpts.MinSize(l.computedParams.Button.MinSize.X, l.computedParams.Button.MinSize.Y)))
	}
	if l.computedParams.Button.TextPadding != nil {
		btnOpts = append(btnOpts, ButtonOpts.TextPadding(l.computedParams.Button.TextPadding))
	}

	l.button = NewSelectComboButton(
		SelectComboButtonOpts.ComboButtonOpts(
			ComboButtonOpts.Content(l.list),
			ComboButtonOpts.MaxContentHeight(*l.computedParams.MaxContentHeight),
			ComboButtonOpts.ContentWidth(*l.computedParams.ContentWidth),
			ComboButtonOpts.ButtonOpts(btnOpts...),
		),
		SelectComboButtonOpts.EntryLabelFunc(l.buttonLabelFunc),
	)
	l.button.GetWidget().parent = l.widget
	l.button.Validate()

	l.button.EntrySelectedEvent.AddHandler(func(args any) {
		if a, ok := args.(*SelectComboButtonEntrySelectedEventArgs); ok {
			l.EntrySelectedEvent.Fire(&ListComboButtonEntrySelectedEventArgs{
				Button:        l,
				Entry:         a.Entry,
				PreviousEntry: a.PreviousEntry,
			})
		}
	})

	l.list.EntrySelectedEvent.AddHandler(func(args any) {
		if a, ok := args.(*ListEntrySelectedEventArgs); ok {
			l.SetContentVisible(false)
			l.SetSelectedEntry(a.Entry)
		}
	})

	if l.selectedEntry != nil {
		l.button.SetSelectedEntry(l.selectedEntry)
		l.list.setSelectedEntry(l.selectedEntry, false)
	} else if len(l.list.entries) > 0 {
		firstEntry := l.list.entries[0]
		l.button.SetSelectedEntry(firstEntry)
		l.list.SetSelectedEntry(firstEntry)
	}
}

func (l *ListComboButton) SetSelectedEntry(e any) {
	l.init.Do()
	l.selectedEntry = e
	if l.button != nil && l.list != nil {
		l.button.SetSelectedEntry(e)
		l.list.setSelectedEntry(e, false)
	}
}

func (l *ListComboButton) SelectedEntry() any {
	l.init.Do()
	if l.button == nil {
		return l.selectedEntry
	}
	return l.button.SelectedEntry()
}

func (l *ListComboButton) SetContentVisible(v bool) {
	if l.list != nil {
		l.init.Do()
		l.list.Focus(v)
		l.button.SetContentVisible(v)
		if !v {
			l.list.resetFocusIndex()
		}
	}
}

func (l *ListComboButton) ContentVisible() bool {
	l.init.Do()
	if l.button == nil {
		return false
	}
	return l.button.ContentVisible()
}

func (l *ListComboButton) Label() string {
	l.init.Do()
	if l.button == nil {
		return ""
	}
	return l.button.Label()
}
