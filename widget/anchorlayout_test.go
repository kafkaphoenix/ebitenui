package widget_test

import (
	"image"
	"strconv"
	"testing"

	"github.com/ebitenui/ebitenui/widget"

	"github.com/matryer/is"
)

func TestAnchorLayout_PreferredSize(t *testing.T) {
	is := is.New(t)

	padding := &widget.Insets{
		Top:    10,
		Left:   20,
		Right:  30,
		Bottom: 40,
	}

	l := newAnchorLayout(t, widget.AnchorLayoutOpts.Padding(padding))

	wi := newSimpleWidget(35, 45, nil)

	w, h := l.PreferredSize([]widget.PreferredSizeLocateableWidget{wi})

	is.Equal(w, wi.preferredWidth+padding.Dx())
	is.Equal(h, wi.preferredHeight+padding.Dy())
}

func TestAnchorLayout_Layout(t *testing.T) {
	ww, wh := 25, 35
	wrect := image.Rect(0, 0, ww, wh)
	rect := image.Rect(45, 55, 200, 200)
	padding := &widget.Insets{
		Top:    10,
		Left:   20,
		Right:  30,
		Bottom: 40,
	}

	prect := padding.Apply(rect)

	tests := []struct {
		ld       widget.AnchorLayoutData
		expected image.Rectangle
	}{
		{
			widget.AnchorLayoutData{
				StretchHorizontal: true,
				StretchVertical:   true,
			},
			prect,
		},
		{
			widget.AnchorLayoutData{
				HorizontalPosition: widget.AnchorEnd,
				VerticalPosition:   widget.AnchorStart,
			},
			wrect.Add(prect.Min).Add(image.Point{prect.Dx(), 0}).Sub(image.Point{ww, 0}),
		},
		{
			widget.AnchorLayoutData{
				HorizontalPosition: widget.AnchorCenter,
				VerticalPosition:   widget.AnchorCenter,
			},
			wrect.Add(prect.Min).Add(image.Point{(prect.Dx() - ww) / 2, (prect.Dy() - wh) / 2}),
		},
		{
			widget.AnchorLayoutData{
				HorizontalPosition: widget.AnchorStart,
				VerticalPosition:   widget.AnchorEnd,
			},
			wrect.Add(prect.Min).Add(image.Point{0, prect.Dy()}).Sub(image.Point{0, wh}),
		},
		{
			widget.AnchorLayoutData{
				HorizontalPosition: widget.AnchorCenter,
				StretchVertical:    true,
			},
			image.Rect(prect.Min.X+(prect.Dx()-ww)/2, prect.Min.Y, prect.Min.X+(prect.Dx()-ww)/2+ww, prect.Max.Y),
		},
		{
			widget.AnchorLayoutData{
				StretchHorizontal: true,
				VerticalPosition:  widget.AnchorCenter,
			},
			image.Rect(prect.Min.X, prect.Min.Y+(prect.Dy()-wh)/2, prect.Max.X, prect.Min.Y+(prect.Dy()-wh)/2+wh),
		},
		{ // its own padding, within the layout's
			widget.AnchorLayoutData{
				StretchHorizontal: true,
				StretchVertical:   true,
				Padding:           &widget.Insets{Left: 3, Top: 4, Right: 5, Bottom: 6},
			},
			image.Rect(prect.Min.X+3, prect.Min.Y+4, prect.Max.X-5, prect.Max.Y-6),
		},
	}

	for i, test := range tests {
		t.Run(strconv.Itoa(i), func(t *testing.T) {
			is := is.New(t)

			l := newAnchorLayout(t, widget.AnchorLayoutOpts.Padding(padding))

			w := newSimpleWidget(ww, wh, test.ld)
			l.Layout([]widget.PreferredSizeLocateableWidget{w}, rect)

			is.Equal(w.GetWidget().Rect, test.expected)
		})
	}
}

// A widget's own padding is part of the layout's preferred size: laid out in
// it, the widget gets its preferred size, within its padding.
func TestAnchorLayout_PreferredSizeHoldsTheWidgetsPadding(t *testing.T) {
	is := is.New(t)
	l := widget.NewAnchorLayout()
	wi := newSimpleWidget(35, 45, widget.AnchorLayoutData{
		HorizontalPosition: widget.AnchorCenter, VerticalPosition: widget.AnchorCenter,
		Padding: &widget.Insets{Left: 3, Top: 4, Right: 5, Bottom: 6},
	})
	widgets := []widget.PreferredSizeLocateableWidget{wi}

	w, h := l.PreferredSize(widgets)
	is.Equal([2]int{w, h}, [2]int{43, 55})
	l.Layout(widgets, image.Rect(0, 0, w, h))
	is.Equal(wi.GetWidget().Rect, image.Rect(3, 4, 38, 49))
}

func newAnchorLayout(t *testing.T, opts ...widget.AnchorLayoutOpt) widget.Layouter {
	t.Helper()
	l := widget.NewAnchorLayout(opts...)
	return l
}
