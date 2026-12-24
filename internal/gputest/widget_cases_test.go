package gputest_test

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/event"
	"github.com/ebitenui/ebitenui/internal/widgetcatalog"
	"github.com/ebitenui/ebitenui/uitest"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
)

// A widgetCase is a widget shown alone, for the allocation test: make
// builds it into the case's interface and returns it, and each state puts
// it in a use of its own. A widget made by NewX has at least one case of
// widget X, with its states idle and in use: hovered, pressed, focused,
// moving or changing, as fits it.
type widgetCase struct {
	widget string // X, for NewX
	name   string // the case, when the widget has more than one
	make   func(e *caseEnv) widget.HasWidget
	states []caseState
}

// A caseState puts a case's widget in a use: set once it is laid out,
// before the measured frames, and step before each frame's update. A
// state that points has the pointer on the widget, one that moves
// changes the picture from frame to frame, and one with inUse says how it
// is in use, checked after its frames; all are checked, so no state
// measures a widget doing nothing. A state in use changes something on
// most frames. allocs and drawAllocs are how many allocations an update
// and a draw make at most, the text cache on or off, none unless the case
// says why (allowing). An event fired with handlers costs one, its args;
// one without, none.
type caseState struct {
	name               string
	set                func(e *caseEnv)
	step               func(e *caseEnv, frame int)
	inUse              func(e *caseEnv) bool
	points, moves      bool
	allocs, drawAllocs uint64
}

// allowing returns s allowing upd allocations an update and drw a draw.
func (s caseState) allowing(upd, drw uint64) caseState {
	s.allocs, s.drawAllocs = upd, drw
	return s
}

// A caseEnv is a case's interface while it runs: its UI and root, the
// stand-in devices, the widget measured, and a window it opened, for its
// states to check.
type caseEnv struct {
	ui      *ebitenui.UI
	root    *widget.Container
	devices *uitest.Devices
	shown   widget.HasWidget
	window  *widget.Window
	pressAt image.Point // where a state pressed, for one whose widget moves
}

// shownAs returns the widget measured as a T, nil if it isn't one.
func shownAs[T any](e *caseEnv) T {
	w, _ := e.shown.(T)
	return w
}

// add puts w in the root, at its preferred size.
func (e *caseEnv) add(w widget.PreferredSizeLocateableWidget) widget.HasWidget {
	e.root.AddChild(w)
	return w
}

// center is the middle of the widget measured.
func (e *caseEnv) center() image.Point {
	r := e.shown.GetWidget().Rect
	return image.Pt((r.Min.X+r.Max.X)/2, (r.Min.Y+r.Max.Y)/2)
}

// addHigh puts a widget as tall as all it holds in the root, up to h
// pixels high, so it scrolls.
func (e *caseEnv) addHigh(w widget.PreferredSizeLocateableWidget, h int) widget.HasWidget {
	w.GetWidget().LayoutData = widget.RowLayoutData{MaxHeight: h}
	return e.add(w)
}

// listArrow is the middle of the list's up or down arrow, the default 20
// pixels tall.
func listArrow(e *caseEnv, up bool) image.Point {
	r := e.shown.GetWidget().Rect
	if up {
		return image.Pt((r.Min.X+r.Max.X)/2, r.Min.Y+10)
	}
	return image.Pt((r.Min.X+r.Max.X)/2, r.Max.Y-10)
}

// offset is a frame's distance from where a drag starts: 4 pixels a frame
// to 20, back to -20 and to 0 again.
func offset(frame int) int {
	t := frame * 4 % 80
	switch {
	case t <= 20:
		return t
	case t <= 60:
		return 40 - t
	}
	return t - 80
}

// The states most widgets share.
var (
	idle = caseState{name: "idle"}
	// animating is a widget moving by itself.
	animating = caseState{name: "animating", moves: true}
	hovered   = caseState{name: "hovered", points: true, set: func(e *caseEnv) { e.devices.Cursor = e.center() }}
	pressed   = caseState{name: "pressed", points: true, set: func(e *caseEnv) {
		e.devices.Cursor = e.center()
		e.devices.Mouse[ebiten.MouseButtonLeft] = true
	}}
	// focused gives the focus to the first of the UI's widgets that keys
	// and gamepads reach, as moving the focus would.
	focused = caseState{name: "focused", set: func(e *caseEnv) {
		if fs := e.root.GetFocusers(); len(fs) > 0 {
			e.ui.SetFocusedWidget(fs[0])
		}
	}}
	// dragged holds the button down on the widget's middle and moves the
	// pointer back and forth from there, diagonally.
	dragged = caseState{name: "dragged", points: true, moves: true,
		set: func(e *caseEnv) {
			e.devices.Cursor = e.center()
			e.devices.Mouse[ebiten.MouseButtonLeft] = true
		},
		step: func(e *caseEnv, frame int) {
			e.devices.Cursor = e.center().Add(image.Pt(offset(frame), offset(frame)))
		}}
	// windowDragged holds the button down on the window's title and moves
	// the pointer back and forth from there, diagonally, the window
	// following it.
	windowDragged = caseState{name: "dragged", moves: true,
		set: func(e *caseEnv) {
			r := e.window.TitleBar.GetWidget().Rect
			e.pressAt = image.Pt(r.Min.X+20, (r.Min.Y+r.Max.Y)/2) // clear of its buttons
			e.devices.Cursor = e.pressAt
			e.devices.Mouse[ebiten.MouseButtonLeft] = true
		},
		step: func(e *caseEnv, frame int) {
			e.devices.Cursor = e.pressAt.Add(image.Pt(offset(frame), offset(frame)))
		},
		inUse: func(e *caseEnv) bool { return e.window.GetContainer().GetWidget().Rect.Min != image.Pt(300, 20) }}
	// windowKeyed focuses the window's first button, has the keys move the
	// window by the Menu key, and taps Right every other frame, five times,
	// then Left five, moving it a step a tap.
	windowKeyed = caseState{name: "keyed", moves: true,
		set: func(e *caseEnv) { e.ui.SetFocusedWidget(e.window.GetContainer().GetFocusers()[0]) },
		step: func(e *caseEnv, frame int) {
			tap := frame%2 == 0
			e.devices.Keys[ebiten.KeyContextMenu] = frame == 0
			e.devices.Keys[ebiten.KeyRight] = frame > 0 && tap && frame%20 < 10
			e.devices.Keys[ebiten.KeyLeft] = frame > 0 && tap && frame%20 >= 10
		},
		inUse: func(e *caseEnv) bool { return e.ui.MovingWindow() == e.window }}
	// padDragged picks up the drag source holding the focus by a gamepad's
	// Activate, then has the drag go down a drop target every other frame,
	// five times, then up five.
	padDragged = caseState{name: "pad", moves: true,
		set: func(e *caseEnv) {
			e.ui.GamepadFocus = true
			e.devices.Pads = make([]uitest.Pad, 1)
			focused.set(e)
		},
		step: func(e *caseEnv, frame int) {
			b, tap := &e.devices.Pads[0].Buttons, frame%2 == 0
			b[ebiten.StandardGamepadButtonRightBottom] = frame == 0
			b[ebiten.StandardGamepadButtonLeftBottom] = frame > 0 && tap && frame%20 < 10
			b[ebiten.StandardGamepadButtonLeftTop] = frame > 0 && tap && frame%20 >= 10
		},
		inUse: func(e *caseEnv) bool { return e.window != nil && e.ui.IsWindowOpen(e.window) }}
	// wheeled turns the wheel over the widget a notch a frame, 40 pixels,
	// down five times then up five. A notch fires the ScrolledEvent of
	// each widget under the pointer, the view's ScrollMovedEvent and the
	// slider's ChangedEvent: an allocation an update, the ScrolledEvent's,
	// which the view's slider listens to.
	wheeled = caseState{name: "wheeled", points: true, moves: true, allocs: 1,
		set: func(e *caseEnv) { e.devices.Cursor = e.center() },
		step: func(e *caseEnv, frame int) {
			e.devices.WheelY, e.devices.ScrollY = -1, -40
			if frame%10 >= 5 {
				e.devices.WheelY, e.devices.ScrollY = 1, 40
			}
		}}
	// arrowStepped clicks a list's down arrow, along its bottom, every
	// other frame, five times, then its up arrow, along its top, five:
	// each click brings an entry to the view's top.
	arrowStepped = caseState{name: "stepped", points: true, moves: true,
		set: func(e *caseEnv) { e.devices.Cursor = listArrow(e, false) },
		step: func(e *caseEnv, frame int) {
			e.devices.Cursor = listArrow(e, frame%20 >= 10)
			e.devices.Mouse[ebiten.MouseButtonLeft] = frame%2 == 0
		}}
	// keyedScroll gives the focus to the first widget keys reach, a view
	// with nothing inside that takes it taking it itself, and taps Down
	// every other frame, five times, then Up five: a tap scrolls the view a
	// notch.
	keyedScroll = caseState{name: "keyed", moves: true, set: focused.set,
		step: func(e *caseEnv, frame int) {
			tap := frame%2 == 0
			e.devices.Keys[ebiten.KeyDown] = tap && frame%20 < 10
			e.devices.Keys[ebiten.KeyUp] = tap && frame%20 >= 10
		},
		inUse: func(e *caseEnv) bool {
			s := widget.ScrollContainerHolding(e.ui.GetFocusedWidget())
			return s != nil && s.IsFocused()
		}}
	// headerKeys focuses a table, moves the keys to its header with Up,
	// and taps Right every other frame, five times, then Left five,
	// choosing its columns.
	headerKeys = caseState{name: "header", moves: true, set: focused.set,
		step: func(e *caseEnv, frame int) {
			tap := frame%2 == 0
			e.devices.Keys[ebiten.KeyUp] = frame == 0
			e.devices.Keys[ebiten.KeyRight] = frame > 0 && tap && frame%20 < 10
			e.devices.Keys[ebiten.KeyLeft] = frame > 0 && tap && frame%20 >= 10
		},
		inUse: func(e *caseEnv) bool { return shownAs[*widget.Table](e).HeaderFocus() >= 0 }}
	// headerResized is headerKeys with Ctrl held: the taps widen the
	// column, then narrow it.
	headerResized = caseState{name: "resized", moves: true, set: focused.set,
		step: func(e *caseEnv, frame int) {
			headerKeys.step(e, frame)
			e.devices.Keys[ebiten.KeyControl] = frame > 0
		},
		inUse: headerKeys.inUse}
	// keyedMarker focuses a color picker's wheel or square and taps Right
	// every other frame, five times, then Left five, moving its marker.
	keyedMarker = caseState{name: "keyed", moves: true, set: focused.set,
		step: func(e *caseEnv, frame int) {
			tap := frame%2 == 0
			e.devices.Keys[ebiten.KeyRight] = tap && frame%20 < 10
			e.devices.Keys[ebiten.KeyLeft] = tap && frame%20 >= 10
		},
		inUse: func(e *caseEnv) bool {
			fs := shownAs[*widget.ColorPicker](e).GetFocusers()
			return len(fs) > 0 && e.ui.GetFocusedWidget() == fs[0]
		}}
	// circled holds the button down on the widget's top and swings the
	// pointer round its middle, a quarter turn each way.
	circled = caseState{name: "circled", points: true, moves: true,
		set: func(e *caseEnv) {
			e.devices.Cursor = e.center().Add(image.Pt(0, -15))
			e.devices.Mouse[ebiten.MouseButtonLeft] = true
		},
		step: func(e *caseEnv, frame int) {
			a := float64(offset(frame)) / 20 * math.Pi / 2
			e.devices.Cursor = e.center().Add(image.Pt(int(15*math.Sin(a)), -int(15*math.Cos(a))))
		}}
	// turned holds the button down on the widget's middle and moves the
	// pointer back and forth from there, up and to the right, as a knob is
	// turned: down and to the right would turn it nothing.
	turned = caseState{name: "dragged", points: true, moves: true,
		set: dragged.set,
		step: func(e *caseEnv, frame int) {
			e.devices.Cursor = e.center().Add(image.Pt(offset(frame), -offset(frame)))
		}}
)

func minSize(w, h int) widget.Opt { return widget.Opts.MinSize(w, h) }

func pages(n int) []widget.PreferredSizeLocateableWidget {
	out := make([]widget.PreferredSizeLocateableWidget, n)
	for i := range out {
		out[i] = widget.NewText(widget.TextOpts.TextLabel(fmt.Sprintf("Page %d", i)), widget.TextOpts.WidgetOpts(minSize(200, 60)))
	}
	return out
}

var widgetCases = []widgetCase{
	{widget: "Button", make: func(e *caseEnv) widget.HasWidget {
		return e.add(widget.NewButton(widget.ButtonOpts.TextLabel("Play"), widget.ButtonOpts.WidgetOpts(minSize(120, 30))))
	}, states: []caseState{idle, hovered, pressed, focused}},
	{widget: "Button", name: "attention", make: func(e *caseEnv) widget.HasWidget {
		return e.add(widget.NewButton(widget.ButtonOpts.TextLabel("Play"), widget.ButtonOpts.WidgetOpts(minSize(120, 30)),
			widget.ButtonOpts.Attention(widget.ButtonAttentionPulse)))
	}, states: []caseState{animating}},
	{widget: "Button", name: "sweep", make: func(e *caseEnv) widget.HasWidget { // its band moving through the measured frames
		return e.add(widget.NewButton(widget.ButtonOpts.TextLabel("Play"), widget.ButtonOpts.WidgetOpts(minSize(120, 30)),
			widget.ButtonOpts.Attention(widget.ButtonAttentionSweep)))
	}, states: []caseState{animating}},
	{widget: "Button", name: "masked", make: func(e *caseEnv) widget.HasWidget { // its mask read once, as first drawn
		return e.add(widget.NewButton(widget.ButtonOpts.TextLabel("Play"), widget.ButtonOpts.WidgetOpts(minSize(120, 30)),
			widget.ButtonOpts.IgnoreTransparentPixels(true)))
	}, states: []caseState{idle, hovered, pressed}},
	{widget: "Canvas", make: func(e *caseEnv) widget.HasWidget {
		return e.add(widget.NewCanvas(widget.CanvasOpts.WidgetOpts(minSize(100, 100)),
			widget.CanvasOpts.DrawFunc(func(*ebiten.Image, image.Rectangle) {})))
	}, states: []caseState{idle, hovered, {name: "redrawn", step: func(e *caseEnv, _ int) {
		shownAs[*widget.Canvas](e).MarkChanged()
	}}}},
	{widget: "Carousel", make: func(e *caseEnv) widget.HasWidget {
		return e.add(widget.NewCarousel(widget.CarouselOpts.Pages(pages(3)...)))
	}, states: []caseState{idle, hovered, focused}},
	{widget: "Carousel", name: "sliding", make: func(e *caseEnv) widget.HasWidget {
		return e.add(widget.NewCarousel(widget.CarouselOpts.Pages(pages(3)...), widget.CarouselOpts.Loop(),
			widget.CarouselOpts.AutoAdvance(200*time.Millisecond), widget.CarouselOpts.SlideTime(100*time.Millisecond)))
	}, states: []caseState{animating, {name: "keyed", moves: true, // Right turns it while an arrow holds the focus
		set:   focused.set,
		step:  func(e *caseEnv, frame int) { e.devices.Keys[ebiten.KeyRight] = frame%10 == 0 },
		inUse: func(e *caseEnv) bool { return shownAs[*widget.Carousel](e).Page() != 0 }}}},
	{widget: "Checkbox", make: func(e *caseEnv) widget.HasWidget {
		return e.add(widget.NewCheckbox(widget.CheckboxOpts.TextLabel("Music")))
	}, states: []caseState{idle, hovered, pressed, focused}},
	{widget: "Checklist", make: func(e *caseEnv) widget.HasWidget {
		items := make([]widget.ChecklistItem, 5)
		for i := range items {
			items[i] = widget.ChecklistItem{Label: fmt.Sprintf("Step %d", i), Tickable: true}
		}
		return e.add(widget.NewChecklist(widget.ChecklistOpts.Items(items...), widget.ChecklistOpts.Title("Steps")))
	}, states: []caseState{idle, hovered, focused}},
	{widget: "ColorPicker", make: func(e *caseEnv) widget.HasWidget {
		return e.add(widget.NewColorPicker())
	}, states: []caseState{idle, hovered, focused, dragged, keyedMarker}},
	{widget: "ColorPicker", name: "square", make: func(e *caseEnv) widget.HasWidget {
		return e.add(widget.NewColorPicker(widget.ColorPickerOpts.Square()))
	}, states: []caseState{idle, focused, dragged, keyedMarker}},
	{widget: "ColorPicker", name: "swatches", make: func(e *caseEnv) widget.HasWidget {
		return e.add(widget.NewColorPicker(widget.ColorPickerOpts.Swatches(24, color.Black, color.White), widget.ColorPickerOpts.SwatchRadius(6)))
	}, states: []caseState{idle, {name: "swatch focused", set: func(e *caseEnv) {
		fs := shownAs[*widget.ColorPicker](e).GetFocusers()
		e.ui.SetFocusedWidget(fs[len(fs)-1])
	}}}},
	{widget: "ComboButton", make: func(e *caseEnv) widget.HasWidget {
		return e.add(widget.NewComboButton(widget.ComboButtonOpts.Content(widgetcatalog.Column(widgetcatalog.Line("One"), widgetcatalog.Line("Two"))),
			widget.ComboButtonOpts.ButtonOpts(widget.ButtonOpts.TextLabel("Open"), widget.ButtonOpts.WidgetOpts(minSize(120, 30)))))
	}, states: []caseState{idle, hovered, focused}},
	{widget: "Container", make: func(e *caseEnv) widget.HasWidget {
		return e.add(widgetcatalog.Column(widgetcatalog.Line("One"), widgetcatalog.Line("Two")))
	}, states: []caseState{idle, hovered}},
	{widget: "FlipBook", make: func(e *caseEnv) widget.HasWidget {
		f := widget.NewFlipBook()
		f.SetPage(widgetcatalog.Line("A page"))
		return e.add(f)
	}, states: []caseState{idle}},
	{widget: "Graphic", make: func(e *caseEnv) widget.HasWidget {
		img := ebiten.NewImage(32, 32)
		img.Fill(color.White)
		return e.add(widget.NewGraphic(widget.GraphicOpts.Image(img)))
	}, states: []caseState{idle, hovered}},
	{widget: "Knob", make: func(e *caseEnv) widget.HasWidget {
		return e.add(widget.NewKnob(widget.KnobOpts.InitialCurrent(50)))
	}, states: []caseState{idle, hovered, focused, turned}},
	{widget: "Knob", name: "circular", make: func(e *caseEnv) widget.HasWidget {
		return e.add(widget.NewKnob(widget.KnobOpts.Drag(widget.KnobDragCircular), widget.KnobOpts.InitialCurrent(50)))
	}, states: []caseState{circled}},
	{widget: "Label", make: func(e *caseEnv) widget.HasWidget {
		return e.add(widget.NewLabel(widget.LabelOpts.LabelText("Volume")))
	}, states: []caseState{idle}},
	{widget: "List", make: func(e *caseEnv) widget.HasWidget {
		return e.addHigh(widget.NewList(widget.ListOpts.Entries(widgetcatalog.Strings("Entry", 50)), widget.ListOpts.EntryLabelFunc(widgetcatalog.Label),
			widget.ListOpts.ContainerOpts(widget.ContainerOpts.WidgetOpts(minSize(200, 200)))), 200)
	}, states: []caseState{idle, hovered, focused, wheeled}},
	{widget: "List", name: "entry widgets", make: func(e *caseEnv) widget.HasWidget {
		return e.addHigh(widget.NewList(widget.ListOpts.Entries(widgetcatalog.Strings("Entry", 50)),
			widget.ListOpts.EntryWidgetFunc(func(en any) widget.PreferredSizeLocateableWidget {
				return widget.NewButton(widget.ButtonOpts.TextLabel(widgetcatalog.Label(en)))
			}),
			widget.ListOpts.ContainerOpts(widget.ContainerOpts.WidgetOpts(minSize(200, 200)))), 200)
	}, states: []caseState{idle, hovered, focused}},
	{widget: "List", name: "arrows", make: func(e *caseEnv) widget.HasWidget {
		return e.addHigh(widget.NewList(widget.ListOpts.Entries(widgetcatalog.Strings("Entry", 50)), widget.ListOpts.EntryLabelFunc(widgetcatalog.Label),
			widget.ListOpts.Arrows(), widget.ListOpts.ContainerOpts(widget.ContainerOpts.WidgetOpts(minSize(200, 200)))), 200)
	}, states: []caseState{idle, hovered, focused, wheeled, arrowStepped.allowing(10, 0)}}, // a press fires a focus event from each widget under it, passed up as new ones: ten, an arrow five deep
	{widget: "List", name: "pages", make: func(e *caseEnv) widget.HasWidget {
		return e.addHigh(widget.NewList(widget.ListOpts.Entries(widgetcatalog.Strings("Entry", 50)), widget.ListOpts.EntryLabelFunc(widgetcatalog.Label),
			widget.ListOpts.Pages(), widget.ListOpts.ContainerOpts(widget.ContainerOpts.WidgetOpts(minSize(200, 200)))), 200)
	}, states: []caseState{idle, hovered, focused, wheeled.allowing(2, 10)}}, // each notch turns a page: its number written anew, its rows' labels laid out anew (text/v2 allocates for each line it lays out)
	{widget: "ListComboButton", make: func(e *caseEnv) widget.HasWidget {
		return e.add(widget.NewListComboButton(widget.ListComboButtonOpts.Entries(widgetcatalog.Strings("Entry", 20)),
			widget.ListComboButtonOpts.EntryLabelFunc(widgetcatalog.Label, widgetcatalog.Label)))
	}, states: []caseState{idle, hovered, focused}},
	{widget: "Loading", make: func(e *caseEnv) widget.HasWidget {
		return e.add(widget.NewLoading(widget.LoadingOpts.WidgetOpts(minSize(200, 8))))
	}, states: []caseState{animating}},
	{widget: "Loading", name: "spinner", make: func(e *caseEnv) widget.HasWidget {
		return e.add(widget.NewLoading(widget.LoadingOpts.Spinner()))
	}, states: []caseState{animating}},
	{widget: "Notifications", make: func(e *caseEnv) widget.HasWidget {
		return e.add(widget.NewNotifications())
	}, states: []caseState{idle, {name: "showing", set: func(e *caseEnv) {
		shownAs[*widget.Notifications](e).PushText("Saved")
	}}}},
	{widget: "Panel", make: func(e *caseEnv) widget.HasWidget {
		p := widget.NewPanel(widget.ContainerOpts.WidgetOpts(minSize(100, 60)))
		p.AddChild(widgetcatalog.Line("Inside"))
		return e.add(p)
	}, states: []caseState{idle}},
	{widget: "ProgressBar", make: func(e *caseEnv) widget.HasWidget {
		return e.add(widget.NewProgressBar(widget.ProgressBarOpts.Values(0, 100, 40), widget.ProgressBarOpts.Marks(25, 50),
			widget.ProgressBarOpts.Label(widget.ProgressBarPercent), widget.ProgressBarOpts.WidgetOpts(minSize(200, 20))))
	}, states: []caseState{idle, {name: "filling", moves: true, drawAllocs: 29, step: func(e *caseEnv, frame int) { // a new label each frame, which text/v2 shapes the first time it is shown, and the label's string
		shownAs[*widget.ProgressBar](e).SetCurrent(frame % 100)
	}}}},
	{widget: "Prompt", make: func(e *caseEnv) widget.HasWidget {
		return e.add(widget.NewPrompt(widget.PromptOpts.Text("Pay respects"), widget.PromptOpts.Key(ebiten.KeyF, ""),
			widget.PromptOpts.Hold(time.Second)))
	}, states: []caseState{idle, hovered, {name: "held", moves: true, set: func(e *caseEnv) { e.devices.Keys[ebiten.KeyF] = true }},
		{name: "pressed", points: true, moves: true, set: pressed.set},                      // the pointer holding it fills the ring as its key
		{name: "disabled", set: func(e *caseEnv) { e.shown.GetWidget().Disabled = true }}}}, // in its disabled colors
	{widget: "ScrollContainer", make: func(e *caseEnv) widget.HasWidget {
		c := widgetcatalog.Column()
		for i := range 30 {
			c.AddChild(widgetcatalog.Line(fmt.Sprintf("Line %d", i)))
		}
		return e.addHigh(widget.NewScrollContainer(widget.ScrollContainerOpts.Content(c), widget.ScrollContainerOpts.DragToScroll(),
			widget.ScrollContainerOpts.WidgetOpts(minSize(200, 150))), 150)
	}, states: []caseState{idle, hovered, dragged, keyedScroll}},
	{widget: "ScrollPane", make: func(e *caseEnv) widget.HasWidget {
		c := widgetcatalog.Column()
		for i := range 30 {
			c.AddChild(widgetcatalog.Line(fmt.Sprintf("Line %d", i)))
		}
		return e.add(widget.NewScrollPane(widget.ScrollPaneOpts.Content(c), widget.ScrollPaneOpts.MaxHeight(150)))
	}, states: []caseState{idle, hovered, wheeled, keyedScroll}},
	{widget: "SearchBar", make: func(e *caseEnv) widget.HasWidget {
		return e.add(widget.NewSearchBar(widget.SearchBarOpts.WidgetOpts(minSize(200, 30))))
	}, states: []caseState{idle, hovered, focused}},
	{widget: "SelectComboButton", make: func(e *caseEnv) widget.HasWidget {
		list := widget.NewList(widget.ListOpts.Entries(widgetcatalog.Strings("Entry", 10)), widget.ListOpts.EntryLabelFunc(widgetcatalog.Label),
			widget.ListOpts.ContainerOpts(widget.ContainerOpts.WidgetOpts(minSize(150, 150))))
		return e.add(widget.NewSelectComboButton(widget.SelectComboButtonOpts.EntryLabelFunc(widgetcatalog.Label),
			widget.SelectComboButtonOpts.ComboButtonOpts(widget.ComboButtonOpts.Content(list),
				widget.ComboButtonOpts.ButtonOpts(widget.ButtonOpts.TextLabel("Pick"), widget.ButtonOpts.WidgetOpts(minSize(120, 30))))))
	}, states: []caseState{idle, hovered, focused}},
	{widget: "Slider", make: func(e *caseEnv) widget.HasWidget {
		return e.add(widget.NewSlider(widget.SliderOpts.MinMax(0, 100), widget.SliderOpts.InitialCurrent(50), widget.SliderOpts.WidgetOpts(minSize(200, 20))))
	}, states: []caseState{idle, hovered, focused, dragged}},
	{widget: "Slider", name: "marks", make: func(e *caseEnv) widget.HasWidget {
		return e.add(widget.NewSlider(widget.SliderOpts.MinMax(0, 100), widget.SliderOpts.WidgetOpts(minSize(200, 20)),
			widget.SliderOpts.Marks(widget.SliderMark{Value: 0, Label: "Off"}, widget.SliderMark{Value: 100, Label: "Max"})))
	}, states: []caseState{idle, hovered}},
	{widget: "TabBook", make: func(e *caseEnv) widget.HasWidget {
		tab := func(name string) *widget.TabBookTab {
			t := widget.NewTabBookTab(widget.TabBookTabOpts.Label(name))
			t.AddChild(widgetcatalog.Line(name + "'s page"))
			return t
		}
		return e.add(widget.NewTabBook(widget.TabBookOpts.Tabs(tab("One"), tab("Two"), tab("Three"))))
	}, states: []caseState{idle, hovered, focused, {name: "turned", moves: true, // Ctrl+Tab while a tab's button holds the focus
		set: focused.set,
		step: func(e *caseEnv, frame int) {
			e.devices.Keys[ebiten.KeyControl], e.devices.Keys[ebiten.KeyTab] = true, frame%10 == 0
		},
		inUse: func(e *caseEnv) bool {
			b := shownAs[*widget.TabBook](e)
			return b.GetTabButton(b.Tab()).Text().Label != "One"
		}}}},
	{widget: "Table", make: func(e *caseEnv) widget.HasWidget {
		rows, names := make([]any, 50), make([]string, 50) // named once: the case measures the table, not its columns
		for i := range rows {
			rows[i], names[i] = i, fmt.Sprintf("Body %d", i)
		}
		n := func(r any) int {
			i, _ := r.(int)
			return i
		}
		col := func(h string, f func(int) string) widget.TableColumn {
			return widget.TableColumn{Header: h, Text: func(r any) string { return f(n(r)) },
				Compare: func(a, b any) int { return n(a) - n(b) }}
		}
		return e.addHigh(widget.NewTable(widget.TableOpts.Rows(rows), widget.TableOpts.WidgetOpts(minSize(300, 200)),
			widget.TableOpts.Columns(col("Name", func(i int) string { return names[i] }),
				col("Rank", strconv.Itoa))), 200)
	}, states: []caseState{idle, hovered, focused, wheeled.allowing(1, 4), headerKeys, headerResized}}, // the rows coming into view: text/v2 allocates twice for each line it lays out
	{widget: "Text", make: func(e *caseEnv) widget.HasWidget {
		return e.add(widgetcatalog.Line("Hello"))
	}, states: []caseState{idle}},
	{widget: "Text", name: "ellipsis", make: func(e *caseEnv) widget.HasWidget {
		return e.add(widget.NewText(widget.TextOpts.TextLabel("A title far too long for its room"), widget.TextOpts.WidgetOpts(widget.Opts.LayoutData(widget.RowLayoutData{MaxWidth: 100})),
			widget.TextOpts.Overflow(widget.TextOverflowEllipsis)))
	}, states: []caseState{idle}},
	{widget: "Text", name: "marquee", make: func(e *caseEnv) widget.HasWidget {
		return e.add(widget.NewText(widget.TextOpts.TextLabel("A title far too long for its room"), widget.TextOpts.WidgetOpts(widget.Opts.LayoutData(widget.RowLayoutData{MaxWidth: 100})),
			widget.TextOpts.Overflow(widget.TextOverflowMarquee), widget.TextOpts.Marquee(60, 0)))
	}, states: []caseState{animating}},
	{widget: "Text", name: "links", make: func(e *caseEnv) widget.HasWidget {
		return e.add(widget.NewText(widget.TextOpts.TextLabel("See [link=a]the map[/link] or [link=b]the log[/link]"),
			widget.TextOpts.ProcessBBCode(true)))
	}, states: []caseState{idle, hovered, focused}},
	{widget: "TextArea", make: func(e *caseEnv) widget.HasWidget {
		var s strings.Builder
		for i := range 30 {
			fmt.Fprintf(&s, "Line %d\n", i)
		}
		return e.addHigh(widget.NewTextArea(widget.TextAreaOpts.Text(s.String()), widget.TextAreaOpts.ContainerOpts(widget.ContainerOpts.WidgetOpts(minSize(200, 150)))), 150)
	}, states: []caseState{idle, hovered, wheeled, keyedScroll}},
	{widget: "TextInput", make: func(e *caseEnv) widget.HasWidget {
		in := widget.NewTextInput(widget.TextInputOpts.WidgetOpts(minSize(200, 30)))
		in.SetText("Some text")
		return e.add(in)
	}, states: []caseState{idle, hovered, focused}},
	{widget: "TextInput", name: "multiline", make: func(e *caseEnv) widget.HasWidget {
		in := widget.NewTextInput(widget.TextInputOpts.Multiline(true), widget.TextInputOpts.WidgetOpts(minSize(200, 100)))
		in.SetText("One\nTwo\nThree\nFour\nFive\nSix\nSeven")
		return e.add(in)
	}, states: []caseState{idle, focused}},
	{widget: "Toast", make: func(e *caseEnv) widget.HasWidget {
		return e.add(widget.NewToast(widget.ToastOpts.Duration(time.Hour), widget.ToastOpts.Dismissible()))
	}, states: []caseState{idle, {name: "showing", set: func(e *caseEnv) {
		shownAs[*widget.Toast](e).Show("Saved")
	}}, {name: "swiped", moves: true, // pressed from the second frame, laid out by then, and moved across
		set: func(e *caseEnv) { shownAs[*widget.Toast](e).Show("Saved") },
		step: func(e *caseEnv, frame int) {
			e.devices.Mouse[ebiten.MouseButtonLeft] = frame > 0
			e.devices.Cursor = e.center().Add(image.Pt(offset(frame), 0))
		},
		inUse: func(e *caseEnv) bool { return shownAs[*widget.Toast](e).Container().Opacity() < 1 }},
		{name: "backed", moves: true, // shown, and dismissed by Escape, every 10 frames
			step: func(e *caseEnv, frame int) {
				if frame%10 == 0 {
					shownAs[*widget.Toast](e).Show("Saved")
				}
				e.devices.Keys[ebiten.KeyEscape] = frame%10 == 5
			},
			inUse: func(e *caseEnv) bool { return !shownAs[*widget.Toast](e).Showing() }}}},
	{widget: "ToolTip", make: func(e *caseEnv) widget.HasWidget {
		b := widget.NewButton(widget.ButtonOpts.TextLabel("Hover me"), widget.ButtonOpts.WidgetOpts(minSize(120, 30),
			widget.Opts.ToolTip(widget.NewToolTip(widget.ToolTipOpts.Content(widgetcatalog.Column(widgetcatalog.Line("A tip"))), widget.ToolTipOpts.Delay(0)))))
		b.GetWidget().ToolTipEvent.AddHandler(event.WrapHandler(func(a *widget.ToolTipEventArgs) { e.window = a.Window }))
		return e.add(b)
	}, states: []caseState{hovered, {name: "tabbed", // shown for the focus Tab gives it
		step:  func(e *caseEnv, frame int) { e.devices.Keys[ebiten.KeyTab] = frame == 0 },
		inUse: func(e *caseEnv) bool { return e.window != nil && e.ui.IsWindowOpen(e.window) }}}},
	{widget: "Window", make: func(e *caseEnv) widget.HasWidget {
		contents := widgetcatalog.Column(widgetcatalog.Line("Inside"))
		e.window = widget.NewWindow(widget.WindowOpts.Contents(contents), widget.WindowOpts.Title("Inventory"),
			widget.WindowOpts.CloseButton(), widget.WindowOpts.MinimizeButton(), widget.WindowOpts.Resizeable(), widget.WindowOpts.ResizeGrip(),
			widget.WindowOpts.Draggable(), widget.WindowOpts.Location(image.Rect(300, 20, 500, 160)))
		e.ui.AddWindow(e.window)
		return contents
	}, states: []caseState{idle, hovered, {name: "minimizing", moves: true, step: func(e *caseEnv, frame int) { // minimized and shown again in turn
		e.window.SetMinimized(frame%2 == 1)
	}}, windowDragged, windowKeyed}},
	{widget: "Dialog", make: func(e *caseEnv) widget.HasWidget {
		d := widget.NewDialog(widget.DialogOpts.Title("Quit?"), widget.DialogOpts.Message("Unsaved progress is lost."),
			widget.DialogOpts.Choices("Quit", "Stay"))
		e.ui.AddWindow(d.Window())
		return d.Window().Contents
	}, states: []caseState{idle, hovered}},
	{widget: "OnScreenKeyboard", make: func(e *caseEnv) widget.HasWidget {
		in := widget.NewTextInput(widget.TextInputOpts.WidgetOpts(minSize(200, 30)))
		k := widget.NewOnScreenKeyboard()
		e.root.AddChild(widgetcatalog.Column(in, k.GetContainer()))
		k.Open(in, nil)
		return k.GetContainer()
	}, states: []caseState{idle, hovered}},
	{widget: "RadioGroup", make: func(e *caseEnv) widget.HasWidget {
		a := widget.NewCheckbox(widget.CheckboxOpts.TextLabel("Easy"))
		b := widget.NewCheckbox(widget.CheckboxOpts.TextLabel("Hard"))
		widget.NewRadioGroup(widget.RadioGroupOpts.Elements(a, b))
		return e.add(widgetcatalog.Column(a, b))
	}, states: []caseState{idle, hovered, pressed}},
	{widget: "DragAndDrop", make: func(e *caseEnv) widget.HasWidget {
		contents := widgetcatalog.Column(widgetcatalog.Line("Dragged"))
		source := widget.NewContainer(widget.ContainerOpts.WidgetOpts(minSize(100, 60),
			widget.Opts.EnableDragAndDrop(widget.NewDragAndDrop(widget.DragAndDropOpts.ContentsCreator(widgetcatalog.DragContents(contents))))))
		source.GetWidget().DragAndDropEvent.AddHandler(event.WrapHandler(func(a *widget.DragAndDropEventArgs) { e.window = a.Window }))
		e.add(source)
		for range 2 { // drop targets below it
			e.root.AddChild(widget.NewContainer(widget.ContainerOpts.WidgetOpts(minSize(100, 30),
				widget.Opts.Dropped(func(*widget.DragAndDropDroppedEventArgs) {}))))
		}
		return source
	}, states: []caseState{idle, dragged, focused, padDragged}},
}

// Every type a New function of the widget package makes has a case or a
// reason in the catalog's NotWidgets, so a widget added without a case
// fails here; and both name only types that are made.
func TestWidgetCases_CoverEveryWidget(t *testing.T) {
	covered := map[string]bool{}
	for _, c := range widgetCases {
		covered[c.widget] = true
	}
	missing, stale, err := widgetcatalog.Missing("../../widget", covered)
	if err != nil {
		t.Fatal(err)
	}
	if len(missing) > 0 {
		t.Errorf("no allocation case for %v: add one to widgetCases", missing)
	}
	if len(stale) > 0 {
		t.Errorf("%v: no New function makes them, or they have both a case and a reason", stale)
	}
}
