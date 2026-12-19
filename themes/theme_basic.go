package themes

import (
	img "image"
	"image/color"

	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// boxLook is a box a basic theme draws: its fill, its border and the
// border's width.
type boxLook struct {
	fill, border color.Color
	width        int
}

// stateLooks are a control's boxes: idle, hovered, pressed.
type stateLooks struct{ idle, hover, pressed boxLook }

// palette is what a basic theme is drawn in: its colors and the few widths
// its looks differ by. The dark and light themes are the same theme in two
// palettes (basicTheme).
type palette struct {
	text          color.Color          // labels, texts, buttons, inputs
	link          widget.TextLinkColor // a text's and a text area's links
	labelDisabled color.Color
	inputDisabled color.Color
	entry         widget.ListEntryColor

	button        stateLooks // buttons, the list combo button; tabs filled with their fills
	field         boxLook    // inputs, text areas, lists, progress and loading tracks
	fieldDisabled boxLook
	fieldFocused  boxLook // a text area or scroll pane holding the focus itself
	track         boxLook // sliders' and scrollbars' tracks
	trackDisabled boxLook
	trackPadding  int
	sliderHandle  stateLooks // a slider's handle
	scrollHandle  stateLooks // a scrollbar's handle

	panel, tab  color.Color // a panel's and a tab's backgrounds
	title       color.Color // a window's title bar
	loadingFill color.Color
	// A progress bar's fill, under its label in the text's color, and its
	// marks, a slider's too: before the value on the track, past it on the
	// fill.
	progressFill             color.Color
	markPending, markReached color.Color

	arrows     [4]color.Color // a carousel's arrows' boxes: idle, hovered, pressed, disabled
	arrowColor color.Color
	dotColor   color.Color

	highlight            color.Color // a table's highlighted rows
	checklistHover       color.Color
	checklistCurrent     color.Color
	done, failed         color.Color // a checklist's marks
	checkFill, checkEdge color.Color // a check box
	checkHover, checkInk color.Color
}

// basicTheme returns the basic theme drawn in p, its boxes shaped by s.
// Each box is drawn once and shared by the widgets that show it; each
// widget's params are its own.
func basicTheme(p palette, s shape) *widget.Theme {
	face := loadFont(20)
	small := s.upTo(smallRadius)
	box := func(sh shape, b boxLook) *image.NineSlice { return sh.box(b.fill, b.border, b.width) }
	buttonIdle, buttonHover, buttonPressed := box(s, p.button.idle), box(s, p.button.hover), box(s, p.button.pressed)
	field, fieldDisabled, fieldFocused := box(s, p.field), box(s, p.fieldDisabled), box(s, p.fieldFocused)
	smallField, smallFieldDisabled := box(small, p.field), box(small, p.fieldDisabled)
	track, trackDisabled := box(small, p.track), box(small, p.trackDisabled)
	handle := func(h stateLooks) *widget.ButtonImage {
		pressed := box(small, h.pressed)
		return &widget.ButtonImage{Idle: box(small, h.idle), Hover: box(small, h.hover), Pressed: pressed, PressedHover: pressed}
	}
	sliderHandle, scrollHandle := handle(p.sliderHandle), handle(p.scrollHandle)
	scrollbar := func() *widget.SliderParams {
		h := *scrollHandle // each scrollbar's params its own, the boxes shared
		return &widget.SliderParams{
			TrackImage:  &widget.SliderTrackImage{Idle: track, Disabled: trackDisabled},
			HandleImage: &h,
		}
	}
	scrollView := func() *widget.ScrollContainerImage {
		return &widget.ScrollContainerImage{Idle: field, Disabled: fieldDisabled, Mask: field, Focused: fieldFocused}
	}
	arrow := func(c color.Color) *image.NineSlice { return small.box(c, c, 0) }
	arrows := func() *widget.ButtonImage { // the carousel's and the lists' arrows'
		return &widget.ButtonImage{Idle: arrow(p.arrows[0]), Hover: arrow(p.arrows[1]), Pressed: arrow(p.arrows[2]), Disabled: arrow(p.arrows[3])}
	}
	entryColor := p.entry
	entryImage := s.entries(&entryColor)
	list := func(minWidth int) *widget.ListParams {
		return &widget.ListParams{
			EntryFace:                   &face,
			EntryTextPadding:            widget.NewInsetsSimple(5),
			EntryTextHorizontalPosition: new(widget.TextPositionStart),
			EntryTextVerticalPosition:   new(widget.TextPositionCenter),
			MinSize:                     &img.Point{minWidth, 0},
			EntryColor:                  &entryColor,
			EntryImage:                  entryImage,
			ScrollContainerPadding:      widget.NewInsetsSimple(4),
			ScrollContainerImage:        scrollView(),
			Slider:                      scrollbar(),
			ArrowImage:                  arrows(),
			ArrowColor:                  p.arrowColor,
		}
	}
	button := func() *widget.ButtonParams {
		return &widget.ButtonParams{
			TextColor:    &widget.ButtonTextColor{Idle: p.text, Hover: p.text, Pressed: p.text},
			TextFace:     &face,
			Image:        &widget.ButtonImage{Idle: buttonIdle, Hover: buttonHover, Pressed: buttonPressed},
			TextPadding:  &widget.Insets{Left: 30, Right: 30, Top: 5, Bottom: 5},
			TextPosition: &widget.TextPositioning{VTextPosition: widget.TextPositionCenter, HTextPosition: widget.TextPositionCenter},
		}
	}
	label := func() *widget.LabelParams {
		return &widget.LabelParams{Face: &face, Color: &widget.LabelColor{Idle: p.text, Disabled: p.labelDisabled}}
	}
	comboButton := button()
	comboButton.MinSize = &img.Point{200, 0}
	link := func() *widget.TextLinkColor {
		l := p.link
		return &l
	}

	return &widget.Theme{
		DefaultFace:      &face,
		DefaultTextColor: p.text,
		ButtonTheme:      button(),
		PanelTheme:       &widget.PanelParams{BackgroundImage: s.fill(p.panel)},
		LabelTheme:       label(),
		TextTheme:        &widget.TextParams{Face: &face, Color: p.text, LinkColor: link()},
		TabbookTheme: &widget.TabBookParams{
			TabButton: &widget.ButtonParams{
				TextColor: &widget.ButtonTextColor{Idle: p.text, Hover: p.text, Pressed: p.text},
				TextFace:  &face,
				Image: &widget.ButtonImage{
					Idle: s.fill(p.button.idle.fill), Hover: s.fill(p.button.hover.fill), Pressed: s.fill(p.button.pressed.fill),
				},
				TextPadding: widget.NewInsetsSimple(5),
				MinSize:     &img.Point{98, 40},
			},
			TabSpacing: new(1),
		},
		TabTheme: &widget.TabParams{BackgroundImage: s.fill(p.tab)},
		TextInputTheme: &widget.TextInputParams{
			Face:      &face,
			Image:     &widget.TextInputImage{Highlight: s.highlight(), Idle: field, Disabled: fieldDisabled},
			Color:     &widget.TextInputColor{Idle: p.text, Caret: p.text, Disabled: p.inputDisabled, DisabledCaret: p.inputDisabled},
			Padding:   widget.NewInsetsSimple(5),
			Scrollbar: scrollbar(),
		},
		TextAreaTheme: &widget.TextAreaParams{
			Face:                   &face,
			StripBBCode:            new(true),
			ControlWidgetSpacing:   new(2),
			TextPadding:            &widget.Insets{Right: 18},
			ForegroundColor:        p.text,
			LinkColor:              link(),
			ScrollContainerPadding: widget.NewInsetsSimple(4),
			ScrollContainerImage:   scrollView(),
			Slider:                 scrollbar(),
		},
		ProgressBarTheme: &widget.ProgressBarParams{
			TrackPadding: widget.NewInsetsSimple(2),
			TrackImage:   &widget.ProgressBarImage{Idle: smallField, Disabled: smallFieldDisabled},
			FillImage:    &widget.ProgressBarImage{Idle: small.fill(p.progressFill), Disabled: small.fill(p.labelDisabled)},
			MarkImage:    &widget.ProgressBarMarkImage{Pending: image.NewNineSliceColor(p.markPending), Reached: image.NewNineSliceColor(p.markReached)},
		},
		LoadingTheme: &widget.LoadingParams{
			TrackImage: smallField,
			FillImage:  small.box(p.loadingFill, p.loadingFill, 1),
			Color:      p.text,
		},
		CarouselTheme: &widget.CarouselParams{
			ArrowImage: arrows(),
			ArrowColor: p.arrowColor,
			DotColor:   p.dotColor,
		},
		TableTheme: &widget.TableParams{HighlightImage: image.NewNineSliceColor(p.highlight)},
		ChecklistTheme: &widget.ChecklistParams{
			HoverImage:   image.NewNineSliceColor(p.checklistHover),
			CurrentImage: image.NewNineSliceColor(p.checklistCurrent),
			Colors:       &widget.ChecklistColors{DoneMark: p.done, FailedMark: p.failed},
		},
		SliderTheme: &widget.SliderParams{
			TrackPadding:    widget.NewInsetsSimple(p.trackPadding),
			FixedHandleSize: new(6),
			TrackOffset:     new(0),
			PageSizeFunc:    func() int { return 1 },
			TrackImage:      &widget.SliderTrackImage{Idle: track, Disabled: trackDisabled},
			HandleImage:     sliderHandle,
			MarkImage:       image.NewNineSliceColor(p.markPending),
		},
		ListTheme: list(150),
		ListComboButtonTheme: &widget.ListComboButtonParams{
			List:             list(200),
			Button:           comboButton,
			MaxContentHeight: new(200),
		},
		CheckboxTheme: &widget.CheckboxParams{Label: label(), Image: checkboxImage(p, s)},
		WindowTheme:   windowLook(p, s, &face),
		KnobTheme:     knobLook(p),
		PromptTheme: &widget.PromptParams{ // a cap in the text's color, its name in the panel's; disabled, a label's
			CapColor: p.text, CapFace: &face, CapTextColor: p.panel,
			TextFace: &face, TextColor: p.text, Spacing: new(8),
			DisabledCapColor: p.labelDisabled, DisabledTextColor: p.labelDisabled,
			RingColor: p.text, RingWidth: new(3),
		},
	}
}

// knobLook is a knob's: its face a button's fill for each state, drawn
// once, its indicator in the text's color, its arc a slider's track
// filled in its handle's color.
func knobLook(p palette) *widget.KnobParams {
	const size, arc = 48, 4
	face := size - 2*(arc+3)
	return &widget.KnobParams{
		Face: &widget.KnobImage{
			Idle:     widget.NewKnobFace(face, p.button.idle.fill),
			Hover:    widget.NewKnobFace(face, p.button.hover.fill),
			Pressed:  widget.NewKnobFace(face, p.button.pressed.fill),
			Disabled: widget.NewKnobFace(face, p.fieldDisabled.fill),
		},
		Indicator:  widget.NewKnobIndicator(face, p.text),
		TrackColor: p.track.fill,
		FillColor:  p.sliderHandle.idle.fill,
		ArcWidth:   new(arc),
		Size:       new(size),
	}
}

// windowLook is a window's title bar, the title in the text's color on the
// title's, its buttons clear until hovered, and its grip, dim: their icons
// drawn once for every window of the theme.
func windowLook(p palette, s shape, face *text.Face) *widget.WindowParams {
	small := s.upTo(smallRadius)
	icon := func(kind widget.WindowIcon) *widget.GraphicImage {
		return &widget.GraphicImage{Idle: widget.NewWindowIcon(kind, 14, p.text)}
	}
	return &widget.WindowParams{
		TitleFace:       face,
		TitleColor:      p.text,
		TitleBackground: s.fill(p.title),
		TitlePadding:    &widget.Insets{Left: 10, Right: 6, Top: 6, Bottom: 6},
		ButtonImage: &widget.ButtonImage{
			Idle:    image.NewNineSliceColor(color.Transparent),
			Hover:   small.fill(p.button.hover.fill),
			Pressed: small.fill(p.button.pressed.fill),
		},
		CloseIcon:    icon(widget.WindowIconClose),
		MinimizeIcon: icon(widget.WindowIconMinimize),
		RestoreIcon:  icon(widget.WindowIconRestore),
		GripIcon:     widget.NewWindowIcon(widget.WindowIconGrip, 12, p.labelDisabled),
	}
}

// checkboxImage draws a check box's images once: unchecked, checked and
// greyed, each idle and hovered; disabled as idle.
func checkboxImage(p palette, s shape) *widget.CheckboxImage {
	sh := s.upTo(checkboxRadius)
	var checkmark vector.Path
	checkmark.MoveTo(28, 7)
	checkmark.LineTo(14, 24)
	checkmark.LineTo(6, 15)
	draw := func(fill color.Color, mark func(*ebiten.Image)) *image.NineSlice {
		i := ebiten.NewImage(32, 32)
		sh.box(fill, p.checkEdge, 2).Draw(i, 32, 32, nil)
		if mark != nil {
			mark(i)
		}
		return image.NewFixedNineSlice(i)
	}
	check := func(i *ebiten.Image) {
		op := &vector.DrawPathOptions{AntiAlias: true}
		op.ColorScale.ScaleWithColor(p.checkInk)
		vector.StrokePath(i, &checkmark, &vector.StrokeOptions{Width: 3, LineJoin: vector.LineJoinBevel}, op)
	}
	dash := func(i *ebiten.Image) { vector.StrokeLine(i, 5, 16, 27, 16, 3, p.checkInk, true) }
	unchecked, checked, greyed := draw(p.checkFill, nil), draw(p.checkFill, check), draw(p.checkFill, dash)
	return &widget.CheckboxImage{
		Unchecked: unchecked, Checked: checked, Greyed: greyed,
		UncheckedHovered: draw(p.checkHover, nil), CheckedHovered: draw(p.checkHover, check), GreyedHovered: draw(p.checkHover, dash),
		UncheckedDisabled: unchecked, CheckedDisabled: checked, GreyedDisabled: greyed,
	}
}
