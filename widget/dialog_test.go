package widget_test

import (
	img "image"
	"image/color"
	"testing"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/uitest"
	"github.com/ebitenui/ebitenui/widget"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/matryer/is"
)

func newDialog(t *testing.T, opts ...widget.DialogOpt) (*widget.Dialog, *[]widget.DialogChoiceEventArgs) {
	t.Helper()

	var choices []widget.DialogChoiceEventArgs
	ns := newNineSliceEmpty(t)
	d := widget.NewDialog(append([]widget.DialogOpt{
		widget.DialogOpts.Title("Dust storm"),
		widget.DialogOpts.Message("A storm is coming over the landing site. Recall the rover?"),
		widget.DialogOpts.Choices("Recall", "Keep going"),
		widget.DialogOpts.MaxWidth(200),
		widget.DialogOpts.TitleText(loadFont(t), color.White),
		widget.DialogOpts.MessageText(loadFont(t), color.White),
		widget.DialogOpts.ButtonParams(&widget.ButtonParams{
			Image:     &widget.ButtonImage{Idle: ns, Pressed: ns},
			TextFace:  loadFont(t),
			TextColor: &widget.ButtonTextColor{Idle: color.White},
		}),
		widget.DialogOpts.ChoiceHandler(func(args *widget.DialogChoiceEventArgs) { choices = append(choices, *args) }),
	}, opts...)...)
	return d, &choices
}

// The dialog holds its title, its message wrapped at MaxWidth, and a
// button per choice under them, in order, each its Choice; no Choice past
// them.
func TestDialog_Contents(t *testing.T) {
	is := is.New(t)

	d, _ := newDialog(t)
	render(d.Contents(), t)

	kids := d.Contents().ChildrenForTest()
	is.Equal(len(kids), 4)
	message, ok := kids[1].(*widget.Text)
	is.True(ok)
	is.True(len(message.Measurements().ProcessedLines()) > 1) // wrapped
	is.True(d.Choice(0) == kids[2])
	is.True(d.Choice(1) == kids[3])
	is.True(d.Choice(-1) == nil)
	is.True(d.Choice(2) == nil)
}

// A choice is reported with its index and the label its button shows, and
// closes the dialog; a choice disabled is not chosen.
func TestDialog_Choice(t *testing.T) {
	for name, c := range map[string]struct {
		change func(b *widget.Button)
		label  string // "" for none chosen
	}{
		"as made":   {func(*widget.Button) {}, "Keep going"},
		"relabeled": {func(b *widget.Button) { b.SetText("Press on") }, "Press on"},
		"disabled":  {func(b *widget.Button) { b.GetWidget().Disabled = true }, ""},
	} {
		t.Run(name, func(t *testing.T) {
			is := is.New(t)

			d, choices := newDialog(t)
			c.change(d.Choice(1))
			ui, drv := openWindow(t, d.Window())
			drv.ClickIn(d.Choice(1).GetWidget().Rect)

			if c.label == "" {
				is.Equal(len(*choices), 0)
				is.True(ui.IsWindowOpen(d.Window()))
				return
			}
			is.Equal(len(*choices), 1)
			is.Equal((*choices)[0].Choice, 1)
			is.Equal((*choices)[0].Label, c.label)
			is.True(!ui.IsWindowOpen(d.Window()))
		})
	}
}

// With KeepOpen, a choice leaves the dialog open.
func TestDialog_KeepOpen(t *testing.T) {
	is := is.New(t)

	d, choices := newDialog(t, widget.DialogOpts.KeepOpen())
	ui, drv := openWindow(t, d.Window())
	drv.ClickIn(d.Choice(0).GetWidget().Rect)

	is.Equal(len(*choices), 1)
	is.True(ui.IsWindowOpen(d.Window()))
}

// A dialog's window takes the options given through WindowOpts: with a
// transition, a choice starts it on its way out.
func TestDialog_WindowOpts(t *testing.T) {
	is := is.New(t)

	d, _ := newDialog(t, widget.DialogOpts.WindowOpts(
		widget.WindowOpts.Transition(widget.WindowTransition{Duration: 4, Out: widget.WindowMotion{Offset: img.Pt(0, 20)}}),
	))
	ui, drv := openWindow(t, d.Window())
	drv.ClickIn(d.Choice(0).GetWidget().Rect)

	is.True(d.Window().Closing())        // easing out
	is.True(ui.IsWindowOpen(d.Window())) // not yet removed
}

// CenterIn places the dialog at its preferred size in the middle of an area.
func TestDialog_CenterIn(t *testing.T) {
	is := is.New(t)

	d, _ := newDialog(t)
	d.CenterIn(img.Rect(100, 50, 500, 450))

	w, h := d.Contents().PreferredSize()
	r := d.Window().GetContainer().GetWidget().Rect
	is.Equal(r.Size(), img.Pt(w, h))
	is.Equal(r.Min.Add(r.Max), img.Pt(600, 500)) // centered: twice the area's middle
}

// Without a background of its own, the dialog draws its theme's panel
// background and follows the theme; given one, it keeps it.
func TestDialog_ThemeBackground(t *testing.T) {
	is := is.New(t)

	dark := &widget.Theme{PanelTheme: &widget.PanelParams{BackgroundImage: newNineSliceEmpty(t)}}
	light := &widget.Theme{PanelTheme: &widget.PanelParams{BackgroundImage: newNineSliceEmpty(t)}}
	background := func(d *widget.Dialog, theme *widget.Theme) any { // validated through its window, as the UI does
		w := d.Window().GetContainer()
		w.GetWidget().SetTheme(theme)
		w.Validate()
		return d.Contents().ComputedParams().BackgroundImage
	}

	d, _ := newDialog(t)
	is.True(background(d, dark) == dark.PanelTheme.BackgroundImage)
	is.True(background(d, light) == light.PanelTheme.BackgroundImage)

	own := newNineSliceEmpty(t)
	d, _ = newDialog(t, widget.DialogOpts.BackgroundImage(own))
	is.True(background(d, dark) == own)
}

// A dialog shows in the middle of its UI's screen unless placed, and stays
// there as the screen's size changes; placed with CenterIn, it stays where
// it was placed.
func TestDialog_CenteredByDefault(t *testing.T) {
	is := is.New(t)
	d, _ := newDialog(t)
	ui := &ebitenui.UI{Container: widget.NewContainer()}
	ui.AddWindow(d.Window())
	frame(ui, ebiten.NewImage(640, 480))
	w, h := d.Contents().PreferredSize()
	r := d.Window().GetContainer().GetWidget().Rect
	is.Equal(r.Size(), img.Pt(w, h))
	is.Equal(r.Min.Add(r.Max), img.Pt(640, 480)) // centered: twice the screen's middle
	frame(ui, ebiten.NewImage(800, 600))
	r = d.Window().GetContainer().GetWidget().Rect
	is.Equal(r.Min.Add(r.Max), img.Pt(800, 600)) // still

	d.CenterIn(img.Rect(0, 0, 400, 300))
	frame(ui, ebiten.NewImage(1000, 700))
	r = d.Window().GetContainer().GetWidget().Rect
	is.Equal(r.Min.Add(r.Max), img.Pt(400, 300)) // where it was placed
}

// With BackChoice, Back, from Escape or a gamepad, chooses that choice as
// its button would, closing the dialog; without, or with the choice
// disabled, Back is the UI's, and the dialog stays.
func TestDialog_BackChoice(t *testing.T) {
	is := is.New(t)
	for _, c := range []struct {
		opts     []widget.DialogOpt
		disabled bool
		want     []int
	}{
		{[]widget.DialogOpt{widget.DialogOpts.BackChoice(1)}, false, []int{1}},
		{[]widget.DialogOpt{widget.DialogOpts.BackChoice(1)}, true, nil},
		{nil, false, nil},
	} {
		d, choices := newDialog(t, c.opts...)
		d.Choice(1).GetWidget().Disabled = c.disabled
		backs := 0
		ui := &ebitenui.UI{Container: widget.NewContainer(), KeyFocus: true, BackHandler: func() { backs++ }}
		ui.AddWindow(d.Window())
		drv := uitest.New(t, 640, 480, ui.Update, ui.Draw)
		drv.Frames(1)
		drv.Key(ebiten.KeyEscape)
		got := make([]int, 0, len(*choices))
		for _, ch := range *choices {
			got = append(got, ch.Choice)
		}
		is.Equal(len(got), len(c.want))
		if len(c.want) > 0 {
			is.Equal(got, c.want)
		}
		is.Equal(ui.IsWindowOpen(d.Window()), c.want == nil)
		is.Equal(backs, map[bool]int{true: 0, false: 1}[c.want != nil])
	}
}

// With FocusChoice, the choice takes the focus as the dialog opens and
// Enter chooses it; as the dialog closes, the focus goes back to the
// widget focused before. A choice out of range takes nothing.
func TestDialog_FocusChoice(t *testing.T) {
	for name, c := range map[string]struct {
		focus  int
		chosen bool
	}{
		"the second":       {1, true},
		"past the last":    {2, false},
		"before the first": {-1, false},
	} {
		t.Run(name, func(t *testing.T) {
			is := is.New(t)

			d, choices := newDialog(t, widget.DialogOpts.FocusChoice(c.focus))
			ns := newNineSliceEmpty(t)
			before := widget.NewButton(widget.ButtonOpts.Image(&widget.ButtonImage{Idle: ns, Pressed: ns}))
			ui := &ebitenui.UI{Container: widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout())), KeyFocus: true}
			ui.Container.AddChild(before)
			drv := uitest.New(t, 640, 480, ui.Update, ui.Draw)
			drv.Frames(1)
			ui.SetFocusedWidget(before)

			ui.AddWindow(d.Window())
			drv.Frames(1)
			drv.Key(ebiten.KeyEnter)
			if !c.chosen {
				is.Equal(len(*choices), 0)
				is.True(ui.IsWindowOpen(d.Window()))
				return
			}
			is.Equal(len(*choices), 1)
			is.Equal((*choices)[0].Choice, 1)
			is.True(!ui.IsWindowOpen(d.Window()))
			is.True(ui.GetFocusedWidget() == before)
		})
	}
}

// Padding sets the room around the dialog's contents and Spacing the room
// between them; ButtonParams is the choice buttons' whole look, their
// least size too.
func TestDialog_PaddingSpacingAndButtonLook(t *testing.T) {
	is := is.New(t)

	pad := &widget.Insets{Left: 30, Top: 20, Right: 5, Bottom: 5}
	ns := newNineSliceEmpty(t)
	d, _ := newDialog(t, widget.DialogOpts.Padding(pad), widget.DialogOpts.Spacing(25),
		widget.DialogOpts.ButtonParams(&widget.ButtonParams{
			Image: &widget.ButtonImage{Idle: ns, Pressed: ns}, TextFace: loadFont(t),
			TextColor: &widget.ButtonTextColor{Idle: color.White}, MinSize: &img.Point{60, 50},
		}))
	openWindow(t, d.Window())

	box := d.Contents().GetWidget().Rect
	kids := d.Contents().ChildrenForTest()
	title, message, button := kids[0].GetWidget().Rect, kids[1].GetWidget().Rect, d.Choice(0).GetWidget().Rect
	is.Equal(title.Min, box.Min.Add(img.Pt(30, 20)))
	is.Equal(message.Min.Y-title.Max.Y, 25)
	is.Equal(button.Min.Y-message.Max.Y, 25)
	is.True(button.Dy() >= 50) // the look's least size
}
