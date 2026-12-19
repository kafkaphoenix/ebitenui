package main

import (
	"cmp"
	"fmt"
	img "image"
	"image/color"
	"strconv"
	"time"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/input"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
)

// tablePage shows a table of planets in the gallery's look, its header
// cells in its lists' colors: a click on a header sorts by its column, Shift and
// a click adds it, dragging a header's edge resizes it; with the keys, Up
// from the first row reaches the header, where Left and Right choose a
// column, Enter sorts, Shift+Enter adds and Ctrl+Left and Ctrl+Right
// resize.
func tablePage(res *uiResources) *page {
	c := newPageContentContainer()
	type planet struct {
		name  string
		moons int
		day   float64 // hours
	}
	planets := []any{
		&planet{"Mercury", 0, 4222.6}, &planet{"Venus", 0, 2802}, &planet{"Earth", 1, 24}, &planet{"Mars", 2, 24.7},
		&planet{"Jupiter", 95, 9.9}, &planet{"Saturn", 146, 10.7}, &planet{"Uranus", 28, 17.2}, &planet{"Neptune", 16, 16.1},
	}
	p := func(r any) *planet { return r.(*planet) }
	c.AddChild(widget.NewTable(
		widget.TableOpts.Columns(
			widget.TableColumn{Header: "Planet", Text: func(r any) string { return p(r).name },
				Compare: func(a, b any) int { return cmp.Compare(p(a).name, p(b).name) }, Width: 120},
			widget.TableColumn{Header: "Moons", Text: func(r any) string { return strconv.Itoa(p(r).moons) },
				Compare: func(a, b any) int { return cmp.Compare(p(a).moons, p(b).moons) }, Width: 90, Align: widget.TextPositionEnd},
			widget.TableColumn{Header: "Day (h)", Text: func(r any) string { return strconv.FormatFloat(p(r).day, 'f', 1, 64) },
				Compare: func(a, b any) int { return cmp.Compare(p(a).day, p(b).day) }, Width: 100, Align: widget.TextPositionEnd},
		),
		widget.TableOpts.Rows(planets),
		widget.TableOpts.Face(res.list.face),
		widget.TableOpts.TextColors(res.text.idleColor, res.text.idleColor),
		widget.TableOpts.HeaderImage(&widget.ButtonImage{
			Idle:    image.NewNineSliceColor(hexToColor(listFocusedBackground)),
			Hover:   image.NewNineSliceColor(hexToColor(listSelectedBackground)),
			Pressed: image.NewNineSliceColor(hexToColor(listSelectedBackground)),
		}),
		widget.TableOpts.ListParams(&widget.ListParams{
			// The lists' frame, its content cut square: its own mask cuts a
			// corner off the first row, which a list's entry padding clears.
			ScrollContainerImage: &widget.ScrollContainerImage{Idle: res.list.image.Idle, Disabled: res.list.image.Disabled,
				Mask: image.NewNineSliceColor(color.White)},
			ScrollContainerPadding: &widget.Insets{Left: 12, Top: 8, Bottom: 8},
			Slider: &widget.SliderParams{TrackImage: res.list.track, HandleImage: res.list.handle,
				MinHandleSize: res.list.handleSize, TrackPadding: res.list.trackPadding},
			EntryColor: res.list.entry,
		}),
		widget.TableOpts.WidgetOpts(widget.Opts.LayoutData(widget.RowLayoutData{MaxHeight: 260})),
	))
	return &page{title: "Table", content: c}
}

// knobPage shows knobs turned by dragging up or right and down or left,
// the wheel, or Left and Right once focused, each value under its knob;
// the Dial points where the pointer is, dragged around it.
func knobPage(res *uiResources) *page {
	c := newPageContentContainer()
	row := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout(widget.RowLayoutOpts.Spacing(30))))
	c.AddChild(row)
	for _, k := range []struct {
		name                string
		low, high, at, step int
		drag                widget.KnobDrag
	}{
		{"Volume", 0, 100, 70, 5, widget.KnobDragLinear}, {"Balance", -50, 50, 0, 5, widget.KnobDragLinear},
		{"Speed", 1, 10, 3, 1, widget.KnobDragLinear}, {"Dial", 0, 100, 50, 5, widget.KnobDragCircular},
	} {
		column := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout(
			widget.RowLayoutOpts.Direction(widget.DirectionVertical), widget.RowLayoutOpts.Spacing(6))))
		value := widget.NewText(widget.TextOpts.Text(fmt.Sprintf("%s %d", k.name, k.at), res.text.face, res.text.idleColor),
			widget.TextOpts.WidgetOpts(widget.Opts.LayoutData(widget.RowLayoutData{Position: widget.RowLayoutPositionCenter})))
		name := k.name
		column.AddChild(widget.NewKnob(
			widget.KnobOpts.MinMax(k.low, k.high), widget.KnobOpts.InitialCurrent(k.at), widget.KnobOpts.Step(k.step),
			widget.KnobOpts.Drag(k.drag),
			widget.KnobOpts.Params(&widget.KnobParams{FillColor: res.text.idleColor, IndicatorColor: res.text.idleColor}),
			widget.KnobOpts.WidgetOpts(widget.Opts.LayoutData(widget.RowLayoutData{Position: widget.RowLayoutPositionCenter})),
			widget.KnobOpts.ChangedHandler(func(args *widget.KnobChangedEventArgs) {
				value.SetLabel(fmt.Sprintf("%s %d", name, args.Current))
			}),
		), value)
		row.AddChild(column)
	}
	return &page{title: "Knob", content: c}
}

// promptPage shows prompts that show their key on the keyboard and their
// button on a gamepad: hold F or X to pay respects, press E or A to speak;
// one on a background, as in a hint bar.
func promptPage(res *uiResources) *page {
	c := newPageContentContainer()
	look := func() *widget.PromptParams {
		return &widget.PromptParams{CapFace: res.text.face, CapColor: res.text.idleColor, CapTextColor: color.Black,
			TextFace: res.text.face, TextColor: res.text.idleColor, RingColor: res.text.idleColor,
			DisabledCapColor: res.text.disabledColor, DisabledTextColor: res.text.disabledColor}
	}
	said := widget.NewText(widget.TextOpts.Text("Nothing yet", res.text.face, res.text.idleColor))
	respects, words := 0, 0
	trade := widget.NewPrompt(widget.PromptOpts.Text("Trade"), widget.PromptOpts.Key(ebiten.KeyT, ""),
		widget.PromptOpts.Button(ebiten.StandardGamepadButtonRightTop, "Y"), widget.PromptOpts.Params(look()),
		widget.PromptOpts.ActivatedHandler(func(*widget.PromptActivatedEventArgs) { said.SetLabel("Traded") }))
	trade.GetWidget().Disabled = true // until spoken
	bar := look()
	bar.Background = image.NewBorderedNineSliceColor(hexToColor(backgroundColor), res.separatorColor, 2)
	bar.Padding = &widget.Insets{Left: 12, Right: 12, Top: 6, Bottom: 6}
	c.AddChild(
		widget.NewPrompt(widget.PromptOpts.Text("Pay respects"), widget.PromptOpts.Key(ebiten.KeyF, ""),
			widget.PromptOpts.Button(ebiten.StandardGamepadButtonRightLeft, "X"), widget.PromptOpts.Hold(time.Second),
			widget.PromptOpts.Params(look()),
			widget.PromptOpts.ActivatedHandler(func(*widget.PromptActivatedEventArgs) {
				respects++
				said.SetLabel(fmt.Sprintf("Respects paid: %d", respects))
			})),
		widget.NewPrompt(widget.PromptOpts.Text("Speak"), widget.PromptOpts.Key(ebiten.KeyE, ""),
			widget.PromptOpts.Button(ebiten.StandardGamepadButtonRightBottom, "A"), widget.PromptOpts.Params(look()),
			widget.PromptOpts.ActivatedHandler(func(a *widget.PromptActivatedEventArgs) {
				words++
				on := "the keyboard"
				if a.Device == input.DeviceGamepad {
					on = "a gamepad"
				}
				said.SetLabel(fmt.Sprintf("Spoken %d times, last on %s", words, on))
				trade.GetWidget().Disabled = false
			})),
		trade,
		widget.NewPrompt(widget.PromptOpts.Text("Menu"), widget.PromptOpts.Key(ebiten.KeyM, ""),
			widget.PromptOpts.Button(ebiten.StandardGamepadButtonCenterRight, "Start"), widget.PromptOpts.Params(bar),
			widget.PromptOpts.ActivatedHandler(func(*widget.PromptActivatedEventArgs) { said.SetLabel("Menu opened") })),
		said,
	)
	return &page{title: "Prompt", content: c}
}

// textOverflowPage shows text too long for its room cut short with "…",
// whole in a tooltip on hover, and scrolling as a marquee.
func textOverflowPage(res *uiResources) *page {
	c := newPageContentContainer()
	long := "The Galilean moons, Io, Europa, Ganymede and Callisto, seen in 1610"
	narrow := widget.TextOpts.WidgetOpts(widget.Opts.LayoutData(widget.RowLayoutData{MaxWidth: 260}))
	c.AddChild(
		widget.NewText(widget.TextOpts.Text("Cut short, whole on hover:", res.text.smallFace, res.text.disabledColor)),
		widget.NewText(widget.TextOpts.Text(long, res.text.face, res.text.idleColor), widget.TextOpts.Overflow(widget.TextOverflowEllipsis), narrow),
		widget.NewText(widget.TextOpts.Text("Scrolling to its end and back:", res.text.smallFace, res.text.disabledColor)),
		widget.NewText(widget.TextOpts.Text(long, res.text.face, res.text.idleColor), widget.TextOpts.Overflow(widget.TextOverflowMarquee),
			widget.TextOpts.Marquee(40, time.Second), narrow),
		widget.NewButton(widget.ButtonOpts.Image(res.button.image), widget.ButtonOpts.TextPadding(res.button.padding),
			widget.ButtonOpts.Text("Continue the long campaign", res.button.face, res.button.text),
			widget.ButtonOpts.TextOverflow(widget.TextOverflowEllipsis),
			widget.ButtonOpts.WidgetOpts(widget.Opts.LayoutData(widget.RowLayoutData{MaxWidth: 180}))),
	)
	return &page{title: "Text Overflow", content: c}
}

// openTitledWindow opens a window whose title bar the window builds from
// its title: drag it by the bar, minimize it to the bar, close it, and
// resize it by its edges or both ways by the grip at its corner.
func openTitledWindow(res *uiResources, ui func() *ebitenui.UI) {
	contents := widget.NewContainer(
		widget.ContainerOpts.BackgroundImage(res.panel.image),
		widget.ContainerOpts.Layout(widget.NewRowLayout(widget.RowLayoutOpts.Padding(res.panel.padding))),
		widget.ContainerOpts.WidgetOpts(widget.Opts.MinSize(300, 140)),
	)
	contents.AddChild(widget.NewText(widget.TextOpts.Text("Drag me by the title, resize me by the corner.", res.text.face, res.text.idleColor),
		widget.TextOpts.MaxWidth(260)))
	w := widget.NewWindow(
		widget.WindowOpts.Contents(contents),
		widget.WindowOpts.Title("Titled Window"),
		widget.WindowOpts.MinimizeButton(), widget.WindowOpts.CloseButton(),
		widget.WindowOpts.Draggable(), widget.WindowOpts.Resizeable(), widget.WindowOpts.ResizeGrip(),
		widget.WindowOpts.MinSize(240, 120),
		widget.WindowOpts.Params(&widget.WindowParams{
			TitleFace: res.text.titleFace, TitleColor: res.text.idleColor,
			TitleBackground: res.panel.titleBar, ButtonImage: res.button.image,
		}),
	)
	_, h := w.GetContainer().PreferredSize()
	w.SetLocation(img.Rect(120, 120, 440, 120+h))
	ui().AddWindow(w)
}
