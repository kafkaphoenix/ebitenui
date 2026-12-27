package tabs

import (
	"fmt"

	"github.com/ebitenui/ebitenui/widget"
)

// NewSliderTab shows a horizontal and a vertical slider in the theme's
// look.
func NewSliderTab() *widget.TabBookTab {
	result := widget.NewTabBookTab(
		widget.TabBookTabOpts.Label("Slider"),
		widget.TabBookTabOpts.ContainerOpts(
			widget.ContainerOpts.Layout(widget.NewAnchorLayout()),
		),
	)

	// construct a slider
	slider := widget.NewSlider(
		widget.SliderOpts.WidgetOpts(
			// Set the Widget to layout in the center on the screen
			widget.Opts.LayoutData(widget.AnchorLayoutData{
				HorizontalPosition: widget.AnchorCenter,
				VerticalPosition:   widget.AnchorCenter,
			}),
			// Set the widget's dimensions
			widget.Opts.MinSize(6, 200),
		),
		// Set the slider orientation - n/s vs e/w
		widget.SliderOpts.Orientation(widget.DirectionVertical),
		// Set the minimum and maximum value for the slider
		widget.SliderOpts.MinMax(0, 10),
		// Set the current value of the slider, without triggering a change event
		widget.SliderOpts.InitialCurrent(5),

		// Set the callback to call when the slider value is changed
		widget.SliderOpts.ChangedHandler(func(args *widget.SliderChangedEventArgs) {
			fmt.Println(args.Current, "dragging", args.Dragging)
		}),
	)
	// add the slider as a child of the container
	result.AddChild(slider)

	// A slider with marks in the theme's look, labeled or not, keeping to
	// them.
	result.AddChild(widget.NewSlider(
		widget.SliderOpts.WidgetOpts(
			widget.Opts.LayoutData(widget.AnchorLayoutData{
				HorizontalPosition: widget.AnchorStart,
				VerticalPosition:   widget.AnchorCenter,
				Padding:            widget.NewInsetsSimple(60),
			}),
			widget.Opts.MinSize(240, 20),
		),
		widget.SliderOpts.MinMax(0, 100),
		widget.SliderOpts.InitialCurrent(50),
		widget.SliderOpts.Marks(widget.SliderMark{Value: 0, Label: "Off"}, widget.SliderMark{Value: 25},
			widget.SliderMark{Value: 50, Label: "Half"}, widget.SliderMark{Value: 75}, widget.SliderMark{Value: 100, Label: "Full"}),
		widget.SliderOpts.SnapToMarks(),
	))

	return result
}
