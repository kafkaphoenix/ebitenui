package widget

import (
	"image"
	"slices"

	"github.com/ebitenui/ebitenui/event"
	"github.com/ebitenui/ebitenui/input"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

type TabBookParams struct {
	TabButton      *ButtonParams
	TabSpacing     *int
	ContentSpacing *int
	ContentPadding *Insets
}

type TabBook struct {
	definedParams  TabBookParams
	computedParams TabBookParams

	TabSelectedEvent *event.Event

	tabs          []*TabBookTab
	containerOpts []ContainerOpt
	tabPosition   TabPosition

	init         *MultiOnce
	container    *Container
	btnContainer *Container
	gridLayout   *GridLayout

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
}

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

type TabBookOptions struct {
}

var TabBookOpts TabBookOptions

func NewTabBook(opts ...TabBookOpt) *TabBook {
	t := &TabBook{
		TabSelectedEvent: &event.Event{},

		init:        &MultiOnce{},
		tabToButton: map[*TabBookTab]*Button{},
	}

	t.init.Append(t.createWidget)

	for _, o := range opts {
		o(t)
	}

	return t
}

func (t *TabBook) Validate() {
	t.init.Do()
	t.populateComputedParams()
	if len(t.tabs) == 0 {
		panic("TabBook: At least one tab is required.")
	}
	if t.computedParams.TabButton == nil {
		panic("TabBook: TabButton parameters are required.")
	}
	if t.computedParams.TabButton.TextColor == nil {
		panic("TabBook: TabButtonText Color is required.")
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

	t.initTabBook()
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

func (o TabBookOptions) ContainerOpts(opts ...ContainerOpt) TabBookOpt {
	return func(t *TabBook) {
		t.containerOpts = append(t.containerOpts, opts...)
	}
}

func (o TabBookOptions) ContentPadding(contentPadding *Insets) TabBookOpt {
	return func(t *TabBook) {
		t.definedParams.ContentPadding = contentPadding
	}
}

func (o TabBookOptions) TabButtonImage(buttonImages *ButtonImage) TabBookOpt {
	return func(t *TabBook) {
		if t.definedParams.TabButton == nil {
			t.definedParams.TabButton = &ButtonParams{}
		}
		t.definedParams.TabButton.Image = buttonImages
	}
}

func (o TabBookOptions) TabButtonSpacing(s int) TabBookOpt {
	return func(t *TabBook) {
		t.definedParams.TabSpacing = &s
	}
}

func (o TabBookOptions) TabButtonText(face *text.Face, color *ButtonTextColor) TabBookOpt {
	return func(t *TabBook) {
		if t.definedParams.TabButton == nil {
			t.definedParams.TabButton = &ButtonParams{}
		}
		t.definedParams.TabButton.TextFace = face
		t.definedParams.TabButton.TextColor = color
	}
}

func (o TabBookOptions) TabButtonTextPadding(textPadding *Insets) TabBookOpt {
	return func(t *TabBook) {
		if t.definedParams.TabButton == nil {
			t.definedParams.TabButton = &ButtonParams{}
		}
		t.definedParams.TabButton.TextPadding = textPadding
	}
}
func (o TabBookOptions) TabButtonMinSize(minSize *image.Point) TabBookOpt {
	return func(t *TabBook) {
		if t.definedParams.TabButton == nil {
			t.definedParams.TabButton = &ButtonParams{}
		}
		t.definedParams.TabButton.MinSize = minSize
	}
}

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

func (o TabBookOptions) Tabs(tabs ...*TabBookTab) TabBookOpt {
	return func(t *TabBook) {
		t.tabs = append(t.tabs, tabs...)
	}
}

func (o TabBookOptions) InitialTab(tab *TabBookTab) TabBookOpt {
	return func(t *TabBook) {
		t.initialTab = tab
	}
}

func (o TabBookOptions) TabSelectedHandler(f TabBookTabSelectedHandlerFunc) TabBookOpt {
	return func(t *TabBook) {
		t.TabSelectedEvent.AddHandler(func(args any) {
			if arg, ok := args.(*TabBookTabSelectedEventArgs); ok {
				f(arg)
			}
		})
	}
}

func (t *TabBook) GetWidget() *Widget {
	t.init.Do()
	return t.container.GetWidget()
}

// PreferredSize is room for the largest page and the buttons, beside the
// pages or above or below them, ContentSpacing apart.
func (t *TabBook) PreferredSize() (int, int) {
	t.init.Do()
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

func (t *TabBook) SetLocation(rect image.Rectangle) {
	t.init.Do()
	t.container.SetLocation(rect)
}

func (t *TabBook) RequestRelayout() {
	t.init.Do()
	t.container.RequestRelayout()
}

func (t *TabBook) SetupInputLayer(layers *input.Layers) {
	t.init.Do()
	t.container.SetupInputLayer(layers)
}

func (t *TabBook) GetDropTargets() []HasWidget {
	return t.container.GetDropTargets()
}

func (t *TabBook) Render(screen *ebiten.Image) {
	t.init.Do()

	t.container.Render(screen)
}

func (t *TabBook) Update(updObj *UpdateObject) {
	t.init.Do()

	d := t.container.GetWidget().Disabled
	for tab, b := range t.tabToButton {
		b.GetWidget().Disabled = d || tab.Disabled
	}
	t.container.Update(updObj)
	if updObj != nil && t.GetWidget().holdsFocus() { // after what it holds, so a tab book inside it turns first
		if updObj.Actions.Take(ActionPreviousTab) {
			t.turn(-1)
		}
		if updObj.Actions.Take(ActionNextTab) {
			t.turn(1)
		}
	}
	if t.fitStrip() && updObj != nil {
		updObj.RelayoutRequested = true // the arrows showed or hid: laid out again before it draws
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
// the pages, which take the room left.
func (t *TabBook) createWidget() {
	stretch := []bool{false, true} // the buttons, then the pages
	if !t.tabPosition.first() {
		stretch = []bool{true, false}
	}
	if t.tabPosition.vertical() {
		t.gridLayout = NewGridLayout(GridLayoutOpts.Columns(2), GridLayoutOpts.Stretch(stretch, []bool{true}))
	} else {
		t.gridLayout = NewGridLayout(GridLayoutOpts.Columns(1), GridLayoutOpts.Stretch([]bool{true}, stretch))
	}

	t.container = NewContainer(append(t.containerOpts, []ContainerOpt{ContainerOpts.Layout(t.gridLayout)}...)...)
	t.containerOpts = nil
}

func (t *TabBook) initTabBook() {
	t.init.Do()
	t.container.RemoveChildren()

	direction, buttonLayout := DirectionHorizontal, RowLayoutData{}
	if t.tabPosition.vertical() {
		t.gridLayout.columnSpacing = *t.computedParams.ContentSpacing
		direction, buttonLayout = DirectionVertical, RowLayoutData{Stretch: true} // as wide as the widest
	} else {
		t.gridLayout.rowSpacing = *t.computedParams.ContentSpacing
	}
	t.btnContainer = NewContainer(
		ContainerOpts.Layout(NewRowLayout(
			RowLayoutOpts.Direction(direction),
			RowLayoutOpts.Spacing(*t.computedParams.TabSpacing))))

	btnElements := make([]RadioGroupElement, 0, len(t.tabs))
	currentTab := t.tab

	for i := range t.tabs {
		t.tabs[i].GetWidget().parent = t.GetWidget()
		t.tabs[i].Validate()
		btnOpts := []ButtonOpt{
			ButtonOpts.Image(t.computedParams.TabButton.Image),
			ButtonOpts.WidgetOpts(WidgetOpts.LayoutData(buttonLayout)),
		}
		if t.tabs[i].image != nil {
			btnOpts = append(btnOpts, ButtonOpts.TextAndImage(t.tabs[i].label, t.computedParams.TabButton.TextFace, t.tabs[i].image, t.computedParams.TabButton.TextColor))
		} else {
			btnOpts = append(btnOpts, ButtonOpts.Text(t.tabs[i].label, t.computedParams.TabButton.TextFace, t.computedParams.TabButton.TextColor))
		}
		if t.computedParams.TabButton.MinSize != nil {
			btnOpts = append(btnOpts, ButtonOpts.WidgetOpts(WidgetOpts.MinSize(t.computedParams.TabButton.MinSize.X, t.computedParams.TabButton.MinSize.Y)))
		}
		if t.computedParams.TabButton.TextPadding != nil {
			btnOpts = append(btnOpts, ButtonOpts.TextPadding(t.computedParams.TabButton.TextPadding))
		}
		btn := NewButton(append(btnOpts, ButtonOpts.WidgetOpts(WidgetOpts.CustomData(t.tabs[i])))...)
		btnElements = append(btnElements, btn)
		t.btnContainer.AddChild(btn)
		t.tabToButton[t.tabs[i]] = btn
		if currentTab == nil {
			if t.initialTab == nil && !t.tabs[i].Disabled {
				currentTab = t.tabs[i]
			} else if t.initialTab == t.tabs[i] && !t.tabs[i].Disabled {
				currentTab = t.initialTab
			}
		}
	}
	// If we cannot find an initial tab default to to the first one
	if currentTab == nil {
		currentTab = t.tabs[0]
	}

	NewRadioGroup(
		RadioGroupOpts.Elements(btnElements...),
		RadioGroupOpts.InitialElement(t.tabToButton[currentTab]),
		RadioGroupOpts.ChangedHandler(func(args *RadioGroupChangedEventArgs) {
			if hasWidget, ok := args.Active.(HasWidget); ok {
				if tab, ok := hasWidget.GetWidget().CustomData.(*TabBookTab); ok {
					t.SetTab(tab)
				}
			}
		}))

	t.flipBook = NewFlipBook(
		FlipBookOpts.ContainerOpts(ContainerOpts.AutoDisableChildren()),
		FlipBookOpts.Padding(t.computedParams.ContentPadding),
	)
	var bar PreferredSizeLocateableWidget = t.btnContainer
	t.strip, t.tabView = nil, nil
	if !t.tabPosition.vertical() { // a row scrolls in its bar
		t.makeStrip()
		bar = t.strip
	}
	if t.tabPosition.first() {
		t.container.AddChild(bar, t.flipBook)
	} else {
		t.container.AddChild(t.flipBook, bar)
	}

	t.tab = nil
	t.SetTab(currentTab)
}

// Set the current tab for the tab book.
//
//		Note: This method should only be called after the
//	 ui is running. To set the initial tab please use the
//	 TabBookOptions.InitialTab method during tabbook creation.
func (t *TabBook) SetTab(tab *TabBookTab) {
	if tab.Disabled {
		return
	}
	t.init.Do()

	if tab != t.tab {
		btn := t.GetTabButton(tab)
		if btn != nil {
			previousTab := t.tab

			tab.widget.parent = t.GetWidget()
			t.tab = tab
			t.flipBook.SetPage(tab)

			btn.SetState(Checked)
			if t.tabView != nil {
				t.tabView.ScrollVisible(btn, 0.5)
			}

			t.TabSelectedEvent.Fire(&TabBookTabSelectedEventArgs{
				TabBook:     t,
				Tab:         tab,
				PreviousTab: previousTab,
			})
		}
	}
}

// Return the currently selected tab.
func (t *TabBook) Tab() *TabBookTab {
	return t.tab
}

// Return the button associated with the provided TabBookTab if not exists else nil.
func (t *TabBook) GetTabButton(tab *TabBookTab) *Button {
	t.init.Do()

	return t.tabToButton[tab]
}
