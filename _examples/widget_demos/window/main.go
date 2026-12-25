// Buttons opening windows: one dragged by its title bar, minimized and
// closed by its buttons, resized by its edges within its least and largest
// sizes; one sized to its contents; one kept at the screen's top right.
// Escape, or a gamepad's B, closes a window with a close button, and the
// keys move the window they hold.
package main

import (
	"fmt"
	"image"
	"image/color"
	"log"

	"github.com/ebitenui/ebitenui/_examples/internal/fonts"

	"github.com/ebitenui/ebitenui"
	e_image "github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

// Game object used by ebiten.
type game struct {
	ui     *ebitenui.UI
	hint   *widget.Text
	moving bool // whether the hint shows the keys moving a window
}

func main() {
	// construct the UI. Keys and a gamepad reach the windows' buttons; with
	// the focus in a window, Shift+F10 or a gamepad's Menu button moves it
	// by the arrows or the left stick, Ctrl and the arrows or the right
	// stick resize it, Enter or A keeps it, Escape or B puts it back.
	// Escape or B closes a window with a close button.
	ui := ebitenui.UI{KeyFocus: true, GamepadFocus: true, ManageCursor: true}

	// construct a new container that serves as the root of the UI hierarchy
	rootContainer := widget.NewContainer(
		// the container will use a plain color as its background
		widget.ContainerOpts.BackgroundImage(e_image.NewNineSliceColor(color.NRGBA{0x13, 0x1a, 0x22, 0xff})),

		// the container will use an anchor layout to layout its single child widget
		widget.ContainerOpts.Layout(widget.NewAnchorLayout()),
	)

	// construct a new row layout container that is centered on the page
	centerContainer := widget.NewContainer(
		// Configure the container to be centered in it's parent
		widget.ContainerOpts.WidgetOpts(
			widget.Opts.LayoutData(widget.AnchorLayoutData{
				HorizontalPosition: widget.AnchorCenter,
				VerticalPosition:   widget.AnchorCenter,
			}),
		),
		// Configure the container to be a Vertical Row Layout.
		widget.ContainerOpts.Layout(
			widget.NewRowLayout(
				widget.RowLayoutOpts.Direction(widget.DirectionVertical),
				widget.RowLayoutOpts.Spacing(10),
			)),
	)

	window1 := createWindow(&ui, "Window 1", false)
	centerContainer.AddChild(createButton(&ui, window1, "Window 1", image.Pt(100, 50)))

	window2 := createWindow(&ui, "Window 2", true)
	centerContainer.AddChild(createButton(&ui, window2, "Window 2", image.Pt(100, 260)))

	// A window kept at the screen's top right, 10 pixels off its edges, as
	// a game's panel of the map or the party: placed again as the screen
	// is resized, never wider than it, and not moved (Window.Movable).
	window3 := createWindow(&ui, "Window 3", true,
		widget.WindowOpts.Anchor(widget.AnchorEnd, widget.AnchorStart, widget.Insets{Top: 10, Right: 10}))
	centerContainer.AddChild(createButton(&ui, window3, "Window 3", image.Point{}))

	window4 := createNote()
	centerContainer.AddChild(createButton(&ui, window4, "Window 4", image.Pt(20, 300)))

	// The keys' hints, shown while they move a window (UI.MovingWindow).
	hintFace := fonts.Regular(14)
	hint := widget.NewText(widget.TextOpts.Text(keysHint(false), &hintFace, color.NRGBA{0xdf, 0xf4, 0xff, 0xff}),
		widget.TextOpts.WidgetOpts(widget.Opts.LayoutData(widget.RowLayoutData{Position: widget.RowLayoutPositionCenter})))
	centerContainer.AddChild(hint)

	rootContainer.AddChild(centerContainer)

	// Set Root Container
	ui.Container = rootContainer

	// Ebiten setup
	ebiten.SetWindowSize(400, 400)
	ebiten.SetWindowTitle("Ebiten UI - Window")

	g := game{
		ui:   &ui,
		hint: hint,
	}

	// run Ebiten main loop
	err := ebiten.RunGame(&g)
	if err != nil {
		log.Println(err)
	}
}

func createButton(ui *ebitenui.UI, win *widget.Window, label string, winPos image.Point) *widget.Button {
	// load images for button states: idle, hover, and pressed
	buttonImage := loadButtonImage() // load button text font
	face := fonts.Regular(20)
	var btn *widget.Button

	btn = widget.NewButton(
		// set general widget options
		widget.ButtonOpts.WidgetOpts(
			// instruct the container's anchor layout to center the button both horizontally and vertically
			widget.Opts.LayoutData(widget.RowLayoutData{
				Position: widget.RowLayoutPositionCenter,
			}),
		),

		// specify the images to use
		widget.ButtonOpts.Image(buttonImage),

		// specify the button's text, the font face, and the color
		widget.ButtonOpts.Text("Open "+label, &face, &widget.ButtonTextColor{
			Idle: color.NRGBA{0xdf, 0xf4, 0xff, 0xff},
		}),

		// specify that the button's text needs some padding for correct display
		widget.ButtonOpts.TextPadding(&widget.Insets{
			Left:   30,
			Right:  30,
			Top:    5,
			Bottom: 5,
		}),

		// add a handler that reacts to clicking the button
		widget.ButtonOpts.ClickedHandler(func(_ *widget.ButtonClickedEventArgs) {
			if !ui.IsWindowOpen(win) {
				btn.SetText("Close " + label)
				// The window's preferred size, its title bar's and its contents'
				// together, measured in the UI's theme before it opens.
				ui.ThemeWindow(win)
				x, y := win.PreferredSize()
				r := image.Rect(0, 0, x, y)
				// Use the Add method to move the window to the specified point
				r = r.Add(winPos)
				// Set the windows location to the rect.
				win.SetLocation(r)
				// Add the window to the UI.
				// Note: If the window is already added, this will just move the window and not add a duplicate.
				ui.AddWindow(win)
			} else {
				win.Close()
				btn.SetText("Open " + label)
			}
		}),
	)
	// The window's own close button closes it too.
	win.ClosedEvent.AddHandler(func(any) { btn.SetText("Open " + label) })

	return btn
}

// createWindow makes a window: with titled, a title bar built from its
// title, with buttons collapsing the window to it and closing it; else one
// of its own. Its options are followed by extra.
func createWindow(_ *ebitenui.UI, label string, titled bool, extra ...widget.WindowOpt) *widget.Window {
	// load the font for the window title
	titleFace := fonts.Regular(12)
	face := fonts.Regular(20)
	buttonImage := loadButtonImage() // load button text font

	// Create the contents of the window
	windowContainer := widget.NewContainer(
		// widget.ContainerOpts.BackgroundImage(e_image.NewNineSliceColor(color.NRGBA{100, 100, 100, 255})),
		widget.ContainerOpts.Layout(widget.NewAnchorLayout()),
	)
	wRL := widget.NewContainer(
		widget.ContainerOpts.BackgroundImage(e_image.NewNineSliceColor(color.NRGBA{100, 100, 100, 255})),
		widget.ContainerOpts.Layout(widget.NewRowLayout(
			widget.RowLayoutOpts.Direction(widget.DirectionVertical),
		)),
		// Stretched over the window's contents, its background follows the
		// window as it is resized.
		widget.ContainerOpts.WidgetOpts(widget.Opts.LayoutData(widget.AnchorLayoutData{
			StretchHorizontal: true,
			StretchVertical:   true,
		})),
	)
	btn1 := widget.NewButton(
		// specify the images to use
		widget.ButtonOpts.Image(buttonImage),

		// specify the button's text, the font face, and the color
		widget.ButtonOpts.Text("Open 1", &face, &widget.ButtonTextColor{
			Idle: color.NRGBA{0xdf, 0xf4, 0xff, 0xff},
		}),

		// specify that the button's text needs some padding for correct display
		widget.ButtonOpts.TextPadding(&widget.Insets{
			Left:   30,
			Right:  30,
			Top:    5,
			Bottom: 5,
		}),
	)
	btn2 := widget.NewButton(
		// specify the images to use
		widget.ButtonOpts.Image(buttonImage),

		// specify the button's text, the font face, and the color
		widget.ButtonOpts.Text("Open 2222222222", &face, &widget.ButtonTextColor{
			Idle: color.NRGBA{0xdf, 0xf4, 0xff, 0xff},
		}),

		// specify that the button's text needs some padding for correct display
		widget.ButtonOpts.TextPadding(&widget.Insets{
			Left:   30,
			Right:  30,
			Top:    5,
			Bottom: 5,
		}),
	)
	btn2.GetWidget().SetVisibility(widget.VisibilityNone)
	btn := widget.NewButton(
		// specify the images to use
		widget.ButtonOpts.Image(buttonImage),

		// specify the button's text, the font face, and the color
		widget.ButtonOpts.Text("Open "+label, &face, &widget.ButtonTextColor{
			Idle: color.NRGBA{0xdf, 0xf4, 0xff, 0xff},
		}),

		// specify that the button's text needs some padding for correct display
		widget.ButtonOpts.TextPadding(&widget.Insets{
			Left:   30,
			Right:  30,
			Top:    5,
			Bottom: 5,
		}),

		// add a handler that reacts to clicking the button
		widget.ButtonOpts.ClickedHandler(func(_ *widget.ButtonClickedEventArgs) {
			if btn1.GetWidget().GetVisibility() == widget.VisibilityShow {
				btn1.GetWidget().SetVisibility(widget.VisibilityNone)
				btn2.GetWidget().SetVisibility(widget.VisibilityShow)
			} else {
				btn1.GetWidget().SetVisibility(widget.VisibilityShow)
				btn2.GetWidget().SetVisibility(widget.VisibilityNone)
			}
		}),
	)
	wRL.AddChild(
		btn1,
		btn2,
		btn,
	)
	windowContainer.AddChild(wRL)

	// Create the new window object. The window object is not tied to a container. Its location and
	// size are set manually using the SetLocation method on the window and added to the UI with ui.AddWindow()
	// Set the Button callback below to see how the window is added to the UI.
	opts := []widget.WindowOpt{
		// Set the main contents of the window
		widget.WindowOpts.Contents(windowContainer),
		// Set the window above everything else and block input elsewhere
		// widget.WindowOpts.Modal(),
		// Set how to close the window. WindowCloseClickOut will close the window when clicking anywhere
		// that is not a part of the window object
		// widget.WindowOpts.CloseMode(widget.WindowCloseClickOut),
		// Indicates that the window is draggable. It must have a TitleBar for this to work
		widget.WindowOpts.Draggable(),
		// Set the window resizeable
		// widget.WindowOpts.Resizeable(),
		// Set the minimum size the window can be
		widget.WindowOpts.MinSize(200, 100),
		// Set the maximum size a window can be
		// widget.WindowOpts.MaxSize(300, 300),
		widget.WindowOpts.Dynamic(),
		// Set the callback that triggers when a move is complete
		widget.WindowOpts.MoveHandler(func(_ *widget.WindowChangedEventArgs) {
			fmt.Println("Window Moved")
		}),
		// Set the callback that triggers when a resize is complete
		widget.WindowOpts.ResizeHandler(func(_ *widget.WindowChangedEventArgs) {
			fmt.Println("Window Resized")
		}),
	}
	opts = append(opts, extra...)
	if titled {
		// A title bar built from the title, with a minimize and a close button, in titleLook.
		// Without icons given, the window draws its own once, in the title's color.
		return widget.NewWindow(append(opts,
			widget.WindowOpts.Title(label+" Title"),
			widget.WindowOpts.MinimizeButton(),
			widget.WindowOpts.CloseButton(),
			// Resized by its edges, or both ways by the grip at its corner.
			widget.WindowOpts.Resizeable(),
			widget.WindowOpts.ResizeGrip(),
			widget.WindowOpts.Params(titleLook(&titleFace)),
			// Minimized, the title says so.
			widget.WindowOpts.MinimizedHandler(func(args *widget.WindowMinimizedEventArgs) {
				title := label + " Title"
				if args.Minimized {
					title += " (minimized)"
				}
				args.Window.SetTitle(title)
			}),
		)...)
	}

	// Create the titlebar for the window
	titleContainer := widget.NewContainer(
		widget.ContainerOpts.BackgroundImage(e_image.NewNineSliceColor(color.NRGBA{150, 150, 150, 255})),
		widget.ContainerOpts.Layout(widget.NewAnchorLayout()),
	)
	titleContainer.AddChild(widget.NewText(
		widget.TextOpts.Text(label+": keeps to a grid", &titleFace, color.NRGBA{254, 255, 255, 255}),
		widget.TextOpts.WidgetOpts(widget.Opts.LayoutData(widget.AnchorLayoutData{
			HorizontalPosition: widget.AnchorCenter,
			VerticalPosition:   widget.AnchorCenter,
		})),
	))
	// Set the titlebar for the window (Optional)
	return widget.NewWindow(append(opts, widget.WindowOpts.TitleBar(titleContainer, 25),
		// Told of each move as it is dragged, it keeps to a grid of 20 pixels.
		widget.WindowOpts.DragHandler(func(args *widget.WindowDraggedEventArgs) {
			r := args.Window.Location()
			at := image.Pt((r.Min.X+10)/20*20, (r.Min.Y+10)/20*20)
			args.Window.SetLocation(r.Add(at.Sub(r.Min)))
		}),
	)...)
}

// titleLook is the look of a title bar built from a title, in face, given
// here; a theme gives it with its WindowTheme.
func titleLook(face *text.Face) *widget.WindowParams {
	return &widget.WindowParams{
		TitleFace:       face,
		TitleColor:      color.NRGBA{254, 255, 255, 255},
		TitleBackground: e_image.NewNineSliceColor(color.NRGBA{150, 150, 150, 255}),
		ButtonImage: &widget.ButtonImage{
			Idle:    e_image.NewNineSliceColor(color.Transparent),
			Hover:   e_image.NewNineSliceColor(color.NRGBA{170, 170, 170, 255}),
			Pressed: e_image.NewNineSliceColor(color.NRGBA{120, 120, 120, 255}),
		},
	}
}

// createNote makes a window of text only: nothing inside takes the focus,
// so Tab reaches its title bar, framed there; Enter moves it, as the
// Menu key, and Escape, as a click out of it, closes it.
func createNote() *widget.Window {
	titleFace := fonts.Regular(12)
	face := fonts.Regular(16)
	contents := widget.NewContainer(
		widget.ContainerOpts.BackgroundImage(e_image.NewNineSliceColor(color.NRGBA{100, 100, 100, 255})),
		widget.ContainerOpts.Layout(widget.NewRowLayout(widget.RowLayoutOpts.Padding(widget.NewInsetsSimple(10)))),
	)
	contents.AddChild(widget.NewText(widget.TextOpts.Text("Text only: Tab reaches the title.\nA click outside closes it.", &face, color.White)))
	return widget.NewWindow(
		widget.WindowOpts.Contents(contents),
		widget.WindowOpts.Title("Window 4 Title"),
		widget.WindowOpts.Params(titleLook(&titleFace)),
		widget.WindowOpts.Draggable(),
		widget.WindowOpts.CloseMode(widget.WindowCloseClickOut),
	)
}

// Layout implements Game.
func (g *game) Layout(outsideWidth int, outsideHeight int) (int, int) {
	return outsideWidth, outsideHeight
}

// Update implements Game.
func (g *game) Update() error {
	// update the UI
	g.ui.Update()
	// The hint follows as the keys start or stop moving a window.
	if moving := g.ui.MovingWindow() != nil; moving != g.moving {
		g.moving = moving
		g.hint.SetLabel(keysHint(moving))
	}
	return nil
}

// keysHint is the hint for the keys: those moving a window, while moving
// one, else the one starting it.
func keysHint(moving bool) string {
	if moving {
		return "Arrows: move  Ctrl+arrows: resize  Enter: keep  Escape: put back"
	}
	return "Tab into a window, then Shift+F10 to move it"
}

// Draw implements Ebiten's Draw method.
func (g *game) Draw(screen *ebiten.Image) {
	// draw the UI onto the screen
	g.ui.Draw(screen)
}

func loadButtonImage() *widget.ButtonImage {
	idle := e_image.NewNineSliceColor(color.NRGBA{R: 170, G: 170, B: 180, A: 255})

	hover := e_image.NewNineSliceColor(color.NRGBA{R: 130, G: 130, B: 150, A: 255})

	pressed := e_image.NewNineSliceColor(color.NRGBA{R: 100, G: 100, B: 120, A: 255})

	return &widget.ButtonImage{
		Idle:    idle,
		Hover:   hover,
		Pressed: pressed,
	}
}
