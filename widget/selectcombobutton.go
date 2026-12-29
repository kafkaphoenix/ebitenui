package widget

import (
	"image"

	"github.com/ebitenui/ebitenui/event"
	"github.com/ebitenui/ebitenui/input"

	"github.com/hajimehoshi/ebiten/v2"
)

// SelectComboButton is a combo button showing the entry selected as its
// label: its content, any widget, sets the entry with SetSelectedEntry.
type SelectComboButton struct {
	EntrySelectedEvent event.Event[SelectComboButtonEntrySelectedEventArgs]

	buttonOpts     []ComboButtonOpt
	entryLabelFunc func(e any) string
	content        HasWidget

	button        *ComboButton
	selectedEntry any
}

// SelectComboButtonOpt is an option of NewSelectComboButton: it configures
// the combo button.
type SelectComboButtonOpt func(s *SelectComboButton)

// SelectComboButtonEntrySelectedEventArgs are the arguments of a select
// combo button's EntrySelectedEvent: the combo button, the entry selected
// and the one before.
type SelectComboButtonEntrySelectedEventArgs struct {
	Button        *SelectComboButton
	Entry         any
	PreviousEntry any
}

// SelectComboButtonOptions is the type of SelectComboButtonOpts, whose
// methods are the options of NewSelectComboButton.
type SelectComboButtonOptions struct {
}

// SelectComboButtonOpts holds the options of NewSelectComboButton.
var SelectComboButtonOpts SelectComboButtonOptions

// NewSelectComboButton makes a select combo button that opens content, a
// list as a rule, and shows label of the entry selected, given nil while
// none is, with the given options. Its content is 200 pixels high at most
// unless its combo button's options say otherwise.
func NewSelectComboButton(content HasWidget, label func(e any) string, opts ...SelectComboButtonOpt) *SelectComboButton {
	if label == nil {
		panic("SelectComboButton: label is required.")
	}
	s := &SelectComboButton{content: content, entryLabelFunc: label}

	s.buttonOpts = append(s.buttonOpts, ComboButtonOpts.MaxContentHeight(200))

	for _, o := range opts {
		o(s)
	}

	s.createWidget()
	return s
}

// Validate validates the combo button; it panics without EntryLabelFunc.
func (s *SelectComboButton) Validate() {
	s.button.Validate()
}

// ComboButtonOpts sets the options of the combo button: its button and its
// content.
func (o SelectComboButtonOptions) ComboButtonOpts(opts ...ComboButtonOpt) SelectComboButtonOpt {
	return func(s *SelectComboButton) {
		s.buttonOpts = append(s.buttonOpts, opts...)
	}
}

// EntrySelectedHandler sets a function told of the entry selected
// (EntrySelectedEvent).
func (o SelectComboButtonOptions) EntrySelectedHandler(f func(args *SelectComboButtonEntrySelectedEventArgs)) SelectComboButtonOpt {
	return func(s *SelectComboButton) {
		s.EntrySelectedEvent.AddHandler(f)
	}
}

// GetWidget returns the combo button's widget.
func (s *SelectComboButton) GetWidget() *Widget {
	return s.button.GetWidget()
}

// SetLocation places the combo button in rect.
func (s *SelectComboButton) SetLocation(rect image.Rectangle) {
	s.button.SetLocation(rect)
}

// SetupInputLayer adds the input layers of the combo button and its open
// content.
func (s *SelectComboButton) SetupInputLayer(layers *input.Layers) {
	s.button.SetupInputLayer(layers)
}

// PreferredSize is the combo button's preferred size.
func (s *SelectComboButton) PreferredSize() (int, int) {
	return s.button.PreferredSize()
}

// SetLabel sets the label the button shows, leaving the entry selected.
func (s *SelectComboButton) SetLabel(l string) {
	s.button.SetLabel(l)
}

// Render draws the combo button and, while open, its content, over the UI's
// other widgets.
func (s *SelectComboButton) Render(screen *ebiten.Image) {
	s.button.Render(screen)
}

// Update updates the combo button and its open content.
func (s *SelectComboButton) Update(updObj *UpdateObject) {
	s.button.Update(updObj)
}

// GetFocusers returns its combo button's: the button, and what the content
// holds that takes the focus while it shows.
func (s *SelectComboButton) GetFocusers() []Focuser {
	return s.button.GetFocusers()
}

// GetDropTargets returns the drop targets the button is and its combo
// button holds: the content while it shows.
func (s *SelectComboButton) GetDropTargets() []HasWidget {
	return s.button.appendHeldDropTargets(appendDropTarget(nil, s))
}

func (s *SelectComboButton) createWidget() {
	s.button = NewComboButton(s.content, s.buttonOpts...)
}

// SetSelectedEntry selects e and shows its label on the button, telling of
// a change (EntrySelectedEvent).
func (s *SelectComboButton) SetSelectedEntry(e any) {
	if e != s.selectedEntry {
		prev := s.selectedEntry
		s.showEntry(e)
		s.EntrySelectedEvent.Fire(s.GetWidget().Queue(), SelectComboButtonEntrySelectedEventArgs{
			Button:        s,
			Entry:         e,
			PreviousEntry: prev,
		})
	}
}

// showEntry selects e and shows it on the button, untold.
func (s *SelectComboButton) showEntry(e any) {
	s.selectedEntry = e
	if s.entryLabelFunc != nil {
		s.button.SetLabel(s.entryLabelFunc(e))
	}
}

// SelectedEntry returns the entry selected, or nil.
func (s *SelectComboButton) SelectedEntry() any {
	return s.selectedEntry
}

// SetContentVisible opens or closes the content.
func (s *SelectComboButton) SetContentVisible(v bool) {
	s.button.SetContentVisible(v)
}

// ContentVisible reports whether the content is open.
func (s *SelectComboButton) ContentVisible() bool {
	return s.button.ContentVisible()
}

// Label returns the label the button shows.
func (s *SelectComboButton) Label() string {
	return s.button.Label()
}
