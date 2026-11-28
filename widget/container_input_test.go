package widget_test

import (
	"testing"

	"github.com/ebitenui/ebitenui/widget"

	"github.com/ebitenui/ebitenui/input"
	"github.com/matryer/is"
)

// Setting up the input layers of children that don't elevate them
// allocates nothing.
func TestContainer_SetupInputLayerAllocatesNothing(t *testing.T) {
	is := is.New(t)

	c := widget.NewContainer()
	for range 10 {
		c.AddChild(newSimpleWidget(10, 10, nil))
	}
	c.Validate()
	var layers input.Layers

	is.Equal(testing.AllocsPerRun(100, func() { layers.Setup([]input.Layerer{c}) }), 0.0)
}
