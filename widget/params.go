package widget

// A widget's look comes from its options over its theme over defaults, field
// by field: what an option sets wins, then what the theme sets, then the
// default. A struct of states, as a button's images or a label's colors, is
// merged state by state into a copy, so a widget given one of a button's
// images takes the others from its theme, and the theme, which every widget
// of its UI shares, is never written.

// first returns the first of vs that isn't its type's zero value.
func first[T comparable](vs ...T) T {
	var zero T
	for _, v := range vs {
		if v != zero {
			return v
		}
	}
	return zero
}

// copied returns a copy of what p points to, nil for nil: a widget's look
// can be the very struct the game gave, which other widgets may show too.
func copied[T any](p *T) *T {
	if p == nil {
		return nil
	}
	return new(*p)
}

// overlay returns a copy of base with fields setting what given sets over
// it; given itself with no base, nil with neither.
func overlay[T any](given, base *T, fields func(m, given *T)) *T {
	if base == nil {
		return given
	}
	m := *base
	if given != nil {
		fields(&m, given)
	}
	return &m
}

func (g *ButtonImage) over(base *ButtonImage) *ButtonImage {
	return overlay(g, base, func(m, g *ButtonImage) {
		m.Idle, m.Hover, m.Pressed = first(g.Idle, m.Idle), first(g.Hover, m.Hover), first(g.Pressed, m.Pressed)
		m.PressedHover, m.Disabled = first(g.PressedHover, m.PressedHover), first(g.Disabled, m.Disabled)
		m.PressedDisabled = first(g.PressedDisabled, m.PressedDisabled)
	})
}

func (g *ChecklistMarks) over(base *ChecklistMarks) *ChecklistMarks {
	return overlay(g, base, func(m, g *ChecklistMarks) {
		m.Pending, m.Done, m.Failed = first(g.Pending, m.Pending), first(g.Done, m.Done), first(g.Failed, m.Failed)
	})
}

func (g *ButtonTextColor) over(base *ButtonTextColor) *ButtonTextColor {
	return overlay(g, base, func(m, g *ButtonTextColor) {
		m.Idle, m.Disabled = first(g.Idle, m.Idle), first(g.Disabled, m.Disabled)
		m.Hover, m.Pressed = first(g.Hover, m.Hover), first(g.Pressed, m.Pressed)
	})
}

func (g *GraphicImage) over(base *GraphicImage) *GraphicImage {
	return overlay(g, base, func(m, g *GraphicImage) {
		m.Idle, m.Disabled = first(g.Idle, m.Idle), first(g.Disabled, m.Disabled)
		m.Pressed, m.Hover = first(g.Pressed, m.Pressed), first(g.Hover, m.Hover)
	})
}

func (g *LabelColor) over(base *LabelColor) *LabelColor {
	return overlay(g, base, func(m, g *LabelColor) {
		m.Idle, m.Disabled = first(g.Idle, m.Idle), first(g.Disabled, m.Disabled)
	})
}

func (g *CheckboxImage) over(base *CheckboxImage) *CheckboxImage {
	return overlay(g, base, func(m, g *CheckboxImage) {
		m.Unchecked, m.UncheckedHovered = first(g.Unchecked, m.Unchecked), first(g.UncheckedHovered, m.UncheckedHovered)
		m.UncheckedDisabled = first(g.UncheckedDisabled, m.UncheckedDisabled)
		m.Checked, m.CheckedHovered = first(g.Checked, m.Checked), first(g.CheckedHovered, m.CheckedHovered)
		m.CheckedDisabled = first(g.CheckedDisabled, m.CheckedDisabled)
		m.Greyed, m.GreyedHovered = first(g.Greyed, m.Greyed), first(g.GreyedHovered, m.GreyedHovered)
		m.GreyedDisabled = first(g.GreyedDisabled, m.GreyedDisabled)
	})
}

func (g *ListEntryColor) over(base *ListEntryColor) *ListEntryColor {
	return overlay(g, base, func(m, g *ListEntryColor) {
		m.Unselected, m.Selected = first(g.Unselected, m.Unselected), first(g.Selected, m.Selected)
		m.DisabledUnselected, m.DisabledSelected = first(g.DisabledUnselected, m.DisabledUnselected), first(g.DisabledSelected, m.DisabledSelected)
		m.SelectingBackground, m.SelectedBackground = first(g.SelectingBackground, m.SelectingBackground), first(g.SelectedBackground, m.SelectedBackground)
		m.FocusedBackground = first(g.FocusedBackground, m.FocusedBackground)
		m.SelectingFocusedBackground = first(g.SelectingFocusedBackground, m.SelectingFocusedBackground)
		m.SelectedFocusedBackground = first(g.SelectedFocusedBackground, m.SelectedFocusedBackground)
		m.DisabledSelectedBackground = first(g.DisabledSelectedBackground, m.DisabledSelectedBackground)
	})
}

func (g *ListEntryImage) over(base *ListEntryImage) *ListEntryImage {
	return overlay(g, base, func(m, g *ListEntryImage) {
		m.Unselected, m.DisabledUnselected = first(g.Unselected, m.Unselected), first(g.DisabledUnselected, m.DisabledUnselected)
		m.Focused, m.Selecting = first(g.Focused, m.Focused), first(g.Selecting, m.Selecting)
		m.Selected, m.DisabledSelected = first(g.Selected, m.Selected), first(g.DisabledSelected, m.DisabledSelected)
		m.SelectedFocused, m.SelectingFocused = first(g.SelectedFocused, m.SelectedFocused), first(g.SelectingFocused, m.SelectingFocused)
	})
}

func (g *ProgressBarImage) over(base *ProgressBarImage) *ProgressBarImage {
	return overlay(g, base, func(m, g *ProgressBarImage) {
		m.Idle, m.Hover, m.Disabled = first(g.Idle, m.Idle), first(g.Hover, m.Hover), first(g.Disabled, m.Disabled)
	})
}

func (g *SliderTrackImage) over(base *SliderTrackImage) *SliderTrackImage {
	return overlay(g, base, func(m, g *SliderTrackImage) {
		m.Idle, m.Hover, m.Disabled = first(g.Idle, m.Idle), first(g.Hover, m.Hover), first(g.Disabled, m.Disabled)
	})
}

func (g *ScrollContainerImage) over(base *ScrollContainerImage) *ScrollContainerImage {
	return overlay(g, base, func(m, g *ScrollContainerImage) {
		m.Idle, m.Disabled, m.Mask = first(g.Idle, m.Idle), first(g.Disabled, m.Disabled), first(g.Mask, m.Mask)
		m.Focused = first(g.Focused, m.Focused)
	})
}

func (g *TextInputImage) over(base *TextInputImage) *TextInputImage {
	return overlay(g, base, func(m, g *TextInputImage) {
		m.Idle, m.Disabled, m.Highlight = first(g.Idle, m.Idle), first(g.Disabled, m.Disabled), first(g.Highlight, m.Highlight)
		m.Hover, m.Pressed = first(g.Hover, m.Hover), first(g.Pressed, m.Pressed)
		m.PressedHover, m.PressedDisabled = first(g.PressedHover, m.PressedHover), first(g.PressedDisabled, m.PressedDisabled)
	})
}

func (g *TextInputColor) over(base *TextInputColor) *TextInputColor {
	return overlay(g, base, func(m, g *TextInputColor) {
		m.Idle, m.Disabled = first(g.Idle, m.Idle), first(g.Disabled, m.Disabled)
		m.Caret, m.DisabledCaret = first(g.Caret, m.Caret), first(g.DisabledCaret, m.DisabledCaret)
		m.Hover, m.Pressed = first(g.Hover, m.Hover), first(g.Pressed, m.Pressed)
	})
}

func (g *TextLinkColor) over(base *TextLinkColor) *TextLinkColor {
	return overlay(g, base, func(m, g *TextLinkColor) {
		m.Idle, m.Hover = first(g.Idle, m.Idle), first(g.Hover, m.Hover)
	})
}

func (p *SliderParams) over(base *SliderParams) *SliderParams {
	return overlay(p, base, func(m, p *SliderParams) {
		m.Orientation, m.TrackPadding = first(p.Orientation, m.Orientation), first(p.TrackPadding, m.TrackPadding)
		m.TrackImage, m.HandleImage = p.TrackImage.over(m.TrackImage), p.HandleImage.over(m.HandleImage)
		m.MinHandleSize, m.FixedHandleSize = first(p.MinHandleSize, m.MinHandleSize), first(p.FixedHandleSize, m.FixedHandleSize)
		m.TrackOffset = first(p.TrackOffset, m.TrackOffset)
		if p.PageSizeFunc != nil {
			m.PageSizeFunc = p.PageSizeFunc
		}
		m.MarkImage, m.MarkWidth = first(p.MarkImage, m.MarkImage), first(p.MarkWidth, m.MarkWidth)
		m.MarkLabelFace, m.MarkLabelColor = first(p.MarkLabelFace, m.MarkLabelFace), first(p.MarkLabelColor, m.MarkLabelColor)
	})
}

func (p *LabelParams) over(base *LabelParams) *LabelParams {
	return overlay(p, base, func(m, p *LabelParams) {
		m.Face, m.Color, m.Padding = first(p.Face, m.Face), p.Color.over(m.Color), first(p.Padding, m.Padding)
	})
}

func (p *ButtonParams) over(base *ButtonParams) *ButtonParams {
	return overlay(p, base, func(m, p *ButtonParams) {
		m.Image, m.GraphicImage, m.TextColor = p.Image.over(m.Image), p.GraphicImage.over(m.GraphicImage), p.TextColor.over(m.TextColor)
		m.TextPosition, m.TextPadding = first(p.TextPosition, m.TextPosition), first(p.TextPadding, m.TextPadding)
		m.TextFace, m.GraphicPadding, m.MinSize = first(p.TextFace, m.TextFace), first(p.GraphicPadding, m.GraphicPadding), first(p.MinSize, m.MinSize)
		m.AttentionColor = first(p.AttentionColor, m.AttentionColor)
	})
}

// over merges a list's params; entry colors given show without the base's
// entry images, so only images given go with them.
func (p *ListParams) over(base *ListParams) *ListParams {
	return overlay(p, base, func(m, p *ListParams) {
		m.EntryFace, m.EntryColor = first(p.EntryFace, m.EntryFace), p.EntryColor.over(m.EntryColor)
		if p.EntryColor != nil || p.EntryImage != nil {
			m.EntryImage = p.EntryImage.over(nil)
		}
		m.EntryTextPadding = first(p.EntryTextPadding, m.EntryTextPadding)
		m.EntryTextHorizontalPosition = first(p.EntryTextHorizontalPosition, m.EntryTextHorizontalPosition)
		m.EntryTextVerticalPosition = first(p.EntryTextVerticalPosition, m.EntryTextVerticalPosition)
		m.ControlWidgetSpacing, m.MinSize = first(p.ControlWidgetSpacing, m.ControlWidgetSpacing), first(p.MinSize, m.MinSize)
		m.AllowReselect, m.SelectFocus = first(p.AllowReselect, m.AllowReselect), first(p.SelectFocus, m.SelectFocus)
		m.SelectPressed, m.DisableDefaultKeys = first(p.SelectPressed, m.SelectPressed), first(p.DisableDefaultKeys, m.DisableDefaultKeys)
		m.Slider, m.ScrollContainerImage = p.Slider.over(m.Slider), p.ScrollContainerImage.over(m.ScrollContainerImage)
		m.ScrollContainerPadding = first(p.ScrollContainerPadding, m.ScrollContainerPadding)
		m.ArrowImage, m.ArrowColor = p.ArrowImage.over(m.ArrowImage), first(p.ArrowColor, m.ArrowColor)
		m.ArrowHeight = first(p.ArrowHeight, m.ArrowHeight)
		m.UpGraphic, m.DownGraphic = p.UpGraphic.over(m.UpGraphic), p.DownGraphic.over(m.DownGraphic)
	})
}
