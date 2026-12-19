package widget_test

import (
	img "image"
	"image/color"
	"testing"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/uitest"
	"github.com/ebitenui/ebitenui/widget"

	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/input"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/matryer/is"
)

// The left button going down over a button tells of a press; coming up
// over it, of a release and a click.
func TestButton_MouseEvents(t *testing.T) {
	is := is.New(t)

	var pressed, released, clicked int
	b := newButton(t,
		widget.ButtonOpts.WidgetOpts(widget.Opts.MinSize(40, 20)),
		widget.ButtonOpts.PressedHandler(func(*widget.ButtonPressedEventArgs) { pressed++ }),
		widget.ButtonOpts.ReleasedHandler(func(*widget.ButtonReleasedEventArgs) { released++ }),
		widget.ButtonOpts.ClickedHandler(func(*widget.ButtonClickedEventArgs) { clicked++ }))
	_, drv := column(t, b)
	drv.Press(center(b.GetWidget().Rect))
	is.Equal([]int{pressed, released, clicked}, []int{1, 0, 0})
	drv.Release()
	is.Equal([]int{pressed, released, clicked}, []int{1, 1, 1})
}

func TestButton_PreferredSizeBeforeValidation(t *testing.T) {
	is := is.New(t)

	buttonImage := &widget.ButtonImage{
		Idle:    newNineSliceEmpty(t),
		Pressed: newNineSliceEmpty(t),
	}
	b := widget.NewButton(
		widget.ButtonOpts.Image(buttonImage),
		widget.ButtonOpts.WidgetOpts(widget.Opts.MinSize(60, 70)),
	)
	c := widget.NewContainer()
	c.AddChild(b)

	w, h := b.PreferredSize()
	is.Equal(w, 60)
	is.Equal(h, 70)
}

// A button that takes its look from a theme, sized before it joins a
// themed container, as a layout made ahead does, is sized without its image
// instead of panicking; in the container, its size takes the theme's image.
func TestButton_PreferredSizeBeforeItsTheme(t *testing.T) {
	is := is.New(t)

	b := widget.NewButton(widget.ButtonOpts.WidgetOpts(widget.Opts.MinSize(20, 10)))
	w, h := b.PreferredSize()
	is.Equal([]int{w, h}, []int{50, 50}) // no image yet: the size of a button with no content

	big := image.NewBorderedNineSliceColor(color.White, color.Black, 40)
	c := widget.NewContainer()
	c.GetWidget().SetTheme(&widget.Theme{ButtonTheme: &widget.ButtonParams{Image: &widget.ButtonImage{Idle: big, Pressed: big}}})
	c.AddChild(b)
	w, h = b.PreferredSize()
	is.Equal([]int{w, h}, []int{80, 80}) // the theme's image's corners

	labeled := widget.NewButton(widget.ButtonOpts.Image(&widget.ButtonImage{Idle: big, Pressed: big}),
		widget.ButtonOpts.Text("A label much wider than eighty pixels", loadFont(t), &widget.ButtonTextColor{Idle: color.White}))
	w, _ = labeled.PreferredSize()
	is.True(w > 200) // all it needs given: validated, so sized by its label
}

func newButton(t *testing.T, opts ...widget.ButtonOpt) *widget.Button {
	t.Helper()

	b := widget.NewButton(append(opts, widget.ButtonOpts.Image(&widget.ButtonImage{
		Idle:    newNineSliceEmpty(t),
		Pressed: newNineSliceEmpty(t),
	}))...)
	b.GetWidget().Queue().Run()
	render(b, t)
	return b
}

// A widget in a button's content is under the button: it takes the
// button's input layer, and the theme of what holds the button.
func TestButton_ContentUnderTheButton(t *testing.T) {
	is := is.New(t)

	inner := widget.NewButton(widget.ButtonOpts.Image(&widget.ButtonImage{Idle: newNineSliceEmpty(t), Pressed: newNineSliceEmpty(t)}))
	b := widget.NewButton(widget.ButtonOpts.Image(&widget.ButtonImage{Idle: newNineSliceEmpty(t), Pressed: newNineSliceEmpty(t)}), widget.ButtonOpts.Content(inner))
	theme := &widget.Theme{}
	holder := widget.NewContainer()
	holder.GetWidget().SetTheme(theme)
	holder.AddChild(b)
	holder.Validate()
	layer := &input.Layer{DebugLabel: "button", EventTypes: input.LayerEventTypeAll, RectFunc: func() img.Rectangle { return b.GetWidget().Rect }}
	var layers input.Layers
	b.GetWidget().ElevateToNewInputLayer(&layers, layer)

	is.Equal(inner.GetWidget().EffectiveInputLayer(), layer) // the button's layer
	is.Equal(inner.GetWidget().GetTheme(), theme)            // its holder's theme
}

// placedWidget counts the times a layout places it.
type placedWidget struct {
	*simpleWidget
	placed int
}

func (p *placedWidget) SetLocation(rect img.Rectangle) {
	p.simpleWidget.SetLocation(rect)
	p.placed++
}

// A button lays its content out when it moves or resizes, or when asked to
// (a window's relayout asks every widget in it), not on every frame.
func TestButton_ContentLaidOutWhenNeeded(t *testing.T) {
	is := is.New(t)

	content := &placedWidget{simpleWidget: newSimpleWidget(10, 10, nil)}
	b := newButton(t, widget.ButtonOpts.Content(content))
	screen := ebiten.NewImage(100, 100)
	b.SetLocation(img.Rect(0, 0, 40, 20))
	b.Render(screen)
	placed, at := content.placed, content.widget.Rect

	b.Render(screen)
	b.Render(screen)
	is.Equal(content.placed, placed) // the button stayed put

	b.SetLocation(img.Rect(10, 5, 50, 25))
	b.Render(screen)
	is.Equal(content.placed, placed+1)                      // laid out again
	is.Equal(content.widget.Rect, at.Add(img.Point{10, 5})) // following the button

	b.RequestRelayout()
	b.Render(screen)
	is.Equal(content.placed, placed+2) // asked to
}

// A button's graphic comes after its text, or before it with
// GraphicBeforeText.
func TestButton_GraphicBeforeText(t *testing.T) {
	is := is.New(t)
	for _, first := range []bool{false, true} {
		opts := []widget.ButtonOpt{widget.ButtonOpts.TextAndImage("Save", loadFont(t),
			&widget.GraphicImage{Idle: ebiten.NewImage(16, 16)}, &widget.ButtonTextColor{Idle: color.White})}
		if first {
			opts = append(opts, widget.ButtonOpts.GraphicBeforeText())
		}
		b := newButton(t, opts...)
		b.SetLocation(img.Rect(0, 0, 200, 40))
		render(b, t)
		g, txt := b.Graphic().GetWidget().Rect, b.Text().GetWidget().Rect
		is.Equal(g.Min.X < txt.Min.X, first)
	}
}

// A button's text set with SetText after the UI's update is laid out for
// its size as that frame draws.
func TestButton_SetTextLaidOutInItsFrame(t *testing.T) {
	is := is.New(t)
	b := widget.NewButton(widget.ButtonOpts.TextLabel("Go"))
	ui, _ := column(t, b)
	_, change := changer(t, ui)
	change(func() { b.SetText("Go much further than before") })
	w, _ := b.PreferredSize()
	is.Equal(b.GetWidget().Rect.Dx(), w)
}

// A button's text takes BBCode with TextProcessBBCode, its tags then
// not shown, and sits where TextPosition places it.
func TestButton_TextOptions(t *testing.T) {
	is := is.New(t)
	colors := &widget.ButtonTextColor{Idle: color.White}
	plain := newButton(t, widget.ButtonOpts.Text("go", loadFont(t), colors))
	for _, bb := range []bool{false, true} {
		b := newButton(t, widget.ButtonOpts.Text("[color=ff0000]go[/color]", loadFont(t), colors),
			widget.ButtonOpts.TextProcessBBCode(bb),
			widget.ButtonOpts.TextPosition(widget.TextPositionStart, widget.TextPositionEnd))
		w, _ := b.Text().PreferredSize()
		pw, _ := plain.Text().PreferredSize()
		is.Equal(w == pw, bb) // the tags shown only without BBCode
		is.Equal(*b.Text().ComputedParams().Position,
			widget.TextPositioning{HTextPosition: widget.TextPositionStart, VTextPosition: widget.TextPositionEnd})
	}
}

// A button's graphic keeps GraphicPadding around it: centered with its
// padding, a left padding moves it right by half.
func TestButton_GraphicPadding(t *testing.T) {
	is := is.New(t)
	icon := &widget.GraphicImage{Idle: ebiten.NewImage(16, 16)}
	at := func(opts ...widget.ButtonOpt) int {
		b := newButton(t, append(opts, widget.ButtonOpts.Graphic(icon))...)
		b.SetLocation(img.Rect(0, 0, 100, 40))
		render(b, t)
		return b.IconRect().Min.X
	}
	is.Equal(at(), 42)
	is.Equal(at(widget.ButtonOpts.GraphicPadding(widget.Insets{Left: 20})), 52)
}

// Click clicks a button as the pointer does: it tells of the click once,
// and a toggle button changes its state once and tells of it once; a
// disabled one does nothing. The button is not left pressed: the pointer
// over it then shows it hovered.
func TestButton_ClickedByCode(t *testing.T) {
	for name, tc := range map[string]struct {
		toggle, disabled bool
		clicked, changed int
		state            widget.CheckState
	}{
		"button":          {false, false, 1, 0, widget.Unchecked},
		"disabled":        {false, true, 0, 0, widget.Unchecked},
		"toggle":          {true, false, 1, 1, widget.Checked},
		"disabled toggle": {true, true, 0, 0, widget.Unchecked},
	} {
		t.Run(name, func(t *testing.T) {
			is := is.New(t)
			clicked, changed := 0, 0
			hover := color.RGBA{R: 255, A: 255}
			opts := []widget.ButtonOpt{
				widget.ButtonOpts.Text("b", loadFont(t), &widget.ButtonTextColor{Idle: color.White, Hover: hover, Pressed: color.Black}),
				widget.ButtonOpts.WidgetOpts(widget.Opts.MinSize(40, 20)),
				widget.ButtonOpts.ClickedHandler(func(*widget.ButtonClickedEventArgs) { clicked++ }),
				widget.ButtonOpts.StateChangedHandler(func(*widget.ButtonChangedEventArgs) { changed++ }),
			}
			if tc.toggle {
				opts = append(opts, widget.ButtonOpts.ToggleMode())
			}
			b := newButton(t, opts...)
			_, drv := column(t, b)
			b.GetWidget().Disabled = tc.disabled
			drv.Frames(1)
			b.Click()
			drv.Frames(2)
			is.Equal([]any{clicked, changed, b.State()}, []any{tc.clicked, tc.changed, tc.state})
			if !tc.toggle && !tc.disabled {
				drv.Cursor = center(b.GetWidget().Rect)
				drv.Frames(2)
				is.Equal(b.TextColorShown(), color.Color(hover)) // hovered, not pressed
			}
		})
	}
}

// A key pressing a button shows it pressed wherever the pointer is, and
// leaves its hover as the pointer has it: once the focus has gone, a
// button with the pointer on it shows hovered and tells as the pointer
// leaves, one with the pointer away shows idle.
func TestButton_AKeyPressKeepsItsHover(t *testing.T) {
	hover, pressed := color.RGBA{R: 255, A: 255}, color.RGBA{B: 255, A: 255}
	for name, tc := range map[string]struct {
		toggle, over bool
		presses      int
	}{
		"pointer on it":         {false, true, 1},
		"toggle, pointer away":  {true, false, 2},
		"pointer away":          {false, false, 1},
		"toggle, pointer on it": {true, true, 2},
	} {
		t.Run(name, func(t *testing.T) {
			is := is.New(t)
			exited := 0
			opts := []widget.ButtonOpt{
				widget.ButtonOpts.Text("b", loadFont(t), &widget.ButtonTextColor{Idle: color.White, Hover: hover, Pressed: pressed}),
				widget.ButtonOpts.WidgetOpts(widget.Opts.MinSize(40, 20)),
				widget.ButtonOpts.CursorExitedHandler(func(*widget.ButtonHoverEventArgs) { exited++ }),
			}
			if tc.toggle {
				opts = append(opts, widget.ButtonOpts.ToggleMode())
			}
			b, other := newButton(t, opts...), newButton(t, widget.ButtonOpts.WidgetOpts(widget.Opts.MinSize(40, 20)))
			ui, drv := column(t, b, other)
			drv.Cursor = img.Pt(600, 400)
			if tc.over {
				drv.Cursor = center(b.GetWidget().Rect)
			}
			ui.SetFocusedWidget(b)
			drv.Frames(2)
			drv.Keys[ebiten.KeyEnter] = true
			drv.Frames(2)
			is.Equal(b.TextColorShown(), color.Color(pressed)) // pressed by the key
			drv.Keys[ebiten.KeyEnter] = false
			drv.Frames(2)
			for range tc.presses - 1 {
				drv.Key(ebiten.KeyEnter)
			}
			ui.SetFocusedWidget(other)
			drv.Frames(2)
			want := color.Color(color.White)
			if tc.over {
				want = hover
			}
			is.Equal(b.TextColorShown(), want)
			drv.Cursor = img.Pt(600, 400)
			drv.Frames(2)
			is.Equal(exited, map[bool]int{true: 1, false: 0}[tc.over]) // told as the pointer left
		})
	}
}

// Press and Release, called by code, press the button and let go of it
// as the pointer does: it shows pressed wherever the pointer is, tells of
// the press, then of the click, and shows idle again.
func TestButton_PressedByCode(t *testing.T) {
	is := is.New(t)
	pressedColor := color.RGBA{B: 255, A: 255}
	presses, clicks := 0, 0
	b := newButton(t,
		widget.ButtonOpts.Text("b", loadFont(t), &widget.ButtonTextColor{Idle: color.White, Pressed: pressedColor}),
		widget.ButtonOpts.WidgetOpts(widget.Opts.MinSize(40, 20)),
		widget.ButtonOpts.PressedHandler(func(*widget.ButtonPressedEventArgs) { presses++ }),
		widget.ButtonOpts.ClickedHandler(func(*widget.ButtonClickedEventArgs) { clicks++ }))
	_, drv := column(t, b)
	drv.Cursor = img.Pt(600, 400)
	b.Press()
	drv.Frames(2)
	is.Equal(b.TextColorShown(), color.Color(pressedColor))
	is.Equal([]int{presses, clicks}, []int{1, 0})
	b.Release()
	drv.Frames(2)
	is.Equal(b.TextColorShown(), color.Color(color.White))
	is.Equal([]int{presses, clicks}, []int{1, 1})
}

// A button shows the image of its state: idle; hovered or focused;
// pressed, by the pointer or a finger on it, a key or Press, or checked,
// with its own image while hovered or focused; disabled, checked or not.
// The pointer pressing it follows it: dragged off, the button shows idle,
// or pressed with KeepPressedOnExit; a press begun elsewhere dragged onto
// it hovers nothing. Its graphic and its text color show the state too:
// idle, hovered, pressed or disabled.
func TestButton_ShowsItsState(t *testing.T) {
	rest := func(b *widget.Button, drv *uitest.Driver) {
		drv.Cursor = center(b.GetWidget().Rect)
		drv.Frames(1)
	}
	off := img.Pt(600, 400)
	for name, tc := range map[string]struct {
		opt  widget.ButtonOpt // nil if none
		set  func(b *widget.Button, ui *ebitenui.UI, drv *uitest.Driver)
		want string
	}{
		"idle":    {nil, func(*widget.Button, *ebitenui.UI, *uitest.Driver) {}, "idle"},
		"hovered": {nil, func(b *widget.Button, _ *ebitenui.UI, drv *uitest.Driver) { rest(b, drv) }, "hover"},
		"focused": {nil, func(b *widget.Button, ui *ebitenui.UI, _ *uitest.Driver) { ui.SetFocusedWidget(b) }, "hover"},
		"pressed on it": {nil, func(b *widget.Button, _ *ebitenui.UI, drv *uitest.Driver) {
			rest(b, drv)
			drv.Press(center(b.GetWidget().Rect))
		}, "pressed hover"},
		"pressed as the pointer comes": {nil, func(b *widget.Button, _ *ebitenui.UI, drv *uitest.Driver) {
			drv.Press(center(b.GetWidget().Rect))
		}, "pressed hover"},
		"touched": {nil, func(b *widget.Button, _ *ebitenui.UI, drv *uitest.Driver) {
			drv.Touches = []img.Point{center(b.GetWidget().Rect)}
		}, "pressed hover"},
		"pressed, dragged off": {nil, func(b *widget.Button, _ *ebitenui.UI, drv *uitest.Driver) {
			rest(b, drv)
			drv.Press(center(b.GetWidget().Rect))
			drv.Cursor = off
		}, "idle"},
		"pressed, dragged off, kept": {widget.ButtonOpts.KeepPressedOnExit(), func(b *widget.Button, _ *ebitenui.UI, drv *uitest.Driver) {
			rest(b, drv)
			drv.Press(center(b.GetWidget().Rect))
			drv.Cursor = off
		}, "pressed"},
		"hovered, then pressed elsewhere": {nil, func(b *widget.Button, _ *ebitenui.UI, drv *uitest.Driver) {
			rest(b, drv)
			drv.Press(off)
		}, "idle"},
		"pressed elsewhere, dragged on": {nil, func(b *widget.Button, _ *ebitenui.UI, drv *uitest.Driver) {
			drv.Press(off)
			drv.Cursor = center(b.GetWidget().Rect)
		}, "idle"},
		"pressed by a key": {nil, func(b *widget.Button, ui *ebitenui.UI, drv *uitest.Driver) {
			ui.SetFocusedWidget(b)
			drv.Frames(1)
			drv.Keys[ebiten.KeyEnter] = true
		}, "pressed hover"},
		"pressed by code": {nil, func(b *widget.Button, _ *ebitenui.UI, _ *uitest.Driver) { b.Press() }, "pressed"},
		"pressed by code, then dragged off": {nil, func(b *widget.Button, _ *ebitenui.UI, drv *uitest.Driver) {
			b.Press()
			b.Release()
			rest(b, drv)
			drv.Press(center(b.GetWidget().Rect))
			drv.Cursor = off
		}, "idle"},
		"checked":  {widget.ButtonOpts.ToggleMode(), func(b *widget.Button, _ *ebitenui.UI, _ *uitest.Driver) { b.SetState(widget.Checked) }, "pressed"},
		"disabled": {nil, func(b *widget.Button, _ *ebitenui.UI, _ *uitest.Driver) { b.GetWidget().Disabled = true }, "disabled"},
		"disabled, checked": {widget.ButtonOpts.ToggleMode(), func(b *widget.Button, _ *ebitenui.UI, _ *uitest.Driver) {
			b.SetState(widget.Checked)
			b.GetWidget().Disabled = true
		}, "pressed disabled"},
	} {
		t.Run(name, func(t *testing.T) {
			is := is.New(t)
			images := map[string]*image.NineSlice{}
			for _, n := range []string{"idle", "hover", "pressed", "pressed hover", "disabled", "pressed disabled"} {
				images[n] = newNineSliceEmpty(t)
			}
			opts := []widget.ButtonOpt{widget.ButtonOpts.WidgetOpts(widget.Opts.MinSize(40, 20)), widget.ButtonOpts.Image(&widget.ButtonImage{
				Idle: images["idle"], Hover: images["hover"], Pressed: images["pressed"], PressedHover: images["pressed hover"],
				Disabled: images["disabled"], PressedDisabled: images["pressed disabled"],
			})}
			graphics := &widget.GraphicImage{Idle: ebiten.NewImage(8, 8), Hover: ebiten.NewImage(8, 8),
				Pressed: ebiten.NewImage(8, 8), Disabled: ebiten.NewImage(8, 8)}
			colors := &widget.ButtonTextColor{Idle: color.NRGBA{1, 0, 0, 255}, Hover: color.NRGBA{2, 0, 0, 255},
				Pressed: color.NRGBA{3, 0, 0, 255}, Disabled: color.NRGBA{4, 0, 0, 255}}
			opts = append(opts, widget.ButtonOpts.TextAndImage("Go", loadFont(t), graphics, colors))
			if tc.opt != nil {
				opts = append(opts, tc.opt)
			}
			b := widget.NewButton(opts...)
			ui, drv := column(t, b)
			drv.Cursor = off
			drv.Frames(1)
			tc.set(b, ui, drv)
			drv.Frames(2)
			shown := "none"
			for n, i := range images {
				if i == b.ImageShown() {
					shown = n
				}
			}
			is.Equal(shown, tc.want)
			graphic, tint := graphics.Idle, colors.Idle // of the state shown
			switch tc.want {
			case "hover":
				graphic, tint = graphics.Hover, colors.Hover
			case "pressed", "pressed hover":
				graphic, tint = graphics.Pressed, colors.Pressed
			case "disabled", "pressed disabled":
				graphic, tint = graphics.Disabled, colors.Disabled
			}
			is.True(b.Graphic().Image == graphic)
			is.Equal(b.TextColorShown(), tint)
		})
	}
}

// A button's graphic given by its theme shows its state as one given by
// its options does, with no text colors in the theme.
func TestButton_ThemeGraphicShowsItsState(t *testing.T) {
	is := is.New(t)
	ns := newNineSliceEmpty(t)
	graphics := &widget.GraphicImage{Idle: ebiten.NewImage(8, 8), Hover: ebiten.NewImage(8, 8)}
	b := widget.NewButton(widget.ButtonOpts.WidgetOpts(widget.Opts.MinSize(40, 20)))
	box := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout()))
	box.GetWidget().SetTheme(&widget.Theme{ButtonTheme: &widget.ButtonParams{Image: &widget.ButtonImage{Idle: ns, Pressed: ns}, GraphicImage: graphics}})
	box.AddChild(b)
	ui, drv := column(t, box)
	ui.ClearFocus()
	drv.Cursor = img.Pt(600, 400) // off it
	drv.Frames(1)
	is.True(b.Graphic().Image == graphics.Idle)
	drv.Cursor = center(b.GetWidget().Rect)
	drv.Frames(2)
	is.True(b.Graphic().Image == graphics.Hover)
}

// SetImage gives a button its images, the theme's where it gives none, as
// Validate would.
func TestButton_SetImage(t *testing.T) {
	is := is.New(t)
	themed, own, other := newNineSliceEmpty(t), newNineSliceEmpty(t), newNineSliceEmpty(t)
	b := widget.NewButton(widget.ButtonOpts.Image(&widget.ButtonImage{Idle: own, Pressed: own}),
		widget.ButtonOpts.WidgetOpts(widget.Opts.MinSize(40, 20)))
	box := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout()))
	box.GetWidget().SetTheme(&widget.Theme{ButtonTheme: &widget.ButtonParams{Image: &widget.ButtonImage{Idle: themed, Pressed: themed}}})
	box.AddChild(b)
	_, drv := column(t, box)
	b.SetImage(&widget.ButtonImage{Idle: other})
	is.True(b.Image().Idle == other)
	is.True(b.Image().Pressed == themed) // the theme's, not none
	b.Press()
	drv.Frames(1)
	is.True(b.ImageShown() == themed)
}

// SetGraphicImage gives a button a graphic it had none of, which shows its
// state; another changes the one it shows; nil takes it away.
func TestButton_SetGraphicImage(t *testing.T) {
	is := is.New(t)
	b := widget.NewButton(widget.ButtonOpts.TextLabel("Go"), widget.ButtonOpts.WidgetOpts(widget.Opts.MinSize(80, 30)))
	ui, drv := column(t, b)
	ui.ClearFocus()
	drv.Cursor = img.Pt(600, 400) // off it
	is.True(b.Graphic() == nil)

	icon := &widget.GraphicImage{Idle: ebiten.NewImage(12, 12), Hover: ebiten.NewImage(12, 12)}
	b.SetGraphicImage(icon)
	drv.Frames(2)
	is.True(b.Graphic().Image == icon.Idle)
	is.True(b.Graphic().GetWidget().Rect.Overlaps(b.GetWidget().Rect)) // laid out in the button
	drv.Cursor = center(b.GetWidget().Rect)
	drv.Frames(2)
	is.True(b.Graphic().Image == icon.Hover)

	other := &widget.GraphicImage{Idle: ebiten.NewImage(12, 12)}
	b.SetGraphicImage(other)
	drv.Frames(1)
	is.True(b.Graphic().Image == other.Idle) // no Hover: Idle

	b.SetGraphicImage(nil)
	drv.Frames(1)
	is.True(b.Graphic() == nil)
	is.Equal(b.TextLabel(), "Go")
	is.True(b.Text().GetWidget().IsVisible())
}
