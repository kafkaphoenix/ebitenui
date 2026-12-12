package widget_test

import (
	img "image"
	stdcolor "image/color"
	"testing"

	"github.com/ebitenui/ebitenui/widget"

	"github.com/ebitenui/ebitenui/event"
	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/uitest"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/matryer/is"
)

// A checkbox starts unchecked, or in the state it is given, a third one
// too when it has three, and tells of no change for it.
func TestCheckbox_InitialState(t *testing.T) {
	for _, c := range []struct {
		opts []widget.CheckboxOpt
		want widget.CheckState
	}{
		{nil, widget.Unchecked},
		{[]widget.CheckboxOpt{widget.CheckboxOpts.InitialState(widget.Checked)}, widget.Checked},
		{[]widget.CheckboxOpt{widget.CheckboxOpts.TriState(), widget.CheckboxOpts.InitialState(widget.Greyed)}, widget.Greyed},
	} {
		is := is.New(t)
		told := 0
		c0 := newCheckbox(t, append(c.opts,
			widget.CheckboxOpts.StateChangedHandler(func(*widget.CheckboxChangedEventArgs) { told++ }))...)
		is.Equal(c0.State(), c.want)
		is.Equal(told, 0)
	}
}

// A click, by the mouse or the game, checks a checkbox and tells of it.
func TestCheckbox_Click(t *testing.T) {
	for name, click := range map[string]func(drv *uitest.Driver, c *widget.Checkbox){
		"by the game": func(_ *uitest.Driver, c *widget.Checkbox) {
			c.Click()
			event.ExecuteDeferred()
		},
		"by the mouse": func(drv *uitest.Driver, c *widget.Checkbox) { drv.ClickIn(c.GetWidget().Rect) },
	} {
		t.Run(name, func(t *testing.T) {
			is := is.New(t)

			var told []widget.CheckState
			c := newCheckbox(t, widget.CheckboxOpts.StateChangedHandler(func(args *widget.CheckboxChangedEventArgs) {
				told = append(told, args.State)
			}))
			_, drv := column(t, c)

			click(drv, c)

			is.Equal(c.State(), widget.Checked)
			is.Equal(told, []widget.CheckState{widget.Checked})
		})
	}
}

func TestCheckbox_SetState(t *testing.T) {
	is := is.New(t)

	var eventArgs *widget.CheckboxChangedEventArgs
	numEvents := 0

	c := newCheckbox(t,
		widget.CheckboxOpts.StateChangedHandler(func(args *widget.CheckboxChangedEventArgs) {
			eventArgs = args
			numEvents++
		}))

	c.SetState(widget.Checked)
	event.ExecuteDeferred()

	is.Equal(eventArgs.State, widget.Checked)
	is.Equal(c.State(), widget.Checked)

	c.SetState(widget.Checked)
	event.ExecuteDeferred()

	is.Equal(numEvents, 1)
}

func TestCheckbox_State_Cycle(t *testing.T) {
	is := is.New(t)

	c := newCheckbox(t)
	_, drv := column(t, c)
	drv.ClickIn(c.GetWidget().Rect)
	is.Equal(c.State(), widget.Checked)
	drv.ClickIn(c.GetWidget().Rect)
	is.Equal(c.State(), widget.Unchecked)
}

func TestCheckbox_State_Cycle_TriState(t *testing.T) {
	is := is.New(t)

	c := newCheckbox(t, widget.CheckboxOpts.TriState())
	_, drv := column(t, c)
	drv.ClickIn(c.GetWidget().Rect)
	is.Equal(c.State(), widget.Checked)
	drv.ClickIn(c.GetWidget().Rect)
	is.Equal(c.State(), widget.Greyed)
	drv.ClickIn(c.GetWidget().Rect)
	is.Equal(c.State(), widget.Unchecked)
}

// A focused checkbox toggles once each time Enter or Space goes down, as the
// input package reports the keys; with its default keys off, never.
func TestCheckbox_KeysToggleOncePerPress(t *testing.T) {
	is := is.New(t)

	d := uitest.Use(t)
	c := newCheckbox(t)
	c.Focus(true)
	for i, s := range []struct {
		key   ebiten.Key
		down  bool
		state widget.CheckState
	}{
		{ebiten.KeyEnter, true, widget.Checked},
		{ebiten.KeyEnter, true, widget.Checked}, // held
		{ebiten.KeyEnter, false, widget.Checked},
		{ebiten.KeySpace, true, widget.Unchecked},
	} {
		d.Keys[s.key] = s.down
		updateOnce(c, &widget.UpdateObject{})
		is.Equal([]any{i, c.State()}, []any{i, s.state})
	}

	off := newCheckbox(t, widget.CheckboxOpts.DisableDefaultKeys())
	off.Focus(true)
	for _, k := range []ebiten.Key{ebiten.KeyEnter, ebiten.KeySpace} {
		d.Keys[k] = true
		updateOnce(off, &widget.UpdateObject{})
		d.Keys[k] = false
		updateOnce(off, &widget.UpdateObject{})
	}
	is.Equal(off.State(), widget.Unchecked)
}

// A labeled checkbox keeps its box at its image's size, centered on its
// height, and its label beside it, Spacing apart, in its rectangle, made
// larger too; LabelFirst puts the label first. A click on the label
// toggles it, once.
func TestCheckbox_PlacesItsBoxAndLabel(t *testing.T) {
	for _, tc := range []struct {
		name       string
		opts       []widget.CheckboxOpt
		labelFirst bool
		spacing    int
	}{
		{"box first", nil, false, 8},
		{"label first", []widget.CheckboxOpt{widget.CheckboxOpts.LabelFirst()}, true, 8},
		{"spaced", []widget.CheckboxOpt{widget.CheckboxOpts.Spacing(20)}, false, 20},
		{"made larger", []widget.CheckboxOpt{widget.CheckboxOpts.WidgetOpts(widget.WidgetOpts.MinSize(300, 60))}, false, 8},
		{"made larger, label first", []widget.CheckboxOpt{widget.CheckboxOpts.LabelFirst(),
			widget.CheckboxOpts.WidgetOpts(widget.WidgetOpts.MinSize(300, 60))}, true, 8},
	} {
		t.Run(tc.name, func(t *testing.T) {
			is := is.New(t)
			told := 0
			c := widget.NewCheckbox(append(tc.opts, widget.CheckboxOpts.TextLabel("Sound"),
				widget.CheckboxOpts.StateChangedHandler(func(*widget.CheckboxChangedEventArgs) { told++ }))...)
			ui, drv := column(t, c)
			r, box, label := c.GetWidget().Rect, c.BoxRect(), c.Text().GetWidget().Rect
			bw, bh := ui.PrimaryTheme.CheckboxTheme.Image.Unchecked.MinSize()
			is.Equal(box.Size(), img.Pt(bw, bh))                // its image's size
			is.Equal(box.Min.Y-r.Min.Y, r.Max.Y-box.Max.Y)      // centered
			is.True(label.In(r) && label.Dx() > 0 && box.In(r)) // inside
			if tc.labelFirst {
				is.Equal([]int{label.Min.X, box.Min.X}, []int{r.Min.X, label.Max.X + tc.spacing})
			} else {
				is.Equal([]int{box.Min.X, label.Min.X}, []int{r.Min.X, box.Max.X + tc.spacing})
			}

			drv.Click(center(label))
			is.Equal(c.State(), widget.Checked)
			is.Equal(told, 1)
		})
	}
}

// A checkbox's label takes the face and color given, over its theme's.
func TestCheckbox_LabelTakesItsFaceAndColor(t *testing.T) {
	is := is.New(t)
	face := loadFont(t)
	color := &widget.LabelColor{Idle: stdcolor.NRGBA{1, 2, 3, 255}, Disabled: stdcolor.NRGBA{4, 5, 6, 255}}
	c := widget.NewCheckbox(widget.CheckboxOpts.TextLabel("Sound"), widget.CheckboxOpts.TextFace(face), widget.CheckboxOpts.TextColor(color))
	column(t, c)
	p := c.Text().ComputedParams()
	is.True(p.Face == face)
	is.Equal(p.Color, color.Idle)
	is.True(widget.NewCheckbox().Text() == nil) // none without a label
}

func newCheckbox(t *testing.T, opts ...widget.CheckboxOpt) *widget.Checkbox {
	t.Helper()

	c := widget.NewCheckbox(append(opts, []widget.CheckboxOpt{
		widget.CheckboxOpts.WidgetOpts(widget.WidgetOpts.MinSize(20, 20)),
		widget.CheckboxOpts.Image(&widget.CheckboxImage{
			Unchecked: newNineSliceEmpty(t),
			Checked:   newNineSliceEmpty(t),
			Greyed:    newNineSliceEmpty(t),
		})}...)...)

	event.ExecuteDeferred()
	render(c, t)
	return c
}

func TestCheckbox_HoveredImage(t *testing.T) {
	for _, state := range []widget.CheckState{widget.Unchecked, widget.Checked, widget.Greyed} {
		is := is.New(t)
		images := newCheckboxImages(t)
		c := newCheckboxWithImages(t, images, state)
		normal, _, hovered := checkboxImagesFor(images, state)

		moveCursor(c, 10, t)
		is.Equal(c.CurrentImage(), hovered) // cursor over the checkbox

		moveCursor(c, 30, t)
		is.Equal(c.CurrentImage(), normal) // cursor gone

		c.Focus(true)
		is.Equal(c.CurrentImage(), hovered) // focused, as when tabbed to
	}
}

func TestCheckbox_DisabledImage(t *testing.T) {
	for _, state := range []widget.CheckState{widget.Unchecked, widget.Checked, widget.Greyed} {
		is := is.New(t)
		images := newCheckboxImages(t)
		normal, disabled, _ := checkboxImagesFor(images, state)

		c := newCheckboxWithImages(t, images, state)
		moveCursor(c, 10, t)
		c.GetWidget().Disabled = true
		is.Equal(c.CurrentImage(), disabled) // disabled, though hovered

		// Without disabled images: the normal image, not the hovered one.
		images.UncheckedDisabled, images.CheckedDisabled, images.GreyedDisabled = nil, nil, nil
		c = newCheckboxWithImages(t, images, state)
		moveCursor(c, 10, t)
		c.GetWidget().Disabled = true
		is.Equal(c.CurrentImage(), normal)
	}
}

// Only the disabled image for the checkbox's state counts.
func TestCheckbox_DisabledImageOfItsState(t *testing.T) {
	is := is.New(t)

	images := newCheckboxImages(t)
	images.UncheckedDisabled = nil
	c := newCheckboxWithImages(t, images, widget.Greyed)
	c.GetWidget().Disabled = true
	is.Equal(c.CurrentImage(), images.GreyedDisabled)

	images = newCheckboxImages(t)
	images.GreyedDisabled = nil
	c = newCheckboxWithImages(t, images, widget.Greyed)
	c.GetWidget().Disabled = true
	is.Equal(c.CurrentImage(), images.Greyed)
}

// newCheckboxWithImages returns a 20x20 tri-state checkbox at the origin,
// drawn with images, in state.
func newCheckboxWithImages(t *testing.T, images *widget.CheckboxImage, state widget.CheckState) *widget.Checkbox {
	t.Helper()
	c := widget.NewCheckbox(widget.CheckboxOpts.TriState(), widget.CheckboxOpts.InitialState(state), widget.CheckboxOpts.Image(images))
	event.ExecuteDeferred()
	render(c, t)
	c.SetLocation(img.Rect(0, 0, 20, 20))
	return c
}

// newCheckboxImages returns checkbox images that are all different.
func newCheckboxImages(t *testing.T) *widget.CheckboxImage {
	t.Helper()
	return &widget.CheckboxImage{
		Unchecked: newNineSliceEmpty(t), UncheckedHovered: newNineSliceEmpty(t), UncheckedDisabled: newNineSliceEmpty(t),
		Checked: newNineSliceEmpty(t), CheckedHovered: newNineSliceEmpty(t), CheckedDisabled: newNineSliceEmpty(t),
		Greyed: newNineSliceEmpty(t), GreyedHovered: newNineSliceEmpty(t), GreyedDisabled: newNineSliceEmpty(t),
	}
}

// checkboxImagesFor returns the normal, disabled and hovered images for state.
func checkboxImagesFor(i *widget.CheckboxImage, state widget.CheckState) (normal, disabled, hovered *image.NineSlice) {
	switch state {
	case widget.Unchecked:
		return i.Unchecked, i.UncheckedDisabled, i.UncheckedHovered
	case widget.Checked:
		return i.Checked, i.CheckedDisabled, i.CheckedHovered
	case widget.Greyed:
		return i.Greyed, i.GreyedDisabled, i.GreyedHovered
	}
	return nil, nil, nil
}

// moveCursor puts the cursor at x on the check box's row, y 10, and
// updates w, so that it sees the cursor enter or leave.
func moveCursor(w widget.Updater, x int, t *testing.T) {
	t.Helper()
	inputOf(w).point(uitest.Use(t), x, 10, false)
	w.Update(&widget.UpdateObject{})
	event.ExecuteDeferred()
}
