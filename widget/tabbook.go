package widget

import (
	"image"
	"slices"

	"github.com/ebitenui/ebitenui/event"
	"github.com/ebitenui/ebitenui/input"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

// TabBookParams are a tab book's look: its tab buttons', the room between
// the buttons, between them and the pages, and around the pages. A field
// left nil takes its theme's (Theme.TabbookTheme), then the default.
type TabBookParams struct {
	TabButton      *ButtonParams
	TabSpacing     *int
	ContentSpacing *int
	ContentPadding *Insets
}

// TabBook shows one of its tabs' pages at a time, with a button for each
// tab to show it; the keys and a gamepad turn the tabs while it holds the
// focus.
type TabBook struct {
	definedParams  TabBookParams
	computedParams TabBookParams

	TabSelectedEvent *event.Event

	tabs          []*TabBookTab
	containerOpts []ContainerOpt
	tabPosition   TabPosition

	init         *multiOnce
	container    *Container
	btnContainer *Container
	btnRow       *RowLayout
	gridLayout   *GridLayout
	padding      Insets // the pages' padding, ContentPadding's

	// A row of buttons' bar, its grid, the view they scroll in, the arrows
	// either side, and whether they overflow it (tabbook_strip.go); nil for
	// a column of them.
	strip       *Container
	stripGrid   *GridLayout
	tabView     *ScrollContainer
	arrows      [2]*Button
	overflows   bool
	tabToButton map[*TabBookTab]*Button
	flipBook    *FlipBook
	tab         *TabBookTab
	initialTab  *TabBookTab
	tabInView   bool // the strip scrolled to the tab shown: false until it is laid out
}

// TabBookOpt is an option of NewTabBook: it configures the tab book.
type TabBookOpt func(t *TabBook)

// TabPosition is where a TabBook's tab buttons run beside its pages.
type TabPosition int

const (
	// TabPositionTop runs the buttons in a row above the pages, the default.
	TabPositionTop TabPosition = iota
	// TabPositionBottom runs them in a row below the pages.
	TabPositionBottom
	// TabPositionLeft runs them in a column left of the pages, each as wide as
	// the widest.
	TabPositionLeft
	// TabPositionRight runs them in a column right of the pages, each as wide
	// as the widest.
	TabPositionRight
)

// vertical reports whether the buttons run in a column.
func (p TabPosition) vertical() bool { return p == TabPositionLeft || p == TabPositionRight }

// first reports whether the buttons come before the pages: above or left
// of them.
func (p TabPosition) first() bool { return p == TabPositionTop || p == TabPositionLeft }

// TabBookOptions is the type of TabBookOpts, whose methods are the options
// of NewTabBook.
type TabBookOptions struct {
}

// TabBookOpts holds the options of NewTabBook.
var TabBookOpts TabBookOptions

// NewTabBook makes a tab book with the given options. Its look comes from
// its options, then its UI's theme; Validate panics without a tab or a look
// it needs.
func NewTabBook(opts ...TabBookOpt) *TabBook {
	t := &TabBook{
		TabSelectedEvent: &event.Event{},

		init:        &multiOnce{},
		tabToButton: map[*TabBookTab]*Button{},
	}

	t.init.Append(t.createWidget)

	for _, o := range opts {
		o(t)
	}

	return t
}

// Validate takes the tab book's look from its options, its theme and the
// defaults, and gives it to its buttons and pages. It panics without a tab,
// or without the buttons' face, idle text color, or Idle and Pressed
// images.
func (t *TabBook) Validate() {
	t.init.Do()
	t.populateComputedParams()
	if len(t.tabs) == 0 {
		panic("TabBook: At least one tab is required.")
	}
	if t.computedParams.TabButton.TextColor.Idle == nil {
		panic("TabBook: TabButtonText Color.Idle is required.")
	}
	if t.computedParams.TabButton.TextFace == nil {
		panic("TabBook: TabButtonText Font Face is required.")
	}
	if t.computedParams.TabButton.Image == nil {
		panic("TabBook: TabButtonImage is required.")
	}
	if t.computedParams.TabButton.Image.Idle == nil {
		panic("TabBook: TabButtonImage.Idle is required.")
	}
	if t.computedParams.TabButton.Image.Pressed == nil {
		panic("TabBook: TabButtonImage.Pressed is required.")
	}

	p := t.computedParams
	if t.tabPosition.vertical() {
		t.gridLayout.columnSpacing = *p.ContentSpacing
	} else {
		t.gridLayout.rowSpacing = *p.ContentSpacing
	}
	t.btnRow.spacing = *p.TabSpacing
	t.padding = *p.ContentPadding
	for tab, b := range t.tabToButton {
		b.definedParams = *p.TabButton // the whole look, the tab's own image over its graphic
		b.definedParams.GraphicImage = first(tab.image, p.TabButton.GraphicImage)
	}
	if t.tabView != nil {
		t.lookArrows()
	}
	for _, tab := range t.tabs {
		if tab != t.tab { // the one shown, as the flip book's page
			tab.Validate()
		}
	}
	t.container.Validate()
	t.container.RequestRelayout()
}

// earlyParams computes the tab book's params from its options and the
// theme that reaches it, if it isn't validated yet, as before it joins a
// UI.
func (t *TabBook) earlyParams() {
	if t.computedParams.ContentSpacing == nil {
		t.populateComputedParams()
	}
}

func (t *TabBook) populateComputedParams() {
	button := &ButtonParams{TextColor: &ButtonTextColor{}}
	var themed TabBookParams
	if theme := t.GetWidget().GetTheme(); theme != nil {
		button.TextFace, button.TextColor.Idle = theme.DefaultFace, theme.DefaultTextColor
		if theme.TabbookTheme != nil {
			themed = *theme.TabbookTheme
		}
	}
	d := t.definedParams
	t.computedParams = TabBookParams{
		TabButton:      d.TabButton.over(themed.TabButton.over(button)),
		TabSpacing:     first(d.TabSpacing, themed.TabSpacing, new(0)),
		ContentSpacing: first(d.ContentSpacing, themed.ContentSpacing, new(0)),
		ContentPadding: first(d.ContentPadding, themed.ContentPadding, &Insets{}),
	}
}

// ContainerOpts sets the options of the container holding the tab book's
// buttons and pages.
func (o TabBookOptions) ContainerOpts(opts ...ContainerOpt) TabBookOpt {
	return func(t *TabBook) {
		t.containerOpts = append(t.containerOpts, opts...)
	}
}

// ContentPadding sets the room around the pages.
func (o TabBookOptions) ContentPadding(contentPadding *Insets) TabBookOpt {
	return func(t *TabBook) {
		t.definedParams.ContentPadding = contentPadding
	}
}

// TabButtonImage sets the images of the tab buttons; Idle and Pressed are
// required, here or by the theme.
func (o TabBookOptions) TabButtonImage(buttonImages *ButtonImage) TabBookOpt {
	return func(t *TabBook) {
		if t.definedParams.TabButton == nil {
			t.definedParams.TabButton = &ButtonParams{}
		}
		t.definedParams.TabButton.Image = buttonImages
	}
}

// TabButtonSpacing sets the room between the tab buttons.
func (o TabBookOptions) TabButtonSpacing(s int) TabBookOpt {
	return func(t *TabBook) {
		t.definedParams.TabSpacing = &s
	}
}

// TabButtonText sets the face and colors of the tab buttons' labels; a face
// and an idle color are required, here or by the theme.
func (o TabBookOptions) TabButtonText(face *text.Face, color *ButtonTextColor) TabBookOpt {
	return func(t *TabBook) {
		if t.definedParams.TabButton == nil {
			t.definedParams.TabButton = &ButtonParams{}
		}
		t.definedParams.TabButton.TextFace = face
		t.definedParams.TabButton.TextColor = color
	}
}

// TabButtonTextPadding sets the room around the tab buttons' labels.
func (o TabBookOptions) TabButtonTextPadding(textPadding *Insets) TabBookOpt {
	return func(t *TabBook) {
		if t.definedParams.TabButton == nil {
			t.definedParams.TabButton = &ButtonParams{}
		}
		t.definedParams.TabButton.TextPadding = textPadding
	}
}

// TabButtonMinSize sets the least size of the tab buttons.
func (o TabBookOptions) TabButtonMinSize(minSize *image.Point) TabBookOpt {
	return func(t *TabBook) {
		if t.definedParams.TabButton == nil {
			t.definedParams.TabButton = &ButtonParams{}
		}
		t.definedParams.TabButton.MinSize = minSize
	}
}

// ContentSpacing sets the room between the tab buttons and the pages.
func (o TabBookOptions) ContentSpacing(s int) TabBookOpt {
	return func(t *TabBook) {
		t.definedParams.ContentSpacing = &s
	}
}

// TabPosition sets where the tab buttons run: in a row above or below the
// pages, or in a column left or right of them. Above, by default.
func (o TabBookOptions) TabPosition(p TabPosition) TabBookOpt {
	return func(t *TabBook) {
		t.tabPosition = p
	}
}

// Tabs adds tabs to the tab book, in order; at least one is required.
func (o TabBookOptions) Tabs(tabs ...*TabBookTab) TabBookOpt {
	return func(t *TabBook) {
		t.tabs = append(t.tabs, tabs...)
	}
}

// InitialTab sets the tab the book opens on, unless disabled: then it opens
// on its first enabled tab, as without one.
func (o TabBookOptions) InitialTab(tab *TabBookTab) TabBookOpt {
	return func(t *TabBook) {
		t.initialTab = tab
	}
}

// TabSelectedHandler sets a function told of the tab shown changed
// (TabSelectedEvent).
func (o TabBookOptions) TabSelectedHandler(f TabBookTabSelectedHandlerFunc) TabBookOpt {
	return func(t *TabBook) {
		t.TabSelectedEvent.AddHandler(event.WrapHandler(f))
	}
}

// GetWidget returns the widget of the tab book's container.
func (t *TabBook) GetWidget() *Widget {
	t.init.Do()
	return t.container.GetWidget()
}

func (t *TabBook) takesPointerAt(x, y int) bool { return takesPointer(t.container, x, y) }

// PreferredSize is room for the largest page and the buttons, beside the
// pages or above or below them, ContentSpacing apart.
func (t *TabBook) PreferredSize() (int, int) {
	t.init.Do()
	t.earlyParams()
	x, y := t.container.PreferredSize()
	bcX, bcY := t.btnContainer.PreferredSize()
	spacing := *t.computedParams.ContentSpacing
	for tab := range t.tabs {
		tx, ty := t.tabs[tab].PreferredSize()
		if t.tabPosition.vertical() {
			tx += bcX + spacing
		} else {
			ty += bcY + spacing
		}
		x, y = max(x, tx), max(y, ty)
	}
	return x, y
}

// SetLocation places the tab book in rect.
func (t *TabBook) SetLocation(rect image.Rectangle) {
	t.init.Do()
	t.container.SetLocation(rect)
}

// RequestRelayout marks the tab book to be laid out again.
func (t *TabBook) RequestRelayout() {
	t.init.Do()
	t.container.RequestRelayout()
}

// SetupInputLayer adds the input layers of the tab book's buttons and the
// page shown.
func (t *TabBook) SetupInputLayer(layers *input.Layers) {
	t.init.Do()
	t.container.SetupInputLayer(layers)
}

// GetDropTargets returns the drop targets the tab book, its buttons and
// the page shown are and hold.
func (t *TabBook) GetDropTargets() []HasWidget {
	t.init.Do()
	return t.container.appendChildDropTargets(appendDropTarget(nil, t))
}

// GetFocusers returns the tabs' buttons and what the open tab holds that
// takes the focus.
func (t *TabBook) GetFocusers() []Focuser {
	t.init.Do()
	return t.container.GetFocusers()
}

// Render draws the tab book's buttons, enabled as their tabs are, in their
// strip fitted to them, and the page shown.
func (t *TabBook) Render(screen *ebiten.Image) {
	t.init.Do()
	t.enableButtons()
	t.fitStrip()
	t.container.Render(screen)
}

// Update updates the tab book's buttons and the page shown, and turns the
// tabs by the PreviousTab and NextTab actions while it holds the focus.
func (t *TabBook) Update(updObj *UpdateObject) {
	t.init.Do()
	t.container.Update(updObj)
	if t.GetWidget().holdsFocus() { // after what it holds, so a tab book inside it turns first
		if updObj.Actions.Take(ActionPreviousTab) {
			t.turn(-1)
		}
		if updObj.Actions.Take(ActionNextTab) {
			t.turn(1)
		}
	}
}

// enableButtons enables each tab's button as its tab is, as the tab book
// draws: a tab disabled after the update, or a tab book drawn before its
// first, shows so; a click or the keys pass a disabled tab by its own
// Disabled.
func (t *TabBook) enableButtons() {
	for tab, b := range t.tabToButton {
		b.GetWidget().Disabled = tab.Disabled
	}
}

// turn shows the tab dir from the one shown, round, past disabled ones,
// keeping the focus in the tab book: on the new tab's button if a tab's
// button had it, else on the first widget in its page that takes the
// focus, or its button when none does.
func (t *TabBook) turn(dir int) {
	n := len(t.tabs)
	at := slices.Index(t.tabs, t.tab)
	for step := 1; step < n; step++ {
		tab := t.tabs[((at+dir*step)%n+n)%n]
		if tab.Disabled {
			continue
		}
		onButtons := t.buttonFocused()
		t.SetTab(tab)
		var f Focuser = t.tabToButton[tab]
		if fs := tab.GetFocusers(); !onButtons && len(fs) > 0 {
			f = fs[0]
		}
		f.Focus(true)
		return
	}
}

// buttonFocused reports whether one of the tabs' buttons has the focus.
func (t *TabBook) buttonFocused() bool {
	for _, b := range t.tabToButton {
		if b.IsFocused() {
			return true
		}
	}
	return false
}

// createWidget lays the buttons and the pages out in a grid: one column
// with the buttons above or below the pages, or one row with them beside
// the pages, which take the room left. Its buttons, in a radio group, get
// their look as it is validated; it shows the tab chosen first.
func (t *TabBook) createWidget() {
	stretch := []bool{false, true} // the buttons, then the pages
	if !t.tabPosition.first() {
		stretch = []bool{true, false}
	}
	direction, buttonLayout := DirectionHorizontal, RowLayoutData{}
	if t.tabPosition.vertical() {
		t.gridLayout = NewGridLayout(GridLayoutOpts.Columns(2), GridLayoutOpts.Stretch(stretch, []bool{true}))
		direction, buttonLayout = DirectionVertical, RowLayoutData{Stretch: true} // as wide as the widest
	} else {
		t.gridLayout = NewGridLayout(GridLayoutOpts.Columns(1), GridLayoutOpts.Stretch([]bool{true}, stretch))
	}
	t.container = NewContainer(append(t.containerOpts, []ContainerOpt{ContainerOpts.Layout(t.gridLayout)}...)...)
	t.containerOpts = nil

	t.btnRow = NewRowLayout(RowLayoutOpts.Direction(direction))
	t.btnContainer = NewContainer(ContainerOpts.Layout(t.btnRow))
	elements := t.makeTabButtons(buttonLayout)

	t.flipBook = NewFlipBook(
		FlipBookOpts.Padding(&t.padding),
	)
	var bar PreferredSizeLocateableWidget = t.btnContainer
	if !t.tabPosition.vertical() { // a row scrolls in its bar
		t.makeStrip()
		bar = t.strip
	}
	if t.tabPosition.first() {
		t.container.AddChild(bar, t.flipBook)
	} else {
		t.container.AddChild(t.flipBook, bar)
	}
	if t.tab != nil {
		t.flipBook.SetPage(t.tab)
	}
	NewRadioGroup(
		RadioGroupOpts.Elements(elements...),
		RadioGroupOpts.InitialElement(t.tabToButton[t.tab]),
		RadioGroupOpts.ChangedHandler(func(args *RadioGroupChangedEventArgs) {
			if hasWidget, ok := args.Active.(HasWidget); ok {
				if tab, ok := hasWidget.GetWidget().CustomData.(*TabBookTab); ok {
					t.SetTab(tab)
				}
			}
		}))
}

// makeTabButtons makes a button for each tab, laid out as layout has it,
// and picks the tab shown first: InitialTab's, else the first enabled,
// else the first.
func (t *TabBook) makeTabButtons(layout RowLayoutData) []RadioGroupElement {
	elements := make([]RadioGroupElement, 0, len(t.tabs))
	for _, tab := range t.tabs {
		tab.GetWidget().setParent(t.container.GetWidget()) // not t.GetWidget: in its init
		label := ButtonOpts.Text(tab.label, nil, nil)
		if tab.image != nil {
			label = ButtonOpts.TextAndImage(tab.label, nil, tab.image, nil)
		}
		b := NewButton(label, ButtonOpts.WidgetOpts(Opts.LayoutData(layout), Opts.CustomData(tab)))
		elements = append(elements, b)
		t.btnContainer.AddChild(b)
		t.tabToButton[tab] = b
	}
	if t.tab == nil {
		t.tab = startTab(t.tabs, t.initialTab)
	}
	return elements
}

// startTab returns the tab a book of tabs opens on: initial, one of them
// and enabled, else the first enabled, else the first; nil for none.
func startTab(tabs []*TabBookTab, initial *TabBookTab) *TabBookTab {
	enabled := func(tab *TabBookTab) bool { return !tab.Disabled }
	if initial != nil && enabled(initial) && slices.Contains(tabs, initial) {
		return initial
	}
	if i := slices.IndexFunc(tabs, enabled); i >= 0 {
		return tabs[i]
	}
	if len(tabs) > 0 {
		return tabs[0]
	}
	return nil
}

// SetTab shows tab, unless it is disabled, and tells it; before the first
// frame too.
func (t *TabBook) SetTab(tab *TabBookTab) {
	t.init.Do()
	if tab == nil || tab.Disabled || tab == t.tab {
		return
	}
	btn := t.GetTabButton(tab)
	if btn == nil {
		return // not one of its tabs
	}
	previousTab := t.tab
	t.tab = tab
	t.flipBook.SetPage(tab)
	btn.SetState(Checked)
	t.tabInView = false // the strip scrolls to it as it is laid out
	event.FireNew(t.TabSelectedEvent, t.GetWidget().Queue(), TabBookTabSelectedEventArgs{
		TabBook:     t,
		Tab:         tab,
		PreviousTab: previousTab,
	})
}

// scrollToTab scrolls the strip to the tab shown's button, once the strip
// is laid out.
func (t *TabBook) scrollToTab() {
	if t.tabInView || t.tabView == nil || t.tabView.ViewRect().Empty() {
		return
	}
	t.tabView.ScrollVisible(t.tabToButton[t.tab], 0.5)
	t.tabInView = true
}

// Tab returns the tab shown.
func (t *TabBook) Tab() *TabBookTab {
	t.init.Do()
	return t.tab
}

// GetTabButton returns the button of tab, or nil for a tab not in the book.
func (t *TabBook) GetTabButton(tab *TabBookTab) *Button {
	t.init.Do()

	return t.tabToButton[tab]
}
